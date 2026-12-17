# PostgreSQL table dictionary

Reference inventory of 47 tables observed through migration 024. Write new migrations from this design. The separate [constraint inventory](SCHEMA-CONSTRAINTS.md) records composite keys, checks and indexes; [database design](DATABASE.md) explains storage boundaries and fresh-build scope.

## Enum types

| Type | Stored values |
|---|---|
| `dispatch_mode` | `MANUAL`, `COPILOT`, `FULL_AUTO` |
| `ticket_urgency` | `ROUTINE`, `URGENT`, `STAT_SPILL` |
| `ticket_status` | `PENDING_APPROVAL`, `UNASSIGNED`, `ASSIGNED`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED`, `REASSIGNED`, `ON_HOLD`, `CLOSED`, `REOPENED` |
| `staff_role` | `OPERATOR`, `RUNNER`, `SUPERVISOR`, `ADMIN`, `END_USER` |
| `shift_status_type` | `ON_DUTY`, `BREAK`, `OFF_DUTY` |

## hospital_zones

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `SERIAL` | Required | `PRIMARY KEY` |
| `name` | `VARCHAR(120)` | Required | `NOT NULL UNIQUE` |
| `building` | `VARCHAR(100)` | Required | `NOT NULL` |
| `floor` | `INT` | Required | `NOT NULL DEFAULT 1` |
| `description` | `TEXT` | Optional | — |
| `is_active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## teams

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `SERIAL` | Required | `PRIMARY KEY` |
| `name` | `VARCHAR(150)` | Required | `NOT NULL UNIQUE` |
| `department` | `VARCHAR(150)` | Required | `NOT NULL` |
| `zone` | `VARCHAR(150)` | Required | `NOT NULL` |
| `description` | `TEXT` | Optional | — |
| `leader_name` | `VARCHAR(120)` | Optional | — |
| `member_count` | `INT` | Required | `NOT NULL DEFAULT 1` |
| `is_active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## staff

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `SERIAL` | Required | `PRIMARY KEY` |
| `name` | `VARCHAR(120)` | Required | `NOT NULL` |
| `role` | `staff_role` | Required | `NOT NULL DEFAULT 'RUNNER'` |
| `department` | `VARCHAR(150)` | Required | `NOT NULL` |
| `team_id` | `INT` | Optional | `REFERENCES teams(id) ON DELETE SET NULL` |
| `phone_number` | `VARCHAR(30)` | Required | `NOT NULL` |
| `email` | `VARCHAR(120)` | Optional | — |
| `zone` | `VARCHAR(150)` | Optional | — |
| `shift_status` | `shift_status_type` | Required | `NOT NULL DEFAULT 'ON_DUTY'` |
| `is_active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## tickets

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `version` | `INT` | Required | `NOT NULL DEFAULT 1` |
| `parent_compound_id` | `UUID` | Optional | — |
| `compound_index` | `INT` | Optional | `DEFAULT 1` |
| `compound_total` | `INT` | Optional | `DEFAULT 1` |
| `source` | `dispatch_mode` | Required | `NOT NULL DEFAULT 'FULL_AUTO'` |
| `intake_channel` | `VARCHAR(60)` | Required | `NOT NULL DEFAULT 'DESK_TYPING'` |
| `caller_extension` | `VARCHAR(30)` | Required | `NOT NULL DEFAULT '4100'` |
| `caller_name` | `VARCHAR(120)` | Optional | — |
| `building` | `VARCHAR(100)` | Required | `NOT NULL DEFAULT 'Main Building'` |
| `floor` | `INT` | Required | `NOT NULL DEFAULT 3` |
| `ward` | `VARCHAR(100)` | Required | `NOT NULL DEFAULT 'General Ward'` |
| `bed_number` | `VARCHAR(60)` | Required | `NOT NULL DEFAULT 'Unspecified'` |
| `department` | `VARCHAR(150)` | Required | `NOT NULL` |
| `items` | `JSONB` | Required | `NOT NULL DEFAULT '[]'::jsonb` |
| `urgency` | `ticket_urgency` | Required | `NOT NULL DEFAULT 'ROUTINE'` |
| `status` | `ticket_status` | Required | `NOT NULL DEFAULT 'ASSIGNED'` |
| `approval_status` | `VARCHAR(60)` | Optional | `DEFAULT 'APPROVED'` |
| `assigned_runner_id` | `INT` | Optional | `REFERENCES staff(id) ON DELETE SET NULL` |
| `assigned_runner_name` | `VARCHAR(120)` | Optional | — |
| `assigned_team` | `VARCHAR(150)` | Optional | — |
| `suggested_runner_id` | `INT` | Optional | `REFERENCES staff(id) ON DELETE SET NULL` |
| `suggested_runner_name` | `VARCHAR(120)` | Optional | — |
| `suggested_team` | `VARCHAR(150)` | Optional | — |
| `confidence_score` | `NUMERIC(5, 4)` | Optional | `DEFAULT 0.9500` |
| `recording_url` | `TEXT` | Optional | — |
| `transcript` | `TEXT` | Required | `NOT NULL` |
| `original_language` | `VARCHAR(50)` | Optional | `DEFAULT 'English'` |
| `original_transcript` | `TEXT` | Optional | — |
| `notes` | `TEXT` | Optional | — |
| `audio_tts_prompt` | `TEXT` | Optional | — |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `acknowledged_at` | `TIMESTAMPTZ` | Optional | — |
| `completed_at` | `TIMESTAMPTZ` | Optional | — |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `site_id` | `UUID` | Optional | `REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `location_id` | `UUID` | Optional | — |
| `intake_session_id` | `UUID` | Optional | `REFERENCES intake_sessions(id) ON DELETE RESTRICT` |
| `source_draft_id` | `UUID` | Optional | `REFERENCES intake_drafts(id) ON DELETE RESTRICT` |
| `public_ref` | `TEXT` | Optional | — |
| `request_idempotency_key` | `UUID` | Optional | — |
| `request_payload_hash` | `BYTEA` | Optional | — |
| `created_by_staff` | `UUID` | Optional | `REFERENCES staff_accounts(id) ON DELETE RESTRICT` |
| `request_number` | `BIGINT` | Required | `DEFAULT nextval('request_number_sequence')` |

## rl_decision_logs

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Optional | `REFERENCES tickets(id) ON DELETE CASCADE` |
| `state_vector` | `JSONB` | Required | `NOT NULL` |
| `suggested_department` | `VARCHAR(150)` | Required | `NOT NULL` |
| `suggested_runner_id` | `INT` | Optional | — |
| `final_operator_department` | `VARCHAR(150)` | Required | `NOT NULL` |
| `final_operator_runner_id` | `INT` | Optional | — |
| `reward_score` | `NUMERIC(4, 2)` | Required | `NOT NULL` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## app_schema_migrations

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `version` | `TEXT` | Required | `PRIMARY KEY` |
| `checksum_sha256` | `CHAR(64)` | Required | `NOT NULL` |
| `applied_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## hospital_sites

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_code` | `TEXT` | Required | `NOT NULL UNIQUE` |
| `display_name` | `TEXT` | Required | `NOT NULL` |
| `timezone` | `TEXT` | Required | `NOT NULL DEFAULT 'Asia/Kolkata'` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## hospital_locations

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `parent_id` | `UUID` | Optional | — |
| `location_code` | `TEXT` | Required | `NOT NULL` |
| `kind` | `TEXT` | Required | `NOT NULL CHECK (kind IN ('SITE','BUILDING','FLOOR','WARD','ROOM','BED','ZONE','SERVICE_POINT'))` |
| `display_name` | `TEXT` | Required | `NOT NULL` |
| `aliases` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `BIGINT` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `assignment_zone_code` | `TEXT` | Required | `NOT NULL DEFAULT ''` |

## service_catalog

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `service_code` | `TEXT` | Required | `NOT NULL` |
| `display_name` | `TEXT` | Required | `NOT NULL` |
| `aliases` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `destination_required` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `human_review_required` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `required_fields` | `JSONB` | Required | `NOT NULL DEFAULT '[]'::jsonb CHECK (jsonb_typeof(required_fields) = 'array')` |
| `team_code` | `TEXT` | Optional | — |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `BIGINT` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## service_items

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `service_id` | `UUID` | Required | `NOT NULL` |
| `item_code` | `TEXT` | Required | `NOT NULL` |
| `display_name` | `TEXT` | Required | `NOT NULL` |
| `aliases` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `allowed_units` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `BIGINT` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## staff_accounts

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `identity_provider` | `TEXT` | Required | `NOT NULL` |
| `subject` | `TEXT` | Required | `NOT NULL` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## qr_bindings

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `location_id` | `UUID` | Required | `NOT NULL` |
| `token_hash` | `BYTEA` | Required | `NOT NULL UNIQUE` |
| `label` | `TEXT` | Required | `NOT NULL` |
| `issued_by` | `UUID` | Optional | `REFERENCES staff_accounts(id) ON DELETE RESTRICT` |
| `issued_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `revoked_at` | `TIMESTAMPTZ` | Optional | — |
| `revoked_by` | `UUID` | Optional | `REFERENCES staff_accounts(id) ON DELETE RESTRICT` |
| `revocation_reason` | `TEXT` | Optional | — |
| `version` | `BIGINT` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |

