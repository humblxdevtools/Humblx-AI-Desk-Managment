import { useEffect, useState } from 'react';
import { Link, Navigate, Route, Routes } from 'react-router-dom';
import DemoEntry from './pages/DemoEntry.jsx';
import LoginPage from './pages/LoginPage.jsx';
import CallerRequest from './pages/CallerRequest.jsx';
import ManualIntake from './pages/ManualIntake.jsx';
import OperatorTickets from './pages/OperatorTickets.jsx';
import RunnerConsole from './pages/RunnerConsole.jsx';
import AdminSettings from './pages/AdminSettings.jsx';
import Dashboard from './pages/Dashboard.jsx';
import Placeholder from './shell/Placeholder.jsx';

// Routes present at gate M1. Everything the documentation describes but this gate does not build yet
// mounts an honest placeholder instead of pretending to work.
export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/demo" replace />} />
      <Route path="/demo" element={<DemoEntry />} />
      <Route path="/login" element={<LoginPage />} />
      <Route path="/request" element={<CallerRequest />} />
      <Route path="/manual" element={<ManualIntake />} />
      <Route path="/operator/tickets" element={<OperatorTickets />} />
      <Route path="/runner" element={<RunnerConsole />} />
      <Route path="/admin" element={<AdminSettings />} />
      <Route path="/operator/dashboard" element={<Dashboard />} />
      <Route
        path="/demo/voice-lab"
        element={<Placeholder title="Voice lab" note="Guarded synthetic voice checks arrive with gate M4." />}
      />
      <Route path="*" element={<Placeholder title="Unknown surface" note="This route is not part of the documented screen map." />} />
    </Routes>
  );
}


// The build identity comes from the running service, so the footer states which build is serving the page
// instead of printing "unknown". Health is a tiny read and it is requested once per mount.
function useBuildIdentity() {
  const [build, setBuild] = useState('');
  useEffect(() => {
    let cancelled = false;
    fetch('/healthz')
      .then((response) => (response.ok ? response.json() : null))
      .then((data) => {
        if (!cancelled && data?.build) setBuild(data.build);
      })
      .catch(() => {
        /* the footer simply omits the build when health is unreachable */
      });
    return () => {
      cancelled = true;
    };
  }, []);
  return build;
}

export function BuildFooter({ build }) {
  const discovered = useBuildIdentity();
  const identity = build || discovered;
  return (
    <footer className="footer">
      <span>Build {identity || 'unavailable: /healthz did not answer'}</span>
      <span>Synthetic local demo Â· no hospital policy, patient data or delivery is represented</span>
      <Link to="/demo">Role entry</Link>
    </footer>
  );
}
