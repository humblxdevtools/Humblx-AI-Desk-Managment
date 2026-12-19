package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"localhost/deskfirework/internal/store"
)

// parseStaffID accepts the numeric id used by staff and team routes; zero means a create operation.
func parseStaffID(value string) int {
	id, _ := strconv.Atoi(value)
	return id
}

// handleAssignmentProfiles serves the admin readiness table with skills, zones, workload and presence.
func (s *Server) handleAssignmentProfiles(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	profiles, err := s.store.AssignmentRows(r.Context(), scope.principal.SiteID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles})
}

// handleUpdateAssignmentProfile writes one complete assignment profile. Skills not present in the payload are
// intentionally untouched: the editor sends the full visible skill set, including unselected ones as inactive.
func (s *Server) handleUpdateAssignmentProfile(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		TeamID          int                `json:"team_id"`
		AllowedZones    []string           `json:"allowed_zones"`
		WorkloadWeight  int                `json:"workload_weight"`
		Active          bool               `json:"active"`
		ShiftStatus     string             `json:"shift_status"`
		ShiftStart      *time.Time         `json:"shift_start"`
		ShiftEnd        *time.Time         `json:"shift_end"`
		Skills          []store.StaffSkill `json:"skills"`
		ExpectedVersion int                `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	profile, err := s.store.UpdateAssignmentProfile(r.Context(), scope.principal.SiteID, parseStaffID(r.PathValue("id")), store.AssignmentPatch{
		TeamID: body.TeamID, AllowedZones: body.AllowedZones, WorkloadWeight: body.WorkloadWeight,
		Active: body.Active, ShiftStatus: body.ShiftStatus, ShiftStart: body.ShiftStart, ShiftEnd: body.ShiftEnd,
		Skills: body.Skills, ExpectedVersion: body.ExpectedVersion,
	}, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profile": profile})
}

// handleUpsertTeam creates or updates a hospital-scoped team. Deactivation refuses to orphan active staff or routes.
func (s *Server) handleUpsertTeam(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		Name            string `json:"name"`
		Department      string `json:"department"`
		Zone            string `json:"zone"`
		Active          bool   `json:"active"`
		ExpectedVersion int    `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	team, err := s.store.UpsertTeam(r.Context(), scope.principal.SiteID, parseStaffID(r.PathValue("id")), store.TeamPatch{
		Name: strings.TrimSpace(body.Name), Department: body.Department, Zone: body.Zone,
		Active: body.Active, ExpectedVersion: body.ExpectedVersion,
	}, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"team": team})
}

// handleUpsertService creates or edits a catalog service with its explicit review and destination rules.
func (s *Server) handleUpsertService(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		ServiceID           string   `json:"service_id"`
		ServiceCode         string   `json:"service_code"`
		DisplayName         string   `json:"display_name"`
		Aliases             []string `json:"aliases"`
		RequiredFields      []string `json:"required_fields"`
		DestinationRequired bool     `json:"destination_required"`
		HumanReviewRequired bool     `json:"human_review_required"`
		TeamCode            string   `json:"team_code"`
		Active              bool     `json:"active"`
		ExpectedVersion     int      `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if body.ServiceID == "" {
		body.ServiceID = r.PathValue("id")
	}
	serviceID, err := s.store.UpsertService(r.Context(), scope.principal.SiteID, store.CatalogServiceInput{
		ServiceID: body.ServiceID, ServiceCode: body.ServiceCode, DisplayName: body.DisplayName,
		Aliases: body.Aliases, RequiredFields: body.RequiredFields, DestinationRequired: body.DestinationRequired,
		HumanReviewRequired: body.HumanReviewRequired, TeamCode: body.TeamCode, Active: body.Active,
		ExpectedVersion: body.ExpectedVersion,
	}, scope.principal.StaffID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true, "service_id": serviceID})
}

// handleUpsertItem creates or edits one item in a service, including the unit vocabulary used by extraction.
func (s *Server) handleUpsertItem(w http.ResponseWriter, r *http.Request) {
	scope := principalFrom(r.Context())
	var body struct {
		ItemID          string   `json:"item_id"`
		ServiceID       string   `json:"service_id"`
		ItemCode        string   `json:"item_code"`
		DisplayName     string   `json:"display_name"`
		Aliases         []string `json:"aliases"`
		AllowedUnits    []string `json:"allowed_units"`
		Active          bool     `json:"active"`
		ExpectedVersion int      `json:"expected_version"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if body.ItemID == "" {
		body.ItemID = r.PathValue("id")
	}
	if err := s.store.UpsertItem(r.Context(), scope.principal.SiteID, store.CatalogItemInput{
		ItemID: body.ItemID, ServiceID: body.ServiceID, ItemCode: body.ItemCode, DisplayName: body.DisplayName,
		Aliases: body.Aliases, AllowedUnits: body.AllowedUnits, Active: body.Active, ExpectedVersion: body.ExpectedVersion,
	}, scope.principal.StaffID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}
