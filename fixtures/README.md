# Synthetic seed and evaluation data

This folder contains declarative reference data. Use it to author a fresh seed command and test suite. Source records describe fictional people, services, locations and evaluation inputs. No historical requests, QR credentials, recordings, request photos or database dump are needed to start the rebuild.

| File | Use |
|---|---|
| [assignment-baseline.json](assignment-baseline.json) | Eight floor entries, eight teams, 42 services across linen, housekeeping, engineering, electrical, IT, porter, clinical support and biohazard, 26 staff records and 24 offline routing scenarios. Import valid roster capabilities and fixture service routes. Generate fresh internal IDs. |
| [seed-overlay.json](seed-overlay.json) | Adds explicit demo rooms, reception point, 41 delivery/equipment items (linen, room supplies, porter equipment, extra bedding, curtains, oxygen cylinder), current Housekeeping skill adjustment and fresh login aliases. The current route overlay wins over older data assumptions. |
| [catalog-request-words.json](catalog-request-words.json) | Reviewed service language aliases for all 42 services, including fault, cleaning, clinical, porter logistics and biohazard phrases. These words are not countable stock, route policy or medical guidance. |
| [candidate.schema.json](candidate.schema.json) and [candidate.example.json](candidate.example.json) | Candidate structured output for model-proposed facts. Verify canonical service/location/item/quantity independently and derive readiness server-side. |
| [extraction-evaluation.json](extraction-evaluation.json) | Seventy-six expected synthetic classification/validation decisions. Only six explicitly marked prompt references may appear in prompt examples. Hold out the other development/evaluation splits when measuring capability. |
| [assignment-evaluation.json](assignment-evaluation.json) | Offline routing exclusions/outcomes and control cases. Offline outcomes may assume the old hard-cap mode. Use the current eligible busy-queue rule for production-like integration tests. |
| [acceptance-cases.json](acceptance-cases.json) | Machine-readable scenarios, expected outcomes and blank new result states. Owner UAT begins pending. |
| [language-intake.json](language-intake.json) | 26 synthetic language cases with counted request, uncounted request and localized scalar answer. Separate fact validation from locale detection and native review. |
| [caller-copy-reference.json](caller-copy-reference.json) | Prior static caller copy in 24 non-English choices, with English source keys and small supplemental overrides. It is reference content. Preserve keys/placeholders and document reuse in the submission. Native review remains open. |

## Apply the seed in dependency order

1. Create the new synthetic site, parent buildings/floors and zone codes. Overlay active Rooms 203–205 under MAIN-2. General Desk is its own reception point. A session issued there must resolve an active registered delivery room before confirmation.
2. Add site teams, catalog services, allowed fields, route skill, aliases and items. Records such as repairs have no arbitrary item quantity. Set review flags where the catalog defines them. Link all 42 services to their actual teams and give each new engineering skill (CARPENTRY, LIFT_MAINTENANCE, MEDICAL_GAS, BIOMEDICAL) and ELECTRICAL a MAIN-LOWER runner so main-room requests assign. Add MAIN-zone room-supply coverage to Demo Housekeeping A.
3. Add fresh staff identities, site profiles, teams, zones and skill validity. Convert fixture heartbeat ages relative to the controlled test clock and explicitly update presence in a real interactive demo. Otherwise expiry will naturally exclude the runner. Preserve intentional negative cases for coverage. Start the live queue empty.
4. Provision independent staff credentials with locally generated secret values and bcrypt. Test normal sign-in with the documented alias and the actual locally provisioned password. Guard a separate four-role selector behind local synthetic mode. Issue fresh QR tokens inside the application and persist their digests.
5. Add deterministic test records through the actual request APIs. Use idempotent seed upserts scoped to the demo site. A normal restart preserves requests, history and media. Demo fixtures must not run on a non-demo database.

## Small walk-through dataset

- Room 203 fixed QR → “Please bring towels” → “2” → receipt → Demo Linen A or the actual eligible policy winner → Start → Resolve with a synthetic completion note.
- General Desk → “Towels” → “2” → “203” → “Actually room 204” → corrected recap → Confirm request → one durable request for Room 204.
- Room 203 → “Paani chahiye” → “do” → two drinking water bottles, normal Housekeeping route if current coverage permits.
- Room 204 → “The AC is not cooling” → HVAC task, no towel/unit question.
- “Two towels and the AC is not cooling” → two service tasks plus observed 1/2 and 2/2 aggregate transitions.
- “Sabun khatam ho gaya hai” → Soap with quantity unresolved until answered. Simulate a held cleanup task separately to recreate the prior unknown-towel-quantity exception without inventing the missing quantity.
- Generate synthetic speech within approved provider terms or use browser mocks and deterministic WAV/PNG inputs created for the new project. Record locale, provider/model, license/rights, content hash and expected text. Use independently consented native samples for a separate accuracy review.
