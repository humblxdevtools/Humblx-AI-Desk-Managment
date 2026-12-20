package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Capability names used by handlers and mirrored into the session row.
const (
	CapAdminRead      = "admin:read"
	CapAdminWrite     = "admin:write"
	CapCatalogRead    = "catalog:read"
	CapCatalogWrite   = "catalog:write"
	CapLocationsRead  = "locations:read"
	CapLocationsWrite = "locations:write"
	CapQRWrite        = "qr:write"
	CapTicketsRead    = "tickets:read"
	CapTicketsWrite   = "tickets:write"
)

// CapabilitiesForRole returns the granted capabilities for a staff role. Runner work is additionally
// scoped to current ownership by the handler and the SQL filters.
func CapabilitiesForRole(role string) []string {
	switch strings.ToUpper(role) {
	case "ADMIN":
		return []string{CapAdminRead, CapAdminWrite, CapCatalogRead, CapCatalogWrite, CapLocationsRead,
			CapLocationsWrite, CapQRWrite, CapTicketsRead, CapTicketsWrite}
	case "SUPERVISOR":
		return []string{CapAdminRead, CapCatalogRead, CapLocationsRead, CapTicketsRead, CapTicketsWrite}
	case "OPERATOR":
		return []string{CapCatalogRead, CapLocationsRead, CapTicketsRead, CapTicketsWrite}
	case "RUNNER":
		return []string{CapTicketsRead, CapTicketsWrite}
	default:
		return nil
	}
}

// Principal is the authenticated staff identity behind a request.
type Principal struct {
	AccountID     string
	StaffID       int
	Name          string
	Role          string
	SiteID        string
	Department    string
	TeamLabel     string
	Capabilities  []string
	SessionToken  string
	SessionExpiry time.Time
	IntakeSession string
}

// Has reports whether the principal holds a capability.
func (p Principal) Has(capability string) bool {
	for _, granted := range p.Capabilities {
		if granted == capability {
			return true
		}
	}
	return false
}

// AuthenticateStaff verifies a local login inside one transaction so a credential reset cannot race a
// login into a valid session.
func (s *Store) AuthenticateStaff(ctx context.Context, siteCode, loginName, password string) (Principal, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Principal{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		principal  Principal
		passwordDB string
		active     bool
	)
	err = tx.QueryRowContext(ctx, `
		SELECT a.id, a.staff_id, s.name, s.role::text, a.site_id, s.department, c.password_hash, a.active
		FROM local_staff_credentials c
		JOIN staff_accounts a ON a.id = c.staff_account_id
		JOIN staff s ON s.id = a.staff_id
		JOIN hospital_sites site ON site.id = a.site_id
		WHERE lower(c.login_name) = lower($1) AND site.site_code = $2
		FOR UPDATE OF a`, loginName, siteCode).
		Scan(&principal.AccountID, &principal.StaffID, &principal.Name, &principal.Role, &principal.SiteID,
			&principal.Department, &passwordDB, &active)
	if errors.Is(err, sql.ErrNoRows) {
		return Principal{}, ErrNotFound
	}
	if err != nil {
		return Principal{}, err
	}
	if !active {
		return Principal{}, ErrNotFound
	}
	if bcrypt.CompareHashAndPassword([]byte(passwordDB), []byte(password)) != nil {
		return Principal{}, ErrNotFound
	}
	if err := assignTeamLabel(ctx, tx, &principal); err != nil {
		return Principal{}, err
	}
	principal.Capabilities = CapabilitiesForRole(principal.Role)
	if err := tx.Commit(); err != nil {
		return Principal{}, err
	}
	return principal, nil
}

func assignTeamLabel(ctx context.Context, tx *sql.Tx, principal *Principal) error {
	var label sql.NullString
	err := tx.QueryRowContext(ctx, `
		SELECT t.display_name
		FROM staff_assignment_profiles p
		JOIN hospital_site_teams t ON t.site_id = p.site_id AND t.team_id = p.team_id
		WHERE p.site_id = $1 AND p.staff_id = $2`, principal.SiteID, principal.StaffID).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	principal.TeamLabel = label.String
	return nil
}

