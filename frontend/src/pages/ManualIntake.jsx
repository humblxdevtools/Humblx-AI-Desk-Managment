import { useEffect, useState } from 'react';
import AppShell from '../shell/AppShell.jsx';
import { api, newIdempotencyKey } from '../lib/api.js';

// U09/U05: manual desk intake through the same draft boundary, with an explicit review and confirm step.
export default function ManualIntake() {
  const [catalog, setCatalog] = useState([]);
  const [locations, setLocations] = useState([]);
  const [serviceCode, setServiceCode] = useState('');
  const [locationId, setLocationId] = useState('');
  const [transcript, setTranscript] = useState('');
  const [draft, setDraft] = useState(null);
  const [answer, setAnswer] = useState('');
  const [receipt, setReceipt] = useState(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.catalog().then((data) => setCatalog(data.services || [])).catch((err) => setError(err.message));
    api.locations().then((data) => setLocations(data.locations || [])).catch((err) => setError(err.message));
  }, []);

  const create = async (event) => {
    event.preventDefault();
    setBusy(true);
    setError('');
    try {
      const created = await api.createDraft({
        channel: 'DESK_TYPING',
        transcript,
        service_code: serviceCode || undefined,
        location_id: locationId || undefined
      });
      setDraft(created.draft);
      setReceipt(null);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const sendAnswer = async () => {
    if (!draft || !answer.trim()) return;
    setBusy(true);
    setError('');
    try {
      const question = draft.next_question;
      const updated = await api.answer(draft.draft_id, {
        expected_revision: draft.revision,
        task_key: question?.task_key || draft.tasks[0]?.task_key,
        field: question?.field || 'quantity',
        path: question?.path,
        answer_text: answer.trim()
      });
      setDraft(updated.draft);
      setAnswer('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const confirmAndSave = async () => {
    if (!draft) return;
    setBusy(true);
    setError('');
    try {
      const confirmed = draft.confirmed_revision === draft.revision ? draft : (await api.confirm(draft.draft_id, draft.revision)).draft;
      const result = await api.commit(confirmed.draft_id, confirmed.revision, newIdempotencyKey());
      setReceipt(result);
      setDraft(null);
      setTranscript('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <AppShell title="New request (manual intake)">
      <section className="card">
        <h2>Desk entry</h2>
        <form className="form-grid" onSubmit={create}>
          <label className="field">
            <span>Service (optional: the catalog also proposes one)</span>
            <select value={serviceCode} onChange={(event) => setServiceCode(event.target.value)}>
              <option value="">Let the catalog propose</option>
              {catalog.map((service) => (
                <option key={service.service_code} value={service.service_code}>
                  {service.display_name}
                  {service.human_review_required ? ' (staff review)' : ''}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Location</span>
            <select value={locationId} onChange={(event) => setLocationId(event.target.value)}>
              <option value="">Choose a location</option>
              {locations.map((location) => (
                <option key={location.location_id} value={location.location_id}>
                  {location.label} ({location.kind})
                </option>
              ))}
            </select>
          </label>
          <label className="field field-grow">
            <span>What did the caller ask for?</span>
            <textarea rows={2} value={transcript} onChange={(event) => setTranscript(event.target.value)} required />
          </label>
          <button className="button" type="submit" disabled={busy || !transcript.trim()}>
            Analyse
          </button>
        </form>
        {error ? <p className="error-text">{error}</p> : null}
      </section>

      {draft ? (
        <section className="card">
          <h2>Draft · revision {draft.revision}</h2>
          <ul className="ticket-list">
            {draft.tasks.map((task) => (
              <li key={task.task_key}>
                <div>
                  <strong>{task.service_label || task.service_code}</strong>
                  <p className="muted">
                    {(task.items || []).map((item) => `${item.quantity ?? '?'} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`).join(', ') ||
                      'no item'}
                    {task.human_attention_required ? ' · flagged for staff review' : ''}
                    {task.missing_fields.length ? ` · still needs: ${(task.missing_fields || []).map((f) => f.field).join(', ')}` : ''}
                  </p>
                </div>
              </li>
            ))}
          </ul>
          {draft.next_question ? (
            <div className="answer-row">
              <p>{draft.next_question.fallback}</p>
              <input value={answer} onChange={(event) => setAnswer(event.target.value)} placeholder="Answer" />
              <button className="button" type="button" onClick={sendAnswer} disabled={busy || !answer.trim()}>
                Send answer
              </button>
            </div>
          ) : null}
          <div className="answer-row">
            <button className="button" type="button" onClick={confirmAndSave} disabled={busy || !draft.commit_allowed}>
              {draft.commit_allowed ? 'Confirm and save' : 'Confirm and save (facts incomplete)'}
            </button>
            <p className="muted mono">Readiness: {draft.readiness}</p>
          </div>
          <p className="muted">
            Review is explicit for desk intake: the request saves only after this confirmation, and a retry reconciles the
            same submission key.
          </p>
        </section>
      ) : null}

      {receipt ? (
        <section className="card">
          <h2>Saved</h2>
          <ul className="ticket-list">
            {(receipt.tickets || []).map((ticket) => (
              <li key={ticket.ticket_id}>
                <div>
                  <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                  <p className="muted">
                    {ticket.location || 'no location'} · {ticket.owner_name || 'unassigned'}
                    {ticket.team_label ? ` · ${ticket.team_label}` : ''}
                  </p>
                </div>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </AppShell>
  );
}
