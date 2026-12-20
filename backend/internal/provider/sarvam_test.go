package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"localhost/deskfirework/internal/config"
)

func tinyWAV() []byte {
	const sampleRate = 8000
	const samples = 400 // 50 ms of silence is plenty for a container check
	dataSize := samples * 2
	buffer := bytes.NewBuffer(nil)
	buffer.WriteString("RIFF")
	_ = binary.Write(buffer, binary.LittleEndian, uint32(36+dataSize))
	buffer.WriteString("WAVE")
	buffer.WriteString("fmt ")
	_ = binary.Write(buffer, binary.LittleEndian, uint32(16)) // PCM chunk size
	_ = binary.Write(buffer, binary.LittleEndian, uint16(1))  // PCM format
	_ = binary.Write(buffer, binary.LittleEndian, uint16(1))  // mono
	_ = binary.Write(buffer, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(buffer, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(buffer, binary.LittleEndian, uint16(2))
	_ = binary.Write(buffer, binary.LittleEndian, uint16(16))
	buffer.WriteString("data")
	_ = binary.Write(buffer, binary.LittleEndian, uint32(dataSize))
	buffer.Write(make([]byte, dataSize))
	return buffer.Bytes()
}

func TestTranscribeSendsDocumentedMultipartAndParsesResponse(t *testing.T) {
	var (
		gotModel, gotMode, gotFile string
		gotKey                     string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/speech-to-text" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method %s", r.Method)
		}
		gotKey = r.Header.Get("api-subscription-key")
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			t.Errorf("multipart parse: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotModel = r.FormValue("model")
		gotMode = r.FormValue("mode")
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Errorf("file part: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer file.Close()
		body, _ := io.ReadAll(file)
		gotFile = header.Filename + ":" + string(body)
		_, _ = w.Write([]byte(`{"request_id":"req-1","transcript":"  Please bring two towels  ","language_code":"en-IN"}`))
	}))
	defer server.Close()

	adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")
	result, err := adapter.Transcribe(context.Background(), []byte("RIFFxxxxWAVE"), "audio/wav")
	if err != nil {
		t.Fatalf("transcribe: %v", err)
	}
	if gotKey != "test-key" {
		t.Fatalf("auth header missing or wrong: %q", gotKey)
	}
	if gotModel != "saaras:v4" {
		t.Fatalf("model field: %q", gotModel)
	}
	if gotMode != "transcribe" {
		t.Fatalf("mode field: %q", gotMode)
	}
	if !strings.HasPrefix(gotFile, "recording.wav:") {
		t.Fatalf("file part: %q", gotFile)
	}
	if result.Text != "Please bring two towels" || result.LanguageCode != "en-IN" || result.RequestID != "req-1" {
		t.Fatalf("unexpected transcript: %+v", result)
	}
}

func TestSynthesizeSendsJSONAndDecodesWav(t *testing.T) {
	wav := tinyWAV()
	var sent map[string]any
	var gotKey string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/text-to-speech" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		gotKey = r.Header.Get("api-subscription-key")
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&sent); err != nil {
			t.Errorf("json body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"request_id": "req-tts-1",
			"audios":     []string{base64.StdEncoding.EncodeToString(wav)},
		})
	}))
	defer server.Close()

	adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")
	result, err := adapter.Synthesize(context.Background(), "Please bring two towels to room 204.", "")
	if err != nil {
		t.Fatalf("synthesize: %v", err)
	}
	if gotKey != "test-key" {
		t.Fatalf("auth header: %q", gotKey)
	}
	if sent["text"] != "Please bring two towels to room 204." {
		t.Fatalf("text not sent: %v", sent["text"])
	}
	if sent["model"] != "bulbul:v4-flash" || sent["speaker"] != "shubh_enhi_ads" || sent["language_code"] != "en-IN" {
		t.Fatalf("unexpected model fields: %v", sent)
	}
	if !bytes.Equal(result.Audio, wav) || result.RequestID != "req-tts-1" {
		t.Fatalf("audio not returned verbatim")
	}
}

