package httpapi

import (
	"net/http"
	"regexp"
	"strings"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/intake"
	"localhost/deskfirework/internal/store"
)

// handleCallerSessionExchange turns a scanned QR token into a scoped caller session.
func (s *Server) handleCallerSessionExchange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		QRToken string `json:"qr_token"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(body.QRToken) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "qr_token is required")
		return
	}
	session, err := s.store.ExchangeQR(r.Context(), s.cfg.SyntheticSiteCode, body.QRToken)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"session": callerPayload(session), "session_token": session.Token})
}

func callerPayload(session store.CallerSession) map[string]any {
	return map[string]any{
		"session_id":              session.SessionID,
		"expires_at":              session.ExpiresAt,
		"location_id":             session.LocationID,
		"location_label":          session.LocationLabel,
		"location_kind":           session.LocationKind,
		"requires_room_selection": session.RequiresRoomChoice,
		"qr_label":                session.QRLabel,
	}
}

func (s *Server) handleCallerCurrent(w http.ResponseWriter, r *http.Request) {
	scope := principalScope(r)
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": callerPayload(*scope.caller)})
}

func (s *Server) handleCallerRenew(w http.ResponseWriter, r *http.Request) {
	scope := principalScope(r)
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	session, err := s.store.RenewCallerSession(r.Context(), scope.caller.Token)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": callerPayload(session)})
}

func principalScope(r *http.Request) scope { return principalFrom(r.Context()) }

// draftScopeInput is the shared ownership context for draft writes.
func draftScopeInput(r *http.Request) (siteID, intakeSessionID, staffAccountID, locale string) {
	scope := principalFrom(r.Context())
	switch {
	case scope.caller != nil:
		return scope.caller.SiteID, scope.caller.SessionID, "", ""
	case scope.principal != nil:
		return scope.principal.SiteID, scope.principal.IntakeSession, scope.principal.AccountID, ""
	default:
		return "", "", "", ""
	}
}

func (s *Server) handleCreateDraft(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Channel      string `json:"channel"`
		Transcript   string `json:"transcript"`
		ServiceCode  string `json:"service_code"`
		LocationID   string `json:"location_id"`
		LanguageHint string `json:"language_hint"`
		Priority     string `json:"priority"`
		PriorityNote string `json:"priority_note"`
		Instructions string `json:"instructions"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(body.Transcript) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "transcript is required")
		return
	}

	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	if siteID == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no session scope")
		return
	}

	channel, ok := parseChannel(body.Channel)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_request", "channel must be DESK_TYPING, QR_TEXT, QR_RECORDING or QR_CALL")
		return
	}
	if staffAccountID == "" && channel == domain.ChannelDeskTyping {
		writeError(w, http.StatusForbidden, "forbidden", "manual intake requires a staff session")
		return
	}
	if staffAccountID != "" && channel != domain.ChannelDeskTyping {
		// Staff may only create manual drafts; caller routes stay caller-owned.
		writeError(w, http.StatusForbidden, "forbidden", "staff sessions create manual drafts only")
		return
	}

	var (
		locationID         string
		receptionMode      bool
		requiresRoomChoice bool
	)
	if scope := principalFrom(r.Context()); scope.caller != nil {
		if trusted := store.TrustedLocation(*scope.caller); trusted != nil {
			locationID = trusted.LocationID
		}
		receptionMode = scope.caller.RequiresRoomChoice
		requiresRoomChoice = scope.caller.RequiresRoomChoice
	}
	if body.LocationID != "" {
		if staffAccountID == "" {
			writeError(w, http.StatusForbidden, "forbidden", "only a staff session may choose a location directly")
			return
		}
		locationID = body.LocationID
		receptionMode = false
		requiresRoomChoice = false
	}

	draft, err := s.store.CreateDraft(r.Context(), store.CreateDraftInput{
		SiteID:             siteID,
		IntakeSessionID:    intakeSessionID,
		StaffAccountID:     staffAccountID,
		Channel:            channel,
		Text:               body.Transcript,
		ServiceCodeHint:    body.ServiceCode,
		LocationOverrideID: locationID,
		ReceptionMode:      receptionMode,
		RequiresRoomChoice: requiresRoomChoice,
		Actor:              actorFor(staffAccountID),
		UrgencyHint:        body.Priority,
		UrgencyNote:        body.PriorityNote,
		InstructionsHint:   body.Instructions,
		LanguageHint:       body.LanguageHint,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"draft": draft})
}

