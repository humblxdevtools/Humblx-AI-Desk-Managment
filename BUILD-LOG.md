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

## Gate M6 - Demo handoff and visual parity

**Date:** 2026-12-18
**Build:** `43fe9d7-20261218025437` served at `http://127.0.0.1:18080`
**Scope:** one end-to-end walkthrough over the real API with written evidence, plus the workspace rebuild against
the reference screens in `.private-visual-reference/`.

### What was built

- `scripts/Run-DemoWalkthrough.ps1`: 35 assertions driven over the live API (health and build identity, media
  root, labelled speech capability, guarded synthetic entry, every runner identity, admin session capabilities,
  presence honesty, QR issue, room-scoped caller session, one blocking question, catalog-supplied unit, durable
  save with receipt, idempotent replay, automatic owner, queue head with position, Start, Resolve, caller
  tracking, append-only timeline, private recording with server-read metadata, honest 503 speech review,
  revision-shared attachment, second request save, committed-original read, cross-session 404, call turn with
  bytes, TEXT_ONLY assistant turn, honest archive coverage, per-locale copy, localized template, recording
  policy, cleanup preview, caller-session policy, dashboard counts). It writes a timestamped JSON evidence file
  to `.local/demo-evidence/` and exits non-zero if any step fails.
- Workspace list endpoint gained real server-side controls: attention pill, priority, department, source,
  created-from/through, page window and a total count, plus `GET /api/v1/operator/tickets/filter-options` for
  the panel's department and source choices. The count and the page share one predicate list, so the number the
  pager shows is the number the page can reach.
- SLA clocks are wired, not decorative: a commit writes `ticket_sla_cycles` from the active policy for the
  service and urgency, completing the request closes the cycle and records whether the response deadline was
  met, and the seeded corpus carries 36 synthetic demo policies (12 services x 3 urgencies, `demo_only`).
- Runner console gained the runner's own closed history (`RunnerCompletedTasks`) with the outcome and end time.
- Dashboard projection extended to what the reference screen shows, every field a persisted row count:
  due today, overdue, awaiting acknowledgement, unresolved, average resolution, escalation events, priority and
  status breakdowns, seven-day volume, team performance and a short attention list.
- Staff shell rebuilt to the reference frame: synthetic-context strip with role switch, 255 px sidebar that
  collapses to a 60 px rail (Ctrl/Cmd+B, persisted) and becomes a drawer below 768 px, 72 px page header with
  collapse toggle, unread bell, identity block and sign out, and a site footer in the sidebar.
- Screens rebuilt against their reference images: requests workspace (pill row, Cards/List/Kanban switcher,
  search, advanced filter panel, result row, card/list/board renderings, server pager), request detail
  (breadcrumb, title, status and location, tab row with activity count, Assignment, Media and context,
  Timing and policy, Staff notes, close/reopen actions), operations dashboard (4 + 3 metric grid, donuts,
  volume bars, team performance, attention needed) and runner console (eyebrow, counts strip, groups, folds,
  auto-refresh note).
- Caller chat rebuilt to the caller reference: green band with the centred card, assistant chrome with the
  verified location and language select, "Your requests" strip with active/total, warm dotted canvas with
  captioned bubbles, floating Call pill, recording disclosure and the attach/text/mic composer. The voice call
  itself is now the full-screen reference call: eyebrow, avatar, title, listening state, timer with waveform,
  transcript panel, mute/repeat/use-text controls, red End call, and the archive summary after End.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Walkthrough | `.\scripts\Run-DemoWalkthrough.ps1` | **35 passed, 0 failed**; evidence file `.local/demo-evidence/demo-20261218-025112.json` |
| Tickets paging | `GET /api/v1/operator/tickets?limit=3&offset=0&attention=completed` then `offset=3` | `total=5`, distinct pages (`1011`, `1004`), no overlap |
| Tickets filters | `GET ...?department=ENGINEERING`, `?attention=assigned`, `?source=COPILOT` | `2`, `3`, `13` — filter values come from the seeded rows |
| Filter options | `GET /api/v1/operator/tickets/filter-options` | `departments=ENGINEERING, HOUSEKEEPING, LINEN`, `sources=COPILOT` |
| SLA clocks | `psql -c "SELECT count(*) FROM ticket_sla_cycles"` after three commits | `6` cycles, `3` open, `0` past response due; dashboard `due_today=3` |
| Dashboard | `GET /api/v1/operator/dashboard` | `total=19 unresolved=11 awaiting_acknowledgement=6 avg_resolution=1m`; teams `0/5` and `8/10`; seven-day volume; five attention rows |
| Runner history | `GET /api/v1/runner/tasks` as the assigned runner | open queue plus `completed` history in the same response |
| Browser | operator at 1440 px | three-column card grid, rail collapses to `60px` with icons only and the active item raised, 4 + 3 metric split, detail screen shows Assignment / Media / Timing / Staff notes |
| Build | `go build ./...`, `npm run build` | backend builds; bundle `index-C0IY0OIk.js` + `index-Do_e4MIY.css` |

### Deliberate differences and additions at this gate

1. **The reference keeps only six attention pills; this product has more states.** The pill row matches the
   reference exactly (All, Unassigned, Review, Assigned, In progress, Completed) and the product's additional
   named states (On hold, Urgent, any open state) live in the advanced filter panel instead of being deleted.
2. **`assigned` was added to the attention vocabulary** so the reference pill is a real server filter rather
   than a client-side decoration.
3. **The dashboard's SLA wording changed to match what is actually configured.** Policies are seeded as
   synthetic demo rows, so the note says the seeded clocks are synthetic and the hospital's own thresholds
   remain an owner input, instead of claiming no policy exists.
4. **Server paging replaced client slicing.** The reference shows "25 shown on page 1" and "1-25 of 39"; that
   number is now produced by the same predicate list that produces the page.
5. **The runner's Completed fold is the runner's own history**, scoped to that staff id and returning the
   assignment outcome, not a site-wide completed list.

### Failures encountered and fixed

- `Run-DemoWalkthrough.ps1` crashed on `"How many {item}?" -f ...`: the literal template was being parsed as a
  .NET format item. The step now concatenates instead of formatting.
- The same step then failed honestly at 34/35 because Windows PowerShell 5.1 cannot parse a JSON dictionary
  whose keys differ only in case (`Quantity unknown` / `quantity unknown`) and silently degrades the whole
  object. The assertion now reads the Tamil template from the raw response with a case-sensitive match; the
  service was serving all 497 entries correctly the whole time.
- The tickets list SQL was reorganised so the count and the page share one predicate list; the first draft
  duplicated the attention predicate and would have drifted.
- `teams` has no `code` column in this schema, so the team-performance query joined `hospital_site_teams` on
  `team_id` instead of inventing a code.
- Two frontend breakages from overlapping edits (an unclosed `header` in the caller chrome, a missing newline
  before `function Donut`) were fixed; both were caught by the production build.

### Limitations (honest state at this gate)

- The visual-parity pass is complete for the staff shell, requests workspace, request detail, dashboard, runner
  console and caller chat/call. `AdminSettings` and `ManualIntake` still carry the earlier card layout: their
  content and actions are real, but they have not yet been redrawn to the reference dialogs and panels.
- Reference states not yet rebuilt: notifications all/unread as a panel page, the mobile navigation drawer
  beyond the collapsing behaviour, the workspace selector and staff sign-in screens, and the admin dialogs
  (locations registry, catalog table, routing editor, team roster).
- The donuts render a single leading segment with the full legend beside it; the reference shows the same shape
  for one populated bucket, and a multi-segment ring is not implemented.
- `due_today` and `overdue` measure the seeded synthetic policies only; no hospital threshold has been approved,
  and escalation events stay zero because no escalation rule is configured.
- Speech remains absent by design: the review endpoint answers `503 provider_unavailable` with
  `transcript: null`, the call archive reports `TEXT_ONLY`/`LIMITED`, and Sarvam (or any provider) is only wired
  when the operator supplies a key and asks for it.
- Owner UAT for the 51 acceptance cases, physical Android/iOS capture and a screen-reader pass remain PENDING.

### Next step

1. Redraw the workspace selector, staff sign-in and notification panel to their reference states.
2. Record the visual-parity evidence as screenshots at 390/768/1440 in `.local/visual-evidence/`.
3. Add the remaining admin dialogs the reference shows that this build does not create yet (new location, new
   service, new team, assignment profile) once the parent-hierarchy and catalog-versioning rules are agreed.
4. When the operator supplies a Sarvam key in the git-ignored `.env`, add the server-side adapter behind the
   existing capability check and re-run the walkthrough to move Record/STT and the call archive off `TEXT_ONLY`.

## Gate M6 - Workspace settings, manual intake and registry writes

**Date:** 2026-12-18
**Build:** `43fe9d7-20261218032346` served at `http://127.0.0.1:18080`
**Scope:** the two screens left out of the previous entry, plus the server work they needed to be real.

