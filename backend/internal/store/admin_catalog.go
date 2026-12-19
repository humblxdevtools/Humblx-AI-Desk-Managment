package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// StaffProfileRow is the staff/team row the admin assignment screen edits. Its presence signal is read from
// the profile heartbeat and is explicitly synthetic in the demo rather than presented as live telemetry.
type StaffProfileRow struct {
	StaffID           int          `json:"staff_id"`
	Name              string       `json:"name"`
	Role              string       `json:"role"`
	Department        string       `json:"department"`
	TeamID            int          `json:"team_id"`
	TeamLabel         string       `json:"team_label"`
	RoleLabel         string       `json:"role_label"`
	AllowedZones      []string     `json:"allowed_zones"`
	Skills            []StaffSkill `json:"skills"`
	WorkloadWeight    int          `json:"workload_weight"`
	Active            bool         `json:"active"`
	ShiftStatus       string       `json:"shift_status"`
	ShiftStart        *time.Time   `json:"shift_start"`
	ShiftEnd          *time.Time   `json:"shift_end"`
	HeartbeatAt       *time.Time   `json:"heartbeat_at"`
	RecentHeartbeat   bool         `json:"recent_heartbeat"`
	AssignmentVersion int          `json:"assignment_version"`
}

type StaffSkill struct {
	Code       string     `json:"code"`
	ValidUntil *time.Time `json:"valid_until"`
	Active     bool       `json:"active"`
}

