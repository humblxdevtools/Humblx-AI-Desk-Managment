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
  Play,
  QrCode,
  RefreshCw,
  Save,
  Search,
  Settings2,
  Trash2,
  Users
} from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api } from '../lib/api.js';
import { Badge, Button, Input, Select, Textarea } from '../components/ui/index.js';
import { Modal, ModalActions } from '../components/ui/Modal.jsx';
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
  const [profiles, setProfiles] = useState([]);
  const [teamDialog, setTeamDialog] = useState(null);
  const [profileDialog, setProfileDialog] = useState(null);
  const [serviceDialog, setServiceDialog] = useState(null);
  const [itemDialog, setItemDialog] = useState(null);
  const [routingDraft, setRoutingDraft] = useState({});
  const [qrDialog, setQrDialog] = useState(null);
  const [editLocation, setEditLocation] = useState(null);
  const [slaDialogOpen, setSlaDialogOpen] = useState(false);
  const [recDraft, setRecDraft] = useState(emptyRecordingDraft());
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
      const [locationList, bindingList, catalogList, routeList, teamList, profileList] = await Promise.all([
        api.locations(),
        api.qrBindings(),
        api.catalog(),
        api.serviceRoutes(),
        api.teamOptions(),
        api.assignmentProfiles()
      ]);
      setLocations(locationList.locations || []);
      setBindings(bindingList.bindings || []);
      setCatalog(catalogList.services || []);
      setRouteServices(routeList.services || []);
      setTeams(teamList.teams || []);
      setProfiles(profileList.profiles || []);

      const [policyResult, callerResult, slaResult, cleanupResult] = await Promise.all([
        api.recordingPolicy(),
        api.callerSessionPolicy(),
        api.slaPolicies(),
        api.cleanupPreview()
      ]);
      setPolicy(policyResult.policy || null);
      setRecDraft(recordingDraftFrom(policyResult.policy));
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

  const saveRecording = async (event) => {
    event.preventDefault();
    if (!policy) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await api.updateRecordingPolicy({
        policy_mode: recDraft.policy_mode,
        policy_reference: recDraft.policy_reference,
        recording_notice: recDraft.recording_notice,
        retention_days: recDraft.retention_days === '' ? null : Number(recDraft.retention_days),
        orphan_hours: recDraft.orphan_hours === '' ? null : Number(recDraft.orphan_hours),
        cleanup_enabled: recDraft.cleanup_enabled,
        urgent_help_label: recDraft.urgent_help_label,
        urgent_help_phone: recDraft.urgent_help_phone,
        expected_version: policy.version
      });
      setPolicy(result.policy);
      setRecDraft(recordingDraftFrom(result.policy));
      setMessage('Recording policy saved as a new version with an audit row.');
      await load();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const runCleanupPreview = async () => {
    setBusy(true);
    setError('');
    setMessage('');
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
  };

  const saveCallerSession = async () => {
    if (!callerPolicy) return;
    setBusy(true);
    setError('');
    setMessage('');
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
                    setEditLocation({ location_id: '', code: '', label: '', kind: 'WARD', parent_id: '', aliasesText: '', isNew: true });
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
                        variant="caller"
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
            <section className="stack">
              <div className="flex flex-wrap items-end justify-between gap-3">
                <div className="stack">
                  <h3 className="m-0 text-h2">Service catalog</h3>
                  <p className="muted m-0">Canonical services, aliases, required fields, item units and human-review policy</p>
                </div>
                <Button type="button" onClick={() => setServiceDialog({})}><Plus size={16} />Add service</Button>
              </div>
              <div className="registry-grid">
                {catalog.map((service) => (
                  <article key={service.service_id} className="registry-card catalog-card">
                    <div className="flex items-start justify-between gap-2">
                      <div><span className="mono text-muted-foreground">{service.service_code}</span><h4 className="registry-title">{service.display_name}</h4></div>
                      <Button variant="secondary" size="sm" type="button" onClick={() => setServiceDialog(service)}><Pencil size={14} />Edit</Button>
                    </div>
                    <p className="registry-meta">{(service.aliases || []).length ? `${service.aliases.join(', ')} · ` : 'No aliases · '}Active · v{service.version || 1}</p>
                    {service.team_code ? <Badge variant="secondary">Team {service.team_code}</Badge> : null}
                    <p className="registry-meta">Required: {(service.required_fields || []).join(', ') || 'none'}</p>
                    <div className="section-head"><strong>Items ({service.items.length})</strong><Button variant="secondary" size="sm" type="button" onClick={() => setItemDialog({ service_id: service.service_id, service_name: service.display_name })}><Plus size={14} />Add item</Button></div>
                    {service.items.map((item) => (
                      <div key={item.item_id} className="catalog-item"><div><strong>{item.display_name}</strong><p className="registry-meta">{item.item_code} · {(item.allowed_units || []).join(', ')} · Active</p></div><Button variant="secondary" size="icon" aria-label={`Edit ${item.display_name}`} onClick={() => setItemDialog({ ...item, service_id: service.service_id, service_name: service.display_name })}><Pencil size={14} /></Button></div>
                    ))}
                  </article>
                ))}
              </div>
            </section>
          )}
        </>
      ) : null}

      {tab === 'staff' ? (
        <>
          <section className="stack">
            <div className="flex flex-wrap items-end justify-between gap-3">
              <div className="stack"><p className="eyebrow">P4 · dispatch eligibility</p><h3 className="m-0 text-h2">Assignment readiness</h3><p className="page-lede">Configure capacity, service skills and zones. Assignment remains fail-closed when skill, shift, site, heartbeat or capacity rules are not satisfied.</p></div>
              <Button type="button" onClick={() => setProfileDialog({ isNew: true })}><Plus size={16} />Add runner</Button>
            </div>
            <div className="section-head"><div><h3 className="m-0 text-h3">Hospital teams</h3><p className="muted m-0">Teams are scoped to this hospital.</p></div><Button type="button" onClick={() => setTeamDialog({ active: true })}><Plus size={15} />Add team</Button></div>
            <div className="registry-grid">
              {teams.map((team) => <article className="team-card" key={team.team_id}><div><strong>{team.label}</strong><p className="registry-meta">{team.department} · {team.zone}<br />{team.active ? 'Active' : 'Inactive'}</p></div><Button variant="secondary" size="sm" onClick={() => setTeamDialog(team)}><Pencil size={14} />Edit</Button></article>)}
            </div>
            <div className="table-scroll"><table className="data-table"><thead><tr><th>Staff / team</th><th>Role</th><th>Skills</th><th>Zones</th><th>Workload weight</th><th>Eligibility signal</th><th /></tr></thead><tbody>
              {profiles.map((profile) => <tr key={profile.staff_id}><td><strong className="text-foreground">{profile.name}</strong><span className="muted block">{profile.team_label}</span></td><td>{profile.role}</td><td>{profile.skills.filter((skill) => skill.active).map((skill) => skill.code).join(', ')}</td><td>{profile.allowed_zones.join(', ')}</td><td>{profile.workload_weight} · weighted queue</td><td className={profile.recent_heartbeat ? 'text-[#1d6b3d]' : 'text-[#805811]'}>{profile.recent_heartbeat ? 'Recent heartbeat' : 'No recent heartbeat'}</td><td><Button variant="secondary" size="sm" onClick={() => setProfileDialog(profile)}><Pencil size={14} />Edit</Button></td></tr>)}
            </tbody></table></div>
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
        <>
          <div className="admin-tab-head">
            <div className="stack">
              <p className="eyebrow">P5 · SLA Configuration</p>
              <h3 className="m-0 text-[19px] font-semibold">Response and resolution policies</h3>
              <p className="page-lede">
                No hospital timing is assumed. Demo policies are visibly synthetic; live use requires hospital-approved
                targets and escalation rules.
              </p>
            </div>
            <div className="flex items-center gap-2">
              <Button variant="secondary" type="button" onClick={load} disabled={busy}>
                <RefreshCw size={15} />
                Refresh
              </Button>
              <Button type="button" onClick={() => setSlaDialogOpen(true)}>
                <Plus size={15} />
                Add policy version
              </Button>
            </div>
          </div>

          {slaPolicies.length === 0 ? (
            <p className="px-4 text-body text-muted-foreground">
              No policy is configured. Requests will have no SLA clock until an administrator adds one.
            </p>
          ) : (
            <div className="sla-grid">
              {slaPolicies.map((entry) => (
                <article key={entry.policy_id} className="sla-card">
                  <div className="flex items-start justify-between gap-2">
                    <strong>
                      {entry.service_code} · {entry.urgency}
                    </strong>
                    <Badge variant={entry.active ? 'active' : 'routine'}>{entry.active ? 'Active' : 'Superseded'}</Badge>
                  </div>
                  <p className="muted m-0">
                    version {entry.policy_version} · respond {entry.response_minutes} min · resolve{' '}
                    {entry.resolution_minutes} min
                    {entry.demo_only ? ' · synthetic' : ''}
                    {entry.pause_resolution_when_all_work_on_hold ? ' · pauses on all-on-hold' : ''}
                  </p>
                </article>
              ))}
            </div>
          )}
        </>
      ) : null}

      {tab === 'recording' ? (
        <>
          <div className="admin-tab-head">
            <div className="stack">
              <h3 className="m-0 text-[19px] font-semibold">Recording and privacy</h3>
              <p className="page-lede">
                Configure recording notice, retention and private-audio controls for this hospital.
              </p>
            </div>
            <Button variant="secondary" type="button" onClick={load} disabled={busy}>
              <RefreshCw size={15} />
              Refresh policy
            </Button>
          </div>

          <div className="recording-grid">
            <form className="section" onSubmit={saveRecording}>
              <p className="muted m-0">
                Saved policy: {policy?.policy_mode ?? 'UNCONFIGURED'} · version {policy?.version ?? 0}. No retention duration
                or approval is supplied automatically.
              </p>
              <div className="form-grid">
                <label className="field">
                  <span className="text-foreground">Policy status</span>
                  <Select
                    value={recDraft.policy_mode}
                    onChange={(event) => setRecDraft({ ...recDraft, policy_mode: event.target.value })}
                  >
                    <option value="UNCONFIGURED">Not configured</option>
                    <option value="SYNTHETIC">Synthetic demo only</option>
                  </Select>
                </label>
                <label className="field">
                  <span className="text-foreground">Approval or policy reference</span>
                  <Input
                    value={recDraft.policy_reference}
                    onChange={(event) => setRecDraft({ ...recDraft, policy_reference: event.target.value })}
                  />
                </label>
                <label className="field field-grow">
                  <span className="text-foreground">Caller recording notice</span>
                  <Textarea
                    rows={3}
                    value={recDraft.recording_notice}
                    onChange={(event) => setRecDraft({ ...recDraft, recording_notice: event.target.value })}
                  />
                </label>
                <label className="field">
                  <span className="text-foreground">Audio age limit for completed requests (days)</span>
                  <Input
                    type="number"
                    min="1"
                    placeholder="Not configured"
                    value={recDraft.retention_days}
                    onChange={(event) => setRecDraft({ ...recDraft, retention_days: event.target.value })}
                  />
                </label>
                <label className="field">
                  <span className="text-foreground">Unsubmitted orphan audio retention (hours)</span>
                  <Input
                    type="number"
                    min="1"
                    placeholder="Not configured"
                    value={recDraft.orphan_hours}
                    onChange={(event) => setRecDraft({ ...recDraft, orphan_hours: event.target.value })}
                  />
                </label>
              </div>

              <label className="check-field">
                <input
                  type="checkbox"
                  checked={recDraft.cleanup_enabled}
                  onChange={(event) => setRecDraft({ ...recDraft, cleanup_enabled: event.target.checked })}
                />
                Enable scheduled cleanup using this saved policy
              </label>
              <label className="check-field">
                <input type="checkbox" defaultChecked={false} />
                Include recordings created before this policy was first saved
              </label>
              <p className="muted m-0">
                Age is measured from capture/upload. In-use recordings and legal holds are protected. Cleanup processes at
                most 100 objects per run. Failed storage deletions remain pending for retry. Leaving cleanup off prevents
                scheduled deletion.
              </p>

              <div className="form-grid">
                <label className="field">
                  <span className="text-foreground">Approved urgent-help button label</span>
                  <Input
                    value={recDraft.urgent_help_label}
                    onChange={(event) => setRecDraft({ ...recDraft, urgent_help_label: event.target.value })}
                  />
                </label>
                <label className="field">
                  <span className="text-foreground">Approved urgent-help phone number</span>
                  <Input
                    placeholder="Not configured"
                    value={recDraft.urgent_help_phone}
                    onChange={(event) => setRecDraft({ ...recDraft, urgent_help_phone: event.target.value })}
                  />
                </label>
              </div>
              <p className="muted m-0">
                A human-help contact is shown only with a recorded hospital-approved policy. The app does not supply a
                hospital phone number.
              </p>

              <label className="field">
                <span className="text-foreground">Reason for policy change</span>
                <Textarea
                  rows={2}
                  value={recDraft.reason}
                  onChange={(event) => setRecDraft({ ...recDraft, reason: event.target.value })}
                />
              </label>

              <div className="toolbar-row">
                <Button type="submit" disabled={busy || !policy}>
                  <Save size={15} />
                  Save policy
                </Button>
                <Button
                  variant="secondary"
                  type="button"
                  disabled={busy}
                  onClick={() => setRecDraft(recordingDraftFrom(policy))}
                >
                  Discard edits
                </Button>
              </div>
            </form>

            <div className="stack">
              <section className="section">
                <h4 className="m-0 text-[15px] font-semibold">Review eligible cleanup</h4>
                <p className="muted m-0">
                  Preview uses the saved policy and performs no deletion. Changed settings must be saved first.
                </p>
                <Button variant="secondary" type="button" disabled={busy} onClick={runCleanupPreview}>
                  Preview cleanup
                </Button>
                {cleanup ? (
                  <p className="notice m-0">
                    {cleanup.deletable} deletable · {cleanup.pending_objects} pending · {cleanup.held_objects} under legal
                    hold · {cleanup.orphan_objects} orphan upload(s). {cleanup.notice}
                  </p>
                ) : null}
              </section>

              <section className="section">
                <h4 className="m-0 text-[15px] font-semibold">Recording access and policy history</h4>
                {policyAudit.length === 0 ? (
                  <p className="muted m-0">No policy or playback event recorded yet.</p>
                ) : (
                  <ul className="audit-list">
                    {policyAudit.slice(0, 12).map((entry, index) => (
                      <li key={index}>
                        <strong>
                          {entry.object_type} · {entry.action}
                        </strong>
                        <span className="muted block">
                          {new Date(entry.created_at).toLocaleString()}
                          {entry.reason ? ` · ${entry.reason}` : ''}
                        </span>
                      </li>
                    ))}
                  </ul>
                )}
              </section>
            </div>
          </div>
        </>
      ) : null}

      {tab === 'caller' ? (
        <section className="section max-w-[760px]">
          <h3 className="m-0 text-[19px] font-semibold">Caller sessions</h3>
          <p className="muted m-0">
            Keep callers connected while they use the hospital chat. Requests stay in the same session as access renews.
          </p>
          {callerPolicy ? (
            <>
              <label className="field max-w-[320px]">
                <span className="font-semibold text-foreground">Expire after inactivity (hours)</span>
                <Input
                  value={idleHours}
                  onChange={(event) => setIdleHours(event.target.value)}
                  placeholder="Hours (1-720)"
                  aria-label="Idle timeout hours"
                />
              </label>
              <p className="muted m-0">
                Default: 24 hours (1 day). Choose 1-720 hours. Typing, tapping, scrolling and active voice renew access.
                Automatic status checks do not.
              </p>
              <p className="muted m-0">
                Changes apply to current valid and new sessions. A shorter period may end idle sessions immediately.
                Expired or revoked access requires the hospital QR again.
              </p>
              <div className="toolbar-row">
                <Button type="button" disabled={busy || !idleHours} onClick={saveCallerSession}>
                  Save session settings
                </Button>
                <Button variant="secondary" type="button" disabled={busy} onClick={load}>
                  Reload saved settings
                </Button>
              </div>
            </>
          ) : (
            <p className="muted m-0">No caller session policy row exists yet.</p>
          )}
        </section>
      ) : null}

      {slaDialogOpen ? (
        <Modal
          title="Add policy version"
          description="A new version becomes active for this service and urgency; the previous one is superseded."
          onClose={() => setSlaDialogOpen(false)}
        >
          <form
            onSubmit={async (event) => {
              event.preventDefault();
              setBusy(true);
              setError('');
              try {
                await api.createSlaPolicy(slaDraft);
                setMessage('A new SLA policy version is active and the previous one is superseded.');
                setSlaDialogOpen(false);
                await load();
              } catch (err) {
                setError(err.message);
              } finally {
                setBusy(false);
              }
            }}
          >
            <div className="modal-body">
              <div className="form-grid">
                <label className="field">
                  <span className="text-foreground">Service</span>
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
                  <span className="text-foreground">Urgency</span>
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
                  <span className="text-foreground">Response minutes</span>
                  <Input
                    type="number"
                    min="1"
                    value={slaDraft.response_minutes}
                    onChange={(event) => setSlaDraft({ ...slaDraft, response_minutes: Number(event.target.value) })}
                  />
                </label>
                <label className="field">
                  <span className="text-foreground">Resolution minutes</span>
                  <Input
                    type="number"
                    min="1"
                    value={slaDraft.resolution_minutes}
                    onChange={(event) => setSlaDraft({ ...slaDraft, resolution_minutes: Number(event.target.value) })}
                  />
                </label>
                <label className="field field-grow">
                  <span className="text-foreground">Escalation role (optional)</span>
                  <Input
                    value={slaDraft.escalation_role}
                    onChange={(event) => setSlaDraft({ ...slaDraft, escalation_role: event.target.value })}
                  />
                </label>
              </div>
            </div>
            <ModalActions>
              <Button variant="secondary" type="button" onClick={() => setSlaDialogOpen(false)}>
                Cancel
              </Button>
              <Button type="submit" disabled={busy}>
                Add policy version
              </Button>
            </ModalActions>
          </form>
        </Modal>
      ) : null}

      {editLocation ? (
        <LocationEditor value={editLocation} locations={locations} busy={busy} onClose={() => setEditLocation(null)} onSave={async (form) => {
          setBusy(true); setError(''); setMessage('');
          try {
            const payload = { label: form.label.trim(), aliases: form.aliasesText.split(',').map((entry) => entry.trim()).filter(Boolean), active: form.active };
            if (form.isNew) { payload.code = form.code.trim(); payload.kind = form.kind; payload.parent_id = form.parent_id || null; }
            await api.saveLocation(form.location_id, payload);
            setMessage(form.isNew ? 'Location created with its parent and alias checks applied.' : 'Location saved. Alias conflicts are refused.');
            setEditLocation(null); await load();
          } catch (err) { setError(err.message); } finally { setBusy(false); }
        }} />
      ) : null}
      {teamDialog ? <TeamEditor value={teamDialog} busy={busy} onClose={() => setTeamDialog(null)} onSave={async (form) => {
        setBusy(true); setError('');
        try { await api.saveTeam(form.team_id || 0, form); setMessage(form.team_id ? 'Team updated.' : 'Team created for this hospital.'); setTeamDialog(null); await load(); } catch (err) { setError(err.message); } finally { setBusy(false); }
      }} /> : null}
      {profileDialog ? <AssignmentEditor value={profileDialog} teams={teams} busy={busy} onClose={() => setProfileDialog(null)} onSave={async (form) => {
        setBusy(true); setError('');
        try { await api.updateAssignmentProfile(form.staff_id, form); setMessage('Assignment profile saved. Eligibility remains fail-closed.'); setProfileDialog(null); await load(); } catch (err) { setError(err.message); } finally { setBusy(false); }
      }} /> : null}
      {serviceDialog ? <ServiceEditor value={serviceDialog} busy={busy} onClose={() => setServiceDialog(null)} onSave={async (form) => {
        setBusy(true); setError('');
        try { await api.saveService(form.service_id || '', form); setMessage('Service saved with its required fields and review policy.'); setServiceDialog(null); await load(); } catch (err) { setError(err.message); } finally { setBusy(false); }
      }} /> : null}
      {itemDialog ? <ItemEditor value={itemDialog} busy={busy} onClose={() => setItemDialog(null)} onSave={async (form) => {
        setBusy(true); setError('');
        try { await api.saveCatalogItem(form.item_id || '', form); setMessage('Catalog item saved with its unit vocabulary.'); setItemDialog(null); await load(); } catch (err) { setError(err.message); } finally { setBusy(false); }
      }} /> : null}

      {qrDialog ? (
        <Modal title={qrDialog.location_label} description="A fresh token was issued for this location. The raw link is shown once here; only its hash is stored, and revoking the binding ends access." onClose={() => setQrDialog(null)} className="qr-modal">
          <div className="modal-body items-center text-center"><div className="qr-canvas"><QRCodeSVG value={`${qrDialog.browser_base}${qrDialog.caller_path}`} size={188} /></div><p className="mono wrap m-0 text-caption">{qrDialog.browser_base}{qrDialog.caller_path}</p></div>
          <ModalActions><Button variant="secondary" type="button" onClick={() => navigator.clipboard?.writeText(`${qrDialog.browser_base}${qrDialog.caller_path}`)}>Copy link</Button><Button variant="caller" type="button" onClick={() => window.open(`${qrDialog.browser_base}${qrDialog.caller_path}`, '_blank', 'noopener')}>Open Patient / Bystander</Button><Button type="button" onClick={() => setQrDialog(null)}>Done</Button></ModalActions>
        </Modal>
      ) : null}
    </AppShell>
  );
}

