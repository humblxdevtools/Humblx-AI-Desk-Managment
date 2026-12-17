import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';
import { api, setStaffSession } from '../lib/api.js';

// U01: guarded synthetic role entry with real seeded identities and real runner task counts.
export default function DemoEntry() {
  const navigate = useNavigate();
  const [state, setState] = useState({ status: 'loading' });
  const [runner, setRunner] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    api
      .demo()
      .then((data) => {
        if (!cancelled) setState({ status: 'ready', data });
      })
      .catch((err) => {
        if (!cancelled) setState({ status: 'error', error: err.message });
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const enter = async (role) => {
    setBusy(true);
    setError('');
    try {
      const session = await api.demoSession(role, role === 'RUNNER' ? Number(runner) : 0);
      setStaffSession(session);
      navigate(role === 'RUNNER' ? '/runner' : role === 'ADMIN' ? '/admin' : '/operator/tickets');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  if (state.status === 'loading') {
    return (
      <main className="page">
        <p className="muted">Loading synthetic demo context…</p>
      </main>
    );
  }

  if (state.status === 'error') {
    return (
      <main className="page">
        <section className="card card-error">
          <h1>Demo entry unavailable</h1>
          <p className="mono">{state.error}</p>
          <p className="muted">Start the local stack (PostgreSQL, migrations, seed, service) before opening /demo.</p>
        </section>
      </main>
    );
  }

  const { site, roles, runners, notice, build } = state.data;

  return (
    <main className="page">
      <header className="page-head">
        <div>
          <p className="eyebrow">Hospital AI Desk · synthetic demo</p>
          <h1>Choose a workspace</h1>
        </div>
        <span className="badge badge-synthetic">Synthetic only</span>
      </header>

      <p className="notice">{notice}</p>
      {error ? <p className="error-text">{error}</p> : null}

      <section className="grid">
        {roles.map((entry) => (
          <article key={entry.role} className="card role-card">
            <h2>{titleFor(entry.role)}</h2>
            <p className="muted">
              {entry.role === 'RUNNER'
                ? 'Runs the assigned queue: Start, Hold, Unable, Resolve.'
                : 'Site-scoped desk workspace with real permissions.'}
            </p>
            {entry.role === 'RUNNER' ? (
              <label className="field">
                <span>Runner identity — pending tasks</span>
                <select value={runner} onChange={(event) => setRunner(event.target.value)}>
                  <option value="">Choose the person who will work this queue</option>
                  {[...runners]
                    .sort((a, b) => (b.pending_tasks || 0) - (a.pending_tasks || 0))
                    .map((option) => (
                      <option key={option.staff_id} value={option.staff_id}>
                        {option.name} ({option.pending_tasks}){option.team_label ? ` · ${option.team_label}` : ''}
                      </option>
                    ))}
                </select>
              </label>
            ) : null}
            <button
              type="button"
              className="button"
              disabled={busy}
              title={
                entry.role === 'RUNNER' && !runner
                  ? 'Pick a runner identity first: the workspace opens as that actual person'
                  : undefined
              }
              onClick={() => {
                if (entry.role === 'RUNNER' && !runner) {
                  setError('Choose a runner identity first. The runner workspace opens as that actual person, with their own queue.');
                  return;
                }
                enter(entry.role);
              }}
            >
              Enter workspace
            </button>
          </article>
        ))}
      </section>

      <section className="card">
        <h2>Seeded synthetic site</h2>
        <dl className="facts">
          <div>
            <dt>Site</dt>
            <dd>
              {site.name} <span className="mono">({site.code})</span>
            </dd>
          </div>
          <div>
            <dt>Active locations</dt>
            <dd>{site.locations}</dd>
          </div>
          <div>
            <dt>Catalog services</dt>
            <dd>{site.services}</dd>
          </div>
          <div>
            <dt>Active teams</dt>
            <dd>{site.active_teams}</dd>
          </div>
        </dl>
        <p className="muted">
          Counts and the runner list come from the seeded PostgreSQL demo database. Entering a role issues a real
          site-scoped session; nothing is faked and no physical delivery is represented.
        </p>
        <Link className="button button-secondary" to="/login">
          Staff sign-in with a local credential
        </Link>
      </section>

      <BuildFooter build={build} />
    </main>
  );
}

function titleFor(role) {
  switch (role) {
    case 'ADMIN':
      return 'Admin';
    case 'OPERATOR':
      return 'Operator';
    case 'SUPERVISOR':
      return 'Supervisor';
    case 'RUNNER':
      return 'Runner';
    default:
      return role;
  }
}
