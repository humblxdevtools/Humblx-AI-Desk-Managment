// Package media owns private object storage for caller recordings and reference photos.
//
// Design boundaries (docs/TRD.md "Durable media"):
//   - local bytes live under one ignored filesystem root; the isolated hosted demo uses PostgreSQL
//   - metadata, hash and lifecycle live in the database (voice_media, request_photos, their audit rows)
//   - reads are always authorised by the caller's own session or the staff scope, never by a public URL
package media

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrTooLarge marks a body beyond the documented per-kind limit.
	ErrTooLarge = errors.New("media payload is too large")
	// ErrUnsupportedType marks a media type the contract does not accept.
	ErrUnsupportedType = errors.New("unsupported media type")
	// ErrInvalidMedia marks bytes that do not match the declared type or metadata.
	ErrInvalidMedia = errors.New("invalid media payload")
)

// Limits mirror docs/SCHEMA.md: voice media is capped at 10 MiB, a photo at 8 MiB.
const (
	MaxAudioBytes = 10 * 1024 * 1024
	MaxPhotoBytes = 8 * 1024 * 1024
	// MaxDurationMs is the recording policy ceiling (migration 011); voice turns keep their own 30s rule.
	MaxDurationMs = 300000
)

// AudioTypes are the container types voice_media accepts.
var AudioTypes = map[string]bool{
	"audio/webm": true,
	"audio/ogg":  true,
	"audio/mp4":  true,
	"audio/wav":  true,
}

// PhotoTypes are the image types request_photos accepts.
var PhotoTypes = map[string]bool{
	"image/jpeg": true,
	"image/png":  true,
}

// Store writes and reads private objects under one root.
type Store struct {
	root     string
	disabled error
	db       *sql.DB
}

func NewPostgres(db *sql.DB) *Store { return &Store{root: "private PostgreSQL storage", db: db} }

func New(root string) (*Store, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("a media root is required")
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	return &Store{root: root}, nil
}

// Disabled returns a store whose every operation reports the same configuration failure. It keeps a
// misconfigured root from turning into a nil dereference far from its cause.
func Disabled(err error) *Store {
	return &Store{disabled: err}
}

// Root reports the configured root, for honest diagnostics.
func (s *Store) Root() string { return s.root }

// Err reports why the store is unusable, if it is.
func (s *Store) Err() error { return s.disabled }

// NewKey allocates one storage key (a UUID) for a new object.
func NewKey() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	raw[6] = (raw[6] & 0x0f) | 0x40
	raw[8] = (raw[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", raw[0:4], raw[4:6], raw[6:8], raw[8:10], raw[10:16]), nil
}

// PutResult is what the store learned about the bytes it wrote.
type PutResult struct {
	Key        string
	ByteLength int64
	SHA256     []byte
}

// Put writes one object. The object is only kept when the whole payload was accepted: a rejected or
// interrupted write removes the partial file instead of leaving a stray object behind.
func (s *Store) Put(key string, reader io.Reader, limit int64) (PutResult, error) {
	if s.disabled != nil {
		return PutResult{}, s.disabled
	}
	path, err := s.path(key)
	if err != nil {
		return PutResult{}, err
	}
	if s.db != nil {
		payload, err := io.ReadAll(io.LimitReader(reader, limit+1))
		if err != nil {
			return PutResult{}, err
		}
		if int64(len(payload)) > limit {
			return PutResult{}, ErrTooLarge
		}
		if _, err := s.db.Exec(`INSERT INTO private_media_objects(storage_key, contents) VALUES ($1,$2)`, key, payload); err != nil {
			return PutResult{}, err
		}
		hash := sha256.Sum256(payload)
		return PutResult{Key: key, ByteLength: int64(len(payload)), SHA256: hash[:]}, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return PutResult{}, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return PutResult{}, err
	}

	cleanup := func() {
		_ = file.Close()
		_ = os.Remove(path)
	}

	hasher := sha256.New()
	limited := io.LimitReader(reader, limit+1)
	written, err := io.Copy(io.MultiWriter(file, hasher), limited)
	if err != nil {
		cleanup()
		return PutResult{}, err
	}
	if written > limit {
		cleanup()
		return PutResult{}, ErrTooLarge
	}
	if err := file.Close(); err != nil {
		_ = os.Remove(path)
		return PutResult{}, err
	}
	return PutResult{Key: key, ByteLength: written, SHA256: hasher.Sum(nil)}, nil
}

// Open returns a reader for an authorised read.
func (s *Store) Open(key string) (io.ReadCloser, error) {
	if s.disabled != nil {
		return nil, s.disabled
	}
	path, err := s.path(key)
	if err != nil {
		return nil, err
	}
	if s.db != nil {
		var payload []byte
		if err := s.db.QueryRow(`SELECT contents FROM private_media_objects WHERE storage_key=$1`, key).Scan(&payload); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, os.ErrNotExist
			}
			return nil, err
		}
		return io.NopCloser(bytes.NewReader(payload)), nil
	}
	return os.Open(path)
}

