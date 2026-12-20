package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"localhost/deskfirework/internal/call"
	"localhost/deskfirework/internal/media"
)

// Call segment statuses and the archive's own states.
const (
	SegmentAvailable     = "AVAILABLE"
	SegmentTextOnly      = "TEXT_ONLY"
	SegmentDeletePending = "DELETE_PENDING"
	SegmentDeleted       = "DELETED"

	CallActive = "ACTIVE"
	CallEnded  = "ENDED"
)

// CallSegmentView is one ordered archive segment.
type CallSegmentView struct {
	SegmentID     string    `json:"segment_id"`
	Sequence      int       `json:"sequence"`
	Speaker       string    `json:"speaker"`
	Text          string    `json:"text"`
	LanguageCode  string    `json:"language_code,omitempty"`
	OffsetMs      int       `json:"offset_ms"`
	DurationMs    int       `json:"duration_ms"`
	Status        string    `json:"status"`
	PlaybackState string    `json:"playback_state"`
	PlayedMs      int       `json:"played_ms"`
	ByteLength    int       `json:"byte_length"`
	MediaType     string    `json:"media_type,omitempty"`
	Provider      string    `json:"provider,omitempty"`
	Model         string    `json:"model,omitempty"`
	LegalHold     bool      `json:"legal_hold"`
	HasBytes      bool      `json:"has_bytes"`
	CreatedAt     time.Time `json:"created_at"`
}

// CallView is the whole archive as a session may see it.
type CallView struct {
	CallID          string            `json:"call_id"`
	AudioMode       string            `json:"audio_mode"`
	Status          string            `json:"status"`
	DraftID         string            `json:"draft_id,omitempty"`
	StartedAt       time.Time         `json:"started_at"`
	EndedAt         *time.Time        `json:"ended_at,omitempty"`
	Segments        []CallSegmentView `json:"segments"`
	Coverage        call.Coverage     `json:"coverage"`
	SaveIntent      bool              `json:"end_grants_save_intent"`
	RequiresConfirm bool              `json:"requires_confirmation"`
	Notice          string            `json:"notice"`
}

