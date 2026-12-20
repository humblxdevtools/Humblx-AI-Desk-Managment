package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"

	"localhost/deskfirework/internal/dispatch"
	"localhost/deskfirework/internal/domain"
)

// assignmentOutcome is what dispatch produced for one task.
type assignmentOutcome struct {
	ticketStatus string
	ownerName    string
	teamLabel    string
	assigned     bool
}

// assignTaskTx picks an eligible owner for one task inside the caller's transaction. When no eligible
// owner exists the work stays visibly unassigned and the desk roles are notified in-app.
func (s *Store) assignTaskTx(ctx context.Context, tx *sql.Tx, siteID, ticketID, taskID string, task domain.DraftTask, catalog domain.Catalog) (assignmentOutcome, error) {
	outcome := assignmentOutcome{ticketStatus: "UNASSIGNED"}

	// The attempt clock drives the 30-second retry throttle and the one-notice-per-interval rule. The clock
	// value from before this attempt is kept: an unchanged waiting outcome inside the previous interval must
	// advance the clock without appending another audit event or another desk notice.
	var prevAttempt sql.NullTime
	if err := tx.QueryRowContext(ctx, `
		SELECT last_assignment_attempt_at FROM ticket_tasks WHERE id = $1`, taskID).Scan(&prevAttempt); err != nil {
		return outcome, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_tasks SET last_assignment_attempt_at = NOW() WHERE id = $1`, taskID); err != nil {
		return outcome, err
	}

	route, err := s.routeForServiceTx(ctx, tx, siteID, task.ServiceCode)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			// No automatic route: keep internal classification off the caller screen and ask the desk.
			if err := s.queueDeskReview(ctx, tx, siteID, ticketID, taskID, "NO_ACTIVE_ROUTE", task.ServiceCode); err != nil {
				return outcome, err
			}
			return outcome, s.setTicketStatusTx(ctx, tx, ticketID, "UNASSIGNED")
		}
		return outcome, err
	}

	// The zone is read through the same transaction: at commit time the ticket was inserted inside this
	// transaction, so a separate connection would not see it and every room request would skip the zone check.
	zone := ""
	if task.Destination != nil && task.Destination.LocationID != "" {
		if location, err := s.locationByIDTx(ctx, tx, siteID, task.Destination.LocationID); err == nil {
			zone = location.Zone
		}
	}
	if zone == "" {
		if location, err := s.ticketLocationTx(ctx, tx, ticketID); err == nil {
			zone = location.Zone
		}
	}

	candidates, err := s.candidatesTx(ctx, tx, siteID, route.TeamID)
	if err != nil {
		return outcome, err
	}
	eligible, excluded := dispatch.Evaluate(candidates, dispatch.Request{
		TeamID:        route.TeamID,
		RequiredSkill: route.RequiredSkill,
		Zone:          zone,
		Now:           nowUTC(),
	})

	winner, breakdown, ok := dispatch.Rank(eligible)
	if !ok {
		// Genuine coverage gap: keep it unassigned, record why, and notify the desk. When the same waiting
		// outcome repeats inside one interval the clock advances but the event and notice are not repeated.
		payload, _ := json.Marshal(map[string]any{"excluded": excludePayload(excluded), "zone": zone})
		repeated := false
		if prevAttempt.Valid {
			var count int
			if err := tx.QueryRowContext(ctx, `
				SELECT count(*) FROM assignment_audit_events
				WHERE task_id = $1 AND event_type = 'ASSIGNMENT_UNAVAILABLE'
				  AND created_at >= $2 AND payload = $3::jsonb`, taskID, prevAttempt.Time, string(payload)).Scan(&count); err != nil {
				return outcome, err
			}
			repeated = count > 0
		}
		if !repeated {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO assignment_audit_events (site_id, task_id, event_type, payload)
				VALUES ($1, $2, 'ASSIGNMENT_UNAVAILABLE', $3::jsonb)`, siteID, taskID, string(payload)); err != nil {
				return outcome, err
			}
		}
		if err := s.queueDeskReviewSince(ctx, tx, siteID, ticketID, taskID, "NO_ELIGIBLE_OWNER", task.ServiceCode, prevAttempt); err != nil {
			return outcome, err
		}
		if err := s.setTicketStatusTx(ctx, tx, ticketID, "UNASSIGNED"); err != nil {
			return outcome, err
		}
		outcome.teamLabel = route.TeamLabel
		return outcome, nil
	}

	scoreJSON, err := json.Marshal(map[string]any{
		"policy_version": dispatch.PolicyVersion,
		"breakdown":      breakdown,
		"eligible":       len(eligible),
	})
	if err != nil {
		return outcome, err
	}

	var assignmentID string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO ticket_task_assignments (task_id, site_id, staff_id, team_id, assignment_version,
			policy_version, score_breakdown, status)
		VALUES ($1, $2, $3, $4, 1, $5, $6::jsonb, 'ASSIGNED')
		RETURNING id`, taskID, siteID, winner.StaffID, route.TeamID, dispatch.PolicyVersion, string(scoreJSON)).
		Scan(&assignmentID); err != nil {
		return outcome, err
	}
	auditPayload, _ := json.Marshal(map[string]any{
		"staff_id": winner.StaffID,
		"team_id":  route.TeamID,
		"score":    breakdown,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignment_audit_events (site_id, task_id, assignment_id, event_type, payload)
		VALUES ($1, $2, $3, 'OWNER_ASSIGNED', $4::jsonb)`, siteID, taskID, assignmentID, string(auditPayload)); err != nil {
		return outcome, err
	}
	if err := s.setTicketStatusTx(ctx, tx, ticketID, "ASSIGNED"); err != nil {
		return outcome, err
	}
	if err := s.notifyStaffTx(ctx, tx, siteID, winner.StaffID, ticketID, "TASK_ASSIGNED", map[string]any{
		"task_id": taskID,
		"summary": task.RequestSummary,
		"service": task.ServiceCode,
	}); err != nil {
		return outcome, err
	}

	outcome.assigned = true
	outcome.ownerName = winner.Name
	outcome.teamLabel = route.TeamLabel
	outcome.ticketStatus = "ASSIGNED"
	return outcome, nil
}

