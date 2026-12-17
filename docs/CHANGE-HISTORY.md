# Historical product changes

Prior-prototype history for context and disclosure. These entries do not authorize or attest to new work in this Buildathon workspace.

> LEDGER HISTORY. Dated events below retain their original scope and chronology. Current state is BOARD; the latest rebaseline is DOCS-REBASELINE-001 / D-053..D-055. Superseded earlier summaries are not current instructions.

# Append-only implementation and planning history

## FIX-QR-REUSE-001 - 26 October 2026 - reopen active QR links for caller testing

Added sessionStorage-backed link reuse per active QR binding, a View QR action in the active binding list, and clear recovery guidance for old bindings whose bearer URL cannot be derived from the server-side hash. Revoking a binding removes its same-tab cached link. Focused UI/storage tests, production build and browser issue-close-reopen-view-copy-open flow passed; the caller page bootstrapped with Room 203. One new synthetic QR was issued; no migration, backend API change or reseed. Full evidence: W1.S02 QR reuse (W1-S02-qr-link-reuse-2026-10-26.md).

Follow-up 26 October: user clarified that **Open QR Link** must be available on every location and active-binding row. Cached links open directly; uncached locations issue/open an additional QR without revoking old bindings. Added coverage for this path and tested Annex Floor 1 caller bootstrap plus per-binding revoke controls. Final focused tests: 2 suites / 5 tests PASS; build PASS. One synthetic Annex QR added; no existing binding revoked.

## 2026-10-25 - W1.S01 handoff cursor corrected

The FIX-EXTRACTION-001 evidence already records both manual and QR typed browser workflows passing through runner completion. Corrected BOARD and W1.S01 exact next action from “owner retries” to owner review of those existing results, followed by the remaining W1.S01 contract/UX matrix; rerun only if UAT finds a regression. No application code, test or runtime state changed.

## FIX-EXTRACTION-001 - 25 October 2026 - manual/caller extraction restored

Reproduced the original manual browser failure. The same Groq key/model failed with blocked outbound socket permissions in the restricted process environment and passed in a permitted execution context. Rebuilt/restarted only the verified demo backend there; keys/model/env/database/migrations/seed preserved. Added safe typed upstream/network/timeout/access/rate-limit diagnostics and API messages/log metadata.

Caller end-to-end testing then exposed a stale items[0].quantity model uncertainty that survived a valid answer and stranded confirmation. Clear only that exact uncertainty after positive validation; regressions preserve invalid-answer/unrelated-review blockers. Full Go/PostgreSQL checks passed before and after this repair; composer 6 tests passed. Browser manual HD-947E0576AE14 and QR text HD-FD913A554778 both confirmed, automatically assigned to Demo Linen A and acknowledged/started/resolved; staff and caller completion verified. Report: W1.S01 evidence (W1-S01-extraction-repair-2026-10-25.md). W1.S01/phase remain PARTIAL; no audio/language/pilot acceptance.

## PLAN-001 - 22 October 2026 - planning package created

Requested result: expanded standalone Markdown for every phase/session; persistent state outside chat; user approval after each phase.

Actual work: authored 7 phase plans, 28 session plans, shared UI inventory/rules, approval/decision/history ledgers, resume checklist and evidence convention. Added a root agent entry point and pointers from the PRD/legacy planning entry points. Full file list: FILE_INDEX.

Application changes: **none**. Implementation sessions: **none run**. Implementation approvals: **none granted**. No model calls, deployment, live migration, notifications or patient-data upload performed during this planning task.

Verification completed: 7 phase files, 28 session files and 45 execution Markdown files; 121 unique UI surface IDs and 381 named action IDs are indexed; 635 local Markdown links resolve across execution and updated entry points in the final recheck; every session includes detailed steps, acceptance and actual-work/handoff records. Every session remains NOT_STARTED, and P0 awaits approval. Exact results: planning validation (planning-validation.txt).

Next permitted action: user review of planning/P0 scope; then record explicit authorization before P0.S01 implementation.

## EXEC-006 - 22 October 2026 15:32 +05:30 - P1.S01 extraction contract complete

User approval `phase 1 go` was recorded as EXEC-P1-001; P0 is accepted. Added canonical candidate extraction types, a Gemini Interactions structured-output adapter with a configurable model, embedded schema, strict server-side structural/semantic/evidence/reference validation, and the `ExtractCandidate` service boundary. Removed the legacy prompt-only and deterministic template-parser fallback; provider absence/errors now surface explicitly. Updated existing no-provider dispatch/IVR tests to prohibit fabricated progression. No UI, migration, production provider call, ticket commit, patient data, notification or deployment occurred.

Validation: backend `go test ./...` PASS; offline httptest covers structured request, key header and `store:false`. `go vet ./...` remains blocked by the pre-existing unreachable PBX simulation code at `backend/main.go:643`. Full actual record: P1.S01 session, P1.S01 evidence (P1-S01-extraction-2026-10-22.txt). No Git root or pre-edit P1 baseline snapshot; rollback limitation is disclosed in D-012.

Next permitted action: read P1.S02 in full and execute its server-owned draft reducer using `DispatchService.ExtractCandidate`; keep ticket commit disabled.

## PLAN-002 - 22 October 2026 - source-of-truth reconciliation and validation

Added root `AGENTS.md` mandatory read/approval/progress instructions. Added current-plan pointers in root `README.md`, `docs/product/PRD.md`, `docs/archive/legacy-specs/docs/PHASE_EXECUTION_TRACKER_AND_SPEC.md`, `docs/archive/legacy-specs/docs/product-context.md`, `docs/archive/legacy-specs/docs/sitemap.md` and `docs/archive/legacy-specs/docs/route-map.md`. Old tracker content was preserved as historical. Clarified the PRD roadmap so P1 owns drafts, P2 durable commit, and P4 eligible assignment.

Executed the temporary planning validator: all structure, local-link, inventory-ID and initial-approval-state checks passed. No application tests were rerun because application source/configuration was unchanged. No phase, live migration, model evaluation, deployment or real notification was executed. Initial current session remains P0.S01 with execution authorization NOT GRANTED.

## Append an entry after every actual session, phase and interruption

## EXEC-001 - 22 October 2026 14:38 +05:30 - P0 authorization recorded

User statement: ÃƒÂ¢Ã¢â€šÂ¬Ã…â€œlets go phase 0 executeÃƒÂ¢Ã¢â€šÂ¬Ã‚Â. Recorded as EXEC-P0-001 in APPROVALS. Authorized all four P0 sessions in order; P0 result acceptance remains pending and P1 is not authorized. P0/P0.S01 marked IN_PROGRESS. Initial backend/main.go SHA-256 captured. Current workspace reports no Git root at project root/backend; no application edits have been made yet. Next: capture baseline Go tests/startup using an isolated cache and implement P0.S01.

## EXEC-002 - 22 October 2026 14:43 +05:30 - P0.S01 complete

Reproduced the Gin panic from duplicate reassign route registration. Extracted `newRouter` with injected DB/dispatch/telephony/IVR dependencies; removed the simple duplicate and kept the expected-version/reason-aware handler while accepting the older runner name/team/notes payload. Added `backend/router_test.go` for router construction, route uniqueness, unknown-route 404, optimistic conflict and successful legacy-compatible reassignment. `go test ./...` passes; `go run .` registers routes and enters serving state on `:0`; the process was stopped after startup verification. Full command/results/limitations: P0.S01 evidence (P0-S01-router-factory-2026-10-22.txt). Current cursor is P0.S02 under EXEC-P0-001.

## EXEC-003 - 22 October 2026 15:00 +05:30 - P0.S02 complete

Normal frontend mode now uses server results and surfaces request errors; local stores and deterministic client extraction require `REACT_APP_DEMO_MODE=true`. Added the three session-owned error/connection/unsaved surfaces. Backend starts with empty ticket/staff/team/RL stores, reports unknown extraction fields as unknown, requires an active on-duty roster owner, leaves manual tickets unassigned, blocks FULL_AUTO commits irrespective of `target_mode`, and disables legacy PBX/IVR commits. Gemini response arrays and extraction items are checked before indexing. `go test ./...`, `npm.cmd run build` and `go run .` all passed. Full report and limits: P0.S02 evidence (P0-S02-api-authority-2026-10-22.txt). D-009 records the implementation boundary. Current cursor is P0.S03 under EXEC-P0-001.

Required fields: event ID, actual timestamp with offset, phase/session and approval reference, problem/result, exact changed files, routes/APIs/UI IDs, migrations/configuration, tests with observed results, screenshots/log paths, decisions/deviations, unresolved issues and exact next allowed action. Include PARTIAL/BLOCKED work, not only successes. Corrections are new entries referencing prior events; do not rewrite history to hide a failed check.

## EXEC-004 - 22 October 2026 15:10 +05:30 - P0.S03 complete

Public caller/login routes now render without staff navigation. Added reference-derived visual tokens, shared visual primitives, accessible modal frame, unsaved-draft confirmation, mobile navigation focus/escape behavior and an honest account preview menu. Removed fake PIN submission and fixed identity/model/live-state claims from the shell. `npm.cmd run build` passed; browser checks confirmed public/staff shell separation, a visible backend parse error with preserved text, unsaved confirmation/keep-editing, and account menu. Limitations include no SPA browser-back guard and no mobile viewport capture. Full evidence: P0.S03 (P0-S03-shell-design-2026-10-22.txt). D-010 records the decisions. Current cursor is P0.S04 under EXEC-P0-001.

## EXEC-005 - 22 October 2026 15:12 +05:30 - P0.S04 complete; P0 awaiting review

Re-ran full Go tests and focused router/server-authority tests; both passed. Rebuilt the React app; passed. Started the backend with `PORT=0` and isolated GOCACHE; all routes registered and it listened successfully, then the process was stopped. Checked the existing browser UI for public/staff separation, server-offline parse errors with retained text, unsaved-draft dialog and account preview. Evidence: P0 regression report (P0-S04-regression-2026-10-22.txt) and startup logs. The default Go cache path conflicted on its first attempt; the workspace cache resolved it. P0 is COMPLETE_AWAITING_REVIEW. P1 is not authorized or started; wait for the user review.

## EXEC-006 - 22 October 2026 15:17 +05:30 - P1 authorization recorded

User statement: `phase 1 go`. Recorded as EXEC-P1-001 in APPROVALS. Authorized the four ordered P1 sessions only. P0 acceptance remains accepted. No P2, deployment, real provider/audio traffic, patient data, durable commits or notifications authorized.

## EXEC-007 - 22 October 2026 16:08 +05:30 - P1.S02 complete; P1.S03 started

Implemented server-owned revisioned draft state and required-field/readiness validation. Draft edits protect user-entered fields, invalidate confirmation, and support task/item add/remove and expected-revision discard. Draft routes are opt-in and loopback-only until P2 auth; legacy ticket create routes return a clear 409 with no mutation. `backend: go test ./...` passes. `go vet ./...` still reports pre-existing unreachable PBX simulation code at `main.go:606`. Evidence: P1.S02 regression (P1-S02-draft-regression-2026-10-22.txt). Captured frontend baseline for S03. The shared caller/manual draft workspace and API adapter are in implementation; P1.S03 remains in progress, P1.S04 follows, and the phase gate is after S04.

## EXEC-008 - 22 October 2026 16:16 +05:30 - P1.S04 complete; P1 awaiting review

Offline provider failure and draft semantic regression tests pass, and the EC01ÃƒÂ¢Ã¢â€šÂ¬Ã¢â‚¬Å“EC40 matrix now distinguishes deterministic PASS cases from provider/language/browser REVIEW_REQUIRED and later-phase DEFERRED cases. Evaluation found and fixed unknown-service readiness so the system requests desk review without inventing a service. `go test -count=1 ./...` passes with a workspace-local Go cache; `npm.cmd run build` passes. `go vet ./...` still reports the known unreachable PBX branch at `backend/main.go:639:3`. No real provider, audio, patient data, browser visual check, commit or deployment was used. P1 is COMPLETE_AWAITING_REVIEW; P2 remains unauthorized. Evidence: S04 regression report (P1-S04-regression-2026-10-22.txt), edge-case matrix (P1-S04-edge-case-matrix-2026-10-22.md).

## EXEC-009 - 22 October 2026 16:20 +05:30 - P1 accepted; P2 authorization recorded

User statement: `pHASE 2 GO`. This response accepts P1 and authorizes all four ordered P2 sessions under the persisted phase plan. P2 may use isolated local test databases; it does not authorize production migration/deployment, real patient data, provider/audio traffic or external notifications. P3 remains unauthorized. Current cursor: P2.S01.

## EXEC-010 - 22 October 2026 16:20 +05:30 - P2.S01 foundation partial; awaiting local PostgreSQL test instance

Captured S01 baseline. Added an additive durable-intake migration, checksum/advisory-lock runner, SQL-backed draft revision repository, fail-closed DB startup and `/healthz`. `go test -count=1 ./...` passes; `go vet ./...` remains blocked by the known unreachable legacy PBX branch at `backend/main.go:639:3`. Static compatibility/migration tests pass, but PostgreSQL execution, transaction rollback and restart reload remain NOT RUN because there is no configured DB, PostgreSQL binary/service or active Docker daemon. P2.S01 remains PARTIAL and P2.S02 is not started until S01 migration/restart checks pass. Evidence: baseline (P2-S01-baseline-sha256.txt), schema compatibility (P2-S01-schema-compatibility.md).

## EXEC-011 - 22 October 2026 16:38 +05:30 - P2.S01 local database availability check

User chose to start a local PostgreSQL instance for the P2 test gate. Checked installed services/processes, common local PostgreSQL installation paths, and loopback port 5432. Only the stopped Docker Desktop service is present; an elevated service start returned Ã¢â‚¬Å“Cannot open com.docker.serviceÃ¢â‚¬Â; Docker reports its daemon pipe missing. No PostgreSQL database was contacted and no database operation occurred. P2.S01 stays PARTIAL; S02 remains gated. Resume when the user/admin can start Docker Desktop with service access or provide a dedicated loopback test DB named `hospital_desk_p2_test`.

## EXEC-012 - 22 October 2026 - Docker start retry after user authorization

User reaffirmed that Docker is installed and authorized us to start it. Launched Docker Desktop processes; inspected the current identity (`jarvis\codexsandboxoffline`) and groups, service state, and Docker client. `com.docker.service` remains STOPPED (service exit 1077), and the client is denied access to `npipe:////./pipe/docker_engine`. This execution identity has no listed Administrators or Docker group access, so local PostgreSQL cannot start from this session. No database was contacted. P2.S01 remains PARTIAL pending user/admin starting the service or providing a dedicated loopback test database.

## EXEC-013 - 22 October 2026 16:48 +05:30 - P2.S01 PostgreSQL acceptance passed; S02 started

After user started Docker as administrator, created a disposable `postgres:16-alpine` database bound only to `127.0.0.1:55432`, with no volume. Applied legacy 001 and ran the loopback-restricted Go integration suite. PostgreSQL exposed a missing unique composite key required by a ticket task foreign key; added `UNIQUE (id, site_id)` to `ticket_tasks`, then reran the full Go suite successfully. Tests confirm additive migration/repeat safety and preservation of legacy seed rows, draft update rollback, stale revision conflict, revision history and reload using a new DB pool. Evidence: P2.S01 PostgreSQL acceptance (P2-S01-postgres-acceptance-2026-10-22.txt). P2.S01 is COMPLETE and the already-authorized P2.S02 is now IN_PROGRESS. No production DB or real patient data used.

## EXEC-014 - 22 October 2026 17:16 +05:30 - P2.S02 auth/QR/config complete; S03 cursor

Implemented additive local auth migration and explicit migrator, bcrypt staff credential setup, opaque staff/caller session scopes, trusted QR issue/exchange/revocation, site-scoped location/catalog/item APIs, admin local-account provisioning, staff/team DB repositories, protected draft ownership, and staff/caller/admin UI. Corrected the JSON expected-version contract for location deactivation and made staff logout revoke its linked intake scope. Added PostgreSQL HTTP coverage for authorization/version behavior and service coverage for token invalidation. Go workspace and PostgreSQL integration tests pass; optimized frontend build passes. Browser visual testing was not run. D-018 records unsupported recovery/override/search/dirty-close controls for S04 review. Evidence: P2.S02 acceptance (P2-S02-auth-qr-config-2026-10-22.txt). Next: P2.S03 under EXEC-P2-001.

## EXEC-015 - 22 October 2026 17:34 +05:30 - P2 complete; awaiting user review

P2.S03 adds exact-revision server-revalidated ticket commit, atomic ticket/task/item/event/outbox/idempotency persistence, idempotent retries, session-scoped receipt reconciliation and caller tracking. S04 PostgreSQL acceptance adds concurrent same-key commits and a forced outbox write failure proving transaction rollback. The final PostgreSQL-enabled `go test -count=1 ./...`, workspace-cache Go suite and optimized `npm.cmd run build` pass against synthetic data and the disposable loopback database. D-018 records S02 recovery/override/search/history/dirty-close gaps; D-019 records caller post-commit correction/cancellation policy. These are absent from the UI and await user disposition. Browser/device visual checks, production IdP, real hospital catalog validation and real audio were not run. P2 is COMPLETE_AWAITING_REVIEW; P3 remains unauthorized. Evidence: S03 (P2-S03-commit-tracking-2026-10-22.txt), S04 (P2-S04-durability-review-2026-10-22.txt).

## EXEC-016 - 22 October 2026 - P2 accepted; P3 authorized

User statement: `P2 done and P3 go`. P2 accepted; all four P3 sessions authorized under the persisted plan. Scope remains QR browser Call AI for hospitals, with no desk phone/PBX integration. Production speech traffic, real patient data, external notifications and deployment remain outside this approval. P3.S01 is the current cursor.


## EXEC-017 - 22 October 2026 18:10 +05:30 - P3 checkpoint; S04 blocked

Under EXEC-P3-001, added Sarvam Saaras v4 and Groq Whisper STT adapters, Sarvam Bulbul v3 TTS, caller-scoped voice session/turn APIs and additive migration 004; added browser Call AI capture/transcode and connected transcript edits and provider TTS controls to the P2 revisioned draft/explicit-commit flow. Offline and disposable-PostgreSQL Go suites pass; frontend production build passes. No live provider/device/audio checks were run. P3.S01 COMPLETE, S02/S03 PARTIAL, S04 BLOCKED; P3 stays IN_PROGRESS and P4 stays unstarted. Resume conditions and exact files are in P3 checkpoint report (P3-phase-review-2026-10-22.txt). No credentials, patient data, deployment or production DB were used.

## EXEC-018 - 22 October 2026 - P3 checkpoint approved; work held open

User statement: `phase 3 approved`; clarification: `wait dont mark everthing done , i will get the api key for groq or sarvam`. Recorded acceptance applies to the current implementation checkpoint only. P3 remains IN_PROGRESS with S02/S03 partial and S04 blocked; no P4 authorization. Confirmed the existing Gemini adapter is for structured text extraction, while browser voice uses the Web Speech API in the legacy path and Sarvam/Groq adapters in the new Call AI path. A Gemini key entry exists in local `backend/.env`, but the Go process reads environment variables directly and does not load `.env`; no live Gemini or speech call was made. Board, approval ledger, P3 phase and S04 handoff record this hold.

## EXEC-019 - 22 October 2026 - Cross-channel missing-field clarification requirement added

User clarified that typed and recorded requests must both produce structured drafts, visibly ask for compulsory missing fields such as room/location or requested item, accept typed or spoken answers, and continue until the validated draft is ready for explicit confirmation. Source audit found `MissingFieldCard` has no direct answer input/save handler and current voice follow-up turns are not targeted to the active missing task/path. D-022 records the requirement; P3.S03 owns the shared corrective implementation, P3.S04 owns parity/evaluation, and CQA-001Ã¢â‚¬â€œCQA-030 are OPEN/NOT RUN. P1's historical acceptance is preserved. No code or test result is claimed by this documentation change.

## EXEC-020 - 22 October 2026 20:54 +05:30 - P3.S03 cross-channel clarification implementation checkpoint

Implemented `POST /api/v1/intake/drafts/:id/answers` with revision, active task/path, channel and answer-turn idempotency checks; added typed answer/save/repeat/review controls and reviewed speech-answer handoff to the same draft. Added 30 synthetic hospital scenarios and a synthetic catalog/location fixture; no hospital urgent-help route/contact/wording is configured. Added conservative compound-answer behavior so an unvalidated location answer cannot populate quantity; preserved manual location-correction provenance. `GOCACHE=backend/tmp/gocache go test -count=1 ./...`: PASS; `npm.cmd test -- --watchAll=false --runInBand`: PASS (3 component tests); `npm.cmd run build`: PASS. Restarted local backend from updated source; `/healthz` HTTP 200 with DB connected; unauthenticated answer route HTTP 401 as expected. Two browser-state checks timed out, so visual browser, CQA-021/022 audio failure acceptance and complete end-to-end CQA remain open. No STT/TTS/Gemini request, ticket, patient operation, alert or deployment was used. Groq key validity remains untested; Gemini/Sarvam credentials were absent/empty in the checked backend environment. P3 remains IN_PROGRESS; P3.S03 PARTIAL; P3.S04 blocked for live language/provider/policy acceptance; no P4 authorization. Evidence: P3.S03 report (P3-S03-cross-channel-clarification-2026-10-22.md), CQA matrix (P3-clarification-cases.md), synthetic fixture (P3-synthetic-demo-fixtures.json), runtime setup (P3-runtime-setup-2026-10-22.md).

## EXEC-021 - 22 October 2026 21:02 +05:30 - P3 clarification audio recovery verification

