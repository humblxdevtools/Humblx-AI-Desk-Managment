import { useCallback, useEffect, useRef, useState } from 'react';
import { MessageCircle, Phone, Volume2 } from 'lucide-react';
import { api, fetchMediaBlob, newIdempotencyKey } from '../lib/api.js';

// The controller rules mirrored from the backend (internal/call): two seconds of quiet after recognised
// speech ends a turn, an early recognition end resumes the same turn, ten seconds with no speech discards
// it, and a turn may not exceed thirty seconds.
const QUIET_MS = 2000;
const SPEECH_LIMIT_MS = 30000;
const NO_SPEECH_MS = 10000;

// U07: the in-page Call panel. It reports capability honestly: with a configured speech provider the assistant
// reply is synthesised server-side (Sarvam Bulbul v4 Flash) in the caller's language and saved as that turn's
// original audio; without one the assistant side is the text that was shown and spoken locally, and the
// archive labels it TEXT_ONLY. The assistant lines use the approved caller copy, so Hindi, Tamil and Malayalam
// callers hear and read the same approved wording as their interface.
export default function CallPanel({ draftId, receptionMode, onRecap, onClosed, t, languageCode, onInput }) {
  const [phase, setPhase] = useState('idle');
  const [callId, setCallId] = useState('');
  const [turnText, setTurnText] = useState('');
  const [interim, setInterim] = useState('');
  const [turns, setTurns] = useState([]);
  const [coverage, setCoverage] = useState(null);
  const [recap, setRecap] = useState(null);
  const [muted, setMuted] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [error, setError] = useState('');
  const [capability, setCapability] = useState('');
  const [expectedTurns, setExpectedTurns] = useState(0);

  const recognition = useRef(null);
  const startedQuiet = useRef(0);
  const turnStart = useRef(0);
  const chunks = useRef([]);
  const turnBytes = useRef(null);
  const callStart = useRef(0);
  const timer = useRef(0);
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

  const appendTurn = useCallback((speaker, text, status = 'TEXT_ONLY') => {
    setTurns((items) => [...items, { speaker, text, status }]);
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
    async (text) => {
      if (!callId || !text.trim()) return;
      const words = text.trim();
      setTurnText('');
      setInterim('');
      appendTurn('CALLER', words, turnBytes.current ? 'AVAILABLE' : 'TEXT_ONLY');
      setPhase('speaking');
      try {
        const turnId = newIdempotencyKey();
        const bytes = turnBytes.current;
        setExpectedTurns((count) => count + 1);
        if (bytes && bytes.length > 0) {
          await api.callerTurn(callId, turnId, bytes, 'audio/wav', words, Math.max(1, Date.now() - turnStart.current), 0);
        } else {
          await api.callerTurn(callId, turnId, new Uint8Array(0), '', words, 0, 0);
        }
        // The assistant reply is approved caller copy in the caller's language and is synthesised server-side
        // in that language when a provider is configured; otherwise it stays text and is spoken locally.
        onInputRef.current?.(words);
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
        if (phase !== 'ending') setPhase('listening');
      }
    },
    [appendTurn, callId, phase, playAssistantAudio, translate]
  );

  const startRecognition = useCallback(() => {
    const Recognition = window.SpeechRecognition || window.webkitSpeechRecognition;
    if (!Recognition) {
      setInterim('Browser recognition is unavailable: type each turn and it is archived the same way.');
      return;
    }
    const engine = new Recognition();
    engine.continuous = true;
    engine.interimResults = true;
    engine.onresult = (event) => {
      let text = '';
      let isFinal = false;
      for (let i = 0; i < event.results.length; i += 1) {
        text += event.results[i][0].transcript;
        if (event.results[i].isFinal) isFinal = true;
      }
      setTurnText(text.trim());
      setInterim(text.trim());
      startedQuiet.current = Date.now();
      if (isFinal) {
        // A pause after recognised speech ends the turn; the controller waits two seconds of quiet.
        window.setTimeout(() => {
          const quietFor = Date.now() - startedQuiet.current;
          const heardFor = Date.now() - turnStart.current;
          if (quietFor >= QUIET_MS && (isFinal || text.trim()) && heardFor < SPEECH_LIMIT_MS) {
            finishTurn(text);
          }
        }, QUIET_MS + 50);
      }
    };
    engine.onend = () => {
      // An early end resumes the same turn: the words already heard stay in the composer.
      const heardFor = Date.now() - turnStart.current;
      if (phase === 'listening' && heardFor > 0) {
        setInterim((current) => current || 'Recognition paused; the same turn continues.');
      }
    };
    engine.onerror = () => {
      setInterim('Recognition stopped; type the turn and it is archived the same way.');
    };
    try {
      engine.start();
      recognition.current = engine;
    } catch {
      setInterim('Recognition could not start; type the turn instead.');
    }
  }, [finishTurn, phase]);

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
        setError(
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
        if (interim.trim().length > 0 && Date.now() - startedQuiet.current >= QUIET_MS && sinceTurn < SPEECH_LIMIT_MS) {
          finishTurn(interim);
          turnStart.current = Date.now();
        }
        if (!interim.trim() && sinceTurn > NO_SPEECH_MS) {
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

  const cancelTurn = () => {
    setTurnText('');
    setInterim('');
    turnBytes.current = null;
    chunks.current = [];
    turnStart.current = Date.now();
    setPhase('listening');
  };

  // Opening the panel is the caller's explicit Call action, so the call starts immediately.
  const started = useRef(false);
  useEffect(() => {
    if (started.current) return;
    started.current = true;
    start();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  void cancelTurn;

  const end = async () => {
    if (!callId) return;
    setPhase('ending');
    stopEverything();
    try {
      const recorder = window.__dfwCallRecorder;
      if (recorder && recorder.state !== 'inactive') {
        recorder.stop();
      }
      if (window.__dfwCallStream) {
        window.__dfwCallStream.getTracks().forEach((track) => track.stop());
      }
      // A final partial turn is flushed before the archive closes, so no words are lost.
      if (turnText.trim()) await finishTurn(turnText);
      const closed = await api.endCall(callId, expectedTurns);
      setCoverage(closed.call.coverage);
      const recapped = await api.callRecap(callId);
      setRecap(recapped);
      setPhase('ended');
      if (draftId) {
        await api.bindCallToDraft(callId, draftId);
      }
      const endedAt = new Date().toISOString();
      onRecap?.(closed.call, recapped, {
        durationMs: Date.now() - callStart.current,
        startedAt: new Date(callStart.current).toISOString(),
        endedAt
      });
    } catch (err) {
      setError(err.message);
      setPhase('ended');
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

  const wave = [
    8, 14, 6, 18, 10, 22, 12, 16, 8, 20, 14, 10, 18, 8, 16, 12
  ];

  return (
    <div className="call-screen" role="dialog" aria-modal="true" aria-label="AI voice call">
      <p className="call-eyebrow">{translate('Hospital assistance · AI voice call')}</p>

      <span className="call-avatar" aria-hidden="true">
        <MessageCircle size={46} />
      </span>

      <h2 className="call-title">{translate('Hospital desk')}</h2>
      <p className="call-lede">{translate('Speak naturally. We’re here to help.')}</p>

      {phase === 'ended' ? (
        <p className="call-state">{translate('Call ended')}</p>
      ) : (
        <p className="call-state">{translate('Listening to you')}</p>
      )}

      <div className="call-meter">
        <span className="mono">{(elapsed / 1000).toFixed(1)}s</span>
        <span className="call-wave" aria-hidden="true">
          {wave.map((height, index) => (
            <span key={index} style={{ height: `${phase === 'ended' ? 2 : height}px` }} />
          ))}
        </span>
      </div>

      <div className="call-transcript">
        {interim || turnText || capability || translate('Hello, I am the AI desk assistant. How may I help you?')}
      </div>

      {phase !== 'ended' ? (
        <>
          <div className="call-controls">
            <button className="call-pill call-pill-icon" type="button" onClick={repeat} aria-label="Repeat the last reply">
              <Volume2 size={18} />
            </button>
            <button className="call-pill" type="button" onClick={toggleMute}>
              <Volume2 size={18} />
              {muted ? translate('Unmute assistant') : translate('Mute assistant')}
            </button>
            <button className="call-pill" type="button" onClick={onClosed}>
              {translate('Use text instead')}
            </button>
          </div>

          <div className="call-answer">
            <input
              value={turnText}
              onChange={(event) => {
                setTurnText(event.target.value);
                startedQuiet.current = Date.now();
              }}
              placeholder="Speak, or type this turn"
              aria-label="This turn"
            />
            <button className="call-pill" type="button" disabled={!turnText.trim()} onClick={() => finishTurn(turnText)}>
              Send turn
            </button>
          </div>

          <button className="call-end" type="button" onClick={end} disabled={phase === 'ending'}>
            <Phone size={22} />
            {translate('End call')}
          </button>
        </>
      ) : null}

      <div className="call-summary">
        <div className="section-head">
          <span>
            Archive {coverage ? coverage.state : 'closing'}
          </span>
          <span className="mono">{phase === 'ending' ? 'saving…' : 'saved'}</span>
        </div>
        {coverage ? (
          <p className="m-0 mt-2 opacity-90">{coverage.notice}</p>
        ) : null}
        <p className="m-0 mt-2 opacity-90">
          {coverage ? `${coverage.caller_segments} caller turn(s) · ${coverage.voice_segments} with original bytes · ${coverage.text_only_segments} text only` : 'Finishing the archive.'}
        </p>
        {recap ? (
          <ul className="timeline mt-3">
            {recap.lines.map((line) => (
              <li key={line.sequence}>
                <strong>{line.speaker === 'CALLER' ? 'Caller' : 'Assistant'}:</strong> {line.text}
                {line.limited ? <span className="opacity-70"> · limited</span> : null}
              </li>
            ))}
          </ul>
        ) : null}
        <p className="m-0 mt-3 opacity-90">
          {receptionMode
            ? 'Confirm the current recap in the chat to save this reception request; End call alone does not submit it.'
            : 'End call finished the final turn and the audio, so this request is ready to save.'}
        </p>
        {error ? <p className="m-0 mt-2 text-[#ffd7d7]">{error}</p> : null}
        <button className="call-pill mt-4" type="button" onClick={onClosed}>
          {translate('Back to chat')}
        </button>
      </div>

      <p className="call-detail">
        {phase === 'ended' ? 'Voice archive closed · ' : ''}Voice is recorded · Details
      </p>
    </div>
  );
}
