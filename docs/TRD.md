# Current technical design

Technical requirements for a new implementation. References to existing file or migration names identify prior evidence. Use the isolated settings in [Stack](STACK.md).

Service routing authority: live catalog metadata, automatic reservation and manual candidate eligibility read the same site-scoped assignment_service_routes team/required_skill. Admin Edit routing validates an active site team/current skill holder, locks the service expected version, and atomically saves route plus catalog department/version. Active ownership is preserved; queued unowned tasks use the new mapping on retry. Static AssignmentRuleForService remains an offline default. Routing evidence (service-routing-settings-2026-12-09.md).

9 Dec General Desk: reserved location_code GENERAL_DESK marks a hospital-scoped reception entry and is excluded as a delivery target. Session requires_room_selection creates a persisted requires_room_confirmation draft without trusted delivery location. Request-local active-site catalog handles labels/aliases/numeric rooms/context and strict ambiguity; quantity questions precede location. Frontend explicit approval is revision-bound; commit rechecks active same-site location while fixed QR equality guards remain. Shared draft/media/idempotency/dispatch pipeline is reused; no migration or seed reset. Evidence (general-desk-2026-12-09.md).

6 Dec SOAP maps transliterated/native item-code aliases to the existing room-supply service and catalog display label. Missing stock does not supply quantity. Scoped unassigned-task correction can link an active room-supply service/item with existing role/revision/audit guards; original source/media remain immutable. Verified QR resolves absence after real-conflict checks; exact dot/bracket item-field uncertainty aliases allow a valid answer to clear only its concern. Evidence (soap-meaning-routing-2026-12-06.md).

6 Dec active provider stack: Sarvam sarvam-105b-conversations extraction, saaras:v4 STT and bulbul:v4-flash TTS. Sarvam uses JSON-object mode; strict shared server schema/evidence validation remains authoritative. Auto-Detect is a UI preference with unknown wire language and transcribe mode; detected language is retained for subsequent hints/questions/answer metadata. Call prefers configured service STT; Sarvam Record skips native captions. Existing Groq adapter/key remain inactive and are not an automatic fallback. Evidence (sarvam-indic-switch-2026-12-06.md).

6 Dec Call controller now deduplicates prompt identity separately from authoritative draft/revision binding, transfers non-echo interruption words/original captures, and uses accepted raw clarification history on later re-analysis. Native and service-only interruption paths preserve stream ownership; service fallback waits for transcription. Shared retry exposes pending analyze/answer operation and stable answer identity; no automatic model retry. Ready-state No holds until End; stale speech callbacks are ignored. Evidence (call-conversation-state-2026-12-06.md).

6 Dec Record: `captureLivePcm` observes the same authorized microphone stream, captures up to300s of waveform, and produces mono PCM16/16kHz WAV. Prefer this actual capture for local playback, private upload and stateless STT; retain native MediaRecorder container fallback when unavailable. No existing saved media is rewritten. Sound above RMS0.018 or native recognition resets Record?s10s timer; controller still owns tracks and295s limit. Stop freezes PCM before delayed final recorder events; final review still waits for actual recorder completion. Empty-text warning is hidden during server review and successful STT clears obsolete no-recognition stop state. Caller edits/submission and late-result guards remain. Evidence (record-wav-capture-2026-12-06.md).

6 Dec Call speech: capture bounded live mono PCM through the existing WebAudio stream graph when available; service review uses16kHz WAV, original MediaRecorder bytes stay the archive source. No compressed decode required on that path. Preserve existing decode fallback when direct PCM is absent, with actionable EncodingError recovery. Shared stream tracks remain owned by the Call controller. Evidence (call-audio-decode-2026-12-06.md).

5 Dec migration024 adds unique NOT NULL tickets.request_number, ordered existing-row backfill and owned sequence default. Tracking/receipts/runner expose the integer; scoped inbox search includes it. Historical cached receipts are enriched at read time only. Public_ref/UUID routing and access scope stay authoritative. Frontend requestReference centralizes display; original reference remains internal navigation/media key. Evidence (request-views-and-numbers-2026-12-05.md).

5 Dec media context: RequestMediaContext composes scoped RequestPhotos and TicketVoiceMedia. All staff media list/byte routes now use the same site/ownership rule: site desk roles, current runner owner or resolved assignment within seven days; other/previous ended owners denied. Recording management remains Admin-only; original-byte hashing, storage and playback audit remain unchanged. Evidence (media-context-2026-12-05.md).

5 Dec quantity contract: existing task items were correctly persisted after clarification; summaries may retain original wording. Render item quantities from structured items. Commit/recovered receipts and runner feed now expose additive items arrays of name/quantity/unit. Caller/staff tracking already included them. No migration or historical summary rewrite; shared source evidence and revision/confirmation guards stay intact. Evidence (quantity-presentation-2026-12-05.md).

