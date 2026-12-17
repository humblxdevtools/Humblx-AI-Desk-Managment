-- 007 call archive, recording policy, media objects and caller session policy
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migrations 018, 021).

BEGIN;

CREATE TABLE voice_call_archives (
  id UUID PRIMARY KEY,
  site_id UUID NOT NULL REFERENCES hospital_sites(id),
  intake_session_id UUID NOT NULL,
  draft_id UUID,
  audio_mode TEXT NOT NULL CHECK (audio_mode IN ('NATIVE', 'SERVER_AUDIO')),
  status TEXT NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'ENDED')),
  expected_turn_ids JSONB NOT NULL DEFAULT '[]' CHECK (jsonb_typeof(expected_turn_ids) = 'array'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  ended_at TIMESTAMPTZ,
  UNIQUE (id, site_id),
  FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id),
  FOREIGN KEY (draft_id, site_id) REFERENCES intake_drafts(id, site_id)
);
CREATE INDEX idx_call_archive_draft ON voice_call_archives (site_id, draft_id);

CREATE TABLE voice_call_segments (
  id UUID PRIMARY KEY,
  call_id UUID NOT NULL,
  site_id UUID NOT NULL,
  sequence INTEGER NOT NULL CHECK (sequence BETWEEN 1 AND 128),
  speaker TEXT NOT NULL CHECK (speaker IN ('CALLER', 'ASSISTANT')),
  text TEXT NOT NULL DEFAULT '',
  language_code TEXT NOT NULL DEFAULT '',
  offset_ms INTEGER NOT NULL CHECK (offset_ms BETWEEN 0 AND 300000),
  duration_ms INTEGER NOT NULL CHECK (duration_ms BETWEEN 0 AND 300000),
  storage_key UUID UNIQUE,
  sha256 BYTEA,
  media_type TEXT NOT NULL DEFAULT '',
  byte_length INTEGER NOT NULL DEFAULT 0,
  provider TEXT NOT NULL DEFAULT '',
  model TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL CHECK (status IN ('AVAILABLE', 'TEXT_ONLY', 'DELETE_PENDING', 'DELETED')),
  playback_state TEXT NOT NULL DEFAULT 'NOT_REPORTED'
    CHECK (playback_state IN ('NOT_REPORTED', 'STARTED', 'COMPLETED', 'INTERRUPTED', 'FAILED')),
  played_ms INTEGER NOT NULL DEFAULT 0 CHECK (played_ms BETWEEN 0 AND 300000),
  legal_hold BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (call_id, sequence),
  FOREIGN KEY (call_id, site_id) REFERENCES voice_call_archives(id, site_id),
  CHECK (status <> 'AVAILABLE' OR (storage_key IS NOT NULL AND octet_length(sha256) = 32 AND byte_length > 0 AND duration_ms > 0))
);

CREATE TABLE hospital_recording_policies (
  site_id UUID PRIMARY KEY REFERENCES hospital_sites(id),
  version INTEGER NOT NULL CHECK (version > 0),
  policy_mode TEXT NOT NULL CHECK (policy_mode IN ('UNCONFIGURED', 'SYNTHETIC', 'HOSPITAL_APPROVED')),
  policy_reference TEXT NOT NULL DEFAULT '',
  recording_notice TEXT NOT NULL DEFAULT '',
  retention_days INTEGER CHECK (retention_days BETWEEN 1 AND 3650),
  orphan_hours INTEGER CHECK (orphan_hours BETWEEN 1 AND 8760),
  cleanup_enabled BOOLEAN NOT NULL DEFAULT FALSE,
  include_existing BOOLEAN NOT NULL DEFAULT FALSE,
  urgent_help_label TEXT NOT NULL DEFAULT '',
  urgent_help_phone TEXT NOT NULL DEFAULT '',
  effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_by INTEGER REFERENCES staff(id),
  -- Cleanup can only be enabled against a configured, notice-bearing policy with a retention or orphan window.
  CHECK (NOT cleanup_enabled OR (policy_mode <> 'UNCONFIGURED' AND recording_notice <> '' AND (retention_days IS NOT NULL OR orphan_hours IS NOT NULL)))
);

CREATE TABLE voice_media_audit (
  id BIGSERIAL PRIMARY KEY,
  site_id UUID NOT NULL REFERENCES hospital_sites(id),
  actor_staff_id INTEGER REFERENCES staff(id),
  object_type TEXT NOT NULL,
  object_id UUID,
  action TEXT NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  payload JSONB NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_voice_media_audit_site ON voice_media_audit (site_id, created_at DESC);

CREATE TABLE voice_media_objects (
  id UUID PRIMARY KEY,
  site_id UUID NOT NULL REFERENCES hospital_sites(id),
  storage_key UUID NOT NULL UNIQUE,
  status TEXT NOT NULL DEFAULT 'STAGED' CHECK (status IN ('STAGED', 'CLAIMED', 'DELETE_PENDING', 'DELETED')),
  legal_hold BOOLEAN NOT NULL DEFAULT FALSE,
  original_transcript TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hospital_caller_session_policies (
  site_id UUID PRIMARY KEY REFERENCES hospital_sites(id) ON DELETE CASCADE,
  idle_timeout_hours INTEGER NOT NULL DEFAULT 24 CHECK (idle_timeout_hours BETWEEN 1 AND 720),
  version INTEGER NOT NULL DEFAULT 1,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_by INTEGER REFERENCES staff(id)
);

CREATE TABLE caller_session_policy_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE CASCADE,
  version INTEGER NOT NULL,
  idle_timeout_hours INTEGER NOT NULL,
  actor_staff_id INTEGER REFERENCES staff(id),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

COMMIT;
