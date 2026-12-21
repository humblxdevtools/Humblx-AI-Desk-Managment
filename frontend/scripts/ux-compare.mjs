import { chromium } from '@playwright/test';
import path from 'node:path';
import fs from 'node:fs';

const baseURL = process.env.BASE_URL || 'http://127.0.0.1:18080';
const outDir = path.resolve('..', '.local', 'ux-compare');
fs.mkdirSync(outDir, { recursive: true });

const browser = await chromium.launch({ headless: true });

async function api(route, method = 'GET', body, token) {
  const response = await fetch(baseURL + route, {
    method,
    headers: { ...(body ? { 'content-type': 'application/json' } : {}), ...(token ? { authorization: `Bearer ${token}` } : {}) },
    body: body ? JSON.stringify(body) : undefined
  });
  const text = await response.text();
  try { return { status: response.status, data: JSON.parse(text) }; } catch { return { status: response.status, data: { text } }; }
}

const admin = (await api('/api/v1/demo/sessions', 'POST', { role: 'ADMIN' })).data.token;
await api('/api/v1/admin/synthetic/presence', 'POST', {}, admin);
const locations = (await api('/api/v1/admin/locations', 'GET', undefined, admin)).data.locations;
const room204 = locations.find((l) => l.code === 'ROOM-204');
const qr = (await api('/api/v1/admin/qr-bindings', 'POST', { location_id: room204.location_id, label: 'ux pass' }, admin)).data;