Reconciled 17 December 2026 against source and implementation evidence through 15 December. Behavioral authority: [TEST-PLAN](TEST-PLAN.md) and the [PRD](PRD.md). This is the current architectural contract, not an additional product plan or a fresh provider recommendation.

## Boundaries and implementation map

Local runtime authority is the source plus the single build pipeline in scripts/Start-LocalDemo.ps1. Restart-LocalDemoRuntime.ps1 delegates to it. React and the complete Go package are staged before the verified project process is stopped; successful activation records source/artifact fingerprints, and /healthz reports the embedded build ID. Test-LocalDemoStatus.ps1 rejects source drift, changed artifacts/configuration or an older executable. Failed activation restores the previous build. Generated binaries/caches are not alternate implementations; env files, recordings, logs and stored requests have independent ownership. The Docker build also compiles the whole Go package and excludes local secrets/generated runtime files.

Caller priority is one transaction: caller/site-owned open request, task priorities, audit event and desk outbox intents. Parameters used only in PostgreSQL JSON constructors have explicit SQL types. Repeated urgency calls keep one event and one notice per eligible recipient. Staff-review signals are recomputed from remaining uncertainties and hazards per draft revision; they survive save for staff attention while actual missing/conflicting caller facts determine clarification readiness.

| Layer | Existing inspected entry points | Contract |
|---|---|---|
| React routes | frontend/src/App.js | /demo, /login, /request; staff /manual, /operator/tickets and detail, /operator/dashboard, /runner, /admin |
| Caller composer | EndUserPortal.jsx, intake/DraftIntakeWorkspace.jsx, MissingFieldCard.jsx | One request/draft; typed/record Submit or Call End call grants save intent; required facts, exact revision and idempotent commit remain shared |
| Record | intake/VoiceNoteCapturePanel.jsx | Browser recording + recognition → review → media reference + final text |
| Call | intake/BrowserCallPanel.jsx with browser/configured speech adapters | Coordinated turns over the same draft; server speech is an available adapter, not a global browser-speech prerequisite |
| Draft/required fields | backend/service/intake_drafts.go, intake_clarification.go, intake_drafts_postgres.go | Revision/active-field validation; source evidence; no premature commit |
| Commit/tracking | backend/service/intake_commit.go; intake_ticket_routes.go; CallerTicketTracking.jsx | Atomic commit/idempotency; scoped real ticket/task status |
| Media | backend/service/voice_media.go; voice_media_routes.go; migration 005 | Private bytes, hash/metadata/scope, independent upload state and atomic association |
| Assignment | assignment_policy.go, assignment_reservation.go, assignment_lifecycle.go; assignment_routes.go | Hard eligibility + balanced queued ownership; atomic one-in-progress execution; versioned lifecycle |
| Notifications | assignment_notifications.go; shared/StaffNotificationsContext.jsx, StaffNotifications.jsx, Header.jsx, Sidebar.jsx | Existing site/recipient-scoped latest-50 inbox/read API; one shared frontend feed for bell/badges; acknowledgement remains a distinct human action |
| Staff tickets/SLA | ticket_workflow.go, sla.go; TicketInbox.jsx, TicketDetailPage.jsx, OperationalDashboard.jsx | Site-authoritative facts/events/timing; shared card/detail and versioned policy |
| Access/demo | sessions.go; session_routes.go; local_demo_routes.go | Ordinary auth remains; guarded synthetic role access cannot become a production bypass |

Paths under frontend components are frontend/src/components/ unless stated otherwise. These are inspected code locations, not a claim that every target behavior is accepted.

## Text to validated JSON

F1 known form fields and F2/F3/F4 final natural text converge on the existing backend draft. Extractor proposes candidate facts; canonical server types and catalog rules decide readiness. Original source, corrections, mode, active field and expected revision remain attached. Typed/recorded caller Submit grants save intent. A Call may prepare a draft and resolve missing facts during conversation, but End call grants final save intent after the last turn/audio finishes. Complete required facts then allow exact-revision confirmation and idempotent commit; only genuine missing/conflicting facts are asked. Manual staff intake retains its explicit review/confirm UI. Unmapped services retain nullable references, actual item/quantity and staff routing notices.

