# Hospital AI Desk — Design System Guide

> **Local theme override (not pushed):** a local, unpushed UI pass now uses the shadcn/ui library with
> Geist Variable / Geist Mono typography, Vercel/Geist-like geometry (10px card radius, 6px controls,
> hairline borders, ring shadows, 232px sidebar, 60px header) and the ElevenLabs colour palette
> (`#fdfcfc` background, black ink, warm stone neutrals `#f5f3f1`/`#ebe8e4`/`#e7e4e0`/`#d7d2cc`/`#777169`,
> headings `#1c1917`, blue focus accent `#2b7fff`). The caller chat, recorder and voice call keep the
> WhatsApp palette (header `#008069`, wallpaper `#efeae2`, caller bubble `#d9fdd3`, composer `#f0f2f5`,
> accent `#008069`/`#00a884`, dark call gradient `#075e54` → `#0b141a`) per the caller components below.
> The tokens below describe the committed design unless this local pass is promoted. See `BUILD-LOG.md`
> for the exact token values of the local pass.

| | |
|---|---|
| **Product** | Hospital AI Desk |
| **Version** | 1.0 |
| **Date** | 21 December 2026 |
| **Print-ready PDF** | [Hospital-AI-Desk-Design-System.pdf](Hospital-AI-Desk-Design-System.pdf) |
| **Related documents** | [PRD](PRD.md) · [TRD](TRD.md) · [UI specification](../docs/UI-SPEC.md) · [Measured tokens](../docs/DESIGN-TOKENS.md) |

---

## 1. Design principles

1. **Calm, clinical confidence.** The staff workspace is a warm near-white canvas with restrained black primary actions and quiet borders. Nothing shouts; the request in front of the operator is always the loudest element.
2. **One clear action per surface.** Every screen leads with the real next step: *Open request*, *Start task*, *Mark resolved*, *Confirm and submit request*, *Save note*.
3. **Truthful by design.** Status badges, coverage labels, owner names and quantities are shown exactly as recorded. Missing information is stated plainly ("quantity unknown", "not routed") rather than filled with a guess.
4. **Caller warmth, staff precision.** The caller side uses a hospital-branded green and a familiar messaging layout (chat bubbles, bottom composer, floating Call) while the staff side uses dense, scannable cards, tables and lists.
5. **Familiar primitives.** Controls follow the shadcn/ui conventions (New York neutral palette, measured heights, radius and focus rings) so the product feels modern and predictable on every device.

---

## 2. Colour system

Colours are expressed as HSL channel triplets in CSS custom properties (shadcn convention) and consumed through Tailwind theme tokens (`bg-card`, `border-border`, `text-muted-foreground`, …).

### 2.1 Shared theme tokens

| Token | HSL value | Typical use |
|---|---|---|
| `--background` | `0 20% 99%` | App canvas |
| `--foreground` | `0 0% 0%` | Primary text |
| `--card` | `0 0% 100%` | Cards, panels, dialogs |
| `--popover` | `0 0% 100%` | Popovers, dropdown panels |
| `--primary` | `0 0% 0%` | Primary buttons (black) |
| `--primary-foreground` | `0 0% 100%` | Text on primary |
| `--secondary` | `40 12% 95%` | Secondary surfaces, board columns |
| `--secondary-foreground` | `30 5% 18%` | Text on secondary |
| `--muted` | `40 12% 95%` | Muted fills |
| `--muted-foreground` | `30 4% 43%` | Labels, metadata, helper text |
| `--accent` | `35 14% 93%` | Hover fills, active option background |
| `--accent-foreground` | `30 5% 10%` | Text on accent |
| `--destructive` | `0 65% 45%` | Destructive actions (hover `#9e3030`) |
| `--border` | `35 10% 88%` | Card borders, dividers |
| `--input` | `35 10% 85%` | Input borders |
| `--ring` | `30 5% 25%` | Focus rings |
| `--radius` | `0.75rem` | Base radius (lg = 12 px, md = 8 px, sm = 6 px) |

Supporting neutrals: sidebar `#f6f5f2`, strong border `#c8c5bf`, primary text `#1b1b18`, secondary text `#696861`, muted text `#85847d`, primary hover `#353530`.

### 2.2 Semantic status palette

