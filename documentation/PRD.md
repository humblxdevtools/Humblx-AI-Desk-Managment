# Hospital AI Desk — Product Requirements Document (PRD)

| | |
|---|---|
| **Product** | Hospital AI Desk (24/7 AI desk for hospital service requests) |
| **Version** | 1.0 |
| **Date** | 21 December 2026 |
| **Status** | Authoritative product requirements for the rebuilt application |
| **Related documents** | [TRD](TRD.md) · [Data Model & ERD](DATA-MODEL.md) · [Design System](DESIGN-SYSTEM.md) · [Test Plan](../docs/TEST-PLAN.md) |

---

## 1. Background and problem statement

Hospitals run a constant stream of small but urgent service requests: a patient needs two towels or a bottle of drinking water, a tap is leaking, a room needs cleaning, a wheelchair must be brought to a ward, a light is flickering. In the existing product this flow is handled through a **desk management system with manual request logging**: a staff member at the desk writes down each request by hand, decides which team should handle it, finds a person who is available, and later closes the loop manually.

Manual logging breaks down in practice:

- **It is not 24/7.** Requests arrive at night, at shift handover, or while the desk is busy on a call, and they wait in a notebook or a chat message.
- **It is inconsistent.** Two desk staff classify the same request differently, so the same job lands with the linen team one day and housekeeping the next.
- **It is hard to track and account for.** Nobody can answer reliably who is handling a request, who did it, how long it waited, or what was originally asked.
- **Language is a barrier.** Patients and attendants speak Tamil, Hindi, Malayalam, English or a mix (Hinglish), and a single English-only desk cannot capture their words correctly.
- **Errors go unnoticed.** A missed room number, a guessed quantity, or a request dropped during a shift change is discovered only when someone complains.

The goal of this product is to convert that manual desk into a **24/7 AI desk for a hospital**: the caller speaks or types in their own language, the desk asks only for what is genuinely missing, records exactly what was said, routes the work to the right team and an available runner, and keeps a truthful, auditable record from first word to completed task.

---

## 2. Goals and success measures

### 2.1 Goals

1. **Any intake, one pipeline.** Typed chat, recorded voice message, live voice call and staff manual entry all produce the same server-owned, validated draft and ticket.
2. **24/7 availability.** Requests can be raised and tracked at any hour without a human desk agent being present.
3. **Right team, right runner.** Automatic assignment uses hospital-owned routing, skills, zones, duty and availability; every decision is auditable and can be overridden by a dispatcher with a reason.
4. **Nothing invented.** Missing quantities, locations, urgency, owners or delivery confirmations are never guessed. The system asks one blocking question at a time and labels anything it could not determine.
5. **Multilingual by default.** Tamil, Hindi, Malayalam, Hinglish and English are understood for typed and spoken input, and the caller interface is available in 24 approved languages.
6. **Accountability.** Every request keeps the original words (and original audio where permitted), its language, its revisions, its correction and assignment history, and its SLA clocks.
7. **Workable on every device.** The caller experience works cleanly on a phone (390 px), the staff workspace on desktop (1440 px), tablet (768 px) and mobile.

### 2.2 Success measures

| Measure | Target demonstrated in the rebuilt product |
|---|---|
| Request capture accuracy | Five canonical item types recognised from typed text in English, Hindi, Tamil, Malayalam and romanised Hinglish; uncounted items stay uncounted until answered |
| Question discipline | Exactly one blocking question at a time; an answer clears only its own field and never rewrites the original transcript |
| Assignment | Requests in Room 203/204 are routed only to in-zone, skilled, on-duty, present runners; an eligible runner is chosen within the retry window when coverage exists |
| Auditability | Every ticket keeps the original transcript, original language, revision history, events, notes and assignment records |
| Responsiveness | No horizontal page overflow at 390, 768 or 1440 px on the caller, workspace, admin and runner surfaces |

---

## 3. Users, roles and permissions

