import { useCallback, useEffect, useState } from 'react';
import { ChevronDown, ChevronRight, Clock3, MapPin, Package, RefreshCw } from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Textarea } from '../components/ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';
import { DeskMediaPanel } from '../shell/MediaPanel.jsx';

/* U13 runner console, measured from 05-runner/demo-only: task-assigned-actions, task-in_progress-actions,
 * held-task and completed-history.
 *
 * The open work is a titled section ("In progress", "Next task") with full task cards: request number and
 * status badge, title, Location/Service/Queue facts, a Media and context box, then the action that is legal
 * for the state. On hold and Completed stay as folds, and the footer says only that the page auto-refreshes.
 */
export default function RunnerConsole() {
  const [tasks, setTasks] = useState([]);
  const [completed, setCompleted] = useState([]);
  const [notes, setNotes] = useState({});
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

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

  useEffect(() => {
    const timer = window.setInterval(load, 15000);
    return () => window.clearInterval(timer);
  }, [load]);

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
  const nextTask = queued[0];
  const restQueued = queued.slice(1);

  const setNoteFor = (taskId, value) => setNotes((current) => ({ ...current, [taskId]: value }));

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
        <section className="runner-empty">
          <h3 className="runner-section-title">Queue clear</h3>
          <p className="muted m-0">
            Nothing is assigned to you right now. Work appears here as soon as the desk assigns it.
          </p>
        </section>
      ) : null}

      {inProgress.length > 0 ? (
        <section className="runner-section">
          <h3 className="runner-section-title">In progress</h3>
          {inProgress.map((task) => (
            <RunnerTaskCard
              key={task.task_id}
              task={task}
              mode="active"
              busy={busy}
              note={notes[task.task_id] || ''}
              setNote={(value) => setNoteFor(task.task_id, value)}
              act={act}
            />
          ))}
        </section>
      ) : null}

      {nextTask ? (
        <section className="runner-section">
          <h3 className="runner-section-title">Next task</h3>
          <RunnerTaskCard
            task={nextTask}
            mode="queued"
            busy={busy}
            note={notes[nextTask.task_id] || ''}
            setNote={(value) => setNoteFor(nextTask.task_id, value)}
            act={act}
          />
        </section>
      ) : null}

      {restQueued.length > 0 ? (
        <section className="runner-section">
          <h3 className="runner-section-title">Queued</h3>
          {restQueued.map((task) => (
            <RunnerTaskCard
              key={task.task_id}
              task={task}
              mode="queued"
              busy={busy}
              note={notes[task.task_id] || ''}
              setNote={(value) => setNoteFor(task.task_id, value)}
              act={act}
            />
          ))}
        </section>
      ) : null}

      <FoldGroup title={`On hold (${onHold.length})`}>
        {onHold.length === 0 ? (
          <p className="muted m-0">Nothing is on hold.</p>
        ) : (
          onHold.map((task) => (
            <RunnerTaskCard
              key={task.task_id}
              task={task}
              mode="hold"
              busy={busy}
              note={notes[task.task_id] || ''}
              setNote={(value) => setNoteFor(task.task_id, value)}
              act={act}
            />
          ))
        )}
      </FoldGroup>

      <FoldGroup title={`Completed tasks (${completed.length})`}>
        {completed.length === 0 ? (
          <p className="muted m-0">No completed task yet.</p>
        ) : (
          <ul className="runner-history">
            {completed.map((task) => (
              <li key={task.task_id}>
                <div className="min-w-0">
                  <span className="text-caption text-muted-foreground">Request #{task.request_number}</span>
                  <strong className="block text-body">{task.summary}</strong>
                  <span className="muted">
                    {task.location_label || 'no location'} · {task.service_label || task.service_code}
                  </span>
                </div>
                <div className="text-right">
                  <Badge variant={statusBadgeVariant(task.assignment_state)}>
                    {task.assignment_state?.replace(/_/g, ' ')}
                  </Badge>
                  <span className="muted block">
                    {task.resolved_at
                      ? `Closed ${new Date(task.resolved_at).toLocaleString()}`
                      : `Ended ${new Date(task.assigned_at).toLocaleString()}`}
                  </span>
                </div>
              </li>
            ))}
          </ul>
        )}
      </FoldGroup>

      <p className="muted m-0">Updates automatically every 15 seconds.</p>
    </AppShell>
  );
}