func TestSynthesizeRejectsNonWavAudio(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"request_id": "req-2",
			"audios":     []string{base64.StdEncoding.EncodeToString([]byte("not a wav container"))},
		})
	}))
	defer server.Close()
	adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")
	if _, err := adapter.Synthesize(context.Background(), "hello", ""); CategoryOf(err) != "provider_error" {
		t.Fatalf("expected provider_error, got %v", err)
	}
}

func TestErrorsAreClassified(t *testing.T) {
	cases := []struct {
		status int
		body   string
		want   string
	}{
		{http.StatusForbidden, `{"error":{"message":"invalid api key","code":"invalid_api_key"}}`, "unauthorized"},
		{http.StatusUnauthorized, `{"message":"unauthorized"}`, "unauthorized"},
		{http.StatusPaymentRequired, `{"error":{"message":"insufficient credits"}}`, "credits_exhausted"},
		{http.StatusTooManyRequests, `{"message":"rate limit"}`, "rate_limited"},
		{http.StatusBadRequest, `{"detail":"Invalid model"}`, "invalid_request"},
		{http.StatusInternalServerError, `{"message":"boom"}`, "provider_error"},
	}
	for _, tc := range cases {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")
		_, err := adapter.Transcribe(context.Background(), []byte("RIFFxxxxWAVE"), "audio/wav")
		if got := CategoryOf(err); got != tc.want {
			t.Errorf("status %d: want category %q, got %q (%v)", tc.status, tc.want, got, err)
		}
		server.Close()
	}
}

func TestNotConfiguredNeverCallsNetwork(t *testing.T) {
	hits := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	adapter := NewSarvam("", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")
	if adapter.Configured() {
		t.Fatal("empty key must not be configured")
	}
	if _, err := adapter.Transcribe(context.Background(), []byte("RIFFxxxxWAVE"), "audio/wav"); CategoryOf(err) != "not_configured" {
		t.Fatalf("expected not_configured, got %v", err)
	}
	if hits != 0 {
		t.Fatalf("no network call may be made without a key, got %d", hits)
	}
}

func TestSynthesizePicksLanguagePersona(t *testing.T) {
	wav := tinyWAV()
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = map[string]any{}
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&sent); err != nil {
			t.Errorf("json body: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"request_id": "req-tts-lang",
			"audios":     []string{base64.StdEncoding.EncodeToString(wav)},
		})
	}))
	defer server.Close()
	adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN")

	cases := []struct {
		language    string
		wantLang    string
		wantSpeaker string
	}{
		{"hi-IN", "hi-IN", "shubh_hi_customer"},
		{"ta-IN", "ta-IN", "aravind_ta_ads"},
		{"ml-IN", "ml-IN", "sanchita_hi_assistant"},
		{"hi-Latn", "en-IN", hinglishSpeaker},
		{"hi-in", "hi-IN", "shubh_hi_customer"},
		{"", "en-IN", "shubh_enhi_ads"},
		{"xx-XX", "en-IN", "shubh_enhi_ads"},
	}
	for _, tc := range cases {
		if _, err := adapter.Synthesize(context.Background(), "hello", tc.language); err != nil {
			t.Fatalf("synthesize %q: %v", tc.language, err)
		}
		if sent["language_code"] != tc.wantLang || sent["speaker"] != tc.wantSpeaker {
			t.Fatalf("language %q: want %s/%s, got %v/%v", tc.language, tc.wantLang, tc.wantSpeaker, sent["language_code"], sent["speaker"])
		}
	}
}

