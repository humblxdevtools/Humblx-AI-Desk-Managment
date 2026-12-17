package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"localhost/deskfirework/internal/dispatch"
	"localhost/deskfirework/internal/domain"
)

// TaskView is one task as staff or the caller may see it.
type TaskView struct {
	TaskID          string               `json:"task_id"`
	TaskKey         string               `json:"task_key"`
	ServiceCode     string               `json:"service_code"`
	ServiceLabel    string               `json:"service_label"`
	Summary         string               `json:"summary"`
	Urgency         string               `json:"urgency"`
	Instructions    string               `json:"instructions"`
	HumanAttention  bool                 `json:"human_attention_required"`
	AssignmentID    string               `json:"assignment_id,omitempty"`
	AssignmentState string               `json:"assignment_state,omitempty"`
	OwnerName       string               `json:"owner_name,omitempty"`
	OwnerStaffID    int                  `json:"owner_staff_id,omitempty"`
	TeamLabel       string               `json:"team_label,omitempty"`
	QueuePosition   int                  `json:"queue_position,omitempty"`
	QueueSize       int                  `json:"queue_size,omitempty"`
	Items           []domain.ReceiptItem `json:"items"`
	NotifiedAt      *time.Time           `json:"notified_at,omitempty"`
}

// TicketView is the shared card/detail projection.
type TicketView struct {
	TicketID      string                  `json:"ticket_id"`
	PublicRef     string                  `json:"public_ref"`
	RequestNumber int64                   `json:"request_number"`
	Status        string                  `json:"status"`
	Urgency       string                  `json:"urgency"`
	Department    string                  `json:"department"`
	LocationID    string                  `json:"location_id,omitempty"`
	Location      string                  `json:"location"`
	Summary       string                  `json:"summary"`
	Source        string                  `json:"source"`
	IntakeChannel string                  `json:"intake_channel"`
	Transcript    string                  `json:"transcript"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
	CompletedAt   *time.Time              `json:"completed_at,omitempty"`
	CompoundID    string                  `json:"parent_compound_id,omitempty"`
	CompoundIndex int                     `json:"compound_index,omitempty"`
	CompoundTotal int                     `json:"compound_total,omitempty"`
	Compound      *dispatch.GroupProgress `json:"compound,omitempty"`
	Tasks         []TaskView              `json:"tasks"`
	Events        []EventView             `json:"events,omitempty"`
}

// EventView is one append-only history entry.
type EventView struct {
	EventType string          `json:"event_type"`
	CreatedAt time.Time       `json:"created_at"`
	Payload   json.RawMessage `json:"payload"`
}

// CallerTickets lists the caller's own requests for the current session only.
func (s *Store) CallerTickets(ctx context.Context, siteID, sessionID string) ([]TicketView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id FROM tickets
		WHERE site_id = $1 AND intake_session_id = $2
		ORDER BY created_at DESC`, siteID, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	views := make([]TicketView, 0, len(ids))
	for _, id := range ids {
		view, err := s.ticketViewByID(ctx, siteID, id, true)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

// CallerTicket returns one request owned by the caller session, matched by public reference or number.
func (s *Store) CallerTicket(ctx context.Context, siteID, sessionID, reference string) (TicketView, error) {
	id, err := s.ticketIDByReference(ctx, siteID, reference, " AND intake_session_id = $3", sessionID)
	if err != nil {
		return TicketView{}, err
	}
	return s.ticketViewByID(ctx, siteID, id, true)
}

// StaffTicket returns one request for a desk or runner principal, with its timeline.
func (s *Store) StaffTicket(ctx context.Context, siteID, reference string) (TicketView, error) {
	id, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return TicketView{}, err
	}
	view, err := s.ticketViewByID(ctx, siteID, id, false)
	if err != nil {
		return TicketView{}, err
	}
	events, err := s.ticketEvents(ctx, siteID, id)
	if err != nil {
		return TicketView{}, err
	}
	view.Events = events
	return view, nil
}

func (s *Store) ticketIDByReference(ctx context.Context, siteID, reference string, extra string, args ...any) (string, error) {
	query := `SELECT id FROM tickets WHERE site_id = $1 AND (public_ref = $2 OR request_number::text = $2)` + extra
	queryArgs := append([]any{siteID, strings.TrimSpace(reference)}, args...)
	var id string
	err := s.db.QueryRowContext(ctx, query, queryArgs...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

// OperatorTickets lists site requests with optional status filter and search.
func (s *Store) OperatorTickets(ctx context.Context, siteID, status, search, attention string, limit int) ([]TicketView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT k.id FROM tickets k
		WHERE k.site_id = $1
		  AND ($2 = '' OR k.status::text = $2)
		  AND ($3 = '' OR k.public_ref ILIKE '%' || $3 || '%' OR k.request_number::text ILIKE '%' || $3 || '%'
		       OR k.transcript ILIKE '%' || $3 || '%' OR k.department ILIKE '%' || $3 || '%')
		  AND ($5 = ''
		       OR ($5 = 'unassigned' AND k.status::text = 'UNASSIGNED')
		       OR ($5 = 'pending_approval' AND k.status::text = 'PENDING_APPROVAL')
		       OR ($5 = 'in_progress' AND k.status::text = 'IN_PROGRESS')
		       OR ($5 = 'on_hold' AND k.status::text = 'ON_HOLD')
		       OR ($5 = 'urgent' AND k.urgency::text = 'URGENT' AND k.status::text NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED'))
		       OR ($5 = 'completed' AND k.status::text IN ('COMPLETED', 'CLOSED'))
		       OR ($5 = 'open' AND k.status::text NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED')))
		ORDER BY k.created_at DESC
		LIMIT $4`, siteID, strings.ToUpper(status), search, limit, strings.ToLower(attention))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	views := make([]TicketView, 0, len(ids))
	for _, id := range ids {
		view, err := s.ticketViewByID(ctx, siteID, id, false)
		if err != nil {
			return nil, err
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Store) ticketViewByID(ctx context.Context, siteID, ticketID string, callerView bool) (TicketView, error) {
	var (
		view       TicketView
		location   sql.NullString
		locationID sql.NullString
		compound   sql.NullString
		completed  sql.NullTime
		index      sql.NullInt64
		total      sql.NullInt64
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT k.id, k.public_ref, k.request_number, k.status::text, k.urgency::text, k.department,
		       k.location_id, COALESCE(l.display_name, ''), k.transcript, COALESCE(k.items->0->>'summary', k.transcript),
		       k.source::text, k.intake_channel, k.created_at, k.updated_at, k.completed_at,
		       k.parent_compound_id, k.compound_index, k.compound_total
		FROM tickets k
		LEFT JOIN hospital_locations l ON l.id = k.location_id
		WHERE k.id = $1 AND k.site_id = $2`, ticketID, siteID).
		Scan(&view.TicketID, &view.PublicRef, &view.RequestNumber, &view.Status, &view.Urgency, &view.Department,
			&locationID, &location, &view.Transcript, &view.Summary, &view.Source, &view.IntakeChannel,
			&view.CreatedAt, &view.UpdatedAt, &completed, &compound, &index, &total)
	if errors.Is(err, sql.ErrNoRows) {
		return view, ErrNotFound
	}
	if err != nil {
		return view, err
	}
	view.Location = location.String
	view.LocationID = locationID.String
	view.CompoundID = compound.String
	view.CompoundIndex = int(index.Int64)
	view.CompoundTotal = int(total.Int64)
	if completed.Valid {
		value := completed.Time
		view.CompletedAt = &value
	}

	tasks, err := s.taskViews(ctx, siteID, ticketID, callerView)
	if err != nil {
		return view, err
	}
	view.Tasks = tasks
	s.attachCompound(ctx, siteID, &view)
	if len(tasks) > 0 && view.Summary == "" {
		view.Summary = tasks[0].Summary
	}
	return view, nil
}

func (s *Store) taskViews(ctx context.Context, siteID, ticketID string, callerView bool) ([]TaskView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id, t.task_key, COALESCE(c.service_code, ''), COALESCE(c.display_name, ''), t.request_summary,
		       t.urgency, t.instructions, t.human_attention_required,
		       COALESCE(a.id::text, ''), COALESCE(a.status, ''), COALESCE(st.name, ''), COALESCE(a.staff_id, 0),
		       COALESCE(team.display_name, ''), COALESCE(q.queue_position, 0), COALESCE(q.queue_size, 0),
		       n.created_at
		FROM ticket_tasks t
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN ticket_task_assignments a ON a.task_id = t.id AND a.ended_at IS NULL
		LEFT JOIN staff st ON st.id = a.staff_id
		LEFT JOIN hospital_site_teams team ON team.site_id = a.site_id AND team.team_id = a.team_id
		LEFT JOIN assignment_work_queue q ON q.task_id = t.id AND q.staff_id = a.staff_id
		LEFT JOIN LATERAL (
			SELECT created_at FROM staff_notifications sn
			WHERE sn.aggregate_id = t.id ORDER BY created_at DESC LIMIT 1
		) n ON TRUE
		WHERE t.ticket_id = $1 AND t.site_id = $2
		ORDER BY t.task_key`, ticketID, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TaskView
	for rows.Next() {
		var (
			task     TaskView
			notified sql.NullTime
		)
		if err := rows.Scan(&task.TaskID, &task.TaskKey, &task.ServiceCode, &task.ServiceLabel, &task.Summary,
			&task.Urgency, &task.Instructions, &task.HumanAttention, &task.AssignmentID, &task.AssignmentState,
			&task.OwnerName, &task.OwnerStaffID, &task.TeamLabel, &task.QueuePosition, &task.QueueSize, &notified); err != nil {
			return nil, err
		}
		if notified.Valid {
			value := notified.Time
			task.NotifiedAt = &value
		}
		items, err := s.taskItems(ctx, task.TaskID)
		if err != nil {
			return nil, err
		}
		task.Items = items
		out = append(out, task)
	}
	return out, rows.Err()
}

func (s *Store) ticketEvents(ctx context.Context, siteID, ticketID string) ([]EventView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT event_type, created_at, payload FROM ticket_events
		WHERE ticket_id = $1 AND site_id = $2
		ORDER BY created_at`, ticketID, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventView
	for rows.Next() {
		var (
			event   EventView
			payload []byte
		)
		if err := rows.Scan(&event.EventType, &event.CreatedAt, &payload); err != nil {
			return nil, err
		}
		event.Payload = json.RawMessage(payload)
		out = append(out, event)
	}
	return out, rows.Err()
}

// MarkUrgent raises one open routine request of the owning caller session. It is idempotent after success
// and never lowers priority or touches a terminal request.
func (s *Store) MarkUrgent(ctx context.Context, siteID, sessionID, reference string) (TicketView, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID string
		urgency  string
		status   string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, urgency::text, status::text FROM tickets
		WHERE site_id = $1 AND intake_session_id = $2 AND (public_ref = $3 OR request_number::text = $3)
		FOR UPDATE`, siteID, sessionID, strings.TrimSpace(reference)).
		Scan(&ticketID, &urgency, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, ErrNotFound
	}
	if err != nil {
		return TicketView{}, err
	}
	if status == "COMPLETED" || status == "CLOSED" || status == "CANCELLED" {
		return TicketView{}, fmt.Errorf("%w: a finished request cannot be raised", ErrConflict)
	}
	if urgency != "ROUTINE" {
		// Already urgent or hazardous: no duplicate effect, still idempotent for the caller.
		if err := tx.Commit(); err != nil {
			return TicketView{}, err
		}
		return s.CallerTicket(ctx, siteID, sessionID, reference)
	}

	var version int
	if err := tx.QueryRowContext(ctx, `SELECT version FROM tickets WHERE id = $1`, ticketID).Scan(&version); err != nil {
		return TicketView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets SET urgency = 'URGENT', version = version + 1, updated_at = NOW() WHERE id = $1`, ticketID); err != nil {
		return TicketView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_tasks SET urgency = 'URGENT', version = version + 1
		WHERE ticket_id = $1 AND urgency = 'ROUTINE'`, ticketID); err != nil {
		return TicketView{}, err
	}
	payload, _ := json.Marshal(map[string]any{"public_ref": reference, "actor": "CALLER", "to": "URGENT"})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_events (ticket_id, site_id, actor_session_id, event_type, from_version, to_version, payload)
		VALUES ($1, $2, $3, 'CALLER_MARKED_URGENT', $4, $5, $6::jsonb)`,
		ticketID, siteID, sessionID, version, version+1, string(payload)); err != nil {
		return TicketView{}, err
	}
	// One in-app notice per eligible desk recipient, in the same logical change.
	staffIDs, err := s.deskRoleStaffTx(ctx, tx, siteID)
	if err != nil {
		return TicketView{}, err
	}
	noticePayload := map[string]any{"public_ref": reference, "to": "URGENT"}
	if err := s.deliverInAppTx(ctx, tx, siteID, "ticket", ticketID, "CALLER_MARKED_URGENT", noticePayload, staffIDs); err != nil {
		return TicketView{}, err
	}

	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.CallerTicket(ctx, siteID, sessionID, reference)
}

// DashboardCounts is the operator overview projection.
type DashboardCounts struct {
	Total           int `json:"total"`
	PendingApproval int `json:"pending_approval"`
	Unassigned      int `json:"unassigned"`
	Assigned        int `json:"assigned"`
	InProgress      int `json:"in_progress"`
	OnHold          int `json:"on_hold"`
	Completed       int `json:"completed"`
	Urgent          int `json:"urgent"`
	UnassignedTasks int `json:"unassigned_tasks"`
	CompletedToday  int `json:"completed_today"`
}

func (s *Store) Dashboard(ctx context.Context, siteID string) (DashboardCounts, error) {
	var counts DashboardCounts
	err := s.db.QueryRowContext(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE status = 'PENDING_APPROVAL'),
		       count(*) FILTER (WHERE status = 'UNASSIGNED'),
		       count(*) FILTER (WHERE status = 'ASSIGNED'),
		       count(*) FILTER (WHERE status = 'IN_PROGRESS'),
		       count(*) FILTER (WHERE status = 'ON_HOLD'),
		       count(*) FILTER (WHERE status IN ('COMPLETED', 'CLOSED')),
		       count(*) FILTER (WHERE urgency = 'URGENT' AND status NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED')),
		       (SELECT count(*) FROM ticket_tasks t
		          LEFT JOIN ticket_task_assignments a ON a.task_id = t.id AND a.ended_at IS NULL
		        WHERE t.site_id = $1 AND a.id IS NULL),
		       count(*) FILTER (WHERE completed_at >= CURRENT_DATE)
		FROM tickets WHERE site_id = $1`, siteID).
		Scan(&counts.Total, &counts.PendingApproval, &counts.Unassigned, &counts.Assigned, &counts.InProgress,
			&counts.OnHold, &counts.Completed, &counts.Urgent, &counts.UnassignedTasks, &counts.CompletedToday)
	return counts, err
}

// NotificationView is one in-app notification for the authenticated account.
type NotificationView struct {
	ID        string          `json:"id"`
	EventType string          `json:"event_type"`
	Aggregate string          `json:"aggregate_id"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
	ReadAt    *time.Time      `json:"read_at,omitempty"`
}

// StaffNotifications lists the newest notifications for the authenticated account only.
func (s *Store) StaffNotifications(ctx context.Context, siteID string, staffID int, limit int) ([]NotificationView, error) {
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, event_type, aggregate_id, payload, created_at, read_at
		FROM staff_notifications
		WHERE site_id = $1 AND staff_id = $2
		ORDER BY created_at DESC
		LIMIT $3`, siteID, staffID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NotificationView
	for rows.Next() {
		var (
			notice  NotificationView
			payload []byte
			readAt  sql.NullTime
		)
		if err := rows.Scan(&notice.ID, &notice.EventType, &notice.Aggregate, &payload, &notice.CreatedAt, &readAt); err != nil {
			return nil, err
		}
		notice.Payload = json.RawMessage(payload)
		if readAt.Valid {
			value := readAt.Time
			notice.ReadAt = &value
		}
		out = append(out, notice)
	}
	return out, rows.Err()
}

// MarkNotificationRead is scoped to the authenticated account and is safe to repeat.
func (s *Store) MarkNotificationRead(ctx context.Context, siteID string, staffID int, notificationID string) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE staff_notifications SET read_at = COALESCE(read_at, NOW())
		WHERE id = $1 AND site_id = $2 AND staff_id = $3`, notificationID, siteID, staffID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM staff_notifications WHERE id = $1 AND site_id = $2 AND staff_id = $3)`, notificationID, siteID, staffID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

// UnreadCount is used by the shared bell badge.
func (s *Store) UnreadCount(ctx context.Context, siteID string, staffID int) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `
		SELECT count(*) FROM staff_notifications
		WHERE site_id = $1 AND staff_id = $2 AND read_at IS NULL`, siteID, staffID).Scan(&count)
	return count, err
}

// PendingApprovals lists requests that wait for desk approval before dispatch.
func (s *Store) PendingApprovals(ctx context.Context, siteID string) ([]TicketView, error) {
	return s.OperatorTickets(ctx, siteID, "PENDING_APPROVAL", "", "", 50)
}

// OperatorAction approves, closes or reopens one request under version and reason checks.
func (s *Store) OperatorAction(ctx context.Context, siteID string, staffID int, reference, action, reason string, expectedVersion int) (TicketView, error) {
	allowed := map[string]string{
		"approve": "ASSIGNED",
		"close":   "CLOSED",
		"reopen":  "UNASSIGNED",
		"cancel":  "CANCELLED",
	}
	target, ok := allowed[strings.ToLower(action)]
	if !ok {
		return TicketView{}, fmt.Errorf("unknown operator action %q", action)
	}
	if reason == "" && (action == "close" || action == "cancel") {
		return TicketView{}, fmt.Errorf("a reason is required for %s", action)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID string
		version  int
		status   string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT id, version, status::text FROM tickets
		WHERE site_id = $1 AND (public_ref = $2 OR request_number::text = $2)
		FOR UPDATE`, siteID, strings.TrimSpace(reference)).Scan(&ticketID, &version, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, ErrNotFound
	}
	if err != nil {
		return TicketView{}, err
	}
	if expectedVersion != 0 && version != expectedVersion {
		return TicketView{}, fmt.Errorf("%w: request is at version %d, not %d", ErrConflict, version, expectedVersion)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO operator_ticket_events (ticket_id, site_id, actor_staff_id, action, from_status, to_status, reason, ticket_version, details)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, '{}'::jsonb)`,
		ticketID, siteID, staffID, strings.ToLower(action), status, target, reason, version); err != nil {
		return TicketView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tickets SET status = $2, version = version + 1, updated_at = NOW() WHERE id = $1`, ticketID, target); err != nil {
		return TicketView{}, err
	}
	payload, _ := json.Marshal(map[string]any{"action": action, "reason": reason, "to": target})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_events (ticket_id, site_id, event_type, from_version, to_version, payload)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb)`,
		ticketID, siteID, "OPERATOR_"+strings.ToUpper(action), version, version+1, string(payload)); err != nil {
		return TicketView{}, err
	}

	// Approving dispatches the now-reviewable tasks; the desk keeps the same policy as automatic routing.
	if strings.ToLower(action) == "approve" {
		tasks, err := s.approvableTasksTx(ctx, tx, siteID, ticketID)
		if err != nil {
			return TicketView{}, err
		}
		catalog, err := s.Catalog(ctx, siteID)
		if err != nil {
			return TicketView{}, err
		}
		allAssigned := true
		for _, task := range tasks {
			outcome, err := s.assignTaskTx(ctx, tx, siteID, ticketID, task.TaskID, task.Draft, catalog)
			if err != nil {
				return TicketView{}, err
			}
			if !outcome.assigned {
				allAssigned = false
			}
		}
		if !allAssigned {
			if err := s.setTicketStatusTx(ctx, tx, ticketID, "UNASSIGNED"); err != nil {
				return TicketView{}, err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.StaffTicket(ctx, siteID, reference)
}

type approvableTask struct {
	TaskID string
	Draft  domain.DraftTask
}

func (s *Store) approvableTasksTx(ctx context.Context, tx *sql.Tx, siteID, ticketID string) ([]approvableTask, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT t.id, t.task_key, COALESCE(c.service_code, ''), COALESCE(c.display_name, ''), t.request_summary, t.urgency, t.instructions
		FROM ticket_tasks t
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN ticket_task_assignments a ON a.task_id = t.id AND a.ended_at IS NULL
		WHERE t.ticket_id = $1 AND t.site_id = $2 AND a.id IS NULL`, ticketID, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []approvableTask
	for rows.Next() {
		var task approvableTask
		if err := rows.Scan(&task.TaskID, &task.Draft.TaskKey, &task.Draft.ServiceCode, &task.Draft.ServiceLabel,
			&task.Draft.RequestSummary, &task.Draft.Urgency, &task.Draft.Instructions); err != nil {
			return nil, err
		}
		out = append(out, task)
	}
	return out, rows.Err()
}
