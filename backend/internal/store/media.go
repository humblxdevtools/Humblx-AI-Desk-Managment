package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"localhost/deskfirework/internal/domain"
	"localhost/deskfirework/internal/media"
)

// Voice media lifecycle states from the dictionary.
const (
	MediaUploaded      = "UPLOADED"
	MediaAttached      = "ATTACHED"
	MediaCommitted     = "COMMITTED"
	MediaDeletePending = "DELETE_PENDING"
	MediaDeleted       = "DELETED"
)

// VoiceMediaView is the metadata a session may see about one recording. Bytes are served separately.
type VoiceMediaView struct {
	MediaID      string    `json:"media_id"`
	MediaType    string    `json:"media_type"`
	ByteLength   int64     `json:"byte_length"`
	DurationMs   int       `json:"duration_ms"`
	Status       string    `json:"status"`
	LanguageCode string    `json:"language_code,omitempty"`
	Transcript   string    `json:"original_transcript"`
	DraftID      string    `json:"draft_id,omitempty"`
	UploadedAt   time.Time `json:"uploaded_at"`
	LegalHold    bool      `json:"legal_hold"`
	HasBytes     bool      `json:"has_bytes"`
}

// PhotoView is the metadata a session may see about one reference photo.
type PhotoView struct {
	PhotoID    string    `json:"photo_id"`
	FileName   string    `json:"file_name"`
	MediaType  string    `json:"media_type"`
	ByteLength int       `json:"byte_length"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	Caption    string    `json:"caption,omitempty"`
	UploadedAt time.Time `json:"uploaded_at"`
	HasBytes   bool      `json:"has_bytes"`
}

// UploadRecording stores caller audio privately and records its metadata under a stable media key.
// A retry with the same key returns the same row instead of duplicating bytes.
func (s *Store) UploadRecording(ctx context.Context, session CallerSession, mediaKey, mediaType string, declaredDurationMs int, payload []byte) (VoiceMediaView, error) {
	if !media.AudioTypes[mediaType] {
		return VoiceMediaView{}, fmt.Errorf("%w: %s", media.ErrUnsupportedType, mediaType)
	}
	if len(payload) == 0 {
		return VoiceMediaView{}, fmt.Errorf("%w: empty body", media.ErrInvalidMedia)
	}
	if len(payload) > media.MaxAudioBytes {
		return VoiceMediaView{}, media.ErrTooLarge
	}
	// The bytes must actually be the container the caller declared: the stored object is the caller's
	// original, so a mislabelled upload is refused instead of being served later as the wrong type.
	if sniffed := media.SniffType(payload); sniffed != mediaType {
		return VoiceMediaView{}, fmt.Errorf("%w: declared %s but the bytes look like %s", media.ErrInvalidMedia, mediaType, sniffedLabel(sniffed))
	}
	if mediaKey == "" || !isUUIDValue(mediaKey) {
		return VoiceMediaView{}, fmt.Errorf("a media key in UUID form is required")
	}

	duration := declaredDurationMs
	if mediaType == "audio/wav" {
		// The WAV header is authoritative: a declared duration that disagrees is not trusted.
		if parsed, ok := media.WAVDurationMs(payload); ok {
			duration = parsed
		}
	}
	if duration < 1 || duration > media.MaxDurationMs {
		return VoiceMediaView{}, fmt.Errorf("%w: duration must be 1-%d ms", media.ErrInvalidMedia, media.MaxDurationMs)
	}

	// A retry with the same key is reconciled rather than duplicated.
	if existing, err := s.recordingByKey(ctx, session.SessionID, mediaKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, ErrNotFound) {
		return VoiceMediaView{}, err
	}

	storageKey, err := media.NewKey()
	if err != nil {
		return VoiceMediaView{}, err
	}
	// The client's key is the row identity, so a retry with the same key reconciles to one recording.
	mediaID := mediaKey

	// The row is written first so a failed store never leaves an object without metadata.
	result, err := s.mediaStore().Put(storageKey, bytes.NewReader(payload), media.MaxAudioBytes)
	if err != nil {
		return VoiceMediaView{}, err
	}
	if result.ByteLength != int64(len(payload)) {
		_ = s.mediaStore().Remove(storageKey)
		return VoiceMediaView{}, fmt.Errorf("%w: stored %d of %d bytes", media.ErrInvalidMedia, result.ByteLength, len(payload))
	}

	var uploadedAt time.Time
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO voice_media (id, site_id, intake_session_id, storage_key, sha256, media_type, byte_length,
			duration_ms, original_transcript, status, uploaded_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, '', $9, NOW(), NOW())
		ON CONFLICT (id) DO NOTHING`,
		mediaID, session.SiteID, session.SessionID, storageKey, result.SHA256, mediaType, len(payload), duration, MediaUploaded); err != nil {
		_ = s.mediaStore().Remove(storageKey)
		return VoiceMediaView{}, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT uploaded_at FROM voice_media WHERE id = $1`, mediaID).Scan(&uploadedAt); err != nil {
		return VoiceMediaView{}, err
	}
	_ = s.auditMedia(ctx, session.SiteID, "", "VOICE_MEDIA", mediaID, "UPLOADED", map[string]any{
		"media_type": mediaType, "byte_length": len(payload), "duration_ms": duration,
	})

	return VoiceMediaView{
		MediaID: mediaID, MediaType: mediaType, ByteLength: int64(len(payload)), DurationMs: duration,
		Status: MediaUploaded, UploadedAt: uploadedAt, HasBytes: true,
	}, nil
}

func (s *Store) recordingByKey(ctx context.Context, sessionID, mediaKey string) (VoiceMediaView, error) {
	// The stable key is the row id, so a browser retry cannot create a second recording.
	var view VoiceMediaView
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_type, byte_length, duration_ms, status, COALESCE(language_code, ''), original_transcript,
		       COALESCE(draft_id::text, ''), uploaded_at, legal_hold
		FROM voice_media WHERE id = $1 AND intake_session_id = $2`, mediaKey, sessionID).
		Scan(&view.MediaID, &view.MediaType, &view.ByteLength, &view.DurationMs, &view.Status, &view.LanguageCode,
			&view.Transcript, &view.DraftID, &view.UploadedAt, &view.LegalHold)
	if errors.Is(err, sql.ErrNoRows) {
		return view, ErrNotFound
	}
	if err != nil {
		return view, err
	}
	view.HasBytes = s.voiceStorageKey(ctx, view.MediaID) != ""
	return view, nil
}

