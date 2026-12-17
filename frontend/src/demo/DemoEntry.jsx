import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';

// U01 in docs/UI-SPEC.md: the guarded synthetic role entry. Gate M0 renders real seeded site counts
// and the approved role list; role sessions themselves arrive with gate M1.
export default function DemoEntry() {
  const [state, setState] = useState({ status: 'loading' });
  const [runner, setRunner] = useState('');

  useEffect(() => {
    let cancelled = false;
    fetch('/api/v1/demo')
      .then(async (response) => {
        const body = await response.json();
        if (cancelled) return;
        if (!response.ok) {
          setState({ status: 'error', error: body.error || response.statusText });
          return;
        }
        setState({ status: 'ready', data: body });
      })
      .catch((error) => {
        if (!cancelled) setState({ status: 'error', error: error.message });
      });
    return () => {
      cancelled = true;
    };
  }, []);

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
          <p className="muted">
            Start the local stack (PostgreSQL, migrations, seed, Go service) before opening /demo.
          </p>
        </section>
      </main>
    );
  }

  const { site, roles, notice, build } = state.data;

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

      <section className="grid">
        {roles.map((entry) => {
          const isRunner = entry.role === 'RUNNER';
          return (
            <article key={entry.role} className="card role-card">
              <h2>{titleFor(entry.role)}</h2>
              <p className="muted">{entry.reason}</p>
              {isRunner ? (
                <label className="field">
                  <span>Runner identity — pending tasks</span>
                  <select value={runner} onChange={(event) => setRunner(event.target.value)}>
                    <option value="">Select a runner once gate M1 mounts the API</option>
                  </select>
                </label>
              ) : null}
              <button className="button" type="button" disabled title={entry.reason}>
                Enter workspace
              </button>
            </article>
          );
        })}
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
          Counts come from the seeded PostgreSQL demo database. No request, task or delivery exists yet.
        </p>
        <Link className="button button-secondary" to="/login">
          Staff sign-in (gate M1)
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
