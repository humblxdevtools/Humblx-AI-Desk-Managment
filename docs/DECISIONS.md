# Current product decisions

Target baseline reconciled 17 December 2026. [Decision history](DECISION-HISTORY.md) and [dated checkpoints](CHECKPOINTS.md) preserve design provenance. Where earlier records differ, follow this page, the [PRD](PRD.md), and the focused behavioral spec.

| Area | Current decision |
|---|---|
| Product | Hospital-first, browser QR service desk. Use plain “request” language for the caller and operator. Use “task” for accountable runner work. |
| Source of truth | One server-owned request pipeline. Frontend keeps transient conversation and control state. The model proposes facts. Catalog/validation establish readiness. Dispatch selects owners after a durable save. |
| Save gates | Manual needs explicit current review. Fixed-room Type/Record needs Submit intent and a complete validated revision. Fixed-room Call waits for End and final-turn/audio readiness. General Desk needs explicit confirmation for its actual selected room and current recap. |
| Conversation | One blocking question at a time. Show the current reply once in its own bubble. Keep cumulative analysis context independently on generic reanalysis. Preserve accepted source text and never surface internal service-code uncertainty as ordinary caller copy. |
| Location | Room-bound QR is trusted. General Desk is a reception service point that starts without a delivery room. Resolve only active site rooms, allow corrections, and reject ambiguous/unknown room entries before confirmation. |
| Quantities | Catalog supplies known item identity and allowed units. Quantity requires explicit supported facts. Stock depletion or plural wording supplies no quantity. “Sabun” maps to SOAP, Gamchha is distinct from Towel, and requested bottles are distinct from spill cleanup. |
| Urgency | Routine when unclear. Accept clear urgency/safety evidence without requiring a reason. Open routine requests can go to Urgent once from their own session. The human urgent-help contact needs an approved hospital setting. |
| Generative services | Reference runtime selected Sarvam 105B Conversations, Saaras v4 and Bulbul v4 Flash. Keep structured parser/adapters and runtime availability testable. Nexus attribution is separate from the app's AI service. |
| Audio | Preserve exact caller bytes. Archive exact originally served assistant bytes when available. Native browser synthesis supports a limited caller-only archive with clear notice. Verify playback availability separately from human audibility. |
| Media | Private object ownership, checksum and authorized streaming for recordings and reference photos. Photos accompany a caption/request and stay outside model input. Caller owns their source, desk roles need site scope, and runners need valid work access. |
| Dispatch | Active persisted site team and skill drive admin metadata, automatic assignment and candidate views. Eligibility establishes possible owners. Score and reserve inside safe transactional boundaries. Busy eligible staff can queue. Unknown routes and genuine coverage gaps stay visible. |
| Runner lifecycle | Start atomically acknowledges and starts the head. Permit one active in-progress task per runner. Hold/unable/reassignment require valid state, reason and audit. Resolve tracks a real outcome. Parent status reflects all current child tasks. |
| Staff UI | Shared shell, sidebar/drawer and account bell. Request lists support cards/list/board. Details default to Overview and Activity. Shared Media & context, one true owner per task and secondary destructive actions. Settings shows department/service/item hierarchy and Edit routing. |
| Caller UI | Hospital-branded chat with a green action palette and warm chat canvas. Language/sound and verified entry in the header, actual total beside Your requests, one growing composer, inline microphone and floating Call. Confirmation for General Desk is in the chat. |
| Auth | Separate opaque staff/caller sessions and site policies. Guarded synthetic role chooser, ordinary staff credentials, no caller account. Password reset and logout revoke the correct scopes. Reads and polls do not extend caller inactivity. |
| Metrics | Show clocks, queue state, SLA and aggregation from persisted timestamps and cohorts. Version SLA policy and snapshot each cycle. In-app outbox only. Hospital-approved values remain open. |
| Language | English source and 24 static non-English choices. Automatic follows detected input, manual selection pins presentation. Verify recognition, extraction, speech output, translation and native review separately. |
| Readiness | All 51 prior owner UAT cases are pending. Physical microphone/audio, native locale wording, live hospital policy, deployment and real patient use require separate evidence and approval. |

The rebuild uses an isolated local environment and fresh identities. The retained historical #1009 towel quantity is explicitly unknown. Its hold is a scenario to recreate with synthetic facts if useful, without carrying predecessor request records over.