### What was built

- `AdminSettings` rebuilt to the reference frame: Administration header, primary tab row (Locations & services,
  Staff assignment, Response policies, Recording policy, Caller sessions), the secondary row (Locations & QR,
  Service catalog), the location registry as one card per location with four actions, the QR binding list, the
  routing editor, the SLA version editor, the recording/retention panel with its cleanup preview and audit, the
  caller-session policy and the synthetic presence control.
- `ManualIntake` rebuilt to the reference frame: the desk form (request details, service, location, priority,
  priority note, instructions, caller source) with the character count and one primary action, beside a request
  preview panel that repeats the three steps, then shows the drafted tasks, the blocking question, the missing
  facts and the explicit confirmation.
- `PATCH /api/v1/admin/locations/{id}` and `store.UpdateLocation`: rename a location, change its aliases or
  deactivate/reactivate it. The write is versioned, audited through `voice_media_audit`, refuses an empty label
  and refuses an alias another location already answers to, because the caller resolver would otherwise guess.
- `GET /api/v1/admin/locations` now returns the registry shape: code, kind, zone, parent label, aliases, version,
  active and updated_at, so a card shows where a room sits without a per-card lookup.
- Desk-stated priority and instructions are real inputs: `intake.ExtractWithHints` applies them after extraction,
  the desk's own statement outranks the extractor for those fields, and the extractor still supplies the service,
  items and location. `Extract` is unchanged, so caller intake behaves exactly as before.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Registry list | `GET /api/v1/admin/locations` as admin | 12 locations with aliases, version and parent label |
| Registry rename | `PATCH /api/v1/admin/locations/{ROOM-205}` `{"label":"Room 205 (test rename)"}` | `200`, label changed, version `3` → `4` |
| Registry deactivate | `PATCH` `{"active": false}` then `{"label":"Room 205","active":true}` | `active=false` at version 5, restored afterwards |
| Alias conflict | `PATCH` ROOM-205 with `aliases: ["203"]` | `409` — ROOM-203 already answers to 203 |
| Capability split | same `PATCH` as an operator | `403` |
| Intake hints | unit tests `TestDeskStatedPriorityAndInstructionsWin`, `TestEmptyHintsLeaveExtractionAlone` | pass; a stated hazard is never downgraded and an empty hint is a no-op |
| Gate M6 suite | `go test ./internal/httpapi/ -run TestGateM6WorkspaceAndRegistry` | passes: paging, filter totals, bucket partition, filter options, registry writes, intake hints, dashboard clocks |
| Full suite | `go test ./... -count=1` | every package ok, 52 test functions |
| Hygiene | `go vet ./...`, `gofmt -l .` | clean |
| Browser | admin at 1440 px | five primary tabs, two secondary tabs, 12 registry cards each with Open QR Link / View QR / Edit / Deactivate, 13 QR bindings listed with revoke |
| Browser | responsive sweep at 390 and 768 px | admin, manual intake, requests, dashboard and runner report `scrollWidth - innerWidth = -15` (no horizontal overflow); filter pills, tab rows and data tables scroll inside their own track |
| Browser | caller at 1440 px | card frame with the green band, verified room, `Your requests 0 active · 0 total`, the tagged assistant bubble, the recording disclosure and the attach / text / mic row |
| Browser | footer identity | every page shows the serving build (`43fe9d7-20261218032346`) read from `/healthz`, instead of `Build unknown` |

### Deliberate differences and additions at this gate

1. **"View QR" re-issues instead of restoring.** The raw token exists only once by design, so the code shown is a
   fresh binding and the panel says so; the alternative would be storing a reversible secret.
2. **"Add location" states its own limit.** Creating a location needs the parent-hierarchy and alias rules first,
   so the button opens a dialog that says exactly that rather than inserting an unparented row.
3. **Item, quantity and unit are not form fields here.** The reference shows them; this product derives them from
   the text and the catalog, and the preview shows what was actually captured. Adding free-text overrides would
   have bypassed the "quantity before room" and stock-depletion rules, so the desk corrects facts instead, with an
   audit entry, from the request detail.
4. **Deactivating a location also blocks new QR links**, which the product already enforced; the test now asserts
   it as intended behaviour instead of assuming a caller could still scan.
5. **Registry edits are audited rows, not silent updates.** Every write records actor, action and the before/after
   label in `voice_media_audit`.

### Failures encountered and fixed

- The registry write first answered `400` for validation because the store had no invalid-input sentinel; a
  dedicated `ErrInvalid` is now mapped explicitly, keeping `404`/`409` distinct.
- The M6 gate test initially expected `attention=unassigned` to hold three requests, which is only true when no
  runner is available. It now asserts the real invariant instead: the attention buckets partition the rows.
- The same test first failed with `UNASSIGNED` because the seeded presence heartbeat had expired; it now states
  synthetic presence first and says why in a comment.
- `&client{...}` inside the test was rejected because the local variable `client` shadows the type; the check now
  uses the shared client, which the unauthenticated exchange endpoint accepts.

### Limitations (honest state at this gate)

- The registry creates nothing: no new location, service, team or staff row is inserted by this build, and the
  dialogs the reference shows for those are not implemented.
- Notifications all/unread, the mobile navigation drawer beyond the collapsing rail, the workspace selector and
  the staff sign-in screen still carry the earlier layout.
- The donuts render one leading segment with the full legend; a multi-segment ring is not implemented.
- Owner UAT for the 51 acceptance cases, a screen-reader pass and physical device capture remain PENDING.

### Next step

1. Rebuild the workspace selector, staff sign-in and notification panel to their reference states.
2. Record visual-parity screenshots at 390/768/1440 as evidence for the design gates.
3. Wire Sarvam behind the existing capability check when the operator supplies a key.

## UI/UX reference pass - caller band, recap, runner, requests, admin, entry and login

**Date:** 2026-12-20
**Scope:** screen-by-screen layout correction against `.private-visual-reference/` after the owner reported the caller
band and the recap message layout were badly copied. Layout, colour, spacing and flow were re-measured from the
reference PNGs pixel by pixel (System.Drawing GetPixel scans) and rebuilt.

### What changed