// A fold keeps its heading visible whether it holds work or not, like the reference On hold / Completed rows.
function FoldGroup({ title, children }) {
  const [open, setOpen] = useState(false);
  return (
    <section className="runner-fold">
      <button className="fold" type="button" aria-expanded={open} onClick={() => setOpen((current) => !current)}>
        {open ? <ChevronDown size={15} /> : <ChevronRight size={15} />}
        {title}
      </button>
      {open ? <div className="runner-fold-body">{children}</div> : null}
    </section>
  );
}

// RunnerTaskCard follows the reference task screen: numbered header, title, facts, Media and context box,
// the legal primary action, a More actions disclosure with the reason field, and the assigned timestamp.
function RunnerTaskCard({ task, mode, busy, note, setNote, act }) {
  const [moreOpen, setMoreOpen] = useState(false);
  const canStart = Boolean(task.can_start);
  return (
    <article className="runner-task">
      <div className="runner-task-top">
        <span className="runner-req">Request #{task.request_number}</span>
        <Badge variant={statusBadgeVariant(task.assignment_state)}>
          {task.assignment_state?.replace(/_/g, ' ')}
        </Badge>
      </div>

      <h4 className="runner-task-title">{task.summary}</h4>

      <dl className="runner-facts">
        <div>
          <dt>
            <MapPin size={15} />
            Location:
          </dt>
          <dd>{task.location_label || 'no location'}</dd>
        </div>
        <div>
          <dt>
            <Package size={15} />
            Service:
          </dt>
          <dd>{task.service_label || task.service_code}</dd>
        </div>
        {task.queue_position ? (
          <div>
            <dt>
              <Clock3 size={15} />
              Queue:
            </dt>
            <dd>
              {task.queue_position} of {task.queue_size}
            </dd>
          </div>
        ) : null}
      </dl>

      <div className="runner-media">
        <p className="runner-media-title">Media &amp; context</p>
        <DeskMediaPanel reference={task.public_ref} />
      </div>

      <hr className="runner-divider" />

      {mode === 'queued' ? (
        <div className="runner-primary-row">
          <Button
            type="button"
            disabled={busy || !canStart}
            title={canStart ? 'Start this task' : 'Another task in your queue is ahead of this one'}
            onClick={() => act(task.task_id, 'start')}
          >
            Start task
          </Button>
        </div>
      ) : null}

      {mode === 'active' ? (
        <>
          <label className="field">
            <span className="text-foreground">Completion note (required to resolve)</span>
            <Textarea
              rows={3}
              value={note}
              onChange={(event) => setNote(event.target.value)}
              placeholder="What was delivered or resolved?"
            />
          </label>
          <div className="runner-primary-row">
            <Button
              type="button"
              disabled={busy || !note.trim()}
              title="A resolution needs a completion note"
              onClick={() => act(task.task_id, 'resolve')}
            >
              Mark resolved
            </Button>
          </div>
        </>
      ) : null}

      {mode === 'hold' ? (
        <>
          <div className="runner-primary-row">
            <Button type="button" disabled={busy} onClick={() => act(task.task_id, 'resume')}>
              Resume task
            </Button>
          </div>
          <p className="muted m-0">This task is on hold. Resume it when you are ready to continue.</p>
        </>
      ) : null}

      {mode !== 'hold' ? (
        <>
          <hr className="runner-divider" />
          <button
            className="runner-more-toggle"
            type="button"
            aria-expanded={moreOpen}
            onClick={() => setMoreOpen((current) => !current)}
          >
            More actions
            <ChevronDown size={14} className={moreOpen ? 'rotate-180' : ''} />
          </button>
          {moreOpen ? (
            <div className="runner-more">
              {mode === 'queued' ? (
                <Button variant="secondary" type="button" disabled={busy} onClick={() => act(task.task_id, 'hold')}>
                  Put on hold
                </Button>
              ) : null}
              <label className="field">
                <span className="text-foreground">Reason for this action (required)</span>
                <Textarea
                  rows={3}
                  value={note}
                  onChange={(event) => setNote(event.target.value)}
                  placeholder="Explain why you cannot continue"
                />
              </label>
              <Button
                variant="secondary"
                type="button"
                disabled={busy || !note.trim()}
                onClick={() => act(task.task_id, 'unable')}
              >
                Unable to serve
              </Button>
            </div>
          ) : null}
        </>
      ) : null}

      <p className="runner-assigned">Assigned: {new Date(task.assigned_at).toLocaleString()}</p>
    </article>
  );
}
