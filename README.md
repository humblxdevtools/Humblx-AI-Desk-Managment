# Humblx AI Desk Managment

A specification workspace for rebuilding Hospital AI Desk during the Fireworks Ultra-fast Buildathon. The reference product is a QR-first hospital service desk with typed, recorded and live conversational intake, staff manual entry, and accountable desk-to-runner fulfilment. The target reflects the 17 December 2026 reconciliation and the 15 December caller chat fix.

Open this directory by itself in VS Code. The first instruction file is [AGENTS.md](AGENTS.md). [FIREWORKS.md](FIREWORKS.md) gives the Windows Nexus setup, first prompt and submission notes. The architecture, data, UI and test references work independently of the original project directory.

| Read it for | Documents |
|---|---|
| Product scope and behavior | [PRD](docs/PRD.md), [journeys and user stories](docs/USER-STORIES.md), [complete workflow reference](docs/WORKFLOWS.md) |
| Technical design and storage | [TRD](docs/TRD.md), [stack and local runbook](docs/STACK.md), [API guide](docs/API.md), [API inventory](docs/API-INVENTORY.md), [database design](docs/DATABASE.md), [table dictionary](docs/SCHEMA.md), [constraint and index inventory](docs/SCHEMA-CONSTRAINTS.md) |
| UI reconstruction | [Design system](docs/DESIGN-SYSTEM.md), [observed token tables](docs/DESIGN-TOKENS.md), [screen and modal interaction spec](docs/UI-SPEC.md), [visual reference index](docs/VISUAL-REFERENCE.md), [language reference](docs/LANGUAGE.md) |
| Test and demonstration data | [Synthetic data guide](fixtures/README.md), [acceptance tests](docs/TEST-PLAN.md), [51-case historical acceptance matrix](docs/ACCEPTANCE-MATRIX.md) |
| Architecture and flow drawings | [Diagram index](diagrams/README.md) with editable Draw.io, SVG exports and a combined PDF |
| Sequencing and provenance | [Rebuild plan](docs/REBUILD-PLAN.md), [current decisions](docs/DECISIONS.md), [detailed decision record](docs/DECISION-HISTORY.md), [17 prior sessions](docs/SESSION-REFERENCE.md), [historical milestones](docs/CHANGE-HISTORY.md), [source and evidence map](docs/PROVENANCE.md) |

The initial folder contains Markdown specifications, declarative data and diagrams. Screenshot references are local and Git-ignored. Create all application code, database migrations, runtime configuration and tests as new work in the Buildathon project. Treat the prior design, requirements and any reference datasets used as substantial prior work in your disclosure.