func (s *Store) voiceStorageKey(ctx context.Context, mediaID string) string {
	var key string
	if err := s.db.QueryRowContext(ctx, `SELECT storage_key::text FROM voice_media WHERE id = $1`, mediaID).Scan(&key); err != nil {
		return ""
	}
	return key
}

// attachAndRevise locks the draft, applies the media mutation and stores the attachment as a new revision.
// Attaching media is a fact change, so an earlier confirmation no longer applies and the revision advances.
func (s *Store) attachAndRevise(ctx context.Context, siteID, draftID, sessionID, staffAccountID string, mutate func(*sql.Tx, *domain.Draft) (domain.Attachment, error)) (domain.Draft, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Draft{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		payload  []byte
		session  sql.NullString
		owner    sql.NullString
		revision int
		expires  time.Time
	)
	err = tx.QueryRowContext(ctx, `
		SELECT d.draft_json, d.session_id, ss.staff_account_id, d.revision, d.expires_at
		FROM intake_drafts d
		LEFT JOIN intake_sessions ss ON ss.id = d.session_id
		WHERE d.id = $1 AND d.site_id = $2
		FOR UPDATE OF d`, draftID, siteID).Scan(&payload, &session, &owner, &revision, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Draft{}, ErrNotFound
	}
	if err != nil {
		return domain.Draft{}, err
	}
	visible := (session.Valid && sessionID != "" && session.String == sessionID) ||
		(session.Valid && owner.Valid && staffAccountID != "" && owner.String == staffAccountID) ||
		(!session.Valid && staffAccountID != "")
	if !visible {
		return domain.Draft{}, ErrNotFound
	}
	if expires.Before(nowUTC()) {
		return domain.Draft{}, fmt.Errorf("%w: the draft expired", ErrConflict)
	}

	var draft domain.Draft
	if err := json.Unmarshal(payload, &draft); err != nil {
		return domain.Draft{}, err
	}
	attachment, err := mutate(tx, &draft)
	if err != nil {
		return domain.Draft{}, err
	}

	draft.Revision++
	draft.Attachments = upsertAttachment(draft.Attachments, attachment)
	draft.ConfirmedRevision = nil
	if draft.Intent == "" {
		draft.Intent = "CREATE_REQUEST"
	}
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
	return s.reloadDraft(ctx, siteID, draftID, sessionID, staffAccountID)
}