The current synthetic catalog maps bottled drinking-water/room-supply delivery to Housekeeping (`HK_ROOM_SUPPLY_DELIVERY`), separate from spilled-water cleanup (`HK_SPILL_NON_HAZARDOUS`). It uses the same discrete-delivery draft/commit path as other catalog items, retaining WATER_BOTTLE, stated quantity and canonical count unit. Electrical faults use `ENG_ELECTRICAL` routed to the Electrical team; HVAC/plumbing remain Engineering; Wi-Fi, portal/login and computer help use `IT_SUPPORT`. Extraction suggests only the canonical service/task. The server's reviewed service route, zone/skill/duty/heartbeat/queue checks and deterministic assignment policy choose the team/person; the generative model never selects a worker. These labels and fixtures are demo coverage, not universal hospital policy.

The Groq strict-schema extractor and Gemini adapter are existing alternatives; live extraction evidence is historical and provider-specific. Backend configuration selects adapters; keys remain server-only. No current price, credit balance, provider availability or model quality claim is established by this document. Provider changes require current official documentation verification during implementation.

Provider history: Groq GPT-OSS repaired the earlier Qwen JSON-output failure on 3 December, then the owner selected Sarvam extraction/STT/TTS on 6 December. The current documented stack is sarvam-105b-conversations / saaras:v4 / bulbul:v4-flash, with strict shared schema/evidence validation and no automatic Groq fallback. Keep provider-specific historical failures in dated evidence rather than treating them as current blockers. No provider availability/quality check was run by this documentation update.

docs/prd-support/extraction.schema.json is the original proposed contract artifact. Inspect current Go draft/extraction types before changing it; do not replace runtime contracts with a planning file. Runtime evolution must update schema/prompt/validator/UI/tests coherently and preserve historical records.

Uncertainty paths normalize only when their target is unambiguous. Generic quantity aliases map to items[0].quantity only for one item; generic location maps to reported_location only for non-transfer services. Multiple-item/transfer ambiguity and unrelated safety/instruction flags remain review blockers. Valid manual quantity edits clear only their resolved field. Irrelevant non-transfer destination uncertainty is removed before missing-field calculation.

Urgency is not a required caller fact. Extraction conservatively proposes it from request category and explicit safety/time evidence; unclear requests default to `ROUTINE`, and `urgency_justification` is optional. Migration 020 removes the legacy ticket-task constraint that blocked urgent saves without a reason. Caller `POST /api/v1/intake/tickets/:publicRef/urgent` authenticates the active QR session, limits the change to that session's open request, updates ticket and task priority transactionally, appends a caller-attributed history event and queues an in-app notice for active site Admin/Supervisor/Operator accounts. It cannot lower priority or alter a completed request. Existing SLA cycles remain their original policy snapshots.

## Browser speech and capture

Configured Sarvam Bulbul supports original returned assistant WAV segments; caller-scoped stateless /api/v1/intake/speech supplies current question audio without representing it as a saved Call archive. Frontend cancels stale synthesis on revision changes, mute and unmount. Call prefers configured service STT. Sarvam Record skips native captions and uses server review after Stop; native/text recovery remains capability-specific. Source defaults and recorded configuration are distinct from a live provider availability test.

Feature-detect recognition and synthesis, choose actual available locale voices, and keep text usable. Native browser speech may use remote browser services; it is not guaranteed offline or uniformly available. No server speech key is needed for supported native synthesis; unavailable native support can use a configured server fallback.

One session/controller owns microphone recognition, MediaRecorder, playback, timers and late-result cancellation. Record enters extraction only on Submit. Call turns apply validated answers to the intended field after two seconds of quiet; early browser-recognition ends resume with retained text. End call waits for the active turn to finish, retains final words and finalizes audio before allowing save. Unmount/cancel invalidate obsolete work. A deferred-save ref prevents a ready draft from committing while the caller is still talking or recording finalization is pending.

The Record10-second timer measures recognition or detected microphone activity, not an unconditional maximum message length. With no PCM support recognition remains the fallback activity source; distinguish transcript availability, recorded bytes and media upload status.

Record keeps Chrome's provisional/final transcript and, when server STT is configured, requests a stateless PCM16 WAV transcript suggestion through the caller-scoped `/api/v1/intake/recordings/transcribe` endpoint. The suggestion replaces the browser text only while the caller has not edited or submitted it; provider failure leaves the browser transcript, audio preview and private media upload independently usable. The endpoint writes no voice-session/turn transcript history. This improves the available transcript path but does not establish locale accuracy; native-speaker and browser UAT remain separate.

Record's stateless transcript response is a top-level transcript field, not a voice-session turn wrapper. The preview consumes that exact contract and still preserves caller edits when responses arrive late. Recognition in Record/Call uses the already-permitted live microphone track where supported; an unsupported-overload TypeError can fall back to the legacy start method, while denied/stopped-track errors retain recovery. This avoids intentionally opening a second microphone input where the track API works. Real device/browser support remains an acceptance gate.

Native Call shows the caller-only recording/processing notice before requesting microphone permission. Its native assistant voice is visibly excluded from the saved caller recording; no exact two-sided archive is claimed.

