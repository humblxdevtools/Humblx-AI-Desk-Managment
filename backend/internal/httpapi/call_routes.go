package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/provider"
	"localhost/deskfirework/internal/store"
)

// M4 browser Call routes. The caller session owns the archive; the desk reads it through the committed
// request. Turn audio arrives as raw bytes with a stable turn id, exactly like a recording.

func (s *Server) handleStartCall(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a call belongs to the caller session that started it")
		return
	}
	var body struct {
		AudioMode string `json:"audio_mode"`
	}
	_ = decodeJSON(r, &body)
	mode := strings.ToUpper(strings.TrimSpace(body.AudioMode))
	if mode == "" {
		// This local build has no speech provider, so browser voice is the honest default.
		mode = "NATIVE"
	}
	view, err := s.store.CreateCall(r.Context(), *scope.caller, mode)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"call":   view,
		"notice": "Capability notice: this build serves no assistant audio, so assistant turns are saved as the text that was shown and spoken locally by the browser.",
	})
}

func (s *Server) handleReadCall(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	view, err := s.callScope(r, r.PathValue("callID"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = scope
	writeJSON(w, http.StatusOK, map[string]any{"call": view})
}

func (s *Server) handleCallRecap(w http.ResponseWriter, r *http.Request) {
	if _, err := s.callScope(r, r.PathValue("callID")); err != nil {
		writeStoreError(w, err)
		return
	}
	scope := principalFrom(r.Context())
	siteID, callerSession, staffScope := "", "", "staff"
	if scope.caller != nil {
		siteID, callerSession, staffScope = scope.caller.SiteID, scope.caller.SessionID, ""
	} else if scope.principal != nil {
		siteID = scope.principal.SiteID
	}
	recap, err := s.store.Recap(r.Context(), siteID, r.PathValue("callID"), callerSession, staffScope)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, recap)
}

// callScope resolves the scope the caller token gives and loads the archive.
func (s *Server) callScope(r *http.Request, callID string) (store.CallView, error) {
	scope := principalFrom(r.Context())
	if scope.caller != nil {
		return s.store.LoadCall(r.Context(), scope.caller.SiteID, callID, scope.caller.SessionID, "")
	}
	if scope.principal != nil {
		return s.store.LoadCall(r.Context(), scope.principal.SiteID, callID, "", "staff")
	}
	return store.CallView{}, store.ErrNotFound
}

func (s *Server) handleCallerTurn(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a caller turn belongs to its own session")
		return
	}
	payload, err := readBody(r, mediaMaxAudioBytes())
	if err != nil {
		writeMediaError(w, err)
		return
	}
	duration, _ := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Duration-Ms")))
	offset, _ := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Offset-Ms")))
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0]))
	if len(payload) == 0 {
		mediaType = ""
	}

	view, err := s.store.AppendCallerTurn(r.Context(), *scope.caller, r.PathValue("callID"), store.CallerTurnInput{
		TurnID:     r.PathValue("turnID"),
		Text:       r.Header.Get("X-Turn-Text"),
		MediaType:  mediaType,
		DurationMs: duration,
		OffsetMs:   offset,
		Language:   r.Header.Get("X-Turn-Language"),
		Bytes:      payload,
	})
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"call":   view,
		"notice": "A caller turn without bytes is saved as text only; the archive says so instead of claiming audio.",
	})
}

func (s *Server) handleAssistantTurn(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "an assistant turn belongs to the caller session")
		return
	}
	payload, err := readBody(r, mediaMaxAudioBytes())
	if err != nil {
		writeMediaError(w, err)
		return
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0]))
	if len(payload) == 0 {
		// No assistant bytes were sent, so this turn is the served text and the archive labels it TEXT_ONLY.
		// Provider-voiced assistant turns arrive through assistant-text, where the server stores the audio.
		view, err := s.store.AppendAssistantTurn(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
			r.Header.Get("X-Turn-Text"), nil, "", "", "")
		if err != nil {
			writeMediaError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"call":           view,
			"segment_status": "TEXT_ONLY",
			"notice":         "No assistant audio provider is configured, so this turn is labelled TEXT_ONLY: the exact assistant words were shown and spoken locally.",
		})
		return
	}
	view, err := s.store.AppendAssistantTurn(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
		r.Header.Get("X-Turn-Text"), payload, mediaType, "CLIENT", "")
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"call": view})
}

