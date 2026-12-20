// Command deskfirework runs the local same-origin service: JSON API plus the built browser bundle.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"localhost/deskfirework/internal/config"
	"localhost/deskfirework/internal/httpapi"
	"localhost/deskfirework/internal/store"
)

// buildID is replaced at compile time (-ldflags "-X main.buildID=...") by scripts/Start-LocalDemo.ps1.
var buildID = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration: %v", err)
	}

	st, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database at %s: %v", redact(cfg.DatabaseURL), err)
	}
	defer st.Close()

	// The private media root must exist before any recording or photo is accepted.
	st.SetMediaRoot(cfg.MediaDir)
	if os.Getenv("DESKFIREWORK_HOSTED_DEMO") == "true" {
		if err := configureHostedDemo(&cfg, st); err != nil {
			log.Fatalf("hosted demo startup failed: %v", err)
		}
	}
	st.SetCallerCopyFile(cfg.CallerCopyFile)
	if ok, detail := st.MediaAvailable(); !ok {
		log.Fatalf("private media root %q is not usable: %s", cfg.MediaDir, detail)
	}

	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           httpapi.New(cfg, st, buildID),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("build %s listening on http://%s (demo_mode=%t, site=%s)", buildID, cfg.ListenAddr, cfg.DemoMode, cfg.SyntheticSiteCode)
		if cfg.EnvFile != "" {
			log.Printf("local .env loaded from %s (values not logged)", cfg.EnvFile)
		}
		if cfg.Sarvam.Configured() {
			log.Printf("Sarvam provider key detected in the environment; speech adapter status is reported by /healthz")
		}
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Print("stopped")
}

// redact keeps credentials out of logs.
func redact(databaseURL string) string {
	if i := len("postgres://"); len(databaseURL) > i {
		return "postgres://<redacted>"
	}
	return "<redacted>"
}
