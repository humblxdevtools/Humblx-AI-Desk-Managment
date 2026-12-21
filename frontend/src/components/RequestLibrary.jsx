import { useEffect, useMemo, useRef, useState } from 'react';
import { ChevronLeft, RefreshCw, X } from 'lucide-react';
import { Badge, Button, Input } from './ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';
import { itemsLine, ticketItems } from '../lib/formatItems.js';

const ACTIVE_STATES = ['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD', 'NEEDS_REVIEW'];

function statusLabel(status) {
  return String(status || '').replace(/_/g, ' ');
}

function urgencyLabel(urgency) {
  if (urgency === 'ROUTINE') return 'Routine Priority';
  if (urgency === 'POSSIBLE_HAZARD') return 'Possible Hazard';
  return 'Urgent';
}

/* U05 request library, measured from 06-caller/demo-only/popups request-library (desktop and mobile).
 *
 * The reference shell: white header (title + subtitle + close), pale body (session hint + Refresh, "Find a
 * request" search, green active filter pill, request cards ordered number -> location/time -> status badges
 * -> title -> actions), and a white footer with Back to chat. On mobile the sheet is full-width and anchored
 * to the top, as the mobile capture shows.
 */
export default function RequestLibrary({ tickets, busy, onClose, onRefresh, onUrgent }) {
  const [filter, setFilter] = useState('all');
  const [search, setSearch] = useState('');
  const [selected, setSelected] = useState(null);
  const shell = useRef(null);

  useEffect(() => {
    const previous = document.activeElement;
    shell.current?.querySelector('button')?.focus();
    const onKey = (event) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        onClose();
      }
    };
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('keydown', onKey);
      previous?.focus?.();
    };
  }, [onClose]);

  const activeCount = tickets.filter((ticket) => ACTIVE_STATES.includes(ticket.status)).length;

  const visible = useMemo(
    () =>
      tickets.filter((ticket) => {
        const active = ACTIVE_STATES.includes(ticket.status);
        if (filter === 'active' && !active) return false;
        if (filter === 'past' && active) return false;
        const needle = search.trim().toLowerCase();
        return (
          !needle ||
          `${ticket.request_number} ${ticket.public_ref} ${ticket.summary} ${ticket.location || ''}`.toLowerCase().includes(needle)
        );
      }),
    [filter, search, tickets]
  );

  return (
    <div
      className="library-backdrop"
      role="presentation"
      onMouseDown={(event) => {
        if (event.target === event.currentTarget) onClose();
      }}
    >
      <section ref={shell} className="library-shell" role="dialog" aria-modal="true" aria-labelledby="library-title">
        <header className="library-head">
          <div>
            <h2 id="library-title">Your requests</h2>
            <p>Requests and progress from this QR session.</p>
          </div>
          <button className="library-close" type="button" aria-label="Close dialog" onClick={onClose}>
            <X size={19} />
          </button>
        </header>

        <div className="library-body">
          <div className="library-toprow">
            <span>Only requests submitted in this QR session appear here.</span>
            <Button variant="secondary" type="button" onClick={onRefresh} disabled={busy}>
              <RefreshCw size={15} />
              Refresh
            </Button>
          </div>

          <label className="library-search">
            <span>Find a request</span>
            <Input
              value={search}
              onChange={(event) => setSearch(event.target.value)}
              placeholder="Search request or reference"
            />
          </label>

          <div className="library-pills" role="group" aria-label="Request filter">
            <button
              className={filter === 'all' ? 'lib-pill lib-pill-active' : 'lib-pill'}
              type="button"
              aria-pressed={filter === 'all'}
              onClick={() => setFilter('all')}
            >
              All <span>{tickets.length}</span>
            </button>
            <button
              className={filter === 'active' ? 'lib-pill lib-pill-active' : 'lib-pill'}
              type="button"
              aria-pressed={filter === 'active'}
              onClick={() => setFilter('active')}
            >
              Active <span>{activeCount}</span>
            </button>
            <button
              className={filter === 'past' ? 'lib-pill lib-pill-active' : 'lib-pill'}
              type="button"
              aria-pressed={filter === 'past'}
              onClick={() => setFilter('past')}
            >
              Past <span>{tickets.length - activeCount}</span>
            </button>
          </div>

          {visible.length === 0 ? (
            <p className="library-empty">
              {search.trim()
                ? 'No request matches this search.'
                : filter === 'past'
                  ? 'No past request in this session yet.'
                  : 'No saved request in this session yet.'}
            </p>
          ) : (
            <ul className="library-list">
              {visible.map((ticket) => {
                const canUrgent =
                  ACTIVE_STATES.includes(ticket.status) && ticket.urgency === 'ROUTINE';
                const open = selected === ticket.ticket_id;
                return (
                  <li key={ticket.ticket_id} className="library-card">
                    <div className="library-card-top">
                      <div className="library-card-id">
                        <span className="library-number">#{ticket.request_number}</span>
                        <span className="library-meta">
                          {ticket.location || 'no room'} · {new Date(ticket.created_at).toLocaleString()}
                        </span>
                      </div>
                      <div className="library-badges">
                        <Badge variant={statusBadgeVariant(ticket.status)}>{statusLabel(ticket.status)}</Badge>
                        <Badge variant={ticket.urgency === 'ROUTINE' ? 'completed' : 'alert'}>
                          {urgencyLabel(ticket.urgency)}
                        </Badge>
                      </div>
                    </div>

                    <h3 className="library-title">{ticket.summary}</h3>
                    {itemsLine(ticketItems(ticket)) ? <p className="library-items">{itemsLine(ticketItems(ticket))}</p> : null}

                    <div className="library-actions">
                      <Button
                        variant="secondary"
                        type="button"
                        aria-expanded={open}
                        onClick={() => setSelected(open ? null : ticket.ticket_id)}
                      >
                        View status &amp; details
                      </Button>
                      {canUrgent ? (
                        <Button variant="destructive" type="button" disabled={busy} onClick={() => onUrgent(ticket.public_ref)}>
                          Mark urgent
                        </Button>
                      ) : null}
                    </div>

                    {open ? (
                      <div className="library-detail">
                        {(ticket.tasks || []).map((task) => (
                          <p key={task.task_id} className="m-0">
                            <strong>{task.service_label || task.summary || 'Service'}:</strong>{' '}
                            {statusLabel(task.assignment_state || 'UNASSIGNED').toLowerCase()}
                            {task.owner_name ? ` · ${task.owner_name}` : ''}
                          </p>
                        ))}
                        {ticket.compound ? (
                          <p className="muted m-0">
                            {ticket.compound.completed} of {ticket.compound.total} services completed.
                          </p>
                        ) : null}
                        <p className="muted m-0">
                          Reference {ticket.public_ref} · created {new Date(ticket.created_at).toLocaleString()}
                        </p>
                      </div>
                    ) : null}
                  </li>
                );
              })}
            </ul>
          )}
        </div>

        <footer className="library-foot">
          <Button variant="secondary" type="button" onClick={onClose}>
            <ChevronLeft size={15} />
            Back to chat
          </Button>
        </footer>
      </section>
    </div>
  );
}
