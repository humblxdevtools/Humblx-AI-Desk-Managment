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
	// EnvFile is the local .env file that was loaded, when one exists. The path only; never values.
	EnvFile string
	Sarvam  SarvamConfig
}

// SarvamConfig carries the server-side provider settings. The key stays in the process environment (loaded
// from the git-ignored .env) and is never sent to the browser or written to logs. Defaults follow the Sarvam
// documentation for new integrations: Saaras v4 for speech-to-text and Bulbul v4 Flash for text-to-speech.
type SarvamConfig struct {
	APIKey      string
	BaseURL     string
	STTModel    string
	TTSModel    string
	TTSSpeaker  string
	TTSLanguage string
	ChatModel   string
}

// Configured reports whether a provider key is present. It says nothing about whether an adapter is wired.
func (c SarvamConfig) Configured() bool {
	return strings.TrimSpace(c.APIKey) != ""
}

func Load() (Config, error) {
	// Read the optional local .env first so every value below can come from it when the shell has not set it.
	loadedEnv := loadDotEnv()

	cfg := Config{
		ListenAddr:        env("DESKFIREWORK_LISTEN", "127.0.0.1:18080"),
		DatabaseURL:       env("DATABASE_URL", "postgres://deskfirework:deskfirework_local_only@127.0.0.1:25432/deskfirework_demo?sslmode=disable"),
		SyntheticSiteCode: env("SYNTHETIC_SITE_CODE", "p4-synthetic-demo"),
		BrowserDist:       env("BROWSER_DIST", "frontend/dist"),
		MediaDir:          env("MEDIA_DIR", "data-local/media"),
		CallerCopyFile:    env("CALLER_COPY_FILE", "fixtures/caller-copy-reference.json"),
		BrowserBaseURL:    env("BROWSER_BASE_URL", "http://localhost:18080"),
		EnvFile:           loadedEnv,
		Sarvam: SarvamConfig{
			APIKey:      strings.TrimSpace(os.Getenv("SARVAM_API_KEY")),
			BaseURL:     env("SARVAM_BASE_URL", "https://api.sarvam.ai"),
			STTModel:    env("SARVAM_STT_MODEL", "saaras:v4"),
			TTSModel:    env("SARVAM_TTS_MODEL", "bulbul:v4-flash"),
			TTSSpeaker:  env("SARVAM_TTS_SPEAKER", "shubh_enhi_ads"),
			TTSLanguage: env("SARVAM_TTS_LANGUAGE", "en-IN"),
			ChatModel:   env("SARVAM_CHAT_MODEL", "sarvam-105b"),
		},
	}
	if os.Getenv("DESKFIREWORK_HOSTED_DEMO") == "true" {
		// lib/pq's unnamed statements require session affinity. The hosted demo also holds a
		// session-level lock while starting up, so use Neon's direct connection when available.
		if direct := os.Getenv("DATABASE_URL_UNPOOLED"); direct != "" {
			cfg.DatabaseURL = direct
		}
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
