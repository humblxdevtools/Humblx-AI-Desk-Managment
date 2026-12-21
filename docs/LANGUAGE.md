# Language intake checks

Historical localization and synthetic validation scope. Read alongside [current decisions](DECISIONS.md) and the [fixture guide](../fixtures/README.md).

Reconciled 17 December 2026. Recorded outcomes remain dated evidence; no new provider tests were run for this documentation update. The latest selected stack is Sarvam extraction / Saaras v4 STT / Bulbul v4 Flash TTS (6 December). The approved 493-string UI corpus has static dictionaries for 24 non-English choices (8 December); this is separate from the 23-target-language request/speech evaluation and pending native review.

**Execution scope:** Test-LanguageIntake.cjs makes configured provider calls, may generate synthetic audio and creates/discards temporary drafts and QR bindings; it can consume quota. Test-LanguageKeyboard.cjs uses a synthetic QR/session and actual Chrome input without submitting drafts. Run either only within authorized local synthetic test scope; these are not read-only health/documentation checks. See [safe data handling](../fixtures/README.md) and [full-stack runbook](STACK.md).

Build equivalent test runners in the fresh workspace. Use the new local stack and synthetic QR sessions. Keep draft-only tests free of commits and credential disclosure.

The reference intake runner exercised each of the 23 target languages, Spanish, Arabic and Hinglish:

- Typed native-script request: two drinking-water bottles → WATER_BOTTLE/2, HK_ROOM_SUPPLY_DELIVERY, ready at the trusted QR location.
- Typed uncounted request: no invented quantity; exactly one quantity question. Native answer → 2; unchanged original transcript and idempotent answer replay.
- Recorded-audio processing: configured synthetic voice or a supplied fixture → speech review with Auto and explicit language → the same canonical service/item/count/readiness checks. This is an audio API smoke, not a physical microphone or continuous Call acceptance test.

The reference keyboard runner checked actual Chrome Unicode text entry, language switching without text loss and no page overflow at 390/1440px. It uses the existing Playwright browser-review installation; no dependency is installed. Set PLAYWRIGHT_MODULE if using another existing installation. It does not submit drafts.

Cases live in language-intake.json. Their native-language review is PENDING; one sample passing is not broad linguistic-quality acceptance. Provider capability and sample availability are separate. Unsupported recognition and missing recording fixtures never count as speech passes.

Typed PASS measures canonical request facts, clarification and readiness. Typed language identification is recorded separately as MATCH/MISMATCH/UNSPECIFIED; related-language labels can be wrong even when request facts are correct. Audio PASS additionally requires the correct detected locale. This suite does not certify translated UI/reply quality.

For supplied **synthetic or consented test recordings** of the same two-water-bottle request:

Audio filenames use app locale codes, for example `as-IN.wav`, `ne-IN.wav`, `or-IN.wav`; Hinglish uses `hinglish.wav`. A supplied file is preferred over synthetic generation. Without a recording or a supported fixture voice, that row stays PENDING_AUDIO. Spanish/Arabic recording stays UNSUPPORTED with the current STT configuration.

Results and generated fixture audio go to ignored `backend/tmp/language-intake-review/`. The JSON includes per-case failures, transcript, detected language, service/items/count, review flags, answer/replay outcomes and cleanup; it never contains auth tokens. `all_executed_checks_pass` and `all_recording_cases_verified` are deliberately separate. Temporary drafts are discarded and QR bindings revoked even on failure. Exit 1 indicates a failed executed check or cleanup, while unrun/unsupported rows remain explicit in the report.

Offline shared-answer regressions:

Current measured outcomes and remaining physical/native-review gates belong in the [test plan](TEST-PLAN.md) and its dated evidence, not in the fixture expectations.

## Recorded baseline and remaining work

The 7 December matrix (language-intake-2026-12-07.md) reports typed facts26/26, native quantity/replay26/26, Chrome input52/52 and available synthetic audio for11 target languages plus Hinglish in Auto/explicit modes. Twelve other target audio fixtures remain PENDING_AUDIO; Spanish/Arabic STT is unsupported in that recorded configuration. Bodo/Dogri/Maithili/Nepali typed Auto language IDs were wrong and English unspecified despite correct request facts. Do not convert fact passes into language-ID passes.

The 8 December approved translation checks (caller-translations-2026-12-08.md) report 11,832 approved source/locale pairs, placeholder/numeric checks,52 language/input/layout checks and12 mocked Tamil/Malayalam text/Record/Call flows. They establish structural/presentation behavior, not speech quality or native wording. Automatic/manual switching preserves input and canonical IDs/counts/revisions; no runtime translation API is involved. Native-speaker, physical microphone/continuous Call, human audibility and owner UAT remain pending in the [test plan](TEST-PLAN.md).
