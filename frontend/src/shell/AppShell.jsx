import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import {
  Bell,
  Building2,
  ClipboardCheck,
  LayoutGrid,
  LogOut,
  PanelLeft,
  Plus,
  Settings,
  TicketCheck
} from 'lucide-react';
import { api, clearStaffSession, getStaffSession, STAFF_SESSION_ENDED } from '../lib/api.js';
import { Button } from '../components/ui/index.js';
import NotificationPanel from '../components/ui/NotificationPanel.jsx';
import { cn } from '../lib/ui.js';

const SITE_NAME = 'P4 Synthetic Demo Hospital';

/* U03 staff shell, rebuilt from the reference workspace.
 *
 * The reference frame has three zones: a full-bleed synthetic-context strip, a 255px navigation column
 * that collapses to a 60px icon rail (and becomes a drawer below the tablet breakpoint), and a 72px page
 * header sitting above the content column. Ctrl/Cmd+B toggles the rail, except while typing.
 */
export default function AppShell({ title, children, actions }) {
  const navigate = useNavigate();
  const session = getStaffSession();
  const role = session?.principal?.role;
  const sessionExpired = Date.parse(session?.expires_at) <= Date.now();

  const [collapsed, setCollapsed] = useState(
    () => localStorage.getItem('deskfirework.sidebar') === 'collapsed'
  );
  const [forcedOpen, setForcedOpen] = useState(false);
  const [unread, setUnread] = useState(0);
  const [notifications, setNotifications] = useState([]);
  const [bellOpen, setBellOpen] = useState(false);

  // Narrow viewports use the drawer instead of the rail, so the toggle opens rather than collapses.
  const [narrow, setNarrow] = useState(false);
  useEffect(() => {
    const query = window.matchMedia('(max-width: 768px)');
    const apply = () => setNarrow(query.matches);
    apply();
    query.addEventListener('change', apply);
    return () => query.removeEventListener('change', apply);
  }, []);

  const rail = narrow ? false : collapsed;
  const drawerOpen = narrow && forcedOpen;

  const toggleSidebar = useCallback(() => {
    if (narrow) {
      setForcedOpen((current) => !current);
      return;
    }
    setCollapsed((current) => {
      const next = !current;
      localStorage.setItem('deskfirework.sidebar', next ? 'collapsed' : 'expanded');
      return next;
    });
  }, [narrow]);

  useEffect(() => {
    const onKey = (event) => {
      if (!(event.ctrlKey || event.metaKey) || event.key.toLowerCase() !== 'b') return;
      const target = event.target;
      const typing =
        target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable);
      if (typing) return;
      event.preventDefault();
      toggleSidebar();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [toggleSidebar]);

  const loadNotices = useCallback(async () => {
    try {
      const result = await api.notifications();
      setUnread(result.unread || 0);
      setNotifications(result.notifications || []);
    } catch {
      /* The API client handles expired credentials. Other notification errors are advisory. */
    }
  }, []);

  useEffect(() => {
    const returnToEntry = (demo) => {
      navigate(demo ? '/demo' : '/login', { replace: true, state: { staffSessionEnded: true } });
    };
    if (sessionExpired) {
      clearStaffSession();
      returnToEntry(session?.demo);
      return undefined;
    }
    if (!session?.token) {
      navigate('/login', { replace: true });
      return undefined;
    }
    const onSessionEnded = (event) => returnToEntry(event.detail.demo);
    window.addEventListener(STAFF_SESSION_ENDED, onSessionEnded);
    loadNotices();
    const timer = window.setInterval(loadNotices, 15000);
    return () => {
      window.clearInterval(timer);
      window.removeEventListener(STAFF_SESSION_ENDED, onSessionEnded);
    };
  }, [loadNotices, navigate, session?.token, session?.demo, sessionExpired]);

  if (!session?.token || sessionExpired) return null;

  const allLinks = [
    { to: '/operator/tickets', label: 'Requests', icon: TicketCheck, roles: ['OPERATOR', 'SUPERVISOR', 'ADMIN'] },
    { to: '/manual', label: 'New request', icon: Plus, roles: ['OPERATOR', 'SUPERVISOR', 'ADMIN'] },
    { to: '/runner', label: 'My tasks', icon: ClipboardCheck, roles: ['RUNNER'] },
    { to: '/operator/dashboard', label: 'Overview', icon: LayoutGrid, roles: ['OPERATOR', 'SUPERVISOR', 'ADMIN'] },
    { to: '/admin', label: 'Settings', icon: Settings, roles: ['ADMIN'] }
  ];
  const links = allLinks.filter((link) => link.roles.includes(role));

  const path = typeof window === 'undefined' ? '' : window.location.pathname;

  return (
    <div className="flex min-h-screen flex-col bg-background">
      <div className="flex items-center justify-center gap-3 border-b border-border bg-secondary px-4 py-1.5 text-caption text-muted-foreground">
        <span>
          Local demo · {SITE_NAME}
        </span>
        <Link to="/demo" className="text-foreground underline decoration-dotted underline-offset-2">
          Switch role
        </Link>
      </div>

      <div className="shell">
        {drawerOpen ? <button className="drawer-scrim" type="button" aria-label="Close navigation drawer" onClick={() => setForcedOpen(false)} /> : null}
        <aside
          className={cn('sidebar', rail ? 'sidebar-rail' : 'sidebar-expanded', drawerOpen ? 'sidebar-drawer' : '')}
          aria-label="Workspace navigation"
        >
          <div className={cn('flex items-center gap-2.5 py-1', rail ? 'justify-center' : 'px-1')}>
            <span className="flex h-[34px] w-[34px] shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <LayoutGrid size={18} />
            </span>
            {rail ? null : <span className="text-h2 font-semibold">Hospital Desk</span>}
          </div>

          <nav>
            {links.map((link) => {
              const Icon = link.icon;
              const active = path === link.to || (link.to !== '/runner' && path.startsWith(link.to));
              return (
                <Link
                  key={link.to}
                  to={link.to}
                  onClick={() => setForcedOpen(false)}
                  className={cn('nav-row', active ? 'nav-row-active' : '')}
                  title={rail ? link.label : undefined}
                  aria-current={active ? 'page' : undefined}
                >
                  <Icon size={17} />
                  {rail ? null : <span>{link.label}</span>}
                  {link.label === 'Requests' && unread > 0 ? (
                    <span className="nav-badge" aria-label={`${unread} unread`}>
                      {unread}
                    </span>
                  ) : null}
                </Link>
              );
            })}
          </nav>

          <div className={cn('mt-auto flex items-center gap-2 text-caption text-muted-foreground', rail ? 'justify-center' : 'px-1')}>
            <Building2 size={16} />
            {rail ? null : <span>{SITE_NAME}</span>}
          </div>
        </aside>

        <div className="shell-main">
          <header className="shell-head">
            <div className="flex items-center gap-3">
              <button
                type="button"
                className="icon-button"
                aria-label={rail ? 'Expand navigation' : 'Collapse navigation'}
                aria-expanded={!rail}
                onClick={toggleSidebar}
              >
                <PanelLeft size={18} />
              </button>
              <span className="hidden h-6 w-px bg-border sm:block" aria-hidden="true" />
              <h1 className="text-h2 font-semibold">{title}</h1>
            </div>

            <div className="flex items-center gap-3">
              {actions}
              <div className="relative">
                <button
                  type="button"
                  className="icon-button"
                  aria-label={`Updates${unread > 0 ? `, ${unread} unread` : ''}`}
                  aria-expanded={bellOpen}
                  onClick={async () => {
                    setBellOpen((current) => !current);
                    await loadNotices();
                  }}
                >
                  <Bell size={18} />
                  {unread > 0 ? <span className="icon-badge">{unread}</span> : null}
                </button>
                {bellOpen ? (
                  <NotificationPanel
                    notifications={notifications}
                    unread={unread}
                    onClose={() => setBellOpen(false)}
                    onRefresh={loadNotices}
                    onRead={async (id) => {
                      const result = await api.readNotification(id);
                      setUnread(result.unread || 0);
                      setNotifications((current) => current.map((entry) => entry.id === id ? { ...entry, read_at: new Date().toISOString() } : entry));
                    }}
                    onOpenTicket={(notice) => {
                      setBellOpen(false);
                      if (notice.aggregate_id) navigate(`/operator/tickets?ref=${notice.aggregate_id}`);
                    }}
                  />
                ) : null}
              </div>

              <div className="hidden text-right sm:block">
                <p className="m-0 text-body font-semibold">{session.principal.name}</p>
                <p className="m-0 text-caption text-muted-foreground">
                  {role ? role.charAt(0) + role.slice(1).toLowerCase() : ''}
                </p>
              </div>

              <Button
                variant="ghost"
                size="icon"
                aria-label="Sign out"
                onClick={async () => {
                  try {
                    await api.logout();
                  } catch {
                    /* Signing out locally is enough for the demo. */
                  }
                  clearStaffSession();
                  navigate('/login', { replace: true });
                }}
              >
                <LogOut size={18} />
              </Button>
            </div>
          </header>

          <main className="shell-body">{children}</main>
        </div>
      </div>
    </div>
  );
}
