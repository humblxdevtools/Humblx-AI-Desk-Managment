# Shared UI and interaction specification

Screen names identify the reference behavior. Rebuild components from the interaction descriptions and [design system](DESIGN-SYSTEM.md).

Reconciled 17 December 2026 against current components and evidence through 15 December. [MASTER_PLAN](ACCEPTANCE-MATRIX.md) owns verification and pending owner UAT; [PRD](PRD.md) owns scope.

## Design system

Use installed shadcn primitives in `frontend/src/components/ui/`, existing shared wrappers and SharedModalFrame. `frontend/src/App.css` owns the warm near-white/black/Inter theme, neutral bordered cards and semantic status colors. Staff pages use the shared shell; the caller alone uses the green hospital-chat treatment. Status always has text/icon meaning as well as color.

Staff navigation has an expanded desktop sidebar, compact rail and mobile drawer, with saved desktop preference and Ctrl/Cmd+B outside text inputs. Keep focus/keyboard behavior, local table/tab scrolling, role scope and readable container-based layouts. Request details use Overview and Activity; avoid duplicate fact rails. Caller history scrolls above a growing bottom textarea (up to 140px); original recordings retain real playback controls.

## Canonical mounted surfaces

| UI ID | Surface/component | Cards and most important content | Actions and scope |
|---|---|---|---|
| U01 | DemoAccessPage /demo | Admin, Operator, Runner, Supervisor role cards; recent synthetic requests | Enter role; Runner identity - pending tasks shows actual name/count/department with visible-page 30s/focus refresh; select runner; Open assigned runner; Open another role; expand recent history. Guarded demo only |
| U02 | LoginPage /login | Role-neutral staff sign-in, actual errors | Sign in; password visibility if implemented; no synthetic bypass outside demo |
| U03 | StaffAppShell/Header/Sidebar | Identity, permitted navigation, single current section, account-scoped unread badges and bell for all staff roles | Requests, New request, Overview, My tasks, Admin; bell Unread/All updates, safe request/task arrows and explicit Mark read; mobile open/close and collapsed icon badges; sign out; switch demo role once |
| U04 | EndUserPortal /request | Verified location, short language/sound controls, one multipurpose conversation/composer | Type by default; Record beside input; Call floats above composer; Send with usable text. Fixed-room Call waits for End; General Desk confirms actual registered-room recap |
| U05 | DraftIntakeWorkspace/MissingFieldCard | One concise question above the shared composer textarea; retain source text and corrections | Same Submit sends typed or reviewed recorded answer; repeat/stop speech; fixed-room typed/recorded requests save after final valid fact; General Desk requires Confirm request in chat. Show each new reply alone, clear accepted answer text, retain analysis context; no irrelevant unit question |
| U06 | VoiceNoteCapturePanel | Pulsing microphone/timer/activity bars, transcript in the existing textarea, compact replay strip and independent upload state | Record, Stop, Cancel, Play/Pause, Record again, Retry upload, Submit, Use text |
| U07 | BrowserCallPanel with browser/configured speech adapters | Greeting, speaker-labelled turns, listening/speaking/recovery state; two-second speech-pause tolerance | Start/End, mute, repeat, explicit retry, use text and corrections; finish final words/audio before save. General Desk asks spoken current-revision confirmation; unconfirmed End preserves draft |
| U08 | CallerTicketTracking | Saved reference, request summary, priority, real per-task status/team/owner if allowed, partial completion and timestamps | Track/Refresh; **Mark urgent** beside **View request details** for an open routine request; request shows updated urgent state after save; New request; no invented ETA or generic unrelated request list |
| U09 | ManualIntakeForm /manual | Request/service, selected location, service-specific items/quantity, instructions; draft summary | Apply/analyze; send missing answer; review/confirm; edit; discard; show saved detail |
| U10 | Request list /operator/tickets | Shared cards/list/board; request → department → accountable owner → location → status → source → timing | Create, search, filters, view switch, open details, refresh; future advanced/date/pagination controls only with real behavior |
| U11 | Shared request card | Reference/status/priority; request summary; department and owner; location; intake source and assignment source; due/created | Open request; permitted contextual action only; no ambiguous +5 owners on one task |
| U12 | Request details | Overview and Activity only; header owns request/count/status/location/reference; one task section owns team/person/items/instructions; shared Media & context holds photos/original audio/source; timing/evidence disclosures | Contextual approval/assignment/close; explicit secondary actions; permitted correction/reassignment; notes with failed-save preservation; keyboard tabs and exact-task anchors; media/policy/history remain accessible |
| U13 | RunnerConsole /runner | Current owned service task, request/location, requester instructions; completed history separate | Start atomically acknowledges/starts queued head; one in progress; completion note and Resolve; Hold/Unable under policy; shared top-bar notification read and safe task redirect; no other-owner actions |
| U14 | AdminConsole /admin | Locations & QR; Services; Assignment readiness; SLA policy | Scoped QR actions including General Desk; department-grouped numbered service/item table and saved-word search; Edit routing selects actual team/valid skill and shows coverage gaps; existing team/profile/onboarding/policy save |
| U15 | OperationalDashboard /operator/dashboard | Due/overdue/unassigned/unresolved/resolution/escalation metrics, coherent status/priority cohorts and attention cards | Filter and real drill-down; chart views only when supported; no decorative toggles |
| U16 | Desk media review | Original caller audio, original/corrected transcript, Call turns/actual tracks, duration/status | Authorized Play/Pause/seek; Retry read; visible unavailable state; access audit where required |
| U17 | Assignment controls | Eligibility/exclusions, capacity/as-of, current assignment version, reason and policy | Assign/Reassign/Retry; supervisor stand-down; preserve queue if no eligible candidate |
| U18 | Policy/language evaluation | Demo/approved policy distinction, capability per mode/locale, reviewed evidence | Scoped edit/save where approved; no global fake toggle or implied universal language support |

