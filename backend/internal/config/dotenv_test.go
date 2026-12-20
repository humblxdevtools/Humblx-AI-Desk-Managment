package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyEnvFileParsesAndNeverOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := `# comment line
DFW_TEST_PRESENT=from-file
DFW_TEST_NEW="quoted value"
export DFW_TEST_EXPORTED='single quoted'
DFW_TEST_PLAIN=plain
not a pair
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}

	// An existing environment variable wins over the file, so a launcher or platform override is respected.
	t.Setenv("DFW_TEST_PRESENT", "from-env")
	for _, key := range []string{"DFW_TEST_NEW", "DFW_TEST_EXPORTED", "DFW_TEST_PLAIN"} {
		if _, exists := os.LookupEnv(key); exists {
			t.Fatalf("%s must start unset for this test", key)
		}
		t.Cleanup(func() { _ = os.Unsetenv(key) })
	}

	if !applyEnvFile(path) {
		t.Fatal("applyEnvFile must report a readable file")
	}
	if got := os.Getenv("DFW_TEST_PRESENT"); got != "from-env" {
		t.Fatalf("existing env var must win, got %q", got)
	}
	if got := os.Getenv("DFW_TEST_NEW"); got != "quoted value" {
		t.Fatalf("double quotes must be stripped, got %q", got)
	}
	if got := os.Getenv("DFW_TEST_EXPORTED"); got != "single quoted" {
		t.Fatalf("single quotes must be stripped, got %q", got)
	}
	if got := os.Getenv("DFW_TEST_PLAIN"); got != "plain" {
		t.Fatalf("plain value changed: %q", got)
	}
}

func TestApplyEnvFileIgnoresMissingFile(t *testing.T) {
	if applyEnvFile(filepath.Join(t.TempDir(), "missing.env")) {
		t.Fatal("a missing file must not be reported as applied")
	}
}

func TestLoadDotEnvFindsRepositoryRootFile(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, ".env")
	if err := os.WriteFile(root, []byte("DFW_TEST_LOADED=yes\n"), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}
	nested := filepath.Join(dir, "backend", "cmd")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	t.Setenv("DESKFIREWORK_ENV_FILE", "")
	_ = os.Unsetenv("DFW_TEST_LOADED")
	t.Cleanup(func() { _ = os.Unsetenv("DFW_TEST_LOADED") })

	previous, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(previous) })

	found := loadDotEnv()
	if found == "" {
		t.Fatal("loadDotEnv must ascend to the parent directories to find .env")
	}
	if got := os.Getenv("DFW_TEST_LOADED"); got != "yes" {
		t.Fatalf("expected the parent .env value, got %q", got)
	}
}

func TestSarvamConfiguredRequiresNonEmptyKey(t *testing.T) {
	if (SarvamConfig{}).Configured() {
		t.Fatal("an empty key must not count as configured")
	}
	if (SarvamConfig{APIKey: "   "}).Configured() {
		t.Fatal("a blank key must not count as configured")
	}
	if !(SarvamConfig{APIKey: "test-key"}).Configured() {
		t.Fatal("a present key must count as configured")
	}
}