function LocationEditor({ value, locations, busy, onClose, onSave }) {
  const [form, setForm] = useState({ ...value, active: value.active !== false, label: value.label || '', aliasesText: value.aliasesText || '', code: value.code || '', kind: value.kind || 'WARD', parent_id: value.parent_id || '' });
  const set = (key, val) => setForm((current) => ({ ...current, [key]: val }));
  return <Modal title={form.isNew ? 'Add hospital location' : `Edit ${form.code || 'location'}`} description="Locations and aliases are stored under the configured hospital site." onClose={onClose}>
    <form onSubmit={(event) => { event.preventDefault(); onSave(form); }}>
      <div className="modal-body"><div className="form-grid">
        {form.isNew ? <label className="field"><span>Location code</span><Input value={form.code} onChange={(e) => set('code', e.target.value)} required /></label> : null}
        <label className="field"><span>Display name</span><Input value={form.label} onChange={(e) => set('label', e.target.value)} required /></label>
        {form.isNew ? <><label className="field"><span>Hierarchy level</span><Select value={form.kind} onChange={(e) => set('kind', e.target.value)}>{['SITE','BUILDING','FLOOR','WARD','ROOM','BED','ZONE','SERVICE_POINT'].map((kind) => <option key={kind}>{kind}</option>)}</Select></label><label className="field"><span>Parent location</span><Select value={form.parent_id} onChange={(e) => set('parent_id', e.target.value)}><option value="">No parent</option>{locations.map((location) => <option key={location.location_id} value={location.location_id}>{location.label}</option>)}</Select></label></> : null}
        <label className="field field-grow"><span>Aliases (comma separated)</span><Input value={form.aliasesText} onChange={(e) => set('aliasesText', e.target.value)} placeholder="e.g. ICU East, Ward 4A" /></label>
      </div></div>
      <ModalActions><Button variant="secondary" type="button" onClick={onClose}>Cancel</Button><Button type="submit" disabled={busy || !form.label.trim() || (form.isNew && !form.code.trim())}>Save location</Button></ModalActions>
    </form>
  </Modal>;
}

