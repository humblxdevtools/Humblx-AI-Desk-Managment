# Hospital AI Desk — Technical Requirements Document (TRD)

| | |
|---|---|
| **Product** | Hospital AI Desk |
| **Version** | 1.0 |
| **Date** | 21 December 2026 |
| **Status** | Architecture and implementation record for the rebuilt application |
| **Related documents** | [PRD](PRD.md) · [Data Model & ERD](DATA-MODEL.md) · [Design System](DESIGN-SYSTEM.md) · [API reference](../docs/API.md) |

---

## 1. Architecture overview

The product is a **single Go service** that serves the JSON API and the built React single-page application from the same origin, backed by **PostgreSQL 15** and a server-side **Sarvam AI adapter**.

```mermaid
flowchart LR
    subgraph Client["Browser"]
        Caller["Caller UI<br/>React SPA<br/>chat, record, call, library"]
        Staff["Staff workspace<br/>Admin / Operator / Supervisor<br/>requests, dashboard, settings"]
        Runner["Runner console<br/>queue, start/resolve"]
    end

    subgraph Service["Go service (net/http)"]
        API["httpapi<br/>89 routes, auth middleware,<br/>same-origin SPA hosting"]
        Store["store<br/>SQL, transactions,<br/>dispatch, media metadata"]
        Intake["intake<br/>rules extractor,<br/>readiness, localized quantities"]
        Extraction["extraction<br/>sarvam-105b prompt +<br/>catalog validation"]
        Dispatch["dispatch<br/>eligibility + ranking"]
        Call["call<br/>coverage + recap"]
        Media["media<br/>sniffing, hashing,<br/>private objects"]
        Provider["provider.Sarvam<br/>Saaras v4 STT · Bulbul v4 Flash TTS<br/>sarvam-105b chat"]
    end

    DB[("PostgreSQL 15")]
    Files[("Private media<br/>filesystem / PG objects")]
    Sarvam["Sarvam AI API"]

    Caller --> API
    Staff --> API
    Runner --> API
    API --> Store
    API --> Intake
    API --> Extraction
    API --> Dispatch
    API --> Call
    API --> Media
    API --> Provider
    Store --> DB
    Media --> Files
    Extraction --> Provider
    Provider --> Sarvam
```

Key characteristics:

- **Same-origin, no frontend server:** the Go binary serves `/api/v1/*` and static SPA assets (`BROWSER_DIST`), so deployment is one process.
- **Server-authoritative state:** drafts, tasks, validation, readiness, assignment, coverage and policies are computed on the server; the browser only renders and submits intent.
- **Provider behind an adapter:** all Sarvam calls (STT, TTS, chat extraction) live in `internal/provider` and are optional; when no key is configured the product falls back to deterministic behaviour and says so honestly.
- **Background duties:** the process starts two bounded tickers (durable assignment retry, synthetic demo presence refresh) that can be disabled with env vars.

---

## 2. Repository layout

```text
DeskFirework.ai/
├── backend/                     Go 1.26 service
│   ├── cmd/deskfirework/        main, hosted bootstrap (auto migrate + seed)
│   ├── cmd/seed/                idempotent synthetic seed command
│   ├── cmd/refreshpresence/     demo presence helper
│   └── internal/
│       ├── config/              config + .env loader (dotenv.go)
│       ├── domain/              draft, tasks, questions, provenance types
│       ├── intake/              rule extraction, readiness, localized quantities, model types
│       ├── extraction/          sarvam-105b prompt, parsing, catalog validation, item re-homing
│       ├── provider/            Sarvam adapter (STT, TTS, chat) + error taxonomy
│       ├── dispatch/            pure eligibility/ranking/coverage policy
│       ├── call/                call archive coverage + recap types
│       ├── media/               byte sniffing, hashing, private object store
│       ├── store/               SQL layer: drafts, tickets, dispatch, media, policies, AI routing
│       └── httpapi/             HTTP routes, auth, middleware, handlers
├── frontend/                    React 18 + Vite + Tailwind CSS SPA
│   ├── src/shell/               AppShell, CallPanel, Recorder, MediaPanel
│   ├── src/pages/               CallerRequest, OperatorTickets, Dashboard, RunnerConsole, AdminSettings, ManualIntake, DemoEntry, LoginPage
│   ├── src/components/ui/       shadcn-style primitives: Button, Badge, Card, Modal, Input, Textarea, searchable Select
│   ├── src/lib/                 api client, useCopy localization, ui helpers, formatItems
│   └── scripts/                 browser check rigs (visual, interaction, language, ux-compare)
├── db/migrations/               9 additive SQL migrations (001–009)
├── fixtures/                    synthetic reference data (catalog words, evaluation scenarios, caller-copy corpus)
├── docs/                        detailed behavioural and interface references
├── documentation/               PRD, TRD, data model/ERD, design system guide + PDF
├── scripts/                     Start-LocalDemo.ps1, Run-DemoWalkthrough.ps1, Invoke-Migrations.ps1, ai-route-and-close.mjs
├── Dockerfile.vercel            hosted demo image (Node build → Go build → Alpine runtime)
└── docker-compose.yml           isolated local PostgreSQL 15 (port 25432)
```

---

## 3. Technology choices

