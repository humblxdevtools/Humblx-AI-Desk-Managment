# Hospital AI Desk product requirements

This is the prior product requirements baseline for a fresh implementation. [Current decisions](DECISIONS.md) resolve historical behavior.

Reconciled 17 December 2026 against delivered code and evidence through 15 December. [MASTER_PLAN](ACCEPTANCE-MATRIX.md) owns implementation, tests, owner UAT and next action. This file owns product scope, personas and R01-R17.

## Product outcome

A hospital patient, attendant or staff member opens a hospital QR in a browser and requests help by typing, recording or conversing with the AI assistant. Desk staff can enter requests manually. Room-bound QR context supplies the delivery location; typed/recorded Submit grants save intent, and a fixed-room Call saves after End call and final audio/required facts are ready. General Desk is a shared reception entry: collect an active registered delivery room after missing item/count, show and speak the actual recap, accept corrections, then require explicit current-revision confirmation. Its confirmation action is in chat, without a confirmation popup. Desk manual intake retains explicit review/confirm.

Hospital first, extensible later. No installed caller app, telephone call, PBX gateway or desk ringing in the QR story. Clinical/urgent requests do not become autonomous medical decisions.

## Users and permissions

| Persona | Primary need | Permission boundary |
|---|---|---|
| Caller | Request and track help at verified QR location | Own caller session/requests only; room-bound QR or General Desk session; no staff account |
| Operator | Manual intake, site tickets, notes and allowed workflow actions | Scoped server permissions; no global settings or SLA change |
| Runner | See assigned task, acknowledge, work and resolve | Current authorized assignment; no other runner's task mutation |
| Supervisor | Team/site oversight, reassignment and allowed exceptions | Role/site constraints; no unrestricted administration |
| Admin | Locations/QR, catalog, staff/coverage configuration and approved policy | Site-scoped administration and audit |
| Local demo tester | Enter four synthetic roles without repeated credential friction | Guarded synthetic environment only; ordinary login remains |

## Functional requirements

| ID | Requirement |
|---|---|
| R01 | Four entry flows F1 manual, F2 typed QR, F3 Record and F4 Call use one server-owned validated draft and commit contract. |
| R02 | Normalize imperfect text/transcripts into the catalog; preserve original text, corrections, input mode, revision and evidence. Map bottled-water room delivery to Housekeeping, electrical faults to Electrical and Wi-Fi/portal/computer support to IT in the synthetic catalog; keep spill cleanup separate. Classify urgency from request category and stated safety/time facts; use Routine when unclear. Never infer a worker or invent caller facts. |
| R03 | Ask one short actual blocking question at a time, visibly and using available speech. Reuse trusted QR location; handle conflicts explicitly. Urgency and an explanation for urgency are never required caller fields. |
| R04 | Catalog supplies a known canonical count unit; ask missing quantity only. Unknown service/item stays unresolved; repairs need no artificial linen quantity. |
| R05 | Room-bound caller submit/End-call intent + current-revision validation + stable idempotent commit. General Desk additionally requires explicit confirmation of the actual request and selected registered room, in chat or spoken Call confirmation. Desk manual intake retains explicit review/confirm. Draft edits invalidate stale readiness. Uncertain saves reconcile the same key. |
| R06 | Record → Stop manually or 10 seconds without recognition or detected microphone activity → Play/edit recognized text → Submit to shared clarification → save automatically when the final required caller fact is valid. Retain typed fallback; General Desk retains its explicit room/request confirmation. |
| R07 | Save actual caller audio privately with draft/ticket associations; authorized staff replay after refresh and inspect original/corrected transcript. |
| R08 | Call greets, listens in controlled turns, asks missing details and accepts corrections. Fixed-room Call waits for End call plus final-turn/audio readiness; General Desk asks explicit confirmation of the current request/room recap. Acknowledgement of save follows actual successful save/reconciliation only. Stop cancels resources/late results and preserves saved work. |
| R09 | Exact caller AND assistant audio archive remains a requirement; native TTS text is not exact assistant audio. An unresolved architecture decision cannot be silently waived. |
| R10 | Classify service to department; filter current site/team/skill/zone/shift/freshness; balance eligible staff ownership queues and reserve atomically. No winner stays visibly queued. If no automatic route exists, keep internal classification commentary off the caller screen, notify active site Admin/Supervisor/Operator in-app and let authorized desk staff choose a team then an eligible person from that team. |
| R11 | Staff delivery receipt differs from acknowledgement; runner Start atomically acknowledges and starts the head task, then records an outcome and resolves; permitted hold/unable/reassign paths retain one accountable current owner. |
| R12 | Caller/staff tracking derives from persisted task events, including partial compound completion and real owner. No fabricated ETA or delivery promise. |
| R13 | Shared staff card/detail/timeline shows issue, department, owner, location, status, source and assignment source with proper hierarchy and semantic colors. |
| R14 | Dashboard and timing metrics use defined cohorts/timestamps; SLA policies are versioned and approval-scoped. Demo thresholds are marked synthetic. |
| R15 | India-focused target is 22 scheduled languages plus en-IN. The approved 493-string caller corpus has static dictionaries for 24 non-English choices (22 target languages plus Spanish/Arabic); English remains source and native review is pending. UI translation, extraction, language detection, STT, TTS and device support are measured separately; picker presence is not readiness. |
| R16 | Role/site/caller/media scope, durable audit, explicit failure states and recovery protect operational truth. |
| R17 | Guarded synthetic fixtures and repeatable four-flow tests support development; real hospital/pilot readiness requires separate policy/device evidence. |