Added `VoiceCallPanel.test.jsx` deterministic checks for zero-byte audio and simulated STT/TTS failures during a pending clarification. The active question remains visible, no answer is applied, and retry/text fallback remains available. Backend WAV tests also cover silence, too-short and malformed audio. Full Go suite, frontend suite (2 suites / 5 tests), and optimized build pass. CQA-021/022 focused recovery evidence is recorded as deterministic component/service coverage only; all 30 CQA rows remain open for full user-visible acceptance. Browser visual inspection remains unavailable: CUA inspection timed out and `node_repl` reported the native computer-use pipe unavailable. No live provider request or recording occurred. P3 remains IN_PROGRESS; no P4 work began. Evidence: CQA matrix (P3-clarification-cases.md), S03 report (P3-S03-cross-channel-clarification-2026-10-22.md), runtime follow-up (P3-runtime-setup-2026-10-22.md).

## EXEC-022 - 22 October 2026 - India i18n scope and synthetic-audio source research

Recorded the user's i18n/audio requirement in D-025/D-026. Based on the India-first hospital context, specified 22 Eighth Schedule languages plus Indian English as the planning locale set, with separate UI, extraction, STT and TTS capability states. Researched official/provider sources: Sarvam Saaras v4 advertises 22+English STT; Sarvam Bulbul v3 lists 10 scheduled languages+English; Eleven v3 lists 14 scheduled languages+English; IIT Madras says its synthetic Indic TTS voice distribution covers 22 languages (EULA review is pending before download); AI4Bharat lists a subset; AIKosh IndicSynth provides a synthetic 12-language corpus under CC BY-NC 4.0; no YouTube sample rights/provenance were verified. No audio was downloaded/generated, no license accepted and no provider called. Added per-locale manifest with zero assets, detailed P3 source/audio plan, and future P5.S06 application UI localization plan with named surfaces and controls. P3 remains IN_PROGRESS/S04 BLOCKED; P5 remains NOT_STARTED and unauthorized; no P4 work began. Docs-only changes; application tests were not rerun.

## EXEC-023 - 22 October 2026 - Caller-language dialogue responsibility clarified

Refined D-025 and the phase/session specs so P3.S02/S03 own the QR caller's 23-locale selector, localized Call AI/transcript/recovery strings, and reviewed typed/voice missing-field questions. P5.S06 owns the remaining staff/reference/admin resources and the cross-app localization audit, reusing caller components instead of duplicating them. Updated P3 UI inventory statuses to make clear that the current provider-capability selector does not prove all-locale support. No UI code/translations/provider request/audio asset was added; P3.S02/S03 remain PARTIAL and P5 remains NOT_STARTED/unauthorized.

## EXEC-024 - 22 October 2026 21:27 +05:30 - Backend environment refresh and Gemini credential check

Stopped the existing project backend and relaunched the current Go source with `backend/.env` explicitly loaded. `GET /healthz` returns HTTP 200 with the database connected. The `GEMINI_API_KEY` entry exists but is empty; Groq configuration remains present, but its key validity is untested. No Gemini/Groq/STT/TTS request was made. P3 remains IN_PROGRESS and S04 remains BLOCKED pending provider, language/audio and hospital-policy acceptance. Evidence: runtime refresh (P3-runtime-setup-2026-10-22.md).

## EXEC-025 - 22 October 2026 22:01 +05:30 - Gemini credential accepted; extraction remains unverified

After the user updated the local Gemini key, restarted the backend and confirmed health HTTP 200/database connected. Google's read-only models-list endpoint returned HTTP 200 and listed `gemini-3.8-flash`, confirming key acceptance. Two synthetic calls through the current extraction adapter returned HTTP 503; the app route returns 401 without staff auth. No ticket or real patient data was used. The adapter's legacy Interactions response parsing is recorded as a compatibility issue: current API responses use `steps` with typed content. P3 remains IN_PROGRESS/S04 BLOCKED. Evidence: runtime setup (P3-runtime-setup-2026-10-22.md).

## EXEC-026 - 22 October 2026 22:24 +05:30 - Gemini Interactions parser corrected; live extraction still blocked

On the user's request, updated `backend/service/extraction_provider.go` to parse current Gemini REST `steps`, require model-output text, tolerate omitted status on successful unary responses, and retain bounded provider error details. The structured `response_format` request was already in current format. Added/upgraded `backend/service/extraction_validation_test.go` fixtures for the current response and HTTP errors. Focused provider tests and full `go test ./...` pass. Rebuilt and restarted the local backend from `.env`; `/healthz` returned HTTP 200 with database connected. One synthetic extraction request timed out after 25 seconds while waiting for headers; it returned no error body or candidate. This neither explains the earlier HTTP 503 nor verifies live extraction. No patient data, recorded audio, draft, ticket, external alert or deployment was used. P3 remains IN_PROGRESS, P3.S03 PARTIAL/current, P3.S04 BLOCKED, and P4 unauthorized. Evidence: compatibility report (P3-gemini-adapter-compatibility-2026-10-22.md), runtime update (P3-runtime-setup-2026-10-22.md).

## EXEC-027 - 22 October 2026 - Structured extraction fallback verified; P3 remains open

Switched the active Gemini adapter to documented `generateContent` structured output after the Interactions probe returned 503. A tiny Gemini JSON request succeeded, but full-schema calls returned HTTP 503 high demand on `gemini-3.8-flash` and `gemini-3.6-flash`, and HTTP 400 invalid-argument on `gemini-3.5-flash-lite`. Added a selectable Groq strict-schema extraction adapter using `qwen/qwen3.8-27b`, with `ASSIGNMENT_AI_PROVIDER` and `GROQ_EXTRACTION_MODEL` separate from Groq speech settings. Fixed provider task-key projection and clarified prompt rules. One live synthetic English request passed intent, two-task, exact location, quantities, service codes and canonical evidence validation. Full Go suite/build pass; backend restarted from `.env`, startup reports Groq, `/healthz` is ready with database connected. No real patient data, draft, ticket, alert, audio, production database, deployment or external notification was used. P3.S03 remains PARTIAL pending browser-visible CQA; P3.S04 remains BLOCKED for speech, locale, browser and policy acceptance; P4 remains unauthorized. Evidence: provider smoke (P3-assignment-ai-provider-smoke-2026-10-22.md), runtime evidence (P3-runtime-setup-2026-10-22.md), [D-028](DECISIONS.md).

## EXEC-028 - 22 October 2026 23:03 +05:30 - P3 browser prerequisite isolated

Verified the restarted backend at `/healthz` (HTTP 200, ready, PostgreSQL connected) and confirmed the non-secret local provider settings select Groq `qwen/qwen3.8-27b`. The prior live synthetic Groq extraction passed through strict structured output and canonical server validation; no new assignment-AI key is needed. Started `frontend` with `PORT=3001 npm.cmd start`; React compiled successfully. `http://localhost:3001/request` displays Ã¢â‚¬Å“Location QR unavailableÃ¢â‚¬Â when opened without a valid QR, so no caller session or draft was created. The tab is handed off at `/login` for the user to authenticate with an existing hospital ADMIN/SUPERVISOR account and issue a QR for synthetic test data. An unrelated app on port 3000 was closed without interaction. No credentials/token were put into chat, no microphone permission/request was made, and no app source changed.

Actual outcome: P3.S03 remains PARTIAL pending a valid synthetic QR and browser typed-dialogue acceptance. P3.S04 remains BLOCKED for reviewed language/audio and live speech acceptance; the unconfigured hospital urgent-help route is separately out of the synthetic demo and remains disabled. No P4 work started. Full record: browser handoff evidence (P3-browser-front-end-handoff-2026-10-22.md), S03 session, P3 phase. Next action: user signs in locally, issues a disposable QR for a synthetic location, opens that caller link, and notifies the agent without sending credentials or the QR bearer token in chat.

## EXEC-029 - 23 October 2026 - P3 synthetic accounts and browser acceptance through S04

The later EXEC-030 entry records a documentation-only product clarification; it does not alter these earlier test results.

Executed the user's instruction to provision synthetic personas and take control of testing through P3.S04. Started an isolated P3-only tmpfs PostgreSQL runtime, configured the backend at `127.0.0.1:8081` and frontend at `localhost:3002`, created and role-checked ADMIN/SUPERVISOR/OPERATOR/RUNNER identities, and exercised a QR-bound browser caller flow. Credentials remain in an ignored local artifact; no password or QR bearer value is recorded here.

Browser evidence: typed Ã¢â‚¬Å“Please bring towels.Ã¢â‚¬Â with trusted QR location asked for quantity/unit; after answering, the caller reviewed the current revision and explicitly committed one synthetic ticket to the unassigned queue. Typed Ã¢â‚¬Å“My room needs something.Ã¢â‚¬Â exposed a no-question bug; fixed it to ask which item/service is needed and re-extract typed details. Ã¢â‚¬Å“My roomÃ¢â‚¬Â now resolves only against a trusted QR; after entering the missing unit, the second request reached READY_TO_CONFIRM and was intentionally not submitted. Added Go regression tests and frontend missing-task input plus simulated microphone denial/interruption/cleanup tests. Full Go suite passes; frontend tests pass (3 suites/10 tests); optimized build passes. No live STT/TTS or audio run occurred, and no external notification was sent.

P3.S03 and S04 remain PARTIAL. Full CQA-001Ã¢â‚¬â€œ031, live microphone/STT/TTS, rights-cleared synthetic audio, native-speaker review, 23-locale scores and approved hospital urgent-help route/wording remain open. Android/iOS device tests remain deferred to P6.S02. P3 is not complete; stop for user review and do not start P4. Evidence: S04 acceptance (P3-S04-acceptance-2026-10-23.md), runtime (P3-local-test-runtime-2026-10-23.md), CQA matrix (P3-clarification-cases.md); technical decisions D-029/D-030.

## EXEC-030 - 23 October 2026 - Three-mode QR product clarification and architecture review

User requested documentation only: structure typed text, Record/End recording, and conversational Call AI; evaluate browser-native speech; draw each message flow; compare against current implementation. No application code, environment configuration, provider setup, live API call, browser/microphone test or application test was performed in this review.

Created `docs/architecture/TECHNICAL_DESIGN.md`, `QR_INTAKE_MESSAGE_FLOWS.md`, and `CURRENT_IMPLEMENTATION_COMPARISON.md`. The package covers required-field dialogue, shared canonical data, explicit confirmation, durable caller recordings, the exact two-sided audio limitation of native browser TTS, operational dispatch rules/seeds, in-app acknowledgement/delivery/completion, and caller tracking. Seven Mermaid diagrams cover the overall flow, the three individual intake modes, call states, dispatch/staff messages, and archive choices.

Static source review confirms browser SpeechRecognition/speechSynthesis code still exists. The newer Call AI uses manually controlled server recorded turns; active draft speech is provider/session-gated. Local recording preview is not durable desk playback; migration 004 deliberately stores no raw audio. The current dispatch and runner screens remain prototypes compared with the P4 target. Server-provider credential failures do not inherently block supported native browser speech; this corrects the earlier blanket dependency framing.

Updated AGENTS.md and execution README/BOARD/FILE_INDEX, recorded D-031/D-032, and added requirement pointers to the P3/P4 phase files and P5.S02 ticket-detail session. Detailed session rewrites and all application implementation remain future work. Existing phase/session acceptance results are preserved: P3 IN_PROGRESS/PARTIAL, P4 NOT_STARTED. External API behavior and native speech were researched using primary API documentation; no supported-language quality or recording success is inferred. Validate new/updated local links and Mermaid block structure before handoff.

Documentation verification for EXEC-030: 237 local Markdown links passed; all 7 Mermaid diagram blocks have balanced fences (14 fences). Diagram behavior/syntax was reviewed from the text; no rendered visual or application-runtime acceptance is claimed. The later added P3 session requirement pointers are documentation only.

## EXEC-031 - 23 October 2026 - Case 2 recording playback review and submit flow clarified

User clarified the Record voice-note UI sequence: caller selects Record, then End recording or automatic stop after 10 seconds without recognition; the review state offers playback, recognized text autofilled in an editable field, and Submit request. If STT returns no text, retain playback and let the caller type before submit. Submit starts shared extraction/validation and required-field clarification; final summary confirmation remains a separate step before ticket creation. Updated the product/architecture, message flow diagrams, implementation comparison, P3 phase and P3.S02 spec pointers, and execution board. Documentation only: no application code, provider, browser, mic, backend or tests changed/run. P3 remains IN_PROGRESS/PARTIAL; P4 remains NOT_STARTED.

## EXEC-032 - 23 October 2026 - Master plan and dependent sessions reconciled

Per user request, updated the main PRD to v1.1 and aligned the executable plans to the three caller modes and latest speech/audio architecture. PRD sections now distinguish caller channels from hospital operating policy; specify browser-native STT/TTS first where supported, optional server speech adapters, structured extraction and deterministic dispatch; show all three flows in the architecture; and define exact two-sided audio, recording retention and end-to-end acceptance requirements. Added an ordered P3-to-P6 implementation/test sequence.

Expanded P3.S02 for private durable media lifecycle, one mic coordinator, the 10-second no-recognition stop, playback/edit/review/Submit request and empty-STT fallback; P3.S03 for shared draft dialogue, native spoken questions, controlled Call AI turns and actual assistant-audio archive; P3.S04 for ordered contract/browser/provider evaluation. Added CQA-032Ã¢â‚¬â€œ036 for Case 2 UI behavior and marked them OPEN/NOT RUN, distinct from the existing 31-case fixture. Updated the P3 phase, P4 roster/assignment/notification/acceptance sessions, P5 ticket audio detail, P6 retention/privacy and device rehearsal specs. Updated UI_INVENTORY to 126 surfaces/402 controls and labeled new surfaces PLANNED; added D-033 for Case 2 and D-034 clarifying that missing urgent-help policy disables that action without blocking routine synthetic P3 acceptance. Updated AGENTS, execution README/BOARD/FILE_INDEX and locale audio planning notes. P3 remains IN_PROGRESS/PARTIAL; P4-P6 remain NOT_STARTED/unauthorized. No application code/configuration, browser, provider, server, microphone, build or runtime tests changed/run; only Markdown planning and inventory records were updated.
## EXEC-033 - 23 October 2026 - P3 resumed against canonical QR message flows

The user reaffirmed `docs/product/WORKFLOWS.md` as the required end-state and said to continue. Recorded EXEC-P3-CONTINUE-003 within the existing P3 approval only. BOARD and README now sequence remaining P3.S02 recording/review lifecycle gaps, P3.S03 clarification/Call AI gaps, and P3.S04 acceptance against those flows; P4 remains unapproved. Browser inspection found the current caller page still exposes a server-provider-gated recorded-turn panel and does not show the distinct Record/End review flow. No application code changed in this readiness update. The Computer Use native pipe failed its documented retry/reset; the browser-control surface returned the existing synthetic QR caller page. Existing draft was inspected only and not modified or submitted.

## EXEC-034 - 23 October 2026 - Record mode local capture and review implemented

Resumed P3 under EXEC-P3-CONTINUE-003 with docs/architecture/QR_INTAKE_MESSAGE_FLOWS.md as the required target. Added the distinct Type/Record/Call mode picker and a browser-native Record flow with MediaRecorder, SpeechRecognition where available, manual and 10-second no-recognition stop, microphone release, caller playback, editable transcript/manual fallback, Submit request to shared draft analysis, and confirmed discard. Added unit coverage for manual stop/review/play/submit, 10-second no-recognition recovery and discard.

Changed implementation files: frontend/src/components/EndUserPortal.jsx, frontend/src/components/intake/VoiceNoteCapturePanel.jsx, frontend/src/components/intake/VoiceNoteCapturePanel.test.jsx, and frontend/src/App.css. Full frontend tests PASS (4 suites/13 tests); optimized build PASS. No backend changed. These are component tests only; real browser/microphone acceptance remains NOT RUN. Raw audio remains a browser-local preview with no durable desk replay, so P3.S02 remains PARTIAL. Updated UI inventory to 127 surfaces/404 controls and updated P3 session/phase/board/CQA records. P3.S03/S04 remain open; no P4 work started.

## EXEC-035 - 23 October 2026 - P3.S02 private recording lifecycle connected

Continued P3 under EXEC-P3-CONTINUE-003, keeping QR_INTAKE_MESSAGE_FLOWS as acceptance target. Added private local file storage behind `VOICE_MEDIA_DIR`, additive migration-005 metadata use, caller-session-scoped upload with MIME signature/size/duration validation and same-ID checksum retry, draft attachment, atomic committed ticket-media links, and a staff `tickets:read` site/ticket-scoped replay API. Wired Record review to upload after stop, show retry/save states, associate a saved media ID with the shared draft, and retain text-only recovery when media storage is not configured or upload fails. The commit integration test now seeds an attached synthetic media record and asserts links to all sibling task tickets.

Changed files: `backend/service/voice_media.go`, `backend/service/voice_media_test.go`, `backend/voice_media_routes.go`, `backend/main.go`, `backend/service/intake_commit.go`, `backend/service/intake_commit_integration_test.go`, `frontend/src/services/api.js`, `frontend/src/components/intake/VoiceNoteCapturePanel.jsx`, `frontend/src/components/intake/VoiceNoteCapturePanel.test.jsx`, `frontend/src/components/intake/DraftIntakeWorkspace.jsx`, and `frontend/src/components/EndUserPortal.jsx`. `go test ./...` PASS; frontend tests PASS (4 suites/14 tests); optimized build PASS. PostgreSQL tests skipped because `P2_TEST_DATABASE_URL` is unset. Docker API access was denied by the current environment. The application `.env` points at a different local DB on port 5432; it was not migrated or modified. No `.env`, patient data, real audio, provider call, notification or ticket commit was used.

P3.S02 remains PARTIAL: migration/upload/commit/staff retrieval are not yet verified against the disposable PostgreSQL database or in a running browser, and no staff playback UI exists yet. Retention stays NULL pending hospital policy. P3.S03/S04 remain open; P4 remains NOT_STARTED and unauthorized. Updated P3 phase/session, execution board/README, UI inventory statuses and implementation comparison. The message-flow document remains the target specification.

## EXEC-036 - 23 October 2026 - P3 media database verification and clarification TTS wiring

Continued P3 under EXEC-P3-CONTINUE-003 against QR_INTAKE_MESSAGE_FLOWS. Passed the full PostgreSQL-enabled Go suite against the synthetic, disposable `hospital_desk_p2_test` database at `127.0.0.1:55432`; confirmed migration 005 is applied to the separate disposable P3 demo database at `127.0.0.1:55433`. The first rerun used a mismatched local credential and failed authentication; it changed no schema. The corrected isolated rerun passed. The application database on port 5432 was not touched.

Wired the caller Voice ON/OFF setting into shared draft clarification speech and exposed Hear/Repeat/Stop speaking controls without requiring a configured server voice session. Added tests that verify locale-matched selection and fail-closed behavior when no same-language voice exists. Browser TTS is selected only when a voice for the chosen language is available; the code can use the server session synthesis route when available or leave the visible question and typed fallback. The controlled browser reported `speechSynthesis` unsupported, so native playback remains unverified. The live browser rendered all three caller modes; a real capture attempt ended after 10 seconds with no audio captured. A separate synthetic typed extraction failed generically and created no draft or ticket; no cause is inferred.

Changed files in this continuation: `frontend/src/components/EndUserPortal.jsx`, `frontend/src/components/intake/DraftIntakeWorkspace.jsx`, `frontend/src/services/speechService.test.js`, `docs/execution/evidence/P3/P3-S02-runtime-2026-10-23.md`, `docs/archive/legacy-plan/sessions/p3-s02-call-ui.md`, `docs/archive/legacy-plan/sessions/p3-s03-dialogue-confirm.md`, `docs/archive/legacy-plan/phases/p3-browser-voice.md`, `docs/execution/BOARD.md`, `docs/execution/README.md`, `docs/archive/legacy-plan/FILE_INDEX.md`, `docs/archive/legacy-plan/UI_INVENTORY.md`, `docs/execution/evidence/P3/P3-clarification-cases.md`, and `docs/execution/COVERAGE.md`.

Verification: offline Go suite PASS; PostgreSQL-enabled Go suite PASS; frontend tests PASS (5 suites / 18 tests); optimized production build PASS. Browser visual/mode inspection PASS. Microphone produced no reviewable audio; live extraction failed without a draft; native browser TTS, successful upload and staff replay are NOT VERIFIED. S02 remains PARTIAL. P3.S03/S04 remain open, P4 remains NOT_STARTED and unauthorized. Full runtime limits and exact test boundary are in P3.S02 runtime evidence (P3-S02-runtime-2026-10-23.md).

### Caller clean UI implementation Ã¢â‚¬â€ 23 October 2026

Replaced the cluttered QR caller markup with a concise, responsive header/location chip, two secondary mode cards (Record a message and Call desk assistant), and a single sticky request composer for Type and Call. Removed duplicate VoiceCallPanel rendering, the old sample-request chips/speech-demo textarea and unused legacy recorder implementation from EndUserPortal. The composer no longer auto-analyzes text after typing; Submit request is hidden until non-empty text exists. Reviewed recording submission hands the current transcript and saved media ID into the same shared extraction call. The existing exact-revision confirmation remains required. The successful save card now makes Track my request its primary action.

Added caller-only neutral/high-contrast tokens and responsive styling inspired by the public ElevenLabs site. This does not restyle staff/admin pages. Added a focused regression test for empty/typed/explicit-submit behavior. Full UI state, CTA hierarchy, modal inventory, changed files and limitations are recorded in caller clean UI evidence (P3-caller-clean-ui-2026-10-23.md). P3.S02/S03 session records, UI inventory and decision D-036 are updated.