| Role | Description | Primary capabilities |
|---|---|---|
| **Caller** (patient / attendant) | Person raising a request from a room QR code, General Desk QR or shared link | Start a QR session, chat in own language, record a voice message, attach a photo, start a voice call, answer questions, confirm/save request, track own requests, mark own request urgent |
| **Runner** | Hospital staff member who performs the physical task | See own queue in order, start the head task, put on hold / mark unable / resolve with a mandatory note, view completed history, receive notifications |
| **Operator** | Desk operator monitoring the live queue | View all requests in Cards / List / Kanban, search and filter, open a request, assign or reassign a runner with reason, retry automatic assignment, run AI route, correct facts, add staff notes, cancel / close / reopen requests, view dashboard, issue manual intake |
| **Supervisor** | Shift supervisor | Same desk workspace and request actions as Operator, plus team-level oversight views |
| **Admin** | Hospital administrator | Everything Operators can do, plus administrative settings: locations and services registry, staff assignment teams and profiles, response (SLA) policies, recording policy, caller session policy, QR issuance and revocation |
| **A hiring evaluator / demo visitor** | Reviewer trying the product | Enter any role from the guarded demo entry without credentials; see real seeded data |

Permission rules:

- All reads and mutations are **scoped to the site**. Staff sessions and caller sessions are separate kinds of token; a caller can only read its own session's drafts, media and tickets.
- Only staff with ticket-write capability may assign, correct, note, cancel, close, reopen or AI-route a request. Only admins may change registry, roster, policy and QR settings.
- Only the current runner owner of a task may start, hold or resolve it. A runner can hold **one in-progress task** at a time and can only start the **head** of their queue.
- Callers can never choose an owner, see internal routing commentary, or cancel/close a ticket from the desk side.

---

## 4. Product scope

### 4.1 In scope

- QR-scoped caller sessions for rooms and General Desk reception points.
- Four intake routes: fixed-room typed chat, recorded voice message, live browser voice call, and staff manual request entry.
- Server-owned draft lifecycle with structured facts, clarification questions, confirm/commit separation, idempotent saves and receipts.
- Hospital service catalogue: 12+ services (linen, room supply, cleaning, spill cleanup, plumbing, electrical, air-conditioning, IT support, porter transfer, equipment transport, clinical review) with items, units and routing.
- Multilingual interface and AI-powered understanding: 24 approved caller dictionaries, automatic language detection (typed script, romanised words, speech recognition language code), Sarvam speech-to-text and text-to-speech, and Sarvam chat-model extraction validated by the server.
- Automatic dispatch policy, work queues, manual assignment and stand-down, AI-based routing of unassigned or misclassified requests, durable retry and synthetic demo presence.
- Staff workspace: requests views (cards, list, kanban), details, media & context, SLA timing, staff notes, lifecycle actions, dashboard, notifications.
- Runner console: queue, start/resolve, completed history, notifications.
- Admin settings: locations & services registry, staff assignment, response policies, recording policy, caller session policy, QR management.
- Media handling: private voice recordings, call archives with honest coverage reporting, reference photos, retention policy and audit.
- Deployment: local isolated stack and hosted Vercel demo with PostgreSQL backed media.

### 4.2 Out of scope (not claimed by this product)

- Real patient data, real hospital policy, real clinical triage or medical advice.
- Real telephony/PBX integration or real SMS/email/push delivery.
- Physical delivery confirmation or proof that a person heard audio; completion is a recorded outcome of a named runner action.
- Live streaming transcription during a voice call (recording-level and turn-level transcription only).
- Dynamic runtime translation of arbitrary free text beyond the approved caller copy dictionary and model-extracted English summary.

---

## 5. End-to-end journeys

### 5.1 Fixed-room typed request

1. The caller scans the QR code of Room 203 and the caller page opens in their language (or Automatic).
2. The caller types **"Please bring 2 towels"** or **"Enakku thanneerum thundum vendum"** (romanised Tamil) or **"मुझे दो तौलिए चाहिए"**.
3. The desk shows the caller's message, and the assistant either asks for the one missing detail or shows a recap.
4. The recap lists the service, location, items and quantities captured so far, and asks exactly one blocking question when a required fact is missing (for example "How many drinking water bottle?" in the detected language).
5. When every required fact is valid the request saves automatically under the caller's Submit intent, and the receipt shows request number, location, items and quantity.
6. The saved ticket is routed to the responsible team and the best available runner, or left visibly unassigned if no one qualifies.

### 5.2 Recorded voice message

1. The caller taps the microphone, speaks, and taps Stop. Audio stays local until Send.
2. On review the recording can be played, re-recorded or deleted; the server transcribes it with Saaras v4 (language auto-detected) and the words appear in the composer for the caller to correct before sending.
3. Submitting attaches the original recording to the same draft; the ticket keeps the original audio, its transcript and detected language.

### 5.3 Live voice call

