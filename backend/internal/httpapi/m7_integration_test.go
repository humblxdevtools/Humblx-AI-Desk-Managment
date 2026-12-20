package httpapi_test

// Integration coverage for the speech provider wiring: the server talks to a local stub that imitates the two
// Sarvam endpoints, so these checks never touch the network or spend credit. They prove the wiring, the honest
// failure categories and the provenance we store, not the provider's recognition quality.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/httpapi"
	"localhost/deskfirework/internal/store"
)

const stubSpeechKey = "stub-test-key"

// newSpeechTestStack is newTestStack with the Sarvam adapter pointed at a local stub base URL.
func newSpeechTestStack(t *testing.T, databaseURL, baseURL string) (*store.Store, *httptest.Server, *client) {
	t.Helper()
	st, err := store.Open(databaseURL)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	st.SetMediaRoot(filepath.Join(t.TempDir(), "media"))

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
		MediaDir:          filepath.Join(t.TempDir(), "media"),
		BrowserBaseURL:    "http://127.0.0.1",
		Sarvam: config.SarvamConfig{
			APIKey:      stubSpeechKey,
			BaseURL:     baseURL,
			STTModel:    "saaras:v4",
			TTSModel:    "bulbul:v4-flash",
			TTSSpeaker:  "shubh_enhi_ads",
			TTSLanguage: "en-IN",
		},
	}
	server := httptest.NewServer(httpapi.New(cfg, st, "integration-m7"))
	t.Cleanup(server.Close)
	return st, server, &client{t: t, base: server.URL, client: &http.Client{Timeout: 20 * time.Second}}
}

