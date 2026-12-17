# HTTP API, login and resource contracts

Use one same-origin JSON API with scoped binary reads. The [route inventory](API-INVENTORY.md) lists reference paths. ID variables identify server resources. The [candidate JSON Schema](../fixtures/candidate.schema.json) describes model proposals only. New handlers should validate required fields and expose safe errors before mutating state.

## Staff login and demo

| Operation | Request and expected response |
|---|---|
| Staff sign-in | POST /api/v1/staff/sessions with username and password. Return opaque token, expiry and scoped principal with account/session/staff/site IDs, role, name, department and capabilities. Invalid login yields a safe generic error. |
| Staff session read/logout | GET or DELETE /api/v1/staff/sessions/current with bearer credential. Logout is safe to retry. Remove UI identity and old queues; revoke linked staff draft scope. |
| Demo selector | GET /api/v1/demo and POST /api/v1/demo/sessions with the requested allowed role and optional selected runner staff ID. Guard by synthetic site and local mode. Return an actual role session. Refresh visible names/derived pending counts at 30 seconds and on focus without losing the chosen runner. |
| Role gates | Admin handles site configuration, routing, credentials and permitted desk actions. Supervisor/Operator read site requests and use allowed desk writes. Runner reads owned work and uses guarded task actions. Caller gets their own scope only. Apply both route capability and resource-based checks. |
| Local account provisioning | Existing site-member credential updates require authenticated Admin and a site relationship. Runner onboarding is a different transaction and defaults inactive/OFF_DUTY. No public staff registration. |

## QR scope and drafts

| Operation | Contract |
|---|---|
| Exchange QR | POST /api/v1/intake/sessions with qr_token. Resolve active site, binding and location on the server. A fixed room supplies location scope. General Desk yields requires_room_selection with no committed room. GET current validates that scope on entry; POST activity renews only a live valid caller. |
| Draft create and read | POST drafts with source/input/channel and optional locale/context, or GET a current owned draft. Return server ID/revision, canonical tasks, resolution/readiness state, one next question when needed, and original evidence. The backend determines trusted scope and intake mode. |
| Patch or answer | PATCH draft for correction, or POST answers for the exact draft revision/task/path and a stable answer turn. Accept valid typed or reviewed audio answers. Treat generic service clarification as reanalysis with retained source context, leaving the visible bubble as the new answer alone. |
| Confirm | POST confirm with the active revision and applicable confirmation intent. General Desk requires registered delivery room and the exact recap revision. Return current readiness or a usable stale/error state. |
| Commit and recover | POST the current confirmed/current-ready draft with its stable idempotency key. GET submission by that key when save status is uncertain. The response is the durable request and task receipt. Send a confirmed acknowledgement only after success or successful lookup. |
| Tracking and urgent | GET caller list/detail only for the owning session. Urgent POST accepts only its open routine request and is idempotent after success. Record the history and in-app notice in the same logical change. |

### Draft and commit wire fields

| Message | Reference JSON fields |
|---|---|
| Create draft | `transcript`; optional `language_hint`, `demo_location_id` for permitted staff/demo context and `channel`. Valid source labels include `DESK_TYPING`, `QR_TEXT`, `QR_RECORDING` and `QR_CALL`, with `QR_BROWSER` as historical compatibility. |
| Patch draft | `expected_revision`, `task_key`, `field`, optional `item_index`, and the applicable `value` or `quantity`. |
| Submit answer | `expected_revision`, `task_key`, `path`, `answer_text`, `channel`, optional `language`, and `answer_turn_id`. Response includes `draft`, `answer` and `replayed`. |
| Read draft | `draft_id`, `revision`, `schema_version`, `catalog_version`, `source_transcript`, `intake_channel`, `intent`, `tasks`, `readiness`, `missing_fields`, `next_question`, `confirmation_required`, `confirmed_revision` and `commit_allowed`. General Desk carries `requires_room_confirmation`. Provenance and optional provider/model/language reflect actual processing. |
| Question and provenance | Question uses task key, path, reason, visible fallback, optional copy key/args and item index. Keep facts tagged MODEL_CANDIDATE, USER_CONFIRMED, TRUSTED_CONTEXT, CATALOG_RESOLUTION or INFERRED_DEFAULT with evidence. |
| Confirm and commit | Confirm body `expected_revision`. Commit body `expected_revision` and `idempotency_key`. Success returns `draft_id`, `idempotency_key`, `committed_at` and `tickets[]`. Receipt entries include UUID, `public_ref`, `request_number`, status, summary, location, created time and item list. |

Readiness labels are NEEDS_CLARIFICATION, NEEDS_REVIEW, READY_TO_CONFIRM, READY_TO_COMMIT and NO_ACTION. Stable answer/commit keys are scoped by authenticated ownership. Route-level API IDs and headers never grant extra authority.

## Media and work

- Record upload and stateless transcription are separate. Preserve bytes and metadata even when transcribing fails. Provide caller-authorized JPEG/PNG attachment binding, original-file reads, voice media and exact Call speaker segments. Reject missing, expired, unauthorized, invalid or unlinked objects. Use media response type/length and private caching rules.
- Call endpoints create/end a session/archive, attach draft, write sequenced caller and assistant turns, record delivered-playback decisions and serve authorized original segment bytes. Text-only assistant fallback carries no pretend audio. Track captured, served, playable and heard independently.
- Staff list/detail return real persisted parent/task/owner/status/timing/queue projections. Staff corrections, notes and actions check versions, site, roles, reasons and current status. Candidate preview returns explicit exclusion codes and eligible team-scoped names. Re-check hard eligibility inside a manual owner mutation. Admin routing changes atomically update service version, persisted team/skill and displayed department.
- Runner actions identify the exact task, current assignment and expected versions. Start, hold, resume, unable and resolve each enforce valid transitions and current ownership. Keep audit and aggregate status synchronized. Notifications always scope read and mark-read to the authenticated account.

Use predictable error categories for invalid unauthenticated or unauthorized scope, not found, stale revision/version or idempotency conflict, invalid known facts, provider unavailable, upload failure and unknown commit outcome. Never return credentials, unrelated caller data or raw provider error bodies. Preserve the user's input and relevant retry action in the interface.