1. The caller taps **Call**; a full-screen call surface opens with the AI desk assistant greeting in the caller's language.
2. Each caller turn is captured, transcribed and archived; the assistant reply is synthesised by Bulbul v4 Flash (language-specific voice) and stored as that turn's original audio.
3. When the call ends, the desk card shows duration, turns, archive coverage and whether the caller recording/assistant audio were stored, and the request is saved with the final turn.

### 5.4 General Desk reception

1. A caller scanning the General Desk QR is not in a room yet.
2. After describing the request the assistant asks **"Which room or ward?"**; the answer is resolved against registered rooms only (no guessing).
3. Reception requests show a **Review and confirm** step; the caller confirms the exact recap and room before saving.

### 5.5 Staff manual intake

1. An operator opens **New request**, types or dictates the request and optionally selects service, location and priority.
2. **Analyze and apply preview** runs the same extraction and validation as the caller routes and shows tasks, missing fields and uncertainties.
3. The operator answers remaining questions, reviews and confirms, then saves the request as a manual-source ticket.

### 5.6 Runner fulfilment

1. A runner sees their queue ordered by position; the head task is startable.
2. **Start task** moves the assignment to IN_PROGRESS; the ticket shows IN PROGRESS to the desk and caller.
3. **Mark resolved** requires a completion note; the assignment becomes RESOLVED, the task moves to Completed history and the ticket closes when all its tasks resolve.

### 5.7 Desk recovery and AI routing

1. A request that could not be understood, or a ticket whose classification is incomplete (for example a water-and-towel request saved with only the water task), can be reviewed by the operator.
2. **AI route** asks the model to re-read the original words, adds missing service tasks and fills missing stated facts, then routes every unowned task through the standard policy. Existing owners and quantities are never removed or invented.

---

## 6. Functional requirements

### 6.1 Intake sessions and QR

| ID | Requirement |
|---|---|
| FR-101 | Each QR binding belongs to one active location and carries a one-time raw token whose digest is stored. |
| FR-102 | Exchanging a valid QR token creates a caller session scoped to that location (fixed room) or to room-selection mode (General Desk). |
| FR-103 | Revoking a QR binding ends access for its sessions; a deactivated location cannot be given a new QR code. |
| FR-104 | Caller sessions expire after the configured idle timeout (default 24 h); inactivity is tracked on meaningful activity. |
| FR-105 | A staff-linked intake session can be created from desk; caller sessions can never be promoted to staff. |

### 6.2 Draft lifecycle and structured contract

| ID | Requirement |
|---|---|
| FR-201 | A draft is server-owned, versioned (`revision`) and stored as JSON with schema and catalog versions. |
| FR-202 | Tasks in a draft carry canonical service code, items with item codes and quantities, urgency, attributes, evidence quotes and provenance facts (`USER_CONFIRMED`, `TRUSTED_CONTEXT`, `CATALOG_RULE`, `MODEL_CANDIDATE`, `INFERRED_DEFAULT`). |
| FR-203 | Extraction proposes facts; the server validates them against the live catalog: unknown service codes or item codes are dropped, item codes are re-homed to the service that owns them, and quantities must be explicit. |
| FR-204 | The system asks **exactly one** blocking question at a time. Priority: quantity → item → location → other attributes. |
| FR-205 | Answering a question updates only its field, keeps the original transcript untouched, appends a conversation turn and re-evaluates readiness. |
| FR-206 | Readiness states: `NO_ACTION` (no actionable request), `NEEDS_CLARIFICATION`, `NEEDS_REVIEW`, `READY_TO_CONFIRM` (General Desk) and `READY_TO_COMMIT`. |
| FR-207 | Fixed-room typed/recorded and call routes save under the caller's Submit intent; General Desk requires explicit recap confirmation; staff manual intake requires explicit confirm. |
| FR-208 | Commit is idempotent per `idempotency_key`; replaying the same key returns the same receipt, and the same key with a different payload conflicts. |
| FR-209 | A compound request (e.g. towels and an AC fault) creates one linked ticket per service task sharing a compound group; partial completion is reported honestly (1 of 2 finished, state PARTIAL). |
| FR-210 | Every revision is preserved in an append-only draft revision table. |

### 6.3 Catalog and extraction