func TestGateM7SpeechProviderWiring(t *testing.T) {
	databaseURL := requireTestDatabase(t)

	ttsAudio := testWAV(8000, 150)
	var sttCalls, ttsCalls int
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-subscription-key") != stubSpeechKey {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid api key","code":"invalid_api_key"}}`))
			return
		}
		switch r.URL.Path {
		case "/speech-to-text":
			sttCalls++
			if err := r.ParseMultipartForm(8 << 20); err != nil {
				t.Errorf("stub stt multipart: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if got := r.FormValue("model"); got != "saaras:v4" {
				t.Errorf("stub stt model: %q", got)
			}
			if got := r.FormValue("mode"); got != "transcribe" {
				t.Errorf("stub stt mode: %q", got)
			}
			if _, _, err := r.FormFile("file"); err != nil {
				t.Errorf("stub stt file part: %v", err)
			}
			_, _ = w.Write([]byte(`{"request_id":"stt-stub-1","transcript":"Please bring two towels to room 204.","language_code":"en-IN"}`))
		case "/text-to-speech":
			ttsCalls++
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("stub tts body: %v", err)
			}
			if body["model"] != "bulbul:v4-flash" || body["speaker"] != "shubh_enhi_ads" || body["language_code"] != "en-IN" {
				t.Errorf("stub tts fields: %v", body)
			}
			if text, _ := body["text"].(string); !strings.Contains(text, "towels") {
				t.Errorf("stub tts text: %q", text)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"request_id": "tts-stub-1",
				"audios":     []string{base64.StdEncoding.EncodeToString(ttsAudio)},
			})
		default:
			t.Errorf("unexpected provider path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer stub.Close()

	st, server, client := newSpeechTestStack(t, databaseURL, stub.URL)
	resetOperations(t, st)
	admin, _, caller := roleClients(t, client, server.URL)

	// /healthz and the caller policy tell the browser which provider is actually wired.
	health := client.must("GET", "/healthz", nil, http.StatusOK)
	if dig(health.body, "speech_provider_key") != true {
		t.Fatalf("health must report the provider key: %s", truncate(health.raw))
	}
	if !strings.Contains(digString(health.body, "speech_transcription"), "saaras:v4") {
		t.Fatalf("health must name the STT model: %s", truncate(health.raw))
	}

	room203 := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M7 speech"}, http.StatusCreated)
	callerSession := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(callerSession.body, "session_token")

	policy := caller.must("GET", "/api/v1/intake/recording-policy", nil, http.StatusOK)
	if digString(policy.body, "speech_provider") != "sarvam" || dig(policy.body, "speech_available") != true {
		t.Fatalf("caller policy must report the wired provider: %s", truncate(policy.raw))
	}

	// Speech-to-text: one recording goes through the adapter to the stub and comes back as a transcript.
	recording := testWAV(16000, 300)
	transcribed := caller.upload("/api/v1/intake/recordings/transcribe", "audio/wav", nil, recording, http.StatusOK)
	if got := digString(transcribed.body, "transcript"); got != "Please bring two towels to room 204." {
		t.Fatalf("transcript: %q", got)
	}
	if got := digString(transcribed.body, "provider"); got != "sarvam" {
		t.Fatalf("provider: %q", got)
	}
	if got := digString(transcribed.body, "model"); got != "saaras:v4" {
		t.Fatalf("model: %q", got)
	}
	if sttCalls != 1 {
		t.Fatalf("want exactly one STT call, got %d", sttCalls)
	}

	// Text-to-speech: the assistant reply becomes stored original audio for the turn.
	started := caller.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "NATIVE"}, http.StatusCreated)
	callID := digString(started.body, "call", "call_id")
	turnID := newKey(t)
	turn := caller.must("POST", "/api/v1/intake/calls/"+callID+"/assistant-text/"+turnID, map[string]any{
		"text": "Please bring two towels to room 204.",
	}, http.StatusOK)
	if got := digString(turn.body, "segment_status"); got != "AVAILABLE" {
		t.Fatalf("assistant turn status: %q (%s)", got, truncate(turn.raw))
	}
	if got := digString(turn.body, "model"); got != "bulbul:v4-flash" {
		t.Fatalf("TTS model: %q", got)
	}
	if status := digString(turn.body, "call", "segments", "0", "status"); status != "AVAILABLE" {
		t.Fatalf("stored segment status: %q", status)
	}
	if provider := digString(turn.body, "call", "segments", "0", "provider"); provider != "SARVAM" {
		t.Fatalf("stored provenance must name the provider: %q", provider)
	}
	audioPath := digString(turn.body, "audio_path")
	if audioPath == "" {
		t.Fatalf("audio path missing: %s", truncate(turn.raw))
	}
	fetched, contentType := caller.fetchBytes(audioPath, http.StatusOK)
	if !bytes.Equal(fetched, ttsAudio) {
		t.Fatalf("stored assistant audio must be the provider bytes (got %d bytes, want %d)", len(fetched), len(ttsAudio))
	}
	if !strings.Contains(contentType, "wav") {
		t.Fatalf("content type: %q", contentType)
	}
	if ttsCalls != 1 {
		t.Fatalf("want exactly one TTS call, got %d", ttsCalls)
	}

	// Failure mapping: a provider that rejects the key yields an honest, classified error and no transcript.
	forbidden := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer forbidden.Close()
	_, failingServer, failingClient := newSpeechTestStack(t, databaseURL, forbidden.URL)
	resetOperations(t, st)
	admin2, _, caller2 := roleClients(t, failingClient, failingServer.URL)
	room203b := locationID(t, admin2, "ROOM-203")
	qr2 := admin2.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203b, "label": "M7 failing"}, http.StatusCreated)
	session2 := caller2.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr2.body["qr_token"]}, http.StatusCreated)
	caller2.token = digString(session2.body, "session_token")
	failed := caller2.upload("/api/v1/intake/recordings/transcribe", "audio/wav", nil, recording, http.StatusBadGateway)
	if got := digString(failed.body, "category"); got != "unauthorized" {
		t.Fatalf("failure category: %q", got)
	}
	if failed.body["transcript"] != nil {
		t.Fatal("a failed transcription must not return a transcript")
	}
	_ = url.Values{}
}
