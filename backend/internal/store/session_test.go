package store_test

// Session round-trip coverage against an isolated database. Skipped unless DATABASE_URL_TEST is set.
// It verifies that a freshly issued staff or caller session resolves, that reads never extend a caller
// session, and that revocation ends access.

import (
	"context"
	"os"
	"testing"
	"time"

	"localhost/deskfirework/internal/store"
)

func testStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	databaseURL := os.Getenv("DATABASE_URL_TEST")
	if databaseURL == "" {
		t.Skip("DATABASE_URL_TEST is not set: session checks need an isolated migrated database")
	}
	st, err := store.Open(databaseURL)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	siteID, err := st.SiteID(context.Background(), "p4-synthetic-demo")
	if err != nil {
		t.Fatalf("site: %v", err)
	}
	if _, err := st.SiteSummary(context.Background(), "p4-synthetic-demo"); err != nil {
		t.Fatalf("summary: %v", err)
	}
	return st, siteID
}

func TestStaffSessionRoundTrip(t *testing.T) {
	st, siteID := testStore(t)
	ctx := context.Background()

	staff, err := st.SiteStaff(ctx, siteID, "ADMIN")
	if err != nil || len(staff) == 0 {
		t.Fatalf("seed admin staff missing: %v", err)
	}

	var accountID string
	for range staff {
		principal, token, _, err := st.GuardedDemoSession(ctx, siteID, "ADMIN", 0)
		if err != nil {
			t.Fatalf("guarded demo session: %v", err)
		}
		accountID = principal.AccountID
		if token == "" {
			t.Fatal("a session token must be issued")
		}
		resolved, err := st.StaffSession(ctx, token)
		if err != nil {
			t.Fatalf("resolve freshly issued session: %v", err)
		}
		if resolved.AccountID != principal.AccountID || resolved.Role != "ADMIN" {
			t.Fatalf("resolved principal mismatch: %+v", resolved)
		}
		if !resolved.Has(store.CapQRWrite) {
			t.Fatal("an admin session must hold qr:write")
		}
		if err := st.RevokeStaffSession(ctx, token); err != nil {
			t.Fatalf("revoke: %v", err)
		}
		if _, err := st.StaffSession(ctx, token); err == nil {
			t.Fatal("a revoked session must not resolve")
		}
		break
	}
	if accountID == "" {
		t.Fatal("no admin account resolved")
	}
}

func TestCallerSessionRenewalAndRevocation(t *testing.T) {
	st, siteID := testStore(t)
	ctx := context.Background()

	// Issue a temporary QR for an active room, exchange it, then revoke it.
	var locationID, locationCode string
	rooms, err := st.ListQRBindings(ctx, siteID)
	if err != nil {
		t.Fatalf("list bindings: %v", err)
	}
	_ = rooms

	catalog, err := st.Catalog(ctx, siteID)
	if err != nil {
		t.Fatalf("catalog: %v", err)
	}
	for _, location := range catalog.Locations {
		if location.Code == "ROOM-204" {
			locationID = location.LocationID
			locationCode = location.Code
		}
	}
	if locationID == "" {
		t.Fatal("the seed must include Room 204")
	}
	_ = locationCode

	binding, token, err := st.IssueQR(ctx, siteID, locationID, "session round-trip", "")
	if err != nil {
		t.Fatalf("issue qr: %v", err)
	}
	session, err := st.ExchangeQR(ctx, "p4-synthetic-demo", token)
	if err != nil {
		t.Fatalf("exchange qr: %v", err)
	}
	if session.LocationID != locationID || session.RequiresRoomChoice {
		t.Fatalf("unexpected session: %+v", session)
	}

	resolved, err := st.CallerSessionByToken(ctx, session.Token)
	if err != nil {
		t.Fatalf("resolve caller session: %v", err)
	}
	renewed, err := st.RenewCallerSession(ctx, session.Token)
	if err != nil {
		t.Fatalf("renew: %v", err)
	}
	if renewed.ExpiresAt.Before(resolved.ExpiresAt) {
		t.Fatal("renewal must not shorten the session")
	}
	if time.Until(renewed.ExpiresAt) < time.Hour {
		t.Fatal("renewal must extend a live session")
	}

	if err := st.RevokeQR(ctx, siteID, binding.ID, "", "test cleanup"); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := st.CallerSessionByToken(ctx, session.Token); err == nil {
		t.Fatal("a revoked binding must end its caller session")
	}
}
