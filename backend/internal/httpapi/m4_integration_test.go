package httpapi_test

// Integration coverage for gate M4: the browser Call archive, honest assistant fallback, partial coverage,
// retryable turns, scoped reads, the desk review and the End/confirmation save gates.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// callClient issues a call turn with raw bytes and its own turn identity.
func (c *client) callTurn(path, mediaType string, headers map[string]string, payload []byte, want int) response {
	c.t.Helper()
	request, err := http.NewRequest("POST", c.base+path, bytes.NewReader(payload))
	if err != nil {
		c.t.Fatalf("request: %v", err)
	}
	if mediaType != "" {
		request.Header.Set("Content-Type", mediaType)
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	resp, err := c.client.Do(request)
	if err != nil {
		c.t.Fatalf("turn: %v", err)
	}
	defer resp.Body.Close()
	raw := make([]byte, 0, 4096)
	buffer := bytes.NewBuffer(raw)
	if _, err := buffer.ReadFrom(resp.Body); err != nil {
		c.t.Fatalf("read: %v", err)
	}
	out := response{status: resp.StatusCode, raw: buffer.Bytes()}
	if buffer.Len() > 0 {
		_ = json.Unmarshal(buffer.Bytes(), &out.body)
	}
	if resp.StatusCode != want {
		c.t.Fatalf("POST %s: want %d, got %d (%s)", path, want, resp.StatusCode, truncate(buffer.Bytes()))
	}
	return out
}

func TestGateM4BrowserCall(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, base := newTestStack(t, databaseURL)
	resetOperations(t, st)
	if err := st.RefreshPresence(t.Context(), "p4-synthetic-demo"); err != nil {
		t.Fatalf("refresh presence: %v", err)
	}
	st.SetMediaRoot(t.TempDir())

	admin, operator, caller := roleClients(t, base, server.URL)
	room := locationID(t, admin, "ROOM-203")
	deskQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room, "label": "M4 call"}, http.StatusCreated)
	session := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": deskQR.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(session.body, "session_token")

	// ---- a call with browser voice is LIMITED by design ------------------------------------------
	nativeCall := caller.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "NATIVE"}, http.StatusCreated)
	nativeID := digString(nativeCall.body, "call", "call_id")
	if nativeID == "" {
		t.Fatalf("a call must open an archive: %s", truncate(nativeCall.raw))
	}

	turnID := newKey(t)
	callerBytes := testWAV(16000, 1800)
	turn := caller.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/caller/%s", nativeID, turnID), "audio/wav", map[string]string{
		"X-Turn-Text":   "two towels please",
		"X-Duration-Ms": "1800",
	}, callerBytes, http.StatusOK)
	sequence := digFloat(turn.body, "call", "segments", "0", "sequence")
	if sequence != 1 {
		t.Fatalf("the first caller turn must be sequence 1, got %v", sequence)
	}
	if status := digString(turn.body, "call", "segments", "0", "status"); status != "AVAILABLE" {
		t.Fatalf("captured caller audio must be AVAILABLE, got %s", status)
	}

	// Without a configured synthesizer the assistant turn is saved as the served text.
	assistantTurn := newKey(t)
	assistant := caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/assistant-text/%s", nativeID, assistantTurn),
		map[string]any{"text": "How many towels should we bring?"}, http.StatusOK)
	if status := digString(assistant.body, "call", "segments", "1", "status"); status != "TEXT_ONLY" {
		t.Fatalf("an assistant turn without a provider must be TEXT_ONLY, got %s", status)
	}

	// A playback decision records what was delivered, not what was heard.
	caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/playback/%s", nativeID, turnID),
		map[string]any{"state": "COMPLETED", "played_ms": 1800}, http.StatusOK)
	caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/playback/%s", nativeID, turnID),
		map[string]any{"state": "TELEPORTED"}, http.StatusBadRequest)

	// Retrying the same turn identity updates the segment instead of duplicating it.
	retry := caller.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/caller/%s", nativeID, turnID), "audio/wav", map[string]string{
		"X-Turn-Text": "two towels please, room 203",
	}, callerBytes, http.StatusOK)
	if segments := digSlice(retry.body, "call", "segments"); len(segments) != 2 {
		t.Fatalf("a retried turn must not duplicate a segment, got %d", len(segments))
	}

	ended := caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/end", nativeID), map[string]any{"expected_turns": 1}, http.StatusOK)
	if state := digString(ended.body, "call", "coverage", "state"); state != "LIMITED" {
		t.Fatalf("native browser voice must stay LIMITED, got %s", state)
	}
	if digBool(ended.body, "call", "end_grants_save_intent") != true {
		t.Fatal("End call must grant save intent")
	}
	recap := caller.must("GET", fmt.Sprintf("/api/v1/intake/calls/%s/recap", nativeID), nil, http.StatusOK)
	if len(digSlice(recap.body, "lines")) != 2 {
		t.Fatalf("the recap must hold both speakers: %s", truncate(recap.raw))
	}
	if digBool(recap.body, "coverage", "limited") != true {
		t.Fatal("a native call must report its limitation in the recap")
	}

	// ---- a server-audio call with a missing turn reports PARTIAL ---------------------------------
	serverCall := caller.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "SERVER_AUDIO"}, http.StatusCreated)
	serverID := digString(serverCall.body, "call", "call_id")
	firstTurn := newKey(t)
	caller.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/caller/%s", serverID, firstTurn), "audio/wav", map[string]string{
		"X-Turn-Text": "the washbasin is leaking",
	}, testWAV(16000, 1400), http.StatusOK)

	partial := caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/end", serverID), map[string]any{"expected_turns": 2}, http.StatusOK)
	if state := digString(partial.body, "call", "coverage", "state"); state != "PARTIAL" {
		t.Fatalf("a manifest with a missing turn must read PARTIAL, got %s", state)
	}
	if missing := digFloat(partial.body, "call", "coverage", "missing_segments"); missing != 1 {
		t.Fatalf("want one missing segment, got %v", missing)
	}

	// ---- a complete two-sided archive with both byte streams -------------------------------------
	complete := caller.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "SERVER_AUDIO"}, http.StatusCreated)
	completeID := digString(complete.body, "call", "call_id")
	callerTurn := newKey(t)
	callerBytes2 := testWAV(16000, 1600)
	caller.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/caller/%s", completeID, callerTurn), "audio/wav", map[string]string{
		"X-Turn-Text": "please bring two towels",
	}, callerBytes2, http.StatusOK)
	assistantBytes := testWAV(16000, 900)
	assistantID := newKey(t)
	assistantFull := caller.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/assistant/%s", completeID, assistantID), "audio/wav", map[string]string{
		"X-Turn-Text": "How many towels should we bring?",
	}, assistantBytes, http.StatusOK)
	if status := digString(assistantFull.body, "call", "segments", "1", "status"); status != "AVAILABLE" {
		t.Fatalf("assistant bytes must be stored as available, got %s", status)
	}
	finalCall := caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/end", completeID), map[string]any{"expected_turns": 1}, http.StatusOK)
	if state := digString(finalCall.body, "call", "coverage", "state"); state != "ORIGINAL_AUDIO_COMPLETE" {
		t.Fatalf("a two-sided call with bytes must be complete, got %s", state)
	}
	if digBool(finalCall.body, "call", "coverage", "limited") {
		t.Fatal("a complete two-sided archive must not be limited")
	}

	// ---- the caller replays its own segments; another session cannot ------------------------------
	ownerAudio, contentType := caller.fetchBytes(fmt.Sprintf("/api/v1/intake/calls/%s/audio/%s", completeID, callerTurn), http.StatusOK)
	if contentType != "audio/wav" || !bytes.Equal(ownerAudio, callerBytes2) {
		t.Fatal("the caller replay must be the exact captured bytes")
	}
	assistantAudio, _ := caller.fetchBytes(fmt.Sprintf("/api/v1/intake/calls/%s/audio/%s", completeID, assistantID), http.StatusOK)
	if !bytes.Equal(assistantAudio, assistantBytes) {
		t.Fatal("the assistant original must be the exact served bytes")
	}
	otherQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room}, http.StatusCreated)
	other := &client{t: t, base: server.URL, client: httpClientOf(base)}
	otherSession := other.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": otherQR.body["qr_token"]}, http.StatusCreated)
	other.token = digString(otherSession.body, "session_token")
	other.fetchBytes(fmt.Sprintf("/api/v1/intake/calls/%s/audio/%s", completeID, callerTurn), http.StatusNotFound)
	other.must("GET", fmt.Sprintf("/api/v1/intake/calls/%s", completeID), nil, http.StatusNotFound)

	// ---- the save gates: fixed room End vs General Desk confirmation -----------------------------
	// Fixed room: the caller typed the request, the call archives the exchange, and End grants the save.
	draft := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_CALL", "transcript": "please bring two towels from the call",
	}, http.StatusCreated)
	draftID := digString(draft.body, "draft", "draft_id")
	caller.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/drafts/%s", completeID, draftID), map[string]any{}, http.StatusOK)
	committed := commitDraft(t, caller, draftID)
	reference := digString(committed.body, "tickets", "0", "public_ref")

	// The desk reads the archive of the committed request, with its coverage label.
	deskArchive := operator.must("GET", "/api/v1/tickets/"+reference+"/call-archives", nil, http.StatusOK)
	archives := digSlice(deskArchive.body, "archives")
	if len(archives) != 1 {
		t.Fatalf("the desk must see the call archive of the request: %s", truncate(deskArchive.raw))
	}
	if state := digString(deskArchive.body, "archives", "0", "coverage", "state"); state != "ORIGINAL_AUDIO_COMPLETE" {
		t.Fatalf("the desk must see the honest coverage, got %s", state)
	}
	deskBytes, _ := operator.fetchBytes(fmt.Sprintf("/api/v1/tickets/%s/call-archives/%s/%s", reference, completeID, callerTurn), http.StatusOK)
	if !bytes.Equal(deskBytes, callerBytes2) {
		t.Fatal("the desk replay must be the exact original bytes")
	}

	// General Desk: End call does not bypass the recap confirmation.
	deskPoint := locationID(t, admin, "GENERAL_DESK")
	receptionQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": deskPoint}, http.StatusCreated)
	reception := &client{t: t, base: server.URL, client: httpClientOf(base)}
	receptionSession := reception.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": receptionQR.body["qr_token"]}, http.StatusCreated)
	reception.token = digString(receptionSession.body, "session_token")

	receptionDraft := reception.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_CALL", "transcript": "Towels from the front desk",
	}, http.StatusCreated)
	receptionDraftID := digString(receptionDraft.body, "draft", "draft_id")
	reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/answers", map[string]any{
		"expected_revision": 1, "task_key": "t1", "field": "quantity", "answer_text": "2", "path": "items[0].quantity",
	}, http.StatusOK)
	reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/answers", map[string]any{
		"expected_revision": 2, "task_key": "t1", "field": "location", "answer_text": "203",
	}, http.StatusOK)
	ready := reception.must("GET", "/api/v1/intake/drafts/"+receptionDraftID, nil, http.StatusOK)
	if got := digString(ready.body, "draft", "readiness"); got != "READY_TO_CONFIRM" {
		t.Fatalf("General Desk must wait for its recap confirmation, got %s", got)
	}
	reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/commit", map[string]any{
		"expected_revision": 3, "idempotency_key": newKey(t),
	}, http.StatusConflict)

	receptionCall := reception.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "NATIVE"}, http.StatusCreated)
	receptionCallID := digString(receptionCall.body, "call", "call_id")
	reception.callTurn(fmt.Sprintf("/api/v1/intake/calls/%s/caller/%s", receptionCallID, newKey(t)), "audio/wav",
		map[string]string{"X-Turn-Text": "two towels to room 203"}, testWAV(16000, 1200), http.StatusOK)
	reception.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/drafts/%s", receptionCallID, receptionDraftID), map[string]any{}, http.StatusOK)
	reception.must("POST", fmt.Sprintf("/api/v1/intake/calls/%s/end", receptionCallID), map[string]any{"expected_turns": 1}, http.StatusOK)

	// End call alone still cannot save a reception request.
	reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/commit", map[string]any{
		"expected_revision": 3, "idempotency_key": newKey(t),
	}, http.StatusConflict)
	reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/confirm", map[string]any{"expected_revision": 3}, http.StatusOK)
	confirmed := reception.must("POST", "/api/v1/intake/drafts/"+receptionDraftID+"/commit", map[string]any{
		"expected_revision": 3, "idempotency_key": newKey(t),
	}, http.StatusCreated)
	if digString(confirmed.body, "tickets", "0", "location") == "" {
		t.Fatalf("the confirmed recap must save with its room: %s", truncate(confirmed.raw))
	}
}
