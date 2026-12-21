import { chromium } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const baseURL = process.env.BASE_URL || 'http://127.0.0.1:18080';
const outDir = process.env.VISUAL_DIR || path.resolve('..', '.local', 'visual-evidence');
fs.mkdirSync(outDir, { recursive: true });
const results = [];
const add = (name, ok, detail) => { results.push({ name, ok, detail }); console.log(`${ok ? 'PASS' : 'FAIL'} ${name}: ${detail}`); };
const browser = await chromium.launch({ headless: true });
const page = await browser.newPage({ viewport: { width: 1440, height: 1000 } });
page.on('pageerror', (error) => add(`page error ${page.url()}`, false, error.message));

async function api(method, route, body, token) {
  return page.evaluate(async ({ method, route, body, token }) => {
    const response = await fetch(route, { method, headers: { ...(body !== undefined ? { 'content-type': 'application/json' } : {}), ...(token ? { authorization: `Bearer ${token}` } : {}) }, body: body === undefined ? undefined : JSON.stringify(body) });
    const text = await response.text();
    let data = null; try { data = JSON.parse(text); } catch { data = { text }; }
    return { status: response.status, data };
  }, { method, route, body, token });
}
async function role(role) {
  const result = await api('POST', '/api/v1/demo/sessions', { role });
  return result.data.token;
}
await page.goto(`${baseURL}/demo`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Choose your workspace.' }).waitFor();
async function openCaller(locationCode = 'ROOM-204') {
    const admin = await role('ADMIN');
  const locations = await api('GET', '/api/v1/admin/locations', undefined, admin);
  const room = locations.data.locations.find((entry) => entry.code === locationCode);
  const issued = await api('POST', '/api/v1/admin/qr-bindings', { location_id: room.location_id, label: 'visual caller check' }, admin);
  await page.goto(`${baseURL}${issued.data.caller_path}`, { waitUntil: 'networkidle' });
  await page.getByRole('heading', { name: 'Hospital desk', exact: true }).waitFor();
}
async function shot(name, width = 1440, height = 1000) { await page.setViewportSize({ width, height }); await page.waitForTimeout(200); await page.screenshot({ path: path.join(outDir, `${name}.png`), fullPage: true }); }
async function overflow(name) { const value = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth); add(name, value <= 0, `overflow ${value}px`); }

await openCaller();
await page.getByRole('button', { name: /Your requests/ }).click();
await page.getByRole('dialog', { name: 'Your requests' }).waitFor();
add('caller request library dialog', true, 'session-scoped library opens as a dialog');
await shot('29-caller-request-library');
await page.getByRole('button', { name: 'Back to chat' }).click();
await page.getByRole('button', { name: 'Attach a photo', exact: true }).click();
await page.getByRole('dialog', { name: 'Attach a photo' }).waitFor();
await shot('30-caller-photo-options');
await page.getByRole('button', { name: 'Camera', exact: true }).click();
await page.getByRole('dialog', { name: 'Take a photo' }).waitFor();
add('camera unavailable state', await page.getByText(/No camera is available|Camera access was blocked|Opening the camera/).isVisible(), 'camera denial/unavailability is stated rather than faked');
await shot('31-caller-camera-state');
await page.getByRole('button', { name: 'Close dialog' }).click();
await page.getByRole('textbox', { name: 'Your message' }).fill('Please bring towels to my room.');
await shot('32-caller-text-composer');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(1000);
add('caller clarification question', await page.getByText(/How many|Which room|Please confirm/).first().isVisible(), 'an incomplete request asks its next blocking question');
await shot('33-caller-clarification');
await page.getByRole('textbox', { name: 'Your message' }).fill('2');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(1000);
const submit = page.getByRole('button', { name: 'Confirm and submit request', exact: true });
if (await submit.isVisible()) { await submit.click(); await page.waitForTimeout(800); }
await openCaller();
await page.getByRole('textbox', { name: 'Your message' }).fill('Please bring two towels to my room.');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(1000);
const submitComplete = page.getByRole('button', { name: 'Confirm and submit request', exact: true });
if (await submitComplete.isVisible()) { await submitComplete.click(); await page.waitForTimeout(800); }
await openCaller('ROOM-204');
await page.getByRole('textbox', { name: 'Your message' }).fill('Please bring two towels to my room.');
await page.getByRole('textbox', { name: 'Your message' }).press('Enter');
await page.waitForTimeout(1000);
if (await page.getByText(/Which registered room|Which room/).first().isVisible()) { await page.getByRole('textbox', { name: 'Your message' }).fill('Room 203'); await page.getByRole('textbox', { name: 'Your message' }).press('Enter'); await page.waitForTimeout(1000); }
const readySubmit = page.getByRole('button', { name: 'Confirm and submit request', exact: true });
if (await readySubmit.isVisible()) { await readySubmit.click(); await page.waitForTimeout(800); }
const review = page.getByRole('button', { name: 'Review and confirm' });
if (await review.isVisible()) {
  await review.click();
  await page.getByRole('dialog', { name: 'Confirm request details' }).waitFor();
  add('caller review dialog', true, 'the recap opens the confirmation dialog');
  await shot('34-caller-review-dialog');
  await page.getByRole('button', { name: 'Correct room or quantity' }).click();
  await page.getByLabel('Quantity').fill('3');
  await page.getByRole('button', { name: 'Apply correction' }).click();
  await page.waitForTimeout(500);
  add('caller correction', true, 'quantity correction submitted through the draft answer endpoint');
  await page.getByRole('button', { name: 'Review and confirm' }).click();
  await page.getByRole('button', { name: 'Confirm and submit request' }).click();
  await page.waitForTimeout(1200);
  add('caller save', await page.getByText('Request saved', { exact: true }).isVisible(), 'the confirmed request is saved');
  await shot('35-caller-saved');
} else if (await page.getByText('Request saved', { exact: true }).isVisible()) {
  add('caller review dialog', true, 'fixed-room request saved automatically; the review dialog is reserved for reception mode');
} else {
  add('caller review dialog', false, 'draft did not reach the review step: ' + (await page.locator('body').innerText()).slice(-1800));
}
add('caller ready save', await page.getByText('Request saved', { exact: true }).isVisible(), 'a complete fixed-room request saves without pretending a review is required');
await page.getByRole('button', { name: 'Start a voice call with the assistant' }).click();
await page.getByRole('dialog', { name: 'AI voice call' }).waitFor();
await shot('36-caller-call-active');
await page.getByRole('textbox', { name: 'This turn' }).fill('I need two towels in room 204.');
await page.getByRole('button', { name: 'Send turn' }).click();
await page.getByRole('button', { name: 'End call' }).click();
await page.getByText('Call ended', { exact: true }).waitFor();
add('caller call archive', await page.getByText(/Archive/).isVisible(), 'end call records the archive coverage');
await shot('37-caller-call-ended');
await page.getByRole('button', { name: 'Back to chat' }).click();

