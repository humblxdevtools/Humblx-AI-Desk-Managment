package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"localhost/deskfirework/internal/dispatch"
	"localhost/deskfirework/internal/domain"
)

// ---- compound progress ----------------------------------------------------------------------

// CompoundProgress reports how many sibling service tasks of a group have finished.
func (s *Store) CompoundProgress(ctx context.Context, siteID, compoundID string) (dispatch.GroupProgress, error) {
	var progress dispatch.GroupProgress
	if compoundID == "" {
		return progress, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT COALESCE((
			SELECT a.status FROM ticket_task_assignments a
			WHERE a.task_id = t.id
			ORDER BY a.assignment_version DESC, a.assigned_at DESC
			LIMIT 1
		), 'STAND_DOWN')
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		WHERE k.site_id = $1 AND k.parent_compound_id = $2`, siteID, compoundID)
	if err != nil {
		return progress, err
	}
	defer rows.Close()

	var statuses []string
	for rows.Next() {
		var status string
		if err := rows.Scan(&status); err != nil {
			return progress, err
		}
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		return progress, err
	}

	progress.Total = len(statuses)
	for _, status := range statuses {
		if status == dispatch.StatusResolved {
			progress.Completed++
		}
	}
	progress.State = dispatch.GroupState(statuses)
	return progress, nil
}

// compoundProgressFor attaches group progress and the ticket's own index to a view.
func (s *Store) attachCompound(ctx context.Context, siteID string, view *TicketView) {
	if view.CompoundID == "" {
		return
	}
	progress, err := s.CompoundProgress(ctx, siteID, view.CompoundID)
	if err != nil {
		return
	}
	progress.Index = view.CompoundIndex
	if progress.Total == 0 {
		progress.Total = view.CompoundTotal
	}
	view.Compound = &progress
}

// ---- manual assignment ----------------------------------------------------------------------

// CandidateView is one possible owner with the reason it can or cannot take the work.
type CandidateView struct {
	StaffID   int    `json:"staff_id"`
	Name      string `json:"name"`
	TeamID    int    `json:"team_id"`
	TeamLabel string `json:"team_label"`
	Eligible  bool   `json:"eligible"`
	Reason    string `json:"exclusion_code,omitempty"`
	Reserved  int    `json:"reserved"`
	Capacity  int    `json:"capacity"`
	Duty      string `json:"duty"`
}

// AssignmentOptions is the candidate preview for one task.
type AssignmentOptions struct {
	TaskID              string          `json:"task_id"`
	ServiceCode         string          `json:"service_code"`
	Zone                string          `json:"zone"`
	RouteTeamID         int             `json:"route_team_id"`
	RouteTeamLabel      string          `json:"route_team_label"`
	RequiredSkill       string          `json:"required_skill"`
	CurrentOwnerStaffID int             `json:"current_owner_staff_id,omitempty"`
	CurrentOwnerName    string          `json:"current_owner_name,omitempty"`
	CurrentAssignmentID string          `json:"current_assignment_id,omitempty"`
	AssignmentVersion   int             `json:"assignment_version"`
	TaskVersion         int             `json:"task_version"`
	RetryAfterSeconds   int             `json:"retry_after_seconds"`
	Candidates          []CandidateView `json:"candidates"`
	Excluded            []CandidateView `json:"excluded"`
}

// AssignmentOptionsFor builds the team-first candidate preview for a task.
func (s *Store) AssignmentOptionsFor(ctx context.Context, siteID, taskID string, teamIDOverride int) (AssignmentOptions, error) {
	var (
		options     AssignmentOptions
		locationID  sql.NullString
		lastAttempt sql.NullTime
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT t.task_key, COALESCE(c.service_code, ''), k.location_id, t.version, t.last_assignment_attempt_at,
		       COALESCE(a.staff_id, 0), COALESCE(st.name, ''), COALESCE(a.id::text, ''), COALESCE(a.assignment_version, 0)
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN ticket_task_assignments a ON a.task_id = t.id AND a.ended_at IS NULL
		LEFT JOIN staff st ON st.id = a.staff_id
		WHERE t.id = $1 AND k.site_id = $2`, taskID, siteID).
		Scan(&options.TaskID, &options.ServiceCode, &locationID, &options.TaskVersion, &lastAttempt,
			&options.CurrentOwnerStaffID, &options.CurrentOwnerName, &options.CurrentAssignmentID, &options.AssignmentVersion)
	if errors.Is(err, sql.ErrNoRows) {
		return options, ErrNotFound
	}
	if err != nil {
		return options, err
	}
	options.TaskID = taskID
	if lastAttempt.Valid {
		options.RetryAfterSeconds = dispatch.RetryAfterSeconds(lastAttempt.Time, nowUTC())
	}
	if locationID.Valid {
		if location, err := s.locationByIDRead(ctx, siteID, locationID.String); err == nil {
			options.Zone = location.Zone
		}
	}

	route, err := s.routeForServiceRead(ctx, siteID, options.ServiceCode)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return options, err
	}
	if err == nil {
		options.RouteTeamID = route.TeamID
		options.RouteTeamLabel = route.TeamLabel
		options.RequiredSkill = route.RequiredSkill
	}
	teamID := options.RouteTeamID
	if teamIDOverride > 0 {
		teamID = teamIDOverride
		if label, err := s.teamLabel(ctx, siteID, teamID); err == nil {
			options.RouteTeamLabel = label
		}
	}
	if teamID == 0 {
		return options, nil
	}

	candidates, err := s.candidatesRead(ctx, siteID, teamID)
	if err != nil {
		return options, err
	}
	eligible, excluded := dispatch.Evaluate(candidates, dispatch.Request{
		TeamID:        teamID,
		RequiredSkill: options.RequiredSkill,
		Zone:          options.Zone,
		Now:           nowUTC(),
	})

	byID := map[int]dispatch.Candidate{}
	for _, candidate := range candidates {
		byID[candidate.StaffID] = candidate
	}
	for _, candidate := range eligible {
		options.Candidates = append(options.Candidates, CandidateView{
			StaffID: candidate.StaffID, Name: candidate.Name, TeamID: candidate.TeamID, TeamLabel: candidate.TeamLabel,
			Eligible: true, Reserved: candidate.Reserved, Capacity: candidate.Capacity, Duty: candidate.Duty,
		})
	}
	for _, entry := range excluded {
		candidate := byID[entry.StaffID]
		options.Excluded = append(options.Excluded, CandidateView{
			StaffID: entry.StaffID, Name: candidate.Name, TeamID: candidate.TeamID, TeamLabel: candidate.TeamLabel,
			Reason: entry.Reason, Reserved: candidate.Reserved, Capacity: candidate.Capacity, Duty: candidate.Duty,
		})
	}
	return options, nil
}

