# Verification and owner UAT

Use the [51 case matrix](ACCEPTANCE-MATRIX.md) and [JSON scenarios](../fixtures/acceptance-cases.json) as acceptance input. Prior PASS results measure a dated prototype path. Each rebuild check starts NOT RUN. Store new evidence in a new build log with date, build, case, browser/device, input, expected/observed output, provider mode and artifact location.

| Suite | Reproduce and assert |
|---|---|
| Auth and login | Local demo disabled by default outside the guarded profile. Valid/invalid role login, no caller-to-staff access, stale token/logout, two-site denial, reset/login race, selected runner remains selected after refresh, role switch clears stale bell/requests, QR expiry/revoke and cross-QR isolation. |
| Candidate and validation | Structured output shape, JSON-safe source evidence, conflicting room, count scalar/native digits/words, unknown service, ambiguous input, negation, duplicate candidate items, mapped versus unmapped services, separate water delivery/spill, no count asked for AC repair, no inferred stock depletion count. |
| Draft and commit | Stale amendment/review/confirmation failure, duplicate answer/revision retry, invalid commit with missing facts, compound parent + child links, concurrent/mismatched idempotency keys, uncertain HTTP outcome resolves original receipt, no duplicate write on retries. |
| F1 Manual | Login as Operator, enter Room 203 towel count 2, stage/confirm, view actual desk detail. Runner Start/Resolve, verify parent and task events after reload. Repeat with missing facts, correction and discard, AC repair and denial from Runner. |
| F2 Typed | Fixed room sparse towel and hurry, known unit, own-scope reads. General Desk room clarification, numeric/ambiguous/unknown room, corrected recap, exactly one save, one acknowledgement after persistence. Three generic replies yield three clean bubbles, preserved cumulative source and cleared composer. |
| F3 Record | Manual Stop, 10 seconds actual inactivity, long speech without premature stop, microphone denied, keep transcript edit during late STT, replay original, independent upload/transcribe retries, no commit on Cancel, authorized original hash matches after reload. |
| F4 Call | Greeting, two-second pause, interruption/late callback, capture final utterance on End, no fixed-room save beforehand, General Desk End without confirm preserves draft, spoken valid revision + durable receipt, one saved acknowledgement, text fallback, original caller/assistant ordering and LIMITED native archive. |
| Dispatch/runner | Concurrent busy queues with normalization and stable ordering, site/team/zone/skill/duty/presence/exclusion tests, head-only Start and one in-progress, read receipts separate, Hold/Resume/Unable reasons, version rejection, old owner loses actions after reassignment, repeat retries do not duplicate events. |
| Staff/operations | Pending approval ordering, no auto owner for unmapped route, team-first manual assign, persisted routing metadata, correct parent partial lifecycle, correction preserves originals, notification dedupe and access, focus clock/refresh, direct note errors preserve text, timing cohort/drill-down. |
| Privacy and SLA | Same-site scoped reads, authorized runner/photo/history, wrong session blocked, cleanup disabled and preview does not delete, legal hold protection, delete-pending retry, correct notification membership, cycle snapshots and all-on-hold pause/resume, unavailable recipient retries. |
| UI and language | Chrome at 320/390/768/834/1440, keyboard/focus/mobile drawer, drawer return and body-scroll lock, screen reader labels, local table scroll, RTL/native text, Auto and manual pinned language, question and TTS locale symmetry, no rewrite or mutation on language change. |

## Record evidence separately

1. **Automated logic:** capture actual unit, component and race/integration outcomes. Allocate a fresh private DB or separately isolated schema per integration suite. Never drop an existing demo volume/database. Keep email/SMS/push and external writes out of tests.
2. **Browser:** mark real browser with mock APIs separately from real browser with current API/provider. Verify UI and persisted outcomes where within scope, with width, backend and input recorded.
3. **Audio:** distinguish fixture WAV, injected browser audio, microphone permission test, actual human speech and audible original replay. File size/checksum or successful decode verifies bytes, not hearing.
4. **Owner UAT:** have the owner actually try each selected scenario and record notes/status independently. Native-speaker wording and physical Android/iOS capture, playback and network interruption remain separate.

## Demonstration script for the new build

Open /demo, show Admin generating a Room 203 or General Desk QR, then type one known synthetic request. Show one missing question, the actual receipt and the saved request in desk details. Switch to the actual assigned runner, Start, Resolve with a synthetic note, then refresh caller status. When authorized and working, add a short Record/Call example and state whether audio is exact or limited. Explain one specific Nexus-assisted implementation step with actual test proof. Report any stage you could not demonstrate.
