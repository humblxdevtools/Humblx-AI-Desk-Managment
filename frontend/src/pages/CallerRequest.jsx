import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';
import {
  api,
  clearCallerSession,
  getCallerSession,
  newIdempotencyKey,
  setCallerSession
} from '../lib/api.js';

const STATUS_LABEL = {
  NEEDS_CLARIFICATION: 'Waiting for one answer',
  NEEDS_REVIEW: 'Waiting for desk review',
  READY_TO_CONFIRM: 'Please confirm the recap',
  READY_TO_COMMIT: 'Ready to send',
  NO_ACTION: 'Nothing to send yet'
};

// U04/U05/U08: caller chat with the shared composer, inline recording notice, tracking and urgent action.
export default function CallerRequest() {
  const [params] = useSearchParams();
  const [session, setSession] = useState(() => getCallerSession());
  const [turns, setTurns] = useState([]);
  const [draft, setDraft] = useState(null);
  const [receipt, setReceipt] = useState(null);
  const [text, setText] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [tickets, setTickets] = useState([]);
  const [tokenInput, setTokenInput] = useState(params.get('qr') || '');

  const qrToken = params.get('qr') || '';

  const exchange = useCallback(
    async (token) => {
      setBusy(true);
      setError('');
      try {
        const result = await api.callerSession(token);
        const next = { token: result.session_token, session: result.session };
        setCallerSession(next);
        setSession(next);
      } catch (err) {
        setError(err.status === 404 ? 'This QR link is not valid any more.' : err.message);
      } finally {
        setBusy(false);
      }
    },
    []
  );

  useEffect(() => {
    if (!getCallerSession() && qrToken) exchange(qrToken);
  }, [exchange, qrToken]);

  const refreshTickets = useCallback(async () => {
    if (!getCallerSession()) return;
    try {
      const result = await api.callerTickets();
      setTickets(result.tickets || []);
    } catch (err) {
      if (err.status === 401) {
        clearCallerSession();
        setSession(null);
      }
    }
  }, []);

  useEffect(() => {
    refreshTickets();
  }, [refreshTickets, receipt]);

  const locationLabel = session?.session?.requires_room_selection
    ? 'General Desk — no delivery room yet'
    : session?.session?.location_label || '';

  const question = draft?.next_question;
  const canSend = text.trim().length > 0 && !busy;

  const sendText = async () => {
    if (!canSend) return;
    setBusy(true);
    setError('');
    const outgoing = text.trim();
    setText('');
    try {
      let current = draft;
      if (!current) {
        const created = await api.createDraft({ channel: 'QR_TEXT', transcript: outgoing });
        current = created.draft;
        setTurns((items) => [...items, { role: 'CALLER', text: outgoing }]);
      } else if (question) {
        const answered = await api.answer(current.draft_id, {
          expected_revision: current.revision,
          task_key: question.task_key,
          field: question.field,
          path: question.path,
          answer_text: outgoing
        });
        current = answered.draft;
        setTurns((items) => [...items, { role: 'CALLER', text: outgoing }]);
      } else {
        setError('This request is complete: start a new conversation for another request.');
        setText(outgoing);
        setBusy(false);
        return;
      }
      setDraft(current);
      await maybeSend(current);
    } catch (err) {
      setError(err.message);
      setText(outgoing);
    } finally {
      setBusy(false);
    }
  };

  // The caller's Submit intent saves as soon as the last required fact is valid. General Desk instead
  // waits for an explicit confirmation of the recap, in the chat.
  const maybeSend = async (current) => {
    if (!current) return;
    if (current.readiness === 'READY_TO_COMMIT' && current.commit_allowed) {
      const result = await api.commit(current.draft_id, current.revision, newIdempotencyKey());
      setReceipt(result);
      setTurns((items) => [
        ...items,
        {
          role: 'ASSISTANT',
          text: `Request saved. ${result.tickets.map((ticket) => `#${ticket.request_number} (${ticket.status})`).join(', ')}`
        }
      ]);
      return;
    }
    if (current.readiness === 'NO_ACTION') {
      setError('That message did not contain a hospital request I can act on. Try naming the item or the fault.');
    }
  };

  const confirmRecap = async () => {
    if (!draft) return;
    setBusy(true);
    setError('');
    try {
      const confirmed = await api.confirm(draft.draft_id, draft.revision);
      setDraft(confirmed.draft);
      const result = await api.commit(confirmed.draft.draft_id, confirmed.draft.revision, newIdempotencyKey());
      setReceipt(result);
      setTurns((items) => [...items, { role: 'ASSISTANT', text: 'Request confirmed and saved.' }]);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const urgent = async (ref) => {
    setBusy(true);
    setError('');
    try {
      await api.markUrgent(ref);
      await refreshTickets();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const summary = useMemo(() => (draft ? describe(draft) : ''), [draft]);

  if (!session) {
    return (
      <main className="page page-narrow">
        <header className="page-head">
          <div>
            <p className="eyebrow">Hospital AI Desk</p>
            <h1>Scan the room QR to begin</h1>
          </div>
        </header>
        <section className="card">
          <p className="muted">
            The room poster carries a QR link. Opening <span className="mono">/request?qr=…</span> verifies the location
            automatically; you can also paste the token issued by the desk.
          </p>
          <label className="field">
            <span>QR token</span>
            <input value={tokenInput} onChange={(event) => setTokenInput(event.target.value)} placeholder="paste the token" />
          </label>
          {error ? <p className="error-text">{error}</p> : null}
          <button className="button" type="button" disabled={busy || !tokenInput.trim()} onClick={() => exchange(tokenInput.trim())}>
            {busy ? 'Verifying…' : 'Continue'}
          </button>
          <p className="muted">
            No account is needed and none is created. Staff can issue a QR from <Link to="/admin">Settings</Link>.
          </p>
        </section>
        <BuildFooter />
      </main>
    );
  }

  return (
    <main className="page page-narrow">
      <header className="page-head">
        <div>
          <p className="eyebrow">Hospital AI Desk</p>
          <h1>{locationLabel || 'Hospital request'}</h1>
        </div>
        <span className="badge badge-synthetic">Synthetic demo</span>
      </header>

      <section className="chat">
        <div className="chat-log">
          <div className="bubble bubble-assistant">
            Hello. Tell me what you need in your own words — for example “please bring towels”. I will ask only what is
            still missing.
          </div>
          {turns.map((turn, index) => (
            <div key={index} className={turn.role === 'CALLER' ? 'bubble bubble-caller' : 'bubble bubble-assistant'}>
              {turn.text}
            </div>
          ))}
          {question ? <div className="bubble bubble-assistant">{question.fallback}</div> : null}
          {summary ? (
            <div className="card recap">
              <h2>Current request</h2>
              <p>{summary}</p>
              {draft.readiness === 'READY_TO_CONFIRM' ? (
                <>
                  <p className="muted">Confirming here confirms this exact recap and the selected room.</p>
                  <button className="button" type="button" onClick={confirmRecap} disabled={busy}>
                    Confirm request
                  </button>
                </>
              ) : null}
            </div>
          ) : null}
          {receipt ? (
            <div className="card receipt">
              <h2>Request saved</h2>
              <ul>
                {(receipt.tickets || []).map((ticket) => (
                  <li key={ticket.ticket_id}>
                    <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                    {ticket.owner_name ? ` · ${ticket.owner_name}` : ' · waiting for an eligible owner'}
                    {ticket.location ? ` · ${ticket.location}` : ''}
                  </li>
                ))}
              </ul>
              <p className="muted">
                This is a synthetic local save. It is not a promise of delivery and no clinical advice is implied.
              </p>
            </div>
          ) : null}
          {error ? <p className="error-text">{error}</p> : null}
        </div>

        <div className="composer">
          <label className="field field-grow">
            <span className="sr-only">Your message</span>
            <textarea
              rows={2}
              value={text}
              onChange={(event) => setText(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !event.shiftKey) {
                  event.preventDefault();
                  sendText();
                }
              }}
              placeholder={question ? 'Answer the question…' : 'Describe what you need…'}
            />
          </label>
          <div className="composer-actions">
            <button className="button" type="button" disabled={!canSend} onClick={sendText}>
              {draft ? 'Send' : 'Submit'}
            </button>
            <button
              className="button button-secondary"
              type="button"
              disabled
              title="Recorded messages arrive with gate M3"
            >
              Record
            </button>
            <button
              className="button button-secondary"
              type="button"
              disabled
              title="The browser Call assistant arrives with gate M4"
            >
              Call
            </button>
          </div>
          <p className="muted mono">Readiness: {STATUS_LABEL[draft?.readiness] || 'new conversation'}</p>
        </div>
      </section>

      <section className="card">
        <h2>Your requests</h2>
        {tickets.length === 0 ? (
          <p className="muted">No saved request in this session yet.</p>
        ) : (
          <ul className="ticket-list">
            {tickets.map((ticket) => (
              <li key={ticket.ticket_id}>
                <div>
                  <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                  <p className="muted">
                    {ticket.location || 'no room'} · {ticket.urgency}
                    {(ticket.tasks || []).map((task) => ` · ${task.service_label || task.summary}: ${task.assignment_state || 'unassigned'}`)}
                  </p>
                  {ticket.compound ? (
                    <p className="muted">
                      {ticket.compound.completed} of {ticket.compound.total} services completed
                      {ticket.compound.state === 'PARTIAL' ? ' — the rest are still open' : ''}
                    </p>
                  ) : null}
                </div>
                {['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD'].includes(ticket.status) && ticket.urgency === 'ROUTINE' ? (
                  <button className="button button-secondary" type="button" disabled={busy} onClick={() => urgent(ticket.public_ref)}>
                    Mark urgent
                  </button>
                ) : null}
              </li>
            ))}
          </ul>
        )}
        <button
          className="button button-secondary"
          type="button"
          onClick={() => {
            clearCallerSession();
            setSession(null);
            setDraft(null);
            setTurns([]);
            setReceipt(null);
          }}
        >
          Start a new session
        </button>
      </section>

      <BuildFooter />
    </main>
  );
}

function describe(draft) {
  if (!draft.tasks || draft.tasks.length === 0) return 'No actionable request yet.';
  return draft.tasks
    .map((task) => {
      const items = task.items
        .map((item) => `${item.quantity ?? '?'} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`)
        .join(', ');
      const missing = (task.missing_fields || []).map((field) => field.field).join(', ');
      return `${task.service_label || task.service_code}${items ? `: ${items}` : ''}${missing ? ` — still needs: ${missing}` : ''}`;
    })
    .join(' | ');
}