## Durable media

Private filesystem storage selected by VOICE_MEDIA_DIR is the current local design. Database stores metadata/hash/references; playback uses caller/staff authorization, not a public recording URL. Upload retries retain stable media identity. Commit attaches allowed media transactionally. Migration 018 adds versioned, site-scoped recording policy, legal holds, audited deletion and durable ownership of staged objects; cleanup is off until explicitly configured.

Local preview success is not server persistence. STT may succeed when audio capture fails, or vice versa; preserve usable text/audio independently and label failures honestly. The private authenticated desk replay is implemented and exercised with synthetic audio: the operator can load and advance the recording player after refresh. Human audibility and device acceptance remain UAT items. Deletion controls exist; hospital-approved notice/durations and activation remain policy inputs.

## Decision A1: exact two-sided Call archive

The exact archive is implemented behind the existing provider-neutral AudioSynthesizer interface. The owner selected Sarvam Bulbul on 6 December; physical two-sided audibility and device acceptance remain pending. Native browser speechSynthesis exposes events/text rather than original reusable waveform bytes, so NATIVE calls remain explicitly LIMITED. No acoustically recaptured speaker track or historical re-synthesis is used as original evidence.

Migration 018 stores voice_call_archives and ordered voice_call_segments by caller session/site, stable call/turn UUID, speaker, source text, language, offset/duration, original storage key/hash/MIME/length, provider/model and playback state/position. SERVER_AUDIO persists the adapter's actual WAV before returning it for playback. An end manifest detects missing turns. ORIGINAL_AUDIO_COMPLETE requires an ended SERVER_AUDIO archive, every expected original segment and completed/interrupted assistant playback markers; text-only, failed playback, missing/deleted segments or native voice remain LIMITED. These markers establish recorded application events, not human audibility.

The Call controller supports configured-service STT with automatic per-turn VAD (two seconds after speech, ten seconds without speech, under the 30-second STT limit) and native recognition with captured-audio recovery. It shares the permitted mic stream, pauses listening during assistant playback, guards active field/revision, and keeps visible text recovery. It retains the continuous caller recording separately. The call limit remains five minutes. Archive uploads remain independently retriable. The caller UI waits for the current Call archive-to-draft binding and explicit End call intent before exact-revision commit, preserving the complete request if binding fails; ticket replay follows the actual committed source draft, never a parallel ticket store. Failed caller uploads retry original bytes/IDs. Assistant archive retry reads already stored bytes; it never silently synthesizes historical prompts. Fallback speech uses a distinct TEXT_ONLY turn and leaves archive coverage limited.

Caller APIs: /api/v1/intake/calls; call GET/end; drafts/:draftID binding; caller/:turnID upload; assistant/:turnID original synthesis; assistant-text/:turnID; playback/:turnID; audio/:turnID read-only retry. Staff replay uses /api/v1/tickets/:publicRef/call-archives and its call/turn audio route under ADMIN/SUPERVISOR/OPERATOR scope. Caller session, QR revocation, site and source-ticket ownership are enforced. Typed/Record question TTS remains independent and can use browser voice.

## Recording policy and private-object lifecycle

/api/v1/admin/recording-policy and cleanup/audit plus /api/v1/admin/recordings/:kind/:id/hold|delete are Admin-only and site-scoped. Policy writes require the saved version and reason. UNCONFIGURED is the default with null durations and cleanup disabled; SYNTHETIC is restricted to the guarded synthetic site. HOSPITAL_APPROVED records a supplied reference and notice; the app cannot verify organizational approval. Urgent-help label/phone appear to callers only in that mode. No duration, contact or approval is supplied automatically.

Configured retention measures audio age from capture/upload, while protecting active requests, live unsubmitted drafts and holds. Include-existing is explicit; effective_from is first policy save, not every edit. Preview performs no deletion; a batch is capped at 100 objects and rechecks policy version, eligibility and holds per object. Filesystem deletion is preceded by committed DELETE_PENDING and audit. Failed deletion remains unavailable/pending for retry; successful deletion clears the audio object's transcript, while independently retained request/source text follows its own lifecycle. No policy here claims whole-ticket/PHI erasure. Every staff playback request, policy edit, hold and deletion is audited; a playback request does not claim audible completion.

voice_media_objects records site-owned storage intent before writes and is claimed with final recording/segment metadata, allowing scoped crash-orphan cleanup. Unattributed legacy filesystem objects are never swept. The 15-minute cleanup worker processes explicitly enabled policies only. The reference demo had no activated policy; original persisted media is preserved. Hospital durations/notice/roles and deployment retention remain external decisions.

## Dispatch and lifecycle

