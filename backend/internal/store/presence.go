package store

import (
	"context"
	"fmt"
	"time"
)

// RefreshPresence moves every active assignment profile heartbeat to now.
//
// The eligibility window is the documented 0-120 seconds, so a demo or a test run must state presence
// explicitly: fixtures carry relative heartbeat ages that expire on their own (fixtures/README.md).
// This is a demo affordance, not a way to fake physical delivery or availability.
func (s *Store) RefreshPresence(ctx context.Context, siteCode string) error {
	siteID, err := s.SiteID(ctx, siteCode)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE staff_assignment_profiles SET heartbeat_at = $2, updated_at = NOW()
		WHERE site_id = $1 AND active`, siteID, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("refresh presence: %w", err)
	}
	if _, err := result.RowsAffected(); err != nil {
		return err
	}
	return nil
}
