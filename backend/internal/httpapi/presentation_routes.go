package httpapi

import (
	"net/http"
	"strings"

	"localhost/deskfirework/internal/store"
)

// M5 presentation routes: the approved static caller copy, plus the policy controls an operator needs to
// see. Copy is served per locale so the browser only downloads the language it is showing.

// handleCopyLocales lists the approved non-English choices.
func (s *Server) handleCopyLocales(w http.ResponseWriter, r *http.Request) {
	locales, notice, err := s.store.PresentationLocales()
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"source":  "en",
		"locales": locales,
		"notice":  notice,
		"layers": []map[string]string{
			{"layer": "static_caller_copy", "state": "approved keys served from the reference corpus"},
			{"layer": "language_detection", "state": "not configured: Automatic follows typed or recognised input only when a provider exists"},
			{"layer": "speech_output", "state": "browser voice only; no server speech provider is configured"},
		},
	})
}

// handleCopyDictionary returns one locale's dictionary keyed by its English source text.
func (s *Server) handleCopyDictionary(w http.ResponseWriter, r *http.Request) {
	entries, notice, err := s.store.PresentationDictionary(r.PathValue("locale"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"locale":  r.PathValue("locale"),
		"source":  "en",
		"count":   len(entries),
		"entries": entries,
		"notice":  notice,
	})
}

// ---- policy controls -------------------------------------------------------------------------

func (s *Server) handleCallerSessionPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	policy, err := s.store.CallerSessionPolicy(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policy": policy,
		"notice": "An idle caller session expires after this many hours. Activity renews it; unattended polling does not.",
	})
}

func (s *Server) handleUpdateCallerSessionPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		IdleTimeoutHours int `json:"idle_timeout_hours"`
		ExpectedVersion  int `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	policy, err := s.store.UpdateCallerSessionPolicy(r.Context(), scope.principal.SiteID, scope.principal.StaffID,
		body.IdleTimeoutHours, body.ExpectedVersion)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"policy": policy})
}

func (s *Server) handleSLAPolicies(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	policies, err := s.store.SLAPolicies(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policies": policies,
		"notice":   "Every policy version is synthetic demo data: no hospital SLA threshold is claimed, and thresholds remain an owner input.",
	})
}

func (s *Server) handleCreateSLAPolicy(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		ServiceCode       string `json:"service_code"`
		Urgency           string `json:"urgency"`
		ResponseMinutes   int    `json:"response_minutes"`
		ResolutionMinutes int    `json:"resolution_minutes"`
		EscalationRole    string `json:"escalation_role"`
		DemoOnly          bool   `json:"demo_only"`
		PauseOnHold       bool   `json:"pause_resolution_when_all_work_on_hold"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	policy, err := s.store.CreateSLAPolicy(r.Context(), scope.principal.SiteID, scope.principal.StaffID, store.SLAPolicyView{
		ServiceCode:       body.ServiceCode,
		Urgency:           strings.ToUpper(body.Urgency),
		ResponseMinutes:   body.ResponseMinutes,
		ResolutionMinutes: body.ResolutionMinutes,
		EscalationRole:    body.EscalationRole,
		DemoOnly:          body.DemoOnly,
		PauseOnHold:       body.PauseOnHold,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"policy": policy})
}
