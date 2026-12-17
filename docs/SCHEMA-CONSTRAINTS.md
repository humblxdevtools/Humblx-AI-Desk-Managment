# Relational invariants and storage history

Read the current-rule overrides below first. The inventory records when definitions first appeared and when later migrations replaced them. Inline field rules remain in the [table dictionary](SCHEMA.md).

## Current-rule overrides

- Migration 011 replaces the original voice_media duration check with 1–300,000ms when present. Voice turns retain their separate 30-second limit. The byte limit on that upload path is 10 MiB.
- Migration 012 updates the notification staff membership foreign key. Enforce site membership at read/delivery/mutation and preserve the recorded legacy recipient identity design.
- Migration 016 preserves saved SLA policy snapshots and defaults all-work-on-hold resolution pausing to false.
- Migration 017 replaces the pending outbox index with an availability index that excludes both delivered and cancelled rows. Exactly one of delivered or cancelled may be set.
- Migration 020 removes ticket-task urgency justification checks. A caller never needs to provide a reason.
- Migration 024 introduces an independent unique display request number. Keep old public references and task UUIDs stable.

## Composite and table constraints

| Migration | Table | Definition |
|---|---|---|
| 002 | `hospital_sites` | `CHECK (length(trim(site_code)) > 0)` |
| 002 | `hospital_sites` | `CHECK (length(trim(display_name)) > 0)` |
| 002 | `hospital_locations` | `UNIQUE (site_id, location_code)` |
| 002 | `hospital_locations` | `UNIQUE (id, site_id)` |
| 002 | `hospital_locations` | `FOREIGN KEY (parent_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT` |
| 002 | `hospital_locations` | `CHECK (length(trim(location_code)) > 0)` |
| 002 | `hospital_locations` | `CHECK (length(trim(display_name)) > 0)` |
| 002 | `hospital_locations` | `CHECK (parent_id IS NULL OR parent_id <> id)` |
| 002 | `service_catalog` | `UNIQUE (site_id, service_code)` |
| 002 | `service_catalog` | `UNIQUE (id, site_id)` |
| 002 | `service_catalog` | `CHECK (length(trim(service_code)) > 0)` |
| 002 | `service_catalog` | `CHECK (length(trim(display_name)) > 0)` |
| 002 | `service_items` | `UNIQUE (service_id, item_code)` |
| 002 | `service_items` | `UNIQUE (id, site_id)` |
| 002 | `service_items` | `FOREIGN KEY (service_id, site_id) REFERENCES service_catalog(id, site_id) ON DELETE RESTRICT` |
| 002 | `service_items` | `CHECK (length(trim(item_code)) > 0)` |
| 002 | `service_items` | `CHECK (length(trim(display_name)) > 0)` |
| 002 | `staff_accounts` | `UNIQUE (identity_provider, subject)` |
| 002 | `staff_accounts` | `UNIQUE (site_id, staff_id)` |
| 002 | `qr_bindings` | `FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT` |
| 002 | `qr_bindings` | `UNIQUE (id, site_id)` |
| 002 | `qr_bindings` | `CHECK (octet_length(token_hash) = 32)` |
| 002 | `qr_bindings` | `CHECK ((revoked_at IS NULL AND revoked_by IS NULL) OR revoked_at IS NOT NULL)` |
| 002 | `intake_sessions` | `UNIQUE (id, site_id)` |
| 002 | `intake_sessions` | `FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT` |
| 002 | `intake_sessions` | `FOREIGN KEY (qr_binding_id, site_id) REFERENCES qr_bindings(id, site_id) ON DELETE RESTRICT` |
| 002 | `intake_sessions` | `CHECK ((session_kind = 'CALLER' AND qr_binding_id IS NOT NULL AND caller_token_hash IS NOT NULL AND staff_account_id IS NULL) OR (session_kind = 'STAFF' AND staff_account_id IS NOT NULL AND caller_token_hash IS NULL))` |
| 002 | `intake_sessions` | `CHECK (expires_at > created_at)` |
| 002 | `intake_sessions` | `CHECK (caller_token_hash IS NULL OR octet_length(caller_token_hash) = 32)` |
| 002 | `intake_drafts` | `UNIQUE (id, site_id)` |
| 002 | `intake_drafts` | `CHECK (confirmed_revision IS NULL OR confirmed_revision = revision)` |
| 002 | `intake_drafts` | `CHECK ((session_id IS NULL AND site_id IS NULL) OR (session_id IS NOT NULL AND site_id IS NOT NULL))` |
| 002 | `intake_drafts` | `FOREIGN KEY (session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT` |
| 002 | `intake_draft_revisions` | `PRIMARY KEY (draft_id, revision)` |
| 002 | `ticket_tasks` | `UNIQUE (ticket_id, task_key)` |
| 002 | `ticket_tasks` | `UNIQUE (id, site_id)` |
| 002 | `ticket_tasks` | `FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE` |
| 002 | `ticket_tasks` | `FOREIGN KEY (service_id, site_id) REFERENCES service_catalog(id, site_id) ON DELETE RESTRICT` |
| 002 | `ticket_tasks` | `FOREIGN KEY (destination_location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT` |
| 002 | `ticket_tasks` | `CHECK (urgency NOT IN ('URGENT','POSSIBLE_HAZARD') OR length(trim(COALESCE(urgency_justification,''))) > 0) — removed by 020` |
| 002 | `ticket_task_items` | `FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE` |
| 002 | `ticket_task_items` | `FOREIGN KEY (item_id, site_id) REFERENCES service_items(id, site_id) ON DELETE RESTRICT` |
| 002 | `ticket_events` | `FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE CASCADE` |
| 002 | `ticket_events` | `FOREIGN KEY (actor_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT` |
| 002 | `delivery_outbox` | `CHECK (delivered_at IS NULL OR claimed_at IS NOT NULL)` |
| 002 | `intake_idempotency` | `PRIMARY KEY (session_id, key)` |
| 002 | `staff_sessions` | `CHECK (expires_at > created_at)` |
| 002 | `tickets` | `ADD CONSTRAINT fk_tickets_location_site FOREIGN KEY (location_id, site_id) REFERENCES hospital_locations(id, site_id) ON DELETE RESTRICT` |
| 002 | `tickets` | `ADD CONSTRAINT fk_tickets_intake_session_site FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT` |
| 002 | `tickets` | `ADD CONSTRAINT fk_tickets_source_draft_site FOREIGN KEY (source_draft_id, site_id) REFERENCES intake_drafts(id, site_id) ON DELETE RESTRICT` |
| 002 | `tickets` | `ADD CONSTRAINT chk_tickets_p2_idempotency_fields CHECK ( request_idempotency_key IS NULL OR (site_id IS NOT NULL AND location_id IS NOT NULL AND intake_session_id IS NOT NULL AND public_ref IS NOT NULL AND request_payload_hash IS NOT NULL AND octet_length(request_payload_hash) = 32) )` |
| 003 | `local_staff_credentials` | `CHECK (length(trim(login_name)) > 0)` |
| 003 | `local_staff_credentials` | `CHECK (length(password_hash) > 20)` |
| 004 | `voice_sessions` | `UNIQUE (id, site_id, intake_session_id)` |
| 004 | `voice_sessions` | `FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT` |
| 004 | `voice_sessions` | `CHECK (language_code IS NULL OR language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$')` |
| 004 | `voice_sessions` | `CHECK ((status = 'ACTIVE' AND ended_at IS NULL) OR (status <> 'ACTIVE' AND ended_at IS NOT NULL))` |
| 004 | `voice_turns` | `UNIQUE (voice_session_id, turn_number)` |
| 004 | `voice_turns` | `UNIQUE (voice_session_id, client_turn_id)` |
| 004 | `voice_turns` | `FOREIGN KEY (voice_session_id, site_id, intake_session_id) REFERENCES voice_sessions(id, site_id, intake_session_id) ON DELETE RESTRICT` |
| 004 | `voice_turns` | `CHECK ((status = 'PROCESSING' AND completed_at IS NULL) OR (status = 'COMPLETE' AND completed_at IS NOT NULL))` |
| 004 | `voice_turns` | `CHECK (source_language_code IS NULL OR source_language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$')` |
| 005 | `voice_media` | `UNIQUE (id, site_id)` |
| 005 | `voice_media` | `FOREIGN KEY (intake_session_id, site_id) REFERENCES intake_sessions(id, site_id) ON DELETE RESTRICT` |
| 005 | `voice_media` | `FOREIGN KEY (draft_id, site_id) REFERENCES intake_drafts(id, site_id) ON DELETE RESTRICT` |
| 005 | `voice_media` | `CHECK (language_code IS NULL OR language_code ~ '^[a-z]{2,3}(-[A-Z]{2})?$')` |
| 005 | `ticket_voice_media` | `PRIMARY KEY (ticket_id, media_id)` |
| 005 | `ticket_voice_media` | `FOREIGN KEY (ticket_id, site_id) REFERENCES tickets(id, site_id) ON DELETE RESTRICT` |
| 005 | `ticket_voice_media` | `FOREIGN KEY (media_id, site_id) REFERENCES voice_media(id, site_id) ON DELETE RESTRICT` |
| 006 | `staff_assignment_profiles` | `UNIQUE (site_id, staff_id)` |
| 006 | `staff_skill_records` | `UNIQUE (site_id, staff_id, skill_code)` |
| 006 | `staff_skill_records` | `CHECK (valid_until IS NULL OR valid_until > valid_from)` |
| 006 | `assignment_service_routes` | `UNIQUE (site_id, service_code)` |
| 006 | `ticket_task_assignments` | `FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE` |
| 006 | `assignment_audit_events` | `FOREIGN KEY (task_id, site_id) REFERENCES ticket_tasks(id, site_id) ON DELETE CASCADE` |
| 008 | `staff_notifications` | `FOREIGN KEY (site_id, staff_id) REFERENCES staff_assignment_profiles(site_id, staff_id) ON DELETE RESTRICT` |
| 009 | `ticket_sla_policies` | `UNIQUE(site_id,service_code,urgency,policy_version)` |
| 009 | `ticket_sla_cycles` | `FOREIGN KEY(ticket_id,site_id) REFERENCES tickets(id,site_id) ON DELETE CASCADE` |
| 009 | `ticket_sla_cycles` | `UNIQUE(ticket_id,cycle_no)` |
| 009 | `ticket_sla_events` | `UNIQUE(cycle_id,event_key)` |
| 010 | `ticket_staff_notes` | `FOREIGN KEY(ticket_id,site_id) REFERENCES tickets(id,site_id) ON DELETE CASCADE` |
| 010 | `operator_ticket_events` | `FOREIGN KEY(ticket_id,site_id) REFERENCES tickets(id,site_id) ON DELETE CASCADE` |
| 011 | `voice_media` | `DROP CONSTRAINT IF EXISTS voice_media_duration_ms_check` |
| 011 | `voice_media` | `ADD CONSTRAINT voice_media_duration_ms_check CHECK (duration_ms BETWEEN 1 AND 300000)` |
| 012 | `staff_notifications` | `DROP CONSTRAINT IF EXISTS staff_notifications_site_id_staff_id_fkey` |
| 014 | `hospital_site_teams` | `PRIMARY KEY (site_id, team_id)` |
| 014 | `staff_assignment_profiles` | `ADD CONSTRAINT staff_assignment_profiles_site_team_fkey FOREIGN KEY(site_id,team_id) REFERENCES hospital_site_teams(site_id,team_id) ON DELETE RESTRICT` |
| 014 | `assignment_service_routes` | `ADD CONSTRAINT assignment_service_routes_site_team_fkey FOREIGN KEY(site_id,team_id) REFERENCES hospital_site_teams(site_id,team_id) ON DELETE RESTRICT` |
| 015 | `operator_ticket_events` | `ADD CONSTRAINT operator_ticket_events_details_object CHECK (jsonb_typeof(details) = 'object')` |
| 017 | `delivery_outbox` | `ADD CONSTRAINT delivery_outbox_cancelled_not_delivered CHECK (cancelled_at IS NULL OR delivered_at IS NULL)` |
| 018 | `voice_call_archives` | `UNIQUE(id,site_id)` |
| 018 | `voice_call_archives` | `FOREIGN KEY(intake_session_id,site_id) REFERENCES intake_sessions(id,site_id)` |
| 018 | `voice_call_archives` | `FOREIGN KEY(draft_id,site_id) REFERENCES intake_drafts(id,site_id)` |
| 018 | `voice_call_segments` | `UNIQUE(call_id,sequence)` |
| 018 | `voice_call_segments` | `FOREIGN KEY(call_id,site_id) REFERENCES voice_call_archives(id,site_id)` |
| 018 | `voice_call_segments` | `CHECK(status<>'AVAILABLE' OR (storage_key IS NOT NULL AND octet_length(sha256)=32 AND byte_length>0 AND duration_ms>0))` |
| 018 | `hospital_recording_policies` | `CHECK(NOT cleanup_enabled OR (policy_mode<>'UNCONFIGURED' AND recording_notice<>'' AND (retention_days IS NOT NULL OR orphan_hours IS NOT NULL)))` |
| 020 | `ticket_tasks` | `DROP CONSTRAINT %I', constraint_name)` |
| 023 | `request_photos` | `UNIQUE(id,site_id)` |
| 023 | `request_photos` | `FOREIGN KEY(intake_session_id,site_id) REFERENCES intake_sessions(id,site_id)` |
| 023 | `draft_request_photos` | `PRIMARY KEY(draft_id,photo_id)` |
| 023 | `draft_request_photos` | `FOREIGN KEY(draft_id,site_id) REFERENCES intake_drafts(id,site_id) ON DELETE CASCADE` |
| 023 | `draft_request_photos` | `FOREIGN KEY(photo_id,site_id) REFERENCES request_photos(id,site_id)` |
| 024 | `tickets` | `ADD CONSTRAINT tickets_request_number_unique UNIQUE(request_number)` |