Colour carries meaning through named badge variants, never ad-hoc colours:

| Variant | Background | Text | Border | Used for |
|---|---|---|---|---|
| `completed` | `#e7f4eb` | `#1d6b3d` | `#c4e4ce` | Completed, resolved, closed |
| `pending` | `#fff4d9` | `#805811` | `#f1d99c` | Needs clarification, unassigned, pending approval, needs review |
| `active` | `#eaf1ff` | `#234f9b` | `#cadafb` | In progress, assigned, acknowledged, reopened |
| `hold` | `#f0edff` | `#5b4c91` | `#dbd5fb` | On hold, paused |
| `alert` | `#fff0ed` | `#a12e20` | `#f1c8c1` | Cancelled, urgent, possible hazard, overdue |
| `routine` | `#f2f4f5` | `#6b7479` | `#e5e9ec` | Routine priority |
| `secondary` / `outline` | neutral | foreground | border | Default chips, filters |

Additional operational statuses in the wider palette: acknowledged `#e2f4ee/#13674f`, in-progress `#e5edff/#214fa7`, pending-approval `#fff2d5/#82520b`, closed `#e3f4e6/#226336`, stand-down `#fceaea/#9e3030`.

### 2.3 Caller palette

The caller surface uses a hospital-branded green system measured against the reference layout:

| Token | Hex | Use |
|---|---|---|
| `caller.band` | `#168c72` | Desktop header band behind the frame |
| `caller.surface` | `#e3e9e5` | Page behind the frame |
| `caller.topbar` | `#edede7` | Demo top strip |
| `caller.chrome` | `#f0f2f5` | Frame header, composer background |
| `caller.strip` | `#e8f3ed` | "Your requests" strip |
| `caller.canvas` | `#efeae2` | Chat canvas (subtle dot grid `#d6d0c6`) |
| `caller.avatar` | `#d3eee3` | Assistant avatar disc |
| `caller.accent` | `#087f68` | Primary caller action (hover `#066b58`) |
| `caller.callerBubble` | `#d9fdd3` | Caller message bubble |
| `caller.assistantBubble` | `#ffffff` | Assistant bubble and cards |
| `caller.heading` | `#17332c` | Caller header text |
| `caller.secondary` | `#5d716b` | Caller meta text |
| `caller.text` | `#22332d` | Bubble text |
| `caller.timestamp` | `#7d8c86` | Bubble timestamps |
| `caller.border` | `#dfe6e2` | Frame dividers |
| `caller.focus` | `#64ad93` | Focus ring on caller surfaces |

### 2.4 Call surface palette

| Token | Hex | Use |
|---|---|---|
| `call.from` → `call.to` | `#173f37` → `#0d2a26` | Full-screen call gradient |
| `call.text` / `call.muted` | `#f4fff9` / `#9fc4b8` | Call typography |
| `call.wave` | `#3ddc97` | Active waveform |
| `call.ring` / `call.ring-fill` | `#2f5b51` / `#1c443c` | Meter rings |
| `call.panel` | `#1b423a` | Secondary surfaces |
| `call.end` / `call.endHover` | `#ef5350` / `#d94543` | End call |

### 2.5 Desk green accent

The request-card **Open request** action and the request workspace highlight use the desk green `#1f4d3f` (hover `#17392e`) — the staff-side counterpart of the caller green.

---

## 3. Typography

- **UI font:** Inter, fallback `ui-sans-serif, system-ui, "Segoe UI", sans-serif`.
- **Monospace:** JetBrains Mono / `ui-monospace, SFMono-Regular, Consolas` for timestamps, request references and durations.

| Token | Size / line-height | Usage |
|---|---|---|
| `h1` | 30 px / 1.2, letter-spacing −1.1 px | Page titles, request detail title |
| `h2` | 19 px / 1.3 | Modal titles, card section titles |
| `h3` | 15 px / 1.4 | Request card titles, section headings |
| `body` | 14 px / 1.55 | Default body text, inputs, chat text |
| `table` | 13 px / 1.45 | Data tables, receipt rows |
| `caption` | 12 px / 1.45 | Labels, eyebrows, timestamps, metadata in caps with tracking 0.06em (Kanban headings) |
| Caller title | Responsive ~20–22 px semibold | Caller header title in the band |
| Chat bubble text | 14–15 px, line-height 1.45 | Message bubbles |