| Area | Choice | Notes |
|---|---|---|
| Backend language | Go 1.26 | Single binary, stdlib `net/http` routing with method+path patterns |
| Database | PostgreSQL 15 | UUID keys, JSONB drafts, transactional guarantees, advisory locks |
| DB driver | `github.com/lib/pq` | Prepared statements and `pq.StringArray` for `text[]` |
| Frontend | React 18 + Vite 5 | SPA with react-router-dom |
| Styling | Tailwind CSS + CSS custom properties | shadcn-style tokens (HSL triplets), component classes in `styles.css` |
| UI primitives | shadcn-style on Radix-compatible patterns (local components) | Button, Badge, Card, Modal, Input, Textarea, searchable Select |
| Icons | `lucide-react` | Consistent 14–24 px icon set |
| TTS/STT/Chat | Sarvam AI (`saaras:v4`, `bulbul:v4-flash`, `sarvam-105b`) | Server-side adapter; optional, degrades honestly |
| Testing | `go test` + PostgreSQL integration tests; Playwright browser checks | No mocks for database behaviour in integration gates |
| Hosting | Vercel (container image) + local Docker | `Dockerfile.vercel` with `DESKFIREWORK_HOSTED_DEMO=true` |

---

## 4. Configuration

Configuration is read from environment variables, with an optional single local **`.env`** at the repository root (git-ignored; parsed by `internal/config/dotenv.go`). The loader checks `DESKFIREWORK_ENV_FILE`, then `./.env`, then up to five parent directories; values already set in the process environment always win; values are never logged.

| Variable | Default | Purpose |
|---|---|---|
| `DESKFIREWORK_LISTEN` | `127.0.0.1:18080` | Local listen address |
| `DATABASE_URL` | local synthetic demo DSN | PostgreSQL connection |
| `DATABASE_URL_UNPOOLED` | — | Direct connection used by hosted demo when set |
| `DEMO_MODE` | `true` | Enables demo sessions, synthetic presence worker |
| `SYNTHETIC_SITE_CODE` | `p4-synthetic-demo` | Site scope for seed and workers |
| `BROWSER_DIST` | `frontend/dist` | Built SPA directory served by the Go binary |
| `MEDIA_DIR` | `data-local/media` | Local private media root |
| `CALLER_COPY_FILE` | `fixtures/caller-copy-reference.json` | Approved caller copy corpus |
| `BROWSER_BASE_URL` | `http://localhost:18080` | Base used in generated caller links |
| `SARVAM_API_KEY` | — | Server-side provider key (never sent to browser) |
| `SARVAM_BASE_URL` | `https://api.sarvam.ai` | Sarvam API base |
| `SARVAM_STT_MODEL` | `saaras:v4` | Speech-to-text model |
| `SARVAM_TTS_MODEL` | `bulbul:v4-flash` | Assistant voice model |
| `SARVAM_TTS_SPEAKER` | `shubh_enhi_ads` | Default voice persona (English/Hinglish) |
| `SARVAM_TTS_LANGUAGE` | `en-IN` | Default synthesis language |
| `SARVAM_CHAT_MODEL` | `sarvam-105b` | Request extraction model |
| `ASSIGNMENT_RETRY_SECONDS` | `15` | Durable assignment retry ticker (0 disables) |
| `DEMO_PRESENCE_SECONDS` | `45` | Synthetic demo presence refresh ticker (0 disables) |
| `DESKFIREWORK_HOSTED_DEMO` | — | Enables hosted bootstrap: auto migrations/seed, PG media, `PORT` listen |
| `PORT`, `VERCEL_URL`, `VERCEL_PROJECT_PRODUCTION_URL`, `VERCEL_ENV` | — | Hosted networking (used only in hosted mode) |

---

## 5. Backend design

### 5.1 Package responsibilities

- **`config`** — typed configuration, single-.env loader, intervals parsing with validation.
- **`domain`** — pure data structures shared across packages: `Draft`, `DraftTask`, `DraftItem`, `Question`, `Provenance`, `Catalog`, `Receipt`.
- **`intake`** — deterministic catalog rule extractor, readiness evaluation (`Evaluate`), one-question selection (`nextQuestion`), answer application (`ApplyAnswer`), quantity parsing (`ParseQuantityText`), localization helpers (`NormalizeLanguageTag`, `LanguageDisplayName`), model-proposal types (`ModelProposal`, `ModelExtractor`).
- **`extraction`** — builds the `sarvam-105b` prompt from the live catalog and romanized glossary, parses the JSON answer, validates facts, re-homes items to their owning service, constructs `[]domain.DraftTask`.
- **`provider`** — `Sarvam` adapter: `Transcribe` (multipart `/speech-to-text`), `Synthesize` (`/text-to-speech` with per-language persona selection), `Chat` (`/v1/chat/completions` with `reasoning_effort: null` and `response_format: json_object`); classifies failures (`not_configured`, `unauthorized`, `credits_exhausted`, `rate_limited`, `timeout`, `unreachable`, `invalid_request`, `provider_error`).
- **`dispatch`** — pure policy functions: `Evaluate(candidates, request)`, `Rank(eligible)`, `AllowedTransition`, `RetryAllowed`, `ParentStatus`, `ComputeCoverage`, `BuildRecap`.
- **`call`** — call coverage computation (`NATIVE` is always `LIMITED`; notice changes when assistant turns carry provider audio) and recap construction.
- **`media`** — byte sniffing (WAV, WebM, OGG, MP4, JPEG, PNG), SHA-256, duration parsing, private object store abstraction for filesystem and PostgreSQL object modes.
- **`store`** — the data layer (`Store`): drafts (create, mutate with revision check, commit with idempotency, answers), tickets (views, filters, notes, corrections, operator actions, lifecycle), dispatch (candidates, assignment in transaction, retry, AI route, auto retry, presence refresh), media metadata and retention, policies, sessions, notifications and health.
- **`httpapi`** — `Server` wiring (speech adapter, model extractor), route registration (89 routes), auth middleware (`staff(capability)`, `caller`, `intake`), JSON helpers, handlers for service, staff, caller, desktop, assignment, admin, media, calls, presentation.

