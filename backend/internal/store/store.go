// Package store owns database access for the rebuilt service.
package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/lib/pq"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/intake"
	"localhost/deskfirework/internal/media"
)

// ErrNotFound is returned when a scoped resource does not exist or is not visible to the caller.
var ErrNotFound = errors.New("not found")

// ErrConflict marks revision, version or idempotency conflicts.
var ErrConflict = errors.New("conflict")

// ErrInvalid marks input the store refuses on its own terms, so the API can answer 400 rather than 422-by-luck.
var ErrInvalid = errors.New("invalid")

type Store struct {
	db              *sql.DB
	mediaRoot       string
	mediaInPostgres bool

	mediaOnce sync.Once
	media     *media.Store
	mediaErr  error

	callerCopyFile   string
	presentationOnce sync.Once
	presentationData *CallerPresentation
	presentationErr  error

	modelExtractor intake.ModelExtractor
}

// SetCallerCopyFile points the presentation layer at the approved copy corpus.
func (s *Store) SetCallerCopyFile(path string) { s.callerCopyFile = path }

// SetModelExtractor wires the AI extractor used for new drafts. It must be called before serving requests;
// without one (no provider key, tests) the deterministic catalog rules extract every draft.
func (s *Store) SetModelExtractor(extractor intake.ModelExtractor) { s.modelExtractor = extractor }

// SetMediaRoot points the private object store at one root. It must be called before serving requests.
func (s *Store) SetMediaRoot(root string) {
	s.mediaRoot = root
	s.mediaOnce = sync.Once{}
	s.media = nil
	s.mediaErr = nil
}

// UsePostgresMedia selects durable private media storage for the hosted synthetic demo.
func (s *Store) UsePostgresMedia() { s.mediaInPostgres = true }

func Open(databaseURL string) (*Store, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(30 * time.Minute)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

// DB exposes the pool for read-only health checks.
func (s *Store) DB() *sql.DB { return s.db }

// Health reports database reachability and how many migrations the local schema has recorded.
type Health struct {
	Connected       bool
	MigrationCount  int
	LatestMigration string
}

func (s *Store) Health(ctx context.Context) (Health, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var h Health
	var one int
	if err := s.db.QueryRowContext(ctx, "SELECT 1").Scan(&one); err != nil {
		return h, err
	}
	h.Connected = true

	var present bool
	if err := s.db.QueryRowContext(ctx, "SELECT to_regclass('public.app_schema_migrations') IS NOT NULL").Scan(&present); err != nil {
		return h, err
	}
	if !present {
		return h, nil
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*), COALESCE(max(version), '') FROM app_schema_migrations").Scan(&h.MigrationCount, &h.LatestMigration); err != nil {
		return h, err
	}
	return h, nil
}

// SiteSummary is the guarded synthetic-mode summary exposed at GET /api/v1/demo.
type SiteSummary struct {
	SiteCode    string
	SiteName    string
	LocationNo  int
	ServiceNo   int
	ActiveTeams int
}

func (s *Store) SiteSummary(ctx context.Context, siteCode string) (SiteSummary, error) {
	var out SiteSummary
	err := s.db.QueryRowContext(ctx, `
		SELECT s.site_code, s.display_name,
		       (SELECT count(*) FROM hospital_locations l WHERE l.site_id = s.id AND l.active),
		       (SELECT count(*) FROM service_catalog c WHERE c.site_id = s.id AND c.active),
		       (SELECT count(*) FROM hospital_site_teams t WHERE t.site_id = s.id AND t.active)
		FROM hospital_sites s
		WHERE s.site_code = $1 AND s.active`, siteCode).
		Scan(&out.SiteCode, &out.SiteName, &out.LocationNo, &out.ServiceNo, &out.ActiveTeams)
	if err != nil {
		return out, fmt.Errorf("site %q: %w", siteCode, err)
	}
	return out, nil
}

