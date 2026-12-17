# Rebuild sequence and release gates

Start from this documentation root. Each milestone includes a functioning vertical surface, new code and a dated evidence entry. Order is a clean-room delivery choice for the event schedule. The predecessor's phase history explains how behavior developed.

| Gate | Build next | Evidence to capture |
|---|---|---|
| M0 Foundation | Fresh local repo and tooling, isolated PostgreSQL/Compose, migrations, stable synthetic seed, same-origin Go and React SPA, /healthz and /demo. Server config and no credentials in Git. | Fresh-db apply and re-apply, runtime smoke, SPA deep link, no prior filesystem or database dependency. |
| M1 Trust and two request paths | Staff login + guarded synthetic access, signed/revocable QR, caller scope renewal, manual and fixed-room typed revisioned draft/commit. Seed a room, towel, valid roster. Connect desk and runner lifecycle. | Real local manual and caller requests, missing-count correction, stale confirm, one stable retry, same-site runner receipt/start/resolve, cross-scope denials. |
| M2 Reception and operations | General Desk recap and confirmation, compound split, persisted routing/editor, queue concurrency, scoped bell, request views/dashboard, notes/corrections/reassignment. | Real synthetic General Desk Room 203 → 204 correction, queued busy runners, partial aggregate and timeline, routing update, one unassigned notification interval. |
| M3 Original Record and photo | Capture/review/idle-stop, private upload/transcode and original replay, attachment/caption, real metadata and retention boundaries. | Controlled source bytes, saved/reloaded replay, upload/stateless STT failure/recovery, deny cross-session media, camera permission fallback. |
| M4 Browser Call | Capability and policy notice, cancellable two-second turns, fallback, End/confirmation gates, original speaker archive, saved recap and history. | Fixed room End and General Desk explicit confirm, both-speaker originals with content evidence where configured, partial archive and retry states. |
| M5 Visual and policy parity | All-role responsive polish, copy, i18n, policy and SLA controls, demo walkthrough. | Phone/tablet/desktop screenshots, locale test per layer, policy scope/cleanup preview checks, role evidence and authentic Nexus contribution log. |
| M6 Demo handoff | Run the stack, exercise one end-to-end presentation, document limitations and actual known differences. | New build ID, local URL, test results, pending owner/native/device acceptance, meaningful Nexus usage proof and timestamped demo version. |

For a time-limited milestone, keep the working happy path and truthful blocked states. Record each unimplemented surface and do not label earlier screenshots as this build's results. An implementation that looks complete but commits duplicates, leaks media or fakes state fails the corresponding gate. The [test plan](TEST-PLAN.md) describes independent checks for each gate.