// ---- caller captures -------------------------------------------------------------------------
const context = await browser.newContext({ viewport: { width: 390, height: 874 }, deviceScaleFactor: 1 });
const page = await context.newPage();
await page.goto(baseURL + qr.caller_path, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Hospital desk', exact: true }).waitFor();
await page.waitForTimeout(500);

async function shot(name, width, height) {
  await page.setViewportSize({ width, height });
  await page.waitForTimeout(300);
  await page.screenshot({ path: path.join(outDir, name + '.png') });
}

await shot('caller-390-empty', 390, 874);
await page.getByRole('textbox', { name: 'Your message' }).fill('Please bring two towels to my room.');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(900);
await shot('caller-390-saved', 390, 874);
await shot('caller-1440-saved', 1440, 1024);
await page.getByRole('textbox', { name: 'Your message' }).fill('Please bring towels to my room.');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(900);
await shot('caller-390-question', 390, 874);
await shot('caller-1440-question', 1440, 1024);

// ---- staff captures -------------------------------------------------------------------------
const staff = await browser.newContext({ viewport: { width: 1440, height: 1000 } });
const sp = await staff.newPage();

async function staffShot(pathname, name, width = 1440, height = 1000) {
  await sp.setViewportSize({ width, height });
  await sp.goto(baseURL + pathname, { waitUntil: 'networkidle' });
  await sp.waitForTimeout(700);
  await sp.screenshot({ path: path.join(outDir, name + '.png') });
}

await sp.goto(baseURL + '/demo', { waitUntil: 'networkidle' });
await sp.getByRole('heading', { name: 'Choose your workspace.' }).waitFor();
await sp.waitForTimeout(400);
await sp.screenshot({ path: path.join(outDir, 'entry-1440.png') });
await sp.setViewportSize({ width: 390, height: 844 });
await sp.waitForTimeout(300);
await sp.screenshot({ path: path.join(outDir, 'entry-390.png') });

await sp.goto(baseURL + '/login', { waitUntil: 'networkidle' });
await sp.getByRole('heading', { name: 'Welcome back' }).waitFor();
await sp.setViewportSize({ width: 1440, height: 900 });
await sp.waitForTimeout(300);
await sp.screenshot({ path: path.join(outDir, 'login-1440.png') });

await sp.goto(baseURL + '/demo', { waitUntil: 'networkidle' });
await sp.getByRole('button', { name: 'Enter Operator' }).click();
await sp.waitForURL(/operator\/tickets/);
await sp.waitForTimeout(800);
await sp.setViewportSize({ width: 1440, height: 1000 });
await sp.waitForTimeout(200);
await sp.screenshot({ path: path.join(outDir, 'staff-1440-requests.png') });
await sp.setViewportSize({ width: 390, height: 844 });
await sp.waitForTimeout(300);
await sp.screenshot({ path: path.join(outDir, 'staff-390-requests.png') });

await staffShot('/operator/dashboard', 'dashboard-1440');
await staffShot('/operator/dashboard', 'dashboard-390', 390, 900);

// ticket detail
await sp.setViewportSize({ width: 1440, height: 1000 });
await sp.goto(baseURL + '/operator/tickets?view=cards', { waitUntil: 'networkidle' });
await sp.locator('.request-card').first().waitFor();
await sp.locator('.request-card').first().getByRole('button', { name: 'Open request' }).click();
await sp.getByRole('tab', { name: 'Overview' }).waitFor();
await sp.waitForTimeout(600);
await sp.screenshot({ path: path.join(outDir, 'ticket-1440.png') });
await sp.setViewportSize({ width: 390, height: 844 });
await sp.waitForTimeout(300);
await sp.screenshot({ path: path.join(outDir, 'ticket-390.png') });

await staffShot('/manual', 'manual-1440');
await staffShot('/manual', 'manual-390', 390, 900);

// admin
const adminCtx = await browser.newContext({ viewport: { width: 1440, height: 1000 } });
const ap = await adminCtx.newPage();
await ap.goto(baseURL + '/demo', { waitUntil: 'networkidle' });
await ap.getByRole('button', { name: 'Enter Admin' }).click();
await ap.waitForURL(/\/admin/);
await ap.waitForTimeout(900);
await ap.screenshot({ path: path.join(outDir, 'admin-locations-1440.png') });
for (const [label, name] of [['Staff assignment', 'admin-staff'], ['Response policies', 'admin-response'], ['Recording policy', 'admin-recording'], ['Caller sessions', 'admin-caller']]) {
  await ap.getByRole('button', { name: label, exact: true }).click();
  await ap.waitForTimeout(500);
  await ap.screenshot({ path: path.join(outDir, `${name}-1440.png`) });
}
await ap.getByRole('button', { name: 'Locations & services', exact: true }).click();
await ap.getByRole('button', { name: 'Service catalog', exact: true }).click();
await ap.waitForTimeout(500);
await ap.screenshot({ path: path.join(outDir, 'admin-catalog-1440.png') });

// runner with a fresh assigned task
const draft = await api('/api/v1/intake/sessions', 'POST', { qr_token: qr.qr_token });
const created = await api('/api/v1/intake/drafts', 'POST', { channel: 'QR_TEXT', transcript: 'Please bring two towels to room 204.' }, draft.data.session_token);
let assignedOwner = '';
if (created.data.draft?.commit_allowed) {
  const committed = await api(`/api/v1/intake/drafts/${created.data.draft.draft_id}/commit`, 'POST', { expected_revision: created.data.draft.revision, idempotency_key: crypto.randomUUID() }, draft.data.session_token);
  assignedOwner = committed.data?.tickets?.[0]?.owner_name || '';
}
const demo = (await api('/api/v1/demo')).data;
const ownerRow = (demo.runners || []).find((entry) => entry.name === assignedOwner) || (demo.runners || [])[0];
const runnerCtx = await browser.newContext({ viewport: { width: 1440, height: 1000 } });
const rp = await runnerCtx.newPage();
await rp.goto(baseURL + '/demo', { waitUntil: 'networkidle' });
await rp.locator('.runner-picker [role="combobox"]').click();
await rp.locator('.select-popover input').fill(ownerRow.name);
await rp.locator('.select-popover [role="option"]').filter({ hasText: `${ownerRow.name} (` }).first().click();
await rp.getByRole('button', { name: 'Enter Runner' }).click();
await rp.waitForURL(/\/runner/);
await rp.waitForTimeout(900);
await rp.screenshot({ path: path.join(outDir, 'runner-1440.png') });
await rp.setViewportSize({ width: 390, height: 844 });
await rp.waitForTimeout(300);
await rp.screenshot({ path: path.join(outDir, 'runner-390.png') });

await browser.close();
console.log('saved to', outDir);
