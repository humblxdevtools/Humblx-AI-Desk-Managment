// Package httpapi mounts the same-origin JSON API and serves the built browser bundle.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/extraction"
	"localhost/deskfirework/internal/provider"
	"localhost/deskfirework/internal/store"
)

type Server struct {
	cfg     config.Config
	store   *store.Store
	buildID string
	handler http.Handler
	// speech is the server-side Sarvam adapter: Saaras v4 for speech-to-text, Bulbul v4 Flash for
	// text-to-speech and sarvam-105b for multilingual request extraction. Without a configured key it never
	// calls the network and every caller route keeps its honest 503.
	speech *provider.Sarvam
}

func New(cfg config.Config, st *store.Store, buildID string) *Server {
	s := &Server{
		cfg:     cfg,
		store:   st,
		buildID: buildID,
		speech: provider.NewSarvam(cfg.Sarvam.APIKey, cfg.Sarvam.BaseURL, cfg.Sarvam.STTModel,
			cfg.Sarvam.TTSModel, cfg.Sarvam.TTSSpeaker, cfg.Sarvam.TTSLanguage).WithChatModel(cfg.Sarvam.ChatModel),
	}
	// With a key and a chat model the store asks the model to read caller text in any supported language;
	// the extractor validates every proposed fact against the catalog and the catalog rules stay the fallback.
	if s.speech.Configured() && s.speech.ChatModel() != "" {
		modelExtractor := extraction.New(func(ctx context.Context, system, user string) (string, string, error) {
			result, err := s.speech.Chat(ctx, system, user)
			if err != nil {
				return "", "", err
			}
			return result.Content, result.RequestID, nil
		}, s.speech.ChatModel())
		st.SetModelExtractor(modelExtractor.Extract)
	}
	mux := http.NewServeMux()

	// Service
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/v1/demo", s.handleDemo)
	mux.HandleFunc("POST /api/v1/demo/sessions", s.handleDemoSession)

	// Staff sessions and desk reads
	mux.HandleFunc("POST /api/v1/staff/sessions", s.handleStaffLogin)
	mux.HandleFunc("GET /api/v1/staff/sessions/current", s.staff(s.handleStaffCurrent, ""))
	mux.HandleFunc("DELETE /api/v1/staff/sessions/current", s.handleStaffLogout)
	mux.HandleFunc("GET /api/v1/admin/locations", s.staff(s.handleAdminLocations, store.CapLocationsRead))
	mux.HandleFunc("PATCH /api/v1/admin/locations/{id}", s.staff(s.handleUpdateLocation, store.CapLocationsWrite))
	mux.HandleFunc("POST /api/v1/admin/locations", s.staff(s.handleUpdateLocation, store.CapLocationsWrite))
	mux.HandleFunc("GET /api/v1/admin/catalog", s.staff(s.handleAdminCatalog, store.CapCatalogRead))
	mux.HandleFunc("GET /api/v1/admin/qr-bindings", s.staff(s.handleListQR, store.CapAdminRead))
	mux.HandleFunc("POST /api/v1/admin/qr-bindings", s.staff(s.handleIssueQR, store.CapQRWrite))
	mux.HandleFunc("POST /api/v1/admin/qr-bindings/{id}/revoke", s.staff(s.handleRevokeQR, store.CapQRWrite))
	mux.HandleFunc("POST /api/v1/admin/synthetic/presence", s.staff(s.handleRefreshPresence, store.CapAdminWrite))

	// Caller intake
	mux.HandleFunc("POST /api/v1/intake/sessions", s.handleCallerSessionExchange)
	mux.HandleFunc("GET /api/v1/intake/sessions/current", s.caller(s.handleCallerCurrent))
	mux.HandleFunc("POST /api/v1/intake/sessions/current/activity", s.caller(s.handleCallerRenew))
	mux.HandleFunc("POST /api/v1/intake/drafts", s.intake(s.handleCreateDraft))
	mux.HandleFunc("GET /api/v1/intake/drafts/{id}", s.intake(s.handleReadDraft))
	mux.HandleFunc("POST /api/v1/intake/drafts/{id}/answers", s.intake(s.handleAnswer))
	mux.HandleFunc("POST /api/v1/intake/drafts/{id}/confirm", s.intake(s.handleConfirm))
	mux.HandleFunc("POST /api/v1/intake/drafts/{id}/commit", s.intake(s.handleCommit))
	mux.HandleFunc("GET /api/v1/intake/submissions/{key}", s.intake(s.handleSubmission))
	mux.HandleFunc("POST /api/v1/intake/drafts/{id}/recordings/{mediaID}", s.intake(s.handleAttachRecording))
	mux.HandleFunc("POST /api/v1/intake/drafts/{id}/photos/{photoID}", s.intake(s.handleAttachPhoto))
	mux.HandleFunc("POST /api/v1/intake/recordings", s.caller(s.handleUploadRecording))
	mux.HandleFunc("DELETE /api/v1/intake/recordings/{mediaID}", s.caller(s.handleDiscardRecording))
	mux.HandleFunc("POST /api/v1/intake/recordings/transcribe", s.caller(s.handleTranscribeRecording))
	mux.HandleFunc("POST /api/v1/intake/photos", s.caller(s.handleUploadPhoto))
	mux.HandleFunc("GET /api/v1/intake/recording-policy", s.caller(s.handleCallerPolicy))

	// Browser Call (gate M4)
	mux.HandleFunc("POST /api/v1/intake/calls", s.caller(s.handleStartCall))
	mux.HandleFunc("GET /api/v1/intake/calls/{callID}", s.caller(s.handleReadCall))
	mux.HandleFunc("GET /api/v1/intake/calls/{callID}/recap", s.caller(s.handleCallRecap))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/caller/{turnID}", s.caller(s.handleCallerTurn))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/assistant/{turnID}", s.caller(s.handleAssistantTurn))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/assistant-text/{turnID}", s.caller(s.handleAssistantTextTurn))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/playback/{turnID}", s.caller(s.handleCallPlayback))
	mux.HandleFunc("GET /api/v1/intake/calls/{callID}/audio/{turnID}", s.caller(s.handleCallAudio))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/drafts/{draftID}", s.caller(s.handleBindCallDraft))
	mux.HandleFunc("POST /api/v1/intake/calls/{callID}/end", s.caller(s.handleEndCall))
	mux.HandleFunc("GET /api/v1/tickets/{ref}/call-archives", s.staff(s.handleStaffCallArchives, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/tickets/{ref}/call-archives/{callID}/{turnID}", s.staff(s.handleStaffCallAudio, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/intake/tickets/{ref}/media", s.caller(s.handleCallerMedia))
	mux.HandleFunc("GET /api/v1/intake/tickets/{ref}/voice-media/{mediaID}", s.caller(s.handleCallerVoiceMedia))
	mux.HandleFunc("GET /api/v1/intake/tickets/{ref}/photos/{photoID}", s.caller(s.handleCallerPhoto))
	mux.HandleFunc("GET /api/v1/tickets/{ref}/media", s.staff(s.handleStaffMedia, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/tickets/{ref}/voice-media/{mediaID}", s.staff(s.handleStaffVoiceMedia, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/tickets/{ref}/photos/{photoID}", s.staff(s.handleStaffPhoto, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/admin/recording-policy", s.staff(s.handleRecordingPolicy, store.CapAdminRead))
	mux.HandleFunc("PUT /api/v1/admin/recording-policy", s.staff(s.handleUpdateRecordingPolicy, store.CapAdminWrite))
	mux.HandleFunc("GET /api/v1/admin/recording-policy/cleanup", s.staff(s.handleCleanupPreview, store.CapAdminRead))
	mux.HandleFunc("POST /api/v1/admin/recording-policy/cleanup", s.staff(s.handleRunCleanup, store.CapAdminWrite))
	mux.HandleFunc("GET /api/v1/admin/caller-session-policy", s.staff(s.handleCallerSessionPolicy, store.CapAdminRead))
	mux.HandleFunc("PUT /api/v1/admin/caller-session-policy", s.staff(s.handleUpdateCallerSessionPolicy, store.CapAdminWrite))
	mux.HandleFunc("GET /api/v1/admin/sla/policies", s.staff(s.handleSLAPolicies, store.CapAdminRead))
	mux.HandleFunc("POST /api/v1/admin/sla/policies", s.staff(s.handleCreateSLAPolicy, store.CapAdminWrite))

	// Presentation (gate M5)
	mux.HandleFunc("GET /api/v1/intake/copy", s.handleCopyLocales)
	mux.HandleFunc("GET /api/v1/intake/copy/{locale}", s.handleCopyDictionary)
	mux.HandleFunc("GET /api/v1/intake/tickets", s.caller(s.handleCallerTickets))
	mux.HandleFunc("GET /api/v1/intake/tickets/{ref}", s.caller(s.handleCallerTicket))
	mux.HandleFunc("POST /api/v1/intake/tickets/{ref}/urgent", s.caller(s.handleMarkUrgent))

	// Desk console
	mux.HandleFunc("GET /api/v1/operator/tickets", s.staff(s.handleOperatorTickets, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/operator/tickets/filter-options", s.staff(s.handleTicketFilterOptions, store.CapTicketsRead))
	mux.HandleFunc("GET /api/v1/operator/tickets/{ref}", s.staff(s.handleStaffTicket, store.CapTicketsRead))
	mux.HandleFunc("POST /api/v1/operator/tickets/{ref}/actions/{action}", s.staff(s.handleOperatorAction, store.CapTicketsWrite))
	mux.HandleFunc("POST /api/v1/operator/tickets/{ref}/notes", s.staff(s.handleAddNote, store.CapTicketsWrite))
	mux.HandleFunc("POST /api/v1/operator/tickets/{ref}/tasks/{taskID}/correction", s.staff(s.handleCorrectTask, store.CapTicketsWrite))
	mux.HandleFunc("GET /api/v1/operator/dashboard", s.staff(s.handleDashboard, store.CapTicketsRead))

	// Assignment and routing (gate M2)
	mux.HandleFunc("GET /api/v1/assignment/tasks/{id}/candidates", s.staff(s.handleAssignmentOptions, store.CapTicketsWrite))
	mux.HandleFunc("POST /api/v1/assignment/tasks/{id}/owner", s.staff(s.handleAssignOwner, store.CapTicketsWrite))
	mux.HandleFunc("POST /api/v1/assignment/tasks/{id}/route", s.staff(s.handleRetryAssignment, store.CapTicketsWrite))
	mux.HandleFunc("POST /api/v1/assignment/tickets/{ref}/ai-route", s.staff(s.handleAIRouteTicket, store.CapTicketsWrite))
	mux.HandleFunc("GET /api/v1/admin/assignment/teams", s.staff(s.handleTeamOptions, store.CapAdminRead))
	mux.HandleFunc("POST /api/v1/admin/assignment/teams", s.staff(s.handleUpsertTeam, store.CapAdminWrite))
	mux.HandleFunc("PATCH /api/v1/admin/assignment/teams/{id}", s.staff(s.handleUpsertTeam, store.CapAdminWrite))
	mux.HandleFunc("GET /api/v1/admin/assignment/profiles", s.staff(s.handleAssignmentProfiles, store.CapAdminRead))
	mux.HandleFunc("PUT /api/v1/admin/assignment/profiles/{id}", s.staff(s.handleUpdateAssignmentProfile, store.CapAdminWrite))
	mux.HandleFunc("POST /api/v1/admin/catalog-editor/service", s.staff(s.handleUpsertService, store.CapCatalogWrite))
	mux.HandleFunc("PUT /api/v1/admin/catalog-editor/service/{id}", s.staff(s.handleUpsertService, store.CapCatalogWrite))
	mux.HandleFunc("POST /api/v1/admin/catalog-editor/item", s.staff(s.handleUpsertItem, store.CapCatalogWrite))
	mux.HandleFunc("PUT /api/v1/admin/catalog-editor/item/{id}", s.staff(s.handleUpsertItem, store.CapCatalogWrite))
	mux.HandleFunc("GET /api/v1/admin/catalog/routes", s.staff(s.handleServiceRoutes, store.CapCatalogRead))
	mux.HandleFunc("PUT /api/v1/admin/catalog/{id}/routing", s.staff(s.handleUpdateRouting, store.CapCatalogWrite))

	// Runner console and shared notifications
	mux.HandleFunc("GET /api/v1/runner/tasks", s.staff(s.handleRunnerTasks, store.CapTicketsRead))
	mux.HandleFunc("POST /api/v1/runner/tasks/{id}/actions/{action}", s.staff(s.handleRunnerAction, store.CapTicketsWrite))
	mux.HandleFunc("GET /api/v1/runner/notifications", s.staff(s.handleNotifications, store.CapTicketsRead))
	mux.HandleFunc("POST /api/v1/runner/notifications/{id}/read", s.staff(s.handleNotificationRead, store.CapTicketsRead))

	mux.HandleFunc("/api/", s.handleUnknownAPI)
	mux.HandleFunc("/", s.handleSPA)

	s.handler = logRequests(mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

// ---- middleware -----------------------------------------------------------------------------

type contextKey string

const scopeKey contextKey = "scope"

// scope carries whichever principal the token resolved to: staff or caller.
type scope struct {
	principal *store.Principal
	caller    *store.CallerSession
}

func withScope(ctx context.Context, value scope) context.Context {
	return context.WithValue(ctx, scopeKey, value)
}

func principalFrom(ctx context.Context) scope {
	value, _ := ctx.Value(scopeKey).(scope)
	return value
}

// staff resolves a staff bearer token and enforces a capability.
func (s *Server) staff(next http.HandlerFunc, capability string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "a staff session token is required")
			return
		}
		principal, err := s.store.StaffSession(r.Context(), token)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "the staff session is not valid")
			return
		}
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", "staff sign-in could not be checked; try again")
			return
		}
		if capability != "" && !principal.Has(capability) {
			writeError(w, http.StatusForbidden, "forbidden", "this account does not hold "+capability)
			return
		}
		ctx := withScope(r.Context(), scope{principal: &principal})
		next(w, r.WithContext(ctx))
	}
}

// caller resolves a caller token for read/track routes.
func (s *Server) caller(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, ok := s.resolveCaller(w, r)
		if !ok {
			return
		}
		ctx := withScope(r.Context(), scope{caller: &session})
		next(w, r.WithContext(ctx))
	}
}

