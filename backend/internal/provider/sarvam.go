// Package provider holds the server-side AI provider adapters. A key never leaves the server: the browser only
// talks to this service, and every provider failure is classified so the UI can state honestly what happened.
//
// The Sarvam adapter follows the official documentation (https://docs.sarvam.ai):
//   - speech-to-text: POST /speech-to-text (multipart: model=saaras:v4, mode=transcribe, file)
//   - text-to-speech: POST /text-to-speech (JSON: text, language_code, model=bulbul:v4-flash, speaker)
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

// Sarvam is the speech adapter: Saaras v4 for speech-to-text and Bulbul v4 Flash for text-to-speech.
type Sarvam struct {
	apiKey      string
	baseURL     string
	sttModel    string
	ttsModel    string
	ttsSpeaker  string
	ttsLanguage string
	client      *http.Client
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

// STTModel and TTSModel are safe to show in the UI and in health output.
func (s *Sarvam) STTModel() string { return s.sttModel }
func (s *Sarvam) TTSModel() string { return s.ttsModel }

// Transcript is the successful speech-to-text result.
type Transcript struct {
	Text         string `json:"transcript"`
	LanguageCode string `json:"language_code"`
	RequestID    string `json:"request_id"`
}

// Synthesis is the successful text-to-speech result: the decoded WAV bytes.
type Synthesis struct {
	Audio     []byte
	RequestID string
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

// Synthesize converts one short assistant reply to WAV with Bulbul v4 Flash. An empty language falls back to
// the configured default.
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
	if strings.TrimSpace(languageCode) == "" {
		languageCode = s.ttsLanguage
	}
	requestBody, err := json.Marshal(map[string]any{
		"text":               trimmed,
		"language_code":      languageCode,
		"model":              s.ttsModel,
		"speaker":            s.ttsSpeaker,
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
	return Synthesis{Audio: audio, RequestID: parsed.RequestID}, nil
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
