package httpapi_test

// Integration coverage for gate M3: private recording upload, draft attach, commit association, scoped
// replay with identical bytes, honest speech unavailability, photo upload/attach/caption, refusals and the
// retention boundary. Skipped unless DATABASE_URL_TEST points at an isolated migrated database.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

// testWAV builds a mono PCM16 WAV of the requested duration.
func testWAV(sampleRate, durationMs int) []byte {
	dataSize := sampleRate * 2 * durationMs / 1000
	buf := new(bytes.Buffer)
	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate*2))
	binary.Write(buf, binary.LittleEndian, uint16(2))
	binary.Write(buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(dataSize))
	buf.Write(make([]byte, dataSize))
	return buf.Bytes()
}

// testPNG builds a minimal valid PNG header with the requested dimensions.
func testPNG(width, height uint32) []byte {
	buf := new(bytes.Buffer)
	buf.Write([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
	binary.Write(buf, binary.BigEndian, uint32(13))
	buf.WriteString("IHDR")
	binary.Write(buf, binary.BigEndian, width)
	binary.Write(buf, binary.BigEndian, height)
	return buf.Bytes()
}

func (c *client) upload(path, contentType string, headers map[string]string, payload []byte, want int) response {
	c.t.Helper()
	request, err := http.NewRequest("POST", c.base+path, bytes.NewReader(payload))
	if err != nil {
		c.t.Fatalf("request: %v", err)
	}
	request.Header.Set("Content-Type", contentType)
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	resp, err := c.client.Do(request)
	if err != nil {
		c.t.Fatalf("upload: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	out := response{status: resp.StatusCode, raw: raw}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out.body)
	}
	if resp.StatusCode != want {
		c.t.Fatalf("POST %s: want %d, got %d (%s)", path, want, resp.StatusCode, truncate(raw))
	}
	return out
}

func (c *client) fetchBytes(path string, want int) ([]byte, string) {
	c.t.Helper()
	request, err := http.NewRequest("GET", c.base+path, nil)
	if err != nil {
		c.t.Fatalf("request: %v", err)
	}
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.client.Do(request)
	if err != nil {
		c.t.Fatalf("fetch: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		c.t.Fatalf("GET %s: want %d, got %d (%s)", path, want, resp.StatusCode, truncate(raw))
	}
	return raw, resp.Header.Get("Content-Type")
}

func TestGateM3RecordAndPhoto(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, base := newTestStack(t, databaseURL)
	ctx := context.Background()
	resetOperations(t, st)
	if err := st.RefreshPresence(ctx, "p4-synthetic-demo"); err != nil {
		t.Fatalf("refresh presence: %v", err)
	}

	// This test needs its own private media root so it never touches the demo objects.
	st.SetMediaRoot(t.TempDir())
	if ok, detail := st.MediaAvailable(); !ok {
		t.Fatalf("media root: %s", detail)
	}

	admin, operator, caller := roleClients(t, base, server.URL)
	room := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room, "label": "M3 record"}, http.StatusCreated)
	session := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(session.body, "session_token")

	// ---- the caller sees the notice that actually applies ---------------------------------------
	policy := caller.must("GET", "/api/v1/intake/recording-policy", nil, http.StatusOK)
	if digString(policy.body, "policy_mode") != "UNCONFIGURED" {
		t.Fatalf("the seeded policy is unconfigured: %s", truncate(policy.raw))
	}
	if digBool(policy.body, "cleanup_enabled") {
		t.Fatal("cleanup must be off by default in the synthetic demo")
	}

	// ---- recording upload: bytes, hash and duration are the server's own facts ------------------
	audio := testWAV(16000, 2400)
	mediaKey := newKey(t)
	uploaded := caller.upload("/api/v1/intake/recordings", "audio/wav", map[string]string{
		"X-Media-Key":   mediaKey,
		"X-Duration-Ms": "99999", // the WAV header is authoritative
	}, audio, http.StatusCreated)
	mediaID := digString(uploaded.body, "recording", "media_id")
	if mediaID != mediaKey {
		t.Fatalf("the stable media key must be the row identity: %s vs %s", MEDIAKEY_NOTE, mediaID)
	}
	if duration := digFloat(uploaded.body, "recording", "duration_ms"); duration != 2400 {
		t.Fatalf("want the parsed WAV duration 2400 ms, got %v", duration)
	}
	if size := digFloat(uploaded.body, "recording", "byte_length"); int(size) != len(audio) {
		t.Fatalf("want %d stored bytes, got %v", len(audio), size)
	}

	// A retry with the same key is reconciled, not duplicated.
	retried := caller.upload("/api/v1/intake/recordings", "audio/wav", map[string]string{
		"X-Media-Key": mediaKey, "X-Duration-Ms": "2400",
	}, audio, http.StatusCreated)
	if digString(retried.body, "recording", "media_id") != mediaID {
		t.Fatal("a retry must reuse the same recording")
	}

	// Mislabelled and oversized payloads are refused.
	caller.upload("/api/v1/intake/recordings", "audio/wav", map[string]string{
		"X-Media-Key": newKey(t), "X-Duration-Ms": "1000",
	}, []byte("this is not audio at all"), http.StatusBadRequest)
	oversized := make([]byte, 10*1024*1024+16)
	copy(oversized, testWAV(16000, 10))
	caller.upload("/api/v1/intake/recordings", "audio/wav", map[string]string{
		"X-Media-Key": newKey(t), "X-Duration-Ms": "1000",
	}, oversized, http.StatusRequestEntityTooLarge)
	caller.upload("/api/v1/intake/recordings", "audio/ogg", map[string]string{
		"X-Media-Key": newKey(t), "X-Duration-Ms": "1000",
	}, audio, http.StatusBadRequest)

	// ---- speech review is honest about being unsupported ----------------------------------------
	transcribe := caller.upload("/api/v1/intake/recordings/transcribe", "audio/wav", map[string]string{
		"X-Duration-Ms": "2400",
	}, audio, http.StatusServiceUnavailable)
	if digString(transcribe.body, "error") != "provider_unavailable" {
		t.Fatalf("want an honest unavailability, got %s", truncate(transcribe.raw))
	}
	if transcribe.body["transcript"] != nil {
		t.Fatal("no transcript may be invented without a provider")
	}

	// ---- draft attach, then commit ---------------------------------------------------------------
	draft := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_RECORDING", "transcript": "Please bring 2 towels from the recording",
	}, http.StatusCreated)
	draftID := digString(draft.body, "draft", "draft_id")
	attached := caller.must("POST", fmt.Sprintf("/api/v1/intake/drafts/%s/recordings/%s", draftID, mediaID), map[string]any{
		"transcript": "please bring two towels",
	}, http.StatusOK)
	if digString(attached.body, "draft", "attachments", "0", "id") != mediaID {
		t.Fatalf("the attachment must appear on the draft: %s", truncate(attached.raw))
	}
	if digString(attached.body, "draft", "attachments", "0", "transcript_original") != "please bring two towels" {
		t.Fatal("the reviewed transcript must be stored with the attachment")
	}

	committed := commitDraft(t, caller, draftID)
	reference := digString(committed.body, "tickets", "0", "public_ref")
	if reference == "" {
		t.Fatalf("commit failed: %s", truncate(committed.raw))
	}

	// ---- scoped replay: the desk gets the same bytes, another caller gets nothing ---------------
	recordings := operator.must("GET", "/api/v1/tickets/"+reference+"/media", nil, http.StatusOK)
	if len(digSlice(recordings.body, "recordings")) != 1 {
		t.Fatalf("the desk must see the committed recording: %s", truncate(recordings.raw))
	}
	if status := digString(recordings.body, "recordings", "0", "status"); status != "COMMITTED" {
		t.Fatalf("a saved request keeps its recording as COMMITTED, got %s", status)
	}
	storedBytes, contentType := operator.fetchBytes(fmt.Sprintf("/api/v1/tickets/%s/voice-media/%s", reference, mediaID), http.StatusOK)
	if contentType != "audio/wav" {
		t.Fatalf("want audio/wav, got %q", contentType)
	}
	if sha256.Sum256(storedBytes) != sha256.Sum256(audio) {
		t.Fatal("the replay must be the exact original bytes")
	}
	ownerBytes, _ := caller.fetchBytes(fmt.Sprintf("/api/v1/intake/tickets/%s/voice-media/%s", reference, mediaID), http.StatusOK)
	if sha256.Sum256(ownerBytes) != sha256.Sum256(audio) {
		t.Fatal("the owning caller must replay the same original")
	}

	// A second caller session cannot read another caller's media.
	otherQR := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room}, http.StatusCreated)
	other := &client{t: t, base: server.URL, client: httpClientOf(base)}
	otherSession := other.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": otherQR.body["qr_token"]}, http.StatusCreated)
	other.token = digString(otherSession.body, "session_token")
	other.fetchBytes(fmt.Sprintf("/api/v1/intake/tickets/%s/voice-media/%s", reference, mediaID), http.StatusNotFound)

	// A caller token cannot use the staff route at all.
	caller.fetchBytes(fmt.Sprintf("/api/v1/tickets/%s/voice-media/%s", reference, mediaID), http.StatusUnauthorized)

	// A committed recording is not discarded.
	caller.must("DELETE", "/api/v1/intake/recordings/"+mediaID, nil, http.StatusConflict)

	// ---- photos: validation, dedupe, attach with caption and scoped read ------------------------
	png := testPNG(390, 844)
	photoKey := newKey(t)
	photo := caller.upload("/api/v1/intake/photos", "image/png", map[string]string{
		"X-Photo-Key": photoKey, "X-File-Name": "room-203.png",
	}, png, http.StatusCreated)
	if width, height := digFloat(photo.body, "photo", "width"), digFloat(photo.body, "photo", "height"); width != 390 || height != 844 {
		t.Fatalf("want 390x844, got %vx%v", width, height)
	}
	photoRetry := caller.upload("/api/v1/intake/photos", "image/png", map[string]string{
		"X-Photo-Key": photoKey, "X-File-Name": "room-203.png",
	}, png, http.StatusCreated)
	if digString(photoRetry.body, "photo", "photo_id") != photoKey {
		t.Fatal("a photo retry must reuse the same row")
	}
	caller.upload("/api/v1/intake/photos", "image/png", map[string]string{"X-Photo-Key": newKey(t)}, audio, http.StatusBadRequest)
	caller.upload("/api/v1/intake/photos", "image/gif", map[string]string{"X-Photo-Key": newKey(t)}, png, http.StatusUnsupportedMediaType)

	photoDraft := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "Please bring 2 towels",
	}, http.StatusCreated)
	photoDraftID := digString(photoDraft.body, "draft", "draft_id")
	photoAttached := caller.must("POST", fmt.Sprintf("/api/v1/intake/drafts/%s/photos/%s", photoDraftID, photoKey), map[string]any{
		"caption": "The leak is under the washbasin",
	}, http.StatusOK)
	if digString(photoAttached.body, "draft", "attachments", "0", "caption") != "The leak is under the washbasin" {
		t.Fatalf("the caption must travel with the photo: %s", truncate(photoAttached.raw))
	}
	photoCommit := commitDraft(t, caller, photoDraftID)
	photoReference := digString(photoCommit.body, "tickets", "0", "public_ref")

	deskMedia := operator.must("GET", "/api/v1/tickets/"+photoReference+"/media", nil, http.StatusOK)
	if len(digSlice(deskMedia.body, "photos")) != 1 {
		t.Fatalf("the desk must see the committed photo: %s", truncate(deskMedia.raw))
	}
	photoBytes, photoType := operator.fetchBytes(fmt.Sprintf("/api/v1/tickets/%s/photos/%s", photoReference, photoKey), http.StatusOK)
	if photoType != "image/png" || sha256.Sum256(photoBytes) != sha256.Sum256(png) {
		t.Fatal("the photo replay must be the exact original bytes")
	}
	other.fetchBytes(fmt.Sprintf("/api/v1/intake/tickets/%s/photos/%s", photoReference, photoKey), http.StatusNotFound)

	// ---- retention boundary ---------------------------------------------------------------------
	loose := testWAV(16000, 1200)
	looseKey := newKey(t)
	looseUpload := caller.upload("/api/v1/intake/recordings", "audio/wav", map[string]string{
		"X-Media-Key": looseKey, "X-Duration-Ms": "1200",
	}, loose, http.StatusCreated)
	looseID := digString(looseUpload.body, "recording", "media_id")
	discarded := caller.must("DELETE", "/api/v1/intake/recordings/"+looseID, nil, http.StatusOK)
	if status := digString(discarded.body, "recording", "status"); status != "DELETE_PENDING" {
		t.Fatalf("with cleanup disabled the object is only marked pending, got %s", status)
	}
	if has := digBool(discarded.body, "recording", "has_bytes"); !has {
		t.Fatal("cleanup being disabled means the bytes must still be there")
	}

	// A real cleanup refuses while the policy disables it, and an operator cannot run it at all.
	operator.must("POST", "/api/v1/admin/recording-policy/cleanup", map[string]any{}, http.StatusForbidden)
	admin.must("POST", "/api/v1/admin/recording-policy/cleanup", map[string]any{}, http.StatusConflict)
	preview := admin.must("GET", "/api/v1/admin/recording-policy/cleanup", nil, http.StatusOK)
	if digBool(preview.body, "preview", "cleanup_enabled") {
		t.Fatal("the preview must report the disabled state")
	}
	if digFloat(preview.body, "preview", "pending_objects") < 1 {
		t.Fatal("the preview must count what a configured policy would act on")
	}

	// Enabling cleanup without a notice or window is refused, mirroring the database check.
	admin.must("PUT", "/api/v1/admin/recording-policy", map[string]any{
		"policy_mode": "SYNTHETIC", "cleanup_enabled": true,
	}, http.StatusConflict)
	updated := admin.must("PUT", "/api/v1/admin/recording-policy", map[string]any{
		"policy_mode": "SYNTHETIC", "recording_notice": "Synthetic demo notice: audio is kept locally for 7 days.",
		"retention_days": 7, "cleanup_enabled": true,
	}, http.StatusOK)
	if version := digFloat(updated.body, "policy", "version"); version < 2 {
		t.Fatalf("the policy version must advance, got %v", version)
	}
	callerPolicy := caller.must("GET", "/api/v1/intake/recording-policy", nil, http.StatusOK)
	if digString(callerPolicy.body, "notice") == "" || !digBool(callerPolicy.body, "cleanup_enabled") {
		t.Fatal("the caller notice must follow the configured policy")
	}

	// With cleanup enabled and no legal hold, the sweep removes the pending object.
	cleaned := admin.must("POST", "/api/v1/admin/recording-policy/cleanup", map[string]any{}, http.StatusOK)
	if digFloat(cleaned.body, "preview", "deletable") != 0 {
		t.Fatalf("nothing should remain deletable: %s", truncate(cleaned.raw))
	}
	caller.fetchBytes(fmt.Sprintf("/api/v1/intake/tickets/%s/voice-media/%s", reference, mediaID), http.StatusOK) // committed stays
	deskAfter := operator.must("GET", "/api/v1/tickets/"+reference+"/media", nil, http.StatusOK)
	if status := digString(deskAfter.body, "recordings", "0", "status"); status != "COMMITTED" {
		t.Fatalf("cleanup must not touch a committed original, got %s", status)
	}

	// Put the demo policy back so the next run starts from the synthetic default.
	admin.must("PUT", "/api/v1/admin/recording-policy", map[string]any{
		"policy_mode": "UNCONFIGURED", "cleanup_enabled": false,
	}, http.StatusOK)

	_ = time.Now
}

// commitDraft saves a ready draft with a fresh key.
func commitDraft(t *testing.T, caller *client, draftID string) response {
	t.Helper()
	current := caller.must("GET", "/api/v1/intake/drafts/"+draftID, nil, http.StatusOK)
	revision := int(digFloat(current.body, "draft", "revision"))
	return caller.must("POST", "/api/v1/intake/drafts/"+draftID+"/commit", map[string]any{
		"expected_revision": revision, "idempotency_key": newKey(t),
	}, http.StatusCreated)
}

func digBool(body map[string]any, path ...string) bool {
	value, _ := dig(body, path...).(bool)
	return value
}

const MEDIAKEY_NOTE = "the client media key"