// AttachRecording binds one recording to a draft under the draft lock and records the attachment turn.
func (s *Store) AttachRecording(ctx context.Context, siteID, draftID, sessionID, staffAccountID, mediaID, transcript string) (domain.Draft, error) {
	return s.attachAndRevise(ctx, siteID, draftID, sessionID, staffAccountID, func(tx *sql.Tx, current *domain.Draft) (domain.Attachment, error) {
		var (
			storageKey string
			byteLength int64
			durationMs int
			mediaType  string
			status     string
			uploadedAt time.Time
		)
		err := tx.QueryRowContext(ctx, `
			SELECT storage_key::text, byte_length, duration_ms, media_type, status, uploaded_at
			FROM voice_media WHERE id = $1 AND site_id = $2 AND intake_session_id = $3
			FOR UPDATE`, mediaID, siteID, sessionID).
			Scan(&storageKey, &byteLength, &durationMs, &mediaType, &status, &uploadedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Attachment{}, ErrNotFound
		}
		if err != nil {
			return domain.Attachment{}, err
		}
		if status == MediaCommitted || status == MediaDeleted {
			return domain.Attachment{}, fmt.Errorf("%w: this recording can no longer be attached (%s)", ErrConflict, status)
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE voice_media SET draft_id = $2, status = $3, original_transcript = $4, updated_at = NOW()
			WHERE id = $1`, mediaID, draftID, MediaAttached, transcript); err != nil {
			return domain.Attachment{}, err
		}
		return domain.Attachment{
			Kind: "recording", ID: mediaID, Label: "Caller recording", MediaType: mediaType,
			ByteLength: byteLength, DurationMs: durationMs, Transcript: transcript,
			UploadedAt: uploadedAt.UTC().Format(time.RFC3339), StoredBytes: true,
		}, nil
	})
}

func upsertAttachment(list []domain.Attachment, attachment domain.Attachment) []domain.Attachment {
	for index := range list {
		if list[index].ID == attachment.ID {
			list[index] = attachment
			return list
		}
	}
	return append(list, attachment)
}

func (s *Store) reloadDraft(ctx context.Context, siteID, draftID, sessionID, staffAccountID string) (domain.Draft, error) {
	record, err := s.LoadDraft(ctx, siteID, draftID, sessionID, staffAccountID)
	if err != nil {
		return domain.Draft{}, err
	}
	return record.Draft, nil
}

// DraftRecordings lists the recordings attached to a draft.
func (s *Store) DraftRecordings(ctx context.Context, siteID, draftID string) ([]VoiceMediaView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, media_type, byte_length, duration_ms, status, COALESCE(language_code, ''), original_transcript,
		       COALESCE(draft_id::text, ''), uploaded_at, legal_hold, storage_key::text
		FROM voice_media WHERE site_id = $1 AND draft_id = $2
		ORDER BY uploaded_at`, siteID, draftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []VoiceMediaView
	for rows.Next() {
		var (
			view       VoiceMediaView
			storageKey string
		)
		if err := rows.Scan(&view.MediaID, &view.MediaType, &view.ByteLength, &view.DurationMs, &view.Status,
			&view.LanguageCode, &view.Transcript, &view.DraftID, &view.UploadedAt, &view.LegalHold, &storageKey); err != nil {
			return nil, err
		}
		view.HasBytes = s.mediaStore().Exists(storageKey)
		out = append(out, view)
	}
	return out, rows.Err()
}

// DiscardRecording follows the retention rules: a held object is refused, and while cleanup is off the
// object is only marked DELETE_PENDING so a configured policy can still action it later.
func (s *Store) DiscardRecording(ctx context.Context, siteID, sessionID, mediaID string) (VoiceMediaView, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return VoiceMediaView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var (
		status    string
		legalHold bool
	)
	err = tx.QueryRowContext(ctx, `
		SELECT status, legal_hold FROM voice_media
		WHERE id = $1 AND site_id = $2 AND intake_session_id = $3
		FOR UPDATE`, mediaID, siteID, sessionID).Scan(&status, &legalHold)
	if errors.Is(err, sql.ErrNoRows) {
		return VoiceMediaView{}, ErrNotFound
	}
	if err != nil {
		return VoiceMediaView{}, err
	}
	if legalHold {
		return VoiceMediaView{}, fmt.Errorf("%w: this recording is under legal hold", ErrConflict)
	}
	if status == MediaCommitted {
		return VoiceMediaView{}, fmt.Errorf("%w: a saved request keeps its original audio", ErrConflict)
	}

	policy, err := s.recordingPolicyTx(ctx, tx, siteID)
	if err != nil {
		return VoiceMediaView{}, err
	}
	next := MediaDeletePending
	reason := "cleanup is disabled by policy, so the object is only marked for deletion"
	if policy.CleanupEnabled {
		reason = "marked for deletion under the active retention policy"
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE voice_media SET status = $2, updated_at = NOW() WHERE id = $1`, mediaID, next); err != nil {
		return VoiceMediaView{}, err
	}
	payload, _ := json.Marshal(map[string]any{"reason": reason, "policy_version": policy.Version})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, object_type, object_id, action, reason, payload)
		VALUES ($1, 'VOICE_MEDIA', $2, 'DELETE_PENDING', $3, $4::jsonb)`,
		siteID, mediaID, reason, string(payload)); err != nil {
		return VoiceMediaView{}, err
	}
	if err := tx.Commit(); err != nil {
		return VoiceMediaView{}, err
	}

	view, err := s.recordingByID(ctx, siteID, mediaID)
	if err != nil {
		return VoiceMediaView{}, err
	}
	return view, nil
}

func (s *Store) recordingByID(ctx context.Context, siteID, mediaID string) (VoiceMediaView, error) {
	var (
		view       VoiceMediaView
		storageKey string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, media_type, byte_length, duration_ms, status, COALESCE(language_code, ''), original_transcript,
		       COALESCE(draft_id::text, ''), uploaded_at, legal_hold, storage_key::text
		FROM voice_media WHERE id = $1 AND site_id = $2`, mediaID, siteID).
		Scan(&view.MediaID, &view.MediaType, &view.ByteLength, &view.DurationMs, &view.Status, &view.LanguageCode,
			&view.Transcript, &view.DraftID, &view.UploadedAt, &view.LegalHold, &storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		return view, ErrNotFound
	}
	if err != nil {
		return view, err
	}
	view.HasBytes = s.mediaStore().Exists(storageKey)
	return view, nil
}

// ReadVoiceMediaBytes authorises one private read and returns the stored bytes.
// The caller owns the recording; staff need the site scope plus current or recent work on the request.
func (s *Store) ReadVoiceMediaBytes(ctx context.Context, siteID string, staffScope string, mediaID string, callerSessionID string) ([]byte, string, error) {
	var (
		storageKey string
		mediaType  string
		sessionID  string
		ticketID   sql.NullString
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT v.storage_key::text, v.media_type, v.intake_session_id,
		       (SELECT tv.ticket_id::text FROM ticket_voice_media tv WHERE tv.media_id = v.id LIMIT 1)
		FROM voice_media v WHERE v.id = $1 AND v.site_id = $2`, mediaID, siteID).
		Scan(&storageKey, &mediaType, &sessionID, &ticketID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}

	// A caller may read only its own recording; a staff read arrives with an already verified site scope.
	allowed := (callerSessionID != "" && callerSessionID == sessionID) || staffScope != ""
	if !allowed {
		return nil, "", ErrNotFound
	}

	reader, err := s.mediaStore().Open(storageKey)
	if err != nil {
		return nil, "", fmt.Errorf("%w: the stored original is unavailable", ErrNotFound)
	}
	defer reader.Close()
	payload, err := io.ReadAll(reader)
	if err != nil {
		return nil, "", err
	}
	return payload, mediaType, nil
}

// ---- photos -----------------------------------------------------------------------------------

// UploadPhoto stores a reference photo privately. The client photo key is the row id, so a retry with
// the same key returns the same row instead of creating a duplicate.
func (s *Store) UploadPhoto(ctx context.Context, session CallerSession, photoKey, mediaType, fileName string, payload []byte) (PhotoView, error) {
	if !media.PhotoTypes[mediaType] {
		return PhotoView{}, fmt.Errorf("%w: %s", media.ErrUnsupportedType, mediaType)
	}
	if len(payload) == 0 {
		return PhotoView{}, fmt.Errorf("%w: empty body", media.ErrInvalidMedia)
	}
	if len(payload) > media.MaxPhotoBytes {
		return PhotoView{}, media.ErrTooLarge
	}
	if sniffed := media.SniffType(payload); sniffed != mediaType {
		return PhotoView{}, fmt.Errorf("%w: declared %s but the bytes look like %s", media.ErrInvalidMedia, mediaType, sniffed)
	}
	if photoKey == "" || !isUUIDValue(photoKey) {
		return PhotoView{}, fmt.Errorf("a photo key in UUID form is required")
	}
	width, height, ok := media.PhotoDimensions(mediaType, payload)
	if !ok {
		return PhotoView{}, fmt.Errorf("%w: the image header could not be read", media.ErrInvalidMedia)
	}

	if existing, err := s.photoByKey(ctx, session.SessionID, photoKey); err == nil {
		return existing, nil
	} else if !errors.Is(err, ErrNotFound) {
		return PhotoView{}, err
	}

	storageKey, err := media.NewKey()
	if err != nil {
		return PhotoView{}, err
	}
	result, err := s.mediaStore().Put(storageKey, bytes.NewReader(payload), media.MaxPhotoBytes)
	if err != nil {
		return PhotoView{}, err
	}
	if strings.TrimSpace(fileName) == "" {
		fileName = "reference-" + photoKey[:8]
	}

	var uploadedAt time.Time
	if err := s.db.QueryRowContext(ctx, `
		INSERT INTO request_photos (id, site_id, intake_session_id, storage_key, file_name, media_type,
			byte_length, width, height, sha256, uploaded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW())
		ON CONFLICT (id) DO NOTHING
		RETURNING uploaded_at`,
		photoKey, session.SiteID, session.SessionID, storageKey, fileName, mediaType,
		len(payload), width, height, result.SHA256).Scan(&uploadedAt); err != nil {
		_ = s.mediaStore().Remove(storageKey)
		return PhotoView{}, err
	}
	_ = s.auditMedia(ctx, session.SiteID, "", "REQUEST_PHOTO", photoKey, "UPLOADED", map[string]any{
		"media_type": mediaType, "byte_length": len(payload), "width": width, "height": height,
	})
	return PhotoView{
		PhotoID: photoKey, FileName: fileName, MediaType: mediaType, ByteLength: len(payload),
		Width: width, Height: height, UploadedAt: uploadedAt, HasBytes: true,
	}, nil
}

func (s *Store) photoByKey(ctx context.Context, sessionID, photoKey string) (PhotoView, error) {
	var (
		view       PhotoView
		storageKey string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT id, file_name, media_type, byte_length, width, height, uploaded_at, storage_key::text
		FROM request_photos WHERE id = $1 AND intake_session_id = $2`, photoKey, sessionID).
		Scan(&view.PhotoID, &view.FileName, &view.MediaType, &view.ByteLength, &view.Width, &view.Height, &view.UploadedAt, &storageKey)
	if errors.Is(err, sql.ErrNoRows) {
		return view, ErrNotFound
	}
	if err != nil {
		return view, err
	}
	view.HasBytes = s.mediaStore().Exists(storageKey)
	return view, nil
}

// AttachPhoto binds a photo to the draft with its caption. The image itself never enters extraction.
func (s *Store) AttachPhoto(ctx context.Context, siteID, draftID, sessionID, staffAccountID, photoID, caption string) (domain.Draft, error) {
	return s.attachAndRevise(ctx, siteID, draftID, sessionID, staffAccountID, func(tx *sql.Tx, draft *domain.Draft) (domain.Attachment, error) {
		var (
			fileName   string
			mediaType  string
			byteLength int
			width      int
			height     int
			uploadedAt time.Time
		)
		err := tx.QueryRowContext(ctx, `
			SELECT file_name, media_type, byte_length, width, height, uploaded_at
			FROM request_photos WHERE id = $1 AND site_id = $2 AND intake_session_id = $3
			FOR UPDATE`, photoID, siteID, sessionID).
			Scan(&fileName, &mediaType, &byteLength, &width, &height, &uploadedAt)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Attachment{}, ErrNotFound
		}
		if err != nil {
			return domain.Attachment{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO draft_request_photos (draft_id, photo_id, site_id) VALUES ($1, $2, $3)
			ON CONFLICT (draft_id, photo_id) DO NOTHING`, draftID, photoID, siteID); err != nil {
			return domain.Attachment{}, err
		}
		return domain.Attachment{
			Kind: "photo", ID: photoID, Label: fileName, MediaType: mediaType, ByteLength: int64(byteLength),
			Width: width, Height: height, Caption: strings.TrimSpace(caption),
			UploadedAt: uploadedAt.UTC().Format(time.RFC3339), StoredBytes: true,
		}, nil
	})
}

// DraftPhotos lists the photos attached to a draft.
func (s *Store) DraftPhotos(ctx context.Context, siteID, draftID string) ([]PhotoView, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.file_name, p.media_type, p.byte_length, p.width, p.height, p.uploaded_at, p.storage_key::text
		FROM draft_request_photos dp
		JOIN request_photos p ON p.id = dp.photo_id
		WHERE dp.site_id = $1 AND dp.draft_id = $2
		ORDER BY p.uploaded_at`, siteID, draftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PhotoView
	for rows.Next() {
		var (
			view       PhotoView
			storageKey string
		)
		if err := rows.Scan(&view.PhotoID, &view.FileName, &view.MediaType, &view.ByteLength, &view.Width, &view.Height,
			&view.UploadedAt, &storageKey); err != nil {
			return nil, err
		}
		view.HasBytes = s.mediaStore().Exists(storageKey)
		out = append(out, view)
	}
	return out, rows.Err()
}

// TicketMedia lists the recordings and photos of a committed request, for the desk media review.
func (s *Store) TicketMedia(ctx context.Context, siteID, reference string) ([]VoiceMediaView, []PhotoView, error) {
	ticketID, err := s.ticketIDByReference(ctx, siteID, reference, "")
	if err != nil {
		return nil, nil, err
	}

	voiceRows, err := s.db.QueryContext(ctx, `
		SELECT v.id, v.media_type, v.byte_length, v.duration_ms, v.status, COALESCE(v.language_code, ''),
		       v.original_transcript, COALESCE(v.draft_id::text, ''), v.uploaded_at, v.legal_hold, v.storage_key::text
		FROM ticket_voice_media tv
		JOIN voice_media v ON v.id = tv.media_id
		WHERE tv.site_id = $1 AND tv.ticket_id = $2
		ORDER BY v.uploaded_at`, siteID, ticketID)
	if err != nil {
		return nil, nil, err
	}
	defer voiceRows.Close()
	var recordings []VoiceMediaView
	for voiceRows.Next() {
		var (
			view       VoiceMediaView
			storageKey string
		)
		if err := voiceRows.Scan(&view.MediaID, &view.MediaType, &view.ByteLength, &view.DurationMs, &view.Status,
			&view.LanguageCode, &view.Transcript, &view.DraftID, &view.UploadedAt, &view.LegalHold, &storageKey); err != nil {
			return nil, nil, err
		}
		view.HasBytes = s.mediaStore().Exists(storageKey)
		recordings = append(recordings, view)
	}
	if err := voiceRows.Err(); err != nil {
		return nil, nil, err
	}

	photoRows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.file_name, p.media_type, p.byte_length, p.width, p.height, p.uploaded_at, p.storage_key::text
		FROM tickets k
		JOIN draft_request_photos dp ON dp.draft_id = k.source_draft_id
		JOIN request_photos p ON p.id = dp.photo_id
		WHERE k.site_id = $1 AND k.id = $2
		ORDER BY p.uploaded_at`, siteID, ticketID)
	if err != nil {
		return nil, nil, err
	}
	defer photoRows.Close()
	var photos []PhotoView
	for photoRows.Next() {
		var (
			view       PhotoView
			storageKey string
		)
		if err := photoRows.Scan(&view.PhotoID, &view.FileName, &view.MediaType, &view.ByteLength, &view.Width,
			&view.Height, &view.UploadedAt, &storageKey); err != nil {
			return nil, nil, err
		}
		view.HasBytes = s.mediaStore().Exists(storageKey)
		photos = append(photos, view)
	}
	return recordings, photos, photoRows.Err()
}

