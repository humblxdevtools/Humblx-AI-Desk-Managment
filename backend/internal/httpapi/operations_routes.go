package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/store"
)

// ---- assignment (candidate preview, manual owner, automatic retry) --------------------------

func (s *Server) handleAssignmentOptions(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	teamID, _ := strconv.Atoi(r.URL.Query().Get("team_id"))
	options, err := s.store.AssignmentOptionsFor(r.Context(), scope.principal.SiteID, r.PathValue("id"), teamID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

func (s *Server) handleAssignOwner(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		StaffID         int    `json:"staff_id"`
		TeamID          int    `json:"team_id"`
		Reason          string `json:"reason"`
		ExpectedVersion int    `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if body.StaffID == 0 {
		writeError(w, http.StatusBadRequest, "invalid_request", "staff_id is required")
		return
	}
	taskPath := r.PathValue("id")
	ticket, err := s.store.AssignOwner(r.Context(), scope.principal.SiteID, scope.principal.StaffID,
		taskPath, body.StaffID, strings.TrimSpace(body.Reason), body.ExpectedVersion, body.TeamID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleRetryAssignment(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	ticket, err := s.store.RetryAssignment(r.Context(), scope.principal.SiteID, scope.principal.StaffID, r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

// handleAIRouteTicket asks the configured Sarvam chat model to decide the right catalog tasks for one saved
// request, adds or completes any missing category, and routes each task without an owner through the normal
// team/skill/zone/duty/presence policy. It is honest when no chat model is configured.
func (s *Server) handleAIRouteTicket(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	if !s.speech.Configured() || s.speech.ChatModel() == "" {
		writeError(w, http.StatusServiceUnavailable, "provider_unavailable",
			"AI routing needs a configured chat model; set SARVAM_API_KEY and SARVAM_CHAT_MODEL on the server")
		return
	}
	ticket, decision, err := s.store.AIRouteTicket(r.Context(), scope.principal.SiteID, r.PathValue("ref"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket, "ai": decision})
}

// ---- notes and corrections -------------------------------------------------------------------

func (s *Server) handleAddNote(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		Body string `json:"body"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	ticket, err := s.store.AddNote(r.Context(), scope.principal.SiteID, scope.principal.StaffID, r.PathValue("ref"), body.Body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

func (s *Server) handleCorrectTask(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		RequestSummary  string `json:"request_summary"`
		Instructions    string `json:"instructions"`
		Reason          string `json:"reason"`
		ExpectedVersion int    `json:"expected_version"`
		Items           []struct {
			ItemID   string  `json:"item_id"`
			Name     string  `json:"name"`
			Quantity float64 `json:"quantity"`
			Unit     string  `json:"unit"`
		} `json:"items"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	input := store.CorrectionInput{
		RequestSummary: body.RequestSummary,
		Instructions:   body.Instructions,
		Reason:         strings.TrimSpace(body.Reason),
	}
	for _, item := range body.Items {
		input.Items = append(input.Items, domain.ReceiptItem{Name: item.Name, Quantity: item.Quantity, Unit: item.Unit})
		input.ItemIDs = append(input.ItemIDs, item.ItemID)
	}
	ticket, err := s.store.CorrectTask(r.Context(), scope.principal.SiteID, scope.principal.StaffID,
		r.PathValue("ref"), r.PathValue("taskID"), input, body.ExpectedVersion)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ticket": ticket})
}

// ---- routing and catalog ---------------------------------------------------------------------

func (s *Server) handleTeamOptions(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	teams, err := s.store.TeamOptions(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"teams": teams})
}

func (s *Server) handleServiceRoutes(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	routes, err := s.store.ServiceRoutes(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"services": routes})
}

func (s *Server) handleUpdateRouting(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		TeamID          int    `json:"team_id"`
		RequiredSkill   string `json:"required_skill"`
		ExpectedVersion int64  `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	route, err := s.store.UpdateRouting(r.Context(), scope.principal.SiteID, r.PathValue("id"),
		body.TeamID, strings.TrimSpace(body.RequiredSkill), body.ExpectedVersion)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"service": route,
		"notice":  "The route and the catalog department changed together. Waiting unowned tasks use the new mapping on retry.",
	})
}
