import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import {
  ArrowLeft,
  ArrowRight,
  Box,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ClipboardList,
  Clock3,
  FileText,
  LayoutGrid,
  List,
  MapPin,
  Paperclip,
  Plus,
  RefreshCw,
  RotateCw,
  Search,
  SlidersHorizontal,
  Sparkles,
  SquareKanban,
  StickyNote,
  User,
  UserRound,
  Users,
  UsersRound
} from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Input, Select } from '../components/ui/index.js';
import { Modal, ModalActions } from '../components/ui/Modal.jsx';
import { cn, statusBadgeVariant } from '../lib/ui.js';
import { itemsLine, ticketItems } from '../lib/formatItems.js';
import { CallArchivePanel, DeskMediaPanel } from '../shell/MediaPanel.jsx';

const PAGE_SIZE = 25;

// The attention pill row from the reference workspace, mapped to the server's attention filter.
const ATTENTION = [
  { key: '', label: 'All' },
  { key: 'unassigned', label: 'Unassigned' },
  { key: 'pending_approval', label: 'Review' },
  { key: 'assigned', label: 'Assigned' },
  { key: 'in_progress', label: 'In progress' },
  { key: 'completed', label: 'Completed' }
];

// Product states the reference does not have a pill for stay reachable from the advanced panel.
const EXTRA_ATTENTION = [
  { key: 'on_hold', label: 'On hold' },
  { key: 'urgent', label: 'Urgent' },
  { key: 'open', label: 'Open (any state)' }
];

const PRIORITIES = [
  { key: '', label: 'All priorities' },
  { key: 'ROUTINE', label: 'Routine' },
  { key: 'URGENT', label: 'Urgent' },
  { key: 'POSSIBLE_HAZARD', label: 'Possible hazard' }
];

const VIEWS = [
  { key: 'cards', label: 'Cards', icon: LayoutGrid },
  { key: 'list', label: 'List', icon: List },
  { key: 'board', label: 'Kanban', icon: SquareKanban }
];

const BOARD_COLUMNS = [
  { key: 'UNASSIGNED', label: 'Unassigned' },
  { key: 'PENDING_APPROVAL', label: 'Review' },
  { key: 'ASSIGNED', label: 'Assigned' },
  { key: 'IN_PROGRESS', label: 'In progress' },
  { key: 'ON_HOLD', label: 'On hold' },
  { key: 'COMPLETED', label: 'Completed' }
];

/* U10/U11/U12/U17 request workspace, rebuilt from 03-operator/pages.
 *
 * The reference flow is a list screen with a pill row, view switcher, search, advanced filter panel and a
 * server pager, and a separate detail screen with a breadcrumb, tab row and stacked sections.
 */
