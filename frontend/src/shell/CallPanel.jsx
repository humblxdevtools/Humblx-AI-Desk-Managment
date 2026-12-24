import { useCallback, useEffect, useRef, useState } from 'react';
import {
  CheckCircle2,
  CheckCheck,
  ChevronDown,
  Loader2,
  MessageCircle,
  MessageSquareText,
  PhoneOff,
  RotateCcw,
  SendHorizontal,
  Volume2,
  VolumeX
} from 'lucide-react';
import { api, fetchMediaBlob, newIdempotencyKey } from '../lib/api.js';
import { Button, Input } from '../components/ui/index.js';

// The controller rules mirrored from the backend (internal/call): two seconds of quiet after recognised
// speech ends a turn, an early recognition end resumes the same turn, ten seconds with no speech discards
// it, and a turn may not exceed thirty seconds.
const QUIET_MS = 2000;
const SPEECH_LIMIT_MS = 30000;
const NO_SPEECH_MS = 10000;

// U07: the in-page Call panel, styled as a WhatsApp voice call: the peer and live status at the top, the
// two-sided conversation as bubbles in the middle, and round shadcn controls with a red hang-up button.
// It reports capability honestly: with a configured speech provider the assistant reply is synthesised
// server-side (Sarvam Bulbul v4 Flash) in the caller's language and saved as that turn's original audio;
// without one the assistant side is the text that was shown and spoken locally. Ending the call returns
// the caller's words through onRecap so the desk can save the request straight from the call.
export default function CallPanel({ draftId, onRecap, onClosed, t, languageCode, onInput }) {
  const [phase, setPhase] = useState('idle');
  const [callId, setCallId] = useState('');
  const [turnText, setTurnText] = useState('');
  const [interim, setInterim] = useState('');
  const [notice, setNotice] = useState('');
  const [turns, setTurns] = useState([]);
  const [coverage, setCoverage] = useState(null);
  const [recap, setRecap] = useState(null);
  const [muted, setMuted] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [error, setError] = useState('');
  const [capability, setCapability] = useState('');
  const [sendOutcome, setSendOutcome] = useState(null);

  const recognition = useRef(null);
  const startedQuiet = useRef(0);
  const turnStart = useRef(0);
  const chunks = useRef([]);
  const turnBytes = useRef(null);
  const callStart = useRef(0);
  const timer = useRef(0);
  const expectedTurns = useRef(0);
  const callerWords = useRef([]);
  const pendingTurn = useRef(null);
  const interimRef = useRef('');
  const stageRef = useRef(null);
  const phaseRef = useRef(phase);
  phaseRef.current = phase;
  // Latest approved copy and language tag: the call timer and recognition callbacks were created in an older
  // render, so reading them through refs keeps a mid-call language switch or dictionary load effective.
  const tRef = useRef(t);
  tRef.current = t;
  const languageRef = useRef(languageCode);
  languageRef.current = languageCode;
  const onInputRef = useRef(onInput);
  onInputRef.current = onInput;
  const translate = useCallback((source) => (tRef.current ? tRef.current(source) : source), []);

  useEffect(() => {
    let cancelled = false;
    api
      .callerPolicy()
      .then((policy) => {
        if (!cancelled) {
          setCapability(
            policy.speech_available
              ? `${policy.notice} Assistant voice is synthesised by ${policy.speech_provider === 'sarvam' ? 'Sarvam ' + (policy.speech_tts_model || 'Bulbul') : 'the configured provider'}; each assistant turn is saved as that audio.`
              : `${policy.notice} Browser voice may be used; no assistant audio provider is configured, so each assistant turn is saved as the text that was shown.`
          );
        }
      })
      .catch(() => {
        if (!cancelled) setCapability('The browser voice speaks locally. No assistant audio provider is configured in this build.');
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const stopEverything = useCallback(() => {
    if (recognition.current) {
      try {
        recognition.current.stop();
      } catch {
        /* already stopped */
      }
      recognition.current = null;
    }
    clearInterval(timer.current);
  }, []);

  useEffect(() => stopEverything, [stopEverything]);

  // The transcript keeps the newest bubble in view as the call grows.
  useEffect(() => {
    const node = stageRef.current;
    if (!node) return;
    node.scrollTo({ top: node.scrollHeight, behavior: 'smooth' });
  }, [turns, interim, notice, sendOutcome, error, phase]);

  const appendTurn = useCallback((speaker, text, status = 'TEXT_ONLY') => {
    setTurns((items) => [...items, { speaker, text, status, at: Date.now() }]);
  }, []);

  // One caller turn: capture the words, keep the bytes when the browser can, then send the words.
  // Assistant audio: play the stored original bytes when the provider produced them. The playback decision is
  // recorded separately from whether a person actually heard it (the archive says NOT_REPORTED vs COMPLETED).
  const playAssistantAudio = useCallback(
    async (audioPath, audioTurnId) => {
      if (muted) {
        api.callPlayback(callId, audioTurnId, 'NOT_REPORTED', 0).catch(() => {});
        return;
      }
      let objectUrl = '';
      try {
        objectUrl = await fetchMediaBlob(audioPath, 'caller');
        const audio = new Audio(objectUrl);
        const startedAt = Date.now();
        audio.onended = () => {
          URL.revokeObjectURL(objectUrl);
          api.callPlayback(callId, audioTurnId, 'COMPLETED', Date.now() - startedAt).catch(() => {});
        };
        audio.onerror = () => {
          URL.revokeObjectURL(objectUrl);
          api.callPlayback(callId, audioTurnId, 'FAILED', 0).catch(() => {});
        };
        api.callPlayback(callId, audioTurnId, 'STARTED', 0).catch(() => {});
        await audio.play().catch(() => {
          api.callPlayback(callId, audioTurnId, 'FAILED', 0).catch(() => {});
        });
      } catch {
        if (objectUrl) URL.revokeObjectURL(objectUrl);
        api.callPlayback(callId, audioTurnId, 'FAILED', 0).catch(() => {});
      }
    },
    [callId, muted]
  );

  // Browser speech synthesis is a local convenience: it is never presented as the archived assistant audio.
  const speak = (text) => {
    if (muted || typeof window === 'undefined' || !window.speechSynthesis) return;
    const utterance = new SpeechSynthesisUtterance(text);
    utterance.onend = () => {
      if (callId) {
        api.callPlayback(callId, '', 'NOT_REPORTED', 0).catch(() => {});
      }
    };
    window.speechSynthesis.speak(utterance);
  };

  const finishTurn = useCallback(
    async (text, { final = false } = {}) => {
      if (!callId || !text.trim()) return;
      const words = text.trim();
      setTurnText('');
      setInterim('');
      interimRef.current = '';
      callerWords.current.push(words);
      appendTurn('CALLER', words, turnBytes.current ? 'AVAILABLE' : 'TEXT_ONLY');
      expectedTurns.current += 1;
      if (!final) setPhase('speaking');
      try {
        const turnId = newIdempotencyKey();
        const bytes = turnBytes.current;
        if (bytes && bytes.length > 0) {
          await api.callerTurn(callId, turnId, bytes, 'audio/wav', words, Math.max(1, Date.now() - turnStart.current), 0);
        } else {
          await api.callerTurn(callId, turnId, new Uint8Array(0), '', words, 0, 0);
        }
        // The assistant reply is approved caller copy in the caller's language and is synthesised server-side
        // in that language when a provider is configured; otherwise it stays text and is spoken locally.
        onInputRef.current?.(words);
        // A final turn flushed by End call only needs archiving; no new assistant reply or speech synthesis
        // is requested while the call is closing, so hanging up goes straight to saving the request.
        if (final) return;
        const reply = translate('Keep speaking. End the call when you are ready to send.');
        const assistantTurnId = newIdempotencyKey();
        const assistant = await api.assistantTextTurn(callId, assistantTurnId, reply, languageRef.current);
        const audioAvailable = assistant?.segment_status === 'AVAILABLE' && assistant?.audio_path;
        appendTurn('ASSISTANT', reply, audioAvailable ? 'AVAILABLE' : 'TEXT_ONLY');
        if (audioAvailable) {
          await playAssistantAudio(assistant.audio_path, assistantTurnId);
        } else {
          speak(reply);
        }
      } catch (err) {
        setError(err.message);
      } finally {
        turnBytes.current = null;
        chunks.current = [];
        if (!final && phaseRef.current !== 'ending' && phaseRef.current !== 'ended') setPhase('listening');
      }
    },
    [appendTurn, callId, playAssistantAudio, translate]
  );

  // One place starts a turn so End call can wait for a reply that is still in flight instead of racing it.
  const runTurn = useCallback(
    (text, options) => {
      const promise = finishTurn(text, options);
      pendingTurn.current = promise;
      return promise;
    },
    [finishTurn]
  );

  const startRecognition = useCallback(() => {
    const Recognition = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!Recognition) {
      setNotice('Browser recognition is unavailable: type each turn and it is archived the same way.');
      return;
    }
    const engine = new Recognition();
    engine.continuous = true;
    engine.interimResults = true;
    engine.onresult = (event) => {
      let text = '';
      for (let i = 0; i < event.results.length; i += 1) {
        text += event.results[i][0].transcript;
      }
      const trimmed = text.trim();
      setTurnText(trimmed);
      setInterim(trimmed);
      interimRef.current = trimmed;
      startedQuiet.current = Date.now();
    };
    engine.onend = () => {
      // An early end resumes the same turn: the words already heard stay in the composer.
      const heardFor = Date.now() - turnStart.current;
      if (phaseRef.current === 'listening' && heardFor > 0 && !interimRef.current.trim()) {
        setNotice('Recognition paused; the same turn continues.');
      }
    };
    engine.onerror = () => {
      setNotice('Recognition stopped; type the turn and it is archived the same way.');
    };
    try {
      engine.start();
      recognition.current = engine;
    } catch {
      setNotice('Recognition could not start; type the turn instead.');
    }
  }, []);

  const start = async () => {
    setError('');
    try {
      // Ask for the microphone, but never hang on it: without a device the call continues as a typed
      // conversation and the archive says the caller turns are text only.
      const mic = await Promise.race([
        navigator.mediaDevices.getUserMedia({ audio: true }),
        new Promise((resolve) => window.setTimeout(() => resolve(null), 4000))
      ]).catch(() => null);

      let recorder = null;
      if (mic) {
        recorder = new MediaRecorder(mic);
        recorder.ondataavailable = (event) => {
          if (event.data && event.data.size > 0) chunks.current.push(event.data);
        };
        if (recorder.state === 'inactive') recorder.start();
        window.__dfwCallRecorder = recorder;
        window.__dfwCallStream = mic;
      } else {
        setNotice(
          'No microphone is available in this browser, so the call continues with typed turns. They are archived the same way, labelled as text.'
        );
      }

      const opened = await api.startCall('NATIVE');
      setCallId(opened.call.call_id);
      setPhase('listening');
      callStart.current = Date.now();
      turnStart.current = Date.now();
      startedQuiet.current = Date.now();
      appendTurn('ASSISTANT', translate('Hello, I am the AI desk assistant. How may I help you?'), 'TEXT_ONLY');
      if (mic) startRecognition();
      timer.current = setInterval(() => {
        const total = Date.now() - callStart.current;
        setElapsed(total);
        const sinceTurn = Date.now() - turnStart.current;
        const heard = interimRef.current.trim();
        if (heard.length > 0 && Date.now() - startedQuiet.current >= QUIET_MS && sinceTurn < SPEECH_LIMIT_MS) {
          turnStart.current = Date.now();
          runTurn(heard);
        }
        if (!heard && sinceTurn > NO_SPEECH_MS) {
          // Nothing heard: the turn is discarded, never saved as an empty request.
          turnStart.current = Date.now();
          startedQuiet.current = Date.now();
        }
        if (total > 5 * 60 * 1000) {
          setError('The call reached its five-minute limit. End it to save what we have.');
        }
      }, 500);
    } catch (err) {
      setError(
        err?.name === 'NotAllowedError'
          ? 'The microphone was blocked, so the call cannot start. Typing still works and changes nothing about your request.'
          : `The call could not start (${err.message}). Typing still works.`
      );
      setPhase('idle');
    }
  };

  // Opening the panel is the caller's explicit Call action, so the call starts immediately.
  const started = useRef(false);
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    start();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const end = async () => {
    if (!callId || phaseRef.current === 'ending' || phaseRef.current === 'ended') return;
    phaseRef.current = 'ending';
    setPhase('ending');
    setSendOutcome({ state: 'sending' });
    stopEverything();
    try {
      const recorder = window.__dfwCallRecorder;
      if (recorder && recorder.state !== 'inactive') {
        recorder.stop();
      }
      if (window.__dfwCallStream) {
        window.__dfwCallStream.getTracks().forEach((track) => track.stop());
      }
      if (typeof window !== 'undefined' && window.speechSynthesis) window.speechSynthesis.cancel();
      // A final partial turn is flushed before the archive closes, so no words are lost; any earlier
      // assistant reply still in flight settles first so the archive turn count stays exact.
      if (turnText.trim()) runTurn(turnText, { final: true });
      await pendingTurn.current?.catch(() => {});
      const closed = await api.endCall(callId, expectedTurns.current);
      setCoverage(closed.call.coverage);
      const recapped = await api.callRecap(callId);
      setRecap(recapped);
      setPhase('ended');
      phaseRef.current = 'ended';
      if (draftId) {
        await api.bindCallToDraft(callId, draftId).catch(() => {});
      }
      const endedAt = new Date().toISOString();
      const outcome = await onRecap?.(
        closed.call,
        recapped,
        {
          durationMs: Date.now() - callStart.current,
          startedAt: new Date(callStart.current).toISOString(),
          endedAt
        },
        callerWords.current.join(' ')
      );
      setSendOutcome(outcome || null);
    } catch (err) {
      setError(err.message);
      setPhase('ended');
      phaseRef.current = 'ended';
      setSendOutcome({ state: 'error', message: err.message });
    }
  };

  const toggleMute = () => {
    const next = !muted;
    setMuted(next);
    if (next && window.speechSynthesis) window.speechSynthesis.cancel();
  };

  const repeat = () => {
    const lastAssistant = [...turns].reverse().find((turn) => turn.speaker === 'ASSISTANT');
    if (lastAssistant) speak(lastAssistant.text);
  };

  if (phase === 'idle') return null;

  const ended = phase === 'ended';
  const liveText = interim.trim();
  const statusText = ended
    ? `${clockValue(elapsed)} · ${translate('You ended the call')}`
    : phase === 'ending'
      ? translate('Ending call…')
      : `${phase === 'speaking' ? translate('Assistant is replying…') : translate('Listening…')} · ${clockValue(elapsed)}`;

  return (
    <div className="call-screen" role="dialog" aria-modal="true" aria-label="AI voice call">
      <header className="wa-call-head">
        <Button
          type="button"
          variant="ghost"
          size="icon"
          className="h-9 w-9 rounded-full text-white hover:bg-white/10 hover:text-white"
          onClick={onClosed}
          aria-label={translate('Minimise call')}
        >
          <ChevronDown size={22} />
        </Button>
        <span className="wa-call-head-title">{translate('Hospital assistance')}</span>
        <span className="h-9 w-9" aria-hidden="true" />
      </header>

      <div className="wa-call-peer">
        <span className="wa-call-avatar" aria-hidden="true">
          <MessageCircle size={42} />
        </span>
        <h2 className="wa-call-name">{translate('Hospital desk')}</h2>
        <p className="wa-call-status" aria-live="polite">
          {!ended && phase !== 'ending' ? <span className="wa-call-dot animate-wa-pulse" aria-hidden="true" /> : null}
          <span>{statusText}</span>
        </p>
      </div>

      <div className="wa-call-stage" ref={stageRef}>
        {ended ? (
          <div className="wa-call-ended">
            <div className="wa-call-ended-head">
              <span className="wa-call-ended-icon" aria-hidden="true">
                <PhoneOff size={18} />
              </span>
              <div className="min-w-0">
                <h3 className="wa-call-ended-title">{translate('Call ended')}</h3>
                <p className="wa-call-ended-sub">
                  {translate('Duration')} {clockValue(elapsed)} · {translate('Ended by you')}
                </p>
              </div>
            </div>

            <div className="wa-call-archive">
              <span>Archive {coverage ? coverage.state : 'closing'}</span>
              <span className="mono">saved</span>
            </div>
            {coverage ? <p className="wa-call-ended-meta">{coverage.notice}</p> : null}
            {coverage ? (
              <p className="wa-call-ended-meta">
                {`${coverage.caller_segments} caller turn(s) · ${coverage.voice_segments} with original bytes · ${coverage.text_only_segments} text only`}
              </p>
            ) : null}

            {recap?.lines?.length ? (
              <details className="wa-call-ended-transcript">
                <summary>
                  {translate('Conversation transcript')} · {recap.lines.length} {translate('turns')}
                </summary>
                <ul>
                  {recap.lines.map((line) => (
                    <li key={line.sequence}>
                      <strong>{line.speaker === 'CALLER' ? 'Caller' : 'Assistant'}:</strong> {line.text}
                      {line.limited ? ' · limited' : ''}
                    </li>
                  ))}
                </ul>
              </details>
            ) : null}

            <CallOutcome outcome={sendOutcome} translate={translate} />

            {error ? <p className="wa-call-outcome is-warn">{error}</p> : null}

            <Button
              type="button"
              className="h-11 w-full rounded-full bg-[#00a884] text-[14px] font-semibold text-[#0b141a] shadow-none hover:bg-[#25d366] hover:text-[#0b141a]"
              onClick={onClosed}
            >
              {translate('Back to chat')}
            </Button>
          </div>
        ) : (
          <div className="wa-call-thread" aria-label="Call transcript">
            {turns.map((turn, index) => (
              <CallBubble key={index} speaker={turn.speaker} text={turn.text} at={turn.at} translate={translate} />
            ))}
            {liveText ? <CallBubble speaker="CALLER" text={liveText} live translate={translate} /> : null}
            {notice ? <p className="wa-call-notice">{notice}</p> : null}
            {error ? <p className="wa-call-error">{error}</p> : null}
          </div>
        )}
      </div>

      {!ended ? (
        <>
          <div className="wa-call-composer-wrap">
            <div className="wa-call-composer">
              <Input
                className="wa-call-input h-10 min-w-0 flex-1 rounded-full border-0 bg-transparent px-3 text-[14px] text-white shadow-none placeholder:text-white/50 focus-visible:border-0 focus-visible:ring-0 focus-visible:ring-offset-0"
                value={turnText}
                onChange={(event) => {
                  setTurnText(event.target.value);
                  startedQuiet.current = Date.now();
                }}
                onKeyDown={(event) => {
                  if (event.key === 'Enter' && turnText.trim() && phase !== 'ending') {
                    event.preventDefault();
                    runTurn(turnText);
                  }
                }}
                placeholder={translate('Speak, or type this turn')}
                aria-label="This turn"
                disabled={phase === 'ending'}
              />
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="h-10 w-10 shrink-0 rounded-full bg-[#00a884] text-[#0b141a] shadow-none hover:bg-[#25d366] hover:text-[#0b141a] disabled:bg-white/10 disabled:text-white/40"
                aria-label="Send turn"
                disabled={!turnText.trim() || phase === 'ending'}
                onClick={() => runTurn(turnText)}
              >
                <SendHorizontal size={18} />
              </Button>
            </div>
          </div>

          <footer className="wa-call-controls">
            <div className="wa-call-actions">
              <div className="wa-call-action">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className={`h-[52px] w-[52px] rounded-full shadow-none ${
                    muted
                      ? 'bg-white text-[#0b141a] hover:bg-white/90 hover:text-[#0b141a]'
                      : 'bg-white/[0.14] text-white hover:bg-white/25 hover:text-white'
                  }`}
                  onClick={toggleMute}
                  aria-label={muted ? 'Unmute assistant' : 'Mute assistant'}
                  aria-pressed={muted}
                >
                  {muted ? <VolumeX size={22} /> : <Volume2 size={22} />}
                </Button>
                <span>{muted ? translate('Unmute') : translate('Mute')}</span>
              </div>
              <div className="wa-call-action">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="h-[52px] w-[52px] rounded-full bg-white/[0.14] text-white shadow-none hover:bg-white/25 hover:text-white"
                  onClick={repeat}
                  aria-label="Repeat the last reply"
                >
                  <RotateCcw size={22} />
                </Button>
                <span>{translate('Repeat')}</span>
              </div>
              <div className="wa-call-action">
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  className="h-[52px] w-[52px] rounded-full bg-white/[0.14] text-white shadow-none hover:bg-white/25 hover:text-white"
                  onClick={onClosed}
                  aria-label={translate('Use text instead')}
                >
                  <MessageSquareText size={22} />
                </Button>
                <span>{translate('Chat')}</span>
              </div>
            </div>
            <div className="wa-call-hangup">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="call-end h-[68px] w-[68px] rounded-full p-0 shadow-[0_8px_24px_rgba(229,57,53,0.45)]"
                onClick={end}
                disabled={phase === 'ending'}
                aria-label={translate('End call')}
              >
                <PhoneOff size={26} />
              </Button>
              <span className="wa-call-hangup-label">{phase === 'ending' ? translate('Ending…') : translate('End call')}</span>
            </div>
          </footer>

          <details className="wa-call-details">
            <summary>{translate('Voice is recorded · Details')}</summary>
            <p>{capability || translate('The browser voice speaks locally.')}</p>
          </details>
        </>
      ) : null}
    </div>
  );
}

// One WhatsApp-style call bubble: white-grey for the desk, green for the caller, time and blue ticks below.
function CallBubble({ speaker, text, at, live, translate }) {
  const caller = speaker === 'CALLER';
  return (
    <div className={`wa-call-bubble ${caller ? 'wa-call-bubble-out' : 'wa-call-bubble-in'}${live ? ' is-live' : ''}`}>
      <span className="wa-call-bubble-text">{text}</span>
      <span className="wa-call-bubble-meta">
        {live ? translate('listening…') : clockTime(at)}
        {caller && !live ? <CheckCheck size={14} className="wa-call-ticks" aria-hidden="true" /> : null}
      </span>
    </div>
  );
}

// The result of sending the call's words to the desk, shown on the ended call screen.
function CallOutcome({ outcome, translate }) {
  if (!outcome) return null;
  switch (outcome.state) {
    case 'sending':
      return (
        <p className="wa-call-outcome is-busy" role="status">
          <Loader2 size={16} className="animate-spin" aria-hidden="true" />
          {translate('Sending your request…')}
        </p>
      );
    case 'saved':
      return (
        <div className="wa-call-outcome is-saved" role="status">
          <CheckCircle2 size={18} className="mt-0.5 shrink-0" aria-hidden="true" />
          <div className="min-w-0">
            <strong>
              {translate('Request sent')}
              {outcome.requestNumber ? ` · #${outcome.requestNumber}` : ''}
            </strong>
            <p>
              {outcome.more
                ? translate('More requests were created for the same visit.')
                : translate('The hospital desk has your request.')}
            </p>
          </div>
        </div>
      );
    case 'confirm':
      return <p className="wa-call-outcome">{outcome.message}</p>;
    case 'question':
      return <p className="wa-call-outcome">{outcome.message || translate('One more answer is needed in the chat.')}</p>;
    case 'no_action':
      return <p className="wa-call-outcome is-warn">{outcome.message}</p>;
    case 'empty':
      return (
        <p className="wa-call-outcome">
          {translate('No words were captured. Type your request in the chat and the desk will save it.')}
        </p>
      );
    case 'error':
      return <p className="wa-call-outcome is-warn">{outcome.message}</p>;
    default:
      return null;
  }
}

function clockValue(ms) {
  const total = Math.max(0, Math.round((ms || 0) / 1000));
  return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
}

function clockTime(value) {
  const date = value ? new Date(value) : new Date();
  return date.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
}
