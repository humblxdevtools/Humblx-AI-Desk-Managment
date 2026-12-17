import { useCallback, useEffect, useState } from 'react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';

// U13: the runner console. Start only advances the queue head, one task runs at a time, and every
// mutation carries an audited reason.
export default function RunnerConsole() {
  const [tasks, setTasks] = useState([]);
  const [note, setNote] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const result = await api.runnerTasks();
      setTasks(result.tasks || []);
      setError('');
    } catch (err) {
      setError(err.message);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const act = async (taskId, action) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.runnerAction(taskId, action, { reason: note });
      setTasks(result.tasks || []);
      setNote('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const active = tasks.filter((task) => task.assignment_state === 'IN_PROGRESS');
  const queued = tasks.filter((task) => task.assignment_state !== 'IN_PROGRESS');

  return (
    <AppShell title="My tasks">
      {error ? <p className="error-text">{error}</p> : null}

      <section className="card">
        <h2>In progress {active.length ? `(${active.length})` : ''}</h2>
        {active.length === 0 ? (
          <p className="muted">Nothing started. Start the head of your queue when you begin the work.</p>
        ) : (
          <TaskList tasks={active} busy={busy} note={note} setNote={setNote} act={act} showStart={false} />
        )}
      </section>

      <section className="card">
        <h2>Queue {queued.length ? `(${queued.length})` : ''}</h2>
        {queued.length === 0 ? (
          <p className="muted">Your queue is clear. One request completes only when its own task is resolved.</p>
        ) : (
          <TaskList tasks={queued} busy={busy} note={note} setNote={setNote} act={act} showStart />
        )}
      </section>
    </AppShell>
  );
}

function TaskList({ tasks, busy, note, setNote, act, showStart }) {
  return (
    <ul className="ticket-list">
      {tasks.map((task) => (
        <li key={task.task_id}>
          <div>
            <strong>
              #{task.request_number} · {task.service_label || task.service_code} · {task.assignment_state}
            </strong>
            <p className="muted">
              {task.summary} · {task.location_label || 'no location'} · {task.urgency}
              {task.queue_position ? ` · queue ${task.queue_position}/${task.queue_size}` : ''}
            </p>
            <p className="muted">
              {(task.items || []).map((item) => `${item.quantity} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`).join(', ') ||
                'no item'}
            </p>
            {task.instructions ? <p className="muted">Instructions: {task.instructions}</p> : null}
          </div>
          <div className="stack">
            {showStart ? (
              <button className="button" type="button" disabled={busy || !task.can_start} onClick={() => act(task.task_id, 'start')}>
                {task.can_start ? 'Start' : 'Wait for the queue head'}
              </button>
            ) : null}
            {!showStart ? (
              <>
                <input value={note} onChange={(event) => setNote(event.target.value)} placeholder="Completion note" />
                <button className="button" type="button" disabled={busy} onClick={() => act(task.task_id, 'resolve')}>
                  Resolve
                </button>
                <button className="button button-secondary" type="button" disabled={busy} onClick={() => act(task.task_id, 'hold')}>
                  Hold
                </button>
              </>
            ) : null}
          </div>
        </li>
      ))}
    </ul>
  );
}
