import { Link, Navigate, Route, Routes } from 'react-router-dom';
import DemoEntry from './demo/DemoEntry.jsx';
import Placeholder from './shell/Placeholder.jsx';

// Gate M0 mounts the caller-visible shell plus the guarded synthetic role entry.
// Every other documented route exists so deep links resolve, and each one says plainly that it is
// not implemented yet instead of pretending to work.
const surfaces = [
  { path: '/login', title: 'Staff sign-in', note: 'Role sessions and local credentials arrive with gate M1.' },
  { path: '/request', title: 'Caller request', note: 'QR exchange, draft, clarification and commit arrive with gate M1.' },
  { path: '/manual', title: 'Manual intake', note: 'Desk manual draft and review arrive with gate M1.' },
  { path: '/operator/tickets', title: 'Requests', note: 'Staff request list and detail arrive with gate M2.' },
  { path: '/operator/dashboard', title: 'Dashboard', note: 'Timing cohorts and SLA views arrive with gate M2.' },
  { path: '/runner', title: 'My tasks', note: 'Runner queue, Start, Hold and Resolve arrive with gate M1.' },
  { path: '/admin', title: 'Settings', note: 'Locations, QR, catalog and policy editors arrive with gate M2.' },
  { path: '/demo/voice-lab', title: 'Voice lab', note: 'Guarded synthetic voice checks arrive with gate M4.' }
];

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/demo" replace />} />
      <Route path="/demo" element={<DemoEntry />} />
      {surfaces.map((s) => (
        <Route key={s.path} path={s.path} element={<Placeholder title={s.title} note={s.note} />} />
      ))}
      <Route path="*" element={<Placeholder title="Unknown surface" note="This route is not part of the documented screen map." />} />
    </Routes>
  );
}

export function BuildFooter({ build }) {
  return (
    <footer className="footer">
      <span>Build {build || 'unknown'}</span>
      <span>Synthetic local demo · no hospital policy, patient data or delivery is represented</span>
      <Link to="/demo">Role entry</Link>
    </footer>
  );
}
