// Package httpapi mounts the same-origin JSON API and serves the built browser bundle.
package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/store"
)

type Server struct {
	cfg     config.Config
	store   *store.Store
	buildID string
	handler http.Handler
}

func New(cfg config.Config, st *store.Store, buildID string) *Server {
	s := &Server{cfg: cfg, store: st, buildID: buildID}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/v1/demo", s.handleDemo)
	mux.HandleFunc("/api/", s.handleUnknownAPI)
	mux.HandleFunc("/", s.handleSPA)

	s.handler = logRequests(mux)
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	health, err := s.store.Health(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"ready":    false,
			"database": "unavailable",
			"build":    s.buildID,
			"error":    err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":              health.Connected,
		"database":           "connected",
		"migrations_applied": health.MigrationCount,
		"latest_migration":   health.LatestMigration,
		"build":              s.buildID,
		"demo_mode":          s.cfg.DemoMode,
		"synthetic_site":     s.cfg.SyntheticSiteCode,
		"spa_bundle":         s.spaAvailable(),
		"time":               time.Now().UTC().Format(time.RFC3339),
	})
}

// handleDemo is the guarded synthetic role entry point. In M0 it reports real seeded site counts and
// the four allowed synthetic roles; it issues no session yet and grants no authority.
func (s *Server) handleDemo(w http.ResponseWriter, r *http.Request) {
	if !s.cfg.DemoMode {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "demo mode is disabled"})
		return
	}
	summary, err := s.store.SiteSummary(r.Context(), s.cfg.SyntheticSiteCode)
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"synthetic_only": true,
		"notice":         "Synthetic local demo data. No hospital policy, real patient data or physical delivery is represented.",
		"site": map[string]any{
			"code":         summary.SiteCode,
			"name":         summary.SiteName,
			"locations":    summary.LocationNo,
			"services":     summary.ServiceNo,
			"active_teams": summary.ActiveTeams,
		},
		"roles": []map[string]any{
			{"role": "ADMIN", "available": false, "reason": "role sessions arrive with gate M1"},
			{"role": "OPERATOR", "available": false, "reason": "role sessions arrive with gate M1"},
			{"role": "SUPERVISOR", "available": false, "reason": "role sessions arrive with gate M1"},
			{"role": "RUNNER", "available": false, "reason": "role sessions arrive with gate M1"},
		},
		"build": s.buildID,
	})
}

func (s *Server) handleUnknownAPI(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotFound, map[string]any{
		"error": "unknown API route",
		"path":  r.URL.Path,
	})
}

// handleSPA serves the built bundle and hands unknown browser routes to index.html so deep links work.
// API paths never receive HTML.
func (s *Server) handleSPA(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		s.handleUnknownAPI(w, r)
		return
	}
	dist := s.browserDist()
	indexPath := filepath.Join(dist, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Browser bundle not built yet. Run `npm install && npm run build` in frontend/.\n"))
		return
	}

	if r.URL.Path != "/" {
		relative := strings.TrimPrefix(filepath.Clean(r.URL.Path), string(filepath.Separator))
		candidate := filepath.Join(dist, relative)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			http.ServeFile(w, r, candidate)
			return
		}
	}
	http.ServeFile(w, r, indexPath)
}

func (s *Server) browserDist() string {
	if filepath.IsAbs(s.cfg.BrowserDist) {
		return s.cfg.BrowserDist
	}
	if wd, err := os.Getwd(); err == nil {
		local := filepath.Join(wd, s.cfg.BrowserDist)
		if _, err := os.Stat(local); err == nil {
			return local
		}
		// Running from backend/ during development: the bundle lives beside it.
		sibling := filepath.Join(wd, "..", s.cfg.BrowserDist)
		if _, err := os.Stat(sibling); err == nil {
			return filepath.Clean(sibling)
		}
	}
	return s.cfg.BrowserDist
}

func (s *Server) spaAvailable() bool {
	_, err := os.Stat(filepath.Join(s.browserDist(), "index.html"))
	return err == nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("write response: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
