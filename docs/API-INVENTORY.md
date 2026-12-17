# Mounted HTTP route inventory

Paths indexed from the reference router. Colon parameters are variable segments. See [API guide](API.md) for scope and transactional semantics even when the row lists a handler-owned check. Methods below are product contracts, not sample server source.

| Method | Path | Required scope or guard |
|---|---|---|
| GET | `/api/v1/admin/assignment/roster` | admin:read |
| POST | `/api/v1/admin/assignment/roster` | admin:write |
| PUT | `/api/v1/admin/assignment/roster/:staffID` | admin:write |
| GET | `/api/v1/admin/assignment/teams` | admin:read |
| POST | `/api/v1/admin/assignment/teams` | admin:write |
| PUT | `/api/v1/admin/assignment/teams/:teamID` | admin:write |
| GET | `/api/v1/admin/caller-session-policy` | admin:read |
| PUT | `/api/v1/admin/caller-session-policy` | admin:write |
| GET | `/api/v1/admin/catalog` | catalog:read |
| POST | `/api/v1/admin/catalog` | catalog:write |
| PUT | `/api/v1/admin/catalog/:id` | catalog:write |
| GET | `/api/v1/admin/catalog/:id/items` | catalog:read |
| POST | `/api/v1/admin/catalog/:id/items` | catalog:write |
| PUT | `/api/v1/admin/catalog/:id/items/:itemId` | catalog:write |
| PUT | `/api/v1/admin/catalog/:id/routing` | catalog:write |
| GET | `/api/v1/admin/locations` | locations:read |
| POST | `/api/v1/admin/locations` | locations:write |
| DELETE | `/api/v1/admin/locations/:id` | locations:write |
| PUT | `/api/v1/admin/locations/:id` | locations:write |
| GET | `/api/v1/admin/qr-bindings` | admin:read |
| POST | `/api/v1/admin/qr-bindings` | qr:write |
| POST | `/api/v1/admin/qr-bindings/:id/revoke` | qr:write |
| GET | `/api/v1/admin/recording-policy` | admin:read |
| PUT | `/api/v1/admin/recording-policy` | admin:write |
| GET | `/api/v1/admin/recording-policy/audit` | admin:read |
| GET | `/api/v1/admin/recording-policy/cleanup` | admin:read |
| POST | `/api/v1/admin/recording-policy/cleanup` | admin:write |
| POST | `/api/v1/admin/recordings/:kind/:objectID/{action}` | admin:write |
| GET | `/api/v1/admin/site` | admin:read |
| GET | `/api/v1/admin/sla/policies` | admin:read |
| POST | `/api/v1/admin/sla/policies` | admin:write |
| PUT | `/api/v1/admin/staff/:id/local-account` | admin:write |
| GET | `/api/v1/assignment/tasks/:id/candidates` | tickets:write |
| POST | `/api/v1/assignment/tasks/:id/owner` | tickets:write |
| POST | `/api/v1/assignment/tasks/:id/route` | tickets:write |
| GET | `/api/v1/demo` | Guarded local synthetic mode |
| POST | `/api/v1/demo/sessions` | Guarded local synthetic mode |
| GET | `/api/v1/demo/voice-fixtures` | Guarded local synthetic mode |
| GET | `/api/v1/demo/voice-fixtures/:id` | Guarded local synthetic mode |
| POST | `/api/v1/intake/calls` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/calls/:callID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/assistant-text/:turnID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/assistant/:turnID` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/calls/:callID/audio/:turnID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/caller/:turnID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/drafts/:draftID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/end` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/calls/:callID/playback/:turnID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/drafts` | Staff intake or caller session, per action |
| DELETE | `/api/v1/intake/drafts/:id` | Staff intake or caller session, per action |
| GET | `/api/v1/intake/drafts/:id` | Staff intake or caller session, per action |
| PATCH | `/api/v1/intake/drafts/:id` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/drafts/:id/answers` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/drafts/:id/commit` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/drafts/:id/confirm` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/drafts/:id/photos/:photoID` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/drafts/:id/recordings/:mediaID` | Staff intake or caller session, per action |
| POST | `/api/v1/intake/photos` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/recording-policy` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/recordings` | Owning caller/session or route-specific authorized principal |
| DELETE | `/api/v1/intake/recordings/:mediaID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/recordings/transcribe` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/sessions` | Credential or QR exchange |
| GET | `/api/v1/intake/sessions/current` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/sessions/current/activity` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/speech` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/submissions/:idempotencyKey` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/tickets` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/tickets/:publicRef` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/tickets/:publicRef/photos` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/intake/tickets/:publicRef/photos/:photoID` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/intake/tickets/:publicRef/urgent` | Owning caller/session or route-specific authorized principal |
| GET | `/api/v1/operator/dashboard` | tickets:read + desk role |
| GET | `/api/v1/operator/tickets` | tickets:read + desk role |
| GET | `/api/v1/operator/tickets/:reference` | tickets:read + desk role |
| POST | `/api/v1/operator/tickets/:reference/actions/:action` | tickets:write + desk role |
| POST | `/api/v1/operator/tickets/:reference/notes` | tickets:write + desk role |
| POST | `/api/v1/operator/tickets/:reference/tasks/:taskID/correction` | tickets:write + desk role |
| GET | `/api/v1/runner/notifications` | tickets:read + account scope |
| POST | `/api/v1/runner/notifications/:id/read` | tickets:read + account scope |
| GET | `/api/v1/runner/tasks` | tickets:read + current runner ownership |
| POST | `/api/v1/runner/tasks/:id/actions/:action` | tickets:update + current runner ownership |
| POST | `/api/v1/staff/sessions` | Credential or QR exchange |
| DELETE | `/api/v1/staff/sessions/current` | Staff authorization and resource scope |
| GET | `/api/v1/staff/sessions/current` | Staff authorization and resource scope |
| GET | `/api/v1/tickets/:publicRef/call-archives` | Staff authorization and resource scope |
| GET | `/api/v1/tickets/:publicRef/call-archives/:callID/:turnID` | Staff authorization and resource scope |
| GET | `/api/v1/tickets/:publicRef/photos` | tickets:read |
| GET | `/api/v1/tickets/:publicRef/photos/:photoID` | tickets:read |
| GET | `/api/v1/tickets/:publicRef/voice-media` | Staff authorization and resource scope |
| GET | `/api/v1/tickets/:publicRef/voice-media/:mediaID` | Staff authorization and resource scope |
| GET | `/api/v1/voice/capabilities` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/voice/sessions` | Owning caller/session or route-specific authorized principal |
| DELETE | `/api/v1/voice/sessions/:id` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/voice/sessions/:id/speech` | Owning caller/session or route-specific authorized principal |
| POST | `/api/v1/voice/sessions/:id/turns` | Owning caller/session or route-specific authorized principal |
| GET | `/healthz` | Service readiness |