## Indexes

| Migration | Table | Name | Unique | Columns and predicate |
|---|---|---|---|---|
| 001 | `tickets` | `idx_tickets_status` | No | `(status)` |
| 001 | `tickets` | `idx_tickets_urgency` | No | `(urgency)` |
| 001 | `tickets` | `idx_tickets_department` | No | `(department)` |
| 001 | `tickets` | `idx_tickets_created_at` | No | `(created_at DESC)` |
| 001 | `tickets` | `idx_tickets_parent_compound` | No | `(parent_compound_id) WHERE parent_compound_id IS NOT NULL` |
| 001 | `staff` | `idx_staff_shift_status` | No | `(shift_status, is_active)` |
| 001 | `staff` | `idx_staff_department` | No | `(department)` |
| 001 | `rl_decision_logs` | `idx_rl_decision_logs_ticket` | No | `(ticket_id)` |
| 001 | `rl_decision_logs` | `idx_rl_decision_logs_reward` | No | `(reward_score)` |
| 002 | `hospital_locations` | `idx_hospital_locations_parent` | No | `(site_id, parent_id, active)` |
| 002 | `qr_bindings` | `idx_qr_bindings_location_active` | No | `(site_id, location_id) WHERE revoked_at IS NULL` |
| 002 | `intake_sessions` | `idx_intake_sessions_active` | No | `(site_id, expires_at) WHERE revoked_at IS NULL` |
| 002 | `intake_drafts` | `idx_intake_drafts_expiry` | No | `(expires_at)` |
| 002 | `intake_drafts` | `idx_intake_drafts_session` | No | `(session_id, updated_at DESC)` |
| 002 | `tickets` | `uq_tickets_session_idempotency` | Yes | `(intake_session_id, request_idempotency_key) WHERE intake_session_id IS NOT NULL AND request_idempotency_key IS NOT NULL` |
| 002 | `tickets` | `uq_tickets_public_ref` | Yes | `(public_ref) WHERE public_ref IS NOT NULL` |
| 002 | `tickets` | `idx_tickets_site_location` | No | `(site_id, location_id, created_at DESC)` |
| 002 | `tickets` | `uq_tickets_id_site` | Yes | `(id, site_id)` |
| 002 | `ticket_events` | `idx_ticket_events_ticket` | No | `(ticket_id, created_at)` |
| 002 | `delivery_outbox` | `idx_delivery_outbox_pending` | No | `(available_at, created_at) WHERE delivered_at IS NULL` |
| 002 | `staff_sessions` | `idx_staff_sessions_active` | No | `(staff_account_id, expires_at) WHERE revoked_at IS NULL` |
| 003 | `local_staff_credentials` | `uq_local_staff_login_name_ci` | Yes | `(lower(login_name))` |
| 003 | `staff_sessions` | `uq_staff_sessions_intake_session` | Yes | `(intake_session_id) WHERE intake_session_id IS NOT NULL` |
| 004 | `voice_sessions` | `idx_voice_sessions_scope_active` | No | `(intake_session_id, site_id, last_activity_at DESC) WHERE status = 'ACTIVE'` |
| 004 | `voice_turns` | `idx_voice_turns_session_order` | No | `(voice_session_id, turn_number)` |
| 005 | `voice_media` | `idx_voice_media_session_status` | No | `(intake_session_id, status, uploaded_at DESC)` |
| 005 | `voice_media` | `idx_voice_media_draft` | No | `(draft_id, status) WHERE draft_id IS NOT NULL` |
| 006 | `staff_assignment_profiles` | `idx_staff_assignment_eligibility` | No | `(site_id, team_id, active)` |
| 006 | `staff_skill_records` | `idx_staff_skill_current` | No | `(site_id, staff_id, skill_code, active)` |
| 006 | `ticket_task_assignments` | `idx_ticket_task_one_active_owner` | Yes | `(task_id) WHERE ended_at IS NULL` |
| 006 | `ticket_task_assignments` | `idx_assignment_staff_active` | No | `(site_id, staff_id) WHERE ended_at IS NULL` |
| 006 | `assignment_audit_events` | `idx_assignment_audit_task` | No | `(site_id, task_id, created_at)` |
| 007 | `ticket_tasks` | `idx_ticket_tasks_site_status` | No | `(site_id, created_at DESC)` |
| 008 | `staff_notifications` | `idx_staff_notifications_unread` | No | `(site_id, staff_id, created_at DESC) WHERE read_at IS NULL` |
| 009 | `ticket_sla_policies` | `idx_ticket_sla_one_active_policy` | Yes | `(site_id,service_code,urgency) WHERE active=TRUE` |
| 009 | `ticket_sla_cycles` | `idx_ticket_sla_response_due` | No | `(response_due_at) WHERE response_met_at IS NULL AND resolved_at IS NULL` |
| 009 | `ticket_sla_cycles` | `idx_ticket_sla_resolution_due` | No | `(resolution_due_at) WHERE resolved_at IS NULL` |
| 010 | `ticket_staff_notes` | `idx_ticket_staff_notes_history` | No | `(site_id,ticket_id,created_at)` |
| 010 | `operator_ticket_events` | `idx_operator_ticket_events_history` | No | `(site_id,ticket_id,created_at)` |
| 014 | `hospital_site_teams` | `uq_hospital_site_teams_display_name` | Yes | `(site_id, lower(display_name))` |
| 017 | `delivery_outbox` | `idx_delivery_outbox_ready` | No | `(available_at,created_at) WHERE delivered_at IS NULL AND cancelled_at IS NULL` |
| 018 | `voice_call_archives` | `idx_call_archive_draft` | No | `(site_id,draft_id)` |
| 018 | `voice_media_audit` | `idx_voice_media_audit_site` | No | `(site_id,created_at DESC)` |
| 023 | `request_photos` | `idx_request_photos_session` | No | `(site_id,intake_session_id)` |

## Prior migration responsibilities

| ID | Responsibility |
|---|---|
| 001 | initial schema |
| 002 | durable intake |
| 003 | local staff auth |
| 004 | voice sessions |
| 005 | voice media |
| 006 | assignment operations |
| 007 | assignment task versions |
| 008 | in app notifications |
| 009 | ticket sla |
| 010 | operator ticket workflow |
| 011 | call recording duration |
| 012 | staff notification scope |
| 013 | site scoped staff duty |
| 014 | site team catalog |
| 015 | ticket task correction audit |
| 016 | sla hold pause policy |
| 017 | outbox cancellation |
| 018 | call archive and media policy |
| 019 | assignment retry state |
| 020 | optional urgency reason |
| 021 | caller session policy |
| 022 | assignment work queue |
| 023 | request photos |
| 024 | simple request numbers |
