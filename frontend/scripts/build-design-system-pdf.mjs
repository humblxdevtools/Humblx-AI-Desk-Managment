// Builds documentation/Hospital-AI-Desk-Design-System.pdf from a styled HTML document using Playwright's
// Chromium print engine. Run from frontend/:  node scripts/build-design-system-pdf.mjs
import { chromium } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const outPath = path.resolve('..', 'documentation', 'Hospital-AI-Desk-Design-System.pdf');
fs.mkdirSync(path.dirname(outPath), { recursive: true });

const sharedTokens = [
  ['background', '0 20% 99%', '#fcfbfa'],
  ['foreground', '0 0% 0%', '#000000'],
  ['card', '0 0% 100%', '#ffffff'],
  ['primary', '0 0% 0%', '#000000'],
  ['secondary', '40 12% 95%', '#f4f3f1'],
  ['muted-foreground', '30 4% 43%', '#726e69'],
  ['accent', '35 14% 93%', '#efede9'],
  ['destructive', '0 65% 45%', '#be2828'],
  ['border', '35 10% 88%', '#e3e1dd'],
  ['input', '35 10% 85%', '#dcd9d5'],
  ['ring', '30 5% 25%', '#433f3c']
];

const statusVariants = [
  ['completed / resolved / closed', '#e7f4eb', '#1d6b3d', '#c4e4ce'],
  ['pending / unassigned / clarification', '#fff4d9', '#805811', '#f1d99c'],
  ['active / assigned / in progress', '#eaf1ff', '#234f9b', '#cadafb'],
  ['hold / paused', '#f0edff', '#5b4c91', '#dbd5fb'],
  ['alert / urgent / hazard / cancelled', '#fff0ed', '#a12e20', '#f1c8c1'],
  ['routine priority', '#f2f4f5', '#6b7479', '#e5e9ec']
];

const callerPalette = [
  ['band', '#168c72'],
  ['surface', '#e3e9e5'],
  ['topbar', '#edede7'],
  ['chrome', '#f0f2f5'],
  ['strip', '#e8f3ed'],
  ['canvas', '#efeae2'],
  ['avatar', '#d3eee3'],
  ['accent', '#087f68'],
  ['caller bubble', '#d9fdd3'],
  ['assistant bubble', '#ffffff'],
  ['heading', '#17332c'],
  ['secondary text', '#5d716b'],
  ['text', '#22332d'],
  ['timestamp', '#7d8c86'],
  ['border', '#dfe6e2'],
  ['focus', '#64ad93']
];

const callPalette = [
  ['from', '#173f37'],
  ['to', '#0d2a26'],
  ['text', '#f4fff9'],
  ['muted', '#9fc4b8'],
  ['wave', '#3ddc97'],
  ['ring', '#2f5b51'],
  ['panel', '#1b423a'],
  ['end', '#ef5350']
];

const swatch = ([name, value, hex]) => `
  <div class="swatch">
    <div class="chip" style="background:${hex}"></div>
    <div class="swatch-meta"><strong>${name}</strong><span>${value}</span><code>${hex}</code></div>
  </div>`;

const simpleSwatch = ([name, hex]) => `
  <div class="swatch small">
    <div class="chip" style="background:${hex}"></div>
    <div class="swatch-meta"><strong>${name}</strong><code>${hex}</code></div>
  </div>`;

const statusRow = ([name, bg, fg, border]) => `
  <tr>
    <td>${name}</td>
    <td><span class="pill" style="background:${bg};color:${fg};border-color:${border}">Badge</span></td>
    <td><code>${bg}</code></td>
    <td><code>${fg}</code></td>
    <td><code>${border}</code></td>
  </tr>`;

