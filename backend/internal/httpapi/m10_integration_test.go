package httpapi_test

// Integration coverage for gate M10: AI routing of a saved request through the Sarvam chat model. The model is
// a local stub so no network call is made; it proposes the right catalog tasks for the ticket's original words,
// the server adds any service task the stored classification lacks and routes every unowned task through the
// normal team/skill/zone/duty/presence policy. Existing tasks and owners are never removed.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGateM10AIRouteAddsMissingCategoryAndAssigns(t *testing.T) {
	databaseURL := requireTestDatabase(t)

	// The ticket is first saved by the deterministic rules stack (no chat model), as the old build did: a
	// towel request becomes one LINEN_DELIVERY task and nothing else.
	rulesStore, rulesServer, rulesClient := newSpeechTestStack(t, databaseURL, "http://127.0.0.1:1")
	resetOperations(t, rulesStore)
	adminReal, _, callerReal := roleClients(t, rulesClient, rulesServer.URL)
	adminReal.must("POST", "/api/v1/admin/synthetic/presence", map[string]any{}, http.StatusOK)
	room203 := locationID(t, adminReal, "ROOM-203")
	qr := adminReal.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M10 AI route"}, http.StatusCreated)
	session := callerReal.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	callerReal.token = digString(session.body, "session_token")

	committed := commitRequest(t, callerReal, "please bring 2 towels")
	publicRef := digString(committed.body, "tickets", "0", "public_ref")
	originalOwner := digString(committed.body, "tickets", "0", "owner_name")
	if originalOwner == "" {
		t.Fatalf("the seeded towel request must be assigned: %s", truncate(committed.raw))
	}

	// The chat stub proposes the towel task again and adds the drinking-water category the caller also asked
	// about: a validated two-task decision that the server applies.
	chatCalls := 0
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-subscription-key") != stubSpeechKey {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected provider path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		chatCalls++
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("stub chat body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		userText := lastUserContent(t, body)
		var content string
		switch {
		case strings.Contains(userText, "please bring 2 towels"):
			content = `{"language_code":"en-IN","tasks":[{"service_code":"LINEN_DELIVERY","summary":"Two towels for the room","urgency":"ROUTINE","items":[{"item_code":"TOWEL","quantity":2,"reported_as":"towels"}]},{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two drinking water bottles for the room","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":2,"reported_as":"water"}]}]}`
		case strings.Contains(userText, "AC"):
			content = `{"language_code":"en-IN","tasks":[{"service_code":"LINEN_DELIVERY","summary":"Two towels for the room","urgency":"ROUTINE","items":[{"item_code":"TOWEL","quantity":2,"reported_as":"towels"}]},{"service_code":"ENG_AC_REPAIR","summary":"Air conditioning is not cooling","urgency":"ROUTINE","items":[]}]}`
		default:
			t.Errorf("AI route must read the ticket's original words, got %q", userText)
			content = `{"language_code":"en-IN","tasks":[]}`
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":    "chat-stub-m10",
			"model": "sarvam-105b",
			"choices": []map[string]any{{
				"message": map[string]any{"role": "assistant", "content": content},
			}},
		})
	}))
	defer stub.Close()

	// Same database, now with a configured chat model, so the AI route endpoint has a model to ask.
	chatStore, chatServer, chatClient := newChatTestStack(t, databaseURL, stub.URL)
	_ = chatStore
	operator := &client{t: t, base: chatServer.URL, client: chatClient.client}
	operatorSession := operator.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "OPERATOR"}, http.StatusCreated)
	operator.token = digString(operatorSession.body, "token")

	routed := operator.must("POST", "/api/v1/assignment/tickets/"+publicRef+"/ai-route", map[string]any{}, http.StatusOK)
	if got := digString(routed.body, "ai", "provider"); got != "sarvam" {
		t.Fatalf("decision provider: %q (%s)", got, truncate(routed.raw))
	}
	if got := digString(routed.body, "ai", "model"); got != "sarvam-105b" {
		t.Fatalf("decision model: %q", got)
	}
	added := digSlice(routed.body, "ai", "added_services")
	if len(added) != 1 || added[0] != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("the missing water category must be added: %v", added)
	}
	assigned := digSlice(routed.body, "ai", "assigned_services")
	if len(assigned) != 1 || assigned[0] != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("the new task must be routed to an eligible owner: %v", assigned)
	}
	if chatCalls != 1 {
		t.Fatalf("want exactly one chat call, got %d", chatCalls)
	}
	tasks := digSlice(routed.body, "ticket", "tasks")
	if len(tasks) != 2 {
		t.Fatalf("ticket must now carry two service tasks: %s", truncate(routed.raw))
	}
	ownersChanged := false
	waterOwner := ""
	for _, raw := range tasks {
		entry, _ := raw.(map[string]any)
		owner, _ := entry["owner_name"].(string)
		if owner == "" {
			t.Fatalf("every task must have an accountable owner after AI routing: %v", entry)
		}
		if entry["service_code"] == "LINEN_DELIVERY" && owner != originalOwner {
			ownersChanged = true
		}
		if entry["service_code"] == "HK_ROOM_SUPPLY_DELIVERY" {
			waterOwner = owner
			items, _ := entry["items"].([]any)
			if len(items) != 1 {
				t.Fatalf("the added water task needs its item: %v", entry)
			}
			item, _ := items[0].(map[string]any)
			if item["name"] != "Drinking water bottle" || item["quantity"].(float64) != 2 {
				t.Fatalf("the added item must carry the stated quantity: %v", item)
			}
		}
	}
	if ownersChanged {
		t.Fatal("AI routing must not move an existing owner when the task was already assigned")
	}
	if waterOwner == "" {
		t.Fatal("no water owner was assigned")
	}
	if status := digString(routed.body, "ticket", "status"); status != "ASSIGNED" {
		t.Fatalf("the ticket must read ASSIGNED after routing, got %s", status)
	}

	// A second run is idempotent: nothing new to add and every task already owns a runner.
	again := operator.must("POST", "/api/v1/assignment/tickets/"+publicRef+"/ai-route", map[string]any{}, http.StatusOK)
	if len(digSlice(again.body, "ai", "added_services")) != 0 || len(digSlice(again.body, "ai", "assigned_services")) != 0 {
		t.Fatalf("a repeated AI route must not add or reassign anything: %s", truncate(again.raw))
	}
	if got := len(digSlice(again.body, "ticket", "tasks")); got != 2 {
		t.Fatalf("a repeated AI route must keep two tasks, got %d", got)
	}

	// A compound request is saved as one ticket per service. AI routing a sibling must not add the task the
	// other sibling ticket already owns.
	compound := commitRequest(t, callerReal, "2 towels and the AC is not cooling")
	if total := digFloat(compound.body, "tickets", "0", "compound_total"); total != 2 {
		t.Fatalf("the compound fixture must create two tickets: %s", truncate(compound.raw))
	}
	compoundRef := digString(compound.body, "tickets", "0", "public_ref")
	siblingRouted := operator.must("POST", "/api/v1/assignment/tickets/"+compoundRef+"/ai-route", map[string]any{}, http.StatusOK)
	if proposed := digSlice(siblingRouted.body, "ai", "proposed_services"); len(proposed) != 2 {
		t.Fatalf("the model proposed both services: %v", proposed)
	}
	if added := digSlice(siblingRouted.body, "ai", "added_services"); len(added) != 0 {
		t.Fatalf("a service already covered by a compound sibling must not be added again: %v", added)
	}
	if got := len(digSlice(siblingRouted.body, "ticket", "tasks")); got != 1 {
		t.Fatalf("the compound sibling keeps its single task, got %d: %s", got, truncate(siblingRouted.raw))
	}

	// A provider outage is reported honestly as a conflict and never changes the ticket.
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":{"message":"stub outage"}}`))
	}))
	defer failing.Close()
	_, failingServer, failingClient := newChatTestStack(t, databaseURL, failing.URL)
	failingOperator := &client{t: t, base: failingServer.URL, client: failingClient.client}
	failingSession := failingOperator.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "OPERATOR"}, http.StatusCreated)
	failingOperator.token = digString(failingSession.body, "token")
	outage := failingOperator.do("POST", "/api/v1/assignment/tickets/"+publicRef+"/ai-route", map[string]any{})
	if outage.status != http.StatusConflict {
		t.Fatalf("an unreachable model must answer 409, got %d: %s", outage.status, truncate(outage.raw))
	}

	// Without a configured chat model the endpoint says so instead of pretending to decide.
	noModelOperator := &client{t: t, base: rulesClient.base, client: rulesClient.client}
	noModelSession := noModelOperator.must("POST", "/api/v1/demo/sessions", map[string]any{"role": "OPERATOR"}, http.StatusCreated)
	noModelOperator.token = digString(noModelSession.body, "token")
	unavailable := noModelOperator.do("POST", "/api/v1/assignment/tickets/"+publicRef+"/ai-route", map[string]any{})
	if unavailable.status != http.StatusServiceUnavailable {
		t.Fatalf("a missing chat model must answer 503, got %d: %s", unavailable.status, truncate(unavailable.raw))
	}
}