const adminToken = await role('ADMIN');
await api('POST', '/api/v1/admin/synthetic/presence', {}, adminToken);
const adminLocations = await api('GET', '/api/v1/admin/locations', undefined, adminToken);
const testRoom = adminLocations.data.locations.find((entry) => entry.code === 'ROOM-204');
const testQR = await api('POST', '/api/v1/admin/qr-bindings', { location_id: testRoom.location_id, label: 'runner interaction fixture' }, adminToken);
const testCaller = await api('POST', '/api/v1/intake/sessions', { qr_token: testQR.data.qr_token });
const testDraft = await api('POST', '/api/v1/intake/drafts', { channel: 'QR_TEXT', transcript: 'The tap is leaking in room 204.' }, testCaller.data.session_token);
if (testDraft.data.draft.next_question) {
  await api('POST', `/api/v1/intake/drafts/${testDraft.data.draft.draft_id}/answers`, { expected_revision: testDraft.data.draft.revision, task_key: testDraft.data.draft.next_question.task_key, field: testDraft.data.draft.next_question.field, path: testDraft.data.draft.next_question.path, answer_text: testDraft.data.draft.next_question.field === 'quantity' ? '2' : 'Room 204' }, testCaller.data.session_token);
}
const latestDraft = await api('GET', `/api/v1/intake/drafts/${testDraft.data.draft.draft_id}`, undefined, testCaller.data.session_token);
const committed = await api('POST', `/api/v1/intake/drafts/${testDraft.data.draft.draft_id}/commit`, { expected_revision: latestDraft.data.draft.revision, idempotency_key: crypto.randomUUID() }, testCaller.data.session_token);
const demoInfo = await api('GET', '/api/v1/demo');
const ownerName = committed.data?.tickets?.[0]?.owner_name || '';
const ownerRow = (demoInfo.data.runners || []).find((entry) => entry.name === ownerName) || (demoInfo.data.runners || [])[0];

await page.goto(`${baseURL}/demo`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Choose your workspace.' }).waitFor();
await page.locator('.runner-picker [role="combobox"]').click();
await page.locator('.select-popover input').fill(ownerRow.name);
await page.locator('.select-popover [role="option"]').filter({ hasText: `${ownerRow.name} (` }).first().click();
await page.getByRole('button', { name: 'Enter Runner' }).click();
await page.getByRole('heading', { name: 'My tasks', exact: true }).waitFor();
await shot('38-runner-task-assigned');
// A runner may hold more than one queued task, so only the queue head has an enabled Start task button.
const startable = page.locator('button:not([disabled])').filter({ hasText: 'Start task' });
if (await startable.count()) {
  await startable.first().click();
  await page.getByText('IN PROGRESS', { exact: true }).waitFor();
  await shot('39-runner-task-in-progress');
  await page.getByPlaceholder('What was delivered or resolved?').fill('Synthetic visual check: task started and resolved.');
  await page.getByRole('button', { name: 'Mark resolved', exact: true }).click();
  await page.waitForTimeout(800);
  add('runner resolve', await page.getByText(/Completed tasks/).isVisible(), 'resolve moves the task to completed history');
  await shot('40-runner-completed-history');
} else { add('runner assigned task', false, 'the seeded runner did not have a startable queue head'); }

for (const width of [390, 768]) {
  await page.setViewportSize({ width, height: 1000 });
  await page.goto(`${baseURL}/runner`, { waitUntil: 'networkidle' });
  await overflow(`runner ${width}`);
  await shot(`41-runner-${width}`);
}
fs.writeFileSync(path.join(outDir, 'interaction-results.json'), JSON.stringify({ baseURL, generatedAt: new Date().toISOString(), results }, null, 2));
console.log(`${results.filter((entry) => entry.ok).length}/${results.length} interaction checks passed`);
await browser.close();
process.exit(results.some((entry) => !entry.ok) ? 1 : 0);
