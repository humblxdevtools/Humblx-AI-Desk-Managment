# Complete product workflow

Reference journeys and historical phase gates. Use [current decisions](DECISIONS.md) for behavior and [Rebuild plan](REBUILD-PLAN.md) for execution order.

This merged behavioral specification is the contract for all four intake routes, clarification messages, structured draft readiness, confirmation, assignment, lifecycle, caller tracking and failure recovery.

## 1. Complete product flow

```mermaid
flowchart TD
    ManualDesk[Authorized desk manual intake] --> Final
    QR[Scan hospital location QR] --> Session[Validate QR and open caller browser session]
    Session --> Page[Show location, language and sound controls]
    Page --> Text[Type request]
    Page --> Record[Record / End recording]
    Page --> Call[Call AI conversation]
    Text --> Final[Final text with source evidence]
    Record --> Capture[Capture caller audio + configured speech review]
    Capture --> Stop[Stop manually or after 10 seconds without speech activity]
    Stop --> RecordReview[Play recording + edit autofilled text]
    RecordReview --> Submit[Submit request]
    Submit --> Final[Final text with source evidence]
    RecordReview -. no recognized text .-> Manual[Type request text]
    Manual --> Submit
    Call --> Dialogue[Greeting and turn-taking controller]
    Dialogue --> CallText[Final caller-turn text]
    CallText --> Final
    Final --> Extract[AI proposes structured draft]
    Extract --> Validate[Server validates catalog, location and required fields]
    Validate -->|Missing or ambiguous| Ask[Show and speak one targeted question]
    Ask --> Answer[Caller types or speaks an answer]
    Answer --> Validate
    Validate -->|Fixed-room caller facts complete and Submit or End intent| Commit[Save current revision with stable key]
    Validate -->|General Desk room and facts complete| RoomReview[Show or speak current recap and explicitly confirm]
    RoomReview --> Commit
    Validate -->|Complete desk manual request| Review[Staff reviews and confirms exact revision]
    Review --> Commit
    Capture --> Audio[Captured caller recording]
    Audio --> Store[Durable media upload and scoped desk replay]
    Store -. Attach by draft and request IDs .-> Commit
    Commit --> Route[Classify department and filter eligible staff]
    Route -->|No eligible staff| Queue[Unassigned exception and supervisor queue]
    Route -->|Eligible| Assign[Rank and reserve one owner per task]
    Assign --> Notify[Persist assignment and deliver in-app event]
    Notify --> Ack[Staff acknowledges]
    Ack --> Work[Start and perform task]
    Work --> Complete[Delivered or resolved, then complete]
    Commit --> Track[Caller tracking]
    Queue --> Track
    Assign --> Track
    Ack --> Track
    Work --> Track
    Complete --> Track
```

If the QR identifies the room reliably, it supplies the location; the missing-field loop does not ask for that room again. Invalid/revoked QR access is recovered separately. Each service task may need different compulsory fields and a different department.


## F1. Desk staff manual request

The Operator/Admin/Supervisor opens New request under ordinary role/site scope or a guarded local demo role. Known fields are form inputs, not facts the model is allowed to replace. Unlike QR intake, staff may select an authorized location explicitly.

1. Enter issue/service and known location, item/quantity and instructions. Show only service-relevant fields. Internal unit defaults come from the catalog.
2. Apply/analyze the form through the same draft boundary. Missing or inconsistent required facts keep it unready; ask one clear question. Current form edits invalidate an earlier preview.
3. Show the latest plain summary and permitted structured detail. Review and confirm creates the request only after valid exact-revision confirmation.
4. Automatically dispatch the confirmed tasks using the same assignment policy as QR requests. Open the saved request, actual owner and lifecycle; runner work and tracking are shared.
5. Cancel/discard affects an unsaved draft only. A failed save preserves entries and reconciles the same submission key.

Manual source is MANUAL even when AI helps interpret free text. Assignment source is automatic policy or actual human selection independently; intake mode does not determine assignment provenance.

