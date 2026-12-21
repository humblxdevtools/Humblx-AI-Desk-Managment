# Hospital AI Desk design system

The staff workspace uses warm near-white surfaces and restrained black primary actions. Caller chat uses a hospital-branded green palette and a familiar chat layout with original controls and wording. Use [measured theme tokens](DESIGN-TOKENS.md), [screen states](UI-SPEC.md) and the [design system guide with PDF](../documentation/README.md) together.

## Foundations

| Element | Reference treatment |
|---|---|
| Typeface | Inter weights 400, 500, 600 and 700 with UI sans-serif, Apple/Segoe UI and generic sans-serif fallback. Use native-script system fallback where Inter lacks coverage. Monospace only for IDs/debug metadata where useful. |
| Staff typography | Body 14px/1.55. Main headings 30px/1.2, weight 600 and -1.1px letter spacing. H2 19px, H3 15px, H4 14px all weight 600. Secondary text 12px. Table body 13px and compact semantically marked headings. |
| Neutral surfaces | HSL 0 20% 99% canvas, white cards, #F6F5F2 sidebar, #1B1B18 primary text/button, #696861 supporting text, #85847D muted metadata. Thin warm neutral borders and low-elevation shadows. |
| Spacing | Desktop content max 1600px, nominal 32px × 36px canvas padding, 24px page stack gap and 24px default surface padding. Demo max 1240px with 16px role card gap and 4/2/1-column reflow. Login centered max 420px, 36px interior on desktop. |
| Corners and controls | Shared token 12px, measured basic radius 6/12/16px by surface size. Staff buttons default near 36px high, selects near 38px, navigation rows near 42px, caller touch actions around 44–46px. Staff header baseline 72px. |
| Primitives | shadcn New York neutral Button, Badge, Input, Textarea, Card, Dialog and Sidebar, Radix for focus/dialog semantics, Lucide named icons. SharedModalFrame carries heading/description, body, footer, busy rules, Escape and focus return. |
| Status | Routine neutral, waiting/approval amber, assigned/in-progress blue, paused/hold violet, completed green, urgent/hazard/rejected red. Pair with named text and accessible alerts. Scope state changes to the proper request. |
| Responsive | One persistent desktop sidebar/compact rail, icon badge/tooltip support, mobile drawer, single app header. Use container-aware grids, local horizontal scrolling for board/table/tabs and no body-level sideways scroll. Support Ctrl/Cmd+B outside editable controls. |

## Caller palette and geometry

| Element | Observed style |
|---|---|
| Desktop composition | Centered chat frame max 920px, 18px corners, 24px top space, warm #EFEAE2 canvas and a desktop mint-gray backdrop with #178C73 top band. At phone widths frame goes full width. |
| Chat header | #F0F2F5 chrome, #18342E heading, #5D716B secondary text, #D3EEE3 avatar fill and #087F68 icon. Avatar 46px desktop/39px narrow. Header title 18px desktop/15–16px narrow. Keep location/service point and sound/language controls legible. |
| Conversation | Faint 22px dot grid using #D6D0C655; desktop log inset around 24px × 30px. Assistant bubble white, caller bubble #D9FDD3 right aligned, 13px corner treatment, text #22332D at 14px/1.6, timestamp #6D8074 at 10px. Bubble max width ~78% desktop, ~88% small phone. Wrap long native text. |
| Composer | Sticky bottom #F0F2F5 with safe-area padding. Input white, 46px initial height, 140px cap and internal scroll, ~22px radius. Text 15px/1.5, focus #64AD93. Inline microphone near 44px, Send near 46px green #087F68, hover #066951, disabled #CAD9D3 with #778E83 glyph. Keep Call floating above the composer without covering recent messages or input. |
| Call | Dark green #133D34 to #0B2624, light text #F4FFF9, clear listening/speaking status and large red #E95656 End call. Mute, repeat and text recovery remain reachable. On End restore the composer and present the history card even during pending save. |
| Receipts and playback | Use soft green for confirmed receipt and genuine media, compact play/seek/time for recorded audio, one ordered speaker player for Call. Use icons and wording for pending recovery, partial original audio and failures. |

## Prioritize the real action

Show one primary action that reflects the next state. Manual shows review and confirm. Caller has Send while typing, Stop while recording, Submit only after review input is usable and Confirm request only for General Desk's current room recap. Request details put Approve before assignment. Runner queues put Start on the actual head and Resolve after work begins. Secondary actions include edit, refresh, change owner, repeat, retry and policy-controlled cancellation.

Keyboard order follows those actions. Labels remain readable even for icon-only controls through accessible names. Errors use inline recovery near the affected field, card or permission. Preserve local text during display changes, failed writes or language switches. Radios, dialogs, toggles, table scroll regions and status messages support keyboard operation and reduced motion.

## Visual regression targets

Compare demo, login, staff shell, Overview/Activity, manual draft, catalog table/route editor, request list, dashboard, runner and caller on narrow phone, tablet and desktop. For caller compare idle, missing field, recorded preview, Call active/end, General Desk recap/receipt, urgent error, language switch and request library. Check touch reachability, focus return, dynamic viewport/keyboard, clipped long text, RTL content and truthful disabled state. The archived voice-lab mobile overflow is a historical observation. Make it an explicit rebuild test rather than inheriting it.
