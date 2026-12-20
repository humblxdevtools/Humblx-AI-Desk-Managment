package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"localhost/deskfirework/internal/media"
	"localhost/deskfirework/internal/provider"
)

// Bounded call budgets: a recording review waits at most 45 seconds and an assistant voice line 20 seconds, so a
// slow provider can never hold a caller request open indefinitely.
const (
	sttTimeout = 45 * time.Second
	ttsTimeout = 20 * time.Second
)

// speechProviderName reports the wired provider, or "none" when no key is configured.
func speechProviderName(adapter *provider.Sarvam) string {
	if adapter != nil && adapter.Configured() {
		return "sarvam"
	}
	return "none"
}

// writeSpeechError maps a classified provider failure onto an honest HTTP answer. It never echoes the key or
// the raw provider body.
func writeSpeechError(w http.ResponseWriter, err error, bytesReceived int) {
	var providerErr *provider.Error
	category := provider.CategoryOf(err)
	detail := "the speech provider could not complete the request"
	if errors.As(err, &providerErr) && providerErr.Detail != "" {
		detail = providerErr.Detail
	}
	status := http.StatusBadGateway
	code := "provider_error"
	switch category {
	case "not_configured":
		status = http.StatusServiceUnavailable
		code = "provider_unavailable"
		detail = "No speech provider is configured in this build, so no transcript was produced. Your recording and your own text are both kept."
	case "unauthorized":
		status = http.StatusBadGateway
		detail = "The configured speech provider key was rejected. Check SARVAM_API_KEY on the server."
	case "credits_exhausted":
		status = http.StatusBadGateway
		detail = "The speech provider account has no remaining credit."
	case "rate_limited":
		status = http.StatusTooManyRequests
		code = "provider_rate_limited"
		detail = "The speech provider is rate limiting this account. Try again shortly."
	case "timeout":
		status = http.StatusGatewayTimeout
		code = "provider_timeout"
		detail = "The speech provider did not answer in time."
	case "invalid_request":
		status = http.StatusUnprocessableEntity
		code = "provider_rejected_audio"
	}
	writeJSON(w, status, map[string]any{
		"error":          code,
		"category":       category,
		"message":        detail,
		"transcript":     nil,
		"bytes_received": bytesReceived,
		"capability":     "unavailable",
	})
}

// transcribeWithProvider is the stateless recording review: when a key is configured it asks Saaras v4 and
// returns the transcript; without one the caller gets the labelled 503 and keeps its own words.
func (s *Server) transcribeWithProvider(w http.ResponseWriter, r *http.Request, audio []byte, contentType string) {
	if !s.speech.Configured() {
		writeSpeechError(w, &provider.Error{Category: "not_configured"}, len(audio))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), sttTimeout)
	defer cancel()

	result, err := s.speech.Transcribe(ctx, audio, contentType)
	if err != nil {
		writeSpeechError(w, err, len(audio))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"transcript":     result.Text,
		"language_code":  result.LanguageCode,
		"provider":       "sarvam",
		"model":          s.speech.STTModel(),
		"request_id":     result.RequestID,
		"bytes_received": len(audio),
		"capability":     "supported",
	})
}

// synthesizeAssistantAudio asks Bulbul v4 Flash for the assistant words in the caller's language (hi-IN,
// ta-IN, ml-IN, hi-Latn for Hinglish, ...; empty keeps the configured default voice). It returns WAV bytes,
// the request id and the language/speaker actually used, or a classified error the caller route turns into an
// honest TEXT_ONLY fallback.
func (s *Server) synthesizeAssistantAudio(ctx context.Context, text, languageCode string) (provider.Synthesis, string, error) {
	if !s.speech.Configured() {
		return provider.Synthesis{}, "", &provider.Error{Category: "not_configured"}
	}
	ttsCtx, cancel := context.WithTimeout(ctx, ttsTimeout)
	defer cancel()
	result, err := s.speech.Synthesize(ttsCtx, text, languageCode)
	if err != nil {
		return provider.Synthesis{}, "", err
	}
	if !mediaAudioContainer(result.Audio) {
		return provider.Synthesis{}, result.RequestID, &provider.Error{Category: "provider_error", Detail: "the provider returned audio that is not a WAV container"}
	}
	return result, result.RequestID, nil
}

// mediaAudioContainer trusts the same sniffer the media store uses, so a provider cannot smuggle another
// container in as WAV.
func mediaAudioContainer(audio []byte) bool {
	return strings.EqualFold(media.SniffType(audio), "audio/wav")
}

// audioContentType normalises the request content type into one of the container types the adapter and the
// media store both understand.
func audioContentType(header string) string {
	base := strings.ToLower(strings.TrimSpace(strings.SplitN(header, ";", 2)[0]))
	if base == "" {
		return "audio/wav"
	}
	return base
}
