// Single API client for the browser bundle: session tokens live in sessionStorage, never in URLs.
const STAFF_KEY = 'deskfirework.staff';
const CALLER_KEY = 'deskfirework.caller';
export const STAFF_SESSION_ENDED = 'deskfirework.staff-session-ended';

export function getStaffSession() {
  return read(STAFF_KEY);
}

export function setStaffSession(session) {
  write(STAFF_KEY, session);
}

export function clearStaffSession() {
  sessionStorage.removeItem(STAFF_KEY);
}

function endRejectedStaffSession(status, token) {
  if (status !== 401 || !token) return;
  const session = getStaffSession();
  // A late response from an old session must not sign out a newly selected workspace.
  if (session?.token !== token) return;
  clearStaffSession();
  window.dispatchEvent(new CustomEvent(STAFF_SESSION_ENDED, { detail: { demo: session.demo === true } }));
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

// raw sends a binary body with extra headers; expectJson=false keeps an error response readable.
async function raw(path, body, headers, kind = 'caller', expectJson = true) {
  const bearer = kind === 'caller' ? getCallerSession()?.token : getStaffSession()?.token;
  const response = await fetch(path, { method: 'POST', headers: { ...headers, ...(bearer ? { Authorization: `Bearer ${bearer}` } : {}) }, body });
  const text = await response.text();
  let payload = null;
  if (text) {
    try {
      payload = JSON.parse(text);
    } catch {
      payload = { message: text };
    }
  }
  if (!response.ok && expectJson) {
    throw new ApiError(response.status, payload?.error || 'error', payload?.message || response.statusText);
  }
  return { ok: response.ok, status: response.status, body: payload };
}

// fetchMediaBlob authorises one private read and returns an object URL for playback or preview.
export async function fetchMediaBlob(path, kind = 'caller') {
  const bearer = kind === 'caller' ? getCallerSession()?.token : getStaffSession()?.token;
  const response = await fetch(path, { headers: bearer ? { Authorization: `Bearer ${bearer}` } : {} });
  if (!response.ok) {
    if (kind === 'staff') endRejectedStaffSession(response.status, bearer);
    throw new ApiError(response.status, 'error', 'the stored media could not be read in this scope');
  }
  const blob = await response.blob();
  return URL.createObjectURL(blob);
}

// newPhotoKey is the stable client identity for one photo, so a retry cannot duplicate it.
export function newPhotoKey() {
  return newIdempotencyKey();
}

export class ApiError extends Error {
  constructor(status, code, message) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function request(path, { method = 'GET', body, token, kind = path.startsWith('/api/v1/intake/') ? 'auto' : 'staff' } = {}) {
  const headers = {};
  // The shared intake routes accept either scope. Staff routes must never send a caller token.
  const staff = kind === 'staff' || kind === 'auto' ? getStaffSession()?.token : null;
  const caller = kind === 'caller' || kind === 'auto' ? getCallerSession()?.token : null;
  const bearer = token || staff || caller;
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
    if (bearer === staff) endRejectedStaffSession(response.status, bearer);
    throw new ApiError(response.status, payload?.error || 'error', payload?.message || response.statusText);
  }
  return payload;
}

export const api = {
  demo: () => request('/api/v1/demo', { kind: 'public' }),
  demoSession: (role, runnerStaffId) =>
    request('/api/v1/demo/sessions', { method: 'POST', body: { role, runner_staff_id: runnerStaffId || 0 }, kind: 'public' }),
  login: (username, password) =>
    request('/api/v1/staff/sessions', { method: 'POST', body: { username, password }, kind: 'public' }),
  logout: () => request('/api/v1/staff/sessions/current', { method: 'DELETE' }),
  currentStaff: () => request('/api/v1/staff/sessions/current'),

  locations: (token) => request('/api/v1/admin/locations', { token }),
  updateLocation: (locationId, body) =>
    request(`/api/v1/admin/locations/${locationId}`, { method: 'PATCH', body }),
  saveLocation: (locationId, body) => request(`/api/v1/admin/locations${locationId ? `/${locationId}` : ''}`, { method: locationId ? 'PATCH' : 'POST', body }),
  catalog: () => request('/api/v1/admin/catalog'),
  qrBindings: () => request('/api/v1/admin/qr-bindings'),
  issueQR: (locationId, label, token) =>
    request('/api/v1/admin/qr-bindings', { method: 'POST', body: { location_id: locationId, label }, token }),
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
  ticketFilterOptions: () => request('/api/v1/operator/tickets/filter-options'),
  assignmentProfiles: () => request('/api/v1/admin/assignment/profiles'),
  updateAssignmentProfile: (staffId, body) => request(`/api/v1/admin/assignment/profiles/${staffId}`, { method: 'PUT', body }),
  saveTeam: (teamId, body) => request(`/api/v1/admin/assignment/teams${teamId ? `/${teamId}` : ''}`, { method: teamId ? 'PATCH' : 'POST', body }),
  saveService: (serviceId, body) => request(`/api/v1/admin/catalog-editor/service${serviceId ? `/${serviceId}` : ''}`, { method: serviceId ? 'PUT' : 'POST', body }),
  saveCatalogItem: (itemId, body) => request(`/api/v1/admin/catalog-editor/item${itemId ? `/${itemId}` : ''}`, { method: itemId ? 'PUT' : 'POST', body }),
  staffTicket: (ref) => request(`/api/v1/operator/tickets/${ref}`),
  operatorAction: (ref, action, body = {}) =>
    request(`/api/v1/operator/tickets/${ref}/actions/${action}`, { method: 'POST', body }),
  dashboard: () => request('/api/v1/operator/dashboard'),

  // Gate M2: assignment, notes, corrections and routing
  assignmentOptions: (taskId, teamId) =>
    request(`/api/v1/assignment/tasks/${taskId}/candidates${teamId ? `?team_id=${teamId}` : ''}`),
  assignOwner: (taskId, body) => request(`/api/v1/assignment/tasks/${taskId}/owner`, { method: 'POST', body }),
  retryAssignment: (taskId) => request(`/api/v1/assignment/tasks/${taskId}/route`, { method: 'POST', body: {} }),
  aiRouteTicket: (ref) => request(`/api/v1/assignment/tickets/${ref}/ai-route`, { method: 'POST', body: {} }),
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
  // Gate M3: private media. Raw bodies keep the stored bytes identical to what the caller sent.
  uploadRecording: (bytes, mediaType, mediaKey, durationMs) =>
    raw('/api/v1/intake/recordings', bytes, {
      'Content-Type': mediaType,
      'X-Media-Key': mediaKey,
      'X-Duration-Ms': String(durationMs || 0)
    }, 'caller'),
  discardRecording: (mediaId) => request(`/api/v1/intake/recordings/${mediaId}`, { method: 'DELETE', kind: 'caller' }),
  transcribeRecording: (bytes, mediaType) =>
    raw('/api/v1/intake/recordings/transcribe', bytes, { 'Content-Type': mediaType }, 'caller', false),
  attachRecording: (draftId, mediaId, transcript) =>
    request(`/api/v1/intake/drafts/${draftId}/recordings/${mediaId}`, { method: 'POST', body: { transcript } }),
  uploadPhoto: (bytes, mediaType, photoKey, fileName) =>
    raw('/api/v1/intake/photos', bytes, {
      'Content-Type': mediaType,
      'X-Photo-Key': photoKey,
      'X-File-Name': fileName
    }, 'caller'),
  attachPhoto: (draftId, photoId, caption) =>
    request(`/api/v1/intake/drafts/${draftId}/photos/${photoId}`, { method: 'POST', body: { caption } }),
  callerPolicy: () => request('/api/v1/intake/recording-policy', { kind: 'caller' }),
  callerMedia: (ref) => request(`/api/v1/intake/tickets/${ref}/media`, { kind: 'caller' }),
  staffMedia: (ref) => request(`/api/v1/tickets/${ref}/media`),
  recordingPolicy: () => request('/api/v1/admin/recording-policy'),
  updateRecordingPolicy: (body) => request('/api/v1/admin/recording-policy', { method: 'PUT', body }),
  cleanupPreview: () => request('/api/v1/admin/recording-policy/cleanup'),
  runCleanup: () => request('/api/v1/admin/recording-policy/cleanup', { method: 'POST', body: {} }),

  // Gate M4: browser Call. Turn audio is raw bytes with a stable turn id, like a recording.
  startCall: (audioMode) => request('/api/v1/intake/calls', { method: 'POST', body: { audio_mode: audioMode }, kind: 'caller' }),
  call: (callId) => request(`/api/v1/intake/calls/${callId}`, { kind: 'caller' }),
  callRecap: (callId) => request(`/api/v1/intake/calls/${callId}/recap`, { kind: 'caller' }),
  callerTurn: (callId, turnId, bytes, mediaType, text, durationMs, offsetMs) =>
    raw(`/api/v1/intake/calls/${callId}/caller/${turnId}`, bytes, {
      'Content-Type': mediaType,
      'X-Turn-Text': text || '',
      'X-Duration-Ms': String(durationMs || 0),
      'X-Offset-Ms': String(offsetMs || 0)
    }, 'caller'),
  assistantTextTurn: (callId, turnId, text, languageCode) =>
    request(`/api/v1/intake/calls/${callId}/assistant-text/${turnId}`, {
      method: 'POST',
      body: languageCode ? { text, language_code: languageCode } : { text },
      kind: 'caller'
    }),
  assistantTurnAudio: (callId, turnId, bytes, mediaType, text) =>
    raw(`/api/v1/intake/calls/${callId}/assistant/${turnId}`, bytes, {
      'Content-Type': mediaType,
      'X-Turn-Text': text || ''
    }, 'caller'),
  callPlayback: (callId, turnId, state, playedMs) =>
    request(`/api/v1/intake/calls/${callId}/playback/${turnId}`, { method: 'POST', body: { state, played_ms: playedMs }, kind: 'caller' }),
  bindCallToDraft: (callId, draftId) =>
    request(`/api/v1/intake/calls/${callId}/drafts/${draftId}`, { method: 'POST', body: {}, kind: 'caller' }),
  endCall: (callId, expectedTurns) =>
    request(`/api/v1/intake/calls/${callId}/end`, { method: 'POST', body: { expected_turns: expectedTurns }, kind: 'caller' }),
  staffCallArchives: (ref) => request(`/api/v1/tickets/${ref}/call-archives`),

  // Gate M5: approved static caller copy and the policy controls.
  copyLocales: () => request('/api/v1/intake/copy'),
  copyDictionary: (locale) => request(`/api/v1/intake/copy/${encodeURIComponent(locale)}`, { kind: 'caller' }),
  callerSessionPolicy: () => request('/api/v1/admin/caller-session-policy'),
  updateCallerSessionPolicy: (body) => request('/api/v1/admin/caller-session-policy', { method: 'PUT', body }),
  slaPolicies: () => request('/api/v1/admin/sla/policies'),
  createSlaPolicy: (body) => request('/api/v1/admin/sla/policies', { method: 'POST', body }),

  notifications: () => request('/api/v1/runner/notifications'),
  readNotification: (id) => request(`/api/v1/runner/notifications/${id}/read`, { method: 'POST', body: {} })
};
