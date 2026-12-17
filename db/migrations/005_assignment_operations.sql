-- 005 assignment operations
-- Derived from docs/SCHEMA.md and docs/SCHEMA-CONSTRAINTS.md (documented migrations 006, 007, 014).
-- Documented migrations 012 (drop the notification per-profile foreign key) and 022 (work queue view)
-- are applied in their current form: staff_notifications is created in 006 without the removed foreign
-- key, and the queue projection is defined below.

BEGIN;

CREATE TABLE staff_assignment_profiles (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  team_id INTEGER NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
  allowed_zones TEXT[] NOT NULL DEFAULT '{}',
  shift_start TIMESTAMPTZ,
  shift_end TIMESTAMPTZ,
  capacity INTEGER NOT NULL DEFAULT 1 CHECK (capacity BETWEEN 1 AND 100),
  heartbeat_at TIMESTAMPTZ,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  shift_status shift_status_type NOT NULL DEFAULT 'ON_DUTY',
  UNIQUE (site_id, staff_id),
  CONSTRAINT staff_assignment_profiles_site_team_fkey FOREIGN KEY (site_id, team_id)
    REFERENCES hospital_site_teams(site_id, team_id) ON DELETE RESTRICT
);
CREATE INDEX idx_staff_assignment_eligibility ON staff_assignment_profiles (site_id, team_id, active);

CREATE TABLE staff_skill_records (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  skill_code TEXT NOT NULL,
  valid_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  valid_until TIMESTAMPTZ,
  evidence_reference TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (site_id, staff_id, skill_code),
  CHECK (valid_until IS NULL OR valid_until > valid_from)
);
CREATE INDEX idx_staff_skill_current ON staff_skill_records (site_id, staff_id, skill_code, active);

CREATE TABLE assignment_service_routes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  service_code TEXT NOT NULL,
  team_id INTEGER NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
  required_skill TEXT NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  UNIQUE (site_id, service_code),
  CONSTRAINT assignment_service_routes_site_team_fkey FOREIGN KEY (site_id, team_id)
    REFERENCES hospital_site_teams(site_id, team_id) ON DELETE RESTRICT
);

CREATE TABLE ticket_task_assignments (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  task_id UUID NOT NULL,
  site_id UUID NOT NULL,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  team_id INTEGER NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
  assignment_version INTEGER NOT NULL CHECK (assignment_version > 0),
  policy_version TEXT NOT NULL,
  score_breakdown JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(score_breakdown) = 'object'),
  status TEXT NOT NULL
    CHECK (status IN ('ASSIGNED', 'ACKNOWLEDGED', 'IN_PROGRESS', 'ON_HOLD', 'RESOLVED', 'UNABLE_TO_SERVE', 'STAND_DOWN')),
  assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  acknowledged_at TIMESTAMPTZ,
  started_at TIMESTAMPTZ,
  resolved_at TIMESTAMPTZ,
  ended_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE
);
-- One active owner per task.
CREATE UNIQUE INDEX idx_ticket_task_one_active_owner ON ticket_task_assignments (task_id) WHERE ended_at IS NULL;
CREATE INDEX idx_assignment_staff_active ON ticket_task_assignments (site_id, staff_id) WHERE ended_at IS NULL;

CREATE TABLE assignment_audit_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  task_id UUID NOT NULL,
  assignment_id UUID REFERENCES ticket_task_assignments(id) ON DELETE RESTRICT,
  event_type TEXT NOT NULL,
  actor_staff_id INTEGER REFERENCES staff(id) ON DELETE RESTRICT,
  payload JSONB NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object'),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE
);
CREATE INDEX idx_assignment_audit_task ON assignment_audit_events (site_id, task_id, created_at);

-- Balanced work queue projection (documented migration 022).
-- Queue membership is the open ASSIGNED/ACKNOWLEDGED assignment set; order is hazard, urgency,
-- request age, assignment age, then assignment id, as defined in docs/DATABASE.md.
CREATE VIEW assignment_work_queue AS
SELECT
  a.task_id,
  a.site_id,
  a.staff_id,
  row_number() OVER (
    PARTITION BY a.staff_id
    ORDER BY
      CASE t.urgency WHEN 'POSSIBLE_HAZARD' THEN 3 WHEN 'URGENT' THEN 2 ELSE 1 END DESC,
      k.created_at ASC,
      a.assigned_at ASC,
      a.id ASC
  ) AS queue_position,
  count(*) OVER (PARTITION BY a.staff_id) AS queue_size
FROM ticket_task_assignments a
JOIN ticket_tasks t ON t.id = a.task_id AND t.site_id = a.site_id
JOIN tickets k ON k.id = t.ticket_id AND k.site_id = t.site_id
WHERE a.ended_at IS NULL
  AND a.status IN ('ASSIGNED', 'ACKNOWLEDGED')
  AND k.status NOT IN ('COMPLETED', 'CANCELLED', 'CLOSED');

COMMIT;