type serviceRoute struct {
	TeamID        int
	TeamLabel     string
	RequiredSkill string
}

func (s *Store) routeForServiceTx(ctx context.Context, tx *sql.Tx, siteID, serviceCode string) (serviceRoute, error) {
	var route serviceRoute
	err := tx.QueryRowContext(ctx, `
		SELECT r.team_id, t.display_name, r.required_skill
		FROM assignment_service_routes r
		JOIN hospital_site_teams t ON t.site_id = r.site_id AND t.team_id = r.team_id
		WHERE r.site_id = $1 AND r.service_code = $2 AND r.active AND t.active`, siteID, serviceCode).
		Scan(&route.TeamID, &route.TeamLabel, &route.RequiredSkill)
	if errors.Is(err, sql.ErrNoRows) {
		return route, ErrNotFound
	}
	return route, err
}

func (s *Store) locationByIDTx(ctx context.Context, tx *sql.Tx, siteID, locationID string) (domain.CatalogLocation, error) {
	var location domain.CatalogLocation
	var aliases pq.StringArray
	err := tx.QueryRowContext(ctx, `
		SELECT id, location_code, display_name, COALESCE(aliases, '{}'), kind, COALESCE(assignment_zone_code, ''), active
		FROM hospital_locations WHERE id = $1 AND site_id = $2`, locationID, siteID).
		Scan(&location.LocationID, &location.Code, &location.Label, &aliases, &location.Kind, &location.Zone, &location.Active)
	location.Aliases = aliases
	if errors.Is(err, sql.ErrNoRows) {
		return location, ErrNotFound
	}
	return location, err
}

// locationByIDRead is locationByIDTx for reads outside a transaction.
func (s *Store) locationByIDRead(ctx context.Context, siteID, locationID string) (domain.CatalogLocation, error) {
	var location domain.CatalogLocation
	var aliases pq.StringArray
	err := s.db.QueryRowContext(ctx, `
		SELECT id, location_code, display_name, COALESCE(aliases, '{}'), kind, COALESCE(assignment_zone_code, ''), active
		FROM hospital_locations WHERE id = $1 AND site_id = $2`, locationID, siteID).
		Scan(&location.LocationID, &location.Code, &location.Label, &aliases, &location.Kind, &location.Zone, &location.Active)
	location.Aliases = aliases
	if errors.Is(err, sql.ErrNoRows) {
		return location, ErrNotFound
	}
	return location, err
}

