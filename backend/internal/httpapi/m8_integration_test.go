package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"localhost/deskfirework/internal/store"
)

// TestAssignmentZoneAndDurableRetry covers why a towel or water request used to end up unassigned:
// the room zone is now read inside the commit transaction (so zone eligibility is real), and a waiting
// task is re-attempted by AutoRetryUnassigned once an eligible runner exists, without repeating audit or
// desk notices for an unchanged waiting outcome.
func TestAssignmentZoneAndDurableRetry(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, client := newTestStack(t, databaseURL)
	ctx := context.Background()

	resetOperations(t, st)
	admin, operator, caller := roleClients(t, client, server.URL)
	siteID := mustSiteID(t, st, ctx)

	room203 := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M8 zone and retry"}, http.StatusCreated)
	session := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(session.body, "session_token")

	// ---- stale presence: honest unassigned outcome, and the room zone reaches dispatch ----------------
	agePresence(t, st, ctx)
	stale := commitRequest(t, caller, "please bring 2 towels")
	if status := digString(stale.body, "tickets", "0", "status"); status != "UNASSIGNED" {
		t.Fatalf("stale presence must leave the towel work visibly unassigned, got %s", status)
	}
	staleTask := digString(stale.body, "tickets", "0", "task_id")
	staleRef := digString(stale.body, "tickets", "0", "public_ref")

	payload := latestAuditPayload(t, st, ctx, staleTask, "ASSIGNMENT_UNAVAILABLE")
	if zone, _ := payload["zone"].(string); zone != "MAIN-LOWER" {
		t.Fatalf("the room zone must reach dispatch inside the commit transaction, got zone %q", zone)
	}
	reasons := map[int]string{}
	if excluded, ok := payload["excluded"].([]any); ok {
		for _, raw := range excluded {
			entry, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			reasons[int(entry["staff_id"].(float64))] = entry["reason"].(string)
		}
	}
	outside := outOfZoneStaff(t, st, ctx, siteID, "LINEN_DELIVERY", "MAIN-LOWER")
	if len(outside) == 0 {
		t.Fatal("the seeded linen team must include a runner outside MAIN-LOWER")
	}
	for _, staffID := range outside {
		if reasons[staffID] != "OUTSIDE_ZONE" {
			t.Fatalf("an out-of-zone linen runner must be excluded as OUTSIDE_ZONE, staff %d got %q", staffID, reasons[staffID])
		}
	}

	auditBefore := countRows(t, st, ctx, `SELECT count(*) FROM assignment_audit_events WHERE task_id = $1 AND event_type = 'ASSIGNMENT_UNAVAILABLE'`, staleTask)
	noticesBefore := countRows(t, st, ctx, `SELECT count(*) FROM staff_notifications WHERE aggregate_id = $1 AND event_type = 'DESK_REVIEW_REQUIRED'`, staleTask)

	// ---- durable retry: an unchanged waiting outcome advances the clock only --------------------------
	ageAttemptClock(t, st, ctx, staleTask)
	if assigned, err := st.AutoRetryUnassigned(ctx, siteID, 50); err != nil || assigned != 0 {
		t.Fatalf("stale presence must not assign through retry: assigned=%d err=%v", assigned, err)
	}
	if got := countRows(t, st, ctx, `SELECT count(*) FROM assignment_audit_events WHERE task_id = $1 AND event_type = 'ASSIGNMENT_UNAVAILABLE'`, staleTask); got != auditBefore {
		t.Fatalf("an unchanged waiting outcome must not append another audit event: before=%d after=%d", auditBefore, got)
	}
	if got := countRows(t, st, ctx, `SELECT count(*) FROM staff_notifications WHERE aggregate_id = $1 AND event_type = 'DESK_REVIEW_REQUIRED'`, staleTask); got != noticesBefore {
		t.Fatalf("an unchanged waiting outcome must not repeat the desk notice: before=%d after=%d", noticesBefore, got)
	}

	// Once presence is fresh the same retry assigns the towel request to an in-zone runner.
	if err := st.RefreshPresence(ctx, "p4-synthetic-demo"); err != nil {
		t.Fatalf("refresh presence: %v", err)
	}
	ageAttemptClock(t, st, ctx, staleTask)
	assigned, err := st.AutoRetryUnassigned(ctx, siteID, 50)
	if err != nil || assigned < 1 {
		t.Fatalf("a waiting task with an eligible runner must be assigned by retry: assigned=%d err=%v", assigned, err)
	}
	retried := operator.must("GET", "/api/v1/operator/tickets/"+staleRef, nil, http.StatusOK)
	if status := digString(retried.body, "ticket", "status"); status != "ASSIGNED" {
		t.Fatalf("the retried ticket must read ASSIGNED, got %s", status)
	}
	owner := digString(retried.body, "ticket", "tasks", "0", "owner_name")
	if owner == "" {
		t.Fatalf("the retried task must have an owner: %s", truncate(retried.raw))
	}
	if zones := allowedZonesOf(t, st, ctx, owner); !containsString(zones, "MAIN-LOWER") {
		t.Fatalf("the towel owner %q must cover MAIN-LOWER, zones=%v", owner, zones)
	}

	// ---- water in the same room assigns straight away, to a runner whose zones include MAIN-LOWER -----
	water := commitRequest(t, caller, "please bring 2 water bottles")
	if status := digString(water.body, "tickets", "0", "status"); status != "ASSIGNED" {
		t.Fatalf("a water request with fresh presence must be assigned, got %s: %s", status, truncate(water.raw))
	}
	if owner := digString(water.body, "tickets", "0", "owner_name"); owner == "" || !containsString(allowedZonesOf(t, st, ctx, owner), "MAIN-LOWER") {
		t.Fatalf("the water owner %q must cover MAIN-LOWER", owner)
	}

	// ---- water in an ANNEX room assigns to an ANNEX runner, not to the MAIN-LOWER housekeeper --------
	annexID := locationID(t, admin, "ANNEX-1")
	annexQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": annexID, "label": "M8 annex water"}, http.StatusCreated)
	annexSession := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": annexQR.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(annexSession.body, "session_token")
	annexWater := commitRequest(t, caller, "please bring 2 water bottles")
	if status := digString(annexWater.body, "tickets", "0", "status"); status != "ASSIGNED" {
		t.Fatalf("an ANNEX water request with fresh presence must be assigned, got %s: %s", status, truncate(annexWater.raw))
	}
	annexOwner := digString(annexWater.body, "tickets", "0", "owner_name")
	if annexOwner == "" || !containsString(allowedZonesOf(t, st, ctx, annexOwner), "ANNEX") {
		t.Fatalf("the ANNEX water owner %q must cover ANNEX", annexOwner)
	}
}

