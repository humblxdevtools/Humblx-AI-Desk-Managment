# Agent instructions for DeskFirework.ai

## Purpose and workspace boundary

Implement a new Hospital AI Desk in this workspace from the written product contract. Work only below this root. This is a new application, migration history and test suite. Do not open, import, scaffold from, or depend on the incumbent application's code, scripts, compiled assets, operational database, keys or filesystem paths. Never point this project at the incumbent database, its volume or its media. Work with synthetic data and new local credentials only. Record substantial prior design/specification and data inputs and disclose your new work and material AI assistance. [Fireworks setup and rules](FIREWORKS.md).

## Reading order and authority

1. Start with [PRD](docs/PRD.md), [current decisions](docs/DECISIONS.md) and [Rebuild plan](docs/REBUILD-PLAN.md).
2. Before a vertical slice, open the relevant [workflows](docs/WORKFLOWS.md), [TRD](docs/TRD.md), [API](docs/API.md), [database design](docs/DATABASE.md), [schema](docs/SCHEMA.md), [user stories](docs/USER-STORIES.md) and [test plan](docs/TEST-PLAN.md).
3. For visual work, use the [design system](docs/DESIGN-SYSTEM.md), [tokens](docs/DESIGN-TOKENS.md) and [screen spec](docs/UI-SPEC.md). Load only the needed screenshots through the [visual index](docs/VISUAL-REFERENCE.md). Use the later dated supplement for changed screens.
4. Historical records and dated screenshots explain design and tradeoffs. Current decisions and current narrative contracts win when historical evidence describes older behavior. Build priorities and any clean-room substitutions are labeled in the rebuild plan. Keep owner UAT and actual rebuild test results distinct.

## Non-negotiable behavior

- Four intake routes, one server-owned draft, validation, revision and commit pipeline. Fixed-room typed/Record uses Submit intent plus complete validated facts. Fixed-room Call uses End plus final turn/audio readiness. General Desk requires actual registered room and current recap confirmation in chat or by voice. Staff manual uses explicit review/confirm. Confirm and commit are distinct, and retries reconcile a stable key.
- Ask one real blocking question at a time. Preserve original input and evidence, accepted answers and corrections. Let the catalog supply a known unit, never the caller's missing count or location. Classify Routine when urgency is unclear. No clinical decisions, invented emergency contacts, staff ownership, status, ETA, physical delivery or success.
- Authenticate and authorize every mutation and media read by site, persona, current ownership or caller scope. Keep one active owner per task and one in-progress task per runner. Persist route/team/skill truth. Save unassigned work honestly and notify real scoped desk accounts through in-app delivery.
- Keep caller copy, input recognition and canonical request facts separate. Preserve typed fallback, true-content replay and distinguish exact served assistant segments from native TTS. Never report audio as heard from a successful HTTP response.
- Use the shared design primitives and staff shell. Keep caller conversation original to Hospital AI Desk with verified location, separate bubbles, bottom composer, inline Record and floating Call. Avoid reintroducing telephone/PBX or duplicate command surfaces.
- Keep credentials and provider data out of source control, debug screenshots, prompts and submission proof. Honor app-specific provider authority, data handling and quota. Nexus is the coding harness connection. Explicitly label mock responses, unsupported capability, physical-device pending and synthetic-only policies.

## Working protocol

Start with the foundation and an end-to-end manual/typed vertical slice. Build and validate one slice at a time in the sequence described in the plan. Run targeted unit and isolated DB tests for each transactional change, then browser checks for user-visible changes. Each gate needs evidence from this rebuild. Keep a small dated BUILD-LOG.md in this workspace with commits or changes, tests, failures, limitations and next step. Store private usage proof in the ignored folder. Bring up, verify and use the rebuilt complete local stack when asked to start the app. Do not publish, use paid provider calls or deploy without the operator's authorization.
