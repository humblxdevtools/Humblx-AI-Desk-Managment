package config

import (
	"testing"
	"time"
)

func TestLoadBackgroundIntervals(t *testing.T) {
	t.Setenv("ASSIGNMENT_RETRY_SECONDS", "")
	t.Setenv("DEMO_PRESENCE_SECONDS", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.AssignmentRetryInterval != 15*time.Second || cfg.DemoPresenceInterval != 45*time.Second {
		t.Fatalf("defaults: retry=%s presence=%s", cfg.AssignmentRetryInterval, cfg.DemoPresenceInterval)
	}

	t.Setenv("ASSIGNMENT_RETRY_SECONDS", "0")
	t.Setenv("DEMO_PRESENCE_SECONDS", "30")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load explicit: %v", err)
	}
	if cfg.AssignmentRetryInterval != 0 || cfg.DemoPresenceInterval != 30*time.Second {
		t.Fatalf("explicit: retry=%s presence=%s", cfg.AssignmentRetryInterval, cfg.DemoPresenceInterval)
	}

	for _, bad := range []string{"-1", "soon"} {
		t.Setenv("ASSIGNMENT_RETRY_SECONDS", bad)
		if _, err := Load(); err == nil {
			t.Fatalf("ASSIGNMENT_RETRY_SECONDS=%q must be refused", bad)
		}
	}
	t.Setenv("ASSIGNMENT_RETRY_SECONDS", "15")
	t.Setenv("DEMO_PRESENCE_SECONDS", "-5")
	if _, err := Load(); err == nil {
		t.Fatal("DEMO_PRESENCE_SECONDS=-5 must be refused")
	}
}