// intake accepts either a caller session or a staff session, because both write drafts.
func (s *Server) intake(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "a session token is required")
			return
		}
		if principal, err := s.store.StaffSession(r.Context(), token); err == nil {
			ctx := withScope(r.Context(), scope{principal: &principal})
			next(w, r.WithContext(ctx))
			return
		}
		session, err := s.store.CallerSessionByToken(r.Context(), token)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "the session is not valid")
			return
		}
		ctx := withScope(r.Context(), scope{caller: &session})
		next(w, r.WithContext(ctx))
	}
}

func (s *Server) resolveCaller(w http.ResponseWriter, r *http.Request) (store.CallerSession, bool) {
	token := bearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "a caller session token is required")
		return store.CallerSession{}, false
	}
	session, err := s.store.CallerSessionByToken(r.Context(), token)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "the caller session is not valid or has expired")
		return store.CallerSession{}, false
	}
	return session, true
}

func bearerToken(r *http.Request) string {
	header := r.Header.Get("Authorization")
	if header != "" {
		parts := strings.SplitN(header, " ", 2)
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return strings.TrimSpace(parts[1])
		}
	}
	return strings.TrimSpace(r.Header.Get("X-Session-Token"))
}

// ---- shared responses -----------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": code, "message": message})
}

// writeStoreError maps store errors to stable API error categories.
func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "the resource is not available in this scope")
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, "stale_or_conflict", err.Error())
	case errors.Is(err, store.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
	default:
		log.Printf("store error: %v", err)
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
	}
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