func mustSiteID(t *testing.T, st *store.Store, ctx context.Context) string {
	t.Helper()
	siteID, err := st.SiteID(ctx, "p4-synthetic-demo")
	if err != nil {
		t.Fatalf("resolve site: %v", err)
	}
	return siteID
}

func agePresence(t *testing.T, st *store.Store, ctx context.Context) {
	t.Helper()
	if _, err := st.DB().ExecContext(ctx, `
		UPDATE staff_assignment_profiles SET heartbeat_at = NOW() - INTERVAL '10 minutes'
		WHERE site_id = (SELECT id FROM hospital_sites WHERE site_code = 'p4-synthetic-demo')`); err != nil {
		t.Fatalf("age presence: %v", err)
	}
}

func ageAttemptClock(t *testing.T, st *store.Store, ctx context.Context, taskID string) {
	t.Helper()
	if _, err := st.DB().ExecContext(ctx, `
		UPDATE ticket_tasks SET last_assignment_attempt_at = NOW() - INTERVAL '5 minutes' WHERE id = $1`, taskID); err != nil {
		t.Fatalf("age attempt clock: %v", err)
	}
}

func latestAuditPayload(t *testing.T, st *store.Store, ctx context.Context, taskID, eventType string) map[string]any {
	t.Helper()
	var raw []byte
	if err := st.DB().QueryRowContext(ctx, `
		SELECT payload FROM assignment_audit_events
		WHERE task_id = $1 AND event_type = $2
		ORDER BY created_at DESC LIMIT 1`, taskID, eventType).Scan(&raw); err != nil {
		t.Fatalf("read %s audit payload: %v", eventType, err)
	}
	payload := map[string]any{}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode audit payload: %v", err)
	}
	return payload
}

// outOfZoneStaff lists active profiles on the team routed for serviceCode that do not cover zone.
func outOfZoneStaff(t *testing.T, st *store.Store, ctx context.Context, siteID, serviceCode, zone string) []int {
	t.Helper()
	rows, err := st.DB().QueryContext(ctx, `
		SELECT p.staff_id
		FROM staff_assignment_profiles p
		JOIN assignment_service_routes r ON r.site_id = p.site_id AND r.team_id = p.team_id
		  AND r.service_code = $2 AND r.active
		JOIN hospital_site_teams team ON team.site_id = p.site_id AND team.team_id = p.team_id AND team.active
		WHERE p.site_id = $1 AND p.active AND NOT ($3 = ANY(p.allowed_zones))`, siteID, serviceCode, zone)
	if err != nil {
		t.Fatalf("list out-of-zone staff: %v", err)
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("scan out-of-zone staff: %v", err)
		}
		ids = append(ids, id)
	}
	return ids
}

func allowedZonesOf(t *testing.T, st *store.Store, ctx context.Context, staffName string) []string {
	t.Helper()
	var zones []string
	rows, err := st.DB().QueryContext(ctx, `
		SELECT unnest(p.allowed_zones)
		FROM staff_assignment_profiles p JOIN staff s ON s.id = p.staff_id
		WHERE s.name = $1 AND p.site_id = (SELECT id FROM hospital_sites WHERE site_code = 'p4-synthetic-demo')`, staffName)
	if err != nil {
		t.Fatalf("read zones for %q: %v", staffName, err)
	}
	defer rows.Close()
	for rows.Next() {
		var zone string
		if err := rows.Scan(&zone); err != nil {
			t.Fatalf("scan zone: %v", err)
		}
		zones = append(zones, zone)
	}
	return zones
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if strings.EqualFold(value, wanted) {
			return true
		}
	}
	return false
}

func countRows(t *testing.T, st *store.Store, ctx context.Context, query string, args ...any) int {
	t.Helper()
	var count int
	if err := st.DB().QueryRowContext(ctx, query, args...).Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return count
}
