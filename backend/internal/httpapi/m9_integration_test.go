package httpapi_test

// Integration coverage for gate M9: multilingual request extraction through the Sarvam chat model and
// per-language assistant voice. The provider is a local stub that imitates /v1/chat/completions and
// /text-to-speech, so these checks never touch the network or spend credit. They prove the server validates
// model proposals against the catalog, falls back to the catalog rules honestly, keeps the caller's original
// transcript and language on the ticket, and asks Bulbul v4 Flash for the right language persona.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/httpapi"
	"localhost/deskfirework/internal/store"
)

// newChatTestStack is newSpeechTestStack with the chat model configured, so the model extractor is wired.
func newChatTestStack(t *testing.T, databaseURL, baseURL string) (*store.Store, *httptest.Server, *client) {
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
			ChatModel:   "sarvam-105b",
		},
	}
	server := httptest.NewServer(httpapi.New(cfg, st, "integration-m9"))
	t.Cleanup(server.Close)
	return st, server, &client{t: t, base: server.URL, client: &http.Client{Timeout: 20 * time.Second}}
}

// lastUserContent returns the user message of an OpenAI-compatible chat request body.
func lastUserContent(t *testing.T, body map[string]any) string {
	t.Helper()
	messages, _ := body["messages"].([]any)
	for index := len(messages) - 1; index >= 0; index-- {
		entry, _ := messages[index].(map[string]any)
		if entry["role"] == "user" {
			content, _ := entry["content"].(string)
			return content
		}
	}
	t.Fatalf("chat request had no user message: %v", body)
	return ""
}