| ID | Requirement |
|---|---|
| FR-301 | The service catalogue defines services with display names, aliases, required fields, destination requirement, human-review flag and team code. Items define codes, aliases, allowed units and owning service. |
| FR-302 | A deterministic catalog-rule extractor handles English and simple Hinglish (aliases, item names, quantities, urgency, attributes, depletion words). |
| FR-303 | When a chat model is configured, every new draft is extracted by Sarvam `sarvam-105b` with a prompt built from the live catalogue; the server then validates and re-homes every fact. |
| FR-304 | If the model is unavailable or returns unusable content, the draft silently falls back to the catalog rules and records `provider:none, model:catalog-rules` provenance. |
| FR-305 | The prompt instructs the model never to invent a quantity, never to invent a service or item code, to emit one task per service whenever items belong to different services, and to read romanised Indian languages (for example "thanneer" = water, "thundu" = towel). |
| FR-306 | Quantity answering accepts explicit digits, native numerals (०-९, ௦-௯, ൦-൯) and number words in English, Hindi, Tamil, Malayalam and Hinglish romanisation (`do`, `rendu`, `ondu`, `randu`). Ranges and approximations are rejected. |
| FR-307 | The detected language of a draft is recorded as a BCP-47 tag (e.g. `hi-IN`, `ta-IN`, `ml-IN`, `hi-Latn`, `ta-Latn`, `ml-Latn`), and script presence overrides a conflicting model label. |

### 6.4 Multilingual experience

| ID | Requirement |
|---|---|
| FR-401 | The caller interface copy comes from the approved 493-key dictionary for 24 non-English languages; missing keys fall back to the English source. |
| FR-402 | Callers can choose a language explicitly (searchable selector) or leave it on **Automatic**. Automatic follows unmistakable script (Devanagari → Hindi, Tamil → Tamil, Malayalam → Malayalam), romanised words (Tamil/Malayalam/Hinglish) and the language detected by transcription or model extraction. |
| FR-403 | Question bubbles, receipts, library cards, call lines and recorder captions are rendered from the approved copy with canonical values (counts, room codes, references) never translated. |
| FR-404 | Speech-to-text uses Saaras v4 with automatic language detection; the detected language switches the caller copy on Automatic and labels the recording (`Sarvam saaras:v4 · ta-IN`). |
| FR-405 | Speech-to-speech assistant turns use Bulbul v4 Flash with a language-appropriate voice persona (`hi-IN`, `ta-IN`, `ml-IN`, `hi-Latn`, and others) and store the produced WAV as the turn's original audio. |
| FR-406 | Switching language never changes the draft, its revision, or canonical facts. |

### 6.5 Assignment and dispatch

| ID | Requirement |
|---|---|
| FR-501 | Every service has an active route to a site team with a required skill. |
| FR-502 | A runner is eligible only if: profile active, on the routed team, capacity ≥ 1, not already at capacity in progress, skill valid at the current time, allowed zone includes the room's zone, duty is ON_DUTY, and heartbeat age is within 0–120 seconds. |
| FR-503 | Eligible runners are ranked by `normalized_reserved_load = reserved / capacity × 100` plus optional `workload_minutes / 10` plus `assignments_7d × 2`; lowest score wins, ties resolve to the lowest staff id. |
| FR-504 | Assignment records score breakdown, policy version (`balanced-queues-v1`) and writes an audit event. The winning runner receives an in-app notification; the work queue records queue position and size. |
| FR-505 | When no runner is eligible the task stays UNASSIGNED, with an audit event listing each excluded candidate and its reason; the desk roles are notified once per unchanged waiting interval. |
| FR-506 | Unchanged waiting outcomes update the 30-second retry clock without repeating audit events or notifications. |
| FR-507 | A background durable retry re-attempts waiting tasks whose interval has elapsed; a task is eligible for retry only if it never had an assignment, needs no human review, and the ticket is open. |
| FR-508 | In demo mode a synthetic presence refresh keeps the demo roster's heartbeat fresh so the demo behaves like a staffed desk; this is labelled as a demo affordance, not live presence. |
| FR-509 | Operators may manually assign or reassign any task to an eligible runner with a mandatory reason, with the same eligibility checks and an atomic stand-down of the previous owner. |
| FR-510 | Any task can be AI-routed: the model re-reads the original transcript, missing service tasks are added, missing stated items/quantities are filled, and unowned tasks are assigned through the standard policy. Services already covered by a compound sibling ticket are not duplicated. |
| FR-511 | Only the head of a runner's queue can be started; one runner can have only one IN_PROGRESS task at a time. |

### 6.6 Runner console