Weights: 400 regular, 500 medium (buttons, labels), 600 semibold (titles, values, badges). Sentence case for interface text; uppercase only for eyebrows and Kanban column headers.

---

## 4. Layout, spacing and shape

- **Spacing scale:** Tailwind base unit 4 px; standard gaps 4/8/12/16/24 px (`gap-2`, `gap-3`, `gap-4`, `gap-6`, page gap 24 px).
- **Radii:** base `--radius` 12 px; `rounded-lg` = 12 px (cards, sections), `rounded-md` = 8 px (buttons, inputs, selects), `rounded-sm` = 6 px (list options), pills `rounded-full`.
- **Borders:** 1 px `hsl(var(--border))`; inputs `hsl(var(--input))`.
- **Elevation:** `shadow-sm = 0 2px 8px #1717130a, 0 1px 2px #17171308`; `shadow-md = 0 6px 20px #17171312, 0 2px 5px #17171308`; hover lifts cards to `shadow-md`.
- **Control heights:** buttons `h-9` (36 px), small `h-8`, large `h-11`, icon `h-9 w-9`; inputs/select triggers 36–38 px; textareas min 46 px; modal 520 px wide with 90 vh max height.
- **Content widths:** workspace max 1600 px, demo max 1240 px, caller chat frame 920 px, login 420 px.
- **Breakpoints:** mobile ≤ 640 px (small phone ≤ 360 px), tablet 641–1023 px (sidebar becomes drawer below 768 px), desktop ≥ 1024 px, wide ≥ 1200 px. Request grid: 1 column mobile, 2 columns tablet, 3 columns ≥ 1200 px. Detail label column: 180 px desktop, 150 px tablet, 108 px mobile.

### Staff shell

- Sidebar 255 px expands / 60 px icon rail collapses; mobile drawer with overlay below 768 px; `Ctrl/Cmd+B` toggles; state persisted in `localStorage`.
- Header 72 px: sidebar toggle, page title, right side notification bell (unread badge), identity name + role, sign out.
- Page body: 28 px × 24 px padding on desktop, 20 px × 16 px on tablet, stacked sections with 24 px gap.

### Caller layout

- **Desktop:** hospital-green band 133 px tall behind a 920 px rounded frame (`calc(100dvh − 104px)` tall); chrome 100 px, requests strip 50 px, dot-grid chat canvas, composer pinned at the bottom. The frame never scrolls as a page — only the chat log scrolls (WhatsApp-style).
- **Mobile:** band removed, frame fills the viewport (`100dvh − 32px`), chrome 76 px, strip 44 px, composer pinned, chat scrolls. Caller controls keep a 44–46 px touch target.
- **Request library:** 680 px desktop sheet with white header (title + subtitle + close), pale body (`#f5f8f5`), search input, green active filter pill, cards and white footer (Back to chat). Mobile: full-width top-anchored sheet.

---

## 5. Component library

All primitives live in `frontend/src/components/ui` and are composed with Tailwind tokens.

### 5.1 Button

| Variant | Appearance | Use |
|---|---|---|
| `default` | Black fill, white text | Primary action in staff surfaces |
| `secondary` | White, 1 px border | Secondary actions, filters, cancel buttons |
| `outline` | Transparent bordered | Low-emphasis actions |
| `ghost` | No border/fill, hover accent | Icon buttons in headers and lists |
| `destructive` | Red fill (`#b83232`, hover `#9e3030`) | Cancel/Mark urgent |
| `success` | Desk green `#1f4d3f` | Open request, Mark resolved |
| `caller` | Caller green `#087f68` | Caller actions |

Sizes: `sm` 32 px, `default` 36 px, `lg` 44 px, `icon` 36×36. All have focus ring (`ring-2 ring-ring ring-offset-2`), disabled opacity 50% and `pointer-events-none`.

### 5.2 Badge

Pill (`rounded-full`, 12 px semibold) with semantic variants listed in §2.2. Used for ticket status, urgency, queue/attention indicators and notification "New".

### 5.3 Input, Textarea, Label

Shadcn-style white controls with 1 px input border, `rounded-md`, `shadow-sm`, muted placeholders, focus ring. `Label` (`.field`) stacks a 12 px muted caption above the control.

