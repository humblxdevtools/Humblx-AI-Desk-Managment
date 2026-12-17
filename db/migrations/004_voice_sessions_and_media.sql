-- 004 voice sessions and caller media
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migrations 004, 005, 011).
-- Current rule from migration 011: voice_media.duration_ms allows 1-300000 ms while voice_turns keeps
-- the 30-second limit.

BEGIN;

CREATE TABLE voice_sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  intake_session_id UUID NOT NULL,
  language_code TEXT,
  status TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'ENDED', 'EXPIRED')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ended_at TIMESTAMPTZ,
  last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (id, site_id, intake_session_id),
  FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT,
  CHECK (language_code IS NULL OR language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$'),
  CHECK ((status = 'ACTIVE' AND ended_at IS NULL) OR (status <> 'ACTIVE' AND ended_at IS NOT NULL))
);
CREATE INDEX idx_voice_sessions_scope_active ON voice_sessions (intake_session_id, site_id, last_activity_at DESC)
  WHERE status = 'ACTIVE';

CREATE TABLE voice_turns (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  voice_session_id UUID NOT NULL,
  site_id UUID NOT NULL,
  intake_session_id UUID NOT NULL,
  turn_number INTEGER NOT NULL CHECK (turn_number > 0),
  client_turn_id UUID NOT NULL,
  audio_sha256 BYTEA NOT NULL CHECK (octet_length(audio_sha256) = 32),
  transcript_original TEXT,
  source_language_code TEXT,
  stt_provider TEXT,
  stt_model TEXT,
  provider_request_id TEXT,
  audio_duration_ms INTEGER NOT NULL CHECK (audio_duration_ms BETWEEN 1 AND 30000),
  provider_latency_ms INTEGER,
  usage_json JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(usage_json) = 'object'),
  status TEXT NOT NULL CHECK (status IN ('PROCESSING', 'COMPLETE')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  completed_at TIMESTAMPTZ,
  UNIQUE (voice_session_id, turn_number),
  UNIQUE (voice_session_id, client_turn_id),
  FOREIGN KEY (voice_session_id, site_id, intake_session_id)
    REFERENCES voice_sessions(id, site_id, intake_session_id) ON DELETE RESTRICT,
  CHECK ((status = 'PROCESSING' AND completed_at IS NULL) OR (status = 'COMPLETE' AND completed_at IS NOT NULL)),
  CHECK (source_language_code IS NULL OR source_language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$')
);
CREATE INDEX idx_voice_turns_session_order ON voice_turns (voice_session_id, turn_number);

CREATE TABLE voice_media (
  id UUID PRIMARY KEY,
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  intake_session_id UUID NOT NULL,
  storage_key UUID NOT NULL UNIQUE,
  sha256 BYTEA NOT NULL CHECK (octet_length(sha256) = 32),
  media_type TEXT NOT NULL CHECK (media_type IN ('audio/webm', 'audio/ogg', 'audio/mp4', 'audio/wav')),
  byte_length BIGINT NOT NULL CHECK (byte_length BETWEEN 1 AND 10485760),
  duration_ms INTEGER NOT NULL CHECK (duration_ms BETWEEN 1 AND 300000),
  original_transcript TEXT NOT NULL DEFAULT '',
  language_code TEXT,
  draft_id UUID,
  status TEXT NOT NULL DEFAULT 'UPLOADED'
    CHECK (status IN ('UPLOADED', 'ATTACHED', 'COMMITTED', 'DELETE_PENDING', 'DELETED')),
  retention_until TIMESTAMPTZ,
  uploaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  legal_hold BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE (id, site_id),
  FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT,
  FOREIGN KEY (draft_id, site_id) REFERENCES intake_drafts(id, site_id) ON DELETE RESTRICT,
  CHECK (language_code IS NULL OR language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$')
);
CREATE INDEX idx_voice_media_session_status ON voice_media (intake_session_id, status, uploaded_at DESC);
CREATE INDEX idx_voice_media_draft ON voice_media (draft_id, status) WHERE draft_id IS NOT NULL;

CREATE TABLE ticket_voice_media (
  ticket_id UUID NOT NULL,
  media_id UUID NOT NULL,
  site_id UUID NOT NULL,
  associated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (ticket_id, media_id),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE RESTRICT,
  FOREIGN KEY (media_id, site_id) REFERENCES voice_media(id, site_id) ON DELETE RESTRICT
);

COMMIT;