```mermaid
sequenceDiagram
    autonumber
    actor Desk as Authorized desk staff
    participant UI as Manual request form
    participant Draft as Shared draft API and validator
    participant DB as Database
    participant Dispatch as Assignment and runner workflow
    Desk->>UI: Enter issue, service, known location and quantity
    Desk->>UI: Apply known fields or analyze request
    UI->>Draft: Form facts, source evidence and expected revision
    Draft-->>UI: Current validated draft and actual missing field
    opt Required facts are missing or conflicting
        UI-->>Desk: Show one short required question
        Desk->>UI: Supply or correct the fact
        UI->>Draft: Validate answer on the current task and revision
    end
    Draft-->>UI: Complete current summary
    Desk->>UI: Review and explicitly confirm
    UI->>Draft: Confirm exact revision with stable submission key
    Draft->>DB: Commit tasks, audit and dispatch intent atomically
    DB-->>Draft: Saved reference and actual state
    Draft-->>UI: Saved result
    DB->>Dispatch: Eligible assignment, acknowledgement and work
    Dispatch-->>UI: Actual task owner and lifecycle events
```

## F2. Typed QR request and spoken clarification

General Desk exception (9 Dec): a hospital-scoped reception/shared QR does not supply the delivery room. Collect missing item/count first, then match an active registered location; ambiguous names require ward/building, unknown names remain unresolved. Read/show the actual request and full room context, allow corrections and require explicit confirmation of the current revision before save, including Call. Fixed-room QR behavior remains unchanged. Evidence (general-desk-2026-12-09.md).

```mermaid
sequenceDiagram
    autonumber
    actor Caller
    participant UI as Browser page
    participant API as Draft API
    participant AI as Text extraction model
    participant Rules as Server validator
    participant TTS as Configured or available browser speech
    participant DB as Database
    Caller->>UI: Type need towls pls and select Submit request
    UI->>API: Text, QR session, language and source revision
    API->>AI: Extract candidate facts using known catalog
    AI-->>API: Linen request, towel item, quantity unresolved
    API->>Rules: Validate facts and trusted QR Room 203
    Rules-->>UI: Missing quantity; question ID and draft revision
    UI-->>Caller: Display How many towels?
    UI->>TTS: Speak the same visible question if sound enabled
    TTS-->>Caller: How many towels?
    Caller->>UI: Type 2 and save answer
    UI->>API: Answer for active task and quantity path, expected revision
    API->>Rules: Validate positive quantity and recompute required fields
    alt Another required field is missing
        Rules-->>UI: Return the next exact field and question
        UI-->>Caller: Show question and keep typed answer available
        UI->>TTS: Speak question when a suitable voice is available
    else All compulsory fields resolved
        Rules-->>UI: Required facts complete; two towels for Room 203
        UI->>API: Auto-confirm exact current revision and commit with stable submission key
        API->>DB: Atomic tickets, events and delivery intent
        DB-->>API: Saved reference
        API-->>UI: Request saved and initial queue state
        UI-->>Caller: Show saved reference and tracking
    end
```

Configured Sarvam speech uses server-owned credentials; native browser synthesis is a separate capability-limited fallback. Extraction errors preserve the text. Unsupported/muted speech preserves the visible question; it does not block typed clarification.

For catalog-supported discrete linen/equipment deliveries, the structured item JSON carries the canonical catalog count unit (`piece` in the current synthetic catalog), with `INFERRED_DEFAULT` provenance when omitted by extraction. This does not fill or infer quantity: an absent quantity remains the only delivery clarification. An unsupported non-count unit is held for desk review instead of prompting the caller to choose an internal unit.

## F3. Recorded message: stop, caller review, submission and desk replay