### 5.2 Authentication and authorisation

- **Staff sessions**: local credential login (`local_staff_credentials`, bcrypt) or guarded demo sessions (`POST /api/v1/demo/sessions` with a role, optional runner staff id; demo mode only). Session tokens are stored hashed (`staff_sessions.token_hash`) with expiry and revocation; capabilities (`admin:read`, `admin:write`, `catalog:read`, `catalog:write`, `locations:read`, `locations:write`, `qr:write`, `tickets:read`, `tickets:write`) are checked by route middleware.
- **Caller sessions**: created by exchanging a QR raw token (`POST /api/v1/intake/sessions`). Token digest stored; scoped to site, location (or reception mode with room-choice required), expiry and idle timeout; revoked when QR is revoked or session expires.
- **Media reads**: each stored recording/photo/call segment is read through an authorising route that checks caller ownership (session or ticket's session) or staff capability; staff playback requests are audited (`voice_media_audit`).
- **Caller vs staff separation**: staff cannot post caller intake routes; callers cannot call staff routes.

### 5.3 Draft lifecycle

```mermaid
stateDiagram-v2
    [*] --> Created: POST /intake/drafts (extraction + Evaluate)
    Created --> NeedsClarification: missing required field
    NeedsClarification --> NeedsClarification: POST answers (one field cleared, next question chosen)
    NeedsClarification --> ReadyToCommit: last missing field answered (fixed room)
    NeedsClarification --> NeedsReview: last field answered (manual intake / staff)
    Created --> ReadyToCommit: facts complete (fixed room typed/record)
    Created --> ReadyToConfirm: facts complete (General Desk reception mode)
    ReadyToConfirm --> ReadyToCommit: POST confirm (exact revision)
    NeedsReview --> ReadyToCommit: POST confirm (exact revision)
    ReadyToCommit --> Committed: POST commit (idempotency_key, expected_revision)
    Created --> NoAction: no catalog service found
    NeedsClarification --> NoAction: no actionable request
    Committed --> [*]
```

- **Revision safety**: every mutation takes `expected_revision`; the draft row is locked `FOR UPDATE`, and a mismatch returns `409 stale_or_conflict`. Each accepted mutation increments `revision` and appends an `intake_draft_revisions` row.
- **Readiness** (`intake.Evaluate`): per-task missing fields derive from the catalog (`required_fields`): location (fixed room vs reception confirmation), item (service with items but none resolved), quantity (item quantity missing), destination, attributes (area, equipment, spill type, hazard/human review handled as a flag).
- **Question selection** (`nextQuestion`): priority `quantity (0) → item (1) → location (2) → other (3)`; the first chosen question carries task key, path, field, reason, fallback wording, `copy_key` (`ask.quantity`, `ask.room`) and item name for translation.
- **Answers** (`ApplyAnswer`): quantity answer parsed with `ParseQuantityText` (digits, native numerals, localized number words); location resolved against registered locations only; the original `source_transcript` is never changed.
- **Commit** (`CommitDraft`): in one transaction it creates one ticket per task (`parent_compound_id`, `compound_index`, `compound_total` when multiple), ticket tasks/items, ticket events, starts SLA cycles from active policies, binds committed voice media, assigns each task (`assignTaskTx`) unless the task needs human approval, stores an idempotency record keyed by `(session, idempotency_key)` with payload hash, and returns receipts (ticket, task, owner, team, items).

### 5.4 Extraction pipeline

1. **Rule extractor (`intake.ExtractWithHints`)** — normalises text (Unicode letters/marks/numbers kept, punctuation dropped), matches service aliases and item aliases, handles compound split (windows around each service), extracts quantities near items (explicit numbers, English words, `a`/`an`, depletion detection), infers attributes (equipment, spill type, area) and urgency (`POSSIBLE_HAZARD` for hazard words, `URGENT` for urgency words, else `ROUTINE`).
2. **Model extractor (`extraction.Extractor`)** — used whenever the store has an extractor wired (Sarvam key plus chat model configured):
   - **Prompt** (system): describes the JSON shape, language tags (native and `-Latn`), romanised reading rules, one-task-per-service rule, quantity honesty, urgency rules, English staff summary, evidence quote rules, a per-item romanized glossary (`TOWEL`: thundu/thundum/thundam, `WATER_BOTTLE`: thanneer/thanni/paani/vellam/botal, …) and the live catalog listing.
   - **Request**: `POST /v1/chat/completions`, model `sarvam-105b`, `temperature 0.1`, `reasoning_effort: null`, `response_format: {"type": "json_object"}`.
   - **Parsing**: strips fences/prose around the JSON object; tolerant `flexQuantity` accepts numbers, numeric strings or null (unusable values become null, never errors).
   - **Validation & re-homing** (`validateTasks`): drops unknown services; for each proposed item finds whether the proposed service lists it, otherwise finds the catalog service that owns that item code/name and moves it there (creating that service's task), so a towel proposed inside room supply becomes a `LINEN_DELIVERY` task; drops unknown items; keeps only explicit positive quantities ≤ 1000; validates urgency; validates language via `NormalizeLanguageTag`; script detection (Devanagari → `hi-IN`, Tamil → `ta-IN`, Malayalam → `ml-IN`, etc.) overrides conflicting model labels; Latin-script Hinglish stays `hi-Latn`.
   - **Fallback**: provider error, invalid JSON or zero valid tasks → the deterministic rules extractor is used and provenance records `provider: "none", model: "catalog-rules"`.
   - **Provenance**: `extractor: "sarvam-json-extractor" | "catalog-rule-extractor"`, `provider`, `model`, `language`, `version`; the draft's language flows to tickets as `original_language` display name and `original_transcript` keeps the caller's exact words.
3. **Language hints**: the browser may send `language_hint` (current locale or detected tag); it is used only when the extractor detected nothing itself.

### 5.5 Speech and call pipeline

- **Speech-to-text (`POST /api/v1/intake/recordings/transcribe`)**: raw audio bytes, container sniffed (fallback to declared type), 45 s timeout, calls Saaras v4 multipart (`model`, `mode=transcribe`, `file`); 200 returns `transcript`, `language_code`, `provider`, `model`, `request_id`, `bytes_received`, `capability`; without a key or on error returns the classified error with `transcript: null` (never invented text).
- **Text-to-speech (`POST /api/v1/intake/calls/{id}/assistant-text/{turnID}`)**: with provider configured the assistant text and optional `language_code` are synthesised (20 s timeout) and stored through `AppendAssistantTurn` with provider `SARVAM` and model provenance; success returns `segment_status: AVAILABLE`, `audio_path`, `language_code`, `speaker`, `request_id`; failure stores the turn as `TEXT_ONLY` with a classified `provider_error` and notice.
- **Voice persona map** (`voiceFor`): `en-IN` → configured speaker (`shubh_enhi_ads`), `hi-IN` → `shubh_hi_customer`, `ta-IN` → `aravind_ta_ads`, `ml-IN` → `sanchita_hi_assistant`, `hi-Latn` (Latin Hinglish) → `en-IN` + `shubh_enhi_ads`, `ta-Latn`/`ml-Latn` → their native language persona; other documented codes use their Bulbul v4 Flash customer personas (`bn-IN`, `gu-IN`, `kn-IN`, `mr-IN`, `od-IN`, `pa-IN`, `te-IN`); unknown tags keep the configured default.
- **Call archive**: `voice_call_archives` has mode `NATIVE` or `SERVER_AUDIO`, expected turn ids and status; `voice_call_segments` store each caller/assistant turn (speaker, text, language, audio metadata, provider, model, status, playback state/played ms). `POST .../caller/{turnID}` accepts raw audio + headers (`X-Turn-Text`, `X-Duration-Ms`, `X-Offset-Ms`); retries with the same turn id update the segment. `POST .../playback/{turnID}` records `STARTED|COMPLETED|INTERRUPTED|FAILED|NOT_REPORTED` with played milliseconds.
- **Coverage (`call.ComputeCoverage`)**: counts caller segments, voice segments (status AVAILABLE with bytes), text-only segments, missing turns; states `ORIGINAL_AUDIO_COMPLETE`, `PARTIAL`, `LIMITED` (any NATIVE call or partial capture), `TEXT_ONLY`. Native-mode notice distinguishes whether assistant turns carry stored provider audio.
- **Recorder controller (browser)**: microphone capture with activity meter, 10 s silence/inactivity stop, live captions unavailable notice, review card with playback/replay/delete, server transcription on review, composer integration.

### 5.6 Dispatch and assignment

**Eligibility** (`dispatch.Evaluate`) is evaluated in a fixed order; the first failing rule is the exclusion reason:

1. profile inactive → `PROFILE_INACTIVE`
2. wrong team → `WRONG_TEAM`
3. capacity < 1 → `NO_CAPACITY`
4. in-progress ≥ capacity → `NO_USABLE_CAPACITY`
5. missing skill → `MISSING_SKILL`; not yet valid → `SKILL_NOT_YET_VALID`; expired → `SKILL_EXPIRED`
6. zones non-empty and request zone non-empty and zone not allowed → `OUTSIDE_ZONE`
7. duty not `ON_DUTY`: `BREAK` → `ON_BREAK`, else `OFF_DUTY`
8. heartbeat missing, future or older than 120 s → `STALE_PRESENCE`

**Ranking** (`dispatch.Rank`): score = `reserved / capacity × 100 + workload_minutes / 10 + assignments_7d × 2`; lowest wins, ties broken by lowest staff id. Every assignment stores `policy_version = "balanced-queues-v1"` and the score breakdown.

**Assignment transaction** (`assignTaskTx`):
- Reads the room zone **inside the transaction** (join through `tickets → hospital_locations` using `tx`, not a second connection) so zone eligibility is enforced at commit time.
- Sets `last_assignment_attempt_at = NOW()` while remembering the previous attempt clock.
- On no eligible owner: writes `ASSIGNMENT_UNAVAILABLE` audit event with zone and per-candidate exclusion reasons (deduplicated if an identical payload already exists since the previous attempt clock), notifies desk roles once per unchanged waiting interval (`queueDeskReviewSince` using the previous attempt clock as the window start), and keeps the ticket `UNASSIGNED`.
- On winner: inserts `ticket_task_assignments` (version 1, status ASSIGNED), writes `OWNER_ASSIGNED` audit, sets ticket status ASSIGNED, and notifies the runner.
- **Work queue** (`assignment_work_queue`): per-runner ordered queue with position and size; runner start is head-only.

**Retries and demo presence**:
- `RetryAssignment` (manual) respects the 30 s throttle using `dispatch.RetryAllowed`.
- `AutoRetryUnassigned` (background, `ASSIGNMENT_RETRY_SECONDS`) selects tasks that never had any assignment row, are not human-attention and belong to open tickets, whose attempt clock is older than 30 s, and attempts each in its own transaction with `FOR UPDATE … SKIP LOCKED`.
- `RefreshPresence` (`DEMO_PRESENCE_SECONDS`, demo mode) sets every active profile heartbeat to now; logged explicitly as a synthetic demo affordance.
- `main.go` starts tickers with a context cancelled on shutdown; both run once immediately at start.

**Tickets keep their owner after completion**: the task projection joins the active assignment while a ticket is open, and the latest (ended) assignment once the ticket is `COMPLETED`, `CLOSED` or `CANCELLED`, so completed cards and detail pages show the team and runner who did the work.

**AI route (`Store.AIRouteTicket`, `POST /api/v1/assignment/tickets/{ref}/ai-route`)**:
1. Loads the ticket's original `transcript`; calls the configured extractor outside any transaction.
2. In a transaction locks the ticket, loads existing tasks by service code and (for compound tickets) the services covered by sibling tickets.
3. For each proposed task: if the service exists on this ticket, fills empty items/quantities (`applyProposedFactsTx`, never overwriting a stored quantity or removing an item; null quantities are never invented); if a compound sibling already covers the service, skips; otherwise inserts a new task with catalog items that have stated quantities, an SLA cycle when a policy applies, and records notes for items whose quantity was not stated.
4. Routes every task without an active owner via `assignTaskTx`.
5. Refreshes parent status, writes an `AI_TRIAGE` ticket event with the model, language, proposed/added/filled/assigned lists and request id, and returns the ticket plus `ai` decision object. Without a configured chat model the endpoint answers `503 provider_unavailable`.

### 5.7 Tickets, corrections, notes, lifecycle, SLA

- **Ticket statuses**: `PENDING_APPROVAL`, `UNASSIGNED`, `ASSIGNED`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED`, `REASSIGNED`, `ON_HOLD`, `CLOSED`, `REOPENED`; parent status aggregation via `dispatch.ParentStatus` (all resolved → COMPLETED; any in-progress → IN_PROGRESS; etc.).
- **Views** (`ticketViewByID`) include tasks (service, summary, urgency, instructions, human attention, assignment state/owner/team/queue, items, notified_at), events, attachments (voice media/photo summaries), staff notes (staff view only) and compound progress.
- **Staff notes** (`AddNote`) insert `ticket_staff_notes`, append a `STAFF_NOTE` ticket event and return the refreshed ticket with notes (`note_id`, `author_name`, `body`, `created_at`).
- **Corrections** (`CorrectTask`) update summary/instructions/items with a reason and append audit; original transcript and audio stay untouched.
- **Operator actions** (`OperatorAction`): `approve` → ASSIGNED (dispatches tasks), `close` → CLOSED, `cancel` → CANCELLED, `reopen` → UNASSIGNED; close/cancel require a reason; every action writes `operator_ticket_events` and `ticket_events`.
- **SLA**: `ticket_sla_policies` are versioned per service and urgency (response minutes, resolution minutes, reminder, escalation, demo-only, pause-on-hold). Committing starts a `ticket_sla_cycles` row when an active policy matches; resolving/completing closes the clock; `ticket_sla_events` records SLA events. The dashboard reads persisted cycles for due-today and average resolution.
- **Notifications**: `deliverInAppTx` writes a `delivery_outbox` intent and a `staff_notifications` row per recipient. `StaffNotifications` returns **every unread notice** plus the most recent read notices up to the limit (newest first), so the unread tab always matches `UnreadCount`.

### 5.8 Media and private storage

- **Filesystem mode (local):** private root `MEDIA_DIR`; object key `voice_media.storage_key`; bytes written on upload and hashed; files never exposed by static hosting.
- **PostgreSQL mode (hosted):** `voice_media_objects` table stores bytes (`bytea`) with status, legal hold and original transcript; selected by `DESKFIREWORK_HOSTED_DEMO=true`.
- **Recordings** (`voice_media`): upload via raw bytes with `Content-Type`, `X-Media-Key` (UUID idempotency) and optional `X-Duration-Ms` (server WAV parsing authoritative); sniffed media type must be an accepted audio container; duration, bytes and SHA-256 stored; transcript and language code may be set when attached to a draft; status `STAGED → COMMITTED → DELETE_PENDING/DELETED`.
- **Photos** (`request_photos` + `draft_request_photos`): raw image upload with `X-Photo-Key`, `X-File-Name`; metadata includes width/height where available; attached to drafts for human reference only.
- **Call media**: caller-turn audio and assistant WAV use the same private media store; `GET /api/v1/intake/calls/{callID}/audio/{turnID}` and staff call archive routes enforce scope.
- **Retention**: `hospital_recording_policies` (policy mode, reference, notice, retention_days, orphan_hours, cleanup_enabled, include_existing, urgent help contact, effective_from, version). Cleanup is disabled unless configured; deletion is audited (`voice_media_audit`) and respects `legal_hold`.
- **Audit**: `voice_media_audit` records actor, object type/id, action, reason, payload.

### 5.9 Presentation and localization backend

- `GET /api/v1/intake/copy` lists the 24 dictionaries and layers with their notice; `GET /api/v1/intake/copy/{locale}` returns `{entries: {englishSource: translated}}` for the chosen locale from the approved corpus file (`CALLER_COPY_FILE`, default `fixtures/caller-copy-reference.json`). Locale names are validated against the corpus.
- Server-side question copy uses `copy_key` (`ask.quantity`, `ask.room`) plus `item_name` so the browser can translate with template placeholders (`How many {item}?`).
- Recorded language tags and draft languages are canonicalised (`intake.NormalizeLanguageTag`) and displayed with `LanguageDisplayName` (`hi-Latn` → Hinglish, `ta-Latn` → Tamil, etc.).

### 5.10 Health and operations

`GET /healthz` returns: `ready`, `database`, `migrations_applied`, `latest_migration`, `build`, `demo_mode`, `synthetic_site`, `spa_bundle`, `media_available`, `media_detail`, `env_file_loaded`, `speech_provider_key`, `speech_transcription`, `speech_stt_model`, `speech_tts_model`, `request_extraction`, `request_extraction_model`, `time`.

---

## 6. API surface

All routes live under `/api/v1` except `/healthz` and static assets. 89 route handlers are registered in `backend/internal/httpapi/server.go`; full wire contracts are in [docs/API.md](../docs/API.md) and [docs/API-INVENTORY.md](../docs/API-INVENTORY.md). Groups:

| Group | Representative routes |
|---|---|
| Service & demo | `GET /healthz`, `GET /api/v1/demo`, `POST /api/v1/demo/sessions` |
| Staff sessions | `POST /api/v1/staff/sessions`, `GET/DELETE /api/v1/staff/sessions/current` |
| Admin | `/api/v1/admin/locations` (GET/POST/PATCH), `/api/v1/admin/catalog`, `/api/v1/admin/qr-bindings` (+revoke), `/api/v1/admin/assignment/teams|profiles`, `/api/v1/admin/catalog-editor/service|item`, `/api/v1/admin/catalog/routes`, `/api/v1/admin/catalog/{id}/routing`, `/api/v1/admin/recording-policy`, `/api/v1/admin/caller-session-policy`, `/api/v1/admin/synthetic/presence`, `/api/v1/admin/dashboard` |
| Caller intake | `POST /api/v1/intake/sessions`, `GET /api/v1/intake/sessions/current`, `POST .../activity`, drafts (`POST`, `GET`, `answers`, `confirm`, `commit`), submissions lookup, recordings (`upload`, `transcribe`, `discard`, attach), photos, `GET /api/v1/intake/recording-policy`, `/api/v1/intake/copy` |
| Caller tickets | `GET /api/v1/intake/tickets`, `GET .../{ref}`, `POST .../{ref}/urgent`, media/voice-media/photo reads |
| Browser call | `POST /api/v1/intake/calls`, `GET .../{callID}`, `/recap`, `/caller/{turnID}`, `/assistant/{turnID}`, `/assistant-text/{turnID}`, `/playback/{turnID}`, `/audio/{turnID}`, `/drafts/{draftID}`, `/end` |
| Operator | `GET /api/v1/operator/tickets` (+filter-options, `/{ref}`), `POST .../actions/{action}`, `.../notes`, `.../tasks/{taskID}/correction`, `GET /api/v1/operator/dashboard` |
| Assignment | `GET /api/v1/assignment/tasks/{id}/candidates`, `POST .../owner`, `POST .../route`, `POST /api/v1/assignment/tickets/{ref}/ai-route` |
| Runner | `GET /api/v1/runner/tasks`, `POST .../{id}/actions/{action}`, `GET /api/v1/runner/tasks/completed`, `GET /api/v1/runner/notifications`, `POST .../{id}/read` |
| Media & archives | `GET /api/v1/tickets/{ref}/media`, `/photos/{id}`, `/voice-media/{id}`, `/call-archives`, archive audio |

---

## 7. Frontend design

### 7.1 Routes

| Route | Surface |
|---|---|
| `/` | Redirect to `/demo` |
| `/demo` | Guarded role entry (Admin, Operator, Supervisor, Runner with runner picker) |
| `/login` | Staff sign-in with password visibility toggle |
| `/request` | Caller experience (QR token exchange or token entry) |
| `/manual` | Staff manual intake |
| `/operator/tickets` | Requests workspace (cards / list / kanban; `?ref=` opens detail) |
| `/operator/dashboard` | Operations overview with reporting range |
| `/runner` | Runner console |
| `/admin` | Admin settings tabs |

### 7.2 App shell

- Sidebar (255 px) collapses to an icon rail (60 px), mobile drawer below 768 px, keyboard shortcut `Ctrl/Cmd+B`, persisted preference; role-specific navigation; unread badge on Requests.
- Header: sidebar toggle, page title, notification bell with unread badge and panel, identity with role, sign out.
- Staff pages mount inside `AppShell`; caller pages have their own brand layout.

### 7.3 Caller experience

- Desktop: 920 px card on a hospital-green band (`#168C72`) over a soft page (`#E3E9E5`); mobile: full-bleed with no band.
- Chrome: avatar, title (translated), location, site name, language combobox, sound button.
- Strip: "Your requests" with count and active/total; opens the request library dialog (searchable, filterable cards with item quantities).
- Chat log: assistant bubbles (white) and caller bubbles (`#D9FDD3`) on a dot-grid canvas (`#EFEAE2`), timestamps, recap card, receipt card, call-ended card; auto-scroll to newest.
- Composer pinned at the bottom (WhatsApp-style) inside a viewport-locked app shell; disclosure, status, paperclip photo, text input, microphone → send button, discard request.
- Recorder: recording card with timer + activity bars, stop/cancel, review card with play/replay/delete, server transcription status.
- Call: full-screen call surface with dark green gradient, wave animation, live transcript area, controls (repeat, mute, use text instead), typed-turn input, end call; ended state shows archive coverage, turns and recap.

### 7.4 Requests workspace

- Toolbar: attention pills, view switcher (Cards / List / Kanban), Create request (manual intake), search, priority combobox, Filters toggle opening the filter panel (priority, status, department, source, created from/through, named state, Clear/Apply).
- Cards grid: responsive 1/2/3 columns; card hierarchy (request number + badge, title, item × quantity, location/team/assigned, channel/created, Open request button).
- List: table with Request, Status, Location, Assignment, Action; items line under title.
- Kanban: six status columns in one horizontal row; each column scrolls its cards under a sticky heading; horizontal scroll on narrow viewports.
- Detail: breadcrumb, request meta, title, status/location, actions (refresh, Cancel/Reopen request, AI route, Approve when pending), tabs Overview/Activity; Assignment card (task switcher for multi-task, Service, Items, Team, Assigned person, Instructions, Change assigned person/Assign a person, Retry automatic assignment, AI route, Correct facts, queue info); Media & context card (recordings, call archives, original message); Timing & policy; Staff notes (Add note composer, notes list); action dialogs.
- States: loading text, error banner, notice banner, empty grids, skeleton-free simple rendering.

### 7.5 State and data flow

- `frontend/src/lib/api.js` is the single fetch client: `request()` attaches the right bearer token (staff or caller), handles 401/403 session-ended redirects; `raw()` sends binary bodies; `fetchMediaBlob()` returns object URLs for authorised media reads.
- Caller chat state: `turns`, current `draft`, `question` (derived from draft.next_question), `receipt`, `ticket library`, `callEnded` meta. Sending logic:
  - If a recording is pending in review, submit it together with composer words.
  - Else if no draft exists or the current draft has no open question, create a fresh draft from the message.
  - Else answer the current question with the text.
  - Follow the server's detected language (`draft.provenance.language`) so Automatic mode switches dictionaries; on commit show receipt, clear draft; `NO_ACTION` clears the draft and shows a helpful error, and the next message starts fresh.
- `useCopy` hook: loads `/intake/copy` locales and the selected dictionary; `t()` falls back to English source; `questionCopy()` uses approved templates and `translateItemName()` suffix fallback (e.g. "Drinking water bottle" → "Water bottle" → "bottle"); `followInput()` detects native script and romanised markers; `followLanguage()` follows server language tags; `languageCode` feeds `language_hint` and TTS language.
- Staff workspace state is driven by URL query params (filters, page, view, ref) so views are shareable and back/forward works; detail reloads after every action.
- `NotificationPanel` receives `notifications` + `unread` from `AppShell` (`api.notifications()`), filters unread locally, supports mark-read and open-ticket.

### 7.6 UI primitives (`src/components/ui`)

- **Button** — cva variants: default (black), secondary (bordered), outline, ghost, destructive, success (desk green `#1f4d3f`), caller (green accent); sizes sm/default/lg/icon.
- **Badge** — pill variants: secondary, outline, active (blue), pending (amber), completed (green), alert (red), hold (violet), routine (grey), synthetic.
- **Card / Surface / Modal / ModalActions** — modal is a centred 520 px sheet over a dim backdrop with Escape/Tab-trap and focus restore.
- **Input / Textarea / Label** — 36 px and 46 px shadcn controls with focus rings.
- **Select / SearchSelect** — searchable combobox replacing native selects everywhere: trigger button (`role="combobox"`), fixed panel with search input, clear button, filtered options, check mark, empty state, keyboard support (Arrows/Home/End/Enter/Escape/Tab), flip-up positioning, outside-click/scroll close; accepts `<option>` children and emits native-like `onChange` events.

---

## 8. Sarvam AI integration

| Capability | Model | Endpoint | Notes |
|---|---|---|---|
| Speech-to-text | `saaras:v4` | `POST /speech-to-text` (multipart `model`, `mode=transcribe`, `file`) | Auto language detection; returns transcript, language_code, request_id |
| Text-to-speech | `bulbul:v4-flash` | `POST /text-to-speech` (JSON `text`, `language_code`, `model`, `speaker`, `output_audio_codec=wav`) | Language-specific persona map; default speaker `shubh_enhi_ads`; returns base64 WAV |
| Request extraction | `sarvam-105b` | `POST /v1/chat/completions` (`reasoning_effort: null`, `response_format: json_object`) | Catalog-validated JSON proposal; fallback to rules on any error |
| Auth | — | Header `api-subscription-key` | Key read from environment only |

Reliability and cost controls:

- Timeouts: STT 45 s, TTS 20 s, extraction request bounded by request context.
- Errors are classified and mapped to honest HTTP statuses/messages (503 missing key, 502 provider/unauthorized/credits, 429 rate limit, 504 timeout, 422 rejected audio); provider bodies and keys never reach the client or logs.
- Provider calls are optional: without `SARVAM_API_KEY`, transcription returns 503 with `transcript: null`, assistant turns are stored as `TEXT_ONLY`, and request extraction uses the deterministic catalog rules.
- Live provider tests are gated behind environment variables (`SARVAM_SMOKE=1`, `EXTRACTION_PROBE=1`) so normal test runs make no network calls; integration tests use local stub servers.

---

## 9. Deployment

### 9.1 Local isolated stack

1. `docker compose up -d postgres` starts PostgreSQL 15 on `127.0.0.1:25432` (volume `deskfirework_pgdata`).
2. `scripts/Invoke-Migrations.ps1` applies `db/migrations/*.sql` with checksum verification; `go run ./cmd/seed` (or the start script) seeds the synthetic site from `fixtures/`.
3. `scripts/Start-LocalDemo.ps1` builds the Go binary (injecting the commit build id), builds/serves the SPA bundle and starts `http://127.0.0.1:18080` with demo mode. `scripts/Run-DemoWalkthrough.ps1` exercises the API end to end and writes an evidence JSON.

### 9.2 Hosted demo (Vercel)

- `Dockerfile.vercel` builds SPA (Node 24) and Go binaries (Go 1.26, `deskfirework` + `seed`) and copies the runtime into Alpine 3.23 with `DESKFIREWORK_HOSTED_DEMO=true`.
- On start, `configureHostedDemo` requires `DATABASE_URL` and demo mode, listens on `PORT` (default 80), derives `BROWSER_BASE_URL` from `VERCEL_PROJECT_PRODUCTION_URL`/`VERCEL_URL` when not set, takes a PostgreSQL advisory lock, applies migrations inside a transaction (with per-file checksum recording) and runs the seed once if the synthetic site does not exist yet, then switches media storage to PostgreSQL (`voice_media_objects`).
- The Vercel project is connected to the GitHub repository `main` branch; a push triggers a build. Provider-dependent features switch on by adding `SARVAM_API_KEY` (and optional model overrides) to the project's environment variables.

---

## 10. Testing strategy

| Layer | Tooling | Scope |
|---|---|---|
| Unit tests | `go test ./internal/...` | dispatch policy/ranking/coverage, intake extraction & readiness & localized quantities, extraction prompt/validation/re-homing, provider adapter (stub HTTP), media sniffing, call coverage, config/.env loader, store sessions |
| Integration gates | `go test ./internal/httpapi` with `DATABASE_URL_TEST` | M2 compound/retry/manual assignment, M3 recordings/photos, M4 call archive, M5 locales/policies, M6 workspace/registry, M7 speech provider wiring (stub), M8 zone + durable retry, M9 multilingual extraction + voices (stub), M10 AI route (stub), M11 unread notification visibility, plus core integration tests. Tests use a dedicated migrated `deskfirework_test` database and reset operational tables per gate |
| Browser rigs | Playwright (`frontend/scripts/*.mjs`) | `visual-check` (13 layout/overflow checks at 390/768/1440), `interaction-check` (9 flows: library dialog, camera state, clarification, review dialog, save, call archive, runner start/resolve, overflow), `language-check` (10: Hindi selector, Tamil auto-detect, Hinglish, overflow), `ux-compare` (screenshots) |
| Demo walkthrough | `scripts/Run-DemoWalkthrough.ps1` | Runs the full API flow on the seeded demo DB and records PASS/FAIL evidence |
| Live provider checks | Gated Go tests + one-off HTTP smoke scripts | Bounded real calls to validate Saaras v4, Bulbul v4 Flash and `sarvam-105b` with a configured key; never run in CI by default |

---

## 11. Data model summary

Full entity-relationship diagrams, table catalogue, constraints, indexes, enums and migration history are in [Data Model & ERD](DATA-MODEL.md). Headline design:

- 47 tables across identity/catalog (`hospital_sites`, `hospital_locations`, `hospital_zones`, `teams`, `hospital_site_teams`, `staff`, `staff_accounts`, `local_staff_credentials`, `staff_assignment_profiles`, `staff_skill_records`, `service_catalog`, `service_items`, `assignment_service_routes`), intake (`qr_bindings`, `intake_sessions`, `intake_drafts`, `intake_draft_revisions`, `intake_idempotency`), requests (`tickets`, `ticket_tasks`, `ticket_task_items`, `ticket_task_assignments`, `assignment_work_queue`, `assignment_audit_events`, `ticket_events`, `operator_ticket_events`, `ticket_staff_notes`, `ticket_sla_policies`, `ticket_sla_cycles`, `ticket_sla_events`), media (`voice_media`, `ticket_voice_media`, `voice_media_objects`, `voice_media_audit`, `request_photos`, `draft_request_photos`, `voice_call_archives`, `voice_call_segments`, `voice_sessions`, `voice_turns`) and platform (`staff_sessions`, `staff_notifications`, `delivery_outbox`, `hospital_recording_policies`, `hospital_caller_session_policies`, `caller_session_policy_events`, `app_schema_migrations`).
- Migrations `001`–`009` are additive and checksum-guarded.
- Every business table is scoped to `site_id` and relates to `hospital_sites`; UUID primary keys; enum types for roles, statuses, urgency, shift status and dispatch mode.

---

## 12. Security, privacy and honesty

- No secrets in source control: `.env` is git-ignored; CI/hosting variables are environment-only; tests use stub keys; smoke tests read `.env` at runtime and never print the key.
- All provider access is server-side; the browser only ever talks to this service.
- Caller copy, recognition and canonical request facts are separate; the original transcript and audio are preserved unchanged.
- Playback success is never presented as audible confirmation.
- Demo affordances (synthetic presence, demo sessions, synthetic site data) are labelled.
- Synthetic data only; no clinical decision-making, no real patient data.

---

## 13. Known limitations

- Native-speaker review of translated caller copy remains pending; automatic language detection for romanised input is a heuristic on the client and authoritative on the server only when the model runs.
- Browser continuous-call speech recognition depends on Chrome's installed language packs; typed text and recorded audio work independently.
- No streaming/live captions during recording or calls.
- AI routing is additive: it never deletes or rewrites existing tasks, owners or quantities; it requires `SARVAM_API_KEY` and a chat model.
- Hosted demo requires a PostgreSQL `DATABASE_URL` and, for speech/extraction features, the Sarvam environment variables.
- One in-progress task per runner and head-only start are deliberate constraints of the dispatch policy.
