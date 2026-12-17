package httpapi_test

// Integration coverage for gate M5: the approved static caller copy per locale, the policy controls the desk
// owes an operator, and the refusal paths that keep synthetic data from pretending to be hospital policy.

import (
	"net/http"
	"testing"
)

func TestGateM5PresentationAndPolicy(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	_, server, base := newTestStack(t, databaseURL)

	admin, operator, _ := roleClients(t, base, server.URL)

	// ---- the approved corpus is served per locale, keyed by its English source ----------------
	locales := admin.must("GET", "/api/v1/intake/copy", nil, http.StatusOK)
	list := digSlice(locales.body, "locales")
	if len(list) != 24 {
		t.Fatalf("the approved corpus covers 24 non-English choices, got %d", len(list))
	}
	if digString(locales.body, "source") != "en" {
		t.Fatal("English must stay the source language")
	}
	layers := digSlice(locales.body, "layers")
	if len(layers) == 0 {
		t.Fatal("the copy endpoint must state which presentation layers are configured")
	}

	hindi := admin.must("GET", "/api/v1/intake/copy/Hindi", nil, http.StatusOK)
	entries, ok := dig(hindi.body, "entries").(map[string]any)
	if !ok || len(entries) < 480 {
		t.Fatalf("the Hindi dictionary must carry the approved corpus, got %d entries", len(entries))
	}
	if !hasPlaceholder(entries) {
		t.Fatal("at least one entry must keep its {v0} placeholder so substitution stays positional")
	}
	if !containsValue(entries, "जवाब") {
		t.Fatal("the Hindi dictionary should contain Devanagari wording")
	}

	// A locale that is not approved is refused rather than guessed.
	admin.must("GET", "/api/v1/intake/copy/Klingon", nil, http.StatusNotFound)

	// ---- policy controls ----------------------------------------------------------------------
	recording := admin.must("GET", "/api/v1/admin/recording-policy", nil, http.StatusOK)
	if digString(recording.body, "policy", "policy_mode") != "UNCONFIGURED" {
		t.Fatalf("the synthetic demo starts unconfigured: %s", truncate(recording.raw))
	}
	// Enabling cleanup without a notice and a window is refused.
	admin.must("PUT", "/api/v1/admin/recording-policy", map[string]any{
		"policy_mode": "SYNTHETIC", "cleanup_enabled": true,
	}, http.StatusConflict)

	callerPolicy := admin.must("GET", "/api/v1/admin/caller-session-policy", nil, http.StatusOK)
	startVersion := int(digFloat(callerPolicy.body, "policy", "version"))
	updated := admin.must("PUT", "/api/v1/admin/caller-session-policy", map[string]any{
		"idle_timeout_hours": 48, "expected_version": startVersion,
	}, http.StatusOK)
	if hours := digFloat(updated.body, "policy", "idle_timeout_hours"); hours != 48 {
		t.Fatalf("want the new idle timeout, got %v", hours)
	}
	if version := digFloat(updated.body, "policy", "version"); int(version) != startVersion+1 {
		t.Fatalf("the policy version must advance, got %v", version)
	}
	// A stale version is refused.
	admin.must("PUT", "/api/v1/admin/caller-session-policy", map[string]any{
		"idle_timeout_hours": 24, "expected_version": startVersion,
	}, http.StatusConflict)
	admin.must("PUT", "/api/v1/admin/caller-session-policy", map[string]any{"idle_timeout_hours": 0}, http.StatusBadRequest)

	// Policy views and writes are admin-scoped: a desk operator cannot read or change them.
	operator.must("GET", "/api/v1/admin/sla/policies", nil, http.StatusForbidden)
	operator.must("POST", "/api/v1/admin/sla/policies", map[string]any{"service_code": "LINEN_DELIVERY"}, http.StatusForbidden)

	// The demo database may already carry versions from an earlier run, so the assertions are relative.
	before := admin.must("GET", "/api/v1/admin/sla/policies", nil, http.StatusOK)
	highest := 0
	for _, raw := range digSlice(before.body, "policies") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if entry["service_code"] == "LINEN_DELIVERY" && entry["urgency"] == "ROUTINE" {
			if version := int(digFloat(entry, "policy_version")); version > highest {
				highest = version
			}
		}
	}

	created := admin.must("POST", "/api/v1/admin/sla/policies", map[string]any{
		"service_code": "LINEN_DELIVERY", "urgency": "ROUTINE",
		"response_minutes": 30, "resolution_minutes": 240, "demo_only": true,
	}, http.StatusCreated)
	if version := int(digFloat(created.body, "policy", "policy_version")); version != highest+1 {
		t.Fatalf("the next version must be %d, got %d", highest+1, version)
	}
	second := admin.must("POST", "/api/v1/admin/sla/policies", map[string]any{
		"service_code": "LINEN_DELIVERY", "urgency": "ROUTINE",
		"response_minutes": 15, "resolution_minutes": 120, "demo_only": true,
	}, http.StatusCreated)
	if version := int(digFloat(second.body, "policy", "policy_version")); version != highest+2 {
		t.Fatalf("the following version must be %d, got %d", highest+2, version)
	}
	policies := admin.must("GET", "/api/v1/admin/sla/policies", nil, http.StatusOK)
	active := 0
	for _, raw := range digSlice(policies.body, "policies") {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if entry["service_code"] == "LINEN_DELIVERY" && entry["urgency"] == "ROUTINE" && entry["active"] == true {
			active++
		}
	}
	if active != 1 {
		t.Fatalf("exactly one version may stay active per rule, got %d", active)
	}
	// Nonsense thresholds and urgencies are refused instead of stored.
	admin.must("POST", "/api/v1/admin/sla/policies", map[string]any{
		"service_code": "LINEN_DELIVERY", "urgency": "WHENEVER", "response_minutes": 5, "resolution_minutes": 10,
	}, http.StatusBadRequest)
	admin.must("POST", "/api/v1/admin/sla/policies", map[string]any{
		"service_code": "LINEN_DELIVERY", "urgency": "URGENT", "response_minutes": 60, "resolution_minutes": 30,
	}, http.StatusBadRequest)

	// Restore the demo default so the next run starts from the synthetic baseline.
	admin.must("PUT", "/api/v1/admin/caller-session-policy", map[string]any{"idle_timeout_hours": 24}, http.StatusOK)
}

func hasPlaceholder(entries map[string]any) bool {
	for _, value := range entries {
		if text, ok := value.(string); ok {
			if len(text) > 0 && contains(text, "{v0}") {
				return true
			}
		}
	}
	return false
}

func containsValue(entries map[string]any, needle string) bool {
	for _, value := range entries {
		if text, ok := value.(string); ok && contains(text, needle) {
			return true
		}
	}
	return false
}

func contains(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && (func() bool {
		for i := 0; i+len(needle) <= len(haystack); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}
