import { useCallback, useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { CallArchivePanel, DeskMediaPanel } from '../shell/MediaPanel.jsx';

const ATTENTION = [
  { key: '', label: 'All' },
  { key: 'open', label: 'Open' },
  { key: 'pending_approval', label: 'Pending approval' },
  { key: 'unassigned', label: 'Unassigned' },
  { key: 'in_progress', label: 'In progress' },
  { key: 'on_hold', label: 'On hold' },
  { key: 'urgent', label: 'Urgent' },
  { key: 'completed', label: 'Completed' }
];

const VIEWS = ['cards', 'list', 'board'];
const BOARD_COLUMNS = [
  { key: 'UNASSIGNED', label: 'Unassigned' },
  { key: 'PENDING_APPROVAL', label: 'Pending approval' },
  { key: 'ASSIGNED', label: 'Assigned' },
  { key: 'IN_PROGRESS', label: 'In progress' },
  { key: 'ON_HOLD', label: 'On hold' },
  { key: 'COMPLETED', label: 'Completed' }
];

// U10/U11/U12/U17: the requests workspace with view switching, attention filters, the shared
// card/detail hierarchy and the allowed desk actions (assign, retry, note, correct).
export default function OperatorTickets() {
  const [params, setParams] = useSearchParams();
  const attention = params.get('attention') || '';
  const [tickets, setTickets] = useState([]);
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [view, setView] = useState('cards');
  const [detail, setDetail] = useState(null);
  const [tab, setTab] = useState('overview');
  const [options, setOptions] = useState(null);
  const [chosenCandidate, setChosenCandidate] = useState('');
  const [reason, setReason] = useState('');
  const [note, setNote] = useState('');
  const [correction, setCorrection] = useState({ taskId: '', summary: '', quantity: '', itemName: '' });
  const [correctionReason, setCorrectionReason] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setError('');
    try {
      const query = `?limit=50${status ? `&status=${status}` : ''}${attention ? `&attention=${attention}` : ''}${
        search ? `&q=${encodeURIComponent(search)}` : ''
      }`;
      const list = await api.operatorTickets(query);
      setTickets(list.tickets || []);
      setDetail((current) => {
        if (!current) return current;
        const match = (list.tickets || []).find((ticket) => ticket.public_ref === current.public_ref);
        return match || current;
      });
    } catch (err) {
      setError(err.message);
    }
  }, [attention, search, status]);

  useEffect(() => {
    load();
  }, [load]);

  const open = async (ref) => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.staffTicket(ref);
      setDetail(result.ticket);
      setTab('overview');
      setOptions(null);
      setChosenCandidate('');
      setReason('');
      setNote('');
      setCorrection({ taskId: '', summary: '', quantity: '', itemName: '' });
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const refreshDetail = async (ref) => {
    const refreshed = await api.staffTicket(ref);
    setDetail(refreshed.ticket);
    return refreshed.ticket;
  };

  const loadOptions = async (taskId) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.assignmentOptions(taskId);
      setOptions(result);
      setChosenCandidate('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const act = async (action) => {
    if (!detail) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.operatorAction(detail.public_ref, action, { reason, expected_version: 0 });
      await refreshDetail(detail.public_ref);
      setReason('');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const assign = async (taskId) => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.assignOwner(taskId, {
        staff_id: Number(chosenCandidate),
        reason,
        team_id: options?.route_team_id || 0,
        expected_version: options?.task_version || 0
      });
      await refreshDetail(detail.public_ref);
      setOptions(null);
      setReason('');
      setMessage('The assigned person changed and the previous owner was stood down with an audit entry.');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const retry = async (taskId) => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.retryAssignment(taskId);
      await refreshDetail(detail.public_ref);
      setMessage('Automatic assignment ran again with the current roster and routing.');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const saveNote = async () => {
    setBusy(true);
    setError('');
    try {
      const result = await api.addNote(detail.public_ref, note);
      setDetail(result.ticket);
      setNote('');
      setMessage('Note saved to the request history.');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const saveCorrection = async () => {
    setBusy(true);
    setError('');
    try {
      const items = correction.quantity
        ? [{ name: 'Corrected item', quantity: Number(correction.quantity), unit: 'piece' }]
        : [];
      const result = await api.correctTask(detail.public_ref, correction.taskId, {
        request_summary: correction.summary,
        items,
        reason: correctionReason
      });
      setDetail(result.ticket);
      setCorrection({ taskId: '', summary: '', quantity: '', itemName: '' });
      setCorrectionReason('');
      setMessage('Correction saved. The original caller wording and audio stay untouched.');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppShell title="Requests">
      <section className="card">
        <div className="answer-row">
          <input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search reference, number, text or department"
          />
          <select value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="">Any status</option>
            {BOARD_COLUMNS.map((column) => (
              <option key={column.key} value={column.key}>
                {column.label}
              </option>
            ))}
            <option value="CLOSED">Closed</option>
          </select>
          <div className="segmented">
            {VIEWS.map((entry) => (
              <button
                key={entry}
                type="button"
                className={view === entry ? 'segment segment-active' : 'segment'}
                onClick={() => setView(entry)}
              >
                {entry}
              </button>
            ))}
          </div>
          <button className="button button-secondary" type="button" onClick={load} disabled={busy}>
            Refresh
          </button>
        </div>
        <div className="chips">
          {ATTENTION.map((entry) => (
            <button
              key={entry.key || 'all'}
              type="button"
              className={attention === entry.key ? 'chip chip-active' : 'chip'}
              onClick={() => {
                const next = new URLSearchParams(params);
                if (entry.key) next.set('attention', entry.key);
                else next.delete('attention');
                setParams(next);
              }}
            >
              {entry.label}
            </button>
          ))}
        </div>
        {error ? <p className="error-text">{error}</p> : null}
        {message ? <p className="muted">{message}</p> : null}
      </section>

      {view === 'board' ? (
        <section className="board">
          {BOARD_COLUMNS.map((column) => (
            <div key={column.key} className="board-column">
              <h3>
                {column.label} ({tickets.filter((ticket) => ticket.status === column.key).length})
              </h3>
              {tickets
                .filter((ticket) => ticket.status === column.key)
                .map((ticket) => (
                  <button key={ticket.ticket_id} type="button" className="board-card" onClick={() => open(ticket.public_ref)}>
                    <strong>#{ticket.request_number}</strong>
                    <span>{ticket.summary}</span>
                    <span className="muted">{ticket.location || 'no location'}</span>
                  </button>
                ))}
            </div>
          ))}
        </section>
      ) : (
        <section className="card">
          {tickets.length === 0 ? (
            <p className="muted">No request matches this filter yet.</p>
          ) : (
            <ul className={view === 'cards' ? 'card-grid' : 'ticket-list'}>
              {tickets.map((ticket) => (
                <li key={ticket.ticket_id} className={view === 'cards' ? 'card request-card' : undefined}>
                  <div>
                    <strong>
                      #{ticket.request_number} · {ticket.status}
                      {ticket.urgency !== 'ROUTINE' ? ` · ${ticket.urgency}` : ''}
                    </strong>
                    <p>{ticket.summary}</p>
                    <p className="muted">
                      {ticket.location || 'no location'} · {ticket.department || 'no department'} · {ticket.intake_channel}
                    </p>
                    {(ticket.tasks || []).map((task) => (
                      <p key={task.task_id} className="muted">
                        {task.service_label || task.summary}: {task.assignment_state || 'unassigned'}
                        {task.owner_name ? ` · ${task.owner_name}` : ''}
                        {task.team_label ? ` · ${task.team_label}` : ''}
                      </p>
                    ))}
                    {ticket.compound ? (
                      <p className="muted">
                        Group {ticket.compound.index}/{ticket.compound.total} · {ticket.compound.completed} finished ·{' '}
                        {ticket.compound.state}
                      </p>
                    ) : null}
                  </div>
                  <button
                    className="button button-secondary"
                    type="button"
                    disabled={busy}
                    onClick={() => open(ticket.public_ref)}
                  >
                    Open
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}

      {detail ? (
        <section className="card">
          <header className="detail-head">
            <div>
              <h2>
                #{detail.request_number} · {detail.status}
                {detail.urgency !== 'ROUTINE' ? ` · ${detail.urgency}` : ''}
              </h2>
              <p className="muted">
                {detail.location || 'no location'} · {detail.department || 'no department'} · source {detail.source} ·{' '}
                {new Date(detail.created_at).toLocaleString()}
              </p>
            </div>
            <div className="segmented">
              <button
                type="button"
                className={tab === 'overview' ? 'segment segment-active' : 'segment'}
                onClick={() => setTab('overview')}
              >
                Overview
              </button>
              <button
                type="button"
                className={tab === 'activity' ? 'segment segment-active' : 'segment'}
                onClick={() => setTab('activity')}
              >
                Activity
              </button>
            </div>
          </header>

          {detail.compound ? (
            <p className="notice">
              Group {detail.compound.index} of {detail.compound.total} · {detail.compound.completed} finished ·{' '}
              {detail.compound.state === 'PARTIAL'
                ? 'some services are done and others are still open'
                : detail.compound.state === 'COMPLETED'
                  ? 'every service task finished'
                  : 'no service task has finished yet'}
            </p>
          ) : null}

          {tab === 'overview' ? (
            <>
              <p>{detail.summary}</p>
              {(detail.tasks || []).map((task) => (
                <div key={task.task_id} className="task-card">
                  <strong>{task.service_label || task.service_code}</strong> — {task.request_summary}
                  <p className="muted">
                    {task.assignment_state || 'unassigned'}
                    {task.owner_name ? ` · ${task.owner_name}` : ''}
                    {task.team_label ? ` · ${task.team_label}` : ''}
                    {task.queue_position ? ` · queue ${task.queue_position}/${task.queue_size}` : ''}
                    {task.human_attention_required ? ' · flagged for staff review' : ''}
                  </p>
                  <p className="muted">
                    {(task.items || [])
                      .map((item) => `${item.quantity} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`)
                      .join(', ') || 'no item'}
                  </p>
                  <div className="answer-row">
                    <button
                      className="button button-secondary"
                      type="button"
                      disabled={busy}
                      onClick={() => loadOptions(task.task_id)}
                    >
                      {task.owner_name ? 'Change assigned person' : 'Assign a person'}
                    </button>
                    {!task.owner_name ? (
                      <button
                        className="button button-secondary"
                        type="button"
                        disabled={busy}
                        onClick={() => retry(task.task_id)}
                      >
                        Retry automatic assignment
                      </button>
                    ) : null}
                    <button
                      className="button button-secondary"
                      type="button"
                      disabled={busy}
                      onClick={() =>
                        setCorrection({
                          taskId: task.task_id,
                          summary: task.summary,
                          quantity: (task.items || [])[0]?.quantity ? String((task.items || [])[0].quantity) : '',
                          itemName: (task.items || [])[0]?.name || ''
                        })
                      }
                    >
                      Correct facts
                    </button>
                  </div>
                </div>
              ))}

              {options ? (
                <div className="task-card">
                  <h3>Assignment for {options.service_code || 'this task'}</h3>
                  <p className="muted">
                    Route team: {options.route_team_label || 'none'} · required skill: {options.required_skill || 'none'} ·
                    zone: {options.zone || 'any'} · task version {options.task_version}
                    {options.retry_after_seconds ? ` · automatic retry in ${options.retry_after_seconds}s` : ''}
                  </p>
                  <div className="answer-row">
                    <select value={chosenCandidate} onChange={(event) => setChosenCandidate(event.target.value)}>
                      <option value="">Eligible people</option>
                      {(options.candidates || []).map((candidate) => (
                        <option key={candidate.staff_id} value={candidate.staff_id}>
                          {candidate.name} · {candidate.reserved}/{candidate.capacity} in queue
                        </option>
                      ))}
                    </select>
                    <input value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Reason (required)" />
                    <button
                      className="button"
                      type="button"
                      disabled={busy || !chosenCandidate || !reason.trim()}
                      onClick={() => assign(options.task_id)}
                    >
                      Save assignment
                    </button>
                    <button className="button button-secondary" type="button" onClick={() => setOptions(null)}>
                      Cancel
                    </button>
                  </div>
                  {(options.excluded || []).length ? (
                    <details>
                      <summary>{(options.excluded || []).length} people cannot take this task</summary>
                      <ul className="timeline">
                        {(options.excluded || []).map((entry) => (
                          <li key={entry.staff_id}>
                            {entry.name} · {entry.reason}
                          </li>
                        ))}
                      </ul>
                    </details>
                  ) : null}
                </div>
              ) : null}

              {correction.taskId ? (
                <div className="task-card">
                  <h3>Correct facts</h3>
                  <div className="answer-row">
                    <input
                      value={correction.summary}
                      onChange={(event) => setCorrection({ ...correction, summary: event.target.value })}
                      placeholder="Request summary"
                    />
                    <input
                      value={correction.quantity}
                      onChange={(event) => setCorrection({ ...correction, quantity: event.target.value })}
                      placeholder="Quantity (optional)"
                    />
                    <input
                      value={correctionReason}
                      onChange={(event) => setCorrectionReason(event.target.value)}
                      placeholder="Reason (required)"
                    />
                    <button className="button" type="button" disabled={busy || !correctionReason.trim()} onClick={saveCorrection}>
                      Save correction
                    </button>
                    <button
                      className="button button-secondary"
                      type="button"
                      onClick={() => setCorrection({ taskId: '', summary: '', quantity: '' })}
                    >
                      Cancel
                    </button>
                  </div>
                  <p className="muted">
                    Corrections never rewrite the caller's original wording, audio or draft revision: they change the facts the
                    desk and runner act on, with a before/after audit entry.
                  </p>
                </div>
              ) : null}

              <DeskMediaPanel reference={detail.public_ref} />
              <CallArchivePanel reference={detail.public_ref} />

              <div className="answer-row">
                <input
                  value={reason}
                  onChange={(event) => setReason(event.target.value)}
                  placeholder="Reason (required to close or cancel)"
                />
                {detail.status === 'PENDING_APPROVAL' ? (
                  <button className="button" type="button" disabled={busy} onClick={() => act('approve')}>
                    Approve and dispatch
                  </button>
                ) : null}
                <button className="button button-secondary" type="button" disabled={busy} onClick={() => act('reopen')}>
                  Reopen
                </button>
                <button className="button button-secondary" type="button" disabled={busy} onClick={() => act('close')}>
                  Close
                </button>
              </div>
            </>
          ) : (
            <>
              <div className="answer-row">
                <input value={note} onChange={(event) => setNote(event.target.value)} placeholder="Add a desk note" />
                <button className="button" type="button" disabled={busy || !note.trim()} onClick={saveNote}>
                  Save note
                </button>
              </div>
              <ul className="timeline">
                {(detail.events || []).map((event, index) => (
                  <li key={index}>
                    <span className="mono">{new Date(event.created_at).toLocaleString()}</span> {event.event_type}
                  </li>
                ))}
              </ul>
              <p className="muted">
                Activity is append-only. Corrections, owner changes and runner actions each keep their own audit entry, and the
                caller's original media and text stay unchanged.
              </p>
            </>
          )}
        </section>
      ) : null}
    </AppShell>
  );
}