### 5.4 Searchable Select (SearchSelect / Select)

Replaces every native `<select>` in the product:

- Trigger: `role="combobox"`, 38 px control with chevron (`ChevronsUpDown`), shows the selected option label or placeholder.
- Panel: fixed-position popover computed from the trigger rect (flips above when space below is short, aligns start or end, max-width `min(380px, 100vw − 1.5rem)`), so modals never clip it.
- Search input auto-focused with search icon and clear button; options filter case-insensitively on label and value; empty state "No results found."; active option highlighted (`bg-accent`); selected option shows a check mark.
- Keyboard: ↑/↓ wrap over enabled options, Home/End, Enter selects highlighted or single match, Escape/Tab closes, trigger opens with Enter/Space/Arrows; outside click/scroll closes.
- Used in: manual intake, request filters, assignment picker, dashboard reporting range, runner picker, admin routing/teams/duty/policy/SLA editors, caller language selector (bare trigger variant).

### 5.5 Modal

Centred 520 px dialog over a dim backdrop (`bg-black/40`, optional blur on the library sheet), white header with title + description + close button, body, and footer actions right-aligned with a top border. Escape closes, Tab cycles focusables, focus returns to the opener. Used for cancel/reopen/approve confirmations, QR display, staff configuration editors, and request review.

### 5.6 Cards and tables

- **Request card:** white rounded card with border and soft shadow; hierarchy: request number + status badge → bold title → **bold item × quantity** → meta rows with icons (Location, Team, Assigned to) → divider with channel + creation time → full-width green **Open request** button.
- **Request list:** table with Request (number, title, items, typed/recorded, created), Status badge, Location, Assignment (team + person), Action button.
- **Kanban:** six columns in one horizontal row; column header uppercase 12 px muted with count; cards compact (number, title, location); each column scrolls its own cards within `calc(100dvh − 300px)`.
- **Request detail:** breadcrumb, request meta, title, status/location, action row (refresh icon, Cancel/Reopen request, approve when pending), tabs (Overview/Activity with count pill), Assignment card with icon-value rows, task switcher pills for multi-task requests, action row, Media & context card, Timing & policy accordion, Staff notes.
- **Stat / metric cards:** label, large value, supporting caption; grid 4+3 on desktop, 2 columns on tablet.

### 5.7 Notes composer

Triggered by **Add note**: bordered white panel, muted label "Add a staff-only note", 4-row textarea ("What does the next staff member need to know?"), footer with text **Discard note** and primary **Save note**. Saved notes list below with a 2 px blue-grey left accent, author name, muted timestamp and body.

### 5.8 Notification panel

Popover 420 px (max `calc(100vw − 2rem)`): header "Notifications" with "N unread" count, refresh and close icon buttons; tabs Unread / All updates; list rows with event title, "New" badge, summary line, timestamp, open-request and mark-read icon actions; empty state bell icon with "You are up to date".

### 5.9 Caller components

- **Chat bubble:** white assistant bubble / green caller bubble; top label "Hospital desk · AI" or "You", text, bottom-right timestamp.
- **Recap card:** white card with green left accent, heading, rows (Service, Location, Item 1..n), attachments, primary action (Confirm and submit / Review and confirm) and helper text.
- **Receipt card:** title with check icon, rows (Request, Items, Location, Request number), compound note, divider, "View request ↗" link.
- **Recorder:** recording card with red-tinted mic disc, timer, activity wave, Stop and close; review card with play button, progress bar, duration, "Sarvam saaras:v4 · ta-IN" / "Transcribing…" status, replay and delete icons.
- **Call surface (WhatsApp voice call):** dark WhatsApp teal-to-black gradient, top bar with minimise chevron and "Hospital assistance", peer avatar, name "Hospital desk" and pulsing status line with call timer, live two-sided conversation as WhatsApp bubbles (dark grey assistant / dark green caller with blue ticks, plus the listening caption bubble), WhatsApp-style composer with shadcn Input + green send button, round shadcn controls (Mute, Repeat, Chat) and a red circular PhoneOff hang-up button with label. Ending the call sends the caller's words through intake: the ended card shows archive coverage, transcript disclosure, the send outcome ("Request sent · #…", next question, or error) and a green "Back to chat" button.
- **Call ended card:** phone icon title "Voice call ended", duration/reason/time, caller recording row with bar, replay note, transcript disclosure.
- **Caller chat & recorder palette (WhatsApp):** teal header `#008069`, wallpaper `#efeae2`, caller bubble `#d9fdd3`, assistant bubble `#ffffff`, composer bar `#f0f2f5`, accent `#008069`/`#00a884`, blue ticks `#53bdeb`; staff pages keep the ElevenLabs palette.
- **Photo dialog & request library:** as described in §4.