// AssignOwner records a manual assignment or reassignment with an audited reason.
// The chosen staff member still has to pass every hard eligibility filter inside the transaction.
func (s *Store) AssignOwner(ctx context.Context, siteID string, actorStaffID int, taskID string, targetStaffID int, reason string, expectedTaskVersion int, teamIDOverride int) (TicketView, error) {
	if reason == "" {
		return TicketView{}, fmt.Errorf("a reason is required to change the assigned person")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID     string
		publicRef    string
		taskVersion  int
		serviceCode  string
		summary      string
		urgency      string
		instructions string
		locationID   sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_id, k.public_ref, t.version, COALESCE(c.service_code, ''), t.request_summary, t.urgency, t.instructions, k.location_id
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		WHERE t.id = $1 AND k.site_id = $2
		FOR UPDATE OF t`, taskID, siteID).
		Scan(&ticketID, &publicRef, &taskVersion, &serviceCode, &summary, &urgency, &instructions, &locationID)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, ErrNotFound
	}
	if err != nil {
		return TicketView{}, err
	}
	if expectedTaskVersion != 0 && taskVersion != expectedTaskVersion {
		return TicketView{}, fmt.Errorf("%w: the task is at version %d, not %d", ErrConflict, taskVersion, expectedTaskVersion)
	}

	// Who is the current owner, and does the target candidate pass the hard filters?
	route, err := s.routeForServiceTx(ctx, tx, siteID, serviceCode)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return TicketView{}, err
	}
	teamID := route.TeamID
	if teamIDOverride > 0 {
		teamID = teamIDOverride
	}
	if teamID == 0 {
		return TicketView{}, fmt.Errorf("%w: this service has no active team route yet", ErrConflict)
	}
	zone := ""
	if locationID.Valid {
		if location, err := s.locationByIDTx(ctx, tx, siteID, locationID.String); err == nil {
			zone = location.Zone
		}
	}

	candidates, err := s.candidatesTx(ctx, tx, siteID, teamID)
	if err != nil {
		return TicketView{}, err
	}
	requiredSkill := route.RequiredSkill
	eligible, excluded := dispatch.Evaluate(candidates, dispatch.Request{
		TeamID:        teamID,
		RequiredSkill: requiredSkill,
		Zone:          zone,
		Now:           nowUTC(),
	})
	var chosen *dispatch.Candidate
	for index := range eligible {
		if eligible[index].StaffID == targetStaffID {
			chosen = &eligible[index]
			break
		}
	}
	if chosen == nil {
		code := "NOT_ELIGIBLE"
		for _, entry := range excluded {
			if entry.StaffID == targetStaffID {
				code = entry.Reason
				break
			}
		}
		return TicketView{}, fmt.Errorf("%w: the selected staff member cannot take this task (%s)", ErrConflict, code)
	}

	var (
		currentOwnerID int
		currentAssign  string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT staff_id, id::text FROM ticket_task_assignments
		WHERE task_id = $1 AND ended_at IS NULL FOR UPDATE`, taskID).Scan(&currentOwnerID, &currentAssign)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, err
	}
	if err == nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE ticket_task_assignments
			SET status = $2, ended_at = NOW()
			WHERE id = $1`, currentAssign, dispatch.StatusStandDown); err != nil {
			return TicketView{}, err
		}
		standDown, _ := json.Marshal(map[string]any{"reason": reason, "actor_staff_id": actorStaffID, "previous_staff_id": currentOwnerID})
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO assignment_audit_events (site_id, task_id, assignment_id, event_type, actor_staff_id, payload)
			VALUES ($1, $2, $3, 'OWNER_STOOD_DOWN', $4, $5::jsonb)`,
			siteID, taskID, currentAssign, actorStaffID, string(standDown)); err != nil {
			return TicketView{}, err
		}
	}

	var nextVersion int
	if err := tx.QueryRowContext(ctx, `
		SELECT COALESCE(max(assignment_version), 0) + 1 FROM ticket_task_assignments WHERE task_id = $1`, taskID).Scan(&nextVersion); err != nil {
		return TicketView{}, err
	}
	score, _ := json.Marshal(map[string]any{
		"policy_version": "manual:" + fmt.Sprint(actorStaffID),
		"reason":         reason,
		"reserved":       chosen.Reserved,
		"capacity":       chosen.Capacity,
	})
	var assignmentID string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO ticket_task_assignments (task_id, site_id, staff_id, team_id, assignment_version, policy_version, score_breakdown, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, 'ASSIGNED')
		RETURNING id`,
		taskID, siteID, chosen.StaffID, teamID, nextVersion, fmt.Sprintf("manual:%d", actorStaffID), string(score)).Scan(&assignmentID); err != nil {
		return TicketView{}, err
	}

	audit, _ := json.Marshal(map[string]any{
		"staff_id": chosen.StaffID,
		"team_id":  teamID,
		"reason":   reason,
		"actor":    actorStaffID,
		"manual":   true,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignment_audit_events (site_id, task_id, assignment_id, event_type, actor_staff_id, payload)
		VALUES ($1, $2, $3, 'MANUAL_OWNER_ASSIGNED', $4, $5::jsonb)`,
		siteID, taskID, assignmentID, actorStaffID, string(audit)); err != nil {
		return TicketView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_tasks SET version = version + 1, last_assignment_attempt_at = NOW() WHERE id = $1`, taskID); err != nil {
		return TicketView{}, err
	}
	if err := s.setTicketStatusTx(ctx, tx, ticketID, "ASSIGNED"); err != nil {
		return TicketView{}, err
	}
	if err := s.appendTicketEventTx(ctx, tx, ticketID, siteID, "OWNER_CHANGED", reason); err != nil {
		return TicketView{}, err
	}
	if err := s.notifyStaffTx(ctx, tx, siteID, chosen.StaffID, ticketID, "TASK_ASSIGNED", map[string]any{
		"task_id": taskID,
		"summary": summary,
		"service": serviceCode,
		"manual":  true,
	}); err != nil {
		return TicketView{}, err
	}
	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.StaffTicket(ctx, siteID, publicRef)
}

// RetryAssignment runs the automatic policy again for a waiting task, respecting the retry throttle.
func (s *Store) RetryAssignment(ctx context.Context, siteID string, actorStaffID int, taskID string) (TicketView, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID     string
		publicRef    string
		serviceCode  string
		summary      string
		urgency      string
		instructions string
		lastAttempt  sql.NullTime
		hasOwner     bool
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_id, k.public_ref, COALESCE(c.service_code, ''), t.request_summary, t.urgency, t.instructions,
		       t.last_assignment_attempt_at, a.id IS NOT NULL
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		LEFT JOIN ticket_task_assignments a ON a.task_id = t.id AND a.ended_at IS NULL
		WHERE t.id = $1 AND k.site_id = $2
		FOR UPDATE OF t`, taskID, siteID).
		Scan(&ticketID, &publicRef, &serviceCode, &summary, &urgency, &instructions, &lastAttempt, &hasOwner)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, ErrNotFound
	}
	if err != nil {
		return TicketView{}, err
	}
	if hasOwner {
		return TicketView{}, fmt.Errorf("%w: this task already has an active owner", ErrConflict)
	}
	if lastAttempt.Valid && !dispatch.RetryAllowed(lastAttempt.Time, nowUTC()) {
		return TicketView{}, fmt.Errorf("%w: the automatic attempt is throttled for %d more seconds",
			ErrConflict, dispatch.RetryAfterSeconds(lastAttempt.Time, nowUTC()))
	}

	catalog, err := s.Catalog(ctx, siteID)
	if err != nil {
		return TicketView{}, err
	}
	outcome, err := s.assignTaskTx(ctx, tx, siteID, ticketID, taskID, domain.DraftTask{
		ServiceCode:    serviceCode,
		RequestSummary: summary,
		Urgency:        urgency,
		Instructions:   []string{instructions},
		Attributes:     map[string]string{},
		EvidenceQuotes: []string{},
		MissingFields:  []domain.MissingField{},
		Uncertainties:  []domain.Uncertainty{},
		Items:          []domain.DraftItem{},
		Destination:    nil,
		RequiredFields: nil,
	}, catalog)
	if err != nil {
		return TicketView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignment_audit_events (site_id, task_id, event_type, actor_staff_id, payload)
		VALUES ($1, $2, 'MANUAL_RETRY_REQUESTED', $3, '{}'::jsonb)`, siteID, taskID, actorStaffID); err != nil {
		return TicketView{}, err
	}
	if !outcome.assigned {
		if err := s.queueDeskReviewSince(ctx, tx, siteID, ticketID, taskID, "STILL_UNASSIGNED", serviceCode, lastAttempt); err != nil {
			return TicketView{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.StaffTicket(ctx, siteID, publicRef)
}

// AutoRetryUnassigned is the durable retry the dispatch contract promises: tasks that never found an
// eligible owner because of stale presence, a busy zone or a missing skill are attempted again once their
// 30-second interval has elapsed, without a desk action. A task is only touched when it has never had an
// assignment row, is not waiting on human review and is not closed, so a stood-down or reassigned task is
// never silently re-dispatched. Unchanged waiting outcomes only advance the retry clock (assignTaskTx
// suppresses a repeated audit event and a repeated desk notice). Returns how many tasks were assigned.
func (s *Store) AutoRetryUnassigned(ctx context.Context, siteID string, limit int) (int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	cutoff := nowUTC().Add(-dispatch.RetryInterval)
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.id
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		WHERE t.site_id = $1
		  AND t.service_id IS NOT NULL
		  AND t.human_attention_required = FALSE
		  AND k.status NOT IN ('COMPLETED', 'CANCELLED', 'CLOSED')
		  AND NOT EXISTS (SELECT 1 FROM ticket_task_assignments a WHERE a.task_id = t.id)
		  AND (t.last_assignment_attempt_at IS NULL OR t.last_assignment_attempt_at <= $2)
		ORDER BY t.created_at
		LIMIT $3`, siteID, cutoff, limit)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var taskIDs []string
	for rows.Next() {
		var taskID string
		if err := rows.Scan(&taskID); err != nil {
			return 0, err
		}
		taskIDs = append(taskIDs, taskID)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	assigned := 0
	for _, taskID := range taskIDs {
		ok, err := s.autoRetryTask(ctx, siteID, taskID)
		if err != nil {
			return assigned, err
		}
		if ok {
			assigned++
		}
	}
	return assigned, nil
}