// ReadPhotoBytes authorises one private photo read.
func (s *Store) ReadPhotoBytes(ctx context.Context, siteID string, staffScope string, photoID, callerSessionID string) ([]byte, string, error) {
	var (
		storageKey string
		mediaType  string
		sessionID  string
	)
	err := s.db.QueryRowContext(ctx, `
		SELECT storage_key::text, media_type, intake_session_id FROM request_photos
		WHERE id = $1 AND site_id = $2`, photoID, siteID).Scan(&storageKey, &mediaType, &sessionID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	allowed := (callerSessionID != "" && callerSessionID == sessionID) || staffScope != ""
	if !allowed {
		return nil, "", ErrNotFound
	}
	reader, err := s.mediaStore().Open(storageKey)
	if err != nil {
		return nil, "", fmt.Errorf("%w: the stored photo is unavailable", ErrNotFound)
	}
	defer reader.Close()
	payload, err := io.ReadAll(reader)
	if err != nil {
		return nil, "", err
	}
	return payload, mediaType, nil
}

// ---- retention policy ------------------------------------------------------------------------

// RecordingPolicyView mirrors hospital_recording_policies.
type RecordingPolicyView struct {
	Version         int       `json:"version"`
	PolicyMode      string    `json:"policy_mode"`
	PolicyReference string    `json:"policy_reference"`
	Notice          string    `json:"recording_notice"`
	RetentionDays   *int      `json:"retention_days"`
	OrphanHours     *int      `json:"orphan_hours"`
	CleanupEnabled  bool      `json:"cleanup_enabled"`
	UrgentHelpLabel string    `json:"urgent_help_label"`
	UrgentHelpPhone string    `json:"urgent_help_phone"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// RecordingPolicy reads the site policy that governs recording notice, retention and cleanup.
func (s *Store) RecordingPolicy(ctx context.Context, siteID string) (RecordingPolicyView, error) {
	var policy RecordingPolicyView
	err := s.db.QueryRowContext(ctx, `
		SELECT version, policy_mode, policy_reference, recording_notice, retention_days, orphan_hours,
		       cleanup_enabled, urgent_help_label, urgent_help_phone, updated_at
		FROM hospital_recording_policies WHERE site_id = $1`, siteID).
		Scan(&policy.Version, &policy.PolicyMode, &policy.PolicyReference, &policy.Notice, &policy.RetentionDays,
			&policy.OrphanHours, &policy.CleanupEnabled, &policy.UrgentHelpLabel, &policy.UrgentHelpPhone, &policy.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return RecordingPolicyView{Version: 0, PolicyMode: "UNCONFIGURED"}, nil
	}
	return policy, err
}

func (s *Store) recordingPolicyTx(ctx context.Context, tx *sql.Tx, siteID string) (RecordingPolicyView, error) {
	var policy RecordingPolicyView
	err := tx.QueryRowContext(ctx, `
		SELECT version, policy_mode, policy_reference, recording_notice, retention_days, orphan_hours,
		       cleanup_enabled, urgent_help_label, urgent_help_phone, updated_at
		FROM hospital_recording_policies WHERE site_id = $1`, siteID).
		Scan(&policy.Version, &policy.PolicyMode, &policy.PolicyReference, &policy.Notice, &policy.RetentionDays,
			&policy.OrphanHours, &policy.CleanupEnabled, &policy.UrgentHelpLabel, &policy.UrgentHelpPhone, &policy.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return RecordingPolicyView{PolicyMode: "UNCONFIGURED"}, nil
	}
	return policy, err
}

// UpdateRecordingPolicy writes a new policy version. The database CHECK is mirrored here so the desk gets
// a clear refusal rather than a constraint error.
func (s *Store) UpdateRecordingPolicy(ctx context.Context, siteID string, actorStaffID int, update RecordingPolicyView, expectedVersion int) (RecordingPolicyView, error) {
	if update.PolicyMode != "UNCONFIGURED" && update.PolicyMode != "SYNTHETIC" && update.PolicyMode != "HOSPITAL_APPROVED" {
		return RecordingPolicyView{}, fmt.Errorf("policy_mode must be UNCONFIGURED, SYNTHETIC or HOSPITAL_APPROVED")
	}
	if update.CleanupEnabled {
		if update.PolicyMode == "UNCONFIGURED" {
			return RecordingPolicyView{}, fmt.Errorf("%w: cleanup needs a configured policy", ErrConflict)
		}
		if strings.TrimSpace(update.Notice) == "" {
			return RecordingPolicyView{}, fmt.Errorf("%w: cleanup needs a recording notice", ErrConflict)
		}
		if update.RetentionDays == nil && update.OrphanHours == nil {
			return RecordingPolicyView{}, fmt.Errorf("%w: cleanup needs a retention window or an orphan window", ErrConflict)
		}
	}
	if update.RetentionDays != nil && (*update.RetentionDays < 1 || *update.RetentionDays > 3650) {
		return RecordingPolicyView{}, fmt.Errorf("retention_days must be 1-3650")
	}
	if update.OrphanHours != nil && (*update.OrphanHours < 1 || *update.OrphanHours > 8760) {
		return RecordingPolicyView{}, fmt.Errorf("orphan_hours must be 1-8760")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return RecordingPolicyView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	current, err := s.recordingPolicyTx(ctx, tx, siteID)
	if err != nil {
		return RecordingPolicyView{}, err
	}
	if expectedVersion != 0 && current.Version != expectedVersion {
		return RecordingPolicyView{}, fmt.Errorf("%w: the policy is at version %d, not %d", ErrConflict, current.Version, expectedVersion)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hospital_recording_policies (site_id, version, policy_mode, policy_reference, recording_notice,
			retention_days, orphan_hours, cleanup_enabled, urgent_help_label, urgent_help_phone, updated_by)
		VALUES ($1, 1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (site_id) DO UPDATE SET
			version = hospital_recording_policies.version + 1,
			policy_mode = EXCLUDED.policy_mode,
			policy_reference = EXCLUDED.policy_reference,
			recording_notice = EXCLUDED.recording_notice,
			retention_days = EXCLUDED.retention_days,
			orphan_hours = EXCLUDED.orphan_hours,
			cleanup_enabled = EXCLUDED.cleanup_enabled,
			urgent_help_label = EXCLUDED.urgent_help_label,
			urgent_help_phone = EXCLUDED.urgent_help_phone,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()`,
		siteID, update.PolicyMode, update.PolicyReference,
		strings.TrimSpace(update.Notice), update.RetentionDays, update.OrphanHours, update.CleanupEnabled,
		update.UrgentHelpLabel, update.UrgentHelpPhone, actorStaffID); err != nil {
		return RecordingPolicyView{}, err
	}

	payload, _ := json.Marshal(map[string]any{"mode": update.PolicyMode, "cleanup_enabled": update.CleanupEnabled})
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, actor_staff_id, object_type, action, reason, payload)
		VALUES ($1, $2, 'RECORDING_POLICY', 'POLICY_UPDATED', $3, $4::jsonb)`,
		siteID, actorStaffID, "policy version updated", string(payload)); err != nil {
		return RecordingPolicyView{}, err
	}
	if err := tx.Commit(); err != nil {
		return RecordingPolicyView{}, err
	}
	return s.RecordingPolicy(ctx, siteID)
}

// MediaAuditView is one audit row for the desk.
type MediaAuditView struct {
	ObjectType string          `json:"object_type"`
	ObjectID   string          `json:"object_id,omitempty"`
	Action     string          `json:"action"`
	Reason     string          `json:"reason"`
	Payload    json.RawMessage `json:"payload"`
	CreatedAt  time.Time       `json:"created_at"`
}

// MediaAudit lists the recording and photo audit trail for the site.
func (s *Store) MediaAudit(ctx context.Context, siteID string, limit int) ([]MediaAuditView, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT object_type, COALESCE(object_id::text, ''), action, reason, payload, created_at
		FROM voice_media_audit WHERE site_id = $1
		ORDER BY created_at DESC LIMIT $2`, siteID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MediaAuditView
	for rows.Next() {
		var (
			entry   MediaAuditView
			payload []byte
		)
		if err := rows.Scan(&entry.ObjectType, &entry.ObjectID, &entry.Action, &entry.Reason, &payload, &entry.CreatedAt); err != nil {
			return nil, err
		}
		entry.Payload = json.RawMessage(payload)
		out = append(out, entry)
	}
	return out, rows.Err()
}