Verification after final code cleanup: frontend Jest 6 suites / 20 tests PASS; offline `go test -count=1 ./...` PASS using project-local Go cache; optimized frontend build PASS. No live browser, mic capture, provider request, DB migration, ticket submission or external notification was performed. A read-only voice-capability request without caller credentials returned 401; provider readiness was not inferred. UAT remains with the user. P3 remains IN_PROGRESS/PARTIAL; S04 acceptance remains open and P4 unauthorized.

### Role-wise local credential handoff - 23 October 2026

Created `backend/tmp/p3-role-logins.local.md` with the four synthetic P3 staff personas, role-specific login details, browser URL, QR-only caller note, and the separation from the default app database/runtime. The user explicitly requested an MD credential handoff; credentials remain local to the workspace. Login verification against the currently listening P3 API at `127.0.0.1:8081` returned HTTP 503 `AUTH_NOT_CONFIGURED` for each role while database health was connected, so the artifact labels the current runtime limitation and does not claim the passwords are presently accepted. Updated the P3 runtime evidence and BOARD accordingly. No account or database records were modified.

### EXEC-P4-P5-001 Ã¢â‚¬â€ 23 October 2026 Ã¢â‚¬â€ P4/P5 uninterrupted partial execution

The user corrected operational assignment and synthetic staff data ownership to P4 and authorized continuing through all P4 and P5 sessions without interphase pauses, stopping after P5. P4 added guarded synthetic seeds/import, migrations 006-007, deterministic eligibility/ranking, atomic task reservation, authenticated runner task feed and versioned lifecycle actions. P4 remains PARTIAL because roster/assignment administration UI, notification delivery worker/receipt/retry and browser runner acceptance are incomplete.

P5 added authenticated site-scoped durable ticket list/detail endpoints, a card/list/board inbox with core filters/search, and a read-only detail/task/event timeline; the login page follows the requested ElevenLabs-inspired neutral visual direction. P5 remains PARTIAL because complete ticket actions/media, SLA policy and scheduler, operational dashboard aggregates, visual/reference acceptance and app-wide 23-locale resources/review remain incomplete. P5.S03-S06 records contain the audit findings and pending work; no SLA, alert policy or translation was invented.

Verification: `go test -count=1 ./...` PASS with guarded local P2/P4 PostgreSQL tests; `npm.cmd test -- --watchAll=false --runInBand` PASS (6 suites/20 tests); `npm.cmd run build` PASS. Evidence: P4/P5 partial acceptance (P4-P5-partial-acceptance-2026-10-23.md). No production DB, patient data, deployment, external messages, browser UAT or P6 work.

### Synthetic QR-to-runner backend end-to-end acceptance Ã¢â‚¬â€ 23 October 2026

Added a single PostgreSQL-backed acceptance test that creates a synthetic QR caller session and confirmed linen request, commits it durably, routes it to an eligible synthetic runner, verifies the runner feed, executes ACKNOWLEDGE -> START -> RESOLVE, then checks the caller sees the completed ticket, resolved task and assigned owner. It also verifies one queued assignment notification intent. The test and all scoped integrations passed against the guarded disposable Docker database. Evidence: QR-to-assignment-to-tracking E2E (QR-assignment-runner-tracking-e2e-2026-10-23.md).

This closes the backend service/database handoff gap. P4/P5 remain PARTIAL because UI/browser acceptance, real notification delivery/receipt, complete ticket actions/media, durable SLA policy and scheduler, reconciled dashboards, and app-wide localization remain outstanding. No message was sent and no hospital policy was inferred.

### EXEC-P4-P5-001 continuation through P5 - 23 October 2026

Continued the authorized local synthetic P4/P5 scope through P5.S06, then stopped at P5. The separate P4/P5 API runs on 8082 against the disposable PostgreSQL test database on loopback port 55432, with the frontend on 3003. Four synthetic roles (ADMIN, SUPERVISOR, OPERATOR, RUNNER) passed login/current-session/logout checks; credentials are in the ignored local handoff file p4-role-logins.local.md. The browser URL verified in this environment is `http://172.24.112.1:3003`; `localhost:3003` returned 404.

The authenticated assignment-readiness roster initially exposed 137 cross-site synthetic rows. Fixed `backend/assignment_routes.go` to scope the list to assignment profiles for the authenticated site; the API and browser now show 17 configured P4-site profiles. The legacy AdminConsole Staff Personas tab remains globally scoped and displayed 147 accumulated synthetic records, so it is still unsafe as a multi-hospital roster. Browser checks opened the Assignment readiness page/profile editor (canceled without changes), saved one explicitly demo-only SLA policy (LINEN_DELIVERY/ROUTINE), and showed the dashboard's truthful zero-data state. See extended acceptance evidence (P4-P5-extended-acceptance-2026-10-23.md).

P4/P5 now include assignment readiness/profile updates, assignment explanation, in-app assignment notifications/read receipts, ticket workflow actions and staff notes, versioned demo SLA policies/clocks/reminder-breach events, site-scoped dashboard metrics/drilldowns, and a 23-choice locale preference catalog with direction metadata. The PostgreSQL QR-to-runner/ticket/SLA/dashboard scenario and capacity race test pass. Full Go suite PASS; frontend Jest PASS (6 suites/20 tests); optimized build PASS. P4/P5 remain PARTIAL: full staff/team/shift CRUD, reassignment/override UI, legacy Staff Personas site scoping, media replay/edit, hospital-approved SLA/escalation delivery, visual reference acceptance and translated/voice-reviewed locale coverage remain open. P3 speech/language/policy acceptance remains PARTIAL. No P6 work, external notification, production data or deployment occurred.

## EXEC-DEMO-CORE-001 - 23 October 2026 - Password-free local role access and automatic core workflow

Implemented the user-requested four-card Admin/Operator/Runner/Supervisor demo gateway while preserving normal password login and real role/site-scoped sessions. Consolidated compiled React and Go APIs/QR links to http://localhost:8080/demo with the isolated synthetic P4 hospital/database. Stopped verified old project React/API servers and conflicting localhost:3003 QR helper; unrelated Dry Day/Vite is unchanged. Provider keys remain in backend/.env; ignored local overlays configure the demo.

Confirmed requests now automatically dispatch/reserve/retry using the existing deterministic eligibility/capacity policy. Human-review/cancelled requests are excluded. Caller tracking shows actual owners and lifecycle; resolved runner history remains visible. Added browser-native Call greeting/STT/TTS, bound automatic clarification, silent-turn/text recovery, caller-mic capture and media-before-confirm states. Recording retries retain the same duration/transcript/ID. Added migration 011 for five-minute private recording metadata, keeping the separate server STT-turn limit at 30 seconds. Native browser TTS does not create an exact two-sided audio archive.

Verification: full PostgreSQL-enabled Go suite PASS; frontend 8 suites/26 tests PASS; optimized build PASS. Two live Groq runs completed required-field dialogue, final confirmation, automatic Demo Linen A routing, acknowledgement/start/resolution and caller COMPLETED; normal password login and runner admin denial also verified. Browser QR/typed/confirm flow produced HD-C92F44EE3324, left assigned for manual UAT, and the exact runner feed showed Acknowledge. Real mic/speaker/language quality remains unverified; existing phase-wide gaps remain partial. P6 unstarted. Exact files/tests/recovery in sessions/demo-core-workflow-recovery.md and evidence/P5/demo-core-workflow-2026-10-23.md; user steps in docs/LOCAL_DEMO_TEST_GUIDE.md.

## 24 October 2026 - manual/typed browser acceptance in progress
Created sessions/core-intake-browser-tests.md with four labelled flows and ten detailed manual/typed cases. First browser manual attempt FAIL: actual Room 203 absent from hard-coded validator locations. Implemented request-local site-scoped live location catalog and added DB regression checks. Manual form preview invalidation, mutation busy lock and staff tracking destination repaired; browser retests pending. Go/PostgreSQL suite PASS; initial frontend 8 suites/26 tests PASS. New manual dirty-field regression added afterward and still needs execution.


## Completed scoped test run - 24 October 2026 browser acceptance complete

EXEC-TEXT-MANUAL-E2E-001 scoped work COMPLETE: report, ten cases PASS; original failures retained with repair/retest evidence. Both manual and typed requests completed through actual runner browser actions; capacity recovery and compound partial/completed tracking verified. All nine new tickets completed, older owner-UAT ticket retained. Latest Go/PostgreSQL suite PASS, frontend 9 suites/28 tests PASS, production build PASS. Exact next action: owner reviews/tests at http://localhost:8080/demo; Record/Call audio UAT remains separate. No P6 authorization. Earlier incomplete cursors above are historical.

## EXEC-UI-CLEANUP-001 - 24 October 2026 scoped cleanup complete

Installed and applied locally owned shadcn primitives across mounted screens; consolidated the neutral theme, navigation, admin and runner workflows; removed the frontend mock/classifier/API paths, 11 unreachable modules and legacy PBX/IVR/unscoped backend paths (25 old routes respond 410). Kept ordinary login, server-backed QR/manual intake and dispatch, durable records and migrations. Reconciled dashboard open-work counts and approval status wording. Full Go/PostgreSQL suite PASS; frontend 9 suites/28 tests PASS; production build/restart READY; fresh caller and runner lifecycles and detail/dashboard verified. Screenshots and limitations are recorded in cleanup session. P3/P4/P5 remain PARTIAL; the npm major-router advisory, live microphone/language acceptance and P6 remain outside this result. User review pending; no phase acceptance inferred.

## EXEC-UI-CLEANUP-001 follow-up - 24 October 2026 - interrupted-pass audit completed

A second cleanup audit corrected duplicate Switch role actions, limited demo history to three recent requests with an explicit expansion control, removed unused shared UI helpers and the unreferenced priority badge, replaced browser-native deactivation confirmation with the shared dialog, and retired the dead in-memory assignment/legacy extraction path from `AIEngine`/`DispatchService`. The active canonical extraction boundary and durable assignment policy/reservation remain. Browser confirmed 3-to-14 request expansion, a single role-bar link, deactivation prompt target/consequence and safe cancellation, and accessible assignment-profile modal open/Escape-close. No record or profile was mutated. Go tests pass with local cache/PostgreSQL, frontend 9 suites/29 tests pass, optimized build passes (131.59 kB JS / 8.94 kB CSS gzip). Evidence: second-pass report and screenshots. Cleanup remains awaiting owner review; no phase acceptance or P6 authorization.
## 24 October 2026 - UI usability follow-up Part 1

Action-page cards in inbox, ticket detail and runner now use shared colored status/urgency labels, stronger but restrained card depth, deliberate spacing and labeled hierarchy for issue, department or service team, accountable owner, location and assignment/creation time. Tests and optimized build PASS; production browser verified all three surfaces with synthetic data. Evidence is linked from the cleanup session report. P3/P4/P5 remain PARTIAL. Next part is the caller clarification and unit simplification; do not infer completion until implemented and checked.

## 24 October 2026 - UI usability follow-up Part 2

Caller clarification now presents only the first server-owned missing field with concise wording. Supported discrete linen/equipment deliveries receive canonical `piece` provenance from the current synthetic catalog, while quantity remains required; unsupported explicit units route to staff review rather than a caller unit question. Updated extraction instructions/schema, field provenance, focused tests, product and message-flow requirements, P3 CQA cases and UI/session inventory. Backend Go/PostgreSQL suite PASS; frontend 10 suites / 32 tests PASS; production build PASS (131.64 kB JS / 9.77 kB CSS gzip). Updated local backend health/database are ready. Typed caller browser attempt returned provider 503 with no draft/ticket; a focused live Groq test could not connect because outbound provider traffic is blocked by the current execution environment. Browser/model CQA remains OPEN; P3/P4/P5 remain PARTIAL. Details: Part 2 execution report.

## 24 October 2026 - typed extraction failure recovery

Replaced the vague provider-failure message with actionable language that says analysis could not run, preserves the typed text for retry, confirms no draft/ticket was created, and advises retrying shortly. Added backend 503 response coverage and caller UI state coverage. Go tests PASS; frontend 10 suites / 33 tests PASS; optimized build PASS (131.64 kB JS / 9.77 kB CSS gzip). Restarted the local backend against the validated synthetic database/site. Browser reproduced the provider 503 and verified the new message with the request still in the composer. The provider connection remains blocked by the current execution environment; extraction success remains open and P3/P4/P5 remain PARTIAL. Details: UI cleanup session.

## 24 October 2026 - Groq network-path repair and live caller verification

Root cause was process-level outbound network denial: a no-key Groq endpoint probe failed from the restricted shell, while the unrestricted connectivity test reached Groq. Restarted the backend outside that restricted process boundary after verifying the local configuration targets only the synthetic P4 database/site. The configured Groq key and model (`qwen/qwen3.8-27b`) passed a minimal JSON response probe. A fresh browser QR caller request then extracted “Please bring two towels to Room 203.” into a READY_TO_CONFIRM draft with linen delivery, Room 203 and quantity 2 (`piece`). The draft is left available for owner review; no ticket was confirmed or created. P3/P4/P5 remain PARTIAL; full voice, language and broader extraction acceptance is still open.

## 24 October 2026 - Reference ticket card, detail and timeline pass

Applied the reference extraction to the shared Admin/Supervisor/Operator ticket inbox and expanded detail. Cards distinguish staff manual entry, QR typed, recorded and Call AI sources, and show durable assignment-policy provenance. QR intake mode now survives draft creation/commit; legacy QR rows remain honestly marked as unspecified mode. Detail cards show persisted task items/quantities, destinations, instructions and assignment times; the timeline combines ticket/staff events with state colors. Timing cards derive time-to-assign, time-to-acknowledge, resolution turnaround and active elapsed time from stored timestamps; MTTR is correctly described as an aggregate metric. Assignment provenance now requires an actual `OWNER_ASSIGNED` audit row; legacy rows without one remain unknown instead of being attributed to automation. No migration. `go test ./...` PASS including the automatic-assignment provenance E2E assertion; frontend 11 suites/36 tests PASS; optimized build PASS (133.41 kB JS / 10.51 kB CSS gzip). Operator inbox/detail browser review confirms the displayed hierarchy and timeline. Admin/Supervisor walkthrough and direct manually selected assignment remain open; P3/P4/P5 stay PARTIAL. Full records: P5.S01 and P5.S02.

## 25 October 2026 - Phase/session status reconciliation

Reconciled phase/session status against approval records, actual session logs, backend/PostgreSQL/frontend tests and browser evidence. P0-P2 are accepted; P3 has S01 complete and S02-S04 partial; all P4 and P5 sessions were executed to partial outcomes; P6 is not started/authorized. Corrected the stale P0.S03 `IN_PROGRESS` header to COMPLETE and P2 phase header from COMPLETE_AWAITING_REVIEW to ACCEPTED, matching recorded user approvals. Updated latest P3 Groq/typed evidence and P4/P5 browser acceptance distinctions. Consolidated count: 13 COMPLETE, 13 PARTIAL, 3 NOT_STARTED out of 29 planned sessions. The detailed session-by-session “tested vs pending” register is here (PHASE_STATUS_REVIEW_2026-10-25.md). No application code changed and no new test run was required for this documentation-only reconciliation.


## DOCS-REBASELINE-001 - 25 October 2026 - workflow-first documentation cleanup

Moved/snapshotted 84 original Markdown files under archive/history/current runtime paths and repaired relative links. Root now contains README and AGENTS only. Consolidated active PRD, workflow diagrams/manual entry/CTA states, UI spec, technical architecture and coverage; archived 29 old sessions and three detour records with evidence intact. Replaced the remaining-work plan with five W phases/17 expanded sessions and requirement trace. Added a 48-case four-flow/shared/dispatch/UI/language registry and fixture hashes; ten historical browser PASS results retained separately from current regression expectations.

Inspected synthetic sources: executable seed has 8 locations, 6 teams, 10 services, 19 staff and 15 scenarios; CQA31/EC40/proposed schemas retained at stable test paths. No reseed/reset, provider/env/password/database/server/application mutation. Record/Call audio and full language/policy/device acceptance stay incomplete. W5/former P6 still unauthorized.

Validation: node scripts/Validate-Docs.cjs PASS: 37 active MD files, 270 active links, 1,041 historical Markdown links, 5 phases/17 sessions, 48 scenarios/valid owners, 10 preserved historical PASS and 6 unchanged fixture hashes. Result and migration manifest are stored under docs/archive/cleanup-2026-10-25/. Application checks remain the recorded 24 October results, not rerun claims. Exact next action: owner review current docs/README and execution/BOARD; on requested implementation resumption start W1.S01 within applicable existing scope.


## EXEC-CLOSURE-2026-10-26: W1.S02

Versioned site-scoped profile updates, shift/skill expiry editing, active-task guards, canonical zone/skill validation and shift-window assignment eligibility implemented.

Implementation PARTIAL: profile guards and shift editing complete; checks PASS: profile/race PostgreSQL regression; browser/audio PENDING: new admin controls; owner UAT PENDING. Pending: General staff/team creation and individual skill validity editor; current browser and owner UAT. Next: Inspect and execute W1.S03; preserve remaining administration gaps.


## EXEC-CLOSURE-2026-10-26: W1.S03

Candidate preview, explicit Admin/Supervisor assign/reassign, atomic owner transfer, stand-down event and manual provenance implemented.

Implementation PARTIAL: manual owner handoff implemented; checks PASS: uncached PostgreSQL race/manual handoff regression; browser/audio PENDING: new assignment dialog; owner UAT PENDING. Pending: Supervisor no-ack/exception presentation, current dialog role browser checks and owner UAT. Next: Read W1.S04 and run current integration/component checks; carry browser matrix pending.


## EXEC-CLOSURE-2026-10-26: W1.S04

Read current acceptance session and preserved original ten browser results; additional protected profile/manual handoff integration now passes.

Implementation PARTIAL: shared core exists; checks PASS: existing core suite and new assignment integration; browser/audio PARTIAL: historical F1/F2, current controls pending; owner UAT PENDING. Pending: Current full ten-case multi-role browser suite and owner manual UAT. Next: Read W2.S01 and WORKFLOWS before voice lifecycle repairs.


## EXEC-CLOSURE-2026-10-26: W2.S01

Capture late-result guards, bounded finalization, review/upload and multi-source unsaved protection implemented; real browser MediaRecorder captured synthetic audio.

Implementation COMPLETE; checks PASS: 47 frontend tests including lifecycle regressions; browser/audio PARTIAL: real synthetic capture; native STT item error; owner UAT PENDING. Pending: Physical microphone and full exception matrix; native recognition accuracy and owner UAT. Next: Read W2.S02 and complete desk replay verification.


## EXEC-CLOSURE-2026-10-26: W2.S02

Scoped media list, private authenticated blob player and original/submitted transcript comparison implemented; actual stored browser recording plays in desk UI.

Implementation COMPLETE; checks PASS: uncached PostgreSQL media scope/commit integration; browser/audio PASS synthetic: private desk player advances; human audio UAT pending; owner UAT PENDING. Pending: Full role/browser failure matrix, retention policy and owner audible UAT. Next: Read W2.S03 and publish synthetic pipeline results.


## EXEC-CLOSURE-2026-10-26: W2.S03

Native browser fixture lab and real synthetic stream capture/STT/TTS checks executed; item misrecognition preserved for review, then explicit correction reached runner completion.

Implementation COMPLETE: synthetic evaluation tooling; checks PASS: live Groq STT/media/commit/runner API flow; browser/audio PARTIAL: Chrome TTS events PASS; STT towels-to-tables FAIL; explicit correction completed; owner UAT PENDING. Pending: Physical mic, all F3 failure cases, native-language review and owner UAT. Next: Read W3.S01 and WORKFLOWS; implement revision-safe conversational confirmation.


## EXEC-CLOSURE-2026-10-26: W3.S01

Implemented current-summary/revision spoken confirmation, correction re-analysis, media gate and cancellation guards in existing shared pipeline.

Implementation PARTIAL: native spoken review/confirmation and lifecycle implemented; checks PASS: 19 focused frontend tests; production build; browser/audio PENDING: interactive real microphone dialogue; owner UAT PENDING. Pending: Automatic server fallback parity; actual interactive native mic/echo/correction UAT. Next: Read W3.S02 and evaluate exact audio archive prerequisites.


## EXEC-CLOSURE-2026-10-26: W3.S02

Audited native speechSynthesis and server synthesizer boundaries; retained truthful caller-only archive notice.

Implementation PARTIAL: private caller archive; exact assistant audio BLOCKED; checks PASS: W2 private media integration and hash replay; browser/audio PARTIAL: caller player verified; no original assistant bytes; owner UAT PENDING. Pending: A1 requires actual audio-returning TTS, ordered assistant segments and private combined replay; native TTS events cannot satisfy R09. Next: Read W3.S03; verify independent Call-source shared pipeline.


## EXEC-CLOSURE-2026-10-26: W3.S03

Executed real synthetic audio through configured provider and Call-source shared intake, replay and runner completion without fabricated speech recognition.

Implementation PARTIAL: local Call API evaluation completed; checks PASS: live Groq STT/QR_CALL/media/commit/runner report; browser/audio PENDING: full interactive Call and exact two-sided replay; owner UAT PENDING. Pending: F4 interactive audio matrix, A1 exact archive, native-language/device/owner UAT. Next: Read W4.S01 from disk and finish independent operational controls.


## EXEC-CLOSURE-2026-10-26: W4.S01

Implemented scoped paginated ticket queries/date controls and repaired compound SLA resolution, completed-only MTTR and obsolete-cycle/terminal guards.

