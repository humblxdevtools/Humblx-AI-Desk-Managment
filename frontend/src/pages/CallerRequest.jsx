import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { BuildFooter } from '../App.jsx';
import {
  api,
  clearCallerSession,
  getCallerSession,
  newIdempotencyKey,
  newPhotoKey,
  setCallerSession
} from '../lib/api.js';
import Recorder from '../shell/Recorder.jsx';
import CallPanel from '../shell/CallPanel.jsx';
import { AudioPlayer, PhotoImage } from '../shell/MediaPanel.jsx';
import { useCopy } from '../lib/useCopy.js';

const STATUS_LABEL = {
  NEEDS_CLARIFICATION: 'Waiting for one answer',
  NEEDS_REVIEW: 'Waiting for desk review',
  READY_TO_CONFIRM: 'Please confirm the recap',
  READY_TO_COMMIT: 'Ready to send',
  NO_ACTION: 'Nothing to send yet'
};

// U04/U05/U08: caller chat with the shared composer, inline recording notice, tracking and urgent action.
export default function CallerRequest() {
  const [params] = useSearchParams();
  const [session, setSession] = useState(() => getCallerSession());
  const [turns, setTurns] = useState([]);
  const [draft, setDraft] = useState(null);
  const [receipt, setReceipt] = useState(null);
  const [text, setText] = useState('');
  const [caption, setCaption] = useState('');
  const [callOpen, setCallOpen] = useState(false);
  const copy = useCopy();
  const [photoFile, setPhotoFile] = useState(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [tickets, setTickets] = useState([]);
  const [tokenInput, setTokenInput] = useState(params.get('qr') || '');

  const qrToken = params.get('qr') || '';

  const exchange = useCallback(
    async (token) => {
      setBusy(true);
      setError('');
      try {
        const result = await api.callerSession(token);
        const next = { token: result.session_token, session: result.session };
        setCallerSession(next);
        setSession(next);
      } catch (err) {
        setError(err.status === 404 ? 'This QR link is not valid any more.' : err.message);
      } finally {
        setBusy(false);
      }
    },
    []
  );

  useEffect(() => {
    if (!getCallerSession() && qrToken) exchange(qrToken);
  }, [exchange, qrToken]);

  const refreshTickets = useCallback(async () => {
    if (!getCallerSession()) return;
    try {
      const result = await api.callerTickets();
      setTickets(result.tickets || []);
    } catch (err) {
      if (err.status === 401) {
        clearCallerSession();
        setSession(null);
      }
    }
  }, []);

  useEffect(() => {
    refreshTickets();
  }, [refreshTickets, receipt]);

  const locationLabel = session?.session?.requires_room_selection
    ? 'General Desk — no delivery room yet'
    : session?.session?.location_label || '';

  const question = draft?.next_question;
  const canSend = text.trim().length > 0 && !busy;

  const sendText = async () => {
    if (!canSend) return;
    setBusy(true);
    setError('');
    const outgoing = text.trim();
    setText('');
    try {
      let current = draft;
      if (!current) {
        const created = await api.createDraft({ channel: 'QR_TEXT', transcript: outgoing });
        current = created.draft;
        setTurns((items) => [...items, { role: 'CALLER', text: outgoing }]);
      } else if (question) {
        const answered = await api.answer(current.draft_id, {
          expected_revision: current.revision,
          task_key: question.task_key,
          field: question.field,
          path: question.path,
          answer_text: outgoing
        });
        current = answered.draft;
        setTurns((items) => [...items, { role: 'CALLER', text: outgoing }]);
      } else {
        setError('This request is complete: start a new conversation for another request.');
        setText(outgoing);
        setBusy(false);
        return;
      }
      setDraft(current);
      await maybeSend(current);
    } catch (err) {
      setError(err.message);
      setText(outgoing);
    } finally {
      setBusy(false);
    }
  };

  // The caller's Submit intent saves as soon as the last required fact is valid. General Desk instead
  // waits for an explicit confirmation of the recap, in the chat.
  const maybeSend = async (current) => {
    if (!current) return;
    if (current.readiness === 'READY_TO_COMMIT' && current.commit_allowed) {
      const result = await api.commit(current.draft_id, current.revision, newIdempotencyKey());
      setReceipt(result);
      setTurns((items) => [
        ...items,
        {
          role: 'ASSISTANT',
          text: `Request saved. ${result.tickets.map((ticket) => `#${ticket.request_number} (${ticket.status})`).join(', ')}`
        }
      ]);
      return;
    }
    if (current.readiness === 'NO_ACTION') {
      setError('That message did not contain a hospital request I can act on. Try naming the item or the fault.');
    }
  };

  // The recorder needs a draft before it can attach: the same server-owned draft every other route uses.
  const ensureDraft = async (transcriptText) => {
    const created = await api.createDraft({ channel: 'QR_RECORDING', transcript: transcriptText });
    setDraft(created.draft);
    setTurns((items) => [...items, { role: 'CALLER', text: transcriptText }]);
    return created.draft.draft_id;
  };

  const photoPath = '';

  const attachPhoto = async (file) => {
    setBusy(true);
    setError('');
    try {
      const bytes = new Uint8Array(await file.arrayBuffer());
      const uploaded = await api.uploadPhoto(bytes, file.type, newPhotoKey(), file.name);
      let target = draft;
      if (!target) {
        const draftId = await ensureDraft('Photo attached to my request');
        target = { draft_id: draftId, revision: 1 };
      }
      const attached = await api.attachPhoto(target.draft_id, uploaded.body.photo.photo_id, caption);
      setDraft(attached.draft);
      setCaption('');
      setPhotoFile(null);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const confirmRecap = async () => {
    if (!draft) return;
    setBusy(true);
    setError('');
    try {
      const confirmed = await api.confirm(draft.draft_id, draft.revision);
      setDraft(confirmed.draft);
      const result = await api.commit(confirmed.draft.draft_id, confirmed.draft.revision, newIdempotencyKey());
      setReceipt(result);
      setTurns((items) => [...items, { role: 'ASSISTANT', text: 'Request confirmed and saved.' }]);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const urgent = async (ref) => {
    setBusy(true);
    setError('');
    try {
      await api.markUrgent(ref);
      await refreshTickets();
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  };

  const summary = useMemo(() => (draft ? describe(draft) : ''), [draft]);

  if (!session) {
    return (
      <main className="page page-narrow">
        <header className="page-head">
          <div>
            <p className="eyebrow">Hospital AI Desk</p>
            <h1>Scan the room QR to begin</h1>
          </div>
        </header>
        <section className="card">
          <p className="muted">
            The room poster carries a QR link. Opening <span className="mono">/request?qr=…</span> verifies the location
            automatically; you can also paste the token issued by the desk.
          </p>
          <label className="field">
            <span>QR token</span>
            <input value={tokenInput} onChange={(event) => setTokenInput(event.target.value)} placeholder="paste the token" />
          </label>
          {error ? <p className="error-text">{error}</p> : null}
          <button className="button" type="button" disabled={busy || !tokenInput.trim()} onClick={() => exchange(tokenInput.trim())}>
            {busy ? 'Verifying…' : 'Continue'}
          </button>
          <p className="muted">
            No account is needed and none is created. Staff can issue a QR from <Link to="/admin">Settings</Link>.
          </p>
        </section>
        <BuildFooter />
      </main>
    );
  }

  return (
    <main className="page page-narrow">
      <header className="page-head">
        <div>
          <p className="eyebrow">Hospital AI Desk</p>
          <h1>{locationLabel || 'Hospital request'}</h1>
        </div>
        <div className="answer-row">
          <label className="field">
            <span>Language</span>
            <select
              value={copy.locale}
              onChange={(event) => {
                copy.setLocale(event.target.value);
              }}
            >
              <option value="auto">Automatic{copy.detected ? ` (${copy.detected})` : ''}</option>
              <option value="en">English (source)</option>
              {(copy.locales || []).map((locale) => (
                <option key={locale} value={locale}>
                  {locale}
                </option>
              ))}
            </select>
          </label>
          <span className="badge badge-synthetic">Synthetic demo</span>
        </div>
      </header>

      <section className="chat">
        <div className="chat-log">
          <div className="bubble bubble-assistant">
            Hello. Tell me what you need in your own words — for example “please bring towels”. I will ask only what is
            still missing.
          </div>
          {turns.map((turn, index) => (
            <div key={index} className={turn.role === 'CALLER' ? 'bubble bubble-caller' : 'bubble bubble-assistant'}>
              {turn.text}
            </div>
          ))}
          {question ? <div className="bubble bubble-assistant">{copy.questionCopy(question)}</div> : null}
          {summary ? (
            <div className="card recap">
              <h2>Current request</h2>
              <p>{summary}</p>
              {(draft.attachments || []).length ? (
                <div className="media-block">
                  {(draft.attachments || []).map((attachment) =>
                    attachment.kind === 'recording' ? (
                      <div key={attachment.id}>
                        <p className="muted">
                          Your recording � {(attachment.byte_length / 1024).toFixed(0)} KB �{' '}
                          {(attachment.duration_ms / 1000).toFixed(1)}s
                        </p>
                        {attachment.transcript_original ? (
                          <p className="muted">Reviewed words: �{attachment.transcript_original}�</p>
                        ) : null}
                      </div>
                    ) : (
                      <div key={attachment.id}>
                        <p className="muted">
                          {attachment.label} � {attachment.width}�{attachment.height}
                          {attachment.caption ? ` � �${attachment.caption}�` : ''}
                        </p>
                      </div>
                    )
                  )}
                </div>
              ) : null}
              {draft.readiness === 'READY_TO_CONFIRM' ? (
                <>
                  <p className="muted">Confirming here confirms this exact recap and the selected room.</p>
                  <button className="button" type="button" onClick={confirmRecap} disabled={busy}>
                    Confirm request
                  </button>
                </>
              ) : null}
            </div>
          ) : null}
          {receipt ? (
            <div className="card receipt">
              <h2>{copy.t('Audio saved') === 'Audio saved' ? 'Request saved' : copy.t('Request saved')}</h2>
              <ul>
                {(receipt.tickets || []).map((ticket) => (
                  <li key={ticket.ticket_id}>
                    <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                    {ticket.owner_name ? ` · ${ticket.owner_name}` : ' · waiting for an eligible owner'}
                    {ticket.location ? ` · ${ticket.location}` : ''}
                  </li>
                ))}
              </ul>
              <p className="muted">
                This is a synthetic local save. It is not a promise of delivery and no clinical advice is implied.
              </p>
            </div>
          ) : null}
          {error ? <p className="error-text">{error}</p> : null}
        </div>

        <div className="composer">
          <label className="field field-grow">
            <span className="sr-only">Your message</span>
            <textarea
              rows={2}
              value={text}
              onChange={(event) => setText(event.target.value)}
              onKeyDown={(event) => {
                if (event.key === 'Enter' && !event.shiftKey) {
                  event.preventDefault();
                  sendText();
                }
              }}
              placeholder={question ? 'Answer the question…' : 'Describe what you need…'}
            />
          </label>
          <div className="composer-actions">
            <button className="button" type="button" disabled={!canSend} onClick={sendText}>
              {draft ? 'Send' : 'Submit'}
            </button>
            <Recorder
              draftId={draft?.draft_id}
              disabled={busy}
              onDraftNeeded={ensureDraft}
              onAttached={(updated, kind) => {
                setDraft(updated);
                setTurns((items) => [
                  ...items,
                  { role: 'CALLER', text: kind === 'recording' ? 'Sent a recorded message' : 'Attached a photo' }
                ]);
              }}
            />
            <button
              className={callOpen ? 'button' : 'button button-secondary'}
              type="button"
              onClick={() => setCallOpen(true)}
            >
              Call
            </button>
          </div>

          {callOpen ? (
            <CallPanel
              draftId={draft?.draft_id}
              receptionMode={Boolean(session?.session?.requires_room_selection)}
              onRecap={(closed, recapped) => {
                setTurns((items) => [
                  ...items,
                  {
                    role: 'ASSISTANT',
                    text: `Call ended · archive ${closed.coverage.state} · ${recapped.lines.length} turn(s) kept`
                  }
                ]);
              }}
              onClosed={() => setCallOpen(false)}
            />
          ) : null}

          <div className="photo-row">
            <input
              id="photo-input"
              type="file"
              accept="image/jpeg,image/png"
              onChange={(event) => setPhotoFile(event.target.files?.[0] || null)}
            />
            <input
              value={caption}
              onChange={(event) => setCaption(event.target.value)}
              placeholder="What does the photo show?"
            />
            <button
              className="button button-secondary"
              type="button"
              disabled={!photoFile || busy}
              onClick={() => attachPhoto(photoFile)}
            >
              Attach photo
            </button>
          </div>
          <p className="muted">
            A photo is for the person who helps you, never for the AI: the image stays out of extraction and is readable only in
            your session and the desk scope. This build has no speech-to-text provider, so a recording is sent with your own words.
          </p>
          <p className="muted mono">Readiness: {STATUS_LABEL[draft?.readiness] || 'new conversation'}</p>
        </div>
      </section>

      <section className="card">
        <h2>{copy.t('Your requests')}</h2>
        {tickets.length === 0 ? (
          <p className="muted">No saved request in this session yet.</p>
        ) : (
          <ul className="ticket-list">
            {tickets.map((ticket) => (
              <li key={ticket.ticket_id}>
                <div>
                  <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                  <p className="muted">
                    {ticket.location || 'no room'} · {ticket.urgency}
                    {(ticket.tasks || []).map((task) => ` · ${task.service_label || task.summary}: ${task.assignment_state || 'unassigned'}`)}
                  </p>
                  <MediaList reference={ticket.public_ref} />
                  {ticket.compound ? (
                    <p className="muted">
                      {ticket.compound.completed} of {ticket.compound.total} services completed
                      {ticket.compound.state === 'PARTIAL' ? ' — the rest are still open' : ''}
                    </p>
                  ) : null}
                </div>
                {['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD'].includes(ticket.status) && ticket.urgency === 'ROUTINE' ? (
                  <button className="button button-secondary" type="button" disabled={busy} onClick={() => urgent(ticket.public_ref)}>
                    Mark urgent
                  </button>
                ) : null}
              </li>
            ))}
          </ul>
        )}
        <button
          className="button button-secondary"
          type="button"
          onClick={() => {
            clearCallerSession();
            setSession(null);
            setDraft(null);
            setTurns([]);
            setReceipt(null);
          }}
        >
          Start a new session
        </button>
      </section>

      <BuildFooter />
    </main>
  );
}

// MediaList fetches the authorised media for one saved request and plays the caller's own audio.
function MediaList({ reference }) {
  const [media, setMedia] = useState(null);
  useEffect(() => {
    let cancelled = false;
    api
      .callerMedia(reference)
      .then((result) => {
        if (!cancelled) setMedia(result);
      })
      .catch(() => {
        if (!cancelled) setMedia({ recordings: [], photos: [] });
      });
    return () => {
      cancelled = true;
    };
  }, [reference]);

  if (!media) return null;
  const recordings = media.recordings || [];
  const photos = media.photos || [];
  if (recordings.length === 0 && photos.length === 0) return null;

  return (
    <div className="media-block">
      {recordings.map((recording) => (
        <AudioPlayer
          key={recording.media_id}
          path={`/api/v1/intake/tickets/${reference}/voice-media/${recording.media_id}`}
          label={`your recording � ${(recording.duration_ms / 1000).toFixed(1)}s`}
        />
      ))}
      {photos.map((photo) => (
        <PhotoImage
          key={photo.photo_id}
          path={`/api/v1/intake/tickets/${reference}/photos/${photo.photo_id}`}
          label={photo.file_name}
        />
      ))}
    </div>
  );
}

function describe(draft) {
  if (!draft.tasks || draft.tasks.length === 0) return 'No actionable request yet.';
  return draft.tasks
    .map((task) => {
      const items = task.items
        .map((item) => `${item.quantity ?? '?'} × ${item.name}${item.unit ? ` (${item.unit})` : ''}`)
        .join(', ');
      const missing = (task.missing_fields || []).map((field) => field.field).join(', ');
      return `${task.service_label || task.service_code}${items ? `: ${items}` : ''}${missing ? ` — still needs: ${missing}` : ''}`;
    })
    .join(' | ');
}