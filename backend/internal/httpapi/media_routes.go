package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/media"
	"localhost/deskfirework/internal/provider"
	"localhost/deskfirework/internal/store"
)

// Media wire contract used by the browser:
//   - recordings: POST raw bytes with Content-Type audio/*, X-Media-Key (UUID, stable across retries)
//                 and X-Duration-Ms (the declared capture length; a WAV header is authoritative)
//   - photos:     POST raw bytes with Content-Type image/*, X-Photo-Key (UUID) and X-File-Name
//
// Raw bodies keep the browser path simple and the tests honest: the bytes on disk are exactly the bytes
// the caller sent, and only the hash is stored with the metadata.

func readBody(r *http.Request, limit int64) ([]byte, error) {
	defer r.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > limit {
		return nil, media.ErrTooLarge
	}
	return payload, nil
}

// handleUploadRecording stores one caller recording privately.
func (s *Server) handleUploadRecording(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a recording belongs to the caller session that captured it")
		return
	}
	payload, err := readBody(r, media.MaxAudioBytes)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0]))
	duration, _ := strconv.Atoi(strings.TrimSpace(r.Header.Get("X-Duration-Ms")))
	mediaKey := strings.TrimSpace(r.Header.Get("X-Media-Key"))

	view, err := s.store.UploadRecording(r.Context(), *scope.caller, mediaKey, mediaType, duration, payload)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"recording": view,
		"notice":    "Stored privately as the caller's original bytes. Playback proves the bytes are served, not that audio was heard.",
	})
}

// handleDiscardRecording follows the retention rules and never hard-deletes a held object.
func (s *Server) handleDiscardRecording(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a caller session may discard only its own recording")
		return
	}
	view, err := s.store.DiscardRecording(r.Context(), scope.caller.SiteID, scope.caller.SessionID, r.PathValue("mediaID"))
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"recording": view,
		"notice":    "The object is marked for deletion. While cleanup is disabled by policy the bytes stay, and a legal hold always wins.",
	})
}

// handleTranscribeRecording is the stateless speech review. The bytes are validated by container first, then
// handed to the configured speech provider (Sarvam Saaras v4). Without a key the caller gets the labelled 503
// instead of invented text, so the caller keeps their own typed or edited words.
func (s *Server) handleTranscribeRecording(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "transcription is scoped to the caller session")
		return
	}
	payload, err := readBody(r, media.MaxAudioBytes)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	if len(payload) == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "no audio was sent")
		return
	}
	// Trust the bytes over the declared header: a sniffed container wins, and the declared type is the fallback
	// for formats the local sniffer does not name yet (the provider validates them).
	contentType := media.SniffType(payload)
	if contentType == "" {
		contentType = audioContentType(r.Header.Get("Content-Type"))
	}
	if !media.AudioTypes[contentType] && contentType != "audio/wav" {
		writeError(w, http.StatusUnsupportedMediaType, "invalid_request",
			"send an audio recording in a container the provider accepts (wav, webm, ogg, mp4/m4a, mp3)")
		return
	}
	s.transcribeWithProvider(w, r, payload, contentType)
}

func (s *Server) handleAttachRecording(w http.ResponseWriter, r *http.Request) {
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	var body struct {
		Transcript string `json:"transcript"`
	}
	_ = decodeJSON(r, &body)
	draft, err := s.store.AttachRecording(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID,
		r.PathValue("mediaID"), strings.TrimSpace(body.Transcript))
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": draft})
}

// handleUploadPhoto stores one reference photo privately. Its caption travels through the draft, and the
// image never enters extraction.
func (s *Server) handleUploadPhoto(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusForbidden, "forbidden", "a reference photo belongs to the caller session that captured it")
		return
	}
	payload, err := readBody(r, media.MaxPhotoBytes)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	mediaType := strings.ToLower(strings.TrimSpace(strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0]))
	view, err := s.store.UploadPhoto(r.Context(), *scope.caller, strings.TrimSpace(r.Header.Get("X-Photo-Key")),
		mediaType, r.Header.Get("X-File-Name"), payload)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"photo":  view,
		"notice": "The image is stored privately for human reference. It is never sent to the extraction model.",
	})
}

func (s *Server) handleAttachPhoto(w http.ResponseWriter, r *http.Request) {
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	var body struct {
		Caption string `json:"caption"`
	}
	_ = decodeJSON(r, &body)
	draft, err := s.store.AttachPhoto(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID,
		r.PathValue("photoID"), body.Caption)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": draft})
}

// handleCallerMedia lists the media attached to a request the caller owns.
func (s *Server) handleCallerMedia(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	view, err := s.store.CallerTicket(r.Context(), scope.caller.SiteID, scope.caller.SessionID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	recordings, photos, err := s.store.TicketMedia(r.Context(), scope.caller.SiteID, view.PublicRef)
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recordings": recordings, "photos": photos})
}

// handleStaffMedia lists the media of a request for the desk media review.
func (s *Server) handleStaffMedia(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	recordings, photos, err := s.store.TicketMedia(r.Context(), scope.principal.SiteID, r.PathValue("ref"))
	if err != nil {
		writeMediaError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"recordings": recordings,
		"photos":     photos,
		"notice":     "A successful response proves the stored bytes were served, not that a person heard them.",
	})
}