## intake_sessions

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `location_id` | `UUID` | Optional | — |
| `qr_binding_id` | `UUID` | Optional | — |
| `caller_token_hash` | `BYTEA` | Optional | `UNIQUE` |
| `staff_account_id` | `UUID` | Optional | `REFERENCES staff_accounts(id) ON DELETE RESTRICT` |
| `session_kind` | `TEXT` | Required | `NOT NULL CHECK (session_kind IN ('CALLER','STAFF'))` |
| `capability` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `expires_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |
| `revoked_at` | `TIMESTAMPTZ` | Optional | — |
| `last_seen_at` | `TIMESTAMPTZ` | Optional | — |
| `last_activity_at` | `TIMESTAMPTZ` | Required | `DEFAULT NOW()` |

## intake_drafts

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Optional | `REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `session_id` | `UUID` | Optional | `REFERENCES intake_sessions(id) ON DELETE RESTRICT` |
| `revision` | `INTEGER` | Required | `NOT NULL CHECK (revision > 0)` |
| `schema_version` | `TEXT` | Required | `NOT NULL` |
| `catalog_version` | `TEXT` | Required | `NOT NULL` |
| `draft_json` | `JSONB` | Required | `NOT NULL CHECK (jsonb_typeof(draft_json) = 'object')` |
| `confirmed_revision` | `INTEGER` | Optional | — |
| `expires_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW() + INTERVAL '24 hours'` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |

