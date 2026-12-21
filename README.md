# Hospital AI Desk

A QR-first, 24/7 AI hospital service desk built to replace a manual request-logging desk with typed, recorded, live voice-call and staff-manual intake and accountable desk-to-runner fulfilment. The product was rebuilt from zero inside **Fireworks Nexus** from the product requirements and documentation in this repository.

**Live demo:** https://humblx-ai-desk-managment.vercel.app · **Caller QR demo:** `/demo` · **Health:** `/healthz`

## Documentation

### Core documentation set

| Document | What it covers |
|---|---|
| [Product Requirements (PRD)](documentation/PRD.md) | Problem, goals, personas, journeys, detailed functional requirements by module, non-functional requirements and acceptance boundaries |
| [Technical Requirements & Design (TRD)](documentation/TRD.md) | Architecture, backend and frontend design, draft/commit pipeline, AI extraction, dispatch algorithms, media, notifications, deployment and testing |
| [Data Model & ERD](documentation/DATA-MODEL.md) | Entity-relationship diagrams for every domain, 47-table catalogue, constraints, indexes, enum types and migration history |
| [Design System Guide](documentation/DESIGN-SYSTEM.md) | Colour tokens, typography, layout, component library, staff and caller patterns, motion and accessibility |
| [Design System PDF](documentation/Hospital-AI-Desk-Design-System.pdf) | Print-ready companion to the design system guide |
| [Documentation index](documentation/README.md) | Map of all core and supporting documents |

### Supporting reference documents

| Topic | Document |
|---|---|
| Product details and journeys | [PRD](docs/PRD.md), [workflows](docs/WORKFLOWS.md), [user stories](docs/USER-STORIES.md) |
| Technical reference | [TRD](docs/TRD.md), [stack and local runbook](docs/STACK.md), [API guide](docs/API.md), [API inventory](docs/API-INVENTORY.md) |
| Storage and data | [database design](docs/DATABASE.md), [table dictionary](docs/SCHEMA.md), [constraint and index inventory](docs/SCHEMA-CONSTRAINTS.md) |
| Interface | [UI specification](docs/UI-SPEC.md), [design system](docs/DESIGN-SYSTEM.md), [measured design tokens](docs/DESIGN-TOKENS.md) |
| Multilingual support | [Language reference](docs/LANGUAGE.md) |
| Tests and demo data | [Test plan](docs/TEST-PLAN.md), [synthetic data guide](fixtures/README.md) |
| Decisions and rebuild sequence | [Decisions](docs/DECISIONS.md), [rebuild plan](docs/REBUILD-PLAN.md) |
| Build evidence | [Build log](BUILD-LOG.md) |

## What the product does

- **Caller intake:** scan a QR code, open the desk chat, type or record a request in any of 24 languages (Tamil, Hindi, Malayalam, Hinglish, and more), or start a live voice call. AI asks only for genuinely missing details, builds a recap, and confirms before submitting.
- **Staff workspace:** requests board (Kanban), request list, searchable filters, dashboard reporting, manual request entry, notifications, request detail with items, media, staff notes and task-level actions.
- **Assignment and fulfilment:** rule-based routing by location, service, team and priority; 120-second runner presence with automatic retry and desk review for unassigned work; runner console to start, hold, resume and resolve tasks.
- **AI assistance:** Sarvam AI for speech-to-text (Saaras v4), text-to-speech (Bulbul v4 Flash) and multilingual request extraction (`sarvam-105b`); AI routing endpoint that proposes the right service, team and priority for unassigned tickets with human oversight.

## Architecture at a glance

```
Caller (QR / demo)        Staff workspace        Runner console
        │                        │                     │
        └──────────── React 18 + Vite + Tailwind ──────┘
                             │  /api/v1
                    Go 1.x HTTP service (net/http)
                    ├── draft → commit intake pipeline
                    ├── extraction (Sarvam model + rules)
                    ├── assignment, SLA, notifications
                    └── speech proxy (STT/TTS)
                             │
            PostgreSQL 15 ───┴── Sarvam AI API
```

