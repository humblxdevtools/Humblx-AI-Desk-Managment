# Detailed prior implementation sessions

Seventeen prior session records cover shipped scope, exceptions and bounded evidence. Follow the new [rebuild plan](REBUILD-PLAN.md) and [current decisions](DECISIONS.md) for the Buildathon. Dates and build identities below describe prior work.


The session table above summarizes the latest reconciled state. Dated entries below preserve execution history; later evidence supersedes earlier missing-key, provider-selection, translation-export, layout and hard-cap statements. No historical result is a live PID/workload claim. All owner UAT remains PENDING.

### W1.S01 — Reconcile the shared intake contract and concise clarification

Latest language-matrix follow-up: 7 Dec language matrix: added26 synthetic cases (23 targets, Spanish/Arabic, Hinglish), dependency-free live runner and actual Chrome Unicode-input runner. Final typed facts26/26, native quantity/replay26/26 and browser390/1440 inputs52/52 PASS. Synthetic audio11 languages+Hinglish PASS in both Auto/selected modes;12 target recordings PENDING_AUDIO andSpanish/Arabic STT UNSUPPORTED. Fixed Sarvam Odia or-IN/od-IN boundary, native scalar counts despite wrong detected locale and uncounted-native-noun prompt guidance. Production Go PASS; existing mixed-service Hinglish live regression PASS. Initial failures retained. Typed Auto tags still wrong for Bodo/Dogri/Maithili/Nepali, English tag null; fact PASS does not certify language ID or reply localization. No commits, all drafts discarded/QRs revoked; no original data/key changes. CURRENT PID34192/build490d289ae82f070dc6b9, ready=true/database=connected, original PostgreSQL healthy15432. Native review/physical microphone/continuous Call/owner UAT PENDING. Evidence (language-intake-2026-12-07.md).

Latest Hinglish follow-up: 7 Dec Hinglish intake repair: reproduced Auto quantity answer do rejected and mixed water/towel grouped under one service. Added detected-draft-language fallback preserving audit/replay, explicit Roman-Hindi scalar counts with command/negation guards, bare-tag locale normalization and service-separated Sarvam extraction instructions. Production Go and frontend38 suites/185 tests PASS. Final real app accepts do=2; water2/towel1 have separate correct service tasks; Hinglish AC repair has no item count question. Actual Chrome Auto Hindi question390/1440 has no overflow; one synthetic mixed-language Bulbul->auto Saaras->extraction round trip retains both counts/services. All drafts discarded, no request committed. CURRENT PID9376/build7a8e7d87afabd898749d, ready=true/database=connected, original PostgreSQL healthy15432. Owner/native-speaker/physical Record/Call UAT PENDING; exact owner phrase/route requested. Evidence (hinglish-intake-2026-12-07.md).

Latest soap semantic/catalog follow-up: 6 Dec soap meaning/catalog repair: inspected #1037 HD-615E93284E9B, original submitted recording text Sabun khatam ho gaya hai. AI summary already recognized soap, but service_id/catalog SOAP were missing, leaving Needs staff routing. Owner confirmed1 bar. Added SOAP under existing HK_ROOM_SUPPLY_DELIVERY/HOUSEKEEPING with Roman-Hindi/Hindi/Tamil/Malayalam aliases, semantic replenishment/count guidance and canonical committed catalog labels. Audited correction preserved original audio hash/transcript, linked SOAP and service, and policy-assigned Demo Housekeeping E/Synthetic Housekeeping Team queue1/1; status ASSIGNED, no fulfilment claimed. Future stock depletion leaves quantity null; exact answer clears only its uncertainty. Verified QR resolves absent model location while actual conflicts remain guarded. Production Go, isolated correction/dispatch and bounded live Roman/native-Hindi extraction checks PASS; final browser/app verification recorded in evidence. Owner UAT remains PENDING. Evidence (soap-meaning-routing-2026-12-06.md).

6 Dec active shared extraction switched to Sarvam conversation model with canonical validation unchanged. App-level two-item retained-context check and language-provider checks PASS; owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

Reference photo addition: 5 Dec reference-photo feature: caller paperclip → Camera/Photos → preview/remove → description → Send. Private JPG/PNG upload, scoped draft binding and saved original-byte gallery available to caller/desk/assigned runner; image never enters AI extraction. Desktop camera capture/denial/track release verified with synthetic Chrome device; native phone/physical UAT pending. Live synthetic request HD-7593503DE5AD saved/assigned Demo Linen A; original PNG hash and all desk/assigned-runner viewing PASS, unrelated runner denied. Corrected text evidence-quote prompt while retaining strict validation. Frontend36 suites/157 tests, production Go and isolated PostgreSQL image/scope checks PASS. Final runtime PID37996/build1794dd09287a51e104c3 CURRENT, original database healthy. Reference photo flow (request-reference-photos-2026-12-05.md).

**Goal:** Keep the four entry routes converged on factual validation; caller intent auto-submits when ready, while staff manual intake retains exact-revision review and confirmation.

**Status:** PARTIAL. **Implementation:** COMPLETE: shared draft/confirmation plus conservative model-uncertainty alias repair. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; three new alias regressions. **Browser/audio:** PARTIAL: typed representatives pass; corrected manual/clarification rerun blocked by live extraction rate limit. **Owner UAT:** PENDING.

**Affected surfaces:** | U04/U05/U09 | One caller composer; manual request/service/location/item/quantity/instruction fields; one active question card and editable answer | Submit request/Apply known fields; Send answer; Repeat/Stop speech when usable; Review; Correct; Clear/discard | | M01/M02 | Discard guard and current-revision summary; service tasks/location/quantity/instructions | Continue editing/Discard; Correct/Cancel; Confirm and submit only when ready |

**Session contract and exit checks:**
1. Inspect mounted UI, backend required-field logic and current tests; list discrepancies against R01-R05 before editing.
2. Unify final-text/source evidence and known manual-field handling; preserve original text, corrections, input mode and expected revision.
3. Verify known countable items receive catalog unit provenance without asking a unit question; absent quantity remains unresolved.
4. Verify trusted QR location avoids redundant questions and explicit conflict cannot silently switch rooms; manual authorized location selection remains separate.
5. Keep one short question per actual blocker, clear unknown-service/item behavior and no confirmation before readiness; preserve useful fields on errors.
6. Check correction invalidates stale readiness and caller submit intent commits only the latest validated revision with idempotency; retain staff manual explicit confirmation and available native TTS parity.

**Acceptance cases:** Cases: F1-01..04; F2-01..06 historical; X01-X08 current regressions. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Focused backend draft/clarification regressions for quantity-only, repair, unknown item and QR conflict.
- Component checks for CTA visibility/disabled state, concise active question, edit invalidation and extraction-error preservation.
- Browser typed/manual checks with no mic; use real configured provider only within existing synthetic test authorization and record failures honestly.
- Any changed prompt/validator/schema gets an explicit new scenario; no historical test result is rewritten.

