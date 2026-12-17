package httpapi_test

// Integration coverage for gate M2: compound aggregate, retry throttle and notice de-duplication,
// candidate preview and manual assignment with stand-down, notes, audited corrections and the
// persisted routing change. Skipped unless DATABASE_URL_TEST points at an isolated migrated database.

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/httpapi"
	"localhost/deskfirework/internal/store"
)

func testDatabaseURL() string { return os.Getenv("DATABASE_URL_TEST") }

// newTestStack opens the isolated database and serves the API in-process for one test.
func newTestStack(t *testing.T, databaseURL string) (*store.Store, *httptest.Server, *client) {
	t.Helper()
	st, err := store.Open(databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	// The declarative corpus lives in the data room, three levels above this package.
	copyPath := filepath.Join("..", "..", "..", "fixtures", "caller-copy-reference.json")
	if _, err := os.Stat(copyPath); err == nil {
		st.SetCallerCopyFile(copyPath)
	}

	cfg := config.Config{
		ListenAddr:        "127.0.0.1:0",
		DatabaseURL:       databaseURL,
		DemoMode:          true,
		SyntheticSiteCode: "p4-synthetic-demo",
		BrowserDist:       "testdata/missing",
		MediaDir:          "testdata/media",
		BrowserBaseURL:    "http://127.0.0.1",
	}
	server := httptest.NewServer(httpapi.New(cfg, st, "integration-m2"))
	t.Cleanup(server.Close)

	return st, server, &client{t: t, base: server.URL, client: &http.Client{Timeout: 20 * time.Second}}
}

func TestGateM2Operations(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, client := newTestStack(t, databaseURL)
	ctx := context.Background()

	// Start from a clean operational state so this gate's assertions do not depend on test order.
	resetOperations(t, st)

	admin, operator, caller := roleClients(t, client, server.URL)

	// Two rooms so a compound request can be resolved one service at a time.
	room203 := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M2 compound"}, http.StatusCreated)
	callerSession := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(callerSession.body, "session_token")

	// ---- stale presence: honest unassigned outcome, one notice per waiting interval ------------
	if _, err := st.DB().ExecContext(ctx, `
		UPDATE staff_assignment_profiles SET heartbeat_at = NOW() - INTERVAL '10 minutes'
		WHERE site_id = (SELECT id FROM hospital_sites WHERE site_code = 'p4-synthetic-demo')`); err != nil {
		t.Fatalf("age presence: %v", err)
	}

	unassigned := commitRequest(t, caller, "please bring 2 towels")
	if status := digString(unassigned.body, "tickets", "0", "status"); status != "UNASSIGNED" {
		t.Fatalf("stale presence must leave the work visibly unassigned, got %s", status)
	}
	if owner := digString(unassigned.body, "tickets", "0", "owner_name"); owner != "" {
		t.Fatalf("no owner may be invented, got %q", owner)
	}
	unassignedTask := digString(unassigned.body, "tickets", "0", "task_id")
	unassignedRef := digString(unassigned.body, "tickets", "0", "public_ref")

	notices := operator.must("GET", "/api/v1/runner/notifications", nil, http.StatusOK)
	firstCount := len(digSlice(notices.body, "notifications"))
	if firstCount == 0 {
		t.Fatal("the desk must be told that work could not be assigned")
	}

	// The retry throttle refuses a second automatic attempt inside 30 seconds.
	throttled := operator.do("POST", "/api/v1/assignment/tasks/"+unassignedTask+"/route", map[string]any{})
	if throttled.status != http.StatusConflict {
		t.Fatalf("a retry inside the interval must be refused, got %d", throttled.status)
	}

	// A failed attempt in the same interval does not fan out another notice.
	noticesAgain := operator.must("GET", "/api/v1/runner/notifications", nil, http.StatusOK)
	if len(digSlice(noticesAgain.body, "notifications")) != firstCount {
		t.Fatal("one unchanged waiting interval must produce one notice per recipient")
	}

	// Evidence for a retry: move the attempt clock back, then a real attempt assigns once presence is fresh.
	if _, err := st.DB().ExecContext(ctx, `
		UPDATE ticket_tasks SET last_assignment_attempt_at = NOW() - INTERVAL '5 minutes' WHERE id = $1`, unassignedTask); err != nil {
		t.Fatalf("age attempt clock: %v", err)
	}
	if err := st.RefreshPresence(ctx, "p4-synthetic-demo"); err != nil {
		t.Fatalf("refresh presence: %v", err)
	}
	retried := operator.must("POST", "/api/v1/assignment/tasks/"+unassignedTask+"/route", map[string]any{}, http.StatusOK)
	if owner := digString(retried.body, "ticket", "tasks", "0", "owner_name"); owner == "" {
		t.Fatalf("a retry with an eligible runner must assign: %s", truncate(retried.raw))
	}

	// ---- compound request: partial progress is honest ------------------------------------------
	compound := commitRequest(t, caller, "2 towels and the AC is not cooling")
	if total := digFloat(compound.body, "tickets", "0", "compound_total"); total != 2 {
		t.Fatalf("a two-service request must share one compound group: %s", truncate(compound.raw))
	}
	firstRef := digString(compound.body, "tickets", "0", "public_ref")
	secondRef := digString(compound.body, "tickets", "1", "public_ref")
	firstTask := digString(compound.body, "tickets", "0", "task_id")
	secondTask := digString(compound.body, "tickets", "1", "task_id")

	callerView := caller.must("GET", "/api/v1/intake/tickets/"+firstRef, nil, http.StatusOK)
	if state := digString(callerView.body, "ticket", "compound", "state"); state != "OPEN" {
		t.Fatalf("want an OPEN group before any work, got %s", state)
	}
	if total := digFloat(callerView.body, "ticket", "compound", "total"); total != 2 {
		t.Fatalf("want a two-service group, got %v", total)
	}

	// Resolve only the first service task.
	resolveTask(t, operator, firstTask)
	partial := caller.must("GET", "/api/v1/intake/tickets/"+firstRef, nil, http.StatusOK)
	if state := digString(partial.body, "ticket", "compound", "state"); state != "PARTIAL" {
		t.Fatalf("one finished service task must read as PARTIAL, got %s", state)
	}
	if completed := digFloat(partial.body, "ticket", "compound", "completed"); completed != 1 {
		t.Fatalf("want 1 of 2 finished, got %v", completed)
	}
	secondView := caller.must("GET", "/api/v1/intake/tickets/"+secondRef, nil, http.StatusOK)
	if status := digString(secondView.body, "ticket", "status"); status == "COMPLETED" {
		t.Fatal("a sibling service task must not be reported as complete")
	}

	// ---- candidate preview and manual assignment -----------------------------------------------
	options := operator.must("GET", "/api/v1/assignment/tasks/"+secondTask+"/candidates", nil, http.StatusOK)
	if len(digSlice(options.body, "candidates")) == 0 {
		t.Fatalf("an AC repair must have eligible engineers: %s", truncate(options.raw))
	}
	if digString(options.body, "route_team_label") == "" {
		t.Fatal("the preview must name the persisted route team")
	}
	target := digSlice(options.body, "candidates")[0].(map[string]any)
	targetID := int(target["staff_id"].(float64))

	// A manual change needs a reason and the current version.
	operator.must("POST", "/api/v1/assignment/tasks/"+secondTask+"/owner", map[string]any{"staff_id": targetID}, http.StatusBadRequest)
	operator.must("POST", "/api/v1/assignment/tasks/"+secondTask+"/owner", map[string]any{
		"staff_id": targetID, "reason": "cover the ward while the engineer is on another call", "expected_version": 999,
	}, http.StatusConflict)

	assigned := operator.must("POST", "/api/v1/assignment/tasks/"+secondTask+"/owner", map[string]any{
		"staff_id": targetID, "reason": "cover the ward while the engineer is on another call",
	}, http.StatusOK)
	if name := digString(assigned.body, "ticket", "tasks", "0", "owner_name"); name == "" {
		t.Fatalf("the manual owner must be visible: %s", truncate(assigned.raw))
	}
	audit := operator.must("GET", "/api/v1/operator/tickets/"+secondRef, nil, http.StatusOK)
	var sawManual bool
	for _, raw := range digSlice(audit.body, "ticket", "events") {
		if event, ok := raw.(map[string]any); ok && event["event_type"] == "OWNER_CHANGED" {
			sawManual = true
		}
	}
	if !sawManual {
		t.Fatal("a manual owner change must be audited on the request")
	}

	// A candidate who cannot take the task is refused with the eligibility reason.
	excluded := digSlice(options.body, "excluded")
	if len(excluded) > 0 {
		entry := excluded[0].(map[string]any)
		refused := operator.do("POST", "/api/v1/assignment/tasks/"+secondTask+"/owner", map[string]any{
			"staff_id": int(entry["staff_id"].(float64)), "reason": "testing the exclusion path",
		})
		if refused.status != http.StatusConflict {
			t.Fatalf("an excluded candidate must be refused, got %d", refused.status)
		}
	}

	// ---- notes and corrections ------------------------------------------------------------------
	operator.must("POST", "/api/v1/operator/tickets/"+secondRef+"/notes", map[string]any{"body": ""}, http.StatusBadRequest)
	noted := operator.must("POST", "/api/v1/operator/tickets/"+secondRef+"/notes", map[string]any{
		"body": "Caller confirmed the room from the door plate.",
	}, http.StatusOK)
	var sawNote bool
	for _, raw := range digSlice(noted.body, "ticket", "events") {
		if event, ok := raw.(map[string]any); ok && event["event_type"] == "STAFF_NOTE" {
			sawNote = true
		}
	}
	if !sawNote {
		t.Fatal("a desk note must appear in the request history")
	}

	operator.must("POST", "/api/v1/operator/tickets/"+firstRef+"/tasks/"+firstTask+"/correction", map[string]any{
		"request_summary": "Deliver three towels", "reason": "",
	}, http.StatusBadRequest)
	corrected := operator.must("POST", "/api/v1/operator/tickets/"+firstRef+"/tasks/"+firstTask+"/correction", map[string]any{
		"request_summary": "Deliver three towels", "reason": "caller said three after the count question",
		"items": []map[string]any{{"name": "Towel", "quantity": 3, "unit": "piece"}},
	}, http.StatusOK)
	if summary := digString(corrected.body, "ticket", "tasks", "0", "summary"); summary != "Deliver three towels" {
		t.Fatalf("the correction must be visible: %s", truncate(corrected.raw))
	}
	if quantity := digFloat(corrected.body, "ticket", "tasks", "0", "items", "0", "quantity"); quantity != 3 {
		t.Fatalf("want the corrected quantity, got %v", quantity)
	}
	// The caller's original wording stays untouched.
	original := caller.must("GET", "/api/v1/intake/tickets/"+firstRef, nil, http.StatusOK)
	if transcript := digString(original.body, "ticket", "transcript"); transcript != "2 towels and the AC is not cooling" {
		t.Fatalf("a correction must never rewrite the source transcript, got %q", transcript)
	}

	// ---- persisted routing change is consumed by dispatch ----------------------------------------
	teams := admin.must("GET", "/api/v1/admin/assignment/teams", nil, http.StatusOK)
	var linenTeamID, engineeringTeamID int
	for _, raw := range digSlice(teams.body, "teams") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch entry["label"] {
		case "Synthetic Linen Team":
			linenTeamID = int(entry["team_id"].(float64))
		case "Synthetic Engineering Team":
			engineeringTeamID = int(entry["team_id"].(float64))
		}
	}
	if linenTeamID == 0 || engineeringTeamID == 0 {
		t.Fatal("the seeded site must expose its teams")
	}

	routes := admin.must("GET", "/api/v1/admin/catalog/routes", nil, http.StatusOK)
	var acServiceID string
	var acVersion float64
	for _, raw := range digSlice(routes.body, "services") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if entry["service_code"] == "ENG_AC_REPAIR" {
			acServiceID = entry["service_id"].(string)
			acVersion = entry["version"].(float64)
		}
	}
	if acServiceID == "" {
		t.Fatal("the AC service must be listed with its routing")
	}

	// A team that does not hold the skill is refused.
	admin.must("PUT", "/api/v1/admin/catalog/"+acServiceID+"/routing", map[string]any{
		"team_id": linenTeamID, "required_skill": "ROOM_CLEANING",
	}, http.StatusConflict)

	rerouted := admin.must("PUT", "/api/v1/admin/catalog/"+acServiceID+"/routing", map[string]any{
		"team_id": linenTeamID, "required_skill": "LINEN_HANDLING", "expected_version": int(acVersion),
	}, http.StatusOK)
	if label := digString(rerouted.body, "service", "team_label"); label != "Synthetic Linen Team" {
		t.Fatalf("the route must be persisted, got %q", label)
	}

	// The next AC request follows the new mapping, and the caller still reads the honest outcome.
	afterRouting := commitRequest(t, caller, "the AC is not cooling in my room")
	if team := digString(afterRouting.body, "tickets", "0", "team_label"); team != "Synthetic Linen Team" {
		t.Fatalf("dispatch must consume the persisted route, got %q", team)
	}

	// Put the original routing back so the demo stays coherent.
	admin.must("PUT", "/api/v1/admin/catalog/"+acServiceID+"/routing", map[string]any{
		"team_id": engineeringTeamID, "required_skill": "HVAC",
	}, http.StatusOK)

	// ---- finish the compound request and read the final aggregate -------------------------------
	resolveTask(t, operator, secondTask)
	final := caller.must("GET", "/api/v1/intake/tickets/"+firstRef, nil, http.StatusOK)
	if state := digString(final.body, "ticket", "compound", "state"); state != "COMPLETED" {
		t.Fatalf("both service tasks finished must read COMPLETED, got %s", state)
	}

	// The unassigned retry resolved earlier, so the desk view should show no open work for it.
	deskList := operator.must("GET", "/api/v1/operator/tickets?attention=unassigned&limit=50", nil, http.StatusOK)
	for _, raw := range digSlice(deskList.body, "tickets") {
		if entry, ok := raw.(map[string]any); ok && entry["public_ref"] == unassignedRef {
			t.Fatal("an assigned request must leave the unassigned attention filter")
		}
	}
}