function TeamEditor({ value, busy, onClose, onSave }) {
  const [form, setForm] = useState({ ...value, name: value.label || '', department: value.department || '', zone: value.zone || '', active: value.active !== false });
  const set = (key, val) => setForm((current) => ({ ...current, [key]: val }));
  return <Modal title={form.team_id ? 'Edit hospital team' : 'Add hospital team'} description="This team is scoped to the current hospital. Deactivation is blocked while active staff or service routes still use it." onClose={onClose}><form onSubmit={(e) => { e.preventDefault(); onSave(form); }}><div className="modal-body"><div className="form-grid"><label className="field"><span>Team name</span><Input value={form.name} onChange={(e) => set('name', e.target.value)} required /></label><label className="field"><span>Department</span><Input value={form.department} onChange={(e) => set('department', e.target.value)} required /></label><label className="field"><span>Primary zone</span><Input value={form.zone} onChange={(e) => set('zone', e.target.value)} required /></label><label className="check-field"><input type="checkbox" checked={form.active} onChange={(e) => set('active', e.target.checked)} /> Active for assignment</label></div></div><ModalActions><Button variant="secondary" type="button" onClick={onClose}>Cancel</Button><Button type="submit" disabled={busy || !form.name || !form.department || !form.zone}>Save team</Button></ModalActions></form></Modal>;
}