// SiteStaff lists the staff of a site with role, so the guarded demo entry can offer real identities.
type SiteStaff struct {
	StaffID    int    `json:"staff_id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Department string `json:"department"`
	TeamLabel  string `json:"team_label,omitempty"`
}

func (s *Store) SiteStaff(ctx context.Context, siteID string, role string) ([]SiteStaff, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT st.id, st.name, st.role::text, st.department, COALESCE(t.display_name, '')
		FROM staff st
		JOIN staff_accounts a ON a.staff_id = st.id AND a.site_id = $1
		LEFT JOIN staff_assignment_profiles p ON p.site_id = a.site_id AND p.staff_id = st.id
		LEFT JOIN hospital_site_teams t ON t.site_id = p.site_id AND t.team_id = p.team_id
		WHERE ($2 = '' OR st.role::text = $2)
		ORDER BY st.name`, siteID, strings.ToUpper(role))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []SiteStaff
	for rows.Next() {
		var entry SiteStaff
		if err := rows.Scan(&entry.StaffID, &entry.Name, &entry.Role, &entry.Department, &entry.TeamLabel); err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, rows.Err()
}

// RecentTicketSummary is one recent request shown on the synthetic demo entry page.
type RecentTicketSummary struct {
	PublicRef     string `json:"public_ref"`
	RequestNumber int64  `json:"request_number"`
	Summary       string `json:"summary"`
	Location      string `json:"location"`
	Status        string `json:"status"`
	OwnerName     string `json:"owner_name"`
	TeamLabel     string `json:"team_label"`
}

// RecentTickets lists the newest site requests for the entry page, with the current owner when there is one.
func (s *Store) RecentTickets(ctx context.Context, siteID string, limit int) ([]RecentTicketSummary, int, error) {
	if limit <= 0 || limit > 20 {
		limit = 5
	}
	var total int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM tickets WHERE site_id = $1`, siteID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT k.public_ref, k.request_number, COALESCE(k.items->0->>'summary', k.transcript),
		       COALESCE(l.display_name, ''), k.status::text,
		       COALESCE(st.name, ''), COALESCE(t.display_name, '')
		FROM tickets k
		LEFT JOIN hospital_locations l ON l.id = k.location_id
		LEFT JOIN LATERAL (
			SELECT a.staff_id, a.team_id
			FROM ticket_task_assignments a
			JOIN ticket_tasks t2 ON t2.id = a.task_id
			WHERE t2.ticket_id = k.id
			ORDER BY (a.ended_at IS NULL) DESC, a.assigned_at DESC LIMIT 1
		) cur ON TRUE
		LEFT JOIN staff st ON st.id = cur.staff_id
		LEFT JOIN hospital_site_teams t ON t.site_id = k.site_id AND t.team_id = cur.team_id
		WHERE k.site_id = $1
		ORDER BY k.created_at DESC
		LIMIT $2`, siteID, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]RecentTicketSummary, 0, limit)
	for rows.Next() {
		var entry RecentTicketSummary
		if err := rows.Scan(&entry.PublicRef, &entry.RequestNumber, &entry.Summary, &entry.Location, &entry.Status, &entry.OwnerName, &entry.TeamLabel); err != nil {
			return nil, 0, err
		}
		out = append(out, entry)
	}
	return out, total, rows.Err()
}

// CreateStaffSession issues an opaque staff token plus its linked STAFF intake session in one transaction.
func (s *Store) CreateStaffSession(ctx context.Context, siteID string, accountID string, staffID int, role string, ttl time.Duration) (string, string, error) {
	token, digest, err := newToken()
	if err != nil {
		return "", "", err
	}
	capabilities := CapabilitiesForRole(role)
	expires := nowUTC().Add(ttl)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = tx.Rollback() }()

	var intakeID string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO intake_sessions (site_id, staff_account_id, session_kind, capability, expires_at)
		VALUES ($1, $2, 'STAFF', $3, $4)
		RETURNING id`, siteID, accountID, pq.Array(capabilities), expires).Scan(&intakeID); err != nil {
		return "", "", err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO staff_sessions (staff_account_id, token_hash, capability, expires_at, intake_session_id)
		VALUES ($1, $2, $3, $4, $5)`, accountID, digest, pq.Array(capabilities), expires, intakeID); err != nil {
		return "", "", err
	}
	if err := tx.Commit(); err != nil {
		return "", "", err
	}
	_ = staffID
	return token, intakeID, nil
}