Implementation PARTIAL: server inbox cohort/pagination and timing repairs implemented; checks PASS: uncached Go/PostgreSQL; 2 inbox tests; build; browser/audio PENDING: current operational controls review; owner UAT PENDING. Pending: General structured post-save correction; configurable hold pause; expanded browser matrix; manual UAT. Next: Read W4.S02 and complete internal notification delivery/role verification.


## EXEC-CLOSURE-2026-10-26: W4.S02

Implemented scoped internal notification delivery and role guards; migration 012 applied in guarded synthetic test DB; confirmed notification/read versus task-ack separation and all-role page hierarchy.

Implementation PARTIAL: scoped in-app notifications, safe recipient backoff/deduplication, forward migration 012 and desk-role guards implemented; checks PASS: uncached Go/PostgreSQL notification and migration regressions; 21/21 direct permission checks; frontend 14 suites/57 tests and build; browser/audio PARTIAL: Admin, Supervisor, Operator and Runner local surfaces inspected; date range narrowed 20 to 3; owner UAT pending; owner UAT PENDING. Pending: Approved help/retention/SLA policy inputs, external channel policy, owner manual UAT and additional notification settings acceptance. Next: Read W4.S03 from disk; inventory per-locale implementation and quality evidence, keeping unsupported combinations honest.


## EXEC-CLOSURE-2026-10-26: W4.S03

Audited and tested the selector/locale map and recorded a 23-locale per-layer evidence inventory. Confirmed selector presence is not product language support; English-only browser evidence includes an item-recognition failure.

Implementation PARTIAL: 23-target locale mapping/persistence/RTL metadata implemented; no UI/question translations; locale acceptance inventory added; checks PASS: 23 unique target locale mappings, fallback and RTL tests; frontend 14 suites/57 tests and optimized build; browser/audio PARTIAL: English native Chrome STT/TTS exercised; STT misrecognized towels as tables; TTS events observed; 22 non-English target locales NOT_RUN; owner UAT PENDING. Pending: Native-reviewed UI and question translations, rights-cleared/native-reviewed audio corpora, per-language STT/TTS/browser/provider evaluations and owner review. Next: Read W4.S04 and complete the all-role/reference UI review; carry all locale owner tests as PENDING.


## EXEC-CLOSURE-2026-10-26: W4.S02

Implemented scoped internal notification delivery and role guards; migration 012 applied in guarded synthetic test DB; confirmed notification/read versus task-ack separation and all-role page hierarchy.

Implementation PARTIAL: scoped in-app notifications, safe recipient backoff/deduplication, forward migration 012 and desk-role guards implemented; checks PASS: uncached Go/PostgreSQL notification and migration regressions; 21/21 direct permission checks; frontend 14 suites/57 tests and build; browser/audio PARTIAL: Admin, Supervisor, Operator and Runner local surfaces inspected; date range narrowed 20 to 3; owner UAT pending; owner UAT PENDING. Pending: Approved help/retention/SLA policy inputs, external channel policy, owner manual UAT and additional notification settings acceptance. Next: Read W4.S03 from disk; inventory per-locale implementation and quality evidence, keeping unsupported combinations honest.


## EXEC-CLOSURE-2026-10-26: W4.S03

Audited and tested the selector/locale map and recorded a 23-locale per-layer evidence inventory. Confirmed selector presence is not product language support; English-only browser evidence includes an item-recognition failure.

Implementation PARTIAL: 23-target locale mapping/persistence/RTL metadata implemented; no UI/question translations; locale acceptance inventory added; checks PASS: 23 unique target locale mappings, fallback and RTL tests; frontend 14 suites/57 tests and optimized build; browser/audio PARTIAL: English native Chrome STT/TTS exercised; STT misrecognized towels as tables; TTS events observed; 22 non-English target locales NOT_RUN; owner UAT PENDING. Pending: Native-reviewed UI and question translations, rights-cleared/native-reviewed audio corpora, per-language STT/TTS/browser/provider evaluations and owner review. Next: Read W4.S04 and complete the all-role/reference UI review; carry all locale owner tests as PENDING.


## EXEC-CLOSURE-2026-10-26: W4.S04

Completed the local reference/role review; fixed raw source enum labels and redundant repeated card descriptions. Verified source filter labels, date range results, expanded timing/timeline/recording fields and caller QR page.

Implementation PARTIAL: all five role surfaces inspected; inbox source labels and duplicate card text repaired; checks PASS: full frontend 14 suites/57 tests; optimized build; existing uncached Go/PostgreSQL and 21-check permission evidence retained; browser/audio PARTIAL: Admin, Supervisor, Operator, Runner and Room 203 caller inspected; no new request submitted; full flow/device/UAT matrix pending; owner UAT PENDING. Pending: Responsive/keyboard/modal acceptance, complete four-flow rerun after all changes, six-reference visual checklist and owner manual UAT. Native STT error and exact two-sided Call archive remain open. Next: Read W5.S01, W5 phase, WORKFLOWS and relevant security/media design sections from disk; execute local hardening only and preserve manual/device UAT as pending.


## EXEC-CLOSURE-2026-10-26: W5.S01

Verified API scopes, demo-only guards, session revocation/expiry and isolated database/private-media backup integrity; added staff and caller session expiry regression.

Implementation PARTIAL: role/site/caller/media/session boundaries and demo guards verified; local DB and private media backup/recovery rehearsal completed; checks PASS: full uncached Go/PostgreSQL suite; 21/21 direct permission checks; staff/caller revoke and expiry integration; isolated DB restore counts and 3/3 media hashes match; browser/audio PARTIAL: local role surfaces reviewed; synthetic QR caller page reachable; physical device/network/audio and owner UAT pending; owner UAT PENDING. Pending: Approved recording notice/retention/delete policy, hospital help/SLA policy, operational observability review and owner manual UAT. Physical device acceptance is W5.S02. Next: Read W5.S02 and its current evidence from disk; inspect device-neutral/network-recovery behavior and record actual physical Android/iOS checks as NOT_RUN if devices are unavailable.


## EXEC-CLOSURE-2026-10-26: W5.S02

Verified desktop browser QR caller controls and linked the real synthetic Chrome/Groq recording and Call pipeline evidence; documented device/network matrix without claiming physical acceptance.

Implementation PARTIAL: desktop Chrome QR/caller path and inherited synthetic audio pipeline reviewed; Android/iOS remain untested; checks PASS: uncached full Go/PostgreSQL suite; frontend 14 suites/57 tests; synthetic voice lifecycle/component cases retained; browser/audio PARTIAL: localhost caller page and all role surfaces reviewed; Chrome STT item error remains; Android/iOS, offline and physical mic UAT NOT_RUN; owner UAT PENDING. Pending: Physical Android Chrome/iOS Safari, permission/background/reconnect/mobility tests; human audible TTS review; interactive Call acceptance; owner UAT. Next: Read W5.S03 and reconcile all current workflow requirements, source evidence and UAT cases into the final handover.


## EXEC-CLOSURE-2026-10-26: W5.S03

Reconciled R01-R17 against WORKFLOWS, CASES, COVERAGE and W4/W5 evidence; corrected stale replay and F3/F4 claims, refreshed roadmap and W5 state, and recorded UAT cases as pending.

Implementation PARTIAL: local runbook/evidence reconciled; unsupported modes and acceptance gates documented; checks PASS: active documentation/reference reconciliation; inherited full Go/PostgreSQL and frontend suites PASS; browser/audio PARTIAL: desktop role/caller review recorded; physical device, human audio and owner UAT pending; owner UAT PENDING. Pending: Owner UAT; Android/iOS; physical microphone audibility; interactive Call and exact assistant audio archive; hospital notice/retention/help/SLA policy; deployment remain open. Next: After W5 phase handover, resume W1.S02 and close only feasible local staffing/catalog gaps under existing authorization.


## EXEC-CLOSURE-2026-10-26: W1.S02

Extended assignment roster response with per-skill expiry data and added an individual optional validity control for each selected skill; backend stores each expiry independently and preserves legacy scalar API compatibility.

Implementation PARTIAL: profile/duty/shift/zone/capacity controls and individual skill validity editing implemented; staff/team CRUD needs site-scoped data model; checks PASS: guarded PostgreSQL distinct skill-expiry regression; uncached full Go suite; frontend 14 suites/57 tests; optimized build; browser/audio PENDING: changed profile editor browser acceptance; owner UAT PENDING; owner UAT PENDING. Pending: Admin browser edit and owner UAT; staff/team create/rename are schema-dependent because legacy staff/team records are global rather than site-scoped. Next: Read W1.S03, inspect exception/assignment code and close the feasible supervisor no-ack/exception presentation under existing local synthetic scope.


## EXEC-CLOSURE-2026-10-26: W1.S03

Extended Operations Dashboard counts and Attention Needed with open assignments in ASSIGNED status lacking acknowledged_at, linked to ticket detail for supervisor review/reassignment. No deadline or escalation was invented.

Implementation PARTIAL: manual owner handoff and pending-acknowledgement dashboard visibility implemented; policy timeout/escalation is unconfigured; checks PASS: guarded PostgreSQL QR assignment/dashboard assertion; dashboard UI component; full Go suite; frontend 15 suites/58 tests; optimized build; browser/audio PENDING: supervisor dashboard/reassignment browser UAT; owner UAT PENDING; owner UAT PENDING. Pending: Human/owner browser review; hospital policy for acknowledgement deadline and automatic escalation; remaining supervisor exception acceptance. Next: Read W1.S04 and test the current manual/typed workflow matrix and role consistency; preserve all owner UAT as pending.


## EXEC-CLOSURE-2026-10-26: W1.S04

Ran current Chrome F1-01 and F2-02 using local synthetic P4 accounts. Both confirmed requests routed to Demo Linen A, completed through ACK/start/resolve, and caller tracking showed COMPLETED; F2 asked only missing quantity and retained trusted Room 203 plus catalog unit. Added one Room 203 QR binding because no cached link existed in this browser. No code or fixture edits.

Implementation PARTIAL: shared workflow; current manual and typed QR representatives completed through runner and caller tracking; checks PASS: existing core suite and assignment integration; previously recorded full Go/PostgreSQL, frontend suite and optimized build remain valid for their changed slices; browser/audio PARTIAL: current Chrome F1-01 and F2-02 synthetic end-to-end PASS; remaining matrix and role parity NOT_RUN; owner UAT PENDING. Pending: F1-02..04, F2-01/F2-03..06, X01..X08, D01..D06, O01/O02 role/card parity, narrow viewport, unsaved-navigation and owner UAT remain pending. Next: Read W2.S01 and the W2 phase, workflow, technical design and relevant UI specification; verify existing browser-recording evidence before making changes.


## EXEC-CLOSURE-2026-10-26: W2.S01

Reviewed and repeated current browser evidence. Focused capture-panel and Go service tests passed. Chrome native STT again changed synthetic towels to tables while capturing WebM/Opus; TTS start/end events were not reproducible on this browser run. No app defect beyond the recorded recognition accuracy and TTS evidence inconsistency established; no code changed.

Implementation COMPLETE: capture, state guards, inactivity stop and editable caller review are implemented; checks PASS: VoiceNoteCapturePanel focused suite 7/7; go test -count=1 ./service PASS; browser/audio PARTIAL/FAIL: actual Chrome synthetic-audio STT repeated towels?tables (49,526 bytes); native TTS callback checks were inconsistent END_WITHOUT_START, versus earlier START_AND_END evidence; no audible-device claim; owner UAT PENDING. Pending: Owner UAT; physical mic and audio audibility; reproducible TTS start; native STT accuracy; complete F3 failure matrix and device/language coverage. Next: Read W2.S02 and verify authorized private desk recording playback, source/transcript display and scope evidence.


## EXEC-CLOSURE-2026-10-26: W2.S02

Reopened persisted synthetic ticket HD-2EB6C136D668 as Operator. Verified request source, automatic owner, location, item/quantity, clocks, lifecycle timeline and original/submitted text; authenticated player loaded and advanced through the 3-second audio. No playback bytes or user data were exported.

Implementation COMPLETE: private durable media upload/linkage and authorized detail playback are implemented; checks PASS: uncached PostgreSQL media scope/commit integration in prior evidence; current go test -count=1 ./service PASS; browser/audio PARTIAL: Operator loaded persisted recording, player advanced 0:00?0:03 and transcript comparison matched; output-device audibility and denial-role UI UAT not established; owner UAT PENDING. Pending: Owner audible UAT, human listening assessment, wrong-site/role browser denial matrix, retention policy, broader upload/retry failure cases. Next: Read W2.S03 and reconcile the real provider/API pipeline plus native Chrome evidence, keeping STT/text/audio outcomes distinct.


## EXEC-CLOSURE-2026-10-26: W2.S03

Reconciled prior synthetic provider/API end-to-end evidence with fresh Chrome checks and private persisted media playback. Prior Groq synthetic STT pipeline completed, but this browser run again misrecognized towels as tables; a prior explicit correction saved and completed a request. TTS start/end success is inconsistent across runs. Kept provider, native STT, media, request lifecycle and audibility claims separate.

Implementation COMPLETE: synthetic evaluator and end-to-end recorded-request pipeline evidence exist; checks PASS: prior actual Groq STT/media upload/confirmed commit/assignment/runner/tracking and private replay report; current focused panel/service suites PASS; browser/audio PARTIAL: real Chrome capture and review pipeline were exercised; this follow-up repeated native STT towels?tables FAIL and inconsistent TTS callbacks; previous correction path and saved request remain evidence, not blanket STT pass; owner UAT PENDING. Pending: F3-01..08 owner UAT; native STT item accuracy; reliable TTS start and audible output; physical microphone/device/network/language acceptance; synthetic provider replay not repeated during this follow-up. Next: Read W3.S01 and W3 phase, WORKFLOWS and current Call controller/provider evidence; inspect current code before choosing any architecture or implementation change.


## EXEC-CLOSURE-2026-10-26: W2.S03

Reconciled prior synthetic provider/API end-to-end evidence with fresh Chrome checks and private persisted media playback. Prior Groq synthetic STT pipeline completed, but this browser run again misrecognized towels as tables; a prior explicit correction saved and completed a request. TTS start/end success is inconsistent across runs. Kept provider, native STT, media, request lifecycle and audibility claims separate.

Implementation COMPLETE: synthetic evaluator and end-to-end recorded-request pipeline evidence exist; checks PASS: prior actual Groq STT/media upload/confirmed commit/assignment/runner/tracking and private replay report; current focused panel/service suites PASS; browser/audio PARTIAL: real Chrome capture and review pipeline were exercised; this follow-up repeated native STT towels?tables FAIL and inconsistent TTS callbacks; previous correction path and saved request remain evidence, not blanket STT pass; owner UAT PENDING. Pending: F3-01..08 owner UAT; native STT item accuracy; reliable TTS start and audible output; physical microphone/device/network/language acceptance; synthetic provider replay not repeated during this follow-up. Next: Read W3.S01 and W3 phase, WORKFLOWS and current Call controller/provider evidence; inspect current code before choosing any architecture or implementation change.


## EXEC-CLOSURE-2026-10-26: W3.S01

Reviewed current Call controller, shared draft and revision handling. Focused three-suite run passed 20 tests. No full browser dialogue was run because the live Call panel requires an actual speech turn and no approved injection path exists; no code defect established.

Implementation PARTIAL: browser Call controller and shared revision-safe draft integration implemented; checks PASS: 3 focused suites / 20 BrowserCallPanel, VoiceCallPanel and DraftIntakeWorkspace tests; browser/audio PARTIAL: controller state verified by tests; interactive caller speech not run; current Chrome STT/TTS limitations recorded in W2 follow-up; owner UAT PENDING. Pending: Interactive mic dialogue, actual caller speech, spoken summary confirmation, echo/late-result/device recovery and owner UAT remain pending. Next: Read W3.S02 and verify the exact two-sided archive requirement against available TTS output, provider configuration and current evidence.


## EXEC-CLOSURE-2026-10-26: W3.S02

Compared active A1/R09 contract with browser speechSynthesis and configured server speech boundaries. Browser synthesis gives text/events only; current persisted Call archive contains caller bytes plus assistant text/turn metadata. No approved/configured audio-returning assistant TTS source or archive consent contract is present.

Implementation PARTIAL: caller audio is stored and replayable; exact assistant audio archive is not implemented; checks PASS: prior scoped private media and hash/replay integration; no new archive test because no assistant audio source is configured; browser/audio PARTIAL: caller recording player loaded and advanced; no original assistant audio bytes exist for playback; owner UAT PENDING. Pending: A1 exact archive BLOCKED pending an approved/configured audio-returning assistant TTS source and corresponding archive/consent contract; owner UAT remains pending. Next: Read W3.S03 and reconcile Call-source API evidence against the completed ticket and exact limits of synthetic versus interactive Call acceptance.


## EXEC-CLOSURE-2026-10-26: W3.S03

Reconciled the actual synthetic QR_CALL report and completed Call assistant ticket HD-84A26EE8EB2F with the current controller test results. Source path reached an assigned/completed Room 203 linen request; this remains API/provider evidence rather than interactive browser Call acceptance.

Implementation PARTIAL: shared Call-source provider/API pipeline is implemented; interactive browser Call remains unaccepted; checks PASS: prior real synthetic Groq Whisper QR_CALL/media/commit/runner pipeline report; current Call controller focused tests PASS 20/20; browser/audio PARTIAL: completed Call assistant ticket/source verified in Operator list; no interactive real-mic dialogue or exact two-sided replay; owner UAT PENDING. Pending: F4-01..08 interactive audio/owner UAT, exact archive A1, device/language coverage, echo/late recognition, retry and same-key network-ambiguity acceptance remain pending. Next: Read W4.S01 and owning phase before reviewing ticket controls, SLA timing and dashboard metrics.


## EXEC-CLOSURE-2026-10-26: W4.S01

Reviewed W4.S01 scope and current completed Operator detail HD-2EB6C136D668. Verified per-ticket source/owner/location/item/timeline/TAT labels and synthetic-policy clock facts. Attempted Overview navigation but browser controller timed out; no fresh dashboard result claimed. No code changed.

Implementation PARTIAL: server inbox filtering/pagination, ticket timing and SLA/MTTR integrity repairs are implemented; structured correction and hold-pause policy remain open; checks PASS: prior uncached Go/PostgreSQL regressions, 2 focused inbox tests and optimized build; current detail review introduced no code changes; browser/audio PARTIAL: current Operator detail/source/timing/timeline/synthetic clocks reviewed; dashboard navigation timed out in browser tooling; existing all-role review is historical evidence; owner UAT PENDING. Pending: Structured post-save correction with reason/version; approved/configurable hold-pause rule; current dashboard cohort/drill-down and all-role controls; modal/responsive and owner UAT. Next: Read W4.S02 and verify the actual policy/permission/delivery scope using prior direct-API and migration evidence; do not invent hospital help, retention or SLA values.


## EXEC-CLOSURE-2026-10-26: W4.S02

Reconciled the current permission/session spec with the prior synthetic direct-API and four-role evidence. In-app notification, dedup/backoff, forward-only migration and desk-role guards are implemented. Hospital help wording, retention and SLA policy remain absent; the browser-control timeout prevented a fresh pass in this follow-up.

Implementation PARTIAL: scoped internal notifications, recipient retry/deduplication, migration 012 and desk-role guards implemented; checks PASS: existing uncached notification/migration Go/PostgreSQL regressions; 21/21 direct permission checks; frontend 14 suites/57 tests and optimized build; browser/audio PARTIAL: existing dated Admin/Supervisor/Operator/Runner review and notice/read separation retained; no external notification sent; owner UAT PENDING. Pending: Approved help/retention/SLA policy inputs, broader notification settings acceptance and owner UAT; no external channel behavior or recipient was tested/sent. Next: Read W4.S03 and update only English locale evidence supported by the fresh browser sample; leave all untested locales and owner UAT pending.


## EXEC-CLOSURE-2026-10-26: W4.S03

Reconciled 23-locale inventory with latest native browser evidence. English row now records two identical towels-fixture STT samples with item substitution, and four TTS attempts total with mixed event results; no human reviewer/audibility. Other 22 locales remain untested. No translations, credentials or language enablement changed.

Implementation PARTIAL: 23 locale mappings, preference persistence and RTL metadata implemented; UI/question translations and locale enablement remain absent; checks PASS: prior 23-locale mapping/fallback/RTL and frontend 14 suites/57 tests/build; current evidence inventory updated with repeated English sample only; browser/audio PARTIAL/FAIL: English synthetic Chrome STT two runs, 0 fully correct structured slots (towels to tables); 3 current TTS attempts END_WITHOUT_START versus 1 earlier start/end; 22 non-English locales NOT_RUN; owner UAT PENDING. Pending: Native reviewed UI/questions, rights-cleared multi-locale audio and transcripts, provider/browser/locale quality thresholds, translation and owner/device UAT. Next: Read W4.S04 and reconcile reference/role findings and current workflow follow-up without claiming full matrix acceptance.


## EXEC-CLOSURE-2026-10-26: W4.S04

Reconciled six-reference/all-role acceptance scope with existing role review and fresh Operator detail facts. Current detail matches source/assignment/owner/location/timeline/timing hierarchy for one recorded request. Browser tooling timed out on Overview navigation; no full flow or responsive/mode pass inferred.

Implementation PARTIAL: shared reference hierarchy and source labels already implemented; all-role review exists; responsive/focus/full case matrix remains open; checks PASS: prior frontend 14 suites/57 tests and optimized build; existing Go/PostgreSQL and 21 direct permission checks retained; browser/audio PARTIAL: prior dated Admin/Supervisor/Operator/Runner/Room203 review; this follow-up examined one Operator detail; Overview navigation timed out; no all-flow/current visual pass claimed; owner UAT PENDING. Pending: Full F1/F2 current matrix and F3/F4 actual audio; empty/partial dashboard and drill-down; modal/focus/keyboard/mobile review; six-reference matrix and owner UAT. Next: Read W5.S01, W5 phase, WORKFLOWS and relevant security/media design sections; continue only local hardening checks and preserve deployment/device UAT as pending.