// ---- service routes -------------------------------------------------------------------------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	mediaOK, mediaDetail := s.store.MediaAvailable()
	health, err := s.store.Health(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ready":    false,
			"database": "unavailable",
			"build":    s.buildID,
			"error":    err.Error(),
		})
		return
	}
	transcription := "unavailable: no speech provider is configured in this build"
	if s.speech.Configured() {
		transcription = "configured: Sarvam " + s.speech.STTModel() + " (speech-to-text) and " + s.speech.TTSModel() + " (assistant voice)"
	}
	extractionState := "unavailable: no chat model is configured, so request extraction uses the English catalog rules"
	if s.speech.Configured() && s.speech.ChatModel() != "" {
		extractionState = "configured: Sarvam " + s.speech.ChatModel() + " (multilingual request extraction, server-validated)"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":                    health.Connected,
		"database":                 "connected",
		"migrations_applied":       health.MigrationCount,
		"latest_migration":         health.LatestMigration,
		"build":                    s.buildID,
		"demo_mode":                s.cfg.DemoMode,
		"synthetic_site":           s.cfg.SyntheticSiteCode,
		"spa_bundle":               s.spaAvailable(),
		"media_available":          mediaOK,
		"media_detail":             mediaDetail,
		"env_file_loaded":          s.cfg.EnvFile != "",
		"speech_provider_key":      s.cfg.Sarvam.Configured(),
		"speech_transcription":     transcription,
		"speech_stt_model":         s.speech.STTModel(),
		"speech_tts_model":         s.speech.TTSModel(),
		"request_extraction":       extractionState,
		"request_extraction_model": s.speech.ChatModel(),
		"time":                     time.Now().UTC().Format(time.RFC3339),
	})
}

