import { useCallback, useEffect, useMemo, useState } from 'react';
import { QRCodeSVG } from 'qrcode.react';
import {
  ArrowLeft,
  Building2,
  CalendarClock,
  Fingerprint,
  Info,
  ListTree,
  MapPin,
  Mic,
  Pencil,
  Plus,
  PowerOff,
  QrCode,
  Search,
  Settings2,
  Trash2,
  Users
} from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Input, Select, Textarea } from '../components/ui/index.js';
import { cn } from '../lib/ui.js';

/* U14/M03 workspace settings, rebuilt from 02-admin/pages/desktop.
 *
 * The reference frame is one Administration header with a primary tab row (Locations & services, Staff
 * assignment, Response policies, Recording policy, Caller sessions), a secondary row inside the first tab
 * (Locations & QR, Service catalog), and the location registry as a card per location with four actions.
 * Every control here writes real rows; the SLA editor keeps labelling its versions synthetic.
 */
const PRIMARY_TABS = [
  { key: 'locations', label: 'Locations & services', icon: MapPin },
  { key: 'staff', label: 'Staff assignment', icon: Users },
  { key: 'response', label: 'Response policies', icon: CalendarClock },
  { key: 'recording', label: 'Recording policy', icon: Mic },
  { key: 'caller', label: 'Caller sessions', icon: Fingerprint }
];

const LOCATION_TABS = [
  { key: 'registry', label: 'Locations & QR', icon: MapPin },
  { key: 'catalog', label: 'Service catalog', icon: ListTree }
];

