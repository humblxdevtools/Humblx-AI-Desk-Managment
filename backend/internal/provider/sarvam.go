// Package provider holds the server-side AI provider adapters. A key never leaves the server: the browser only
// talks to this service, and every provider failure is classified so the UI can state honestly what happened.
//
// The Sarvam adapter follows the official documentation (https://docs.sarvam.ai):
//   - speech-to-text: POST /speech-to-text (multipart: model=saaras:v4, mode=transcribe, file)
//   - text-to-speech: POST /text-to-speech (JSON: text, language_code, model=bulbul:v4-flash, speaker)
//   - chat: POST /v1/chat/completions (OpenAI-compatible; model=sarvam-105b, reasoning off, JSON mode)
//   - auth header: api-subscription-key
package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const (
	// sarvamMaxTTSText is the documented 2,500 character ceiling, kept a little under to be safe.
	sarvamMaxTTSText = 2400
	// maxResponseBytes bounds how much of a provider response we ever read into memory.
	maxResponseBytes = 16 << 20
)

// Error is a classified provider failure. Category is stable and safe to show ("unauthorized",
// "credits_exhausted", "rate_limited", "invalid_request", "timeout", "unreachable", "provider_error").
type Error struct {
	Category string
	Status   int
	Detail   string
}

func (e *Error) Error() string {
	if e.Status > 0 {
		return fmt.Sprintf("sarvam %s (HTTP %d)", e.Category, e.Status)
	}
	return fmt.Sprintf("sarvam %s", e.Category)
}

// CategoryOf extracts the stable error category, or "" for a non-provider error.
func CategoryOf(err error) string {
	var providerErr *Error
	if errors.As(err, &providerErr) {
		return providerErr.Category
	}
	return ""
}

// Sarvam is the AI adapter: Saaras v4 for speech-to-text, Bulbul v4 Flash for text-to-speech and the
// Token Factory chat model (sarvam-105b) for multilingual request extraction.
type Sarvam struct {
	apiKey      string
	baseURL     string
	sttModel    string
	ttsModel    string
	ttsSpeaker  string
	ttsLanguage string
	chatModel   string
	client      *http.Client
}

// WithChatModel sets the Token Factory chat model used for extraction and returns the same adapter.
func (s *Sarvam) WithChatModel(model string) *Sarvam {
	s.chatModel = strings.TrimSpace(model)
	return s
}

// ttsLanguages are the eleven language codes Bulbul v4 Flash accepts, plus the internal hi-Latn tag for
// Latin-script Hinglish. The persona names are the Bulbul v4 Flash speakers documented for a customer-care
// assistant per language (https://docs.sarvam.ai/api-reference/text-to-speech/convert).
var ttsPersonaByLanguage = map[string]string{
	"hi-IN": "shubh_hi_customer",
	"ta-IN": "aravind_ta_ads",
	"ml-IN": "sanchita_hi_assistant", // Malayalam works with any v4 persona; the language code picks Malayalam.
	"bn-IN": "roopa_bn_conversational",
	"gu-IN": "pooja_gu_customer",
	"kn-IN": "chaitra_kn_conversation",
	"mr-IN": "ishita_mr_conversational",
	"od-IN": "sanchita_hi_assistant",
	"pa-IN": "anand_pa_customer",
	"te-IN": "kavitha_te_conversation",
}

// hinglishSpeaker is the English-Hindi code-mixed persona used for Latin-script Hinglish text.
const hinglishSpeaker = "shubh_enhi_ads"

// SupportedTTSLanguages lists the language tags Synthesize accepts beyond the configured default.
func SupportedTTSLanguages() []string {
	return []string{"bn-IN", "en-IN", "gu-IN", "hi-IN", "hi-Latn", "kn-IN", "ml-IN", "mr-IN", "od-IN", "pa-IN", "ta-IN", "te-IN"}
}