function AssignmentEditor({ value, teams, busy, onClose, onSave }) {
  const [form, setForm] = useState({ ...value, team_id: value.team_id || teams[0]?.team_id || 0, allowed_zones: value.allowed_zones || [], workload_weight: value.workload_weight || 1, active: value.active !== false, shift_status: value.shift_status || 'ON_DUTY', skills: value.skills || [] });
  const allSkills = [...new Set([...form.skills.map((s) => s.code), ...teams.flatMap((t) => t.skills || [])])].sort();
  const set = (key, val) => setForm((current) => ({ ...current, [key]: val }));
  return <Modal title={form.isNew ? 'Add runner' : `Assignment profile · ${form.name}`} description={form.isNew ? 'Choose an existing seeded runner to configure; this build does not create a new staff identity.' : `Edit service skills, zones and queue workload weight for ${form.name}.`} onClose={onClose} className="profile-modal"><form onSubmit={(e) => { e.preventDefault(); onSave(form); }}><div className="modal-body">
    {form.isNew ? <p className="notice m-0">New runner identities are not created by this demo editor. Select a seeded runner from the workspace to configure an existing profile.</p> : <>
      <div className="form-grid"><label className="field"><span>Assignment team</span><Select value={form.team_id} onChange={(e) => set('team_id', Number(e.target.value))}>{teams.map((team) => <option key={team.team_id} value={team.team_id}>{team.label}</option>)}</Select></label><label className="field"><span>Duty status</span><Select value={form.shift_status} onChange={(e) => set('shift_status', e.target.value)}><option value="ON_DUTY">ON DUTY</option><option value="OFF_DUTY">OFF DUTY</option><option value="BREAK">BREAK</option></Select></label><label className="field"><span>Queue workload weight</span><Input type="number" min="1" max="100" value={form.workload_weight} onChange={(e) => set('workload_weight', Number(e.target.value))} /></label><label className="field"><span>Allowed assignment zones</span><Input value={form.allowed_zones.join(', ')} onChange={(e) => set('allowed_zones', e.target.value.split(',').map((z) => z.trim()).filter(Boolean))} /></label></div>
      <fieldset className="skill-fieldset"><legend>Verified service skills</legend><div className="skill-grid">{allSkills.map((code) => { const skill = form.skills.find((s) => s.code === code); return <label key={code} className="check-field"><input type="checkbox" checked={Boolean(skill?.active)} onChange={(e) => set('skills', [...form.skills.filter((s) => s.code !== code), { code, active: e.target.checked }])} />{code}</label>; })}</div></fieldset>
      <label className="check-field"><input type="checkbox" checked={form.active} onChange={(e) => set('active', e.target.checked)} /> Profile active for new assignments</label>
      <p className="muted m-0">Finish or reassign active work before disabling this profile or changing duty. Queued work must retain an eligible owner.</p>
    </>}
  </div><ModalActions><Button variant="secondary" type="button" onClick={onClose}>Cancel</Button>{form.isNew ? null : <Button type="submit" disabled={busy}>Save profile</Button>}</ModalActions></form></Modal>;
}