- **Caller chat rebuilt to the reference geometry.**
  - Desktop: 920px card on a 133px green band (#168C72) over the #E3E9E5 page, top strip #EDEDE7, card 56px from the
    top, chrome 100px, strip 50px, canvas 652px at 1440x1024, composer 110px.
  - Mobile (<=640px): band, page tint, radius and shadow removed; the sheet is edge-to-edge under the strip (chrome
    76px, strip 44px) and fills the viewport so the composer sits at the bottom, exactly like `chat-ready.png`.
  - Chrome: 46/36px avatar, 20/17px title (no wrap), pin + location, 11px site line, compact borderless language
    select with chevron (82px on mobile) and sound button.
  - Strip: "Your requests:" + white count pill, right side "N active · N total" + chevron.
  - Bubbles: tag ("Hospital desk · AI" / "You"), 15px text (semibold for the desk), bottom-right time.
  - Recap card: white, 3px green left accent, fit-content up to 430px, 17px bold headline (`Towel x 2` or
    `Towel x Quantity needed`), urgency pill, Service/Location/Item rows, media lines, Review and confirm action,
    helper line and time.
  - Saved card: #EEF9EB tinted card, check heading "Request saved", icon rows (Request / Location / Request number),
    divider, "View request" link, time. The duplicate "Request saved. #..." text bubble was removed; the draft is
    cleared after save so a new message starts a fresh request.
  - Call pill lives inside the canvas with 84px chat bottom padding, so it never overlaps a message.
  - Composer: disclosure line, status line ("Your request was saved and added to the hospital queue." / blocking
    question), paperclip, rounded input without the heavy focus ring (green 2px halo), mic then send.
  - Recording and review cards rebuilt from `voice-recording-active/review`: green card with blue mic circle,
    "Recording your message", timer + live waveform, blue Stop, close; review card with blue play, progress bar
    "0:00 / 0:01 Audio saved", replay and delete. Recognised words flow into the composer input and the send button
    submits the recording.
- **Runner console rebuilt** from `task-assigned-actions` / `task-in_progress-actions`: "Next task" / "In progress"
  headings above full cards; Request # + status badge; facts with icons; "Media & context" box; divider; Start task /
  Mark resolved; More actions disclosure with the required-reason field and Unable to serve; Assigned timestamp;
  folds for On hold and Completed; footer "Updates automatically every 15 seconds." only (checkbox removed).
- **Requests workspace**: mobile order now matches the reference (view switcher + New first, then the pill track,
  then search + Filters); priority moved into the Filters panel on mobile; Kanban truncation fixed; no horizontal
  overflow (scrollWidth 390 = innerWidth 390).
- **Request detail**: section headings sit above their bordered cards (Assignment, Media & context), Timing & policy
  is a bordered disclosure row, Original message is a collapsed row with +, Staff notes heading with count pill and
  Add note button outside the list.
- **Admin tabs**: Response policies (eyebrow P5 · SLA Configuration, heading, Refresh + Add policy version opening a
  dialog, version cards), Recording policy (two-column form wired to the real policy fields: status, approval
  reference, notice, retention days, orphan hours, cleanup checkbox, urgent-help label/phone, reason, Save/Discard;
  right column Review cleanup + audit history), Caller sessions (single 760px card, bold label, helper paragraphs,
  Save session settings / Reload saved settings).
- **Demo entry**: workflow list indented, runner picker shows the department (LINEN/BIOHAZARD...), "Recent demo
  requests" now lists real recent requests with "Open assigned runner" buttons and "Show all N"; the demo API gained
  `recent` / `recent_total` and runner `department`.
- **Login**: bold dark field labels, build footer removed to match the reference card, label styling matches.
- **Global typography bug fixed:** Tailwind emitted `.text-secondary` twice - as the 12px font-size token and as the
  colour `hsl(var(--secondary))` (near-white), so every caption using `text-secondary text-muted-foreground` rendered
  almost invisible (sidebar role text, "Request #", eyebrows, muted spans). The size token is renamed `caption`
  everywhere; `text-caption` is 12px with no colour side effect.
- **Sidebar/notification badges**: small blue rounded square on the Requests icon (like the reference "18") and the
  bell badge radius set to match; header role label title-cased ("Operator", "Runner").
- **Reference colours** updated in the Tailwind caller palette to the sampled values (#168c72 band, #f0f2f5 chrome,
  #e8f3ed strip, #e3e9e5 surface, #087f68 accent, #d3eee3 avatar).

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Build | `npm run build` | green; CSS 82.4 kB, JS 397.6 kB |
| Visual sweep | `node scripts/visual-check.mjs` | 13/13 PASS (role entry, password toggle, requests, sidebar rail, 390/768 overflow on four pages) |
| Interaction sweep | `node scripts/interaction-check.mjs` | 9/9 PASS (library dialog, camera state, clarification, fixed-room save, call archive, runner start/resolve, mobile overflow) |
| Reference captures | `node scripts/ux-compare.mjs` | 30 desktop/mobile captures in `.local/ux-compare/` for caller, entry, login, requests, dashboard, ticket, manual, admin tabs, catalog, runner |
| Backend | `go build ./...`, `go vet ./...`, `go test ./... -count=1` | all packages ok |
| Pixel measurements | `System.Drawing` scans of caller-saved-1440 / chat-ready mobile | band 0-32 strip, 32-165 band, card x 260-1180, chrome 56-156, strip 156-206, canvas 206-858, composer 858-976; mobile card starts at 30 with no band |

### Deliberate differences

1. The language select keeps "Automatic" as its default label (the reference's demo showed "English / EN"); the
   automatic option is the honest default for this build because a detection provider is not configured.
2. The caller status line repeats the blocking question above the input (present in the reference
   clarification-question mobile capture).
3. The recording review card relies on the browser's recognised words flowing into the composer; when the browser
   has no recognition API the caller types the words, and the result is labelled the same way.
4. Mobile caller `<640px` hides the green band per the reference mobile captures; the desktop band remains 133px.

### Limitations

- Visual verification is Chromium at 390/768/1440 against the desktop and mobile 2026-12-08/09 reference states; the
  tablet captures and the 2026-12-09 catalog editing dialog screens were checked by layout, not diffed pixel-perfect.
- Dark mode, reduced-motion, screen-reader passes and physical device captures remain PENDING.
- Sarvam speech (STT/TTS) is still not wired; recordings stay labelled text-only.

### Follow-up: request library dialog and the voice-call-ended card (2026-12-20)

Owner flagged two remaining caller elements: `div.modal-backdrop` (the "Your requests" dialog) and the
`div.bubble.bubble-assistant` line that announced a finished call. Both were rebuilt from the reference captures.

- **Request library dialog** (`RequestLibrary.jsx`) now uses the reference shell instead of the generic Modal:
  680px desktop sheet, white header (title 20px, subtitle, close X), pale `#F5F8F5` body, 30% dim backdrop with
  blur, green active filter pill (`All N` / `Active N` / `Past N`), request cards ordered number -> location and
  time -> status badges (blue `ASSIGNED`, green `Routine Priority`) -> title -> `View status & details` +
  red `Mark urgent`, white footer with `Back to chat`. Mobile (<640px) is a full-width top-anchored sheet with the
  Refresh button on its own line, matching the mobile capture.
- **Voice call ended card** (`CallEndedCard` in `CallerRequest.jsx`, timings passed from `CallPanel.onRecap`):
  centred 390px white card - phone icon, "Voice call ended", `Duration:0:0X · Reason: Ended by you`, time range,
  "Caller recording" play row with progress bar, two-sided replay note, `Conversation transcript · N turns`
  disclosure, ended-at time. The old assistant chat bubble line ("Call ended · archive LIMITED · 0 turn(s) kept")
  is gone; the composer shows a centred `Call ended` status above the disclosure line, as in `voice-call-ended`.

Evidence: visual-check 13/13, interaction-check 9/9, probe confirming `.composer-status-center` = "Call ended"
centred and `.call-ended-card` width 390 with only the greeting bubble left. Captures in `.local/ux-compare/`
(`library-1440.png`, `library-390.png`, `call-ended-1440.png`, `call-ended-390.png`).

### Follow-up: WhatsApp-style chat scroll and pinned composer (2026-12-20)

Owner asked for the composer to sit at the bottom of the chat and the message area to scroll like WhatsApp.

- The caller chat view now renders as an app shell (`caller-page-app`): page height locked to the viewport
  (`100vh`/`100dvh`, no document scroll), frame height `calc(100dvh - 104px)` on desktop and `calc(100dvh - 32px)`
  on mobile, `.chat-log` is the only scroll container (`overflow-y: auto; overscroll-behavior: contain`), and the
  chrome, strip and `.composer` are `flex: 0 0 auto` so the composer is always pinned to the bottom of the frame.
- The Call pill stays absolute inside the now non-scrolling canvas, so it remains floating above the composer.
- A `chatLogRef` effect scrolls the message list to the newest entry whenever turns, the blocking question, the
  recap readiness, the saved receipt, the call-ended card or an error changes.
- Probe at 412x915, 390x844 and 1440x1000 with an overflowing conversation: document scrollHeight equals the
  viewport height at all three, `chat-log` scrolls (scrollHeight > clientHeight), `distanceFromBottom = 0` after
  each message, composer bottom equals the viewport bottom (915 / 844) or card bottom (952) on desktop, and the
  call pill stays visible inside the canvas.

Checks: `npm run build` green; visual-check 13/13; interaction-check 9/9. Captures: `.local/ux-compare/chat-scroll-412.png`,
`chat-scroll-390.png`, `chat-scroll-1440.png`.

### Local .env support and Sarvam provider configuration (2026-12-20)

The repository only carried `.env.example` (the committed template); no `.env` existed and nothing read one.
The Go service now loads a local, git-ignored `.env` at startup.

- `backend/internal/config/dotenv.go`: finds `DESKFIREWORK_ENV_FILE`, else `./.env`, else walks up to five
  parent directories (so a binary started from `backend/` finds the repository-root file). Simple `KEY=VALUE`
  lines, `#` comments, optional `export `, quotes stripped. Existing process environment variables always win, so
  `Start-LocalDemo.ps1` and the hosting platform can still override anything. Values are never logged.
- `config.SarvamConfig`: reads `SARVAM_API_KEY`, `SARVAM_BASE_URL`, `SARVAM_STT_MODEL`, `SARVAM_TTS_MODEL`,
  `SARVAM_CHAT_MODEL`. `Configured()` is true only for a non-blank key.
- `/healthz` adds `env_file_loaded` and `speech_provider_key` (booleans). `speech_transcription` stays honest:
  no key -> "unavailable: no provider adapter is configured in this local build"; key present ->
  "provider key loaded (Sarvam); adapter wiring pending in this build" (the adapter itself is not written yet).
- `.env.example` gained the Sarvam section with an empty key and comments. A local `.env` was created from the
  template (git check-ignore confirms `.gitignore:7:.env`); it contains defaults only, no secret.
- Tests: `internal/config` covers parsing, no-override, parent-directory discovery and blank-key handling.

Evidence: `go test ./... -count=1` all packages ok; restarted service logs "local .env loaded from
...DeskFirework.ai\.env (values not logged)"; `/healthz` -> `env_file_loaded=true speech_provider_key=false`;
a second probe instance started with `SARVAM_API_KEY=dummy` reported `speech_provider_key=true` and
"provider key loaded (Sarvam); adapter wiring pending in this build".

### Sarvam speech wiring and a single .env file (2026-12-20)

The owner supplied a real Sarvam AI key and the models they had used before (Text to speech: Bulbul v4 flash;
Speech to text: Saaras v4), and asked why the repository had both `.env.example` and `.env`.

- **One env file.** `.env.example` is removed from the repository; the only env file is `.env` at the repository
  root, git-ignored (`.gitignore` now lists `.env` and `.env.*`, the `!.env.example` exception is gone). The key
  the owner had pasted into the tracked template lived only in the uncommitted working copy (HEAD's template had
  `SARVAM_API_KEY=` empty), was moved into `.env`, and was never committed; a scan of all tracked files finds no
  key material (the only match is the literal `SARVAM_API_KEY=dummy` in this log). Anyone who opened the edited
  template elsewhere should still rotate the key.
- **Models configured in `.env`:** `SARVAM_STT_MODEL=saaras:v4`, `SARVAM_TTS_MODEL=bulbul:v4-flash`,
  `SARVAM_TTS_SPEAKER=shubh_enhi_ads`, `SARVAM_TTS_LANGUAGE=en-IN`, `SARVAM_CHAT_MODEL=sarvam-105b` (chat model
  recorded only; no extraction or chat call is wired).
- **Provider adapter** `backend/internal/provider/sarvam.go`: `api-subscription-key` header; STT
  `POST /speech-to-text` (multipart `model`, `mode=transcribe`, `file`) -> transcript, language code, request id;
  TTS `POST /text-to-speech` (JSON `text`, `language_code`, `model`, `speaker`, `output_audio_codec=wav`) -> base64
  WAV. Errors are classified (`not_configured`, `unauthorized`, `credits_exhausted`, `rate_limited`, `timeout`,
  `invalid_request`, `provider_error`) and never echo the key or the raw provider body.
- **Live smoke (real key, bounded):** TTS `bulbul:v4-flash` returned a 119,996-byte WAV (saved to
  `.local/smoke/sarvam-tts-sample.wav`) and STT `saaras:v4` returned "Please bring 2 towels to room 204."
  (`en-IN`). `TestLiveSarvamSmoke` is gated behind `SARVAM_SMOKE=1`.
- **Server wiring:** `internal/httpapi/speech.go` adds 45 s (STT) and 20 s (TTS) budgets and honest error mapping.
  `POST /api/v1/intake/recordings/transcribe` now transcribes through Saaras v4 (200 with `provider`, `model`,
  `language_code`, `request_id`) and without a key still answers the labelled 503. `POST
  .../assistant-text/{turnID}` synthesises the assistant line with Bulbul v4 Flash, stores the WAV through
  `AppendAssistantTurn` with `provider=SARVAM`, `model=bulbul:v4-flash`, and returns `segment_status: AVAILABLE`
  with `audio_path`; a provider failure or missing key returns `TEXT_ONLY` with a classified `provider_error`
  and never loses the words. `GET /api/v1/intake/recording-policy` reports `speech_provider`, `speech_stt_model`,
  `speech_tts_model`, `speech_available`; `/healthz` reports `speech_transcription: configured: Sarvam
  saaras:v4 (speech-to-text) and bulbul:v4-flash (assistant voice)`.
- **Honest coverage:** a `NATIVE` call stays `LIMITED` (the caller side is browser capture); when an assistant
  turn carries provider audio the notice now says "Browser voice was used for the caller side; each assistant
  turn is stored as the provider voice that was played." instead of claiming the assistant side is text.
- **Caller UI:** the recorder review card asks the server to transcribe each capture and fills the composer with
  the provider transcript, showing "Transcribing..." then "Sarvam saaras:v4 . en-IN" (a 503 keeps the typed-words
  path). The call panel plays the stored assistant WAV, records `STARTED`/`COMPLETED`/`FAILED` playback and falls
  back to browser speech only for a labelled `TEXT_ONLY` turn. The record notice explains transcription in
  provider-neutral words. Live captions remain unavailable and are still said so.
- **Walkthrough:** `scripts/Run-DemoWalkthrough.ps1` now reads the health speech state and asserts the configured
  behaviour (provider-named transcript or classified error; `AVAILABLE` with `audio_path` or `TEXT_ONLY` with a
  reason) while keeping the no-key assertions for a keyless run.
- **Checks:** `gofmt -l .` clean, `go vet ./...` clean, `go test ./... -count=1` all packages ok (including
  `TestGateM7SpeechProviderWiring` against a local stub provider), `npm run build` green, visual-check 13/13,
  interaction-check 9/9, and the live HTTP smoke `.local/smoke/speech-http-smoke.ps1` 10/10 against the running
  service: STT transcript "Please bring 2 towels to room 204." (`request_id 20261220_5f698e8e-...`), assistant
  turn voiced (`request_id 20261220_8f1818cd-...`) and read back as a 123,524-byte RIFF/WAVE, STT re-hearing the
  voiced turn as "2 towels are on the way to room 204.", playback recorded as `COMPLETED`, and the ended archive
  notice naming the provider voice (`voice=2 text_only=0`).
- **Known limits:** no streaming or live captions, one fixed TTS speaker/language from `.env`, no chat or
  extraction model wired yet. The full walkthrough stops at the runner "Start" step on this machine's demo
  database because earlier browser runs left 9 queued tasks for the auto-assigned runner and start is only
  allowed on the queue head; a freshly seeded synthetic demo database is needed for the 35-step run.

### Reliable assignment and multilingual Sarvam extraction (2026-12-21)

The owner reported that water and towel requests were landing unassigned (they sorted easily in the earlier
product) and that Tamil, Hindi, Malayalam and Hinglish support was missing compared with the earlier Sarvam
setup. Both had concrete causes.

**Why towel and water requests went unassigned**

- **Stale synthetic presence.** Dispatch's documented hard rule is a heartbeat younger than 120 seconds
  (`dispatch.MaxHeartbeatAge`). The only heartbeat writer was the admin "Refresh presence" button (or the
  walkthrough), so every request created more than two minutes after a refresh failed `STALE_PRESENCE` — the
  audit of the owner's tickets #1116-1128 shows exactly that (`{"reason":"STALE_PRESENCE"}` for every eligible
  runner). The reference product simulated demo presence continuously; the rebuild did not.
- **No automatic retry.** `POST /api/v1/assignment/tasks/{id}/route` existed as a manual retry, but nothing
  re-attempted waiting tasks after the 30-second throttle, so even after presence came back the request stayed
  unassigned until a person clicked Reassign.
- **The room zone was blank at commit time.** `assignTaskTx` read the ticket's location with `s.db` (a second
  connection) while the ticket had only just been inserted in the open transaction, so the lookup found
  nothing and `zone` was always `""`; `dispatch.Evaluate` then skipped the zone check entirely. That is why
  the audit payloads showed `"zone":""` and an out-of-zone runner could be picked.
- **Retry bookkeeping repeated itself.** The attempt clock was moved to `NOW()` before the notice deduplication
  read it, so each retry inside the same waiting interval would have written another `ASSIGNMENT_UNAVAILABLE`
  event and fanned out another desk notice, against the documented "one notice per unchanged waiting interval".

**Fixes**

- `store.dispatch`: `locationByIDTx`, `locationByIDRead` and `ticketLocationTx` now read inside the caller's
  transaction (and scan `text[]` aliases through `pq.StringArray`, which is what had made the lookup fail).
  `assignTaskTx` keeps the previous attempt clock, skips a repeated `ASSIGNMENT_UNAVAILABLE` event when the
  same exclusion payload already exists since that clock, and calls `queueDeskReviewSince` with the true
  interval start; `RetryAssignment` uses the same window.
- `store.AutoRetryUnassigned(ctx, siteID, limit)` is the durable retry: it re-attempts tasks that have never
  had an assignment row, are not waiting on human review and are not closed, once the 30-second interval has
  elapsed. Unchanged waiting outcomes only advance the clock.
- `cmd/deskfirework`: a background `durable assignment retry` ticker (every 15 s, `ASSIGNMENT_RETRY_SECONDS`,
  0 disables) and, in demo mode, a `demo presence refresh` ticker (every 45 s, `DEMO_PRESENCE_SECONDS`,
  0 disables) that states synthetic on-duty presence explicitly as a demo affordance, never live presence.
  Both run once immediately on start and stop with the process. `/healthz`-style health and the synthetic
  roster's `recent_heartbeat` keep reporting the truth.
- `config.Config` gained `AssignmentRetryInterval` and `DemoPresenceInterval` with validation and a unit test.

**Multilingual request understanding and voice (Tamil, Hindi, Malayalam, Hinglish)**

- `provider.Sarvam.Chat` calls the documented Token Factory endpoint `POST /v1/chat/completions` with
  `model=sarvam-105b`, `reasoning_effort: null`, `response_format: json_object`, using the same
  `api-subscription-key` header and error classification as speech.
- `internal/extraction` builds the prompt from the live catalog (services, item codes, labels; no worker or
  staff data) and validates every proposed fact server-side: unknown services, items, duplicate tasks, invalid
  urgencies and non-positive or absurd quantities are dropped; a missing count stays missing so the normal
  clarification asks for it. An unmistakable script outranks the model's language label (Devanagari -> hi-IN,
  Tamil -> ta-IN, Malayalam -> ml-IN, ...; Latin Hinglish keeps hi-Latn).
