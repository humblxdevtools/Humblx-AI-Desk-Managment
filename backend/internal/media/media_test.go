package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// buildWAV produces a mono PCM16 WAV of the requested duration at the requested sample rate.
func buildWAV(sampleRate, durationMs int) []byte {
	channels := 1
	bits := 16
	dataSize := sampleRate * channels * bits / 8 * durationMs / 1000
	buf := new(bytes.Buffer)
	buf.WriteString("RIFF")
	binary.Write(buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVE")
	buf.WriteString("fmt ")
	binary.Write(buf, binary.LittleEndian, uint32(16))
	binary.Write(buf, binary.LittleEndian, uint16(1))
	binary.Write(buf, binary.LittleEndian, uint16(channels))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate))
	binary.Write(buf, binary.LittleEndian, uint32(sampleRate*channels*bits/8))
	binary.Write(buf, binary.LittleEndian, uint16(channels*bits/8))
	binary.Write(buf, binary.LittleEndian, uint16(bits))
	buf.WriteString("data")
	binary.Write(buf, binary.LittleEndian, uint32(dataSize))
	buf.Write(make([]byte, dataSize))
	return buf.Bytes()
}

func buildPNG(width, height uint32) []byte {
	buf := new(bytes.Buffer)
	buf.Write([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
	binary.Write(buf, binary.BigEndian, uint32(13))
	buf.WriteString("IHDR")
	binary.Write(buf, binary.BigEndian, width)
	binary.Write(buf, binary.BigEndian, height)
	return buf.Bytes()
}

func buildJPEG(width, height uint16) []byte {
	buf := new(bytes.Buffer)
	buf.Write([]byte{0xFF, 0xD8})
	buf.Write([]byte{0xFF, 0xE0})
	binary.Write(buf, binary.BigEndian, uint16(16))
	buf.Write(make([]byte, 14))
	buf.Write([]byte{0xFF, 0xC0})
	binary.Write(buf, binary.BigEndian, uint16(17))
	buf.Write([]byte{8})
	binary.Write(buf, binary.BigEndian, height)
	binary.Write(buf, binary.BigEndian, width)
	return buf.Bytes()
}

func TestWAVDurationFromHeader(t *testing.T) {
	// 16 kHz mono PCM16 is what the Record path produces: 2000 ms of audio.
	wav := buildWAV(16000, 2000)
	duration, ok := WAVDurationMs(wav)
	if !ok {
		t.Fatal("a PCM WAV header must yield a duration")
	}
	if duration != 2000 {
		t.Fatalf("want 2000 ms, got %d", duration)
	}

	if _, ok := WAVDurationMs([]byte("not audio at all, just text padding here")); ok {
		t.Fatal("non-WAV bytes must not report a duration")
	}
	if _, ok := WAVDurationMs(buildWAV(16000, 2000)[:20]); ok {
		t.Fatal("a truncated header must not report a duration")
	}
}

func TestSniffTypeRejectsMislabelledBytes(t *testing.T) {
	if got := SniffType(buildWAV(16000, 100)); got != "audio/wav" {
		t.Fatalf("want audio/wav, got %q", got)
	}
	if got := SniffType(buildPNG(4, 4)); got != "image/png" {
		t.Fatalf("want image/png, got %q", got)
	}
	if got := SniffType(buildJPEG(4, 4)); got != "image/jpeg" {
		t.Fatalf("want image/jpeg, got %q", got)
	}
	if got := SniffType([]byte("<html>nope</html>")); got != "" {
		t.Fatalf("unexpected type %q", got)
	}
}

func TestPhotoDimensions(t *testing.T) {
	if width, height, ok := PhotoDimensions("image/png", buildPNG(390, 844)); !ok || width != 390 || height != 844 {
		t.Fatalf("png dimensions wrong: %d x %d ok=%v", width, height, ok)
	}
	if width, height, ok := PhotoDimensions("image/jpeg", buildJPEG(768, 1024)); !ok || width != 768 || height != 1024 {
		t.Fatalf("jpeg dimensions wrong: %d x %d ok=%v", width, height, ok)
	}
	if _, _, ok := PhotoDimensions("image/png", []byte("short")); ok {
		t.Fatal("a truncated image must not report dimensions")
	}
}

func TestPutIsAtomicAndHashIsStable(t *testing.T) {
	root := t.TempDir()
	store, err := New(root)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	key, err := NewKey()
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	payload := buildWAV(16000, 500)
	result, err := store.Put(key, bytes.NewReader(payload), int64(len(payload))+1024)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if result.ByteLength != int64(len(payload)) {
		t.Fatalf("want %d bytes, got %d", len(payload), result.ByteLength)
	}
	hash, size, err := store.HashFile(key)
	if err != nil || size != int64(len(payload)) {
		t.Fatalf("hash read: %v size=%d", err, size)
	}
	if !bytes.Equal(hash, result.SHA256) {
		t.Fatal("the stored hash must match the recomputed hash")
	}

	// An oversized payload is refused and leaves nothing behind.
	oversized := make([]byte, 4096)
	secondKey, _ := NewKey()
	if _, err := store.Put(secondKey, bytes.NewReader(oversized), 1024); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("want ErrTooLarge, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, secondKey[0:2], secondKey)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("a refused upload must not leave a partial object")
	}
}

func TestStorageKeyIsValidatedAsAPathSegment(t *testing.T) {
	store, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	for _, key := range []string{"../../etc/passwd", "not-a-uuid", "", "1234/5678"} {
		if _, err := store.Open(key); err == nil {
			t.Fatalf("key %q must be refused", key)
		}
	}
}
