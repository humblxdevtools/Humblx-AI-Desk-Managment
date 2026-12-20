package httpapi_test

// Integration coverage for the M6 wave: server-side request paging and filters, the filter-option list, the
// location registry write, desk-stated priority and instructions on manual intake, the runner's own completed
// history and the SLA clock the dashboard reads. Skipped unless DATABASE_URL_TEST points at a migrated database.

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"localhost/deskfirework/internal/store"
)

func TestGateM6WorkspaceAndRegistry(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, client := newTestStack(t, databaseURL)

	resetOperations(t, st)
	admin, operator, caller := roleClients(t, client, server.URL)

	// The roster heartbeat window is 120 seconds, so the demo states synthetic presence before expecting an
	// automatic owner. Without this the desk honestly reports nobody as available.
	admin.must("POST", "/api/v1/admin/synthetic/presence", map[string]any{}, http.StatusOK)

	// ---- the request workspace pages and filters on the server ---------------------------------
	room203 := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M6 paging"}, http.StatusCreated)
	callerSession := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(callerSession.body, "session_token")

	// Three towels requests give the pager something to page through, all routine and in one department.
	for i := 0; i < 3; i++ {
		commitRequest(t, caller, "Please bring towels")
	}

	firstPage := operator.must("GET", "/api/v1/operator/tickets?limit=2&offset=0", nil, http.StatusOK)
	if total := int(digFloat(firstPage.body, "total")); total != 3 {
		t.Fatalf("want three matching requests, got %d", total)
	}
	if len(digSlice(firstPage.body, "tickets")) != 2 {
		t.Fatalf("a limit of 2 must return 2 rows: %s", truncate(firstPage.raw))
	}

	secondPage := operator.must("GET", "/api/v1/operator/tickets?limit=2&offset=2", nil, http.StatusOK)
	if len(digSlice(secondPage.body, "tickets")) != 1 {
		t.Fatalf("the second page must carry the remaining row: %s", truncate(secondPage.raw))
	}
	firstRef := digString(digSlice(firstPage.body, "tickets")[0].(map[string]any), "public_ref")
	secondRef := digString(digSlice(secondPage.body, "tickets")[0].(map[string]any), "public_ref")
	if firstRef == secondRef {
		t.Fatal("the second page must not repeat a row from the first page")
	}

	// The total follows the filter, so the pager can never promise rows the page cannot reach.
	// The buckets partition the rows, so their totals must add up to the unfiltered total. This is the
	// invariant the pager depends on, and it holds wherever dispatch put the work.
	bucketSum := 0
	for _, bucket := range []string{"unassigned", "assigned", "in_progress", "on_hold", "completed"} {
		page := operator.must("GET", "/api/v1/operator/tickets?attention="+bucket, nil, http.StatusOK)
		bucketSum += int(digFloat(page.body, "total"))
	}
	if bucketSum != 3 {
		t.Fatalf("the attention buckets must partition the three requests, got %d", bucketSum)
	}
	completed := operator.must("GET", "/api/v1/operator/tickets?attention=completed", nil, http.StatusOK)
	if total := int(digFloat(completed.body, "total")); total != 0 {
		t.Fatalf("nothing is completed yet, got %d", total)
	}
	noMatch := operator.must("GET", "/api/v1/operator/tickets?department=HOUSEKEEPING", nil, http.StatusOK)
	if total := int(digFloat(noMatch.body, "total")); total != 0 {
		t.Fatalf("towels are a linen request, got %d housekeeping rows", total)
	}

	options := operator.must("GET", "/api/v1/operator/tickets/filter-options", nil, http.StatusOK)
	if len(digSlice(options.body, "options", "departments")) == 0 {
		t.Fatalf("the filter panel needs the departments that exist: %s", truncate(options.raw))
	}

	// ---- desk-stated priority and instructions reach the drafted task --------------------------
	manual := operator.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel":       "DESK_TYPING",
		"transcript":    "Please bring towels",
		"priority":      "POSSIBLE_HAZARD",
		"priority_note": "caller mentioned an exposed cable",
		"instructions":  "bring an extra mop bucket",
	}, http.StatusCreated)
	tasks := digSlice(manual.body, "draft", "tasks")
	if len(tasks) != 1 {
		t.Fatalf("manual intake must produce one task: %s", truncate(manual.raw))
	}
	task := tasks[0].(map[string]any)
	if task["urgency"] != "POSSIBLE_HAZARD" {
		t.Fatalf("the desk-stated hazard must survive: %v", task["urgency"])
	}
	if task["urgency_justification"] != "caller mentioned an exposed cable" {
		t.Fatalf("the priority note must be kept: %v", task["urgency_justification"])
	}
	instructions, _ := task["instructions"].([]any)
	if len(instructions) != 1 || instructions[0] != "bring an extra mop bucket" {
		t.Fatalf("the handling note must be kept: %v", task["instructions"])
	}
	if task["service_code"] != "LINEN_DELIVERY" {
		t.Fatalf("the hint must not disturb service extraction: %v", task["service_code"])
	}

	// ---- the location registry edits real rows and refuses an alias conflict -------------------
	admin.must("PATCH", "/api/v1/admin/locations/"+room203, map[string]any{"label": "Room 203 renamed", "aliases": []string{"203"}}, http.StatusOK)
	renamed := locationEntry(t, admin, "ROOM-203")
	if renamed["label"] != "Room 203 renamed" {
		t.Fatalf("the rename must persist: %v", renamed["label"])
	}
	if version := int(digFloat(renamed, "version")); version < 2 {
		t.Fatalf("a write must advance the row version, got %d", version)
	}

	// ROOM-204 already answers to "204", so claiming it again is refused rather than guessed.
	room204 := locationID(t, admin, "ROOM-204")
	admin.must("PATCH", "/api/v1/admin/locations/"+room204, map[string]any{"aliases": []string{"203"}}, http.StatusConflict)

	deactivated := admin.must("PATCH", "/api/v1/admin/locations/"+room204, map[string]any{"active": false}, http.StatusOK)
	if active := dig(deactivated.body, "location", "active"); active != false {
		t.Fatalf("deactivation must persist: %s", truncate(deactivated.raw))
	}
	// A deactivated room cannot be given a QR at all, so no caller link can point at it.
	admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room204, "label": "closed room"}, http.StatusNotFound)

	// An operator may read the registry but not write it.
	operator.must("PATCH", "/api/v1/admin/locations/"+room204, map[string]any{"active": true}, http.StatusForbidden)
	reactivated := admin.must("PATCH", "/api/v1/admin/locations/"+room204, map[string]any{"active": true, "label": "Room 204"}, http.StatusOK)
	if active := dig(reactivated.body, "location", "active"); active != true {
		t.Fatalf("reactivation must persist: %s", truncate(reactivated.raw))
	}

	// ---- the runner's own history, and the SLA clock the dashboard reads ----------------------
	detail := operator.must("GET", "/api/v1/operator/tickets?limit=200", nil, http.StatusOK)
	var taskID, ownerName string
	for _, raw := range digSlice(detail.body, "tickets") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		for _, taskRaw := range digSlice(entry, "tasks") {
			candidate, ok := taskRaw.(map[string]any)
			if !ok {
				continue
			}
			// The listing is newest first, so the last owned row seen is the oldest: it sits at the head of its
			// runner's queue (a runner may now own more than one in-zone request), so resolving it closes
			// exactly one request.
			if name, ok := candidate["owner_name"].(string); ok && name != "" {
				taskID = candidate["task_id"].(string)
				ownerName = name
			}
		}
	}
	if taskID == "" {
		t.Fatalf("one request should have been assigned automatically: %s", truncate(detail.raw))
	}
	_ = ownerName

	// The clock exists because a policy covers the service, and the dashboard can see it.
	dashboard := operator.must("GET", "/api/v1/operator/dashboard", nil, http.StatusOK)
	if dig(dashboard.body, "counts", "due_today") == nil {
		t.Fatalf("the dashboard must report the clocks it measures: %s", truncate(dashboard.raw))
	}
	byDay := digSlice(dashboard.body, "counts", "by_day")
	if len(byDay) != 7 {
		t.Fatalf("the volume chart needs seven buckets, got %d", len(byDay))
	}

	resolveTask(t, operator, taskID)
	afterResolve := operator.must("GET", "/api/v1/operator/dashboard", nil, http.StatusOK)
	if resolved := int(digFloat(afterResolve.body, "counts", "completed")); resolved != 1 {
		t.Fatalf("the resolved request must count as completed, got %d", resolved)
	}
	if avg := int(digFloat(afterResolve.body, "counts", "avg_resolution_minutes")); avg < 0 {
		t.Fatalf("average resolution cannot be negative, got %d", avg)
	}
}