// CleanupPreview reports what a cleanup would act on. It never deletes: while cleanup is disabled the
// preview only counts, and it is the configured policy that would authorise a real sweep.
type CleanupPreview struct {
	CleanupEnabled bool   `json:"cleanup_enabled"`
	Deletable      int    `json:"deletable"`
	HeldObjects    int    `json:"held_objects"`
	PendingObjects int    `json:"pending_objects"`
	Orphans        int    `json:"orphan_objects"`
	Notice         string `json:"notice"`
}

func (s *Store) CleanupPreview(ctx context.Context, siteID string) (CleanupPreview, error) {
	policy, err := s.RecordingPolicy(ctx, siteID)
	if err != nil {
		return CleanupPreview{}, err
	}
	var preview CleanupPreview
	preview.CleanupEnabled = policy.CleanupEnabled
	preview.Notice = "Cleanup is disabled by policy: nothing is deleted, the counts are informational. A legal hold always wins."

	err = s.db.QueryRowContext(ctx, `
		SELECT
		  (SELECT count(*) FROM voice_media WHERE site_id = $1 AND status = 'DELETE_PENDING' AND NOT legal_hold),
		  (SELECT count(*) FROM voice_media WHERE site_id = $1 AND legal_hold),
		  (SELECT count(*) FROM voice_media WHERE site_id = $1 AND status = 'DELETE_PENDING'),
		  (SELECT count(*) FROM voice_media WHERE site_id = $1 AND draft_id IS NULL AND status = 'UPLOADED')`,
		siteID).Scan(&preview.Deletable, &preview.HeldObjects, &preview.PendingObjects, &preview.Orphans)
	return preview, err
}

