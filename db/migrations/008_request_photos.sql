-- 008 private reference photos
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migration 023).

BEGIN;

CREATE TABLE request_photos (
  id UUID PRIMARY KEY,
  site_id UUID NOT NULL REFERENCES hospital_sites(id),
  intake_session_id UUID NOT NULL,
  storage_key UUID NOT NULL UNIQUE,
  file_name TEXT NOT NULL,
  media_type TEXT NOT NULL CHECK (media_type IN ('image/jpeg', 'image/png')),
  byte_length INTEGER NOT NULL CHECK (byte_length BETWEEN 1 AND 8388608),
  width INTEGER NOT NULL,
  height INTEGER NOT NULL,
  sha256 BYTEA NOT NULL,
  uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (id, site_id),
  FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id)
);
CREATE INDEX idx_request_photos_session ON request_photos (site_id, intake_session_id);

CREATE TABLE draft_request_photos (
  draft_id UUID NOT NULL,
  photo_id UUID NOT NULL,
  site_id UUID NOT NULL,
  PRIMARY KEY (draft_id, photo_id),
  FOREIGN KEY (draft_id, site_id) REFERENCES intake_drafts(id, site_id) ON DELETE CASCADE,
  FOREIGN KEY (photo_id, site_id) REFERENCES request_photos(id, site_id)
);

COMMIT;
