# BUILD-LOG

Dated rebuild evidence for the Hospital AI Desk clean-room build. One entry per gate, written from
what actually ran. Prior-prototype results live in `docs/` and are never reused as this build's results.

---

## 2026-12-17 - Gate M0 Foundation (complete)

**Commit:** `05462fd` - "Gate M0: foundation, isolated stack, schema, seed and same-origin shell"
**Build:** `05462fd-20261217181106`
**Scope:** fresh repo, isolated stack, migrations from the dictionary, synthetic seed, same-origin
service with `/healthz` and `/demo`. No product behavior yet.

### Changes

- Git repository initialized in `DeskFirework.ai` (`main`), with the existing `.gitignore` keeping
  `.private-visual-reference/`, `.private-nexus-proof/`, `.local/`, `.env*` and build output out of history.
- `docker-compose.yml`: PostgreSQL 15-alpine as `deskfirework_postgres_local`, project
  `deskfirework-local`, database `deskfirework_demo`, bound to `127.0.0.1:25432`, volume
  `deskfirework_pgdata`. The predecessor container on `127.0.0.1:15432` is untouched and unreferenced.
- `db/migrations/` 001-008: 46 tables, 1 view and 5 enum types derived from `docs/SCHEMA.md` and
  `docs/SCHEMA-CONSTRAINTS.md`.
- `scripts/Invoke-Migrations.ps1`: ordered, checksummed apply with per-file version record.
- `scripts/Test-SchemaDictionary.ps1`: compares the live schema with the dictionary column by column.
- `backend/`: Go 1.22 module `localhost/deskfirework` - config, store, HTTP API and the seed command.
- `frontend/`: Vite + React 18 + React Router 6 shell. `/demo` implements U01 (guarded synthetic role
  entry); every other documented route mounts an honest "not implemented yet" surface so deep links resolve.
- `scripts/Start-LocalDemo.ps1`: builds the bundle and service with a build id and waits for `/healthz`.
- `.env.example` documents configuration; no credential is committed.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Fresh-db apply | `scripts/Invoke-Migrations.ps1` | 8 migrations applied on an empty database |
| Re-apply | `scripts/Invoke-Migrations.ps1` | 8 skipped, 0 applied - idempotent, checksums matched |
| Schema vs dictionary | `scripts/Test-SchemaDictionary.ps1` | `schema matches dictionary: 47 tables, 489 columns, 0 unexpected differences` (11 documented omissions) |
| Live objects | `psql` catalog query | 46 tables, 470 columns, 126 indexes, 276 constraints, 1 view, 5 enum types |
| Seed | `go run ./cmd/seed -fixtures ../fixtures` | 1 site, 4 zones, 12 locations, 8 teams, 8 site teams, 12 services, 8 items, 29 staff, 26 profiles, 40 skills, 4 accounts, 12 routes, 2 policies |
| Service start | `scripts/Start-LocalDemo.ps1 -SkipBrowserBuild` | `ready=true database=connected migrations=8 spa=true` |
| Runtime smoke | `GET /healthz` | 200 `application/json` |
| Runtime smoke | `GET /api/v1/demo` | 200 JSON: synthetic site `p4-synthetic-demo`, 12 locations, 12 services, 8 active teams, 4 roles marked unavailable |
| SPA deep link | `GET /demo`, `GET /operator/tickets` | 200 `text/html` (bundle served for both) |
| Browser render | integrated browser at `http://127.0.0.1:18080/demo` | U01 renders the synthetic notice, four role cards with their honest "gate M1" reason, seeded counts (12 locations, 12 services, 8 active teams) and the build id `05462fd-20261217181106` |
| API boundary | `GET /api/v1/unknown` | 404 `application/json` - unknown API paths never receive HTML |
| Isolation | `Select-String 15432|hospital_postgres` over new code | none |
| Go hygiene | `go build ./...`, `go vet ./...`, `gofmt -l .` | clean |

### Deliberate differences from the prior dictionary (recorded, not accidental)

1. **One urgency vocabulary.** `docs/SCHEMA.md` declared enum `ticket_urgency` = `ROUTINE, URGENT,
   STAT_SPILL` while `ticket_tasks.urgency` used `ROUTINE, URGENT, POSSIBLE_HAZARD`, and
   `docs/DATABASE.md` queue ordering says "possible hazard". This build uses
   `ticket_urgency = ROUTINE | URGENT | POSSIBLE_HAZARD` everywhere. Handler-visible, so it needs an
   owner decision if the product wants `STAT_SPILL` back.
