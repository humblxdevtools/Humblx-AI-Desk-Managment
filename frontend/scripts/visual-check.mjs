import { chromium } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

const baseURL = process.env.BASE_URL || 'http://127.0.0.1:18080';
const outDir = process.env.VISUAL_DIR || path.resolve('..', '.local', 'visual-evidence');
fs.mkdirSync(outDir, { recursive: true });
const results = [];
const add = (name, ok, detail) => {
  results.push({ name, ok, detail });
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}: ${detail}`);
};

const browser = await chromium.launch({ headless: true });
const context = await browser.newContext({ viewport: { width: 1440, height: 1000 } });
const page = await context.newPage();
page.on('pageerror', (error) => add(`page error ${page.url()}`, false, error.message));

async function signIn(role) {
  await page.goto(`${baseURL}/demo`, { waitUntil: 'networkidle' });
  await page.getByRole('heading', { name: 'Choose your workspace.' }).waitFor();
  await page.getByRole('button', { name: `Enter ${role}` }).click();
  await page.waitForURL(role === 'RUNNER' ? /\/runner/ : role === 'ADMIN' ? /\/admin/ : /\/operator\/tickets/);
}
async function shot(name, width = 1440, height = 1000) {
  await page.setViewportSize({ width, height });
  await page.waitForTimeout(250);
  await page.screenshot({ path: path.join(outDir, `${name}.png`), fullPage: true });
}
async function overflow(name) {
  const value = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
  add(name, value <= 0, `horizontal overflow delta ${value}px`);
}

await page.goto(`${baseURL}/demo`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Choose your workspace.' }).waitFor();
add('workspace selector', (await page.locator('.role-card').count()) === 4, 'four role cards with an actual runner identity selector');
await shot('01-workspace-selector-desktop');
await shot('01-workspace-selector-mobile', 390, 844);
await overflow('workspace selector mobile');

await page.goto(`${baseURL}/login`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Welcome back' }).waitFor();
await shot('02-staff-sign-in-desktop');
await page.getByRole('textbox', { name: 'Password' }).fill('not-a-real-password');
await page.getByRole('button', { name: 'Show password' }).click();
add('password visibility', await page.getByRole('textbox', { name: 'Password' }).getAttribute('type') === 'text', 'the password toggle changes the field type');
await shot('03-password-visible');

await signIn('OPERATOR');
await page.locator('.request-card').first().waitFor();
add('requests cards', await page.locator('.request-card').count() > 0, 'request cards loaded');
await shot('04-requests-cards-desktop');
await page.getByRole('button', { name: 'List', exact: true }).click();
await page.locator('.data-table').waitFor();
await shot('05-requests-list-desktop');
await page.getByRole('button', { name: 'Kanban', exact: true }).click();
await page.locator('.board').waitFor();
await shot('06-requests-kanban-desktop');
await page.getByRole('button', { name: /Filters/ }).click();
await page.getByLabel('Department').waitFor();
await shot('07-advanced-filters-desktop');

await page.goto(`${baseURL}/operator/tickets?view=cards`, { waitUntil: 'networkidle' });
await page.locator('.request-card').first().waitFor();
await page.locator('.request-card').first().getByRole('button', { name: 'Open request' }).click();
await page.getByRole('tab', { name: 'Overview' }).waitFor();
await shot('08-request-detail-desktop');
await page.getByRole('tab', { name: /Activity/ }).click();
await shot('09-request-activity-desktop');
await page.getByRole('button', { name: 'Collapse navigation' }).click();
await page.waitForTimeout(150);
add('sidebar collapses', (await page.locator('aside').boundingBox()).width <= 65, 'the navigation becomes a compact icon rail');
await shot('10-sidebar-collapsed-desktop');
await page.getByRole('button', { name: 'Expand navigation' }).click();

await page.goto(`${baseURL}/operator/dashboard`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Operations dashboard' }).waitFor();
await shot('11-dashboard-desktop');
await page.getByRole('button', { name: /Updates/ }).click();
await page.getByRole('dialog', { name: 'Notifications' }).waitFor();
await page.getByRole('button', { name: 'All updates' }).click();
await shot('12-notifications-all-desktop');
await page.getByRole('button', { name: 'Unread', exact: true }).click();
await shot('13-notifications-unread-desktop');
await page.getByRole('button', { name: 'Close notifications' }).click();

await signIn('ADMIN');
await page.getByRole('heading', { name: 'Workspace settings' }).waitFor();
await page.locator('.registry-card').first().waitFor();
await shot('14-admin-locations-desktop');
await page.getByRole('button', { name: 'Add location', exact: true }).click();
await page.getByRole('dialog', { name: 'Add hospital location' }).waitFor();
await shot('15-add-location-dialog-desktop');
await page.getByRole('button', { name: 'Close dialog' }).click();
await page.getByRole('button', { name: 'Service catalog', exact: true }).click();
await page.getByRole('button', { name: 'Add service', exact: true }).waitFor();
await shot('16-service-catalog-desktop');
await page.getByRole('button', { name: 'Add service', exact: true }).click();
await page.getByRole('dialog', { name: 'Add service' }).waitFor();
await shot('17-add-service-dialog-desktop');
await page.getByRole('button', { name: 'Close dialog' }).click();
await page.getByRole('button', { name: 'Staff assignment', exact: true }).click();
await page.getByRole('heading', { name: 'Assignment readiness' }).waitFor();
await shot('18-staff-assignment-desktop');
await page.getByRole('button', { name: 'Add team', exact: true }).click();
await page.getByRole('dialog', { name: 'Add hospital team' }).waitFor();
await shot('19-add-team-dialog-desktop');
await page.getByRole('button', { name: 'Close dialog' }).click();
await page.locator('tbody tr').first().getByRole('button', { name: 'Edit', exact: true }).click();
await page.getByRole('dialog', { name: /Assignment profile/ }).waitFor();
await shot('20-assignment-profile-dialog-desktop');
await page.getByRole('button', { name: 'Close dialog' }).click();

await signIn('RUNNER');
await page.getByRole('heading', { name: 'My tasks', exact: true }).waitFor();
await shot('21-runner-work-queue-desktop');

await page.goto(`${baseURL}/manual`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Manual request intake' }).waitFor();
await shot('22-manual-intake-desktop');

await page.goto(`${baseURL}/demo/voice-lab`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Voice lab' }).waitFor();
await shot('23-voice-lab-desktop');
await page.goto(`${baseURL}/this-route-does-not-exist`, { waitUntil: 'networkidle' });
await page.getByRole('heading', { name: 'Unknown surface' }).waitFor();
await shot('24-not-found-desktop');

for (const width of [390, 768]) {
  await page.setViewportSize({ width, height: 1000 });
  await page.goto(`${baseURL}/operator/tickets`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(300);
  await shot(`25-requests-${width}`, width, 1000);
  await overflow(`requests ${width}`);
  await page.goto(`${baseURL}/operator/dashboard`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(300);
  await shot(`26-dashboard-${width}`, width, 1000);
  await overflow(`dashboard ${width}`);
  await page.goto(`${baseURL}/admin`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(300);
  await shot(`27-admin-${width}`, width, 1000);
  await overflow(`admin ${width}`);
  await page.goto(`${baseURL}/runner`, { waitUntil: 'networkidle' });
  await page.waitForTimeout(300);
  await shot(`28-runner-${width}`, width, 1000);
  await overflow(`runner ${width}`);
}

fs.writeFileSync(path.join(outDir, 'visual-results.json'), JSON.stringify({ baseURL, generatedAt: new Date().toISOString(), results }, null, 2));
console.log(`screenshots: ${outDir}`);
console.log(`${results.filter((entry) => entry.ok).length}/${results.length} checks passed`);
await browser.close();
process.exit(results.some((entry) => !entry.ok) ? 1 : 0);
