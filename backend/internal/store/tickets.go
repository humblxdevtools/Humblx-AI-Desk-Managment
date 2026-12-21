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
	Notes         []NoteView              `json:"notes,omitempty"`
}

// NoteView is one staff-only note on a request, as the desk detail page lists it.
type NoteView struct {
	NoteID     string    `json:"note_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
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
	page, err := s.OperatorTicketPage(ctx, siteID, TicketFilter{
		Status:    status,
		Search:    search,
		Attention: attention,
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}
	return page.Tickets, nil
}

// TicketFilter carries every workspace list control: the attention pill, the free-text search, the
// priority select, the advanced panel (department, source, created range) and the page window.
type TicketFilter struct {
	Status         string
	Search         string
	Attention      string
	Priority       string
	Department     string
	Source         string
	CreatedFrom    string
	CreatedThrough string
	Limit          int
	Offset         int
}

// TicketPage is one window of the request workspace plus the total the pager needs.
type TicketPage struct {
	Tickets []TicketView `json:"tickets"`
	Total   int          `json:"total"`
	Limit   int          `json:"limit"`
	Offset  int          `json:"offset"`
}

// TicketFilterOptions lists the values the advanced filter panel can offer for this site.
type TicketFilterOptions struct {
	Departments []string `json:"departments"`
	Sources     []string `json:"sources"`
}

const defaultTicketPageSize = 25

func (s *Store) OperatorTicketPage(ctx context.Context, siteID string, filter TicketFilter) (TicketPage, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = defaultTicketPageSize
	}
	if limit > 200 {
		limit = 200
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	// Attention, priority and the advanced panel are one predicate list shared by the count and the page,
	// so the number the pager shows is exactly the number the page can reach.
	clauses := []string{
		"k.site_id = $1",
		"($2 = '' OR k.status::text = $2)",
		"($3 = '' OR k.public_ref ILIKE '%' || $3 || '%' OR k.request_number::text ILIKE '%' || $3 || '%' OR k.transcript ILIKE '%' || $3 || '%' OR k.department ILIKE '%' || $3 || '%')",
		"($4 = ''" +
			" OR ($4 = 'unassigned' AND k.status::text = 'UNASSIGNED')" +
			" OR ($4 = 'pending_approval' AND k.status::text = 'PENDING_APPROVAL')" +
			" OR ($4 = 'assigned' AND k.status::text = 'ASSIGNED')" +
			" OR ($4 = 'in_progress' AND k.status::text = 'IN_PROGRESS')" +
			" OR ($4 = 'on_hold' AND k.status::text = 'ON_HOLD')" +
			" OR ($4 = 'urgent' AND k.urgency::text = 'URGENT' AND k.status::text NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED'))" +
			" OR ($4 = 'completed' AND k.status::text IN ('COMPLETED', 'CLOSED'))" +
			" OR ($4 = 'open' AND k.status::text NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED')))",
		"($5 = '' OR k.urgency::text = $5)",
		"($6 = '' OR k.department = $6)",
		"($7 = '' OR k.source::text = $7)",
		"($8 = '' OR k.created_at >= $8::date)",
		"($9 = '' OR k.created_at < ($9::date + interval '1 day'))",
	}
	args := []any{
		siteID, strings.ToUpper(filter.Status), filter.Search, strings.ToLower(filter.Attention),
		strings.ToUpper(filter.Priority), filter.Department, strings.ToUpper(filter.Source),
		filter.CreatedFrom, filter.CreatedThrough,
	}
	where := strings.Join(clauses, "\n\t\t  AND ")

	var total int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM tickets k WHERE "+where, args...).Scan(&total); err != nil {
		return TicketPage{}, err
	}

	rows, err := s.db.QueryContext(ctx,
		"SELECT k.id FROM tickets k WHERE "+where+
			" ORDER BY k.created_at DESC LIMIT $10 OFFSET $11",
		append(args, limit, offset)...)
	if err != nil {
		return TicketPage{}, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return TicketPage{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return TicketPage{}, err
	}

	views := make([]TicketView, 0, len(ids))
	for _, id := range ids {
		view, err := s.ticketViewByID(ctx, siteID, id, false)
		if err != nil {
			return TicketPage{}, err
		}
		views = append(views, view)
	}
	return TicketPage{Tickets: views, Total: total, Limit: limit, Offset: offset}, nil
}

// TicketFilterOptions reports the departments and intake sources that actually exist for the site.
func (s *Store) TicketFilterOptions(ctx context.Context, siteID string) (TicketFilterOptions, error) {
	options := TicketFilterOptions{Departments: []string{}, Sources: []string{}}

	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT k.department FROM tickets k
		WHERE k.site_id = $1 AND COALESCE(k.department, '') <> ''
		ORDER BY k.department`, siteID)
	if err != nil {
		return options, err
	}
	for rows.Next() {
		var department string
		if err := rows.Scan(&department); err != nil {
			rows.Close()
			return options, err
		}
		options.Departments = append(options.Departments, department)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return options, err
	}

	sourceRows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT k.source::text FROM tickets k
		WHERE k.site_id = $1
		ORDER BY 1`, siteID)
	if err != nil {
		return options, err
	}
	defer sourceRows.Close()
	for sourceRows.Next() {
		var source string
		if err := sourceRows.Scan(&source); err != nil {
			return options, err
		}
		options.Sources = append(options.Sources, source)
	}
	return options, sourceRows.Err()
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
	if !callerView {
		// Staff-only notes never travel to the caller view; the desk detail page lists them with author and time.
		notes, err := s.ticketNotes(ctx, siteID, ticketID)
		if err != nil {
			return view, err
		}
		view.Notes = notes
	}
	s.attachCompound(ctx, siteID, &view)
	if len(tasks) > 0 && view.Summary == "" {
		view.Summary = tasks[0].Summary
	}
	return view, nil
}

func (s *Store) ticketNotes(ctx context.Context, siteID, ticketID string) ([]NoteView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT n.id, COALESCE(st.name, 'Desk staff'), n.body, n.created_at
		FROM ticket_staff_notes n
		LEFT JOIN staff st ON st.id = n.staff_id
		WHERE n.ticket_id = $1 AND n.site_id = $2
		ORDER BY n.created_at, n.id`, ticketID, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := []NoteView{}
	for rows.Next() {
		var note NoteView
		if err := rows.Scan(&note.NoteID, &note.AuthorName, &note.Body, &note.CreatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, rows.Err()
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
		-- The active owner while the request is open; once the request is completed, closed or cancelled the last
		-- assignment stays visible with the person and team that did the work (the reference cards keep both).
		LEFT JOIN LATERAL (
			SELECT ta.*
			FROM ticket_task_assignments ta
			JOIN tickets kk ON kk.id = t.ticket_id
			WHERE ta.task_id = t.id
			  AND (ta.ended_at IS NULL OR kk.status::text IN ('COMPLETED', 'CLOSED', 'CANCELLED'))
			ORDER BY (ta.ended_at IS NULL) DESC, ta.assignment_version DESC, ta.assigned_at DESC
			LIMIT 1
		) a ON TRUE
		LEFT JOIN staff st ON st.id = a.staff_id
		LEFT JOIN hospital_site_teams team ON team.site_id = a.site_id AND team.team_id = a.team_id
		LEFT JOIN assignment_work_queue q ON q.task_id = t.id AND q.staff_id = a.staff_id AND a.ended_at IS NULL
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

// DashboardCounts is the operator overview projection. Every field is a persisted row count: nothing here is
// estimated, and a zero means zero rows rather than an unmeasured value.
type DashboardCounts struct {
	Total                   int                      `json:"total"`
	PendingApproval         int                      `json:"pending_approval"`
	Unassigned              int                      `json:"unassigned"`
	Assigned                int                      `json:"assigned"`
	InProgress              int                      `json:"in_progress"`
	OnHold                  int                      `json:"on_hold"`
	Completed               int                      `json:"completed"`
	Urgent                  int                      `json:"urgent"`
	UnassignedTasks         int                      `json:"unassigned_tasks"`
	CompletedToday          int                      `json:"completed_today"`
	Unresolved              int                      `json:"unresolved"`
	DueToday                int                      `json:"due_today"`
	Overdue                 int                      `json:"overdue"`
	AwaitingAcknowledgement int                      `json:"awaiting_acknowledgement"`
	AvgResolutionMinutes    int                      `json:"avg_resolution_minutes"`
	Escalations             int                      `json:"escalations"`
	ByPriority              map[string]int           `json:"by_priority"`
	ByStatus                map[string]int           `json:"by_status"`
	ByDay                   []DashboardDayCount      `json:"by_day"`
	Teams                   []DashboardTeamCount     `json:"teams"`
	AttentionItems          []DashboardAttentionItem `json:"attention_items"`
}

// DashboardDayCount is one bar of the request volume chart.
type DashboardDayCount struct {
	Day   string `json:"day"`
	Value int    `json:"value"`
}

// DashboardTeamCount is one team performance row: resolved over assigned.
type DashboardTeamCount struct {
	TeamCode  string `json:"team_code"`
	TeamLabel string `json:"team_label"`
	Assigned  int    `json:"assigned"`
	Resolved  int    `json:"resolved"`
}

// DashboardAttentionItem names one request that needs a person to act.
type DashboardAttentionItem struct {
	PublicRef     string `json:"public_ref"`
	RequestNumber int    `json:"request_number"`
	Summary       string `json:"summary"`
	Location      string `json:"location"`
	Why           string `json:"why"`
}

func (s *Store) Dashboard(ctx context.Context, siteID string) (DashboardCounts, error) {
	counts := DashboardCounts{
		ByPriority: map[string]int{},
		ByStatus:   map[string]int{},
		ByDay:      []DashboardDayCount{},
		Teams:      []DashboardTeamCount{},
	}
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
		       count(*) FILTER (WHERE completed_at >= CURRENT_DATE),
		       count(*) FILTER (WHERE status NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED')),
		       COALESCE((
		         SELECT count(*) FROM ticket_sla_cycles c
		         WHERE c.site_id = $1 AND c.resolved_at IS NULL
		           AND (c.response_due_at::date = CURRENT_DATE OR c.resolution_due_at::date = CURRENT_DATE)
		       ), 0),
		       COALESCE((
		         SELECT count(*) FROM ticket_sla_cycles c
		         WHERE c.site_id = $1 AND c.resolved_at IS NULL
		           AND (c.response_due_at < NOW() OR c.resolution_due_at < NOW())
		       ), 0),
		       COALESCE((
		         SELECT count(*) FROM ticket_task_assignments a
		         JOIN ticket_tasks t ON t.id = a.task_id
		         WHERE a.site_id = $1 AND a.ended_at IS NULL AND a.acknowledged_at IS NULL
		           AND a.status IN ('ASSIGNED', 'ACKNOWLEDGED')
		       ), 0),
		       COALESCE((
		         SELECT ROUND(AVG(EXTRACT(EPOCH FROM (k.completed_at - k.created_at)) / 60))::int
		         FROM tickets k
		         WHERE k.site_id = $1 AND k.completed_at IS NOT NULL
		       ), 0),
		       COALESCE((SELECT count(*) FROM ticket_sla_events e WHERE e.site_id = $1), 0)
		FROM tickets WHERE site_id = $1`, siteID).
		Scan(&counts.Total, &counts.PendingApproval, &counts.Unassigned, &counts.Assigned, &counts.InProgress,
			&counts.OnHold, &counts.Completed, &counts.Urgent, &counts.UnassignedTasks, &counts.CompletedToday,
			&counts.Unresolved, &counts.DueToday, &counts.Overdue, &counts.AwaitingAcknowledgement,
			&counts.AvgResolutionMinutes, &counts.Escalations)
	if err != nil {
		return counts, err
	}

	if err := s.scanCountMap(ctx, `
		SELECT urgency::text, count(*) FROM tickets WHERE site_id = $1 GROUP BY 1`, siteID, counts.ByPriority); err != nil {
		return counts, err
	}
	if err := s.scanCountMap(ctx, `
		SELECT status::text, count(*) FROM tickets WHERE site_id = $1 GROUP BY 1`, siteID, counts.ByStatus); err != nil {
		return counts, err
	}

	dayRows, err := s.db.QueryContext(ctx, `
		SELECT to_char(d.day, 'YYYY-MM-DD'),
		       (SELECT count(*) FROM tickets k WHERE k.site_id = $1 AND k.created_at::date = d.day)
		FROM generate_series(CURRENT_DATE - 6, CURRENT_DATE, interval '1 day') AS d(day)
		ORDER BY d.day`, siteID)
	if err != nil {
		return counts, err
	}
	for dayRows.Next() {
		var entry DashboardDayCount
		if err := dayRows.Scan(&entry.Day, &entry.Value); err != nil {
			dayRows.Close()
			return counts, err
		}
		counts.ByDay = append(counts.ByDay, entry)
	}
	dayRows.Close()
	if err := dayRows.Err(); err != nil {
		return counts, err
	}

	teamRows, err := s.db.QueryContext(ctx, `
		SELECT COALESCE(a.team_id::text, ''), COALESCE(st.display_name, 'Unrouted'),
		       count(DISTINCT a.id),
		       count(DISTINCT a.id) FILTER (WHERE a.status = 'RESOLVED')
		FROM ticket_task_assignments a
		LEFT JOIN hospital_site_teams st ON st.site_id = a.site_id AND st.team_id = a.team_id
		WHERE a.site_id = $1
		GROUP BY 1, 2
		ORDER BY 2`, siteID)
	if err != nil {
		return counts, err
	}
	for teamRows.Next() {
		var entry DashboardTeamCount
		if err := teamRows.Scan(&entry.TeamCode, &entry.TeamLabel, &entry.Assigned, &entry.Resolved); err != nil {
			teamRows.Close()
			return counts, err
		}
		counts.Teams = append(counts.Teams, entry)
	}
	teamRows.Close()
	if err := teamRows.Err(); err != nil {
		return counts, err
	}

	attentionRows, err := s.db.QueryContext(ctx, `
		SELECT k.public_ref, k.request_number, COALESCE(k.items->0->>'summary', k.transcript),
		       COALESCE(l.display_name, ''),
		       CASE
		         WHEN k.urgency = 'URGENT' THEN 'Urgent and still open'
		         WHEN k.status = 'UNASSIGNED' THEN 'No accountable owner'
		         WHEN EXISTS (
		           SELECT 1 FROM ticket_task_assignments a
		           JOIN ticket_tasks t ON t.id = a.task_id
		           WHERE t.ticket_id = k.id AND a.ended_at IS NULL AND a.acknowledged_at IS NULL
		         ) THEN 'Assigned, not acknowledged yet'
		         ELSE 'Needs desk review'
		       END
		FROM tickets k
		LEFT JOIN hospital_locations l ON l.id = k.location_id
		WHERE k.site_id = $1 AND k.status NOT IN ('COMPLETED', 'CLOSED', 'CANCELLED')
		ORDER BY (k.urgency = 'URGENT') DESC, k.created_at ASC
		LIMIT 5`, siteID)
	if err != nil {
		return counts, err
	}
	defer attentionRows.Close()
	for attentionRows.Next() {
		var entry DashboardAttentionItem
		if err := attentionRows.Scan(&entry.PublicRef, &entry.RequestNumber, &entry.Summary, &entry.Location, &entry.Why); err != nil {
			return counts, err
		}
		counts.AttentionItems = append(counts.AttentionItems, entry)
	}
	return counts, attentionRows.Err()
}

// scanCountMap fills a label-to-count map from a grouped query, so a state with no rows is simply absent
// instead of being reported as a measured zero.
func (s *Store) scanCountMap(ctx context.Context, query, siteID string, target map[string]int) error {
	rows, err := s.db.QueryContext(ctx, query, siteID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			label string
			value int
		)
		if err := rows.Scan(&label, &value); err != nil {
			return err
		}
		target[label] = value
	}
	return rows.Err()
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
	// Every unread notice is returned, however old, so the unread tab always lists as many rows as the header
	// counts; only read notices are capped at the limit (the most recent ones). The merged list is newest first.
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, event_type, aggregate_id, payload, created_at, read_at
		FROM (
			SELECT id, event_type, aggregate_id, payload, created_at, read_at
			FROM staff_notifications
			WHERE site_id = $1 AND staff_id = $2 AND read_at IS NULL
			UNION ALL
			(
				SELECT id, event_type, aggregate_id, payload, created_at, read_at
				FROM staff_notifications
				WHERE site_id = $1 AND staff_id = $2 AND read_at IS NOT NULL
				ORDER BY created_at DESC
				LIMIT $3
			)
		) notices
		ORDER BY created_at DESC`, siteID, staffID, limit)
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