export default function OperatorTickets() {
  const [params, setParams] = useSearchParams();
  const attention = params.get('attention') || '';
  const priority = params.get('priority') || '';
  const department = params.get('department') || '';
  const source = params.get('source') || '';
  const createdFrom = params.get('created_from') || '';
  const createdThrough = params.get('created_through') || '';
  const status = params.get('status') || '';
  const page = Number(params.get('page') || '1');
  const view = params.get('view') || 'cards';
  const openRef = params.get('ref') || '';

  const [searchInput, setSearchInput] = useState(params.get('q') || '');
  const [search, setSearch] = useState(params.get('q') || '');
  const [tickets, setTickets] = useState([]);
  const [total, setTotal] = useState(0);
  const [filterOptions, setFilterOptions] = useState({ departments: [], sources: [] });
  const [filtersOpen, setFiltersOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [detail, setDetail] = useState(null);
  const [tab, setTab] = useState('overview');
  const [options, setOptions] = useState(null);
  const [chosenCandidate, setChosenCandidate] = useState('');
  const [reason, setReason] = useState('');
  const [note, setNote] = useState('');
  const [noteOpen, setNoteOpen] = useState(false);
  const [actionDialog, setActionDialog] = useState('');
  const [correction, setCorrection] = useState({ taskId: '', summary: '', quantity: '' });
  const [correctionReason, setCorrectionReason] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const query = useMemo(() => {
    const parts = [`limit=${PAGE_SIZE}`, `offset=${(Math.max(1, page) - 1) * PAGE_SIZE}`];
    if (status) parts.push(`status=${status}`);
    if (attention) parts.push(`attention=${attention}`);
    if (priority) parts.push(`priority=${priority}`);
    if (department) parts.push(`department=${encodeURIComponent(department)}`);
    if (source) parts.push(`source=${source}`);
    if (createdFrom) parts.push(`created_from=${createdFrom}`);
    if (createdThrough) parts.push(`created_through=${createdThrough}`);
    if (search) parts.push(`q=${encodeURIComponent(search)}`);
    return `?${parts.join('&')}`;
  }, [attention, createdFrom, createdThrough, department, page, priority, search, source, status]);

  // Every filter write goes through the URL, so a filtered view is shareable and the back button works.
  const setFilter = useCallback(
    (patch) => {
      const next = new URLSearchParams(params);
      Object.entries(patch).forEach(([key, value]) => {
        if (value) next.set(key, value);
        else next.delete(key);
      });
      if (!('page' in patch)) next.delete('page');
      setParams(next, { replace: true });
    },
    [params, setParams]
  );

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      const result = await api.operatorTickets(query);
      setTickets(result.tickets || []);
      setTotal(result.total ?? (result.tickets || []).length);
    } catch (err) {
      setError(err.message);
    } finally {
      setLoading(false);
    }
  }, [query]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    api
      .ticketFilterOptions()
      .then((result) => setFilterOptions(result.options || { departments: [], sources: [] }))
      .catch(() => {
        /* the panel still works; it just offers no suggestions */
      });
  }, []);

  useEffect(() => {
    if (!openRef) {
      setDetail(null);
      return;
    }
    let cancelled = false;
    setBusy(true);
    api
      .staffTicket(openRef)
      .then((result) => {
        if (!cancelled) {
          setDetail(result.ticket);
          setTab('overview');
          setOptions(null);
          setMessage('');
          setError('');
          setNoteOpen(false);
          setActionDialog('');
          setReason('');
        }
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      })
      .finally(() => {
        if (!cancelled) setBusy(false);
      });
    return () => {
      cancelled = true;
    };
  }, [openRef]);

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
      setActionDialog('');
      await load();
      setMessage(`The request was ${action === 'approve' ? 'approved and dispatched' : `${action}d`}.`);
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

  const aiRoute = async () => {
    if (!detail) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.aiRouteTicket(detail.public_ref);
      await refreshDetail(detail.public_ref);
      await load();
      const ai = result.ai || {};
      const parts = [];
      if ((ai.added_services || []).length) parts.push(`added ${ai.added_services.join(', ')}`);
      if ((ai.filled_services || []).length) parts.push(`completed ${ai.filled_services.join(', ')}`);
      if ((ai.assigned_services || []).length) parts.push(`routed ${ai.assigned_services.join(', ')}`);
      if ((ai.left_unassigned_services || []).length) {
        parts.push(`still waiting for an eligible runner: ${ai.left_unassigned_services.join(', ')}`);
      }
      setMessage(
        parts.length
          ? `AI routing (${ai.model || 'model'}): ${parts.join('; ')}.`
          : `AI routing (${ai.model || 'model'}) confirmed the current tasks and owners.`
      );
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
      setNoteOpen(false);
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
      setCorrection({ taskId: '', summary: '', quantity: '' });
      setCorrectionReason('');
      setMessage('Correction saved. The original caller wording and audio stay untouched.');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const activeFilters = [priority, department, source, createdFrom, createdThrough, status].filter(Boolean).length
    + (EXTRA_ATTENTION.some((entry) => entry.key === attention) ? 1 : 0);

  const rangeStart = total === 0 ? 0 : (Math.max(1, page) - 1) * PAGE_SIZE + 1;
  const rangeEnd = Math.min(total, rangeStart + tickets.length - 1);
  const lastPage = Math.max(1, Math.ceil(total / PAGE_SIZE));

  if (openRef) {
    return (
      <AppShell title="Requests">
        <RequestDetail
          detail={detail}
          busy={busy}
          tab={tab}
          setTab={setTab}
          message={message}
          error={error}
          reason={reason}
          setReason={setReason}
          note={note}
          setNote={setNote}
          noteOpen={noteOpen}
          setNoteOpen={setNoteOpen}
          actionDialog={actionDialog}
          setActionDialog={setActionDialog}
          options={options}
          setOptions={setOptions}
          chosenCandidate={chosenCandidate}
          setChosenCandidate={setChosenCandidate}
          correction={correction}
          setCorrection={setCorrection}
          correctionReason={correctionReason}
          setCorrectionReason={setCorrectionReason}
          onBack={() => setFilter({ ref: '' })}
          onRefresh={() => openRef && api.staffTicket(openRef).then((result) => setDetail(result.ticket))}
          onAct={act}
          onAssign={assign}
          onRetry={retry}
          onAIRoute={aiRoute}
          onLoadOptions={loadOptions}
          onSaveNote={saveNote}
          onSaveCorrection={saveCorrection}
        />
      </AppShell>
    );
  }

  return (
    <AppShell title="Requests">
      <div className="requests-toolbar">
        <div className="toolbar-row toolbar-pills">
          <div className="pill-track" role="tablist" aria-label="Request bucket">
            {ATTENTION.map((entry) => (
              <button
                key={entry.key || 'all'}
                type="button"
                role="tab"
                aria-selected={attention === entry.key}
                className={cn('pill', attention === entry.key ? 'pill-active' : '')}
                onClick={() => setFilter({ attention: entry.key })}
              >
                {entry.label}
              </button>
            ))}
          </div>
        </div>

        <div className="toolbar-actions">
          <div className="view-switch" role="group" aria-label="View">
            {VIEWS.map((entry) => {
              const Icon = entry.icon;
              return (
                <button
                  key={entry.key}
                  type="button"
                  className={view === entry.key ? 'view-active' : ''}
                  aria-pressed={view === entry.key}
                  onClick={() => setFilter({ view: entry.key })}
                >
                  <Icon size={15} />
                  {entry.label}
                </button>
              );
            })}
          </div>
          <Button asChild>
            <Link to="/manual">
              <Plus size={16} />
              <span className="label-full">Create request</span>
              <span className="label-short">New</span>
            </Link>
          </Button>
        </div>
      </div>

      <div className="toolbar-row toolbar-search">
        <div className="search-wrap">
          <Search size={16} />
          <Input
            value={searchInput}
            onChange={(event) => setSearchInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                setSearch(searchInput);
                setFilter({ q: searchInput, page: '' });
              }
            }}
            placeholder="Search by number, request or location"
            aria-label="Search requests"
          />
        </div>
        <Select
          className="priority-select w-[190px]"
          value={priority}
          onChange={(event) => setFilter({ priority: event.target.value })}
          aria-label="Priority"
        >
          {PRIORITIES.map((entry) => (
            <option key={entry.key || 'all'} value={entry.key}>
              {entry.label}
            </option>
          ))}
        </Select>
        <Button
          variant={filtersOpen ? 'default' : 'secondary'}
          type="button"
          aria-expanded={filtersOpen}
          onClick={() => setFiltersOpen((current) => !current)}
        >
          <SlidersHorizontal size={16} />
          Filters
          {activeFilters > 0 ? <Badge variant="active">{activeFilters}</Badge> : null}
        </Button>
      </div>

      {filtersOpen ? (
        <section className="filter-panel">
          <div className="filter-grid">
            <label className="field">
              <span>Priority</span>
              <Select value={priority} onChange={(event) => setFilter({ priority: event.target.value })}>
                {PRIORITIES.map((entry) => (
                  <option key={entry.key || 'all'} value={entry.key}>
                    {entry.label}
                  </option>
                ))}
              </Select>
            </label>
            <label className="field">
              <span>Status</span>
              <Select value={status} onChange={(event) => setFilter({ status: event.target.value })}>
                <option value="">All statuses</option>
                {BOARD_COLUMNS.map((column) => (
                  <option key={column.key} value={column.key}>
                    {column.label}
                  </option>
                ))}
                <option value="CLOSED">Closed</option>
              </Select>
            </label>
            <label className="field">
              <span>Department</span>
              <Select value={department} onChange={(event) => setFilter({ department: event.target.value })}>
                <option value="">All departments</option>
                {(filterOptions.departments || []).map((entry) => (
                  <option key={entry} value={entry}>
                    {entry}
                  </option>
                ))}
              </Select>
            </label>
            <label className="field">
              <span>Request source</span>
              <Select value={source} onChange={(event) => setFilter({ source: event.target.value })}>
                <option value="">All sources</option>
                {(filterOptions.sources || []).map((entry) => (
                  <option key={entry} value={entry}>
                    {entry}
                  </option>
                ))}
              </Select>
            </label>
            <label className="field">
              <span>Created from</span>
              <Input
                type="date"
                value={createdFrom}
                onChange={(event) => setFilter({ created_from: event.target.value })}
              />
            </label>
            <label className="field">
              <span>Created through</span>
              <Input
                type="date"
                value={createdThrough}
                onChange={(event) => setFilter({ created_through: event.target.value })}
              />
            </label>
            <label className="field">
              <span>Named state</span>
              <Select value={EXTRA_ATTENTION.some((e) => e.key === attention) ? attention : ''} onChange={(event) => setFilter({ attention: event.target.value })}>
                <option value="">No extra state</option>
                {EXTRA_ATTENTION.map((entry) => (
                  <option key={entry.key} value={entry.key}>
                    {entry.label}
                  </option>
                ))}
              </Select>
            </label>
          </div>
          <div className="toolbar-row">
            <Button
              variant="ghost"
              type="button"
              onClick={() => {
                setSearchInput('');
                setSearch('');
                setParams(new URLSearchParams(), { replace: true });
              }}
            >
              Clear filters
            </Button>
            <span className="muted">
              Filters are applied on the server, so the count below is the count you can page through.
            </span>
          </div>
        </section>
      ) : null}

      <div className="result-row">
        <span>
          <strong className="text-foreground">{total}</strong> matching requests
          {tickets.length > 0 ? ` · ${tickets.length} shown on page ${Math.max(1, page)}` : ''}
          {loading ? ' · Loading…' : ''}
        </span>
        <button className="pager-button" type="button" onClick={load} disabled={loading}>
          <RefreshCw size={14} />
          Refresh
        </button>
      </div>

      {error ? <p className="error-text">{error}</p> : null}
      {message ? <p className="muted">{message}</p> : null}

      {tickets.length === 0 && !loading ? (
        <section className="section items-center text-center">
          <ClipboardList size={28} className="text-muted-foreground" />
          <h2 className="m-0 text-h3">{search ? 'No request matches this search' : 'No request in this filter'}</h2>
          <p className="muted m-0">
            {search
              ? 'Clear the search or widen the filters. Nothing was changed by looking.'
              : 'New caller requests appear here automatically as soon as they are saved.'}
          </p>
          {search ? (
            <Button
              variant="secondary"
              type="button"
              onClick={() => {
                setSearchInput('');
                setSearch('');
                setFilter({ q: '' });
              }}
            >
              Clear search
            </Button>
          ) : null}
        </section>
      ) : null}

      {view === 'board' && tickets.length > 0 ? (
        <section className="board">
          {BOARD_COLUMNS.map((column) => (
            <div key={column.key} className="board-column">
              <h3>
                {column.label} ({tickets.filter((ticket) => ticket.status === column.key).length})
              </h3>
              {tickets
                .filter((ticket) => ticket.status === column.key)
                .map((ticket) => (
                  <button
                    key={ticket.ticket_id}
                    type="button"
                    className="board-card"
                    onClick={() => setFilter({ ref: ticket.public_ref })}
                  >
                    <span className="text-caption text-muted-foreground">Request #{ticket.request_number}</span>
                    <strong>{ticket.summary}</strong>
                    <span className="muted">{ticket.location || 'no location'}</span>
                  </button>
                ))}
            </div>
          ))}
        </section>
      ) : null}

      {view === 'cards' && tickets.length > 0 ? (
        <section className="request-grid">
          {tickets.map((ticket) => {
            const tasks = ticket.tasks || [];
            const items = itemsLine(ticketItems(ticket));
            const teams = [...new Set(tasks.map((task) => task.team_label || 'not routed'))];
            const owners = [...new Set(tasks.map((task) => task.owner_name || 'no accountable owner'))];
            return (
            <article key={ticket.ticket_id} className="request-card">
              <div className="request-card-head">
                <span className="text-body text-muted-foreground">Request #{ticket.request_number}</span>
                <Badge variant={statusBadgeVariant(ticket.urgency === 'ROUTINE' ? ticket.status : ticket.urgency)}>
                  {ticket.urgency === 'ROUTINE' ? titleCase(ticket.status) : titleCase(ticket.urgency)}
                </Badge>
              </div>
              <h3 className="request-card-title">{ticket.summary}</h3>
              {items ? <p className="request-card-items">{items}</p> : null}
              <div className="stack">
                <span className="meta-row">
                  <MapPin size={14} />
                  Location: <strong className="text-foreground">{ticket.location || 'not recorded'}</strong>
                </span>
                <span className="meta-row">
                  <Users size={14} />
                  Team: <strong className="text-foreground">{teams.length ? teams.join(' · ') : 'not routed'}</strong>
                </span>
                <span className="meta-row">
                  <UserRound size={14} />
                  Assigned to:{' '}
                  <strong className="text-foreground">{owners.length ? owners.join(' · ') : 'no accountable owner'}</strong>
                </span>
              </div>
              <div className="card-divider">
                <p className="muted m-0">{channelLabel(ticket.intake_channel)}</p>
                <p className="muted m-0">Created: {new Date(ticket.created_at).toLocaleString()}</p>
                {ticket.compound ? (
                  <p className="muted m-0">
                    Group {ticket.compound.index}/{ticket.compound.total} · {ticket.compound.completed} finished ·{' '}
                    {ticket.compound.state}
                  </p>
                ) : null}
              </div>
              <Button variant="success" className="w-full" onClick={() => setFilter({ ref: ticket.public_ref })}>
                Open request
                <ArrowRight size={16} />
              </Button>
            </article>
            );
          })}
        </section>
      ) : null}

      {view === 'list' && tickets.length > 0 ? (
        <section className="section p-0">
          <table className="data-table">
            <thead>
              <tr>
                <th>Request</th>
                <th>Status</th>
                <th>Location</th>
                <th>Assignment</th>
                <th className="text-right">Action</th>
              </tr>
            </thead>
            <tbody>
              {tickets.map((ticket) => (
                <tr key={ticket.ticket_id}>
                  <td>
                    <span className="text-body text-muted-foreground">Request #{ticket.request_number}</span>
                    <strong className="block text-body">{ticket.summary}</strong>
                    {itemsLine(ticketItems(ticket)) ? (
                      <strong className="request-list-items block">{itemsLine(ticketItems(ticket))}</strong>
                    ) : null}
                    <span className="muted">{channelLabel(ticket.intake_channel)}</span>
                    <span className="muted block">Created: {new Date(ticket.created_at).toLocaleString()}</span>
                  </td>
                  <td>
                    <Badge variant={statusBadgeVariant(ticket.status)}>{titleCase(ticket.status)}</Badge>
                  </td>
                  <td>{ticket.location || 'not recorded'}</td>
                  <td>
                    <span className="meta-row">
                      <Users size={14} /> Team:{' '}
                      <strong className="text-foreground">
                        {[...new Set((ticket.tasks || []).map((task) => task.team_label || 'not routed'))].join(' · ') || 'not routed'}
                      </strong>
                    </span>
                    <span className="meta-row">
                      <UserRound size={14} /> Assigned to:{' '}
                      <strong className="text-foreground">
                        {[...new Set((ticket.tasks || []).map((task) => task.owner_name || 'no accountable owner'))].join(' · ') || 'no accountable owner'}
                      </strong>
                    </span>
                  </td>
                  <td className="text-right">
                    <Button variant="secondary" onClick={() => setFilter({ ref: ticket.public_ref })}>
                      Open request
                      <ArrowRight size={15} />
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ) : null}

      <div className="pager">
        <span>
          {total === 0 ? '0-0 of 0' : `${rangeStart}-${rangeEnd} of ${total}`}
        </span>
        <div className="flex items-center gap-3">
          <button
            className="pager-button"
            type="button"
            disabled={page <= 1}
            onClick={() => setFilter({ page: String(Math.max(1, page - 1)) })}
          >
            <ChevronLeft size={14} />
            Previous page
          </button>
          <span>Page {Math.max(1, page)}</span>
          <button
            className="pager-button"
            type="button"
            disabled={page >= lastPage}
            onClick={() => setFilter({ page: String(Math.min(lastPage, page + 1)) })}
          >
            Next page
            <ChevronRight size={14} />
          </button>
        </div>
      </div>
    </AppShell>
  );
}

function titleCase(value) {
  return String(value || '')
    .toLowerCase()
    .split('_')
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ');
}

function channelLabel(channel) {
  switch ((channel || '').toUpperCase()) {
    case 'QR_TEXT':
      return 'Typed request';
    case 'QR_RECORDING':
      return 'Recorded message';
    case 'NATIVE_AUDIO':
      return 'Call assistant';
    case 'MANUAL':
      return 'Desk entry';
    default:
      return 'Typed request';
  }
}

/* RequestDetail is the second screen of the workspace flow: breadcrumb, title, tab row and sections.
 * Actions are the same calls as before; only their placement follows the reference. */
function RequestDetail({
  detail,
  busy,
  tab,
  setTab,
  message,
  error,
  reason,
  setReason,
  note,
  setNote,
  noteOpen,
  setNoteOpen,
  actionDialog,
  setActionDialog,
  options,
  setOptions,
  chosenCandidate,
  setChosenCandidate,
  correction,
  setCorrection,
  correctionReason,
  setCorrectionReason,
  onBack,
  onRefresh,
  onAct,
  onAssign,
  onRetry,
  onAIRoute,
  onLoadOptions,
  onSaveNote,
  onSaveCorrection
}) {
  const [activeTaskId, setActiveTaskId] = useState('');
  if (!detail) {
    return (
      <p className="muted" role="status">
        Loading the request…
      </p>
    );
  }

  const tasks = detail.tasks || [];
  const task = tasks.find((entry) => entry.task_id === activeTaskId) || tasks[0];
  const events = detail.events || [];

  return (
    <>
      <button className="crumb" type="button" onClick={onBack}>
        <ArrowLeft size={15} />
        All requests
      </button>

      <div className="detail-title-row">
        <div className="stack">
          <p className="muted m-0">
            Request #{detail.request_number} · Created {new Date(detail.created_at).toLocaleString()}
          </p>
          <h1 className="detail-title">
            <Box size={24} />
            {detail.summary}
          </h1>
          <div className="detail-summary">
            <Badge variant={statusBadgeVariant(detail.status)}>{titleCase(detail.status)}</Badge>
            <span className="meta-row">
              <MapPin size={14} />
              Location: <strong className="text-foreground">{detail.location || 'not recorded'}</strong>
            </span>
            {detail.urgency !== 'ROUTINE' ? (
              <Badge variant={statusBadgeVariant(detail.urgency)}>{titleCase(detail.urgency)}</Badge>
            ) : null}
          </div>
        </div>
        <div className="detail-actions">
          <Button variant="ghost" size="icon" aria-label="Refresh this request" onClick={onRefresh}>
            <RotateCw size={17} />
          </Button>
          {detail.status === 'PENDING_APPROVAL' ? (
            <Button disabled={busy} onClick={() => setActionDialog('approve')}>
              Approve and dispatch
            </Button>
          ) : null}
          {['COMPLETED', 'CLOSED', 'CANCELLED'].includes(detail.status) ? (
            <Button variant="secondary" disabled={busy} onClick={() => setActionDialog('reopen')}>
              Reopen request
            </Button>
          ) : (
            <Button variant="secondary" disabled={busy} onClick={() => setActionDialog('cancel')}>
              Cancel request
            </Button>
          )}
        </div>
      </div>

      {error ? <p className="error-text">{error}</p> : null}
      {message ? <p className="notice">{message}</p> : null}

      <div className="tabs" role="tablist">
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'overview'}
          className={cn('tab', tab === 'overview' ? 'tab-active' : '')}
          onClick={() => setTab('overview')}
        >
          Overview
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={tab === 'activity'}
          className={cn('tab', tab === 'activity' ? 'tab-active' : '')}
          onClick={() => setTab('activity')}
        >
          Activity
          <span className="tab-count">{events.length}</span>
        </button>
      </div>

      {tab === 'overview' ? (
        <>
          <h3 className="detail-section-head">
            <User size={16} />
            Assignment
          </h3>
          <section className="section">
            {tasks.length > 1 ? (
              <div className="task-switch" role="tablist" aria-label="Service tasks">
                {tasks.map((entry, index) => (
                  <button
                    key={entry.task_id}
                    type="button"
                    role="tab"
                    aria-selected={entry.task_id === task?.task_id}
                    className={cn('task-switch-pill', entry.task_id === task?.task_id ? 'task-switch-pill-active' : '')}
                    onClick={() => {
                      setActiveTaskId(entry.task_id);
                      setOptions(null);
                      setCorrection({ taskId: '', summary: '', quantity: '' });
                    }}
                  >
                    Task {index + 1} · {entry.service_label || entry.service_code}
                  </button>
                ))}
              </div>
            ) : null}
            <dl className="detail-list">
              <dt>
                <ClipboardList size={15} />
                Service:
              </dt>
              <dd>{task?.service_label || task?.service_code || 'not routed'}</dd>
              <dt>
                <Box size={15} />
                Items:
              </dt>
              <dd>{itemsLine(task?.items) || 'No item was recorded for this task.'}</dd>
              <dt>
                <UsersRound size={15} />
                Team:
              </dt>
              <dd>{task?.team_label || 'not routed'}</dd>
              <dt>
                <UserRound size={15} />
                Assigned person:
              </dt>
              <dd>{task?.owner_name || 'no accountable owner yet'}</dd>
              <dt>
                <FileText size={15} />
                Instructions:
              </dt>
              <dd>{task?.instructions || 'No instruction was recorded for this request.'}</dd>
            </dl>
            <div className="toolbar-row border-t border-border pt-4">
              <Button variant="secondary" disabled={busy || !task} onClick={() => onLoadOptions(task.task_id)}>
                <UserPlusIcon />
                {task?.owner_name ? 'Change assigned person' : 'Assign a person'}
              </Button>
              {task && !task.owner_name ? (
                <Button variant="secondary" disabled={busy} onClick={() => onRetry(task.task_id)}>
                  Retry automatic assignment
                </Button>
              ) : null}
              <Button variant="secondary" disabled={busy} onClick={onAIRoute}>
                <Sparkles size={15} />
                AI route
              </Button>
              {task ? (
                <Button
                  variant="secondary"
                  disabled={busy}
                  onClick={() =>
                    setCorrection({
                      taskId: task.task_id,
                      summary: task.summary,
                      quantity: (task.items || [])[0]?.quantity ? String((task.items || [])[0].quantity) : ''
                    })
                  }
                >
                  Correct facts
                </Button>
              ) : null}
              {task?.queue_position ? (
                <span className="muted">
                  Queue {task.queue_position}/{task.queue_size}
                  {task.human_attention_required ? ' · flagged for staff review' : ''}
                </span>
              ) : null}
            </div>

            {options ? (
              <div className="task-card">
                <h3 className="m-0 text-h3">Assignment for {options.service_code || 'this task'}</h3>
                <p className="muted m-0">
                  Route team: {options.route_team_label || 'none'} · required skill: {options.required_skill || 'none'} ·
                  zone: {options.zone || 'any'} · task version {options.task_version}
                  {options.retry_after_seconds ? ` · automatic retry in ${options.retry_after_seconds}s` : ''}
                </p>
                <div className="toolbar-row">
                  <Select
                    className="min-w-[260px] flex-1"
                    value={chosenCandidate}
                    onChange={(event) => setChosenCandidate(event.target.value)}
                    aria-label="Eligible people"
                  >
                    <option value="">Eligible people</option>
                    {(options.candidates || []).map((candidate) => (
                      <option key={candidate.staff_id} value={candidate.staff_id}>
                        {candidate.name} · {candidate.reserved}/{candidate.capacity} in queue
                      </option>
                    ))}
                  </Select>
                  <Input
                    className="min-w-[200px] flex-1"
                    value={reason}
                    onChange={(event) => setReason(event.target.value)}
                    placeholder="Reason (required)"
                  />
                  <Button
                    type="button"
                    disabled={busy || !chosenCandidate || !reason.trim()}
                    onClick={() => onAssign(options.task_id)}
                  >
                    Save assignment
                  </Button>
                  <Button variant="secondary" type="button" onClick={() => setOptions(null)}>
                    Cancel
                  </Button>
                </div>
                {(options.excluded || []).length ? (
                  <details>
                    <summary className="disclosure">{(options.excluded || []).length} people cannot take this task</summary>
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
                <h3 className="m-0 text-h3">Correct facts</h3>
                <div className="toolbar-row">
                  <Input
                    className="min-w-[240px] flex-1"
                    value={correction.summary}
                    onChange={(event) => setCorrection({ ...correction, summary: event.target.value })}
                    placeholder="Request summary"
                  />
                  <Input
                    className="max-w-[180px]"
                    value={correction.quantity}
                    onChange={(event) => setCorrection({ ...correction, quantity: event.target.value })}
                    placeholder="Quantity (optional)"
                  />
                  <Input
                    className="min-w-[200px] flex-1"
                    value={correctionReason}
                    onChange={(event) => setCorrectionReason(event.target.value)}
                    placeholder="Reason (required)"
                  />
                  <Button type="button" disabled={busy || !correctionReason.trim()} onClick={onSaveCorrection}>
                    Save correction
                  </Button>
                  <Button
                    variant="secondary"
                    type="button"
                    onClick={() => setCorrection({ taskId: '', summary: '', quantity: '' })}
                  >
                    Cancel
                  </Button>
                </div>
                <p className="muted m-0">
                  Corrections never rewrite the caller's original wording, audio or draft revision: they change the
                  facts the desk and runner act on, with a before/after audit entry.
                </p>
              </div>
            ) : null}
          </section>

          <section className="section detail-media-section">
            <h3 className="detail-card-title">
              <Paperclip size={16} />
              Media &amp; context
            </h3>
            <DeskMediaPanel reference={detail.public_ref} hideHeading />
            <CallArchivePanel reference={detail.public_ref} hideHeading />
            <details className="detail-row-disclosure">
              <summary>
                <FileText size={16} />
                Original message
                <Plus size={16} className="ml-auto" aria-hidden="true" />
              </summary>
              <p className="muted m-0">{detail.transcript || 'No caller text was captured.'}</p>
            </details>
          </section>

          <details className="detail-disclosure">
            <summary>
              <Clock3 size={16} />
              Timing &amp; policy
              <ChevronDown size={16} className="ml-auto" aria-hidden="true" />
            </summary>
            <div className="detail-disclosure-body">
              <p className="m-0">
                Source {detail.source} · channel {detail.intake_channel} · updated{' '}
                {new Date(detail.updated_at).toLocaleString()}
              </p>
              <p className="muted m-0">
                Response and resolution clocks follow the active policy snapshot for this request. The demo policy
                clocks are synthetic.
              </p>
            </div>
          </details>

          <div className="notes-head">
            <h3 className="detail-section-head m-0">
              Staff notes
              <span className="notes-count">{(detail.notes || []).length}</span>
            </h3>
            <Button variant="secondary" type="button" disabled={busy} onClick={() => setNoteOpen(true)}>
              <StickyNote size={15} />
              Add note
            </Button>
          </div>
          {noteOpen ? (
            <div className="note-composer">
              <label className="note-composer-label" htmlFor="desk-note">
                Add a staff-only note
              </label>
              <textarea
                id="desk-note"
                className="note-textarea"
                rows={4}
                value={note}
                onChange={(event) => setNote(event.target.value)}
                placeholder="What does the next staff member need to know?"
              />
              <div className="note-composer-actions">
                <button
                  className="note-discard"
                  type="button"
                  onClick={() => {
                    setNote('');
                    setNoteOpen(false);
                  }}
                >
                  Discard note
                </button>
                <Button type="button" disabled={!note.trim() || busy} onClick={onSaveNote}>
                  Save note
                </Button>
              </div>
            </div>
          ) : null}
          {(detail.notes || []).length === 0 ? (
            noteOpen ? null : <p className="muted m-0">No staff note has been added to this request.</p>
          ) : (
            <div className="notes-list">
              {(detail.notes || []).map((entry) => (
                <div key={entry.note_id || entry.created_at} className="note">
                  <span className="note-head">
                    {entry.author_name || 'Desk staff'}
                    <span className="note-time">{new Date(entry.created_at).toLocaleString()}</span>
                  </span>
                  <p className="m-0">{entry.body}</p>
                </div>
              ))}
            </div>
          )}
        </>
      ) : (
        <section className="section">
          <ul className="timeline">
            {events.length === 0 ? (
              <li className="muted">No event has been recorded for this request yet.</li>
            ) : (
              events.map((event, index) => (
                <li key={index}>
                  <span className="mono">{new Date(event.created_at).toLocaleString()}</span> {event.event_type}
                </li>
              ))
            )}
          </ul>
          <p className="muted m-0">
            Activity is append-only. Corrections, owner changes and runner actions each keep their own audit entry, and
            the caller's original media and text stay unchanged.
          </p>
        </section>
      )}

      {actionDialog ? (
        <Modal
          title={actionTitle(actionDialog)}
          description="This action is saved with your staff identity and the current request version."
          onClose={() => setActionDialog('')}
        >
          <div className="modal-body action-dialog-body">
            {actionDialog === 'cancel' || actionDialog === 'close' ? (
              <label className="field">
                <span>Reason (required)</span>
                <textarea
                  className="action-reason"
                  rows={4}
                  value={reason}
                  onChange={(event) => setReason(event.target.value)}
                  autoFocus
                />
              </label>
            ) : (
              <p className="muted m-0">
                {actionDialog === 'reopen'
                  ? 'Reopening returns the request to the open workspace; its history and original words stay unchanged.'
                  : 'Approving dispatches the request with the current roster and routing policy.'}
              </p>
            )}
            {actionDialog === 'cancel' || actionDialog === 'close' ? (
              <p className="muted m-0">
                {actionDialog === 'close'
                  ? 'Closing records the reason on the request history. Nothing about the caller\u2019s original words or audio changes.'
                  : 'Cancelling records the reason on the request history. Nothing about the caller\u2019s original words or audio changes.'}
              </p>
            ) : null}
          </div>
          <ModalActions>
            {actionDialog === 'cancel' ? (
              <button className="action-dialog-link" type="button" onClick={() => setActionDialog('close')}>
                Close instead
              </button>
            ) : null}
            <Button variant="secondary" type="button" onClick={() => setActionDialog('')}>
              Cancel
            </Button>
            <Button
              type="button"
              disabled={busy || ((actionDialog === 'cancel' || actionDialog === 'close') && !reason.trim())}
              onClick={() => onAct(actionDialog)}
            >
              {actionTitle(actionDialog) === 'Cancel request'
                ? 'Confirm cancel'
                : actionDialog === 'close'
                  ? 'Confirm close'
                  : actionDialog === 'reopen'
                    ? 'Confirm reopen'
                    : 'Approve and dispatch'}
            </Button>
          </ModalActions>
        </Modal>
      ) : null}
    </>
  );
}

function actionTitle(action) {
  switch (action) {
    case 'cancel':
      return 'Cancel request';
    case 'close':
      return 'Close request';
    case 'reopen':
      return 'Reopen request';
    case 'approve':
      return 'Approve and dispatch';
    default:
      return 'Request action';
  }
}

// The assign action uses the same glyph as the reference button; kept local so the icon set stays explicit.
function UserPlusIcon() {
  return <UserRound size={15} />;
}
