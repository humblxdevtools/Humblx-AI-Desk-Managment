import { useCallback, useEffect, useState } from 'react';
import { ChevronDown, ChevronRight, ListChecks, MapPin, PauseCircle, RefreshCw } from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Input } from '../components/ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';

/* U13 runner console, rebuilt from 05-runner/pages/desktop.
 *
 * The reference screen is a queue, not a table: an eyebrow, the task count beside the title, one summary strip
 * of counts, the open work first, then collapsed On hold and Completed folds, and a note that the page refreshes
 * on its own. Start only advances the queue head and every mutation carries an audited reason.
 */
export default function RunnerConsole() {
  const [tasks, setTasks] = useState([]);
  const [completed, setCompleted] = useState([]);
  const [note, setNote] = useState('');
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
      const result = await api.runnerAction(taskId, action, { reason: note });
      setTasks(result.tasks || []);
      if (result.completed) setCompleted(result.completed);
      setNote('');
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
          note={note}
          setNote={setNote}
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
          note={note}
          setNote={setNote}
          act={act}
          mode="queued"
          defaultOpen
        />
      ) : null}

      <TaskGroup
        title={`On hold (${onHold.length})`}
        tasks={onHold}
        busy={busy}
        note={note}
        setNote={setNote}
        act={act}
        mode="hold"
      />

      <TaskGroup
        title={`Completed tasks (${completed.length})`}
        tasks={completed}
        busy={busy}
        note={note}
        setNote={setNote}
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
    <section className="section gap-2">
      <button className="fold" type="button" aria-expanded={open} onClick={() => setOpen((current) => !current)}>
        {open ? <ChevronDown size={16} /> : <ChevronRight size={16} />}
        {title}
      </button>

      {open && tasks.length === 0 ? <p className="muted m-0">Nothing in this group.</p> : null}

      {open && tasks.length > 0 ? (
        <ul className="ticket-list">
          {tasks.map((task) => (
            <li key={task.task_id}>
              <div>
                <div className="flex flex-wrap items-center gap-2">
                  <strong>
                    #{task.request_number} · {task.service_label || task.service_code}
                  </strong>
                  <Badge variant={statusBadgeVariant(task.assignment_state)}>
                    {task.assignment_state?.replace(/_/g, ' ')}
                  </Badge>
                  {task.urgency !== 'ROUTINE' ? (
                    <Badge variant={statusBadgeVariant(task.urgency)}>{task.urgency.replace(/_/g, ' ')}</Badge>
                  ) : null}
                </div>
                <p className="m-0">{task.summary}</p>
                <span className="meta-row">
                  <MapPin size={14} />
                  {task.location_label || 'no location'}
                  {task.queue_position ? ` · queue ${task.queue_position}/${task.queue_size}` : ''}
                </span>
                <p className="muted m-0">
                  {(task.items || [])
                    .map((item) => `${item.quantity} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`)
                    .join(', ') || 'no item'}
                </p>
                {task.instructions ? <p className="muted m-0">Instructions: {task.instructions}</p> : null}
                {mode === 'history' ? (
                  <p className="muted m-0">
                    {task.resolved_at
                      ? `Closed ${new Date(task.resolved_at).toLocaleString()}`
                      : `Ended ${new Date(task.assigned_at).toLocaleString()}`}
                  </p>
                ) : null}
              </div>

              {mode !== 'history' ? (
                <div className="stack min-w-[210px]">
                  {mode === 'queued' ? (
                    <Button
                      type="button"
                      disabled={busy || !task.can_start}
                      onClick={() => act(task.task_id, 'start')}
                      title={task.can_start ? 'Start this task' : 'Another task in your queue is ahead of this one'}
                    >
                      {task.can_start ? 'Start' : 'Wait for the queue head'}
                    </Button>
                  ) : null}

                  {mode === 'active' ? (
                    <>
                      <Input
                        value={note}
                        onChange={(event) => setNote(event.target.value)}
                        placeholder="Completion note"
                        aria-label="Completion note"
                      />
                      <Button type="button" disabled={busy} onClick={() => act(task.task_id, 'resolve')}>
                        Resolve
                      </Button>
                      <Button variant="secondary" type="button" disabled={busy} onClick={() => act(task.task_id, 'hold')}>
                        Hold
                      </Button>
                      <Button
                        variant="secondary"
                        type="button"
                        disabled={busy || !note.trim()}
                        title="Unable and Stand down need a reason"
                        onClick={() => act(task.task_id, 'unable')}
                      >
                        Unable
                      </Button>
                    </>
                  ) : null}

                  {mode === 'hold' ? (
                    <span className="muted inline-flex items-center gap-1.5">
                      <PauseCircle size={15} />
                      Held with a reason. The desk can reassign it.
                    </span>
                  ) : null}
                </div>
              ) : null}
            </li>
          ))}
        </ul>
      ) : null}
    </section>
  );
}