// handleDemo is the guarded synthetic entry: real seeded counts, real runner identities, no authority
// beyond the chosen role session.
func (s *Server) handleDemo(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DemoMode {
		writeError(w, http.StatusNotFound, "not_found", "demo mode is disabled")
		return
	}
	summary, err := s.store.SiteSummary(r.Context(), s.cfg.SyntheticSiteCode)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	siteID, err := s.store.SiteID(r.Context(), s.cfg.SyntheticSiteCode)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	runners, err := s.store.SiteStaff(r.Context(), siteID, "RUNNER")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	rollup := make([]map[string]any, 0, len(runners))
	for _, runner := range runners {
		tasks, err := s.store.RunnerTasks(r.Context(), siteID, runner.StaffID)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
			return
		}
		rollup = append(rollup, map[string]any{
			"staff_id":      runner.StaffID,
			"name":          runner.Name,
			"department":    runner.Department,
			"team_label":    runner.TeamLabel,
			"pending_tasks": len(tasks),
		})
	}
	recent, totalTickets, err := s.store.RecentTickets(r.Context(), siteID, 5)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"synthetic_only": true,
		"notice":         "Synthetic local demo data. No hospital policy, real patient data or physical delivery is represented.",
		"site": map[string]any{
			"code":         summary.SiteCode,
			"name":         summary.SiteName,
			"locations":    summary.LocationNo,
			"services":     summary.ServiceNo,
			"active_teams": summary.ActiveTeams,
		},
		"roles": []map[string]any{
			{"role": "ADMIN", "available": true},
			{"role": "OPERATOR", "available": true},
			{"role": "SUPERVISOR", "available": true},
			{"role": "RUNNER", "available": true, "requires_runner": true},
		},
		"runners":      rollup,
		"recent":       recent,
		"recent_total": totalTickets,
		"build":        s.buildID,
	})
}

