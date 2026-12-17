import { useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api, clearStaffSession, getStaffSession } from '../lib/api.js';

// U03: the shared staff shell with identity, permitted navigation and the account-scoped bell.
export default function AppShell({ title, children, actions }) {
  const navigate = useNavigate();
  const session = getStaffSession();
  const [unread, setUnread] = useState(0);
  const [notifications, setNotifications] = useState([]);
  const [open, setOpen] = useState(false);

  const role = session?.principal?.role;

  useEffect(() => {
    if (!session?.token) {
      navigate('/login', { replace: true });
      return;
    }
    let cancelled = false;
    const load = async () => {
      try {
        const result = await api.notifications();
        if (!cancelled) {
          setUnread(result.unread);
          setNotifications(result.notifications || []);
        }
      } catch {
        /* the bell is best-effort: an expired session is handled by the next action */
      }
    };
    load();
    const timer = setInterval(load, 15000);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [navigate, session?.token]);

  if (!session?.token) return null;

  const links = [
    { to: '/operator/tickets', label: 'Requests', show: role !== 'RUNNER' },
    { to: '/manual', label: 'New request', show: role === 'OPERATOR' || role === 'ADMIN' || role === 'SUPERVISOR' },
    { to: '/runner', label: 'My tasks', show: role === 'RUNNER' },
    { to: '/admin', label: 'Settings', show: role === 'ADMIN' }
  ].filter((link) => link.show);

  return (
    <div className="shell">
      <aside className="sidebar">
        <p className="eyebrow">Hospital AI Desk</p>
        <nav>
          {links.map((link) => (
            <Link key={link.to} to={link.to}>
              {link.label}
            </Link>
          ))}
          <Link to="/demo">Role entry</Link>
        </nav>
      </aside>
      <div className="shell-main">
        <header className="shell-head">
          <div>
            <h1>{title}</h1>
            <p className="muted">
              {session.principal.name} · {session.principal.role}
              {session.principal.team_label ? ` · ${session.principal.team_label}` : ''}
            </p>
          </div>
          <div className="shell-actions">
            {actions}
            <button
              type="button"
              className="button button-secondary"
              onClick={async () => {
                setOpen(!open);
                if (!open) {
                  try {
                    const result = await api.notifications();
                    setNotifications(result.notifications || []);
                    setUnread(result.unread);
                  } catch {
                    /* ignore */
                  }
                }
              }}
            >
              Notifications{unread > 0 ? ` (${unread})` : ''}
            </button>
            <button
              type="button"
              className="button"
              onClick={async () => {
                try {
                  await api.logout();
                } catch {
                  /* logging out locally is enough */
                }
                clearStaffSession();
                navigate('/login', { replace: true });
              }}
            >
              Sign out
            </button>
          </div>
        </header>

        {open ? (
          <section className="card">
            <h2>Notifications</h2>
            {notifications.length === 0 ? (
              <p className="muted">Nothing yet. Assignment and desk-review notices appear here.</p>
            ) : (
              <ul className="notice-list">
                {notifications.map((notice) => (
                  <li key={notice.id}>
                    <div>
                      <strong>{notice.event_type}</strong>
                      <p className="muted mono">
                        {notice.aggregate_id} · {new Date(notice.created_at).toLocaleString()}
                      </p>
                    </div>
                    <button
                      type="button"
                      className="button button-secondary"
                      disabled={Boolean(notice.read_at)}
                      onClick={async () => {
                        const result = await api.readNotification(notice.id);
                        setUnread(result.unread);
                        setNotifications((current) =>
                          current.map((entry) => (entry.id === notice.id ? { ...entry, read_at: new Date().toISOString() } : entry))
                        );
                      }}
                    >
                      {notice.read_at ? 'Read' : 'Mark read'}
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </section>
        ) : null}

        {children}
      </div>
    </div>
  );
}