U16-U18 have implemented scoped controls; policy content, locale/device quality and broader acceptance remain partial. Inspect existing components before extending them. The session details in [MASTER_PLAN](ACCEPTANCE-MATRIX.md) list the affected surfaces and controls; reuse all other surfaces.

## Shared modal inventory

| Modal ID | Trigger and fields | Footer/actions and state rules |
|---|---|---|
| M01 Unsaved draft guard | Clear/switch/navigation with unsaved text/audio; identify draft | Continue editing; Discard; busy save prevents unsafe dismissal |
| M02 Request review (staff manual only) | Current revision and service-task facts/location/items/quantity/instructions | Correct; Cancel/back; Confirm and submit; disable stale/invalid/pending; room-bound callers have no second review modal; General Desk confirms directly on its chat recap, never in this modal |
| M03 QR issue/revoke confirmation | Selected authorized location and scope; current QR status | Issue or Revoke; Cancel; real save/open/copy feedback |
| M04 Roster/profile editor | Staff/team/skill/zone/shift/capacity/availability; valid dates/as-of | Save; Cancel; inline validation; stale-version conflict; active removal consequences |
| M05 Assignment/reassignment | Task/current owner/version; eligible candidates with exclusions; required reason | Assign/Reassign; Cancel; refresh stale candidate data; pending lock |
| M06 Hold/unable/close/reopen | Real task/request/action, required reason and allowed transition | Confirm action; Cancel; no unsupported transitions |
| M07 Policy editor | Scope/version, response/resolution thresholds, hold/escalation parameters and approval state | Save; Cancel; synthetic label; cannot activate an invented recipient/approved policy |
| M08 Inline voice notice | Visible recording summary and expandable actual policy/processing/archive details before a voice gesture | Record/Call directly request microphone access; no extra app notice/acceptance modal; browser permission remains; approved production wording is separate |
| M09 Structured staff correction (target) | Current version, allowed task fields and reason | Validate; Review/save; Cancel; protect caller evidence and assignment consistency |

### Runner onboarding