// StaffSession resolves a bearer token to its principal, requiring an unexpired, unrevoked pair of sessions.
func (s *Store) StaffSession(ctx context.Context, token string) (Principal, error) {
	var (
		principal Principal
		expires   time.Time
		intake    sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT a.id, a.staff_id, st.name, st.role::text, a.site_id, st.department, ss.expires_at, ss.intake_session_id
		FROM staff_sessions ss
		JOIN staff_accounts a ON a.id = ss.staff_account_id
		JOIN staff st ON st.id = a.staff_id
		WHERE ss.token_hash = $1 AND ss.revoked_at IS NULL AND ss.expires_at > NOW() AND a.active`,
		hashToken(token)).Scan(&principal.AccountID, &principal.StaffID, &principal.Name, &principal.Role,
		&principal.SiteID, &principal.Department, &expires, &intake)
	if errors.Is(err, sql.ErrNoRows) {
		return Principal{}, ErrNotFound
	}
	if err != nil {
		return Principal{}, err
	}
	principal.Capabilities = CapabilitiesForRole(principal.Role)
	principal.SessionExpiry = expires
	principal.SessionToken = token
	principal.IntakeSession = intake.String
	if err := assignTeamLabelReadOnly(ctx, s, &principal); err != nil {
		return Principal{}, err
	}
	return principal, nil
}

func assignTeamLabelReadOnly(ctx context.Context, s *Store, principal *Principal) error {
	var label sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT t.display_name
		FROM staff_assignment_profiles p
		JOIN hospital_site_teams t ON t.site_id = p.site_id AND t.team_id = p.team_id
		WHERE p.site_id = $1 AND p.staff_id = $2`, principal.SiteID, principal.StaffID).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	principal.TeamLabel = label.String
	return nil
}

// RevokeStaffSession is safe to retry and clears the linked staff intake scope.
func (s *Store) RevokeStaffSession(ctx context.Context, token string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var intakeID sql.NullString
	if err := tx.QueryRowContext(ctx, `
		UPDATE staff_sessions SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
		RETURNING intake_session_id`, hashToken(token)).Scan(&intakeID); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if intakeID.Valid {
		if _, err := tx.ExecContext(ctx, `UPDATE intake_sessions SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`, intakeID.String); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// GuardedDemoSession creates a role session for the guarded synthetic entry. It never widens an identity:
// the chosen staff record must already exist for the site with that role.
func (s *Store) GuardedDemoSession(ctx context.Context, siteID, role string, runnerStaffID int) (Principal, string, string, error) {
	role = strings.ToUpper(role)
	if role != "ADMIN" && role != "OPERATOR" && role != "SUPERVISOR" && role != "RUNNER" {
		return Principal{}, "", "", fmt.Errorf("role %q is not one of the four synthetic roles", role)
	}

	var (
		accountID  string
		staffID    int
		name       string
		department string
	)
	query := `
		SELECT a.id, st.id, st.name, st.department
		FROM staff_accounts a
		JOIN staff st ON st.id = a.staff_id
		WHERE a.site_id = $1 AND st.role::text = $2 AND a.active`
	args := []any{siteID, role}
	if role == "RUNNER" {
		query += ` AND st.id = $3`
		args = append(args, runnerStaffID)
	}
	query += ` ORDER BY st.name LIMIT 1`

	err := s.db.QueryRowContext(ctx, query, args...).Scan(&accountID, &staffID, &name, &department)
	if errors.Is(err, sql.ErrNoRows) {
		if role == "RUNNER" {
			return Principal{}, "", "", fmt.Errorf("no runnable runner identity for staff id %d", runnerStaffID)
		}
		return Principal{}, "", "", fmt.Errorf("no synthetic %s identity exists for this site", strings.ToLower(role))
	}
	if err != nil {
		return Principal{}, "", "", err
	}

	token, intakeID, err := s.CreateStaffSession(ctx, siteID, accountID, staffID, role, 12*time.Hour)
	if err != nil {
		return Principal{}, "", "", err
	}
	principal, err := s.StaffSession(ctx, token)
	if err != nil {
		return Principal{}, "", "", err
	}
	principal.TeamLabel = ""
	return principal, token, intakeID, nil
}
