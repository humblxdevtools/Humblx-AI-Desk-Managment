import { useMemo, useState } from 'react';
import { ChevronRight, RefreshCw } from 'lucide-react';
import { Modal } from './ui/Modal.jsx';
import { Badge, Button, Input } from './ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';

// U05 request library popup: session-scoped only, with search, All/Active/Past and a status/details action.
export default function RequestLibrary({ tickets, busy, onClose, onRefresh, onUrgent }) {
  const [filter, setFilter] = useState('all');
  const [search, setSearch] = useState('');
  const [selected, setSelected] = useState(null);
  const visible = useMemo(() => tickets.filter((ticket) => {
    const active = ['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD', 'NEEDS_REVIEW'].includes(ticket.status);
    if (filter === 'active' && !active) return false;
    if (filter === 'past' && active) return false;
    const needle = search.trim().toLowerCase();
    return !needle || `${ticket.request_number} ${ticket.public_ref} ${ticket.summary}`.toLowerCase().includes(needle);
  }), [filter, search, tickets]);

  const active = tickets.filter((ticket) => ['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD', 'NEEDS_REVIEW'].includes(ticket.status)).length;

  return (
    <Modal title="Your requests" description="Requests and progress from this QR session." onClose={onClose} className="library-modal">
      <div className="modal-body">
        <div className="toolbar-row justify-between">
          <span className="muted">Only requests submitted in this QR session appear here.</span>
          <Button variant="secondary" type="button" onClick={onRefresh} disabled={busy}><RefreshCw size={15} />Refresh</Button>
        </div>
        <label className="field">
          <span>Find a request</span>
          <Input value={search} onChange={(event) => setSearch(event.target.value)} placeholder="Search request or reference" />
        </label>
        <div className="pill-track">
          <button className={`pill ${filter === 'all' ? 'pill-active' : ''}`} type="button" onClick={() => setFilter('all')}>All {tickets.length}</button>
          <button className={`pill ${filter === 'active' ? 'pill-active' : ''}`} type="button" onClick={() => setFilter('active')}>Active {active}</button>
          <button className={`pill ${filter === 'past' ? 'pill-active' : ''}`} type="button" onClick={() => setFilter('past')}>Past {tickets.length - active}</button>
        </div>

        {visible.length === 0 ? <p className="muted m-0">No request matches this filter.</p> : null}
        <ul className="library-list">
          {visible.map((ticket) => (
            <li key={ticket.ticket_id} className="library-item">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-secondary text-muted-foreground">#{ticket.request_number}</span>
                <div className="flex gap-2">
                  <Badge variant={statusBadgeVariant(ticket.status)}>{ticket.status.replace(/_/g, ' ')}</Badge>
                  <Badge variant={ticket.urgency === 'ROUTINE' ? 'routine' : 'alert'}>{ticket.urgency === 'ROUTINE' ? 'Routine Priority' : ticket.urgency.replace(/_/g, ' ')}</Badge>
                </div>
              </div>
              <span className="muted">{ticket.location || 'no room'} · {new Date(ticket.created_at).toLocaleString()}</span>
              <h3>{ticket.summary}</h3>
              <div className="toolbar-row">
                <Button variant="secondary" type="button" onClick={() => setSelected(selected?.ticket_id === ticket.ticket_id ? null : ticket)}>View status &amp; details</Button>
                {['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD'].includes(ticket.status) && ticket.urgency === 'ROUTINE' ? (
                  <Button variant="destructive" type="button" disabled={busy} onClick={() => onUrgent(ticket.public_ref)}>Mark urgent</Button>
                ) : null}
              </div>
              {selected?.ticket_id === ticket.ticket_id ? (
                <div className="library-detail">
                  {(ticket.tasks || []).map((task) => (
                    <p key={task.task_id} className="m-0">{task.service_label || task.summary}: <strong>{task.assignment_state || 'unassigned'}</strong>{task.owner_name ? ` · ${task.owner_name}` : ''}</p>
                  ))}
                  {ticket.compound ? <p className="muted m-0">{ticket.compound.completed} of {ticket.compound.total} services completed.</p> : null}
                </div>
              ) : null}
            </li>
          ))}
        </ul>
      </div>
      <div className="modal-actions"><Button variant="secondary" type="button" onClick={onClose}><ChevronRight size={15} className="rotate-180" />Back to chat</Button></div>
    </Modal>
  );
}