```mermaid
sequenceDiagram
    autonumber
    actor Caller
    participant UI as Browser capture controller
    participant SR as Browser speech recognition
    participant MR as Microphone recorder
    participant API as Draft and media APIs
    participant AI as Extraction and validation
    participant Store as Private media storage
    participant TTS as Configured or available browser speech
    actor Desk as Authorized desk staff
    UI-->>Caller: Show inline recording notice and voice actions
    Caller->>UI: Select Record
    UI-->>Caller: Request microphone permission if needed
    Caller->>UI: Allow microphone access
    UI->>SR: Start recognition for selected language
    UI->>MR: Start caller audio capture
    Caller->>SR: Speak Bring towels to my room
    Caller->>MR: Same caller speech is recorded
    SR-->>UI: Provisional text, then final recognized text
    UI-->>Caller: Display live transcript and recording indicator
    alt Caller selects Stop recording
        Caller->>UI: Select Stop recording
    else No recognition for 10 seconds
        SR-->>UI: No-recognition timeout
        UI-->>Caller: Explain automatic stop after 10 seconds
    end
    UI->>SR: Stop and finalize recognition
    UI->>MR: Stop, finalize media and release microphone
    MR-->>UI: Recorded blob and local playback preview
    UI->>API: Upload recording with draft/session association
    API->>Store: Store audio and recording metadata
    Store-->>API: Durable media ID or upload failure
    API-->>UI: Saved recording state or Retry upload
    UI-->>Caller: Show Play recording, editable text and Submit request
    Caller->>UI: Select Play recording
    UI->>MR: Play recorded audio
    MR-->>Caller: Replay caller's recording before submission
    alt Recognition returned text
        UI-->>Caller: Prefill editable text with recognized request
        opt Caller corrects the transcript
            Caller->>UI: Edit words, item, room or quantity
        end
    else No transcript was recognized
        UI-->>Caller: Keep playback; invite manual text entry
        Caller->>UI: Type request text
    end
    Caller->>UI: Select Submit request
    UI->>API: Send current text for extraction and validation
    API->>AI: Extract and validate using trusted QR context
    AI-->>UI: Missing quantity and active question
    UI-->>Caller: Display How many towels?
    UI->>TTS: Speak How many towels?
    Caller->>UI: Type 2 or record an answer for this field
    UI->>API: Validate active answer on the same draft
    API-->>UI: Required facts complete
    UI->>API: Auto-confirm exact current revision, commit request and associate saved recording
    API-->>UI: Saved ticket and tracking reference
    Desk->>API: Open request recording under staff authorization
    API->>Store: Authorize scoped media playback
    Store-->>Desk: Original caller audio
    API-->>Desk: Original and corrected transcript plus audit history
```

The two microphone consumers shown above are conceptual responsibilities, not a claim that every browser supports simultaneous independent capture reliably. Their interaction must be verified on the supported browsers. A recording upload retry must not create a new ticket. If STT fails, retained audio can still support typed/manual recovery and desk review. The caller's **Submit request** starts extraction; after actual required fields are resolved, the current revision is saved automatically and tracking replaces the composer. There is no second confirmation step.

## F4. Conversational Call AI

```mermaid
sequenceDiagram
    autonumber
    actor Caller
    participant UI as Call interface
    participant C as Dialogue controller
    participant TTS as Browser TTS
    participant STT as Browser STT
    participant Draft as Shared draft API and validator
    participant DB as Database
    Caller->>UI: Select Call AI and allow microphone
    UI->>C: Start call tied to QR session and language
    C->>TTS: Hello, I am the AI Desk Assistant. How may I help you?
    TTS-->>Caller: Speak greeting
    TTS-->>C: Speaking ended
    C->>STT: Start listening for this turn
    Caller->>STT: I need a towel
    STT-->>C: Final transcript for caller turn 1
    C->>Draft: Extract initial request and validate
    Draft-->>C: Towel task; active required field is quantity
    C->>STT: Stop recognition while assistant speaks
    C->>TTS: Certainly. How many towels?
    TTS-->>Caller: Speak the same question displayed in call transcript
    TTS-->>C: Speaking ended
    C->>STT: Listen for quantity answer, retaining target and revision
    Caller->>STT: Two
    STT-->>C: Final transcript for caller turn 2
    C->>Draft: Validate quantity 2 against the active field
    alt Room is unresolved in an authorized intake flow
        Draft-->>C: Need delivery location
        C->>TTS: Which room should these be delivered to?
        TTS-->>Caller: Speak location question
        Caller->>STT: Room 203, after listening resumes
        STT-->>C: Final room answer
        C->>Draft: Resolve and validate Room 203
    else QR already binds Room 203
        Draft-->>C: Keep verified Room 203; no room question
    end
    Draft-->>C: Required facts complete on current revision
    C-->>Caller: Continue listening; End call when ready to send
    Caller->>UI: End call
    UI->>C: Finish last speech turn and caller recording
    C->>Draft: Confirm exact ready revision and commit idempotently from End call intent
    Draft->>DB: Save ticket, events and dispatch intent
    DB-->>Draft: Saved result
    Draft-->>C: Request reference and actual initial status
    C->>TTS: Your request has been sent to the desk. Track its progress here.
    UI-->>Caller: Show tracking after call ends and save succeeds
```

Every assistant message is also visible. Spoken answers update the active field automatically after validation in the target call design; the caller should not need to tap Use as answer and Save answer on every turn. The Call controller applies recognized answers automatically to the current field. Record and typed recovery reuse the same input and Submit; conversation history is secondary. Speech routing is selected from actual browser/configured capabilities, without caller provider selectors.

