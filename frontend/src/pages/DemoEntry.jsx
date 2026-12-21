import { useEffect, useState } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import { ArrowUpRight, ClipboardCheck, QrCode, ShieldCheck, UsersRound } from 'lucide-react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';
import { api, setStaffSession } from '../lib/api.js';
import { Button, Select } from '../components/ui/index.js';
import { Modal, ModalActions } from '../components/ui/Modal.jsx';

const ROLE_META = [
  { role: 'ADMIN', title: 'Admin', icon: ShieldCheck, description: 'Create a location QR and open its caller page.' },
  { role: 'OPERATOR', title: 'Operator', icon: ClipboardCheck, description: 'See incoming requests, routing and request progress.' },
  { role: 'RUNNER', title: 'Runner', icon: UsersRound, description: 'Acknowledge, start and resolve your assigned work.' },
  { role: 'SUPERVISOR', title: 'Supervisor', icon: ShieldCheck, description: 'Review requests, team workload and the dashboard.' }
];

// U01 workspace selection, matching 01-access/shared/pages/workspace-selector. Each card enters the real
// site-scoped identity; the runner card chooses an actual staff member rather than opening a generic demo.
export default function DemoEntry() {
  const navigate = useNavigate();
  const { state: entryState } = useLocation();
  const [state, setState] = useState({ status: 'loading' });
  const [runner, setRunner] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [qrDialog, setQrDialog] = useState(null);
  const [qrBusy, setQrBusy] = useState(false);

  useEffect(() => {
    let cancelled = false;
    api
      .demo()
      .then((data) => {
        if (!cancelled) {
          setState({ status: 'ready', data });
          const first = (data.runners || [])[0];
          if (first) setRunner(String(first.staff_id));
        }
      })
      .catch((err) => {
        if (!cancelled) setState({ status: 'error', error: err.message });
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const enter = async (role, staffId) => {
    setBusy(true);
    setError('');
    try {
      const session = await api.demoSession(role, role === 'RUNNER' ? Number(staffId || runner) : 0);
      setStaffSession({ ...session, demo: true });
      navigate(role === 'RUNNER' ? '/runner' : role === 'ADMIN' ? '/admin' : '/operator/tickets');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  // The demo entry can show the Room 203 caller QR without leaving the page: the QR dialog is the same one
  // Admin -> Locations exposes, using a temporary admin demo session rather than replacing the saved one.
  const openRoomQr = async () => {
    setQrBusy(true);
    setError('');
    try {
      const session = await api.demoSession('ADMIN', 0);
      const locations = await api.locations(session.token);
      const room = (locations.locations || []).find((entry) => entry.code === 'ROOM-203' || entry.label === 'Room 203');
      if (!room) throw new Error('Room 203 is not in the synthetic location registry.');
      const issued = await api.issueQR(room.location_id, 'demo entry QR', session.token);
      setQrDialog({ ...issued, location_label: room.label });
    } catch (err) {
      setError(err.message);
    } finally {
      setQrBusy(false);
    }
  };

  if (state.status === 'loading') {
    return (
      <main className="access-page">
        <p className="muted">Loading synthetic demo context…</p>
      </main>
    );
  }
  if (state.status === 'error') {
    return (
      <main className="access-page">
        <section className="section">
          <h1 className="page-title">Demo entry unavailable</h1>
          <p className="error-text">{state.error}</p>
          <p className="muted">Start the local stack before opening the synthetic workspace.</p>
        </section>
      </main>
    );
  }

  const { site, runners, notice, build, recent, recent_total: recentTotal } = state.data;
  const enterAssignedRunner = (ticket) => {
    const owner = (runners || []).find((entry) => entry.name === ticket.owner_name);
    enter('RUNNER', owner ? owner.staff_id : runner);
  };
  return (
    <main className="access-page">
      <div className="access-head">
        <p className="eyebrow">Hospital AI Desk · local demo</p>
        <h1 className="access-title">Choose your workspace.</h1>
        <p className="page-lede">Test the whole journey. No password needed for these synthetic accounts.</p>
        <p className="access-site"><span aria-hidden="true" />{site.name}</p>
      </div>

      {error ? <p className="error-text">{error}</p> : null}
      {entryState?.staffSessionEnded ? <p role="status">Your staff session ended. Choose your workspace again to continue.</p> : null}
      <section className="role-grid" aria-label="Synthetic workspaces">
        {ROLE_META.map(({ role, title, icon: Icon, description }) => (
          <article key={role} className="role-card">
            <Icon size={25} className="role-icon" />
            <h2>{title}</h2>
            <p className="role-description">{description}</p>
            {role === 'RUNNER' ? (
              <label className="field runner-picker">
                <span>Runner identity · pending tasks</span>
                <Select value={runner} onChange={(event) => setRunner(event.target.value)}>
                  {(runners || []).map((option) => (
                    <option key={option.staff_id} value={option.staff_id}>
                      {option.name} ({option.pending_tasks}) · {String(option.department || option.team_label || 'RUNNER').toUpperCase()}
                    </option>
                  ))}
                </Select>
              </label>
            ) : null}
            <Button
              type="button"
              className="mt-auto w-full"
              disabled={busy}
              onClick={() => enter(role)}
            >
              Enter {title}
              <ArrowUpRight size={15} />
            </Button>
          </article>
        ))}
      </section>

      <section className="workflow-section">
        <h2>Try the complete workflow</h2>
        <ol>
          <li className="workflow-step">
            <span>Open Admin → Locations → Room 203 → QR → Issue QR.</span>
            <Button
              variant="caller"
              size="sm"
              type="button"
              className="shrink-0"
              disabled={qrBusy}
              title="Issue a fresh QR for Room 203 and show the caller link here"
              onClick={openRoomQr}
            >
              <QrCode size={15} />
              {qrBusy ? 'Issuing QR…' : 'Issue Room 203 QR'}
            </Button>
          </li>
          <li>Open the caller link in a new tab. Type, record a message, or call the assistant.</li>
          <li>Answer any missing details. A complete caller request is saved automatically.</li>
          <li>Return here and open the assigned runner below. Acknowledge → Start → add a completion note → Resolve.</li>
          <li>Return to the caller tab and tap Refresh to see the latest request progress.</li>
        </ol>
        <p>
          For a first test: “Please bring two towels to my room.” Room 203 routes linen work to an eligible runner when available.
          Demo on-duty staff presence is simulated; load, skills, zones and capacity still decide ownership.
        </p>
      </section>

      <section className="workflow-section">
        <div className="flex items-center justify-between gap-3">
          <h2>Recent demo requests</h2>
          <Link className="text-body font-medium text-foreground" to="/operator/tickets">
            Show all {recentTotal ?? ''}
          </Link>
        </div>
        <p className="muted m-0">Open the assigned runner to continue an active task.</p>
        {(recent || []).length ? (
          <ul className="recent-list">
            {(recent || []).map((ticket) => (
              <li key={ticket.public_ref}>
                <div className="min-w-0">
                  <strong className="block text-body">
                    {ticket.public_ref} · {ticket.summary}
                  </strong>
                  <span className="muted">
                    {ticket.location || 'no location'} · {ticket.status.replace(/_/g, ' ')}
                    {ticket.owner_name ? ` · ${ticket.owner_name}` : ''}
                  </span>
                </div>
                <button
                  className="button button-secondary shrink-0"
                  type="button"
                  disabled={busy}
                  onClick={() => enterAssignedRunner(ticket)}
                >
                  Open assigned runner
                </button>
              </li>
            ))}
          </ul>
        ) : (
          <p className="muted m-0">{notice}</p>
        )}
      </section>

      <div className="access-bottom">
        <Link to="/login">Use normal staff sign-in</Link>
        <span>Local synthetic data · browser voice requires microphone support</span>
      </div>

      {qrDialog ? (
        <Modal
          title={qrDialog.location_label}
          description="A fresh token was issued for this location. The raw link is shown once here; only its hash is stored, and revoking the binding ends access."
          onClose={() => setQrDialog(null)}
          className="qr-modal"
        >
          <div className="modal-body items-center text-center">
            <div className="qr-canvas">
              <QRCodeSVG value={`${qrDialog.browser_base}${qrDialog.caller_path}`} size={188} />
            </div>
            <p className="mono wrap m-0 text-caption">{qrDialog.browser_base}{qrDialog.caller_path}</p>
          </div>
          <ModalActions>
            <Button variant="secondary" type="button" onClick={() => navigator.clipboard?.writeText(`${qrDialog.browser_base}${qrDialog.caller_path}`)}>Copy link</Button>
            <Button variant="caller" type="button" onClick={() => window.open(`${qrDialog.browser_base}${qrDialog.caller_path}`, '_blank', 'noopener')}>Open Patient / Bystander</Button>
            <Button type="button" onClick={() => setQrDialog(null)}>Done</Button>
          </ModalActions>
        </Modal>
      ) : null}

      <BuildFooter build={build} />
    </main>
  );
}