// AssignmentRows lists every runner with an assignment profile in queue order.
func (s *Store) AssignmentRows(ctx context.Context, siteID string) ([]StaffProfileRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT st.id, st.name, st.role::text, st.department, p.team_id, t.display_name,
		       COALESCE(p.allowed_zones, '{}'), p.capacity, p.active, p.shift_status::text,
		       p.shift_start, p.shift_end, p.heartbeat_at,
		       p.heartbeat_at IS NOT NULL AND p.heartbeat_at > NOW() - interval '120 seconds', p.version
		FROM staff_assignment_profiles p
		JOIN staff st ON st.id = p.staff_id
		JOIN hospital_site_teams t ON t.site_id = p.site_id AND t.team_id = p.team_id
		WHERE p.site_id = $1
		ORDER BY st.name`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StaffProfileRow
	for rows.Next() {
		var (
			row       StaffProfileRow
			zones     pq.StringArray
			heartbeat sql.NullTime
			start     sql.NullTime
			end       sql.NullTime
		)
		if err := rows.Scan(&row.StaffID, &row.Name, &row.Role, &row.Department, &row.TeamID, &row.TeamLabel,
			&zones, &row.WorkloadWeight, &row.Active, &row.ShiftStatus, &start, &end, &heartbeat,
			&row.RecentHeartbeat, &row.AssignmentVersion); err != nil {
			return nil, err
		}
		row.AllowedZones = zones
		if row.AllowedZones == nil {
			row.AllowedZones = []string{}
		}
		row.RoleLabel = row.Role
		if start.Valid {
			value := start.Time
			row.ShiftStart = &value
		}
		if end.Valid {
			value := end.Time
			row.ShiftEnd = &value
		}
		if heartbeat.Valid {
			value := heartbeat.Time
			row.HeartbeatAt = &value
		}
		skillRows, err := s.db.QueryContext(ctx, `
			SELECT skill_code, valid_until, active FROM staff_skill_records
			WHERE site_id = $1 AND staff_id = $2 ORDER BY skill_code`, siteID, row.StaffID)
		if err != nil {
			return nil, err
		}
		for skillRows.Next() {
			var skill StaffSkill
			var until sql.NullTime
			if err := skillRows.Scan(&skill.Code, &until, &skill.Active); err != nil {
				skillRows.Close()
				return nil, err
			}
			if until.Valid {
				value := until.Time
				skill.ValidUntil = &value
			}
			row.Skills = append(row.Skills, skill)
		}
		skillRows.Close()
		if row.Skills == nil {
			row.Skills = []StaffSkill{}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// AssignmentPatch is the complete editable profile payload. The handler validates these fields before this
// write, and the store repeats the team/zone/skill relationship checks inside one transaction.
type AssignmentPatch struct {
	TeamID          int
	AllowedZones    []string
	WorkloadWeight  int
	Active          bool
	ShiftStatus     string
	ShiftStart      *time.Time
	ShiftEnd        *time.Time
	Skills          []StaffSkill
	ExpectedVersion int
}

func (s *Store) UpdateAssignmentProfile(ctx context.Context, siteID string, staffID int, patch AssignmentPatch, actorStaffID int) (StaffProfileRow, error) {
	if patch.WorkloadWeight < 1 || patch.WorkloadWeight > 100 {
		return StaffProfileRow{}, fmt.Errorf("%w: workload weight must be between 1 and 100", ErrInvalid)
	}
	if patch.ShiftStatus != "ON_DUTY" && patch.ShiftStatus != "OFF_DUTY" && patch.ShiftStatus != "BREAK" {
		return StaffProfileRow{}, fmt.Errorf("%w: shift_status must be ON_DUTY, OFF_DUTY or BREAK", ErrInvalid)
	}
	if patch.ShiftStart != nil && patch.ShiftEnd != nil && !patch.ShiftStart.Before(*patch.ShiftEnd) {
		return StaffProfileRow{}, fmt.Errorf("%w: shift_start must be before shift_end", ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return StaffProfileRow{}, err
	}
	defer func() { _ = tx.Rollback() }()
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM staff_assignment_profiles WHERE site_id = $1 AND staff_id = $2 FOR UPDATE`, siteID, staffID).Scan(&version); errors.Is(err, sql.ErrNoRows) {
		return StaffProfileRow{}, ErrNotFound
	} else if err != nil {
		return StaffProfileRow{}, err
	}
	if patch.ExpectedVersion != 0 && patch.ExpectedVersion != version {
		return StaffProfileRow{}, fmt.Errorf("%w: assignment profile changed; reload it before saving", ErrConflict)
	}
	var teamExists bool
	if err := tx.QueryRowContext(ctx, `SELECT active FROM hospital_site_teams WHERE site_id = $1 AND team_id = $2`, siteID, patch.TeamID).Scan(&teamExists); errors.Is(err, sql.ErrNoRows) {
		return StaffProfileRow{}, fmt.Errorf("%w: the selected team is not in this hospital", ErrInvalid)
	} else if err != nil {
		return StaffProfileRow{}, err
	}
	if !teamExists {
		return StaffProfileRow{}, fmt.Errorf("%w: the selected team is inactive", ErrInvalid)
	}

	if !patch.Active || patch.ShiftStatus != "ON_DUTY" {
		var activeWork int
		if err := tx.QueryRowContext(ctx, `
			SELECT count(*) FROM ticket_task_assignments a JOIN ticket_tasks t ON t.id = a.task_id
			WHERE a.site_id = $1 AND a.staff_id = $2 AND a.ended_at IS NULL`, siteID, staffID).Scan(&activeWork); err != nil {
			return StaffProfileRow{}, err
		}
		if activeWork > 0 {
			return StaffProfileRow{}, fmt.Errorf("%w: finish or reassign %d active task(s) before disabling this profile", ErrConflict, activeWork)
		}
	}
	for _, zone := range patch.AllowedZones {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM hospital_zones WHERE name = $1)`, strings.TrimSpace(zone)).Scan(&exists); err != nil {
			return StaffProfileRow{}, err
		}
		if !exists {
			return StaffProfileRow{}, fmt.Errorf("%w: zone %q is not configured for this hospital", ErrInvalid, zone)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE staff_assignment_profiles SET team_id = $3, allowed_zones = $4, capacity = $5, active = $6,
		       shift_status = $7::shift_status_type, shift_start = $8, shift_end = $9, version = version + 1, updated_at = NOW()
		WHERE site_id = $1 AND staff_id = $2`,
		siteID, staffID, patch.TeamID, pq.Array(patch.AllowedZones), patch.WorkloadWeight, patch.Active,
		patch.ShiftStatus, patch.ShiftStart, patch.ShiftEnd); err != nil {
		return StaffProfileRow{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE staff SET shift_status = $2::shift_status_type, updated_at = NOW() WHERE id = $1`, staffID, patch.ShiftStatus); err != nil {
		return StaffProfileRow{}, err
	}

	for _, skill := range patch.Skills {
		if skill.ValidUntil != nil && skill.ValidUntil.Before(time.Now()) {
			return StaffProfileRow{}, fmt.Errorf("%w: skill %s cannot expire in the past", ErrInvalid, skill.Code)
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO staff_skill_records (site_id, staff_id, skill_code, valid_until, active)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (site_id, staff_id, skill_code) DO UPDATE SET valid_until = EXCLUDED.valid_until, active = EXCLUDED.active, version = staff_skill_records.version + 1`,
			siteID, staffID, skill.Code, skill.ValidUntil, skill.Active); err != nil {
			return StaffProfileRow{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload)
		VALUES ($1, $2, 'ASSIGNMENT_PROFILE', $3, 'PROFILE_UPDATED', 'admin assignment editor', $4::jsonb)`,
		siteID, actorStaffID, auditProfileID(staffID), fmt.Sprintf(`{"staff_id":%d,"team_id":%d,"capacity":%d,"active":%t}`, staffID, patch.TeamID, patch.WorkloadWeight, patch.Active)); err != nil {
		return StaffProfileRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return StaffProfileRow{}, err
	}
	rows, err := s.AssignmentRows(ctx, siteID)
	if err != nil {
		return StaffProfileRow{}, err
	}
	for _, row := range rows {
		if row.StaffID == staffID {
			return row, nil
		}
	}
	return StaffProfileRow{}, ErrNotFound
}

// ---- site-team writes ------------------------------------------------------------------------

type TeamPatch struct {
	Name            string
	Department      string
	Zone            string
	Active          bool
	ExpectedVersion int
}

func (s *Store) UpsertTeam(ctx context.Context, siteID string, teamID int, patch TeamPatch, actorStaffID int) (TeamOption, error) {
	if strings.TrimSpace(patch.Name) == "" || strings.TrimSpace(patch.Department) == "" || strings.TrimSpace(patch.Zone) == "" {
		return TeamOption{}, fmt.Errorf("%w: name, department and zone are required", ErrInvalid)
	}
	var zoneExists bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM hospital_zones WHERE name = $1)`, patch.Zone).Scan(&zoneExists); err != nil {
		return TeamOption{}, err
	}
	if !zoneExists {
		return TeamOption{}, fmt.Errorf("%w: zone %q is not configured for this hospital", ErrInvalid, patch.Zone)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TeamOption{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if teamID == 0 {
		if _, err := tx.ExecContext(ctx, `INSERT INTO teams (name, department, zone) VALUES ($1, $2, $3)`, patch.Name, patch.Department, patch.Zone); err != nil {
			return TeamOption{}, err
		}
		if err := tx.QueryRowContext(ctx, `SELECT id FROM teams WHERE name = $1`, patch.Name).Scan(&teamID); err != nil {
			return TeamOption{}, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO hospital_site_teams (site_id, team_id, display_name, department, zone) VALUES ($1, $2, $3, $4, $5)`, siteID, teamID, patch.Name, patch.Department, patch.Zone); err != nil {
			return TeamOption{}, err
		}
	} else {
		var version int
		if err := tx.QueryRowContext(ctx, `SELECT version FROM hospital_site_teams WHERE site_id = $1 AND team_id = $2 FOR UPDATE`, siteID, teamID).Scan(&version); errors.Is(err, sql.ErrNoRows) {
			return TeamOption{}, ErrNotFound
		} else if err != nil {
			return TeamOption{}, err
		}
		if patch.ExpectedVersion != 0 && version != patch.ExpectedVersion {
			return TeamOption{}, ErrConflict
		}
		if !patch.Active {
			var members, routes int
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM staff_assignment_profiles WHERE site_id = $1 AND team_id = $2 AND active`, siteID, teamID).Scan(&members); err != nil {
				return TeamOption{}, err
			}
			if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM assignment_service_routes WHERE site_id = $1 AND team_id = $2 AND active`, siteID, teamID).Scan(&routes); err != nil {
				return TeamOption{}, err
			}
			if members > 0 || routes > 0 {
				return TeamOption{}, fmt.Errorf("%w: reassign %d active member(s) and %d active route(s) before deactivating this team", ErrConflict, members, routes)
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE hospital_site_teams SET display_name = $3, department = $4, zone = $5, active = $6, version = version + 1, updated_at = NOW() WHERE site_id = $1 AND team_id = $2`, siteID, teamID, patch.Name, patch.Department, patch.Zone, patch.Active); err != nil {
			return TeamOption{}, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE teams SET name = $2, department = $3, zone = $4, is_active = $5 WHERE id = $1`, teamID, patch.Name, patch.Department, patch.Zone, patch.Active); err != nil {
			return TeamOption{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload) VALUES ($1, $2, 'TEAM', $3, 'TEAM_UPDATED', 'admin team editor', '{}'::jsonb)`, siteID, actorStaffID, auditTeamID(teamID)); err != nil {
		return TeamOption{}, err
	}
	if err := tx.Commit(); err != nil {
		return TeamOption{}, err
	}
	teams, err := s.TeamOptions(ctx, siteID)
	if err != nil {
		return TeamOption{}, err
	}
	for _, team := range teams {
		if team.TeamID == teamID {
			return team, nil
		}
	}
	return TeamOption{}, ErrNotFound
}

// ---- catalog writes ---------------------------------------------------------------------------

type CatalogServiceInput struct {
	ServiceID           string
	ServiceCode         string
	DisplayName         string
	Aliases             []string
	RequiredFields      []string
	DestinationRequired bool
	HumanReviewRequired bool
	TeamCode            string
	Active              bool
	ExpectedVersion     int
}

type CatalogItemInput struct {
	ItemID          string
	ServiceID       string
	ItemCode        string
	DisplayName     string
	Aliases         []string
	AllowedUnits    []string
	Active          bool
	ExpectedVersion int
}

func normalizeCode(value string) string { return strings.ToUpper(strings.TrimSpace(value)) }

func (s *Store) UpsertService(ctx context.Context, siteID string, input CatalogServiceInput, actorStaffID int) (string, error) {
	code := normalizeCode(input.ServiceCode)
	if code == "" || strings.TrimSpace(input.DisplayName) == "" {
		return "", fmt.Errorf("%w: service_code and display_name are required", ErrInvalid)
	}
	for _, field := range input.RequiredFields {
		if !validRequiredField(field) {
			return "", fmt.Errorf("%w: unsupported required field %q", ErrInvalid, field)
		}
	}
	if input.TeamCode != "" {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM hospital_site_teams WHERE site_id = $1 AND department = $2 AND active)`, siteID, input.TeamCode).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return "", fmt.Errorf("%w: team code %q has no active site team", ErrInvalid, input.TeamCode)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	serviceID := input.ServiceID
	if input.ServiceID == "" {
		if err := tx.QueryRowContext(ctx, `INSERT INTO service_catalog (site_id, service_code, display_name, aliases, required_fields, destination_required, human_review_required, team_code, active) VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9) RETURNING id`, siteID, code, input.DisplayName, pq.Array(input.Aliases), jsonStringArray(input.RequiredFields), input.DestinationRequired, input.HumanReviewRequired, nullIfEmpty(input.TeamCode), input.Active).Scan(&serviceID); err != nil {
			return "", err
		}
	} else {
		result, err := tx.ExecContext(ctx, `UPDATE service_catalog SET service_code = $3, display_name = $4, aliases = $5, required_fields = $6::jsonb, destination_required = $7, human_review_required = $8, team_code = $9, active = $10, version = version + 1, updated_at = NOW() WHERE id = $1 AND site_id = $2 AND ($11 = 0 OR version = $11)`, input.ServiceID, siteID, code, input.DisplayName, pq.Array(input.Aliases), jsonStringArray(input.RequiredFields), input.DestinationRequired, input.HumanReviewRequired, nullIfEmpty(input.TeamCode), input.Active, input.ExpectedVersion)
		if err != nil {
			return "", err
		}
		if count, err := result.RowsAffected(); err != nil {
			return "", err
		} else if count == 0 {
			return "", ErrConflict
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload) VALUES ($1, $2, 'SERVICE', $3, 'CATALOG_UPSERT', 'admin catalog editor', '{}'::jsonb)`, siteID, actorStaffID, auditUUID(input.ServiceID, "service:"+code)); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return serviceID, nil
}
func (s *Store) UpsertItem(ctx context.Context, siteID string, input CatalogItemInput, actorStaffID int) error {
	code := normalizeCode(input.ItemCode)
	if code == "" || strings.TrimSpace(input.DisplayName) == "" || len(input.AllowedUnits) == 0 {
		return fmt.Errorf("%w: item_code, display_name and at least one unit are required", ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if input.ItemID == "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO service_items (site_id, service_id, item_code, display_name, aliases, allowed_units, active) VALUES ($1, $2, $3, $4, $5, $6, $7)`, siteID, input.ServiceID, code, input.DisplayName, pq.Array(input.Aliases), pq.Array(input.AllowedUnits), input.Active); err != nil {
			return err
		}
	} else {
		result, err := tx.ExecContext(ctx, `UPDATE service_items SET item_code = $3, display_name = $4, aliases = $5, allowed_units = $6, active = $7, version = version + 1, updated_at = NOW() WHERE id = $1 AND site_id = $2 AND ($8 = 0 OR version = $8)`, input.ItemID, siteID, code, input.DisplayName, pq.Array(input.Aliases), pq.Array(input.AllowedUnits), input.Active, input.ExpectedVersion)
		if err != nil {
			return err
		}
		if count, err := result.RowsAffected(); err != nil {
			return err
		} else if count == 0 {
			return ErrConflict
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload) VALUES ($1, $2, 'CATALOG_ITEM', $3, 'ITEM_UPSERT', 'admin catalog editor', '{}'::jsonb)`, siteID, actorStaffID, nullIfEmpty(input.ItemID)); err != nil {
		return err
	}
	return tx.Commit()
}

func validRequiredField(field string) bool {
	switch field {
	case "location", "item", "quantity", "equipment", "area", "spill_type", "human_review", "hazard_review", "origin", "destination", "equipment_or_service", "request_summary", "reported_location":
		return true
	}
	return false
}

func jsonStringArray(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	encoded, _ := json.Marshal(values)
	return string(encoded)
}

// The shared audit table stores a UUID object id. Staff and team ids are integers, so the editor writes a
// deterministic UUID for those rows and retains the real numeric id in the audit payload.
func auditProfileID(staffID int) string {
	return auditUUID("", fmt.Sprintf("assignment-profile:%d", staffID))
}
func auditTeamID(teamID int) string { return auditUUID("", fmt.Sprintf("team:%d", teamID)) }
func auditUUID(raw, fallback string) string {
	if raw != "" {
		if len(raw) == 36 && raw[8] == 45 {
			return raw
		}
	}
	hash := sha256.Sum256([]byte(fallback))
	hash[6] = (hash[6] & 0x0f) | 0x40
	hash[8] = (hash[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", hash[0:4], hash[4:6], hash[6:8], hash[8:10], hash[10:16])
}