func TestGateM9MultilingualExtractionAndVoice(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	ctx := context.Background()

	ttsAudio := testWAV(8000, 150)
	var chatCalls int
	var ttsRequests []map[string]any
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("api-subscription-key") != stubSpeechKey {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
			return
		}
		switch r.URL.Path {
		case "/v1/chat/completions":
			chatCalls++
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("stub chat body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if body["model"] != "sarvam-105b" {
				t.Errorf("stub chat model: %v", body["model"])
			}
			if format, _ := body["response_format"].(map[string]any); format["type"] != "json_object" {
				t.Errorf("stub chat must request a JSON object: %v", body["response_format"])
			}
			userText := lastUserContent(t, body)
			content := ""
			switch {
			case strings.Contains(userText, "FAIL_PROVIDER"):
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"stub outage"}}`))
				return
			case strings.Contains(userText, "मुझे"):
				content = `{"language_code":"hi-IN","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two drinking water bottles for room","evidence_quote":"मुझे पीने के पानी की दो बोतलें चाहिए।","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":2,"reported_as":"पानी की बोतलें"}]}]}`
			case strings.Contains(userText, "இரண்டு"):
				content = `{"language_code":"ta-IN","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two drinking water bottles for room","evidence_quote":"எனக்கு இரண்டு தண்ணீர் பாட்டில் வேண்டும்","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":"2","reported_as":"தண்ணீர் பாட்டில்"}]}]}`
			case strings.Contains(userText, "വെള്ളം"):
				content = `{"language_code":"ml-IN","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Drinking water bottle for room","evidence_quote":"എനിക്ക് കുടിക്കാനുള്ള വെള്ളം ബോട്ടിൽ വേണം","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":null,"reported_as":"വെള്ളം ബോട്ടിൽ"}]}]}`
			case strings.Contains(userText, "paani"):
				content = `{"language_code":"hinglish","tasks":[{"service_code":"HK_ROOM_SUPPLY_DELIVERY","summary":"Two drinking water bottles for room","evidence_quote":"mujhe do paani ki bottle chahiye","urgency":"ROUTINE","items":[{"item_code":"WATER_BOTTLE","quantity":"2","reported_as":"paani ki bottle"}]}]}`
			default:
				// A model hallucinating a service that is not in the catalog must be dropped, not stored.
				content = `{"language_code":"en-IN","tasks":[{"service_code":"NOT_A_CATALOG_SERVICE","items":[]}]}`
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":    "chat-stub-1",
				"model": "sarvam-105b",
				"choices": []map[string]any{{
					"message": map[string]any{"role": "assistant", "content": content},
				}},
			})
		case "/text-to-speech":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("stub tts body: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			ttsRequests = append(ttsRequests, body)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"request_id": "tts-stub-m9",
				"audios":     []string{base64.StdEncoding.EncodeToString(ttsAudio)},
			})
		default:
			t.Errorf("unexpected provider path %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer stub.Close()

	st, server, client := newChatTestStack(t, databaseURL, stub.URL)
	resetOperations(t, st)
	admin, _, caller := roleClients(t, client, server.URL)
	admin.must("POST", "/api/v1/admin/synthetic/presence", map[string]any{}, http.StatusOK)

	room203 := locationID(t, admin, "ROOM-203")
	qr := admin.must("POST", "/api/v1/admin/qr-bindings", map[string]any{"location_id": room203, "label": "M9 multilingual"}, http.StatusCreated)
	callerSession := caller.must("POST", "/api/v1/intake/sessions", map[string]any{"qr_token": qr.body["qr_token"]}, http.StatusCreated)
	caller.token = digString(callerSession.body, "session_token")

	// ---- Hindi typed: Devanagari is read by the model, the facts are validated by the server -----------
	const hindiText = "मुझे पीने के पानी की दो बोतलें चाहिए।"
	hindi := caller.must("POST", "/api/v1/intake/drafts", map[string]any{"channel": "QR_TEXT", "transcript": hindiText}, http.StatusCreated)
	if got := digString(hindi.body, "draft", "intent"); got != "CREATE_REQUEST" {
		t.Fatalf("Hindi request must be understood: %s", truncate(hindi.raw))
	}
	if got := digString(hindi.body, "draft", "readiness"); got != "READY_TO_COMMIT" {
		t.Fatalf("Hindi request with two bottles must be ready to commit, got %s", got)
	}
	if got := digString(hindi.body, "draft", "tasks", "0", "service_code"); got != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("Hindi service: %q", got)
	}
	if got := digString(hindi.body, "draft", "tasks", "0", "items", "0", "item_code"); got != "WATER_BOTTLE" {
		t.Fatalf("Hindi item: %q", got)
	}
	if got := digFloat(hindi.body, "draft", "tasks", "0", "items", "0", "quantity"); got != 2 {
		t.Fatalf("Hindi quantity: %v", got)
	}
	if got := digString(hindi.body, "draft", "provenance", "extractor"); got != "sarvam-json-extractor" {
		t.Fatalf("extractor provenance: %q", got)
	}
	if got := digString(hindi.body, "draft", "provenance", "provider"); got != "sarvam" {
		t.Fatalf("provider provenance: %q", got)
	}
	if got := digString(hindi.body, "draft", "provenance", "model"); got != "sarvam-105b" {
		t.Fatalf("model provenance: %q", got)
	}
	if got := digString(hindi.body, "draft", "provenance", "language"); got != "hi-IN" {
		t.Fatalf("language provenance: %q", got)
	}
	if got := digString(hindi.body, "draft", "source_transcript"); got != hindiText {
		t.Fatalf("the caller's words must stay untouched: %q", got)
	}

	// Saving keeps the original transcript and language on the ticket beside the English summary.
	hindiID := digString(hindi.body, "draft", "draft_id")
	hindiRevision := int(digFloat(hindi.body, "draft", "revision"))
	committed := caller.must("POST", "/api/v1/intake/drafts/"+hindiID+"/commit", map[string]any{
		"expected_revision": hindiRevision, "idempotency_key": newKey(t),
	}, http.StatusCreated)
	if got := digString(committed.body, "tickets", "0", "status"); got != "ASSIGNED" {
		t.Fatalf("a water request with fresh presence must be assigned, got %s: %s", got, truncate(committed.raw))
	}
	publicRef := digString(committed.body, "tickets", "0", "public_ref")
	var originalLanguage, originalTranscript string
	if err := st.DB().QueryRowContext(ctx, `
		SELECT COALESCE(original_language, ''), COALESCE(original_transcript, '') FROM tickets WHERE public_ref = $1`, publicRef).
		Scan(&originalLanguage, &originalTranscript); err != nil {
		t.Fatalf("read ticket language: %v", err)
	}
	if originalLanguage != "Hindi" || originalTranscript != hindiText {
		t.Fatalf("ticket must keep the caller's language and words: language=%q transcript=%q", originalLanguage, originalTranscript)
	}

	// ---- Tamil typed: a numeric-string count from the model is still an explicit count -----------------
	tamil := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "எனக்கு இரண்டு தண்ணீர் பாட்டில் வேண்டும்",
	}, http.StatusCreated)
	if got := digString(tamil.body, "draft", "tasks", "0", "service_code"); got != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("Tamil service: %s", truncate(tamil.raw))
	}
	if got := digFloat(tamil.body, "draft", "tasks", "0", "items", "0", "quantity"); got != 2 {
		t.Fatalf("Tamil quantity: %v", got)
	}
	if got := digString(tamil.body, "draft", "provenance", "language"); got != "ta-IN" {
		t.Fatalf("Tamil language: %q", got)
	}
	if got := digString(tamil.body, "draft", "readiness"); got != "READY_TO_COMMIT" {
		t.Fatalf("Tamil readiness: %q", got)
	}

	// ---- Malayalam typed without a count: one quantity question, a Malayalam answer closes it ----------
	const malayalamText = "എനിക്ക് കുടിക്കാനുള്ള വെള്ളം ബോട്ടിൽ വേണം"
	malayalam := caller.must("POST", "/api/v1/intake/drafts", map[string]any{"channel": "QR_TEXT", "transcript": malayalamText}, http.StatusCreated)
	if got := digString(malayalam.body, "draft", "readiness"); got != "NEEDS_CLARIFICATION" {
		t.Fatalf("an unstated quantity must ask, got %q: %s", got, truncate(malayalam.raw))
	}
	if got := digString(malayalam.body, "draft", "next_question", "copy_key"); got != "ask.quantity" {
		t.Fatalf("want the quantity question, got %q", got)
	}
	malayalamID := digString(malayalam.body, "draft", "draft_id")
	answered := caller.must("POST", "/api/v1/intake/drafts/"+malayalamID+"/answers", map[string]any{
		"expected_revision": int(digFloat(malayalam.body, "draft", "revision")),
		"task_key":          digString(malayalam.body, "draft", "next_question", "task_key"),
		"field":             "quantity",
		"path":              digString(malayalam.body, "draft", "next_question", "path"),
		"answer_text":       "രണ്ട്",
	}, http.StatusOK)
	if got := digFloat(answered.body, "draft", "tasks", "0", "items", "0", "quantity"); got != 2 {
		t.Fatalf("a Malayalam quantity answer must resolve to 2, got %v: %s", got, truncate(answered.raw))
	}
	if got := digString(answered.body, "draft", "readiness"); got != "READY_TO_COMMIT" {
		t.Fatalf("Malayalam draft must be ready after the answer, got %q", got)
	}
	if got := digString(answered.body, "draft", "source_transcript"); got != malayalamText {
		t.Fatalf("the answer must not rewrite the original transcript: %q", got)
	}
	if got := digString(answered.body, "draft", "provenance", "language"); got != "ml-IN" {
		t.Fatalf("Malayalam language must survive the answer: %q", got)
	}

	// ---- Hinglish: Latin-script Hindi-English is understood and tagged hi-Latn -------------------------
	hinglish := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "mujhe do paani ki bottle chahiye",
	}, http.StatusCreated)
	if got := digString(hinglish.body, "draft", "tasks", "0", "service_code"); got != "HK_ROOM_SUPPLY_DELIVERY" {
		t.Fatalf("Hinglish service: %s", truncate(hinglish.raw))
	}
	if got := digFloat(hinglish.body, "draft", "tasks", "0", "items", "0", "quantity"); got != 2 {
		t.Fatalf("Hinglish quantity: %v", got)
	}
	if got := digString(hinglish.body, "draft", "provenance", "language"); got != "hi-Latn" {
		t.Fatalf("Hinglish language: %q", got)
	}

	// ---- honest fallbacks: an invented catalog code or a provider outage keeps the deterministic rules --
	invented := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "please bring 2 towels",
	}, http.StatusCreated)
	if got := digString(invented.body, "draft", "tasks", "0", "service_code"); got != "LINEN_DELIVERY" {
		t.Fatalf("an invented model code must fall back to the catalog rules: %s", truncate(invented.raw))
	}
	if got := digString(invented.body, "draft", "provenance", "provider"); got != "none" {
		t.Fatalf("rules fallback must be labelled as rules, got provider %q", got)
	}
	if got := digFloat(invented.body, "draft", "tasks", "0", "items", "0", "quantity"); got != 2 {
		t.Fatalf("rules fallback quantity: %v", got)
	}
	outage := caller.must("POST", "/api/v1/intake/drafts", map[string]any{
		"channel": "QR_TEXT", "transcript": "FAIL_PROVIDER please bring 2 towels",
	}, http.StatusCreated)
	if got := digString(outage.body, "draft", "tasks", "0", "service_code"); got != "LINEN_DELIVERY" {
		t.Fatalf("a provider outage must fall back to the catalog rules: %s", truncate(outage.raw))
	}
	if got := digString(outage.body, "draft", "provenance", "model"); got != "catalog-rules" {
		t.Fatalf("outage fallback model: %q", got)
	}
	if chatCalls < 5 {
		t.Fatalf("expected the model to be asked for each draft, got %d calls", chatCalls)
	}

	// ---- assistant voice follows the caller's language persona ---------------------------------------
	started := caller.must("POST", "/api/v1/intake/calls", map[string]any{"audio_mode": "NATIVE"}, http.StatusCreated)
	callID := digString(started.body, "call", "call_id")
	voiceCases := []struct {
		language    string
		text        string
		wantLang    string
		wantSpeaker string
	}{
		{"hi-IN", "दो तौलिए रूम 203 में भेजे जा रहे हैं।", "hi-IN", "shubh_hi_customer"},
		{"ta-IN", "இரண்டு துவாலைகள் அறை 203 க்கு அனுப்பப்படும்.", "ta-IN", "aravind_ta_ads"},
		{"ml-IN", "രണ്ട് ടവലുകൾ റൂം 203 ലേക്ക് അയക്കുന്നു.", "ml-IN", "sanchita_hi_assistant"},
		{"hi-Latn", "Do towel room 203 me bhej diye jayenge.", "en-IN", "shubh_enhi_ads"},
	}
	for _, tc := range voiceCases {
		before := len(ttsRequests)
		turn := caller.must("POST", "/api/v1/intake/calls/"+callID+"/assistant-text/"+newKey(t), map[string]any{
			"text": tc.text, "language_code": tc.language,
		}, http.StatusOK)
		if got := digString(turn.body, "segment_status"); got != "AVAILABLE" {
			t.Fatalf("%s assistant turn must be voiced: %s", tc.language, truncate(turn.raw))
		}
		if got := digString(turn.body, "language_code"); got != tc.wantLang {
			t.Fatalf("%s: response language %q, want %q", tc.language, got, tc.wantLang)
		}
		if got := digString(turn.body, "speaker"); got != tc.wantSpeaker {
			t.Fatalf("%s: response speaker %q, want %q", tc.language, got, tc.wantSpeaker)
		}
		if len(ttsRequests) != before+1 {
			t.Fatalf("%s: expected one TTS call", tc.language)
		}
		sent := ttsRequests[len(ttsRequests)-1]
		if sent["language_code"] != tc.wantLang || sent["speaker"] != tc.wantSpeaker || sent["text"] != tc.text {
			t.Fatalf("%s: TTS request %v", tc.language, sent)
		}
	}
}