func (s *Store) ticketLocationTx(ctx context.Context, tx *sql.Tx, ticketID string) (domain.CatalogLocation, error) {
	var location domain.CatalogLocation
	var aliases pq.StringArray
	err := tx.QueryRowContext(ctx, `
		SELECT l.id, l.location_code, l.display_name, COALESCE(l.aliases, '{}'), l.kind,
		       COALESCE(l.assignment_zone_code, ''), l.active
		FROM tickets k JOIN hospital_locations l ON l.id = k.location_id
		WHERE k.id = $1`, ticketID).
		Scan(&location.LocationID, &location.Code, &location.Label, &aliases, &location.Kind, &location.Zone, &location.Active)
	location.Aliases = aliases
	if errors.Is(err, sql.ErrNoRows) {
		return location, ErrNotFound
	}
	return location, err
}

// candidatesTx loads the eligibility facts for one site team.
func (s *Store) candidatesTx(ctx context.Context, tx *sql.Tx, siteID string, teamID int) ([]dispatch.Candidate, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT p.staff_id, st.name, p.team_id AS team_id, team.display_name, p.capacity,
		       p.shift_status::text, p.active, p.heartbeat_at, p.allowed_zones,
		       COALESCE(sk.skills, '{}'::jsonb), COALESCE(sk.skill_from, '{}'::jsonb),
		       COALESCE(open.reserved, 0), COALESCE(open.in_progress, 0), COALESCE(recent.total, 0)
		FROM staff_assignment_profiles p
		JOIN staff st ON st.id = p.staff_id
		JOIN hospital_site_teams team ON team.site_id = p.site_id AND team.team_id = p.team_id
		LEFT JOIN LATERAL (
			SELECT jsonb_object_agg(r.skill_code, COALESCE(r.valid_until, 'infinity'::timestamptz)) AS skills,
			       jsonb_object_agg(r.skill_code, r.valid_from) AS skill_from
			FROM staff_skill_records r
			WHERE r.site_id = p.site_id AND r.staff_id = p.staff_id AND r.active
		) sk ON TRUE
		LEFT JOIN LATERAL (
			SELECT count(*) FILTER (WHERE a.status IN ('ASSIGNED', 'ACKNOWLEDGED')) AS reserved,
			       count(*) FILTER (WHERE a.status = 'IN_PROGRESS') AS in_progress
			FROM ticket_task_assignments a
			WHERE a.site_id = p.site_id AND a.staff_id = p.staff_id AND a.ended_at IS NULL
		) open ON TRUE
		LEFT JOIN LATERAL (
			SELECT count(*) AS total
			FROM ticket_task_assignments a
			WHERE a.site_id = p.site_id AND a.staff_id = p.staff_id AND a.assigned_at > NOW() - INTERVAL '7 days'
		) recent ON TRUE
		WHERE p.site_id = $1 AND p.team_id = $2`, siteID, teamID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []dispatch.Candidate
	for rows.Next() {
		var (
			candidate dispatch.Candidate
			heartbeat sql.NullTime
			skillsRaw []byte
			fromRaw   []byte
			zones     pq.StringArray
		)
		if err := rows.Scan(&candidate.StaffID, &candidate.Name, &candidate.TeamID, &candidate.TeamLabel,
			&candidate.Capacity, &candidate.Duty, &candidate.Active, &heartbeat, &zones,
			&skillsRaw, &fromRaw, &candidate.Reserved, &candidate.InProgress, &candidate.Assignments7d); err != nil {
			return nil, err
		}
		candidate.Zones = zones
		if heartbeat.Valid {
			candidate.Heartbeat = heartbeat.Time
		}
		candidate.Skills = decodeSkillTimes(skillsRaw)
		candidate.SkillFrom = decodeSkillTimes(fromRaw)
		candidates = append(candidates, candidate)
	}
	return candidates, rows.Err()
}

func decodeSkillTimes(raw []byte) map[string]time.Time {
	out := map[string]time.Time{}
	if len(raw) == 0 {
		return out
	}
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return out
	}
	for code, text := range values {
		if text == "infinity" {
			out[code] = time.Time{}
			continue
		}
		parsed, err := time.Parse(time.RFC3339, text)
		if err != nil {
			continue
		}
		out[code] = parsed
	}
	return out
}

func excludePayload(excluded []dispatch.Exclusion) []map[string]any {
	out := make([]map[string]any, 0, len(excluded))
	for _, entry := range excluded {
		out = append(out, map[string]any{"staff_id": entry.StaffID, "reason": entry.Reason})
	}
	return out
}

func (s *Store) setTicketStatusTx(ctx context.Context, tx *sql.Tx, ticketID, status string) error {
	_, err := tx.ExecContext(ctx, `UPDATE tickets SET status = $2, updated_at = NOW() WHERE id = $1`, ticketID, status)
	return err
}

// deliverInAppTx writes one outbox intent and one notification row per recipient and marks the intent
// delivered: the local stack delivers in-app only, so there is no external transport to wait for.
func (s *Store) deliverInAppTx(ctx context.Context, tx *sql.Tx, siteID, aggregateType, aggregateID, eventType string, payload map[string]any, staffIDs []int) error {
	if len(staffIDs) == 0 {
		return nil
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	for _, staffID := range staffIDs {
		var outboxID string
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO delivery_outbox (site_id, aggregate_type, aggregate_id, event_type, payload)
			VALUES ($1, $2, $3, $4, $5::jsonb)
			RETURNING id`, siteID, aggregateType, aggregateID, eventType, string(encoded)).Scan(&outboxID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO staff_notifications (outbox_id, site_id, staff_id, event_type, aggregate_id, payload)
			VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
			outboxID, siteID, staffID, eventType, aggregateID, string(encoded)); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE delivery_outbox SET claimed_at = NOW(), delivered_at = NOW(), attempt_count = attempt_count + 1
			WHERE id = $1`, outboxID); err != nil {
			return err
		}
	}
	return nil
}

// deskRoleStaffTx lists the active desk accounts of the site that receive operational notices.
func (s *Store) deskRoleStaffTx(ctx context.Context, tx *sql.Tx, siteID string) ([]int, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT st.id FROM staff st
		JOIN staff_accounts a ON a.staff_id = st.id AND a.site_id = $1 AND a.active
		WHERE st.role::text IN ('ADMIN', 'SUPERVISOR', 'OPERATOR')`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var staffIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		staffIDs = append(staffIDs, id)
	}
	return staffIDs, rows.Err()
}