func (s *Server) handleDemoSession(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DemoMode {
		writeError(w, http.StatusNotFound, "not_found", "demo mode is disabled")
		return
	}
	var body struct {
		Role          string `json:"role"`
		RunnerStaffID int    `json:"runner_staff_id"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	siteID, err := s.store.SiteID(r.Context(), s.cfg.SyntheticSiteCode)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "unavailable", err.Error())
		return
	}
	principal, token, _, err := s.store.GuardedDemoSession(r.Context(), siteID, body.Role, body.RunnerStaffID)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":      token,
		"expires_at": principal.SessionExpiry,
		"principal":  principalPayload(principal),
	})
}

func (s *Server) handleUnknownAPI(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "unknown API route: "+r.URL.Path)
}

// handleSPA serves the built bundle and hands unknown browser routes to index.html so deep links work.
// API paths never receive HTML.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		s.handleUnknownAPI(w, r)
		return
	}
	dist := s.browserDist()
	indexPath := filepath.Join(dist, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Browser bundle not built yet. Run `npm install && npm run build` in frontend/.\n"))
		return
	}
	if r.URL.Path != "/" {
		relative := strings.TrimPrefix(filepath.Clean(r.URL.Path), string(filepath.Separator))
		candidate := filepath.Join(dist, relative)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			http.ServeFile(w, r, candidate)
			return
		}
	}
	http.ServeFile(w, r, indexPath)
}

func (s *Server) browserDist() string {
	if filepath.IsAbs(s.cfg.BrowserDist) {
		return s.cfg.BrowserDist
	}
	if wd, err := os.Getwd(); err == nil {
		local := filepath.Join(wd, s.cfg.BrowserDist)
		if _, err := os.Stat(local); err == nil {
			return local
		}
		sibling := filepath.Join(wd, "..", s.cfg.BrowserDist)
		if _, err := os.Stat(sibling); err == nil {
			return filepath.Clean(sibling)
		}
	}
	return s.cfg.BrowserDist
}

func (s *Server) spaAvailable() bool {
	_, err := os.Stat(filepath.Join(s.browserDist(), "index.html"))
	return err == nil
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
