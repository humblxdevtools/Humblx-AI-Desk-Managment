// Package config reads runtime configuration from the environment.
// No credential is compiled in; the local defaults only name the isolated synthetic demo stack.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ListenAddr        string
	DatabaseURL       string
	DemoMode          bool
	SyntheticSiteCode string
	BrowserDist       string
	MediaDir          string
	CallerCopyFile    string
	BrowserBaseURL    string
}

func Load() (Config, error) {
	cfg := Config{
		ListenAddr:        env("DESKFIREWORK_LISTEN", "127.0.0.1:18080"),
		DatabaseURL:       env("DATABASE_URL", "postgres://deskfirework:deskfirework_local_only@127.0.0.1:25432/deskfirework_demo?sslmode=disable"),
		SyntheticSiteCode: env("SYNTHETIC_SITE_CODE", "p4-synthetic-demo"),
		BrowserDist:       env("BROWSER_DIST", "frontend/dist"),
		MediaDir:          env("MEDIA_DIR", "data-local/media"),
		CallerCopyFile:    env("CALLER_COPY_FILE", "fixtures/caller-copy-reference.json"),
		BrowserBaseURL:    env("BROWSER_BASE_URL", "http://localhost:18080"),
	}

	demo, err := strconv.ParseBool(env("DEMO_MODE", "true"))
	if err != nil {
		return Config{}, fmt.Errorf("DEMO_MODE must be a boolean: %w", err)
	}
	cfg.DemoMode = demo

	if strings.TrimSpace(cfg.SyntheticSiteCode) == "" {
		return Config{}, fmt.Errorf("SYNTHETIC_SITE_CODE must not be empty")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
