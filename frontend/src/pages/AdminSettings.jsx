import { useCallback, useEffect, useState } from 'react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';

// U14/M03: the admin surface for gates M1 and M2 - locations, QR issue/revoke, the persisted service
// routing editor and the synthetic presence control. SLA and policy editors belong to a later gate.
export default function AdminSettings() {
  const [locations, setLocations] = useState([]);
  const [bindings, setBindings] = useState([]);
  const [catalog, setCatalog] = useState([]);
  const [routeServices, setRouteServices] = useState([]);
  const [teams, setTeams] = useState([]);
  const [routingDraft, setRoutingDraft] = useState({});
  const [issued, setIssued] = useState(null);
  const [policy, setPolicy] = useState(null);
  const [policyAudit, setPolicyAudit] = useState([]);
  const [cleanup, setCleanup] = useState(null);
  const [callerPolicy, setCallerPolicy] = useState(null);
  const [slaPolicies, setSlaPolicies] = useState([]);
  const [idleHours, setIdleHours] = useState('');
  const [slaDraft, setSlaDraft] = useState({
    service_code: 'LINEN_DELIVERY',
    urgency: 'ROUTINE',
    response_minutes: 30,
    resolution_minutes: 240,
    escalation_role: '',
    demo_only: true,
    pause_resolution_when_all_work_on_hold: false
  });
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    try {
      const [locationList, bindingList, catalogList, routeList, teamList] = await Promise.all([
        api.locations(),
        api.qrBindings(),
        api.catalog(),
        api.serviceRoutes(),
        api.teamOptions()
      ]);
      setLocations(locationList.locations || []);
      setBindings(bindingList.bindings || []);
      setCatalog(catalogList.services || []);
      setRouteServices(routeList.services || []);
      setTeams(teamList.teams || []);

      // Policy views: recording/retention, caller session and SLA. Each is admin-scoped.
      const [policyResult, callerResult, slaResult, cleanupResult] = await Promise.all([
        api.recordingPolicy(),
        api.callerSessionPolicy(),
        api.slaPolicies(),
        api.cleanupPreview()
      ]);
      setPolicy(policyResult.policy || null);
      setPolicyAudit(policyResult.audit || []);
      setCallerPolicy(callerResult.policy || null);
      setIdleHours(String(callerResult.policy?.idle_timeout_hours ?? ''));
      setSlaPolicies(slaResult.policies || []);
      setCleanup(cleanupResult.preview || null);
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
    setMessage('');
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

  const refreshPresence = async () => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      await api.refreshPresence();
      setMessage('Synthetic presence moved to now, so eligible runners can receive work again.');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const skillsFor = (service) => {
    const teamId = Number(routingDraft[service.service_id]?.team_id || service.team_id || 0);
    const team = teams.find((entry) => entry.team_id === teamId);
    return team?.skills || [];
  };

  const chooseTeam = (service, teamId) => {
    const team = teams.find((entry) => entry.team_id === teamId);
    const skills = team?.skills || [];
    const keepSkill = skills.includes(service.required_skill) ? service.required_skill : skills[0] || '';
    setRoutingDraft({ ...routingDraft, [service.service_id]: { team_id: teamId, required_skill: keepSkill } });
  };

  const saveRouting = async (service) => {
    const draft = routingDraft[service.service_id] || {};
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.updateRouting(service.service_id, {
        team_id: draft.team_id,
        required_skill: draft.required_skill,
        expected_version: service.version
      });
      setMessage(
        `${result.service.display_name} now routes to ${result.service.team_label} (needs ${result.service.required_skill}). Waiting unowned work picks this up on its next attempt.`
      );
      setRoutingDraft({ ...routingDraft, [service.service_id]: undefined });
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const byDepartment = routeServices.reduce((groups, service) => {
    const key = service.department || 'No department';
    groups[key] = groups[key] || [];
    groups[key].push(service);
    return groups;
  }, {});

  return (
    <AppShell title="Settings">
      {error ? <p className="error-text">{error}</p> : null}
      {message ? <p className="muted">{message}</p> : null}

      {issued ? (
        <section className="card receipt">
          <h2>QR issued for {issued.location_label}</h2>
          <p className="muted">
            The raw token is shown once; only its hash is stored, so it cannot be reconstructed later. Revoking the binding
            ends access.
          </p>
          <p className="mono wrap">
            {issued.browser_base}
            {issued.caller_path}
          </p>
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
        <h2>Service routing</h2>
        <p className="muted">
          A service routes to an active site team and a skill that team's members actually hold. Saving writes the route the
          dispatcher reads; a team without a holder of that skill is refused instead of silently failing later.
        </p>
        {Object.keys(byDepartment).map((department) => (
          <div key={department} className="department-group">
            <h3>{department}</h3>
            <ul className="ticket-list">
              {byDepartment[department].map((service) => (
                <li key={service.service_id}>
                  <div>
                    <strong>{service.display_name}</strong>
                    <p className="muted">
                      {service.service_code} · required: {(service.required_fields || []).join(', ') || 'none'} ·{' '}
                      {service.items} item(s) · version {service.version}
                      {service.human_review_required ? ' · staff review' : ''}
                    </p>
                    {service.has_active_route ? (
                      <p className="muted">
                        Route: {service.team_label} needs {service.required_skill}
                      </p>
                    ) : (
                      <p className="error-text">No active route: dispatch keeps this work unassigned.</p>
                    )}
                  </div>
                  <div className="stack">
                    <select
                      value={routingDraft[service.service_id]?.team_id || ''}
                      onChange={(event) => chooseTeam(service, Number(event.target.value))}
                    >
                      <option value="">Select a team</option>
                      {teams.map((team) => (
                        <option key={team.team_id} value={team.team_id}>
                          {team.label} ({team.members})
                        </option>
                      ))}
                    </select>
                    <select
                      value={routingDraft[service.service_id]?.required_skill || ''}
                      onChange={(event) =>
                        setRoutingDraft({
                          ...routingDraft,
                          [service.service_id]: { ...routingDraft[service.service_id], required_skill: event.target.value }
                        })
                      }
                    >
                      <option value="">Select a skill</option>
                      {(skillsFor(service) || []).map((skill) => (
                        <option key={skill} value={skill}>
                          {skill}
                        </option>
                      ))}
                    </select>
                    <button
                      className="button"
                      type="button"
                      disabled={
                        busy ||
                        !routingDraft[service.service_id]?.team_id ||
                        !routingDraft[service.service_id]?.required_skill
                      }
                      onClick={() => saveRouting(service)}
                    >
                      Save routing
                    </button>
                  </div>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </section>

      <section className="card">
        <h2>Recording and retention policy</h2>
        {policy ? (
          <>
            <p className="muted">
              Mode {policy.policy_mode} · version {policy.version} · cleanup {policy.cleanup_enabled ? 'enabled' : 'disabled'} ·
              retention {policy.retention_days ?? 'unset'} day(s) · orphan {policy.orphan_hours ?? 'unset'} hour(s)
            </p>
            <p className="muted">{policy.recording_notice || 'No recording notice is configured yet.'}</p>
            <div className="answer-row">
              <button
                className="button"
                type="button"
                disabled={busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    const result = await api.updateRecordingPolicy({
                      policy_mode: 'SYNTHETIC',
                      recording_notice: 'Synthetic demo notice: caller audio stays on this machine and is kept for 7 days.',
                      retention_days: 7,
                      cleanup_enabled: false,
                      expected_version: policy.version
                    });
                    setPolicy(result.policy);
                    setMessage('Recording policy updated. Cleanup stays off until an approved notice and window exist.');
                    await load();
                  } catch (err) {
                    setError(err.message);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Save synthetic notice
              </button>
              <button
                className="button button-secondary"
                type="button"
                disabled={busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    const result = await api.runCleanup();
                    setCleanup(result.preview);
                    setMessage(result.preview.notice);
                    await load();
                  } catch (err) {
                    setError(err.message);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Run cleanup
              </button>
            </div>
          </>
        ) : (
          <p className="muted">No recording policy row exists for this site yet.</p>
        )}
        {cleanup ? (
          <p className="notice">
            Cleanup preview: {cleanup.deletable} deletable · {cleanup.pending_objects} pending · {cleanup.held_objects} under legal hold ·{' '}
            {cleanup.orphan_objects} orphan upload(s). {cleanup.notice}
          </p>
        ) : null}
        {policyAudit.length ? (
          <details>
            <summary>Policy and media audit ({policyAudit.length})</summary>
            <ul className="timeline">
              {policyAudit.map((entry, index) => (
                <li key={index}>
                  <span className="mono">{new Date(entry.created_at).toLocaleString()}</span> {entry.object_type} · {entry.action}
                  {entry.reason ? ` · ${entry.reason}` : ''}
                </li>
              ))}
            </ul>
          </details>
        ) : null}
      </section>

      <section className="card">
        <h2>Caller session policy</h2>
        {callerPolicy ? (
          <>
            <p className="muted">
              Version {callerPolicy.version} · an idle caller session expires after {callerPolicy.idle_timeout_hours} hour(s).
              Activity renews it; unattended polling never does.
            </p>
            <div className="answer-row">
              <input value={idleHours} onChange={(event) => setIdleHours(event.target.value)} placeholder="Hours (1-720)" />
              <button
                className="button"
                type="button"
                disabled={busy || !idleHours}
                onClick={async () => {
                  setBusy(true);
                  try {
                    const result = await api.updateCallerSessionPolicy({
                      idle_timeout_hours: Number(idleHours),
                      expected_version: callerPolicy.version
                    });
                    setCallerPolicy(result.policy);
                    setMessage('Caller session policy updated with a new version and an audit row.');
                    await load();
                  } catch (err) {
                    setError(err.message);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Save caller session policy
              </button>
            </div>
          </>
        ) : (
          <p className="muted">No caller session policy row exists yet.</p>
        )}
      </section>

      <section className="card">
        <h2>SLA policies</h2>
        <p className="muted">
          Every version is synthetic demo data. A hospital-approved threshold still has to come from the owner; this editor only
          stores and versions what the desk configures.
        </p>
        <ul className="ticket-list">
          {slaPolicies.map((entry) => (
            <li key={entry.policy_id}>
              <div>
                <strong>
                  {entry.service_code} · {entry.urgency}
                </strong>
                <p className="muted">
                  version {entry.policy_version} · respond {entry.response_minutes} min · resolve {entry.resolution_minutes} min ·{' '}
                  {entry.active ? 'active' : 'superseded'}
                  {entry.demo_only ? ' · synthetic' : ''}
                  {entry.pause_resolution_when_all_work_on_hold ? ' · pauses on all-on-hold' : ''}
                </p>
              </div>
            </li>
          ))}
          {slaPolicies.length === 0 ? <li className="muted">No SLA policy version exists for this site yet.</li> : null}
        </ul>
        <div className="form-grid">
          <label className="field">
            <span>Service</span>
            <select value={slaDraft.service_code} onChange={(event) => setSlaDraft({ ...slaDraft, service_code: event.target.value })}>
              {routeServices.map((service) => (
                <option key={service.service_code} value={service.service_code}>
                  {service.display_name}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Urgency</span>
            <select value={slaDraft.urgency} onChange={(event) => setSlaDraft({ ...slaDraft, urgency: event.target.value })}>
              <option value="ROUTINE">Routine</option>
              <option value="URGENT">Urgent</option>
              <option value="POSSIBLE_HAZARD">Possible hazard</option>
            </select>
          </label>
          <label className="field">
            <span>Response minutes</span>
            <input
              value={slaDraft.response_minutes}
              onChange={(event) => setSlaDraft({ ...slaDraft, response_minutes: Number(event.target.value) })}
            />
          </label>
          <label className="field">
            <span>Resolution minutes</span>
            <input
              value={slaDraft.resolution_minutes}
              onChange={(event) => setSlaDraft({ ...slaDraft, resolution_minutes: Number(event.target.value) })}
            />
          </label>
          <label className="field">
            <span>Escalation role (optional)</span>
            <input
              value={slaDraft.escalation_role}
              onChange={(event) => setSlaDraft({ ...slaDraft, escalation_role: event.target.value })}
            />
          </label>
        </div>
        <button
          className="button"
          type="button"
          disabled={busy}
          onClick={async () => {
            setBusy(true);
            try {
              await api.createSlaPolicy(slaDraft);
              setMessage('A new SLA policy version is active and the previous one is superseded.');
              await load();
            } catch (err) {
              setError(err.message);
            } finally {
              setBusy(false);
            }
          }}
        >
          Add policy version
        </button>
      </section>

      <section className="card">
        <h2>Synthetic demo controls</h2>
        <p className="muted">
          The roster presence window is 120 seconds, so the demo states that runners are present before showing assignment.
          This does not simulate physical delivery and it never invents an owner.
        </p>
        <button className="button" type="button" disabled={busy} onClick={refreshPresence}>
          Refresh synthetic presence
        </button>
      </section>

      <section className="card">
        <h2>Catalog (read-only list)</h2>
        <ul className="ticket-list">
          {catalog.map((service) => (
            <li key={service.service_code}>
              <div>
                <strong>{service.display_name}</strong>
                <p className="muted">
                  {service.service_code} · required: {(service.required_fields || []).join(', ') || 'none'}
                  {service.human_review_required ? ' · staff review' : ''} · {service.items.length} item(s)
                </p>
              </div>
            </li>
          ))}
        </ul>
        <p className="muted">
          Service and item editing, and the SLA and policy editors, belong to later gates. Nothing here pretends to be
          hospital-approved policy.
        </p>
      </section>
    </AppShell>
  );
}