| ID | Requirement |
|---|---|
| FR-601 | The runner sees their own queue in position order with summary, service, location, urgency, items, instructions and assignments. |
| FR-602 | **Start task** is available only for the queue head and moves the assignment to IN_PROGRESS. |
| FR-603 | **Mark resolved** requires a non-empty completion note and moves the task to completed history, closing the ticket when all its tasks are resolved. |
| FR-604 | Additional actions (hold, resume, unable to serve) require a reason and are recorded with audit events. |
| FR-605 | Completed history shows resolved and closed work with outcome reasons, newest first. |
| FR-606 | The runner console refreshes automatically (15 s) and on demand. |

### 6.7 Desk workspace

| ID | Requirement |
|---|---|
| FR-701 | The requests workspace shows Cards, List and Kanban views of all site requests with server pagination (25 per page), total count and filter options. |
| FR-702 | Filters: attention pills (All, Unassigned, Review, Assigned, In progress, Completed), priority, status, department, request source, date range, and free text search across number, transcript and department. Filters are reflected in the URL. |
| FR-703 | Kanban columns (Unassigned, Review, Assigned, In progress, On hold, Completed) sit in a single horizontal row, scroll horizontally on narrow screens and scroll their own cards within a bounded height. |
| FR-704 | Request cards show request number, status badge, summary, item × quantity line, location, team(s), assigned person(s), intake channel, creation time and an **Open request** action. |
| FR-705 | Request detail shows breadcrumb, request number and creation time, title, status badge, location, Overview/Activity tabs, Assignment card (Service, Items, Team, Assigned person, Instructions, action buttons), Media & context card (voice recordings, call archives, original message), Timing & policy disclosure, Staff notes and lifecycle actions. |
| FR-706 | Multi-task requests offer a Task 1 / Task 2 switcher in the Assignment card. |
| FR-707 | Lifecycle actions open confirmation dialogs: Cancel request (reason required, with a "Close instead" option), Reopen request, Approve and dispatch. |
| FR-708 | Staff notes are staff-only: Add note opens a composer with label, textarea, Discard note and Save note; saved notes list author, time and text. Callers never see staff notes. |
| FR-709 | Dashboard shows persisted counts (total, open, completed, unassigned tasks, due today), volume by day (7 days), department/team workload and SLA measures. |
| FR-710 | The notification bell lists notifications with Unread / All updates tabs. Every unread notice is listed so the unread count always matches the list; a notice can be opened or marked read. |

### 6.8 Admin settings

| ID | Requirement |
|---|---|
| FR-801 | **Locations & services**: view and edit locations (label, code, kind, parent, aliases, zone, active), services (name, aliases, required fields, destination, human review, team), items (name, aliases, units) and service routing (team + required skill). Validation prevents alias conflicts and inactive targets. |
| FR-802 | **Staff assignment**: manage site teams and runner assignment profiles (team, duty status, allowed zones, workload weight, verified skills, active). |
| FR-803 | **Response policies**: versioned SLA policies per service and urgency with response and resolution minutes, reminder, escalation role, pause-on-hold flag and active flag. |
| FR-804 | **Recording policy**: policy mode, reference, notice, retention days, orphan hours, cleanup enabled, include-existing, urgent help contact and effective date, with versioning. |
| FR-805 | **Caller session policy**: idle timeout hours (1–720) with versioned events. |
| FR-806 | QR bindings can be issued, listed, opened, copied and revoked with an audit trail. |

### 6.9 Media and privacy

| ID | Requirement |
|---|---|
| FR-901 | Recordings are stored privately (filesystem locally, PostgreSQL objects hosted) with SHA-256, byte length, media type, duration and container sniffing. The stored bytes are exactly the uploaded bytes. |
| FR-902 | Media is readable only by an authorised caller session (own draft/ticket) or authorised staff scope; every staff playback request, policy edit, hold and deletion is audited. |
| FR-903 | Reference photos are stored for human reference only and never enter extraction. |
| FR-904 | Call archives record each turn's speaker, text, language, audio metadata, provider, model, status and playback marker (`STARTED` / `COMPLETED` / `INTERRUPTED` / `FAILED` / `NOT_REPORTED`). Coverage states are `ORIGINAL_AUDIO_COMPLETE`, `PARTIAL`, `LIMITED`, `TEXT_ONLY`. |
| FR-905 | A successful playback HTTP response never claims that a person heard the audio; playback markers are separate from audible confirmation. |
| FR-906 | Retention cleanup is off until configured; deletion is preceded by audit and respects legal holds. |

### 6.10 Notifications