Catalog service mapping supplies department/skills. Exclude wrong site/role/team/skill/zone, off-duty/break/inactive, expired/stale availability before ranking. Busy eligible staff remain queue candidates; existing capacity values weight normalized open-task load rather than limiting queued ownership. Read live reservation state, not fixture request counts. Deterministic normalized workload/travel/risk/fairness policy and stable ties are testable; existing policy weights are demo proposals.

Recheck task/assignment version, eligibility and queue load atomically. No eligible person means a real saved/unassigned task. Multiple service tasks may have distinct owners. Reassignment must invalidate old-owner mutation and release/reserve ownership workload exactly once; a stand-down is not a second active owner.

Supervisor/Admin corrections to open unassigned tasks require current parent/task versions and a reason; updates and structured before/after audit commit together, preserving original caller source/media. Alongside summary/instructions/count corrections, the later scoped catalog-link repair supports reviewed active service/item mapping for unresolved tasks (SOAP and GAMCHHA/water evidence). Inspect current allowed fields and catalog checks before extending them; correction never bypasses review/approval or assignment consistency. SOAP (soap-meaning-routing-2026-12-06.md), routing repairs (service-routing-settings-2026-12-09.md).

SLA hold pausing is a versioned policy option (`pause_resolution_when_all_work_on_hold`) added by migration 016 and defaults off. If explicitly enabled on the cycle's policy snapshot, the resolution clock pauses only when every unresolved child task is on hold; it resumes when any child returns to active work or exception handling, shifting due time by the recorded pause duration. This is a technical capability, not an approved hospital rule. Existing cycles retain their saved policy behavior.

SLA in-app delivery honors the cycle policy's exact SUPERVISOR/ADMIN recipient role, selecting one active site account with active identity in stable staff-ID order. An unavailable role retries rather than falling back. Reassignment-request notices retain their separate supervisor-first behavior. Before SLA receipt creation, recheck the source event/current cycle/ticket: obsolete or invalid intents cancel; paused or no-longer-due clocks defer. Migration 017 stores `cancelled_at`/`cancellation_reason` independently from `delivered_at` and prevents an intent being both cancelled and delivered. The worker excludes cancelled intents; scheduler replay does not recreate them. Delivery remains in-app only.

Use actual persisted lifecycle values and map user labels explicitly. Simple delivery may resolve/complete in one allowed operation; do not add cosmetic Delivered or Closed states unsupported by events. Parent completion requires all relevant children terminal under policy.

Operational duty is hospital/site-specific and is stored on `staff_assignment_profiles.shift_status`. The legacy `staff.shift_status` field remains for compatibility but is not authoritative for assignment eligibility or profile editing. Migration 013 backfills existing scoped profiles once, defaults new profiles to `ON_DUTY`, and keeps assignment decisions isolated when one staff identity has profiles at multiple sites. Migration 014 adds `hospital_site_teams(site_id,team_id)` as the site-owned team catalog and composite foreign keys from profiles and service routes. The legacy `teams` row remains an internal identity reference; site-specific labels, department, zone and active state come from `hospital_site_teams`. Admin team CRUD and profile team selection use site scope, display-name uniqueness and optimistic versions. Deactivation is blocked while active profiles or service routes reference the team. New RUNNER identities use the scoped transactional command described below; do not add unscoped global roster CRUD.

## API boundaries to preserve

Local account administration uses the authenticated Admin's `SiteID`. An existing account or assignment profile in that site is required; a global `staff.id` alone is insufficient membership. The credential endpoint can provision/reset LOCAL credentials for an existing site member but cannot create a person, change their global role, grant another hospital membership or convert an externally managed account. Credential updates preserve profile duty/skills/capacity. They atomically invalidate that account's staff tokens and linked staff intake scopes while retaining other-site accounts and caller scopes.

Login locks the site account before re-reading and verifying its current credential, and creates both session records in the same transaction. Credential reset takes the same account lock, preventing an old-password login that races a reset from leaving a valid session after reset completes. The credential update endpoint does not create identities.

New RUNNER onboarding uses `POST /api/v1/admin/assignment/roster` and always creates a fresh identity, a single site's assignment profile and LOCAL login in one transaction. It validates and locks an active site-team reference, fixes the role to RUNNER, and defaults the profile to inactive/OFF_DUTY with no zones, skills or heartbeat. A duplicate username rolls back every new row. Existing shared identities are never linked or edited by this command; privileged staff onboarding/global role editing are not exposed by this roster surface.

