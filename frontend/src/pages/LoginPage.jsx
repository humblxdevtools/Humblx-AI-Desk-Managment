import { useState } from 'react';
import { Activity, Eye, EyeOff, LockKeyhole, ShieldCheck } from 'lucide-react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';
import { api, setStaffSession } from '../lib/api.js';
import { Button, Input } from '../components/ui/index.js';

// U02 staff sign-in, matching 01-access/shared/pages/staff-sign-in. Credentials are real seeded accounts and
// stay in the form body; neither the password nor a token is put in the URL.
export default function LoginPage() {
  const navigate = useNavigate();
  const { state: entryState } = useLocation();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const submit = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      const session = await api.login(username, password);
      setStaffSession(session);
      const role = session.principal.role;
      navigate(role === 'RUNNER' ? '/runner' : role === 'ADMIN' ? '/admin' : '/operator/tickets');
    } catch (err) {
      setError(err.status === 401 ? 'The username or password is not valid.' : err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="login-page">
      <div className="flex items-center justify-center gap-3 border-b border-border bg-secondary px-4 py-1.5 text-secondary text-muted-foreground">
        <span>Local demo · P4 Synthetic Demo Hospital</span>
        <Link to="/demo" className="text-foreground underline decoration-dotted underline-offset-2">Switch role</Link>
      </div>
      <main className="login-main">
        <form className="login-card" onSubmit={submit}>
          <span className="login-logo" aria-hidden="true">H</span>
          <p className="eyebrow">Hospital operations</p>
          <h1 className="m-0 text-h1">Welcome back</h1>
          <p className="page-lede">Sign in to your staff workspace.</p>
          {entryState?.staffSessionEnded ? (
            <p role="status">Your staff session ended. Sign in again or <Link to="/demo">choose a demo workspace</Link>.</p>
          ) : null}

          <label className="field">
            <span>Username</span>
            <Input value={username} onChange={(event) => setUsername(event.target.value)} autoComplete="username" required />
          </label>
          <label className="field">
            <span>Password</span>
            <span className="password-wrap">
              <Input
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="current-password"
                required
              />
              <button
                className="password-toggle"
                type="button"
                aria-label={showPassword ? 'Hide password' : 'Show password'}
                aria-pressed={showPassword}
                onClick={() => setShowPassword((value) => !value)}
              >
                {showPassword ? <EyeOff size={18} /> : <Eye size={18} />}
              </button>
            </span>
          </label>

          {error ? <p className="error-text" role="alert">{error}</p> : null}
          <Button type="submit" className="w-full" disabled={busy || !username.trim() || !password}>
            <LockKeyhole size={16} />
            {busy ? 'Signing in…' : 'Sign in'}
          </Button>

          <div className="login-help">
            <ShieldCheck size={17} />
            <p>Your role and access come from your hospital account.<br />Contact your administrator for access or password recovery.</p>
          </div>
          <Link className="caller-back" to="/request"><Activity size={17} />Back to caller portal</Link>
        </form>
        <p className="login-foot">Private staff access · Hospital AI Desk</p>
      </main>
      <BuildFooter />
    </div>
  );
}