// voiceFor resolves the language tag and speaker persona for one synthesis request. An empty or unknown tag
// keeps the configured default; hi-Latn (Latin-script Hinglish) uses the code-mixed enhi persona with the
// Indian English language code because the written text is Latin script.
func (s *Sarvam) voiceFor(languageCode string) (string, string) {
	tag := canonicalLanguageTag(languageCode)
	if tag == "" {
		return s.ttsLanguage, s.ttsSpeaker
	}
	if tag == s.ttsLanguage || tag == "en-IN" {
		return s.ttsLanguage, s.ttsSpeaker
	}
	if tag == "hi-Latn" {
		return "en-IN", hinglishSpeaker
	}
	// Romanized Tamil/Malayalam text gets the same answer copy as the native language (the approved dictionary
	// strings are written in the native script), so the voice is the native one for that language.
	if strings.HasSuffix(tag, "-Latn") {
		native := strings.TrimSuffix(tag, "-Latn") + "-IN"
		if persona, ok := ttsPersonaByLanguage[native]; ok {
			return native, persona
		}
		return s.ttsLanguage, s.ttsSpeaker
	}
	if !strings.HasPrefix(s.ttsModel, "bulbul:v4") {
		// Named v3 speakers are shared across languages; keep the configured voice and set the language.
		return tag, s.ttsSpeaker
	}
	if persona, ok := ttsPersonaByLanguage[tag]; ok {
		return tag, persona
	}
	return s.ttsLanguage, s.ttsSpeaker
}

// canonicalLanguageTag normalises a language tag like "hi-in", "ta_IN" or "hi-Latn" to its documented form.
// It returns "" for blank input.
func canonicalLanguageTag(raw string) string {
	trimmed := strings.TrimSpace(strings.ReplaceAll(raw, "_", "-"))
	if trimmed == "" {
		return ""
	}
	parts := strings.Split(trimmed, "-")
	language := strings.ToLower(parts[0])
	script := ""
	region := ""
	for _, part := range parts[1:] {
		switch len(part) {
		case 4:
			script = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
		case 2:
			region = strings.ToUpper(part)
		}
	}
	if language == "hi" && script == "Latn" {
		return "hi-Latn"
	}
	if region == "" {
		return language
	}
	return language + "-" + region
}

// NewSarvam builds the adapter. An empty key yields a struct whose Configured() is false and which never calls
// the network.
func NewSarvam(apiKey, baseURL, sttModel, ttsModel, ttsSpeaker, ttsLanguage string) *Sarvam {
	return &Sarvam{
		apiKey:      strings.TrimSpace(apiKey),
		baseURL:     strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		sttModel:    strings.TrimSpace(sttModel),
		ttsModel:    strings.TrimSpace(ttsModel),
		ttsSpeaker:  strings.TrimSpace(ttsSpeaker),
		ttsLanguage: strings.TrimSpace(ttsLanguage),
		client:      &http.Client{Timeout: 60 * time.Second},
	}
}

// Configured reports whether a key is present. No network call is made to find out.
func (s *Sarvam) Configured() bool {
	return s != nil && s.apiKey != ""
}

// STTModel, TTSModel and ChatModel are safe to show in the UI and in health output.
func (s *Sarvam) STTModel() string  { return s.sttModel }
func (s *Sarvam) TTSModel() string  { return s.ttsModel }
func (s *Sarvam) ChatModel() string { return s.chatModel }

// ChatResult is one OpenAI-compatible chat completion answer.
type ChatResult struct {
	Content   string
	RequestID string
	Model     string
}