- `store.CreateDraft` asks the extractor when the provider is configured and falls back to the deterministic
  catalog rules when the provider fails or proposes nothing; `Draft.Provenance` records
  `extractor=sarvam-json-extractor`, `provider=sarvam`, `model=sarvam-105b` and the caller's language tag.
  `tickets.original_language` / `original_transcript` now keep the caller's language name (Hindi, Tamil,
  Malayalam, Hinglish, ...) and untouched original words beside the English staff summary the model writes.
- `intake.ParseQuantityText` accepts Hindi, Tamil, Malayalam and Hinglish number words and native numerals
  (दो, இரண்டு/ரெண்டு, രണ്ട്, do, २, ൨), and `Normalize` keeps combining marks so a virama is never stripped.
- `provider.Sarvam.Synthesize` chooses the speaker by language: `hi-IN` -> `shubh_hi_customer`, `ta-IN` ->
  `aravind_ta_ads`, `ml-IN` -> `sanchita_hi_assistant`, Hindi-English code-mixed `hi-Latn` -> `en-IN` with
  `shubh_enhi_ads`, plus the other documented Bulbul v4 Flash personas; unknown or blank tags keep the
  configured default. `POST .../assistant-text/{turnID}` accepts `language_code` and returns the language and
  speaker used; the caller policy lists `speech_tts_languages`; `/healthz` adds `request_extraction` and
  `request_extraction_model`.