The room example has two branches deliberately. An actual Room 203 QR should prevent a redundant room question. A caller saying Room 203 while the QR binds Room 204 is a conflict, not a successful automatic location update.

## 5. Call state and interruption flow

```mermaid
stateDiagram-v2
    [*] --> Ready
    Ready --> Connecting: Start call
    Connecting --> Speaking: Permission and session ready
    Speaking --> Listening: Assistant utterance ended
    Listening --> Understanding: Two seconds quiet after speech
    Understanding --> Speaking: Missing field or invalid answer
    Listening --> Understanding: Correction or new field answer
    Understanding --> Listening: Facts complete; keep listening until End call
    Listening --> Finishing: End call; flush final words
    Speaking --> Finishing: End call; stop playback
    Understanding --> Finishing: End call; wait for current turn
    Finishing --> Submitting: End intent, complete facts and finalized audio
    Finishing --> TypedDraft: Required detail still missing or recovery
    Submitting --> Tracking: Backend confirms save
    Submitting --> CheckSavedResult: Connection outcome uncertain
    CheckSavedResult --> Tracking: Same submission key finds saved result
    CheckSavedResult --> Submitting: Safe same-key retry
    Listening --> Recovery: Permission, network or recognition failure
    Speaking --> Recovery: Voice playback unavailable
    Recovery --> Listening: Retry supported speech path
    Recovery --> TypedDraft: Continue by typing
    Ready --> Ended: Cancel
    Tracking --> Ended: End call after saved request
    Ended --> [*]
```

End call finishes the active speech turn before releasing the microphone, captures its final words and finalizes the recording. The shared save gate waits for End call intent and complete required facts. Missing details stay in the same draft with text/record/call recovery. Use text and cancellation preserve content without granting Call save intent; obsolete late results cannot restart the call or duplicate a request.

## 6. Dispatch AI and staff fulfilment

```mermaid
sequenceDiagram
    autonumber
    participant Commit as Request commit
    participant DB as Database and outbox
    participant Dispatch as Assignment policy
    participant Roster as Current roster and workloads
    participant Worker as Notification delivery worker
    actor Staff
    participant Track as Caller tracking
    Commit->>DB: Save confirmed service tasks and dispatch intent
    Dispatch->>DB: Read queued task and version
    Dispatch->>Roster: Read site, persisted route skills, shift, availability and workload
    Roster-->>Dispatch: Eligible and excluded candidates with current workloads
    alt No eligible candidate
        Dispatch->>DB: Retain unassigned task and supervisor exception
        DB-->>Track: Awaiting eligible staff
    else Eligible candidates exist
        Dispatch->>Dispatch: Rank normalized load, travel, due risk and fairness
        Dispatch->>DB: Atomically recheck eligibility and load; reserve queued owner
        alt Concurrent assignment changed state or load
            DB-->>Dispatch: Conflict, reload and rerank
        else Assignment saved
            DB-->>Track: Assigned with actual owner and timestamp
            Worker->>DB: Claim pending assignment event
            Worker-->>Staff: In-app assignment with task and assignment version
            Staff-->>Worker: Client delivery receipt when supported
            Worker->>DB: Record delivery separately from acknowledgement
            Staff->>DB: Acknowledge current assignment
            DB-->>Track: Staff accepted
            Staff->>DB: Start work or mark en route when applicable
            DB-->>Track: In progress
            Staff->>DB: Deliver or resolve with outcome
            Staff->>DB: Complete task under required policy
            DB-->>Track: Completed with timestamp and allowed outcome
            DB-->>Roster: Update workload and next queued task
        end
    end
```

A worker retries undelivered events without creating another assignment. If a staff member declines or fails to acknowledge by the configured deadline, queue supervisor action or reassign with a new assignment version and an old-owner stand-down event. One compound request can have multiple department tasks, each with its own owner and progress.

## 7. Recording archive and the two-sided audio choice

```mermaid
flowchart TD
    Session[Voice note or Call AI session] --> Mic[Actual caller microphone audio]
    Mic --> Upload[Upload caller audio and retain media metadata]
    Session --> Turns[Store caller and assistant text with timestamps]
    Session --> VoiceChoice{Assistant speech source}
    VoiceChoice -->|Native browser speech synthesis| Native[Speak on caller device]
    Native --> TextArchive[Exact assistant text and voice metadata]
    TextArchive --> Limited[Caller audio plus full textual conversation]
    Upload --> Limited
    Turns --> Limited
    Limited --> Limitation[Does not equal exact two-sided call audio]
    VoiceChoice -->|TTS returning audio stream or files| AssistantAudio[Persist actual assistant audio segments]
    AssistantAudio --> Timeline[Align caller and assistant audio by turn timestamps]
    Upload --> Timeline
    Turns --> Timeline
    Timeline --> Archive[Separate tracks or mixed full-call archive]
    Archive --> Desk[Authorized desk playback and transcript review]
    Limited --> Desk
```