// ---- helpers ---------------------------------------------------------------------------------

func requireTestDatabase(t *testing.T) string {
	t.Helper()
	url := testDatabaseURL()
	if url == "" {
		t.Skip("DATABASE_URL_TEST is not set: integration checks need an isolated migrated database")
	}
	return url
}

func roleClients(t *testing.T, admin *client, base string) (*client, *client, *client) {
	t.Helper()
	operator := &client{t: t, base: base, client: admin.client}
	caller := &client{t: t, base: base, client: admin.client}
	adminSession := admin.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "ADMIN"}, http.StatusCreated)
	admin.token = digString(adminSession.body, "token")
	operatorSession := operator.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "OPERATOR"}, http.StatusCreated)
	operator.token = digString(operatorSession.body, "token")
	return admin, operator, caller
}

func locationID(t *testing.T, staff *client, code string) string {
	t.Helper()
	locations := staff.must("GET", "/api/v1/admin/locations", nil, http.StatusOK)
	for _, raw := range digSlice(locations.body, "locations") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if entry["code"] == code {
			return entry["location_id"].(string)
		}
	}
	t.Fatalf("the seeded site must contain %s", code)
	return ""
}

// commitRequest runs one caller request through draft, answer and commit.
func commitRequest(t *testing.T, caller *client, transcript string) response {
	t.Helper()
	draft := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": transcript,
	}, http.StatusCreated)
	current := draft
	for attempt := 0; attempt < 4; attempt++ {
		question := dig(current.body, "draft", "next_question")
		if question == nil {
			break
		}
		entry, ok := question.(map[string]any)
		if !ok {
			break
		}
		field := entry["field"].(string)
		answer := "2"
		if field == "location" {
			answer = "203"
		}
		current = caller.must("POST", "/api/v1/intake/drafts/"+digString(current.body, "draft", "draft_id")+"/answers", map[string]any{
			"expected_revision": int(digFloat(current.body, "draft", "revision")),
			"task_key":          entry["task_key"],
			"field":             field,
			"path":              entry["path"],
			"answer_text":       answer,
		}, http.StatusOK)
	}
	draftID := digString(current.body, "draft", "draft_id")
	revision := int(digFloat(current.body, "draft", "revision"))
	if allowed := dig(current.body, "draft", "commit_allowed"); allowed != true {
		t.Fatalf("the request should be ready to save: %s", truncate(current.raw))
	}
	return caller.must("POST", "/api/v1/intake/drafts/"+draftID+"/commit", map[string]any{
		"expected_revision": revision, "idempotency_key": newKey(t),
	}, http.StatusCreated)
}