M04 also owns the **Add runner** modal on Assignment readiness. Required fields are runner name, active hospital team, local login username and password (at least 12 characters, within bcrypt's 72 UTF-8 byte limit). **Create runner** saves the identity/login/profile together; **Cancel** clears the unsaved form and password. Inputs, submission, close and cancellation are disabled while saving. Errors preserve values for correction; success clears credentials, reloads the roster and explains that the runner starts off duty with assignments disabled. If no active team exists, Add runner is disabled with a prompt to add a team. The existing **Edit profile** action supplies zones, verified skills, duty and capacity; onboarding does not infer those facts. Role is RUNNER and site is server-owned.

### QR link reuse behavior

The server stores only a one-way QR token hash, so an already-issued raw link cannot be reconstructed from the binding list. Each location card and active-binding row offers **Open QR Link**. If this tab has an active cached URL for that location, open it. If the raw URL is unavailable (including older bindings or links issued in another browser session), issue an additional QR for that location and open the new link; tell the admin that earlier bindings remain active. Do not silently revoke an older binding. The admin browser keeps each newly issued URL in `sessionStorage`, keyed by binding ID, so the same browser tab can reopen, copy, open, download or print it while the binding remains active. Revoking a binding removes its cached link. If session storage is unavailable or a popup is blocked, show the link and its open/copy controls in the QR modal.

Every dialog uses the same accessible frame: title/description, focus trap/return, labelled close, safe Escape/backdrop behavior and disabled dismissal during uncertain mutation. Cancel does not mutate persisted facts.

### Caller chat, capture and Call behavior

**3 Dec owner refinement:** The Call view fills the entire viewport while active. End call dismisses it after flushing the final turn, with a compact ended/saving receipt in chat. The audio component remains mounted invisibly until original uploads finish; the visible microphone is disabled only while that save is pending. The composer remains visible after success; typing, recording or calling can start another request without a separate reset step. Local recording previews reset after submission without deleting original server audio. Chat copy/bubbles are compact and the textarea grows up to 140px. This supersedes the earlier small in-page Call layout. Evidence (caller-chat-refinement-2026-12-03.md).

**3 Dec caller chat refinement:** U04/U05 show submitted text/voice transcripts and actual backend missing-detail questions as chronological bubbles; unsubmitted/interim speech stays in its existing composer/caption. The microphone starts recording directly; Stop, replay/seek, re-record, discard and send remain explicit. The floating Call action opens U07 as a dedicated in-page call screen with visible activity/elapsed time, repeat, assistant-output mute, text recovery and a red 76px End call button visible within the mobile viewport. Mute interrupts current original playback and suppresses a late pending speech response without ending capture. Enter sends the current message/answer; Shift+Enter retains multiline input and IME composition does not send. Existing exact-source/revision, recording notice, save/assignment and real tracking rules are preserved. Physical-device/audio/owner acceptance remains separate. Evidence (caller-chat-2026-12-03.md).

Call live recognition captions are displayed separately from the finalized request source. Interim request speech must not edit a draft's analyzed source; only completed turns update the shared request. Missing-field answer previews remain scoped to their captured question/revision. This preserves stale-source protection for real edits without treating live captions as edits.

Speech turns allow at least two seconds of quiet after recognized speech before analysis; the configured activity detector uses the same pause. An early browser-recognition end resumes the same turn and retains prior words. Missing-detail questions still use the exact active field/revision. A ready fixed-room Call draft continues listening and waits for End call. A General Desk Call asks whether the current request/registered-room recap is correct; yes confirms that revision and ends toward save, corrections require a new recap, and End without confirmation keeps it unsubmitted. End call flushes the last active turn and finishes the recording before releasing the save gate. Empty speech never creates a request. Use text stops capture and preserves the draft for the shared Submit action. The Record flow remains Stop, replay/edit, Submit; a natural recognition pause resumes within the same recording, and ten seconds without recognition or detected microphone activity triggers its recovery stop. Missing live captions alone does not stop audible recording. New supported recordings use directly captured WAV for preview/upload/review, with native recording fallback; show no-text recovery only after speech review finishes.

The recording preview uses a clearly labelled blue Play/Pause control, actual playback progress/seek and elapsed/total time, with separate re-record/discard icons. Do not draw a waveform that implies measured audio data. Playback errors, upload retry, transcript edits and media ownership remain independent.

Record and Call use one explicit action from the shared composer. An inline recording summary and expandable notice describe speech/AI processing, saved caller audio, actual original-assistant-audio capability and the synthetic/no-approved-retention limit. No extra app confirmation dialog precedes microphone access. The browser still asks for permission when required. No microphone is acquired on page load. Cancel and unsubmitted recording discard are direct actions; denied or late permission results release resources and preserve prior text. Hospital-approved production notice requirements remain separate.

## Card/detail/timeline data hierarchy

1. Request/task summary and reference.
2. Responsible department and one actual owner per service task; unassigned is visible.
3. Verified/reported location and priority/lifecycle badges.
4. Intake source: Manual, Typed, Recorded message or Call AI. Assignment source separately: Automatic policy, Manual, or Not recorded when evidence is absent.
5. Created/due/acknowledged/resolved timestamps and truthful clocks; task completion counts for combined requests.
6. Supporting description/instructions, creator and evidence; secondary diagnostics behind details.

Caller priority is shown on the saved request card. Open routine requests include **Mark urgent** beside **View request details**; the one-way action has pending/error/saved states, updates the caller-owned request, records a `CALLER_MARKED_URGENT` timeline event and queues an in-app notice for active desk roles. Errors stay beside the request whose action failed and clear when that request succeeds or is no longer routine. Do not request an urgency explanation. Drafts with unstated urgency display Routine; callers may still submit.

Caller request tracking loads on entry, after successful actions, explicit Refresh and every 15 seconds while visible/on focus in the request library. It preserves unsent composer text and deduplicates unchanged snapshots. Invalid caller access stops tracking retries, preserves loaded requests/text and instructs current-QR recovery. Foreground interaction can renew valid access under the inactivity policy; polling alone never extends it, and revoked/expired sessions cannot renew.

Timeline events have label, actor when known, actual timestamp, outcome and semantic state color. Unknown or unsupported stages are not rendered as completed. Duration cards distinguish live age, response time and stopped resolution time. MTTR is an aggregate cohort metric; an individual request shows its resolution duration.

## Staff requests and action hierarchy

The shared request workspace serves Admin, Operator and Supervisor. Cards, list and board lead with the request summary, lifecycle/priority, location and each service task's actual team/person. Reference, creation time and intake source are smaller supporting facts; assignment provenance and original wording stay available in details. Avoid an ambiguous single owner label for a combined request. Keep search/status/priority prominent; advanced department/source/date filters and view/pagination controls remain functional but secondary.

Request details open on **Overview**, with **Activity** as the second tab. The header holds the primary request/count/status/location/reference. Each task keeps actual team/person, items/count and instructions together. Media & context groups photos, original recorded messages, Call archives and original text with truthful availability. Timing and original evidence use compact disclosures; completed work/history remains accessible.

Pending approval makes Approve the main action and holds assignment controls until approval. An unassigned permitted task offers automatic assignment first, with manual owner choice secondary. Existing assigned work keeps Change assigned person secondary. Cancellation/rejection/reopening and supervisor corrections stay in their permitted secondary action groups. Recording holds/deletion remain behind Recording management with their existing confirmation/reason/policy guards. Do not infer additional role permissions.

Staff notes open when needed and survive section changes or failed saves. Load request details on page entry, after a completed action, or on the user's explicit Refresh; do not poll the request in the background. Refresh/mutation errors preserve loaded request data and editable note text. Recalculate displayed clock values when the page regains focus/becomes visible, without a network request. Notification links focus the precise task only after that request has loaded. Keyboard tabs support arrows/Home/End. A combined request's clock remains open while a current service task is unresolved; do not label one child's resolution as the whole request's turnaround. Raw recorded department data stays in Request details; actual responsible teams lead the work view.

## Account notification center and navigation badges

One StaffNotificationsProvider supplies the top-bar bell and sidebar for every authenticated staff account, including Runner. The existing server feed is scoped by site and recipient and returns the latest 50 notices. Badge counts represent **unread recent updates**, not active-request/workload totals or a claim about unbounded history. Only sections with real corresponding unread notices get a badge; collapse/mobile views retain the badge on the icon. Poll every 15 seconds while the page is visible and refresh on window focus/return to visibility; reuse an in-flight request rather than overlap refreshes. A failed refresh retains labelled last-known data; an unknown/failed initial count never becomes a fabricated zero badge.

The bell opens Unread/All updates, actual event reason/reference/time, a right-side open arrow and a quiet explicit Mark read control. Opening the bell or following a link does not silently mark a notice read or acknowledge work. Update read state/counts only after server READ confirmation; retain notices/errors on failure and read notices in All updates. Clear account data on identity changes and ignore stale responses from prior accounts.

Construct destinations from server-scoped references, never arbitrary payload URLs. Desk roles go to the referenced request and task anchor; absent-reference notices use the relevant existing Requests/Overview view. Runners stay in My tasks, with an actual task anchor when supplied. A no-longer-owned task produces an honest unavailable/current-work notice. Keep notification delivery/read separate from runner acknowledgement and service fulfilment. Escape/outside click closes the panel; Escape returns focus to the bell. Mobile controls and panel remain within the viewport. This change introduces no external push/email/SMS channel or new notification-generation policy.

## Responsive staff workspaces (1 November 2026)

Admin, Operator and Supervisor use the full available staff-content width with a single layer of page gutters. Remove nested centered width caps and double dashboard padding. Content grids adapt to the space remaining after navigation, including when the user collapses or expands it.

| Surface | Desktop | Tablet portrait | Tablet landscape | Mobile |
|---|---|---|---|---|
| Navigation | Expanded sidebar by default from 1200px viewport; manual collapse remains available | 72px icon rail by default at 761–1199px; manual expansion remains available | Same compact rail, with content reflow on orientation/width changes | Drawer through 760px, focus trap and Escape/close; lock background scrolling while open and close it when moving to a wide screen |
| Requests, locations, services, policy cards | Three columns at 1000px usable content and four at 1400px | Two columns from 600px usable content | Two or three columns according to usable width | One column; controls wrap without horizontal page overflow |
| Overview | Seven KPIs across on wide screens; four chart panels in one row when content is at least 1400px | Balanced KPI rows, two chart panels per row | Two chart panels per row; wide layout follows available space | Two KPI columns with the final metric spanning the row; charts and attention cards stack |
| Manual intake | Entry and request preview side by side from 1000px usable content | Entry followed by review; form fields use two columns where they fit | Side-by-side preview when width permits | Pair short location and quantity/unit fields; keep longer inputs full width; preview follows entry |
| Request work | Facts in a secondary rail from 880px content; staff notes beside tasks from 1400px | Facts stack with the work area | Rail where it fits; tasks/actions remain readable | Facts and work stack; controls retain their existing state/permission rules |
| Staff roster | Data table | Labeled cards below 820px usable content | Table when it fits | Labeled staff cards, with all skills/zones/capacity/eligibility/edit controls retained |
| Recording policy | Main editor and compact cleanup/history column from 1000px content; no distributed blank gap between secondary cards | Stacked sections; fields may pair within the editor | Two sections when width permits | Single column, explicit policy state and all save/review guards preserved |
| Administration dialogs | Up to 840px; short fields in two columns from 560px dialog-body width | Dialog fits the viewport; fields adapt to body width | Same bounded dialog | Single column, bounded height/scroll, footer controls and return focus retained |

Filters, board columns and tabs may scroll inside their own bounded region when required; the page itself must not overflow horizontally. Phone navigation hides offscreen links while closed. Existing shadcn controls, action order, error/loading/empty states, unsaved-edit protection, role permissions and backend validation remain authoritative. The manual preview empty state must say no request has been submitted. Responsive checks with mocked preview drafts do not establish provider/submission success.

Headless Chrome verification covers ten viewport profiles and all three staff roles; physical device, Safari/Firefox and owner acceptance remain separate. Implementation and screenshots (staff-responsive-layout-2026-11-01.md).

## Common UI state matrix

All surfaces declare applicable initial/loading/empty/ready/saving/saved/error/offline/stale/forbidden/unavailable states. Preserve unsent text and real backend outcomes. Double-clicks cannot create extra submissions. After uncertain commit show same-key reconciliation, not a fresh request.

Microphone and audio controls require feature detection and usable capability; no recognition/playback success from a button click alone. Screen messages and TTS share exact question text; sound failure does not block typing. Long technical explanations stay in staff diagnostics, not the caller prompt.

Accessible labels, keyboard/touch operation, visible focus, readable contrast, reduced motion, mobile card layout and language fonts/RTL are required. Test selected viewport states at the owning session, not by adding unreachable placeholder controls.

## Reference mapping

### Caller language and speech

Automatic follows clear substantive input or completed speech; manual language stays pinned until Automatic is restored. Recognition preference is separate from reply/interface language. The approved 493-string static corpus covers 24 non-English choices; English is source, native review remains PENDING, and unknown/free-form server text retains factual source wording. Match visible question and TTS locale; changing presentation replaces the same question bubble without reanalysis, answering or commit. No translation-review banner belongs in live chat. RTL/font/long-string behavior and STT/TTS availability are separate evidence layers. Preserve original messages, registered names/locations, numeric quantities, IDs and canonical draft fields.

| Source asset | Adopt | Reject illustrative inconsistencies | Owner |
|---|---|---|---|
| desk_ticket_img1.webp | Grouped request facts and working filters/views | Conflicting title/description/dates | W1.S04/W4.S01 |
| rannkly-desk-img-3.webp | Ownership/response/reminder/escalation timeline | Fictional stage success | W4.S01/S04 |
| rannkly-desk-img-5.webp | KPI and status/priority overview | Inconsistent totals/cohorts | W4.S01/S04 |
| rannkly-desk-img-6.webp | Volume/team/attention supervision | Decorative metrics without data | W4.S01/S04 |
| rannkly-desk-img-7.webp | Expanded readable card hierarchy | Multiple ambiguous owners and mismatched facts | W1.S04/W4.S04 |
| rannkly-desk-img-8.webp | Role-specific permitted actions | Hotel labels or UI-only permission enforcement | W4.S02/W5.S01 |

Original assets/extraction stay in Referance. Six supplied image files are the review set; do not claim nonexistent images 1-8 were supplied merely from the extraction title.

## Original Call audio and recording-policy controls

Call and Record share one compact textarea and Submit button. Record is a round microphone beside the input; the labelled green Call action floats at lower right above the composer and is hidden during capture/review/Call. Recording shows a pulsing microphone, elapsed timer and activity bars, Stop and Cancel; review shows Play/Pause, Record again and Discard beside the same editable text. Only failed uploads/transcription expose retry actions. Missing-detail answers use the same textarea and Submit; the original request remains in the shared draft. Call starts directly, shows listening/speaking/understanding states and a clear red End control, with Repeat/retry/text recovery only when applicable. Conversation history and recording diagnostics sit behind secondary disclosures. Motion respects prefers-reduced-motion; bars indicate activity, not measured microphone amplitude.

Caller provider dropdowns are absent; backend configuration chooses adapters. Call prefers configured service STT; Sarvam Record skips native captions and reviews speech after Stop. Configured assistant audio is archived as actual returned bytes where available; native/text fallback is explicitly limited. Keep independent upload state, stale-result/playback guards and retry of original bytes. Call remains mounted invisibly while final uploads finish after its view closes, with shared archive binding and exact-revision save guards.

Media & context groups caller recordings and Call archives. Each original turn has speaker, text, sequence/offset, save/playback state and an authenticated Load original audio / player / Retry control only when bytes exist. Interrupted assistant playback is bounded by the reported played position. TEXT_ONLY/DELETED turns never gain fabricated audio controls. Admin alone gets legal-hold/release and policy-enabled deletion; a shared confirmation dialog requires a reason, shows permanent audio deletion and preserves errors. Other desk roles can replay permitted media without management buttons.

Settings > Recording policy contains saved mode/version; policy reference; notice; blank retention/orphan durations; cleanup/include-existing checkboxes; approved help label/phone; required change reason; Save policy, Discard edits and Refresh. Dirty edits block refresh/cleanup; discard restores saved values. Preview cleanup is secondary and performs no deletion. Review deletion opens a reason-required destructive confirmation. Show pending/failed/deleted state honestly and the latest audited actions. No cleanup or human-help contact is enabled by default. Retention age is measured from capture/upload; active work and holds are protected.

Caller Your requests cards show each service task with its status, assigned hospital team and assigned person above View request details. Never collapse unrelated teams/owners into an ambiguous comma-separated list. Unassigned values remain explicit; completed work says Completed by, while STAND_DOWN/UNABLE_TO_SERVE owners are labelled Previous person/team and show that a new owner is being sought.

Staff request details expose Choose owner manually / Change assigned person to Admin, Supervisor and Operator. The shared picker labels the actual department, names eligible people with workload, and keeps unavailable team members disabled with named reasons. Require a reason; recheck eligibility/version on save. No-candidate text distinguishes unassigned work from an existing accountable owner. Department/team and service labels are separate; use task department/actual team instead of displaying a service code as the department.

Caller/staff timelines show lifecycle changes rather than every failed dispatch poll. Consecutive per-task UNASSIGNED checks appear as one Awaiting assignment row with a stable position; latest checked time refreshes in place. Separate tasks and a new waiting period after genuine ownership/lifecycle changes stay separate. Preserve raw audit records.

Runner task updates poll every 15 seconds only while the page is visible, refresh on focus/return to visibility, and refresh after an action. Deduplicate overlapping loads and ignore stale responses after an action. Preserve the last loaded task list on a refresh failure; until the first successful load, never present a failed request as “You're all caught up.”

Caller drafts do not show internal `service_code`/catalog mapping commentary. Continue to display actual missing caller facts through the shared one-question clarification, including a missing item, quantity or location. Keep uncertainty about service routing for desk staff; do not imply an automatic team or worker exists. A committed request without an owner displays “Waiting for staff assignment” and “Awaiting team assignment.”

The staff manual assignment dialog has a team selector followed by a person selector. Load active site teams first; select the routed/current team when available, otherwise a team option for desk review. Changing the team clears the selected person and reloads candidates scoped to that team. Show unavailable staff and reasons where available; do not allow save without a current eligible person and reason. Successful assignment displays the persisted team and person in staff/caller tracking.

## Caller conversation language — 8 December 2026

The caller has one reply/interface language for chat, Record and Call. Automatic follows a clear substantive message or completed speech turn, showing the active language (for example Tamil / தமிழ் · Automatic) in the existing dropdown. Numeric/short confirmation answers do not switch it. Tamil/Malayalam and other distinct native scripts can identify presentation language without another AI request; shared scripts use a completed-turn provider hint rather than guessing a language from script alone. A manual choice stays pinned until Automatic is selected; English pins English interface/replies even when incoming source is another language.

Recognition language and reply preference are separate: configured Sarvam recognition may auto-detect a Tamil caller while the caller has chosen English replies. Preserve the original typed message, recorded audio and transcript. Presentation may localize catalog labels, quantities, questions and UI actions, but never modify canonical service/item codes, numeric counts, location binding, revision/answer identity, confirmation, routing or save state. Switching language does not submit, reanalyze or clear a draft. Rephrase the same active question in place, with matching speech locale, rather than adding duplicate question bubbles.

Translation-review implementation notes do not belong in the live conversation. The approved static corpus is generated and structurally validated; native wording review and physical/audible acceptance remain pending. Registered hospital names, people, locations, references and original utterances remain factual source values.


Approved copy follow-up (8 Dec): the493 prepared static interface strings now have validated translations for24 non-English language choices. English remains source. This replaces the prior partial-copy state for the approved corpus; native review remains pending. Unknown server-generated/free-form text and registered location/person/reference/source values retain original wording rather than inventing translations. Voice/STT availability remains provider-specific and separate from text translation coverage.

## General Desk and message presentation

General Desk is a shared reception QR in Settings. Ask missing item/count before registered room; reject unknown rooms and disambiguate duplicates with ward/building. The chat recap contains actual items/count and full room context, with Confirm request, Hear request, correction and cancellation. Only the current revision can confirm. Success shows Request confirmed and speaks Your request has been confirmed once after actual save/reconciliation when sound is enabled. Pending/failed save cannot announce success. Call uses the same acknowledgement without a duplicate. Inline-confirm evidence (general-desk-inline-confirm-2026-12-09.md).

Each submitted user bubble shows just that new message. Generic clarification may concatenate original source plus answers for re-analysis, but must not display that cumulative text as a new user turn. The shared answer textarea is empty between accepted replies. Enter/Shift+Enter/IME behavior and explicit error/retry preservation remain. 15 December regression (clarification-chat-text-2026-12-15.md).

Your requests shows the actual session-total badge, including zero; All/Active/Past, search and per-request details live in its library. A compact saved receipt or changed-state message links to the exact request. Display structured numeric item counts, short #request numbers and actual ownership/queue position without rewriting original evidence.

## Design reference artifact

See the visual reference index for the local screenshots and the later supplements.
