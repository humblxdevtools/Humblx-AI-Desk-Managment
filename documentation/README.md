# Hospital AI Desk — Documentation

Clean, complete documentation for the rebuilt **Hospital AI Desk** product. The application was rebuilt from zero inside **Fireworks Nexus** from this documentation set and the product requirements below.

| Document | What it covers |
|---|---|
| [PRD — Product Requirements](PRD.md) | Problem, goals, personas, end-to-end journeys, detailed functional requirements by module, non-functional requirements, rules and acceptance boundaries |
| [TRD — Technical Requirements & Design](TRD.md) | Architecture, backend and frontend design, draft/commit pipeline, extraction, dispatch algorithms, media, notifications, AI integration, deployment, testing and security |
| [Data Model & ERD](DATA-MODEL.md) | Entity-relationship diagrams (Mermaid) for every domain, table catalogue, relationships, constraints, indexes, enum types and migration history |
| [Design System Guide](DESIGN-SYSTEM.md) | Colour tokens, typography, spacing, elevation, component library, staff and caller patterns, responsive rules, motion and accessibility |
| [Design System PDF](Hospital-AI-Desk-Design-System.pdf) | Print-ready version of the design system with colour swatches, type specimens and component samples |

## Supporting reference documents

The detailed behavioural and interface contracts live in [`/docs`](../docs):

| Topic | Document |
|---|---|
| API and wire contracts | [docs/API.md](../docs/API.md), [docs/API-INVENTORY.md](../docs/API-INVENTORY.md) |
| Database rules and dictionary | [docs/DATABASE.md](../docs/DATABASE.md), [docs/SCHEMA.md](../docs/SCHEMA.md), [docs/SCHEMA-CONSTRAINTS.md](../docs/SCHEMA-CONSTRAINTS.md) |
| Workflows and journeys | [docs/WORKFLOWS.md](../docs/WORKFLOWS.md), [docs/USER-STORIES.md](../docs/USER-STORIES.md) |
| Interface specification | [docs/UI-SPEC.md](../docs/UI-SPEC.md), [docs/DESIGN-SYSTEM.md](../docs/DESIGN-SYSTEM.md), [docs/DESIGN-TOKENS.md](../docs/DESIGN-TOKENS.md) |
| Multilingual support | [docs/LANGUAGE.md](../docs/LANGUAGE.md) |
| Test plan and fixtures | [docs/TEST-PLAN.md](../docs/TEST-PLAN.md), [fixtures/README.md](../fixtures/README.md) |
| Stack, decisions and rebuild sequence | [docs/STACK.md](../docs/STACK.md), [docs/DECISIONS.md](../docs/DECISIONS.md), [docs/REBUILD-PLAN.md](../docs/REBUILD-PLAN.md) |

## Quick facts

- **Product:** QR-first hospital service desk for typed, recorded, voice-call and staff-manual requests, with accountable desk-to-runner fulfilment.
- **Stack:** Go 1.26 service, React 18 + Vite + Tailwind CSS front end, PostgreSQL 15, Sarvam AI adapters (Saaras v4 speech-to-text, Bulbul v4 Flash text-to-speech, `sarvam-105b` request extraction).
- **Deployment:** local isolated Docker/PostgreSQL stack and a hosted Vercel demo (PostgreSQL-backed media + automatic migrations and seed).
- **Build record:** [BUILD-LOG.md](../BUILD-LOG.md) lists every milestone, check and known limitation.