// autoRetryTask attempts one waiting task inside its own transaction under the task row lock.
func (s *Store) autoRetryTask(ctx context.Context, siteID, taskID string) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID     string
		serviceCode  string
		summary      string
		urgency      string
		instructions string
		lastAttempt  sql.NullTime
		hasOwner     bool
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_id, COALESCE(c.service_code, ''), t.request_summary, t.urgency, t.instructions,
		       t.last_assignment_attempt_at,
		       EXISTS (SELECT 1 FROM ticket_task_assignments a WHERE a.task_id = t.id AND a.ended_at IS NULL)
		FROM ticket_tasks t
		JOIN tickets k ON k.id = t.ticket_id
		LEFT JOIN service_catalog c ON c.id = t.service_id
		WHERE t.id = $1 AND t.site_id = $2 AND k.status NOT IN ('COMPLETED', 'CANCELLED', 'CLOSED')
		  AND t.service_id IS NOT NULL AND t.human_attention_required = FALSE
		FOR UPDATE OF t SKIP LOCKED`, taskID, siteID).
		Scan(&ticketID, &serviceCode, &summary, &urgency, &instructions, &lastAttempt, &hasOwner)
	if errors.Is(err, sql.ErrNoRows) {
		// Another worker, a manual retry or a closure got there first: nothing to do.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if hasOwner || serviceCode == "" {
		return false, nil
	}
	if lastAttempt.Valid && !dispatch.RetryAllowed(lastAttempt.Time, nowUTC()) {
		return false, nil
	}
	catalog, err := s.Catalog(ctx, siteID)
	if err != nil {
		return false, err
	}
	outcome, err := s.assignTaskTx(ctx, tx, siteID, ticketID, taskID, domain.DraftTask{
		ServiceCode:    serviceCode,
		RequestSummary: summary,
		Urgency:        urgency,
		Instructions:   []string{instructions},
		Attributes:     map[string]string{},
		EvidenceQuotes: []string{},
		MissingFields:  []domain.MissingField{},
		Uncertainties:  []domain.Uncertainty{},
		Items:          []domain.DraftItem{},
	}, catalog)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return outcome.assigned, nil
}

// ---- notes and corrections -------------------------------------------------------------------

// AddNote stores one desk note against a request.
func (s *Store) AddNote(ctx context.Context, siteID string, staffID int, reference, body string) (TicketView, error) {
	body = strings.TrimSpace(body)
	if body == "" || len(body) > 4000 {
		return TicketView{}, fmt.Errorf("a note needs 1 to 4000 characters")
	}
	id, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return TicketView{}, err
	}
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO ticket_staff_notes (ticket_id, site_id, staff_id, body) VALUES ($1, $2, $3, $4)`,
		id, siteID, staffID, body); err != nil {
		return TicketView{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()
	if err := s.appendTicketEventTx(ctx, tx, id, siteID, "STAFF_NOTE", body); err != nil {
		return TicketView{}, err
	}
	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.StaffTicket(ctx, siteID, reference)
}

// CorrectionInput is one audited desk correction of a task's request facts.
type CorrectionInput struct {
	RequestSummary string
	Instructions   string
	Items          []domain.ReceiptItem
	ItemIDs        []string
	Reason         string
}

// CorrectTask updates a task's presented facts, keeps the original source and draft untouched, and
// records the before/after values.
func (s *Store) CorrectTask(ctx context.Context, siteID string, staffID int, reference, taskID string, in CorrectionInput, expectedVersion int) (TicketView, error) {
	if in.Reason == "" {
		return TicketView{}, fmt.Errorf("a reason is required for a correction")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		ticketID       string
		version        int
		currentSummary string
		currentInstr   string
	)
	err = tx.QueryRowContext(ctx, `
		SELECT t.ticket_id, t.version, t.request_summary, t.instructions
		FROM ticket_tasks t JOIN tickets k ON k.id = t.ticket_id
		WHERE t.id = $1 AND k.site_id = $2
		FOR UPDATE OF t`, taskID, siteID).Scan(&ticketID, &version, &currentSummary, &currentInstr)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketView{}, ErrNotFound
	}
	if err != nil {
		return TicketView{}, err
	}
	if expectedVersion != 0 && version != expectedVersion {
		return TicketView{}, fmt.Errorf("%w: the task is at version %d, not %d", ErrConflict, version, expectedVersion)
	}

	summary := currentSummary
	if strings.TrimSpace(in.RequestSummary) != "" {
		summary = strings.TrimSpace(in.RequestSummary)
	}
	instructions := currentInstr
	if strings.TrimSpace(in.Instructions) != "" {
		instructions = strings.TrimSpace(in.Instructions)
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE ticket_tasks SET request_summary = $2, instructions = $3, version = version + 1 WHERE id = $1`,
		taskID, summary, instructions); err != nil {
		return TicketView{}, err
	}

	if len(in.Items) > 0 {
		before, err := taskItemSnapshot(ctx, tx, taskID)
		if err != nil {
			return TicketView{}, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM ticket_task_items WHERE task_id = $1`, taskID); err != nil {
			return TicketView{}, err
		}
		for index, item := range in.Items {
			var itemArg any
			if index < len(in.ItemIDs) && in.ItemIDs[index] != "" {
				itemArg = in.ItemIDs[index]
			}
			quantity := item.Quantity
			if quantity <= 0 {
				return TicketView{}, fmt.Errorf("a corrected item needs a positive quantity")
			}
			unit := item.Unit
			if unit == "" {
				unit = "piece"
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO ticket_task_items (task_id, site_id, item_id, reported_name, quantity, unit)
				SELECT $1, t.site_id, $2, $3, $4, $5 FROM ticket_tasks t WHERE t.id = $1`,
				taskID, itemArg, item.Name, quantity, unit); err != nil {
				return TicketView{}, err
			}
		}
		after, err := taskItemSnapshot(ctx, tx, taskID)
		if err != nil {
			return TicketView{}, err
		}
		audit, _ := json.Marshal(map[string]any{"before": before, "after": after, "reason": in.Reason})
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO assignment_audit_events (site_id, task_id, event_type, actor_staff_id, payload)
			VALUES ($1, $2, 'TASK_CORRECTED', $3, $4::jsonb)`, siteID, taskID, staffID, string(audit)); err != nil {
			return TicketView{}, err
		}
	}

	if err := s.appendTicketEventTx(ctx, tx, ticketID, siteID, "TASK_CORRECTION", in.Reason); err != nil {
		return TicketView{}, err
	}
	if err := tx.Commit(); err != nil {
		return TicketView{}, err
	}
	return s.StaffTicket(ctx, siteID, reference)
}