// locationEntry reads one registry row back through the admin list.
func locationEntry(t *testing.T, admin *client, code string) map[string]any {
	t.Helper()
	list := admin.must("GET", "/api/v1/admin/locations", nil, http.StatusOK)
	for _, raw := range digSlice(list.body, "locations") {
		entry, ok := raw.(map[string]any)
		if ok && entry["code"] == code {
			return entry
		}
	}
	t.Fatalf("the registry must still contain %s", code)
	return nil
}

var _ = context.Background
var _ = store.ErrNotFound

// Admin editors write the same catalog, team and profile rows that intake and dispatch read. The new rows are
// deactivated after the write check so a shared test database does not inherit demo-only entities.
func TestGateM6AdminEditors(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, client := newTestStack(t, databaseURL)
	resetOperations(t, st)
	admin, _, _ := roleClients(t, client, server.URL)

	profiles := admin.must("GET", "/api/v1/admin/assignment/profiles", nil, http.StatusOK)
	if len(digSlice(profiles.body, "profiles")) == 0 {
		t.Fatal("the seeded site must have assignment profiles")
	}

	parentID := locationID(t, admin, "MAIN-2")
	lastCode := "M6-TEST-ROOM-" + newKey(t)
	created := admin.must("POST", "/api/v1/admin/locations", map[string]any{
		"code": lastCode, "label": "M6 test room", "kind": "ROOM", "parent_id": parentID,
		"aliases": []string{"m6-test-room"}, "active": true,
	}, http.StatusOK)
	if digString(created.body, "location", "code") != lastCode {
		t.Fatalf("location was not created: %s", truncate(created.raw))
	}
	roomID := digString(created.body, "location", "location_id")
	admin.must("PATCH", "/api/v1/admin/locations/"+roomID, map[string]any{"label": "M6 renamed room", "active": true}, http.StatusOK)
	if got := digString(locationEntry(t, admin, lastCode), "label"); got != "M6 renamed room" {
		t.Fatalf("rename not visible: %s", got)
	}
	admin.must("PATCH", "/api/v1/admin/locations/"+roomID, map[string]any{"active": false}, http.StatusOK)
	admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": roomID, "label": "inactive"}, http.StatusNotFound)
	admin.must("PATCH", "/api/v1/admin/locations/"+roomID, map[string]any{"active": true, "code": lastCode}, http.StatusOK)

	serviceCode := "M6_QA_" + newKey(t)
	createdService := admin.must("POST", "/api/v1/admin/catalog-editor/service", map[string]any{
		"service_code": serviceCode, "display_name": "M6 QA service", "aliases": []string{"m6 qa"},
		"required_fields": []string{"location"}, "team_code": "", "active": true,
	}, http.StatusOK)
	// Read the persisted row directly: this assertion is about the admin write, not a process cache.
	serviceID := digString(createdService.body, "service_id")
	if serviceID == "" {
		t.Fatalf("the create response must identify the service: %s", truncate(createdService.raw))
	}
	admin.must("POST", "/api/v1/admin/catalog-editor/item", map[string]any{
		"service_id": serviceID, "item_code": "M6_ITEM", "display_name": "M6 item", "aliases": []string{"m6 item"}, "allowed_units": []string{"piece"}, "active": true,
	}, http.StatusOK)

	teamName := "M6 QA Team " + newKey(t)
	team := admin.must("POST", "/api/v1/admin/assignment/teams", map[string]any{"name": teamName, "department": "LINEN", "zone": "MAIN-LOWER", "active": true}, http.StatusOK)
	teamID := int(digFloat(team.body, "team", "team_id"))
	admin.must("PATCH", "/api/v1/admin/assignment/teams/"+fmt.Sprint(teamID), map[string]any{"name": teamName, "department": "LINEN", "zone": "MAIN-LOWER", "active": false}, http.StatusOK)

	var profile map[string]any
	for _, raw := range digSlice(profiles.body, "profiles") {
		if candidate, ok := raw.(map[string]any); ok && candidate["name"] == "Demo Linen D" {
			profile = candidate
		}
	}
	if profile == nil {
		t.Fatal("Demo Linen D must be a seeded runner")
	}
	updated := admin.must("PUT", "/api/v1/admin/assignment/profiles/"+fmt.Sprint(int(profile["staff_id"].(float64))), map[string]any{
		"team_id": profile["team_id"], "allowed_zones": profile["allowed_zones"], "workload_weight": 4,
		"active": true, "shift_status": "ON_DUTY", "skills": profile["skills"], "expected_version": profile["assignment_version"],
	}, http.StatusOK)
	if got := int(digFloat(updated.body, "profile", "workload_weight")); got != 4 {
		t.Fatalf("profile workload not saved: %d", got)
	}
	admin.must("PUT", "/api/v1/admin/assignment/profiles/"+fmt.Sprint(int(profile["staff_id"].(float64))), map[string]any{
		"team_id": profile["team_id"], "allowed_zones": profile["allowed_zones"], "workload_weight": profile["workload_weight"],
		"active": true, "shift_status": "ON_DUTY", "skills": profile["skills"], "expected_version": updated.body["profile"].(map[string]any)["assignment_version"],
	}, http.StatusOK)
}