Saving assistant text and generating speech again later must be labelled reconstruction. Recording speaker output acoustically through the mic is unreliable, particularly with headphones, and is not the proposed two-sided archive architecture.

## 8. Required recovery messages

| Situation | Visible and spoken response where speech is available | State effect |
|---|---|---|
| Item/service unknown | "What would you like help with?" | Keep no invented task; ask for request detail. |
| Quantity missing | "How many towels?" | Target only that item's quantity. The active catalog supplies the canonical count unit (`piece` in the current synthetic catalog); never default the quantity. |
| Location missing | "Which room or hospital area is this for?" | Keep the location unresolved until validated. |
| Location conflict | "This QR is for Room 204, but you said Room 203. Please review the location." | Preserve both facts; apply the documented conflict policy. |
| Silence/unrecognized speech | "I didn't catch that. Please try again or type your answer." | Keep the active field and existing draft. |
| Microphone unavailable | "Microphone access is unavailable. You can type your request." | Stop media capture and retain text recovery. |
| Sound unavailable | Visible question plus Play/Repeat when usable | Do not hide the question or invent playback success. |
| Audio upload failed | "Your recording has not been saved. Retry the upload or continue using the transcript." | Show the independent media state. |
| Commit outcome uncertain | "We are checking whether your request was saved." | Reconcile the same submission key; do not create a fresh duplicate. |
| No staff available | "Your request is saved and awaiting assignment." | Supervisor queue; no invented delivery promise. |
| Multiple tasks partly complete | "Towel delivery is complete. AC repair is still in progress." | Reflect child-task facts and parent aggregate accurately. |

These messages are product templates for later localized review. They are not approved hospital emergency wording and do not implement a medical triage or urgent-help policy.

## 9. Clean shared composer and CTA state contract

All three caller modes share one readable conversation/composer area; do not add separate competing result text boxes or technical JSON controls for the caller. The text-entry portion remains editable when the state permits; assistant messages/previous turns are read-only conversation content with speaker identity. Do not overwrite the user's draft to display an assistant question.

| State | Primary | Secondary | Tertiary / unavailable rules |
|---|---|---|---|
| Empty, valid QR | Text is ready to enter | Record a message; Call desk assistant | Submit visible but disabled until usable text; language and sound quiet controls |
| Has usable unsent text | Submit request (analyze a draft) | Record/Call if capture idle; preserve edits on switch | Clear text is a quiet icon; recording cancel/discard is a direct explicit action |
| Extracting/answer saving | Progress indicator | Cancel only if operation can be safely cancelled | Duplicate mutation disabled; text preserved on error |
| Missing detail | Same Submit button sends the answer in the same textarea | Record an answer or use Call when supported | One question; original request retained; no confirm while blocked |
| Record capturing | Stop recording | Cancel recording | Disable Call/Submit/second Record; live text is provisional |
| Record review | Submit request when transcript usable | Play/Pause; Record again | Edit transcript; upload Retry only on failure; no fake persisted-audio badge |
| Call speaking/listening/understanding | End call remains obvious | Use text instead | Repeat/mute/retry only when applicable; no competing microphone owner |
| Caller facts complete | Room-bound Submit or fixed-room End releases save; General Desk explicitly confirms current recap | Correct/review latest facts before commit | Desk manual review remains; failed save uses same-key recovery |
| Save uncertain | Check saved result | Same-key safe retry after reconciliation | No fresh request key or success claim |
| Saved | Track request | New request | Actual reference and state; composer no longer dominates |

This state table supersedes earlier caller Analyze/Save/Review wording; General Desk is the explicit room-confirmation exception. The caller's initial Submit, Record Submit or Call request provides intent; after required facts validate, the shared backend performs exact-revision confirmation and idempotent commit. Desk manual intake keeps a visible review/confirm gate; General Desk explicitly confirms its registered-room recap in chat/Call. The caller is otherwise asked only when a real fact is missing or conflicts; QR context normally supplies the room. No unit questionnaire is shown for known countable items.

