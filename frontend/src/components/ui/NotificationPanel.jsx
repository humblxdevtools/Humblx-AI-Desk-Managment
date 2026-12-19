import { useMemo, useState } from 'react';
import { Bell, CheckCheck, ChevronRight, RefreshCw, X } from 'lucide-react';
import { api } from '../../lib/api.js';
import { Badge, Button } from './index.js';

// U06 notification popover from 02-admin/popups and the matching operator/supervisor/runner captures. The
// unread filter is a real view of the returned rows, and marking a notice read changes only that notice.
export default function NotificationPanel({ notifications, unread, onClose, onRefresh, onRead, onOpenTicket }) {
  const [filter, setFilter] = useState('unread');
  const visible = useMemo(
    () => (filter === 'unread' ? notifications.filter((entry) => !entry.read_at) : notifications),
    [filter, notifications]
  );

  return (
    <section className="notification-panel" role="dialog" aria-label="Notifications">
      <header className="notification-head">
        <div>
          <h2>Notifications</h2>
          <p>{unread} unread</p>
        </div>
        <div className="flex items-center gap-1">
          <button className="icon-button" type="button" aria-label="Refresh notifications" onClick={onRefresh}><RefreshCw size={16} /></button>
          <button className="icon-button" type="button" aria-label="Close notifications" onClick={onClose}><X size={16} /></button>
        </div>
      </header>
      <div className="notification-tabs">
        <button className={filter === 'unread' ? 'active' : ''} type="button" onClick={() => setFilter('unread')}>Unread</button>
        <button className={filter === 'all' ? 'active' : ''} type="button" onClick={() => setFilter('all')}>All updates</button>
      </div>

      {visible.length === 0 ? (
        <div className="notification-empty">
          <Bell size={25} />
          <strong>You are up to date</strong>
          <p>New updates will appear here.</p>
        </div>
      ) : (
        <ul className="notification-list">
          {visible.map((notice) => (
            <li key={notice.id} className={notice.read_at ? 'read' : 'unread'}>
              <div className="notification-item">
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <strong>{notice.event_type.replace(/_/g, ' ')}</strong>
                    {!notice.read_at ? <Badge variant="active">New</Badge> : null}
                  </div>
                  <p>{notice.payload?.summary || notice.payload?.note || 'A request needs your attention.'}</p>
                  <span className="mono">{new Date(notice.created_at).toLocaleString()}</span>
                </div>
                <div className="stack shrink-0">
                  {notice.aggregate_id && onOpenTicket ? (
                    <Button variant="ghost" size="icon" aria-label="Open request" onClick={() => onOpenTicket(notice)}><ChevronRight size={17} /></Button>
                  ) : null}
                  {!notice.read_at ? (
                    <Button variant="ghost" size="icon" aria-label="Mark notification read" onClick={() => onRead(notice.id)}><CheckCheck size={17} /></Button>
                  ) : null}
                </div>
              </div>
            </li>
          ))}
        </ul>
      )}
      <footer className="notification-foot">Latest updates for this account. Reading a notice does not acknowledge a task.</footer>
    </section>
  );
}

// Used by AppShell after the server call has succeeded, keeping the panel independent of transport details.
export async function markNotificationRead(id) {
  return api.readNotification(id);
}
