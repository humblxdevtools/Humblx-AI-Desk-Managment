import { Fragment, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import {
  Box,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  ClipboardList,
  Hash,
  MapPin,
  MessageCircle,
  Paperclip,
  Phone,
  Play,
  SendHorizontal,
  Volume2
} from 'lucide-react';
import {
  api,
  clearCallerSession,
  getCallerSession,
  newIdempotencyKey,
  newPhotoKey,
  setCallerSession
} from '../lib/api.js';
import { Select } from '../components/ui/index.js';
import Recorder from '../shell/Recorder.jsx';
import CallPanel from '../shell/CallPanel.jsx';
import PhotoDialog from '../components/PhotoDialog.jsx';
import RequestLibrary from '../components/RequestLibrary.jsx';
import RequestReviewDialog from '../components/RequestReviewDialog.jsx';
import { itemsLine } from '../lib/formatItems.js';
import { useCopy } from '../lib/useCopy.js';

const SITE_NAME = 'P4 Synthetic Demo Hospital';

const NO_ACTION_ERROR = 'That message did not contain a hospital request I can act on. Try naming the item or the fault.';

const STATUS_LABEL = {
  NEEDS_CLARIFICATION: 'Waiting for one answer',
  NEEDS_REVIEW: 'Waiting for desk review',
  READY_TO_CONFIRM: 'Ready to send',
  READY_TO_COMMIT: 'Ready to send',
  NO_ACTION: 'Nothing to send yet'
};

/* U04/U05/U08 caller chat, measured from 06-caller/demo-only and 2026-12-09/general-desk-review.
 *
 * Desktop: a 920px card on a 133px green band. Mobile: edge-to-edge under the context strip.
 * Messages are tagged bubbles with timestamps, the recap sits in a green-accent summary card, a saved
 * request becomes a green receipt card with a view link, and the Call pill lives inside the canvas above
 * the composer so it can never overlap a message.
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
  const [callEnded, setCallEnded] = useState(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [tickets, setTickets] = useState([]);
  const [tokenInput, setTokenInput] = useState(params.get('qr') || '');
  const [tokenFallback, setTokenFallback] = useState(false);
  const [libraryOpen, setLibraryOpen] = useState(false);
  const [photoDialogOpen, setPhotoDialogOpen] = useState(false);
  const [reviewOpen, setReviewOpen] = useState(false);
  const [pendingRecording, setPendingRecording] = useState(false);
  const recorderRef = useRef(null);
  const chatLogRef = useRef(null);
  const copy = useCopy();

  const qrToken = params.get('qr') || '';

  const stamp = () => new Date().toISOString();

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
    ? 'General Desk'
    : session?.session?.location_label || '';

  const question = draft?.next_question;

  // WhatsApp behaviour: the message list keeps the newest message in view as the conversation grows.
  useEffect(() => {
    const node = chatLogRef.current;
    if (!node) return;
    node.scrollTo({ top: node.scrollHeight, behavior: 'smooth' });
  }, [turns, question, draft?.readiness, receipt, callEnded, error]);

  const canSend = (text.trim().length > 0 || pendingRecording) && !busy;
  const activeCount = tickets.filter((ticket) =>
    ['UNASSIGNED', 'ASSIGNED', 'IN_PROGRESS', 'ON_HOLD', 'NEEDS_REVIEW'].includes(ticket.status)
  ).length;

  // The server's detected language (sarvam-105b extraction or Saaras v4) follows the interface on Automatic.
  const followDraftLanguage = (current) => {
    const language = current?.provenance?.language;
    if (language) copy.followLanguage(language);
  };

  // The caller's Submit intent saves as soon as the last required fact is valid. A message the desk cannot
  // act on clears the empty draft, so the next message starts cleanly instead of being trapped behind it.
  const maybeSend = useCallback(async (current) => {
    if (!current) return;
    if (current.readiness === 'READY_TO_COMMIT' && current.commit_allowed) {
      const result = await api.commit(current.draft_id, current.revision, newIdempotencyKey());
      setReceipt(result);
      setDraft(null);
      return;
    }
    if (current.readiness === 'NO_ACTION') {
      setError(NO_ACTION_ERROR);
      setDraft(null);
    }
  }, []);

  // Hanging up sends the caller's own words through the same intake path the composer uses, so a complete
  // request saves straight from the call and an incomplete one lands on its next question in the chat.
  const sendCallTranscript = useCallback(
    async (words) => {
      const outgoing = (words || '').trim();
      if (!outgoing) return { state: 'empty' };
      try {
        const current = draft;
        let nextDraft;
        if (!current || !question) {
          const created = await api.createDraft({ channel: 'QR_TEXT', transcript: outgoing });
          nextDraft = created.draft;
        } else {
          const answered = await api.answer(current.draft_id, {
            expected_revision: current.revision,
            task_key: question.task_key,
            field: question.field,
            path: question.path,
            answer_text: outgoing
          });
          nextDraft = answered.draft;
        }
        followDraftLanguage(nextDraft);
        setDraft(nextDraft);
        setTurns((items) => [...items, { role: 'CALLER', at: stamp(), text: outgoing }]);
        if (nextDraft.readiness === 'READY_TO_COMMIT' && nextDraft.commit_allowed) {
          const result = await api.commit(nextDraft.draft_id, nextDraft.revision, newIdempotencyKey());
          setReceipt(result);
          setDraft(null);
          return {
            state: 'saved',
            requestNumber: result.tickets?.[0]?.request_number || '',
            more: (result.tickets || []).length > 1
          };
        }
        if (nextDraft.readiness === 'NO_ACTION') {
          setDraft(null);
          return { state: 'no_action', message: NO_ACTION_ERROR };
        }
        if (nextDraft.readiness === 'READY_TO_CONFIRM') {
          return { state: 'confirm', message: copy.t('Review the request and delivery room, then confirm.') };
        }
        return { state: 'question', message: copy.questionCopy(nextDraft.next_question) || '' };
      } catch (err) {
        return { state: 'error', message: err.message };
      }
    },
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [draft, question, copy]
  );

  const sendText = async () => {
    if (busy) return;
    const outgoing = text.trim();
    // Automatic language follows what the caller writes: a clear script or romanized Tamil/Malayalam/Hinglish
    // switches the interface copy; the server model still detects the language itself.
    if (outgoing) copy.followInput(outgoing);

    // A recording waiting in the review card is sent together with whatever words are in the input.
    if (recorderRef.current?.pending && recorderRef.current.submit) {
      setBusy(true);
      setError('');
      try {
        const updated = await recorderRef.current.submit(outgoing);
        setText('');
        if (updated) {
          followDraftLanguage(updated);
          setDraft(updated);
          setTurns((items) => [
            ...items,
            { role: 'CALLER', at: stamp(), text: outgoing || 'Sent a recorded message' }
          ]);
          await maybeSend(updated);
        }
      } catch (err) {
        setError(err.message);
      } finally {
        setBusy(false);
      }
      return;
    }

    if (!outgoing) return;
    setBusy(true);
    setError('');
    setText('');
    try {
      let current = draft;
      if (!current || !question) {
        // A new conversation, or a draft with no open question (an earlier message was not understood, or a
        // save attempt failed): start a fresh server-owned draft for this message so the chat never gets stuck.
        const created = await api.createDraft({ channel: 'QR_TEXT', transcript: outgoing });
        current = created.draft;
        setTurns((items) => [...items, { role: 'CALLER', at: stamp(), text: outgoing }]);
      } else {
        const answered = await api.answer(current.draft_id, {
          expected_revision: current.revision,
          task_key: question.task_key,
          field: question.field,
          path: question.path,
          answer_text: outgoing
        });
        current = answered.draft;
        setTurns((items) => [...items, { role: 'CALLER', at: stamp(), text: outgoing }]);
      }
      followDraftLanguage(current);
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
  // The language tag comes from the transcription (Saaras v4 language_code) or the chosen locale.
  const ensureDraft = useCallback(async (transcriptText) => {
    const created = await api.createDraft({
      channel: 'QR_RECORDING',
      transcript: transcriptText,
      ...(copy.languageCode ? { language_hint: copy.languageCode } : {})
    });
    followDraftLanguage(created.draft);
    setDraft(created.draft);
    return created.draft.draft_id;
  }, [copy.languageCode, copy.followLanguage]);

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
      setDraft(null);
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

  // Discard request: clears the local conversation so the caller can start again in the same session.
  const discardRequest = () => {
    setDraft(null);
    setReceipt(null);
    setTurns([]);
    setText('');
    setError('');
    setPendingRecording(false);
    setCallEnded(null);
  };

  const task = draft?.tasks?.[0];
  const item = task?.items?.[0];
  const draftTasks = draft?.tasks || [];
  const draftItems = draftTasks.flatMap((entry) => entry.items || []);
  const draftServiceText = draftTasks
    .map((entry) => entry.service_label || entry.service_code)
    .filter(Boolean)
    .join(', ');
  const headline = useMemo(() => {
    if (!draft) return '';
    if (!task) return draft.summary || 'Request summary';
    if (item) {
      const quantity = item.quantity != null ? item.quantity : 'Quantity needed';
      return `${item.name} × ${quantity}`;
    }
    return task.summary || task.service_label || 'Request summary';
  }, [draft, item, task]);

  const savedTicket = receipt?.tickets?.[0];
  // A compound save returns one receipt per service task: the receipt card lists every captured item across them.
  const receiptItems = (receipt?.tickets || []).flatMap((ticket) => ticket.items || []);

  const composerStatus = question
    ? copy.questionCopy(question)
    : receipt
      ? copy.t('Your request was saved and added to the hospital queue.')
      : '';

  if (!session) {
    return (
      <div className="caller-page">
        <div className="caller-topbar">
          <span>Local demo · {SITE_NAME}</span>
          <Link to="/demo">Switch role</Link>
        </div>
        <main className="mx-auto flex w-full max-w-[580px] flex-col gap-3 px-4 py-14">
          <h1 className="m-0 text-[22px] font-bold text-foreground">Location QR unavailable</h1>
          <p className="m-0 text-body text-muted-foreground">Scan a current hospital location QR code to start a request.</p>
          <p className="m-0 text-body text-muted-foreground">No request was started.</p>
          {error ? <p className="error-text">{error}</p> : null}
          {tokenFallback ? (
            <form
              className="mt-4 flex max-w-[420px] flex-col gap-2"
              onSubmit={(event) => {
                event.preventDefault();
                if (tokenInput.trim()) exchange(tokenInput.trim());
              }}
            >
              <label className="field">
                <span>QR token</span>
                <input
                  className="h-10 rounded-lg border border-input bg-card px-3 text-body"
                  value={tokenInput}
                  onChange={(event) => setTokenInput(event.target.value)}
                  placeholder="Paste the token from the room QR"
                />
              </label>
              <button className="button self-start" type="submit" disabled={busy || !tokenInput.trim()}>
                {busy ? 'Verifying…' : 'Open location'}
              </button>
            </form>
          ) : (
            <button
              className="mt-2 cursor-pointer self-start border-0 bg-transparent p-0 text-[13px] text-muted-foreground underline"
              type="button"
              onClick={() => setTokenFallback(true)}
            >
              Have a QR token? Enter it instead
            </button>
          )}
        </main>
      </div>
    );
  }

  return (
    <div className="caller-page caller-page-app">
      <div className="caller-topbar">
        <span>Local demo · {SITE_NAME}</span>
        <Link to="/demo">Switch role</Link>
      </div>

      <div className="caller-band">
        <div className="caller-frame">
          <header className="caller-chrome">
            <span className="caller-avatar" aria-hidden="true">
              <MessageCircle size={22} />
            </span>
            <div className="min-w-0 flex-1">
              <h1 className="caller-title">{copy.t('Hospital desk')}</h1>
              <p className="caller-subtitle">
                <MapPin size={12} />
                <span className="truncate">{locationLabel || 'Hospital request'}</span>
              </p>
              <p className="caller-site">{SITE_NAME}</p>
            </div>

            <div className="caller-tools">
              <span className="caller-lang-wrap">
                <Select
                  bare
                  hideIcon
                  align="end"
                  className="caller-lang-select"
                  triggerClassName="caller-lang"
                  aria-label="Language"
                  value={copy.locale}
                  onChange={(event) => copy.setLocale(event.target.value)}
                  searchPlaceholder="Search language…"
                >
                  <option value="auto">Automatic{copy.detected ? ` (${copy.detected})` : ''}</option>
                  <option value="en">English / EN</option>
                  {(copy.locales || []).map((locale) => (
                    <option key={locale} value={locale}>
                      {locale}
                    </option>
                  ))}
                </Select>
                <ChevronDown size={15} className="caller-lang-chevron" aria-hidden="true" />
              </span>
              <button
                className="caller-sound"
                type="button"
                aria-label="Sound"
                title="Assistant voice plays in this browser. The archive stays text while no voice provider is configured."
              >
                <Volume2 size={18} />
              </button>
            </div>
          </header>

          <button
            type="button"
            className="caller-strip"
            aria-expanded={libraryOpen}
            onClick={() => {
              if (libraryOpen) refreshTickets();
              setLibraryOpen((current) => !current);
            }}
          >
            <span className="caller-strip-left">
              <ClipboardList size={16} />
              Your requests:
              <span className="caller-strip-count">{tickets.length}</span>
            </span>
            <span className="caller-strip-right">
              {activeCount} active · {tickets.length} total
              <ChevronRight size={16} />
            </span>
          </button>

          <div className="caller-canvas">
            <div className="chat-log" ref={chatLogRef}>
              <Bubble role="ASSISTANT" text={copy.t('Hi! How can we help?')} />

              {turns.map((turn, index) => (
                <Bubble key={index} role={turn.role} text={turn.text} at={turn.at} />
              ))}

              {callEnded ? <CallEndedCard info={callEnded} /> : null}

              {question ? <Bubble role="ASSISTANT" text={copy.questionCopy(question)} /> : null}

              {draft ? (
                <div className="recap" aria-label="Request summary">
                  <div className="recap-head">
                    <h2 className="recap-title">{headline}</h2>
                    {task?.urgency ? (
                      <span className={`badge ${task.urgency === 'ROUTINE' ? 'status-routine' : 'status-alert'}`}>
                        {String(task.urgency).replace(/_/g, ' ')}
                      </span>
                    ) : null}
                  </div>

                  <dl className="recap-rows">
                    <dt>{copy.t('Service')}</dt>
                    <dd>{draftServiceText || 'Not identified yet'}</dd>
                    <dt>{copy.t('Location')}</dt>
                    <dd>{draft.location?.label || (session?.session?.requires_room_selection ? 'Not chosen yet' : locationLabel)}</dd>
                    {draftItems.map((entry, index) => (
                      <Fragment key={`${entry.item_code || entry.name}-${index}`}>
                        <dt>Item{index + 1}</dt>
                        <dd>
                          {entry.name} · {entry.quantity != null ? `${entry.quantity} ${entry.unit || ''}`.trim() : `quantity unknown${entry.unit ? ` ${entry.unit}` : ''}`}
                        </dd>
                      </Fragment>
                    ))}
                  </dl>

                  {(draft.attachments || []).length ? (
                    <div className="recap-media">
                      {(draft.attachments || []).map((attachment) =>
                        attachment.kind === 'recording' ? (
                          <span key={attachment.id}>
                            Recording · {(attachment.duration_ms / 1000).toFixed(1)}s
                            {attachment.transcript_original ? ` · ${attachment.transcript_original}` : ''}
                          </span>
                        ) : (
                          <span key={attachment.id}>
                            Photo · {attachment.label || 'attached'}
                            {attachment.caption ? ` · ${attachment.caption}` : ''}
                          </span>
                        )
                      )}
                    </div>
                  ) : null}

                  {draft.readiness === 'READY_TO_CONFIRM' ? (
                    <div className="recap-actions">
                      <button className="button" type="button" onClick={() => setReviewOpen(true)} disabled={busy}>
                        {copy.t('Review and confirm')}
                      </button>
                      <p className="recap-helper">{copy.t('Review the request and delivery room, then confirm.')}</p>
                    </div>
                  ) : draft.readiness === 'READY_TO_COMMIT' ? (
                    <div className="recap-actions">
                      <button
                        className="button"
                        type="button"
                        disabled={busy}
                        onClick={async () => {
                          setBusy(true);
                          setError('');
                          try {
                            const result = await api.commit(draft.draft_id, draft.revision, newIdempotencyKey());
                            setReceipt(result);
                            setDraft(null);
                          } catch (err) {
                            setError(err.message);
                          } finally {
                            setBusy(false);
                          }
                        }}
                      >
                        {copy.t('Confirm and submit request')}
                      </button>
                      <p className="recap-helper">{copy.t('Review the request and delivery room, then confirm.')}</p>
                    </div>
                  ) : (
                    <p className="recap-helper">
                      {STATUS_LABEL[draft.readiness] || 'Answer the question to finish the request.'}
                    </p>
                  )}
                  <span className="recap-time">{formatTime(stamp())}</span>
                </div>
              ) : null}

              {receipt && savedTicket ? (
                <div className="receipt-card" aria-label="Request saved">
                  <span className="bubble-tag">Hospital desk · AI</span>
                  <h2 className="receipt-title">
                    <CheckCircle2 size={17} className="text-caller-accent" />
                    {copy.t('Request saved')}
                  </h2>
                  <ul className="receipt-rows">
                    <li>
                      <ClipboardList size={14} className="receipt-icon" aria-hidden="true" />
                      <span className="receipt-label">{copy.t('Request')}:</span>
                      <span className="receipt-value">{savedTicket.summary}</span>
                    </li>
                    {receiptItems.length ? (
                      <li>
                        <Box size={14} className="receipt-icon" aria-hidden="true" />
                        <span className="receipt-label">Items:</span>
                        <span className="receipt-value">{itemsLine(receiptItems)}</span>
                      </li>
                    ) : null}
                    <li>
                      <MapPin size={14} className="receipt-icon" aria-hidden="true" />
                      <span className="receipt-label">{copy.t('Location')}:</span>
                      <span className="receipt-value">{savedTicket.location || draft?.location?.label || locationLabel}</span>
                    </li>
                    <li>
                      <Hash size={14} className="receipt-icon" aria-hidden="true" />
                      <span className="receipt-label">{copy.t('Request number')}:</span>
                      <span className="receipt-value">#{savedTicket.request_number}</span>
                    </li>
                  </ul>
                  {(receipt.tickets || []).length > 1 ? (
                    <p className="m-0 text-[12px] text-caller-secondary">
                      {receipt.tickets.length - 1} more service request(s) were created for the same visit.
                    </p>
                  ) : null}
                  <span className="receipt-divider" aria-hidden="true" />
                  <button
                    className="receipt-link"
                    type="button"
                    onClick={() => {
                      refreshTickets();
                      setLibraryOpen(true);
                    }}
                  >
                    {copy.t('View request')}
                    <span aria-hidden="true">↗</span>
                  </button>
                  <span className="recap-time">{formatTime(stamp())}</span>
                </div>
              ) : null}

              {error ? <p className="caller-error">{error}</p> : null}
            </div>

            <button
              className="composer-call"
              type="button"
              onClick={() => setCallOpen(true)}
              aria-label="Start a voice call with the assistant"
            >
              <Phone size={17} />
              {copy.t('Call')}
            </button>
          </div>

          {libraryOpen ? (
            <RequestLibrary
              tickets={tickets}
              busy={busy}
              onClose={() => setLibraryOpen(false)}
              onRefresh={refreshTickets}
              onUrgent={async (ref) => {
                await urgent(ref);
                await refreshTickets();
              }}
            />
          ) : null}

          {photoDialogOpen ? (
            <PhotoDialog
              onClose={() => setPhotoDialogOpen(false)}
              onSelect={(file) => {
                setPhotoFile(file);
                setPhotoDialogOpen(false);
              }}
            />
          ) : null}

          {reviewOpen && draft ? (
            <RequestReviewDialog
              draft={draft}
              busy={busy}
              onClose={() => setReviewOpen(false)}
              onConfirm={async () => {
                await confirmRecap();
                setReviewOpen(false);
              }}
              onCorrect={async ({ room, quantity }) => {
                setBusy(true);
                setError('');
                try {
                  let current = draft;
                  if (room.trim() && room.trim() !== (draft.location?.label || '')) {
                    current = (
                      await api.answer(draft.draft_id, {
                        expected_revision: current.revision,
                        task_key: draft.tasks?.[0]?.task_key,
                        field: 'location',
                        answer_text: room.trim()
                      })
                    ).draft;
                  }
                  const currentItem = current.tasks?.[0]?.items?.[0];
                  if (currentItem && quantity && Number(quantity) !== Number(currentItem.quantity)) {
                    current = (
                      await api.answer(current.draft_id, {
                        expected_revision: current.revision,
                        task_key: current.tasks[0].task_key,
                        field: 'quantity',
                        path: 'items[0].quantity',
                        answer_text: String(quantity),
                        quantity: Number(quantity)
                      })
                    ).draft;
                  }
                  setDraft(current);
                  setReviewOpen(false);
                  setTurns((items) => [
                    ...items,
                    { role: 'ASSISTANT', at: stamp(), text: 'The request recap was updated. Review it again before confirming.' }
                  ]);
                } catch (err) {
                  setError(err.message);
                } finally {
                  setBusy(false);
                }
              }}
            />
          ) : null}

          <div className="composer">
            {callEnded && !callOpen && !question && !receipt && !photoFile ? (
              <p className="composer-status composer-status-center">{copy.t('Call ended')}</p>
            ) : null}

            <details className="record-notice">
              <summary>{copy.t('Voice is recorded · Details')}</summary>
              <p className="m-0">
                A recording is stored as your own original audio. When a speech-to-text provider is configured the words
                are drafted for you in the review step, and you can correct them before sending; without a provider
                the words you type are what reach the desk. Live captions are not available.
              </p>
            </details>

            {composerStatus && !photoFile ? <p className="composer-status">{composerStatus}</p> : null}

            <div className="composer-row">
              <button
                className="composer-icon"
                type="button"
                title="Attach a photo for the person who helps you"
                aria-label="Attach a photo"
                onClick={() => setPhotoDialogOpen(true)}
              >
                <Paperclip size={19} />
              </button>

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
                  placeholder={question ? 'Type your answer...' : 'Message the hospital desk...'}
                />
              </label>

              <Recorder
                apiRef={recorderRef}
                draftId={draft?.draft_id}
                disabled={busy}
                onDraftNeeded={ensureDraft}
                onPendingChange={setPendingRecording}
                onTranscript={(words) => setText(words)}
                onLanguage={(code) => copy.followLanguage(code)}
                onAttached={(updated, kind) => {
                  setDraft(updated);
                  setTurns((items) => [
                    ...items,
                    {
                      role: 'CALLER',
                      at: stamp(),
                      text: kind === 'recording' ? 'Sent a recorded message' : 'Attached a photo'
                    }
                  ]);
                }}
              />

              {(text.trim().length > 0 || pendingRecording) ? (
                <button
                  className="composer-send"
                  type="button"
                  disabled={!canSend}
                  onClick={sendText}
                  aria-label="Send message"
                >
                  <SendHorizontal size={18} />
                </button>
              ) : null}
            </div>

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

            {draft || receipt ? (
              <button className="composer-discard" type="button" onClick={discardRequest}>
                {copy.t('Discard request')}
              </button>
            ) : null}
          </div>
        </div>

        {callOpen ? (
          <CallPanel
            draftId={draft?.draft_id}
            t={copy.t}
            languageCode={copy.languageCode}
            onInput={(words) => copy.followInput(words)}
            onRecap={async (closed, recapped, meta, callerText) => {
              // The reference renders a dedicated "Voice call ended" card, not an assistant chat bubble.
              setCallEnded({
                coverage: closed.coverage?.state || 'LIMITED',
                turns: recapped.lines.length,
                durationMs: meta?.durationMs ?? 0,
                startedAt: meta?.startedAt || new Date().toISOString(),
                endedAt: meta?.endedAt || new Date().toISOString()
              });
              // Ending the call is the send: the caller's words run through intake and save when complete.
              return sendCallTranscript(callerText);
            }}
            onClosed={() => setCallOpen(false)}
          />
        ) : null}
      </div>
    </div>
  );
}

// One chat bubble: white for the desk, light green for the caller, tag on top and a time bottom-right.
function Bubble({ role, text, at }) {
  const caller = role === 'CALLER';
  return (
    <div className={caller ? 'bubble bubble-caller' : 'bubble bubble-assistant'}>
      <span className="bubble-tag">{caller ? 'You' : 'Hospital desk · AI'}</span>
      <span className="bubble-text">{text}</span>
      <span className="bubble-time">{formatTime(at)}</span>
    </div>
  );
}

function formatTime(value) {
  const date = value ? new Date(value) : new Date();
  let hours = date.getHours();
  const minutes = String(date.getMinutes()).padStart(2, '0');
  const suffix = hours >= 12 ? 'pm' : 'am';
  hours = hours % 12 || 12;
  return `${String(hours).padStart(2, '0')}:${minutes} ${suffix}`;
}

function clockValue(ms) {
  const total = Math.max(0, Math.round((ms || 0) / 1000));
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
}

/* Voice call ended card, measured from 06-caller/demo-only voice-call-ended (desktop + mobile).
 * The reference centres a white card in the canvas: phone icon, "Voice call ended", duration and reason,
 * the time range, a "Caller recording" playback row, the two-sided replay note, a transcript disclosure
 * and the ended-at time. It replaces the old assistant chat bubble line.
 */
function CallEndedCard({ info }) {
  const [transcriptOpen, setTranscriptOpen] = useState(false);
  return (
    <div className="call-ended-card" aria-label="Voice call ended">
      <div className="call-ended-head">
        <span className="call-ended-icon" aria-hidden="true">
          <Phone size={15} />
        </span>
        <div className="min-w-0">
          <strong className="call-ended-title">Voice call ended</strong>
          <p className="call-ended-reason">Duration:{clockValue(info.durationMs)} · Reason: Ended by you</p>
        </div>
      </div>

      <p className="call-ended-range">
        {formatTime(info.startedAt)} – {formatTime(info.endedAt)}
      </p>

      <div className="call-ended-recording">
        <span className="call-ended-play" aria-hidden="true">
          <Play size={13} fill="currentColor" />
        </span>
        <div className="call-ended-recording-body">
          <strong>Caller recording</strong>
          <span className="call-ended-bar" aria-hidden="true">
            <span />
          </span>
          <span className="call-ended-clock">0:00 / {clockValue(info.durationMs)}</span>
        </div>
      </div>

      <p className="call-ended-note">Two-sided replay is unavailable. Available speech is in the transcript.</p>

      <button
        className="call-ended-transcript"
        type="button"
        aria-expanded={transcriptOpen}
        onClick={() => setTranscriptOpen((current) => !current)}
      >
        {transcriptOpen ? '▾' : '▸'} Conversation transcript · {info.turns} turns
      </button>
      {transcriptOpen ? (
        <p className="call-ended-transcript-body">
          {info.turns > 0
            ? `${info.turns} turn(s) kept in this call archive (coverage ${info.coverage}).`
            : 'No speech turn was kept from this call.'}
        </p>
      ) : null}

      <span className="call-ended-time">{formatTime(info.endedAt)}</span>
    </div>
  );
}