- /api/v1/intake/drafts and revision-checked clarification/review routes remain one draft authority.
- /api/v1/intake/drafts/:id/commit and /api/v1/intake/submissions/:idempotencyKey own confirmed save/reconciliation.
- /api/v1/intake/tickets and /api/v1/intake/tickets/:publicRef are caller-scoped reads.
- /api/v1/intake/recordings, draft-recording association and /api/v1/tickets/:publicRef/voice-media/:mediaID are scoped media operations.
- /api/v1/intake/recordings/transcribe performs optional stateless caller-authorized Record STT; only caller-reviewed final text enters the shared draft pipeline.
- /api/v1/operator/tickets, detail/notes/actions and /api/v1/operator/dashboard own staff reads/actions.
- /api/v1/voice/capabilities and voice session/turn/speech operations describe configured server fallbacks.

Inspect route registration before changing URLs. Keep retired alternate mutations retired; don't add a second request store or parallel dispatch API to satisfy an archived screen.

## Caller locale boundary

`MissingDraftField.question_key` and question_args identify display templates independently from canonical task/path/revision. CallerLanguageProvider supplies the approved 493-string dictionaries for 24 non-English choices; English/server text remains fallback for unknown keys, safety/conflict text or missing arguments. Generated static copy is structurally validated with native review PENDING; it is not full staff, linguistic or speech acceptance.

The visible question and TTS share one resolved message and its `speech_locale`; recognition language remains a separate input preference. Changing language does not re-extract or mutate a draft. Presentation helpers localize known catalog labels while original names/codes, registered locations, counts and canonical objects remain unchanged. Quantity clarification accepts supported native digits/explicit small-number words while rejecting negatives, ranges, approximation and ambiguous multiple values. The catalog supplies only the known count unit, never an absent quantity. Fixed-room Call waits for End without redundant verbal confirmation; General Desk requires explicit confirmation of its current room/request recap; it acknowledges the persisted save. Corrections are accepted before commit against the active revision.

Conditional dialogs have no Radix Trigger. SharedModalFrame records the opener before focus enters and returns focus on close when it still exists and is enabled; busy dialogs continue to prevent dismissal.

## Operational decisions still needed

| Decision | Owner session | Treatment while pending |
|---|---|---|
| A1 live assistant audio acceptance | W3.S02 | Sarvam Bulbul selected; original-byte synthetic checks exist. Physical two-sided audibility/device acceptance pending; native archive remains LIMITED |
| Hospital SLA/hold/escalation and recipients | W4.S01/W4.S02 | Synthetic policy only; no claimed hospital approval or external alert |
| Urgent-help human route/exact wording | W4.S02 | Action remains unavailable; normal synthetic tests continue |
| Recording notice/retention/delete policy | W4.S02/W5.S01 | Admin controls implemented, cleanup off and durations blank; actual hospital decisions still needed |
| Locale enablement and performance thresholds | W4.S03 | 23-locale target plus Spanish/Arabic text choices; approved static corpus complete, native review and remaining per-layer speech/device checks pending |

Physical Android/iOS browser acceptance belongs to W5.S02. Device-neutral browser code and desktop audio acceptance occur earlier; absence of a physical device must not block manual/typed regression.

## Local test boundaries

The p4seed CLI retains its loopback/database guard. Its integration test uses a private DB-injected importer on a newly allocated hospital_seed_test database, not a live-site reseed. Full guarded scheduler integration runs with the verified demo worker stopped to avoid races in due-event claims. Restart-LocalDemoRuntime.ps1 can explicitly skip the extraction smoke during provider quota exhaustion; database health is never reported as extraction success.

Caller/staff task tracking includes team from the actual assignment team_id joined to hospital_site_teams on the same site, alongside the existing owner. It does not infer the team from a staff member's current profile or expose global team labels. Older schemas without site teams return an unknown team rather than fabricated data.

Manual candidates/owner endpoints permit ADMIN/SUPERVISOR/OPERATOR under tickets:write; Runner/caller remain denied. Preview returns hospital route team name and scoped staff names for exclusions. Save rechecks the existing hard filters and requires reason/current task version; no route cannot report a successful manual assignment. The water-spill fix changes synthetic coverage and semantic extraction examples, not a heuristic text-to-owner bypass.

For explicit manual routing, the candidate endpoint returns active site teams and accepts a selected `team_id`; the owner dialog reloads candidates for that team. Known service codes keep their required skill check even when staff select another team. Unmapped service codes have no auto-dispatch winner or inferred skill; an authorized desk selection is allowed only for an active site-team runner who passes site, role, zone, shift, heartbeat and queue checks, with reason/version audit. The assignment persists the selected `team_id` and owner; ticket views read the team from that saved assignment. Human-attention/approval gates remain authoritative.

