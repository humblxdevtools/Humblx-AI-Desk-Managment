# User stories and page journeys

Each story states how to observe the outcome in a fresh synthetic build. The [acceptance matrix](ACCEPTANCE-MATRIX.md) retains the prior evidence boundary.

| ID | Persona and intent | Acceptance |
|---|---|---|
| US01 | Caller scans a room QR to ask for supplies without signing in. | Verified Room 203 appears once, “Please bring towels” asks quantity alone, “2” shows a separate bubble and saves one count-confirmed request after valid facts. |
| US02 | Reception caller uses General Desk without knowing a room QR. | Qty question, registered room question, current recap, optional correction and direct Confirm request. Invalid/ambiguous/non-site room cannot save. |
| US03 | Caller records a message instead of typing. | Direct mic request, visible capture activity, Stop/Cancel, original preview and editable transcript in the same composer. Save respects the selected room policy. Late STT does not replace edited text. |
| US04 | Caller has a two-way browser conversation with the AI assistant. | Capability and recording notice, start, greeting, listening, two-second pause, one clarification at a time, correction, final words and End behavior. Unsupported speech retains typed recovery. |
| US05 | Caller checks whether prior requests are active or completed. | Visible actual session total and scoped list. Child tasks show real status, queue position and permitted owner information. One completed child cannot imply parent delivery. |
| US06 | Caller flags a routine open request as urgent. | Mark urgent by View request details, pending/error recovery in the matching card, one saved audit and real desk in-app notice. Already urgent or terminal requests do not gain a duplicate effect. |
| US07 | Caller adds a private reference photo to a request. | Camera/file selection with preview, remove/retake or retry, caption required through normal draft flow. Same original byte hash in authorized staff preview. Image stays outside model input. |
| US08 | Caller selects a language or uses Automatic. | Picker follows confident input in Auto; manual pins the speech and visible reply locale. Switching rephrases the current prompt only. Counts, room, original source, IDs and current revision remain stable. |
| US09 | Operator signs in and creates a manual request while on the desk. | Real role/session check, manual form with location, selected or model-proposed service, one missing question, explicit review confirmation, durable request link and refresh persistence. |
| US10 | Operator searches the request queue and follows an alert. | Filter/search/cards/list/board show the same underlying facts. Bell and navigation unread badges share one scoped feed. Safe local link opens the exact task after the request loads. |
| US11 | Operator investigates a request that could not be assigned. | Approve first where required. See automatic attempt and actual exclusions. Team-first manual routing has eligible names only, version/reason guard and audit. |
| US12 | Runner sees their assigned work in priority order. | Start only on eligible head and no concurrent in-progress. Start atomically acknowledges. Capture completion note, Hold, Unable or Resolve with actual state and timestamps. |
| US13 | Supervisor manages exceptions, correction and reassignment. | Current task/site/version, required reason and before/after history. Record stand-down and new owner without double reservation. Original media/text survives correction. |
| US14 | Admin configures hospital rooms and generates a QR. | Locations active/scoped and versioned, reuse current QR behavior, revoke action audited, General Desk distinct. Fresh scanned sessions resolve the proper entry. |
| US15 | Admin edits a department service, item or routing mapping. | Stable department/request/item numbering through search, scoped edit/add, missing policy shown, Edit routing uses active team and valid skill. Dispatch consumes the persisted result. |
| US16 | Admin onboards and enables a runner. | New inactive/OFF_DUTY account/profile with no presence or coverage. Versioned team, shift, zone and skill configuration makes eligibility visible. Duplicate login transaction rolls back. |
| US17 | Policy reviewer sees trustworthy time and recording controls. | SLA cohorts/drill-downs, versioned rules, inspectable recording audit, held-object protection, disabled cleanup by default. No unsupported promise of emergency service. |
| US18 | Demo tester switches synthetic roles quickly. | Four role cards and actual runner identity/count. Direct role routes remain guarded. Switching or logout clears stale feedback and pending wrong-account reads. |

## Route-to-screen map

| Entry | Next screens and primary CTA |
|---|---|
| /demo | Role chooser → Admin Settings, desk Requests or runner My tasks. Select a Runner → Enter workspace. |
| /login | Login form → Sign in → permitted requested destination, or appropriate role home. Show actual failure and retain username. |
| /request | QR gate or hospital chat. Type → Send, Record → Stop → Submit, Call → End call. General Desk → Confirm request. Your requests opens session library. |
| /manual | Staff form → analyze or create preview → continue missing answer → confirm and view saved request. |
| /operator/tickets | Requests → filter/change view → open reference → Overview or Activity. Show contextual Approve, Assign, Change assigned person, Note or other allowed action. |
| /operator/dashboard | Overview → select cohort/attention metric → actual matching requests. |
| /runner | My tasks → active/next task → Start → work → Resolve/Hold/Unable. Notification opens the exact known assignment. |
| /admin | Settings → Locations & services, Assignment readiness, SLA, recording and caller-session policy controls. Open editors from the applicable record. |
| /demo/voice-lab | Guarded synthetic voice exercises and actual capability/fallback labels. Kept secondary to the four daily workflows. |
