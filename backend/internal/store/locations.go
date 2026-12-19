package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// LocationRegistryRow is one row of the admin location registry: the identifiers the desk recognises plus the
// parent label, so the registry can show where a room sits without a second lookup per card.
type LocationRegistryRow struct {
	LocationID  string    `json:"location_id"`
	Code        string    `json:"code"`
	Label       string    `json:"label"`
	Kind        string    `json:"kind"`
	Zone        string    `json:"zone"`
	ParentLabel string    `json:"parent_label"`
	Aliases     []string  `json:"aliases"`
	Version     int64     `json:"version"`
	Active      bool      `json:"active"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LocationPatch is the editable part of a location. A nil field means "leave as it is", so a deactivate never
// silently renames anything.
type LocationPatch struct {
	Label    *string
	Aliases  *[]string
	Active   *bool
	Code     string
	Kind     string
	ParentID *string
}

// LocationRegistry lists every location for a site with its aliases and version.
func (s *Store) LocationRegistry(ctx context.Context, siteID string) ([]LocationRegistryRow, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT l.id, l.location_code, l.display_name, l.kind, COALESCE(l.assignment_zone_code, ''),
		       COALESCE(p.display_name, ''), COALESCE(l.aliases, '{}'), l.version, l.active, l.updated_at
		FROM hospital_locations l
		LEFT JOIN hospital_locations p ON p.id = l.parent_id AND p.site_id = l.site_id
		WHERE l.site_id = $1
		ORDER BY l.display_name`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]LocationRegistryRow, 0, 16)
	for rows.Next() {
		var (
			row     LocationRegistryRow
			aliases pq.StringArray
		)
		if err := rows.Scan(&row.LocationID, &row.Code, &row.Label, &row.Kind, &row.Zone, &row.ParentLabel,
			&aliases, &row.Version, &row.Active, &row.UpdatedAt); err != nil {
			return nil, err
		}
		if aliases == nil {
			aliases = pq.StringArray{}
		}
		row.Aliases = aliases
		out = append(out, row)
	}
	return out, rows.Err()
}