func (s *Server) handleStaffVoiceMedia(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	s.serveVoiceMedia(w, r, scope.principal.SiteID, "staff:"+strconv.Itoa(scope.principal.StaffID), "")
}

func (s *Server) handleCallerVoiceMedia(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	s.serveVoiceMedia(w, r, scope.caller.SiteID, "", scope.caller.SessionID)
}

func (s *Server) serveVoiceMedia(w http.ResponseWriter, r *http.Request, siteID string, staffScope string, callerSessionID string) {
	payload, mediaType, err := s.store.ReadVoiceMediaBytes(r.Context(), siteID, staffScope, r.PathValue("mediaID"), callerSessionID)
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

func (s *Server) handleStaffPhoto(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	s.servePhoto(w, r, scope.principal.SiteID, "staff:"+strconv.Itoa(scope.principal.StaffID), "")
}

func (s *Server) handleCallerPhoto(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	s.servePhoto(w, r, scope.caller.SiteID, "", scope.caller.SessionID)
}

func (s *Server) servePhoto(w http.ResponseWriter, r *http.Request, siteID string, staffScope string, callerSessionID string) {
	payload, mediaType, err := s.store.ReadPhotoBytes(r.Context(), siteID, staffScope, r.PathValue("photoID"), callerSessionID)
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

// handleCallerPolicy gives the caller the notice that applies to their own recording.
func (s *Server) handleCallerPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	policy, err := s.store.RecordingPolicy(r.Context(), scope.caller.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	notice := "Synthetic local demo: audio is stored on this machine only and no hospital retention policy is in force."
	if policy.PolicyMode != "UNCONFIGURED" && policy.Notice != "" {
		notice = policy.Notice
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"notice":          notice,
		"policy_mode":     policy.PolicyMode,
		"cleanup_enabled": policy.CleanupEnabled,
		"retention_days":  policy.RetentionDays,
		"urgent_help_set": policy.UrgentHelpLabel != "" || policy.UrgentHelpPhone != "",
		// Capability is reported, never assumed: the browser asks the server which provider is actually wired.
		"speech_provider":      speechProviderName(s.speech),
		"speech_stt_model":     s.speech.STTModel(),
		"speech_tts_model":     s.speech.TTSModel(),
		"speech_tts_languages": provider.SupportedTTSLanguages(),
		"speech_available":     s.speech.Configured(),
	})
}

// ---- recording policy (admin) ------------------------------------------------------------------

func (s *Server) handleRecordingPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	policy, err := s.store.RecordingPolicy(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	audit, err := s.store.MediaAudit(r.Context(), scope.principal.SiteID, 20)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policy": policy, "audit": audit})
}

func (s *Server) handleUpdateRecordingPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		PolicyMode      string `json:"policy_mode"`
		PolicyReference string `json:"policy_reference"`
		Notice          string `json:"recording_notice"`
		RetentionDays   *int   `json:"retention_days"`
		OrphanHours     *int   `json:"orphan_hours"`
		CleanupEnabled  bool   `json:"cleanup_enabled"`
		UrgentHelpLabel string `json:"urgent_help_label"`
		UrgentHelpPhone string `json:"urgent_help_phone"`
		ExpectedVersion int    `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	policy, err := s.store.UpdateRecordingPolicy(r.Context(), scope.principal.SiteID, scope.principal.StaffID, store.RecordingPolicyView{
		PolicyMode:      body.PolicyMode,
		PolicyReference: body.PolicyReference,
		Notice:          body.Notice,
		RetentionDays:   body.RetentionDays,
		OrphanHours:     body.OrphanHours,
		CleanupEnabled:  body.CleanupEnabled,
		UrgentHelpLabel: body.UrgentHelpLabel,
		UrgentHelpPhone: body.UrgentHelpPhone,
	}, body.ExpectedVersion)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policy": policy})
}

func (s *Server) handleCleanupPreview(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	preview, err := s.store.CleanupPreview(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview})
}

func (s *Server) handleRunCleanup(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	preview, err := s.store.RunCleanup(r.Context(), scope.principal.SiteID, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"preview": preview})
}

// writeMediaError maps media failures to stable API categories.
func writeMediaError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, media.ErrTooLarge):
		writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", err.Error())
	case errors.Is(err, media.ErrUnsupportedType):
		writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", err.Error())
	case errors.Is(err, media.ErrInvalidMedia):
		writeError(w, http.StatusBadRequest, "invalid_media", err.Error())
	default:
		writeStoreError(w, err)
	}
}