When an assignment attempt first enters an unchanged UNASSIGNED interval, create deduplicated `DESK_REVIEW_REQUIRED` in-app outbox intents for each active site ADMIN, SUPERVISOR and OPERATOR account. The local notification worker validates role/site membership before delivery; repeated polling in the same waiting interval does not fan out duplicate notices. This is in-app delivery only; no email, SMS or push claim. Caller presentation omits internal `service_code` uncertainty while preserving missing-field and safety questions.

## Dispatch retry bookkeeping (migration019)

The additive ticket_tasks.last_assignment_attempt_at stores the operational retry clock independently from append-only lifecycle history. It is backfilled from actual existing UNASSIGNED audit timestamps without modifying those events. Automatic dispatch retains its 30-second retry throttle using this field. Under the existing task lock, unchanged service/reason waiting outcomes update that clock without another audit event or task-version increment; a changed outcome or intervening lifecycle transition may append a genuine event. Missing-route attempts use the same bookkeeping.

Tracking exposes last_checked_at only for the current waiting interval, not older intervals followed by ownership/lifecycle changes. Shared frontend compaction handles legacy duplicates per task/waiting period; caller library refreshes on entry, successful actions, explicit Refresh and visible-page 15s/focus polling, stopping on invalid access. Raw audit rows stay intact. Staff timelines use the same compaction; this does not hide assignment/acknowledgement/completion transitions or combine unrelated tasks.

## Decision reference/evaluation boundary

seeds/request_decisions_v2.json contains 76 draft synthetic expected decisions. The seeds Go package embeds it; decisionExampleHints includes only six use_in_prompt entries with split=prompt, with a bounded text size. Development/held-out inputs are excluded and checked by tests. The shared extraction adapter receives these contrast examples; the JSON does not itself train a model, select a staff member or bypass draft validation/confirmation. No native/live quality is inferred from integrity tests.

cmd/decisionaudit is a read-only offline CLI over seed JSON and the actual RecommendAssignment function. Its healthy V2 uses scenario-local negative overrides; it is not a live import command. Skill expiry is exclusive: validity ending exactly now is expired. Current runtime ranking receives actual reservation count and seven-day assignment count, while WorkloadMinutes is not populated from SQL. The dedicated versioned Edit routing command now synchronizes persisted route and catalog department; generic display-name edits are not routing commands. Offline fixture rules remain separate and do not override live hospital team/skill mappings.

## Staff ticket presentation and shared unread state (29 October 2026)

TicketInbox uses one card model across card/board views and preserves per-task team/person in list view. TicketDetailPage uses Overview and Activity, with actual task facts and shared Media & context plus timing/original-evidence disclosures. UI state orders approval before assignment and keeps destructive/less-frequent actions secondary; server permissions, reasons, versions and mutations remain unchanged. Request loads are guarded by current reference/generation, and a notification task anchor waits for that exact ticket before focusing. Notes survive tab switches and failed saves. ticketPresentation only stops aggregate resolution time after all current service tasks have recorded resolution; STAND_DOWN rows are historical.

StaffNotificationsProvider mounts once in the private StaffAppShell and reuses GET/POST /api/v1/runner/notifications[/id/read], whose existing tickets:read guard permits the scoped desk and runner accounts. The backend remains unchanged and returns up to 50 newest rows. One feed supplies bell and navigation badges; unread counts are recent-feed counts. Refreshes run every 15 seconds/on focus; confirmed read updates invalidate older in-flight refreshes. Identity keys and request generations suppress stale account responses. Redirects derive from public_ref and payload.task_id with role-safe local fallbacks; payload URLs and aggregate IDs are not treated as task references. Runner inline notifications are retired in favor of the shared bell. No role widening, new persistence, transport, event recipients or external send was added.


## Caller inactivity policy (5 December 2026)

Migration021 adds site-scoped caller-session policies/audit and last_activity_at independent of diagnostic last_seen_at. Admin GET/PUT /api/v1/admin/caller-session-policy uses capabilities, authenticated site/actor and expected_version. Caller POST /api/v1/intake/sessions/current/activity slides expiry only for valid/unrevoked access; reads never extend inactivity. Auth enforces both stored expiry and the current policy interval. React renews on foreground interactions (60s throttle) and active voice; polling/focus never renew. Same session identity preserves request ownership. Initial live policy24h/version2; no revived expired access or cross-session history transfer. Evidence (caller-session-policy-2026-12-05.md).


## Balanced work queues — 5 December 2026

Migration022 derives assignment_work_queue from actual open ASSIGNED/ACKNOWLEDGED rows. Priority/hazard then request age/assignment/ID defines per-runner order. Live candidate loading enables v2 queued ranking (historical fixture default remains V1); normalized weight/fairness and eligibility stay shared. Queue position/size project to staff/caller/runner. TransitionRunnerTask takes a per-site/runner transaction lock, then version/owner locks; START requires head/no other IN_PROGRESS, records acknowledgement/response/start/audit atomically. RESUME also rejects another running task. Resolve/hold/unable retain reason/audit and parent aggregate status. Auto-dispatch scans unowned tasks of all nonterminal parents, including already assigned compounds. No actual delivery is inferred from assignment or queue position. Work queues and staff flow (work-queue-and-staff-flow-2026-12-05.md).