func actorFor(staffAccountID string) string {
	if staffAccountID != "" {
		return "STAFF"
	}
	return "CALLER"
}

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// isUUID keeps client-generated keys compatible with the stored UUID columns.
func isUUID(value string) bool { return uuidRE.MatchString(strings.TrimSpace(value)) }

func parseChannel(value string) (domain.IntakeChannel, bool) {
	switch domain.IntakeChannel(strings.ToUpper(strings.TrimSpace(value))) {
	case domain.ChannelDeskTyping:
		return domain.ChannelDeskTyping, true
	case domain.ChannelQRText:
		return domain.ChannelQRText, true
	case domain.ChannelQRRecording:
		return domain.ChannelQRRecording, true
	case domain.ChannelQRCall:
		return domain.ChannelQRCall, true
	default:
		return "", false
	}
}

func (s *Server) handleReadDraft(w http.ResponseWriter, r *http.Request) {
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	record, err := s.store.LoadDraft(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": record.Draft, "expires_at": record.ExpiresAt})
}

func (s *Server) handleAnswer(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ExpectedRevision int      `json:"expected_revision"`
		TaskKey          string   `json:"task_key"`
		Field            string   `json:"field"`
		Path             string   `json:"path"`
		AnswerText       string   `json:"answer_text"`
		Quantity         *float64 `json:"quantity"`
		Channel          string   `json:"channel"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(body.AnswerText) == "" && body.Quantity == nil {
		writeError(w, http.StatusBadRequest, "invalid_request", "answer_text or quantity is required")
		return
	}
	if body.Field == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "field is required")
		return
	}

	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	draft, err := s.store.AnswerDraft(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID,
		body.ExpectedRevision, intake.Answer{
			Field:    body.Field,
			TaskKey:  body.TaskKey,
			Path:     body.Path,
			Text:     body.AnswerText,
			Quantity: body.Quantity,
		}, actorFor(staffAccountID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": draft, "replayed": false})
}

func (s *Server) handleConfirm(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ExpectedRevision int `json:"expected_revision"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	draft, err := s.store.ConfirmDraft(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID,
		body.ExpectedRevision, actorFor(staffAccountID))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"draft": draft})
}

func (s *Server) handleCommit(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ExpectedRevision int    `json:"expected_revision"`
		IdempotencyKey   string `json:"idempotency_key"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(body.IdempotencyKey) == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "idempotency_key is required")
		return
	}
	// The stored key is a UUID, so the wire value must be one: the caller generates it and reuses it on retry.
	if !isUUID(body.IdempotencyKey) {
		writeError(w, http.StatusBadRequest, "invalid_request", "idempotency_key must be a UUID")
		return
	}
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	result, err := s.store.CommitDraft(r.Context(), siteID, r.PathValue("id"), intakeSessionID, staffAccountID,
		body.ExpectedRevision, body.IdempotencyKey)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	status := http.StatusCreated
	if result.Replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, result)
}

func (s *Server) handleSubmission(w http.ResponseWriter, r *http.Request) {
	siteID, intakeSessionID, staffAccountID, _ := draftScopeInput(r)
	_ = siteID
	result, err := s.store.SubmissionByKey(r.Context(), intakeSessionID, staffAccountID, r.PathValue("key"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleCallerTickets(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	tickets, err := s.store.CallerTickets(r.Context(), scope.caller.SiteID, scope.caller.SessionID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": tickets, "total": len(tickets)})
}

func (s *Server) handleCallerTicket(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	ticket, err := s.store.CallerTicket(r.Context(), scope.caller.SiteID, scope.caller.SessionID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleMarkUrgent(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.caller == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no caller session")
		return
	}
	ticket, err := s.store.MarkUrgent(r.Context(), scope.caller.SiteID, scope.caller.SessionID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}