2. **Retired surfaces dropped** (allowed by `docs/DATABASE.md` "Fresh-build treatment of compatibility
   fields"): table `rl_decision_logs`; `staff.team_id`; on `tickets`: `caller_extension`,
   `assigned_runner_id/name/team`, `suggested_runner_id/name/team`, `recording_url`, `audio_tts_prompt`.
   `ticket_task_assignments` is the single owner authority. 11 surfaces omitted, listed by the schema test.
3. **Migration consolidation.** The dictionary's migrations 001-024 are re-expressed as 8 ordered files.
   Every documented constraint and index is present; only the file boundaries differ, because the
   intermediate deltas for some prior migrations are not recoverable from the dictionary.
4. **Seed-derived values** where the fixtures are silent: desk identities `Synthetic Admin/Operator/
   Supervisor` (the roster fixture contains 26 runners only); staff `phone_number` synthetic
   placeholders; `teams.department` trimmed from team names; service display labels for the three
   services absent from `catalog-request-words.json` (`LINEN_DELIVERY` -> "Linen delivery",
   `HK_ROOM_SUPPLY_DELIVERY` -> "Room supply delivery", `PORTER_EQUIPMENT` -> "Equipment transport").
   `GENERAL_DESK` is seeded as a `SERVICE_POINT`; its `requires_room_selection` flag has no column and is
   evaluated at intake in M1.
5. **Store as URL, not DSN string** and timezone `Asia/Kolkata` carried from the fixture site.

### Failures encountered and fixed

- `git` refused the repository with "dubious ownership" (workspace owned by another SID); fixed with a
  scoped `safe.directory` entry.
- First migration run failed with `null value in column "aliases"` - `pq.Array(nil)` serializes as NULL;
  replaced with a nil-safe `textArray` helper.
- `scripts/Start-LocalDemo.ps1` aborted before the first commit (`git rev-parse HEAD` on an empty repo);
  now degrades to `uncommitted`.
- PowerShell read a UTF-8 em dash as ANSI and broke the script terminator; all `.ps1` files are ASCII.

### Limitations (honest state at this gate)

- No request, task, assignment, media or notification row exists; `assignment_work_queue` is empty.
- Role sessions, QR issue/revoke, drafts, clarification, commit, runner lifecycle: all gate M1.
- Browser verification so far is the HTTP/deep-link level; responsive widths, keyboard and screen-reader
  checks belong to the M5 visual-parity gate.
- No provider call, no paid capability and no external alert is configured or exercised.
- Owner UAT for these 51 acceptance cases remains PENDING; nothing here passes them.

### Next step

Gate **M1 - Trust and two request paths**: staff login and guarded synthetic access, signed/revocable QR,
caller scope renewal, manual and fixed-room typed revisioned draft with commit, and the desk-to-runner
lifecycle for the Room 203 towel walk-through.

---

## 2026-12-17 - Gate M1 Trust and two request paths (complete)

**Build:** `d0a0cac-20261217224403`
**Scope:** staff and caller sessions, QR issue/revoke, the shared draft pipeline with answers, confirmation
and idempotent commit, dispatch with the balanced-queue policy, the runner lifecycle, desk reads and
escalation, plus the screens for all of it.

### Changes

- `internal/auth`-equivalent session logic in `internal/store/staff.go` and `internal/store/qr.go`: opaque
  bearer tokens (SHA-256 digests, never the raw value), per-role capabilities, staff + caller session
  records, guarded synthetic role sessions, logout that revokes both session rows.
- `internal/intake`: deterministic catalog-rule extractor (alias phrases, longest-match item aliases, distinctive-token
  fallback needing two tokens or one plus a fault word, explicit quantity parsing, stock depletion, urgency
  classification, attribute inference for repairs and spills) and the readiness/question evaluator.
- `internal/store/draft.go`: revision-checked draft create/patch/answer/confirm and a single-transaction
  commit that writes tickets, tasks, items, events, assignment and the idempotency record together.
- `internal/store/dispatch.go`: eligibility (team, skill validity window, zone, duty, 120-second presence,
  usable capacity) and balanced ranking (normalized reserved load + workload ÷ 10 + 7-day count × 2), runner
  actions with queue-head and one-in-progress rules, parent status aggregation.
- `internal/store/tickets.go`: caller tracking, desk list/detail with the event timeline, dashboard counts,
  caller-initiated urgent escalation, in-app notification bell and read state.
- `internal/httpapi`: 30 mounted M1 routes across `/api/v1/staff`, `/admin`, `/intake`, `/operator`,
  `/runner`; bearer middleware, capability checks, stable error categories.
- Migrations unchanged (8 files). The seed now provisions a local credential for every synthetic identity
  and appends the walk-through aliases.
- Browser bundle: `/login`, `/request` (caller chat, read-only Record/Call with honest labels), `/manual`,
  `/operator/tickets`, `/runner`, `/admin`, plus the shared staff shell with the notification bell.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Unit tests | `go test ./internal/intake/... ./internal/dispatch/...` | 12 intake + 7 dispatch tests pass |
| Session tests | `go test ./internal/store/...` (isolated DB) | 2 tests pass: staff session round trip, caller renewal + revocation |
| End-to-end | `go test ./internal/httpapi/...` (isolated DB) | 1 integration test, 40+ assertions, passes |
| Full suite | `go test ./... -count=1` | all packages ok (25 test functions) |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| Runtime | `GET /healthz` | `ready=true database=connected migrations=8 build=d0a0cac-20261217224403` |
| Browser | `/demo` → Runner identity list | 26 seeded runners with live pending counts |
| Browser | `/request?qr=…` → “Please bring towels” | one question: “How many towel should we bring?”, item `Towel` with catalog unit, composer cleared |
| Browser | answer “2” | request saved automatically (#1002), receipt and session tracking rendered |
| Browser | `/runner` as Demo Linen B | queue `#1003 · ASSIGNED · queue 1/1 · 2 × Towel (piece)` |
| Browser | Start → Resolve with note | In-progress empty, queue clear |
| API | caller view of the resolved request | `status=COMPLETED`, item `1 × Blanket` preserved |
| API | desk detail #1003 | events `REQUEST_SAVED → TASK_start → TASK_resolve` |
| API | dashboard | total 3, completed 1, unassigned 1, assigned 1 |
| API | urgent on a completed request | `409` — a finished request cannot be raised |

### Integration coverage (one test, real database)

Guarded demo entry and capability separation (operator cannot issue QR), QR issue → exchange → caller scope,
revocation ending new sessions, fixed-room typed request with one question, stale revision `409`, answer,
commit `201`, replay with the same key `200` and the same receipt, submission lookup by key, caller-scope
isolation (another session gets `404`), automatic assignment, non-owner `404`, resolve-before-start `409`,
second start `409`, resolve without a note `400`, parent completion after the only child resolves, General
Desk (quantity before room, floor code and unknown room refused, `READY_TO_CONFIRM`, commit refused before
confirmation, corrected room saved), manual intake (review then confirm), desk list/detail/dashboard,
urgent escalation on an open request and refusal on a finished one, notification delivery and read, unknown
content staying `NO_ACTION` with no invented task, QR revocation, staff logout, and credential login with a
wrong password refused.

### Deliberate differences and additions at this gate

1. **Deterministic extractor instead of a provider call.** The contract requires the model to propose facts and
   the server to validate them; the same validation path now runs behind a catalog-rule extractor, so a
   provider adapter can be added later without changing validation, readiness or commit.
2. **`idempotency_key` must be a UUID** on the wire, because both stored columns (`intake_idempotency.key`,
   `tickets.request_idempotency_key`) are UUID. The browser generates it once per save and reuses it on retry.
3. **Confirmation records the approved revision and does not create a new one.** `commit` therefore uses the
   confirmed revision, and any later edit invalidates the confirmation.
4. **`POST /api/v1/admin/synthetic/presence`** is a new demo affordance (admin + demo mode only): the
   eligibility window is 120 seconds, so an interactive demo states presence explicitly instead of pretending
   runners are live. It is not in the predecessor route inventory.
5. **Seed provisions a credential for every synthetic identity** (29 accounts) and the credential file is now
   a list. Reason: dispatch can assign to any of the 26 runners, so the demonstrable owner must be enterable.
   The four approved aliases keep their published usernames.
6. **Item alias supplement** for the documented walk-through: `WATER_BOTTLE` gains `paani`, `pani`, `पानी`
   and `water`; the fixtures themselves are untouched.
7. **In-app delivery is synchronous.** Assignment, desk-review and escalation write one outbox row per
   recipient and mark it delivered in the same transaction; there is no background worker yet, and no
   external channel is claimed.
8. **Parent status uses the latest assignment per child**, including a closed one, so a resolved child counts
   while one completed child still never completes a compound parent.

### Failures encountered and fixed

- Token digest mismatch: the session and QR digests hashed the raw bytes while lookups hashed the encoded
  token, so every freshly issued session failed to resolve. `newToken` now hashes the token string.
- `pq.Array` was missing for `TEXT[]` parameters and `pq.StringArray` for scans, breaking session creation,
  catalog loading and profile loading.
- Parameter type conflict: one parameter fed both a `ticket_status` column and a text comparison; both are now
  cast explicitly.
- A single outbox row cannot back several notifications (`outbox_id` is unique), so multi-recipient notices now
  write one intent per recipient.
- Draft revisions collided on confirmation (no increment) — revision rows are now written only when the
  revision advances.
- Manual intake was blocked from confirming because confirmation only accepted `READY_TO_CONFIRM`/`READY_TO_COMMIT`.
- Nil-location drafts panicked on a location answer; `ApplyAnswer` now handles a missing location.
- Empty collections were marshalled as `null`, which crashed the caller view; drafts now emit empty arrays and
  the UI guards as well.
- The browser client preferred the caller token for staff routes, so the runner console returned 401; the
  client now prefers the staff token and falls back to the caller token.

### Limitations (honest state at this gate)

- Recorded messages (F3) and the browser Call assistant (F4) are not built: `/request` shows them disabled with
  their gate named. The catalog already accepts `QR_RECORDING`/`QR_CALL`, so no schema change is needed later.
- No provider call runs anywhere: extraction is deterministic, and there is no STT/TTS or audio archive.
- Desk reassignment, assignment candidate preview, notes, dashboard drill-down, SLA cycles, catalog/routing
  editors and policy editors are gate M2. The desk can approve, close and reopen a request.
- Compound splitting is verified by unit tests; the browser check covered single-service requests.
- A resolved request shows the parent status in the caller view; the child's own final state is not yet
  labelled per task there.
- Owner UAT for the 51 acceptance cases remains PENDING, and nothing here passes them.

### Next step

Gate **M2 - Reception and operations**: General Desk recap/correction refinements, compound parent visibility,
persisted routing and catalog editors, queue concurrency and unassigned notifications, request views/dashboard
drill-down, notes, corrections and reassignment.

---

## 2026-12-17 - Gate M2 Reception and operations (complete)

**Scope:** compound aggregate, the dispatch retry interval with notice de-duplication, candidate preview and
manual assignment with stand-down, desk notes and audited corrections, the persisted routing editor, request
views with dashboard drill-down, and the desk screens for all of it.

### Changes

- `internal/dispatch`: `GroupState` (OPEN / PARTIAL / COMPLETED), the 30-second retry throttle decision and the
  remaining-throttle helper, plus the existing parent aggregation.
- `internal/store/operations.go`: compound progress, `AssignmentOptionsFor` (route team, required skill, zone,
  task version, retry clock, eligible candidates and excluded candidates with reason codes), `AssignOwner`
  (reason and version required, the chosen person still passes every hard filter inside the transaction, the
  previous owner is stood down with audit, one active owner), `RetryAssignment` (throttled automatic retry),
  `AddNote`, `CorrectTask` (before/after audit, source untouched), `TeamOptions`, `ServiceRoutes` and
  `UpdateRouting` (active team + a real skill holder, version-locked, audit row).
- Dispatch bookkeeping: every automatic attempt moves `ticket_tasks.last_assignment_attempt_at`, and the desk
  notice is suppressed when one already exists for the current waiting interval.
- `OperatorTickets` gained an attention filter (`open`, `pending_approval`, `unassigned`, `in_progress`,
  `on_hold`, `urgent`, `completed`); `TicketView` carries `compound {index,total,completed,state}`; receipts
  carry the compound group so a caller can follow "1 of 2".
- 9 new routes: assignment candidates, owner, retry, notes, correction, team options, service routes and the
  routing PUT.
- Browser: request workspace with cards/list/board, attention chips, Overview/Activity tabs, the assignment
  dialog (eligible people, excluded reasons, required reason), retry, notes, corrections; a dashboard whose
  metrics open the matching requests; a department-grouped routing editor in Settings; caller-visible compound
  progress.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Unit tests | `go test ./internal/dispatch/...` | 10 tests including the throttle, group state and manual-eligibility checks |
| Integration M2 | `go test ./internal/httpapi/... -run TestGateM2Operations` | passes (30 assertions) |
| Full suite | `go test ./... -count=1` | all packages ok, 30 test functions, order-independent |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| Browser | dashboard | `All 4 · Open 2 · Unassigned tasks 3 · Completed 2` with working drill-down links |
| Browser | requests workspace | attention filter (`Unassigned` → 1), board columns, cards with `Group 1/2` |
| Browser | assignment | route team `Synthetic Linen Team`, skill `LINEN_HANDLING`, zone any, task version 1, retry clock; choosing the last eligible person with a reason changed the owner to `Demo Linen D` |
| Browser | activity | `REQUEST_SAVED → OWNER_CHANGED → STAFF_NOTE → TASK_CORRECTION` on one request |
| Browser | correction | summary and quantity corrected; the caller transcript stayed `2 towels and the AC is not cooling` |
| Browser | routing editor | `ENG_AC_REPAIR` moved from `Synthetic Engineering Team needs HVAC` (v2) to `Synthetic Linen Team needs LINEN_HANDLING` (v3), then restored |
| API | compound partial | one service resolved: parent `COMPLETED`, group `1/2 … PARTIAL`, sibling untouched |
| API | retry throttle | a second automatic attempt inside 30 s is refused, and the desk notice count did not grow in the same interval |

### Deliberate differences and additions at this gate

1. **One submission key per compound save.** `uq_tickets_session_idempotency` allows one ticket per key and
   session, so the first task's ticket carries the key and siblings link through the shared group UUID; the
   replay record lives in `intake_idempotency`.
2. **Routing updates do not write a catalog department.** The dictionary's `service_catalog` has no department
   column (only the legacy `team_code`), and `docs/TRD.md` names `assignment_service_routes` as the single
   routing authority. The route row is written and `team_code` follows the routed team's display name; the
   department shown in the desk views is read from the site team.
3. **Manual assignment re-checks eligibility inside the transaction** and refuses with the same reason codes
   the preview shows, so a desk choice can never bypass team, skill, zone, duty, presence or capacity.
4. **The retry clock is the notice clock.** A desk notice is written once per waiting interval and never
   repeats while the attempt clock is unchanged; a retry inside 30 seconds is `409`.
5. **Corrected items keep a readable label.** The desk view falls back to the stored `reported_name` when an
   item has no catalog link (previously the label rendered empty).

### Failures encountered and fixed

- Compound commit hit `uq_tickets_session_idempotency` (see 1).
- The compound total was missing from receipts, so the caller UI could not show progress.
- `service_catalog.department` does not exist; the routing write and the routes query were corrected.
- The desk item label disappeared for items without a catalog link.
- The two integration tests shared one database, so M2's rows broke M1's queue-head assertions; both now reset
  operational rows first and the runner helper drains the queue in order.

### Limitations (honest state at this gate)

- No reassignment *suggestion* beyond the deterministic ranking, no notes editing or deletion, no SLA cycles,
  escalation recipients, policy editors or catalog item editing.
- Dashboard metrics are counts from persisted rows only: no cohorts, percentiles, ETA or SLA breach claims.
- Recorded messages (M3) and the browser Call assistant (M4) remain unbuilt, as at M1.
- Owner UAT for the 51 acceptance cases is still PENDING.

### Next step

Gate **M3 - Original Record and photo**: capture, review and idle stop, private upload and original replay,
attachment and caption handling, real metadata and retention boundaries.

---

## 2026-12-17 - Gate M3 Original Record and photo (complete)

**Scope:** the caller's recorded message end to end (capture, inactivity stop, review, private upload,
attachment, commit association, scoped replay), reference photos with caption, and the recording policy and
retention boundary that governs both.

### Changes

- `internal/media`: private object store under one ignored root (atomic put, sha256, byte length, UUID keys
  validated as path segments), WAV duration read from the header, PNG/JPEG dimensions read from the header,
  container sniffing that refuses a mislabelled upload, and a `Disabled` store so a misconfigured root reports
  itself instead of panicking.
- `internal/store/media.go`:
  - recording upload with a client-supplied stable media key as the row identity (a retry reconciles),
    declared duration accepted only for non-WAV containers, 10 MiB limit;
  - draft attach in one transaction (media row + new draft revision, earlier confirmation invalidated);
  - private reads scoped to the owning caller session or a verified staff session;
  - photo upload with type, header, size and dedupe-by-key checks, 8 MiB limit, caption through the draft;
  - `DiscardRecording` marks `DELETE_PENDING` and never hard-deletes, refuses a committed original and a legal
    hold, and audits the reason with the policy version;
  - recording policy read/write mirroring the database CHECK (cleanup needs a configured policy, a notice and
    a retention or orphan window), media audit listing, cleanup preview, and a real sweep that only runs when
    the policy enables it.
- Commit now binds attached recordings to the committed request in the same transaction (`ticket_voice_media`,
  status `COMMITTED`); photos stay linked through the source draft.
- 17 new routes: recording upload/discard/transcribe, draft attach for recordings and photos, caller and staff
  media lists and byte reads, caller policy notice, admin policy read/write, audit-backed cleanup preview and
  sweep. `/healthz` now reports media availability and the honest speech capability.
- Browser: caller recorder with microphone acquisition, activity meter, ten-second inactivity stop, review with
  the caller's own words, retry-safe upload, discard, photo attach with caption and attachment list; desk media
  review panel with authorised playback, original-vs-reviewed transcript and photo preview.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Media unit tests | `go test ./internal/media/...` | 5 tests: WAV duration, sniffing, JPEG/PNG dimensions, atomic put with hash equality, key validation |
| Integration M3 | `go test ./internal/httpapi/... -run TestGateM3RecordAndPhoto` | passes (35 assertions) |
| Full suite | `go test ./... -count=1` | 38 test functions, all packages ok |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| HTTP | upload `audio/wav` | parsed duration `2400 ms` from the header even though the client declared `99999`; byte length matches; same key on retry returns the same recording |
| HTTP | refusals | mislabelled audio `400`, oversized payload `413`, wrong container `400`, GIF photo `415`, PNG bytes declared as audio `400` |
| HTTP | transcription | `503 provider_unavailable` with `transcript: null` — no invented text, audio and typed words both preserved |
| HTTP | commit and replay | desk sees the recording as `COMMITTED`, the served bytes hash equal to the uploaded original, the owning caller replays the same bytes |
| HTTP | scoping | a second caller session gets `404` on the first caller's media; a caller token on the staff route gets `401` |
| HTTP | retention | discard with cleanup off yields `DELETE_PENDING` and `has_bytes: true`; a cleanup run is refused `409`; enabling cleanup without a notice `409`; with a policy, the sweep removes only the pending object and leaves the committed original |
| Browser | caller page | recorder, photo input, policy notice and the honest capability line render; photo attach produced `dfw-leak.png · 390×844 · "The leak is under the washbasin"` with dimensions read server-side |
| Browser | recorder failure path | this browser profile has no capture device, so the capture ends honestly: "The capture produced no audio. You can record again or type the request instead." and the typed path still saved the request |

### Deliberate differences and additions at this gate

1. **Wire shape for media.** Recordings and photos are uploaded as raw bodies with `Content-Type` plus
   `X-Media-Key`/`X-Photo-Key` and (for audio) `X-Duration-Ms`. The stored object is therefore exactly the
   caller's bytes, and the client key is the row identity so a retry cannot duplicate it.
2. **The WAV header wins.** A declared duration is only trusted for containers whose length cannot be read
   without decoding (webm/ogg/mp4); `audio/wav` is parsed and the declared value ignored.
3. **Speech review has no provider here**, so `/recordings/transcribe` returns `503` with a clear capability
   label and `transcript: null`. The caller's own words travel as the reviewed transcript, which is what the
   desk reads; nothing pretends a provider ran.
4. **Disk is the caller's, retention is the policy's.** Bytes stay while cleanup is disabled, a legal hold
   always wins, and only a configured policy authorises a sweep.
5. **A disabled media root is a first-class state**: the service refuses to start without it and `/healthz`
   reports it, rather than failing later on the first recording.

### Failures encountered and fixed

- The media store returned nil when its root was unset, which panicked on first use; it now returns a disabled
  store whose every operation reports the configuration failure.
- The recording row was created with a server UUID while retries looked up the client key; the client key is now
  the row identity.
- The draft attach wrote the media row and the revision in two transactions, and a stale closure dropped the
  attachment list; attach is now one transaction with an explicit attachment value.
- Mislabelled audio was accepted when the sniffer returned no type; a declared container must now match the
  sniffed one.
- PNG/JPEG header parsing had an off-by-one loop bound that hid a valid frame marker.
- Inserting the M3 routes dropped `GET /api/v1/intake/tickets`; the M1 suite caught it immediately.

### Limitations (honest state at this gate)

- No continuous Call capture, no server-side audio transcoding, no waveform rendering (the meter is real RMS,
  and no waveform is drawn that would imply measured data).
- No background retention worker: cleanup is an explicit admin action, and the preview is informational.
- The browser recorder needs a real capture device; where none exists the failure is reported and the typed
  path is unaffected. Physical microphone audibility and native-speaker review remain owner gates.
- An item with no catalog link keeps its stored label, so a corrected item reads as it was recorded.
- Owner UAT for the 51 acceptance cases is still PENDING.

### Next step

Gate **M4 - Browser Call**: capability and policy notice, cancellable two-second turns, text fallback, End and
confirmation gates, the original two-speaker archive and saved recap.

---

## 2026-12-17 - Gate M4 Browser Call (complete)

**Scope:** the browser Call assistant end to end: capability notice, turn-taking with cancellable turns and a
text fallback, End call and confirmation gates, a two-speaker archive with honest per-segment status, the recap
the caller confirms, and the desk review of both-speaker originals.

### Changes

- `internal/call`: the turn controller as a pure state machine (two-second quiet window after recognised
  speech, early recognition end resuming the same turn, ten seconds without speech discarding it, the
  30-second speech limit, the five-minute call limit) plus the honest coverage decision
  (`ORIGINAL_AUDIO_COMPLETE`, `PARTIAL`, `TEXT_ONLY`, `LIMITED`) and the recap builder.
- `internal/store/calls.go`: archive creation and load with scope checks, caller turns with retryable stable
  ids and optional bytes, assistant turns that are `AVAILABLE` only when real bytes exist, playback decisions
  recorded separately from audibility, End call with an expected-turn manifest, the recap, the desk archive
  query for a committed request and the staff segment read.
- 11 new routes: call create/read/recap, caller and assistant turns (raw bytes with `X-Turn-Text`),
  assistant-text fallback, playback decision, segment audio for the caller, draft binding, End call, and the
  desk archive list and segment read.
- Browser: `CallPanel` with the capability notice before the microphone, listening/speaking state, mute,
  repeat, cancel turn, typed turns archived identically, End call, and the coverage recap; the desk request
  detail now carries a call archive panel with per-segment playback and the coverage label.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Controller unit tests | `go test ./internal/call/...` | 7 tests: quiet window, silence discard, speech limit, early end, cancel, mute, End gate, coverage states and recap order |
| Integration M4 | `go test ./internal/httpapi/... -run TestGateM4BrowserCall` | passes (30 assertions) |
| Full suite | `go test ./... -count=1` | 47 test functions, all packages ok |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| HTTP | native call | `LIMITED` by design with the reason stated; End call grants save intent |
| HTTP | missing turn | End with `expected_turns: 2` and one caller turn reads `PARTIAL` with `missing_segments: 1` |
| HTTP | two-sided archive | caller and assistant bytes both stored → `ORIGINAL_AUDIO_COMPLETE`, not limited |
| HTTP | replay | caller and assistant segment bytes are byte-identical to what was sent; another caller session gets `404` on both the call and its audio |
| HTTP | retry | the same turn id with new words updates the segment instead of duplicating it; an invalid playback state is refused |
| HTTP | desk | the archive of the committed request is visible with its coverage, and the staff segment read returns the exact original |
| HTTP | save gates | fixed room: End then commit succeeded. General Desk: commit refused before the recap confirmation and accepted after it |
| Browser | call panel | capability notice shown before the microphone, greeting as the first assistant turn, one typed turn archived with the assistant reply, End call → `Archive coverage: LIMITED` with `1 caller turn(s) · 0 with original bytes · 2 text only` and both recap lines labelled limited |
| Browser | no capture device | reported honestly: "No microphone is available in this browser, so the call continues with typed turns. They are archived the same way, labelled as text." |

### Deliberate differences and additions at this gate

1. **The Call speaks through the browser, so the archive says so.** This build has no TTS provider, so the
   default mode is `NATIVE`: the assistant side is the served text, and coverage reports `LIMITED` rather than
   pretending an exact two-sided archive. Supplying real synthesizer bytes produces
   `SERVER_AUDIO` + `ORIGINAL_AUDIO_COMPLETE`, which the integration test proves.
2. **A turn without bytes is still a turn.** The words are archived as `TEXT_ONLY`, so a browser that cannot
   capture audio still produces a usable request instead of a silent failure.
3. **The End manifest is a real check.** `expected_turns` is what the controller believed it produced; a turn
   that never arrived is reported as a missing segment instead of being dropped.
4. **Playback state is app evidence, not audibility.** `STARTED/COMPLETED/INTERRUPTED/FAILED/NOT_REPORTED` are
   stored per segment and every response says so.
5. **The caller cancels a turn, not the call.** Cancel discards the in-flight words and keeps listening.

### Failures encountered and fixed

- Silence alone ended a turn while no words had arrived; the ordering now discards a wholly silent turn only
  after ten seconds and otherwise keeps listening.
- The coverage decision counted a two-sided single exchange against two expected turns; expected now counts
  caller turns, which is what the manifest records.
- A text-only turn inserted `NULL` into the NOT NULL `media_type` column; it stores `''` like the dictionary
  default.
- The staff archive route for one segment was missing, so the desk could list an archive but not replay it.
- `getUserMedia` could hang with no device, leaving the panel idle; it now races a timeout and continues as a
  typed call with an honest notice.
- Duplicate rendering of the call panel and attachment list from overlapping edits were removed.

### Limitations (honest state at this gate)

- No continuous full-duplex audio, no barge-in, and no server-side VAD: the turn rules run in the browser and
  the server validates what it receives.
- No TTS provider, so the default archive is limited by design; native-speaker and physical-device audio
  acceptance remain owner gates.
- The archive stores what the app served; human audibility is never claimed.
- Owner UAT for the 51 acceptance cases is still PENDING.

### Next step

Gate **M5 - Visual and policy parity**: responsive all-role polish, copy and i18n, policy and SLA controls,
phone/tablet/desktop evidence and the demo walkthrough.

---

## 2026-12-17 - Gate M5 Visual and policy parity (complete)

**Scope:** the approved static caller copy served per locale with an Automatic/manual picker, the policy and
SLA controls an operator owes the owner, responsive parity for every role, and the evidence that goes with
them.

### Changes

- `internal/store/presentation.go`: the approved caller copy corpus loaded once from the reference data room,
  served per locale keyed by its English source text (placeholders preserved, English always the fallback), plus
  the caller session policy read/write with versioning and its audit events, and the versioned SLA policy set
  where a new version supersedes the previous one for the same rule.
- 8 new routes: the locale index with its layer honesty, one dictionary per locale, caller session policy
  read/write, SLA policy list/create. Policy views and writes stay admin-scoped.
- Caller presentation: language picker with `Automatic` (script detection, never a guess), English source and
  all 24 approved choices; the approved templates localize the quantity question (`How many {item}?` →
  `கितने {item}?`) and the room question, while canonical facts, counts, references and room codes never change.
  The question payload now carries the canonical item label so a template can name it.
- Settings: policy panels for recording and retention (with the cleanup preview and the media audit), caller
  session, and SLA versions, each stating plainly that synthetic values are not hospital policy.
- Responsive parity: stacked shell and scrollable navigation under 640 px, touch-sized composer controls,
  local board scrolling, container-aware facts grids, reduced-motion support and no horizontal overflow at
  320/390/768/834/1440.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Integration M5 | `go test ./internal/httpapi/... -run TestGateM5PresentationAndPolicy` | passes (20 assertions) |
| Full suite | `go test ./... -count=1` | 48 test functions, all packages ok |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| HTTP | `GET /api/v1/intake/copy` | 24 approved non-English choices, source `en`, and the three presentation layers listed with what each actually supports |
| HTTP | `GET /api/v1/intake/copy/Hindi` | 490+ entries, Devanagari wording present, `{v0}` placeholders preserved; an unapproved locale is `404` rather than guessed |
| HTTP | recording policy | enabling cleanup without a notice and a window is refused `409`; the preview reports 0 deletable while cleanup is off |
| HTTP | caller session policy | 24 h → 48 h with the version advancing, a stale version refused `409`, and 0 hours refused `400` |
| HTTP | SLA policies | versions advance per rule with exactly one active; an operator cannot read or write them (`403`); nonsense urgency and a resolution shorter than the response are refused `400` |
| Browser | caller at 390 px | question rendered as `எத்தனை துண்டு வேண்டும்?` from the approved Tamil template while `2 × Towel (piece)`, `Room 204` and the reference stayed canonical; `Your requests` → `உங்கள் கோரிக்கைகள்`; no horizontal overflow (scrollWidth − innerWidth = −15) |
| Browser | admin at 1440 px | policy panels load real state: `Mode UNCONFIGURED · version 2 · cleanup disabled`, caller session `Version 2 · 24 hour(s)`, cleanup preview `0 deletable · 0 pending · 0 under legal hold`, and the media audit behind a disclosure |

### Deliberate differences and additions at this gate

1. **Copy is served per locale, keyed by the English source string.** The approved corpus is declarative data,
   so the service reads it as shipped; the browser downloads only the language it is showing, and an unknown
   locale is refused instead of guessed.
2. **Automatic never invents a detection.** Without a detection provider, `Automatic` follows only an
   unmistakable script in the typed input, shows which language it noticed, and leaves the caller's words and
   canonical facts untouched.
3. **Partial string coverage is stated, not hidden.** Strings the corpus does not carry fall back to English
   source; that is the documented fallback behaviour, and the copy endpoint lists each presentation layer with
   what it actually supports (static copy approved, detection not configured, speech output browser-only).
4. **SLA policies remain synthetic.** The editor versions what the desk configures and labels every row
   synthetic; no hospital threshold is claimed and escalation recipients stay an owner input.
5. **Policy scope is admin-only.** Operators and runners cannot read policy views; supervisors read the
   catalog and routing but not the policy editors.

### Failures encountered and fixed

- Policy panels rendered empty because the loader never fetched them: the state was read but the request block
  was absent, which the browser check caught immediately.
- The question bubble ignored the approved template until the question payload carried the canonical item label
  and the caller rendered it through the copy layer.
- Duplicated policy state declarations from overlapping edits were collapsed into one block.
- The M5 suite asserted a first-version SLA row, which only held on a fresh database; assertions are now relative
  to whatever the demo already carries, so the suite stays order-independent.

### Limitations (honest state at this gate)

- Only the strings that are actually rendered through the copy layer are localized today: the question templates,
  the receipt and library headings, the urgent action and the greeting. The rest of the caller copy is available
  from the endpoint but is not yet wired into every literal, and native-speaker review remains PENDING.
- No translation provider, no runtime translation of caller input and no server speech: those layers stay labelled
  unsupported rather than faked.
- Responsive evidence is Chromium at 320/390/768/834/1440; physical Android/iOS capture and screen-reader passes
  remain owner gates.
- Owner UAT for the 51 acceptance cases is still PENDING.

### Next step

Gate **M6 - Demo handoff**: run the complete stack, exercise one end-to-end presentation, and document the
limitations and actual known differences with the build identity.
