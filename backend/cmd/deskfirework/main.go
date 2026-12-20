// Command deskfirework runs the local same-origin service: JSON API plus the built browser bundle.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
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

	// Background duties that stop with the process: the durable assignment retry and, in demo mode, the
	// explicit synthetic presence refresh. Either interval can be set to 0 to disable that duty.
	workerCtx, stopWorkers := context.WithCancel(context.Background())
	var workers sync.WaitGroup
	startWorker := func(every time.Duration, duty func(context.Context)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			runEvery(workerCtx, every, duty)
		}()
	}
	if cfg.AssignmentRetryInterval > 0 {
		siteID, err := st.SiteID(workerCtx, cfg.SyntheticSiteCode)
		if err != nil {
			log.Fatalf("resolve site %q for assignment retry: %v", cfg.SyntheticSiteCode, err)
		}
		startWorker(cfg.AssignmentRetryInterval, func(ctx context.Context) {
			assigned, err := st.AutoRetryUnassigned(ctx, siteID, 100)
			if err != nil {
				log.Printf("assignment retry: %v", err)
				return
			}
			if assigned > 0 {
				log.Printf("assignment retry assigned %d waiting task(s)", assigned)
			}
		})
	}
	if cfg.DemoMode && cfg.DemoPresenceInterval > 0 {
		startWorker(cfg.DemoPresenceInterval, func(ctx context.Context) {
			if err := st.RefreshPresence(ctx, cfg.SyntheticSiteCode); err != nil {
				log.Printf("demo presence refresh: %v", err)
			}
		})
	}

	go func() {
		log.Printf("build %s listening on http://%s (demo_mode=%t, site=%s)", buildID, cfg.ListenAddr, cfg.DemoMode, cfg.SyntheticSiteCode)
		if cfg.EnvFile != "" {
			log.Printf("local .env loaded from %s (values not logged)", cfg.EnvFile)
		}
		if cfg.Sarvam.Configured() {
			log.Printf("Sarvam provider key detected in the environment; speech adapter status is reported by /healthz")
		}
		if cfg.AssignmentRetryInterval > 0 {
			log.Printf("durable assignment retry every %s (waiting tasks are re-attempted once an eligible runner exists)", cfg.AssignmentRetryInterval)
		}
		if cfg.DemoMode && cfg.DemoPresenceInterval > 0 {
			log.Printf("demo presence refresh every %s (synthetic on-duty presence, not live presence)", cfg.DemoPresenceInterval)
		}
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	stopWorkers()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	workers.Wait()
	log.Print("stopped")
}

// runEvery calls duty immediately and then once per interval until ctx is cancelled, so a restart or a
// freshly started service does not wait a whole interval before its first pass.
func runEvery(ctx context.Context, every time.Duration, duty func(context.Context)) {
	duty(ctx)
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			duty(ctx)
		}
	}
}

// redact keeps credentials out of logs.
func redact(databaseURL string) string {
	if i := len("postgres://"); len(databaseURL) > i {
		return "postgres://<redacted>"
	}
	return "<redacted>"
}
