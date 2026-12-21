package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"localhost/deskfirework/internal/domain"
)

// AIRouteDecision records what the AI triage proposed and applied for one ticket, so the desk can see the
// reasoning trail: which service tasks the model proposed, what was added or filled, and which tasks were
// routed to an owner by the automatic policy.
type AIRouteDecision struct {
	Provider       string   `json:"provider"`
	Model          string   `json:"model"`
	Language       string   `json:"language,omitempty"`
	RequestID      string   `json:"request_id,omitempty"`
	Proposed       []string `json:"proposed_services"`
	Added          []string `json:"added_services"`
	Filled         []string `json:"filled_services"`
	Assigned       []string `json:"assigned_services"`
	LeftUnassigned []string `json:"left_unassigned_services,omitempty"`
	Notes          []string `json:"notes,omitempty"`
}

// AIRouteTicket asks the configured chat model to decide the correct catalog tasks for the ticket's original
// words, adds any service task the stored classification is missing (for example a towel task beside the water
// task for "enakku thanneerum thundum vendum"), fills items or quantities the caller stated that the stored
// task lacks, and runs the automatic routing policy for every task without an active owner so the right team
// and an available runner in zone get the work. Existing classified tasks and owners are never removed: the AI
// only adds and completes, and the server validates every proposed fact before it is stored.
func (s *Store) AIRouteTicket(ctx context.Context, siteID, reference string) (TicketView, AIRouteDecision, error) {
	decision := AIRouteDecision{Proposed: []string{}, Added: []string{}, Filled: []string{}, Assigned: []string{}}
	if s.modelExtractor == nil {
		return TicketView{}, decision, fmt.Errorf("%w: AI routing is unavailable because no chat model is configured", ErrConflict)
	}
	ticketID, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return TicketView{}, decision, err
	}
	var transcript string
	if err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(transcript, '') FROM tickets WHERE id = $1 AND site_id = $2`, ticketID, siteID).Scan(&transcript); err != nil {
		return TicketView{}, decision, err
	}
	if strings.TrimSpace(transcript) == "" {
		return TicketView{}, decision, fmt.Errorf("%w: the ticket has no original request text for AI routing", ErrInvalid)
	}
	catalog, err := s.Catalog(ctx, siteID)
	if err != nil {
		return TicketView{}, decision, err
	}
	// The provider call happens outside the transaction so no row lock is held while waiting on the model.
	proposal, err := s.modelExtractor(ctx, transcript, catalog)
	if err != nil {
		return TicketView{}, decision, fmt.Errorf("%w: AI routing could not reach the model: %v", ErrConflict, err)
	}
	decision.Provider = proposal.Provider
	decision.Model = proposal.Model
	decision.Language = proposal.Language
	decision.RequestID = proposal.RequestID
	for _, task := range proposal.Tasks {
		decision.Proposed = append(decision.Proposed, task.ServiceCode)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return TicketView{}, decision, err
	}
	defer func() { _ = tx.Rollback() }()

	var ticketStatus, compoundID string
	if err := tx.QueryRowContext(ctx, `
		SELECT status::text, COALESCE(parent_compound_id::text, '')
		FROM tickets WHERE id = $1 AND site_id = $2 FOR UPDATE`, ticketID, siteID).Scan(&ticketStatus, &compoundID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TicketView{}, decision, ErrNotFound
		}
		return TicketView{}, decision, err
	}

	// A compound request is saved as one ticket per service task. Sibling tickets of the same compound group
	// already cover their services, so AI routing must not add a second task for a service a sibling carries.
	siblingServices := map[string]bool{}
	if compoundID != "" {
		siblings, err := tx.QueryContext(ctx, `
			SELECT COALESCE(c.service_code, '')
			FROM tickets k
			JOIN ticket_tasks t ON t.ticket_id = k.id
			LEFT JOIN service_catalog c ON c.id = t.service_id
			WHERE k.site_id = $1 AND k.parent_compound_id = $2 AND k.id <> $3`, siteID, compoundID, ticketID)
		if err != nil {
			return TicketView{}, decision, err
		}
		for siblings.Next() {
			var serviceCode string
			if err := siblings.Scan(&serviceCode); err != nil {
				siblings.Close()
				return TicketView{}, decision, err
			}
			if serviceCode != "" {
				siblingServices[serviceCode] = true
			}
		}
		siblings.Close()
		if err := siblings.Err(); err != nil {
			return TicketView{}, decision, err
		}
	}

	// Existing tasks indexed by service code, so a proposed service either completes an existing task or is
	// added as a new one beside it.
	type existingTask struct {
		taskID  string
		taskKey string
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT t.id, t.task_key, COALESCE(c.service_code, '')
		FROM ticket_tasks t
		LEFT JOIN service_catalog c ON c.id = t.service_id
		WHERE t.ticket_id = $1
		ORDER BY t.task_key
		FOR UPDATE OF t`, ticketID)
	if err != nil {
		return TicketView{}, decision, err
	}
	byService := map[string]existingTask{}
	usedKeys := map[string]bool{}
	for rows.Next() {
		var taskID, taskKey, serviceCode string
		if err := rows.Scan(&taskID, &taskKey, &serviceCode); err != nil {
			rows.Close()
			return TicketView{}, decision, err
		}
		usedKeys[taskKey] = true
		if serviceCode != "" {
			byService[serviceCode] = existingTask{taskID: taskID, taskKey: taskKey}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return TicketView{}, decision, err
	}

	changed := false
	for _, proposed := range proposal.Tasks {
		if existing, ok := byService[proposed.ServiceCode]; ok {
			filled, err := applyProposedFactsTx(ctx, tx, siteID, existing.taskID, proposed)
			if err != nil {
				return TicketView{}, decision, err
			}
			if filled {
				changed = true
				decision.Filled = append(decision.Filled, proposed.ServiceCode)
			}
			continue
		}
		if siblingServices[proposed.ServiceCode] {
			// A sibling ticket of this compound request already owns that service task.
			continue
		}
		taskKey := nextTaskKey(usedKeys)
		usedKeys[taskKey] = true
		if _, err := insertProposedTaskTx(ctx, tx, siteID, ticketID, taskKey, proposed); err != nil {
			return TicketView{}, decision, err
		}
		changed = true
		decision.Added = append(decision.Added, proposed.ServiceCode)
		for _, item := range proposed.Items {
			if item.Quantity == nil || *item.Quantity <= 0 {
				// The caller did not state a count, and an item row needs a positive number, so the task is added
				// without a made-up quantity and the desk is told which item still needs confirming.
				decision.Notes = append(decision.Notes, item.Name+" added without a quantity: the caller did not state one")
			}
		}
	}

	// Route every task of this ticket that has no active owner: the same deterministic policy every request
	// uses (route team, required skill, zone, duty, 120-second presence, balanced queue), never a model pick.
	waiting, err := tx.QueryContext(ctx, `
		SELECT t.id, COALESCE(c.service_code, ''), t.request_summary, t.urgency, t.instructions
		FROM ticket_tasks t
		LEFT JOIN service_catalog c ON c.id = t.service_id
		WHERE t.ticket_id = $1 AND t.service_id IS NOT NULL AND t.human_attention_required = FALSE
		  AND NOT EXISTS (SELECT 1 FROM ticket_task_assignments a WHERE a.task_id = t.id AND a.ended_at IS NULL)
		ORDER BY t.task_key`, ticketID)
	if err != nil {
		return TicketView{}, decision, err
	}
	type waitingTask struct {
		taskID, serviceCode, summary, urgency, instructions string
	}
	var pending []waitingTask
	for waiting.Next() {
		var entry waitingTask
		if err := waiting.Scan(&entry.taskID, &entry.serviceCode, &entry.summary, &entry.urgency, &entry.instructions); err != nil {
			waiting.Close()
			return TicketView{}, decision, err
		}
		pending = append(pending, entry)
	}
	waiting.Close()
	if err := waiting.Err(); err != nil {
		return TicketView{}, decision, err
	}
	for _, entry := range pending {
		outcome, err := s.assignTaskTx(ctx, tx, siteID, ticketID, entry.taskID, domain.DraftTask{
			ServiceCode:    entry.serviceCode,
			RequestSummary: entry.summary,
			Urgency:        entry.urgency,
			Instructions:   []string{entry.instructions},
			Attributes:     map[string]string{},
			EvidenceQuotes: []string{},
			MissingFields:  []domain.MissingField{},
			Uncertainties:  []domain.Uncertainty{},
			Items:          []domain.DraftItem{},
		}, catalog)
		if err != nil {
			return TicketView{}, decision, err
		}
		if outcome.assigned {
			decision.Assigned = append(decision.Assigned, entry.serviceCode)
		} else {
			decision.LeftUnassigned = append(decision.LeftUnassigned, entry.serviceCode)
		}
	}
	if err := s.refreshTicketStatusTx(ctx, tx, ticketID); err != nil {
		return TicketView{}, decision, err
	}
	if changed || len(decision.Assigned) > 0 {
		if err := s.appendTicketEventTx(ctx, tx, ticketID, siteID, "AI_TRIAGE", aiTriageNote(decision)); err != nil {
			return TicketView{}, decision, err
		}
	}
	if err := tx.Commit(); err != nil {
		return TicketView{}, decision, err
	}
	view, err := s.StaffTicket(ctx, siteID, reference)
	if err != nil {
		return TicketView{}, decision, err
	}
	return view, decision, nil
}

