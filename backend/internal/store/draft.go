package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/intake"
)

// newUUID returns a version 4 UUID from crypto/rand.
func newUUID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(raw)
	return fmt.Sprintf("%s-%s-%s-%s-%s", encoded[0:8], encoded[8:12], encoded[12:16], encoded[16:20], encoded[20:32]), nil
}

// DraftOwner describes who may see and change a draft.
type DraftOwner struct {
	SiteID         string
	IntakeSession  string
	StaffAccountID string
	Channel        domain.IntakeChannel
	Role           string
}

// CreateDraftInput is the request for a new server-owned draft.
type CreateDraftInput struct {
	SiteID             string
	IntakeSessionID    string
	StaffAccountID     string
	Channel            domain.IntakeChannel
	Text               string
	ServiceCodeHint    string
	LocationOverrideID string
	ReceptionMode      bool
	RequiresRoomChoice bool
	Actor              string
	// Fields the desk stated itself during manual intake. They win over the extractor's own guess.
	UrgencyHint      string
	UrgencyNote      string
	InstructionsHint string
	// LanguageHint is the caller's language tag when the browser already knows it (a chosen locale or the
	// language Saaras v4 detected). It is used only when the extractor detected nothing itself.
	LanguageHint string
}

// CreateDraft extracts candidate facts, evaluates readiness and stores revision 1.
func (s *Store) CreateDraft(ctx context.Context, in CreateDraftInput) (domain.Draft, error) {
	catalog, err := s.Catalog(ctx, in.SiteID)
	if err != nil {
		return domain.Draft{}, err
	}

	draftID, err := newUUID()
	if err != nil {
		return domain.Draft{}, err
	}

	var location *domain.LocationRef
	if in.LocationOverrideID != "" {
		located, err := s.LocationByID(ctx, in.SiteID, in.LocationOverrideID)
		if err != nil {
			return domain.Draft{}, err
		}
		location = &domain.LocationRef{
			LocationID: located.LocationID,
			Label:      located.Label,
			Source:     domain.FactUserConfirmed,
		}
	}

	draft := domain.Draft{
		DraftID:          draftID,
		Revision:         1,
		SchemaVersion:    domain.SchemaVersion,
		CatalogVersion:   domain.CatalogVersion,
		SourceTranscript: in.Text,
		IntakeChannel:    in.Channel,
		Intent:           "CREATE_REQUEST",
		Location:         location,
		Provenance: domain.Provenance{
			Extractor: intake.ExtractorName,
			Provider:  "none",
			Model:     "catalog-rules",
			Version:   domain.SchemaVersion,
		},
	}

	hints := intake.Hints{
		Urgency:       in.UrgencyHint,
		Justification: in.UrgencyNote,
		Instructions:  in.InstructionsHint,
	}
	// With an AI provider configured the model reads the caller's own language (Tamil, Hindi, Malayalam,
	// Hinglish, ...) and proposes facts against the catalog; every fact is validated by the extractor, and if
	// the provider fails or proposes nothing the deterministic catalog rules take over without an error.
	detectedLanguage := ""
	if s.modelExtractor != nil {
		proposal, modelErr := s.modelExtractor(ctx, in.Text, catalog)
		if modelErr == nil && len(proposal.Tasks) > 0 {
			draft.Tasks = proposal.Tasks
			detectedLanguage = proposal.Language
			draft.Provenance = domain.Provenance{
				Extractor: intake.ModelExtractorName,
				Provider:  proposal.Provider,
				Model:     proposal.Model,
				Language:  proposal.Language,
				Version:   domain.SchemaVersion,
			}
		}
	}
	if len(draft.Tasks) == 0 {
		draft.Tasks = intake.ExtractWithHints(in.Text, catalog, in.Channel, hints)
	} else {
		intake.ApplyHints(draft.Tasks, hints)
	}
	if language := intake.NormalizeLanguageTag(detectedLanguage); language != "" {
		draft.Provenance.Language = language
	} else if hint := intake.NormalizeLanguageTag(in.LanguageHint); hint != "" {
		draft.Provenance.Language = hint
	}
	if len(draft.Tasks) == 0 && in.ServiceCodeHint == "" {
		draft.Intent = "UNKNOWN"
	}
	if in.ServiceCodeHint != "" {
		draft.Tasks = restrictToService(draft.Tasks, in.ServiceCodeHint, catalog)
	}
	draft.ReceptionMode = in.ReceptionMode
	draft.RequiresRoomChoice = in.RequiresRoomChoice
	draft.ConversationState = []domain.Turn{{
		Role:      in.Actor,
		Revision:  1,
		Text:      in.Text,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}}
	intake.Evaluate(&draft, catalog)

	payload, err := json.Marshal(draft)
	if err != nil {
		return domain.Draft{}, err
	}

	var sessionArg any
	if in.IntakeSessionID != "" {
		sessionArg = in.IntakeSessionID
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Draft{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO intake_drafts (id, site_id, session_id, revision, schema_version, catalog_version, draft_json, created_at, updated_at)
		VALUES ($1, $2, $3, 1, $4, $5, $6::jsonb, NOW(), NOW())`,
		draftID, in.SiteID, sessionArg, domain.SchemaVersion, domain.CatalogVersion, string(payload)); err != nil {
		return domain.Draft{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO intake_draft_revisions (draft_id, revision, draft_json) VALUES ($1, 1, $2::jsonb)`,
		draftID, string(payload)); err != nil {
		return domain.Draft{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Draft{}, err
	}
	return draft, nil
}

// restrictToService keeps the operator's explicit service choice: items that belong to it are kept, and
// the chosen service becomes the only task.
func restrictToService(tasks []domain.DraftTask, serviceCode string, catalog domain.Catalog) []domain.DraftTask {
	svc := intake.FindServiceByCode(catalog, serviceCode)
	if svc == nil {
		return tasks
	}
	chosen := domain.DraftTask{
		TaskKey:                "t1",
		ServiceID:              svc.ServiceID,
		ServiceCode:            svc.ServiceCode,
		ServiceLabel:           svc.DisplayName,
		RequiredFields:         svc.RequiredFields,
		DestinationRequired:    svc.DestinationReq,
		HumanAttentionRequired: svc.HumanReviewReq,
		Instructions:           []string{},
		Attributes:             map[string]string{},
	}
	for _, task := range tasks {
		if task.Attributes != nil {
			for key, value := range task.Attributes {
				chosen.Attributes[key] = value
			}
		}
		chosen.EvidenceQuotes = append(chosen.EvidenceQuotes, task.EvidenceQuotes...)
		for _, item := range task.Items {
			if itemBelongsTo(item, svc) {
				chosen.Items = append(chosen.Items, item)
			}
		}
		if task.Urgency == "POSSIBLE_HAZARD" {
			chosen.Urgency = task.Urgency
		}
	}
	if chosen.Urgency == "" {
		for _, task := range tasks {
			if task.Urgency != "" {
				chosen.Urgency = task.Urgency
				break
			}
		}
	}
	chosen.RequestSummary = svc.DisplayName
	if len(chosen.EvidenceQuotes) > 0 {
		chosen.RequestSummary = firstLine(chosen.EvidenceQuotes[0])
	}
	return []domain.DraftTask{chosen}
}

func itemBelongsTo(item domain.DraftItem, svc *domain.CatalogService) bool {
	for _, candidate := range svc.Items {
		if candidate.ItemID == item.ItemID {
			return true
		}
	}
	return false
}

func firstLine(text string) string {
	if text == "" {
		return ""
	}
	for i, r := range text {
		if r == '.' || r == '!' || r == '?' || r == '\n' {
			return text[:i]
		}
	}
	return text
}

// DraftRecord is a stored draft plus its storage facts.
type DraftRecord struct {
	Draft     domain.Draft
	SiteID    string
	SessionID *string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LoadDraft reads a draft that belongs to the given owner scope.
func (s *Store) LoadDraft(ctx context.Context, siteID, draftID, intakeSessionID, staffAccountID string) (DraftRecord, error) {
	var (
		record   DraftRecord
		payload  []byte
		session  sql.NullString
		ownerAcc sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT d.draft_json, d.site_id, d.session_id, d.expires_at, d.created_at, d.updated_at, ss.staff_account_id
		FROM intake_drafts d
		LEFT JOIN intake_sessions ss ON ss.id = d.session_id
		WHERE d.id = $1 AND d.site_id = $2`, draftID, siteID).
		Scan(&payload, &record.SiteID, &session, &record.ExpiresAt, &record.CreatedAt, &record.UpdatedAt, &ownerAcc)
	if errors.Is(err, sql.ErrNoRows) {
		return record, ErrNotFound
	}
	if err != nil {
		return record, err
	}
	if err := json.Unmarshal(payload, &record.Draft); err != nil {
		return record, err
	}
	if session.Valid {
		value := session.String
		record.SessionID = &value
	}

	// Scope: a caller session sees only its own draft; a staff session sees its own or site drafts it owns.
	switch {
	case record.SessionID != nil && intakeSessionID != "" && *record.SessionID == intakeSessionID:
	case record.SessionID != nil && ownerAcc.Valid && staffAccountID != "" && ownerAcc.String == staffAccountID:
	case record.SessionID == nil && staffAccountID != "":
	default:
		return record, ErrNotFound
	}
	return record, nil
}

// saveRevision persists the draft document. A new revision row is written only when the revision itself
// advanced: confirmation records the confirmed revision without inventing a new one.
func (s *Store) saveRevision(ctx context.Context, tx *sql.Tx, draftID string, previousRevision, revision int, payload []byte) error {
	if revision > previousRevision {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO intake_draft_revisions (draft_id, revision, draft_json) VALUES ($1, $2, $3::jsonb)`,
			draftID, revision, string(payload)); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `
		UPDATE intake_drafts
		SET revision = $2, draft_json = $3::jsonb, confirmed_revision = $4, updated_at = NOW()
		WHERE id = $1`, draftID, revision, string(payload), confirmedRevisionValue(payload))
	return err
}

// confirmedRevisionValue mirrors the draft's confirmed revision into its own column.
func confirmedRevisionValue(payload []byte) any {
	var parsed struct {
		ConfirmedRevision *int `json:"confirmed_revision"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil || parsed.ConfirmedRevision == nil {
		return nil
	}
	return *parsed.ConfirmedRevision
}

// MutateDraft applies a revision-checked change to a draft.
func (s *Store) MutateDraft(ctx context.Context, siteID, draftID, intakeSessionID, staffAccountID string, expectedRevision int, mutate func(*domain.Draft, domain.Catalog) error, actor string) (domain.Draft, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Draft{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		payload   []byte
		revision  int
		expiresAt time.Time
		session   sql.NullString
		ownerAcc  sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT d.draft_json, d.revision, d.expires_at, d.session_id, ss.staff_account_id
		FROM intake_drafts d
		LEFT JOIN intake_sessions ss ON ss.id = d.session_id
		WHERE d.id = $1 AND d.site_id = $2
		FOR UPDATE OF d`, draftID, siteID).
		Scan(&payload, &revision, &expiresAt, &session, &ownerAcc)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Draft{}, ErrNotFound
	}
	if err != nil {
		return domain.Draft{}, err
	}

	visible := false
	switch {
	case session.Valid && intakeSessionID != "" && session.String == intakeSessionID:
		visible = true
	case session.Valid && ownerAcc.Valid && staffAccountID != "" && ownerAcc.String == staffAccountID:
		visible = true
	case !session.Valid && staffAccountID != "":
		visible = true
	}
	if !visible {
		return domain.Draft{}, ErrNotFound
	}
	if expiresAt.Before(nowUTC()) {
		return domain.Draft{}, fmt.Errorf("%w: the draft expired", ErrConflict)
	}
	if revision != expectedRevision {
		return domain.Draft{}, fmt.Errorf("%w: draft is at revision %d, not %d", ErrConflict, revision, expectedRevision)
	}

	var draft domain.Draft
	if err := json.Unmarshal(payload, &draft); err != nil {
		return domain.Draft{}, err
	}
	catalog, err := s.Catalog(ctx, siteID)
	if err != nil {
		return domain.Draft{}, err
	}
	if err := mutate(&draft, catalog); err != nil {
		return domain.Draft{}, err
	}
	intake.Evaluate(&draft, catalog)

	updated, err := json.Marshal(draft)
	if err != nil {
		return domain.Draft{}, err
	}
	if err := s.saveRevision(ctx, tx, draftID, revision, draft.Revision, updated); err != nil {
		return domain.Draft{}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Draft{}, err
	}
	_ = actor
	return draft, nil
}

// AnswerDraft folds one caller or operator answer into the draft.
func (s *Store) AnswerDraft(ctx context.Context, siteID, draftID, intakeSessionID, staffAccountID string, expectedRevision int, answer intake.Answer, actor string) (domain.Draft, error) {
	return s.MutateDraft(ctx, siteID, draftID, intakeSessionID, staffAccountID, expectedRevision,
		func(draft *domain.Draft, catalog domain.Catalog) error {
			return intake.ApplyAnswer(draft, answer, catalog, actor)
		}, actor)
}

// ConfirmDraft records the exact revision the caller or operator approved.
func (s *Store) ConfirmDraft(ctx context.Context, siteID, draftID, intakeSessionID, staffAccountID string, expectedRevision int, actor string) (domain.Draft, error) {
	return s.MutateDraft(ctx, siteID, draftID, intakeSessionID, staffAccountID, expectedRevision,
		func(draft *domain.Draft, catalog domain.Catalog) error {
			switch draft.Readiness {
			case domain.ReadinessNeedsReview, domain.ReadinessReadyToConfirm, domain.ReadinessReadyToCommit:
			default:
				return fmt.Errorf("%w: the request is not ready for confirmation (%s)", ErrConflict, draft.Readiness)
			}
			if err := intake.Confirm(draft, expectedRevision); err != nil {
				return fmt.Errorf("%w: %v", ErrConflict, err)
			}
			draft.ConversationState = append(draft.ConversationState, domain.Turn{
				Role:     actor,
				Field:    "confirm",
				Revision: draft.Revision,
				Text:     "confirmed revision " + fmt.Sprint(draft.Revision),
			})
			return nil
		}, actor)
}

// CommitResult is the durable outcome returned for a commit or a replayed submission lookup.
type CommitResult struct {
	DraftID        string           `json:"draft_id"`
	IdempotencyKey string           `json:"idempotency_key"`
	CommittedAt    time.Time        `json:"committed_at"`
	Replayed       bool             `json:"replayed"`
	Receipts       []domain.Receipt `json:"tickets"`
}

// CommitDraft saves the confirmed revision exactly once per idempotency key.
func (s *Store) CommitDraft(ctx context.Context, siteID, draftID, intakeSessionID, staffAccountID string, expectedRevision int, idempotencyKey string) (CommitResult, error) {
	if idempotencyKey == "" {
		return CommitResult{}, fmt.Errorf("an idempotency key is required")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return CommitResult{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		payload  []byte
		revision int
		session  sql.NullString
		ownerAcc sql.NullString
	)
	err = tx.QueryRowContext(ctx, `
		SELECT d.draft_json, d.revision, d.session_id, ss.staff_account_id
		FROM intake_drafts d
		LEFT JOIN intake_sessions ss ON ss.id = d.session_id
		WHERE d.id = $1 AND d.site_id = $2
		FOR UPDATE OF d`, draftID, siteID).
		Scan(&payload, &revision, &session, &ownerAcc)
	if errors.Is(err, sql.ErrNoRows) {
		return CommitResult{}, ErrNotFound
	}
	if err != nil {
		return CommitResult{}, err
	}

	visible := false
	switch {
	case session.Valid && intakeSessionID != "" && session.String == intakeSessionID:
		visible = true
	case session.Valid && ownerAcc.Valid && staffAccountID != "" && ownerAcc.String == staffAccountID:
		visible = true
	case !session.Valid && staffAccountID != "":
		visible = true
	}
	if !visible {
		return CommitResult{}, ErrNotFound
	}
	if revision != expectedRevision {
		return CommitResult{}, fmt.Errorf("%w: draft is at revision %d, not %d", ErrConflict, revision, expectedRevision)
	}

	var draft domain.Draft
	if err := json.Unmarshal(payload, &draft); err != nil {
		return CommitResult{}, err
	}
	catalog, err := s.Catalog(ctx, siteID)
	if err != nil {
		return CommitResult{}, err
	}
	intake.Evaluate(&draft, catalog)
	if !draft.CommitAllowed {
		return CommitResult{}, fmt.Errorf("%w: the request is not ready to save (%s)", ErrConflict, draft.Readiness)
	}

	payloadHash := hashPayload(payload)

	// Idempotency scope is the intake session; the same key with different facts conflicts.
	sessionKey := intakeSessionID
	if sessionKey == "" {
		sessionKey = staffAccountID
	}
	var existingHash []byte
	var existingResponse []byte
	var existingAt time.Time
	err = tx.QueryRowContext(ctx, `
		SELECT payload_hash, response_json, created_at FROM intake_idempotency
		WHERE session_id = $1 AND key = $2 FOR UPDATE`, sessionKey, idempotencyKey).
		Scan(&existingHash, &existingResponse, &existingAt)
	switch {
	case err == nil:
		if string(existingHash) != string(payloadHash) {
			return CommitResult{}, fmt.Errorf("%w: idempotency key reused with different request facts", ErrConflict)
		}
		var stored CommitResult
		if err := json.Unmarshal(existingResponse, &stored); err != nil {
			return CommitResult{}, err
		}
		stored.Replayed = true
		if err := tx.Commit(); err != nil {
			return CommitResult{}, err
		}
		return stored, nil
	case errors.Is(err, sql.ErrNoRows):
	default:
		return CommitResult{}, err
	}

	compoundID := ""
	if len(draft.Tasks) > 1 {
		compoundID, err = newUUID()
		if err != nil {
			return CommitResult{}, err
		}
	}

	receipts := make([]domain.Receipt, 0, len(draft.Tasks))
	for index, task := range draft.Tasks {
		publicRef, err := newPublicRef()
		if err != nil {
			return CommitResult{}, err
		}
		status := "UNASSIGNED"
		if task.HumanAttentionRequired {
			status = "PENDING_APPROVAL"
		}
		summary := task.RequestSummary
		department := ""
		if svc := intake.FindServiceByCode(catalog, task.ServiceCode); svc != nil {
			department = svc.TeamCode
		}

		var ticketID string
		var requestNumber int64
		var createdAt time.Time
		var compoundIndex, compoundTotal any
		var parentCompound any
		if compoundID != "" {
			parentCompound = compoundID
			compoundIndex = index + 1
			compoundTotal = len(draft.Tasks)
		}

		var locationArg any
		if draft.Location != nil && draft.Location.LocationID != "" {
			locationArg = draft.Location.LocationID
		}
		var sessionArg any
		if session.Valid {
			sessionArg = session.String
		}
		var staffArg any
		if ownerAcc.Valid {
			staffArg = ownerAcc.String
		}
		// The submission key identifies the whole save, so the first ticket of a compound request carries
		// it and its siblings link through the shared group. intake_idempotency owns the replay record.
		var idempotencyArg, payloadHashArg any
		if index == 0 {
			idempotencyArg = idempotencyKey
			payloadHashArg = payloadHash
		}

		// The caller's own words and language travel with the ticket: the desk reads the English summary while
		// the original transcript stays untouched for audit and native-language review.
		originalLanguage := intake.LanguageDisplayName(draft.Provenance.Language)
		var originalTranscriptArg any
		if strings.TrimSpace(draft.SourceTranscript) != "" {
			originalTranscriptArg = draft.SourceTranscript
		}
		err = tx.QueryRowContext(ctx, `
			INSERT INTO tickets (
				parent_compound_id, compound_index, compound_total, source, intake_channel, department,
				items, urgency, status, transcript, site_id, location_id, intake_session_id, source_draft_id,
				public_ref, request_idempotency_key, request_payload_hash, created_by_staff,
				original_language, original_transcript
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				'[]'::jsonb, $7, $8, $9, $10, $11, $12, $13,
				$14, $15, $16, $17,
				$18, $19
			)
			RETURNING id, request_number, created_at`,
			parentCompound, compoundIndex, compoundTotal,
			ticketSource(draft.IntakeChannel), string(draft.IntakeChannel), department,
			task.Urgency, status, draft.SourceTranscript, siteID, locationArg, sessionArg, draftID,
			publicRef, idempotencyArg, payloadHashArg, staffArg,
			originalLanguage, originalTranscriptArg).
			Scan(&ticketID, &requestNumber, &createdAt)
		if err != nil {
			return CommitResult{}, err
		}

		// An active SLA policy for this service and urgency starts the response and resolution clocks. With no
		// policy the request simply has no clock, and the dashboard says so instead of inventing a deadline.
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_sla_cycles (ticket_id, site_id, policy_id, cycle_no, response_due_at, resolution_due_at)
			SELECT $1, $2, p.id, 1,
			       NOW() + make_interval(mins => p.response_minutes),
			       NOW() + make_interval(mins => p.resolution_minutes)
			FROM ticket_sla_policies p
			WHERE p.site_id = $2 AND p.service_code = $3 AND p.urgency = $4 AND p.active = TRUE`,
			ticketID, siteID, task.ServiceCode, task.Urgency); err != nil {
			return CommitResult{}, err
		}

		var serviceArg any
		if task.ServiceID != "" {
			serviceArg = task.ServiceID
		}
		var destinationArg any
		if task.Destination != nil && task.Destination.LocationID != "" {
			destinationArg = task.Destination.LocationID
		}
		instructions := ""
		if len(task.Instructions) > 0 {
			instructions = task.Instructions[0]
		}
		var taskID string
		if err := tx.QueryRowContext(ctx, `
			INSERT INTO ticket_tasks (ticket_id, site_id, task_key, service_id, request_summary, urgency,
				urgency_justification, destination_location_id, instructions, human_attention_required)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id`,
			ticketID, siteID, task.TaskKey, serviceArg, summary, task.Urgency,
			nullIfEmpty(task.UrgencyJustification), destinationArg, instructions, task.HumanAttentionRequired).
			Scan(&taskID); err != nil {
			return CommitResult{}, err
		}

		receiptItems := make([]domain.ReceiptItem, 0, len(task.Items))
		for _, item := range task.Items {
			quantity := 1.0
			if item.Quantity != nil {
				quantity = *item.Quantity
			}
			var itemArg any
			if item.ItemID != "" {
				itemArg = item.ItemID
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO ticket_task_items (task_id, site_id, item_id, reported_name, quantity, unit)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				taskID, siteID, itemArg, item.Name, quantity, item.Unit); err != nil {
				return CommitResult{}, err
			}
			receiptItems = append(receiptItems, domain.ReceiptItem{Name: item.Name, Quantity: quantity, Unit: item.Unit})
		}

		eventPayload, _ := json.Marshal(map[string]any{
			"task_key":   task.TaskKey,
			"service":    task.ServiceCode,
			"intake":     draft.IntakeChannel,
			"public_ref": publicRef,
			"readiness":  draft.Readiness,
			"actor":      "CALLER",
		})
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO ticket_events (ticket_id, site_id, actor_session_id, event_type, to_version, payload)
			VALUES ($1, $2, $3, 'REQUEST_SAVED', 1, $4::jsonb)`,
			ticketID, siteID, sessionArg, string(eventPayload)); err != nil {
			return CommitResult{}, err
		}

		locationLabel := ""
		if draft.Location != nil {
			locationLabel = draft.Location.Label
		}
		receipt := domain.Receipt{
			TicketID:      ticketID,
			PublicRef:     publicRef,
			RequestNumber: requestNumber,
			Status:        status,
			Summary:       summary,
			Location:      locationLabel,
			CreatedAt:     createdAt.UTC().Format(time.RFC3339),
			TaskID:        taskID,
			Items:         receiptItems,
			CompoundID:    compoundID,
			CompoundIndex: index + 1,
			CompoundTotal: len(draft.Tasks),
		}
		if compoundID == "" {
			receipt.CompoundIndex = 0
			receipt.CompoundTotal = 0
		}

		// Media the caller attached is bound to the committed request in this transaction: each recording
		// joins the ticket and becomes COMMITTED, while photos stay linked through the source draft.
		for _, attachment := range draft.Attachments {
			if attachment.Kind != "recording" {
				continue
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO ticket_voice_media (ticket_id, media_id, site_id) VALUES ($1, $2, $3)
				ON CONFLICT (ticket_id, media_id) DO NOTHING`, ticketID, attachment.ID, siteID); err != nil {
				return CommitResult{}, err
			}
			if _, err := tx.ExecContext(ctx, `
				UPDATE voice_media SET status = $2, updated_at = NOW()
				WHERE id = $1 AND site_id = $3`, attachment.ID, MediaCommitted, siteID); err != nil {
				return CommitResult{}, err
			}
		}

		if status != "PENDING_APPROVAL" {
			assignment, err := s.assignTaskTx(ctx, tx, siteID, ticketID, taskID, task, catalog)
			if err != nil {
				return CommitResult{}, err
			}
			receipt.Status = assignment.ticketStatus
			receipt.OwnerName = assignment.ownerName
			receipt.TeamLabel = assignment.teamLabel
		} else {
			if err := s.queueDeskReview(ctx, tx, siteID, ticketID, taskID, "HUMAN_REVIEW_REQUIRED", task.ServiceCode); err != nil {
				return CommitResult{}, err
			}
		}
		receipts = append(receipts, receipt)
	}

	result := CommitResult{
		DraftID:        draftID,
		IdempotencyKey: idempotencyKey,
		CommittedAt:    nowUTC(),
		Receipts:       receipts,
	}
	responseJSON, err := json.Marshal(result)
	if err != nil {
		return CommitResult{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO intake_idempotency (session_id, key, payload_hash, response_json)
		VALUES ($1, $2, $3, $4::jsonb)`, sessionKey, idempotencyKey, payloadHash, string(responseJSON)); err != nil {
		return CommitResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return CommitResult{}, err
	}
	return result, nil
}

// SubmissionByKey reconciles an uncertain save without creating anything new.
func (s *Store) SubmissionByKey(ctx context.Context, intakeSessionID, staffAccountID, key string) (CommitResult, error) {
	sessionKey := intakeSessionID
	if sessionKey == "" {
		sessionKey = staffAccountID
	}
	var response []byte
	err := s.db.QueryRowContext(ctx, `
		SELECT response_json FROM intake_idempotency WHERE session_id = $1 AND key = $2`, sessionKey, key).Scan(&response)
	if errors.Is(err, sql.ErrNoRows) {
		return CommitResult{}, ErrNotFound
	}
	if err != nil {
		return CommitResult{}, err
	}
	var result CommitResult
	if err := json.Unmarshal(response, &result); err != nil {
		return CommitResult{}, err
	}
	result.Replayed = true
	return result, nil
}

func ticketSource(channel domain.IntakeChannel) string {
	switch channel {
	case domain.ChannelDeskTyping:
		return "MANUAL"
	default:
		return "COPILOT"
	}
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
