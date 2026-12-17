package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"localhost/deskfirework/internal/domain"
)

// QRBinding is one issued QR token reference. The raw token exists only in the issuing response.
type QRBinding struct {
	ID            string     `json:"id"`
	LocationID    string     `json:"location_id"`
	LocationLabel string     `json:"location_label"`
	LocationKind  string     `json:"location_kind"`
	Label         string     `json:"label"`
	IssuedAt      time.Time  `json:"issued_at"`
	RevokedAt     *time.Time `json:"revoked_at"`
	Active        bool       `json:"active"`
	Version       int64      `json:"version"`
}

// IssueQR creates a binding for an active site location and returns the raw token exactly once.
func (s *Store) IssueQR(ctx context.Context, siteID, locationID, label string, issuedBy string) (QRBinding, string, error) {
	location, err := s.LocationByID(ctx, siteID, locationID)
	if err != nil {
		return QRBinding{}, "", err
	}
	if !location.Active {
		return QRBinding{}, "", ErrNotFound
	}
	token, digest, err := newToken()
	if err != nil {
		return QRBinding{}, "", err
	}
	if label == "" {
		label = location.Label + " entry"
	}
	var binding QRBinding
	var issuedByArg any
	if issuedBy != "" {
		issuedByArg = issuedBy
	}
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO qr_bindings (site_id, location_id, token_hash, label, issued_by)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, issued_at, version`, siteID, locationID, digest, label, issuedByArg).
		Scan(&binding.ID, &binding.IssuedAt, &binding.Version)
	if err != nil {
		return QRBinding{}, "", err
	}
	binding.LocationID = location.LocationID
	binding.LocationLabel = location.Label
	binding.LocationKind = location.Kind
	binding.Label = label
	binding.Active = true
	return binding, token, nil
}

// ListQRBindings lists active and revoked bindings for the site.
func (s *Store) ListQRBindings(ctx context.Context, siteID string) ([]QRBinding, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT b.id, b.location_id, l.display_name, l.kind, b.label, b.issued_at, b.revoked_at, b.version
		FROM qr_bindings b
		JOIN hospital_locations l ON l.id = b.location_id AND l.site_id = b.site_id
		WHERE b.site_id = $1
		ORDER BY b.issued_at DESC`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []QRBinding
	for rows.Next() {
		var binding QRBinding
		var revoked sql.NullTime
		if err := rows.Scan(&binding.ID, &binding.LocationID, &binding.LocationLabel, &binding.LocationKind,
			&binding.Label, &binding.IssuedAt, &revoked, &binding.Version); err != nil {
			return nil, err
		}
		if revoked.Valid {
			value := revoked.Time
			binding.RevokedAt = &value
		} else {
			binding.Active = true
		}
		out = append(out, binding)
	}
	return out, rows.Err()
}