## Private reference photos — 5 December 2026

Migration023 adds request_photos metadata plus draft_request_photos links. Existing private VoiceMediaStore retains original bytes under independent server-generated UUID keys. Detect/decode JPG/PNG, validate size/pixels and hash, deduplicate stable client photo IDs within caller scope. Draft row locks and a post-lock committed check serialize binding against ticket commit. Saved tickets join immutable source-draft evidence; all compound services can refer to the same submitted photos. Caller routes require owning session; desk roles require site ownership; runner reads require their actual active assignment or existing7-day resolved-work access, never stand-down ownership. No public photo URLs. React loads authorised blobs and revokes local URLs; camera streams stop on cancellation/late permission/capture. Images never enter ExtractionRequest. The text-only source prompt now supplies exact JSON-quoted source evidence without relaxing validation. Evidence (request-reference-photos-2026-12-05.md).

## Caller presentation language — 8 December 2026

EndUserPortal separates persisted manual/Automatic preference, detected input language and effective reply language. CallerLanguageProvider scopes presentation to the caller tree; shared staff components default to unchanged English. Static caller copy uses key/placeholder substitution with preserved variable values. Known catalog items/services render via presentation labels; canonical draft objects are never translated or patched. Question callbacks retain the same draft/revision/task/path and replace the same bubble identity. Configured Record/Call STT can use unknown independently of reply preference; displayed/spoken output uses effective reply locale. Typed Auto analysis does not reuse a stale prior recording hint. No runtime translation API, model fallback, new package, database migration or backend request/routing change is introduced.

The initial static-copy export block was resolved by explicit owner approval on 8 December; the approved corpus is generated. Its earlier block remains dated provenance, not an outstanding approval gate. Further scope changes require their applicable authorization; native review remains separate.


### Approved static caller copy - 8 December 2026

The owner explicitly approved the prepared493-string export (EXEC-CALLER-STATIC-TRANSLATIONS-2026-12-08). Sarvam generated validated static dictionaries for24 non-English language choices; English stays the source. Every approved key and placeholder is covered, literal numeric values match after Unicode-digit normalization, and native review remains PENDING. Translated greetings now use the same dictionary and reply locale as the rest of the caller UI. Request-library service/item/status/queue labels use presentation helpers; quantities, references and canonical objects stay unchanged. No runtime translation endpoint/provider dependency was added. The historical export block above is resolved by that approval.


9 Dec service-routing authority: live Admin catalog GET, automatic reservation and manual candidate eligibility read the same site-scoped assignment_service_routes team/required_skill. Admin Edit routing validates active site team and current skill holder, version-locks service_catalog, and atomically upserts the route plus catalog department/version. Active owners stay assigned; waiting requests use the new mapping on retry. Static AssignmentRuleForService remains for offline defaults only. Evidence (service-routing-settings-2026-12-09.md).

## Current caller confirmation and message boundaries

General Desk sessions set requires_room_selection and persist requires_room_confirmation without a trusted delivery room. Active same-site location lookup disambiguates labels/numeric rooms; commit rechecks the selected room. Revision-bound explicit confirmation happens on the chat recap or spoken Call review; no confirmation popup. End without General Desk confirmation does not submit. Successful save/reconciliation triggers one shared acknowledgement; pending/failed commit cannot announce success. General Desk (general-desk-2026-12-09.md), inline confirmation (general-desk-inline-confirm-2026-12-09.md).

DraftIntakeWorkspace.analyze separates source (cumulative validated-analysis input) from messageText (this chat turn). Generic tasks clarification re-analyzes source plus answer while rendering only the answer; explicit retry preserves that distinction. Answer text is separate from original source, and stale revision/source guards remain. This 15 December frontend change introduced no schema, provider, assignment or database mutation. Regression (clarification-chat-text-2026-12-15.md).

## Schema and runtime checkpoint

Canonical startup chains additive migrations through 024: caller inactivity 021, work queue 022, private photos 023 and request numbers 024, following the existing media/policy/retry/urgency chain. Older log wording mentioning 012-020 is not the full migration inventory. /healthz and the canonical status tool validate build/readiness; they do not validate outbound providers. The last verified app build is recorded in the [test plan](TEST-PLAN.md) and build log, never inferred from a dated PID. No application restart or provider/database write is part of the 17 December documentation reconciliation.