## Shared structured contract

Backend owns site/session IDs, draft revision, readiness, task IDs, assignments and lifecycle. The text model proposes service/item/location wording, quantities and instructions; catalog validation resolves known values. JSON may carry optional service-specific attributes only through reviewed schema/version changes.

Required fields depend on service. Linen: location + known item + explicit valid quantity, with canonical catalog unit. Transfer: origin/destination when configured. Repair: location and issue/equipment context, without unrelated item count. Urgency is an operational classification: infer conservatively from request category and explicit safety/time evidence, default to Routine when unclear, and never ask callers to explain it. After saving, a caller may raise an open request to Urgent from its tracking card; this is a one-way, session-scoped action recorded in history and delivered to the active desk inbox. Unknown/unsafe/unmapped content is preserved for clarification/review; no speculative owner or clinical instruction.

For an edge case, add a scenario and expected behavior; change schema, validator, prompt, UI and migration only as required. Historical tickets must remain readable. Proposed support JSON is not automatically the current runtime schema; see [technical design](TRD.md).

## UX and reference direction

One multipurpose conversation/composer retains chronological user/assistant turns and a growing textarea. Record sits beside the input; Call floats above it, and Send appears with usable text. Enter sends; Shift+Enter inserts a newline; IME composition does not send. Each user bubble shows only that newly submitted message even when re-analysis retains earlier context. The answer composer clears after accepted generic clarification. Required questions remain short and preserve source evidence. Room-bound callers have no redundant final confirmation; General Desk confirms the current recap in chat. A saved receipt/tracking update uses actual persisted facts. The Your requests shortcut displays the actual session total, including zero, and opens a searchable All/Active/Past library without losing unsent text.

Use current shadcn primitives, warm near-white/black/Inter direction inspired by ElevenLabs, and the supplied Rannkly card/timeline data hierarchy and semantic states. Reuse existing layout/components; no competing theme or parallel operator route. See [UI_SPEC](UI-SPEC.md).

## Quality and release boundaries

Every enabled route must retain text on failure, ask no irrelevant questions, confirm the latest facts and produce one durable submission under retries. Assignment must respect eligibility, balanced queues and one in-progress task per runner. Parent status must reflect all tasks. Browser audio and localization need their own observed evidence.

Old PRD numerical accuracy/latency/cost targets remain historical proposals, not measured acceptance. W4.S03 defines and obtains approval for an evaluation matrix/thresholds before calling a locale release-ready. A single Groq smoke and simulated audio tests do not satisfy those gates.