func TestChatSendsDocumentedRequestAndParsesContent(t *testing.T) {
	var (
		sent   map[string]any
		gotKey string
		path   string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		gotKey = r.Header.Get("api-subscription-key")
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&sent); err != nil {
			t.Errorf("json body: %v", err)
		}
		if _, present := sent["reasoning_effort"]; !present {
			t.Errorf("reasoning_effort must be sent explicitly (null turns reasoning off)")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":    "req-chat-1",
			"model": "sarvam-105b",
			"choices": []map[string]any{{
				"message": map[string]any{"role": "assistant", "content": `{"language_code":"hi-IN","tasks":[]}`},
			}},
		})
	}))
	defer server.Close()

	adapter := NewSarvam("test-key", server.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN").WithChatModel("sarvam-105b")
	result, err := adapter.Chat(context.Background(), "system prompt", "user text")
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if path != "/v1/chat/completions" || gotKey != "test-key" {
		t.Fatalf("unexpected path %q or auth %q", path, gotKey)
	}
	if sent["model"] != "sarvam-105b" || sent["reasoning_effort"] != nil {
		t.Fatalf("unexpected model fields: %v", sent)
	}
	format, _ := sent["response_format"].(map[string]any)
	if format["type"] != "json_object" {
		t.Fatalf("response_format must ask for a JSON object: %v", sent["response_format"])
	}
	if messages, _ := sent["messages"].([]any); len(messages) != 2 {
		t.Fatalf("one system and one user message expected: %v", sent["messages"])
	}
	if result.Content != `{"language_code":"hi-IN","tasks":[]}` || result.RequestID != "req-chat-1" {
		t.Fatalf("unexpected chat result: %+v", result)
	}

	// A rejected key on the chat endpoint is classified like every other provider failure, never echoed.
	rejecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key","code":"invalid_api_key_error"}}`))
	}))
	defer rejecting.Close()
	rejected := NewSarvam("bad-key", rejecting.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN").WithChatModel("sarvam-105b")
	if _, err := rejected.Chat(context.Background(), "s", "u"); CategoryOf(err) != "unauthorized" {
		t.Fatalf("want unauthorized, got %v", err)
	}
	// No chat model means no call is attempted.
	if _, err := NewSarvam("test-key", rejecting.URL, "saaras:v4", "bulbul:v4-flash", "shubh_enhi_ads", "en-IN").Chat(context.Background(), "s", "u"); CategoryOf(err) != "not_configured" {
		t.Fatalf("want not_configured without a chat model, got %v", err)
	}
}

// TestLiveSarvamSmoke is the one bounded provider check. It runs only when SARVAM_SMOKE=1 is set and reads the
// key from the local .env through config.Load; the key is never printed or written to the evidence file.
// It makes two paid calls: one Bulbul v4 Flash synthesis and one Saaras v4 transcription of that same clip.
func TestLiveSarvamSmoke(t *testing.T) {
	if os.Getenv("SARVAM_SMOKE") != "1" {
		t.Skip("set SARVAM_SMOKE=1 to run the bounded live Sarvam smoke check")
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if !cfg.Sarvam.Configured() {
		t.Fatal("SARVAM_API_KEY is not set; the live smoke check needs a key in .env or the environment")
	}
	adapter := NewSarvam(cfg.Sarvam.APIKey, cfg.Sarvam.BaseURL, cfg.Sarvam.STTModel, cfg.Sarvam.TTSModel, cfg.Sarvam.TTSSpeaker, cfg.Sarvam.TTSLanguage)

	synth, err := adapter.Synthesize(context.Background(), "Please bring two towels to room two zero four.", "")
	if err != nil {
		t.Fatalf("live tts failed: %v", err)
	}
	t.Logf("tts: model=%s bytes=%d request=%s", adapter.TTSModel(), len(synth.Audio), synth.RequestID)

	if dir := os.Getenv("SARVAM_SMOKE_OUT"); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err == nil {
			_ = os.WriteFile(dir+"/sarvam-tts-sample.wav", synth.Audio, 0o600)
		}
	}

	transcript, err := adapter.Transcribe(context.Background(), synth.Audio, "audio/wav")
	if err != nil {
		t.Fatalf("live stt failed: %v", err)
	}
	t.Logf("stt: model=%s chars=%d language=%s request=%s transcript=%q", adapter.STTModel(), len(transcript.Text), transcript.LanguageCode, transcript.RequestID, transcript.Text)
	if strings.TrimSpace(transcript.Text) == "" {
		t.Fatal("live stt returned an empty transcript")
	}
}