## intake_draft_revisions

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `draft_id` | `UUID` | Required | `NOT NULL REFERENCES intake_drafts(id) ON DELETE CASCADE` |
| `revision` | `INTEGER` | Required | `NOT NULL CHECK (revision > 0)` |
| `draft_json` | `JSONB` | Required | `NOT NULL CHECK (jsonb_typeof(draft_json) = 'object')` |
| `changed_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## ticket_tasks

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Required | `NOT NULL REFERENCES tickets(id) ON DELETE CASCADE` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `task_key` | `TEXT` | Required | `NOT NULL` |
| `service_id` | `UUID` | Optional | `REFERENCES service_catalog(id) ON DELETE RESTRICT` |
| `request_summary` | `TEXT` | Required | `NOT NULL` |
| `urgency` | `TEXT` | Required | `NOT NULL CHECK (urgency IN ('ROUTINE','URGENT','POSSIBLE_HAZARD'))` |
| `urgency_justification` | `TEXT` | Optional | — |
| `destination_location_id` | `UUID` | Optional | — |
| `instructions` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `human_attention_required` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `last_assignment_attempt_at` | `TIMESTAMPTZ` | Optional | — |

## ticket_task_items

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `task_id` | `UUID` | Required | `NOT NULL REFERENCES ticket_tasks(id) ON DELETE CASCADE` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `item_id` | `UUID` | Optional | `REFERENCES service_items(id) ON DELETE RESTRICT` |
| `reported_name` | `TEXT` | Required | `NOT NULL` |
| `quantity` | `NUMERIC(12,3)` | Required | `NOT NULL CHECK (quantity > 0)` |
| `unit` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## ticket_events

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Required | `NOT NULL REFERENCES tickets(id) ON DELETE CASCADE` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `actor_session_id` | `UUID` | Optional | — |
| `event_type` | `TEXT` | Required | `NOT NULL` |
| `from_version` | `INTEGER` | Optional | — |
| `to_version` | `INTEGER` | Required | `NOT NULL CHECK (to_version > 0)` |
| `payload` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## delivery_outbox

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `aggregate_type` | `TEXT` | Required | `NOT NULL` |
| `aggregate_id` | `UUID` | Required | `NOT NULL` |
| `event_type` | `TEXT` | Required | `NOT NULL` |
| `payload` | `JSONB` | Required | `NOT NULL CHECK (jsonb_typeof(payload) = 'object')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `available_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `claimed_at` | `TIMESTAMPTZ` | Optional | — |
| `delivered_at` | `TIMESTAMPTZ` | Optional | — |
| `attempt_count` | `INTEGER` | Required | `NOT NULL DEFAULT 0 CHECK (attempt_count >= 0)` |
| `last_error_code` | `TEXT` | Optional | — |
| `cancelled_at` | `TIMESTAMPTZ` | Optional | — |
| `cancellation_reason` | `TEXT` | Optional | — |

## intake_idempotency

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `session_id` | `UUID` | Required | `NOT NULL REFERENCES intake_sessions(id) ON DELETE RESTRICT` |
| `key` | `UUID` | Required | `NOT NULL` |
| `payload_hash` | `BYTEA` | Required | `NOT NULL CHECK (octet_length(payload_hash) = 32)` |
| `response_json` | `JSONB` | Optional | — |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## staff_sessions

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `staff_account_id` | `UUID` | Required | `NOT NULL REFERENCES staff_accounts(id) ON DELETE CASCADE` |
| `token_hash` | `BYTEA` | Required | `NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32)` |
| `capability` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `expires_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |
| `revoked_at` | `TIMESTAMPTZ` | Optional | — |
| `last_seen_at` | `TIMESTAMPTZ` | Optional | — |
| `intake_session_id` | `UUID` | Optional | `REFERENCES intake_sessions(id) ON DELETE CASCADE` |