## 10. Evidence and release meaning

Follow CASES for four-flow and failure-state acceptance. F1/F2 have historical browser PASS; F3/F4 have bounded synthetic original-audio/provider/browser evidence; physical microphone, native-language quality and human audibility remain unaccepted. One source of final text does not bypass the shared validator, exact-revision commit, assignment or runner lifecycle. Staff manual intake and General Desk retain explicit current-revision confirmation; room-bound callers have no redundant final gate. Keep transcript-only, audio, provider, locale and device evidence separate.

## Phase and session status

### Old-to-current phase mapping

| Current phase | Earlier plan coverage | Current gate |
|---|---|---|
| W1 | Accepted P1/P2 foundations; typed intake P3.S03; P4.S01–S04; selected P5 card/role work | Shared manual/typed/General Desk, scoped administration and persisted routing delivered; broader semantic/coverage/exception and owner acceptance pending |
| W2 | P3 Record capture/media work and P5 recording review | WAV capture, server speech review, private upload/replay and chat/library flows delivered with bounded synthetic evidence; physical/native/audible acceptance pending |
| W3 | P3 Call dialogue/provider path plus exact two-sided archive requirement | Selected Sarvam speech/extraction, original archives, stable retries and End/room-confirm gates delivered; real-device conversation/audibility acceptance pending |
| W4 | Remaining P5 tickets, metrics, policy, permissions, languages and visual acceptance | Current operations/media/navigation/catalog and approved static dictionaries delivered; native/hospital-policy/full role acceptance pending |
| W5 | Former P6.S01–S03, limited to local synthetic hardening and handover | Canonical original-volume startup, privacy/recovery and documentation handoff delivered; physical rehearsal, owner acceptance and separately authorized pilot pending |

### Phase gate table

| Phase | Status | Implementation | Automated tests | Browser/audio checks | Owner UAT |
|---|---|---|---|---|---|
| W1 | PARTIAL | Shared intake, scoped staffing and persisted team/skill routing implemented; General Desk, catalog vocabulary/item repairs and balanced ownership queues delivered. Wider exception/coverage/semantic acceptance remains | Dated scoped PASS results linked in session rows; no new application tests on 17 Dec | PARTIAL: provider, mocked/live browser and physical/native evidence distinguished below | PENDING |
| W2 | PARTIAL | Record PCM/native capture, review/upload/recovery/private replay, caller library/photos and separate clarification bubbles implemented; physical/native/audible acceptance remains | Dated scoped PASS results linked in session rows; no new application tests on 17 Dec | PARTIAL: provider, mocked/live browser and physical/native evidence distinguished below | PENDING |
| W3 | PARTIAL | Configured Sarvam STT/TTS, turn/context/retry orchestration, End/General Desk confirmation gates and original archive implemented; physical conversation/audibility acceptance remains | Dated scoped PASS results linked in session rows; no new application tests on 17 Dec | PARTIAL: provider, mocked/live browser and physical/native evidence distinguished below | PENDING |
| W4 | PARTIAL | Current staff Overview/Activity/navigation/catalog/routing/policy controls and approved static caller dictionaries implemented; native wording, hospital policy and wider acceptance remain | Dated scoped PASS results linked in session rows; no new application tests on 17 Dec | PARTIAL: provider, mocked/live browser and physical/native evidence distinguished below | PENDING |
| W5 | PARTIAL | Local runtime/source guards, original volume preservation, scoped media and reconciled handoff implemented; physical pilot/deployment/final acceptance remain separate | Dated scoped PASS results linked in session rows; no new application tests on 17 Dec | PARTIAL: provider, mocked/live browser and physical/native evidence distinguished below | PENDING |

### Session table

PASS in the automated column means the recorded checks passed for their stated scope. Browser/audio and owner UAT are separate. Historical tests do not automatically pass changed requirements.

