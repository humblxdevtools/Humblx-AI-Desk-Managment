// Single API client for the browser bundle: session tokens live in sessionStorage, never in URLs.
const STAFF_KEY = 'deskfirework.staff';
const CALLER_KEY = 'deskfirework.caller';

export function getStaffSession() {
  return read(STAFF_KEY);
}

export function setStaffSession(session) {
  write(STAFF_KEY, session);
}

export function clearStaffSession() {
  sessionStorage.removeItem(STAFF_KEY);
}

export function getCallerSession() {
  return read(CALLER_KEY);
}

export function setCallerSession(session) {
  write(CALLER_KEY, session);
}

export function clearCallerSession() {
  sessionStorage.removeItem(CALLER_KEY);
}

function read(key) {
  try {
    const raw = sessionStorage.getItem(key);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function write(key, value) {
  sessionStorage.setItem(key, JSON.stringify(value));
}

// newIdempotencyKey is generated once per save attempt and reused on retry so the server can reconcile.
export function newIdempotencyKey() {
  if (crypto?.randomUUID) return crypto.randomUUID();
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  const hex = [...bytes].map((b) => b.toString(16).padStart(2, '0')).join('');
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}

export class ApiError extends Error {
  constructor(status, code, message) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function request(path, { method = 'GET', body, token, kind = 'auto' } = {}) {
  const headers = {};
  // 'auto' prefers the staff session (a desk browser keeps working after a caller test) and falls back
  // to the caller session; caller-only routes and staff-only routes keep their explicit kind.
  const bearer =
    token ||
    (kind === 'caller'
      ? getCallerSession()?.token
      : kind === 'staff'
        ? getStaffSession()?.token
        : getStaffSession()?.token || getCallerSession()?.token);
  if (bearer) headers.Authorization = `Bearer ${bearer}`;
  if (body !== undefined) headers['Content-Type'] = 'application/json';

  const response = await fetch(path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body)
  });

  if (response.status === 204) return null;

  let payload = null;
  const text = await response.text();
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = { message: text };
    }
  }
  if (!response.ok) {
    throw new ApiError(response.status, payload?.error || 'error', payload?.message || response.statusText);
  }
  return payload;
}

export const api = {
  demo: () => request('/api/v1/demo'),
  demoSession: (role, runnerStaffId) =>
    request('/api/v1/demo/sessions', { method: 'POST', body: { role, runner_staff_id: runnerStaffId || 0 } }),
  login: (username, password) =>
    request('/api/v1/staff/sessions', { method: 'POST', body: { username, password } }),
  logout: () => request('/api/v1/staff/sessions/current', { method: 'DELETE' }),
  currentStaff: () => request('/api/v1/staff/sessions/current'),

  locations: () => request('/api/v1/admin/locations'),
  catalog: () => request('/api/v1/admin/catalog'),
  qrBindings: () => request('/api/v1/admin/qr-bindings'),
  issueQR: (locationId, label) =>
    request('/api/v1/admin/qr-bindings', { method: 'POST', body: { location_id: locationId, label } }),
  refreshPresence: () => request('/api/v1/admin/synthetic/presence', { method: 'POST', body: {} }),
  revokeQR: (bindingId, reason) =>
    request(`/api/v1/admin/qr-bindings/${bindingId}/revoke`, { method: 'POST', body: { reason } }),

  callerSession: (qrToken) =>
    request('/api/v1/intake/sessions', { method: 'POST', body: { qr_token: qrToken }, kind: 'caller' }),
  currentCaller: () => request('/api/v1/intake/sessions/current', { kind: 'caller' }),
  renewCaller: () => request('/api/v1/intake/sessions/current/activity', { method: 'POST', body: {}, kind: 'caller' }),

  createDraft: (payload) => request('/api/v1/intake/drafts', { method: 'POST', body: payload }),
  draft: (draftId) => request(`/api/v1/intake/drafts/${draftId}`),
  answer: (draftId, payload) =>
    request(`/api/v1/intake/drafts/${draftId}/answers`, { method: 'POST', body: payload }),
  confirm: (draftId, expectedRevision) =>
    request(`/api/v1/intake/drafts/${draftId}/confirm`, {
      method: 'POST',
      body: { expected_revision: expectedRevision }
    }),
  commit: (draftId, expectedRevision, idempotencyKey) =>
    request(`/api/v1/intake/drafts/${draftId}/commit`, {
      method: 'POST',
      body: { expected_revision: expectedRevision, idempotency_key: idempotencyKey }
    }),
  submission: (key) => request(`/api/v1/intake/submissions/${key}`),

  callerTickets: () => request('/api/v1/intake/tickets', { kind: 'caller' }),
  callerTicket: (ref) => request(`/api/v1/intake/tickets/${ref}`, { kind: 'caller' }),
  markUrgent: (ref) => request(`/api/v1/intake/tickets/${ref}/urgent`, { method: 'POST', body: {}, kind: 'caller' }),

  operatorTickets: (query = '') => request(`/api/v1/operator/tickets${query}`),
  staffTicket: (ref) => request(`/api/v1/operator/tickets/${ref}`),
  operatorAction: (ref, action, body = {}) =>
    request(`/api/v1/operator/tickets/${ref}/actions/${action}`, { method: 'POST', body }),
  dashboard: () => request('/api/v1/operator/dashboard'),

  // Gate M2: assignment, notes, corrections and routing
  assignmentOptions: (taskId, teamId) =>
    request(`/api/v1/assignment/tasks/${taskId}/candidates${teamId ? `?team_id=${teamId}` : ''}`),
  assignOwner: (taskId, body) => request(`/api/v1/assignment/tasks/${taskId}/owner`, { method: 'POST', body }),
  retryAssignment: (taskId) => request(`/api/v1/assignment/tasks/${taskId}/route`, { method: 'POST', body: {} }),
  addNote: (ref, bodyText) =>
    request(`/api/v1/operator/tickets/${ref}/notes`, { method: 'POST', body: { body: bodyText } }),
  correctTask: (ref, taskId, body) =>
    request(`/api/v1/operator/tickets/${ref}/tasks/${taskId}/correction`, { method: 'POST', body }),
  teamOptions: () => request('/api/v1/admin/assignment/teams'),
  serviceRoutes: () => request('/api/v1/admin/catalog/routes'),
  updateRouting: (serviceId, body) => request(`/api/v1/admin/catalog/${serviceId}/routing`, { method: 'PUT', body }),

  runnerTasks: () => request('/api/v1/runner/tasks'),
  runnerAction: (taskId, action, body = {}) =>
    request(`/api/v1/runner/tasks/${taskId}/actions/${action}`, { method: 'POST', body }),
  notifications: () => request('/api/v1/runner/notifications'),
  readNotification: (id) => request(`/api/v1/runner/notifications/${id}/read`, { method: 'POST', body: {} })
};