| ID | Requirement |
|---|---|
| FR-1001 | In-app notifications are delivered through a durable outbox to staff-only recipients scoped by site and role. |
| FR-1002 | Desk roles are notified when work cannot be assigned (deduplicated per waiting interval) and runners are notified when a task is assigned to them. |
| FR-1003 | The bell shows unread count; the panel lists unread and all updates; marking read is idempotent and scoped to the account. |
| FR-1004 | The unread list never shows an empty state while the header reports unread notices. |

---

## 7. Non-functional requirements

### 7.1 Security and privacy

- NFR-101: Every API route authenticates and authorises by session token, site, role/capability and resource ownership; caller and staff scopes are distinct.
- NFR-102: Secrets (database URL, Sarvam key) live only in a git-ignored `.env` or hosting environment variables; keys never appear in logs, responses, source control or browser payloads.
- NFR-103: Only synthetic demo data is used; no real patient or hospital data is stored.
- NFR-104: All AI provider calls happen server-side with bounded timeouts and classified error mapping.

### 7.2 Reliability and consistency

- NFR-201: Draft mutation and commit, ticket creation, assignment, notifications, audits and idempotency records are transactional.
- NFR-202: Retries are safe: idempotency keys reconcile drafts, commits, media uploads and notifications.
- NFR-203: Background duties (assignment retry, demo presence) tolerate transient errors and stop with the process.
- NFR-204: Migrations are additive and checksum-guarded; hosted startup applies migrations and seeds once under an advisory lock.

### 7.3 Performance and UX

- NFR-301: First response should feel instant; AI extraction calls are individually bounded (STT 45 s, TTS 20 s) and fall back cleanly.
- NFR-302: Interfaces remain responsive at 390 px (phone), 768 px (tablet) and 1440 px (desktop), with zero horizontal page overflow.
- NFR-303: Every interactive control is keyboard accessible with visible focus; dialogs trap focus and close on Escape.
- NFR-304: All dropdowns use the searchable combobox component with keyboard navigation and searchable options.

### 7.4 Observability and operations

- NFR-401: `/healthz` reports readiness, database connectivity, migrations applied, build id, demo mode, media availability, environment file presence, speech and extraction capability.
- NFR-402: The demo service runs as a single binary serving both API and built SPA; hosted deployment mirrors this through a container image.

---

## 8. Honesty rules (product contract)

1. Never invent a quantity the caller did not state; ask for it.
2. Never invent a location; resolve only registered rooms/wards from the catalogue.
3. Never invent an owner, assignment or completion.
4. Never state that physical delivery occurred or that audio was heard.
5. Label unavailable capabilities: if no speech or chat provider is configured, say so and fall back to deterministic behaviour.
6. Keep the caller's original words and language intact beside any English summary.
7. Synthetic/demo affordances (synthetic presence, demo sessions) are always labelled.

---

## 9. Acceptance boundaries and validation

- Milestone and scenario checks live in the Go test suite (unit and PostgreSQL integration tests per gate) and the browser check rigs (visual, interaction, language) in `frontend/scripts/`.
- The demo walkthrough script exercises the API end-to-end on a seeded synthetic database.
- Known limitations are recorded in [BUILD-LOG.md](../BUILD-LOG.md): native-speaker review of translations is pending, browser speech recognition depends on the browser's language packs, streaming/live captions are not available, and hosted environments require provider keys and a database URL to be configured.

---

## 10. Glossary

| Term | Meaning |
|---|---|
| Draft | Server-owned, versioned working copy of a request before commit |
| Receipt | Immutable confirmation returned when a draft is committed |
| Ticket / Request | Saved request record (`public_ref`, `request_number`) |
| Task | One service task inside a ticket (a compound ticket has several) |
| Assignment | A runner's ownership of a task, with lifecycle status and history |
| Runner | Staff member who starts and resolves tasks |
| Queue | Ordered list of a runner's open assignments; only the head is startable |
| Zone | Assignment area a runner is allowed to serve (e.g. MAIN-LOWER, ANNEX) |
| Presence / heartbeat | Timestamp proving a runner is currently available (0–120 s window) |
| SUMMARY provenance | Record of which extractor, provider, model and language produced draft facts |
| Call archive | Stored record of a browser voice call: segments, audio, coverage, playback |
| AI route | Operator action that asks the model to re-check and complete a saved ticket's task categories |
| Coverage | Honest statement of which call turns have original audio and which are text only |