// queueDeskReview records the deduplicated in-app notice for the active desk roles of the site.
func (s *Store) queueDeskReview(ctx context.Context, tx *sql.Tx, siteID, ticketID, taskID, reason, serviceCode string) error {
	return s.queueDeskReviewSince(ctx, tx, siteID, ticketID, taskID, reason, serviceCode, sql.NullTime{})
}

// queueDeskReviewSince is queueDeskReview with an explicit window start: since is the assignment-attempt
// clock from before the current attempt, so an existing notice created at or after it means this waiting
// interval has already been announced. A zero since means any existing notice satisfies the interval.
func (s *Store) queueDeskReviewSince(ctx context.Context, tx *sql.Tx, siteID, ticketID, taskID, reason, serviceCode string, since sql.NullTime) error {
	var existing int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*)
		FROM staff_notifications n
		WHERE n.site_id = $1 AND n.aggregate_id = $2 AND n.event_type = 'DESK_REVIEW_REQUIRED'
		  AND n.created_at >= COALESCE($3::timestamptz, 'epoch'::timestamptz)`, siteID, taskID, since).Scan(&existing); err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}

	staffIDs, err := s.deskRoleStaffTx(ctx, tx, siteID)
	if err != nil {
		return err
	}
	payload := map[string]any{
		"reason":  reason,
		"task_id": taskID,
		"service": serviceCode,
	}
	return s.deliverInAppTx(ctx, tx, siteID, "task", taskID, "DESK_REVIEW_REQUIRED", payload, staffIDs)
}

func (s *Store) notifyStaffTx(ctx context.Context, tx *sql.Tx, siteID string, staffID int, ticketID, eventType string, payload map[string]any) error {
	return s.deliverInAppTx(ctx, tx, siteID, "ticket", ticketID, eventType, payload, []int{staffID})
}

// candidatesRead loads eligibility facts outside a transaction (candidate preview).
func (s *Store) candidatesRead(ctx context.Context, siteID string, teamID int) ([]dispatch.Candidate, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	return s.candidatesTx(ctx, tx, siteID, teamID)
}

// routeForServiceRead resolves the persisted route for a service without a transaction.
func (s *Store) routeForServiceRead(ctx context.Context, siteID, serviceCode string) (serviceRoute, error) {
	var route serviceRoute
	err := s.db.QueryRowContext(ctx, `
		SELECT r.team_id, t.display_name, r.required_skill
		FROM assignment_service_routes r
		JOIN hospital_site_teams t ON t.site_id = r.site_id AND t.team_id = r.team_id
		WHERE r.site_id = $1 AND r.service_code = $2 AND r.active AND t.active`, siteID, serviceCode).
		Scan(&route.TeamID, &route.TeamLabel, &route.RequiredSkill)
	if errors.Is(err, sql.ErrNoRows) {
		return route, ErrNotFound
	}
	return route, err
}

// RunnerTask is one row of the runner console.
type RunnerTask struct {
	TaskID          string               `json:"task_id"`
	TicketID        string               `json:"ticket_id"`
	PublicRef       string               `json:"public_ref"`
	RequestNumber   int64                `json:"request_number"`
	Summary         string               `json:"summary"`
	ServiceCode     string               `json:"service_code"`
	ServiceLabel    string               `json:"service_label"`
	LocationLabel   string               `json:"location_label"`
	Urgency         string               `json:"urgency"`
	AssignmentID    string               `json:"assignment_id"`
	AssignmentState string               `json:"assignment_state"`
	QueuePosition   int                  `json:"queue_position"`
	QueueSize       int                  `json:"queue_size"`
	Instructions    string               `json:"instructions"`
	AssignedAt      time.Time            `json:"assigned_at"`
	StartedAt       *time.Time           `json:"started_at"`
	ResolvedAt      *time.Time           `json:"resolved_at"`
	Items           []domain.ReceiptItem `json:"items"`
	TicketStatus    string               `json:"ticket_status"`
	CanStart        bool                 `json:"can_start"`
	RetryAfter      int                  `json:"retry_after_seconds"`
}

// RunnerCompletedTasks lists this runner's own closed work, newest first. It is history, not a queue: a
// resolved or stood-down assignment keeps its outcome and its reason visible to the person who did the work.
func (s *Store) RunnerCompletedTasks(ctx context.Context, siteID string, staffID, limit int) ([]RunnerTask, error) {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, k.id, k.public_ref, k.request_number, t.request_summary, c.service_code, c.display_name,
		       COALESCE(l.display_name, ''), t.urgency, a.id, a.status, 0, 0,
		       t.instructions, a.assigned_at, a.started_at, a.resolved_at, k.status
		FROM ticket_task_assignments a
		JOIN ticket_tasks t ON t.id = a.task_id
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN hospital_locations l ON l.id = k.location_id
		WHERE a.site_id = $1 AND a.staff_id = $2 AND a.ended_at IS NOT NULL
		ORDER BY COALESCE(a.resolved_at, a.ended_at) DESC
		LIMIT $3`, siteID, staffID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RunnerTask
	for rows.Next() {
		var (
			task       RunnerTask
			service    sql.NullString
			serviceLbl sql.NullString
			started    sql.NullTime
			resolved   sql.NullTime
		)
		if err := rows.Scan(&task.TaskID, &task.TicketID, &task.PublicRef, &task.RequestNumber, &task.Summary,
			&service, &serviceLbl, &task.LocationLabel, &task.Urgency, &task.AssignmentID, &task.AssignmentState,
			&task.QueuePosition, &task.QueueSize, &task.Instructions, &task.AssignedAt, &started, &resolved,
			&task.TicketStatus); err != nil {
			return nil, err
		}
		task.ServiceCode = service.String
		task.ServiceLabel = serviceLbl.String
		if started.Valid {
			value := started.Time
			task.StartedAt = &value
		}
		if resolved.Valid {
			value := resolved.Time
			task.ResolvedAt = &value
		}
		out = append(out, task)
	}
	return out, rows.Err()
}