## local_staff_credentials

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `staff_account_id` | `UUID` | Required | `PRIMARY KEY REFERENCES staff_accounts(id) ON DELETE CASCADE` |
| `login_name` | `TEXT` | Required | `NOT NULL` |
| `password_hash` | `TEXT` | Required | `NOT NULL` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## voice_sessions

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `intake_session_id` | `UUID` | Required | `NOT NULL` |
| `language_code` | `TEXT` | Optional | — |
| `status` | `TEXT` | Required | `NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','ENDED','EXPIRED'))` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `ended_at` | `TIMESTAMPTZ` | Optional | — |
| `last_activity_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## voice_turns

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `voice_session_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `intake_session_id` | `UUID` | Required | `NOT NULL` |
| `turn_number` | `INTEGER` | Required | `NOT NULL CHECK (turn_number > 0)` |
| `client_turn_id` | `UUID` | Required | `NOT NULL` |
| `audio_sha256` | `BYTEA` | Required | `NOT NULL CHECK (octet_length(audio_sha256) = 32)` |
| `transcript_original` | `TEXT` | Optional | — |
| `source_language_code` | `TEXT` | Optional | — |
| `stt_provider` | `TEXT` | Optional | — |
| `stt_model` | `TEXT` | Optional | — |
| `provider_request_id` | `TEXT` | Optional | — |
| `audio_duration_ms` | `INTEGER` | Required | `NOT NULL CHECK (audio_duration_ms BETWEEN 1 AND 30000)` |
| `provider_latency_ms` | `INTEGER` | Optional | — |
| `usage_json` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(usage_json) = 'object')` |
| `status` | `TEXT` | Required | `NOT NULL CHECK (status IN ('PROCESSING','COMPLETE'))` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `completed_at` | `TIMESTAMPTZ` | Optional | — |

## voice_media

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `intake_session_id` | `UUID` | Required | `NOT NULL` |
| `storage_key` | `UUID` | Required | `NOT NULL UNIQUE` |
| `sha256` | `BYTEA` | Required | `NOT NULL CHECK (octet_length(sha256) = 32)` |
| `media_type` | `TEXT` | Required | `NOT NULL CHECK (media_type IN ('audio/webm','audio/ogg','audio/mp4','audio/wav'))` |
| `byte_length` | `BIGINT` | Required | `NOT NULL CHECK (byte_length BETWEEN 1 AND 10485760)` |
| `duration_ms` | `INTEGER` | Required | `NOT NULL CHECK (duration_ms BETWEEN 1 AND 30000)` |
| `original_transcript` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `language_code` | `TEXT` | Optional | — |
| `draft_id` | `UUID` | Optional | — |
| `status` | `TEXT` | Required | `NOT NULL DEFAULT 'UPLOADED' CHECK (status IN ('UPLOADED','ATTACHED','COMMITTED','DELETE_PENDING','DELETED'))` |
| `retention_until` | `TIMESTAMPTZ` | Optional | — |
| `uploaded_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `legal_hold` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |

