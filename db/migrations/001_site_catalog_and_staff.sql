-- 001 site, catalog and staff identity
-- Derived from docs/SCHEMA.md (table dictionary) and docs/SCHEMA-CONSTRAINTS.md (composite keys, checks, indexes).
-- Clean-room consolidation of documented migrations 001-003, 014 (site team catalog) into one ordered step.
-- Deliberate differences from the prior dictionary are listed in BUILD-LOG.md.

BEGIN;

CREATE TYPE dispatch_mode AS ENUM ('MANUAL', 'COPILOT', 'FULL_AUTO');
-- SCHEMA.md declared ticket_urgency as (ROUTINE, URGENT, STAT_SPILL) while ticket_tasks used
-- (ROUTINE, URGENT, POSSIBLE_HAZARD). One vocabulary is used here: the task-level hazard value that
-- DATABASE.md queue ordering and the desk UI already rely on.
CREATE TYPE ticket_urgency AS ENUM ('ROUTINE', 'URGENT', 'POSSIBLE_HAZARD');
CREATE TYPE ticket_status AS ENUM (
  'PENDING_APPROVAL', 'UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS',
  'COMPLETED', 'CANCELLED', 'REASSIGNED', 'ON_HOLD', 'CLOSED', 'REOPENED'
);
CREATE TYPE staff_role AS ENUM ('OPERATOR', 'RUNNER', 'SUPERVISOR', 'ADMIN', 'END_USER');
CREATE TYPE shift_status_type AS ENUM ('ON_DUTY', 'BREAK', 'OFF_DUTY');

CREATE TABLE app_schema_migrations (
  version TEXT PRIMARY KEY,
  checksum_sha256 CHAR(64) NOT NULL,
  applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hospital_sites (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_code TEXT NOT NULL UNIQUE CHECK (length(trim(site_code)) > 0),
  display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
  timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hospital_locations (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  parent_id UUID,
  location_code TEXT NOT NULL CHECK (length(trim(location_code)) > 0),
  kind TEXT NOT NULL CHECK (kind IN ('SITE', 'BUILDING', 'FLOOR', 'WARD', 'ROOM', 'BED', 'ZONE', 'SERVICE_POINT')),
  display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
  aliases TEXT[] NOT NULL DEFAULT '{}',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  assignment_zone_code TEXT NOT NULL DEFAULT '',
  UNIQUE (site_id, location_code),
  UNIQUE (id, site_id),
  FOREIGN KEY (parent_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT,
  CHECK (parent_id IS NULL OR parent_id <> id)
);
CREATE INDEX idx_hospital_locations_parent ON hospital_locations (site_id, parent_id, active);

CREATE TABLE hospital_zones (
  id SERIAL PRIMARY KEY,
  name VARCHAR(120) NOT NULL UNIQUE,
  building VARCHAR(100) NOT NULL,
  floor INT NOT NULL DEFAULT 1,
  description TEXT,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE teams (
  id SERIAL PRIMARY KEY,
  name VARCHAR(150) NOT NULL UNIQUE,
  department VARCHAR(150) NOT NULL,
  zone VARCHAR(150) NOT NULL,
  description TEXT,
  leader_name VARCHAR(120),
  member_count INT NOT NULL DEFAULT 1,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Global staff identity rows. Team authority is hospital_site_teams plus staff_assignment_profiles;
-- the prior global staff.team_id mirror is not carried over (see BUILD-LOG.md).
CREATE TABLE staff (
  id SERIAL PRIMARY KEY,
  name VARCHAR(120) NOT NULL,
  role staff_role NOT NULL DEFAULT 'RUNNER',
  department VARCHAR(150) NOT NULL,
  phone_number VARCHAR(30) NOT NULL,
  email VARCHAR(120),
  zone VARCHAR(150),
  shift_status shift_status_type NOT NULL DEFAULT 'ON_DUTY',
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_staff_shift_status ON staff (shift_status, is_active);
CREATE INDEX idx_staff_department ON staff (department);

CREATE TABLE service_catalog (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  service_code TEXT NOT NULL CHECK (length(trim(service_code)) > 0),
  display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
  aliases TEXT[] NOT NULL DEFAULT '{}',
  destination_required BOOLEAN NOT NULL DEFAULT FALSE,
  human_review_required BOOLEAN NOT NULL DEFAULT FALSE,
  required_fields JSONB NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(required_fields) = 'array'),
  team_code TEXT,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (site_id, service_code),
  UNIQUE (id, site_id)
);

CREATE TABLE service_items (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL,
  service_id UUID NOT NULL,
  item_code TEXT NOT NULL CHECK (length(trim(item_code)) > 0),
  display_name TEXT NOT NULL CHECK (length(trim(display_name)) > 0),
  aliases TEXT[] NOT NULL DEFAULT '{}',
  allowed_units TEXT[] NOT NULL DEFAULT '{}',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (service_id, item_code),
  UNIQUE (id, site_id),
  FOREIGN KEY (service_id, site_id) REFERENCES service_catalog(id, site_id) ON DELETE RESTRICT
);

CREATE TABLE staff_accounts (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  staff_id INTEGER NOT NULL REFERENCES staff(id) ON DELETE RESTRICT,
  identity_provider TEXT NOT NULL,
  subject TEXT NOT NULL,
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (identity_provider, subject),
  UNIQUE (site_id, staff_id)
);

CREATE TABLE local_staff_credentials (
  staff_account_id UUID PRIMARY KEY REFERENCES staff_accounts(id) ON DELETE CASCADE,
  login_name TEXT NOT NULL CHECK (length(trim(login_name)) > 0),
  password_hash TEXT NOT NULL CHECK (length(password_hash) > 20),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE UNIQUE INDEX uq_local_staff_login_name_ci ON local_staff_credentials (lower(login_name));

CREATE TABLE hospital_site_teams (
  site_id UUID NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT,
  team_id INTEGER NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
  display_name VARCHAR(150) NOT NULL,
  department VARCHAR(150) NOT NULL DEFAULT '',
  zone VARCHAR(150) NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  version INTEGER NOT NULL DEFAULT 1 CHECK (version > 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (site_id, team_id)
);
CREATE UNIQUE INDEX uq_hospital_site_teams_display_name ON hospital_site_teams (site_id, lower(display_name));

COMMIT;
