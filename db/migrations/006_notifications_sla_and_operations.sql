-- 006 notifications, SLA and operator workflow
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migrations 008, 009, 010, 012,
-- 015, 016, 017). Documented migration 012 removed the notification per-profile staff foreign key, so
-- staff_notifications is created without it; site membership is enforced at delivery/read time.

BEGIN;

CREATE TABLE staff_notifications (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  outbox_id UUID NOT NULL UNIQUE REFERENCES delivery_outbox(id) ON DELETE RESTRICT,
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  event_type TEXT NOT NULL,
  aggregate_id UUID NOT NULL,
  payload JSONB NOT NULL CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  read_at TIMESTAMPTZ
);
CREATE INDEX idx_staff_notifications_unread ON staff_notifications (site_id, staff_id, created_at DESC)
  WHERE read_at IS NULL;

CREATE TABLE ticket_sla_policies (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  service_code TEXT NOT NULL,
  urgency TEXT NOT NULL,
  policy_version INTEGER NOT NULL CHECK (policy_version > 0),
  response_minutes INTEGER NOT NULL CHECK (response_minutes BETWEEN 1 AND 10080),
  resolution_minutes INTEGER NOT NULL CHECK (resolution_minutes BETWEEN 1 AND 100800),
  reminder_before_minutes INTEGER NOT NULL DEFAULT 0 CHECK (reminder_before_minutes BETWEEN 0 AND 10080),
  escalation_role TEXT NOT NULL DEFAULT '',
  demo_only BOOLEAN NOT NULL DEFAULT TRUE,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  pause_resolution_when_all_work_on_hold BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE (site_id, service_code, urgency, policy_version)
);
-- At most one active version per covered service/urgency.
CREATE UNIQUE INDEX idx_ticket_sla_one_active_policy ON ticket_sla_policies (site_id, service_code, urgency)
  WHERE active = TRUE;

CREATE TABLE ticket_sla_cycles (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL,
  site_id UUID NOT NULL,
  policy_id UUID NOT NULL REFERENCES ticket_sla_policies(id) ON DELETE RESTRICT,
  cycle_no INTEGER NOT NULL CHECK (cycle_no > 0),
  started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  response_due_at TIMESTAMPTZ NOT NULL,
  resolution_due_at TIMESTAMPTZ NOT NULL,
  response_met_at TIMESTAMPTZ,
  resolved_at TIMESTAMPTZ,
  paused_at TIMESTAMPTZ,
  accumulated_pause_seconds BIGINT NOT NULL DEFAULT 0 CHECK (accumulated_pause_seconds >= 0),
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (ticket_id, cycle_no),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE
);
CREATE INDEX idx_ticket_sla_response_due ON ticket_sla_cycles (response_due_at)
  WHERE response_met_at IS NULL AND resolved_at IS NULL;
CREATE INDEX idx_ticket_sla_resolution_due ON ticket_sla_cycles (resolution_due_at) WHERE resolved_at IS NULL;

CREATE TABLE ticket_sla_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  cycle_id UUID NOT NULL REFERENCES ticket_sla_cycles(id) ON DELETE CASCADE,
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  event_key TEXT NOT NULL,
  event_type TEXT NOT NULL,
  payload JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (cycle_id, event_key)
);

CREATE TABLE ticket_staff_notes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL,
  site_id UUID NOT NULL,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  body TEXT NOT NULL CHECK (length(body) BETWEEN 1 AND 4000),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE
);
CREATE INDEX idx_ticket_staff_notes_history ON ticket_staff_notes (site_id, ticket_id, created_at);

CREATE TABLE operator_ticket_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  ticket_id UUID NOT NULL,
  site_id UUID NOT NULL,
  actor_staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  action TEXT NOT NULL,
  from_status TEXT NOT NULL,
  to_status TEXT NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  ticket_version INTEGER NOT NULL CHECK (ticket_version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  details JSONB NOT NULL DEFAULT '{}'::jsonb,
  CONSTRAINT operator_ticket_events_details_object CHECK (jsonb_typeof(details) = 'object'),
  FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE
);
CREATE INDEX idx_operator_ticket_events_history ON operator_ticket_events (site_id, ticket_id, created_at);

COMMIT;