- **Backend:** Go service in `backend/` with embedded migrations and a store layer; 89 HTTP routes under `/api/v1`.
- **Frontend:** React + Vite + Tailwind in `frontend/`, with a shared UI component library and a searchable select used for every dropdown.
- **Database:** PostgreSQL 15, 47 tables across 9 migrations (`db/migrations`), synthetic demo seed.
- **AI:** Sarvam AI adapter in `backend/internal/provider/sarvam.go`, extraction pipeline in `backend/internal/extraction`, speech endpoints in `backend/internal/httpapi/speech.go`.

## Run locally

Prerequisites: Docker Desktop, Go 1.26+, Node.js 20+.

```powershell
# 1. Start the isolated demo PostgreSQL container
docker compose up -d postgres

# 2. Apply migrations and seed the demo data
.\scripts\Invoke-Migrations.ps1

# 3. Build the front end and start the local demo service
.\scripts\Start-LocalDemo.ps1
```

Then open `http://127.0.0.1:18080` for the staff workspace and `http://127.0.0.1:18080/demo` for the caller QR experience. The service reads a single local `.env` file from the repository root (git-ignored, never committed). Add your Sarvam key there to enable speech and model extraction.

## Configuration

| Variable | Purpose |
|---|---|
| `DESKFIREWORK_LISTEN` | Local listen address (default `127.0.0.1:18080`) |
| `DATABASE_URL` | Local PostgreSQL connection string |
| `DEMO_MODE` / `SYNTHETIC_SITE_CODE` | Demo site flags for the synthetic hospital |
| `SARVAM_API_KEY` | Sarvam AI key for STT, TTS and request extraction (optional locally; rule fallback is used without it) |
| `SARVAM_BASE_URL`, `SARVAM_STT_MODEL`, `SARVAM_TTS_MODEL`, `SARVAM_CHAT_MODEL` | Sarvam endpoint and model overrides (`saaras:v4`, `bulbul:v4-flash`, `sarvam-105b` defaults) |
| `DESKFIREWORK_HOSTED_DEMO` | Hosted-mode flag for the Vercel deployment |
| `ASSIGNMENT_RETRY_SECONDS` / `DEMO_PRESENCE_SECONDS` | Unassigned retry interval (default 15) and demo runner heartbeat (default 45) |

## Tests

```powershell
# Go unit + integration tests (requires the test database)
$env:DATABASE_URL_TEST='postgres://deskfirework:deskfirework_local_only@127.0.0.1:25432/deskfirework_test?sslmode=disable'
cd backend; go test ./...

# Browser regression checks (from frontend/)
cd frontend
node scripts/visual-check.mjs
node scripts/interaction-check.mjs
node scripts/language-check.mjs
```

The demo walkthrough script `scripts/Run-DemoWalkthrough.ps1` exercises the full caller-to-runner journey, and `scripts/ai-route-and-close.mjs` demonstrates AI routing and closure of open tickets.

## Deployment

The repository deploys to **Vercel** through `Dockerfile.vercel` with a hosted PostgreSQL database. Push to `main` triggers a production deployment; the hosted runtime applies migrations and seeds the synthetic demo automatically.

## Repository layout

```
backend/          Go HTTP service, store, migrations, speech and extraction
frontend/         React + Vite + Tailwind app and Playwright check scripts
db/migrations/    SQL migrations (9)
docs/             Detailed behavioural, technical and interface contracts
documentation/    Clean PRD, TRD, data model, design system and PDF
fixtures/         Synthetic hospital catalogue and demo data
scripts/          Local run, migration, walkthrough and AI-route tooling
```

## Honesty and limitations

- All hospital data, staff, rooms and requests are synthetic; this is a demonstration product, not a clinical record system.
- Speech and model extraction require a valid `SARVAM_API_KEY`; without it the desk uses deterministic rule extraction and text input.
- The hosted demo stores media in PostgreSQL; it is not intended for production volumes or real patient data.