**Evidence / handoff:** Dated evidence (W1-S01-closure-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

**Urgency behavior update (27 Oct):** Caller urgency evidence (caller-urgency-2026-10-27.md). Urgency is classified from request category and explicit safety/time evidence, with Routine as the fallback; no urgency reason is a required fact. Updated code and forward migration build, but automated/browser acceptance was not run for this addition. Owner exercise is F2-07 and remains PENDING.

**Caller submit/unmapped routing update (28 Oct):** Implementation evidence (caller-submit-2026-10-28.md). Caller Submit/Record Submit/Call intent auto-confirms and commits the exact current revision once factual blockers are resolved. Only actual missing/conflicting fields ask a question; an unmapped service is a staff routing decision, saved without an invented service and shown to active desk roles for manual team/person assignment. Manual staff intake retains visible review/confirm. Go and optimized frontend builds pass; automated/browser tests are not run and owner UAT remains PENDING.

### W1.S02 — Finish scoped catalog and operational staffing administration

**17 December reconciliation:** Scoped catalog/teams/profiles, General Desk, searchable numbered service table and persisted Edit routing delivered; other service-zone coverage and owner review remain. 9 Dec routing (service-routing-settings-2026-12-09.md). Prior dated results below retain their original scope.

Latest service routing follow-up: 9 Dec service routing repair: Settings Edit routing now atomically saves actual site team/required skill and catalog version/department; live automatic/manual dispatch uses persisted skill, including custom configured service codes. Added missing room-supply skill to existing Housekeeping A; distinct GAMCHHA catalog mapping and audited1051/1052 corrections/approvals preserve actual counts. All6 formerly unassigned requests1043/1045/1046/1048/1051/1052 now ASSIGNED to Housekeeping A or Linen A; unassigned0, no fulfilment. All12 service routes/labels synchronized. Production Go,2 isolated PostgreSQL tests, frontend3 suites/6 tests and actual Chrome4-width Settings save/API role/version/runner-feed checks PASS; original6 source drafts/transcripts unchanged. CURRENT PID13460/buildc9fff7fc9d205563f78b, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/device/provider UAT PENDING. Evidence (service-routing-settings-2026-12-09.md).

Latest authorized session policy: 5 Dec Admin caller inactivity policy implemented and explicitly saved at24 hours (version2). Active foreground interactions/voice renew the same identity and request tracking; background polling/focus reads do not extend access. Site-scoped versioned Admin settings, audit, expiry/revocation and non-revival guards verified. Migration021 additive; expired callers must rescan once. Production Go packages, isolated PostgreSQL lifecycle/tracking test, frontend35 suites/155 tests and actual Admin/caller Chrome/API checks PASS. PID10712/build656e1df6472c7ea5831e CURRENT; original DB healthy. Owner/device UAT PENDING. Caller inactivity policy (caller-session-policy-2026-12-05.md).

Current owner follow-up: 3 Dec call/assignment repair: failed/connecting Call retains red close/cancel without submitting; department versus actual assignment labels corrected. Live Annex water extraction/routing correct; eligible B 2/2 and E 3/3 capacity occupied by existing unfinished requests. All 12 routes active; seven structural service-zone coverage gaps documented, roster/work preserved. Frontend 33 suites/150 tests PASS; actual Chrome fresh-QR Call/assistant audio and busy-microphone close PASS, zero commits. PID 8760/build c8869665c26089db63c4 CURRENT, health/database connected. Exact owner microphone error and physical/owner UAT pending. Call/assignment audit (call-assignment-audit-2026-12-03.md).

**Goal:** Make the live staffing facts used by dispatch inspectable and editable through one scoped Admin surface; retain repeatable synthetic setup.

**Latest implementation:** Browser creation and ordinary login passed on 27 October; the new synthetic runner remains inactive/OFF_DUTY with no skills or zones. Add runner creates a fresh RUNNER identity, this site's inactive/OFF_DUTY profile and LOCAL login atomically. It never links another global identity or grants skills/zones/presence. Credential updates require an existing site account/profile, preserve external IdP accounts and revoke only that account's staff/intake scopes. Login/reset locking closes the stale-password session race. Eight guarded PostgreSQL subtests and three onboarding component tests pass; owner/browser UAT remains pending. Evidence (W1-scoped-runner-onboarding-2026-10-26.md).

**Status:** PARTIAL. **Implementation:** COMPLETE for scoped teams/profiles, new RUNNER + LOCAL login, member credential/session guards and team-first manual task routing; global identity/role administration unsupported. **Automated checks:** PASS for this change: frontend 27 suites/105 tests, optimized build, full Go unit suite, and separate guarded PostgreSQL assignment/desk-notice integration. **Browser/audio:** PARTIAL: prior Add runner checks pass; the new notice-to-team-to-owner flow has not had live browser review. **Owner UAT:** PENDING.

**Decision audit and routing expansion (27–28 Oct):** Decision and coverage audit (decision-audit-2026-10-27.md); routing expansion (decision-routing-expansion-2026-10-28.md). The offline baseline remains a separate 12-person/62-scenario policy fixture. Operational seed expanded to 8 teams/12 services/26 runners/24 assignment scenarios, with seven Annex-capable people added. Six of 76 semantic examples feed bounded prompt guidance; 28 held-out examples remain excluded. Water delivery now has an explicit Housekeeping service; Electrical and IT support have separate teams. This plan/data update and code build are not a live model accuracy result. Catalog breadth beyond these examples, workload inputs, native language and provider quality remain open.
**Unmapped service/manual routing repair (27 Oct):** Unmapped service routing (unmapped-service-routing-2026-10-27.md). Caller previews hide internal service-code uncertainty and unassigned tracking uses neutral waiting wording. First unassigned outcome queues one deduplicated in-app review notice per active site Admin, Supervisor and Operator. The owner dialog loads active teams, then refreshes candidates scoped to the selected team. Backend rechecks site, active team, runner role, zone, duty, heartbeat, capacity and mapped-service skill, then stores the selected team and owner. Safety/approval gates remain. Component/full Go tests, optimized build and guarded PostgreSQL assignment/notification integration pass; live browser/UAT remains pending.

**Affected surfaces:** | U14/M03 | Locations/QR, services/catalog, current assignment readiness; location label/zone; service requirements | Search; Open QR Link on each location and active-binding row; Issue/View/Open/Copy/Download/Print/Revoke QR; edit/save service under actual permissions | | U14/M04 | Staff/team/shift/skill/coverage/profile editors: site, team, skill validity, zones, active/on-duty, heartbeat/as-of, capacity | Add/Edit; Save/Cancel; validated deactivate; refresh conflict; avoid a separate global Staff Personas tab | | U01/U02 | Guarded four-role demo cards, runner selection and ordinary login | Enter role/Open assigned runner; sign in/out; one switch-role action; no credential publication |

**Session contract and exit checks:**
1. Read DATA and audit current seed/import/runtime helper boundaries before adding data; keep stable site codes/IDs and applied migrations.
2. COMPLETE for new dispatch runners: Admin Add runner always creates a fresh identity + site profile + LOCAL account transactionally; active site-team validation and unique username prevent wrong-site creation and partial saves. New profiles remain inactive/OFF_DUTY with no inferred skills/zones/heartbeat. Existing shared identity linking or global role changes are unsupported. Local credential resets require existing site membership and preserve other-site accounts.
3. Validate site/team/service/zone references, skill dates, capacities and version conflicts; surface why a staff member is ineligible.
4. Protect active assignments during deactivation/shift change and explain consequences; do not silently delete assigned staff or historical facts.
5. Ensure Admin/Supervisor/Operator permissions match actual route policy; role chooser stays restricted to the synthetic database/site.
6. Add only missing test fixtures with known initial/cleanup snapshots; do not reseed over user-edited profiles or erase completed demo requests.

**Acceptance cases:** Cases: X04; D01-D04; O01; existing P4 fixture scenarios. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Import/fixture reference checks and deterministic-time eligibility checks without reseeding the running demo.
- PostgreSQL team/profile and new-runner/member-account checks pass. Browser Add runner creation, password clearing, ordinary login and role denial passed on 27 October. One synthetic runner remains inactive/OFF_DUTY; profile-to-dispatch acceptance remains pending.
- Admin browser create/edit/cancel/conflict; operator denied; runner denied; verify the same saved team facts affect routing (browser review pending).
- QR issue/open/revoke and invalid/expired handling; ordinary login regression and production-disabled demo guard.
- Per-location QR access: each location and active-binding row can open its cached location link, or issue/open an additional link when the old token cannot be recovered; keep per-binding Revoke QR available and never revoke older links automatically.

**New runner owner UAT (PENDING):** Admin adds a synthetic runner with a chosen login; ordinary sign-in opens that runner's empty task view; Admin configures zones, verified skills, duty and capacity; a matching confirmed request routes to the actual available runner, who acknowledges/resolves it and updates caller tracking. Verify duplicate username and failed save retain the form without adding another identity. Cancel and successful save must clear the password. This is part of O01/D01 review; no owner pass is recorded by component/API tests.

**Evidence / handoff:** Site-scoped duty evidence (W1-site-scoped-duty-2026-10-26.md); prior profile evidence (W1-staff-assignment-closure-2026-10-26.md). Carry open criteria forward; do not infer PASS from historical or component-only results.

### W1.S03 — Assignment, runner exceptions and accountable reassignment

**17 December reconciliation:** Balanced eligible ownership queues, one in-progress task, atomic Start acknowledgement, versioned exceptions/reassignment and persisted team/skill routing delivered; broader exception/UAT remains. Queues (work-queue-and-staff-flow-2026-12-05.md), routing (service-routing-settings-2026-12-09.md). Prior dated results below retain their original scope.

Latest service routing follow-up: 9 Dec service routing repair: Settings Edit routing now atomically saves actual site team/required skill and catalog version/department; live automatic/manual dispatch uses persisted skill, including custom configured service codes. Added missing room-supply skill to existing Housekeeping A; distinct GAMCHHA catalog mapping and audited1051/1052 corrections/approvals preserve actual counts. All6 formerly unassigned requests1043/1045/1046/1048/1051/1052 now ASSIGNED to Housekeeping A or Linen A; unassigned0, no fulfilment. All12 service routes/labels synchronized. Production Go,2 isolated PostgreSQL tests, frontend3 suites/6 tests and actual Chrome4-width Settings save/API role/version/runner-feed checks PASS; original6 source drafts/transcripts unchanged. CURRENT PID13460/buildc9fff7fc9d205563f78b, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/device/provider UAT PENDING. Evidence (service-routing-settings-2026-12-09.md).

Latest routing/completion follow-up: 8 Dec remaining-request routing: #1038 water2 and #1005 apple pie1 corrected through audited service API, approved in Admin UI, policy-assigned eligible Housekeeping B/E and completed through actual Runner Start/Resolve with synthetic notes. Apple pie uses explicit Housekeeping delivery fallback because no catering team exists; no food-preparation claim. #1009 cleaning/towel routed to Housekeeping B and ON_HOLD through Runner Start/Hold pending owner towel quantity; original draft linen task was omitted at commit and its model-inferred1 is not confirmed. Zero unassigned, one held runner task. All original sources/drafts and recording/call metadata/transcripts unchanged;3 correction audits and2 completion notes verified read-only. Runner instruction-display gap recorded. No product/provider/reset/deployment change; CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected. Owner/physical UAT PENDING. Evidence (remaining-request-routing-2026-12-08.md).

Latest owner-authorized runner UI execution: 8 Dec owner-authorized pending runner completion: actual UI Start (atomic acknowledgement), labelled simulation completion note and Resolve completed9 tasks across7 runners; all24 runner counts now0. Operator verifies all9 parents COMPLETED/children RESOLVED, unchanged item quantities/units and visible acknowledgement/start/resolve history. Read-only database proof confirms9/9 exact synthetic notes persisted. No physical delivery/repair/care assertion. Three UNASSIGNED requests remain outside runner queues: #1005 apple pie, #1009 towel/cleaning, #1038 drinking water awaiting staff routing/approval; not forced complete. Known follow-up: Activity currently omits stored runner reason text. No source/provider/deployment/reset changes; original source/media preserved and sessions logged out. Runtime CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected; original demo PostgreSQL healthy15432. Owner/physical UAT PENDING. Evidence (runner-pending-completion-2026-12-08.md).

Latest queue/workflow delivery: 5 Dec owner-authorized queue dispatch: eligible busy runners receive balanced owned queues; prior capacity is workload weight, not a hard assignment cap. Urgent-first/oldest queue, one IN_PROGRESS per runner, direct Start with atomic acknowledgement, completion unlocks next; open compound siblings dispatch. Staff inbox quick queues, Runner current/next/compact queue and three detail tabs implemented across desk roles; queue position visible to caller/staff. Frontend36 suites/156 tests, production Go, two isolated PostgreSQL regressions and live390/1440 all-role read/browser checks PASS. HD-74859D86F4C0 now Housekeeping B queue2/2; no actual live fulfilment fabricated. PID36100/build7497f1e1535f51666489 CURRENT; original DB healthy. Owner/device UAT PENDING. Work queues and staff flow (work-queue-and-staff-flow-2026-12-05.md).

**Goal:** Close manual assign/reassign and supervisor exception paths while retaining deterministic automatic load balancing and one current owner.

**Status:** PARTIAL. **Implementation:** COMPLETE for local synthetic assignment/handoff/runner exceptions and in-app notices; hospital timeout/recipient approval pending. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; prior guarded capacity/handoff/old-owner/worker matrix retained. **Browser/audio:** PARTIAL: actual browser linen/HVAC owners and runner completion pass; reassignment/exception browser matrix remains. **Owner UAT:** PENDING.

**Latest result (27 Oct):** Manual owner and spill repair (manual-spill-2026-10-27.md). Admin/Supervisor/Operator browser picker PASS; Operator manually assigned the existing Annex water-spill request to Demo Housekeeping B, MANUAL provenance and runner feed verified. Runner denied; stale save denied. Added missing SPILL_CLEANUP while preserving profile settings. These historical checks do not cover the new bottled-water delivery request.

**Routing expansion (28 Oct):** Evidence (decision-routing-expansion-2026-10-28.md). Added the distinct Housekeeping room-supply service; moved ENG_ELECTRICAL from general Engineering to Electrical; added IT_SUPPORT. Seven active Annex runners were inserted additively, and the demo restarted so active runners receive local accounts. The current roster has Engineering, Electrical and IT runners in Annex; manual team/person assignment still enforces zone, skill, duty, heartbeat and capacity. Existing profile values and requests were not overwritten. Go build, fixture JSON parsing and guarded additive seed import passed; no assignment/test suite or model extraction was run. Request mappings and assignment cases are in the seed corpus; actual semantic classification, selection and owner UAT remain pending.

**Retry timeline fix (27 Oct):** Timeline retry cleanup (timeline-retries-2026-10-27.md). Existing 32 UNASSIGNED entries display as one waiting row; current-period retry timestamp updates without changing task version or appending unchanged lifecycle events. Separate tasks and a genuine return to waiting stay distinct. Caller UI is reviewed with an explicitly labelled history fixture, staff UI uses actual APIs. Owner UAT remains PENDING.

**Decision audit and expansion (27–28 Oct):** Decision and coverage audit (decision-audit-2026-10-27.md); routing expansion (decision-routing-expansion-2026-10-28.md). The separate healthy offline 12-person/62-scenario policy baseline is unchanged. The operational fixture now has 8 teams/12 services/26 runners/24 assignment scenarios. The extraction corpus has 76 cases (six bounded prompt references, 42 development, 28 held-out); these are draft labels, not measured model accuracy. Catalog/route synchronization and runtime workload inputs remain broader follow-ups.
**Desk-review notification repair (27 Oct):** First transition to an unassigned wait queues a deduplicated in-app request-review notification to active site Admin, Supervisor and Operator accounts. The guarded integration verifies all three receipts; live notice/browser acceptance remains pending. See Unmapped service routing (unmapped-service-routing-2026-10-27.md).

**Affected surfaces:** | U12/U17/M05 | Task owner/version, policy explanation, eligible/excluded candidates, workload/capacity/as-of and reason | Retry route; Assign/Reassign; Cancel; refresh stale candidates; exact version save | | U13/M06 | Owned task cards, instruction/location/department; completion note; hold/unable reason | Acknowledge; Start; Resolve; Hold/Unable; Confirm/Cancel; no old-owner mutation after reassignment |

**Session contract and exit checks:**
1. Audit current eligible filters/ranking/atomic reservation and inspect assignment-event source provenance; preserve automatic assignment evidence.
2. Implement only missing direct human assign/reassign controls with permission, task/owner version and reason; backend rechecks eligibility/capacity.
3. Release old reservation and reserve new capacity transactionally; old owner receives stand-down/current-version failure, never concurrent authority.
4. Wire decline/unavailable/no-ack/hold behavior to existing supervisor exception policy; use synthetic deadlines explicitly, not invented hospital policy.
5. Verify notification worker retries/deduplicates delivery separately from read/ack; background/external channels remain optional approved scope.
6. Update caller/staff tracking and assignment source from real persisted events; incomplete compound tasks stay visible.

**Acceptance cases:** Cases: D01-D06; X06-X08; O01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- PostgreSQL same-slot race, stale assignment/old-owner action, no-winner, capacity release and retry/idempotency assertions.
- Admin/Supervisor/Operator manual assign/reassign browser case; Runner/caller denied; Operator still cannot edit Admin roster/system settings.
- Runner acknowledge/start/resolve and hold/unable; caller sees actual owner and parent partial status.
- Duplicate notification receipt does not acknowledge, resolve or create an assignment; failed delivery stays visible.

**Evidence / handoff:** Dated evidence (W1-staff-assignment-closure-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W1.S04 — Manual and typed end-to-end acceptance on the current UI

Latest inline-confirmation follow-up: 9 Dec General Desk confirmation refinement: Confirm request now submits the current recap directly in chat; no confirmation popup. Saved receipt says Request confirmed and shared speech acknowledges Your request has been confirmed only after successful save/reconciliation, once; pending/failed saves cannot announce success. Focused4 suites/49 tests and mocked Chrome320/390/768/1440 timing/layout/no-dialog checks PASS; no real request/provider calls by this follow-up. Canonical build CURRENT PID36140/build28cbfd5143c57fd210d6, ready=true/database=connected, original PostgreSQL15432 verified. Owner/physical/audio UAT PENDING. Evidence (general-desk-inline-confirm-2026-12-09.md).

Latest General Desk follow-up: 9 Dec General Desk reception QR implemented and added in Settings (GENERAL_DESK service point). Caller quantity then registered-room clarification, numeric/ambiguous/unknown-room guards, contextual spoken/visible recap, correction and explicit revision confirmation; fixed-room behavior retained. Production Go/private PostgreSQL checks, frontend40 suites/243 tests plus final Call31 checks PASS. Actual Chrome real extraction/answers/correction/confirm saved synthetic #1047 Towel2/Room204, policy-assigned Demo Linen A; desk/runner readbacks match, no fulfilment. Final fixture320/390/768/1440 and actual361004-byte recap WAV PASS. CURRENT PID33328/buildf2424fee44489e2bc1f4, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/physical/native UAT PENDING. Evidence (general-desk-2026-12-09.md).

Latest request views and numbering: 5 Dec request-view redesign: removed duplicate header copy, always-visible Cards/List/Kanban switch, clear Open request CTA and shared labelled/bold hierarchy; explicit detail secondary actions and compact notes/media metadata. Additive migration024 assigns unique stable #1001+ display/search numbers while original refs/links remain intact. All34 original requests and identity fingerprint preserved; HD-DDBA17016A9A is #1034. Frontend38 suites/166 tests, production Go, private backfill/24-way uniqueness/receipt/search/queue checks and live three-role 390/1440 three-view navigation PASS. PID17040/buildc6a7f606c658cedf01b8 CURRENT; original DB healthy, owner/device UAT PENDING. Request views/numbers (request-views-and-numbers-2026-12-05.md).

Latest staff detail simplification: 5 Dec staff detail cleanup: two tabs (Overview/Activity), no duplicate sidebar or request-information block; one icon-labelled assignment section, visible photo gallery and collapsed original evidence/timing. Runner cards remove repeated facts and routine colour badges; actual photos open full size. Frontend37 suites/162 tests and actual Admin/Operator/Supervisor/assigned-runner Chrome390/1440 checks PASS. PID30224/builde0297c007058671efed3 CURRENT, original DB healthy; no backend/provider/request changes, owner/device UAT PENDING. Staff cleanup (staff-detail-simplification-2026-12-05.md).

Latest quantity follow-up: 5 Dec quantity repair: reported towel/water/soap quantities were already numeric 2 in saved JSON; UI now uses actual item counts across combined progress, chat, receipts and staff/runner cards. Explicit a/an and number-word extraction verified by three bounded live Groq samples; unknown plurals stay null. Frontend 37 suites/161 tests, production Go, private PostgreSQL and Chrome390/1440 checks PASS. PID26100/build75c78c8fbe3330c8635f CURRENT; original requests preserved, owner/device UAT PENDING. Quantity evidence (quantity-presentation-2026-12-05.md).

Current caller navigation follow-up: 3 Dec caller request library: persistent header shortcut with active/total counts opens searchable All/Active/Past request collection, mobile full-screen/desktop dialog and expandable actual assignment/status details. Full tracking cards removed from chat; concise save receipts and observed status/assignment updates link to the exact request. Visible-page 15s/focus refresh, snapshot deduplication, invalid-session stop and unsent composer preservation retained. Full frontend 33 suites/151 tests PASS; mocked Chrome 320/390/1440 navigation/layout checks PASS. PID 7520/build c46bc3976b9f87e69cb7 CURRENT; original DB healthy, no provider/data changes. Owner/device UAT PENDING. Caller request library (caller-request-library-2026-12-03.md).

**Maintenance follow-up (30 Oct):** Urgent SQL JSON parameters now have explicit types; the exact prior 500 was reproduced and fixed in an isolated database. Caller facts and staff-attention flags are distinct, and revised tests preserve exact-field/revision behavior. Current source, built files and the running backend are verified; owner/browser UAT remains pending. 30 Oct source/runtime cleanup (source-runtime-cleanup-2026-10-30.md).

**Goal:** Run the working two non-audio flows independently and prove current Admin/Operator/Runner/caller consistency before voice closure.

**Status:** PARTIAL. **Implementation:** COMPLETE: existing manual/typed workflow; latest manual review dead end repaired. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration. **Browser/audio:** PARTIAL: F2-01/F2-04 complete after caller reload; F2-05 distinct owners and 2/2 completion pass but exact 1/2 intermediate assertion remains; F1-02/03/04 post-fix reruns and F2-03/06 matrix remain; provider is rate-limited. **Owner UAT:** PENDING.

**Latest focused change (27 Oct):** Your requests now shows each task's hospital-scoped team, assigned person and status directly on the card. Completed work says Completed by; ended/unable assignments are labelled previous rather than current. Unknown assignment stays explicit. Focused frontend, PostgreSQL lifecycle and browser fixture checks: Caller assignment display (caller-assignment-2026-10-27.md). Owner UAT remains PENDING.

**Retry timeline fix (27 Oct):** Timeline retry cleanup (timeline-retries-2026-10-27.md). Existing 32 UNASSIGNED entries display as one waiting row; current-period retry timestamp updates without changing task version or appending unchanged lifecycle events. Separate tasks and a genuine return to waiting stay distinct. Caller UI is reviewed with an explicitly labelled history fixture, staff UI uses actual APIs. Owner UAT remains PENDING.

**Affected surfaces:** | U01/U09/U14 | Demo access; staff manual form; location QR issue/open | Enter roles; New request; Apply/Review/Confirm; View/Issue/Open QR | | U04/U05/U08 | Caller conversation, missing field, latest summary, saved tracking | Submit/Answer/Correct/Confirm; Track/Refresh; New request; no duplicate save | | U10/U11/U12/U13 | Shared staff card/detail/timeline and assigned runner task/history | Open reference; search/filter core facts; acknowledge/start/resolve; hold/reassign tests from S03 | | M01/M02/M05/M06 | Existing guards/review/reassignment/outcome confirmations | Every listed footer enabled/disabled state and safe cancel; keyboard/focus checks |

**Session contract and exit checks:**
1. Create a run record with environment, synthetic site/catalog/roster as-of and existing ticket count; preserve older owner-UAT work.
2. Rerun F1-01..04 and F2-01..06 with current quantity-only expectation; retain original 24 October results as history.
3. Run current X cases for QR conflict/revocation, quantity/unit, corrections, provider error and uncertain retry; no mic prerequisite.
4. Follow saved tasks through eligible dispatch, notification/read versus ack, runner start/resolve and caller refresh/reload.
5. Compare issue, department, owner, location, status, intake/assignment source, timing and partial completion in all relevant role views.
6. Record actual PASS/FAIL/NOT_RUN per case, repaired files/retests, final fixture restoration and owner-review packet.

**Acceptance cases:** Cases: F1-01..04; F2-01..06; X01-X08; D01-D06; O01/O02. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Focused tests first, then required Go/PostgreSQL and frontend component/build checks appropriate to actual changes.
- Real browser interactions for both F1/F2 and distinct roles; a direct API smoke does not replace them.
- Duplicate confirmations/network retry produce one result per idempotency contract; no leak across site/caller/runner.
- Narrow desktop/mobile viewport and unsaved navigation checks; physical phone audio remains W5.

**Evidence / handoff:** Browser evidence (W1-core-browser-closure-2026-10-26.md); live typed API evidence (W1-core-api-regression-2026-10-26.md); guarded PostgreSQL integration (W1-assignment-integration-2026-10-26.md). Continue open current-contract cases; do not infer PASS from historical or component-only results.

### W2.S01 — Capture, inactivity stop and caller review

Latest Sarvam follow-up: 6 Dec owner-requested Sarvam switch: active extraction sarvam-105b-conversations, STT saaras:v4, TTS bulbul:v4-flash. Added Sarvam JSON-mode extraction retaining strict server schema/evidence validation; no automatic Groq fallback. Auto-Detect sends unknown to Saaras, preserves original-script text and detected language for answers/questions; new caller preferences default Auto-Detect, saved explicit choices retained. Call prefers configured STT even with native recognition; Sarvam Record skips native captions and fills the message after Stop. Live synthetic Hindi/Tamil/Malayalam Bulbul -> auto Saaras -> validated Sarvam extraction PASS, each correct language and quantity2. Actual Chrome Record upload201/STT200/replay and mocked service-primary Call390/1440 memory/retry/End-save checks PASS, native recognition starts0. Frontend38 suites/184 tests and production Go PASS. No real request created; physical/native-speaker/owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

6 Dec position correction: floating Call moved to the right-hand corner above Record per owner request. CSS anchoring only; recording/call behavior unchanged. Owner/device UAT PENDING. Evidence (caller-floating-actions-2026-12-06.md).

6 Dec caller action placement: Record microphone beside the message field; Send appears with text. Call is a labelled floating button at lower-right above the composer, hidden during recording/review and the call screen. History reserves clearance and the control follows composer expansion. Frontend38 suites/171 tests PASS; Chrome mocked320/390/768/1440 empty/text/expanded layouts have no overflow or control overlap. Provider/backend/media behavior unchanged, owner/mobile-device UAT PENDING. Evidence (caller-floating-actions-2026-12-06.md).

Latest recording follow-up: 6 Dec Record repair: new supported recordings use directly captured mono16kHz WAV consistently for replay, private upload and stateless speech review. Measured microphone activity also resets the10s inactivity timer, so missing captions alone cannot stop audible capture. Actual Chrome390px with native captions absent, compressed decoder forced to fail and recorder callbacks delayed3650ms kept recording beyond10s; upload201, Whisper200 (two towels/Room203) and13.397s error-free replay PASS with zero decoder calls and zero request commits. Frontend38 suites/171 tests PASS; physical microphone/audibility and owner UAT PENDING. Record WAV evidence (record-wav-capture-2026-12-06.md). Canonical final build started PID38396/build3055cec2fde1f6a99f28; source/assets/executable/configuration match, ready=true/database=connected; original demo PostgreSQL healthy on127.0.0.1:15432.

**Goal:** Finish and verify actual browser capture/recognition and review behavior without changing the shared commit contract.

**Status:** PARTIAL. **Implementation:** COMPLETE: capture/review, shared live microphone track and corrected stateless server transcript response. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; 14 Record recovery/edit-preservation cases. **Browser/audio:** PARTIAL: real fake-mic Chrome capture, stop, preview progression and Groq autofill pass; native recognition, physical mic and audibility unaccepted. **Owner UAT:** PENDING.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U04/U06/M08 | Shared composer, recording notice, capture indicator/timer/live provisional text | Record; Stop recording; Cancel; Use text; no mic before gesture | | U06 review | Recorded blob player, editable final transcript, independent audio upload state | Play/Pause; Record again; Submit request; Retry upload when failed | | M01/recovery | Discard guard; denied/unsupported/silent/STT-failed/recorder-failed states | Continue editing/Discard; Retry where usable; type instead |

**Session contract and exit checks:**
1. Inspect current capture owners and supported MIME/recognition capability; eliminate concurrent competing mic sessions, not working preview code.
2. Reset Record?s 10-second inactivity timer on recognition events or measured live microphone activity; missing captions alone must not stop audible capture. Keep true-silence recovery and the existing295s maximum.
3. Finalize recognition/recording safely on Stop/timeout and release tracks/timers; ignore late callbacks after stop/unmount/new attempt.
4. Present local Play/Pause and editable final transcript before Submit; if audio exists but text is empty, keep player and invite typing.
5. Preserve transcript if audio capture fails and audio if STT fails; show honest independent states; switch modes without losing draft silently.
6. Submit only usable final/edited text plus permitted media reference into the shared draft; no durable ticket before final confirmation.

**Acceptance cases:** Cases: F3-01..04; F3-06; X01/X06. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Component fake-timer/manual-stop/retry/late-result/unmount tests for state logic.
- Real browser recording with successful captured bytes and audible caller preview; controlled test-browser lack of mic is NOT_RUN, not PASS.
- Permission denied/no device/STT unavailable/empty transcript; typed recovery remains usable.
- Confirm one microphone owner and usable Submit/disabled competing actions in every state.

**Evidence / handoff:** Record STT fallback evidence (W2-record-stt-fallback-2026-10-26.md); browser/audio evidence (W2-browser-followup-2026-10-26.md). Carry provider accuracy and owner UAT forward; do not infer a live-provider pass from mocked tests.

### W2.S02 — Durable private recording and authorized desk playback

Latest recording follow-up: 6 Dec Record repair: new supported recordings use directly captured mono16kHz WAV consistently for replay, private upload and stateless speech review. Measured microphone activity also resets the10s inactivity timer, so missing captions alone cannot stop audible capture. Actual Chrome390px with native captions absent, compressed decoder forced to fail and recorder callbacks delayed3650ms kept recording beyond10s; upload201, Whisper200 (two towels/Room203) and13.397s error-free replay PASS with zero decoder calls and zero request commits. Frontend38 suites/171 tests PASS; physical microphone/audibility and owner UAT PENDING. Record WAV evidence (record-wav-capture-2026-12-06.md). Canonical final build started PID38396/build3055cec2fde1f6a99f28; source/assets/executable/configuration match, ready=true/database=connected; original demo PostgreSQL healthy on127.0.0.1:15432.

Latest media context follow-up: 5 Dec labelled Media & context: shared desk/runner group for actual photos, voice recordings, call recordings/transcripts and original message; empty groups hidden, failures retriable. Recording reads now share existing site/current-owner or seven-day resolved runner photo scope; Admin management unchanged. Frontend38 suites/165 tests, production Go, private scope/expiry test and actual Chrome390/1440 original-audio decode/hash/unrelated-runner-denial checks PASS. PID20564/buildd4ccc3405d5966689ef4 CURRENT; original media/requests preserved, owner/device/audibility UAT PENDING. Media context (media-context-2026-12-05.md).

Reference photo addition: 5 Dec reference-photo feature: caller paperclip → Camera/Photos → preview/remove → description → Send. Private JPG/PNG upload, scoped draft binding and saved original-byte gallery available to caller/desk/assigned runner; image never enters AI extraction. Desktop camera capture/denial/track release verified with synthetic Chrome device; native phone/physical UAT pending. Live synthetic request HD-7593503DE5AD saved/assigned Demo Linen A; original PNG hash and all desk/assigned-runner viewing PASS, unrelated runner denied. Corrected text evidence-quote prompt while retaining strict validation. Frontend36 suites/157 tests, production Go and isolated PostgreSQL image/scope checks PASS. Final runtime PID37996/build1794dd09287a51e104c3 CURRENT, original database healthy. Reference photo flow (request-reference-photos-2026-12-05.md).

**Goal:** Close media upload/association/replay UX and access/recovery without turning local preview into a false persistence claim.

**Status:** PARTIAL. **Implementation:** COMPLETE: private media storage/linkage and scoped original-caller replay. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; live source API hash/idempotent replay PASS. **Browser/audio:** PARTIAL: browser player progression and actual private replay bytes verified; audible output/device and deletion-policy acceptance pending. **Owner UAT:** PENDING.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U06 | Upload pending/saved/failed, recording ID association and preserved local review | Retry same upload; Continue with transcript under explicit unavailable-audio notice | | U12/U16 | Original caller audio, duration/type/save state, original/corrected transcript and attachment status | Play/Pause/seek; Retry read; refresh; no public download URL by default | | Media access/retention feedback | Forbidden/unavailable/deleted/missing-config response and allowed audit event | Return to detail; retry safe read; no fake playback controls for missing bytes |

**Session contract and exit checks:**
1. Inspect existing private storage/MIME/checksum/size/duration validation and PostgreSQL association tests before adding routes/migrations.
2. Verify upload retries retain media identity and wrong caller/draft/session cannot attach or fetch recordings.
3. Finish staff player and transcript comparison on the one ticket detail; ordinary read permission and site/ticket checks remain backend-owned.
4. Verify successful confirmed commit links audio exactly once, retry/reload preserves it and cancellation/orphans have documented handling.
5. Apply versioned retention/delete controls from W4/W5; keep durations blank and cleanup disabled until actual configuration. Do not substitute a synthetic policy for hospital approval.
6. Test storage absent, failed upload/playback/read, draft refresh and text-only recovery independently of ticket save.

**Acceptance cases:** Cases: F3-05/F3-07/F3-08; F4-07 later; X06; O01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- PostgreSQL media/draft/commit linkage and unauthorized caller/site/staff checks.
- Real recorded bytes replay after caller/staff refresh; local blob playback alone cannot pass.
- Same-ID retry and failed commit do not attach media across requests; preserve hash/type association.
- Accessible player/UI failure states plus transcript original/correction provenance.

**Evidence / handoff:** Dated evidence (W2-browser-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W2.S03 — Recorded request end-to-end acceptance

**Latest caller presentation follow-up:** 15 Dec separate new-reply bubbles and empty composer verified by31 focused tests and mocked Chrome390/1440; cumulative analysis context preserved, no real provider/request mutation. Evidence (clarification-chat-text-2026-12-15.md). Physical/native/owner acceptance remains PENDING.

Latest caller shortcut follow-up: 8 Dec caller shortcut: removed Requests & status / active-total wording; Your requests: now has an adjacent bold actual session-total badge, including zero, with accessible count updates. Focused frontend 2 suites/14 tests and canonical build PASS; mocked Chrome counts0/2/12 at320/390/768/1440, navigation/input preservation and no overflow verified. CURRENT PID35440/build7a538c36601a4cd5f834, ready=true/database=connected; original demo PostgreSQL verified15432. Owner/device/audio UAT PENDING. Evidence (caller-request-count-2026-12-08.md).

Latest approved-copy follow-up: 8 Dec approved UI translations: owner explicitly approved the prepared493-string export; earlier automatic-review block resolved. Sarvam generated static dictionaries for 24 non-English choices, with all11,832 source/locale pairs covered, exact approved-source SHA256, placeholders and numeric/reference values validated. English stays source; no runtime translation call/new dependency or core backend change. Localized greetings and request-library service/item/status/queue labels use one reply language. Frontend40 suites/239 tests, translation48 checks, actual Chrome52/52 language/input/layout and12/12 mocked Tamil/Malayalam text/Record/Call flows PASS. No real ticket writes by tests; keyboard QR revoked/session logged out. CURRENT PID11720/build46d9d0d49ddcae7d6314, ready=true/database=connected, original PostgreSQL healthy15432. Machine wording/native/physical voice/owner UAT PENDING; voice coverage unchanged. Bundle538.35kB gzip advisory recorded. Evidence (caller-translations-2026-12-08.md). Next: owner/native-speaker physical conversation review; no further export approval needed for this corpus.

Latest caller language-flow follow-up: 8 Dec caller language flow: Automatic follows clear native-script/completed speech input and shows the detected language in the existing dropdown; manual English/native choice pins reply/interface language until Automatic is restored. Sarvam recognition is separate from reply locale; original text/audio, counts, IDs and draft revisions stay unchanged. Language switching rephrases one active bubble, including revisiting a language, without reanalysis/confirmation/commit. Added217 locally authored Tamil andMalayalam core copy entries each; removed review-preview banner from caller chat. Initial broader-copy export was blocked; owner approval and completed24-language generation now supersede that block (see current approved-copy follow-up). All191 frontend tests PASS; optimized build PASS. Final mocked Chrome12/12 text/Record/Call checks across Tamil/Malayalam390/1440 PASS: active dropdown/native questions/speech locale, English pin, no duplicate analysis/commit or overflow; source/revision retained. CURRENT PID36532/build058fa776c85a184065c4, ready=true/database=connected, original PostgreSQL healthy15432. No real requests created; owner/native/physical UAT PENDING. Evidence (caller-language-flow-2026-12-08.md). Approved corpus is now generated; preserve canonical intake and retain native/physical UAT as pending.

Latest language-matrix follow-up: 7 Dec language matrix: added26 synthetic cases (23 targets, Spanish/Arabic, Hinglish), dependency-free live runner and actual Chrome Unicode-input runner. Final typed facts26/26, native quantity/replay26/26 and browser390/1440 inputs52/52 PASS. Synthetic audio11 languages+Hinglish PASS in both Auto/selected modes;12 target recordings PENDING_AUDIO andSpanish/Arabic STT UNSUPPORTED. Fixed Sarvam Odia or-IN/od-IN boundary, native scalar counts despite wrong detected locale and uncounted-native-noun prompt guidance. Production Go PASS; existing mixed-service Hinglish live regression PASS. Initial failures retained. Typed Auto tags still wrong for Bodo/Dogri/Maithili/Nepali, English tag null; fact PASS does not certify language ID or reply localization. No commits, all drafts discarded/QRs revoked; no original data/key changes. CURRENT PID34192/build490d289ae82f070dc6b9, ready=true/database=connected, original PostgreSQL healthy15432. Native review/physical microphone/continuous Call/owner UAT PENDING. Evidence (language-intake-2026-12-07.md).

Latest Sarvam follow-up: 6 Dec owner-requested Sarvam switch: active extraction sarvam-105b-conversations, STT saaras:v4, TTS bulbul:v4-flash. Added Sarvam JSON-mode extraction retaining strict server schema/evidence validation; no automatic Groq fallback. Auto-Detect sends unknown to Saaras, preserves original-script text and detected language for answers/questions; new caller preferences default Auto-Detect, saved explicit choices retained. Call prefers configured STT even with native recognition; Sarvam Record skips native captions and fills the message after Stop. Live synthetic Hindi/Tamil/Malayalam Bulbul -> auto Saaras -> validated Sarvam extraction PASS, each correct language and quantity2. Actual Chrome Record upload201/STT200/replay and mocked service-primary Call390/1440 memory/retry/End-save checks PASS, native recognition starts0. Frontend38 suites/184 tests and production Go PASS. No real request created; physical/native-speaker/owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

Latest recording follow-up: 6 Dec Record repair: new supported recordings use directly captured mono16kHz WAV consistently for replay, private upload and stateless speech review. Measured microphone activity also resets the10s inactivity timer, so missing captions alone cannot stop audible capture. Actual Chrome390px with native captions absent, compressed decoder forced to fail and recorder callbacks delayed3650ms kept recording beyond10s; upload201, Whisper200 (two towels/Room203) and13.397s error-free replay PASS with zero decoder calls and zero request commits. Frontend38 suites/171 tests PASS; physical microphone/audibility and owner UAT PENDING. Record WAV evidence (record-wav-capture-2026-12-06.md). Canonical final build started PID38396/build3055cec2fde1f6a99f28; source/assets/executable/configuration match, ready=true/database=connected; original demo PostgreSQL healthy on127.0.0.1:15432.

Latest quantity follow-up: 5 Dec quantity repair: reported towel/water/soap quantities were already numeric 2 in saved JSON; UI now uses actual item counts across combined progress, chat, receipts and staff/runner cards. Explicit a/an and number-word extraction verified by three bounded live Groq samples; unknown plurals stay null. Frontend 37 suites/161 tests, production Go, private PostgreSQL and Chrome390/1440 checks PASS. PID26100/build75c78c8fbe3330c8635f CURRENT; original requests preserved, owner/device UAT PENDING. Quantity evidence (quantity-presentation-2026-12-05.md).

Latest status presentation: 5 Dec caller status focus: bold full-width colour/icon badge above update facts; single-task acknowledgement takes precedence over parent assigned label, terminal/compound states stay honest. Frontend37 suites/158 tests and mocked Chrome320/390/1440 checks PASS. PID35228/build8fb2a37cb7439b9b7a62 CURRENT; original DB healthy, no backend/data/provider changes. Status focus (status-focus-2026-12-05.md).

Assistant presentation follow-up: 5 Dec assistant message hierarchy: shared renderer for questions/replies, draft summaries, saved receipts and factual status updates. Important outcome/request is bold first; actual fields use separate Label: value rows, secondary sender/time and existing request links. Full frontend 33 suites/151 tests PASS; Chrome mocked 320/390/1440 receipt/update/navigation checks PASS. PID 18088/build e62decfd1bf2f8f178d5 CURRENT; original DB healthy. No provider/backend/data change; physical/owner UAT PENDING. AI message hierarchy (ai-message-hierarchy-2026-12-05.md).

Latest receipt refinement: 4 Dec saved-request chat receipt now uses a check-mark heading and separate icon-labelled Request, Location and Reference rows, with a per-request View request action. Actual returned fields preserved; no provider/data/backend changes. Canonical build and Chrome mocked 320/390/1440 layout/navigation checks PASS; PID 25860/build 47fc441c7d1beafe3c85 CURRENT, original DB healthy. Owner/device UAT PENDING. Saved receipt layout (saved-receipt-layout-2026-12-04.md).

Current caller navigation follow-up: 3 Dec caller request library: persistent header shortcut with active/total counts opens searchable All/Active/Past request collection, mobile full-screen/desktop dialog and expandable actual assignment/status details. Full tracking cards removed from chat; concise save receipts and observed status/assignment updates link to the exact request. Visible-page 15s/focus refresh, snapshot deduplication, invalid-session stop and unsent composer preservation retained. Full frontend 33 suites/151 tests PASS; mocked Chrome 320/390/1440 navigation/layout checks PASS. PID 7520/build c46bc3976b9f87e69cb7 CURRENT; original DB healthy, no provider/data changes. Owner/device UAT PENDING. Caller request library (caller-request-library-2026-12-03.md).

**3 Dec conversation media:** Recorded original audio now remains playable in chat after send/reset with transcript/seek; new audio/history regressions PASS within full 32 suites/141 tests. Browser replay proof and scope in evidence (caller-conversation-media-2026-12-03.md); physical/owner acceptance remains separate.

**3 Dec owner refinement:** Compact bubbles/growing composer; visible high-contrast microphone restored after Call and after save. Submitted local preview resets without deleting server audio. Full frontend 138 tests PASS, including new recording after a saved Call and delayed-upload capture guard. Evidence (caller-chat-refinement-2026-12-03.md).

**3 Dec caller chat delivery:** WhatsApp-style conversation/bottom composer and microphone/recording-review controls implemented; Enter/Shift+Enter and actual clarification-history regression PASS. Full frontend 137 tests and 18 desktop/phone mocked browser states PASS, canonical runtime CURRENT. No new live provider/device/owner acceptance or database request commit in this UI review. Evidence (caller-chat-2026-12-03.md).

**30 Oct owner report and refinement:** The user reports basic Record works. Record keeps Stop/replay/Submit; natural recognition pauses now resume without dropping prior text. Play/Pause, real seek/time and recovery are preserved in the clearer player. Current regressions and synthetic desktop/390px render pass; new owner retest pending. 30 Oct pacing and owner report (voice-pacing-2026-10-30.md).

**Goal:** Prove F3 as one complete request flow and preserve separate audio, text, routing and language evidence.

**Status:** PARTIAL. **Implementation:** COMPLETE: Record-to-shared-draft/commit/dispatch/runner pipeline. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; actual Groq Record-source media/commit/runner/tracking API PASS. **Browser/audio:** PARTIAL: browser captured/played/autofilled/corrected text to ready draft; complete F3 browser matrix, native speech and audible output remain. **Owner UAT:** PENDING.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U04-U06/M01/M02 | Record review, clarification and latest summary | Record/Stop/Play/Edit/Submit; Send answer; Repeat if supported; Review/Confirm; cancel/discard | | U08/U12/U13/U16 | Caller tracking, staff recording review and real runner task | Refresh/reload; staff Play/Pause; acknowledge/start/resolve; inspect final timeline |

**Session contract and exit checks:**
1. Prepare rights-cleared synthetic input and expected transcript; label synthetic pipeline evidence versus human/native-language quality.
2. Execute F3-01..08 with real supported-browser audio, including manual stop, inactivity, edit, silence/denial and upload recovery.
3. Test missing quantity is shown/spoken once where available; catalog unit is supplied; trusted room reused; confirm current summary.
4. Follow assignment to actual runner, lifecycle and caller completion; compare original audio/transcript to resulting service facts.
5. Refresh both caller and desk; verify scoped persistent replay and no duplicate submission.
6. Publish evidence by layer/browser/locale; retain unsupported/microphone-unavailable cases NOT_RUN and phase partial until actual exit criteria pass.

**Acceptance cases:** Cases: F3-01..08; X01-X06; D01/D05; L01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- F3 real browser run plus relevant component/backend/PostgreSQL/build checks after repairs.
- Wrong-caller/staff playback denied; duplicate upload/commit stays one request.
- No native-language accuracy claim from English synthetic audio or scripted transcript injection.
- F1/F2 smoke regressions remain usable after speech changes.

**Evidence / handoff:** Dated evidence (W2-browser-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W3.S01 — Automatic turn-taking and caller auto-submit

**17 December reconciliation:** Service-preferred Sarvam/native recovery turn controller, PCM review, pause/interruption/context guards and End/General Desk explicit confirmation delivered; physical conversations pending. 6 Dec providers (sarvam-indic-switch-2026-12-06.md), Call state (call-conversation-state-2026-12-06.md). Prior dated results below retain their original scope.

Latest approved-copy follow-up: 8 Dec approved UI translations: owner explicitly approved the prepared493-string export; earlier automatic-review block resolved. Sarvam generated static dictionaries for 24 non-English choices, with all11,832 source/locale pairs covered, exact approved-source SHA256, placeholders and numeric/reference values validated. English stays source; no runtime translation call/new dependency or core backend change. Localized greetings and request-library service/item/status/queue labels use one reply language. Frontend40 suites/239 tests, translation48 checks, actual Chrome52/52 language/input/layout and12/12 mocked Tamil/Malayalam text/Record/Call flows PASS. No real ticket writes by tests; keyboard QR revoked/session logged out. CURRENT PID11720/build46d9d0d49ddcae7d6314, ready=true/database=connected, original PostgreSQL healthy15432. Machine wording/native/physical voice/owner UAT PENDING; voice coverage unchanged. Bundle538.35kB gzip advisory recorded. Evidence (caller-translations-2026-12-08.md). Next: owner/native-speaker physical conversation review; no further export approval needed for this corpus.

Latest caller language-flow follow-up: 8 Dec caller language flow: Automatic follows clear native-script/completed speech input and shows the detected language in the existing dropdown; manual English/native choice pins reply/interface language until Automatic is restored. Sarvam recognition is separate from reply locale; original text/audio, counts, IDs and draft revisions stay unchanged. Language switching rephrases one active bubble, including revisiting a language, without reanalysis/confirmation/commit. Added217 locally authored Tamil andMalayalam core copy entries each; removed review-preview banner from caller chat. Initial broader-copy export was blocked; owner approval and completed24-language generation now supersede that block (see current approved-copy follow-up). All191 frontend tests PASS; optimized build PASS. Final mocked Chrome12/12 text/Record/Call checks across Tamil/Malayalam390/1440 PASS: active dropdown/native questions/speech locale, English pin, no duplicate analysis/commit or overflow; source/revision retained. CURRENT PID36532/build058fa776c85a184065c4, ready=true/database=connected, original PostgreSQL healthy15432. No real requests created; owner/native/physical UAT PENDING. Evidence (caller-language-flow-2026-12-08.md). Approved corpus is now generated; preserve canonical intake and retain native/physical UAT as pending.

Latest Sarvam follow-up: 6 Dec owner-requested Sarvam switch: active extraction sarvam-105b-conversations, STT saaras:v4, TTS bulbul:v4-flash. Added Sarvam JSON-mode extraction retaining strict server schema/evidence validation; no automatic Groq fallback. Auto-Detect sends unknown to Saaras, preserves original-script text and detected language for answers/questions; new caller preferences default Auto-Detect, saved explicit choices retained. Call prefers configured STT even with native recognition; Sarvam Record skips native captions and fills the message after Stop. Live synthetic Hindi/Tamil/Malayalam Bulbul -> auto Saaras -> validated Sarvam extraction PASS, each correct language and quantity2. Actual Chrome Record upload201/STT200/replay and mocked service-primary Call390/1440 memory/retry/End-save checks PASS, native recognition starts0. Frontend38 suites/184 tests and production Go PASS. No real request created; physical/native-speaker/owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

Latest conversation follow-up: 6 Dec Call conversation repair: retain accepted answer context for later corrections/additions; deduplicate prompts across revision/re-extraction and rebase only unchanged questions within the same draft; unresolved answers get rephrase recovery. Ready calls recap actual draft facts, Anything else/No retains request until End. Native speech interruption transfers first words/original clip; service-only fallback reviews captured speech before interruption; matching assistant-text echo ignored and obsolete playback cannot report completion or resume listening. Groq failure preserves draft/answer with explicit same-turn-ID Retry analysis, no automatic retry loop. Frontend38 suites/182 tests and mocked actual Chrome390/1440 retry/interruption/context/End-save sequence PASS. One real Groq context extraction returned2 towels+1 soap READY_TO_CONFIRM; no real request commit. Owner/physical audio UAT PENDING. Evidence (call-conversation-state-2026-12-06.md).

Latest decode follow-up: 6 Dec Call decode repair: service speech review prefers live mono PCM WAV from the authorized stream, avoiding compressed recording decode while retaining original archive bytes. Fallback decode errors now give repeat/type recovery. Exact saved recent clip decodes separately, so original physical failure cause remains unproven. Frontend38 suites/170 tests and actual Chrome forced-decode-failure capture plus one real STT200 (two towels/Room203) PASS; no request created. PID29972/buildb77989d0cab786eaf9c7 CURRENT, original DB healthy. Owner/device UAT PENDING. Call decode (call-audio-decode-2026-12-06.md).

**Goal:** Finish and verify conversational orchestration using the existing browser panel/shared draft rather than another extraction pipeline.

**Status:** PARTIAL. **Implementation:** COMPLETE: native/configured-service recognition, automatic silence turns, original-turn capture, pre-mic notice and revision/cancellation guards. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: code-level service/native turn tests pass; actual native item error and audible-device acceptance remain unresolved. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U07/M08 | Call notice and speaker-labelled conversation with greeting/listen/speak/understand/saved states | Start/End; Mute/Repeat; Retry voice; Use text; no telephony ringing | | U05 | Active field context and current validated request | Automatic validated answer application; ask only blockers; commit after End call intent and the final required fact; preserve correction path while a field is active | | U04/U08 | Shared multipurpose area, text fallback and saved tracking | Type answer; Track/New request after save |

**Session contract and exit checks:**
1. Inspect current BrowserCallPanel controller/events and fake tests; identify missing transitions before changing working behavior.
2. Greet or recap the existing ready request after user gesture/capability readiness; show the exact message and observe recognized non-echo interruptions during playback before resuming the normal caller turn.
3. Apply final caller turns to the correct task/field/revision; ask only actual blockers and commit automatically once required facts validate.
4. Commit only the exact current revision with a stable idempotency key; stale answers/corrections cannot commit old data. Call does not ask the caller to say yes after the request is complete.
5. Gate normal request processing during assistant output while an interruption observer retains actual first words/audio; cancel obsolete turn/model/TTS results. End/unmount releases mic/timers/playback and cannot cancel an already saved request.
6. Keep typed corrections/recovery in the same draft and separate native/server capability errors; no manufactured audio or provider success.

**Acceptance cases:** Cases: F4-01..06; X01-X06. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Component controller sequences for greeting, speak/listen, timeout, correction, stale result, disconnect and unmount.
- Backend answer/confirmation revision checks and same-key commit/reconcile.
- Real browser interactive audio with no per-turn manual answer-save requirement; UI text parity checked separately.
- Native unsupported/sound disabled/server fallback unavailable preserve text path.

**Evidence / handoff:** Dated evidence (W3-call-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W3.S02 — Resolve and implement exact two-sided Call recording

**17 December reconciliation:** Original caller/assistant segment archive and selected Bulbul adapter delivered; original-byte synthetic/provider/browser checks recorded; native archive LIMITED and physical audibility pending. Provider selection (sarvam-indic-switch-2026-12-06.md), 3-route synthetic E2E (three-route-e2e-2026-12-03.md). Prior dated results below retain their original scope.

**Goal:** Meet R09 without conflating native spoken text, reconstructed speech and actual assistant audio.

**Status:** PARTIAL. **Implementation:** COMPLETE: provider-neutral original caller/assistant segments, stable retries, playback markers, manifest, draft/ticket binding and scoped replay; live adapter selection remains open. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: original synthetic WAV/idempotent replay/hash/scope/retention integration and frontend playback/interruption/fallback pass; configured live assistant audio and audible two-sided replay pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U07/M08 | Accurate call recording notice and archive capability state | Start/Cancel/Use text; never claim both sides archived with native-only TTS | | U12/U16 | Timestamped caller/assistant turns and actual segment/track player; original/corrected text | Play/Pause/seek per turn or aligned full archive; unavailable/retry; label reconstruction distinctly |

**Session contract and exit checks:**
1. Implement both explicit capability states: limited native archive and configured original audio-returning adapter; strict exact both-sided acceptance remains.
2. Keep provider selection open as requested. Do not procure/choose an adapter or accept terms automatically; code/tests use the generic interface.
3. Store actual returned assistant segments and caller segments keyed by session/turn/timestamp. Apply saved notice and expose native/server limitations.
4. Associate tracks/transcripts with draft and confirmed ticket; handle partial upload, retry, ordering, interruption and hash verification without duplicate turns.
5. Provide scoped desk replay for original actual audio; do not record speaker acoustically or silently re-synthesize historical text.
6. Keep typed/Record prompt TTS independent of Call archive provider; preserve current private storage and no secret exposure.

**Acceptance cases:** Cases: F4-07/F4-08; F3-07; O01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Deterministic ordering/association/partial retry tests with actual audio fixture bytes and labelled synthetic provenance.
- Backend authorization/retention/access checks plus caller/staff session ownership.
- Real Call replay demonstrates both original caller and assistant audio, including interruption and refresh.
- If provider/decision unavailable, mark only archive criterion BLOCKED with exact requirement; do not claim full W3 complete.

**Evidence / handoff:** Dated evidence (W3-call-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W3.S03 — Conversational Call end-to-end acceptance

**17 December reconciliation:** Call accepted-answer context, explicit stable retry, current-revision confirmation and saved-only speech implemented; selected-provider synthetic checks pass within dated scope, physical/native owner conversation acceptance pending. Call state (call-conversation-state-2026-12-06.md), inline confirmation (general-desk-inline-confirm-2026-12-09.md). Prior dated results below retain their original scope.

Latest Sarvam follow-up: 6 Dec owner-requested Sarvam switch: active extraction sarvam-105b-conversations, STT saaras:v4, TTS bulbul:v4-flash. Added Sarvam JSON-mode extraction retaining strict server schema/evidence validation; no automatic Groq fallback. Auto-Detect sends unknown to Saaras, preserves original-script text and detected language for answers/questions; new caller preferences default Auto-Detect, saved explicit choices retained. Call prefers configured STT even with native recognition; Sarvam Record skips native captions and fills the message after Stop. Live synthetic Hindi/Tamil/Malayalam Bulbul -> auto Saaras -> validated Sarvam extraction PASS, each correct language and quantity2. Actual Chrome Record upload201/STT200/replay and mocked service-primary Call390/1440 memory/retry/End-save checks PASS, native recognition starts0. Frontend38 suites/184 tests and production Go PASS. No real request created; physical/native-speaker/owner UAT PENDING. Evidence (sarvam-indic-switch-2026-12-06.md).

Current owner follow-up: 3 Dec call/assignment repair: failed/connecting Call retains red close/cancel without submitting; department versus actual assignment labels corrected. Live Annex water extraction/routing correct; eligible B 2/2 and E 3/3 capacity occupied by existing unfinished requests. All 12 routes active; seven structural service-zone coverage gaps documented, roster/work preserved. Frontend 33 suites/150 tests PASS; actual Chrome fresh-QR Call/assistant audio and busy-microphone close PASS, zero commits. PID 8760/build c8869665c26089db63c4 CURRENT, health/database connected. Exact owner microphone error and physical/owner UAT pending. Call/assignment audit (call-assignment-audit-2026-12-03.md).

**3 Dec conversation media:** Actual AI reply text/returned original audio and caller turns retained in chat, factual ended-call card and request recaps implemented. No historical re-synthesis or fabricated mixed recording; local continuous replay is caller-microphone-only and AI replies replay separately. Full 141 tests PASS; mock browser playback and final runtime are in evidence (caller-conversation-media-2026-12-03.md). Owner/device UAT remains separate.

**3 Dec owner refinement:** Active Call fills the viewport; End call dismisses it after final-turn flush, returning to chat while original uploads finish invisibly. Capture stays disabled only while pending. Full frontend 138 tests PASS; mocked browser and final runtime results are dated separately from owner/device acceptance. Evidence (caller-chat-refinement-2026-12-03.md).

**3 Dec call-screen delivery:** Dedicated caller Call view with actual status/captions, repeat, functional assistant mute, text recovery and red End call visible within 320×668 and larger viewports. Pending speech is invalidated on mute; original interrupted audio remains archived. Existing final-word, silent-tail and save-once regressions pass; full frontend 137 tests PASS. UI review uses mocked browser API states, not a new provider/device acceptance claim. Evidence (caller-chat-2026-12-03.md).

**3 Dec separate-route execution:** Real-provider Chrome caller Type/Record/Call representatives now save and reach caller COMPLETED through actual assigned-runner API lifecycle. Call quantity plus explicit End call PASS after skipping transcription for a detected silent tail; original tail bytes remain archived. Original two-sided Call coverage COMPLETE, assistant browser playback COMPLETED, all five originals retrieved. Full frontend 31 suites/134 tests and canonical current runtime PASS. Physical microphone, human audible replay/naturalness, Hindi/mobile and broader cases/owner UAT remain pending. Evidence (three-route-e2e-2026-12-03.md).

**30 Oct owner report and refinement:** The user reports basic Call works. Turns now allow two seconds quiet; required-detail answers remain automatic on the exact field, but final save waits for End call and audio/last-turn finalization. Current regressions pass including End during the last quantity answer; new owner pacing retest pending. 30 Oct pacing and owner report (voice-pacing-2026-10-30.md).

**Goal:** Verify F4 as a real dialogue-to-fulfilment flow and regress text/Record parity.

**Status:** PARTIAL. **Implementation:** COMPLETE for local implementation: service/native turn orchestration, current-field answers, correction/confirmation, original archive and typed recovery; live conversational acceptance pending. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: synthetic service conversation asks quantity and confirms exact revision; browser notice/text recovery pass; real multi-turn/provider/device acceptance pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest UX delivery (29 Oct):** Direct voice actions with an inline recording notice, one shared input/Submit, state-specific replay/cancel/re-record/discard/recovery, automatic capability selection and motion feedback. Frontend 28 suites/110 tests and optimized build PASS; live initial desktop/mobile UI plus synthetic state renders reviewed. Prior provider/device/owner limits remain. Evidence (caller-voice-2026-10-29.md).

**Affected surfaces:** | U07/U05/M02 | Call conversation, missing question, current summary and correction | Start/answer/repeat/mute/correct/confirm/end; visible counterparts to every spoken action | | U08/U12/U13/U16 | Actual saved request, owner/lifecycle, archive and transcript | Track/Refresh; Play/Pause; acknowledge/start/resolve; access denied recovery |

**Session contract and exit checks:**
1. Record browser/locale/input and actual capture/playback/provider availability; set synthetic request/expected facts and clean initial state.
2. Execute F4-01..08, including towel quantity, trusted room, correction, compound request, silence/echo/late turn, cancel and same-key retry.
3. Confirm the assistant does not promise delivery before save/assignment/ack; visible and spoken question/summary agree.
4. Follow the real dispatch/runner/tracking path; no separate fake Call ticket store or manual prefilled ticket substitution.
5. Replay actual caller/assistant archive after refresh, or retain explicit R09 failure/blocker; compare turn timestamps and current facts.
6. Run non-audio F1/F2 and Record regression as appropriate; publish layer-specific evidence and phase-review packet.

**Acceptance cases:** Cases: F4-01..08; F1/F2 smoke; F3-01; D01/D05; L01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Real browser audio is required for F4 PASS; injected transcripts test shared JSON only.
- Explicit speech confirmation targets latest summary; unknown/negated yes does not save.
- Wrong runner/caller/media scope denied; partial compound status and one-owner behavior correct.
- Rerun focused backend/frontend/PostgreSQL/build checks for actual fixes; no unrelated repeat testing.

**Evidence / handoff:** Dated evidence (W3-call-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W4.S01 — Complete ticket controls, SLA and truthful operational metrics

**17 December reconciliation:** Overview/Activity, shared Media & context, numeric item counts/request identity and balanced runner task presentation implemented; policy/metric and owner acceptance remain. Staff detail (staff-detail-simplification-2026-12-05.md), media (media-context-2026-12-05.md). Prior dated results below retain their original scope.

**Goal:** Finish outstanding inbox/detail/edit/timing/dashboard behavior using the existing shared cards and durable events.

**Latest implementation:** Isolated restart/recipient verification is complete for this slice. Eighteen independent worker processes prove durable handoff, abandoned-transaction/expired-claim recovery, exact saved SUPERVISOR/ADMIN role, unavailable-recipient retry and stable deduplication. Delivery now revalidates clock/ticket state, cancels obsolete/invalid intents and defers paused/not-due clocks. Migration 017 prevents cancelled intents also being marked delivered. Evidence (W4-sla-restart-recipients-2026-10-26.md). Browser/hospital-policy acceptance remains pending.

**Status:** PARTIAL. **Implementation:** COMPLETE for local ticket corrections, policy-versioned clocks, metrics and restart/stale-intent recovery; hospital policy approval pending. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; prior isolated 18-process SLA/recipient matrix retained. **Browser/audio:** PARTIAL: desktop Supervisor overview and role viewport sample pass; full controls/cohort/drill-down browser matrix and hospital acceptance pending. **Owner UAT:** PENDING.

**Latest staff UX delivery (29 Oct):** Grouped request data and contextual actions, a shared account bell/sidebar unread feed, explicit read state and scoped task redirects. Frontend 30 suites/124 tests, 7/7 final notification follow-up and build PASS; live desktop role samples and Operator mobile reviewed. The 29 Oct terminology follow-up changes visible labels and user-facing API errors to Request; no tests/browser were run for copy. Owner UAT stays pending. Staff evidence (staff-ticket-ux-2026-10-29.md); terminology evidence (request-language-2026-10-29.md).

**Affected surfaces:** | U10/U11 | Shared card/list/board and query cohort; source/priority/status/department/date filters | Search, filter/reset, view switch, refresh; advanced filters/pagination/realtime only with actual implementation | | U12/M09/M06 | Current task facts, notes, editable permitted fields/reason and full timeline | Open details; validate/edit/review/save; add note; authorized hold/close/reopen with reason | | U15/U18/M07 | KPI/time-to-assign/ack/resolution/TAT; policy clocks; attention and charts | Date/filter/drill-down; chart display; policy edit/save/cancel; synthetic/approved labels |

**Session contract and exit checks:**
1. Inspect current card/detail/timing implementation; keep existing shared hierarchy/provenance and identify remaining filter/edit controls only.
2. Implement consistent server filtering/pagination/cohorts; realtime is optional transport, not a reason to fake enablement.
3. COMPLETE for summary, instructions and existing-item quantities on an open unassigned task: reason, ticket/task versions and before/after audit are persisted; original caller evidence stays immutable and active assignments cannot be invalidated. Service/location/item/unit correction remains deliberately out of scope for this control.
4. Define per-ticket open age/time-to-assign/ack/resolution and aggregate MTTR/TAT cohort labels; unknown timestamps remain unavailable, not zero.
5. COMPLETE for versioned policy snapshot, all-open-task hold pause/resume and isolated worker-process restart/recipient matrix. Exact saved role, missing/invalid recipients, transactional/claim recovery, duplicate prevention and paused/obsolete queued intents are verified. Running API-server restart/browser acceptance and approved hospital policy remain pending.
6. Reconcile dashboard charts/KPIs/drill-down with the same site/timezone/query cohort and completed-ticket behavior.

**Acceptance cases:** Cases: O02-O05; D05/D06; X05/X08. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- PostgreSQL filter/site/timezone/metric boundaries and SLA duplicate/restart/pause behavior.
- UI filter/card/list/board equivalence and stale edit failure preservation.
- Browser Admin/Operator/Supervisor review, populated and empty/overdue/partial states.
- No MTTR label on a single request duration; no drawn timeline stage without durable event.

**Evidence / handoff:** Dated evidence (W4-detail-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W4.S02 — Operational policy, permissions and delivery configuration

Latest service routing follow-up: 9 Dec service routing repair: Settings Edit routing now atomically saves actual site team/required skill and catalog version/department; live automatic/manual dispatch uses persisted skill, including custom configured service codes. Added missing room-supply skill to existing Housekeeping A; distinct GAMCHHA catalog mapping and audited1051/1052 corrections/approvals preserve actual counts. All6 formerly unassigned requests1043/1045/1046/1048/1051/1052 now ASSIGNED to Housekeeping A or Linen A; unassigned0, no fulfilment. All12 service routes/labels synchronized. Production Go,2 isolated PostgreSQL tests, frontend3 suites/6 tests and actual Chrome4-width Settings save/API role/version/runner-feed checks PASS; original6 source drafts/transcripts unchanged. CURRENT PID13460/buildc9fff7fc9d205563f78b, ready=true/database=connected; original PostgreSQL15432 preserved. Owner/device/provider UAT PENDING. Evidence (service-routing-settings-2026-12-09.md).

Latest catalog vocabulary: 9 Dec catalog vocabulary: owner-requested research filled all9 previously itemless/wordless service types with71 saved request words/examples and readable names via versioned Admin API. Repairs/cleaning/IT/clinical/transfers use service aliases;7 delivery items and all routing/required-field/review flags preserved. Table displays/searches saved words; frontend2/2 and actual Chrome320/390/768/1440 checks PASS. Post-restart preview has zero changes; CURRENT PID40080/build7952eac53ae8689a6510, ready=true/database=connected, original PostgreSQL15432 verified. Provider recognition accuracy untested; owner/device UAT PENDING. Evidence (catalog-request-words-2026-12-09.md).

Latest service responsibility table: 9 Dec Service catalog now uses a department-grouped table with numbered request types/items, units/aliases/requirements/review state and existing edit/add controls. Routing department/skill metadata comes from the same existing assignment lookup; missing rules or catalog mismatches are explicit, with no policy/data rewrite. Focused frontend2 suites/4 tests and production Go PASS. Actual read-only Chrome320/390/768/1440 verifies all8 departments/12 types/7 items, stable search numbering, editors, keyboard table scrolling and unchanged catalog JSON; no page overflow/errors. CURRENT PID35612/builda254a46262e82b7346cb, ready=true/database=connected, original PostgreSQL15432 verified. Owner/device UAT PENDING. Evidence (service-catalog-table-2026-12-09.md).

Latest authorized session policy: 5 Dec Admin caller inactivity policy implemented and explicitly saved at24 hours (version2). Active foreground interactions/voice renew the same identity and request tracking; background polling/focus reads do not extend access. Site-scoped versioned Admin settings, audit, expiry/revocation and non-revival guards verified. Migration021 additive; expired callers must rescan once. Production Go packages, isolated PostgreSQL lifecycle/tracking test, frontend35 suites/155 tests and actual Admin/caller Chrome/API checks PASS. PID10712/build656e1df6472c7ea5831e CURRENT; original DB healthy. Owner/device UAT PENDING. Caller inactivity policy (caller-session-policy-2026-12-05.md).

**Goal:** Close hospital-policy and operational access gaps without recreating retired fake settings or sending unauthorized real notifications.

**Status:** PARTIAL. **Implementation:** COMPLETE for configurable local controls: recording notice/policy versions, retention/orphan settings, approved-help fields, permissions, holds, preview/delete/audit; actual hospital decisions pending. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: live Admin defaults/discard/mobile and 12 non-Admin denials pass; actual hospital policy and audio acceptance pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest staff UX delivery (29 Oct):** Grouped request data and contextual actions, a shared account bell/sidebar unread feed, explicit read state and scoped task redirects. Frontend 30 suites/124 tests, 7/7 final notification follow-up and build PASS; live desktop role samples and Operator mobile reviewed. The terminology follow-up aligns visible copy; no tests/browser review were run for copy. Owner UAT stays pending. Staff evidence (staff-ticket-ux-2026-10-29.md); terminology evidence (request-language-2026-10-29.md).

**Affected surfaces:** | U14/U18/M07 | Scoped policy scope/version/approval; response/resolution/hold/escalation targets and recipients | Edit/Save/Cancel; review synthetic versus approved; no unsupported global mode switch | | Recording policy/help state | Accurate recording notice, retention/delete roles and unavailable urgent-help wording | Configured permitted edit only; disabled help until approved route; text path remains usable |

**Session contract and exit checks:**
1. List missing hospital inputs individually; use approved policy when actually supplied and synthetic labels for demo values.
2. Keep unavailable urgent-help action separate from ordinary request flow; no invented phone, hospital wording or medical escalation.
3. Verify least privilege for Admin/Supervisor/Operator/Runner, scope for media/notes and caller-visible notes versus staff-only notes.
4. COMPLETE for the implemented in-app SLA recipient contract: one active account of the exact saved SUPERVISOR/ADMIN role, stable tie order; no silent role fallback. Reassignment-request notices retain the separate supervisor-first rule. Hospital approval remains pending.
5. COMPLETE for local synthetic in-app recipient/restart coverage; external channels remain unimplemented and no external-send claim is made. Browser acceptance remains pending.
6. Document retention/delete/notice parameters and operational provider/locale evaluation visibility for W5 hardening; do not change applied migration history.

**Acceptance cases:** Cases: O01/O03/O04; D04/D06; L01. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- Role/action/site permission matrix and direct API denial, not just hidden buttons.
- Policy absent/synthetic/approved states; help unavailable state; no human alert claim.
- Notification read/ack separation, retry/dedup and invalid recipient failure.
- Policy/version change audit and current UI/source-of-truth consistency.

**Evidence / handoff:** Dated evidence (W4-policy-permissions-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W4.S03 — Translate and evaluate the 23-locale target by layer

Latest approved-copy follow-up: 8 Dec approved UI translations: owner explicitly approved the prepared493-string export; earlier automatic-review block resolved. Sarvam generated static dictionaries for 24 non-English choices, with all11,832 source/locale pairs covered, exact approved-source SHA256, placeholders and numeric/reference values validated. English stays source; no runtime translation call/new dependency or core backend change. Localized greetings and request-library service/item/status/queue labels use one reply language. Frontend40 suites/239 tests, translation48 checks, actual Chrome52/52 language/input/layout and12/12 mocked Tamil/Malayalam text/Record/Call flows PASS. No real ticket writes by tests; keyboard QR revoked/session logged out. CURRENT PID11720/build46d9d0d49ddcae7d6314, ready=true/database=connected, original PostgreSQL healthy15432. Machine wording/native/physical voice/owner UAT PENDING; voice coverage unchanged. Bundle538.35kB gzip advisory recorded. Evidence (caller-translations-2026-12-08.md). Next: owner/native-speaker physical conversation review; no further export approval needed for this corpus.

Latest caller language-flow follow-up: 8 Dec caller language flow: Automatic follows clear native-script/completed speech input and shows the detected language in the existing dropdown; manual English/native choice pins reply/interface language until Automatic is restored. Sarvam recognition is separate from reply locale; original text/audio, counts, IDs and draft revisions stay unchanged. Language switching rephrases one active bubble, including revisiting a language, without reanalysis/confirmation/commit. Added217 locally authored Tamil andMalayalam core copy entries each; removed review-preview banner from caller chat. Initial broader-copy export was blocked; owner approval and completed24-language generation now supersede that block (see current approved-copy follow-up). All191 frontend tests PASS; optimized build PASS. Final mocked Chrome12/12 text/Record/Call checks across Tamil/Malayalam390/1440 PASS: active dropdown/native questions/speech locale, English pin, no duplicate analysis/commit or overflow; source/revision retained. CURRENT PID36532/build058fa776c85a184065c4, ready=true/database=connected, original PostgreSQL healthy15432. No real requests created; owner/native/physical UAT PENDING. Evidence (caller-language-flow-2026-12-08.md). Approved corpus is now generated; preserve canonical intake and retain native/physical UAT as pending.

Latest language-matrix follow-up: 7 Dec language matrix: added26 synthetic cases (23 targets, Spanish/Arabic, Hinglish), dependency-free live runner and actual Chrome Unicode-input runner. Final typed facts26/26, native quantity/replay26/26 and browser390/1440 inputs52/52 PASS. Synthetic audio11 languages+Hinglish PASS in both Auto/selected modes;12 target recordings PENDING_AUDIO andSpanish/Arabic STT UNSUPPORTED. Fixed Sarvam Odia or-IN/od-IN boundary, native scalar counts despite wrong detected locale and uncounted-native-noun prompt guidance. Production Go PASS; existing mixed-service Hinglish live regression PASS. Initial failures retained. Typed Auto tags still wrong for Bodo/Dogri/Maithili/Nepali, English tag null; fact PASS does not certify language ID or reply localization. No commits, all drafts discarded/QRs revoked; no original data/key changes. CURRENT PID34192/build490d289ae82f070dc6b9, ready=true/database=connected, original PostgreSQL healthy15432. Native review/physical microphone/continuous Call/owner UAT PENDING. Evidence (language-intake-2026-12-07.md).

**Goal:** Turn a language picker inventory into truthful UI/extraction/STT/TTS support with measured enablement.

**Status:** PARTIAL for native/physical acceptance. **Implementation:** caller language switching and approved 493-string static copy covered in24 non-English choices; English source retained. **Automated checks:**239 frontend tests PASS; placeholders/numeric/reference preservation PASS. **Browser/audio:**52 actual input/layout and12 mocked language-flow checks PASS; native/physical/device/translation-quality acceptance pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest result (27 Oct):** Resource implementation evidence (W4-locale-resources-2026-10-27.md). Translation resources are previews, not accepted language support. Unknown keys/conflict templates retain the server question in English with English speech; selected recognition language remains separate. Quantity answers preserve native input, signed-number safety and canonical revision/task/path. No new audio quality pass is claimed.

**Affected surfaces:** | U04-U18 locale controls | Shared preference, translated visible strings/questions, script/font/RTL and long-label layouts | Choose locale; sound on/off; repeat; supported fallback; no empty unsupported option implying readiness | | U18 evaluation state | Per-locale UI/extraction/STT/TTS/browser/provider/reviewer status and measured sample counts | Inspect results and unsupported reason; no aggregate false all-language PASS |

**Session contract and exit checks:**
1. Inspect actual current locale catalog and resource handling; the frontend/src/i18n path is a target if not already present.
2. Inventory 23 target locales and separate UI translation, normalized question templates, extraction, recognition and voice availability.
3. Obtain approved numeric evaluation thresholds/sample design for enabled scope; preserve old PRD numbers as proposals until accepted.
4. Use rights-cleared synthetic speech for pipeline coverage with model/license/provenance, then native-reviewed transcripts/voices for quality evidence.
5. Keep English fallback until reviewed translations are supplied (user preference, 27 Oct). Retain script/RTL/preferences and same-message visible/spoken tests; never generate compulsory-field translations automatically.
6. Record per-layer/browser failure/recovery and supported combinations; keep unsupported locales visibly unavailable with typed fallback rather than blocking every workflow.

**Acceptance cases:** Cases: L01-L03; X01-X04 per locale; F3/F4 enabled-language subsets. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- L01-L03 per target locale and supported mode; record sample count, correct structured slots and speech quality separately.
- Native-reviewed transcript quality is distinct from generated speech; null audio/zero samples is NOT_RUN.
- RTL/font/long text and preference persistence; spoken question matches display.
- Provider recommendations/pricing/model changes must be verified from current primary docs during execution, not inferred from archived research.

**Evidence / handoff:** Dated evidence (locale-evaluation-2026-10-26.json) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W4.S04 — Systematic reference, all-role and workflow regression review

Latest design-system documentation: 8 Dec design-system archive: owner-requested page/popup/login documentation delivered as152 grouped state records,733 named desktop/tablet/mobile PNGs, separate four-role plus caller-QR entry folders, searchable gallery and100-page A3 PDF.118 live read-only states/34 labelled browser fixtures; no business/provider mutations. All100 PDF pages rendered; gallery/image/layout checks PASS, corrected mobile drawer verified. Voice-lab mobile overflow retained as observed. CURRENT PID17976/builde533efa989b5a29b70fd; owner/device/audio UAT remains PENDING. Evidence (design-system-archive-2026-12-08.md).

Latest reference-video refinement: 5 Dec reference-video responsive refinement: reviewed15 frames spanning desktop/tablet/mobile transitions. Compact status/view/create header, aligned search/priority/Filters, removable actual-filter chips and mobile search/filter row. All three views and real filter/reset checked at320/390/768/1000/1440/1920 with no overflow/errors; first card around280px desktop/326px mobile-tablet. Frontend38 suites/168 tests and final inbox4/4 PASS. PID29012/buildeb4bb86698d236185b11 CURRENT; original34 requests preserved, no backend/provider change, owner/device UAT PENDING. Reference layout (reference-responsive-layout-2026-12-05.md).

Latest shared navigation delivery: 5 Dec shared shadcn sidebar: always-visible header trigger, 256px expanded/64px icon rail with labels/unread badges, edge toggle, persisted manual preference and Ctrl/Cmd+B outside editable text. Mobile Radix drawer handles focus/Escape/scroll restoration. Frontend38 suites/168 tests and actual four-role 1440/1000/390 all-module navigation/persistence/unsent-text checks PASS. PID19472/buildabfc929e4f7831d34f42 CURRENT; original DB healthy, no backend/provider/request change. Owner/device UAT PENDING. Shared sidebar (shared-sidebar-2026-12-05.md).

Latest request views and numbering: 5 Dec request-view redesign: removed duplicate header copy, always-visible Cards/List/Kanban switch, clear Open request CTA and shared labelled/bold hierarchy; explicit detail secondary actions and compact notes/media metadata. Additive migration024 assigns unique stable #1001+ display/search numbers while original refs/links remain intact. All34 original requests and identity fingerprint preserved; HD-DDBA17016A9A is #1034. Frontend38 suites/166 tests, production Go, private backfill/24-way uniqueness/receipt/search/queue checks and live three-role 390/1440 three-view navigation PASS. PID17040/buildc6a7f606c658cedf01b8 CURRENT; original DB healthy, owner/device UAT PENDING. Request views/numbers (request-views-and-numbers-2026-12-05.md).

Latest media context follow-up: 5 Dec labelled Media & context: shared desk/runner group for actual photos, voice recordings, call recordings/transcripts and original message; empty groups hidden, failures retriable. Recording reads now share existing site/current-owner or seven-day resolved runner photo scope; Admin management unchanged. Frontend38 suites/165 tests, production Go, private scope/expiry test and actual Chrome390/1440 original-audio decode/hash/unrelated-runner-denial checks PASS. PID20564/buildd4ccc3405d5966689ef4 CURRENT; original media/requests preserved, owner/device/audibility UAT PENDING. Media context (media-context-2026-12-05.md).

Latest staff detail simplification: 5 Dec staff detail cleanup: two tabs (Overview/Activity), no duplicate sidebar or request-information block; one icon-labelled assignment section, visible photo gallery and collapsed original evidence/timing. Runner cards remove repeated facts and routine colour badges; actual photos open full size. Frontend37 suites/162 tests and actual Admin/Operator/Supervisor/assigned-runner Chrome390/1440 checks PASS. PID30224/builde0297c007058671efed3 CURRENT, original DB healthy; no backend/provider/request changes, owner/device UAT PENDING. Staff cleanup (staff-detail-simplification-2026-12-05.md).

Reference photo addition: 5 Dec reference-photo feature: caller paperclip → Camera/Photos → preview/remove → description → Send. Private JPG/PNG upload, scoped draft binding and saved original-byte gallery available to caller/desk/assigned runner; image never enters AI extraction. Desktop camera capture/denial/track release verified with synthetic Chrome device; native phone/physical UAT pending. Live synthetic request HD-7593503DE5AD saved/assigned Demo Linen A; original PNG hash and all desk/assigned-runner viewing PASS, unrelated runner denied. Corrected text evidence-quote prompt while retaining strict validation. Frontend36 suites/157 tests, production Go and isolated PostgreSQL image/scope checks PASS. Final runtime PID37996/build1794dd09287a51e104c3 CURRENT, original database healthy. Reference photo flow (request-reference-photos-2026-12-05.md).

Latest queue/workflow delivery: 5 Dec owner-authorized queue dispatch: eligible busy runners receive balanced owned queues; prior capacity is workload weight, not a hard assignment cap. Urgent-first/oldest queue, one IN_PROGRESS per runner, direct Start with atomic acknowledgement, completion unlocks next; open compound siblings dispatch. Staff inbox quick queues, Runner current/next/compact queue and three detail tabs implemented across desk roles; queue position visible to caller/staff. Frontend36 suites/156 tests, production Go, two isolated PostgreSQL regressions and live390/1440 all-role read/browser checks PASS. HD-74859D86F4C0 now Housekeeping B queue2/2; no actual live fulfilment fabricated. PID36100/build7497f1e1535f51666489 CURRENT; original DB healthy. Owner/device UAT PENDING. Work queues and staff flow (work-queue-and-staff-flow-2026-12-05.md).

**Responsive delivery (1 Nov):** Replaced nested width caps/single stretched rows with content-responsive staff layouts, compact tablet navigation, useful desktop entry/review and notes/facts panes, and mobile labeled records/forms. All 231 Chrome view checks, 6 mocked preview states and 8 secondary controls pass; existing data and backend behavior preserved. Evidence (staff-responsive-layout-2026-11-01.md).

**Goal:** Finish one coherent visual/action acceptance pass using the six supplied references and actual four-flow data.

**Status:** PARTIAL at acceptance level. **Implementation:** COMPLETE for current shared UI and 1 Nov staff responsive layouts. **Automated checks:** PASS: frontend 30 suites/128 tests, optimized React/full-package Go build and current runtime identity. **Browser/audio:** PASS for scoped headless Chrome layout coverage (231 views/ten viewports/three desk roles, dialogs, fixture previews and secondary controls); physical device/audio/full reference/workflow matrix remains pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Latest staff UX delivery (29 Oct):** Grouped request data and contextual actions, a shared account bell/sidebar unread feed, explicit read state and scoped task redirects. Frontend 30 suites/124 tests, 7/7 final notification follow-up and build PASS; live desktop role samples and Operator mobile reviewed. The terminology follow-up aligns visible copy; no tests/browser review were run for copy. Owner UAT stays pending. Staff evidence (staff-ticket-ux-2026-10-29.md); terminology evidence (request-language-2026-10-29.md).

**Affected surfaces:** | U01-U18 as enabled | All mounted role pages; request source/department/owner/status/timing; translated states | Every actual nav/filter/action reviewed; no dangling/duplicate feature path | | M01-M09 as implemented | Shared modal focus/padding/data hierarchy and state-specific footer | Open/confirm/cancel/Escape/backdrop/return focus; busy/error/stale guards |

**Session contract and exit checks:**
1. Build a reference checklist from UI_SPEC and the extracted six assets; compare hierarchy/spacing/labels rather than fictitious example data.
2. Walk Admin, Supervisor, Operator, Runner and caller; inspect public/staff separation and current source/owner/timing facts.
3. Review CTA primary/secondary/tertiary per workflow state and avoid showing all future actions at once.
4. Check viewport/keyboard/focus/reduced-motion/status colors, record review and Call recovery; fixes reuse existing design tokens/primitives.
5. Rerun current four-flow/exception cases for enabled tested modes; retain audio/locale gaps explicitly instead of resetting passed manual/typed cases.
6. Publish one review packet with screenshots/control outcomes and trace to requirement/session; stop for review before W5.

**Acceptance cases:** Cases: O01-O05; F1-F4; X01-X08; L02. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- O01-O05 and all UI modal state checks; F1-F4 acceptance by actual mode evidence.
- No six-reference/all-role PASS from a single Operator screen.
- Build/component/Go/PostgreSQL checks as required for changed behavior; no unrelated package upgrades.
- No hidden PBX/HUD/global persona path restored; no browser back/viewport limitation silently forgotten.

**Evidence / handoff:** Dated evidence (W4-detail-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W5.S01 — Privacy, access and operational hardening

**Startup recovery (31 Oct):** Existing demo data volume cold-backed up and reused on loopback 15432 after Windows excluded 55432. Canonical Start now verifies/starts Docker and the correct database, rejects missing/wrong/shared volume targets, then builds and activates the app. Configuration guards retain production/site/host/database restrictions. Focused tests/builds, four-role API checks, data counts and full stop-start pass; no provider/browser/owner result inferred. Recovery evidence (local-startup-recovery-2026-10-31.md).

**Maintenance follow-up (30 Oct):** One source build/start pipeline, staged activation, local build manifest and health identity replace independently prepared executable copies. Status detects stale source/artifacts/configuration; 33 audited generated artifacts were removed. No live request, recording, key or database volume was removed. 30 Oct source/runtime cleanup (source-runtime-cleanup-2026-10-30.md).

**Goal:** Close scoped security/retention/observability configuration before any hospital pilot.

**Status:** PARTIAL. **Implementation:** COMPLETE for local hardening: scoped original media, policy/version guards, legal holds, recoverable deletion, staged orphan ownership, audit and disabled-by-default cleanup. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: isolated hold/in-use/stale-policy/deletion-failure/orphan/audit checks and live role guards pass; hospital deployment/device acceptance pending. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Affected surfaces:** | U02/U14/U18 | Real auth, policy/provider/capability/evaluation view and staff access feedback | Permitted sign-in/out/edit/save; safe failure diagnostics; no public secret or demo bypass | | U12/U16 | Scoped media/transcript and deletion/retention state | Authorized playback and approved delete/recovery; audit access where required |

**Session contract and exit checks:**
1. Confirm explicit authorization and approved notice/retention/help/SLA scope; inspect current credentials/session/demo guards without exposing secrets.
2. Test direct role/site/caller/media access, session expiry/revocation and stale assignments against real backend enforcement.
3. Implement approved retention/orphan deletion/access audit and private storage/backup/recovery controls.
4. Verify demo chooser/seed import cannot activate against non-demo site/database or production configuration.
5. Expose truthful provider/locale/failure evaluation operational state; log request/turn/assignment IDs without sensitive raw data.
6. Produce a hardening evidence packet and unresolved issues before device/pilot session.

**Acceptance cases:** Cases: O01/O04; F3-07/F4-07; pilot security matrix. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- O01 comprehensive API negative matrix; media scope/deletion/expiry and audit.
- Production/demo guard tests without changing live environments.
- Backup/recovery/observability checks for approved local/staging scope.
- No real patient data or external alert used without applicable explicit approval.

**Evidence / handoff:** Dated evidence (W5-hardening-closure-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W5.S02 — Physical device, network and scoped pilot rehearsal

**Goal:** Verify browser-first operation on actual phones and execute only the specifically approved pilot/deployment scope.

**Status:** BLOCKED. **Implementation:** COMPLETE for current device-neutral local code; physical device/pilot rehearsal is acceptance work requiring devices and scope. **Automated checks:** PASS: frontend 27 suites/104 tests and optimized build; uncached full Go suite with guarded PostgreSQL configuration; desktop Record/Call recovery evidence retained. **Browser/audio:** BLOCKED for actual Android/iOS/physical audio/remote-network UAT and pilot; desktop native STT item mismatch and TTS synthesis-failed remain recorded. **Owner UAT:** PENDING.

**Affected surfaces:** | U04-U08/M01/M02/M08 | Physical QR scan and browser composer/capture/call/tracking | Scan/open; allow/deny mic; record/stop/play/edit/submit; call/end/recover; confirm/track | | U01-U18 scoped pilot roles | Staff device inbox/runner work and actual notification behavior | Sign in/out; acknowledge/start/resolve; scoped supervision; rollback/runbook controls |

**Session contract and exit checks:**
1. Record actual device/browser/OS/secure-origin/network and enabled locale/mode matrix; no installed caller app prerequisite.
2. Test Android Chrome and iOS Safari QR/session, mic permission, inactivity/manual stop, playback, call turns, background/foreground and interruption.
3. Test slow/offline/reconnect/expired QR/session and uncertain commit; preserve text/media and one saved result.
4. Verify staff assignment delivery/ack/completion and caller tracking on the approved network/device scope.
5. Prepare rollback/backup/policy/human fallback; obtain actual pilot/deployment approval before any live rollout or external notifications.
6. Run only approved scope and record observations, incident recovery and rollback evidence; no broad hospital readiness inference.

**Acceptance cases:** Cases: L03; F1-F4; X01-X08; D01-D06; approved pilot matrix. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- L03 physical device matrix and F1-F4 enabled modes.
- Secure-origin/network/browser permission tests and actual supported MIME/recognition/voice combinations.
- Same-key offline recovery; current-owner concurrency and foreground delivery behavior.
- Actual rollback rehearsal and approved pilot exit criteria.

**Evidence / handoff:** Dated evidence (W5-closure-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.

### W5.S03 — Final acceptance, runbook and durable handover

**17 December reconciliation:** 17 Dec documentation-only reconciliation across active specs/runbook/indexes/master; source and preserved fixture checks, current canonical status recorded; final owner acceptance not claimed. Reconciliation (documentation-reconciliation-2026-12-17.md). Prior dated results below retain their original scope.

**10 Dec runtime handoff:** Owner-requested canonical full-stack restart/status PASS, PID23880/buildc9fff7fc9d205563f78b, app HTTP200 and original demo database healthy15432. Runtime-only check; acceptance case results and owner UAT unchanged/PENDING. Evidence (local-stack-restart-2026-12-10.md).

Latest demo persona chooser: 8 Dec demo runner chooser now shows each employee as Name (pending count) with department, under Runner identity - pending tasks. Count comes from actual site-scoped unfinished owned tasks, including assigned/acknowledged/in-progress/on-hold; terminal/ended/other-site work excluded. Zero and missing data handled honestly; existing30-second/focus refresh preserves chosen staff ID. Production Go, private PostgreSQL count/status/scope/refresh regression and5 DemoAccessPage tests PASS. Live all24 runner counts match their task lists; actual Chrome390/768/1440 options and selected runner entry PASS, no overflow/errors. No request/lifecycle/provider changes; temporary sessions logged out. CURRENT PID17976/builde533efa989b5a29b70fd, ready=true/database=connected, original demo PostgreSQL healthy15432. Owner UAT PENDING. Evidence (demo-runner-pending-counts-2026-12-08.md).

**2 Dec runtime handoff:** Full-stack canonical startup/status PASS; app PID 31788/build 87ad1b08f82758d6a49a and original demo database healthy. Staff chooser and end-user route respond; location QR session remains required for caller intake. Owner UAT/case results unchanged. Evidence (local-stack-start-2026-12-02.md).

**Persistent startup handoff (2 Nov):** A future "start a server" request means the full required stack via canonical Start/status, with Docker engine access, original demo PostgreSQL on 15432 and Go/frontend on 8080. AGENTS, README, MASTER_PLAN and LOCAL_DEMO put this instruction at the top; optional 5432 and legacy/preview targets are clearly distinguished. Documentation-only update; no runtime/application or owner-UAT result changed. Record (startup-reference-2026-11-02.md).

**31 Oct handoff:** LOCAL_DEMO records the dedicated demo Compose file, original external volume, recovery port, cold snapshot, single-writer boundary and current canonical Start/status commands. The app is healthy after a controlled database/backend restart; owner voice/device acceptance remains pending. Recovery evidence (local-startup-recovery-2026-10-31.md).

**Goal:** Publish one truthful supported-product state and operational handover after approved testing.

**Status:** PARTIAL. **Implementation:** COMPLETE for local handoff: reconciled master/specs/runbook, current migration/runtime and dated evidence; final product acceptance remains open. **Automated checks:** PASS: frontend 27 suites/104 tests, optimized build and uncached full Go suite with guarded PostgreSQL; isolated original-audio/policy integration and browser checks in closure evidence. **Browser/audio:** PARTIAL: rebuilt runtime health, new browser checks and docs reconciled; live provider, policy/content and owner acceptance remain. **Owner UAT:** PENDING.

**Latest delivery (27 Oct):** 27 Oct implementation closure (implementation-closure-2026-10-27.md). Implementation and current checks supersede earlier absence/blocker statements. Remaining acceptance is explicitly separate; reviewed translations/provider selection and hospital policy have not been fabricated.

**Affected surfaces:** | No new application surfaces | Review enabled U01-U18 and actual support/recovery instructions | Verify documented actions match delivered app; no extra feature coding in handover |

**Session contract and exit checks:**
1. Reconcile R01-R17 against actual per-flow/per-role/per-locale/device evidence and approved deferrals.
2. Document start/stop, configuration ownership, seed/test setup, backup/restore, media policy and incident/human fallback.
3. Ensure current credentials/tokens/audio secrets remain out of shared docs; link only approved local credential locations.
4. Archive superseded draft plans and keep one MASTER_PLAN next action; retain execution evidence and immutable migration history.
5. State unsupported modes/locales/channels and open issues with owner/resume condition; no all-done claim from plan checkboxes.
6. Prepare the final review packet while keeping owner acceptance separate and pending.

**Acceptance cases:** Cases: All enabled acceptance cases and approved deferrals. Use the case matrix and [data registry](../fixtures/README.md); expected state is a plan, not a PASS.

**Specific verification:**
- All active doc links/requirement-session-case references valid.
- Approved critical test gates passed or explicitly deferred with scope.
- Runbook executed within approved environment and recovery confirmed.
- Final acceptance recorded separately from deployment authorization.

**Evidence / handoff:** Dated evidence (W5-closure-followup-2026-10-26.md) Carry open criteria forward; do not infer PASS from historical or component-only results.
