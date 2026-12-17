-- 002 intake, drafts and requests
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md.
-- Consolidates documented migrations 002 (durable intake), 019 (assignment retry state),
-- 020 (optional urgency reason: no constraint) and 024 (simple request numbers).
-- Deliberate difference: the legacy tickets.caller_extension (PBX/extension) and per-ticket
-- assigned/suggested owner mirrors are not carried over; ticket_task_assignments is the authority
-- (docs/DATABASE.md "Fresh-build treatment of compatibility fields").

BEGIN;

CREATE SEQUENCE request_number_sequence START WITH 1001 INCREMENT BY 1;

CREATE TABLE qr_bindings (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  location_id UUID NOT NULL,
  token_hash BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
  label TEXT NOT NULL,
  issued_by UUID REFERENCES staff_accounts(id) ON DELETE RESTRICT,
  issued_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  revoked_at TIMESTAMPTZ,
  revoked_by UUID REFERENCES staff_accounts(id) ON DELETE RESTRICT,
  revocation_reason TEXT,
  version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
  UNIQUE (id, site_id),
  FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT,
  CHECK ((revoked_at IS NULL AND revoked_by IS NULL) OR revoked_at IS NOT NULL)
);
CREATE INDEX idx_qr_bindings_location_active ON qr_bindings (site_id, location_id) WHERE revoked_at IS NULL;

CREATE TABLE intake_sessions (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  location_id UUID,
  qr_binding_id UUID,
  caller_token_hash BYTEA UNIQUE,
  staff_account_id UUID REFERENCES staff_accounts(id) ON DELETE RESTRICT,
  session_kind TEXT NOT NULL CHECK (session_kind IN ('CALLER', 'STAFF')),
  capability TEXT[] NOT NULL DEFAULT '{}',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  last_seen_at TIMESTAMPTZ,
  last_activity_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (id, site_id),
  FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT,
  FOREIGN KEY (qr_binding_id, site_id) REFERENCES qr_bindings(id, site_id) ON DELETE RESTRICT,
  CHECK (
    (session_kind = 'CALLER' AND qr_binding_id IS NOT NULL AND caller_token_hash IS NOT NULL AND staff_account_id IS NULL)
    OR (session_kind = 'STAFF' AND staff_account_id IS NOT NULL AND caller_token_hash IS NULL)
  ),
  CHECK (expires_at > created_at),
  CHECK (caller_token_hash IS NULL OR octet_length(caller_token_hash) = 32)
);
CREATE INDEX idx_intake_sessions_active ON intake_sessions (site_id, expires_at) WHERE revoked_at IS NULL;

