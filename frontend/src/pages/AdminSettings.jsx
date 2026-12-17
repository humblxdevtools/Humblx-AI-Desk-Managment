import { useCallback, useEffect, useState } from 'react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';

// U14/M03: the admin settings surface for gate M1: locations, QR issue/revoke and the catalog view.
// Catalog editing, routing, SLA and policy editors arrive with gate M2.
export default function AdminSettings() {
  const [locations, setLocations] = useState([]);
  const [bindings, setBindings] = useState([]);
  const [catalog, setCatalog] = useState([]);
  const [issued, setIssued] = useState(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const [locationList, bindingList, catalogList] = await Promise.all([api.locations(), api.qrBindings(), api.catalog()]);
      setLocations(locationList.locations || []);
      setBindings(bindingList.bindings || []);
      setCatalog(catalogList.services || []);
      setError('');
    } catch (err) {
      setError(err.message);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const issue = async (locationId, label) => {
    setBusy(true);
    setError('');
    try {
      const result = await api.issueQR(locationId, label);
      setIssued({ ...result, location_label: label });
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const revoke = async (bindingId) => {
    setBusy(true);
    setError('');
    try {
      await api.revokeQR(bindingId, 'revoked from settings');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppShell title="Settings">
      {error ? <p className="error-text">{error}</p> : null}

      {issued ? (
        <section className="card receipt">
          <h2>QR issued for {issued.location_label}</h2>
          <p className="muted">
            The raw token is shown once; only its hash is stored, so it cannot be reconstructed later. Revoking the binding
            ends access.
          </p>
          <p className="mono wrap">{issued.browser_base}{issued.caller_path}</p>
          <div className="answer-row">
            <button
              className="button button-secondary"
              type="button"
              onClick={() => navigator.clipboard?.writeText(`${issued.browser_base}${issued.caller_path}`)}
            >
              Copy link
            </button>
            <button className="button button-secondary" type="button" onClick={() => setIssued(null)}>
              Dismiss
            </button>
          </div>
        </section>
      ) : null}

      <section className="card">
        <h2>Locations and QR</h2>
        <ul className="ticket-list">
          {locations.map((location) => (
            <li key={location.location_id}>
              <div>
                <strong>{location.label}</strong>
                <p className="muted">
                  {location.code} · {location.kind}
                  {location.zone ? ` · ${location.zone}` : ''} · {location.active ? 'active' : 'inactive'}
                </p>
              </div>
              <button
                className="button"
                type="button"
                disabled={busy || !location.active}
                onClick={() => issue(location.location_id, location.label)}
              >
                Issue QR
              </button>
            </li>
          ))}
        </ul>
      </section>

      <section className="card">
        <h2>Active and revoked bindings</h2>
        {bindings.length === 0 ? (
          <p className="muted">No QR has been issued in this database yet.</p>
        ) : (
          <ul className="ticket-list">
            {bindings.map((binding) => (
              <li key={binding.id}>
                <div>
                  <strong>{binding.location_label}</strong>
                  <p className="muted">
                    {binding.label} · issued {new Date(binding.issued_at).toLocaleString()} ·{' '}
                    {binding.active ? 'active' : `revoked ${new Date(binding.revoked_at).toLocaleString()}`}
                  </p>
                </div>
                {binding.active ? (
                  <button className="button button-secondary" type="button" disabled={busy} onClick={() => revoke(binding.id)}>
                    Revoke
                  </button>
                ) : null}
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="card">
        <h2>Catalog (read-only at this gate)</h2>
        <ul className="ticket-list">
          {catalog.map((service) => (
            <li key={service.service_code}>
              <div>
                <strong>{service.display_name}</strong>
                <p className="muted">
                  {service.service_code} · required: {service.required_fields.join(', ') || 'none'}
                  {service.human_review_required ? ' · staff review' : ''} · {service.items.length} item(s)
                </p>
              </div>
            </li>
          ))}
        </ul>
        <p className="muted">
          Department-grouped editing, routing and the SLA/policy editors are gate M2 work. Nothing here pretends to be
          hospital-approved policy.
        </p>
      </section>
    </AppShell>
  );
}