function ServiceEditor({ value, busy, onClose, onSave }) {
  const [form, setForm] = useState({ service_id: value.service_id || '', service_code: value.service_code || '', display_name: value.display_name || '', aliasesText: (value.aliases || []).join(', '), requiredFieldsText: (value.required_fields || []).join(', '), team_code: value.team_code || '', destination_required: value.destination_required || false, human_review_required: value.human_review_required || false, active: value.active !== false, version: value.version || 1 });
  const set = (key, val) => setForm((current) => ({ ...current, [key]: val }));
  return <Modal title={form.service_id ? 'Edit service' : 'Add service'} description="Configure canonical service names and review rules for this hospital." onClose={onClose}><form onSubmit={(e) => { e.preventDefault(); onSave({ ...form, aliases: form.aliasesText.split(',').map((v) => v.trim()).filter(Boolean), required_fields: form.requiredFieldsText.split(',').map((v) => v.trim()).filter(Boolean), expected_version: form.version }); }}><div className="modal-body"><div className="form-grid"><label className="field"><span>Service code</span><Input value={form.service_code} onChange={(e) => set('service_code', e.target.value)} required /></label><label className="field"><span>Display name</span><Input value={form.display_name} onChange={(e) => set('display_name', e.target.value)} required /></label><label className="field field-grow"><span>Aliases</span><Input value={form.aliasesText} onChange={(e) => set('aliasesText', e.target.value)} placeholder="e.g. room cleaning, housekeeping" /></label><label className="field"><span>Required fields</span><Input value={form.requiredFieldsText} onChange={(e) => set('requiredFieldsText', e.target.value)} placeholder="e.g. location, request_summary" /></label><label className="field"><span>Team code</span><Input value={form.team_code} onChange={(e) => set('team_code', e.target.value)} /></label></div><label className="check-field"><input type="checkbox" checked={form.destination_required} onChange={(e) => set('destination_required', e.target.checked)} /> Destination required</label><label className="check-field"><input type="checkbox" checked={form.human_review_required} onChange={(e) => set('human_review_required', e.target.checked)} /> Human review required</label></div><ModalActions><Button variant="secondary" type="button" onClick={onClose}>Cancel</Button><Button type="submit" disabled={busy || !form.service_code || !form.display_name}>Save service</Button></ModalActions></form></Modal>;
}

