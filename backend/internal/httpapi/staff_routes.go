package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"localhost/deskfirework/internal/store"
)

func principalPayload(principal store.Principal) map[string]any {
	return map[string]any{
		"account_id":   principal.AccountID,
		"staff_id":     principal.StaffID,
		"name":         principal.Name,
		"role":         principal.Role,
		"site_id":      principal.SiteID,
		"department":   principal.Department,
		"team_label":   principal.TeamLabel,
		"capabilities": principal.Capabilities,
	}
}

// handleStaffLogin authenticates a local credential and issues an opaque staff session.
func (s *Server) handleStaffLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if strings.TrimSpace(body.Username) == "" || body.Password == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "username and password are required")
		return
	}

	principal, err := s.store.AuthenticateStaff(r.Context(), s.cfg.SyntheticSiteCode, body.Username, body.Password)
	if err != nil {
		// A safe generic error: never reveal whether the account exists.
		writeError(w, http.StatusUnauthorized, "unauthorized", "the username or password is not valid")
		return
	}
	token, _, err := s.store.CreateStaffSession(r.Context(), principal.SiteID, principal.AccountID, principal.StaffID, principal.Role, 12*time.Hour)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	issued, err := s.store.StaffSession(r.Context(), token)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token":      token,
		"expires_at": issued.SessionExpiry,
		"principal":  principalPayload(issued),
	})
}

func (s *Server) handleStaffCurrent(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.principal == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "no staff session")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"principal": principalPayload(*scope.principal)})
}

func (s *Server) handleStaffLogout(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "a staff session token is required")
		return
	}
	if err := s.store.RevokeStaffSession(r.Context(), token); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAdminLocations(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	catalog, err := s.store.Catalog(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	locations := make([]map[string]any, 0, len(catalog.Locations))
	for _, location := range catalog.Locations {
		locations = append(locations, map[string]any{
			"location_id": location.LocationID,
			"code":        location.Code,
			"label":       location.Label,
			"kind":        location.Kind,
			"zone":        location.Zone,
			"active":      location.Active,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"locations": locations})
}

func (s *Server) handleAdminCatalog(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	catalog, err := s.store.Catalog(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	services := make([]map[string]any, 0, len(catalog.Services))
	for _, service := range catalog.Services {
		items := make([]map[string]any, 0, len(service.Items))
		for _, item := range service.Items {
			items = append(items, map[string]any{
				"item_id":       item.ItemID,
				"item_code":     item.ItemCode,
				"display_name":  item.DisplayName,
				"aliases":       item.Aliases,
				"allowed_units": item.AllowedUnits,
			})
		}
		services = append(services, map[string]any{
			"service_id":            service.ServiceID,
			"service_code":          service.ServiceCode,
			"display_name":          service.DisplayName,
			"aliases":               service.Aliases,
			"required_fields":       service.RequiredFields,
			"destination_required":  service.DestinationReq,
			"human_review_required": service.HumanReviewReq,
			"team_code":             service.TeamCode,
			"items":                 items,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": services, "count_unit": catalog.CountUnit})
}

func (s *Server) handleIssueQR(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		LocationID string `json:"location_id"`
		Label      string `json:"label"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if body.LocationID == "" {
		writeError(w, http.StatusBadRequest, "invalid_request", "location_id is required")
		return
	}
	binding, token, err := s.store.IssueQR(r.Context(), scope.principal.SiteID, body.LocationID, body.Label, scope.principal.AccountID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"binding":      binding,
		"qr_token":     token,
		"caller_path":  "/request?qr=" + token,
		"notice":       "The raw token is shown once: only its hash is stored, and revoking the binding ends access.",
		"browser_base": s.cfg.BrowserBaseURL,
	})
}

func (s *Server) handleListQR(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	bindings, err := s.store.ListQRBindings(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"bindings": bindings,
		"notice":   "Raw link text is not recoverable from the stored hash; issue another QR to reopen a location.",
	})
}

func (s *Server) handleRevokeQR(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &body)
	if err := s.store.RevokeQR(r.Context(), scope.principal.SiteID, r.PathValue("id"), scope.principal.AccountID, body.Reason); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": true})
}

// handleRefreshPresence is a guarded synthetic-demo affordance: the roster heartbeat window is 120
// seconds, so an interactive demo states presence explicitly instead of pretending it is live.
func (s *Server) handleRefreshPresence(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DemoMode {
		writeError(w, http.StatusNotFound, "not_found", "demo mode is disabled")
		return
	}
	if err := s.store.RefreshPresence(r.Context(), s.cfg.SyntheticSiteCode); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"refreshed": true,
		"notice":    "Synthetic heartbeats moved to now. This is a demo affordance, not real presence.",
	})
}

func (s *Server) handleOperatorTickets(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	query := r.URL.Query()
	limit, _ := strconv.Atoi(query.Get("limit"))
	tickets, err := s.store.OperatorTickets(r.Context(), scope.principal.SiteID, query.Get("status"), query.Get("q"), query.Get("attention"), limit)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tickets": tickets})
}

func (s *Server) handleStaffTicket(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	ticket, err := s.store.StaffTicket(r.Context(), scope.principal.SiteID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleOperatorAction(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		Reason          string `json:"reason"`
		ExpectedVersion int    `json:"expected_version"`
	}
	_ = decodeJSON(r, &body)
	ticket, err := s.store.OperatorAction(r.Context(), scope.principal.SiteID, scope.principal.StaffID,
		r.PathValue("ref"), r.PathValue("action"), body.Reason, body.ExpectedVersion)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	counts, err := s.store.Dashboard(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"counts": counts})
}

func (s *Server) handleRunnerTasks(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.principal.Role != "RUNNER" {
		writeError(w, http.StatusForbidden, "forbidden", "runner tasks are scoped to a runner account")
		return
	}
	tasks, err := s.store.RunnerTasks(r.Context(), scope.principal.SiteID, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks, "staff_id": scope.principal.StaffID})
}

func (s *Server) handleRunnerAction(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if scope.principal.Role != "RUNNER" {
		// Desk roles may act on a task by assigning it, not by running it.
		writeError(w, http.StatusForbidden, "forbidden", "only the current runner owner may act on this task")
		return
	}
	var body struct {
		Reason          string `json:"reason"`
		ExpectedVersion int    `json:"expected_version"`
	}
	_ = decodeJSON(r, &body)
	if err := s.store.RunnerAction(r.Context(), scope.principal.SiteID, scope.principal.StaffID,
		r.PathValue("id"), strings.ToLower(r.PathValue("action")), body.Reason, body.ExpectedVersion); err != nil {
		writeStoreError(w, err)
		return
	}
	tasks, err := s.store.RunnerTasks(r.Context(), scope.principal.SiteID, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": tasks})
}

func (s *Server) handleNotifications(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	list, err := s.store.StaffNotifications(r.Context(), scope.principal.SiteID, scope.principal.StaffID, 50)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	unread, err := s.store.UnreadCount(r.Context(), scope.principal.SiteID, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"notifications": list, "unread": unread})
}

func (s *Server) handleNotificationRead(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if err := s.store.MarkNotificationRead(r.Context(), scope.principal.SiteID, scope.principal.StaffID, r.PathValue("id")); err != nil {
		writeStoreError(w, err)
		return
	}
	unread, err := s.store.UnreadCount(r.Context(), scope.principal.SiteID, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"unread": unread})
}
