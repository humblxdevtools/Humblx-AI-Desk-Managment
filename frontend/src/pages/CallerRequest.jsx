import { useCallback, useEffect, useMemo, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { ChevronRight, ClipboardList, MapPin, MessageCircle, Paperclip, Phone, Volume2 } from 'lucide-react';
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

const SITE_NAME = 'P4 Synthetic Demo Hospital';

/* U04/U05/U08 caller chat, rebuilt from 06-caller/demo-only.
 *
 * The reference frame is a single centred card on a green band: assistant chrome with the verified location
 * and language control, a "Your requests" strip with the active/total count, the warm dotted message
 * canvas, a floating Call pill, the recording disclosure line and the composer row with attach, text and mic.
 */
export default function CallerRequest() {
  const [params] = useSearchParams();
  const [session, setSession] = useState(() => getCallerSession());
  const [turns, setTurns] = useState([]);
  const [draft, setDraft] = useState(null);
  const [receipt, setReceipt] = useState(null);
  const [text, setText] = useState('');
  const [caption, setCaption] = useState('');
  const [photoFile, setPhotoFile] = useState(null);
  const [callOpen, setCallOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [tickets, setTickets] = useState([]);
  const [tokenInput, setTokenInput] = useState(params.get('qr') || '');
  const [libraryOpen, setLibraryOpen] = useState(false);
  const copy = useCopy();

  const qrToken = params.get('qr') || '';

  const exchange = useCallback(async (token) => {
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
  }, []);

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
    ? 'General Desk - no delivery room yet'
    : session?.session?.location_label || '';

  const question = draft?.next_question;
  const canSend = text.trim().length > 0 && !busy;
  const activeCount = tickets.filter((ticket) =>
    ['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD', 'NEEDS_REVIEW'].includes(ticket.status)
  ).length;

  // The caller's Submit intent saves as soon as the last required fact is valid.
  const maybeSend = useCallback(async (current) => {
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
  }, []);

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

  // The recorder needs a draft before it can attach: the same server-owned draft every other route uses.
  const ensureDraft = useCallback(async (transcriptText) => {
    const created = await api.createDraft({ channel: 'QR_RECORDING', transcript: transcriptText });
    setDraft(created.draft);
    setTurns((items) => [...items, { role: 'CALLER', text: transcriptText }]);
    return created.draft.draft_id;
  }, []);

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

  const summary = useMemo(() => {
    if (!draft) return '';
    const tasks = draft.tasks || [];
    if (tasks.length === 0) return draft.summary || 'Nothing captured yet.';
    return tasks.map((task) => task.summary).filter(Boolean).join('; ');
  }, [draft]);

  if (!session) {
    return (
      <div className="min-h-screen bg-background">
        <div className="flex items-center justify-center gap-3 border-b border-border bg-secondary px-4 py-1.5 text-secondary text-muted-foreground">
          <span>Local demo · {SITE_NAME}</span>
          <Link to="/demo" className="text-foreground underline decoration-dotted underline-offset-2">
            Switch role
          </Link>
        </div>
        <main className="mx-auto flex w-full max-w-login flex-col gap-page px-4 py-10">
          <header>
            <p className="eyebrow">Hospital AI Desk</p>
            <h1 className="page-title">Scan the room QR to begin</h1>
          </header>
          <section className="section">
            <p className="muted m-0">
              The room poster carries a QR link. Opening <span className="mono">/request?qr=…</span> verifies the
              location automatically; you can also paste the token issued by the desk.
            </p>
            <label className="field">
              <span>QR token</span>
              <input
                className="h-10 rounded-lg border border-input bg-card px-3 text-body"
                value={tokenInput}
                onChange={(event) => setTokenInput(event.target.value)}
                placeholder="paste the token"
              />
            </label>
            {error ? <p className="error-text">{error}</p> : null}
            <button
              className="button"
              type="button"
              disabled={busy || !tokenInput.trim()}
              onClick={() => exchange(tokenInput.trim())}
            >
              {busy ? 'Verifying…' : 'Continue'}
            </button>
            <p className="muted m-0">
              No account is needed and none is created. Staff can issue a QR from <Link to="/admin">Settings</Link>.
            </p>
          </section>
          <BuildFooter />
        </main>
      </div>
    );
  }

  return (
    <div className="caller-page">
      <div className="flex items-center justify-center gap-3 border-b border-border bg-secondary px-4 py-1.5 text-secondary text-muted-foreground">
        <span>Local demo · {SITE_NAME}</span>
        <Link to="/demo" className="text-foreground underline decoration-dotted underline-offset-2">
          Switch role
        </Link>
      </div>

      <div className="caller-band">
        <div className="caller-frame">
          <header className="caller-chrome">
            <span className="caller-avatar" aria-hidden="true">
              <MessageCircle size={26} />
            </span>
            <div className="min-w-0 flex-1">
              <h1 className="caller-title">Hospital desk</h1>
              <p className="caller-subtitle">
                <MapPin size={13} />
                {locationLabel || 'Hospital request'}
              </p>
              <p className="caller-site">{SITE_NAME}</p>
            </div>

            <label className="field shrink-0">
              <span className="sr-only">Language</span>
              <select
                className="h-[34px] rounded-md border border-border bg-transparent pr-1 text-body text-caller-heading"
                value={copy.locale}
                onChange={(event) => copy.setLocale(event.target.value)}
              >
                <option value="auto">Automatic{copy.detected ? ` (${copy.detected})` : ''}</option>
                <option value="en">English / EN</option>
                {(copy.locales || []).map((locale) => (
                  <option key={locale} value={locale}>
                    {locale}
                  </option>
                ))}
              </select>
            </label>
            <button
              className="composer-icon"
              type="button"
              aria-label="Sound"
              title="Assistant voice plays in this browser. The archive stays text while no voice provider is configured."
            >
              <Volume2 size={18} />
            </button>
          </header>

          <button
            type="button"
            className="caller-strip"
            aria-expanded={libraryOpen}
            onClick={() => setLibraryOpen((current) => !current)}
          >
            <span className="inline-flex items-center gap-2 font-semibold">
              <ClipboardList size={16} />
              Your requests
            </span>
            <span className="inline-flex items-center gap-1.5">
              {activeCount} active · {tickets.length} total
              <ChevronRight size={16} />
            </span>
          </button>

          <div className={libraryOpen ? 'caller-canvas caller-canvas-short' : 'caller-canvas'}>
            <div className="chat-log">
              <div className="bubble bubble-assistant">
                <span className="bubble-tag">Hospital desk · AI</span>
                <span className="bubble-text">Hi! How can we help?</span>
              </div>

              {turns.map((turn, index) => (
                <div
                  key={index}
                  className={turn.role === 'CALLER' ? 'bubble bubble-caller' : 'bubble bubble-assistant'}
                >
                  {turn.role === 'ASSISTANT' ? <span className="bubble-tag">Hospital desk · AI</span> : null}
                  <span className="bubble-text">{turn.text}</span>
                </div>
              ))}

              {question ? (
                <div className="bubble bubble-assistant">
                  <span className="bubble-tag">Hospital desk · AI</span>
                  <span className="bubble-text">{copy.questionCopy(question)}</span>
                </div>
              ) : null}

              {summary ? (
                <div className="recap">
                  <p className="eyebrow">Current request</p>
                  <p className="m-0 font-semibold">{summary}</p>
                  {(draft.attachments || []).length ? (
                    <div className="media-block">
                      {(draft.attachments || []).map((attachment) =>
                        attachment.kind === 'recording' ? (
                          <div key={attachment.id} className="mono">
                            Your recording · {(attachment.byte_length / 1024).toFixed(0)} KB ·{' '}
                            {(attachment.duration_ms / 1000).toFixed(1)}s
                            {attachment.transcript_original ? (
                              <p className="muted m-0">Reviewed words: {attachment.transcript_original}</p>
                            ) : null}
                          </div>
                        ) : (
                          <div key={attachment.id} className="mono">
                            {attachment.label} · {attachment.width}x{attachment.height}
                            {attachment.caption ? ` · ${attachment.caption}` : ''}
                          </div>
                        )
                      )}
                    </div>
                  ) : null}
                  <p className="muted m-0">{STATUS_LABEL[draft.readiness] || 'Recording your request'}</p>
                  {draft.readiness === 'READY_TO_CONFIRM' ? (
                    <>
                      <p className="muted m-0">Confirming here confirms this exact recap and the selected room.</p>
                      <button className="composer-send px-4" type="button" onClick={confirmRecap} disabled={busy}>
                        Confirm request
                      </button>
                    </>
                  ) : null}
                </div>
              ) : null}

              {receipt ? (
                <div className="recap">
                  <p className="eyebrow">Request saved</p>
                  <ul className="m-0 flex list-none flex-col gap-1 p-0">
                    {(receipt.tickets || []).map((ticket) => (
                      <li key={ticket.ticket_id}>
                        <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                        {ticket.owner_name ? ` · ${ticket.owner_name}` : ' · waiting for an eligible owner'}
                        {ticket.location ? ` · ${ticket.location}` : ''}
                      </li>
                    ))}
                  </ul>
                  <p className="muted m-0">
                    This is a synthetic local save. It is not a promise of delivery and no clinical advice is implied.
                  </p>
                </div>
              ) : null}

              {error ? <p className="error-text">{error}</p> : null}
            </div>

            <button
              className="composer-call"
              type="button"
              onClick={() => setCallOpen(true)}
              aria-label="Start a voice call with the assistant"
            >
              <Phone size={18} />
              Call
            </button>
          </div>

          {libraryOpen ? (
            <section className="request-library">
              <p className="eyebrow">Your requests in this session</p>
              {tickets.length === 0 ? (
                <p className="muted m-0">No saved request in this session yet.</p>
              ) : (
                <ul className="ticket-list">
                  {tickets.map((ticket) => (
                    <li key={ticket.ticket_id}>
                      <div>
                        <strong>#{ticket.request_number}</strong> · {ticket.summary} · {ticket.status}
                        <p className="muted m-0">
                          {ticket.location || 'no room'} · {ticket.urgency}
                          {(ticket.tasks || []).map(
                            (task) => ` · ${task.service_label || task.summary}: ${task.assignment_state || 'unassigned'}`
                          )}
                        </p>
                        <CallerMedia reference={ticket.public_ref} />
                        {ticket.compound ? (
                          <p className="muted m-0">
                            {ticket.compound.completed} of {ticket.compound.total} services completed
                            {ticket.compound.state === 'PARTIAL' ? ' — the rest are still open' : ''}
                          </p>
                        ) : null}
                      </div>
                      {['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD'].includes(ticket.status) &&
                      ticket.urgency === 'ROUTINE' ? (
                        <button
                          className="button button-secondary"
                          type="button"
                          disabled={busy}
                          onClick={() => urgent(ticket.public_ref)}
                        >
                          Mark urgent
                        </button>
                      ) : null}
                    </li>
                  ))}
                </ul>
              )}
              {receipt ? (
                <button
                  className="button button-secondary"
                  type="button"
                  style={{ alignSelf: 'flex-start' }}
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
              ) : null}
            </section>
          ) : null}

          <div className="composer">
            <details className="record-notice">
              <summary>Voice is recorded · Details</summary>
              <p className="m-0">
                This build has no speech-to-text provider, so a recording is stored as your own audio and reaches the
                desk with the words you type in the review step. Nothing is transcribed automatically.
              </p>
            </details>

            <div className="composer-row">
              <label className="composer-icon" htmlFor="photo-input" title="Attach a photo for the person who helps you">
                <Paperclip size={20} />
                <span className="sr-only">Attach a photo</span>
              </label>
              <input
                id="photo-input"
                className="sr-only"
                type="file"
                accept="image/jpeg,image/png"
                onChange={(event) => setPhotoFile(event.target.files?.[0] || null)}
              />

              {photoFile ? (
                <div className="photo-strip">
                  <span className="mono">{photoFile.name}</span>
                  <input
                    className="photo-caption"
                    value={caption}
                    onChange={(event) => setCaption(event.target.value)}
                    placeholder="What does the photo show?"
                  />
                  <button className="button" type="button" disabled={busy} onClick={() => attachPhoto(photoFile)}>
                    Send photo
                  </button>
                  <button
                    className="icon-button"
                    type="button"
                    aria-label="Remove the selected photo"
                    onClick={() => {
                      setPhotoFile(null);
                      setCaption('');
                    }}
                  >
                    ×
                  </button>
                </div>
              ) : null}

              {text.trim().length > 0 ? (
                <button
                  className="composer-send"
                  type="button"
                  disabled={!canSend}
                  onClick={sendText}
                  aria-label="Send message"
                >
                  <ChevronRight size={20} />
                </button>
              ) : null}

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

              <label className="field min-w-0 flex-1">
                <span className="sr-only">Your message</span>
                <input
                  className="composer-input"
                  type="text"
                  value={text}
                  onChange={(event) => setText(event.target.value)}
                  onKeyDown={(event) => {
                    if (event.key === 'Enter' && !event.shiftKey) {
                      event.preventDefault();
                      sendText();
                    }
                  }}
                  placeholder={question ? 'Answer the question…' : 'Message the hospital desk…'}
                />
              </label>
            </div>
          </div>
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
      </div>

      <BuildFooter />
    </div>
  );
}

// CallerMedia fetches the authorised media for one saved request and plays the caller's own audio.
function CallerMedia({ reference }) {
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
  if ((media.recordings || []).length === 0 && (media.photos || []).length === 0) return null;

  return (
    <div className="media-block">
      {(media.recordings || []).map((recording) => (
        <AudioPlayer key={recording.media_id} path={recording.path} label="Your recording" kind="caller" />
      ))}
      {(media.photos || []).map((photo) => (
        <PhotoImage key={photo.media_id} path={photo.path} label={photo.caption || 'Your photo'} kind="caller" />
      ))}
    </div>
  );
}
