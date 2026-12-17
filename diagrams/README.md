# Architecture, ERDs and workflows

[Open all nine editable pages in Draw.io](DeskFirework-architecture-and-flows.drawio) or [read the combined vector PDF](DeskFirework-architecture-and-flows.pdf). Nodes and connectors in the Draw.io file can be edited individually.

| Page | SVG view |
|---|---|
| System context | [Browser, service, provider, database and media](system-context.svg) |
| Shared intake | [Four routes and one durable commit](shared-intake.svg) |
| General Desk | [Fixed-room and reception save policies](general-desk.svg) |
| Record and Call | [Capture, review, original media and recovery](record-and-call.svg) |
| Staff and dispatch | [Routing, assignment, runner and exceptions](staff-and-dispatch.svg) |
| Intake ERD | [Identity, catalog, QR, drafts and idempotency](erd-intake.svg) |
| Operations ERD | [Tasks, teams, skills, assignments and queue](erd-operations.svg) |
| Media ERD | [Voice, original speaker segments, private objects and photos](erd-media.svg) |
| Policy ERD | [SLA, outbox, notification and privacy policies](erd-policies.svg) |

ERD cards show principal entities and summarized relationships. See the [database design](../docs/DATABASE.md), [field dictionary](../docs/SCHEMA.md) and [constraint inventory](../docs/SCHEMA-CONSTRAINTS.md) for full column and key detail.
