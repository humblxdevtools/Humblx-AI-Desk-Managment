package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv reads a local, git-ignored .env file so an operator can keep provider credentials and local
// settings in one place instead of exporting them in every shell. Existing process environment variables
// always win, so a launcher script or the hosting platform can override anything. Nothing read here is
// logged or echoed; only the file path is reported back.
//
// Search order: DESKFIREWORK_ENV_FILE when set, then ./.env, then up to five parent directories so a
// binary started from backend/ still finds the repository-root .env.
func loadDotEnv() string {
	if explicit := strings.TrimSpace(os.Getenv("DESKFIREWORK_ENV_FILE")); explicit != "" {
		if applyEnvFile(explicit) {
			return explicit
		}
		return ""
	}
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for depth := 0; depth <= 5; depth++ {
		candidate := filepath.Join(dir, ".env")
		if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
			if applyEnvFile(candidate) {
				return candidate
			}
			return ""
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// applyEnvFile parses simple KEY=VALUE lines. Blank lines and lines starting with # are ignored, an
// optional leading "export " is accepted, and surrounding single or double quotes are stripped.
func applyEnvFile(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			first, last := value[0], value[len(value)-1]
			if (first == '"' && last == '"') || (first == '\'' && last == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, value)
	}
	return true
}
