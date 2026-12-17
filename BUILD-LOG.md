# BUILD-LOG

Dated rebuild evidence for the Hospital AI Desk clean-room build. One entry per gate, written from
what actually ran. Prior-prototype results live in `docs/` and are never reused as this build's results.

---

## 2026-12-17 - Gate M0 Foundation (complete)

**Commit:** `05462fd` - "Gate M0: foundation, isolated stack, schema, seed and same-origin shell"
**Build:** `05462fd-20261217181106`
**Scope:** fresh repo, isolated stack, migrations from the dictionary, synthetic seed, same-origin
service with `/healthz` and `/demo`. No product behavior yet.

### Changes

- Git repository initialized in `DeskFirework.ai` (`main`), with the existing `.gitignore` keeping
  `.private-visual-reference/`, `.private-nexus-proof/`, `.local/`, `.env*` and build output out of history.
- `docker-compose.yml`: PostgreSQL 15-alpine as `deskfirework_postgres_local`, project
  `deskfirework-local`, database `deskfirework_demo`, bound to `127.0.0.1:25432`, volume
  `deskfirework_pgdata`. The predecessor container on `127.0.0.1:15432` is untouched and unreferenced.
- `db/migrations/` 001-008: 46 tables, 1 view and 5 enum types derived from `docs/SCHEMA.md` and
  `docs/SCHEMA-CONSTRAINTS.md`.
- `scripts/Invoke-Migrations.ps1`: ordered, checksummed apply with per-file version record.
- `scripts/Test-SchemaDictionary.ps1`: compares the live schema with the dictionary column by column.
- `backend/`: Go 1.22 module `localhost/deskfirework` - config, store, HTTP API and the seed command.
- `frontend/`: Vite + React 18 + React Router 6 shell. `/demo` implements U01 (guarded synthetic role
  entry); every other documented route mounts an honest "not implemented yet" surface so deep links resolve.
- `scripts/Start-LocalDemo.ps1`: builds the bundle and service with a build id and waits for `/healthz`.
- `.env.example` documents configuration; no credential is committed.

### Evidence (commands actually run)

| Check | Command | Result |
|---|---|---|
| Fresh-db apply | `scripts/Invoke-Migrations.ps1` | 8 migrations applied on an empty database |
| Re-apply | `scripts/Invoke-Migrations.ps1` | 8 skipped, 0 applied - idempotent, checksums matched |
| Schema vs dictionary | `scripts/Test-SchemaDictionary.ps1` | `schema matches dictionary: 47 tables, 489 columns, 0 unexpected differences` (11 documented omissions) |
| Live objects | `psql` catalog query | 46 tables, 470 columns, 126 indexes, 276 constraints, 1 view, 5 enum types |
| Seed | `go run ./cmd/seed -fixtures ../fixtures` | 1 site, 4 zones, 12 locations, 8 teams, 8 site teams, 12 services, 8 items, 29 staff, 26 profiles, 40 skills, 4 accounts, 12 routes, 2 policies |
| Service start | `scripts/Start-LocalDemo.ps1 -SkipBrowserBuild` | `ready=true database=connected migrations=8 spa=true` |
| Runtime smoke | `GET /healthz` | 200 `application/json` |
| Runtime smoke | `GET /api/v1/demo` | 200 JSON: synthetic site `p4-synthetic-demo`, 12 locations, 12 services, 8 active teams, 4 roles marked unavailable |
| SPA deep link | `GET /demo`, `GET /operator/tickets` | 200 `text/html` (bundle served for both) |
| Browser render | integrated browser at `http://127.0.0.1:18080/demo` | U01 renders the synthetic notice, four role cards with their honest "gate M1" reason, seeded counts (12 locations, 12 services, 8 active teams) and the build id `05462fd-20261217181106` |
| API boundary | `GET /api/v1/unknown` | 404 `application/json` - unknown API paths never receive HTML |
| Isolation | `Select-String 15432|hospital_postgres` over new code | none |
| Go hygiene | `go build ./...`, `go vet ./...`, `gofmt -l .` | clean |

### Deliberate differences from the prior dictionary (recorded, not accidental)

1. **One urgency vocabulary.** `docs/SCHEMA.md` declared enum `ticket_urgency` = `ROUTINE, URGENT,
   STAT_SPILL` while `ticket_tasks.urgency` used `ROUTINE, URGENT, POSSIBLE_HAZARD`, and
   `docs/DATABASE.md` queue ordering says "possible hazard". This build uses
   `ticket_urgency = ROUTINE | URGENT | POSSIBLE_HAZARD` everywhere. Handler-visible, so it needs an
   owner decision if the product wants `STAT_SPILL` back.
2. **Retired surfaces dropped** (allowed by `docs/DATABASE.md` "Fresh-build treatment of compatibility
   fields"): table `rl_decision_logs`; `staff.team_id`; on `tickets`: `caller_extension`,
   `assigned_runner_id/name/team`, `suggested_runner_id/name/team`, `recording_url`, `audio_tts_prompt`.
   `ticket_task_assignments` is the single owner authority. 11 surfaces omitted, listed by the schema test.
3. **Migration consolidation.** The dictionary's migrations 001-024 are re-expressed as 8 ordered files.
   Every documented constraint and index is present; only the file boundaries differ, because the
   intermediate deltas for some prior migrations are not recoverable from the dictionary.
4. **Seed-derived values** where the fixtures are silent: desk identities `Synthetic Admin/Operator/
   Supervisor` (the roster fixture contains 26 runners only); staff `phone_number` synthetic
   placeholders; `teams.department` trimmed from team names; service display labels for the three
   services absent from `catalog-request-words.json` (`LINEN_DELIVERY` -> "Linen delivery",
   `HK_ROOM_SUPPLY_DELIVERY` -> "Room supply delivery", `PORTER_EQUIPMENT` -> "Equipment transport").
   `GENERAL_DESK` is seeded as a `SERVICE_POINT`; its `requires_room_selection` flag has no column and is
   evaluated at intake in M1.
5. **Store as URL, not DSN string** and timezone `Asia/Kolkata` carried from the fixture site.

### Failures encountered and fixed

- `git` refused the repository with "dubious ownership" (workspace owned by another SID); fixed with a
  scoped `safe.directory` entry.
- First migration run failed with `null value in column "aliases"` - `pq.Array(nil)` serializes as NULL;
  replaced with a nil-safe `textArray` helper.
- `scripts/Start-LocalDemo.ps1` aborted before the first commit (`git rev-parse HEAD` on an empty repo);
  now degrades to `uncommitted`.
- PowerShell read a UTF-8 em dash as ANSI and broke the script terminator; all `.ps1` files are ASCII.

### Limitations (honest state at this gate)

- No request, task, assignment, media or notification row exists; `assignment_work_queue` is empty.
- Role sessions, QR issue/revoke, drafts, clarification, commit, runner lifecycle: all gate M1.
- Browser verification so far is the HTTP/deep-link level; responsive widths, keyboard and screen-reader
  checks belong to the M5 visual-parity gate.
- No provider call, no paid capability and no external alert is configured or exercised.
- Owner UAT for these 51 acceptance cases remains PENDING; nothing here passes them.

### Next step

Gate **M1 - Trust and two request paths**: staff login and guarded synthetic access, signed/revocable QR,
caller scope renewal, manual and fixed-room typed revisioned draft with commit, and the desk-to-runner
lifecycle for the Room 203 towel walk-through.