function ItemEditor({ value, busy, onClose, onSave }) {
  const [form, setForm] = useState({ item_id: value.item_id || '', service_id: value.service_id || '', item_code: value.item_code || '', display_name: value.display_name || '', aliasesText: (value.aliases || []).join(', '), unitsText: (value.allowed_units || []).join(', '), active: value.active !== false, version: value.version || 1 });
  const set = (key, val) => setForm((current) => ({ ...current, [key]: val }));
  return <Modal title={form.item_id ? 'Edit catalog item' : 'Add catalog item'} description={`Item vocabulary for ${value.service_name || 'this service'}.`} onClose={onClose}><form onSubmit={(e) => { e.preventDefault(); onSave({ ...form, aliases: form.aliasesText.split(',').map((v) => v.trim()).filter(Boolean), allowed_units: form.unitsText.split(',').map((v) => v.trim()).filter(Boolean), expected_version: form.version }); }}><div className="modal-body"><div className="form-grid"><label className="field"><span>Item code</span><Input value={form.item_code} onChange={(e) => set('item_code', e.target.value)} required /></label><label className="field"><span>Display name</span><Input value={form.display_name} onChange={(e) => set('display_name', e.target.value)} required /></label><label className="field field-grow"><span>Aliases</span><Input value={form.aliasesText} onChange={(e) => set('aliasesText', e.target.value)} /></label><label className="field field-grow"><span>Allowed units</span><Input value={form.unitsText} onChange={(e) => set('unitsText', e.target.value)} placeholder="piece, pieces, unit" /></label></div></div><ModalActions><Button variant="secondary" type="button" onClick={onClose}>Cancel</Button><Button type="submit" disabled={busy || !form.item_code || !form.display_name || !form.unitsText}>Save item</Button></ModalActions></form></Modal>;
}
function emptyRecordingDraft() {
  return {
    policy_mode: 'UNCONFIGURED',
    policy_reference: '',
    recording_notice: '',
    retention_days: '',
    orphan_hours: '',
    cleanup_enabled: false,
    urgent_help_label: '',
    urgent_help_phone: '',
    reason: ''
  };
}

function recordingDraftFrom(policy) {
  if (!policy) return emptyRecordingDraft();
  return {
    policy_mode: policy.policy_mode || 'UNCONFIGURED',
    policy_reference: policy.policy_reference || '',
    recording_notice: policy.recording_notice || '',
    retention_days: policy.retention_days == null ? '' : String(policy.retention_days),
    orphan_hours: policy.orphan_hours == null ? '' : String(policy.orphan_hours),
    cleanup_enabled: Boolean(policy.cleanup_enabled),
    urgent_help_label: policy.urgent_help_label || '',
    urgent_help_phone: policy.urgent_help_phone || '',
    reason: ''
  };
}