## EXEC-CLOSURE-2026-10-26: W5.S01

Reconciled current hardening session against existing guarded role/media/session/demo evidence and isolated database/media restore checks. No additional secrets/configuration were read or changed, and no fresh backup/restore was required.

Implementation PARTIAL: local role/site/caller/media/session boundaries and demo guards tested; isolated DB/private-media recovery rehearsal exists; checks PASS: prior full Go/PostgreSQL suite; 21/21 direct permission checks; staff/caller revoke and expiry integration; isolated restore counts and 3/3 media hashes; browser/audio PARTIAL: prior local role surfaces reviewed; current synthetic caller/detail available; physical devices/network/audio and owner UAT pending; owner UAT PENDING. Pending: Approved notice/retention/delete/help/SLA policy, observability review, physical-device acceptance and owner UAT. Next: Read W5.S02 and device rehearsal evidence; keep unavailable physical Android/iOS evidence explicitly NOT_RUN.


## EXEC-CLOSURE-2026-10-26: W5.S02

Reconciled the device rehearsal matrix with current W2 browser follow-up. Desktop synthetic capture/STT is partial and repeated item-misrecognition remains; native TTS events are mixed. Android Chrome/iOS Safari and physical network/audio are NOT_RUN. No mic permission, pilot or live scope was exercised.

Implementation PARTIAL: desktop QR caller and shared synthetic voice pipelines are exercised; physical-device/network acceptance remains unrun; checks PASS: prior uncached Go/PostgreSQL suite; frontend 14 suites/57 tests and voice lifecycle cases; current focused voice/call suites and Go service suite PASS; browser/audio PARTIAL/FAIL: desktop synthetic voice tested; towels?tables STT repeated; TTS event success is inconsistent; no physical mic, Android/iOS, offline/reconnect or audible-device UAT; owner UAT PENDING. Pending: Physical Android/iOS browser, QR, mic permission, background/resume, offline/reconnect, actual audio audibility and owner UAT. Next: Read W5.S03 and update the final handover from current phase/session evidence; keep all owner UAT and policy/device/deployment gates pending.


## EXEC-CLOSURE-2026-10-26: W5.S03

Updated the W5 handover to reflect current W1-W4 browser/tests, repeated Chrome STT item failure, inconsistent TTS events, interactive Call/A1 archive gap, W4 policy/correction gaps and the next W1.S04 browser matrix. Preserved owner UAT separately; no deployment or production claim.

Implementation PARTIAL: current workflow evidence and runbook handover reconciled; owner UAT, physical devices, policy, exact Call archive and deployment remain open; checks PASS: prior active documentation/reference audit and inherited Go/PostgreSQL/frontend suites; full final verification will run after this ledger update; browser/audio PARTIAL: two fresh F1/F2 representatives and private media replay recorded; native STT failed item accuracy, TTS callbacks inconsistent, interactive Call/device UAT pending; owner UAT PENDING. Pending: Run final docs validator and full required code suites; owner UAT, Android/iOS, physical mic/audibility, interactive Call, exact audio archive, native-language tests, approved policy and deployment remain pending. Next: Run Sync-Execution-Status and Validate-Docs, then the full Go/PostgreSQL and frontend suites/build; correct any documentation or test failures and publish the next exact session.


## EXEC-CLOSURE-2026-10-26: final verification reconciliation

Corrected the current scenario registry count to 50; reconciled BOARD and W5 handover to W1.S04 as the next local browser matrix; recorded full Go suite PASS, frontend 15 suites/58 tests PASS, optimized frontend build PASS and documentation validator PASS. Browser-control recovery failed at tool initialization, so remaining current browser cases and all owner UAT remain pending. W1-W5 stay PARTIAL; repeated Chrome STT item error, inconsistent TTS callbacks, Call archive/configuration, policy, physical-device and deployment gates remain open.


## Documentation consolidation — 26 October 2026

Created `docs/MASTER_PLAN.md` as the single active source for the four product workflows, W1-W5 phase/session plan, current implementation and code/browser/audio results, 50 acceptance cases and owner UAT. Merged the workflow contract, BOARD/COVERAGE/ROADMAP/ACCEPTANCE_MAP/CASES trackers and 22 phase/session files into that master. Active markdown guidance dropped from 37 files to 10; the prior trackers remain together in one clearly marked archive snapshot. Moved the plan status JSON into the archive and stripped result/status fields from the machine-readable scenario inputs. Updated root agent instructions and focused-spec links; retired scripts that previously regenerated duplicate trackers. No application, runtime data, provider, credential, database or deployment change was made. Owner UAT remains PENDING for all 50 cases.

## Current implementation continuation — 26 October 2026

Ran the local synthetic typed QR API flow against Groq through commit, runner ACK/start/resolve, caller completion, operator visibility and a role-denial check. Full Go unit tests, guarded P4 PostgreSQL service tests, frontend 15 suites/58 tests, optimized build and docs validation passed. Discovered two guarded PostgreSQL integration tests left unique site/staff/team fixtures behind; added test-scoped cleanup to both and ran them against `hospital_desk_p2_test` successfully. Added `UNABLE_TO_SERVE` reservation-release coverage and same-key commit retry assertions. Updated MASTER_PLAN case results for D03/D04 PASS and D05/D06/X07 PARTIAL, plus F2-02/W1.S03/W1.S04/W5.S03 evidence. No application behavior, migrations, credentials, seed, existing request rows or server process were changed. Owner UAT remains PENDING for all 50 cases. Next: continue W1.S02 implementation gaps, then W4.S01/W4.S03, keeping policy, exact assistant-audio archive and physical-device acceptance blocked until prerequisites exist.

## W1.S02 — site-scoped dispatch duty — 26 October 2026

Added migration 013, moved roster/profile/eligibility/heartbeat duty reads and edits to the site profile, and added a two-site regression. Guarded PostgreSQL integration testing also exposed notification-worker interference with synthetic cleanup, so the test delivery pass is site-scoped and cleanup quiesces only its own outbox rows. Full Go suite and guarded W1 assignment integrations pass. W1.S02 remains PARTIAL: safe staff/team CRUD and Admin browser review remain open; UAT remains PENDING. Evidence: site-duty closure (W1-site-scoped-duty-2026-10-26.md).

Follow-up W1.S02, 26 October: guarded TestApplyDurableIntakeAndVoicePostgres passed with a single-connection pool and repeat application of migration 013. Full guarded service suite passed. See site-duty closure (W1-site-scoped-duty-2026-10-26.md).

## W2.S01 — optional stateless Record STT suggestion — 26 October 2026

Added caller-authorized WAV transcription for the Record review flow using the configured STT provider, with no persisted voice-session transcript. The server suggestion fills only untouched/unsubmitted text; provider failures and caller edits preserve the current text/audio. Existing Groq-only credentials now select Groq when no provider is explicitly set. Added WAV/API/component/provider-config tests and explicit Record consent wording. Frontend 16 suites/62 tests, Go suite, guarded PostgreSQL integrations and optimized build pass. No live provider call or browser audio acceptance was performed. Evidence: Record STT fallback (W2-record-stt-fallback-2026-10-26.md).

## W1.S03 — synthetic no-ack exception coverage — 26 October 2026

Extended the guarded QR-to-runner scenario so the synthetic response deadline becomes overdue while the runner has not acknowledged. It proves pending-ack dashboard visibility, a deduplicated and demo-labelled supervisor breach notice, and preservation of exactly one current owner; the alert does not silently reassign work. Scheduler execution is site-scoped for deterministic tests while production remains all-sites. D06 system result is PASS; owner UAT and policy approval remain PENDING. Evidence: no-ack exception (W1-no-ack-policy-2026-10-26.md).

Follow-up W2.S01: final full frontend regression is 16 suites / 64 tests after adding provider-failure transcript preservation coverage; backend full Go suite, guarded PostgreSQL service/migration tests and optimized build passed. See Record STT fallback (W2-record-stt-fallback-2026-10-26.md).

## W1.S02 � site-scoped team catalog � 26 October 2026

Added migration 014 with site-owned team labels/department/zone/active state and composite references from assignment profiles/routes. Added admin-scoped team list/create/update, optimistic conflict detection, duplicate-name protection, in-use deactivation guard and profile-to-team selection. Roster, dispatch selection and ticket assignment labels now resolve the current site's team label. Synthetic seed writes site mappings before assignments. Full Go suite, guarded PostgreSQL team/assignment and migration checks, frontend 16 suites/64 tests and optimized build passed. W1.S02 remains partial for staff identity/account onboarding and Admin browser review; owner UAT remains pending. Evidence: team catalog (W1-site-team-catalog-2026-10-26.md).

## W4.S01 � task corrections and policy-controlled hold clock � 26 October 2026

Added a Supervisor/Admin correction path for summary, instructions and quantities on open unassigned tasks. It uses expected ticket/task versions, requires a reason, preserves original caller text, updates ticket/task atomically and records before/after values in ticket timeline audit details. Active-owner tasks, stale versions, terminal states and runner/operator attempts are rejected. Added migration 016 for an opt-in SLA resolution pause while all unresolved tasks are on hold; default is off, due times shift on resume, and each pause/resume is deduplicated and recorded. Full Go suite, guarded PostgreSQL correction/hold/migration tests, frontend 16/64 and optimized build passed. W4.S01 remains partial for dashboard cohorts, broader restart/timezone matrix, approved policy and browser/UAT review. Evidence: correction and hold clock (W4-corrections-and-hold-clock-2026-10-26.md).

## W2.S01/S03 — Record recovery coverage — 26 October 2026

Expanded VoiceNoteCapturePanel coverage from 10 to 14 cases: microphone denial, unsupported recognition and typed recovery, recorder error with partial audio/transcript preservation, and text-only submission after upload failure. Fixed finalization so a synchronous recorder-error callback cannot lose its honest error notice. Focused suite passes 14/14; full frontend passes 16 suites/68 tests; optimized build and docs validator pass. W2 remains PARTIAL because observed Chrome STT accuracy, live-provider/audio evidence, desk replay, human-language review and owner UAT remain open. Evidence: Record recovery checks (W2-record-recovery-tests-2026-10-26.md).

## W4.S01 — dashboard cohort assertions — 26 October 2026

Strengthened the guarded QR-to-runner PostgreSQL integration to verify dashboard pending-ack, completed and reopened states, status cohort counts, measured completed resolution, supported 90-day range and site timezone. The targeted disposable-database service test passes. No dashboard implementation or data changed. Browser visual/filter/drill-down review and owner UAT remain pending. Evidence: dashboard cohort regression (W4-dashboard-cohort-regression-2026-10-26.md).

Dashboard component coverage — 26 October 2026: Added date-range reload, refresh-error preservation and explicit empty-cohort/no-average component checks. The Dashboard suite is 4/4 and full frontend is 16 suites/71 tests. See dashboard cohort regression (W4-dashboard-cohort-regression-2026-10-26.md).

W4.S01 timezone regression — 26 October 2026: Extended the guarded dashboard integration with Asia/Kolkata local-day checks. Future local-day SLA deadlines are not due today or overdue, yesterday's deadline is overdue, and today's deadline is due today. The disposable-database integration passes. See dashboard cohort regression (W4-dashboard-cohort-regression-2026-10-26.md).

W4.S01 SLA persistence and local-day checks — 26 October 2026: The guarded synthetic assignment lifecycle now reloads paused SLA state through a fresh PostgreSQL handle, then checks Asia/Kolkata same-day, prior-day and next-day due classification. Targeted PostgreSQL integration passes. This does not claim a service-process restart or approved hospital policy. Evidence: dashboard cohort regression (W4-dashboard-cohort-regression-2026-10-26.md).

W4.S03 locale label repair — 26 October 2026: Corrected mojibake in all 23 Indian target-language native display labels and Spanish/Arabic extras. Added Unicode script assertions; the full frontend suite is 16/72 and the optimized build passes. UI and clarification translations, native-speaker review and locale speech quality remain unverified. See locale evaluation (locale-evaluation-2026-10-26.json).

## W1.S02 — scoped runner onboarding and credential boundary — 26 October 2026

Added Admin Assignment readiness -> Add runner, sharing the M04 dialog and existing profile editor. A transaction creates a fresh RUNNER identity, inactive/OFF_DUTY site profile and LOCAL login; username conflict rolls back all new records. Form errors preserve input; success/cancel clears passwords; pending controls prevent duplicate submit/dismissal. Existing credential administration now requires site membership, rejects external IdP conversion, derives scope from the Admin and revokes only the changed account's staff/intake sessions. Login/reset account locking prevents stale-password login sessions surviving reset.

Verification: eight guarded PostgreSQL account/onboarding subtests and three UI onboarding cases PASS; full Go suite PASS; frontend 17 suites/75 tests PASS; optimized build PASS. QR-to-runner/SLA integration also explicitly executed with P4 database configuration and passed. An initial integration cleanup error was corrected, and only the inspected failed-run fixtures (two sites/eight staff/one team) were removed. Existing demo credentials, requests, provider keys and server process were preserved. Updated MASTER_PLAN, UI_SPEC and TECHNICAL_DESIGN; all 50 owner-UAT cases remain pending. Before browser UAT, the new Go code needs the normal guarded server restart without reseeding. Evidence: scoped onboarding (W1-scoped-runner-onboarding-2026-10-26.md).

## W4.S01/S02 — SLA process restart and recipient coverage — 26 October 2026

Fixed SLA notices ignoring the saved ADMIN recipient role. Delivery now selects the exact configured role, retains retry on missing/inactive recipients and rejects malformed role/staff-ID payloads. Added source-cycle/ticket revalidation: obsolete/invalid intents cancel; paused/shifted-future clocks defer. New migration 017 adds explicit cancellation time/reason and disallows cancelled rows from also being delivered; the explicit startup migration chain includes it.

Executed the isolated SLA matrix in a fresh randomly named local database across 18 independent worker processes, including commit/restart handoff, uncommitted-claim rollback, fresh/expired claim leases, policy snapshots, exact-role/site/active-account exclusions, recipient recovery, deduplication and stale/held/invalid intent handling. The allocated DB cleanup passed. Full Go suite and guarded QR/SLA regression pass. The QR regression first exposed its existing fixed-23:00 future-deadline assumption after local time passed 23:00; corrected the fixture to local-day end and reran successfully. Frontend unchanged; prior 17/75 and build evidence retained. Updated MASTER_PLAN phase/session/case rows, architecture, DATA and local runbook; all owner UAT pending. No runtime restart, reseed, credential/key change or external send. Evidence: SLA worker restart/recipient closure (W4-sla-restart-recipients-2026-10-26.md). Next: W4.S03 locale resources/question support and truthful readiness state.

## W4.S03 — caller resources and native clarification — 27 October 2026

Added backend question display IDs/arguments and deterministic caller preview resources in 13 Indian languages, with explicit English fallback for nine remaining targets. Wired caller labels/common questions, matching visible/TTS message locales, safe English fallback for unknown/conflict questions and exact native review-command matching. Added native quantity digit/small-word handling and fixed negative/range input becoming positive due to hyphen splitting. No validation facts or confirmation boundary changed. Full Go suite, frontend 19/83 and optimized build pass; native/audio/browser quality and owner UAT pending. Browser connector failed initialization twice; checking isolated browser fallback for W4.S04. Evidence: locale resources (W4-locale-resources-2026-10-27.md).

## W1-W5 overnight local sweep - 27 October 2026

Continued under EXEC-OVERNIGHT-2026-10-27. Implemented caller preview locales/question metadata and signed/native quantities, fixed Record consuming the wrong stateless transcript response, shared the permitted recognition track, added native Call notice/late-result guards, restored conditional-modal opener focus, and fixed generic model uncertainty aliases stranding manual drafts in review. Manual positive quantity edits clear only their resolved flag; unrelated/multiple-target review remains. Added negative/scale/bound quantity rejection regressions. Frontend 21 suites/90 tests and optimized build PASS; full uncached Go suite with guarded PostgreSQL configuration PASS.

Actual Chrome typed typo and HVAC requests completed through assigned runners and caller reload. Compound requests retained distinct owners and reached 2/2 complete; exact 1/2 assertion remains pending. Admin Add runner created one inactive/OFF_DUTY/no-skill synthetic account; ordinary login, empty work, password clearing and direct Admin denial passed. Role 1440/390px samples, modal focus, Record capture/replay/Groq autofill, explicit microphone denial recovery, and operational read/control checks are linked in evidence. File-provider Record/Call source paths and 21/21 direct permissions passed; isolated restore/current migration ledger and nine private media hashes passed. No reseed or persisted request deletion.

Final backend restart loaded current code but the extraction smoke returned EXTRACTION_RATE_LIMITED; a bounded later manual browser recheck returned the same failure and preserved the unsaved form. Dependent manual/correction/browser cases remain pending. A restart smoke-skip switch separates database/runtime readiness from provider acceptance during quota exhaustion. Native Call network failure, TTS synthesis-failed, exact assistant archive, missing/reviewed translations, hospital policies, physical devices and all owner UAT remain explicit gaps. Reconciled all 17 session rows, their detailed records, phase/case columns, specs, data and runbook in the single MASTER_PLAN. No external message, real patient data or deployment. Evidence: 27 October local sweep (W5-overnight-2026-10-27.md).

### Final verification correction - 27 October 2026

A later full guarded run failed after the new runner was added: the legacy seed test reapplied the demo seed and counted 20 profiles against a fixed 19 expectation; the live scheduler raced an integration event-count assertion. That run is not PASS. Refactored only the importer boundary to permit a DB-injected test helper while preserving the CLI guard; the seed integration now creates/initializes/imports twice/drops its own hospital_seed_test database. A restored pre-run snapshot comparison found zero business-setting differences across nine tables; revision/heartbeat metadata was excluded, and the intentional new runner remains. No live database restore was required. Full guarded Go suite then PASS with the verified demo worker stopped; build and restart with SkipExtractionSmoke PASS. The final normal network-capable Chrome Call check recognized speech but misheard towels as tables; extraction remained rate-limited. Exact voice accuracy/dialogue is not passed. MASTER_PLAN and evidence reconciled accordingly.

## Implementation closure — 27 October 2026

Under EXEC-IMPLEMENTATION-CLOSURE-2026-10-27, implemented provider-neutral original Call archive/binding/replay, service-backed automatic turn capture and native recovery, exact-revision confirmation guards, Admin recording-policy/notice/help controls, legal holds, preview/versioned deletion/retry/audit and durable scoped orphan ownership. Migration018 added/applied without reseeding or editing earlier migrations. User keeps provider selection open and English fallback until reviewed translations; no keys/env files, provider terms, hospital durations/contact or approval were supplied by the agent.

Full frontend 26 suites/101 tests and optimized build PASS; uncached full Go suite with guarded PostgreSQL PASS while only the verified demo worker was stopped. New isolated archive/retention integration tests original fixture bytes, idempotency, scope, manifests, holds, stale versions, failed deletion and staged cleanup. Browser Admin defaults/discard/mobile, 12 non-Admin denials and caller Call notice/text recovery PASS with no page errors or policy/provider mutation. First browser role-check harness raced login; waiting for the stored exact principal corrected it without changing permissions. Rebuilt/restarted runtime passes health with extraction smoke explicitly skipped; prior quota and native speech failures are preserved.

MASTER_PLAN phase/session/case records and focused architecture/UI/data/runbook updated. Local code complete for agreed configurable/English-fallback scope; phases remain partial for actual configuration, reviewed content, live provider/device/browser acceptance and owner UAT. No real data, external send, cleanup activation or deployment. Evidence (implementation-closure-2026-10-27.md).

### Final current-schema recovery check — 27 October 2026

A new restore-through-018 rehearsal initialized a separate hospital_desk_rehearsal database from the current dump, compared source/restored counts (including all new tables and migration018 presence), and removed only that rehearsal DB. Ten current private media files copied with matching hashes; the extra file relative to the earlier nine-file snapshot predates this implementation run. Live database and original audio were not restored/deleted. Final policy UI spacing/age caption/mobile width browser check PASS after rebuild. Evidence (implementation-closure-2026-10-27.md).

## Caller task ownership visibility — 27 October 2026

User asked which team/person is assigned in /request > Your requests. Added actual site-scoped assignment team to tracking API and separate per-task team/person/status blocks above details; unknown, completed and ended assignments are labelled accurately. Focused frontend 2/2, guarded PostgreSQL assignment-to-runner-to-caller lifecycle, optimized build and rebuilt runtime PASS. Browser fixture review distinguishes visual data injection from the real PostgreSQL assertion. MASTER_PLAN/UI/technical spec updated; owner UAT pending. Evidence (caller-assignment-2026-10-27.md).

## Manual owner and spill coverage — 27 October 2026

User's Annex recorded water-spill request was correctly classified but unassigned because no seeded active worker combined Annex coverage and SPILL_CLEANUP. Extended actual manual picker/API from Admin/Supervisor to Operator, named disabled exclusions/workload/department, fixed unassigned empty-state wording and kept atomic eligibility/capacity/version/reason/audit guards. Added missing skill only to matching synthetic Housekeeping B via Admin API; preserved other profile settings. Operational seed adds that skill and three water-spill zone scenarios (18 total), with intentional hash revision recorded, no whole live reseed.

