package httpapi_test

// Integration coverage for gate M1 against a private database. The suite is skipped unless
// DATABASE_URL_TEST points at an isolated database that already has this build's migrations applied:
//
//	docker exec -i deskfirework_postgres_local createdb -U deskfirework deskfirework_test
//	scripts/Invoke-Migrations.ps1 -Database deskfirework_test
//	$env:DATABASE_URL_TEST='postgres://deskfirework:deskfirework_local_only@127.0.0.1:25432/deskfirework_test?sslmode=disable'
//	go test ./internal/httpapi/...
//
// It never touches the demo database, another site's data or the incumbent stack.

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/httpapi"
	"localhost/deskfirework/internal/store"
)

type client struct {
	t      *testing.T
	base   string
	token  string
	client *http.Client
}

type response struct {
	status int
	body   map[string]any
	raw    []byte
}

func (c *client) do(method, path string, payload any) response {
	c.t.Helper()
	var body *bytes.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			c.t.Fatalf("marshal: %v", err)
		}
		body = bytes.NewReader(encoded)
	} else {
		body = bytes.NewReader(nil)
	}
	request, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatalf("request: %v", err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.client.Do(request)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw := new(bytes.Buffer)
	if _, err := raw.ReadFrom(resp.Body); err != nil {
		c.t.Fatalf("read body: %v", err)
	}
	out := response{status: resp.StatusCode, raw: raw.Bytes()}
	if len(out.raw) > 0 {
		_ = json.Unmarshal(out.raw, &out.body)
	}
	return out
}

func (c *client) must(method, path string, payload any, want int) response {
	c.t.Helper()
	resp := c.do(method, path, payload)
	if resp.status != want {
		c.t.Fatalf("%s %s: want %d, got %d (%s)", method, path, want, resp.status, truncate(resp.raw))
	}
	return resp
}

// newKey returns a client-side idempotency key in the UUID shape the stored columns require.
func newKey(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		t.Fatalf("random key: %v", err)
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw)
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32])
}

// httpClientOf exposes the shared HTTP client for a second client in the same test.
func httpClientOf(c *client) *http.Client { return c.client }

func truncate(raw []byte) string {
	if len(raw) > 300 {
		return string(raw[:300])
	}
	return string(raw)
}

func dig(body map[string]any, path ...string) any {
	var current any = body
	for _, key := range path {
		switch typed := current.(type) {
		case map[string]any:
			current = typed[key]
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(typed) {
				return nil
			}
			current = typed[index]
		default:
			return nil
		}
	}
	return current
}

func digString(body map[string]any, path ...string) string {
	if value, ok := dig(body, path...).(string); ok {
		return value
	}
	return ""
}

func digFloat(body map[string]any, path ...string) float64 {
	if value, ok := dig(body, path...).(float64); ok {
		return value
	}
	return 0
}

func digSlice(body map[string]any, path ...string) []any {
	if value, ok := dig(body, path...).([]any); ok {
		return value
	}
	return nil
}

