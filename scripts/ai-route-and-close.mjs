// Demo maintenance: AI-route every open request through the configured Sarvam model and close each open task
// one by one through the runner workflow (Start, then Resolve, in queue order).
//
// For every open ticket the script calls POST /api/v1/assignment/tickets/{ref}/ai-route, which asks the chat
// model to re-read the ticket's original words, adds or completes any missing catalog task category, and routes
// every task without an owner through the normal team/skill/zone/duty/presence policy. Then each runner works
// their queue head-first and resolves the task with a closure note. Demo mode only: sessions come from
// /api/v1/demo/sessions.
//
// Usage: node scripts/ai-route-and-close.mjs [--base http://127.0.0.1:18080] [--skip-ai] [--dry-run]
const args = process.argv.slice(2);
function arg(name, fallback) {
  const index = args.indexOf(name);
  return index >= 0 && args[index + 1] ? args[index + 1] : fallback;
}
const base = arg('--base', 'http://127.0.0.1:18080');
const skipAI = args.includes('--skip-ai');
const dryRun = args.includes('--dry-run');

async function api(method, path, body, token) {
  const headers = {};
  if (token) headers.Authorization = `Bearer ${token}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const response = await fetch(base + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body)
  });
  const text = await response.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = { raw: text };
  }
  return { ok: response.ok, status: response.status, data };
}

function must(result, what) {
  if (!result.ok) {
    throw new Error(`${what} failed: ${result.status} ${JSON.stringify(result.data).slice(0, 300)}`);
  }
  return result.data;
}

const admin = must(await api('POST', '/api/v1/demo/sessions', { role: 'ADMIN' }), 'admin session');
const operator = must(await api('POST', '/api/v1/demo/sessions', { role: 'OPERATOR' }), 'operator session');
await api('POST', '/api/v1/admin/synthetic/presence', {}, admin.token);
const health = must(await api('GET', '/healthz'), 'health');
console.log('service:', health.build, '| extraction:', health.request_extraction);

// ---- 1. every open ticket ---------------------------------------------------------------
const openTickets = [];
for (let offset = 0; offset < 2000; offset += 200) {
  const page = must(
    await api('GET', `/api/v1/operator/tickets?attention=open&limit=200&offset=${offset}`, undefined, operator.token),
    'open tickets'
  );
  openTickets.push(...page.tickets);
  if (openTickets.length >= page.total || page.tickets.length === 0) break;
}
console.log(`open tickets: ${openTickets.length}`);

// ---- 2. AI decision + routing for each open ticket, one at a time -------------------------
const summary = { routed: 0, unreachable: 0, added: 0, assigned: 0, waiting: 0 };
if (!skipAI) {
  for (const ticket of openTickets) {
    if (dryRun) {
      console.log(`[dry] AI-route #${ticket.request_number} ${ticket.summary}`);
      continue;
    }
    const routed = await api('POST', `/api/v1/assignment/tickets/${ticket.public_ref}/ai-route`, {}, operator.token);
    if (!routed.ok) {
      summary.unreachable += 1;
      console.log(`AI route #${ticket.request_number}: ${routed.status} ${JSON.stringify(routed.data).slice(0, 160)}`);
      continue;
    }
    summary.routed += 1;
    const ai = routed.data.ai || {};
    const added = ai.added_services || [];
    const assigned = ai.assigned_services || [];
    const notes = ai.notes || [];
    summary.added += added.length;
    summary.assigned += assigned.length;
    summary.waiting += (ai.left_unassigned_services || []).length;
    if (added.length || assigned.length || notes.length) {
      console.log(
        `AI route #${ticket.request_number} (${ticket.summary}): proposed=[${(ai.proposed_services || []).join(', ')}]` +
          ` added=[${added.join(', ')}] assigned=[${assigned.join(', ')}]${notes.length ? ` | ${notes.join(' | ')}` : ''}`
      );
    }
  }
}

// ---- 3. close every open task one by one, head-first through each runner's queue ----------
const demo = must(await api('GET', '/api/v1/demo'), 'demo');
let closed = 0;
for (const runner of demo.runners || []) {
  const session = await api('POST', '/api/v1/demo/sessions', { role: 'RUNNER', runner_staff_id: runner.staff_id });
  if (!session.ok) continue;
  const token = session.data.token;
  for (let guard = 0; guard < 400; guard += 1) {
    const queue = await api('GET', '/api/v1/runner/tasks', undefined, token);
    if (!queue.ok) break;
    const head = (queue.data.tasks || [])[0];
    if (!head) break;
    if (dryRun) {
      console.log(`[dry] ${runner.name} would close #${head.request_number} ${head.summary}`);
      closed += 1;
      continue;
    }
    if (head.assignment_state !== 'IN_PROGRESS') {
      const started = await api('POST', `/api/v1/runner/tasks/${head.task_id}/actions/start`, {}, token);
      if (!started.ok) {
        console.log(`start #${head.request_number} as ${runner.name}: ${started.status} ${JSON.stringify(started.data).slice(0, 120)}`);
        break;
      }
    }
    const reason = `AI-assisted closure: category confirmed and routed to ${runner.name} for #${head.request_number}.`;
    const resolved = await api('POST', `/api/v1/runner/tasks/${head.task_id}/actions/resolve`, { reason }, token);
    if (!resolved.ok) {
      console.log(`resolve #${head.request_number} as ${runner.name}: ${resolved.status} ${JSON.stringify(resolved.data).slice(0, 120)}`);
      break;
    }
    closed += 1;
    if (closed <= 3 || closed % 25 === 0) console.log(`closed #${head.request_number} via ${runner.name} (${closed} total)`);
  }
}

// ---- 4. final state ---------------------------------------------------------------------
const remaining = must(
  await api('GET', '/api/v1/operator/tickets?attention=open&limit=5&offset=0', undefined, operator.token),
  'remaining tickets'
);
const dashboard = must(await api('GET', '/api/v1/operator/dashboard', undefined, operator.token), 'dashboard');
console.log('');
console.log(
  JSON.stringify(
    {
      closed,
      openRemaining: remaining.total,
      ai: summary,
      counts: dashboard.counts
    },
    null,
    2
  )
);