// CreateCall opens a call archive for the caller session. The mode is the honest capability of the browser
// that started it: NATIVE means the browser voice speaks and only caller audio can be archived.
func (s *Store) CreateCall(ctx context.Context, session CallerSession, audioMode string) (CallView, error) {
	if audioMode != "NATIVE" && audioMode != "SERVER_AUDIO" {
		return CallView{}, fmt.Errorf("audio_mode must be NATIVE or SERVER_AUDIO")
	}
	callID, err := newUUID()
	if err != nil {
		return CallView{}, err
	}
	var startedAt time.Time
	if err := s.db.QueryRowContext(ctx, `
		INSERT INTO voice_call_archives (id, site_id, intake_session_id, audio_mode, status, expected_turn_ids)
		VALUES ($1, $2, $3, $4, 'ACTIVE', '[]'::jsonb)
		RETURNING created_at`, callID, session.SiteID, session.SessionID, audioMode).Scan(&startedAt); err != nil {
		return CallView{}, err
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// LoadCall reads one archive inside the calling scope.
func (s *Store) LoadCall(ctx context.Context, siteID, callID, callerSessionID, staffScope string) (CallView, error) {
	return s.callView(ctx, siteID, callID, callerSessionID, staffScope)
}

func (s *Store) callView(ctx context.Context, siteID, callID, callerSessionID, staffScope string) (CallView, error) {
	var (
		view      CallView
		sessionID string
		draftID   sql.NullString
		endedAt   sql.NullTime
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, audio_mode, status, intake_session_id, draft_id, created_at, ended_at
		FROM voice_call_archives WHERE id = $1 AND site_id = $2`, callID, siteID).
		Scan(&view.CallID, &view.AudioMode, &view.Status, &sessionID, &draftID, &view.StartedAt, &endedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return view, ErrNotFound
	}
	if err != nil {
		return view, err
	}
	allowed := (callerSessionID != "" && callerSessionID == sessionID) || staffScope != ""
	if !allowed {
		return view, ErrNotFound
	}
	if draftID.Valid {
		view.DraftID = draftID.String
	}
	if endedAt.Valid {
		value := endedAt.Time
		view.EndedAt = &value
	}

	segments, err := s.callSegments(ctx, siteID, callID)
	if err != nil {
		return view, err
	}
	view.Segments = segments

	expected := call.DefaultExpected
	if raw := s.expectedTurns(ctx, callID); len(raw) > 0 {
		expected = len(raw)
	}
	coverageInput := make([]call.Segment, 0, len(segments))
	for _, segment := range segments {
		coverageInput = append(coverageInput, call.Segment{
			Speaker: segment.Speaker, Status: segment.Status, ByteLength: segment.ByteLength, Text: segment.Text,
		})
	}
	if view.Status == CallEnded {
		view.Coverage = call.ComputeCoverage(view.AudioMode, expected, coverageInput)
	} else {
		view.Coverage = call.ComputeCoverage(view.AudioMode, expected, coverageInput)
		view.Coverage.Notice = "The call is still open: " + view.Coverage.Notice
	}
	// End call grants save intent; General Desk still needs its recap confirmation, which the draft owns.
	view.SaveIntent = view.Status == CallEnded
	view.RequiresConfirm = false
	view.Notice = "Serving the stored bytes proves storage, not that a person heard them."
	return view, nil
}

func (s *Store) expectedTurns(ctx context.Context, callID string) []string {
	var raw []byte
	if err := s.db.QueryRowContext(ctx, `SELECT expected_turn_ids FROM voice_call_archives WHERE id = $1`, callID).Scan(&raw); err != nil {
		return nil
	}
	var ids []string
	if err := json.Unmarshal(raw, &ids); err != nil {
		return nil
	}
	return ids
}

func (s *Store) callSegments(ctx context.Context, siteID, callID string) ([]CallSegmentView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sequence, speaker, text, language_code, offset_ms, duration_ms, status, playback_state,
		       played_ms, byte_length, media_type, provider, model, legal_hold, COALESCE(storage_key::text, ''), created_at
		FROM voice_call_segments WHERE call_id = $1 AND site_id = $2 ORDER BY sequence`, callID, siteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CallSegmentView
	for rows.Next() {
		var (
			segment    CallSegmentView
			storageKey string
		)
		if err := rows.Scan(&segment.SegmentID, &segment.Sequence, &segment.Speaker, &segment.Text, &segment.LanguageCode,
			&segment.OffsetMs, &segment.DurationMs, &segment.Status, &segment.PlaybackState, &segment.PlayedMs,
			&segment.ByteLength, &segment.MediaType, &segment.Provider, &segment.Model, &segment.LegalHold,
			&storageKey, &segment.CreatedAt); err != nil {
			return nil, err
		}
		segment.HasBytes = storageKey != "" && s.mediaStore().Exists(storageKey)
		out = append(out, segment)
	}
	return out, rows.Err()
}

// CallerTurnInput is one captured caller turn.
type CallerTurnInput struct {
	TurnID     string // stable client identity, so a retry updates the same segment
	Text       string
	MediaType  string
	DurationMs int
	OffsetMs   int
	Language   string
	Bytes      []byte // empty when the browser could not capture audio: the turn stays text only
}

// AppendCallerTurn stores one caller turn: its original bytes when they exist, and the reviewed words always.
func (s *Store) AppendCallerTurn(ctx context.Context, session CallerSession, callID string, in CallerTurnInput) (CallView, error) {
	if !isUUIDValue(in.TurnID) {
		return CallView{}, fmt.Errorf("a turn id in UUID form is required")
	}
	owner, err := s.callOwner(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	if owner != session.SessionID {
		return CallView{}, ErrNotFound
	}

	status := SegmentTextOnly
	storageKey := ""
	var hash []byte
	byteLength := 0
	mediaType := in.MediaType
	if len(in.Bytes) > 0 {
		if !media.AudioTypes[in.MediaType] {
			return CallView{}, fmt.Errorf("%w: %s", media.ErrUnsupportedType, in.MediaType)
		}
		if sniffed := media.SniffType(in.Bytes); sniffed != in.MediaType {
			return CallView{}, fmt.Errorf("%w: declared %s but the bytes look like %s", media.ErrInvalidMedia, in.MediaType, sniffedLabel(sniffed))
		}
		key, err := media.NewKey()
		if err != nil {
			return CallView{}, err
		}
		result, err := s.mediaStore().Put(key, bytes.NewReader(in.Bytes), media.MaxAudioBytes)
		if err != nil {
			return CallView{}, err
		}
		storageKey = key
		hash = result.SHA256
		byteLength = int(result.ByteLength)
		status = SegmentAvailable
	}

	duration := in.DurationMs
	if mediaType == "audio/wav" && len(in.Bytes) > 0 {
		if parsed, ok := media.WAVDurationMs(in.Bytes); ok {
			duration = parsed
		}
	}
	if duration <= 0 {
		duration = 1000
	}
	if duration > media.MaxDurationMs {
		duration = media.MaxDurationMs
	}

	// A retry with the same turn id updates the existing segment instead of appending a duplicate.
	var sequence int
	err = s.db.QueryRowContext(ctx, `
		SELECT sequence FROM voice_call_segments WHERE call_id = $1 AND id = $2`, callID, in.TurnID).Scan(&sequence)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := s.db.QueryRowContext(ctx, `
			SELECT COALESCE(max(sequence), 0) + 1 FROM voice_call_segments WHERE call_id = $1`, callID).Scan(&sequence); err != nil {
			return CallView{}, err
		}
		if sequence > call.MaxSegments {
			return CallView{}, fmt.Errorf("%w: this call reached its segment limit", ErrConflict)
		}
		if _, err := s.db.ExecContext(ctx, `
			INSERT INTO voice_call_segments (id, call_id, site_id, sequence, speaker, text, language_code, offset_ms,
				duration_ms, storage_key, sha256, media_type, byte_length, provider, model, status)
			VALUES ($1, $2, $3, $4, 'CALLER', $5, $6, $7, $8, NULLIF($9, '')::uuid, $10, $11, $12, 'BROWSER', '', $13)`,
			in.TurnID, callID, session.SiteID, sequence, in.Text, in.Language, in.OffsetMs, duration,
			storageKey, hash, mediaType, byteLength, status); err != nil {
			return CallView{}, err
		}
	case err != nil:
		return CallView{}, err
	default:
		if _, err := s.db.ExecContext(ctx, `
			UPDATE voice_call_segments SET text = $3, duration_ms = $4, status = $5, media_type = $6, byte_length = $7,
				storage_key = COALESCE(NULLIF($8, '')::uuid, storage_key), sha256 = COALESCE($9, sha256)
			WHERE call_id = $1 AND id = $2`,
			callID, in.TurnID, in.Text, duration, status, mediaType, byteLength, storageKey, hash); err != nil {
			return CallView{}, err
		}
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// AppendAssistantTurn stores one assistant turn. Without a configured synthesizer there are no original
// bytes, so the turn is honestly TEXT_ONLY; with bytes it is the exact audio that was served.
func (s *Store) AppendAssistantTurn(ctx context.Context, session CallerSession, callID, turnID, text string, audio []byte, mediaType, providerName, modelName string) (CallView, error) {
	if !isUUIDValue(turnID) {
		return CallView{}, fmt.Errorf("a turn id in UUID form is required")
	}
	owner, err := s.callOwner(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	if owner != session.SessionID {
		return CallView{}, ErrNotFound
	}

	status := SegmentTextOnly
	storageKey := ""
	var hash []byte
	byteLength := 0
	storedType := ""
	if len(audio) > 0 {
		if !media.AudioTypes[mediaType] || media.SniffType(audio) != mediaType {
			return CallView{}, fmt.Errorf("%w: assistant audio must be a supported container matching its bytes", media.ErrInvalidMedia)
		}
		key, err := media.NewKey()
		if err != nil {
			return CallView{}, err
		}
		result, err := s.mediaStore().Put(key, bytes.NewReader(audio), media.MaxAudioBytes)
		if err != nil {
			return CallView{}, err
		}
		storageKey = key
		hash = result.SHA256
		byteLength = int(result.ByteLength)
		status = SegmentAvailable
		storedType = mediaType
	}

	duration := 1000
	if storedType == "audio/wav" {
		if parsed, ok := media.WAVDurationMs(audio); ok {
			duration = parsed
		}
	}

	var sequence int
	err = s.db.QueryRowContext(ctx, `
		SELECT sequence FROM voice_call_segments WHERE call_id = $1 AND id = $2`, callID, turnID).Scan(&sequence)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if err := s.db.QueryRowContext(ctx, `
			SELECT COALESCE(max(sequence), 0) + 1 FROM voice_call_segments WHERE call_id = $1`, callID).Scan(&sequence); err != nil {
			return CallView{}, err
		}
		if _, err := s.db.ExecContext(ctx, `
			INSERT INTO voice_call_segments (id, call_id, site_id, sequence, speaker, text, language_code, offset_ms,
				duration_ms, storage_key, sha256, media_type, byte_length, provider, model, status)
			VALUES ($1, $2, $3, $4, 'ASSISTANT', $5, '', 0, $6, NULLIF($7, '')::uuid, $8, $9, $10, $11, $12, $13)`,
			turnID, callID, session.SiteID, sequence, text, duration, storageKey, hash, storedType, byteLength, providerName, modelName, status); err != nil {
			return CallView{}, err
		}
	case err != nil:
		return CallView{}, err
	default:
		if _, err := s.db.ExecContext(ctx, `
			UPDATE voice_call_segments SET text = $3, status = $4, media_type = $5, byte_length = $6,
				storage_key = COALESCE(NULLIF($7, '')::uuid, storage_key), sha256 = COALESCE($8, sha256),
				provider = $9, model = $10
			WHERE call_id = $1 AND id = $2`,
			callID, turnID, text, status, storedType, byteLength, storageKey, hash, providerName, modelName); err != nil {
			return CallView{}, err
		}
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// RecordCallPlayback stores a delivered-playback decision separately from audibility.
func (s *Store) RecordCallPlayback(ctx context.Context, session CallerSession, callID, turnID, state string, playedMs int) (CallView, error) {
	switch state {
	case "STARTED", "COMPLETED", "INTERRUPTED", "FAILED", "NOT_REPORTED":
	default:
		return CallView{}, fmt.Errorf("playback_state must be one of STARTED, COMPLETED, INTERRUPTED, FAILED, NOT_REPORTED")
	}
	owner, err := s.callOwner(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	if owner != session.SessionID {
		return CallView{}, ErrNotFound
	}
	result, err := s.db.ExecContext(ctx, `
		UPDATE voice_call_segments SET playback_state = $3, played_ms = GREATEST(0, LEAST($4, 300000))
		WHERE call_id = $1 AND id = $2`, callID, turnID, state, playedMs)
	if err != nil {
		return CallView{}, err
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return CallView{}, ErrNotFound
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// ReadCallSegmentBytes authorises one segment read: the owning caller session, or the desk scope.
func (s *Store) ReadCallSegmentBytes(ctx context.Context, siteID, callID, segmentID, callerSessionID, staffScope string) ([]byte, string, error) {
	var (
		storageKey string
		mediaType  string
		sessionID  string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(v.storage_key::text, ''), v.media_type, a.intake_session_id
		FROM voice_call_segments v
		JOIN voice_call_archives a ON a.id = v.call_id
		WHERE v.id = $1 AND v.call_id = $2 AND v.site_id = $3`, segmentID, callID, siteID).
		Scan(&storageKey, &mediaType, &sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	allowed := (callerSessionID != "" && callerSessionID == sessionID) || staffScope != ""
	if !allowed || storageKey == "" {
		return nil, "", ErrNotFound
	}
	reader, err := s.mediaStore().Open(storageKey)
	if err != nil {
		return nil, "", fmt.Errorf("%w: the stored segment is unavailable", ErrNotFound)
	}
	defer reader.Close()
	payload, err := io.ReadAll(reader)
	if err != nil {
		return nil, "", err
	}
	return payload, mediaType, nil
}

// BindCallToDraft associates the archive with the draft the turn words feed, so commit can link them.
func (s *Store) BindCallToDraft(ctx context.Context, session CallerSession, callID, draftID string) (CallView, error) {
	owner, err := s.callOwner(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	if owner != session.SessionID {
		return CallView{}, ErrNotFound
	}
	if _, err := s.db.ExecContext(ctx, `
		UPDATE voice_call_archives SET draft_id = $2 WHERE id = $1 AND site_id = $3`, callID, draftID, session.SiteID); err != nil {
		return CallView{}, err
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// EndCall finalises the archive, records the expected caller turns and reports honest coverage.
func (s *Store) EndCall(ctx context.Context, session CallerSession, callID string, expectedTurns int) (CallView, error) {
	owner, err := s.callOwner(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	if owner != session.SessionID {
		return CallView{}, ErrNotFound
	}

	recorded, err := s.callSegments(ctx, session.SiteID, callID)
	if err != nil {
		return CallView{}, err
	}
	callerTurns := 0
	ids := make([]string, 0, len(recorded))
	for _, segment := range recorded {
		if segment.Speaker == "CALLER" {
			callerTurns++
		}
		ids = append(ids, segment.SegmentID)
	}
	if expectedTurns <= 0 {
		expectedTurns = callerTurns
	}
	// The manifest is what the controller believed it produced: a caller turn that never arrived is
	// reported as missing rather than silently dropped.
	manifest := make([]string, 0, expectedTurns)
	for index := 0; index < expectedTurns; index++ {
		if index < len(ids) {
			manifest = append(manifest, ids[index])
			continue
		}
		manifest = append(manifest, fmt.Sprintf("missing-%d", index+1))
	}
	encoded, _ := json.Marshal(manifest)

	if _, err := s.db.ExecContext(ctx, `
		UPDATE voice_call_archives SET status = $2, ended_at = NOW(), expected_turn_ids = $3::jsonb
		WHERE id = $1`, callID, CallEnded, string(encoded)); err != nil {
		return CallView{}, err
	}
	return s.callView(ctx, session.SiteID, callID, session.SessionID, "")
}

// CallRecap is the two-speaker recap plus its honest coverage, for the caller and the desk.
type CallRecap struct {
	CallID   string           `json:"call_id"`
	Lines    []call.RecapLine `json:"lines"`
	Coverage call.Coverage    `json:"coverage"`
	Text     string           `json:"text"`
}

// Recap builds the recap from persisted segments only.
func (s *Store) Recap(ctx context.Context, siteID, callID, callerSessionID, staffScope string) (CallRecap, error) {
	view, err := s.callView(ctx, siteID, callID, callerSessionID, staffScope)
	if err != nil {
		return CallRecap{}, err
	}
	segments := make([]call.Segment, 0, len(view.Segments))
	for _, segment := range view.Segments {
		segments = append(segments, call.Segment{
			Speaker: segment.Speaker, Status: segment.Status, ByteLength: segment.ByteLength, Text: segment.Text,
		})
	}
	lines := call.BuildRecap(segments)
	text := ""
	for _, line := range lines {
		who := "Caller"
		if line.Speaker == "ASSISTANT" {
			who = "Assistant"
		}
		text += fmt.Sprintf("%s: %s\n", who, line.Text)
	}
	return CallRecap{CallID: callID, Lines: lines, Coverage: view.Coverage, Text: text}, nil
}

// StaffCallArchive lists the archives of one committed request for the desk review.
func (s *Store) StaffCallArchive(ctx context.Context, siteID, reference string) ([]CallView, error) {
	ticketID, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id FROM voice_call_archives a
		JOIN tickets k ON k.source_draft_id = a.draft_id
		WHERE k.id = $1 AND k.site_id = $2
		ORDER BY a.created_at`, ticketID, siteID)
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

	out := make([]CallView, 0, len(ids))
	for _, id := range ids {
		view, err := s.callView(ctx, siteID, id, "", "staff")
		if err != nil {
			return nil, err
		}
		out = append(out, view)
	}
	return out, nil
}

// StaffCallSegmentBytes authorises one desk read of a segment that belongs to the referenced request.
func (s *Store) StaffCallSegmentBytes(ctx context.Context, siteID, reference, callID, segmentID string) ([]byte, string, error) {
	ticketID, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return nil, "", err
	}
	// The segment must belong to an archive that this request's source draft owns.
	var linked bool
	if err := s.db.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM voice_call_archives a
			JOIN tickets k ON k.source_draft_id = a.draft_id AND k.site_id = a.site_id
			WHERE k.id = $1 AND a.id = $2 AND a.site_id = $3
		)`, ticketID, callID, siteID).Scan(&linked); err != nil {
		return nil, "", err
	}
	if !linked {
		return nil, "", ErrNotFound
	}
	return s.ReadCallSegmentBytes(ctx, siteID, callID, segmentID, "", "staff")
}

func (s *Store) callOwner(ctx context.Context, siteID, callID string) (string, error) {
	var sessionID string
	err := s.db.QueryRowContext(ctx, `
		SELECT intake_session_id FROM voice_call_archives WHERE id = $1 AND site_id = $2`, callID, siteID).Scan(&sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return sessionID, err
}

func nullIfEmptyValue(value string) any {
	if value == "" {
		return nil
	}
	return value
}
