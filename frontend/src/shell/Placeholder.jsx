import { Link } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';

export default function Placeholder({ title, note }) {
  return (
    <main className="page">
      <header className="page-head">
        <div>
          <p className="eyebrow">Hospital AI Desk · rebuild</p>
          <h1>{title}</h1>
        </div>
        <span className="badge badge-pending">Not implemented yet</span>
      </header>
      <section className="card">
        <p>{note}</p>
        <p className="muted">
          The rebuild plan builds one gate at a time. This surface is documented in
          <span className="mono"> docs/UI-SPEC.md</span> and appears here so deep links resolve honestly.
        </p>
        <Link className="button" to="/demo">
          Back to role entry
        </Link>
      </section>
      <BuildFooter />
    </main>
  );
}
