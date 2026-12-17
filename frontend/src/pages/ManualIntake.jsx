import { useEffect, useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import AppShell from '../shell/AppShell.jsx';
import { api, newIdempotencyKey } from '../lib/api.js';
import { Badge, Button, Input, Select, Textarea } from '../components/ui/index.js';
import { statusBadgeVariant } from '../lib/ui.js';

const MAX_CHARS = 16000;

const PRIORITIES = [
  { key: '', label: 'Not stated' },
  { key: 'ROUTINE', label: 'Routine' },
  { key: 'URGENT', label: 'Urgent' },
  { key: 'POSSIBLE_HAZARD', label: 'Possible hazard' }
];

/* U09 manual desk intake, rebuilt from 03-operator/pages/desktop/manual-request-intake.png.
 *
 * Two columns: the desk's form on the left with the character count and one primary action, and a request
 * preview on the right that repeats the steps and shows what the draft actually holds. Nothing reaches the
 * floor until the desk confirms the preview, and every field the desk states outranks the extractor's guess.
 */
export default function ManualIntake() {
  const [catalog, setCatalog] = useState([]);
  const [locations, setLocations] = useState([]);
  const [serviceCode, setServiceCode] = useState('');
  const [locationId, setLocationId] = useState('');
  const [transcript, setTranscript] = useState('');
  const [priority, setPriority] = useState('');
  const [priorityNote, setPriorityNote] = useState('');
  const [instructions, setInstructions] = useState('');
  const [draft, setDraft] = useState(null);
  const [answer, setAnswer] = useState('');
  const [receipt, setReceipt] = useState(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api
      .catalog()
      .then((data) => setCatalog(data.services || []))
      .catch((err) => setError(err.message));
    api
      .locations()
      .then((data) => setLocations(data.locations || []))
      .catch((err) => setError(err.message));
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
        location_id: locationId || undefined,
        priority: priority || undefined,
        priority_note: priorityNote || undefined,
        instructions: instructions || undefined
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
      const confirmed =
        draft.confirmed_revision === draft.revision ? draft : (await api.confirm(draft.draft_id, draft.revision)).draft;
      const result = await api.commit(confirmed.draft_id, confirmed.revision, newIdempotencyKey());
      setReceipt(result);
      setDraft(null);
      setTranscript('');
      setPriority('');
      setPriorityNote('');
      setInstructions('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const locationLabel = useMemo(
    () => locations.find((location) => location.location_id === locationId)?.label || '',
    [locationId, locations]
  );

  return (
    <AppShell title="New request">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div className="stack">
          <p className="eyebrow">Staff intake</p>
          <h2 className="page-title">Manual request intake</h2>
          <p className="page-lede">Enter only details you know. The draft will flag required information that is still missing.</p>
        </div>
        <Button variant="secondary" asChild>
          <Link to="/operator/tickets">
            <ArrowLeft size={16} />
            Back
          </Link>
        </Button>
      </div>

      {error ? <p className="error-text">{error}</p> : null}

      <div className="intake-layout">
        <form className="section" onSubmit={create}>
          <p className="eyebrow">Request details</p>
          <Textarea
            rows={3}
            value={transcript}
            onChange={(event) => setTranscript(event.target.value)}
            maxLength={MAX_CHARS}
            placeholder="Describe the problem or requested help"
            aria-label="Request details"
            required
          />

          <div className="intake-grid">
            <label className="field">
              <span>Service</span>
              <Select value={serviceCode} onChange={(event) => setServiceCode(event.target.value)}>
                <option value="">Choose if known</option>
                {catalog.map((service) => (
                  <option key={service.service_code} value={service.service_code}>
                    {service.display_name}
                    {service.human_review_required ? ' (staff review)' : ''}
                  </option>
                ))}
              </Select>
            </label>

            <label className="field">
              <span>Location</span>
              <Select value={locationId} onChange={(event) => setLocationId(event.target.value)}>
                <option value="">Unknown</option>
                {locations.map((location) => (
                  <option key={location.location_id} value={location.location_id}>
                    {location.label}
                  </option>
                ))}
              </Select>
            </label>

            <label className="field">
              <span>Priority</span>
              <Select value={priority} onChange={(event) => setPriority(event.target.value)}>
                {PRIORITIES.map((entry) => (
                  <option key={entry.key || 'none'} value={entry.key}>
                    {entry.label}
                  </option>
                ))}
              </Select>
            </label>

            <label className="field">
              <span>Priority note (optional)</span>
              <Input
                value={priorityNote}
                onChange={(event) => setPriorityNote(event.target.value)}
                placeholder="Optional context already stated by the requestor"
              />
            </label>

            <label className="field field-grow">
              <span>Instructions</span>
              <Input
                value={instructions}
                onChange={(event) => setInstructions(event.target.value)}
                placeholder="Optional handling details from requestor"
              />
            </label>

            <label className="field field-grow">
              <span>Caller source</span>
              <Input value="Staff manual intake" readOnly aria-label="Caller source" />
            </label>
          </div>

          <div className="intake-foot">
            <span className="muted">
              {transcript.length}/{MAX_CHARS} characters
            </span>
            <Button type="submit" disabled={busy || !transcript.trim()}>
              Analyze and apply preview
            </Button>
          </div>
          <p className="muted m-0">
            Priority and instructions are taken as stated by the staff account. The service, items, quantity and
            location still come from the text and the catalog rules, so a wrong guess stays visible in the preview.
          </p>
        </form>

        <aside className="preview-panel">
          <p className="eyebrow">Request preview</p>
          <h3 className="m-0 text-h2">Review before submitting</h3>

          {!draft ? (
            <>
              <p className="muted m-0">
                Add the details you know, then choose Analyze and apply preview. Your service tasks and any missing
                details will appear here.
              </p>
              <ol className="steps">
                <li>Enter the request and known location.</li>
                <li>Answer any required missing details.</li>
                <li>Review and confirm the request.</li>
              </ol>
              <p className="muted m-0">No request has been submitted.</p>
            </>
          ) : (
            <>
              <p className="muted m-0">
                Draft revision {draft.revision} · {draft.readiness}
              </p>
              <ul className="ticket-list">
                {draft.tasks.map((task) => (
                  <li key={task.task_key}>
                    <div>
                      <div className="flex flex-wrap items-center gap-2">
                        <strong>{task.service_label || task.service_code}</strong>
                        <Badge variant={statusBadgeVariant(task.urgency)}>{task.urgency?.replace(/_/g, ' ')}</Badge>
                        {task.human_attention_required ? <Badge variant="pending">Staff review</Badge> : null}
                      </div>
                      <p className="m-0">
                        {(task.items || [])
                          .map((item) => `${item.quantity ?? '?'} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`)
                          .join(', ') || 'No item captured yet'}
                      </p>
                      {locationLabel || draft.location?.label ? (
                        <p className="muted m-0">Location: {draft.location?.label || locationLabel}</p>
                      ) : null}
                      {(task.instructions || []).length ? (
                        <p className="muted m-0">Instructions: {task.instructions.join(' · ')}</p>
                      ) : null}
                      {task.urgency_justification ? (
                        <p className="muted m-0">Priority note: {task.urgency_justification}</p>
                      ) : null}
                      {(task.missing_fields || []).length ? (
                        <p className="error-text">
                          Still needs: {(task.missing_fields || []).map((field) => field.field).join(', ')}
                        </p>
                      ) : null}
                    </div>
                  </li>
                ))}
              </ul>

              {draft.next_question ? (
                <div className="stack">
                  <p className="m-0">{draft.next_question.fallback}</p>
                  <div className="toolbar-row">
                    <Input
                      className="min-w-0 flex-1"
                      value={answer}
                      onChange={(event) => setAnswer(event.target.value)}
                      placeholder="Answer"
                      aria-label="Answer the blocking question"
                    />
                    <Button type="button" onClick={sendAnswer} disabled={busy || !answer.trim()}>
                      Send answer
                    </Button>
                  </div>
                </div>
              ) : (
                <p className="muted m-0">Every required fact for this request is present.</p>
              )}

              <div className="stack">
                <Button type="button" onClick={confirmAndSave} disabled={busy || !draft.commit_allowed}>
                  {draft.commit_allowed ? 'Confirm and save' : 'Confirm and save (facts incomplete)'}
                </Button>
                <p className="muted m-0">
                  Desk intake saves only after this confirmation, and a retry reconciles the same submission key.
                </p>
              </div>
            </>
          )}

          {receipt ? (
            <div className="receipt-block">
              <p className="eyebrow">Saved</p>
              <ul className="m-0 flex list-none flex-col gap-1 p-0">
                {(receipt.tickets || []).map((ticket) => (
                  <li key={ticket.ticket_id}>
                    <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                    <span className="muted block">
                      {ticket.location || 'no location'} · {ticket.owner_name || 'unassigned'}
                      {ticket.team_label ? ` · ${ticket.team_label}` : ''}
                    </span>
                  </li>
                ))}
              </ul>
              <Button variant="secondary" asChild>
                <Link to="/operator/tickets">Open the requests workspace</Link>
              </Button>
            </div>
          ) : null}
        </aside>
      </div>
    </AppShell>
  );
}