func taskItemSnapshot(ctx context.Context, tx *sql.Tx, taskID string) ([]map[string]any, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT reported_name, quantity, unit FROM ticket_task_items WHERE task_id = $1 ORDER BY created_at`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		var (
			name     string
			quantity float64
			unit     string
		)
		if err := rows.Scan(&name, &quantity, &unit); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{"name": name, "quantity": quantity, "unit": unit})
	}
	return out, rows.Err()
}

// ---- routing and catalog --------------------------------------------------------------------

// TeamOption is one site team with the skills its active members hold.
type TeamOption struct {
	TeamID     int      `json:"team_id"`
	Label      string   `json:"label"`
	Department string   `json:"department"`
	Zone       string   `json:"zone"`
	Active     bool     `json:"active"`
	Skills     []string `json:"skills"`
	Members    int      `json:"members"`
}

// TeamOptions lists the site teams for the routing editor.
func (s *Store) TeamOptions(ctx context.Context, siteID string) ([]TeamOption, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT t.team_id, t.display_name, t.department, t.zone, t.active,
		       COALESCE((SELECT count(*) FROM staff_assignment_profiles p WHERE p.site_id = t.site_id AND p.team_id = t.team_id AND p.active), 0),
		       COALESCE((SELECT jsonb_agg(DISTINCT r.skill_code) FROM staff_skill_records r
		                 JOIN staff_assignment_profiles p2 ON p2.site_id = r.site_id AND p2.staff_id = r.staff_id
		                 WHERE p2.site_id = t.site_id AND p2.team_id = t.team_id AND r.active), '[]'::jsonb)
		FROM hospital_site_teams t
		WHERE t.site_id = $1
		ORDER BY t.display_name`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TeamOption
	for rows.Next() {
		var (
			option TeamOption
			skills []byte
		)
		if err := rows.Scan(&option.TeamID, &option.Label, &option.Department, &option.Zone, &option.Active, &option.Members, &skills); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(skills, &option.Skills)
		out = append(out, option)
	}
	return out, rows.Err()
}