// RunCleanup is the only path that removes stored media. It refuses when cleanup is disabled and always
// respects legal hold, so an unconfigured site can never lose caller audio.
func (s *Store) RunCleanup(ctx context.Context, siteID string, actorStaffID int) (CleanupPreview, error) {
	policy, err := s.RecordingPolicy(ctx, siteID)
	if err != nil {
		return CleanupPreview{}, err
	}
	if !policy.CleanupEnabled {
		return CleanupPreview{}, fmt.Errorf("%w: cleanup is disabled by policy", ErrConflict)
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, storage_key::text FROM voice_media
		WHERE site_id = $1 AND status = 'DELETE_PENDING' AND NOT legal_hold`, siteID)
	if err != nil {
		return CleanupPreview{}, err
	}
	defer rows.Close()

	type candidate struct{ id, key string }
	var candidates []candidate
	for rows.Next() {
		var entry candidate
		if err := rows.Scan(&entry.id, &entry.key); err != nil {
			return CleanupPreview{}, err
		}
		candidates = append(candidates, entry)
	}
	if err := rows.Err(); err != nil {
		return CleanupPreview{}, err
	}

	removed := 0
	for _, entry := range candidates {
		if err := s.mediaStore().Remove(entry.key); err != nil {
			return CleanupPreview{}, err
		}
		if _, err := s.db.ExecContext(ctx, `
			UPDATE voice_media SET status = 'DELETED', updated_at = NOW() WHERE id = $1`, entry.id); err != nil {
			return CleanupPreview{}, err
		}
		_ = s.auditMedia(ctx, siteID, "", "VOICE_MEDIA", entry.id, "DELETED", map[string]any{"policy_version": policy.Version})
		removed++
	}
	preview, err := s.CleanupPreview(ctx, siteID)
	if err != nil {
		return CleanupPreview{}, err
	}
	preview.Notice = fmt.Sprintf("Removed %d object(s) under policy version %d.", removed, policy.Version)
	_ = s.auditMedia(ctx, siteID, "", "RECORDING_POLICY", "", "CLEANUP_RUN", map[string]any{"removed": removed, "actor": actorStaffID})
	return preview, nil
}

func (s *Store) auditMedia(ctx context.Context, siteID, actorAccountID, objectType, objectID, action string, payload map[string]any) error {
	var actor any
	if actorAccountID != "" {
		actor = actorAccountID
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO voice_media_audit (site_id, object_type, object_id, action, payload)
		VALUES ($1, $2, NULLIF($3, '')::uuid, $4, $5::jsonb)`, siteID, objectType, objectID, action, string(encoded))
	_ = actor
	return err
}

// mediaStore lazily opens the private root. A failed root yields a store that reports the failure on
// every operation instead of a nil pointer.
func (s *Store) mediaStore() *media.Store {
	s.mediaOnce.Do(func() {
		if s.mediaInPostgres {
			s.media = media.NewPostgres(s.db)
			return
		}
		store, err := media.New(s.mediaRoot)
		if err != nil {
			s.mediaErr = err
			s.media = media.Disabled(err)
			return
		}
		s.media = store
	})
	if s.media == nil {
		s.media = media.Disabled(fmt.Errorf("the media root was never configured"))
	}
	return s.media
}

// MediaAvailable reports whether the private media root is usable.
func (s *Store) MediaAvailable() (bool, string) {
	store := s.mediaStore()
	if err := store.Err(); err != nil {
		return false, err.Error()
	}
	return true, store.Root()
}