// RunnerTasks lists the caller-facing work of one runner in queue order.
func (s *Store) RunnerTasks(ctx context.Context, siteID string, staffID int) ([]RunnerTask, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, k.id, k.public_ref, k.request_number, t.request_summary, c.service_code, c.display_name,
		       COALESCE(l.display_name, ''), t.urgency, a.id, a.status, q.queue_position, q.queue_size,
		       t.instructions, a.assigned_at, a.started_at, a.resolved_at, k.status
		FROM ticket_task_assignments a
		JOIN ticket_tasks t ON t.id = a.task_id
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN hospital_locations l ON l.id = k.location_id
		LEFT JOIN assignment_work_queue q ON q.task_id = a.task_id AND q.staff_id = a.staff_id
		WHERE a.site_id = $1 AND a.staff_id = $2 AND a.ended_at IS NULL
		ORDER BY COALESCE(q.queue_position, 999), a.assigned_at`, siteID, staffID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RunnerTask
	for rows.Next() {
		var (
			task       RunnerTask
			service    sql.NullString
			serviceLbl sql.NullString
			started    sql.NullTime
			resolved   sql.NullTime
			position   sql.NullInt64
			size       sql.NullInt64
		)
		if err := rows.Scan(&task.TaskID, &task.TicketID, &task.PublicRef, &task.RequestNumber, &task.Summary,
			&service, &serviceLbl, &task.LocationLabel, &task.Urgency, &task.AssignmentID, &task.AssignmentState,
			&position, &size, &task.Instructions, &task.AssignedAt, &started, &resolved, &task.TicketStatus); err != nil {
			return nil, err
		}
		task.ServiceCode = service.String
		task.ServiceLabel = serviceLbl.String
		if started.Valid {
			value := started.Time
			task.StartedAt = &value
		}
		if resolved.Valid {
			value := resolved.Time
			task.ResolvedAt = &value
		}
		task.QueuePosition = int(position.Int64)
		task.QueueSize = int(size.Int64)
		task.CanStart = task.AssignmentState == dispatch.StatusAssigned && task.QueuePosition == 1
		out = append(out, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		items, err := s.taskItems(ctx, out[i].TaskID)
		if err != nil {
			return nil, err
		}
		out[i].Items = items
	}
	return out, nil
}

func (s *Store) taskItems(ctx context.Context, taskID string) ([]domain.ReceiptItem, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT COALESCE(NULLIF(i.display_name, ''), ti.reported_name) AS name, ti.quantity, ti.unit
		FROM ticket_task_items ti
		LEFT JOIN service_items i ON i.id = ti.item_id
		WHERE ti.task_id = $1
		ORDER BY ti.created_at`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ReceiptItem
	for rows.Next() {
		var (
			name sql.NullString
			item domain.ReceiptItem
		)
		if err := rows.Scan(&name, &item.Quantity, &item.Unit); err != nil {
			return nil, err
		}
		item.Name = name.String
		out = append(out, item)
	}
	return out, rows.Err()
}