### 5.10 Feedback states

- **Notices** (green-tinted) and **errors** (red-tinted text) appear above content, never as blocking alerts.
- **Empty states:** short sentence in muted text ("No staff note has been added to this request.", "No saved request in this session yet.").
- **Loading:** simple muted status text ("Loading the request…").
- **Disabled:** opacity 50% with `cursor-not-allowed`.

---

## 6. Interaction and motion

- Transitions: 150 ms ease for colours/shadows, 120 ms ease-out for popovers (fade + 3 px rise). No decorative looping animation except the call waveform and typing dots (1.2 s pulse).
- Hover: cards lift to `shadow-md`; ghost/pill controls take `bg-accent`; list options use `bg-accent`.
- Focus-visible rings on every interactive control (`ring-2 ring-ring ring-offset-2`), caller controls use the caller focus token.
- `prefers-reduced-motion` reduces animations.

---

## 7. Iconography

- Library: **lucide-react**, stroke width 2, sizes 14–18 px inline with labels, 22–24 px for page titles and empty states.
- Decorative icons are `aria-hidden`; icon-only controls carry `aria-label`.
- Common mappings: `MapPin` location, `Users`/`UsersRound` team, `UserRound` person, `Box`/`ClipboardList` items/request, `Paperclip` attachment, `Clock3` timing, `StickyNote` notes, `Sparkles` AI route, `Bell` notifications, `RotateCw`/`RefreshCw` refresh, `ChevronLeft/Right/Down`, `Check`, `Search`.

---

## 8. Content and localisation

- Voice: plain, calm sentences; sentence case; instructions lead with a verb ("Describe the problem or requested help", "Select a team", "Add a note").
- Honesty wording: "not routed", "no accountable owner", "quantity unknown", "No results found.", "Speech-to-text is unavailable in this build…".
- Copy corpus: approved 493-key English source plus 24 dictionaries for caller surfaces (Tamil, Hindi, Malayalam, Bengali, Gujarati, Kannada, Marathi, Odia, Punjabi, Telugu and others). `t(source)` falls back to English when a key is absent; canonical values (numbers, room codes, references) are never translated.
- Item names in questions use approved translations with suffix fallback ("Drinking water bottle" → "Water bottle" → "bottle").
- Language selector: searchable combobox with Automatic (shows detected language when known), English / EN and the 24 locales.

---

## 9. Accessibility checklist

- [x] All interactive controls are native buttons/inputs with roles and labels.
- [x] Dialogs use `role="dialog"`, `aria-modal`, labelled titles, focus trap and Escape close.
- [x] Searchable select uses combobox/listbox/option roles, `aria-expanded`, `aria-controls`, `aria-selected` and full keyboard navigation.
- [x] Colour is paired with text labels for every status badge.
- [x] Visible focus rings across staff and caller surfaces.
- [x] Minimum 36–44 px touch targets; body text 14 px with 1.55 line-height.
- [x] Reduced-motion respect and no layout shift on load.

---

## 10. Implementation notes

- Tokens live in `frontend/src/styles.css` `:root` and are exposed to Tailwind in `frontend/tailwind.config.js` (`border`, `input`, `ring`, `background`, `foreground`, `primary`, `secondary`, `destructive`, `muted`, `accent`, `popover`, `card`, plus `caller.*` and `call.*` palettes, font sizes and shadows).
- Component CSS classes (`button`, `card`, `pill`, `tab`, `board`, `request-card`, `library-card`, `caller-*`, `call-*`, `note-*`, `select-popover`, …) are defined in `styles.css` using `@layer components` plus specific overrides.
- Responsive utilities follow Tailwind breakpoints (640/768/1024/1200 px) and the browser check rigs assert zero horizontal overflow at 390, 768 and 1440 px.
