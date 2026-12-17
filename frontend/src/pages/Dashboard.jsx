import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';

// U15: persisted-timestamp metrics only. Each metric opens the matching requests instead of a chart
// that would decorate the numbers.
export default function Dashboard() {
  const [counts, setCounts] = useState(null);
  const [error, setError] = useState('');

  const load = useCallback(async () => {
    try {
      const result = await api.dashboard();
      setCounts(result.counts);
      setError('');
    } catch (err) {
      setError(err.message);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const cards = counts
    ? [
        { label: 'All requests', value: counts.total, to: '/operator/tickets', note: 'every site request' },
        { label: 'Open', value: counts.total - counts.completed, to: '/operator/tickets?attention=open', note: 'not completed or closed' },
        { label: 'Pending approval', value: counts.pending_approval, to: '/operator/tickets?attention=pending_approval', note: 'flagged for staff review' },
        { label: 'Unassigned tasks', value: counts.unassigned_tasks, to: '/operator/tickets?attention=unassigned', note: 'no eligible owner yet' },
        { label: 'In progress', value: counts.in_progress, to: '/operator/tickets?attention=in_progress', note: 'a runner started the work' },
        { label: 'On hold', value: counts.on_hold, to: '/operator/tickets?attention=on_hold', note: 'paused with a reason' },
        { label: 'Completed', value: counts.completed, to: '/operator/tickets?attention=completed', note: 'resolved or closed' },
        { label: 'Open urgent', value: counts.urgent, to: '/operator/tickets?attention=urgent', note: 'raised by the caller' },
      ]
    : [];

  return (
    <AppShell title="Dashboard">
      {error ? <p className="error-text">{error}</p> : null}
      {!counts ? (
        <p className="muted">Loading counts…</p>
      ) : (
        <>
          <section className="grid">
            {cards.map((card) => (
              <Link key={card.label} className="card metric-card" to={card.to}>
                <p className="eyebrow">{card.label}</p>
                <p className="metric-value">{card.value}</p>
                <p className="muted">{card.note}</p>
              </Link>
            ))}
          </section>
          <section className="card">
            <h2>What these numbers are</h2>
            <p className="muted">
              Counts come from persisted request, task and assignment rows in this local synthetic database. There is no
              SLA policy, ETA, cost or staffing forecast here: hospital-approved thresholds remain an owner input, and the
              timing/snapshot machinery arrives with the policy gate. Completed today: {counts.completed_today}.
            </p>
            <button className="button button-secondary" type="button" onClick={load}>
              Refresh
            </button>
          </section>
        </>
      )}
    </AppShell>
  );
}