## ticket_voice_media

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `ticket_id` | `UUID` | Required | `NOT NULL` |
| `media_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `associated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## staff_assignment_profiles

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `team_id` | `INTEGER` | Required | `NOT NULL REFERENCES teams(id) ON DELETE RESTRICT` |
| `allowed_zones` | `TEXT[]` | Required | `NOT NULL DEFAULT '{}'` |
| `shift_start` | `TIMESTAMPTZ` | Optional | — |
| `shift_end` | `TIMESTAMPTZ` | Optional | — |
| `capacity` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (capacity BETWEEN 1 AND 100)` |
| `heartbeat_at` | `TIMESTAMPTZ` | Optional | — |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `shift_status` | `shift_status_type` | Required | `DEFAULT 'ON_DUTY'` |

## staff_skill_records

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `skill_code` | `TEXT` | Required | `NOT NULL` |
| `valid_from` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `valid_until` | `TIMESTAMPTZ` | Optional | — |
| `evidence_reference` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## assignment_service_routes

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `service_code` | `TEXT` | Required | `NOT NULL` |
| `team_id` | `INTEGER` | Required | `NOT NULL REFERENCES teams(id) ON DELETE RESTRICT` |
| `required_skill` | `TEXT` | Required | `NOT NULL` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |

## ticket_task_assignments

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `task_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `team_id` | `INTEGER` | Required | `NOT NULL REFERENCES teams(id) ON DELETE RESTRICT` |
| `assignment_version` | `INTEGER` | Required | `NOT NULL CHECK (assignment_version > 0)` |
| `policy_version` | `TEXT` | Required | `NOT NULL` |
| `score_breakdown` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(score_breakdown) = 'object')` |
| `status` | `TEXT` | Required | `NOT NULL CHECK (status IN ('ASSIGNED','ACKNOWLEDGED','IN_PROGRESS','ON_HOLD','RESOLVED','UNABLE_TO_SERVE','STAND_DOWN'))` |
| `assigned_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `acknowledged_at` | `TIMESTAMPTZ` | Optional | — |
| `started_at` | `TIMESTAMPTZ` | Optional | — |
| `resolved_at` | `TIMESTAMPTZ` | Optional | — |
| `ended_at` | `TIMESTAMPTZ` | Optional | — |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## assignment_audit_events

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `task_id` | `UUID` | Required | `NOT NULL` |
| `assignment_id` | `UUID` | Optional | `REFERENCES ticket_task_assignments(id) ON DELETE RESTRICT` |
| `event_type` | `TEXT` | Required | `NOT NULL` |
| `actor_staff_id` | `INTEGER` | Optional | `REFERENCES staff(id) ON DELETE RESTRICT` |
| `payload` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload) = 'object')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## staff_notifications

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `outbox_id` | `UUID` | Required | `NOT NULL UNIQUE REFERENCES delivery_outbox(id) ON DELETE RESTRICT` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `event_type` | `TEXT` | Required | `NOT NULL` |
| `aggregate_id` | `UUID` | Required | `NOT NULL` |
| `payload` | `JSONB` | Required | `NOT NULL CHECK (jsonb_typeof(payload) = 'object')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `read_at` | `TIMESTAMPTZ` | Optional | — |

## ticket_sla_policies

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `service_code` | `TEXT` | Required | `NOT NULL` |
| `urgency` | `TEXT` | Required | `NOT NULL` |
| `policy_version` | `INTEGER` | Required | `NOT NULL CHECK (policy_version > 0)` |
| `response_minutes` | `INTEGER` | Required | `NOT NULL CHECK (response_minutes BETWEEN 1 AND 10080)` |
| `resolution_minutes` | `INTEGER` | Required | `NOT NULL CHECK (resolution_minutes BETWEEN 1 AND 100800)` |
| `reminder_before_minutes` | `INTEGER` | Required | `NOT NULL DEFAULT 0 CHECK (reminder_before_minutes BETWEEN 0 AND 10080)` |
| `escalation_role` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `demo_only` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `pause_resolution_when_all_work_on_hold` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |

## ticket_sla_cycles

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `policy_id` | `UUID` | Required | `NOT NULL REFERENCES ticket_sla_policies(id) ON DELETE RESTRICT` |
| `cycle_no` | `INTEGER` | Required | `NOT NULL CHECK (cycle_no > 0)` |
| `started_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `response_due_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |
| `resolution_due_at` | `TIMESTAMPTZ` | Required | `NOT NULL` |
| `response_met_at` | `TIMESTAMPTZ` | Optional | — |
| `resolved_at` | `TIMESTAMPTZ` | Optional | — |
| `paused_at` | `TIMESTAMPTZ` | Optional | — |
| `accumulated_pause_seconds` | `BIGINT` | Required | `NOT NULL DEFAULT 0 CHECK (accumulated_pause_seconds >= 0)` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## ticket_sla_events

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `cycle_id` | `UUID` | Required | `NOT NULL REFERENCES ticket_sla_cycles(id) ON DELETE CASCADE` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `event_key` | `TEXT` | Required | `NOT NULL` |
| `event_type` | `TEXT` | Required | `NOT NULL` |
| `payload` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(payload)='object')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## ticket_staff_notes

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `body` | `TEXT` | Required | `NOT NULL CHECK (length(body) BETWEEN 1 AND 4000)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## operator_ticket_events

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `ticket_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `actor_staff_id` | `INTEGER` | Required | `NOT NULL REFERENCES staff(id) ON DELETE RESTRICT` |
| `action` | `TEXT` | Required | `NOT NULL` |
| `from_status` | `TEXT` | Required | `NOT NULL` |
| `to_status` | `TEXT` | Required | `NOT NULL` |
| `reason` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `ticket_version` | `INTEGER` | Required | `NOT NULL CHECK (ticket_version>0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `details` | `JSONB` | Required | `NOT NULL DEFAULT '{}'::jsonb` |

## hospital_site_teams

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE RESTRICT` |
| `team_id` | `INTEGER` | Required | `NOT NULL REFERENCES teams(id) ON DELETE RESTRICT` |
| `display_name` | `VARCHAR(150)` | Required | `NOT NULL` |
| `department` | `VARCHAR(150)` | Required | `NOT NULL DEFAULT ''` |
| `zone` | `VARCHAR(150)` | Required | `NOT NULL DEFAULT ''` |
| `active` | `BOOLEAN` | Required | `NOT NULL DEFAULT TRUE` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1 CHECK (version > 0)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## voice_call_archives

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id)` |
| `intake_session_id` | `UUID` | Required | `NOT NULL` |
| `draft_id` | `UUID` | Optional | — |
| `audio_mode` | `TEXT` | Required | `NOT NULL CHECK(audio_mode IN ('NATIVE','SERVER_AUDIO'))` |
| `status` | `TEXT` | Required | `NOT NULL DEFAULT 'ACTIVE' CHECK(status IN ('ACTIVE','ENDED'))` |
| `expected_turn_ids` | `JSONB` | Required | `NOT NULL DEFAULT '[]' CHECK(jsonb_typeof(expected_turn_ids)='array')` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `ended_at` | `TIMESTAMPTZ` | Optional | — |

## voice_call_segments

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `call_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |
| `sequence` | `INTEGER` | Required | `NOT NULL CHECK(sequence BETWEEN 1 AND 128)` |
| `speaker` | `TEXT` | Required | `NOT NULL CHECK(speaker IN ('CALLER','ASSISTANT'))` |
| `text` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `language_code` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `offset_ms` | `INTEGER` | Required | `NOT NULL CHECK(offset_ms BETWEEN 0 AND 300000)` |
| `duration_ms` | `INTEGER` | Required | `NOT NULL CHECK(duration_ms BETWEEN 0 AND 300000)` |
| `storage_key` | `UUID` | Optional | `UNIQUE` |
| `sha256` | `BYTEA` | Optional | — |
| `media_type` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `byte_length` | `INTEGER` | Required | `NOT NULL DEFAULT 0` |
| `provider` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `model` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `status` | `TEXT` | Required | `NOT NULL CHECK(status IN ('AVAILABLE','TEXT_ONLY','DELETE_PENDING','DELETED'))` |
| `playback_state` | `TEXT` | Required | `NOT NULL DEFAULT 'NOT_REPORTED' CHECK(playback_state IN ('NOT_REPORTED','STARTED','COMPLETED','INTERRUPTED','FAILED'))` |
| `played_ms` | `INTEGER` | Required | `NOT NULL DEFAULT 0 CHECK(played_ms BETWEEN 0 AND 300000)` |
| `legal_hold` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## hospital_recording_policies

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `site_id` | `UUID` | Required | `PRIMARY KEY REFERENCES hospital_sites(id)` |
| `version` | `INTEGER` | Required | `NOT NULL CHECK(version>0)` |
| `policy_mode` | `TEXT` | Required | `NOT NULL CHECK(policy_mode IN ('UNCONFIGURED','SYNTHETIC','HOSPITAL_APPROVED'))` |
| `policy_reference` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `recording_notice` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `retention_days` | `INTEGER CHECK(retention_days BETWEEN 1 AND 3650)` | Optional | — |
| `orphan_hours` | `INTEGER CHECK(orphan_hours BETWEEN 1 AND 8760)` | Optional | — |
| `cleanup_enabled` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `include_existing` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `urgent_help_label` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `urgent_help_phone` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `effective_from` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_by` | `INTEGER` | Optional | `REFERENCES staff(id)` |

## voice_media_audit

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `BIGSERIAL` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id)` |
| `actor_staff_id` | `INTEGER` | Optional | `REFERENCES staff(id)` |
| `object_type` | `TEXT` | Required | `NOT NULL` |
| `object_id` | `UUID` | Optional | — |
| `action` | `TEXT` | Required | `NOT NULL` |
| `reason` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `payload` | `JSONB` | Required | `NOT NULL DEFAULT '{}'` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## voice_media_objects

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id)` |
| `storage_key` | `UUID` | Required | `NOT NULL UNIQUE` |
| `status` | `TEXT` | Required | `NOT NULL DEFAULT 'STAGED' CHECK(status IN ('STAGED','CLAIMED','DELETE_PENDING','DELETED'))` |
| `legal_hold` | `BOOLEAN` | Required | `NOT NULL DEFAULT FALSE` |
| `original_transcript` | `TEXT` | Required | `NOT NULL DEFAULT ''` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## hospital_caller_session_policies

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `site_id` | `UUID` | Required | `PRIMARY KEY REFERENCES hospital_sites(id) ON DELETE CASCADE` |
| `idle_timeout_hours` | `INTEGER` | Required | `NOT NULL DEFAULT 24 CHECK (idle_timeout_hours BETWEEN 1 AND 720)` |
| `version` | `INTEGER` | Required | `NOT NULL DEFAULT 1` |
| `updated_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |
| `updated_by` | `INTEGER` | Optional | `REFERENCES staff(id)` |

## caller_session_policy_events

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY DEFAULT gen_random_uuid()` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id) ON DELETE CASCADE` |
| `version` | `INTEGER` | Required | `NOT NULL` |
| `idle_timeout_hours` | `INTEGER` | Required | `NOT NULL` |
| `actor_staff_id` | `INTEGER` | Optional | `REFERENCES staff(id)` |
| `created_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## request_photos

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `id` | `UUID` | Required | `PRIMARY KEY` |
| `site_id` | `UUID` | Required | `NOT NULL REFERENCES hospital_sites(id)` |
| `intake_session_id` | `UUID` | Required | `NOT NULL` |
| `storage_key` | `UUID` | Required | `NOT NULL UNIQUE` |
| `file_name` | `TEXT` | Required | `NOT NULL` |
| `media_type` | `TEXT` | Required | `NOT NULL CHECK(media_type IN ('image/jpeg','image/png'))` |
| `byte_length` | `INTEGER` | Required | `NOT NULL CHECK(byte_length BETWEEN 1 AND 8388608)` |
| `width` | `INTEGER` | Required | `NOT NULL` |
| `height` | `INTEGER` | Required | `NOT NULL` |
| `sha256` | `BYTEA` | Required | `NOT NULL` |
| `uploaded_at` | `TIMESTAMPTZ` | Required | `NOT NULL DEFAULT NOW()` |

## draft_request_photos

| Field | PostgreSQL type | Nullability | Inline default, key or reference |
|---|---|---|---|
| `draft_id` | `UUID` | Required | `NOT NULL` |
| `photo_id` | `UUID` | Required | `NOT NULL` |
| `site_id` | `UUID` | Required | `NOT NULL` |

## Derived queue and request numbers

The assignment_work_queue view projects task_id, site_id, staff_id, queue_position and queue_size. Order and eligibility are defined in [Database design](DATABASE.md). A sequence provides the simple request_number starting at 1001. The sequence is a separate display identity and may contain gaps.
