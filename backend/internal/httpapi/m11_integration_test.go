package httpapi_test

// Integration coverage for gate M11: the notification list must never hide unread notices behind its row limit.

import (
	"context"
	"net/http"
	"testing"
)

func TestNotificationsKeepUnreadVisibleBeyondTheLimit(t *testing.T) {
	databaseURL := requireTestDatabase(t)
	st, server, client := newTestStack(t, databaseURL)
	ctx := context.Background()
	resetOperations(t, st)
	_, operator, _ := roleClients(t, client, server.URL)
	siteID := mustSiteID(t, st, ctx)

	var staffID int
	if err := st.DB().QueryRowContext(ctx, `
		SELECT st.id FROM staff st
		JOIN staff_accounts sa ON sa.staff_id = st.id AND sa.site_id = $1 AND sa.active
		WHERE st.role::text = 'OPERATOR'
		LIMIT 1`, siteID).Scan(&staffID); err != nil {
		t.Fatalf("find operator staff: %v", err)
	}
	insertNotice := func(read bool, minutesAgo int) string {
		var outboxID string
		if err := st.DB().QueryRowContext(ctx, `
			INSERT INTO delivery_outbox (site_id, aggregate_type, aggregate_id, event_type, payload)
			VALUES ($1, 'task', gen_random_uuid(), 'DESK_REVIEW_REQUIRED', '{"note":"fixture"}'::jsonb)
			RETURNING id`, siteID).Scan(&outboxID); err != nil {
			t.Fatalf("insert outbox: %v", err)
		}
		var id string
		if err := st.DB().QueryRowContext(ctx, `
			INSERT INTO staff_notifications (outbox_id, site_id, staff_id, event_type, aggregate_id, payload, created_at, read_at)
			VALUES ($1, $2, $3, 'DESK_REVIEW_REQUIRED', gen_random_uuid(), '{"note":"fixture"}'::jsonb,
			        NOW() - make_interval(mins => $4), CASE WHEN $5 THEN NOW() ELSE NULL END)
			RETURNING id`, outboxID, siteID, staffID, minutesAgo, read).Scan(&id); err != nil {
			t.Fatalf("insert notification: %v", err)
		}
		return id
	}

	// Two unread notices older than 55 read ones: the newest 50 rows are all read, so an unordered limit would
	// cut the unread notices out while UnreadCount still reported them.
	unreadIDs := map[string]bool{}
	for index := 0; index < 2; index += 1 {
		unreadIDs[insertNotice(false, 120+index)] = true
	}
	readIDs := map[string]bool{}
	for index := 0; index < 55; index += 1 {
		readIDs[insertNotice(true, 60-index)] = true
	}

	notices := operator.must("GET", "/api/v1/runner/notifications", nil, http.StatusOK)
	if unread := int(digFloat(notices.body, "unread")); unread != 2 {
		t.Fatalf("unread count: want 2, got %d (%s)", unread, truncate(notices.raw))
	}
	list := digSlice(notices.body, "notifications")
	if len(list) != 52 {
		t.Fatalf("both unread notices plus the 50 most recent read notices are expected, got %d", len(list))
	}
	seenUnread := 0
	for _, raw := range list {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		id, _ := entry["id"].(string)
		readAt := entry["read_at"]
		if unreadIDs[id] {
			seenUnread += 1
			if readAt != nil {
				t.Fatalf("an unread notice must carry no read_at: %v", entry)
			}
		}
		if readIDs[id] && readAt == nil {
			t.Fatalf("a read notice must carry its read_at: %v", entry)
		}
	}
	if seenUnread != 2 {
		t.Fatalf("both unread notices must be listed even though they are older than the newest 50 read rows, got %d", seenUnread)
	}
}
