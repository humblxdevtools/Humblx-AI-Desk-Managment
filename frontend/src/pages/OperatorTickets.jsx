import { useCallback, useEffect, useState } from 'react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';

// U10/U12/U15/U17: request list, shared detail and the overview counts, with the allowed desk actions.
export default function OperatorTickets() {
  const [tickets, setTickets] = useState([]);
  const [counts, setCounts] = useState(null);
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [detail, setDetail] = useState(null);
  const [reason, setReason] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setError('');
    try {
      const query = `?limit=50${status ? `&status=${status}` : ''}${search ? `&q=${encodeURIComponent(search)}` : ''}`;
      const [list, dashboard] = await Promise.all([api.operatorTickets(query), api.dashboard()]);
      setTickets(list.tickets || []);
      setCounts(dashboard.counts);
    } catch (err) {
      setError(err.message);
    }
  }, [search, status]);

  useEffect(() => {
    load();
  }, [load]);

  const open = async (ref) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.staffTicket(ref);
      setDetail(result.ticket);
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
    try {
      const result = await api.operatorAction(detail.public_ref, action, { reason, expected_version: 0 });
      setDetail(result.ticket);
      setReason('');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppShell title="Requests">
      {counts ? (
        <section className="card">
          <h2>Overview</h2>
          <dl className="facts">
            <div>
              <dt>Total</dt>
              <dd>{counts.total}</dd>
            </div>
            <div>
              <dt>Pending approval</dt>
              <dd>{counts.pending_approval}</dd>
            </div>
            <div>
              <dt>Unassigned tasks</dt>
              <dd>{counts.unassigned_tasks}</dd>
            </div>
            <div>
              <dt>In progress</dt>
              <dd>{counts.in_progress}</dd>
            </div>
            <div>
              <dt>On hold</dt>
              <dd>{counts.on_hold}</dd>
            </div>
            <div>
              <dt>Completed</dt>
              <dd>{counts.completed}</dd>
            </div>
            <div>
              <dt>Open urgent</dt>
              <dd>{counts.urgent}</dd>
            </div>
          </dl>
          <p className="muted">
            Counts come from persisted request and task rows. No ETA, delivery promise or SLA approval is implied.
          </p>
        </section>
      ) : null}

      <section className="card">
        <h2>Queue</h2>
        <div className="answer-row">
          <input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search reference, number, text or department" />
          <select value={status} onChange={(event) => setStatus(event.target.value)}>
            <option value="">Any status</option>
            <option value="PENDING_APPROVAL">Pending approval</option>
            <option value="UNASSIGNED">Unassigned</option>
            <option value="ASSIGNED">Assigned</option>
            <option value="IN_PROGRESS">In progress</option>
            <option value="ON_HOLD">On hold</option>
            <option value="COMPLETED">Completed</option>
          </select>
          <button className="button button-secondary" type="button" onClick={load}>
            Refresh
          </button>
        </div>
        {error ? <p className="error-text">{error}</p> : null}
        {tickets.length === 0 ? (
          <p className="muted">No request matches this filter yet.</p>
        ) : (
          <ul className="ticket-list">
            {tickets.map((ticket) => (
              <li key={ticket.ticket_id}>
                <div>
                  <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                  <p className="muted">
                    {ticket.location || 'no location'} · {ticket.department || 'no department'} · {ticket.urgency} ·{' '}
                    {ticket.intake_channel}
                    {(ticket.tasks || []).map((task) => ` · ${task.service_label || task.summary}: ${task.assignment_state || 'unassigned'}${task.owner_name ? ` (${task.owner_name})` : ''}`)}
                  </p>
                </div>
                <button className="button button-secondary" type="button" disabled={busy} onClick={() => open(ticket.public_ref)}>
                  Open
                </button>
              </li>
            ))}
          </ul>
        )}
      </section>

      {detail ? (
        <section className="card">
          <h2>
            #{detail.request_number} · {detail.status}
          </h2>
          <p>{detail.summary}</p>
          <p className="muted">
            {detail.location || 'no location'} · {detail.department || 'no department'} · source {detail.source} ·{' '}
            {new Date(detail.created_at).toLocaleString()}
          </p>
          <ul className="ticket-list">
            {(detail.tasks || []).map((task) => (
              <li key={task.task_id}>
                <div>
                  <strong>{task.service_label || task.service_code}</strong> — {task.request_summary}
                  <p className="muted">
                    {task.assignment_state || 'unassigned'}
                    {task.owner_name ? ` · ${task.owner_name}` : ''}
                    {task.team_label ? ` · ${task.team_label}` : ''}
                    {task.queue_position ? ` · queue ${task.queue_position}/${task.queue_size}` : ''}
                    {task.human_attention_required ? ' · flagged for review' : ''}
                  </p>
                  <p className="muted">
                    {(task.items || []).map((item) => `${item.quantity} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`).join(', ') ||
                      'no item'}
                  </p>
                </div>
              </li>
            ))}
          </ul>
          {detail.events?.length ? (
            <>
              <h3>Activity</h3>
              <ul className="timeline">
                {(detail.events || []).map((event, index) => (
                  <li key={index}>
                    <span className="mono">{new Date(event.created_at).toLocaleTimeString()}</span> {event.event_type}
                  </li>
                ))}
              </ul>
            </>
          ) : null}
          <div className="answer-row">
            <input value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Reason (required to close or cancel)" />
            {detail.status === 'PENDING_APPROVAL' ? (
              <button className="button" type="button" disabled={busy} onClick={() => act('approve')}>
                Approve
              </button>
            ) : null}
            <button className="button button-secondary" type="button" disabled={busy} onClick={() => act('reopen')}>
              Reopen
            </button>
            <button className="button button-secondary" type="button" disabled={busy} onClick={() => act('close')}>
              Close
            </button>
          </div>
          <p className="muted">
            Assignment, reassignment and notes arrive with gate M2; every mutation here is version-checked and audited.
          </p>
        </section>
      ) : null}
    </AppShell>
  );
}
