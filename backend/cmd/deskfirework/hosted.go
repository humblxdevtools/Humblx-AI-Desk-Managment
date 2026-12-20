package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/store"
)

func configureHostedDemo(cfg *config.Config, st *store.Store) error {
	if !cfg.DemoMode || cfg.SyntheticSiteCode != "p4-synthetic-demo" || os.Getenv("DATABASE_URL") == "" {
		return errors.New("hosted startup requires a dedicated DATABASE_URL and the synthetic demo site")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	cfg.ListenAddr = ":" + port
	if os.Getenv("BROWSER_BASE_URL") == "" {
		host := os.Getenv("VERCEL_URL")
		if productionHost := os.Getenv("VERCEL_PROJECT_PRODUCTION_URL"); os.Getenv("VERCEL_ENV") == "production" && productionHost != "" {
			host = productionHost
		}
		if host != "" {
			cfg.BrowserBaseURL = "https://" + host
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	bootstrapDB := st.DB()
	if directURL := os.Getenv("DATABASE_URL_UNPOOLED"); directURL != "" {
		var err error
		bootstrapDB, err = sql.Open("postgres", directURL)
		if err != nil {
			return errors.New("could not open the direct PostgreSQL connection")
		}
		defer bootstrapDB.Close()
	}
	if err := prepareHostedDatabase(ctx, bootstrapDB, cfg.SyntheticSiteCode); err != nil {
		return err
	}
	st.UsePostgresMedia()
	return nil
}

func prepareHostedDatabase(ctx context.Context, db *sql.DB, siteCode string) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Keep one session locked across migrations and the separate seed process.
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(58190631)`); err != nil {
		return err
	}
	defer func() { _, _ = conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(58190631)`) }()
	if err := applyHostedMigrations(ctx, conn); err != nil {
		return err
	}
	var exists bool
	if err := conn.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM hospital_sites WHERE site_code=$1)`, siteCode).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}
	privateDir, err := os.MkdirTemp("", "deskfirework-seed-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(privateDir)
	// Seed process output is deliberately omitted because it can include private credential material.
	if err := exec.CommandContext(ctx, "/usr/local/bin/seed", "-credentials-out", filepath.Join(privateDir, "credentials.json")).Run(); err != nil {
		return fmt.Errorf("synthetic seed process: %w", err)
	}
	return nil
}

func applyHostedMigrations(ctx context.Context, conn *sql.Conn) error {
	files, err := filepath.Glob("db/migrations/*.sql")
	if err != nil || len(files) == 0 {
		return errors.New("migration files are missing")
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var hasHistory bool
	if err := tx.QueryRowContext(ctx, `SELECT to_regclass('public.app_schema_migrations') IS NOT NULL`).Scan(&hasHistory); err != nil {
		return err
	}
	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		version := strings.TrimSuffix(filepath.Base(path), ".sql")
		checksum := fmt.Sprintf("%x", sha256.Sum256(raw))
		if hasHistory {
			var recorded string
			err = tx.QueryRowContext(ctx, `SELECT checksum_sha256 FROM app_schema_migrations WHERE version=$1`, version).Scan(&recorded)
			if err == nil {
				if recorded != checksum {
					return fmt.Errorf("checksum mismatch for migration %s", version)
				}
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		// Each repository migration is wrapped in its own BEGIN/COMMIT for psql. The hosted runner
		// applies those same statements inside the open transaction with their checksum records.
		body := strings.TrimSpace(string(raw))
		begin := strings.Index(body, "\nBEGIN;")
		if begin < 0 || !strings.HasSuffix(body, "COMMIT;") {
			return fmt.Errorf("unexpected transaction wrapper in %s", version)
		}
		body = body[begin+len("\nBEGIN;") : len(body)-len("COMMIT;")]
		if _, err := tx.ExecContext(ctx, body); err != nil {
			return fmt.Errorf("migration %s: %w", version, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO app_schema_migrations(version,checksum_sha256) VALUES ($1,$2)`, version, checksum); err != nil {
			return err
		}
		hasHistory = true
	}
	return tx.Commit()
}