Full frontend 27/103, production build, uncached full guarded Go/PostgreSQL and focused final capacity guards PASS. Actual browser three-role picker, Operator manual assignment of HD-47339377D81B to Housekeeping B, MANUAL source, runner feed, stale rejection and Runner denial PASS. Request is left ASSIGNED, not acknowledged or resolved. First live English water classification PASS; second Hindi probe hit Groq output-token rate limit; no further live calls. Shared prompt distinguishes water cleanup/leak repair/biohazard/unknown/negative intents, with no heuristic owner bypass. Test-process dispatch pause ended; normal rebuilt runtime restored. MASTER_PLAN/specs/DATA updated, owner UAT pending. Evidence (manual-spill-2026-10-27.md).

## In-place waiting timeline — 27 October 2026

Fixed retry spam from every unsuccessful dispatch append. Additive019 stores last_assignment_attempt_at separately and preserves throttle; unchanged waiting outcome adds no event/task-version churn. Current check timestamp is scoped to current waiting interval. Shared frontend compacts older rows without audit deletion, preserving distinct tasks and real lifecycle changes. Actual existing request has 32 raw waiting records and now renders one waiting line in staff and caller history-fixture review. Full frontend27/104, build and full guarded Go/PostgreSQL PASS; normal rebuilt runtime restored. MASTER_PLAN/UI/technical/runbook updated, owner UAT pending. No provider/credential/env/reseed/lifecycle mutation. Evidence (timeline-retries-2026-10-27.md).

## Decision dataset/coverage audit — 27 October 2026

Added read-only cmd/decisionaudit using actual Go policy. V1 has11 unavailable service/zone cells, four structural coverage gaps and27 single-available cells out of40 at its explicit snapshot. Existing operational seed/live profiles were not changed. Added separate offline healthy V2 with12 fictional primary/relief staff,40 fully covered cells and62 executable routing cases, plus68 synthetic service/slot/action examples (6 bounded runtime prompt hints,38 development,24 held-out). New expiry-equals-now test exposed a defect; corrected to exclusive expiry (61/62 before,62/62 after). Backend unit/offline full suite and focused corpus/policy tests PASS, build/reload/health PASS. No frontend, database, route, patient, credential or provider mutation. PostgreSQL integration was not rerun in this audit; live semantic/native accuracy remains pending.

Recorded additional source-backed gaps: default seed mixes negative availability into normal coverage; declared reserved/workload/fairness are not imported work history; runtime WorkloadMinutes is zero; Admin catalog/static prompt/rules/routes can drift; queue priority/exception behavior needs explicit policy. Reconciled MASTER_PLAN W1 records/cases/follow-ups, DATA, technical design and runbook. Audit and reproducible evidence (decision-audit-2026-10-27.md).

## Unmapped service/manual team routing — 27 October 2026

Kept catalog-route uncertainty off the caller preview, changed unassigned caller wording to reflect a waiting state, added deduplicated in-app desk review notices for active Admin/Supervisor/Operator accounts, and added team-first/person-filtered manual assignment with server eligibility checks and actual team tracking. Frontend 27/105, optimized build, full Go suite, guarded PostgreSQL assignment/notification integration and backend build pass. No live provider/browser/UAT claim, seed/roster edit, env/key edit or external delivery. Added F2-07; owner UAT is pending. Evidence (unmapped-service-routing-2026-10-27.md).
- 27 Oct 2026: completed unmapped-service caller messaging and team-first manual assignment repair. Same-wait retries keep one UNASSIGNED event and three scoped desk notices; frontend 27/105, Go suite, guarded PostgreSQL integration, builds and docs validation passed. Managed local demo restarted at localhost:8080 with extraction smoke skipped; F2-07 owner UAT remains pending.

- 27 Oct 2026: urgency no longer blocks QR draft/commit; Routine fallback, conservative extractor guidance, caller-owned Mark urgent action, event/outbox notice and migration 020 added. Go/frontend production builds passed; migration applied without reseeding. Automated/browser tests not run; F2-07 owner UAT pending.

- 28 Oct 2026: Caller Submit/Record Submit/Call intent now auto-commits after factual blockers clear; the redundant Ready to review / Not submitted gate is removed. Unmapped service requests save with a nullable catalog service, preserve item/quantity, remain unassigned and notify active desk roles for team-first manual routing. Staff manual intake keeps review/confirm. Go and optimized frontend builds pass; tests/browser/UAT not run; managed runtime restart remains pending.

- 28 Oct 2026 follow-up: built/restarted the managed local demo with the new caller-submit behavior; elevated restart required because the previous project PID was admin-owned. New PID 14616 reports database ready. Extraction smoke was skipped, and browser/UAT remains pending.


- 28 Oct 2026: user-authorized routing expansion adds HK_ROOM_SUPPLY_DELIVERY/WATER_BOTTLE, separates Electrical from Engineering, adds IT_SUPPORT, seven active Annex runner profiles, and six assignment cases/eight request-decision cases. Guarded additive seed import preserved existing profiles/requests; backend build passed; managed demo restarted as PID 30812 and health is ready. All seven runner personas appear in the local demo listing. Model extraction, assignment browser UAT and owner acceptance remain pending.
- 28 Oct 2026 follow-up: traced bottled-water delivery through draft readiness and commit; extended the shared delivery path to retain required quantity, catalog piece unit and WATER_BOTTLE line. Backend build passed; managed demo reloaded as PID 11112, health ready, seven new runner personas still visible. Extraction smoke and browser/UAT were not run.
- 28 Oct 2026 follow-up: added readable Room supply delivery, Electrical maintenance and IT support catalog labels. Guarded additive routes refreshed without touching runner profiles; final backend restart PID 18120 is healthy, seven runner personas visible, provider smoke skipped.


## Familiar caller voice composer - 29 October 2026

Reworked Record/Call around one compact shared textarea and Submit, including missing-detail answers. Added blue Record/green Call launchers, inline recording notice, pulsing state icons/activity bars/timers, direct cancel/discard, compact replay/re-record controls and secondary conversation/recording details. Removed caller provider dropdowns and repeated voice confirmation dialogs. Browser STT remains preferred, configured recovery and original assistant audio remain capability-driven. Recorded answers attach original media at Submit; Call archive binding completes before auto-commit and the controller remains mounted through saved-result/audio finalization. Cancel restores prior typed text/source; late transcription keeps edits. Frontend 28 suites/110 tests and optimized build PASS; seven stale pre-28-Oct confirmation assertions were found at baseline and aligned with the existing automatic-submit contract. Live initial desktop/390px UI plus synthetic recording/playback/listening renders reviewed. No new actual microphone, live extraction/STT, audible TTS, backend/database/provider/env/reseed or deployment action. Owner UAT remains pending. Evidence (caller-voice-2026-10-29.md).

Clarification for the 29 Oct voice UX entry: no database schema, backend-code or seed change was made. Browser review did create one additional ordinary synthetic Annex QR binding and two caller sessions; the second opening reused the cached binding. Earlier bindings and persisted requests were preserved.

- 29 Oct documentation follow-up: initial docs validator failed on the stale pre-28-Oct operational seed digest. Reconciled only fixture-audit metadata to the already authorized/documented 8-location/8-team/12-service/26-staff/24-scenario expansion, preserving prior digest/history and all six fixture bytes. Failure proof retained in voice UX evidence.


## Staff ticket and notification hierarchy - 29 October 2026

Reorganized shared Admin/Operator/Supervisor ticket cards/list/board and grouped detail into Work & notes, Activity, Recordings & source and Request details. Actual per-task team/person/items/instructions lead; approval is primary before assignment, with allowed corrections/cancellation/recording controls secondary. Notes and loaded ticket facts survive failed saves/refreshes. Added exact-ticket/task focus and fixed compound timing so one resolved child does not stop the open-request clock. Added a single site/recipient-scoped notification provider for every staff bell/sidebar, unread/read filters, real recent-feed badge counts and role-safe arrows; Runner no longer has a duplicate inline notice inbox. Counts/read state survive errors, update only on server-confirmed reads, and ignore stale account responses. Full frontend 30/124 and final notification follow-up 7/7 plus optimized build PASS. Live three desk-role desktop, card/list/board, grouped data, keyboard/task-link, collapsed badges, Operator 390px and Runner empty/populated account representatives reviewed; tickets/notes/reads/lifecycle/roster/policy unchanged. No backend/provider/env/schema/reseed/external-message/deployment work. All owner UAT pending. Evidence (staff-ticket-ux-2026-10-29.md).


## Request terminology - 29 October 2026

Aligned user-facing language across staff request list/details, navigation, dashboard, caller tracking, runner tasks, notifications, and server error copy. Replaced the operational noun "ticket" with "request" and the summary label "issue" with "request"; details are labelled Request details. Updated the active UI specification and relevant copy assertions. Existing technical routes, API response properties, permissions and persistence names remain unchanged. No tests or browser review were run for this copy-only update. Evidence (request-language-2026-10-29.md).


## Request terminology - 29 October 2026

Aligned user-facing language across staff request list/details, navigation, dashboard, caller tracking, runner tasks, notifications, and server error copy. Replaced the operational noun "ticket" with "request" and the summary label "issue" with "request"; details are labelled Request details. Updated the active UI specification and relevant copy assertions. Existing technical routes, API response properties, permissions and persistence names remain unchanged. Frontend optimized build and backend build passed; guarded local runtime restart PID 6392 is healthy. No tests or browser review were run for this copy-only update. Evidence (request-language-2026-10-29.md).


## Request detail refresh behavior - 29 October 2026

Removed the periodic timer from request details. Inspection showed the source had no 30-second request-data polling; only displayed time/SLA labels were recalculated every 60 seconds. Clock labels now recalculate on window focus or page visibility, while request data loads on entry, after completed actions, or explicit Refresh. Frontend optimized build passed (main.f195d0ad.js). Tests and browser review were not run; backend, API, schema, provider and persisted data were unchanged. Evidence (request-detail-refresh-2026-10-29.md).

## EXEC-CALLER-TRACKING-REFRESH-2026-10-29

The supplied caller-page DevTools capture shows `/api/v1/intake/tickets` returning 401 `CALLER_SESSION_INVALID`. `DraftIntakeWorkspace` was polling that endpoint every 5 seconds, so an expired QR session generated a stream of identical failures. Removed background polling. Caller tracking now loads on page entry and refreshes after successful caller actions or an explicit user refresh. After an invalid-session response it stops trying, preserves loaded request cards, hides refresh, avoids a false empty-list message and tells the caller to scan a current hospital QR code. Refreshes after initial load no longer switch the list to a loading state. This is frontend-only; existing API/backend, QR issuance, request data and session scope are unchanged. Build result and evidence are recorded in caller tracking refresh (caller-tracking-refresh-2026-10-29.md). Tests and browser review were not run; owner UAT remains pending.
## EXEC-CROSS-PERSONA-REFRESH-AUDIT-2026-10-29

Swept caller, Admin, Operator, Supervisor, Runner, notification, demo-access and login flows for refresh churn, cross-persona authorization, stale page/query responses and false empty states. Findings and exact file scope are recorded in dated evidence (cross-persona-refresh-audit-2026-10-29.md). Caller/staff and public session-start routes now use their intended authorization only; session tokens are committed only after the initiating page is still active. Reused QR navigation resets the prior caller composer/workspace, and route/query-keyed requests cannot paint old recordings, actions or filters into a newly selected request. Runner/notification refreshes dedupe overlaps, stop while hidden and ignore stale results; the demo chooser backs off from 8 to 30 seconds while visible. Configuration and dashboard refreshes preserve last good data, while failed first loads and inbox refresh failures are labelled honestly. Demo instructions now match automatic caller submission and require explicit Refresh to see runner progress. Staff request details have no background request-data polling. Optimized frontend build PASS (`main.0043538e.js`). No tests/browser review or backend/data/provider/deployment change; owner UAT remains pending.
## EXEC-CALLER-URGENT-RECOVERY-2026-10-30

Caller priority failures are logged with the internal service error for diagnosis while the caller still receives the safe public message. The task mutation writes the factual note "Caller marked request urgent" only for routine tasks that lack a justification; possible-hazard tasks and existing justifications are preserved. Urgent-action errors are scoped to their request card and disappear after success, when refreshed data already shows urgent priority, or when the request closes. Frontend build PASS (main.5a0d09f6.js); backend build PASS using the workspace-local Go cache.

Read-only inspection of local logs found repeated HTTP 500 responses, but the running executable was built on 29 October before diagnostic logging was added. Rebuilt and restarted the guarded synthetic demo (PID 26496; health 200; no seed, migration or extraction smoke). No request was mutated, so the previous database failure cause remains unknown until a caller retry. No automated tests, API action replay or owner UAT. Evidence: ../evidence/W1/caller-urgent-recovery-2026-10-30.md.

## EXEC-SOURCE-RUNTIME-CLEANUP-2026-10-30

Consolidated local build/start/restart into one staged source pipeline with source/artifact/configuration fingerprints, health build identity and verified reuse. Removed 33 audited generated executables, one-time source-edit scripts and duplicate caches, the unmounted old Call panel/tests, two unused API wrappers and obsolete PBX/MinIO compose/config code. Fixed complete-package Docker build and entry-document cache behavior. Current browser/configured speech, archives, compatibility routes and data are preserved.

The newly active diagnostic log revealed the exact urgent 500: PostgreSQL could not infer JSON parameter $6. Reproduced it in an isolated private database, typed event/outbox parameters and passed task/ticket persistence, audit/desk notices, repeat, caller and closed guards. Removed redundant review state while retaining staff-attention signals; fixed remaining request wording and stale test/mock expectations. Updated the offline-only routing baseline to 12 services/48 coverage cells/70 passing scenarios and fixed shared-slice contamination between audit scenarios. No live seed/roster/request edit.

Verification: frontend 29 suites/119 tests PASS, full Go suite PASS, private urgency regression red/green PASS, provenance 4/4 PASS, PowerShell syntax PASS, optimized builds PASS. Managed PID 32300, build 39091b922ae42037b40a; status matches current source and artifacts after cleanup. Owner/browser/audio UAT remains pending. Evidence (source-runtime-cleanup-2026-10-30.md).

Final cleanup verification: one managed executable remains; source/runtime status is CURRENT after deletion, the frontend import graph has no unreachable application modules, and docs validation passes 17 sessions/51 pending owner cases/269 links. Broad project-stop matching is now restricted to verified paths inside this workspace.

## EXEC-VOICE-PACING-2026-10-30

Recorded the owner report that basic Type, Record and Call work. Added shared two-second Call pause tolerance for browser/service recognition and retained speech across recognition restarts. Ready Call drafts keep listening and cannot confirm/commit until End call finishes the last words/answer and recording. Use text preserves an unsent draft for shared Submit. Record retains Stop/replay/Submit and resumes recognition at pauses. Improved the player with labelled blue Play/Pause, actual seek progress and elapsed/total time, retaining re-record/discard/upload recovery.

Verification: frontend 29 suites/125 tests PASS; optimized build and canonical runtime/status PASS (PID 18228, build 7c334a87e47a05240d80; main.ec0cdbf5.js). Synthetic current playback reviewed in Chrome at desktop/390px widths; preview tab/server closed. No provider call, seed import or existing request/media mutation. Basic owner UAT is recorded at its reported scope; new pacing/End call and detailed case acceptance remain pending. Evidence (voice-pacing-2026-10-30.md).

Final attachment check: End call also awaits the latest recording-to-draft link before confirmation; a pending link is shared rather than requested twice, and a failed link keeps the request for Retry sending. The final delayed-attachment regression passes with the full 125-test suite. Runtime identity updated above to the final rebuilt source.


## EXEC-LOCAL-STARTUP-RECOVERY-2026-10-31

Recovered the original demo database on loopback port 15432 after Windows excluded 55432. Saved an 11.8 MB cold snapshot and original startup/config files before changes. Added a dedicated demo Compose service using the original external data volume, health check and restart policy, plus automatic Docker/database preflight in canonical Start. Retained strict explicit-port, loopback, synthetic site/database and production guards; optional seed/auth CLI guards recognize the new port but were not executed. Only the private connection port changed; credentials/provider settings, frontend source and request/voice/assignment workflows were preserved. Retired the standalone frontend preview on 3000; Go serves UI and API on 8080.

Verification: PowerShell syntax, guarded configuration unit test and CLI compile checks PASS; React production and Go package builds PASS; current runtime identity/health PASS; all four role API views PASS with Runner Admin denial; complete graceful database/backend stop and canonical restart PASS. Counts remain 12 requests, 12 tasks, 35 staff, 26 assignment profiles and 2 sites. Final managed PID 20836, build 9d914c1d823061fbbfe7. Additional database preflight negative checks PASS 5/5 with mocked Docker (missing volume, another writer, wrong volume, public binding, wrong port). One bounded live AI draft extraction HTTP 201 PASS; created draft discarded and session logged out, without a request commit. Browser automation host unavailable; no new browser/audio or owner-UAT result. Evidence (local-startup-recovery-2026-10-31.md).


## EXEC-STAFF-RESPONSIVE-2026-11-01

Optimized Admin/Operator/Supervisor frontend layouts for desktop, tablet portrait/landscape and mobile. Added a scoped responsive stylesheet; removed nested staff width caps/double dashboard padding; introduced content-based request/location/service/team/SLA and dashboard grids, desktop manual entry/preview and work/notes panes, compact tablet navigation and mobile labeled request/roster records. Admin/profile dialogs adapt to available width; recording policy editor/support panels use adjacent columns without a distributed blank gap. Phone drawer now locks scrolling and closes correctly when resizing directly to desktop. Existing frontend action handlers/shared shadcn components, backend code, provider configuration and persisted data remain authoritative.

Verification: 30 frontend suites/128 tests PASS, optimized React/full Go package builds PASS, canonical runtime identity PASS (PID 24260/build 87ad1b08f82758d6a49a). Headless Chrome matrix PASS: 231 views/10 viewports/3 staff roles, 20 add-location/add-runner dialog bounds/focus checks, 6 explicitly mocked missing/ready manual preview states and 8 notification/owner overlays; no document/control overflow, page errors or server 5xx observed. Requests workspace width grows 1260 to 1648px at 1920px, and 548 to 708px at 820px; cards increase 3 to 4 and 1 to 2 per row. Counts remain 12 requests, 12 tasks, 35 staff, 26 profiles and 2 sites. No real draft/request commit, policy/roster save, notification-read mutation or provider call. Physical device/browser-engine/audio and owner UAT remain pending. Evidence and screenshots (staff-responsive-layout-2026-11-01.md).

Final expanded-filter follow-up: all date/select controls remain within the viewport at 1920, 1180, 820 and 390px; 4/4 PASS. The secondary-control report now includes these four checks plus the eight notification/owner overlay checks. No saved filter/business data was changed.


## DOCS-STARTUP-REFERENCE-2026-11-02

Placed prominent startup instructions directly below the title in AGENTS.md, README.md, MASTER_PLAN.md and LOCAL_DEMO.md. Future "start a server" requests mean Docker + original demo PostgreSQL on 15432 + complete frontend/Go app on 8080 through existing canonical scripts. Recorded the required/optional service table, original volume, legacy/preview exclusions, restricted-shell Docker-access handling, already-running reuse and health/build verification. Updated W5.S03 handoff and append-only provenance. Documentation-only: no application/script/provider/database/container/runtime changes, application tests, browser/audio checks or owner-UAT claim. Markdown consistency and local-link validation recorded in the usual validator evidence. Record (startup-reference-2026-11-02.md).
## LOCAL-STACK-STOP-2026-11-02

Stopped the managed Go + React process, both running project PostgreSQL containers, and Docker Desktop at the user's request. Preserved Docker volumes/data. Verified Docker Desktop stopped and no listeners on 8080, 15432, 5432, 55432 or 3000. No application code or database contents changed. Evidence (local-stack-stop-2026-11-02.md).


## LOCAL-STACK-START-2026-12-02

Started the requested complete local stack for all staff personas and end-user QR intake using canonical Start/status. Authorized elevation resolved restricted Docker access. Frontend/Go builds and current-runtime verification PASS: PID 31788, build 87ad1b08f82758d6a49a; health ready=true/database=connected; original demo PostgreSQL healthy on loopback 15432. Demo API lists all four staff roles/27 personas, and /demo, /request and /login return HTTP 200. Preserved original data/volume and configuration; no reseed, provider smoke or new browser/audio/owner-UAT result. App/database left running. Evidence (local-stack-start-2026-12-02.md).

## AI-API-CHECK-2026-12-02

Tested AI integrations using synthetic text/WAV through the current app plus one direct alternate Gemini adapter request. One Groq staff extraction PASS; QR typed upstream 400, Record/Call extraction upstream 429. Groq Record/Call STT and idempotent replay PASS. Gemini key rejected (401); server TTS/SERVER_AUDIO unconfigured. All 22 offline adapter/configuration tests PASS. Existing 13 requests preserved, zero commits; test draft discarded, voice session ended, new test QR revoked, staff logged out. No application/provider/credential changes or browser/device/owner acceptance claim. Updated relevant session/case evidence and next action. Evidence (ai-api-check-2026-12-02.md).


## GOOGLE-API-RETEST-2026-12-03

At the user's request, sent one synthetic request through the existing Gemini extraction adapter using current on-disk configuration. FAIL: HTTP 401 UNAUTHENTICATED, API key not valid. No settings/credentials/provider switch, database writes, requests or owner-UAT changes. Recorded the result and exact valid-key resume condition. Evidence (google-api-check-2026-12-03.md).

## GOOGLE-SUPPLIED-KEY-CHECK-2026-12-03

Tested the exact user-supplied replacement credential through the existing Gemini adapter in one synthetic request. FAIL: HTTP 401 UNAUTHENTICATED / API key not valid (0.34 seconds). Key passed only through hidden standard input and child-process environment, not saved to files or app configuration; sanitized output saved. No request/database/provider changes. Master/session and evidence (google-api-check-2026-12-03.md) updated; valid authorized key remains the resume condition.
## GOOGLE-ENV-UPDATE-RETEST-2026-12-03