// resetOperations clears request, draft, session and notice rows for the synthetic site. Identities,
// catalog, teams and routes are left in place: this gate changes routing deliberately.
func resetOperations(t *testing.T, st *store.Store) {
	t.Helper()
	if _, err := st.DB().Exec(`
		TRUNCATE tickets, ticket_tasks, ticket_task_items, ticket_task_assignments, assignment_audit_events,
		         ticket_events, ticket_staff_notes, staff_notifications, delivery_outbox, intake_idempotency,
		         intake_draft_revisions, intake_drafts, intake_sessions, qr_bindings, staff_sessions CASCADE`); err != nil {
		t.Fatalf("reset operations: %v", err)
	}
}

// resolveTask drives the runner lifecycle for one task through its assigned owner. A runner works their
// queue in order, so any earlier task of that runner is resolved first.
func resolveTask(t *testing.T, operator *client, taskID string) {
	t.Helper()
	demo := operator.must("GET", "/api/v1/demo", nil, http.StatusOK)
	detail := operator.must("GET", "/api/v1/operator/tickets?limit=200", nil, http.StatusOK)

	var ownerName string
	for _, raw := range digSlice(detail.body, "tickets") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		for _, taskRaw := range digSlice(entry, "tasks") {
			task, ok := taskRaw.(map[string]any)
			if !ok {
				continue
			}
			if task["task_id"] == taskID {
				if name, ok := task["owner_name"].(string); ok {
					ownerName = name
				}
			}
		}
	}
	if ownerName == "" {
		options := operator.must("GET", "/api/v1/assignment/tasks/"+taskID+"/candidates", nil, http.StatusOK)
		candidates := digSlice(options.body, "candidates")
		if len(candidates) == 0 {
			t.Fatalf("no candidate can take task %s", taskID)
		}
		target := int(candidates[0].(map[string]any)["staff_id"].(float64))
		operator.must("POST", "/api/v1/assignment/tasks/"+taskID+"/owner", map[string]any{
			"staff_id": target, "reason": "integration assignment",
		}, http.StatusOK)
		for _, raw := range digSlice(demo.body, "runners") {
			entry := raw.(map[string]any)
			if int(entry["staff_id"].(float64)) == target {
				ownerName = entry["name"].(string)
			}
		}
	}

	runnerID := 0
	for _, raw := range digSlice(demo.body, "runners") {
		entry := raw.(map[string]any)
		if entry["name"] == ownerName {
			runnerID = int(entry["staff_id"].(float64))
		}
	}
	if runnerID == 0 {
		t.Fatalf("owner %q must be a seeded runner", ownerName)
	}
	runner := &client{t: t, base: operator.base, client: operator.client}
	session := runner.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "RUNNER", "runner_staff_id": runnerID}, http.StatusCreated)
	runner.token = digString(session.body, "token")

	for attempt := 0; attempt < 10; attempt++ {
		tasks := runner.must("GET", "/api/v1/runner/tasks", nil, http.StatusOK)
		head := ""
		for _, raw := range digSlice(tasks.body, "tasks") {
			task := raw.(map[string]any)
			if task["can_start"] == true {
				head = task["task_id"].(string)
				break
			}
		}
		if head == "" {
			break
		}
		runner.must("POST", "/api/v1/runner/tasks/"+head+"/actions/start", map[string]any{}, http.StatusOK)
		reason := "synthetic completion"
		if head == taskID {
			reason = fmt.Sprintf("synthetic completion %s", time.Now().Format("15:04:05"))
		}
		runner.must("POST", "/api/v1/runner/tasks/"+head+"/actions/resolve", map[string]any{"reason": reason}, http.StatusOK)
		if head == taskID {
			return
		}
	}
	t.Fatalf("task %s was never reached in the runner queue", taskID)
}
