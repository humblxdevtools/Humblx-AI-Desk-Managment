import { useCallback, useEffect, useState } from 'react';
import { Check, ChevronDown, ChevronRight, Clock3, ListChecks, MapPin, Package, PauseCircle, RefreshCw } from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Textarea } from '../components/ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';
import { DeskMediaPanel } from '../shell/MediaPanel.jsx';

/* U13 runner console, rebuilt from 05-runner/pages/desktop.
 *
 * The reference screen is a queue, not a table: an eyebrow, the task count beside the title, one summary strip
 * of counts, the open work first, then collapsed On hold and Completed folds, and a note that the page refreshes
 * on its own. Start only advances the queue head and every mutation carries an audited reason.
 */
export default function RunnerConsole() {
  const [tasks, setTasks] = useState([]);
  const [completed, setCompleted] = useState([]);
  const [notes, setNotes] = useState({});
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [autoRefresh, setAutoRefresh] = useState(true);

  const load = useCallback(async () => {
    try {
      const result = await api.runnerTasks();
      setTasks(result.tasks || []);
      setCompleted(result.completed || []);
      setError('');
    } catch (err) {
      setError(err.message);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  // The reference states that the queue updates on its own; it does, every fifteen seconds.
  useEffect(() => {
    if (!autoRefresh) return undefined;
    const timer = window.setInterval(load, 15000);
    return () => window.clearInterval(timer);
  }, [autoRefresh, load]);

  const act = async (taskId, action) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.runnerAction(taskId, action, { reason: notes[taskId] || '' });
      setTasks(result.tasks || []);
      if (result.completed) setCompleted(result.completed);
      setNotes((current) => ({ ...current, [taskId]: '' }));
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const inProgress = tasks.filter((task) => task.assignment_state === 'IN_PROGRESS');
  const queued = tasks.filter((task) => task.assignment_state !== 'IN_PROGRESS' && task.assignment_state !== 'ON_HOLD');
  const onHold = tasks.filter((task) => task.assignment_state === 'ON_HOLD');

  return (
    <AppShell title="My tasks">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="stack">
          <p className="eyebrow">Your work</p>
          <h2 className="page-title">My tasks {tasks.length}</h2>
          <p className="page-lede">Start the next task, finish it, then move through your queue.</p>
        </div>
        <Button variant="secondary" type="button" onClick={load} disabled={busy}>
          <RefreshCw size={15} />
          Refresh
        </Button>
      </div>

      {error ? <p className="error-text">{error}</p> : null}

      <div className="queue-summary">
        <span>
          <strong>{inProgress.length}</strong> in progress
        </span>
        <span className="queue-sep" aria-hidden="true" />
        <span>
          <strong>{queued.length}</strong> queued
        </span>
        <span className="queue-sep" aria-hidden="true" />
        <span>
          <strong>{onHold.length}</strong> on hold
        </span>
      </div>

      {tasks.length === 0 ? (
        <section className="section items-center text-center">
          <ListChecks size={28} className="text-muted-foreground" />
          <h3 className="m-0 text-h3">Your queue is clear</h3>
          <p className="muted m-0">
            Nothing is assigned to you right now. Work appears here as soon as the desk assigns it, and this page
            refreshes on its own.
          </p>
        </section>
      ) : null}

      {inProgress.length > 0 ? (
        <TaskGroup
          title={`In progress (${inProgress.length})`}
          tasks={inProgress}
          busy={busy}
          note={notes}
          setNote={setNotes}
          act={act}
          mode="active"
          defaultOpen
        />
      ) : null}

      {queued.length > 0 ? (
        <TaskGroup
          title={`Queued (${queued.length})`}
          tasks={queued}
          busy={busy}
          note={notes}
          setNote={setNotes}
          act={act}
          mode="queued"
          defaultOpen
        />
      ) : null}

      <TaskGroup
        title={`On hold (${onHold.length})`}
        tasks={onHold}
        busy={busy}
          note={notes}
          setNote={setNotes}
        act={act}
        mode="hold"
      />

      <TaskGroup
        title={`Completed tasks (${completed.length})`}
        tasks={completed}
        busy={busy}
          note={notes}
          setNote={setNotes}
        act={act}
        mode="history"
      />

      <p className="muted m-0">
        Updates automatically every 15 seconds. Start acknowledges the head of your queue; Resolve, Hold, Unable and
        Stand down each keep their own audit entry and reason.
      </p>

      <label className="flex items-center gap-2 text-body text-muted-foreground">
        <input
          type="checkbox"
          checked={autoRefresh}
          onChange={(event) => setAutoRefresh(event.target.checked)}
        />
        Keep refreshing this page while it is open
      </label>
    </AppShell>
  );
}

function TaskGroup({ title, tasks, busy, note, setNote, act, mode, defaultOpen = false }) {
  const [open, setOpen] = useState(defaultOpen);
  return (
    <section className="section runner-group">
      <button className="fold" type="button" aria-expanded={open} onClick={() => setOpen((current) => !current)}>
        {open ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
        {title}
      </button>
      {open && tasks.length === 0 ? <p className="muted m-0">Nothing in this group.</p> : null}
      {open && tasks.length > 0 ? (
        <ul className="ticket-list">
          {tasks.map((task) => <TaskCard key={task.task_id} task={task} busy={busy} note={note[task.task_id] || ''} setNote={(value) => setNote((current) => ({ ...current, [task.task_id]: value }))} act={act} mode={mode} />)}
        </ul>
      ) : null}
    </section>
  );
}

// A task card carries the same reference detail hierarchy as the runner's opened task: request title and
// badges, location/service/queue facts, media, then the action that is actually legal for its current state.
function TaskCard({ task, busy, note, setNote, act, mode }) {
  const [more, setMore] = useState(false);
  const [expanded, setExpanded] = useState(mode === 'active' || mode === 'hold');
  return (
    <li className="runner-task-card">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <span className="text-secondary text-muted-foreground">Request #{task.request_number}</span>
        <div className="flex gap-2">
          <Badge variant={statusBadgeVariant(task.assignment_state)}>{task.assignment_state?.replace(/_/g, ' ')}</Badge>
          {task.urgency !== 'ROUTINE' ? <Badge variant="alert">{task.urgency.replace(/_/g, ' ')}</Badge> : null}
        </div>
      </div>
      <h3 className="runner-task-title">{task.summary}</h3>
      <dl className="runner-facts">
        <div><dt><MapPin size={14} />Location:</dt><dd>{task.location_label || 'no location'}</dd></div>
        <div><dt><Package size={14} />Service:</dt><dd>{task.service_label || task.service_code}</dd></div>
        {task.queue_position ? <div><dt><Clock3 size={14} />Queue:</dt><dd>{task.queue_position} of {task.queue_size}</dd></div> : null}
      </dl>

      <button className="disclosure" type="button" aria-expanded={expanded} onClick={() => setExpanded((current) => !current)}>
        {expanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />} Task details &amp; media
      </button>
      {expanded ? (
        <div className="runner-detail">
          <p className="m-0">{(task.items || []).map((item) => `${item.quantity} Ã— ${item.name}${item.unit ? ` (${item.unit})` : ''}`).join(', ') || 'no item'}</p>
          {task.instructions ? <p className="muted m-0">Instructions: {task.instructions}</p> : null}
          <DeskMediaPanel reference={task.public_ref} />
        </div>
      ) : null}

      {mode === 'queued' ? (
        <div className="runner-actions">
          <Button type="button" disabled={busy || !task.can_start} onClick={() => act(task.task_id, 'start')} title={task.can_start ? 'Start this task' : 'Another task in your queue is ahead of this one'}>
            {task.can_start ? 'Start task' : 'Wait for the queue head'}
          </Button>
          <Button variant="secondary" type="button" disabled={busy} onClick={() => act(task.task_id, 'hold')}>Put on hold</Button>
        </div>
      ) : null}

      {mode === 'active' ? (
        <>
          <label className="field"><span>Completion note (required to resolve)</span><Textarea rows={2} value={note} onChange={(event) => setNote(event.target.value)} placeholder="What was delivered or resolved?" /></label>
          <div className="runner-actions"><Button type="button" disabled={busy || !note.trim()} onClick={() => act(task.task_id, 'resolve')}><Check size={16} />Mark resolved</Button></div>
          <button className="disclosure" type="button" aria-expanded={more} onClick={() => setMore((current) => !current)}>More actions {more ? <ChevronDown size={14} /> : <ChevronRight size={14} />}</button>
          {more ? <div className="runner-actions"><Button variant="secondary" type="button" disabled={busy} onClick={() => act(task.task_id, 'hold')}>Put on hold</Button><Button variant="secondary" type="button" disabled={busy || !note.trim()} onClick={() => act(task.task_id, 'unable')}>Unable to serve</Button></div> : null}
          <p className="muted m-0">Assigned: {new Date(task.assigned_at).toLocaleString()}</p>
        </>
      ) : null}

      {mode === 'hold' ? (
        <>
          <label className="field"><span>Completion note (required to resolve)</span><Textarea rows={2} value={note} onChange={(event) => setNote(event.target.value)} placeholder="What was delivered or resolved?" /></label>
          <div className="runner-actions"><Button type="button" disabled={busy} onClick={() => act(task.task_id, 'resume')}>Resume task</Button><Button variant="secondary" type="button" disabled={busy || !note.trim()} onClick={() => act(task.task_id, 'resolve')}>Mark resolved</Button></div>
          <p className="muted m-0"><PauseCircle size={14} /> Held with a reason. Resume it when you are ready.</p>
        </>
      ) : null}

      {mode === 'history' ? <p className="muted m-0">{task.resolved_at ? `Closed ${new Date(task.resolved_at).toLocaleString()}` : `Ended ${new Date(task.assigned_at).toLocaleString()}`}</p> : null}
    </li>
  );
}