// Chat asks the Token Factory chat model for a JSON answer with reasoning turned off. The documented
// OpenAI-compatible endpoint is /v1/chat/completions and the only models it serves are sarvam-105b and
// sarvam-105b-conversations; response_format json_object guarantees valid JSON rather than prose.
func (s *Sarvam) Chat(ctx context.Context, system, user string) (ChatResult, error) {
	if !s.Configured() || s.chatModel == "" {
		return ChatResult{}, &Error{Category: "not_configured", Detail: "no chat model is configured"}
	}
	requestBody, err := json.Marshal(map[string]any{
		"model": s.chatModel,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
		"temperature":      0.1,
		"reasoning_effort": nil,
		"response_format":  map[string]string{"type": "json_object"},
	})
	if err != nil {
		return ChatResult{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/v1/chat/completions", bytes.NewReader(requestBody))
	if err != nil {
		return ChatResult{}, err
	}
	request.Header.Set("api-subscription-key", s.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	payload, err := s.do(request)
	if err != nil {
		return ChatResult{}, err
	}
	var parsed struct {
		ID      string `json:"id"`
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return ChatResult{}, &Error{Category: "provider_error", Detail: "the provider response was not JSON"}
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return ChatResult{}, &Error{Category: "provider_error", Detail: "the provider returned no chat content"}
	}
	return ChatResult{Content: strings.TrimSpace(parsed.Choices[0].Message.Content), RequestID: parsed.ID, Model: parsed.Model}, nil
}

// Transcript is the successful speech-to-text result.
type Transcript struct {
	Text         string `json:"transcript"`
	LanguageCode string `json:"language_code"`
	RequestID    string `json:"request_id"`
}

// Synthesis is the successful text-to-speech result: the decoded WAV bytes plus the language and voice that
// produced them.
type Synthesis struct {
	Audio        []byte
	RequestID    string
	LanguageCode string
	Speaker      string
}

// Transcribe sends one recording (30 seconds or less) to Saaras v4 and returns its transcript in the spoken
// language. The bytes are sent as-is; the caller has already checked the container.
func (s *Sarvam) Transcribe(ctx context.Context, audio []byte, contentType string) (Transcript, error) {
	if !s.Configured() {
		return Transcript{}, &Error{Category: "not_configured"}
	}
	if len(audio) == 0 {
		return Transcript{}, &Error{Category: "invalid_request", Detail: "no audio was sent"}
	}
	filename := "recording" + extensionFor(contentType)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("model", s.sttModel); err != nil {
		return Transcript{}, err
	}
	if err := writer.WriteField("mode", "transcribe"); err != nil {
		return Transcript{}, err
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return Transcript{}, err
	}
	if _, err := part.Write(audio); err != nil {
		return Transcript{}, err
	}
	if err := writer.Close(); err != nil {
		return Transcript{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/speech-to-text", &body)
	if err != nil {
		return Transcript{}, err
	}
	request.Header.Set("api-subscription-key", s.apiKey)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Accept", "application/json")

	payload, err := s.do(request)
	if err != nil {
		return Transcript{}, err
	}
	var parsed struct {
		RequestID    string `json:"request_id"`
		Transcript   string `json:"transcript"`
		LanguageCode string `json:"language_code"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return Transcript{}, &Error{Category: "provider_error", Detail: "the provider response was not JSON"}
	}
	return Transcript{Text: strings.TrimSpace(parsed.Transcript), LanguageCode: parsed.LanguageCode, RequestID: parsed.RequestID}, nil
}

// Synthesize converts one short assistant reply to WAV with Bulbul v4 Flash. An empty or unknown language
// falls back to the configured default; hi-IN, ta-IN, ml-IN (and the other documented codes) pick that
// language's voice persona.
func (s *Sarvam) Synthesize(ctx context.Context, text, languageCode string) (Synthesis, error) {
	if !s.Configured() {
		return Synthesis{}, &Error{Category: "not_configured"}
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return Synthesis{}, &Error{Category: "invalid_request", Detail: "text is required"}
	}
	if len(trimmed) > sarvamMaxTTSText {
		trimmed = trimmed[:sarvamMaxTTSText]
	}
	resolvedLanguage, speaker := s.voiceFor(languageCode)
	requestBody, err := json.Marshal(map[string]any{
		"text":               trimmed,
		"language_code":      resolvedLanguage,
		"model":              s.ttsModel,
		"speaker":            speaker,
		"output_audio_codec": "wav",
	})
	if err != nil {
		return Synthesis{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/text-to-speech", bytes.NewReader(requestBody))
	if err != nil {
		return Synthesis{}, err
	}
	request.Header.Set("api-subscription-key", s.apiKey)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")

	payload, err := s.do(request)
	if err != nil {
		return Synthesis{}, err
	}
	var parsed struct {
		RequestID string   `json:"request_id"`
		Audios    []string `json:"audios"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return Synthesis{}, &Error{Category: "provider_error", Detail: "the provider response was not JSON"}
	}
	if len(parsed.Audios) == 0 {
		return Synthesis{}, &Error{Category: "provider_error", Detail: "the provider returned no audio"}
	}
	audio, err := base64.StdEncoding.DecodeString(parsed.Audios[0])
	if err != nil || len(audio) == 0 {
		return Synthesis{}, &Error{Category: "provider_error", Detail: "the provider audio was not valid base64"}
	}
	if len(audio) < 12 || string(audio[0:4]) != "RIFF" || string(audio[8:12]) != "WAVE" {
		return Synthesis{}, &Error{Category: "provider_error", Detail: "the provider audio was not a WAV container"}
	}
	return Synthesis{Audio: audio, RequestID: parsed.RequestID, LanguageCode: resolvedLanguage, Speaker: speaker}, nil
}

// do sends one authenticated request and classifies every failure, so no caller sees a raw transport error.
func (s *Sarvam) do(request *http.Request) ([]byte, error) {
	response, err := s.client.Do(request)
	if err != nil {
		var netErr interface{ Timeout() bool }
		if errors.As(err, &netErr) && netErr.Timeout() {
			return nil, &Error{Category: "timeout", Detail: "the speech provider did not answer in time"}
		}
		return nil, &Error{Category: "unreachable", Detail: "the speech provider could not be reached"}
	}
	defer response.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if readErr != nil {
		return nil, &Error{Category: "provider_error", Status: response.StatusCode, Detail: "the provider response was interrupted"}
	}
	if response.StatusCode >= 200 && response.StatusCode < 300 {
		return body, nil
	}
	return nil, classifyError(response.StatusCode, body)
}

func classifyError(status int, body []byte) *Error {
	detail := providerMessage(body)
	classified := &Error{Status: status, Detail: detail}
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		classified.Category = "unauthorized"
		classified.Detail = "the provider rejected the configured key"
	case status == http.StatusPaymentRequired:
		classified.Category = "credits_exhausted"
		classified.Detail = "the provider account has no remaining credit"
	case status == http.StatusTooManyRequests:
		classified.Category = "rate_limited"
	case status == http.StatusBadRequest || status == http.StatusUnprocessableEntity:
		classified.Category = "invalid_request"
	default:
		classified.Category = "provider_error"
	}
	if classified.Detail == "" {
		classified.Detail = http.StatusText(status)
	}
	return classified
}

// providerMessage pulls a short human message out of the provider's JSON error shape without echoing the body.
func providerMessage(body []byte) string {
	var parsed struct {
		Detail  json.RawMessage `json:"detail"`
		Message string          `json:"message"`
		Error   json.RawMessage `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ""
	}
	if parsed.Message != "" {
		return limit(parsed.Message, 240)
	}
	// error may be an object {message, code} or a string.
	var asObject struct {
		Message string `json:"message"`
	}
	if len(parsed.Error) > 0 && json.Unmarshal(parsed.Error, &asObject) == nil && asObject.Message != "" {
		return limit(asObject.Message, 240)
	}
	var asString string
	if len(parsed.Error) > 0 && json.Unmarshal(parsed.Error, &asString) == nil && asString != "" {
		return limit(asString, 240)
	}
	// detail may be a string or an array of validation entries.
	var detailString string
	if len(parsed.Detail) > 0 && json.Unmarshal(parsed.Detail, &detailString) == nil && detailString != "" {
		return limit(detailString, 240)
	}
	if len(parsed.Detail) > 0 {
		return limit(string(parsed.Detail), 240)
	}
	return ""
}

func limit(value string, max int) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > max {
		return trimmed[:max]
	}
	return trimmed
}

func extensionFor(contentType string) string {
	base := strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0]))
	switch base {
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav"
	case "audio/webm", "video/webm":
		return ".webm"
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/mp4", "audio/x-m4a":
		return ".m4a"
	case "audio/ogg":
		return ".ogg"
	case "audio/flac":
		return ".flac"
	case "audio/aac":
		return ".aac"
	case "audio/aiff":
		return ".aiff"
	case "audio/amr":
		return ".amr"
	case "audio/x-ms-wma":
		return ".wma"
	default:
		if ext := filepath.Ext(base); ext != "" {
			return ext
		}
		return ".wav"
	}
}