Hospital-approved urgent-help route/wording, SLA thresholds/escalation recipients and recording notice/retention remain policy inputs. Missing urgent-help policy keeps that action unavailable; it does not block ordinary synthetic workflow tests. External alerts, provider terms, real patient data and deployment follow applicable explicit approval.

## Deferred scope

PBX/analog integration, telephone routing, hotel rollout, custom assignment-model training/online RL, native caller apps, unmeasured full-duplex/barge-in and guaranteed background push are not required for the browser-first closure plan. Foreground in-app assignment delivery is required; external/background channels are separate approved scope.

## Completion and trace

The end result is the four workflows in [MASTER_PLAN](ACCEPTANCE-MATRIX.md), with validated data, correct dispatch, actual runner work and truthful tracking, plus scoped role/UI/policy/language evidence. The same master file maps every R-ID to remaining sessions, test cases, current evidence and owner UAT. Do not mark the whole product complete from one route's success.

Admin, Supervisor and Operator may select/reassign a task owner manually from current eligible staff, with a reason and exact task version. Runner/caller cannot choose owners. Backend rechecks site, persisted route skill, zone, duty, freshness and current queue state, atomically stands down an old owner and records MANUAL provenance. This does not grant Operator roster/system administration. Ordinary explicit water spills belong to housekeeping; active source leaks can additionally need plumbing, and blood/unknown hazardous material retains review.


### Caller inactivity expiry (owner addition, 5 December 2026)

Hospital Admin can set the caller inactivity timeout; initial setting is one day. Active chat/recording/calling renews the same session and retains tracking; unattended status polling does not. Admin QR revocation and expiry still end access; a fresh QR exchange after expiry creates a separately scoped session. Evidence (caller-session-policy-2026-12-05.md).


### Balanced staff queues (owner addition, 5 December 2026)

Continue assigning confirmed requests to eligible team members while busy, balancing their owned queues. Show caller actual owner/queue position; execute urgent-first then older queued work, one in progress per runner. Busy alone must not create a desk blocker; missing qualification, unavailable staff, unmapped service and human review remain explicit exceptions. Simplify staff inbox, runner next action and shared details/evidence navigation without chat styling. Evidence (work-queue-and-staff-flow-2026-12-05.md).


### Reference photos (owner addition, 5 December 2026)

Caller may capture/select a photo, add a description and send it through the existing request flow. The image is for human reference, especially the assigned runner, not AI interpretation. Staff and caller can view persisted originals within existing ownership/site scope. Evidence (request-reference-photos-2026-12-05.md).

### Current additions and verification boundaries

| Capability | Product contract | Dated evidence |
|---|---|---|
| General Desk | Shared hospital QR; registered room clarification, contextual recap/correction, explicit revision-bound confirmation, saved-only acknowledgement | General Desk (general-desk-2026-12-09.md), inline confirmation (general-desk-inline-confirm-2026-12-09.md) |
| Service administration | Department-grouped numbered service/item table, searchable saved words, and versioned team/required-skill routing. Preserve active ownership and all eligibility gates | Vocabulary (catalog-request-words-2026-12-09.md), routing (service-routing-settings-2026-12-09.md) |
| Request identity | Stable unique display numbers starting at 1001; original UUID/public_ref remain routing/media/audit identity; gaps allowed | Request numbers (request-views-and-numbers-2026-12-05.md) |
| Quantities | Structured item counts drive fulfilment/display. Explicit digits/number words and an item-bound a/an may supply count; uncounted plurals or depletion do not | Quantity (quantity-presentation-2026-12-05.md), soap (soap-meaning-routing-2026-12-06.md) |
| Caller language | Automatic follows clear input/completed speech; a manual choice stays pinned. Presentation changes preserve original content, IDs, counts, draft and save state | Approved translations (caller-translations-2026-12-08.md) |
| Message presentation | New reply bubbles remain separate from cumulative analysis context; empty answer composer between generic clarification turns | 15 December fix (clarification-chat-text-2026-12-15.md) |

Synthetic runner completions and catalog/request repairs are durable demo changes with their own evidence, not verified physical delivery. Owner/native-speaker/physical-device/audio acceptance and hospital policy approval remain separate gates in MASTER_PLAN.