export default function AdminSettings() {
  const [tab, setTab] = useState('locations');
  const [subTab, setSubTab] = useState('registry');
  const [locations, setLocations] = useState([]);
  const [locationSearch, setLocationSearch] = useState('');
  const [bindings, setBindings] = useState([]);
  const [catalog, setCatalog] = useState([]);
  const [routeServices, setRouteServices] = useState([]);
  const [teams, setTeams] = useState([]);
  const [routingDraft, setRoutingDraft] = useState({});
  const [qrDialog, setQrDialog] = useState(null);
  const [editLocation, setEditLocation] = useState(null);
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

  // Issue a fresh QR. The raw token is shown once, so opening or viewing a code re-issues rather than
  // pretending the stored hash can be turned back into a link.
  const issue = async (locationId, label, mode = 'panel') => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.issueQR(locationId, label);
      const issuedEntry = { ...result, location_label: label, mode };
      setIssued(issuedEntry);
      if (mode === 'qr') setQrDialog(issuedEntry);
      if (mode === 'open') window.open(`${result.browser_base}${result.caller_path}`, '_blank', 'noopener');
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

  const setActive = async (location, active) => {
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.updateLocation(location.location_id, { active });
      setMessage(
        active
          ? `${result.location.label} is active again and can be scanned.`
          : `${result.location.label} was deactivated: the registry keeps it, callers can no longer resolve it.`
      );
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const saveLocation = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const aliases = (editLocation.aliasesText || '')
        .split(',')
        .map((value) => value.trim())
        .filter(Boolean);
      const result = await api.updateLocation(editLocation.location_id, { label: editLocation.label, aliases });
      setMessage(
        `${result.location.label} saved. Alias conflicts are refused, so one room never answers to another room's name.`
      );
      setEditLocation(null);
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

  const byDepartment = useMemo(
    () =>
      routeServices.reduce((groups, service) => {
        const key = service.department || 'No department';
        groups[key] = groups[key] || [];
        groups[key].push(service);
        return groups;
      }, {}),
    [routeServices]
  );

  const activeBindings = bindings.filter((binding) => binding.active);

  const visibleLocations = locations.filter((location) => {
    const needle = locationSearch.trim().toLowerCase();
    if (!needle) return true;
    return (
      (location.label || '').toLowerCase().includes(needle) ||
      (location.code || '').toLowerCase().includes(needle) ||
      (location.aliases || []).some((alias) => alias.toLowerCase().includes(needle))
    );
  });

  return (
    <AppShell title="Settings">
      <div className="stack">
        <p className="eyebrow">Administration</p>
        <h2 className="page-title">Workspace settings</h2>
        <p className="page-lede">Manage locations, service routing and your team&apos;s capacity.</p>
      </div>

      <div className="tab-bar">
        {PRIMARY_TABS.map((entry) => {
          const Icon = entry.icon;
          return (
            <button
              key={entry.key}
              type="button"
              className={cn('tab-pill', tab === entry.key ? 'tab-pill-active' : '')}
              aria-pressed={tab === entry.key}
              onClick={() => setTab(entry.key)}
            >
              <Icon size={16} />
              {entry.label}
            </button>
          );
        })}
      </div>

      {error ? <p className="error-text">{error}</p> : null}
      {message ? <p className="notice m-0">{message}</p> : null}

      {tab === 'locations' ? (
        <>
          <div className="sub-tab-row">
            {LOCATION_TABS.map((entry) => {
              const Icon = entry.icon;
              return (
                <button
                  key={entry.key}
                  type="button"
                  className={cn('sub-tab', subTab === entry.key ? 'sub-tab-active' : '')}
                  aria-pressed={subTab === entry.key}
                  onClick={() => setSubTab(entry.key)}
                >
                  <Icon size={15} />
                  {entry.label}
                </button>
              );
            })}
          </div>

          {subTab === 'registry' ? (
            <>
              <div className="flex flex-wrap items-end justify-between gap-3">
                <div className="stack">
                  <h3 className="m-0 text-h2">Location registry</h3>
                  <p className="muted m-0">
                    {locations.length} hierarchical location{locations.length === 1 ? '' : 's'} · parent and alias conflicts
                    are checked on save
                  </p>
                </div>
                <Button
                  type="button"
                  disabled={busy}
                  onClick={() => {
                    setEditLocation({ location_id: '', label: '', aliasesText: '', isNew: true });
                    setMessage(
                      'Adding a location is not available in this build: the registry edits what the seed installed, and creating rows would need the parent hierarchy rules first.'
                    );
                  }}
                >
                  <Plus size={16} />
                  Add location
                </Button>
              </div>

              <div className="search-wrap max-w-[520px]">
                <Search size={16} />
                <Input
                  value={locationSearch}
                  onChange={(event) => setLocationSearch(event.target.value)}
                  placeholder="Search locations or aliases"
                  aria-label="Search locations or aliases"
                />
              </div>

              <div className="registry-grid">
                {visibleLocations.map((location) => (
                  <article key={location.location_id} className="registry-card">
                    <div className="registry-head">
                      <span className="registry-icon" aria-hidden="true">
                        <MapPin size={17} />
                      </span>
                      <div className="min-w-0">
                        <h4 className="registry-title">{location.label}</h4>
                        <p className="registry-meta">
                          {location.code} · {location.kind} · v{location.version} ·{' '}
                          <span className={location.active ? 'text-[#1d6b3d]' : 'text-[#a12e20]'}>
                            {location.active ? 'Active' : 'Inactive'}
                          </span>
                        </p>
                        <p className="registry-aliases">
                          Aliases: {(location.aliases || []).length ? (location.aliases || []).join(', ') : 'none'}
                        </p>
                      </div>
                    </div>

                    <div className="registry-actions">
                      <Button
                        variant="secondary"
                        type="button"
                        disabled={busy || !location.active}
                        title={
                          location.active
                            ? 'Issue a fresh link and open the caller page for this location'
                            : 'An inactive location cannot be scanned'
                        }
                        onClick={() => issue(location.location_id, location.label, 'open')}
                      >
                        Open QR Link
                      </Button>
                      <Button
                        variant="secondary"
                        type="button"
                        disabled={busy || !location.active}
                        title="Issue a fresh token and show the code. The raw link is shown once, so the code is re-issued."
                        onClick={() => issue(location.location_id, location.label, 'qr')}
                      >
                        <QrCode size={15} />
                        View QR
                      </Button>
                      <Button
                        variant="secondary"
                        type="button"
                        disabled={busy}
                        onClick={() =>
                          setEditLocation({
                            location_id: location.location_id,
                            label: location.label,
                            aliasesText: (location.aliases || []).join(', '),
                            code: location.code
                          })
                        }
                      >
                        <Pencil size={15} />
                        Edit
                      </Button>
                      <Button
                        variant="secondary"
                        type="button"
                        disabled={busy}
                        title={location.active ? 'Deactivate this location' : 'Bring this location back'}
                        onClick={() => setActive(location, !location.active)}
                      >
                        {location.active ? <Trash2 size={15} /> : <PowerOff size={15} />}
                        {location.active ? 'Deactivate' : 'Activate'}
                      </Button>
                    </div>
                  </article>
                ))}
                {visibleLocations.length === 0 ? <p className="muted m-0">No location matches that search.</p> : null}
              </div>

              <section className="section">
                <div className="section-head">
                  <span>
                    <QrCode size={17} />
                    QR bindings
                  </span>
                  <span className="muted">{activeBindings.length} active</span>
                </div>
                {bindings.length === 0 ? (
                  <p className="muted m-0">No QR has been issued in this database yet.</p>
                ) : (
                  <ul className="ticket-list">
                    {bindings.map((binding) => (
                      <li key={binding.id}>
                        <div>
                          <strong>{binding.location_label}</strong>
                          <p className="muted m-0">
                            {binding.label} · issued {new Date(binding.issued_at).toLocaleString()} ·{' '}
                            {binding.active ? 'active' : `revoked ${new Date(binding.revoked_at).toLocaleString()}`}
                          </p>
                        </div>
                        {binding.active ? (
                          <Button variant="secondary" type="button" disabled={busy} onClick={() => revoke(binding.id)}>
                            Revoke
                          </Button>
                        ) : null}
                      </li>
                    ))}
                  </ul>
                )}
                <p className="muted m-0">
                  Raw link text is not recoverable from the stored hash; issue another QR to reopen a location.
                </p>
              </section>
            </>
          ) : (
            <section className="section">
              <div className="section-head">
                <span>
                  <ListTree size={17} />
                  Service catalog
                </span>
                <span className="muted">{catalog.length} services</span>
              </div>
              <table className="data-table">
                <thead>
                  <tr>
                    <th>Service</th>
                    <th>Required facts</th>
                    <th>Items</th>
                    <th>Routing</th>
                  </tr>
                </thead>
                <tbody>
                  {catalog.map((service) => {
                    const route = routeServices.find((entry) => entry.service_code === service.service_code);
                    return (
                      <tr key={service.service_code}>
                        <td>
                          <strong className="text-foreground">{service.display_name}</strong>
                          <span className="mono block">{service.service_code}</span>
                          {service.human_review_required ? <Badge variant="pending">Staff review</Badge> : null}
                        </td>
                        <td>{(service.required_fields || []).join(', ') || 'none'}</td>
                        <td>{service.items.length}</td>
                        <td>
                          {route?.has_active_route ? (
                            <>
                              <strong className="text-foreground">{route.team_label}</strong>
                              <span className="muted block">needs {route.required_skill}</span>
                            </>
                          ) : (
                            <span className="error-text">No active route: dispatch keeps this work unassigned.</span>
                          )}
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </section>
          )}
        </>
      ) : null}

      {tab === 'staff' ? (
        <>
          <section className="section">
            <div className="section-head">
              <span>
                <Users size={17} />
                Site teams
              </span>
              <span className="muted">{teams.length} teams</span>
            </div>
            <ul className="ticket-list">
              {teams.map((team) => (
                <li key={team.team_id}>
                  <div>
                    <strong>{team.label}</strong>
                    <p className="muted m-0">
                      {team.members} member(s) · skills: {(team.skills || []).join(', ') || 'none'}
                      {team.zone ? ` · zone ${team.zone}` : ''}
                      {team.department ? ` · ${team.department}` : ''}
                    </p>
                  </div>
                </li>
              ))}
              {teams.length === 0 ? <li className="muted">No active site team exists yet.</li> : null}
            </ul>
          </section>

          <section className="section">
            <div className="section-head">
              <span>
                <Settings2 size={17} />
                Service routing
              </span>
            </div>
            <p className="muted m-0">
              A service routes to an active site team and a skill that team&apos;s members actually hold. Saving writes the
              route the dispatcher reads; a team without a holder of that skill is refused instead of silently failing later.
            </p>
            {Object.keys(byDepartment).map((department) => (
              <div key={department} className="department-group">
                <h3>{department}</h3>
                <ul className="ticket-list">
                  {byDepartment[department].map((service) => (
                    <li key={service.service_id}>
                      <div>
                        <strong>{service.display_name}</strong>
                        <p className="muted m-0">
                          {service.service_code} · required: {(service.required_fields || []).join(', ') || 'none'} ·{' '}
                          {service.items} item(s) · version {service.version}
                          {service.human_review_required ? ' · staff review' : ''}
                        </p>
                        {service.has_active_route ? (
                          <p className="muted m-0">
                            Route: {service.team_label} needs {service.required_skill}
                          </p>
                        ) : (
                          <p className="error-text">No active route: dispatch keeps this work unassigned.</p>
                        )}
                      </div>
                      <div className="stack min-w-[230px]">
                        <Select
                          value={routingDraft[service.service_id]?.team_id || ''}
                          onChange={(event) => chooseTeam(service, Number(event.target.value))}
                          aria-label={`Team for ${service.display_name}`}
                        >
                          <option value="">Select a team</option>
                          {teams.map((team) => (
                            <option key={team.team_id} value={team.team_id}>
                              {team.label} ({team.members})
                            </option>
                          ))}
                        </Select>
                        <Select
                          value={routingDraft[service.service_id]?.required_skill || ''}
                          onChange={(event) =>
                            setRoutingDraft({
                              ...routingDraft,
                              [service.service_id]: {
                                ...routingDraft[service.service_id],
                                required_skill: event.target.value
                              }
                            })
                          }
                          aria-label={`Skill for ${service.display_name}`}
                        >
                          <option value="">Select a skill</option>
                          {(skillsFor(service) || []).map((skill) => (
                            <option key={skill} value={skill}>
                              {skill}
                            </option>
                          ))}
                        </Select>
                        <Button
                          type="button"
                          disabled={
                            busy ||
                            !routingDraft[service.service_id]?.team_id ||
                            !routingDraft[service.service_id]?.required_skill
                          }
                          onClick={() => saveRouting(service)}
                        >
                          Save routing
                        </Button>
                      </div>
                    </li>
                  ))}
                </ul>
              </div>
            ))}
          </section>

          <section className="section">
            <div className="section-head">
              <span>
                <Building2 size={17} />
                Synthetic demo controls
              </span>
            </div>
            <p className="muted m-0">
              The roster presence window is 120 seconds, so the demo states that runners are present before showing
              assignment. This does not simulate physical delivery and it never invents an owner.
            </p>
            <Button variant="secondary" type="button" disabled={busy} onClick={refreshPresence}>
              Refresh synthetic presence
            </Button>
          </section>
        </>
      ) : null}

      {tab === 'response' ? (
        <section className="section">
          <div className="section-head">
            <span>
              <CalendarClock size={17} />
              SLA policies
            </span>
            <span className="muted">{slaPolicies.length} versions</span>
          </div>
          <p className="muted m-0">
            Every version is synthetic demo data. A hospital-approved threshold still has to come from the owner; this editor
            only stores and versions what the desk configures, and the dashboard reads the active version per service and
            urgency.
          </p>
          <ul className="ticket-list">
            {slaPolicies.map((entry) => (
              <li key={entry.policy_id}>
                <div>
                  <strong>
                    {entry.service_code} · {entry.urgency}
                  </strong>
                  <p className="muted m-0">
                    version {entry.policy_version} · respond {entry.response_minutes} min · resolve{' '}
                    {entry.resolution_minutes} min · {entry.active ? 'active' : 'superseded'}
                    {entry.demo_only ? ' · synthetic' : ''}
                    {entry.pause_resolution_when_all_work_on_hold ? ' · pauses on all-on-hold' : ''}
                  </p>
                </div>
              </li>
            ))}
            {slaPolicies.length === 0 ? <li className="muted">No SLA policy version exists for this site yet.</li> : null}
          </ul>

          <div className="intake-grid">
            <label className="field">
              <span>Service</span>
              <Select
                value={slaDraft.service_code}
                onChange={(event) => setSlaDraft({ ...slaDraft, service_code: event.target.value })}
              >
                {routeServices.map((service) => (
                  <option key={service.service_code} value={service.service_code}>
                    {service.display_name}
                  </option>
                ))}
              </Select>
            </label>
            <label className="field">
              <span>Urgency</span>
              <Select
                value={slaDraft.urgency}
                onChange={(event) => setSlaDraft({ ...slaDraft, urgency: event.target.value })}
              >
                <option value="ROUTINE">Routine</option>
                <option value="URGENT">Urgent</option>
                <option value="POSSIBLE_HAZARD">Possible hazard</option>
              </Select>
            </label>
            <label className="field">
              <span>Response minutes</span>
              <Input
                value={slaDraft.response_minutes}
                onChange={(event) => setSlaDraft({ ...slaDraft, response_minutes: Number(event.target.value) })}
              />
            </label>
            <label className="field">
              <span>Resolution minutes</span>
              <Input
                value={slaDraft.resolution_minutes}
                onChange={(event) => setSlaDraft({ ...slaDraft, resolution_minutes: Number(event.target.value) })}
              />
            </label>
            <label className="field">
              <span>Escalation role (optional)</span>
              <Input
                value={slaDraft.escalation_role}
                onChange={(event) => setSlaDraft({ ...slaDraft, escalation_role: event.target.value })}
              />
            </label>
          </div>
          <Button
            type="button"
            disabled={busy}
            onClick={async () => {
              setBusy(true);
              setError('');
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
          </Button>
        </section>
      ) : null}

      {tab === 'recording' ? (
        <section className="section">
          <div className="section-head">
            <span>
              <Mic size={17} />
              Recording and retention policy
            </span>
            {policy ? <Badge variant={policy.cleanup_enabled ? 'pending' : 'routine'}>{policy.policy_mode}</Badge> : null}
          </div>
          {policy ? (
            <>
              <p className="muted m-0">
                Mode {policy.policy_mode} · version {policy.version} · cleanup{' '}
                {policy.cleanup_enabled ? 'enabled' : 'disabled'} · retention {policy.retention_days ?? 'unset'} day(s) ·
                orphan {policy.orphan_hours ?? 'unset'} hour(s)
              </p>
              <p className="muted m-0">{policy.recording_notice || 'No recording notice is configured yet.'}</p>
              <div className="toolbar-row">
                <Button
                  type="button"
                  disabled={busy}
                  onClick={async () => {
                    setBusy(true);
                    setError('');
                    try {
                      const result = await api.updateRecordingPolicy({
                        policy_mode: 'SYNTHETIC',
                        recording_notice:
                          'Synthetic demo notice: caller audio stays on this machine and is kept for 7 days.',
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
                </Button>
                <Button
                  variant="secondary"
                  type="button"
                  disabled={busy}
                  onClick={async () => {
                    setBusy(true);
                    setError('');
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
                </Button>
              </div>
            </>
          ) : (
            <p className="muted m-0">No recording policy row exists for this site yet.</p>
          )}

          {cleanup ? (
            <p className="notice m-0">
              Cleanup preview: {cleanup.deletable} deletable · {cleanup.pending_objects} pending · {cleanup.held_objects} under
              legal hold · {cleanup.orphan_objects} orphan upload(s). {cleanup.notice}
            </p>
          ) : null}

          {policyAudit.length ? (
            <details>
              <summary className="disclosure">
                <Info size={15} />
                Policy and media audit ({policyAudit.length})
              </summary>
              <div className="disclosure-panel mt-3">
                <ul className="timeline m-0">
                  {policyAudit.map((entry, index) => (
                    <li key={index}>
                      <span className="mono">{new Date(entry.created_at).toLocaleString()}</span> {entry.object_type} ·{' '}
                      {entry.action}
                      {entry.reason ? ` · ${entry.reason}` : ''}
                    </li>
                  ))}
                </ul>
              </div>
            </details>
          ) : null}
        </section>
      ) : null}

      {tab === 'caller' ? (
        <section className="section">
          <div className="section-head">
            <span>
              <Fingerprint size={17} />
              Caller session policy
            </span>
            {callerPolicy ? <span className="muted">Version {callerPolicy.version}</span> : null}
          </div>
          {callerPolicy ? (
            <>
              <p className="muted m-0">
                An idle caller session expires after {callerPolicy.idle_timeout_hours} hour(s). Activity renews it;
                unattended polling never does.
              </p>
              <div className="toolbar-row">
                <Input
                  className="max-w-[180px]"
                  value={idleHours}
                  onChange={(event) => setIdleHours(event.target.value)}
                  placeholder="Hours (1-720)"
                  aria-label="Idle timeout hours"
                />
                <Button
                  type="button"
                  disabled={busy || !idleHours}
                  onClick={async () => {
                    setBusy(true);
                    setError('');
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
                </Button>
              </div>
            </>
          ) : (
            <p className="muted m-0">No caller session policy row exists yet.</p>
          )}
        </section>
      ) : null}

      {editLocation ? (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-label="Edit location">
          <form className="modal" onSubmit={saveLocation}>
            <h3 className="m-0 text-h2">
              {editLocation.isNew ? 'Add location' : `Edit ${editLocation.code || 'location'}`}
            </h3>
            {editLocation.isNew ? (
              <p className="muted m-0">
                This build does not create locations: the registry edits the hierarchy the seed installed, so a new row would
                have no parent rules yet.
              </p>
            ) : (
              <>
                <label className="field">
                  <span>Display name</span>
                  <Input
                    value={editLocation.label}
                    onChange={(event) => setEditLocation({ ...editLocation, label: event.target.value })}
                    required
                  />
                </label>
                <label className="field">
                  <span>Aliases (comma separated)</span>
                  <Textarea
                    rows={2}
                    value={editLocation.aliasesText}
                    onChange={(event) => setEditLocation({ ...editLocation, aliasesText: event.target.value })}
                    placeholder="ANNEX, Floor 1"
                  />
                </label>
                <p className="muted m-0">
                  Two locations may not claim the same alias for this site: the caller resolver would otherwise have to guess.
                </p>
              </>
            )}
            <div className="toolbar-row justify-end">
              <Button variant="secondary" type="button" onClick={() => setEditLocation(null)}>
                Cancel
              </Button>
              {!editLocation.isNew ? (
                <Button type="submit" disabled={busy || !editLocation.label.trim()}>
                  Save location
                </Button>
              ) : null}
            </div>
          </form>
        </div>
      ) : null}

      {qrDialog ? (
        <div className="modal-backdrop" role="dialog" aria-modal="true" aria-label="Location QR code">
          <div className="modal items-center text-center">
            <h3 className="m-0 text-h2">{qrDialog.location_label}</h3>
            <p className="muted m-0">
              A fresh token was issued for this location. The raw link is shown once here; only its hash is stored, and
              revoking the binding ends access.
            </p>
            <div className="qr-canvas">
              <QRCodeSVG value={`${qrDialog.browser_base}${qrDialog.caller_path}`} size={188} />
            </div>
            <p className="mono wrap m-0 text-secondary">
              {qrDialog.browser_base}
              {qrDialog.caller_path}
            </p>
            <div className="toolbar-row justify-center">
              <Button
                variant="secondary"
                type="button"
                onClick={() => navigator.clipboard?.writeText(`${qrDialog.browser_base}${qrDialog.caller_path}`)}
              >
                Copy link
              </Button>
              <Button
                variant="secondary"
                type="button"
                onClick={() => window.open(`${qrDialog.browser_base}${qrDialog.caller_path}`, '_blank', 'noopener')}
              >
                Open caller page
              </Button>
              <Button type="button" onClick={() => setQrDialog(null)}>
                Done
              </Button>
            </div>
          </div>
        </div>
      ) : null}

      {issued && !qrDialog ? (
        <section className="section">
          <div className="section-head">
            <span>
              <QrCode size={17} />
              QR issued for {issued.location_label}
            </span>
          </div>
          <p className="muted m-0">
            The raw token is shown once; only its hash is stored, so it cannot be reconstructed later. Revoking the binding
            ends access.
          </p>
          <p className="mono wrap m-0">
            {issued.browser_base}
            {issued.caller_path}
          </p>
          <div className="toolbar-row">
            <Button variant="secondary" type="button" onClick={() => setQrDialog(issued)} title="Show the code for this token">
              <QrCode size={15} />
              View QR
            </Button>
            <Button variant="secondary" type="button" onClick={() => setIssued(null)}>
              <ArrowLeft size={15} />
              Dismiss
            </Button>
          </div>
        </section>
      ) : null}
    </AppShell>
  );
}
