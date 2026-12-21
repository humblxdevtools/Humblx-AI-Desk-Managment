import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import {
  AlarmClock,
  CalendarDays,
  CheckCircle2,
  RefreshCw,
  ShieldAlert,
  Timer,
  TriangleAlert,
  UserSearch
} from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Button, Select } from '../components/ui/index.js';

const RANGES = [
  { key: '7', label: 'Past 7 days' },
  { key: '30', label: 'Past 30 days' },
  { key: '90', label: 'Past 90 days' }
];

/* U15 operations dashboard, rebuilt from 03-operator/pages/desktop/operations-overview.png.
 *
 * Metric cards carry the measured icon and caption, the two donuts show priority and status, request volume is a
 * bar chart and team performance lists resolved/assigned. Every number is a persisted row count: there is no SLA
 * policy, ETA, cost or staffing forecast, and the demo policy clocks are labelled as synthetic.
 */
export default function Dashboard() {
  const [data, setData] = useState(null);
  const [range, setRange] = useState('30');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setBusy(true);
    try {
      const result = await api.dashboard();
      setData(result);
      setError('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const counts = data?.counts;

  const metrics = counts
    ? [
        {
          label: 'Due today',
          value: counts.due_today ?? 0,
          caption: 'Based on configured clocks',
          icon: CalendarDays
        },
        {
          label: 'Overdue',
          value: counts.overdue ?? 0,
          caption: 'Open response or resolution clocks',
          icon: AlarmClock
        },
        {
          label: 'Unassigned',
          value: counts.unassigned_tasks,
          caption: 'No current accountable owner',
          icon: UserSearch,
          to: '/operator/tickets?attention=unassigned'
        },
        {
          label: 'Awaiting acknowledgement',
          value: counts.awaiting_acknowledgement ?? 0,
          caption: 'Assigned, but no runner acknowledgement recorded',
          icon: Timer
        },
        {
          label: 'Unresolved',
          value: counts.unresolved ?? counts.total - counts.completed,
          caption: 'Open hospital requests',
          icon: TriangleAlert,
          to: '/operator/tickets?attention=open'
        },
        {
          label: 'Avg resolution',
          value: `${counts.avg_resolution_minutes ?? 0}m`,
          caption: 'Completed requests in range',
          icon: Timer
        },
        {
          label: 'Escalation events',
          value: counts.escalations ?? 0,
          caption: 'Recorded policy events; no message delivery implied',
          icon: ShieldAlert
        }
      ]
    : [];

  const priorityRows = [
    { label: 'Routine', key: 'ROUTINE', colour: '#2b7fff' },
    { label: 'Urgent', key: 'URGENT', colour: '#d97706' },
    { label: 'Possible hazard', key: 'POSSIBLE_HAZARD', colour: '#dc2626' }
  ]
    .map((entry) => ({ ...entry, value: counts?.by_priority?.[entry.key] || 0 }))
    .filter((entry) => entry.value > 0);

  const statusRows = [
    { label: 'Unassigned', key: 'UNASSIGNED', colour: '#2b7fff' },
    { label: 'Review', key: 'PENDING_APPROVAL', colour: '#d97706' },
    { label: 'Assigned', key: 'ASSIGNED', colour: '#2b7fff' },
    { label: 'In progress', key: 'IN_PROGRESS', colour: '#0891b2' },
    { label: 'On hold', key: 'ON_HOLD', colour: '#7c3aed' },
    { label: 'Completed', key: 'COMPLETED', colour: '#2b7fff' }
  ]
    .map((entry) => ({ ...entry, value: counts?.by_status?.[entry.key] || 0 }))
    .filter((entry) => entry.value > 0);

  const volume = (counts?.by_day || []).slice(-7);
  const maxVolume = Math.max(1, ...volume.map((entry) => entry.value));

  const attentionItems = (counts?.attention_items || []).slice(0, 5);

  return (
    <AppShell title="Overview">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="stack">
          <h2 className="page-title">Operations dashboard</h2>
          <p className="page-lede">Site-scoped request volume, workload, status and SLA events.</p>
          <p className="muted m-0">Hospital time zone: Asia/Kolkata</p>
        </div>
        <div className="flex items-center gap-2">
          <div className="relative">
            <CalendarDays
              size={15}
              className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
            />
            <Select
              triggerClassName="pl-8"
              value={range}
              onChange={(event) => setRange(event.target.value)}
              aria-label="Reporting range"
            >
              {RANGES.map((entry) => (
                <option key={entry.key} value={entry.key}>
                  {entry.label}
                </option>
              ))}
            </Select>
          </div>
          <Button variant="secondary" type="button" onClick={load} disabled={busy}>
            <RefreshCw size={15} />
            Refresh
          </Button>
        </div>
      </div>

      {error ? <p className="error-text">{error}</p> : null}
      {!counts ? (
        <p className="muted" role="status">
          Loading counts…
        </p>
      ) : (
        <>
          <section className="metric-grid">
            {metrics.slice(0, 4).map((metric) => (
              <MetricCard key={metric.label} metric={metric} />
            ))}
          </section>

          <section className="metric-grid metric-grid-wide">
            {metrics.slice(4).map((metric) => (
              <MetricCard key={metric.label} metric={metric} />
            ))}
          </section>

          <p className="muted m-0">
            SLA counts follow the active per-request policy snapshot. The seeded clocks are synthetic and the desk's
            own approved thresholds remain an owner input.
          </p>

          <section className="chart-grid">
            <div className="section">
              <h3 className="m-0 text-h3">Priority overview</h3>
              <div className="donut-row">
                <Donut rows={priorityRows} total={counts.total} />
                <div className="flex-1">
                  {priorityRows.length === 0 ? (
                    <p className="muted m-0">No request in this range.</p>
                  ) : (
                    priorityRows.map((row) => (
                      <div key={row.key} className="legend-row">
                        <span>{row.label}</span>
                        <strong>{row.value}</strong>
                      </div>
                    ))
                  )}
                </div>
              </div>
            </div>

            <div className="section">
              <h3 className="m-0 text-h3">Status overview</h3>
              <div className="donut-row">
                <Donut rows={statusRows} total={counts.total} />
                <div className="flex-1">
                  {statusRows.length === 0 ? (
                    <p className="muted m-0">No request in this range.</p>
                  ) : (
                    statusRows.map((row) => (
                      <div key={row.key} className="legend-row">
                        <span>{row.label}</span>
                        <strong>{row.value}</strong>
                      </div>
                    ))
                  )}
                </div>
              </div>
            </div>
          </section>

          <section className="chart-grid">
            <div className="section">
              <h3 className="m-0 flex items-center gap-2 text-h3">
                <CalendarDays size={16} />
                Request volume
              </h3>
              {volume.length === 0 ? (
                <p className="muted m-0">No request was created in this range.</p>
              ) : (
                <div className="bar-chart">
                  {volume.map((entry, index) => (
                    <div key={entry.day} className={index % 2 === 1 ? 'bar-col bar-zebra' : 'bar-col'}>
                      <span
                        className="bar"
                        style={{ height: `${Math.max(3, Math.round((entry.value / maxVolume) * 100))}%` }}
                        title={`${entry.day}: ${entry.value}`}
                      />
                      <span className="bar-label">{entry.day.slice(5)}</span>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="section">
              <h3 className="m-0 text-h3">Team performance</h3>
              {(counts.teams || []).length === 0 ? (
                <p className="muted m-0">No assignment has been recorded for this site yet.</p>
              ) : (
                (counts.teams || []).map((team) => (
                  <div key={team.team_code || team.team_label} className="legend-row">
                    <strong>{team.team_label}</strong>
                    <span className="muted">
                      {team.resolved} resolved / {team.assigned} assigned
                    </span>
                  </div>
                ))
              )}
            </div>
          </section>

          <section className="section">
            <h3 className="m-0 text-h3">Attention needed</h3>
            {attentionItems.length === 0 ? (
              <p className="muted m-0">No unassigned, awaiting acknowledgement or urgent open requests in this range.</p>
            ) : (
              <ul className="ticket-list">
                {attentionItems.map((item) => (
                  <li key={item.public_ref}>
                    <div>
                      <strong>#{item.request_number}</strong> · {item.summary}
                      <p className="muted m-0">
                        {item.location || 'no location'} · {item.why}
                      </p>
                    </div>
                    <Link className="button button-secondary" to={`/operator/tickets?ref=${item.public_ref}`}>
                      Review
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </section>

          <section className="section">
            <h3 className="m-0 text-h3">What these numbers are</h3>
            <p className="muted m-0">
              Counts come from persisted request, task and assignment rows in this local synthetic database. Response
              and resolution clocks come from the active per-request policy snapshot; the seeded policies are
              synthetic and the desk's own approved thresholds remain an owner input. There is no ETA, cost or
              staffing forecast here. Completed today: {counts.completed_today}.
            </p>
          </section>
        </>
      )}
    </AppShell>
  );
}

// MetricCard renders one measured count. A card with a destination is a link; the rest are plain readouts.
function MetricCard({ metric }) {
  const Icon = metric.icon;
  const body = (
    <>
      <div className="metric-head">
        <span>{metric.label}</span>
        <Icon size={17} className="metric-icon" />
      </div>
      <p className="metric-value">{metric.value}</p>
      <p className="metric-caption">{metric.caption}</p>
    </>
  );
  if (metric.to) {
    return (
      <Link className="metric no-underline" to={metric.to}>
        {body}
      </Link>
    );
  }
  return <div className="metric">{body}</div>;
}

// Donut is a single-segment ring: it always pairs colour with the legend text beside it.
function Donut({ rows, total }) {
  const first = rows[0];
  const share = first && total ? Math.round((first.value / total) * 100) : 0;
  const colour = first?.colour || '#2b7fff';
  return (
    <div
      className="donut"
      style={{ background: `conic-gradient(${colour} 0 ${share}%, #e7e4e0 ${share}% 100%)` }}
      role="img"
      aria-label={first ? `${first.label}: ${first.value} of ${total}` : 'No data'}
    >
      <span className="donut-label">{first ? first.value : 0}</span>
    </div>
  );
}