func (s *Server) handleAssistantTextTurn(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "an assistant turn belongs to the caller session")
		return
	}
	var body struct {
		Text         string `json:"text"`
		LanguageCode string `json:"language_code"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "text is required for a text turn")
		return
	}

	// With a configured speech provider the assistant words become the original assistant audio for this turn,
	// voiced in the caller's language when the client names it (hi-IN, ta-IN, ml-IN, hi-Latn for Hinglish);
	// without one (or if the provider fails) the turn stays text only and says exactly why.
	if s.speech.Configured() {
		synth, requestID, synthErr := s.synthesizeAssistantAudio(r.Context(), text, body.LanguageCode)
		if synthErr == nil && len(synth.Audio) > 0 {
			view, err := s.store.AppendAssistantTurn(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
				text, synth.Audio, "audio/wav", "SARVAM", s.speech.TTSModel())
			if err != nil {
				writeMediaError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"call":           view,
				"segment_status": "AVAILABLE",
				"provider":       "sarvam",
				"model":          s.speech.TTSModel(),
				"language_code":  synth.LanguageCode,
				"speaker":        synth.Speaker,
				"request_id":     requestID,
				"audio_path":     "/api/v1/intake/calls/" + r.PathValue("callID") + "/audio/" + r.PathValue("turnID"),
			})
			return
		}
		view, err := s.store.AppendAssistantTurn(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
			text, nil, "", "NONE", "")
		if err != nil {
			writeMediaError(w, err)
			return
		}
		category := provider.CategoryOf(synthErr)
		if category == "" {
			category = "provider_error"
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"call":           view,
			"segment_status": "TEXT_ONLY",
			"provider_error": map[string]any{
				"category": category,
				"message":  "the assistant voice provider could not synthesise this line",
			},
			"notice": "The assistant voice provider could not synthesise this line, so the turn is labelled TEXT_ONLY: the exact assistant words were shown.",
		})
		return
	}

	view, err := s.store.AppendAssistantTurn(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
		text, nil, "", "NONE", "")
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"call":           view,
		"segment_status": "TEXT_ONLY",
		"notice":         "No assistant voice provider is configured, so this turn is labelled TEXT_ONLY: the exact assistant words were shown.",
	})
}

func (s *Server) handleCallPlayback(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a playback decision belongs to the caller session")
		return
	}
	var body struct {
		State    string `json:"state"`
		PlayedMs int    `json:"played_ms"`
	}
	_ = decodeJSON(r, &body)
	view, err := s.store.RecordCallPlayback(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("turnID"),
		strings.ToUpper(strings.TrimSpace(body.State)), body.PlayedMs)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"call":   view,
		"notice": "A playback decision records what the app delivered, not what a person heard.",
	})
}

func (s *Server) handleCallAudio(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	siteID, callerSession, staffScope := "", "", ""
	if scope.caller != nil {
		siteID, callerSession = scope.caller.SiteID, scope.caller.SessionID
	} else if scope.principal != nil {
		siteID, staffScope = scope.principal.SiteID, "staff"
	}
	payload, mediaType, err := s.store.ReadCallSegmentBytes(r.Context(), siteID, r.PathValue("callID"),
		r.PathValue("turnID"), callerSession, staffScope)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func (s *Server) handleBindCallDraft(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a call binding belongs to the caller session")
		return
	}
	view, err := s.store.BindCallToDraft(r.Context(), *scope.caller, r.PathValue("callID"), r.PathValue("draftID"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"call": view})
}

func (s *Server) handleEndCall(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "End call belongs to the caller session")
		return
	}
	var body struct {
		ExpectedTurns int `json:"expected_turns"`
	}
	_ = decodeJSON(r, &body)
	view, err := s.store.EndCall(r.Context(), *scope.caller, r.PathValue("callID"), body.ExpectedTurns)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"call":   view,
		"notice": "End call grants save intent for a fixed room. General Desk still needs its recap confirmation, and the coverage above says exactly what the archive holds.",
	})
}

// handleStaffCallArchives lists the archives of a committed request for the desk review.
func (s *Server) handleStaffCallArchives(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	archives, err := s.store.StaffCallArchive(r.Context(), scope.principal.SiteID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"archives": archives,
		"notice":   "Every segment is labelled with what was actually stored: an available original, or the text that was served.",
	})
}

// handleStaffCallAudio serves one archive segment to the desk, after checking the request link.
func (s *Server) handleStaffCallAudio(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	payload, mediaType, err := s.store.StaffCallSegmentBytes(r.Context(), scope.principal.SiteID, r.PathValue("ref"),
		r.PathValue("callID"), r.PathValue("turnID"))
	if err != nil {
		writeMediaError(w, err)
		return
	}
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(payload)
}

func mediaMaxAudioBytes() int64 { return 10 * 1024 * 1024 }
