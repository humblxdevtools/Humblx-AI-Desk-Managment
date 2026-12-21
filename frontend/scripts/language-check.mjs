// Browser probe: caller interface language, automatic detection and multilingual request saving.
// Runs against the live local service with real Sarvam calls (one short extraction per request).
import { chromium } from '@playwright/test';

const baseURL = process.env.BASE_URL || 'http://127.0.0.1:18080';
const results = [];
const add = (name, ok, detail) => {
  results.push({ name, ok });
  console.log(`${ok ? 'PASS' : 'FAIL'} ${name}: ${detail}`);
};

async function api(method, route, body, token) {
  const response = await fetch(baseURL + route, {
    method,
    headers: {
      ...(body !== undefined ? { 'content-type': 'application/json' } : {}),
      ...(token ? { authorization: `Bearer ${token}` } : {})
    },
    body: body === undefined ? undefined : JSON.stringify(body)
  });
  const text = await response.text();
  let data = null;
  try {
    data = JSON.parse(text);
  } catch {
    data = { text };
  }
  return { status: response.status, data };
}

const admin = await api('POST', '/api/v1/demo/sessions', { role: 'ADMIN' });
const adminToken = admin.data.token;
async function freshCallerPath(locationCode = 'ROOM-203') {
  const locations = await api('GET', '/api/v1/admin/locations', undefined, adminToken);
  const room = locations.data.locations.find((entry) => entry.code === locationCode);
  const qr = await api('POST', '/api/v1/admin/qr-bindings', { location_id: room.location_id, label: 'language browser probe' }, adminToken);
  return qr.data.caller_path;
}

const browser = await chromium.launch({ headless: true });

async function openCaller(width, height) {
  const context = await browser.newContext({ viewport: { width, height } });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (error) => errors.push(error.message));
  await page.goto(baseURL + (await freshCallerPath()), { waitUntil: 'networkidle' });
  await page.locator('h1.caller-title').waitFor({ timeout: 15000 });
  return { context, page, errors };
}

async function sendText(page, text) {
  const input = page.locator('.composer-input');
  await input.fill(text);
  await input.press('Enter');
}

// ---- explicit selector: Hindi ------------------------------------------------
{
  const { context, page, errors } = await openCaller(412, 915);
  const englishTitle = (await page.locator('h1.caller-title').innerText()).trim();
  // The caller language dropdown is the searchable shadcn combobox: open, search "Hindi", choose it.
  await page.locator('.caller-lang').click();
  await page.locator('.select-popover input').fill('Hindi');
  await page.getByRole('option', { name: 'Hindi', exact: true }).click();
  await page.waitForFunction(() => document.querySelector('h1.caller-title')?.textContent !== 'Hospital desk', null, { timeout: 8000 });
  const hindiTitle = (await page.locator('h1.caller-title').innerText()).trim();
  add('Hindi selector translates the caller header', hindiTitle !== englishTitle && hindiTitle !== 'Hospital desk', `"${englishTitle}" -> "${hindiTitle}"`);

  await sendText(page, 'मुझे पीने के पानी की दो बोतलें चाहिए।');
  await page.locator('.receipt-card').waitFor({ timeout: 25000 });
  const receiptText = (await page.locator('.receipt-card').innerText()).replace(/\s+/g, ' ').trim();
  const receiptTitle = (await page.locator('.receipt-title').innerText()).trim();
  add('Hindi request saves with localized receipt', receiptTitle !== 'Request saved' && /#\d+/.test(receiptText), `title="${receiptTitle}" card="${receiptText.slice(0, 140)}"`);
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  add('Hindi caller page fits 412px', overflow <= 0, `overflow delta ${overflow}px`);
  add('no page errors (Hindi)', errors.length === 0, errors.join('; ') || 'clean');
  await context.close();
}

// ---- Automatic: Tamil is detected from the script and switches the interface ----
{
  const { context, page, errors } = await openCaller(390, 844);
  await sendText(page, 'எனக்கு இரண்டு தண்ணீர் பாட்டில் வேண்டும்');
  await page.locator('.receipt-card').waitFor({ timeout: 25000 });
  const optionText = (await page.locator('.caller-lang').innerText()).trim();
  const receiptTitle = (await page.locator('.receipt-title').innerText()).trim();
  add('Tamil is detected on Automatic', optionText.includes('Tamil'), `option="${optionText}"`);
  add('Tamil request saves with Tamil receipt', receiptTitle !== 'Request saved' && receiptTitle.length > 0, `title="${receiptTitle}"`);
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
  add('Tamil caller page fits 390px', overflow <= 0, `overflow delta ${overflow}px`);
  add('no page errors (Tamil)', errors.length === 0, errors.join('; ') || 'clean');
  await context.close();
}

// ---- Automatic: Latin-script Hinglish is recognised as Hinglish -----------------
{
  const { context, page, errors } = await openCaller(390, 844);
  await sendText(page, 'mujhe do paani ki bottle chahiye');
  await page.locator('.receipt-card').waitFor({ timeout: 25000 });
  const optionText = (await page.locator('.caller-lang').innerText()).trim();
  add('Hinglish is detected on Automatic', optionText.includes('Hinglish'), `option="${optionText}"`);
  add('no page errors (Hinglish)', errors.length === 0, errors.join('; ') || 'clean');
  await context.close();
}

await browser.close();
const failed = results.filter((entry) => !entry.ok).length;
console.log(`\nlanguage probe: ${results.length - failed}/${results.length} passed`);
process.exit(failed > 0 ? 1 : 0);