- Caller UI: `useCopy` maps dictionary names to BCP-47 tags, exposes `languageCode`, detects Devanagari/Tamil/
  Malayalam and Latin-script Hinglish on submit, follows Saaras v4's detected `language_code` from the
  recorder, and the caller header, recap labels, receipt, call button, call panel eyebrow/title/state/controls
  and assistant call lines now use the approved corpus (`t(...)`), so choosing Hindi/Tamil/Malayalam translates
  the page as well as the question bubbles. The call panel sends the caller's language tag with each assistant
  turn and its reply uses the approved "Keep speaking..." copy. The recorder shows the detected language and
  passes it as `language_hint` on the draft.

**Checks**

- `gofmt -l .` clean, `go vet ./...` clean, `go test ./... -count=1` all packages ok, including new
  `TestAssignmentZoneAndDurableRetry` (M8: zone at commit is `MAIN-LOWER`, out-of-zone linen runners excluded
  as `OUTSIDE_ZONE`, unchanged retry adds no audit event or notice, retry after presence assigns an in-zone
  owner, water in ROOM-203 -> MAIN-LOWER housekeeper, water in ANNEX-1 -> ANNEX housekeeper),
  `TestGateM9MultilingualExtractionAndVoice` (M9: Hindi/Tamil/Malayalam/Hinglish drafts, Malayalam answer
  `രണ്ട്`, ticket language/transcript, invented-code and provider-outage fallbacks, per-language TTS
  language/speaker), plus intake localized-quantity, extraction validation and provider persona/chat tests.
- `npm run build` green; visual-check 13/13; interaction-check 9/9 (its runner step now clicks the enabled
  queue-head Start task because a runner may hold several queued requests); new
  `frontend/scripts/language-check.mjs` 10/10: Hindi selector translates the header and saves a Hindi request
  with the localized receipt at 412px, Automatic detects Tamil from typed Tamil and saves with the Tamil
  receipt at 390px, Automatic recognises Hinglish, no overflow and no page errors.
- Live against the restarted service (real key, bounded calls): `.local/smoke/multilingual-http-smoke.mjs`
  all pass — Hindi/Tamil/Hinglish typed water -> `HK_ROOM_SUPPLY_DELIVERY` `WATER_BOTTLE` 2 ready to commit
  (`hi-IN`/`ta-IN`/`hi-Latn`), Malayalam asked the one quantity question and accepted `രണ്ട്`, Tamil and
  Hindi towels -> `LINEN_DELIVERY` `TOWEL` 2, committed water ticket #1132 assigned to Demo Housekeeping A and
  towel ticket #1133 to Demo Linen A, assistant turns voiced as `hi-IN`/`shubh_hi_customer`,
  `ta-IN`/`aravind_ta_ads`, `ml-IN`/`sanchita_hi_assistant` and `hi-Latn` -> `en-IN`/`shubh_enhi_ads`.
  Restarting with the workers assigned every previously waiting ticket (#1116-1126, #1128): ROOM-204 towels to
  Demo Linen A/D, ANNEX-1 water #1128 to Demo Housekeeping E — the zone fix visible in the owners chosen.
- `.local/smoke/probe-chat-tts.mjs` confirmed the chat request shape and all four language personas live.

**Limits**

- Hinglish has no UI dictionary (the approved corpus covers 24 choices, not Hinglish): the tag and detection
  work, request facts and voice work, and the interface stays English for Hinglish unless a locale is chosen.
- Languages outside the 11 Bulbul/TTS and 105b chat coverage fall back to the rules and default voice honestly.
- Browser speech recognition (continuous Call) still depends on Chrome's own language packs; typed text and
  Saaras v4 recordings auto-detect the four languages. Native-speaker review of wording stays PENDING.

### Romanized multi-service requests, chat recovery, card/detail layout and AI routing (2026-12-21)

The owner reported that "Enakku thanneerum thundum vendum" (romanized Tamil for water and a towel) no longer
worked, that the chat got stuck after an error until a page refresh, that the request cards and the request
detail page did not show a quantity the caller had stated, and asked to AI-route every open request and close
them one by one with the right team and an available runner.

**What was wrong and what changed**

- **Romanized text and multiple services.** The chat model was folding "water and towel" into one room-supply
  task and dropping the towel, and labelling romanized Tamil as Malayalam. The extraction prompt now describes
  romanized Indian languages with a per-item romanized glossary (thanneer/thanni/paani/vellam -> WATER_BOTTLE,
  thundu/thundum/tundu -> TOWEL, ...), requires a task for every service items belong to, and the server
  re-homes each proposed item to the catalog service that actually lists it (so a TOWEL item proposed under
  room supply becomes its own LINEN_DELIVERY task) instead of dropping it. An unmistakable script still
  outranks the model's label (Devanagari -> hi-IN, Tamil -> ta-IN, Malayalam -> ml-IN; Latin Hinglish keeps
  hi-Latn; romanized tags such as ta-Latn / ml-Latn are preserved and map to their native voice for TTS).
  Live check: "Enakku thanneerum thundum vendum" -> ta-Latn, two tasks (HK_ROOM_SUPPLY_DELIVERY water bottle
  and LINEN_DELIVERY towel, both quantities asked), and the follow-up questions render in Tamil
  ("எத்தனை தண்ணீர் பாட்டில் வேண்டும்?" / "எத்தனை துண்டு வேண்டும்?") using the approved corpus, including a
  suffix fallback for catalog names like "Drinking water bottle" -> "Water bottle".
- **Chat stuck after an error.** A draft whose message could not be understood (NO_ACTION) stayed in state with
  no open question, so every later message was rejected with "This request is complete..." until a refresh.
  `maybeSend` now clears a NO_ACTION draft, and `sendText` starts a fresh server-owned draft whenever the
  current draft has no open question; a failed answer still keeps the draft and restores the typed text.
- **Quantity on cards and receipts.** Cards, the list view and the receipt were built from the summary only,
  so a stated quantity never appeared. New `lib/formatItems.js` renders "2 × Towel" (and just "Towel" when the
  caller never stated a count): the caller library card (`li.library-card`), the operator request card
  (`article.request-card`) and list view, the caller receipt (aggregated across compound service tickets), and
  the request detail's Assignment rows all show it. Multi-task tickets join their teams and owners instead of
  showing only the first task.
- **Request card and detail layout (reference: 03-operator requests-cards, requests-list, request-on-hold).**
  Cards follow the reference hierarchy: Request number + status badge -> bold summary -> bold item × quantity
  line -> Location / Team / Assigned to rows -> typed/created meta -> full-width Open request button; the grid
  is 1 column on mobile, 2 on tablet and 3 on desktop. The detail page now keeps the Media & context title
  inside its card, adds a Task 1 / Task 2 switcher for multi-task requests, an Items row, a reference-style
  Staff notes composer (Add note opens a bordered "Add a staff-only note" panel with Discard note / Save note;
  notes list with author, time and the left accent line), and replaces the always-visible bottom
  reason/Reopen/Close form with a "Cancel request" dialog that requires a reason ("Confirm cancel"), a
  "Close instead" option and "Reopen request"/"Approve and dispatch" dialogs. The mobile/tablet media queries
  stack the title actions, narrow the label column to 108px and keep the 0px overflow at 390 and 768.