Retested after reported .env key update: saved backend configuration still receives Google HTTP 401 (6.20 seconds). Confirmed key source backend/.env with saved timestamp 22 Oct, no demo override/root .env. User edit/save location unconfirmed; requested path/save confirmation without credential disclosure. No app/provider/key/database changes. Evidence (google-api-check-2026-12-03.md).
## GOOGLE-COPIED-KEY-RETEST-2026-12-03

One requested Gemini retest after reported key copy still returns HTTP 401 (0.27 seconds). Same-context file inspection confirms backend/.env line 10 and unchanged October saved timestamp; intended new saved key remains unconfirmed. No settings/provider/database changes. Evidence (google-api-check-2026-12-03.md).

## GEMINI-ENV-REMOVAL-2026-12-03

Removed unused GEMINI_API_KEY from backend/.env at the owner's explicit request, preserving every other setting. Canonical Start -SkipBuild and status PASS: PID 37704/build 87ad1b08f82758d6a49a; original PostgreSQL healthy on 15432; health ready=true/database=connected. Documented actual Qwen extraction, Whisper server STT, browser speech and Go validation/assignment responsibilities, including legacy unused Groq variables. Gemini adapter source retained; credential restoration is superseded by intentional disablement. No reseed/request/provider smoke/browser or owner-UAT changes; prior Groq 400/429 blockers remain. Evidence (gemini-env-removal-and-groq-flow-2026-12-03.md).

## SARVAM-SDK-SETUP-2026-12-03

Installed requested sarvamai@1.1.23 at project root; created ignored root .env with blank SARVAM_API_KEY and one short sarvam-chat.cjs for sarvam-105b-conversations. Uses built-in env loading, no extra direct dependencies, no hardcoded/printed key, zero automatic retries. Syntax/package checks PASS; no script execution or API call. Existing hospital configuration/runtime untouched. Stopped at explicit user gate: confirm saved key, then one call/output, then ask what to build. Evidence (sarvam-sdk-setup-2026-12-03.md).

## VOICE-PROVIDER-REWIRE-2026-12-03

Implemented requested Bulbul v4 Flash/personas, authenticated stateless question speech, configured voice preference and mute/stale-response cancellation; retained original Call archive and explicit fallback. Pinned Groq Whisper, added root Sarvam-key fallback/configuration fingerprint, preserved all keys/data. GPT-OSS 20B/120B failed bounded semantic/schema comparison; active Qwen retained with sparse JSON issue open. Frontend 31 suites/131 tests plus final targeted 20 tests, focused Go/config checks and 5 provenance tests PASS; canonical build/runtime PID 32048/build 7b68d8a5ea7f4001adb1 CURRENT, DB healthy, 14 requests preserved. No visible saved Sarvam key, so no SDK/live TTS attempt or audio/owner-UAT claim; key-path clarification pending. Evidence (voice-rewire-2026-12-03.md).


## SARVAM-LIVE-ACTIVATION-2026-12-03

Found owner-saved SARVAM_API_KEY in backend/.env line 13; pointed standalone SDK script there and ran one chat call: Hello!, exit 0. Canonical verified-build restart PID 9672/build 7b68d8a5ea7f4001adb1 CURRENT. Live English/Hindi Bulbul v4 TTS WAV and Call original-assistant-byte persistence/retrieval PASS; Groq Whisper preserved; 14 requests unchanged, zero commits. Test Call ended, QR revoked, staff logged out; synthetic original audio retained. Playback NOT_REPORTED/coverage LIMITED, no audible/browser/device or owner-UAT claim. Key-path blocker resolved; Qwen sparse extraction JSON issue remains independent. Evidence (sarvam-live-activation-2026-12-03.md).


## RECORD-CALL-EXTRACTION-REPAIR-2026-12-03

Reproduced owner-reported configuration error as Groq wrong-shape JSON (400 json_validate_failed). Strengthened complete candidate/source-evidence prompt; Qwen still failed, so selected/defaulted to verified GPT-OSS 20B with low reasoning. Six bounded cases passed during repair; live actual synthetic Record and Call audio-to-draft plus missing-quantity answer PASS. Canonical validation unchanged, no heuristics/guessed facts/automatic retries. Invalid generations now report retryable invalid output instead of configuration error. Go production package tests and canonical build/status PASS: PID 30000/build d7ee38d0f924a1925db1. Whisper/Bulbul/keys retained, all 14 requests preserved, zero commits, test drafts/QR/session cleaned. Actual 8k TPM quota and physical/audio/owner UAT remain separate. Evidence (extraction-format-fix-2026-12-03.md).

## CALL-INTERIM-SOURCE-FIX-2026-12-03

Separated interim Call captions from finalized request source to prevent recognition previews triggering the stale-source guard. Preserved genuine source/revision/field protection, pause tolerance and End call behavior. Full frontend 31 suites/133 tests PASS including new interim-source and actual-edit regressions. Canonical build/status PASS: PID 18556/build 1bb80c23a2919e206ffe; app/database healthy. No provider/configuration changes or live microphone/audio/owner-UAT claim. Evidence (call-interim-source-fix-2026-12-03.md).
## THREE-ROUTE-E2E-2026-12-03

Executed separate caller Chrome Type/Record/Call with real Groq/Sarvam providers and synthetic microphone audio, then assigned runner API ACK/start/resolve and browser caller completion. Fixed discovered silent End call tail being transcribed/reopening analysis; retained original silent audio and canonical source/field/revision guards. Frontend 31 suites/134 tests and canonical build/status PASS, PID 11892/build 68e20dd66247c70de326 CURRENT. All saved facts verified, original Record/Call audio retrieved; Call ORIGINAL_AUDIO_COMPLETE with real assistant playback completion. Four synthetic completed requests retained including an initial Type selector rerun; existing data/keys/policy preserved. No physical-microphone, human naturalness/Hindi/mobile or owner-UAT claim. Evidence (three-route-e2e-2026-12-03.md).

## CALLER-CHAT-UI-2026-12-03

Implemented owner-requested WhatsApp-style caller conversation: green/white bubbles, real clarification history, bottom multiline Send/mic composer, header phone action, original voice-message review and dedicated Call screen with visible End call, repeat, output mute and text recovery. Assistant mute interrupts active original playback and prevents late speech from playing; shared draft/source/revision/save/assignment/archive rules remain. Full frontend 31 suites/137 tests PASS; 18 mocked Chrome states at 320×668, 390×844 and desktop PASS, no horizontal overflow/page errors, visible 76px End call. Canonical PID 35412/build f8f996d4b862603c2f97 CURRENT, app/database healthy; no new provider calls/real request commits in UI review. Keys, original media/requests, policies and staff surfaces preserved. Physical mobile/audio/owner UAT remains pending. Evidence (caller-chat-2026-12-03.md).

## CALLER-CHAT-REFINEMENT-2026-12-03

Owner reports oversized/unoptimized chat text, small Call view, missing recording action after Call and ended screen staying open. Shortened/densified chat and added textarea growth; active Call fills viewport; End call hides its view after final-turn flush while original audio finishes uploading invisibly. Restored green mic, safe pending-upload disable, composer after success and next-message/record/Call reset preserving saved facts/audio. Reset submitted local previews without deleting server audio. Hidden Call markup cannot move the restored mic over the text box. Frontend 31 suites/138 tests PASS; final runtime/browser proof in evidence. No provider/configuration/data reset or physical-device/owner acceptance claim. Evidence (caller-chat-refinement-2026-12-03.md).
Final caller refinement verification: 21 mocked deployed browser states PASS; returned microphone/input separation asserted; PID 33232/build 6a6bc70e1de3d4f7dad2 CURRENT, database healthy. Owner/device/audio UAT remains pending.

## CALLER-CHAT-CHROME-2026-12-03

Owner requested cleaner scrolling/textarea and Call emphasis like Record. CSS-only: hide resize grip/visible scrollbars while retaining automatic expansion and scroll access; green/white 44px header Call with hover/disabled/focus states. Optimized build/current runtime PASS, PID 29392/build 0cf2f3672e5b7838ccc9, health/database connected. Focused mocked Chrome 320/390/1440 checks and visual phone review PASS; no provider calls, persisted request changes or unit-suite repetition for CSS-only work. Owner/device UAT pending. Evidence (caller-chat-chrome-2026-12-03.md).

## CALLER-TWO-ACTIONS-2026-12-03

Owner requests two Call/Record buttons above text, one header location, less helper text and screenshots. Moved labelled voice actions into composer row, removed header phone/duplicate location strip and long decorative notice, retained single verified location/site, brief AI greeting and expandable recording/policy details. Shared request/audio/End call workflow unchanged. Frontend 31 suites/138 tests PASS; 21 mocked deployed browser states at phone/desktop sizes PASS with screenshots inspected, one location and correct button positioning asserted. PID 21164/build 62ccf26b0f777707c523 CURRENT, health/database connected. No provider calls/persisted requests; device/audio/owner UAT separate. Evidence (caller-two-actions-2026-12-03.md).

## CALLER-CONVERSATION-MEDIA-2026-12-03

Implemented requested sent voice-message attachment replay/transcripts, actual AI reply text and original returned audio in shared chat, validated/saved recaps, and factual ended-call card with measured duration/start/end/reason and caller-only continuous replay. Original AI reply players remain separate; browser-only speech stays text-only. Added local Blob URL ownership/cleanup and single-active-player behavior; history/requests scroll above a separate composer. No new provider/schema/configuration/data reset; current-page conversation history only, backend media unchanged. Full frontend 32 suites/141 tests PASS, including interruption reason, original source replay, retained call metadata, existing save/revision/media/pause/mute safety. Final synthetic Chrome 390/1440 replay checks and screenshots PASS, zero real commits/provider calls. PID 14872/build c59bf294dc6fa0d6d4be CURRENT; database healthy. Physical device/human audio/owner UAT remains separate. Evidence (caller-conversation-media-2026-12-03.md).

## CALLER-REPLY-MODE-2026-12-03

Applied owner clarification: remove AI/typed-message replay UI while retaining live Voice-on dictation; only actual recorded customer messages retain voice players/transcripts. Group Call turns inside one ended-call transcript; one player replays original caller/AI clips in order, with measured metadata and structured/saved request text. Missing originals explicitly fall back to caller recording; no re-synthesis or fake mixed file. Added ordered/restart/duration/fallback tests and no-AI/typed-player assertions. Full frontend 33 suites/142 tests PASS; synthetic phone/desktop dictation, recording replay, two-speaker sequence/transcript and single mock save PASS. PID 10988/build 8a9bac73aa0c1dfc3014 CURRENT, health/database healthy. Existing provider/keys/media/data preserved; no real provider or DB request commits in UI review. Prior individual-AI-player behavior superseded. Owner/device/audio UAT pending. Evidence (caller-reply-mode-2026-12-03.md).

## RECORDING-SESSION-FINALIZATION-RECOVERY-2026-12-03

Owner reports QR-required upload401, no speech text and browser decode error on Windows Chrome/Edge. Confirmed real auth401 sequence; found/fixed two-second fallback prematurely marking MediaRecorder complete/dropping final bytes. Record/Call preflight access before microphone, preserve text/originals, revalidate upload retry and offer copy; friendly decode recovery, explicit supported MIME and Stop-based duration. No auth TTL/revocation bypass, provider/key/configuration/data reset or invented transcript. Frontend 33 suites/147 tests PASS; actual Chrome synthetic WAV with 3.65s delayed final callbacks, fresh QR real upload201, Whisper200 expected transcript and original replay PASS, zero request commits. Test QR/session cleaned, new synthetic original retained. PID 13560/build 60efe19d31fab1652c9f CURRENT; DB connected. Owner must use a current location QR; physical/owner UAT separate. Evidence (recording-recovery-2026-12-03.md).


## 3 December 2026 — failed Call close and assignment/data audit

3 Dec call/assignment repair: failed/connecting Call retains red close/cancel without submitting; department versus actual assignment labels corrected. Live Annex water extraction/routing correct; eligible B 2/2 and E 3/3 capacity occupied by existing unfinished requests. All 12 routes active; seven structural service-zone coverage gaps documented, roster/work preserved. Frontend 33 suites/150 tests PASS; actual Chrome fresh-QR Call/assistant audio and busy-microphone close PASS, zero commits. PID 8760/build c8869665c26089db63c4 CURRENT, health/database connected. Exact owner microphone error and physical/owner UAT pending. Call/assignment audit (call-assignment-audit-2026-12-03.md).
No provider/key/roster/capacity/request reset. Actual service connection passes; owner device cause remains unconfirmed pending detailed error.


## 3 December 2026 — caller request library

3 Dec caller request library: persistent header shortcut with active/total counts opens searchable All/Active/Past request collection, mobile full-screen/desktop dialog and expandable actual assignment/status details. Full tracking cards removed from chat; concise save receipts and observed status/assignment updates link to the exact request. Visible-page 15s/focus refresh, snapshot deduplication, invalid-session stop and unsent composer preservation retained. Full frontend 33 suites/151 tests PASS; mocked Chrome 320/390/1440 navigation/layout checks PASS. PID 7520/build c46bc3976b9f87e69cb7 CURRENT; original DB healthy, no provider/data changes. Owner/device UAT PENDING. Caller request library (caller-request-library-2026-12-03.md).


## 4 December 2026 ? saved receipt field layout

4 Dec saved-request chat receipt now uses a check-mark heading and separate icon-labelled Request, Location and Reference rows, with a per-request View request action. Actual returned fields preserved; no provider/data/backend changes. Canonical build and Chrome mocked 320/390/1440 layout/navigation checks PASS; PID 25860/build 47fc441c7d1beafe3c85 CURRENT, original DB healthy. Owner/device UAT PENDING. Saved receipt layout (saved-receipt-layout-2026-12-04.md).


## 5 December 2026 ? consistent assistant message hierarchy

5 Dec assistant message hierarchy: shared renderer for questions/replies, draft summaries, saved receipts and factual status updates. Important outcome/request is bold first; actual fields use separate Label: value rows, secondary sender/time and existing request links. Full frontend 33 suites/151 tests PASS; Chrome mocked 320/390/1440 receipt/update/navigation checks PASS. PID 18088/build e62decfd1bf2f8f178d5 CURRENT; original DB healthy. No provider/backend/data change; physical/owner UAT PENDING. AI message hierarchy (ai-message-hierarchy-2026-12-05.md).


## 5 December 2026 — Admin caller inactivity policy

5 Dec Admin caller inactivity policy implemented and explicitly saved at24 hours (version2). Active foreground interactions/voice renew the same identity and request tracking; background polling/focus reads do not extend access. Site-scoped versioned Admin settings, audit, expiry/revocation and non-revival guards verified. Migration021 additive; expired callers must rescan once. Production Go packages, isolated PostgreSQL lifecycle/tracking test, frontend35 suites/155 tests and actual Admin/caller Chrome/API checks PASS. PID10712/build656e1df6472c7ea5831e CURRENT; original DB healthy. Owner/device UAT PENDING. Caller inactivity policy (caller-session-policy-2026-12-05.md).


## 5 December 2026 — balanced runner queues and staff workflow

5 Dec owner-authorized queue dispatch: eligible busy runners receive balanced owned queues; prior capacity is workload weight, not a hard assignment cap. Urgent-first/oldest queue, one IN_PROGRESS per runner, direct Start with atomic acknowledgement, completion unlocks next; open compound siblings dispatch. Staff inbox quick queues, Runner current/next/compact queue and three detail tabs implemented across desk roles; queue position visible to caller/staff. Frontend36 suites/156 tests, production Go, two isolated PostgreSQL regressions and live390/1440 all-role read/browser checks PASS. HD-74859D86F4C0 now Housekeeping B queue2/2; no actual live fulfilment fabricated. PID36100/build7497f1e1535f51666489 CURRENT; original DB healthy. Owner/device UAT PENDING. Work queues and staff flow (work-queue-and-staff-flow-2026-12-05.md).


## 5 December 2026 — reference photo attachments

5 Dec reference-photo feature: caller paperclip → Camera/Photos → preview/remove → description → Send. Private JPG/PNG upload, scoped draft binding and saved original-byte gallery available to caller/desk/assigned runner; image never enters AI extraction. Desktop camera capture/denial/track release verified with synthetic Chrome device; native phone/physical UAT pending. Live synthetic request HD-7593503DE5AD saved/assigned Demo Linen A; original PNG hash and all desk/assigned-runner viewing PASS, unrelated runner denied. Corrected text evidence-quote prompt while retaining strict validation. Frontend36 suites/157 tests, production Go and isolated PostgreSQL image/scope checks PASS. Reference photo flow (request-reference-photos-2026-12-05.md).
Existing requests/recordings/roster/credentials preserved; one new synthetic photo request retained assigned, no fulfilment fabricated.


## 5 December 2026 ? caller status emphasis

5 Dec caller status focus: bold full-width colour/icon badge above update facts; single-task acknowledgement takes precedence over parent assigned label, terminal/compound states stay honest. Frontend37 suites/158 tests and mocked Chrome320/390/1440 checks PASS. PID35228/build8fb2a37cb7439b9b7a62 CURRENT; original DB healthy, no backend/data/provider changes. Status focus (status-focus-2026-12-05.md).


## 5 December 2026 - clarified quantities remain visible

5 Dec quantity repair: reported towel/water/soap quantities were already numeric 2 in saved JSON; UI now uses actual item counts across combined progress, chat, receipts and staff/runner cards. Explicit a/an and number-word extraction verified by three bounded live Groq samples; unknown plurals stay null. Frontend 37 suites/161 tests, production Go, private PostgreSQL and Chrome390/1440 checks PASS. PID26100/build75c78c8fbe3330c8635f CURRENT; original requests preserved, owner/device UAT PENDING. Quantity evidence (quantity-presentation-2026-12-05.md).


## 5 December 2026 - two-tab staff detail and direct photo access

5 Dec staff detail cleanup: two tabs (Overview/Activity), no duplicate sidebar or request-information block; one icon-labelled assignment section, visible photo gallery and collapsed original evidence/timing. Runner cards remove repeated facts and routine colour badges; actual photos open full size. Frontend37 suites/162 tests and actual Admin/Operator/Supervisor/assigned-runner Chrome390/1440 checks PASS. PID30224/builde0297c007058671efed3 CURRENT, original DB healthy; no backend/provider/request changes, owner/device UAT PENDING. Staff cleanup (staff-detail-simplification-2026-12-05.md).


## 5 December 2026 - shared labelled media context

5 Dec labelled Media & context: shared desk/runner group for actual photos, voice recordings, call recordings/transcripts and original message; empty groups hidden, failures retriable. Recording reads now share existing site/current-owner or seven-day resolved runner photo scope; Admin management unchanged. Frontend38 suites/165 tests, production Go, private scope/expiry test and actual Chrome390/1440 original-audio decode/hash/unrelated-runner-denial checks PASS. PID20564/buildd4ccc3405d5966689ef4 CURRENT; original media/requests preserved, owner/device/audibility UAT PENDING. Media context (media-context-2026-12-05.md).


## 5 December 2026 - clear request views and short numbers

5 Dec request-view redesign: removed duplicate header copy, always-visible Cards/List/Kanban switch, clear Open request CTA and shared labelled/bold hierarchy; explicit detail secondary actions and compact notes/media metadata. Additive migration024 assigns unique stable #1001+ display/search numbers while original refs/links remain intact. All34 original requests and identity fingerprint preserved; HD-DDBA17016A9A is #1034. Frontend38 suites/166 tests, production Go, private backfill/24-way uniqueness/receipt/search/queue checks and live three-role 390/1440 three-view navigation PASS. PID17040/buildc6a7f606c658cedf01b8 CURRENT; original DB healthy, owner/device UAT PENDING. Request views/numbers (request-views-and-numbers-2026-12-05.md).


## 5 December 2026 - shared shadcn sidebar collapse

5 Dec shared shadcn sidebar: always-visible header trigger, 256px expanded/64px icon rail with labels/unread badges, edge toggle, persisted manual preference and Ctrl/Cmd+B outside editable text. Mobile Radix drawer handles focus/Escape/scroll restoration. Frontend38 suites/168 tests and actual four-role 1440/1000/390 all-module navigation/persistence/unsent-text checks PASS. PID19472/buildabfc929e4f7831d34f42 CURRENT; original DB healthy, no backend/provider/request change. Owner/device UAT PENDING. Shared sidebar (shared-sidebar-2026-12-05.md).


## 5 December 2026 - reference-video responsive request layout

5 Dec reference-video responsive refinement: reviewed15 frames spanning desktop/tablet/mobile transitions. Compact status/view/create header, aligned search/priority/Filters, removable actual-filter chips and mobile search/filter row. All three views and real filter/reset checked at320/390/768/1000/1440/1920 with no overflow/errors; first card around280px desktop/326px mobile-tablet. Frontend38 suites/168 tests and final inbox4/4 PASS. PID29012/buildeb4bb86698d236185b11 CURRENT; original34 requests preserved, no backend/provider change, owner/device UAT PENDING. Reference layout (reference-responsive-layout-2026-12-05.md).


## 6 December 2026 - Call audio decoding recovery

6 Dec Call decode repair: service speech review prefers live mono PCM WAV from the authorized stream, avoiding compressed recording decode while retaining original archive bytes. Fallback decode errors now give repeat/type recovery. Exact saved recent clip decodes separately, so original physical failure cause remains unproven. Frontend38 suites/170 tests and actual Chrome forced-decode-failure capture plus one real STT200 (two towels/Room203) PASS; no request created. PID29972/buildb77989d0cab786eaf9c7 CURRENT, original DB healthy. Owner/device UAT PENDING. Call decode (call-audio-decode-2026-12-06.md).