// UpdateLocation edits the label, aliases or active flag of one location. Two locations may not claim the same
// alias for a site, because the caller resolver would then have to guess.
func (s *Store) UpdateLocation(ctx context.Context, siteID, locationID string, patch LocationPatch, actorStaffID int) (LocationRegistryRow, error) {
	var row LocationRegistryRow
	if locationID == "" {
		return s.createLocation(ctx, siteID, patch, actorStaffID)
	}
	if patch.Label == nil && patch.Aliases == nil && patch.Active == nil {
		return row, fmt.Errorf("%w: nothing to change", ErrInvalid)
	}
	if patch.Label != nil && strings.TrimSpace(*patch.Label) == "" {
		return row, fmt.Errorf("%w: the label cannot be empty", ErrInvalid)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return row, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		before     LocationRegistryRow
		beforeList pq.StringArray
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, location_code, display_name, kind, COALESCE(assignment_zone_code, ''), COALESCE(aliases, '{}'), version, active
		FROM hospital_locations WHERE id = $1 AND site_id = $2`, locationID, siteID).
		Scan(&before.LocationID, &before.Code, &before.Label, &before.Kind, &before.Zone, &beforeList, &before.Version, &before.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return row, ErrNotFound
	}
	if err != nil {
		return row, err
	}

	if patch.Aliases != nil {
		for _, alias := range *patch.Aliases {
			trimmed := strings.TrimSpace(alias)
			if trimmed == "" {
				return row, fmt.Errorf("%w: an empty alias would match everything", ErrInvalid)
			}
			var taken bool
			if err := tx.QueryRowContext(ctx, `
				SELECT EXISTS (
					SELECT 1 FROM hospital_locations
					WHERE site_id = $1 AND id <> $2 AND $3 = ANY(aliases)
				)`, siteID, locationID, trimmed).Scan(&taken); err != nil {
				return row, err
			}
			if taken {
				return row, fmt.Errorf("%w: the alias %q already belongs to another location", ErrConflict, trimmed)
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE hospital_locations
		SET display_name = COALESCE($3, display_name),
		    aliases = COALESCE($4, aliases),
		    active = COALESCE($5, active),
		    version = version + 1,
		    updated_at = NOW()
		WHERE id = $1 AND site_id = $2`,
		locationID, siteID, patch.Label, aliasArg(patch.Aliases), patch.Active); err != nil {
		return row, err
	}

	note := "registry update"
	if patch.Active != nil && !*patch.Active {
		note = "location deactivated"
	} else if patch.Active != nil && *patch.Active {
		note = "location reactivated"
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload)
		VALUES ($1, $2, 'LOCATION', $3, 'REGISTRY_UPDATE', $4, $5::jsonb)`,
		siteID, actorStaffID, locationID, note,
		fmt.Sprintf(`{"code":%q,"before":%q}`, before.Code, before.Label)); err != nil {
		return row, err
	}

	if err := tx.Commit(); err != nil {
		return row, err
	}

	rows, err := s.LocationRegistry(ctx, siteID)
	if err != nil {
		return row, err
	}
	for _, entry := range rows {
		if entry.LocationID == locationID {
			return entry, nil
		}
	}
	return row, ErrNotFound
}

// createLocation adds a location beneath an existing site location. Its parent must belong to the same site,
// and the unique site/code and alias rules are enforced inside the same transaction as the audit entry.
func (s *Store) createLocation(ctx context.Context, siteID string, patch LocationPatch, actorStaffID int) (LocationRegistryRow, error) {
	if patch.Label == nil || strings.TrimSpace(*patch.Label) == "" || strings.TrimSpace(patch.Code) == "" {
		return LocationRegistryRow{}, fmt.Errorf("%w: code and display name are required", ErrInvalid)
	}
	switch patch.Kind {
	case "SITE", "BUILDING", "FLOOR", "WARD", "ROOM", "BED", "ZONE", "SERVICE_POINT":
	default:
		return LocationRegistryRow{}, fmt.Errorf("%w: hierarchy level is not supported", ErrInvalid)
	}
	if patch.Kind != "SITE" && patch.ParentID == nil {
		return LocationRegistryRow{}, fmt.Errorf("%w: a non-site location needs a parent", ErrInvalid)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return LocationRegistryRow{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if patch.ParentID != nil {
		var parentSite string
		if err := tx.QueryRowContext(ctx, `SELECT site_id FROM hospital_locations WHERE id = $1`, *patch.ParentID).Scan(&parentSite); errors.Is(err, sql.ErrNoRows) {
			return LocationRegistryRow{}, fmt.Errorf("%w: parent location is not available", ErrNotFound)
		} else if err != nil {
			return LocationRegistryRow{}, err
		}
		if parentSite != siteID {
			return LocationRegistryRow{}, fmt.Errorf("%w: parent must belong to this hospital", ErrInvalid)
		}
	}
	aliases := []string{}
	if patch.Aliases != nil {
		aliases = *patch.Aliases
	}
	var id string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO hospital_locations (site_id, parent_id, location_code, kind, display_name, aliases)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`, siteID, patch.ParentID, patch.Code, patch.Kind, *patch.Label, pq.Array(aliases)).Scan(&id); err != nil {
		return LocationRegistryRow{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, object_id, action, reason, payload) VALUES ($1, $2, 'LOCATION', $3, 'REGISTRY_CREATE', 'admin registry create', '{}'::jsonb)`, siteID, actorStaffID, id); err != nil {
		return LocationRegistryRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return LocationRegistryRow{}, err
	}
	rows, err := s.LocationRegistry(ctx, siteID)
	if err != nil {
		return LocationRegistryRow{}, err
	}
	for _, entry := range rows {
		if entry.LocationID == id {
			return entry, nil
		}
	}
	return LocationRegistryRow{}, ErrNotFound
}

// aliasArg keeps a nil patch as SQL NULL while an explicit empty list stores an empty array.
func aliasArg(aliases *[]string) any {
	if aliases == nil {
		return nil
	}
	return pq.StringArray(*aliases)
}