- **Two backend projection fixes the reference layout exposed.** A completed ticket lost its team and owner
  because the task view only joined active assignments: the lateral join now shows the active owner while the
  request is open and the last resolved owner/team once it is COMPLETED/CLOSED/CANCELLED. Staff notes were
  written but never read back: `TicketView.notes` now returns `ticket_staff_notes` with author and time for
  the staff view only (never the caller view).
- **AI routing.** `POST /api/v1/assignment/tickets/{ref}/ai-route` (`Store.AIRouteTicket`) asks `sarvam-105b`
  to re-read the ticket's original words, validates the proposal, adds any service task the stored
  classification is missing, fills items/quantities the caller stated that are empty, and routes every task
  without an owner through the unchanged team/skill/zone/duty/presence policy. Existing tasks and owners are
  never removed; a quantity the caller never stated is never invented (the task is added and a note says the
  count needs confirming); a service already covered by a sibling ticket of a compound request is not added
  again. The operator request detail has an "AI route" button that reports what the model decided in a notice.
- **Router-and-close run.** New `scripts/ai-route-and-close.mjs` (demo sessions) AI-routed every open ticket
  one at a time and then closed every open task one by one through the runner workflow (Start -> Resolve in
  queue order, note "AI-assisted closure: category confirmed and routed to <runner> for #<number>"). The first
  run covered 121 open tickets; #1149 ("Enakku thanneerum thundum vendum") gained the missing LINEN_DELIVERY
  towel task and was routed to Demo Linen B beside the existing Housekeeping task. A follow-up run with
  `--skip-ai` closed the 8 tickets created by the probe checks. The demo database now has 164 COMPLETED tickets,
  0 open tickets and 0 active assignments.

**Checks**

- `gofmt -l .` clean, `go vet ./...` clean, `go test ./... -count=1` all packages ok, including new
  `TestGateM10AIRouteAddsMissingCategoryAndAssigns` (adds the missing water category, assigns it to an
  eligible runner, keeps the existing owner, idempotent repeat, compound sibling not duplicated, provider
  outage 409, missing chat model 503), `TestServerRehomesItemsToTheirOwningService`, the script-outranks-label
  and romanized quantity tests (`rendu`, `onnu`, `randu`, `moonu`, ...).
- `npm run build` green; visual-check 13/13; interaction-check 9/9; language-check 10/10; caller flow probe
  8/8 (romanized Tamil two-task request with two quantity answers, Tamil auto-detect, receipt with both items,
  library quantity line, recovery after an unrecognised message without refresh); detail actions probe 6/6
  (cancel dialog with required reason, reopen dialog, AI route notice, staff note composer and list).
- Screenshots captured at 1440 / 768 / 390 for the operator cards and the AI-routed two-task detail; overflow
  delta 0px at 768 and 390.

**Limits**

- AI routing is additive: it adds missing service tasks and fills empty facts; it never deletes or rewrites an
  existing task, owner or quantity, and it needs `SARVAM_API_KEY` plus `SARVAM_CHAT_MODEL`.
- Hinglish still keeps the English interface copy (no Hinglish dictionary); romanized Tamil/Malayalam switch
  to the native approved copy and voice. Native-speaker review of the corpus remains PENDING.

### Searchable shadcn select everywhere (2026-12-21)

The owner asked for every dropdown in the product to become a shadcn-style searchable select component.

- `components/ui/input.jsx`: the exported `Select` (aliased `SearchSelect`) is now a combobox built on the
  shadcn pattern: trigger button (`role="combobox"`, same 38px shadcn control, chevron icon) opening a panel with
  a search input (focused on open, clear button), filtered option list, selected check mark, empty state,
  highlighted active option and keyboard support (Up/Down wrap over enabled options, Home/End, Enter selects the
  highlighted or single match, Escape/Tab closes, trigger opens with Enter/Space/Arrows). The panel is
  fixed-positioned from the trigger's rect (flips above when space below is short, aligns end where requested,
  capped to `min(380px, 100vw - 1.5rem)`), so modals and scroll containers never clip it; outside mousedown,
  outside scroll, Escape and resize handle it. `children <option>` are flattened (fragments and mapped lists
  included) and `onChange` still receives `{ target: { value } }`, so every existing call site keeps working
  unchanged and the native `<select>` element no longer exists in the product.
- `CallerRequest.jsx`: the caller language dropdown is the same combobox (`bare`, `hideIcon`, `align="end"`,
  trigger class `caller-lang`, search placeholder "Search language…"), keeping the compact 112px header control
  and the existing chevron.
- `Dashboard.jsx`: the reporting range keeps its calendar icon padding via `triggerClassName="pl-8"`.
- `styles.css`: `.select-popover` (max-content width capped to viewport, foreground text, 120ms ease-out) and
  `.caller-lang-select`.
- Browser rigs updated for the combobox: `interaction-check.mjs` and `ux-compare.mjs` open the runner combobox,
  search the runner name and pick the matching option; `language-check.mjs` opens `.caller-lang`, searches
  "Hindi"/"Tamil" and reads the trigger label for the Automatic detection checks.
- Checks: `npm run build` green; one-off select probe 17/17 (no native `select` on /manual, /operator/tickets,
  /operator/dashboard, every /admin tab and the caller page; service search filters to one option; chosen option
  updates trigger and `data-value`; empty state; Escape; Enter selects; location search; filter applies to the
  list URL; dashboard range is a combobox; caller language popover fits 390px and selects Tamil; manual intake
  popover fits 390px); visual-check 13/13; interaction-check 9/9; language-check 10/10. The test-created tickets
  were closed again with `scripts/ai-route-and-close.mjs --skip-ai` (172 COMPLETED, 0 open).

### Kanban columns in one row and unread notices never truncated (2026-12-21)

The owner reported that the Kanban view showed completed tickets under the Unassigned column and that the bell
panel said "14 unread" while the Unread tab was empty.

- **Kanban wrap.** `.board` used `grid-template-columns: repeat(auto-fit, minmax(190px, 1fr))`. At 1440 the
  content width fits only five of the six columns, so the sixth column (Completed) wrapped into a second grid
  row starting at the left edge — directly beneath the Unassigned column — and its 25 cards made it look like
  completed tickets sat in Unassigned. The board is now a single horizontal row
  (`grid-auto-flow: column; grid-auto-columns: minmax(176px, 1fr)`) with `overflow-x: auto` for narrow screens;
  each column keeps its own bounded height (`calc(100dvh - 300px)` with a `100vh` fallback) and scrolls its own
  cards with a sticky heading. Verified: Unassigned (0) at x=279 and Completed (23) at x=1237 on the same row
  (top 327 when tested), 25 cards split across the six status columns, no page overflow at 1440 or 390, and the
  board scrolls horizontally on mobile.
- **Unread count against a capped list.** `StaffNotifications` returned the newest 50 rows regardless of read
  state while `UnreadCount` counted every unread row, so on an account with 64 notices (14 unread, 50 read) the
  newest 50 rows were all read and the Unread tab showed the empty state beside "14 unread". The query now
  returns every unread notice (however old) plus the most recent read notices up to the limit, newest first, so
  the Unread tab always lists exactly as many rows as the header counts. The empty-state and badge behaviour
  stay unchanged when the count really is zero.
- New integration test `TestNotificationsKeepUnreadVisibleBeyondTheLimit` (M11): two unread notices older than
  55 read ones are both listed beside the 50 most recent read notices (52 rows) with unread = 2.
- Checks: `go test ./... -count=1` all packages ok; browser probe 8/8 (six columns one row, completed column
  last, cards-per-column sums to the page total, bounded column scroll, mobile board scrolls without page
  overflow; operator bell header "64 unread" with 64 unread rows listed).
- Deployment packaging: `Dockerfile.vercel` (hosted demo, PostgreSQL media, migrations + seed on first start)
  remains the Vercel deliverable.
