// Package store owns database access for the rebuilt service.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type Store struct {
	db *sql.DB
}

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

	exists, err := s.regclassExists(ctx, "public.app_schema_migrations")
	if err != nil {
		return h, err
	}
	if !exists {
		return h, nil
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*), COALESCE(max(version), '') FROM app_schema_migrations").Scan(&h.MigrationCount, &h.LatestMigration); err != nil {
		return h, err
	}
	return h, nil
}

func (s *Store) regclassExists(ctx context.Context, name string) (bool, error) {
	var present bool
	if err := s.db.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&present); err != nil {
		return false, err
	}
	return present, nil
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
