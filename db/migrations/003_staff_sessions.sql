-- 003 staff authentication sessions
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migration 003).

BEGIN;

CREATE TABLE staff_sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  staff_account_id UUID NOT NULL REFERENCES staff_accounts(id) ON DELETE CASCADE,
  token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
  capability TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  last_seen_at TIMESTAMPTZ,
  intake_session_id UUID REFERENCES intake_sessions(id) ON DELETE CASCADE,
  CHECK (expires_at > created_at)
);
CREATE INDEX idx_staff_sessions_active ON staff_sessions (staff_account_id, expires_at) WHERE revoked_at IS NULL;
CREATE UNIQUE INDEX uq_staff_sessions_intake_session ON staff_sessions (intake_session_id) WHERE intake_session_id IS NOT NULL;

COMMIT;