- Ship: commit `82436f4` pushed to `origin/main`
  (https://github.com/humblxdevtools/Humblx-AI-Desk-Managment); the connected Vercel project built and deployed
  it automatically (GitHub commit status "Vercel: Deployment has completed"). Production health at
  https://humblx-ai-desk-managment.vercel.app/healthz reports ready=true, database connected, migrations 9,
  demo mode. The hosted environment has no `SARVAM_API_KEY` set, so `/healthz` honestly reports speech and
  request extraction as unavailable there and the catalog rules are used; adding the Sarvam variables in the
  Vercel project settings enables the same listener as local.

## Documentation pass - clean submission docs, design system PDF and GitHub tidy

- GitHub tree tidied for submission: local-only reference material removed from git tracking (kept on disk,
  git-ignored): the `diagrams/` folder (drawio, PDF, SVGs), `docs/VISUAL-REFERENCE.md`, `docs/ACCEPTANCE-MATRIX.md`,
  `docs/CHANGE-HISTORY.md`, `docs/CHECKPOINTS.md`, `docs/DECISION-HISTORY.md`, `docs/PROVENANCE.md` and
  `docs/SESSION-REFERENCE.md`. All working specifications in `docs/` remain in place with only broken link
  targets re-pointed to kept documents.
- New clean documentation set in `documentation/`: `README.md` (index), `PRD.md` (product requirements),
  `TRD.md` (technical design, architecture Mermaid diagram, API groups, dispatch/extraction/speech design,
  deployment and testing), `DATA-MODEL.md` (domain ERDs, 47-table catalogue, constraints, indexes, enums,
  migration history), `DESIGN-SYSTEM.md` (tokens, typography, components, layouts, accessibility) and
  `Hospital-AI-Desk-Design-System.pdf` (7-page A4 print companion built with Playwright Chromium from
  `frontend/scripts/build-design-system-pdf.mjs`).
- Root `README.md` rewritten as the project front page: overview, documentation map, architecture snapshot,
  local run, configuration, tests, deployment, repository layout and limitations.
- Product was rebuilt from zero inside Fireworks AI Nexus using this PRD and documentation set; this commit
  records the documentation refresh only - no application behaviour changed.

## Admin QR actions - Open Patient / Bystander button and green highlight

- The Admin -> Locations registry card **Open QR Link** action is now highlighted in the caller green
  (`variant="caller"`, `#087f68` / hover `#066b58`) instead of the neutral outline style.
- The location QR dialog (Admin -> Locations -> Room 203 -> View QR / Issue QR) now carries a green
  **Open Patient / Bystander** button that opens the issued caller QR link page (`/request?qr=…`) in a new
  tab; it replaces the previous neutral "Open caller page" button. Copy link and Done are unchanged.
- Checked in headless Chromium against 127.0.0.1:18080: Room 203 card button background rgb(8, 127, 104),
  modal button present, green and opens exactly the issued caller URL (7/7 checks passed).

## Demo entry - Room 203 QR dialog on the workflow page

- The `/demo` workflow step "Open Admin -> Locations -> Room 203 -> QR -> Issue QR" now carries a green
  **Issue Room 203 QR** button right beside the instruction. It uses a temporary admin demo session to
  issue a fresh QR for Room 203 and opens the same QR dialog as Admin -> Locations: QR code, one-time raw
  link, **Copy link**, green **Open Patient / Bystander** (opens `/request?qr=...` in a new tab) and **Done**.
- `api.locations` and `api.issueQR` accept an optional explicit token so the demo page can issue the QR
  without replacing the saved staff session; the dialog closes back to the demo entry.
- Checked in headless Chromium at 1440 and 390 px: 10/10 checks passed (green trigger, dialog title Room 203,
  QR rendered, link shown, green Open Patient / Bystander opens exactly the issued caller URL, Done closes,
  no horizontal overflow at 390 px).

## Fix - green button text contrast (tailwind-merge custom font sizes)

- `cn` merged classes with plain tailwind-merge, which did not know the custom fontSize names
  (`text-body`, `text-caption`, ...), so it treated `text-caption` as a text colour and dropped
  `text-white` from `Button size="sm"` (e.g. the demo page **Issue Room 203 QR** button rendered muted grey
  text on green). `frontend/src/lib/ui.js` now extends tailwind-merge with the custom font-size scale so
  colour and size classes live in separate groups.
- Checked in headless Chromium: **Issue Room 203 QR** (12 px text, white on `#087f68`), modal
  **Open Patient / Bystander** and admin **Open QR Link** all render `rgb(255, 255, 255)` on green (5/5).

## Local UI/UX theme pass (NOT pushed to GitHub) - shadcn/ui + Vercel-style geometry + ElevenLabs palette

- Installed the shadcn/ui library for the Vite React app: `components.json` (new-york, JSX, neutral base),
  `@` -> `src` alias in `vite.config.js`/`jsconfig.json`, `src/lib/utils.js` with the shadcn `cn` helper,
  canonical components added with `npx shadcn@latest add` (button, badge, card, input, label, textarea,
  dialog, tabs, tooltip, separator, skeleton) alongside the existing searchable Select combobox. Radix
  primitives installed: react-tabs, react-tooltip, react-separator, react-dropdown-menu, react-popover,
  react-checkbox, react-switch (already had dialog, label, slot).
- Typography: Geist Variable and Geist Mono Variable bundled through `@fontsource-variable/geist` and
  `@fontsource-variable/geist-mono`; tighter Vercel-like scale (28px/1.15 -0.03em h1, 18px h2, 14px body,
  12px captions); mono labels for eyebrows, Kanban headers, bubble tags and timestamps.
- Colours: ElevenLabs palette - background `#fdfcfc`, black ink, warm stone surfaces `#f5f3f1` / `#ebe8e4`,
  borders `#e7e4e0`, inputs `#d7d2cc`, muted text `#777169` / `#a59f97`, headings `#1c1917`, blue accent
  `#2b7fff` for focus ring, charts and badges. Semantic status badge colours kept. Caller chat palette
  moved to the same neutrals (white chrome, warm dot-grid canvas, black caller bubble, warm receipt card),
  keeping the green caller accent for the send/mic/call/QR actions the product highlights in green.
- Geometry/spacing: radius 10px base (lg 10 / md 6 / sm 4), 232px/56px sidebar, 60px header, compact 36px
  controls, hairline borders, restrained ring-shadows (`xs`/`sm`/`md`/`popover`), denser cards (p-4/p-5),
  blurred modal overlay, tighter dashboard/detail/admin grids.
- Verified locally: build OK (Geist woff2 assets emitted), `visual-check.mjs` 13/13, `interaction-check.mjs`
  9/9, plus headless screenshots of demo entry, login, admin, requests cards, Kanban, detail, dashboard,
  runner and caller desktop/mobile. This theme pass is intentionally NOT pushed to GitHub or Vercel.

## Catalog enrichment pass (local only, NOT pushed) - deep hospital room request catalog

- Expanded the synthetic service catalog from 12 to 42 request types across the existing eight teams and
  41 countable/equipment items (from 8):
  - LINEN: LINEN_DELIVERY (9 items incl. mattress cover, patient gown, bath mat), LINEN_EXCHANGE (soiled
    linen pickup), LINEN_EXTRA_BEDDING (extra blanket/pillow), LINEN_CURTAIN_CHANGE (curtain, privacy screen).
  - HOUSEKEEPING: HK_CLEAN, HK_ROOM_SUPPLY_DELIVERY (21 items: toilet paper, tissues, dental kit, comb,
    shaving kit, slippers, sanitary pad, adult diaper, bedpan/urinal, sanitizer, wet wipes, paper cup,
    cutlery, straw, ice pack, hot water bag, newspaper, mosquito repellent, room freshener), HK_TERMINAL_CLEAN,
    HK_WASTE_REMOVAL, HK_PEST_CONTROL, HK_ODOUR_CONTROL, HK_ROOM_SETUP, HK_SPILL_NON_HAZARDOUS.
  - ENGINEERING: ENG_AC_REPAIR, ENG_PLUMBING, ENG_LIFT_FAULT (LIFT_MAINTENANCE), ENG_FURNITURE_REPAIR
    (CARPENTRY), ENG_WATER_SUPPLY, ENG_MEDICAL_GAS (MEDICAL_GAS, hazard review), ENG_BIOMEDICAL (BIOMEDICAL).
  - ELECTRICAL: ENG_ELECTRICAL, ENG_FIRE_SAFETY, ENG_POWER_BACKUP.
  - IT_SUPPORT: IT_SUPPORT, IT_ROOM_ELECTRONICS (TV/telephone/nurse call), IT_WIFI_GUEST.
  - PORTER: PORTER_TRANSFER, PORTER_EQUIPMENT (7 items: wheelchair, walker, crutches, commode chair,
    stretcher, nebulizer, weighing scale), PORTER_SPECIMEN, PORTER_MEDICINE, PORTER_DOCUMENTS, PORTER_MEAL,
    PORTER_GAS_CYLINDER (oxygen cylinder), PORTER_BELONGINGS.
  - CLINICAL_SUPPORT (human review): CLINICAL_REVIEW, CLINICAL_VITALS_CHECK, CLINICAL_NURSE_ASSIST,
    CLINICAL_URGENT_REVIEW, CLINICAL_DISCHARGE_ASSIST.
  - BIOHAZARD (human review): HK_SPILL_BIO, BIO_SHARPS, BIO_INFECTIOUS_WASTE, BIO_HAZMAT_SPILL.
- Fixtures updated: `fixtures/assignment-baseline.json` (services, routes/skills, team service lists;
  engineers gained CARPENTRY/LIFT_MAINTENANCE/MEDICAL_GAS/BIOMEDICAL, Demo Electrical Annex A gained
  MAIN-LOWER coverage), `fixtures/catalog-request-words.json` (display names + caller phrases for all 42
  services), `fixtures/seed-overlay.json` (41 items with aliases). Re-ran `go run ./cmd/seed -fixtures ../fixtures`
  against the local demo DB (42 services, 41 items, 42 routes, 54 skills) and removed the leftover VISUAL_QA
  test service/item from the demo catalog.
- AI extraction: `extraction.systemPrompt` now prints each service's caller phrases (bounded to 12) and a
  rule that leaks/faults at outlets are repair services, not delivery tasks; `romanizedItemWords` glossary
  extended to all new items. Intent parser: expanded InferAttributes equipment domains (Fire safety,
  Biomedical, Medical gas, Power backup, TV, Telephone, Nurse call, Furniture, plumbing/IT/electrical words),
  area words for waste/pest/terminal cleaning, and hazard urgency words (fire, sparking, short circuit,
  smoke, mercury, acid); fixed `containsWord` so a word or multi-word phrase at the start/end of a sentence
  matches too.
- Verified end-to-end with the live Sarvam extraction on the local demo: 42 admin catalog cards / 41 item rows
  rendered; probes for oxygen outlet leak, specimen transport, TV remote, ventilator alarm, fire alarm,
  lift fault, pest control, power backup, gas cylinder, dinner tray, razor+slippers, extra blanket, nurse
  assist, discharge help, PPE disposal all classified to the intended service with items/attributes; lift
  probe ticket assigned to Demo Engineer A via the AUTO retry; probe ticket cancelled after check.
- Tests: new intake unit tests (enriched attributes, rule routing for pest/lift/fire, hazard urgency) and
  extraction prompt phrase assertion; `go test ./...` all green, `interaction-check.mjs` 9/9. Not pushed.

## Caller side back to WhatsApp colours, WhatsApp voice call screen, end-call sends (24 Dec 2026)

- Root cause of the Vercel-only "That message did not contain a hospital request I can act on" error: the
  Vercel project has no `SARVAM_API_KEY`, so `/healthz` reports `speech_provider_key=false` and the
  English catalog rule extractor runs instead of the sarvam-105b model extractor. Local `.env` supplies
  the key. Commit `729e813` (catalog enrichment) was also still local-only and is now pushed.
- Palette: staff pages keep the ElevenLabs tokens; the caller chat, recorder and call surfaces use WhatsApp
  colours (`wa` / `caller` / `call` tokens in `tailwind.config.js`): teal header `#008069`,
  wallpaper `#efeae2`, caller bubble `#d9fdd3`, assistant bubble white, composer bar `#f0f2f5`,
  accent `#008069`/`#00a884`, blue ticks `#53bdeb`; chat bubbles get WhatsApp corner radii; the
  recorder and call-ended cards switch from blue/stone to WhatsApp green.
- Call screen rewritten as a WhatsApp voice call on `shadcn` Button/Input primitives: top bar + peer
  avatar + pulsing status with timer, live conversation rendered as WhatsApp call bubbles (assistant and
  caller, plus the live listening bubble), WhatsApp-style composer, round Mute/Repeat/Chat controls and a
  68px red PhoneOff hang-up button (no wrapped text). Capability notes moved into the Details disclosure.
- End call now sends: the final partial turn is archived without an assistant reply/TTS round-trip, any
  in-flight turn is awaited, then the caller's words run through the same intake path as the composer
  (`sendCallTranscript`) - `READY_TO_COMMIT` saves immediately with "Request sent #..." shown on the
  ended card; otherwise the next question or review step is surfaced. General Desk still confirms in chat.
- Verified: `npm run build`; Playwright probe (mobile 412x915 + desktop 1280x860) for call screen,
  bubbles, end-to-send (ticket #1195 saved) with 0 page errors and 0 overflow; `interaction-check.mjs` 9/9.

## Multilingual extraction fixes: "pani chaiye" no longer a water fault, regional language switching

- Root cause of "pani chaiye" becoming "Hot water and water cooler fault" (plus a phantom Room supply
  task): sarvam-105b proposed ENG_WATER_SUPPLY with a WATER_BOTTLE item, and validateTasks moved the item
  to its owning delivery service while keeping the empty fault task. "water cooler not working" had the
  opposite stray-item bug (ENG_WATER_SUPPLY plus a water bottle delivery task).
- Extraction prompt (systemPrompt) now reads in three explicit steps - detect the language, translate the
  whole message to English, then match that English meaning to the catalog - and covers Bhojpuri,
  Maithili, Bengali, Marathi, Telugu, Kannada, Gujarati, Punjabi, Odia, Hinglish, Manglish and Tanglish
  with romanized vocabulary. New rules: request words (chahiye/chaiye/venum/venam/kavali/bring/need...)
  mean a delivery, never a fault; drinking water words always map to HK_ROOM_SUPPLY_DELIVERY/WATER_BOTTLE
  and NEVER to ENG_WATER_SUPPLY; ENG_WATER_SUPPLY only for hot/cold water, geyser, cooler, heater or
  purifier faults; services whose catalog line says "items: none" must return an empty items array.
- Server-side guard in validateTasks (intake.HasFaultSignal + intake.HasRequestVerb): a fault/cleanup
  service that only carried stray items from another service is dropped as a phantom when the message is
  a plain item request, and keeps no stray items when it is a real fault report; a delivery service that
  owns none of the proposed items is dropped unless the message reports a fault.
- Language tags: NormalizeLanguageTag / LanguageDisplayName cover Bhojpuri (bho-IN/bho-Latn), Maithili,
  Nepali, Kashmiri, Sindhi, Konkani, Dogri, Manipuri, Bodo, Sanskrit, Santali, Spanish and Arabic; the
  extraction prompt can label Bhojpuri as bho-Latn/hi-Latn.
- Script detection bug: the danda (U+0964/U+0965) is shared by Devanagari and Bengali script, so Bengali
  text was being forced to hi-IN. scriptLanguage now counts letters per script ignoring the danda, and
  keeps the model's more specific label when it belongs to the same script family (Marathi in Devanagari,
  Assamese in Bengali script); the caller chat's followInput has the same danda-safe script counting.
- Caller copy now follows every language with an approved dictionary (Bengali, Gujarati, Kannada, Marathi,
  Odia, Punjabi, Telugu, Assamese, Urdu, Maithili, ...) through TAG_LOCALES, not only Hindi/Tamil/Malayalam;
  Bhojpuri/Latin-script languages stay on the English source but show their detected name beside
  Automatic, and the composer's saved status is translated through copy.t.
- Verified locally: go test ./... all packages ok; intake smoke: "pani chaiye" / "enikku vellam venam" /
  "hamaar paani chahiye" / "हमरा पानी चाही" -> HK_ROOM_SUPPLY_DELIVERY WATER_BOTTLE (asks quantity, answer
  2 commits, ticket assigned to Synthetic Housekeeping Team / Demo Housekeeping A); "water cooler not
  working" -> ENG_WATER_SUPPLY only; "paani gir gaya hai" -> HK_SPILL_NON_HAZARDOUS; Bengali -> bn-IN;
  "enakku rendu towel venum" -> LINEN_DELIVERY TOWEL x2. Browser probe: Hinglish/Hindi/Tamil/Bengali copy
  switches with the detected language; language-check.mjs 10/10; interaction-check.mjs 9/9.
- Hosted database drift found while smoke-testing production: the Vercel/Neon demo database still held the
  first-seed 12-service / 8-item catalog because hosted startup seeded only when the site row was missing,
  so new services such as ENG_WATER_SUPPLY did not exist in production and the model path fell back to the
  catalog rules for them. hosted.go now runs the idempotent fixture seed on every hosted start, so each
  deploy brings an existing database up to the current catalog, items, teams and routes.

## Caller header polish: separation shadow, location chip, no site-name line

- `header.caller-chrome` now casts a shadow (`0 3px 10px rgb(11 20 26 / 28%)`, `0 1px 2px`) and sits one
  z-layer above the canvas, so the teal WhatsApp header reads as a distinct bar over the chat wallpaper.
- `p.caller-subtitle` (the scanned location) is the caller's primary fact in the header: it is now a white
  chip (white text, semibold, 18% white pill) with a 13px pin icon instead of muted 82% secondary text.
- `p.caller-site` ("P4 Synthetic Demo Hospital") was removed from the caller header and its CSS rules
  deleted: the caller already knows the hospital they are in. The local demo context strip above the app
  keeps the site name for demo clarity.
- Verified: `npm run build`; Playwright probe at 412x915 and 1280x860 reports the shadow, chip background
  `rgba(255,255,255,0.18)`, subtitle "Room 203" and zero `.caller-site` nodes; screenshots
  `.local/header-mobile.png`, `.local/header-desktop.png`.