CREATE TABLE intake_drafts (
  id UUID PRIMARY KEY,
  site_id UUID REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  session_id UUID,
  revision INTEGER NOT NULL CHECK (revision > 0),
  schema_version TEXT NOT NULL,
  catalog_version TEXT NOT NULL,
  draft_json JSONB NOT NULL CHECK (jsonb_typeof(draft_json) = 'object'),
  confirmed_revision INTEGER,
  expires_at TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '24 hours',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  UNIQUE (id, site_id),
  FOREIGN KEY (session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT,
  CHECK (confirmed_revision IS NULL OR confirmed_revision = revision),
  CHECK ((session_id IS NULL AND site_id IS NULL) OR (session_id IS NOT NULL AND site_id IS NOT NULL))
);
CREATE INDEX idx_intake_drafts_expiry ON intake_drafts (expires_at);
CREATE INDEX idx_intake_drafts_session ON intake_drafts (session_id, updated_at DESC);

CREATE TABLE intake_draft_revisions (
  draft_id UUID NOT NULL REFERENCES intake_drafts(id) ON DELETE CASCADE,
  revision INTEGER NOT NULL CHECK (revision > 0),
  draft_json JSONB NOT NULL CHECK (jsonb_typeof(draft_json) = 'object'),
  changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (draft_id, revision)
);

CREATE TABLE intake_idempotency (
  session_id UUID NOT NULL REFERENCES intake_sessions(id) ON DELETE RESTRICT,
  key UUID NOT NULL,
  payload_hash BYTEA NOT NULL CHECK (octet_length(payload_hash) = 32),
  response_json JSONB,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (session_id, key)
);

CREATE TABLE tickets (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  version INT NOT NULL DEFAULT 1,
  parent_compound_id UUID,
  compound_index INT DEFAULT 1,
  compound_total INT DEFAULT 1,
  source dispatch_mode NOT NULL DEFAULT 'FULL_AUTO',
  intake_channel VARCHAR(60) NOT NULL DEFAULT 'DESK_TYPING',
  caller_name VARCHAR(120),
  building VARCHAR(100) NOT NULL DEFAULT 'Main Building',
  floor INT NOT NULL DEFAULT 3,
  ward VARCHAR(100) NOT NULL DEFAULT 'General Ward',
  bed_number VARCHAR(60) NOT NULL DEFAULT 'Unspecified',
  department VARCHAR(150) NOT NULL,
  items JSONB NOT NULL DEFAULT '[]'::jsonb,
  urgency ticket_urgency NOT NULL DEFAULT 'ROUTINE',
  status ticket_status NOT NULL DEFAULT 'ASSIGNED',
  approval_status VARCHAR(60) DEFAULT 'APPROVED',
  confidence_score NUMERIC(5, 4) DEFAULT 0.9500,
  transcript TEXT NOT NULL,
  original_language VARCHAR(50) DEFAULT 'English',
  original_transcript TEXT,
  notes TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  acknowledged_at TIMESTAMPTZ,
  completed_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  site_id UUID REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  location_id UUID,
  intake_session_id UUID,
  source_draft_id UUID,
  public_ref TEXT,
  request_idempotency_key UUID,
  request_payload_hash BYTEA,
  created_by_staff UUID REFERENCES staff_accounts(id) ON DELETE RESTRICT,
  request_number BIGINT NOT NULL DEFAULT nextval('request_number_sequence'),
  UNIQUE (id, site_id),
  CONSTRAINT tickets_request_number_unique UNIQUE (request_number),
  CONSTRAINT fk_tickets_location_site FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT,
  CONSTRAINT fk_tickets_intake_session_site FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT,
  CONSTRAINT fk_tickets_source_draft_site FOREIGN KEY (source_draft_id, site_id) REFERENCES intake_drafts(id, site_id) ON DELETE RESTRICT,
  CONSTRAINT chk_tickets_p2_idempotency_fields CHECK (
    request_idempotency_key IS NULL OR (
      site_id IS NOT NULL AND location_id IS NOT NULL AND intake_session_id IS NOT NULL
      AND public_ref IS NOT NULL AND request_payload_hash IS NOT NULL
      AND octet_length(request_payload_hash) = 32
    )
  )
);
CREATE INDEX idx_tickets_status ON tickets (status);
CREATE INDEX idx_tickets_urgency ON tickets (urgency);
CREATE INDEX idx_tickets_department ON tickets (department);
CREATE INDEX idx_tickets_created_at ON tickets (created_at DESC);
CREATE INDEX idx_tickets_parent_compound ON tickets (parent_compound_id) WHERE parent_compound_id IS NOT NULL;
CREATE INDEX idx_tickets_site_location ON tickets (site_id, location_id, created_at DESC);
CREATE UNIQUE INDEX uq_tickets_session_idempotency ON tickets (intake_session_id, request_idempotency_key)
  WHERE intake_session_id IS NOT NULL AND request_idempotency_key IS NOT NULL;
CREATE UNIQUE INDEX uq_tickets_public_ref ON tickets (public_ref) WHERE public_ref IS NOT NULL;
CREATE UNIQUE INDEX uq_tickets_id_site ON tickets (id, site_id);

CREATE TABLE ticket_tasks (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
  site_id UUID NOT NULL,
  task_key TEXT NOT NULL,
  service_id UUID,
  request_summary TEXT NOT NULL,
  urgency TEXT NOT NULL CHECK (urgency IN ('ROUTINE', 'URGENT', 'POSSIBLE_HAZARD')),
  urgency_justification TEXT,
  destination_location_id UUID,
  instructions TEXT NOT NULL DEFAULT '',
  human_attention_required BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  last_assignment_attempt_at TIMESTAMPTZ,
  UNIQUE (ticket_id, task_key),
  UNIQUE (id, site_id),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE,
  FOREIGN KEY (service_id, site_id) REFERENCES service_catalog(id, site_id) ON DELETE RESTRICT,
  FOREIGN KEY (destination_location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT
);
-- Documented migration 020 removed the ticket-task urgency justification constraint: a caller never
-- has to supply a reason for urgency.
CREATE INDEX idx_ticket_tasks_site_status ON ticket_tasks (site_id, created_at DESC);

CREATE TABLE ticket_task_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  task_id UUID NOT NULL,
  site_id UUID NOT NULL,
  item_id UUID,
  reported_name TEXT NOT NULL,
  quantity NUMERIC(12, 3) NOT NULL CHECK (quantity > 0),
  unit TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE,
  FOREIGN KEY (item_id, site_id) REFERENCES service_items(id, site_id) ON DELETE RESTRICT
);

CREATE TABLE ticket_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL,
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  actor_session_id UUID,
  event_type TEXT NOT NULL,
  from_version INTEGER,
  to_version INTEGER NOT NULL CHECK (to_version > 0),
  payload JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE,
  FOREIGN KEY (actor_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT
);
CREATE INDEX idx_ticket_events_ticket ON ticket_events (ticket_id, created_at);

CREATE TABLE delivery_outbox (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  aggregate_type TEXT NOT NULL,
  aggregate_id UUID NOT NULL,
  event_type TEXT NOT NULL,
  payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  claimed_at TIMESTAMPTZ,
  delivered_at TIMESTAMPTZ,
  attempt_count INTEGER NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
  last_error_code TEXT,
  cancelled_at TIMESTAMPTZ,
  cancellation_reason TEXT,
  CONSTRAINT delivery_outbox_cancelled_not_delivered CHECK (cancelled_at IS NULL OR delivered_at IS NULL),
  CHECK (delivered_at IS NULL OR claimed_at IS NOT NULL)
);
-- Current-rule availability index (documented migration 017).
CREATE INDEX idx_delivery_outbox_ready ON delivery_outbox (available_at, created_at)
  WHERE delivered_at IS NULL AND cancelled_at IS NULL;

COMMIT;