| Session | Session status | Implementation | Automated tests | Browser/audio | Owner UAT | Evidence |
|---|---|---|---|---|---|---|
| W1.S01 | PARTIAL | Shared fact/evidence/quantity validation, General Desk room confirmation, semantic catalog repairs and isolated new-reply chat presentation delivered; broader semantic/native review remains | 9 Dec production Go/private PostgreSQL and frontend40 suites/243 tests; 15 Dec focused2 suites/31 tests PASS within their recorded scope | 9 Dec real General Desk extraction/correction/save/readback; 15 Dec mocked Chrome390/1440 message checks PASS; physical/owner pending | PENDING | Latest evidence (general-desk-2026-12-09.md); Related evidence (clarification-chat-text-2026-12-15.md) |
| W1.S02 | PARTIAL | Scoped catalog/teams/profiles, General Desk QR, service words and persisted team/skill Edit routing delivered; remaining coverage/native review pending | 9 Dec production Go,2 private PostgreSQL routing/queue tests and3 frontend suites/6 tests PASS | 9 Dec real Settings routing/role/version/runner-feed and Chrome320/390/768/1440 PASS; broader coverage/owner pending | PENDING | Latest evidence (service-routing-settings-2026-12-09.md); Related evidence (catalog-request-words-2026-12-09.md) |
| W1.S03 | PARTIAL | Busy eligible ownership queues, one in-progress task, atomic Start acknowledgement and persisted team/skill eligibility delivered; exception/owner acceptance pending | 5 Dec queue/lifecycle private PostgreSQL and frontend156 tests; 9 Dec routing/queue regressions PASS | 5 Dec live queue reads/UI and mocked runner transitions; 9 Dec six real assignments/source audits, no fulfilment. Physical/owner pending | PENDING | Latest evidence (work-queue-and-staff-flow-2026-12-05.md); Related evidence (service-routing-settings-2026-12-09.md) |
| W1.S04 | PARTIAL | Manual/typed shared flow, current-revision confirmation, General Desk registered-room flow and inline recap delivered; full-case acceptance remains partial | 9 Dec production Go/private PostgreSQL, frontend243 tests; inline-confirm focused4 suites/49 tests PASS | 9 Dec synthetic General Desk #1047 saved/assigned with scoped staff readbacks; four-width mocked confirmation timing PASS; owner/physical pending | PENDING | Latest evidence (general-desk-2026-12-09.md); Related evidence (general-desk-inline-confirm-2026-12-09.md) |
| W2.S01 | PARTIAL | Direct PCM WAV/native fallback, actual final-event wait, activity-based stop, Sarvam post-Stop transcript and caller-edit preservation delivered | 6 Dec frontend38 suites/184 tests and production Go PASS; capture/review regressions in dated evidence | 6 Dec actual Chrome synthetic microphone WAV upload201/Saaras200/replay PASS; no physical mic/native speech/audibility acceptance | PENDING | Latest evidence (record-wav-capture-2026-12-06.md); Related evidence (sarvam-indic-switch-2026-12-06.md) |
| W2.S02 | PARTIAL | Private original recording association/replay, independent upload recovery and shared scoped Media & context delivered | 5 Dec frontend162 tests/production Go plus private scope/media checks PASS within evidence | 5 Dec actual desk/assigned-runner390/1440 original-media/hash/scope checks PASS; physical audibility/owner pending | PENDING | Latest evidence (media-context-2026-12-05.md); Related evidence (recording-recovery-2026-12-03.md) |
| W2.S03 | PARTIAL | Record-to-shared request pipeline, request library/total badge and separate generic clarification reply bubbles delivered; broader audio/device acceptance pending | 15 Dec focused2 suites/31 tests and canonical production frontend/Go build PASS; no new provider call | 15 Dec mocked Chrome390/1440 exact bubbles/empty composer/no overflow PASS; prior real synthetic Record flow remains dated; owner/physical pending | PENDING | Latest evidence (clarification-chat-text-2026-12-15.md); Related evidence (three-route-e2e-2026-12-03.md) |
| W3.S01 | PARTIAL | Configured service-preferred STT, PCM turn capture/native recovery, context/interruption guards and explicit End/General Desk gates delivered | 6 Dec frontend184 tests/Go and synthetic hi/ta/ml provider round trips PASS; no physical quality claim | 6 Dec mocked service-primary Call390/1440 plus actual synthetic Record/Saaras checks PASS; physical conversation pending | PENDING | Latest evidence (sarvam-indic-switch-2026-12-06.md); Related evidence (call-conversation-state-2026-12-06.md) |
| W3.S02 | PARTIAL | Original caller/assistant segment archive, manifest/retries/playback markers and selected Bulbul adapter delivered; native archive LIMITED | Original-byte/hash/scope integration and archive/end-path regression PASS as dated; no fresh provider/audio tests 17 Dec | 3 Dec synthetic two-sided archive/playback and 6 Dec selected-provider round trips recorded; human audibility/device/owner pending | PENDING | Latest evidence (three-route-e2e-2026-12-03.md); Related evidence (sarvam-indic-switch-2026-12-06.md) |
| W3.S03 | PARTIAL | Accepted-answer context, stable explicit retry, correction/confirmation and saved-only speech delivered; real native/physical conversation acceptance pending | 6 Dec frontend182/184 tests as dated; 9 Dec inline-confirm focused49 tests and final Call31 checks PASS | 6 Dec mocked390/1440 Call memory/retry/End and 9 Dec mocked confirmation timing PASS; bounded real context/provider checks recorded separately | PENDING | Latest evidence (call-conversation-state-2026-12-06.md); Related evidence (general-desk-inline-confirm-2026-12-09.md) |
| W4.S01 | PARTIAL | Overview/Activity, structured count/short request number, shared media, actual task team/person and runner queue presentation delivered | 5 Dec focused/full frontend and production Go/private PostgreSQL checks PASS as dated; no new application test 17 Dec | 5 Dec actual all-role390/1440 detail/media/numbered request checks PASS; broader metrics/policy/owner acceptance pending | PENDING | Latest evidence (staff-detail-simplification-2026-12-05.md); Related evidence (request-views-and-numbers-2026-12-05.md) |
| W4.S02 | PARTIAL | Scoped policy/session controls, catalog words and versioned persisted routing delivered; actual hospital recording/help/SLA decisions pending | 9 Dec Go/private PostgreSQL/frontend3 suites/6 tests routing PASS; earlier policy/permission checks retain dated scope | 9 Dec actual Settings/role/version/four-width routing checks and six audited assignments PASS; no physical fulfilment or policy approval inferred | PENDING | Latest evidence (service-routing-settings-2026-12-09.md); Related evidence (caller-session-policy-2026-12-05.md) |
| W4.S03 | PARTIAL | Automatic/manual reply language and approved 493-string static dictionaries for 24 non-English choices delivered; native wording/quality thresholds pending | 8 Dec frontend40 suites/239 tests,48 translation contracts and approved-source/placeholder/numeric checks PASS | 8 Dec52 Chrome input/layout and12 mocked Tamil/Malayalam text/Record/Call checks PASS; remaining audio fixtures/Auto-ID/native/device limits explicit | PENDING | Latest evidence (caller-translations-2026-12-08.md); Related evidence (language-intake-2026-12-07.md) |
| W4.S04 | PARTIAL | Shared responsive shell/sidebar, grouped request/catalog views, media and dated design archive delivered; broader accessibility/device/owner acceptance pending | 1 Nov staff viewport/dialog regression and later focused UI builds/tests PASS within respective evidence | 8 Dec152 states/733 PNGs/100-page rendered PDF (118 live/34 mocked); 9 Dec catalog/routing4-width checks PASS. Later changes supersede affected archive images | PENDING | Latest evidence (design-system-archive-2026-12-08.md); Related evidence (service-catalog-table-2026-12-09.md) |
| W5.S01 | PARTIAL | Source/runtime guards, original 15432 volume/single-writer protection, scoped media/privacy/recovery and additive migrations through 024 delivered | Dated production/source/fixture/private-DB checks PASS; 17 Dec protected source and 6 fixture hashes unchanged | 15 Dec runtime/database readiness verified; 17 Dec read-only canonical status CURRENT. Hospital retention/device/pilot acceptance remains pending | PENDING | Latest evidence (local-startup-recovery-2026-10-31.md); Related evidence (documentation-reconciliation-2026-12-17.md) |
| W5.S02 | PARTIAL | Device-neutral local implementation available; actual Android/iOS/noisy-hospital/network/background rehearsal requires real devices and approved scope | Desktop/component/provider fixtures are bounded evidence, not physical-device acceptance | NOT RUN for full physical-device/pilot matrix; native review, human audibility and owner UAT PENDING | PENDING | Latest evidence (W5-device-rehearsal-2026-10-26.md); Related evidence (caller-translations-2026-12-08.md) |
| W5.S03 | PARTIAL | 17 Dec active-documentation reconciliation and exact handoff; final product acceptance remains separate | 17 Dec active links,17 sessions, 51 cases, 6 fixtures and 84 migration references checked; 240 protected source/fixture files unchanged | 17 Dec read-only runtime CURRENT PID8068/build373b2776daff1f699653; no restart/new provider/browser/audio checks; owner UAT unchanged | PENDING | Latest evidence (documentation-reconciliation-2026-12-17.md); Related evidence (clarification-chat-text-2026-12-15.md) |