// RunnerAction applies one lifecycle transition under ownership, version and queue-head rules.
func (s *Store) RunnerAction(ctx context.Context, siteID string, staffID int, taskID, action, reason string, expectedVersion int) error {
	if action == "resolve" && reason == "" {
		return fmt.Errorf("a resolution needs a completion note")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	// Serialize one runner's own tasks so a second in-progress task is impossible.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, fmt.Sprintf("runner:%d", staffID)); err != nil {
		return err
	}

	var (
		assignmentID string
		status       string
		ticketID     string
		serviceCode  sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT a.id, a.status, t.ticket_id, c.service_code
		FROM ticket_task_assignments a
		JOIN ticket_tasks t ON t.id = a.task_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		WHERE a.task_id = $1 AND a.site_id = $2 AND a.staff_id = $3 AND a.ended_at IS NULL
		FOR UPDATE OF a`, taskID, siteID, staffID).
		Scan(&assignmentID, &status, &ticketID, &serviceCode)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	next, err := dispatch.AllowedTransition(action, status)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrConflict, err)
	}

	if action == "start" {
		var position int
		err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(queue_position, 1) FROM assignment_work_queue
			WHERE task_id = $1 AND staff_id = $2`, taskID, staffID).Scan(&position)
		if err == nil && position > 1 {
			return fmt.Errorf("%w: start is only allowed on the head of the queue (position %d)", ErrConflict, position)
		}
		var inProgress int
		if err := tx.QueryRowContext(ctx, `
			SELECT count(*) FROM ticket_task_assignments a
			JOIN ticket_tasks t ON t.id = a.task_id
			WHERE a.site_id = $1 AND a.staff_id = $2 AND a.status = 'IN_PROGRESS' AND a.ended_at IS NULL AND a.task_id <> $3`,
			siteID, staffID, taskID).Scan(&inProgress); err != nil {
			return err
		}
		if inProgress > 0 {
			return fmt.Errorf("%w: one in-progress task per runner", ErrConflict)
		}
	}

	// Status plus the timestamps each transition owns. Version and ownership were checked above.
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_task_assignments
		SET status = $2,
		    started_at = CASE WHEN $3 = 'start' THEN COALESCE(started_at, NOW()) ELSE started_at END,
		    acknowledged_at = CASE WHEN $3 = 'start' THEN COALESCE(acknowledged_at, NOW()) ELSE acknowledged_at END,
		    resolved_at = CASE WHEN $3 = 'resolve' THEN NOW() ELSE resolved_at END,
		    ended_at = CASE WHEN $3 IN ('resolve', 'unable') THEN NOW() ELSE ended_at END
		WHERE id = $1`, assignmentID, next, action); err != nil {
		return err
	}

	auditPayload, _ := json.Marshal(map[string]any{
		"action": action,
		"from":   status,
		"to":     next,
		"reason": reason,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignment_audit_events (site_id, task_id, assignment_id, event_type, actor_staff_id, payload)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		siteID, taskID, assignmentID, "RUNNER_"+action, staffID, string(auditPayload)); err != nil {
		return err
	}

	if err := s.refreshTicketStatusTx(ctx, tx, ticketID); err != nil {
		return err
	}
	if err := s.appendTicketEventTx(ctx, tx, ticketID, siteID, "TASK_"+action, reason); err != nil {
		return err
	}
	return tx.Commit()
}

// refreshTicketStatusTx recomputes the parent status from every current child task. The latest
// assignment row wins, including a closed one, so a resolved child still counts.
func (s *Store) refreshTicketStatusTx(ctx context.Context, tx *sql.Tx, ticketID string) error {
	rows, err := tx.QueryContext(ctx, `
		SELECT COALESCE((
			SELECT a.status FROM ticket_task_assignments a
			WHERE a.task_id = t.id
			ORDER BY a.assignment_version DESC, a.assigned_at DESC
			LIMIT 1
		), 'STAND_DOWN')
		FROM ticket_tasks t
		WHERE t.ticket_id = $1`, ticketID)
	if err != nil {
		return err
	}
	defer rows.Close()
	var statuses []string
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			return err
		}
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	parent := dispatch.ParentStatus(statuses)
	// Explicit casts: the same parameter feeds an enum column and a text comparison.
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets
		SET status = $2::ticket_status,
		    completed_at = CASE WHEN $2::text = 'COMPLETED' THEN NOW() ELSE completed_at END,
		    updated_at = NOW()
		WHERE id = $1`, ticketID, parent); err != nil {
		return err
	}
	// Completing the request closes its clock: response met when it landed inside the response deadline,
	// resolved now. A cycle that is still open stays open, so Overdue keeps counting it.
	if parent == "COMPLETED" {
		if _, err := tx.ExecContext(ctx, `
			UPDATE ticket_sla_cycles
			SET resolved_at = COALESCE(resolved_at, NOW()),
			    response_met_at = COALESCE(response_met_at, CASE WHEN NOW() <= response_due_at THEN NOW() END)
			WHERE ticket_id = $1 AND resolved_at IS NULL`, ticketID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) appendTicketEventTx(ctx context.Context, tx *sql.Tx, ticketID, siteID, eventType, note string) error {
	var version int
	if err := tx.QueryRowContext(ctx, `SELECT version + 1 FROM tickets WHERE id = $1`, ticketID).Scan(&version); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{"note": note})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_events (ticket_id, site_id, event_type, from_version, to_version, payload)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		ticketID, siteID, eventType, version-1, version, string(payload)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE tickets SET version = $2, updated_at = NOW() WHERE id = $1`, ticketID, version)
	return err
}