func TestGateM1EndToEnd(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("DATABASE_URL_TEST is not set: integration checks need an isolated migrated database")
	}

	st, err := store.Open(databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer st.Close()

	cfg := config.Config{
		ListenAddr:        "127.0.0.1:0",
		DatabaseURL:       databaseURL,
		DemoMode:          true,
		SyntheticSiteCode: "p4-synthetic-demo",
		BrowserDist:       "testdata/missing",
		MediaDir:          "testdata/media",
		BrowserBaseURL:    "http://127.0.0.1",
	}
	// The roster heartbeat window is 120 seconds, so a demo run refreshes presence exactly as an
	// operator would (fixtures/README.md step 3). Operational rows are cleared first so this gate's
	// assertions do not depend on another test having run.
	resetOperations(t, st)
	if err := st.RefreshPresence(context.Background(), "p4-synthetic-demo"); err != nil {
		t.Fatalf("refresh presence: %v", err)
	}

	server := httptest.NewServer(httpapi.New(cfg, st, "integration"))
	defer server.Close()

	httpClient := &http.Client{Timeout: 20 * time.Second}
	admin := &client{t: t, base: server.URL, client: httpClient}
	operator := &client{t: t, base: server.URL, client: httpClient}
	runnerA := &client{t: t, base: server.URL, client: httpClient}
	caller203 := &client{t: t, base: server.URL, client: httpClient}
	caller204 := &client{t: t, base: server.URL, client: httpClient}

	// ---- guarded demo entry ------------------------------------------------------------------
	demo := admin.must("GET", "/api/v1/demo", nil, http.StatusOK)
	if demo.body["synthetic_only"] != true {
		t.Fatal("demo entry must be labelled synthetic")
	}
	if got := digFloat(demo.body, "site", "services"); got == 0 {
		t.Fatal("the seeded site must expose its catalog services")
	}

	// ---- role sessions ------------------------------------------------------------------------
	adminSession := admin.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "ADMIN"}, http.StatusCreated)
	admin.token = digString(adminSession.body, "token")
	if admin.token == "" {
		t.Fatal("admin role session must return a token")
	}
	operatorSession := operator.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "OPERATOR"}, http.StatusCreated)
	operator.token = digString(operatorSession.body, "token")

	// A runner session needs an explicit runner identity from the seeded roster.
	runners, _ := dig(demo.body, "runners").([]any)
	if len(runners) == 0 {
		t.Fatal("the seeded site must expose runner identities")
	}
	runnerIDFor := func(name string) int {
		for _, raw := range runners {
			entry, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			if name == "" || entry["name"] == name {
				return int(entry["staff_id"].(float64))
			}
		}
		return 0
	}
	firstRunnerID := runnerIDFor("")

	// Capability separation: an operator may not issue QR codes.
	locations := admin.must("GET", "/api/v1/admin/locations", nil, http.StatusOK)
	locationList := digSlice(locations.body, "locations")
	var room203ID, room204ID, deskID string
	for _, raw := range locationList {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch entry["code"] {
		case "ROOM-203":
			room203ID = entry["location_id"].(string)
		case "ROOM-204":
			room204ID = entry["location_id"].(string)
		case "GENERAL_DESK":
			deskID = entry["location_id"].(string)
		}
	}
	if room203ID == "" || room204ID == "" || deskID == "" {
		t.Fatal("the seeded site must contain Room 203, Room 204 and the General Desk service point")
	}
	operator.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203ID}, http.StatusForbidden)

	// ---- QR issue, exchange and revocation ----------------------------------------------------
	qr203 := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203ID, "label": "Room 203 integration"}, http.StatusCreated)
	token203 := digString(qr203.body, "qr_token")
	qr204 := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room204ID}, http.StatusCreated)
	token204 := digString(qr204.body, "qr_token")
	deskQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": deskID}, http.StatusCreated)
	deskToken := digString(deskQR.body, "qr_token")

	callerSession := caller203.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": token203}, http.StatusCreated)
	caller203.token = digString(callerSession.body, "session_token")
	if digString(callerSession.body, "session", "location_id") != room203ID {
		t.Fatal("the caller session must resolve the scanned room")
	}
	if dig(callerSession.body, "session", "requires_room_selection") == true {
		t.Fatal("a room QR must not require room selection")
	}
	callerB := caller204.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": token204}, http.StatusCreated)
	caller204.token = digString(callerB.body, "session_token")

	// An invalid token is rejected, and a revoked binding stops new sessions.
	caller203.do("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": "not-a-real-token"})
	if resp := caller203.do("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": "not-a-real-token"}); resp.status != http.StatusNotFound {
		t.Fatalf("an unknown QR token must not open a session, got %d", resp.status)
	}

	// ---- F2 fixed-room typed request: one quantity question then commit -----------------------
	draft := caller203.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel":    "QR_TEXT",
		"transcript": "Please bring towels",
	}, http.StatusCreated)
	draftID := digString(draft.body, "draft", "draft_id")
	if got := digString(draft.body, "draft", "readiness"); got != "NEEDS_CLARIFICATION" {
		t.Fatalf("want NEEDS_CLARIFICATION, got %s", got)
	}
	if got := digString(draft.body, "draft", "next_question", "fallback"); got != "How many towel should we bring?" {
		t.Fatalf("unexpected question: %q", got)
	}
	if got := digFloat(draft.body, "draft", "revision"); got != 1 {
		t.Fatalf("want revision 1, got %v", got)
	}

	// A stale revision is refused.
	caller203.must("POST", "/api/v1/intake/drafts/"+draftID+"/answers", map[string]any{
		"expected_revision": 5, "task_key": "t1", "field": "quantity", "answer_text": "2", "path": "items[0].quantity",
	}, http.StatusConflict)

	answered := caller203.must("POST", "/api/v1/intake/drafts/"+draftID+"/answers", map[string]any{
		"expected_revision": 1, "task_key": "t1", "field": "quantity", "answer_text": "2", "path": "items[0].quantity",
	}, http.StatusOK)
	if got := digString(answered.body, "draft", "readiness"); got != "READY_TO_COMMIT" {
		t.Fatalf("fixed-room typed request must be ready to commit, got %s", got)
	}
	tasksRaw, _ := dig(answered.body, "draft", "tasks").([]any)
	if len(tasksRaw) != 1 {
		t.Fatalf("want one task, got %d", len(tasksRaw))
	}
	itemList, _ := tasksRaw[0].(map[string]any)["items"].([]any)
	if len(itemList) != 1 {
		t.Fatalf("want one item, got %d", len(itemList))
	}
	if quantity := itemList[0].(map[string]any)["quantity"].(float64); quantity != 2 {
		t.Fatalf("want quantity 2, got %v", quantity)
	}
	if unit := itemList[0].(map[string]any)["unit"].(string); unit != "piece" {
		t.Fatalf("the catalog must supply the count unit, got %q", unit)
	}

	idempotencyKey := newKey(t)
	committed := caller203.must("POST", "/api/v1/intake/drafts/"+draftID+"/commit", map[string]any{
		"expected_revision": 2, "idempotency_key": idempotencyKey,
	}, http.StatusCreated)
	publicRef := digString(committed.body, "tickets", "0", "public_ref")
	if publicRef == "" {
		t.Fatalf("commit must return a durable receipt: %s", truncate(committed.raw))
	}
	if number := digFloat(committed.body, "tickets", "0", "request_number"); number < 1001 {
		t.Fatalf("request numbers start at 1001, got %v", number)
	}

	// The same key returns the same receipt; the same key with different facts is a conflict.
	replay := caller203.must("POST", "/api/v1/intake/drafts/"+draftID+"/commit", map[string]any{
		"expected_revision": 2, "idempotency_key": idempotencyKey,
	}, http.StatusOK)
	if replay.body["replayed"] != true || digString(replay.body, "tickets", "0", "public_ref") != publicRef {
		t.Fatal("a retry must reconcile to the original receipt")
	}
	submission := caller203.must("GET", "/api/v1/intake/submissions/"+idempotencyKey, nil, http.StatusOK)
	if digString(submission.body, "tickets", "0", "public_ref") != publicRef {
		t.Fatal("an uncertain save must be recoverable by its key")
	}

	// ---- caller tracking is scoped to the owning session --------------------------------------
	listing := caller203.must("GET", "/api/v1/intake/tickets", nil, http.StatusOK)
	if total := digFloat(listing.body, "total"); total != 1 {
		t.Fatalf("the owning session must see exactly its own request, got %v", total)
	}
	caller203.must("GET", "/api/v1/intake/tickets/"+publicRef, nil, http.StatusOK)
	caller204.must("GET", "/api/v1/intake/tickets/"+publicRef, nil, http.StatusNotFound)

	// ---- dispatch and the runner lifecycle ----------------------------------------------------
	// The owner is whoever the policy ranked first, so the winning session is created from the receipt.
	ownerName := digString(committed.body, "tickets", "0", "owner_name")
	if ownerName == "" {
		t.Fatalf("an eligible runner must be assigned automatically: %s", truncate(committed.raw))
	}
	ownerID := runnerIDFor(ownerName)
	if ownerID == 0 {
		t.Fatalf("the assigned owner %q must be one of the seeded runners", ownerName)
	}
	ownerSession := runnerA.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "RUNNER", "runner_staff_id": ownerID}, http.StatusCreated)
	runnerA.token = digString(ownerSession.body, "token")

	runnerTasks := runnerA.must("GET", "/api/v1/runner/tasks", nil, http.StatusOK)
	tasksList := digSlice(runnerTasks.body, "tasks")
	if len(tasksList) != 1 {
		t.Fatalf("the assigned runner must own exactly one task, got %d", len(tasksList))
	}
	first, _ := tasksList[0].(map[string]any)
	taskID := first["task_id"].(string)
	if first["can_start"] != true {
		t.Fatal("the queue head must be startable")
	}
	if first["assignment_state"] != "ASSIGNED" {
		t.Fatalf("want ASSIGNED, got %v", first["assignment_state"])
	}

	// A different runner cannot act on work they do not own.
	otherRunner := &client{t: t, base: server.URL, client: httpClient}
	otherSession := otherRunner.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "RUNNER", "runner_staff_id": firstRunnerID}, http.StatusCreated)
	otherRunner.token = digString(otherSession.body, "token")
	otherRunner.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/start", map[string]any{}, http.StatusNotFound)

	// Resolve before starting is refused.
	runnerA.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/resolve", map[string]any{"reason": "done"}, http.StatusConflict)

	started := runnerA.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/start", map[string]any{}, http.StatusOK)
	startedTasks := digSlice(started.body, "tasks")
	if state := startedTasks[0].(map[string]any)["assignment_state"].(string); state != "IN_PROGRESS" {
		t.Fatalf("want IN_PROGRESS after start, got %s", state)
	}

	// A second start on the same task is refused, and a resolve needs a note.
	runnerA.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/start", map[string]any{}, http.StatusConflict)
	runnerA.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/resolve", map[string]any{}, http.StatusBadRequest)

	resolved := runnerA.must("POST", "/api/v1/runner/tasks/"+taskID+"/actions/resolve", map[string]any{"reason": "Delivered two towels"}, http.StatusOK)
	if len(digSlice(resolved.body, "tasks")) != 0 {
		t.Fatal("a resolved task leaves the runner queue")
	}

	// The caller sees the real outcome, derived from persisted events.
	after := caller203.must("GET", "/api/v1/intake/tickets/"+publicRef, nil, http.StatusOK)
	if got := digString(after.body, "ticket", "status"); got != "COMPLETED" {
		t.Fatalf("want the parent completed once its only task resolved, got %s", got)
	}

	// ---- General Desk: registered room, recap confirmation, corrected save --------------------
	deskSession := caller204.do("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": deskToken})
	if deskSession.status != http.StatusCreated {
		t.Fatalf("desk QR must open a session, got %d", deskSession.status)
	}
	deskCaller := &client{t: t, base: server.URL, client: httpClient, token: digString(deskSession.body, "session_token")}
	if dig(deskSession.body, "session", "requires_room_selection") != true {
		t.Fatal("the General Desk entry must require a registered delivery room")
	}

	deskDraft := deskCaller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "Towels",
	}, http.StatusCreated)
	deskDraftID := digString(deskDraft.body, "draft", "draft_id")
	if got := digString(deskDraft.body, "draft", "next_question", "field"); got == "" {
		t.Fatalf("the desk draft must ask for its first missing fact: %s", truncate(deskDraft.raw))
	}
	// Quantity is asked before the room.
	if got := digString(deskDraft.body, "draft", "next_question", "copy_key"); got != "ask.quantity" {
		t.Fatalf("quantity must be asked before the room, got %q", got)
	}
	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/answers", map[string]any{
		"expected_revision": 1, "task_key": "t1", "field": "quantity", "answer_text": "2", "path": "items[0].quantity",
	}, http.StatusOK)

	// A floor code and an unknown room are both refused; 203 resolves.
	afterQuantity := deskCaller.must("GET", "/api/v1/intake/drafts/"+deskDraftID, nil, http.StatusOK)
	if got := digString(afterQuantity.body, "draft", "next_question", "copy_key"); got != "ask.room" {
		t.Fatalf("want the registered-room question, got %q", got)
	}
	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/answers", map[string]any{
		"expected_revision": 2, "task_key": "t1", "field": "location", "answer_text": "demo main floor 2",
	}, http.StatusBadRequest)
	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/answers", map[string]any{
		"expected_revision": 2, "task_key": "t1", "field": "location", "answer_text": "999",
	}, http.StatusBadRequest)

	/* GENERAL DESK CORRECTED SAVE CONTINUES BELOW */
	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/answers", map[string]any{
		"expected_revision": 2, "task_key": "t1", "field": "location", "answer_text": "203",
	}, http.StatusOK)
	ready := deskCaller.must("GET", "/api/v1/intake/drafts/"+deskDraftID, nil, http.StatusOK)
	if got := digString(ready.body, "draft", "readiness"); got != "READY_TO_CONFIRM" {
		t.Fatalf("want READY_TO_CONFIRM before the recap is confirmed, got %s", got)
	}
	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/commit", map[string]any{
		"expected_revision": 3, "idempotency_key": newKey(t),
	}, http.StatusConflict)

	deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/confirm", map[string]any{"expected_revision": 3}, http.StatusOK)
	// Confirmation records the approved revision; it does not create a new one.
	deskCommit := deskCaller.must("POST", "/api/v1/intake/drafts/"+deskDraftID+"/commit", map[string]any{
		"expected_revision": 3, "idempotency_key": newKey(t),
	}, http.StatusCreated)
	if label := digString(deskCommit.body, "tickets", "0", "location"); label == "" {
		t.Fatalf("the saved request must carry the confirmed room: %s", truncate(deskCommit.raw))
	}

	// ---- manual intake: review then confirm ----------------------------------------------------
	manual := operator.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "DESK_TYPING", "transcript": "2 towels", "location_id": room203ID,
	}, http.StatusCreated)
	manualID := digString(manual.body, "draft", "draft_id")
	if got := digString(manual.body, "draft", "readiness"); got != "NEEDS_REVIEW" {
		t.Fatalf("manual intake must wait for review, got %s", got)
	}
	operator.must("POST", "/api/v1/intake/drafts/"+manualID+"/answers", map[string]any{
		"expected_revision": 1, "task_key": "t1", "field": "quantity", "answer_text": "two", "path": "items[0].quantity",
	}, http.StatusOK)
	operator.must("POST", "/api/v1/intake/drafts/"+manualID+"/confirm", map[string]any{"expected_revision": 2}, http.StatusOK)
	manualCommit := operator.must("POST", "/api/v1/intake/drafts/"+manualID+"/commit", map[string]any{
		"expected_revision": 2, "idempotency_key": newKey(t),
	}, http.StatusCreated)
	manualRef := digString(manualCommit.body, "tickets", "0", "public_ref")

	// ---- desk views, urgent escalation and the shared bell -------------------------------------
	deskTickets := operator.must("GET", "/api/v1/operator/tickets?limit=50", nil, http.StatusOK)
	if len(digSlice(deskTickets.body, "tickets")) < 2 {
		t.Fatal("the desk list must show the saved requests")
	}
	operator.must("GET", "/api/v1/operator/tickets/"+manualRef, nil, http.StatusOK)
	dashboard := operator.must("GET", "/api/v1/operator/dashboard", nil, http.StatusOK)
	if digFloat(dashboard.body, "counts", "total") < 2 {
		t.Fatal("the dashboard must count the persisted requests")
	}

	// A finished request cannot be raised; an open one gains exactly one saved audit and notice.
	caller203.must("POST", "/api/v1/intake/tickets/"+publicRef+"/urgent", map[string]any{}, http.StatusConflict)

	openDraft := caller203.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "Please bring 1 blanket",
	}, http.StatusCreated)
	openDraftID := digString(openDraft.body, "draft", "draft_id")
	openRevision := int(digFloat(openDraft.body, "draft", "revision"))
	openCommit := caller203.must("POST", "/api/v1/intake/drafts/"+openDraftID+"/commit", map[string]any{
		"expected_revision": openRevision, "idempotency_key": newKey(t),
	}, http.StatusCreated)
	openRef := digString(openCommit.body, "tickets", "0", "public_ref")
	urgent := caller203.must("POST", "/api/v1/intake/tickets/"+openRef+"/urgent", map[string]any{}, http.StatusOK)
	if got := digString(urgent.body, "ticket", "urgency"); got != "URGENT" {
		t.Fatalf("an open routine request must become urgent, got %s", got)
	}
	urgentAgain := caller203.must("POST", "/api/v1/intake/tickets/"+openRef+"/urgent", map[string]any{}, http.StatusOK)
	if got := digString(urgentAgain.body, "ticket", "urgency"); got != "URGENT" {
		t.Fatalf("a repeated urgent call must stay idempotent, got %s", got)
	}
	caller204.must("POST", "/api/v1/intake/tickets/"+openRef+"/urgent", map[string]any{}, http.StatusNotFound)

	notifications := operator.must("GET", "/api/v1/runner/notifications", nil, http.StatusOK)
	noticeList := digSlice(notifications.body, "notifications")
	if len(noticeList) == 0 {
		t.Fatal("the desk must receive in-app notices")
	}
	if digFloat(notifications.body, "unread") == 0 {
		t.Fatal("the bell must report unread notices")
	}
	firstNotice := noticeList[0].(map[string]any)["id"].(string)
	if resp := operator.must("POST", "/api/v1/runner/notifications/"+firstNotice+"/read", map[string]any{}, http.StatusOK); digFloat(resp.body, "unread") >= digFloat(notifications.body, "unread") {
		t.Fatal("marking a notice read must lower the unread count")
	}

	// ---- unknown content stays unresolved ------------------------------------------------------
	unknown := caller203.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "please send a unicorn to the roof",
	}, http.StatusCreated)
	if got := digString(unknown.body, "draft", "readiness"); got != "NO_ACTION" {
		t.Fatalf("unresolved content must not be treated as a request, got %s", got)
	}
	if tasks := digSlice(unknown.body, "draft", "tasks"); len(tasks) != 0 {
		t.Fatalf("no task may be invented, got %d", len(tasks))
	}

	// ---- revocation ends access ----------------------------------------------------------------
	bindingID := digString(qr204.body, "binding", "id")
	admin.must("POST", "/api/v1/admin/qr-bindings/"+bindingID+"/revoke", map[string]any{"reason": "integration test cleanup"}, http.StatusOK)
	admin.must("POST", "/api/v1/admin/qr-bindings/"+bindingID+"/revoke", map[string]any{"reason": "retry"}, http.StatusOK)
	if resp := caller203.do("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": token204}); resp.status != http.StatusNotFound {
		t.Fatalf("a revoked binding must not open a session, got %d", resp.status)
	}

	// ---- staff session lifecycle --------------------------------------------------------------
	admin.must("DELETE", "/api/v1/staff/sessions/current", nil, http.StatusNoContent)
	if resp := admin.do("GET", "/api/v1/staff/sessions/current", nil); resp.status != http.StatusUnauthorized {
		t.Fatalf("a revoked staff session must not authenticate, got %d", resp.status)
	}

	// ---- staff credential login ---------------------------------------------------------------
	// The local credential file is ignored and generated per seed run, so the check is opt-in.
	if credentialsPath := os.Getenv("DESKFIREWORK_TEST_CREDENTIALS"); credentialsPath != "" {
		credentialsRaw, err := os.ReadFile(credentialsPath)
		if err != nil {
			t.Fatalf("read generated credentials: %v", err)
		}
		var credentials struct {
			Accounts []struct {
				Role     string `json:"role"`
				Username string `json:"username"`
				Password string `json:"password"`
			} `json:"accounts"`
		}
		if err := json.Unmarshal(credentialsRaw, &credentials); err != nil {
			t.Fatalf("parse generated credentials: %v", err)
		}
		var account struct {
			Role     string `json:"role"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		found := false
		for _, entry := range credentials.Accounts {
			if entry.Role == "OPERATOR" {
				account.Role, account.Username, account.Password = entry.Role, entry.Username, entry.Password
				found = true
				break
			}
		}
		if !found {
			t.Fatal("the generated credential file must contain an operator identity")
		}
		login := &client{t: t, base: server.URL, client: httpClient}
		resp := login.must("POST", "/api/v1/staff/sessions", map[string]any{
			"username": account.Username, "password": account.Password,
		}, http.StatusCreated)
		if got := digString(resp.body, "principal", "role"); got != "OPERATOR" {
			t.Fatalf("want the operator principal, got %q", got)
		}
		login.must("POST", "/api/v1/staff/sessions", map[string]any{
			"username": account.Username, "password": "wrong-password",
		}, http.StatusUnauthorized)
	}
}