## 6 December 2026 - Record WAV capture and activity recovery

6 Dec Record repair: new supported recordings use directly captured mono16kHz WAV consistently for replay, private upload and stateless speech review. Measured microphone activity also resets the10s inactivity timer, so missing captions alone cannot stop audible capture. Actual Chrome390px with native captions absent, compressed decoder forced to fail and recorder callbacks delayed3650ms kept recording beyond10s; upload201, Whisper200 (two towels/Room203) and13.397s error-free replay PASS with zero decoder calls and zero request commits. Frontend38 suites/171 tests PASS; physical microphone/audibility and owner UAT PENDING. Record WAV evidence (record-wav-capture-2026-12-06.md). Canonical final build started PID38396/build3055cec2fde1f6a99f28; source/assets/executable/configuration match, ready=true/database=connected; original demo PostgreSQL healthy on127.0.0.1:15432.


## 6 December 2026 - Groq quota inspection

6 Dec Groq quota check at02:44:55 IST: one minimal configured openai/gpt-oss-20b call HTTP200; headers report998/1000 daily requests and7910/8000 minute tokens remaining, token reset674ms, request reset2m52.8s. Earlier app429 at02:41:22; exact exhausted dimension not retained by app. Current quota available, consistent with recovered short-window limit; daily-token remaining unknown. No draft/request or configuration change. Evidence (groq-quota-2026-12-06.md).


## 6 December 2026 - Caller floating Call and inline Record

6 Dec caller action placement: Record microphone beside the message field; Send appears with text. Call is a labelled floating button at lower-left above the composer, hidden during recording/review and the call screen. History reserves clearance and the control follows composer expansion. Frontend38 suites/171 tests PASS; Chrome mocked320/390/768/1440 empty/text/expanded layouts have no overflow or control overlap. Provider/backend/media behavior unchanged, owner/mobile-device UAT PENDING. Evidence (caller-floating-actions-2026-12-06.md).


## 6 December 2026 - Call position correction

6 Dec position correction: floating Call moved to the right-hand corner above Record per owner request. CSS anchoring only; recording/call behavior unchanged. Owner/device UAT PENDING. Evidence (caller-floating-actions-2026-12-06.md).


## 6 December 2026 - Call conversation memory, turn recovery and interruption

6 Dec Call conversation repair: retain accepted answer context for later corrections/additions; deduplicate prompts across revision/re-extraction and rebase only unchanged questions within the same draft; unresolved answers get rephrase recovery. Ready calls recap actual draft facts, Anything else/No retains request until End. Native speech interruption transfers first words/original clip; service-only fallback reviews captured speech before interruption; matching assistant-text echo ignored and obsolete playback cannot report completion or resume listening. Groq failure preserves draft/answer with explicit same-turn-ID Retry analysis, no automatic retry loop. Frontend38 suites/182 tests and mocked actual Chrome390/1440 retry/interruption/context/End-save sequence PASS. One real Groq context extraction returned2 towels+1 soap READY_TO_CONFIRM; no real request commit. Owner/physical audio UAT PENDING. Evidence (call-conversation-state-2026-12-06.md).

Final Call repair verification: Final canonical runtime CURRENT PID32748/build5f7f3de03200484640e4, source/assets/executable/configuration match, ready=true/database=connected; original hospital_postgres_demo_local running healthy on127.0.0.1:15432. Final rebuilt Chrome390/1440 conversation regression PASS;182 frontend tests PASS.


## 6 December 2026 - Sarvam Indian-language provider switch

6 Dec owner-requested Sarvam switch: active extraction sarvam-105b, STT saaras:v4, TTS bulbul:v4-flash. Added strict Sarvam extraction transport sharing existing evidence/schema validation; no automatic Groq fallback. Auto-Detect sends unknown to Saaras, preserves original-script text and detected language for answers/questions; new caller preferences default Auto-Detect, saved explicit choices retained. Call prefers configured STT even with native recognition; Sarvam Record skips native captions and fills the message after Stop. Live synthetic Hindi/Tamil/Malayalam Bulbul -> auto Saaras -> validated Sarvam extraction PASS, each correct language and quantity2. Actual Chrome Record upload201/STT200/replay and mocked service-primary Call390/1440 memory/retry/End-save checks PASS, native recognition starts0. Frontend38 suites/184 tests and production Go PASS. No real request created; physical/native-speaker/owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

6 Dec final Sarvam model selection supersedes the initial flagship choice: sarvam-105b-conversations in JSON-object mode, full-schema instructions, strict unchanged server validation. Initial flagship context omission/invalid-evidence trials recorded as failures. Final three-language synthetic round trips and two-towels/one-soap context extraction PASS; production Go and frontend184 tests PASS. Evidence (sarvam-indic-switch-2026-12-06.md).

Final activation verification: Final running-app check PASS: Sarvam capabilities stt=saaras:v4,tts=bulbul:v4-flash; actual sarvam-chat-completions/sarvam-105b-conversations draft retains2 towels+1 soap, READY_TO_CONFIRM, then correct DELETE discard succeeds. No real request committed. Final runtime CURRENT PID12904/build51a5cbdc098d1f6466e9, ready=true/database=connected; original demo PostgreSQL healthy on127.0.0.1:15432. Physical/native-speaker owner UAT remains PENDING.


## 6 December 2026 - Soap meaning, catalog mapping and saved request repair

6 Dec soap meaning/catalog repair: inspected #1037 HD-615E93284E9B, original submitted recording text Sabun khatam ho gaya hai. AI summary already recognized soap, but service_id/catalog SOAP were missing, leaving Needs staff routing. Owner confirmed1 bar. Added SOAP under existing HK_ROOM_SUPPLY_DELIVERY/HOUSEKEEPING with Roman-Hindi/Hindi/Tamil/Malayalam aliases, semantic replenishment/count guidance and canonical committed catalog labels. Audited correction preserved original audio hash/transcript, linked SOAP and service, and policy-assigned Demo Housekeeping E/Synthetic Housekeeping Team queue1/1; status ASSIGNED, no fulfilment claimed. Future stock depletion leaves quantity null; exact answer clears only its uncertainty. Verified QR resolves absent model location while actual conflicts remain guarded. Production Go, isolated correction/dispatch and bounded live Roman/native-Hindi extraction checks PASS; final browser/app verification recorded in evidence. Owner UAT remains PENDING. Evidence (soap-meaning-routing-2026-12-06.md).

Final soap repair verification: Final live app verification PASS: original Roman-Hindi stock-depletion text maps SOAP/HK_ROOM_SUPPLY_DELIVERY with quantity=null and exactly one quantity question at the verified Annex QR location. Actual answer1 is ACCEPTED, draft becomes READY_TO_CONFIRM with human_attention_required=false, then synthetic draft discarded. Read-only actual Admin/assigned Runner390/1440 checks PASS, no overflow/errors; mobile screenshots inspected. Runner sees Soap x1 for request#1037, actual assigned queue1/1 and original recording. No new request or work completion created.

Final runtime CURRENT PID21768/build039249ea7b410afcc3f3; source/frontend/executable/configuration match, ready=true/database=connected; original demo container healthy at127.0.0.1:15432.


## 7 December 2026 - Hinglish request intake and clarification

7 Dec Hinglish intake repair: reproduced Auto quantity answer do rejected and mixed water/towel grouped under one service. Added detected-draft-language fallback preserving audit/replay, explicit Roman-Hindi scalar counts with command/negation guards, bare-tag locale normalization and service-separated Sarvam extraction instructions. Production Go and frontend38 suites/185 tests PASS. Final real app accepts do=2; water2/towel1 have separate correct service tasks; Hinglish AC repair has no item count question. Actual Chrome Auto Hindi question390/1440 has no overflow; one synthetic mixed-language Bulbul->auto Saaras->extraction round trip retains both counts/services. All drafts discarded, no request committed. CURRENT PID9376/build7a8e7d87afabd898749d, ready=true/database=connected, original PostgreSQL healthy15432. Owner/native-speaker/physical Record/Call UAT PENDING; exact owner phrase/route requested. Evidence (hinglish-intake-2026-12-07.md).


## 7 December 2026 - Multilingual keyboard and recorded-audio matrix

7 Dec language matrix: added26 synthetic cases (23 targets, Spanish/Arabic, Hinglish), dependency-free live runner and actual Chrome Unicode-input runner. Final typed facts26/26, native quantity/replay26/26 and browser390/1440 inputs52/52 PASS. Synthetic audio11 languages+Hinglish PASS in both Auto/selected modes;12 target recordings PENDING_AUDIO andSpanish/Arabic STT UNSUPPORTED. Fixed Sarvam Odia or-IN/od-IN boundary, native scalar counts despite wrong detected locale and uncounted-native-noun prompt guidance. Production Go PASS; existing mixed-service Hinglish live regression PASS. Initial failures retained. Typed Auto tags still wrong for Bodo/Dogri/Maithili/Nepali, English tag null; fact PASS does not certify language ID or reply localization. No commits, all drafts discarded/QRs revoked; no original data/key changes. CURRENT PID34192/build490d289ae82f070dc6b9, ready=true/database=connected, original PostgreSQL healthy15432. Native review/physical microphone/continuous Call/owner UAT PENDING. Evidence (language-intake-2026-12-07.md).


## 8 December 2026 - Caller language switching and partial native copy

8 Dec caller language flow: Automatic follows clear native-script/completed speech input and shows the detected language in the existing dropdown; manual English/native choice pins reply/interface language until Automatic is restored. Sarvam recognition is separate from reply locale; original text/audio, counts, IDs and draft revisions stay unchanged. Language switching rephrases one active bubble, including revisiting a language, without reanalysis/confirmation/commit. Added217 locally authored Tamil andMalayalam core copy entries each; removed review-preview banner from caller chat. Broader copy remains incomplete: automatic approval review rejected exporting the static project UI/workflow/error strings to Sarvam; no export occurred, explicit owner approval pending for the current493-string prepared list. All191 frontend tests PASS; optimized build PASS. Final Chrome rerun is being recorded in the linked evidence. CURRENT PID36532/build058fa776c85a184065c4, ready=true/database=connected, original PostgreSQL healthy15432. No real requests created; owner/native/physical UAT PENDING. Evidence (caller-language-flow-2026-12-08.md). Resume broader translation generation only with explicit approval; preserve canonical intake.

Final language-flow verification: frontend39 suites/191 tests PASS; final rebuilt mocked Chrome12/12 text/Record/Call Tamil/Malayalam390/1440 checks PASS, including English pin, prior-language return without duplicated questions, native catalog arguments and zero commits. CURRENT PID36532/build058fa776c85a184065c4; original DB healthy. Broader static UI-copy export remains blocked pending explicit owner approval; no translation payload exported.


## 8 December 2026 - Approved static UI translations activated

8 Dec approved UI translations: owner explicitly approved the prepared493-string export; earlier automatic-review block resolved. Sarvam generated static dictionaries for24 non-English choices, with all11,832 source/locale pairs covered, exact approved-source SHA256, placeholders and numeric/reference values validated. English stays source; no runtime translation call/new dependency or core backend change. Localized greetings and request-library service/item/status/queue labels use one reply language. Frontend40 suites/239 tests, translation48 checks, actual Chrome52/52 language/input/layout and12/12 mocked Tamil/Malayalam text/Record/Call flows PASS. No real ticket writes by tests; keyboard QR revoked/session logged out. CURRENT PID11720/build46d9d0d49ddcae7d6314, ready=true/database=connected, original PostgreSQL healthy15432. Machine wording/native/physical voice/owner UAT PENDING; voice coverage unchanged. Bundle538.35kB gzip advisory recorded. Evidence (caller-translations-2026-12-08.md). Next: owner/native-speaker physical conversation review; no further export approval needed for this corpus.


## 8 December 2026 - Runner pending counts in demo identity dropdown

8 Dec demo runner chooser now shows each employee as Name (pending count) with department, under Runner identity - pending tasks. Count comes from actual site-scoped unfinished owned tasks, including assigned/acknowledged/in-progress/on-hold; terminal/ended/other-site work excluded. Zero and missing data handled honestly; existing30-second/focus refresh preserves chosen staff ID. Production Go, private PostgreSQL count/status/scope/refresh regression and5 DemoAccessPage tests PASS. Live all24 runner counts match their task lists; actual Chrome390/768/1440 options and selected runner entry PASS, no overflow/errors. No request/lifecycle/provider changes; temporary sessions logged out. CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected, original demo PostgreSQL healthy15432. Owner UAT PENDING. Evidence (demo-runner-pending-counts-2026-12-08.md).


## 8 December 2026 - Owner-authorized completion of all assigned runner work

8 Dec owner-authorized pending runner completion: actual UI Start (atomic acknowledgement), labelled simulation completion note and Resolve completed9 tasks across7 runners; all24 runner counts now0. Operator verifies all9 parents COMPLETED/children RESOLVED, unchanged item quantities/units and visible acknowledgement/start/resolve history. Read-only database proof confirms9/9 exact synthetic notes persisted. No physical delivery/repair/care assertion. Three UNASSIGNED requests remain outside runner queues: #1005 apple pie, #1009 towel/cleaning, #1038 drinking water awaiting staff routing/approval; not forced complete. Known follow-up: Activity currently omits stored runner reason text. No source/provider/deployment/reset changes; original source/media preserved and sessions logged out. Runtime CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected; original demo PostgreSQL healthy15432. Owner/physical UAT PENDING. Evidence (runner-pending-completion-2026-12-08.md).


## 8 December 2026 - Remaining requests routed and bounded completion

8 Dec remaining-request routing: #1038 water2 and #1005 apple pie1 corrected through audited service API, approved in Admin UI, policy-assigned eligible Housekeeping B/E and completed through actual Runner Start/Resolve with synthetic notes. Apple pie uses explicit Housekeeping delivery fallback because no catering team exists; no food-preparation claim. #1009 cleaning/towel routed to Housekeeping B and ON_HOLD through Runner Start/Hold pending owner towel quantity; original draft linen task was omitted at commit and its model-inferred1 is not confirmed. Zero unassigned, one held runner task. All original sources/drafts and recording/call metadata/transcripts unchanged;3 correction audits and2 completion notes verified read-only. Runner instruction-display gap recorded. No product/provider/reset/deployment change; CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected. Owner/physical UAT PENDING. Evidence (remaining-request-routing-2026-12-08.md).


## 8 December 2026 - Organised design-system screenshot library and PDF

8 Dec design-system archive: owner-requested page/popup/login documentation delivered as152 grouped state records,733 named desktop/tablet/mobile PNGs, separate four-role plus caller-QR entry folders, searchable gallery and100-page A3 PDF.118 live read-only states/34 labelled browser fixtures; no business/provider mutations. All100 PDF pages rendered; gallery/image/layout checks PASS, corrected mobile drawer verified. Voice-lab mobile overflow retained as observed. CURRENT PID17976/builde533efa989b5a29b70fd; owner/device/audio UAT remains PENDING. Evidence (design-system-archive-2026-12-08.md).

## 8 December 2026 - Caller request shortcut count

8 Dec caller shortcut: removed Requests & status / active-total wording; Your requests: now has an adjacent bold actual session-total badge, including zero, with accessible count updates. Focused frontend 2 suites/14 tests and canonical build PASS; mocked Chrome counts0/2/12 at320/390/768/1440, navigation/input preservation and no overflow verified. CURRENT PID35440/build7a538c36601a4cd5f834, ready=true/database=connected; original demo PostgreSQL verified15432. Owner/device/audio UAT PENDING. Evidence (caller-request-count-2026-12-08.md).


## 9 December 2026 - General Desk reception QR

9 Dec General Desk reception QR implemented and added in Settings (GENERAL_DESK service point). Caller quantity then registered-room clarification, numeric/ambiguous/unknown-room guards, contextual spoken/visible recap, correction and explicit revision confirmation; fixed-room behavior retained. Production Go/private PostgreSQL checks, frontend40 suites/243 tests plus final Call31 checks PASS. Actual Chrome real extraction/answers/correction/confirm saved synthetic #1047 Towel2/Room204, policy-assigned Demo Linen A; desk/runner readbacks match, no fulfilment. Final fixture320/390/768/1440 and actual361004-byte recap WAV PASS. CURRENT PID33328/buildf2424fee44489e2bc1f4, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/physical/native UAT PENDING. Evidence (general-desk-2026-12-09.md).


## 9 December 2026 - Inline chat confirmation and saved voice acknowledgement

9 Dec General Desk confirmation refinement: Confirm request now submits the current recap directly in chat; no confirmation popup. Saved receipt says Request confirmed and shared speech acknowledges Your request has been confirmed only after successful save/reconciliation, once; pending/failed saves cannot announce success. Focused4 suites/49 tests and mocked Chrome320/390/768/1440 timing/layout/no-dialog checks PASS; no real request/provider calls by this follow-up. Canonical build CURRENT PID36140/build28cbfd5143c57fd210d6, ready=true/database=connected, original PostgreSQL15432 verified. Owner/physical/audio UAT PENDING. Evidence (general-desk-inline-confirm-2026-12-09.md).


## 9 December 2026 - Numbered service responsibility table

9 Dec Service catalog now uses a department-grouped table with numbered request types/items, units/aliases/requirements/review state and existing edit/add controls. Routing department/skill metadata comes from the same existing assignment lookup; missing rules or catalog mismatches are explicit, with no policy/data rewrite. Focused frontend2 suites/4 tests and production Go PASS. Actual read-only Chrome320/390/768/1440 verifies all8 departments/12 types/7 items, stable search numbering, editors, keyboard table scrolling and unchanged catalog JSON; no page overflow/errors. CURRENT PID35612/builda254a46262e82b7346cb, ready=true/database=connected, original PostgreSQL15432 verified. Owner/device UAT PENDING. Evidence (service-catalog-table-2026-12-09.md).


## 9 December 2026 - Fill service request vocabulary

9 Dec catalog vocabulary: owner-requested research filled all9 previously itemless/wordless service types with71 saved request words/examples and readable names via versioned Admin API. Repairs/cleaning/IT/clinical/transfers use service aliases;7 delivery items and all routing/required-field/review flags preserved. Table displays/searches saved words; frontend2/2 and actual Chrome320/390/768/1440 checks PASS. Post-restart preview has zero changes; CURRENT PID40080/build7952eac53ae8689a6510, ready=true/database=connected, original PostgreSQL15432 verified. Provider recognition accuracy untested; owner/device UAT PENDING. Evidence (catalog-request-words-2026-12-09.md).


## 9 December 2026 - Persisted Settings service routing and queue repair

9 Dec service routing repair: Settings Edit routing now atomically saves actual site team/required skill and catalog version/department; live automatic/manual dispatch uses persisted skill, including custom configured service codes. Added missing room-supply skill to existing Housekeeping A; distinct GAMCHHA catalog mapping and audited1051/1052 corrections/approvals preserve actual counts. All6 formerly unassigned requests1043/1045/1046/1048/1051/1052 now ASSIGNED to Housekeeping A or Linen A; unassigned0, no fulfilment. All12 service routes/labels synchronized. Production Go,2 isolated PostgreSQL tests, frontend3 suites/6 tests and actual Chrome4-width Settings save/API role/version/runner-feed checks PASS; original6 source drafts/transcripts unchanged. CURRENT PID13460/buildc9fff7fc9d205563f78b, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/device/provider UAT PENDING. Evidence (service-routing-settings-2026-12-09.md).


## 10 December 2026 - Owner-requested local stack restart

Canonical full-stack startup/status PASS: PID23880/buildc9fff7fc9d205563f78b, source/assets/executable/configuration match, health ready=true/database=connected, /demo HTTP200. Docker and original demo PostgreSQL healthy at127.0.0.1:15432 with original volume. No reseed/provider smoke; acceptance cases and owner UAT unchanged/PENDING. Evidence (local-stack-restart-2026-12-10.md).

## 11 December 2026 - Owner-requested local stack startup

Canonical startup/status PASS: PID8416/buildc9fff7fc9d205563f78b, source/assets/executable/configuration match, ready=true/database=connected, /demo HTTP200. Docker and original demo PostgreSQL healthy at127.0.0.1:15432 with original volume; legacy container stopped. No reseed/provider smoke; acceptance cases and owner UAT unchanged/PENDING. Evidence (local-stack-startup-2026-12-11.md).

## 15 December 2026 - Caller clarification bubbles repeat previous text

Separated the current caller reply from cumulative re-analysis source for generic missing-service clarification. Bubbles display only the new message; existing context/validation retained. Focused frontend2 suites/31 tests and mocked Chrome390/1440 exact-message/composer/layout checks PASS. Canonical build/status CURRENT PID8068/build373b2776daff1f699653, ready=true/database=connected, original PostgreSQL15432 healthy. No reseed/provider smoke or real request mutation; owner/device/audio UAT PENDING. Evidence (clarification-chat-text-2026-12-15.md).


## 17 December 2026 - Documentation reconciled through latest delivered work

Updated root/docs/execution indexes, PRD, UI_SPEC, TECHNICAL_DESIGN, DATA, LANGUAGE_INTAKE, LOCAL_DEMO and MASTER_PLAN current/phase/session/case/handoff summaries. Reconciled Sarvam provider selection, General Desk inline confirmation, actual route/team/skill authority, balanced runner queues, Overview/Activity/media, request numbers/photos, approved translations and15 December chat-message fix. Historical archives/evidence retained and old runtime/data counts identified as snapshots. Read-only canonical status CURRENT PID8068/build373b2776daff1f699653. Documentation validation and protected source/fixture checks recorded; no restart/provider/browser/audio/database work or owner-UAT upgrade. Evidence (documentation-reconciliation-2026-12-17.md).