// RevokeQR ends access for a binding that has not already been revoked. It is safe to retry.
func (s *Store) RevokeQR(ctx context.Context, siteID, bindingID, revokedBy, reason string) error {
	var revokedByArg any
	if revokedBy != "" {
		revokedByArg = revokedBy
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE qr_bindings
		SET revoked_at = NOW(), revoked_by = $3, revocation_reason = $4, version = version + 1
		WHERE id = $1 AND site_id = $2 AND revoked_at IS NULL`, bindingID, siteID, revokedByArg, reason)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		// Either it does not exist for this site, or it was already revoked: both are non-errors to retry.
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM qr_bindings WHERE id = $1 AND site_id = $2)`, bindingID, siteID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

// CallerSession is the verified scope of one caller browser session.
type CallerSession struct {
	SessionID          string
	SiteID             string
	LocationID         string
	LocationLabel      string
	LocationKind       string
	RequiresRoomChoice bool
	QRLabel            string
	ExpiresAt          time.Time
	Token              string
}

// ExchangeQR validates a raw QR token and opens a caller session scoped to that location.
// A SERVICE_POINT entry (General Desk) resolves without a delivery room, so room selection is required.
func (s *Store) ExchangeQR(ctx context.Context, siteCode, rawToken string) (CallerSession, error) {
	var (
		session      CallerSession
		siteID       string
		locationKind string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT b.site_id, b.location_id, l.display_name, l.kind
		FROM qr_bindings b
		JOIN hospital_locations l ON l.id = b.location_id AND l.site_id = b.site_id
		JOIN hospital_sites site ON site.id = b.site_id
		WHERE b.token_hash = $1 AND b.revoked_at IS NULL AND l.active AND site.site_code = $2 AND site.active`,
		hashToken(rawToken), siteCode).
		Scan(&siteID, &session.LocationID, &session.LocationLabel, &locationKind)
	if errors.Is(err, sql.ErrNoRows) {
		return session, ErrNotFound
	}
	if err != nil {
		return session, err
	}
	session.LocationKind = locationKind
	session.RequiresRoomChoice = locationKind == "SERVICE_POINT"
	session.SiteID = siteID

	idleHours, err := s.callerIdleHours(ctx, siteID)
	if err != nil {
		return session, err
	}
	token, digest, err := newToken()
	if err != nil {
		return session, err
	}
	expires := nowUTC().Add(time.Duration(idleHours) * time.Hour)
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO intake_sessions (site_id, location_id, qr_binding_id, caller_token_hash, session_kind, capability, expires_at)
		SELECT $1, $2, b.id, $3, 'CALLER', ARRAY['intake:write'], $4
		FROM qr_bindings b
		WHERE b.site_id = $1 AND b.location_id = $2 AND b.token_hash = $5 AND b.revoked_at IS NULL
		RETURNING id`, siteID, session.LocationID, digest, expires, hashToken(rawToken)).Scan(&session.SessionID)
	if err != nil {
		return session, err
	}
	session.ExpiresAt = expires
	session.Token = token

	var qrLabel string
	if err := s.db.QueryRowContext(ctx, `SELECT label FROM qr_bindings WHERE token_hash = $1`, hashToken(rawToken)).Scan(&qrLabel); err == nil {
		session.QRLabel = qrLabel
	}
	return session, nil
}

func (s *Store) callerIdleHours(ctx context.Context, siteID string) (int, error) {
	var hours int
	err := s.db.QueryRowContext(ctx, `SELECT idle_timeout_hours FROM hospital_caller_session_policies WHERE site_id = $1`, siteID).Scan(&hours)
	if errors.Is(err, sql.ErrNoRows) {
		return 24, nil
	}
	if err != nil {
		return 0, err
	}
	return hours, nil
}

// CallerSessionByToken resolves a live caller session. Reads do not extend inactivity.
func (s *Store) CallerSessionByToken(ctx context.Context, rawToken string) (CallerSession, error) {
	var (
		session      CallerSession
		kind         string
		locationID   sql.NullString
		locationName sql.NullString
		bindingLabel sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT ss.id, ss.site_id, ss.location_id, l.display_name, l.kind, b.label, ss.expires_at
		FROM intake_sessions ss
		LEFT JOIN hospital_locations l ON l.id = ss.location_id
		LEFT JOIN qr_bindings b ON b.id = ss.qr_binding_id
		WHERE ss.caller_token_hash = $1
		  AND ss.revoked_at IS NULL
		  AND ss.expires_at > NOW()
		  AND ss.session_kind = 'CALLER'
		  AND (b.id IS NULL OR b.revoked_at IS NULL)`, hashToken(rawToken)).
		Scan(&session.SessionID, &session.SiteID, &locationID, &locationName, &kind, &bindingLabel, &session.ExpiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return session, ErrNotFound
	}
	if err != nil {
		return session, err
	}
	session.LocationID = locationID.String
	session.LocationLabel = locationName.String
	session.LocationKind = kind
	session.RequiresRoomChoice = kind == "SERVICE_POINT"
	session.QRLabel = bindingLabel.String
	session.Token = rawToken
	return session, nil
}

// RenewCallerSession slides the expiry for a live session. QR revocation or expiry still ends access.
func (s *Store) RenewCallerSession(ctx context.Context, rawToken string) (CallerSession, error) {
	session, err := s.CallerSessionByToken(ctx, rawToken)
	if err != nil {
		return session, err
	}
	hours, err := s.callerIdleHours(ctx, session.SiteID)
	if err != nil {
		return session, err
	}
	expires := nowUTC().Add(time.Duration(hours) * time.Hour)
	tag, err := s.db.ExecContext(ctx, `
		UPDATE intake_sessions
		SET last_activity_at = NOW(), expires_at = $2
		WHERE id = $1 AND revoked_at IS NULL AND expires_at > NOW()`, session.SessionID, expires)
	if err != nil {
		return session, err
	}
	if affected, _ := tag.RowsAffected(); affected == 0 {
		return session, ErrNotFound
	}
	session.ExpiresAt = expires
	return session, nil
}

// TrustedLocation turns the session's own location into a draft location reference. A SERVICE_POINT is
// never a delivery target, so General Desk keeps no trusted room.
func TrustedLocation(session CallerSession) *domain.LocationRef {
	if session.LocationID == "" || session.RequiresRoomChoice {
		return nil
	}
	return &domain.LocationRef{
		LocationID: session.LocationID,
		Label:      session.LocationLabel,
		Source:     domain.FactTrustedContext,
	}
}

// ServicePointLocation reports the reception entry point of a caller session, if any.
func ServicePointLocation(session CallerSession) *domain.LocationRef {
	if session.LocationID == "" || !session.RequiresRoomChoice {
		return nil
	}
	return &domain.LocationRef{
		LocationID: session.LocationID,
		Label:      session.LocationLabel,
		Source:     domain.FactTrustedContext,
	}
}