func aiTriageNote(decision AIRouteDecision) string {
	parts := []string{"AI routing reviewed " + decision.Model}
	if len(decision.Added) > 0 {
		parts = append(parts, "added "+strings.Join(decision.Added, ", "))
	}
	if len(decision.Filled) > 0 {
		parts = append(parts, "completed "+strings.Join(decision.Filled, ", "))
	}
	if len(decision.Assigned) > 0 {
		parts = append(parts, "routed "+strings.Join(decision.Assigned, ", "))
	}
	if len(decision.LeftUnassigned) > 0 {
		parts = append(parts, "still waiting for an eligible runner: "+strings.Join(decision.LeftUnassigned, ", "))
	}
	if len(decision.Notes) > 0 {
		parts = append(parts, strings.Join(decision.Notes, "; "))
	}
	return strings.Join(parts, "; ")
}

func nextTaskKey(used map[string]bool) string {
	for index := 1; index <= 999; index++ {
		candidate := fmt.Sprintf("t%d", index)
		if !used[candidate] {
			return candidate
		}
	}
	return fmt.Sprintf("t%d", len(used)+1)
}

// applyProposedFactsTx fills what an existing task is missing from the validated proposal: an item the caller
// named, or a quantity the caller stated. It never changes a stored quantity and never removes an item.
func applyProposedFactsTx(ctx context.Context, tx *sql.Tx, siteID, taskID string, proposed domain.DraftTask) (bool, error) {
	type existingItem struct {
		itemID     string
		itemCode   string
		quantity   sql.NullFloat64
		reportedAs string
	}
	rows, err := tx.QueryContext(ctx, `
		SELECT i.id, COALESCE(si.item_code, ''), i.quantity, COALESCE(i.reported_name, '')
		FROM ticket_task_items i
		LEFT JOIN service_items si ON si.id = i.item_id
		WHERE i.task_id = $1`, taskID)
	if err != nil {
		return false, err
	}
	existing := map[string]existingItem{}
	for rows.Next() {
		var item existingItem
		if err := rows.Scan(&item.itemID, &item.itemCode, &item.quantity, &item.reportedAs); err != nil {
			rows.Close()
			return false, err
		}
		if item.itemCode != "" {
			existing[strings.ToUpper(item.itemCode)] = item
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}
	changed := false
	for _, item := range proposed.Items {
		code := strings.ToUpper(strings.TrimSpace(item.ItemCode))
		if code == "" {
			continue
		}
		if current, ok := existing[code]; ok {
			switch {
			case !current.quantity.Valid && item.Quantity != nil && *item.Quantity > 0:
				if _, err := tx.ExecContext(ctx, `
					UPDATE ticket_task_items SET quantity = $2 WHERE id = $1`, current.itemID, *item.Quantity); err != nil {
					return false, err
				}
				changed = true
			case strings.TrimSpace(current.reportedAs) == "" && strings.TrimSpace(item.ReportedAs) != "":
				if _, err := tx.ExecContext(ctx, `
					UPDATE ticket_task_items SET reported_name = $2 WHERE id = $1`, current.itemID, item.ReportedAs); err != nil {
					return false, err
				}
				changed = true
			}
			continue
		}
		// An item row needs a positive count. Without a stated quantity the item is not invented into the
		// stored row; the triage notes it so the desk confirms the count with the caller.
		if item.Quantity == nil || *item.Quantity <= 0 {
			continue
		}
		unit := item.Unit
		if unit == "" {
			unit = "piece"
		}
		var itemArg any
		if item.ItemID != "" {
			itemArg = item.ItemID
		}
		reported := strings.TrimSpace(item.ReportedAs)
		if reported == "" {
			reported = item.Name
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_task_items (task_id, site_id, item_id, reported_name, quantity, unit)
			VALUES ($1, $2, $3, $4, $5, $6)`, taskID, siteID, itemArg, reported, *item.Quantity, unit); err != nil {
			return false, err
		}
		changed = true
	}
	return changed, nil
}

// insertProposedTaskTx adds one catalog-validated service task beside the ticket's existing tasks.
func insertProposedTaskTx(ctx context.Context, tx *sql.Tx, siteID, ticketID, taskKey string, proposed domain.DraftTask) (string, error) {
	instructions := ""
	if len(proposed.Instructions) > 0 {
		instructions = proposed.Instructions[0]
	}
	urgency := proposed.Urgency
	if urgency == "" {
		urgency = "ROUTINE"
	}
	var serviceArg any
	if proposed.ServiceID != "" {
		serviceArg = proposed.ServiceID
	}
	var destinationArg any
	if proposed.Destination != nil && proposed.Destination.LocationID != "" {
		destinationArg = proposed.Destination.LocationID
	}
	var taskID string
	if err := tx.QueryRowContext(ctx, `
		INSERT INTO ticket_tasks (ticket_id, site_id, task_key, service_id, request_summary, urgency,
			urgency_justification, destination_location_id, instructions, human_attention_required)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`,
		ticketID, siteID, taskKey, serviceArg, proposed.RequestSummary, urgency,
		nullIfEmpty(proposed.UrgencyJustification), destinationArg, instructions, proposed.HumanAttentionRequired).
		Scan(&taskID); err != nil {
		return "", err
	}
	for _, item := range proposed.Items {
		// Only a stated count is stored; a missing quantity is never invented into a committed item row.
		if item.Quantity == nil || *item.Quantity <= 0 {
			continue
		}
		var itemArg any
		if item.ItemID != "" {
			itemArg = item.ItemID
		}
		unit := item.Unit
		if unit == "" {
			unit = "piece"
		}
		reported := strings.TrimSpace(item.ReportedAs)
		if reported == "" {
			reported = item.Name
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_task_items (task_id, site_id, item_id, reported_name, quantity, unit)
			VALUES ($1, $2, $3, $4, $5, $6)`, taskID, siteID, itemArg, reported, *item.Quantity, unit); err != nil {
			return "", err
		}
	}
	// An active SLA policy for the new service starts its own clocks, exactly like the commit path does.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO ticket_sla_cycles (ticket_id, site_id, policy_id, cycle_no, response_due_at, resolution_due_at)
		SELECT $1, $2, p.id,
		       COALESCE((SELECT max(cycle_no) FROM ticket_sla_cycles WHERE ticket_id = $1), 0) + 1,
		       NOW() + make_interval(mins => p.response_minutes),
		       NOW() + make_interval(mins => p.resolution_minutes)
		FROM ticket_sla_policies p
		WHERE p.site_id = $2 AND p.service_code = $3 AND p.urgency = $4 AND p.active = TRUE
		LIMIT 1`,
		ticketID, siteID, proposed.ServiceCode, urgency); err != nil {
		return "", err
	}
	return taskID, nil
}