// RouteView is the current persisted routing for one service.
type RouteView struct {
	ServiceID      string   `json:"service_id"`
	ServiceCode    string   `json:"service_code"`
	DisplayName    string   `json:"display_name"`
	Department     string   `json:"department"`
	RequiredFields []string `json:"required_fields"`
	HumanReview    bool     `json:"human_review_required"`
	DestinationReq bool     `json:"destination_required"`
	Version        int64    `json:"version"`
	TeamID         int      `json:"team_id,omitempty"`
	TeamLabel      string   `json:"team_label,omitempty"`
	RequiredSkill  string   `json:"required_skill,omitempty"`
	RouteActive    bool     `json:"route_active"`
	HasActiveRoute bool     `json:"has_active_route"`
	Items          int      `json:"items"`
}

// ServiceRoutes lists the catalog with its persisted routing, so gaps are visible.
func (s *Store) ServiceRoutes(ctx context.Context, siteID string) ([]RouteView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.service_code, c.display_name, COALESCE(t.department, c.team_code, ''), c.required_fields,
		       c.human_review_required, c.destination_required, c.version,
		       COALESCE(r.team_id, 0), COALESCE(t.display_name, ''), COALESCE(r.required_skill, ''), COALESCE(r.active, FALSE),
		       (SELECT count(*) FROM service_items i WHERE i.service_id = c.id AND i.active)
		FROM service_catalog c
		LEFT JOIN assignment_service_routes r ON r.site_id = c.site_id AND r.service_code = c.service_code
		LEFT JOIN hospital_site_teams t ON t.site_id = c.site_id AND t.team_id = r.team_id
		WHERE c.site_id = $1
		ORDER BY c.display_name`, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RouteView
	for rows.Next() {
		var (
			view     RouteView
			required []byte
			teamID   int
		)
		if err := rows.Scan(&view.ServiceID, &view.ServiceCode, &view.DisplayName, &view.Department, &required,
			&view.HumanReview, &view.DestinationReq, &view.Version, &teamID, &view.TeamLabel, &view.RequiredSkill,
			&view.RouteActive, &view.Items); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(required, &view.RequiredFields)
		if teamID > 0 {
			view.TeamID = teamID
			view.HasActiveRoute = view.RouteActive
		}
		out = append(out, view)
	}
	return out, rows.Err()
}

// UpdateRouting writes the route and the catalog department together, version-locked.
func (s *Store) UpdateRouting(ctx context.Context, siteID, serviceID string, teamID int, requiredSkill string, expectedVersion int64) (RouteView, error) {
	if teamID == 0 || strings.TrimSpace(requiredSkill) == "" {
		return RouteView{}, fmt.Errorf("an active team and a required skill are needed")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RouteView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		serviceCode string
		displayName string
		currentVer  int64
		currentTeam sql.NullInt64
	)
	err = tx.QueryRowContext(ctx, `
		SELECT service_code, display_name, version, (SELECT team_id FROM assignment_service_routes r
		        WHERE r.site_id = c.site_id AND r.service_code = c.service_code AND r.active)
		FROM service_catalog c WHERE c.id = $1 AND c.site_id = $2
		FOR UPDATE`, serviceID, siteID).Scan(&serviceCode, &displayName, &currentVer, &currentTeam)
	if errors.Is(err, sql.ErrNoRows) {
		return RouteView{}, ErrNotFound
	}
	if err != nil {
		return RouteView{}, err
	}
	if expectedVersion != 0 && currentVer != expectedVersion {
		return RouteView{}, fmt.Errorf("%w: the service is at version %d, not %d", ErrConflict, currentVer, expectedVersion)
	}

	// The team must be an active site team, and the skill must be held by an active member.
	var teamLabel, department string
	var teamActive bool
	if err := tx.QueryRowContext(ctx, `
		SELECT display_name, department, active FROM hospital_site_teams
		WHERE site_id = $1 AND team_id = $2`, siteID, teamID).Scan(&teamLabel, &department, &teamActive); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return RouteView{}, fmt.Errorf("%w: that team is not part of this site", ErrConflict)
		}
		return RouteView{}, err
	}
	if !teamActive {
		return RouteView{}, fmt.Errorf("%w: that team is not active", ErrConflict)
	}
	var skillHolders int
	if err := tx.QueryRowContext(ctx, `
		SELECT count(*)
		FROM staff_skill_records r
		JOIN staff_assignment_profiles p ON p.site_id = r.site_id AND p.staff_id = r.staff_id
		WHERE r.site_id = $1 AND p.team_id = $2 AND r.skill_code = $3 AND r.active
		  AND (r.valid_until IS NULL OR r.valid_until > NOW())`, siteID, teamID, requiredSkill).Scan(&skillHolders); err != nil {
		return RouteView{}, err
	}
	if skillHolders == 0 {
		return RouteView{}, fmt.Errorf("%w: no active member of that team currently holds %s", ErrConflict, requiredSkill)
	}

	// The site-scoped route row is the routing authority: the dictionary has no department column on
	// service_catalog (its legacy team_code stays as seeded). Recorded in BUILD-LOG.md.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO assignment_service_routes (site_id, service_code, team_id, required_skill)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (site_id, service_code) DO UPDATE
		  SET team_id = EXCLUDED.team_id,
		      required_skill = EXCLUDED.required_skill,
		      active = TRUE,
		      version = assignment_service_routes.version + 1`, siteID, serviceCode, teamID, requiredSkill); err != nil {
		return RouteView{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE service_catalog SET team_code = $2, version = version + 1, updated_at = NOW() WHERE id = $1`,
		serviceID, teamLabel); err != nil {
		return RouteView{}, err
	}
	audit, _ := json.Marshal(map[string]any{
		"service_code":   serviceCode,
		"team_id":        teamID,
		"required_skill": requiredSkill,
		"previous_team":  currentTeam.Int64,
	})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, object_type, object_id, action, payload)
		VALUES ($1, 'SERVICE_ROUTE', $2, 'ROUTE_UPDATED', $3::jsonb)`, siteID, serviceID, string(audit)); err != nil {
		return RouteView{}, err
	}
	if err := tx.Commit(); err != nil {
		return RouteView{}, err
	}

	routes, err := s.ServiceRoutes(ctx, siteID)
	if err != nil {
		return RouteView{}, err
	}
	for _, route := range routes {
		if route.ServiceID == serviceID {
			return route, nil
		}
	}
	return RouteView{ServiceID: serviceID, ServiceCode: serviceCode, DisplayName: displayName, TeamID: teamID, TeamLabel: teamLabel, RequiredSkill: requiredSkill, HasActiveRoute: true}, nil
}

func (s *Store) teamLabel(ctx context.Context, siteID string, teamID int) (string, error) {
	var label string
	err := s.db.QueryRowContext(ctx, `
		SELECT display_name FROM hospital_site_teams WHERE site_id = $1 AND team_id = $2`, siteID, teamID).Scan(&label)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return label, err
}