// Remove deletes an object, only after the retention rules allowed the transition.
func (s *Store) Remove(key string) error {
	if s.disabled != nil {
		return s.disabled
	}
	path, err := s.path(key)
	if err != nil {
		return err
	}
	if s.db != nil {
		_, err := s.db.Exec(`DELETE FROM private_media_objects WHERE storage_key=$1`, key)
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Exists reports whether the object is on disk, so a missing original can be reported honestly.
func (s *Store) Exists(key string) bool {
	if s.disabled != nil {
		return false
	}
	path, err := s.path(key)
	if err != nil {
		return false
	}
	if s.db != nil {
		var exists bool
		err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM private_media_objects WHERE storage_key=$1)`, key).Scan(&exists)
		return err == nil && exists
	}
	_, err = os.Stat(path)
	return err == nil
}

// HashFile recomputes the stored hash, used to prove a replay is the same byte stream.
func (s *Store) HashFile(key string) ([]byte, int64, error) {
	if s.disabled != nil {
		return nil, 0, s.disabled
	}
	reader, err := s.Open(key)
	if err != nil {
		return nil, 0, err
	}
	defer reader.Close()
	hasher := sha256.New()
	size, err := io.Copy(hasher, reader)
	if err != nil {
		return nil, 0, err
	}
	return hasher.Sum(nil), size, nil
}

func (s *Store) path(key string) (string, error) {
	if !validKey(key) {
		// The key is a database UUID that also becomes a path segment, so it is validated as one.
		return "", fmt.Errorf("%w: bad storage key", ErrInvalidMedia)
	}
	return filepath.Join(s.root, key[0:2], key), nil
}

func validKey(key string) bool {
	if len(key) != 36 {
		return false
	}
	for i, r := range key {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
			if !isHex {
				return false
			}
		}
	}
	return true
}

// ---- container metadata ----------------------------------------------------------------------

// WAVDurationMs reads the duration of a PCM WAV capture without decoding audio. The Record path produces
// mono PCM16 at 16 kHz, so the byte rate gives the exact duration; other WAV shapes are parsed from the
// fmt chunk. A non-WAV container reports ok=false and the caller keeps its declared duration.
func WAVDurationMs(header []byte) (int, bool) {
	if len(header) < 44 {
		return 0, false
	}
	if string(header[0:4]) != "RIFF" || string(header[8:12]) != "WAVE" {
		return 0, false
	}
	var (
		byteRate uint32
		dataSize uint32
	)
	offset := 12
	for offset+8 <= len(header) {
		chunkID := string(header[offset : offset+4])
		chunkSize := int(binary.LittleEndian.Uint32(header[offset+4 : offset+8]))
		body := offset + 8
		switch chunkID {
		case "fmt ":
			if body+16 > len(header) {
				return 0, false
			}
			byteRate = binary.LittleEndian.Uint32(header[body+8 : body+12])
		case "data":
			if chunkSize > 0 {
				dataSize = uint32(chunkSize)
			} else if len(header) > body {
				dataSize = uint32(len(header) - body)
			}
		}
		if chunkSize <= 0 {
			break
		}
		offset = body + chunkSize + chunkSize%2
	}
	if byteRate == 0 || dataSize == 0 {
		return 0, false
	}
	durationMs := int(float64(dataSize) / float64(byteRate) * 1000)
	if durationMs <= 0 {
		return 0, false
	}
	return durationMs, true
}

// PhotoDimensions reads the pixel size from a JPEG or PNG header so a decoded image is not required.
func PhotoDimensions(mediaType string, data []byte) (width, height int, ok bool) {
	switch mediaType {
	case "image/png":
		if len(data) < 24 || string(data[1:4]) != "PNG" {
			return 0, 0, false
		}
		width = int(binary.BigEndian.Uint32(data[16:20]))
		height = int(binary.BigEndian.Uint32(data[20:24]))
		return width, height, width > 0 && height > 0
	case "image/jpeg":
		offset := 2
		for offset+4 <= len(data) {
			if data[offset] != 0xFF {
				offset++
				continue
			}
			marker := data[offset+1]
			if marker == 0xD8 || marker == 0xD9 {
				offset += 2
				continue
			}
			segmentLength := int(binary.BigEndian.Uint16(data[offset+2 : offset+4]))
			isFrameWithSize := marker >= 0xC0 && marker <= 0xCF && marker != 0xC4 && marker != 0xC8 && marker != 0xCC
			if isFrameWithSize {
				if offset+9 > len(data) {
					return 0, 0, false
				}
				height = int(binary.BigEndian.Uint16(data[offset+5 : offset+7]))
				width = int(binary.BigEndian.Uint16(data[offset+7 : offset+9]))
				return width, height, width > 0 && height > 0
			}
			if segmentLength <= 0 {
				return 0, 0, false
			}
			offset += 2 + segmentLength
		}
		return 0, 0, false
	default:
		return 0, 0, false
	}
}

// SniffType reports the media type the bytes actually look like, so a mislabelled upload is refused.
func SniffType(data []byte) string {
	switch {
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE":
		return "audio/wav"
	case len(data) >= 4 && string(data[0:4]) == "OggS":
		return "audio/ogg"
	case len(data) >= 4 && data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3:
		return "audio/webm"
	case len(data) >= 8 && string(data[4:8]) == "ftyp":
		return "audio/mp4"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return "image/jpeg"
	case len(data) >= 8 && data[0] == 0x89 && string(data[1:4]) == "PNG":
		return "image/png"
	default:
		return ""
	}
}