const html = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<title>Hospital AI Desk — Design System</title>
<style>
  :root {
    --ink: #171713;
    --muted: #6b675f;
    --line: #e3e1dd;
    --card: #ffffff;
    --page: #fbfaf8;
    --green: #168c72;
    --desk: #1f4d3f;
    --radius: 12px;
  }
  * { box-sizing: border-box; }
  html, body { margin: 0; padding: 0; }
  body {
    font-family: "Segoe UI", Inter, -apple-system, Arial, sans-serif;
    color: #171713;
    background: #ffffff;
    font-size: 10.5pt;
    line-height: 1.55;
    -webkit-print-color-adjust: exact;
    print-color-adjust: exact;
  }
  code, .mono { font-family: "Cascadia Mono", Consolas, "SFMono-Regular", monospace; font-size: 8.6pt; color: #4c4942; }
  h1, h2, h3, h4 { margin: 0; font-weight: 650; letter-spacing: -0.01em; }
  p { margin: 0 0 9px; }
  .page { page-break-after: always; padding: 34px 40px 30px; }
  .page:last-child { page-break-after: auto; }
  .eyebrow { font-size: 8.2pt; letter-spacing: 0.14em; text-transform: uppercase; color: #6b675f; font-weight: 600; margin-bottom: 6px; }
  .page-title { font-size: 22pt; letter-spacing: -0.03em; margin-bottom: 4px; }
  .page-lede { color: #5d5a53; font-size: 10pt; max-width: 640px; margin-bottom: 18px; }
  .section-title { font-size: 11pt; margin: 18px 0 8px; display: flex; align-items: center; gap: 8px; }
  .section-title:before { content: ""; width: 4px; height: 13px; border-radius: 2px; background: #168c72; display: inline-block; }
  .rule { height: 1px; background: #e9e7e3; margin: 14px 0; }

  /* Cover */
  .cover { padding: 0; display: flex; flex-direction: column; min-height: 1000px; }
  .cover-band { background: linear-gradient(135deg, #168c72 0%, #0f6e5a 55%, #0b4d41 100%); color: #f4fff9; padding: 54px 48px 44px; }
  .cover-mark { display: inline-flex; align-items: center; gap: 10px; font-weight: 600; font-size: 11pt; letter-spacing: 0.02em; opacity: 0.95; }
  .cover-mark .dot { width: 30px; height: 30px; border-radius: 9px; background: rgba(255,255,255,0.16); border: 1px solid rgba(255,255,255,0.35); display: inline-flex; align-items: center; justify-content: center; font-size: 13pt; }
  .cover h1 { font-size: 40pt; letter-spacing: -0.035em; line-height: 1.05; margin-top: 46px; max-width: 560px; }
  .cover .subtitle { font-size: 14pt; font-weight: 400; opacity: 0.92; margin-top: 12px; max-width: 520px; }
  .cover-meta { display: flex; gap: 34px; margin-top: 44px; font-size: 9.4pt; opacity: 0.92; }
  .cover-meta strong { display: block; font-weight: 600; font-size: 8pt; letter-spacing: 0.12em; text-transform: uppercase; opacity: 0.75; margin-bottom: 2px; }
  .cover-body { padding: 34px 48px 40px; display: grid; grid-template-columns: 1.15fr 0.85fr; gap: 34px; flex: 1; }
  .cover-body h2 { font-size: 12pt; margin-bottom: 8px; }
  .cover-body p { color: #4f4c45; }
  .cover-strip { display: flex; height: 14px; border-radius: 7px; overflow: hidden; margin-top: 16px; }
  .cover-strip span { flex: 1; }
  .contents { margin: 0; padding: 0; list-style: none; }
  .contents li { display: flex; justify-content: space-between; border-bottom: 1px dashed #e3e1dd; padding: 7px 0; font-size: 9.8pt; }
  .contents li span:last-child { color: #8a867e; }

  /* Cards & grids */
  .grid-2 { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .grid-3 { display: grid; grid-template-columns: repeat(3, 1fr); gap: 12px; }
  .panel { border: 1px solid #e3e1dd; border-radius: 12px; padding: 14px 16px; background: #fff; }
  .panel.tint { background: #f7f6f3; }
  .panel h4 { font-size: 10pt; margin-bottom: 6px; }
  .panel p { font-size: 9.2pt; color: #55524c; margin: 0; }

  .swatches { display: grid; grid-template-columns: repeat(2, 1fr); gap: 7px 14px; }
  .swatches.three { grid-template-columns: repeat(3, 1fr); }
  .swatch { display: flex; align-items: center; gap: 9px; padding: 4px 0; }
  .swatch .chip { width: 28px; height: 28px; border-radius: 7px; border: 1px solid rgba(23,23,19,0.12); flex: 0 0 auto; }
  .swatch-meta { display: grid; grid-template-columns: auto auto; column-gap: 8px; font-size: 8.6pt; line-height: 1.35; }
  .swatch-meta strong { font-weight: 600; color: #2a2823; }
  .swatch-meta span { color: #7a766e; }
  .swatch-meta code { grid-column: 1 / -1; }
  .swatch.small .chip { width: 22px; height: 22px; border-radius: 6px; }

  table { width: 100%; border-collapse: collapse; font-size: 8.8pt; }
  th { text-align: left; font-size: 7.8pt; letter-spacing: 0.08em; text-transform: uppercase; color: #77736b; border-bottom: 1px solid #e3e1dd; padding: 5px 6px; font-weight: 600; }
  td { border-bottom: 1px solid #efede9; padding: 6px 6px; vertical-align: middle; }
  .pill { display: inline-flex; align-items: center; border: 1px solid; border-radius: 999px; padding: 2px 9px; font-size: 8pt; font-weight: 650; }

  /* Type specimens */
  .type-row { display: grid; grid-template-columns: 92px 1fr; align-items: baseline; gap: 12px; padding: 7px 0; border-bottom: 1px solid #efede9; }
  .type-row .label { font-size: 8pt; color: #77736b; text-transform: uppercase; letter-spacing: 0.08em; }
  .t-h1 { font-size: 26px; line-height: 1.2; letter-spacing: -1.1px; font-weight: 650; }
  .t-h2 { font-size: 19px; line-height: 1.3; font-weight: 650; }
  .t-h3 { font-size: 15px; line-height: 1.4; font-weight: 650; }
  .t-body { font-size: 14px; line-height: 1.55; }
  .t-table { font-size: 13px; line-height: 1.45; }
  .t-caption { font-size: 12px; line-height: 1.45; color: #726e69; }

  /* Component samples */
  .btn { display: inline-flex; align-items: center; justify-content: center; gap: 6px; height: 32px; padding: 0 14px; border-radius: 8px; font-size: 9.4pt; font-weight: 550; border: 1px solid transparent; }
  .btn.default { background: #000; color: #fff; }
  .btn.secondary { background: #fff; color: #171713; border-color: #e3e1dd; }
  .btn.ghost { background: transparent; color: #171713; }
  .btn.destructive { background: #b83232; color: #fff; }
  .btn.success { background: #1f4d3f; color: #fff; }
  .btn.caller { background: #087f68; color: #fff; border-radius: 10px; height: 38px; }
  .input-sample { display: flex; align-items: center; height: 34px; border: 1px solid #dcd9d5; border-radius: 8px; padding: 0 10px; font-size: 9.4pt; color: #9a968e; background: #fff; }
  .select-sample { position: relative; display: flex; align-items: center; justify-content: space-between; height: 34px; border: 1px solid #dcd9d5; border-radius: 8px; padding: 0 10px; font-size: 9.4pt; background: #fff; }
  .select-sample .chev { color: #8c8880; font-size: 8pt; }
  .select-panel { border: 1px solid #e3e1dd; border-radius: 10px; background: #fff; box-shadow: 0 6px 20px rgba(23,23,19,0.08); overflow: hidden; margin-top: 6px; }
  .select-panel .search { display: flex; align-items: center; gap: 6px; border-bottom: 1px solid #e3e1dd; padding: 7px 10px; font-size: 9.2pt; color: #504d47; }
  .select-panel .opt { display: flex; justify-content: space-between; padding: 6px 10px; font-size: 9.2pt; }
  .select-panel .opt.active { background: #efede9; }
  .select-panel .opt.selected { font-weight: 600; }
  .select-panel .opt.selected:after { content: "✓"; }

  .mini-card { border: 1px solid #e3e1dd; border-radius: 12px; background: #fff; padding: 12px 14px; box-shadow: 0 2px 8px rgba(23,23,19,0.04); }
  .mini-card .head { display: flex; justify-content: space-between; align-items: center; font-size: 8.4pt; color: #726e69; margin-bottom: 4px; }
  .mini-card h5 { margin: 0 0 2px; font-size: 11pt; font-weight: 650; }
  .mini-card .items { font-size: 9.4pt; font-weight: 600; margin-bottom: 6px; }
  .mini-card .meta { font-size: 8.6pt; color: #726e69; display: grid; gap: 2px; margin-bottom: 8px; }
  .mini-card .meta strong { color: #171713; }
  .mini-card .foot { border-top: 1px solid #efede9; padding-top: 6px; font-size: 8pt; color: #77736b; margin-bottom: 8px; }
  .mini-card .btn { width: 100%; }

  .chat-demo { background: #efeae2; border-radius: 12px; padding: 12px; display: flex; flex-direction: column; gap: 8px; }
  .bubble { border-radius: 10px; padding: 8px 10px; font-size: 9pt; max-width: 85%; box-shadow: 0 1px 2px rgba(23,23,19,0.06); }
  .bubble.assistant { background: #fff; }
  .bubble.caller { background: #d9fdd3; align-self: flex-end; }
  .bubble .tag { display: block; font-size: 7.4pt; color: #7d8c86; font-weight: 600; margin-bottom: 2px; }
  .bubble .time { display: block; text-align: right; font-size: 7.2pt; color: #7d8c86; }
  .composer-demo { display: flex; align-items: center; gap: 8px; background: #f0f2f5; border-radius: 12px; padding: 8px 10px; font-size: 9pt; color: #9a968e; }
  .composer-demo .circle { width: 26px; height: 26px; border-radius: 999px; background: #087f68; color: #fff; display: inline-flex; align-items: center; justify-content: center; font-size: 9pt; }

  .wire { border: 1px solid #e3e1dd; border-radius: 10px; background: #fff; overflow: hidden; border: 1px solid #e3e1dd; }
  .wire .bar { height: 8px; background: #f4f3f1; border-bottom: 1px solid #e9e7e3; }
  .wire-body { display: flex; min-height: 110px; }
  .wire .side { width: 74px; border-right: 1px solid #e9e7e3; background: #f6f5f2; padding: 8px; display: flex; flex-direction: column; gap: 6px; }
  .wire .side span { height: 6px; border-radius: 3px; background: #e3e1dd; display: block; }
  .wire .main { flex: 1; padding: 10px; display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; align-content: start; }
  .wire .tile { border: 1px solid #e3e1dd; border-radius: 6px; padding: 6px; display: flex; flex-direction: column; gap: 4px; }
  .wire .tile span { height: 5px; border-radius: 3px; background: #efede9; display: block; }
  .wire .tile span:first-child { width: 45%; background: #d9d6d0; }
  .wire .tile span:nth-child(2) { width: 80%; background: #cfccc6; height: 6px; }

  ul.checks { list-style: none; padding: 0; margin: 0; }
  ul.checks li { display: flex; gap: 8px; padding: 3px 0; font-size: 9.3pt; color: #37342f; }
  ul.checks li:before { content: "✓"; color: #168c72; font-weight: 700; }
  ul.plain { margin: 0; padding-left: 16px; }
  ul.plain li { margin-bottom: 4px; font-size: 9.4pt; color: #3c3934; }
</style>
</head>
<body>

<section class="page cover">
  <div class="cover-band">
    <div class="cover-mark"><span class="dot">+</span> Hospital AI Desk</div>
    <h1>Design System</h1>
    <div class="subtitle">Colour, typography, components and layout patterns for the 24/7 AI hospital service desk.</div>
    <div class="cover-meta">
      <div><strong>Document</strong>Design System Guide · v1.0</div>
      <div><strong>Date</strong>21 December 2026</div>
      <div><strong>Companion</strong>DESIGN-SYSTEM.md</div>
      <div><strong>Product</strong>Humblx AI Desk Management</div>
    </div>
  </div>
  <div class="cover-body">
    <div>
      <h2>Status</h2>
      <p>The application was rebuilt from zero with Fireworks Nexus from the PRD, TRD, data model and this design system. This PDF is the print companion to the Markdown guide in the repository.</p>
      <div class="cover-strip">
        <span style="background:#168c72"></span>
        <span style="background:#087f68"></span>
        <span style="background:#1f4d3f"></span>
        <span style="background:#17332c"></span>
        <span style="background:#f4f3f1"></span>
        <span style="background:#e3e1dd"></span>
        <span style="background:#0d2a26"></span>
      </div>
      <h2 style="margin-top:22px">Document purpose</h2>
      <p>Define the visual language, reusable components and responsive layouts used across the caller experience, staff workspace, runner console and administrative screens so new screens stay consistent with the built product.</p>
    </div>
    <div class="panel tint">
      <h4>Contents</h4>
      <ul class="contents">
        <li><span>1. Design principles</span><span>3</span></li>
        <li><span>2. Colour system</span><span>3</span></li>
        <li><span>3. Typography</span><span>4</span></li>
        <li><span>4. Layout, spacing and shape</span><span>4</span></li>
        <li><span>5. Component library</span><span>5</span></li>
        <li><span>6. Caller experience</span><span>6</span></li>
        <li><span>7. Motion, iconography, content</span><span>7</span></li>
        <li><span>8. Accessibility &amp; implementation</span><span>7</span></li>
      </ul>
    </div>
  </div>
</section>

<section class="page">
  <div class="eyebrow">Section 1 &amp; 2</div>
  <h2 class="page-title">Principles &amp; colour system</h2>
  <p class="page-lede">Calm, clinical confidence with warm near-white staff surfaces, restrained black primary actions, semantic colour badges and a hospital-green caller brand.</p>

  <div class="grid-2">
    <div class="panel">
      <h4>1 · Calm, clinical confidence</h4>
      <p>Quiet borders, soft shadows and one clear focal element per screen; the current request is always the loudest thing on the page.</p>
    </div>
    <div class="panel">
      <h4>2 · One clear next action</h4>
      <p>Open request, Start task, Mark resolved, Confirm and submit request, Save note — each surface leads with the real next step.</p>
    </div>
    <div class="panel">
      <h4>3 · Truthful by design</h4>
      <p>Status, coverage, owners and quantities are exactly what was recorded; missing facts read "quantity unknown" or "not routed".</p>
    </div>
    <div class="panel">
      <h4>4 · Caller warmth, staff precision</h4>
      <p>The caller gets a familiar chat with green bubbles and a floating Call; staff get dense, scannable cards, lists and boards.</p>
    </div>
  </div>

  <h3 class="section-title">Shared theme tokens (HSL channels)</h3>
  <div class="swatches">
    ${sharedTokens.slice(0, 6).map(swatch).join('')}
    ${sharedTokens.slice(6).map(swatch).join('')}
  </div>

  <h3 class="section-title">Semantic status palette</h3>
  <table>
    <thead><tr><th>Status family</th><th>Badge</th><th>Background</th><th>Text</th><th>Border</th></tr></thead>
    <tbody>${statusVariants.map(statusRow).join('')}</tbody>
  </table>
</section>

<section class="page">
  <div class="eyebrow">Section 2 continued</div>
  <h2 class="page-title">Caller and call palettes</h2>
  <p class="page-lede">The caller surface uses hospital-branded greens with a warm dot-grid canvas; the full-screen call surface uses a deep green gradient with a bright waveform.</p>

  <h3 class="section-title">Caller palette</h3>
  <div class="swatches three">${callerPalette.map(simpleSwatch).join('')}</div>

  <h3 class="section-title">Call surface palette</h3>
  <div class="swatches">${callPalette.map(simpleSwatch).join('')}</div>

  <h3 class="section-title">Desk accent</h3>
  <div class="swatches">
    ${simpleSwatch(['desk green (Open request)', '#1f4d3f'])}
    ${simpleSwatch(['desk green hover', '#17392e'])}
    ${simpleSwatch(['sidebar surface', '#f6f5f2'])}
    ${simpleSwatch(['strong border', '#c8c5bf'])}
  </div>
</section>

<section class="page">
  <div class="eyebrow">Section 3 &amp; 4</div>
  <h2 class="page-title">Typography, shape and layout</h2>

  <div class="panel">
    <div class="type-row"><span class="label">Inter · H1</span><span class="t-h1">Room cleaning and towel coordination</span></div>
    <div class="type-row"><span class="label">H2 · 19/1.3</span><span class="t-h2">Confirm request details</span></div>
    <div class="type-row"><span class="label">H3 · 15/1.4</span><span class="t-h3">Please bring two towels to my room.</span></div>
    <div class="type-row"><span class="label">Body · 14/1.55</span><span class="t-body">Describe the problem or requested help. We ask only for what is genuinely missing.</span></div>
    <div class="type-row"><span class="label">Table · 13/1.45</span><span class="t-table">Request #1165 · Room 203 · Synthetic Linen Team · Demo Linen A</span></div>
    <div class="type-row" style="border-bottom:0"><span class="label">Caption · 12/1.45</span><span class="t-caption">ASSIGNED PRIORITY · 21/12/2026, 5:44 am</span></div>
  </div>

  <div class="grid-2" style="margin-top:16px">
    <div class="panel">
      <h4>Shape &amp; elevation</h4>
      <ul class="plain">
        <li><strong>Radius:</strong> base 12 px (cards/sections), 8 px (controls), 6 px (list options), pill (badges).</li>
        <li><strong>Shadows:</strong> soft 2-level elevation; cards lift to <em>shadow-md</em> on hover.</li>
        <li><strong>Borders:</strong> 1 px warm grey <code>hsl(35 10% 88%)</code>.</li>
        <li><strong>Control heights:</strong> button 36 px, input 36–38 px, icon 36 px, caller touch 44+ px.</li>
      </ul>
    </div>
    <div class="panel">
      <h4>Spacing &amp; breakpoints</h4>
      <ul class="plain">
        <li><strong>Spacing:</strong> 4 / 8 / 12 / 16 / 24 px; page gap 24 px.</li>
        <li><strong>Mobile:</strong> ≤ 640 px — 1 column, composer pinned, sidebar as drawer.</li>
        <li><strong>Tablet:</strong> 641–1023 px — 2-column grids, compact label column.</li>
        <li><strong>Desktop:</strong> ≥ 1024 px — sidebar 255/60 px rail; requests grid 3 columns ≥ 1200 px.</li>
        <li><strong>Max widths:</strong> workspace 1600 px, caller frame 920 px, login 420 px.</li>
      </ul>
    </div>
  </div>
</section>

<section class="page">
  <div class="eyebrow">Section 5</div>
  <h2 class="page-title">Component library</h2>
  <p class="page-lede">Primitives follow shadcn conventions and are built from the shared tokens; every dropdown in the product is the searchable combobox.</p>

  <h3 class="section-title">Buttons and badges</h3>
  <div class="panel" style="display:flex; flex-direction:column; gap:10px;">
    <div style="display:flex; gap:8px; flex-wrap:wrap; align-items:center;">
      <span class="btn default">Create request</span>
      <span class="btn secondary">Filters</span>
      <span class="btn ghost">Refresh</span>
      <span class="btn destructive">Mark urgent</span>
      <span class="btn success">Open request →</span>
      <span class="btn caller">Confirm and submit request</span>
    </div>
    <div style="display:flex; gap:8px; flex-wrap:wrap; align-items:center;">
      <span class="pill" style="background:#e7f4eb;color:#1d6b3d;border-color:#c4e4ce">Completed</span>
      <span class="pill" style="background:#fff4d9;color:#805811;border-color:#f1d99c">Unassigned</span>
      <span class="pill" style="background:#eaf1ff;color:#234f9b;border-color:#cadafb">Assigned</span>
      <span class="pill" style="background:#f0edff;color:#5b4c91;border-color:#dbd5fb">On hold</span>
      <span class="pill" style="background:#fff0ed;color:#a12e20;border-color:#f1c8c1">Possible hazard</span>
      <span class="pill" style="background:#f2f4f5;color:#6b7479;border-color:#e5e9ec">Routine Priority</span>
    </div>
  </div>

  <div class="grid-2" style="margin-top:14px;">
    <div>
      <h3 class="section-title">Inputs</h3>
      <div style="display:grid; gap:8px;">
        <div class="input-sample">Search by number, request or location</div>
        <div class="input-sample">Describe the problem or requested help</div>
        <div class="select-sample"><span>Choose if known</span><span class="chev">⌃⌄</span></div>
        <div class="select-panel">
          <div class="search">⌕&nbsp; linen</div>
          <div class="opt">Linen delivery</div>
          <div class="opt active selected">Room supply delivery</div>
          <div class="opt">Plumbing repair</div>
        </div>
        <div style="font-size:8.2pt;color:#77736b;margin-top:2px">Searchable select (combobox): search, check mark, keyboard ↑↓/Enter/Esc, flips above when space is short.</div>
      </div>
    </div>
    <div>
      <h3 class="section-title">Request card</h3>
      <div class="mini-card">
        <div class="head"><span>Request #1165</span><span class="pill" style="background:#eaf1ff;color:#234f9b;border-color:#cadafb">Completed</span></div>
        <h5>Please bring 2 towels</h5>
        <div class="items">2 × Towel</div>
        <div class="meta">
          <div>⌖ Location: <strong>Room 203</strong></div>
          <div>☰ Team: <strong>Synthetic Linen Team</strong></div>
          <div>♙ Assigned to: <strong>Demo Linen A</strong></div>
        </div>
        <div class="foot">Typed request · Created 21/12/2026, 5:44 am</div>
        <span class="btn success">Open request →</span>
      </div>
    </div>
  </div>

  <h3 class="section-title">Modal, notes and notifications</h3>
  <div class="grid-3">
    <div class="panel">
      <h4>Cancel request dialog</h4>
      <p><strong>Reason (required)</strong></p>
      <div class="input-sample" style="height:44px;align-items:flex-start;padding-top:8px;"> </div>
      <div style="display:flex;gap:6px;justify-content:flex-end;margin-top:8px;"><span class="btn secondary">Cancel</span><span class="btn default">Confirm cancel</span></div>
    </div>
    <div class="panel">
      <h4>Staff note composer</h4>
      <p>Add a staff-only note</p>
      <div class="input-sample" style="height:40px;align-items:flex-start;padding-top:8px;">What does the next staff member need to know?</div>
      <div style="display:flex;gap:6px;justify-content:flex-end;margin-top:8px;"><span style="font-size:8.6pt;color:#55524c;align-self:center;">Discard note</span><span class="btn default">Save note</span></div>
    </div>
    <div class="panel">
      <h4>Notifications</h4>
      <p><strong>Notifications</strong> · 14 unread</p>
      <div style="font-size:8.4pt;color:#55524c;">Unread &nbsp;|&nbsp; All updates</div>
      <div style="border-left:2px solid #cadafb;padding-left:7px;margin-top:6px;font-size:8.4pt;"><strong>DESK REVIEW REQUIRED</strong> · New<br/>A request needs your attention.</div>
    </div>
  </div>
</section>

<section class="page">
  <div class="eyebrow">Section 6</div>
  <h2 class="page-title">Layout patterns</h2>

  <h3 class="section-title">Staff workspace shell (desktop)</h3>
  <div class="wire">
    <div class="bar"></div>
    <div class="wire-body">
      <div class="side"><span style="width:70%"></span><span></span><span></span><span style="width:80%"></span><span></span></div>
      <div class="main">
        <div class="tile"><span></span><span></span><span></span></div>
        <div class="tile"><span></span><span></span><span></span></div>
        <div class="tile"><span></span><span></span><span></span></div>
        <div class="tile"><span></span><span></span><span></span></div>
        <div class="tile"><span></span><span></span><span></span></div>
      </div>
    </div>
  </div>
  <p class="page-lede" style="margin-top:8px;">Sidebar 255 px expands / 60 px rail collapses (mobile drawer &lt; 768 px) · header 72 px with bell, identity and sign out · content up to 1600 px · cards grid 1 / 2 / 3 columns at mobile / tablet / desktop · kanban six status columns in one scrolling row.</p>

  <div class="grid-2" style="margin-top:10px;">
    <div>
      <h3 class="section-title">Caller chat (desktop &amp; mobile)</h3>
      <div class="chat-demo">
        <div class="bubble assistant"><span class="tag">Hospital desk · AI</span>Hi! How can we help?<span class="time">05:44 am</span></div>
        <div class="bubble caller"><span class="tag">You</span>Please bring 2 towels<span class="time">05:44 am</span></div>
        <div class="bubble assistant"><span class="tag">Hospital desk · AI</span>Request saved · 2 × Towel · Room 203<span class="time">05:44 am</span></div>
      </div>
      <div class="composer-demo"><span>⌕</span><span style="flex:1">Message the hospital desk…</span><span class="circle">●</span></div>
      <p class="page-lede" style="margin-top:8px;">Desktop: 920 px frame on green band (#168c72), chrome 100 px, strip 50 px, composer pinned, chat log scrolls. Mobile: full-bleed frame, chrome 76 px, strip 44 px. Bubbles: assistant white, caller #d9fdd3 on dot-grid #efeae2.</p>
    </div>
    <div>
      <h3 class="section-title">Request detail (reference structure)</h3>
      <div class="panel" style="padding:12px;">
        <div style="font-size:8pt;color:#7a766e;">← All requests</div>
        <div style="font-size:8.4pt;color:#726e69;margin-top:4px;">Request #1149 · Created 21/12/2026, 5:04 am</div>
        <div class="t-h3" style="margin-top:2px;">Enakku thanneerum thundum vendum</div>
        <div style="display:flex;gap:6px;align-items:center;margin:5px 0 8px;"><span class="pill" style="background:#e7f4eb;color:#1d6b3d;border-color:#c4e4ce">Completed</span><span style="font-size:8.4pt;color:#726e69;">Location: <strong>The room</strong></span></div>
        <div style="border-top:1px solid #e3e1dd;padding-top:6px;display:flex;gap:14px;font-size:8.8pt;"><strong>Overview</strong><span style="color:#77736b">Activity 6</span></div>
        <div style="margin-top:8px;font-size:9pt;"><strong>Assignment</strong></div>
        <div class="panel" style="margin-top:4px;padding:9px 10px;font-size:8.4pt;">
          <div style="display:grid;grid-template-columns:85px 1fr;gap:3px 8px;">
            <span style="color:#77736b">Service:</span><span>Room supply delivery</span>
            <span style="color:#77736b">Items:</span><span>2 × Drinking water bottle</span>
            <span style="color:#77736b">Team:</span><span>Synthetic Housekeeping Team</span>
            <span style="color:#77736b">Assigned person:</span><span>Demo Housekeeping B</span>
          </div>
        </div>
        <div style="margin-top:8px;font-size:8.4pt;color:#55524c;">Media &amp; context card · Timing &amp; policy accordion · Staff notes with Add note composer</div>
      </div>
    </div>
  </div>
</section>

<section class="page">
  <div class="eyebrow">Sections 7 &amp; 8</div>
  <h2 class="page-title">Motion, content, accessibility and implementation</h2>

  <div class="grid-2">
    <div class="panel">
      <h4>Motion &amp; interaction</h4>
      <ul class="plain">
        <li>150 ms ease for colour/shadow transitions; 120 ms ease-out for popovers (fade + 3 px rise).</li>
        <li>Cards lift to shadow-md on hover; active options highlight with the accent fill.</li>
        <li>Only two looping animations: call waveform and typing-dot pulse.</li>
        <li><code>prefers-reduced-motion</code> is respected.</li>
      </ul>
      <h4 style="margin-top:12px">Iconography</h4>
      <ul class="plain">
        <li>Lucide icons, stroke 2, 14–18 px inline, 22–24 px for titles and empty states.</li>
        <li>Decorative icons hidden from assistive tech; icon-only controls carry aria-label.</li>
      </ul>
    </div>
    <div class="panel">
      <h4>Content style</h4>
      <ul class="plain">
        <li>Plain, calm sentences in sentence case; instructions lead with a verb.</li>
        <li>Honest states: "not routed", "no accountable owner", "quantity unknown", "No results found."</li>
        <li>Approved caller copy in 24 languages; canonical numbers and room codes are never translated.</li>
        <li>Item names fall back through approved suffixes ("Drinking water bottle" → "Water bottle").</li>
      </ul>
    </div>
  </div>

  <h3 class="section-title">Accessibility checklist</h3>
  <ul class="checks">
    <li>Native buttons/inputs with explicit labels and ARIA roles; combobox/listbox/option roles on the searchable select.</li>
    <li>Dialogs: role=dialog, aria-modal, focus trap, Escape close, focus restored to the opener.</li>
    <li>Visible focus rings on every interactive control; colour never the only status signal.</li>
    <li>Touch targets 36–44 px; body text 14 px at 1.55 line height; zero horizontal overflow at 390, 768 and 1440 px.</li>
  </ul>

  <h3 class="section-title">Implementation notes</h3>
  <div class="grid-2">
    <div class="panel">
      <h4>Tokens &amp; Tailwind</h4>
      <p>HSL channel triplets live in <code>frontend/src/styles.css</code> (<code>:root</code>) and are mapped in <code>frontend/tailwind.config.js</code> to semantic utilities (<code>border</code>, <code>input</code>, <code>ring</code>, <code>background</code>, <code>primary</code>, <code>secondary</code>, <code>muted</code>, <code>accent</code>, <code>card</code>, <code>caller.*</code>, <code>call.*</code>), plus font sizes and shadows.</p>
    </div>
    <div class="panel">
      <h4>Components</h4>
      <p>Primitives live in <code>frontend/src/components/ui</code> (<code>Button</code>, <code>Badge</code>, <code>Card</code>, <code>Modal</code>, <code>Input</code>, <code>Textarea</code>, <code>Select</code>/<code>SearchSelect</code>). Regression checks: <code>visual-check.mjs</code>, <code>interaction-check.mjs</code>, <code>language-check.mjs</code>.</p>
    </div>
  </div>
</section>

</body>
</html>`;

const browser = await chromium.launch({ headless: true });
const page = await browser.newPage();
await page.setContent(html, { waitUntil: 'load' });
await page.pdf({
  path: outPath,
  format: 'A4',
  printBackground: true,
  displayHeaderFooter: true,
  headerTemplate: '<div></div>',
  footerTemplate:
    '<div style="width:100%;font-size:7pt;font-family:Segoe UI,Arial,sans-serif;color:#8a867e;padding:0 40px;display:flex;justify-content:space-between;"><span>Hospital AI Desk · Design System v1.0 · 21 December 2026</span><span>Page <span class="pageNumber"></span></span></div>',
  margin: { top: '0mm', bottom: '14mm', left: '0mm', right: '0mm' }
});
await browser.close();
console.log('wrote', outPath, fs.statSync(outPath).size, 'bytes');