// SiteID resolves a site id from its code.
func (s *Store) SiteID(ctx context.Context, siteCode string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT id FROM hospital_sites WHERE site_code = $1`, siteCode).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// Catalog loads the server-side validation knowledge for a site.
func (s *Store) Catalog(ctx context.Context, siteID string) (domain.Catalog, error) {
	catalog := domain.Catalog{SiteID: siteID, CountUnit: "piece"}

	if err := s.db.QueryRowContext(ctx, `SELECT site_code FROM hospital_sites WHERE id = $1`, siteID).Scan(&catalog.SiteCode); err != nil {
		return catalog, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, service_code, display_name, aliases, required_fields, destination_required, human_review_required, COALESCE(team_code, '')
		FROM service_catalog
		WHERE site_id = $1 AND active
		ORDER BY service_code`, siteID)
	if err != nil {
		return catalog, err
	}
	defer rows.Close()

	byCode := map[string]int{}
	for rows.Next() {
		var svc domain.CatalogService
		var required []byte
		var serviceAliases pq.StringArray
		if err := rows.Scan(&svc.ServiceID, &svc.ServiceCode, &svc.DisplayName, &serviceAliases, &required,
			&svc.DestinationReq, &svc.HumanReviewReq, &svc.TeamCode); err != nil {
			return catalog, err
		}
		svc.Aliases = serviceAliases
		_ = json.Unmarshal(required, &svc.RequiredFields)
		byCode[svc.ServiceCode] = len(catalog.Services)
		catalog.Services = append(catalog.Services, svc)
	}
	if err := rows.Err(); err != nil {
		return catalog, err
	}

	itemRows, err := s.db.QueryContext(ctx, `
		SELECT i.id, i.item_code, i.display_name, i.aliases, i.allowed_units, c.service_code
		FROM service_items i
		JOIN service_catalog c ON c.id = i.service_id AND c.site_id = i.site_id
		WHERE i.site_id = $1 AND i.active
		ORDER BY c.service_code, i.item_code`, siteID)
	if err != nil {
		return catalog, err
	}
	defer itemRows.Close()
	for itemRows.Next() {
		var item domain.CatalogItem
		var itemAliases, itemUnits pq.StringArray
		if err := itemRows.Scan(&item.ItemID, &item.ItemCode, &item.DisplayName, &itemAliases, &itemUnits, &item.ServiceCode); err != nil {
			return catalog, err
		}
		item.Aliases = itemAliases
		item.AllowedUnits = itemUnits
		if index, ok := byCode[item.ServiceCode]; ok {
			catalog.Services[index].Items = append(catalog.Services[index].Items, item)
			if item.ItemCode == "TOWEL" && len(item.AllowedUnits) > 0 {
				catalog.CountUnit = item.AllowedUnits[0]
			}
		}
	}
	if err := itemRows.Err(); err != nil {
		return catalog, err
	}

	locationRows, err := s.db.QueryContext(ctx, `
		SELECT id, location_code, display_name, aliases, kind, assignment_zone_code, active
		FROM hospital_locations
		WHERE site_id = $1
		ORDER BY location_code`, siteID)
	if err != nil {
		return catalog, err
	}
	defer locationRows.Close()
	for locationRows.Next() {
		var location domain.CatalogLocation
		var locationAliases pq.StringArray
		if err := locationRows.Scan(&location.LocationID, &location.Code, &location.Label, &locationAliases,
			&location.Kind, &location.Zone, &location.Active); err != nil {
			return catalog, err
		}
		location.Aliases = locationAliases
		catalog.Locations = append(catalog.Locations, location)
	}
	return catalog, locationRows.Err()
}

// LocationByID returns one location of the site.
func (s *Store) LocationByID(ctx context.Context, siteID, locationID string) (domain.CatalogLocation, error) {
	var location domain.CatalogLocation
	var locationAliases pq.StringArray
	err := s.db.QueryRowContext(ctx, `
		SELECT id, location_code, display_name, aliases, kind, assignment_zone_code, active
		FROM hospital_locations WHERE id = $1 AND site_id = $2`, locationID, siteID).
		Scan(&location.LocationID, &location.Code, &location.Label, &locationAliases, &location.Kind, &location.Zone, &location.Active)
	location.Aliases = locationAliases
	if errors.Is(err, sql.ErrNoRows) {
		return location, ErrNotFound
	}
	return location, err
}

// ---- shared helpers -------------------------------------------------------------------------

// newToken issues an opaque token and the digest that is actually stored: the hash of the token string.
func newToken() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	digest := sha256.Sum256([]byte(token))
	return token, digest[:], nil
}

func hashToken(token string) []byte {
	digest := sha256.Sum256([]byte(token))
	return digest[:]
}

func hashPayload(payload []byte) []byte {
	digest := sha256.Sum256(payload)
	return digest[:]
}

func newPublicRef() (string, error) {
	raw := make([]byte, 6)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return "HD-" + strings.ToUpper(fmt.Sprintf("%x", raw)), nil
}

func nowUTC() time.Time { return time.Now().UTC() }

// sniffedLabel names the detected container for an error message.
func sniffedLabel(sniffed string) string {
	if sniffed == "" {
		return "unrecognised bytes"
	}
	return sniffed
}

// isUUIDValue reports whether a client-supplied key can be used as a UUID column value.
func isUUIDValue(value string) bool {
	if len(value) != 36 {
		return false
	}
	for i, r := range value {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
			if !isHex {
				return false
			}
		}
	}
	return true
}
