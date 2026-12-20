import { useCallback, useEffect, useRef, useState } from 'react';
import { Mic, Pause, Play, RotateCcw, Square, Trash2, X } from 'lucide-react';
import { api, newIdempotencyKey } from '../lib/api.js';

// F3 record capture for the caller composer. It owns the microphone, the activity meter, the ten-second
// inactivity stop and the independent upload state. When a capture reaches review it asks the server to
// transcribe it (Sarvam Saaras v4 when configured); without a provider the caller's own words are what reach
// the desk and no transcript is invented.
const IDLE_STOP_MS = 10000;
const ACTIVITY_THRESHOLD = 0.018;
const WAVE_BARS = [7, 12, 20, 11, 23, 9, 16, 22, 12, 18, 8, 24, 14, 10];

export default function Recorder({ apiRef, draftId, onAttached, onDraftNeeded, onPendingChange, onTranscript, onLanguage, disabled }) {
  const [state, setState] = useState('idle'); // idle | recording | review | uploading | error
  const [elapsed, setElapsed] = useState(0);
  const [activity, setActivity] = useState(0);
  const [transcript, setTranscript] = useState('');
  const [recorded, setRecorded] = useState(null); // { bytes, mediaType, durationMs, url, mediaId }
  const [playing, setPlaying] = useState(false);
  const [position, setPosition] = useState(0);
  const [error, setError] = useState('');
  const [capability, setCapability] = useState('');
  const [transcribing, setTranscribing] = useState(false);
  const [transcriptSource, setTranscriptSource] = useState('');

  const mediaRecorder = useRef(null);
  const stream = useRef(null);
  const chunks = useRef([]);
  const audioContext = useRef(null);
  const analyser = useRef(null);
  const raf = useRef(0);
  const lastActivity = useRef(Date.now());
  const startedAt = useRef(0);
  const transcribeRequested = useRef(false);
  const timer = useRef(0);
  const recordedBytes = useRef(null);
  const audioEl = useRef(null);

  const cleanup = useCallback(() => {
    cancelAnimationFrame(raf.current);
    clearInterval(timer.current);
    if (mediaRecorder.current && mediaRecorder.current.state !== 'inactive') {
      mediaRecorder.current.stop();
    }
    mediaRecorder.current = null;
    if (analyser.current) {
      try {
        analyser.current.disconnect();
      } catch {
        /* already detached */
      }
      analyser.current = null;
    }
    if (audioContext.current) {
      audioContext.current.close().catch(() => {});
      audioContext.current = null;
    }
    if (stream.current) {
      stream.current.getTracks().forEach((track) => track.stop());
      stream.current = null;
    }
  }, []);

  useEffect(() => cleanup, [cleanup]);

  // The recording notice follows the configured policy; capability text reflects the provider the server reports.
  useEffect(() => {
    let cancelled = false;
    api
      .callerPolicy()
      .then((policy) => {
        if (!cancelled) {
          setCapability(
            policy?.speech_available
              ? `${policy.notice} Recordings are transcribed by ${policy.speech_provider === 'sarvam' ? `Sarvam ${policy.speech_stt_model || 'Saaras'}` : 'the configured speech provider'}; you can edit the words before sending.`
              : `${policy.notice} Speech-to-text is unavailable in this local build, so your own words are what reaches the desk.`
          );
        }
      })
      .catch(() => {
        if (!cancelled) setCapability('Recordings are stored on this machine only. No speech provider is configured.');
      });
    return () => {
      cancelled = true;
    };
  }, []);

  const stop = useCallback(() => {
    if (mediaRecorder.current && mediaRecorder.current.state !== 'inactive') {
      mediaRecorder.current.stop();
    }
    // A recorder that never emits its stop event (a silent or fake device) must not leave the caller
    // stuck in "recording": after two seconds the capture is reviewed as it stands, or reported empty.
    window.setTimeout(() => {
      setState((current) => {
        if (current !== 'recording') return current;
        const blob = new Blob(chunks.current, { type: 'audio/webm' });
        if (blob.size === 0) {
          setError('The capture produced no audio. You can record again or type the request instead.');
          return 'error';
        }
        blob.arrayBuffer().then((buffer) => {
          recordedBytes.current = new Uint8Array(buffer);
          setRecorded({
            bytes: recordedBytes.current,
            mediaType: blob.type || 'audio/webm',
            durationMs: Math.max(1, Date.now() - startedAt.current),
            url: URL.createObjectURL(blob),
            mediaId: null
          });
          setState('review');
        });
        return 'review';
      });
      cancelAnimationFrame(raf.current);
      clearInterval(timer.current);
    }, 2000);
  }, []);

  const start = async () => {
    setError('');
    setState('recording');
    chunks.current = [];
    lastActivity.current = Date.now();
    startedAt.current = Date.now();
    transcribeRequested.current = false;
    setTranscribing(false);
    setTranscriptSource('');
    setElapsed(0);
    setPosition(0);
    setActivity(0);

    try {
      const mic = await navigator.mediaDevices.getUserMedia({ audio: true });
      stream.current = mic;
      const recorder = new MediaRecorder(mic);
      mediaRecorder.current = recorder;
      recorder.ondataavailable = (event) => {
        if (event.data && event.data.size > 0) chunks.current.push(event.data);
      };
      recorder.onstop = async () => {
        const blob = new Blob(chunks.current, { type: recorder.mimeType || 'audio/webm' });
        cancelAnimationFrame(raf.current);
        clearInterval(timer.current);
        if (stream.current) {
          stream.current.getTracks().forEach((track) => track.stop());
        }
        if (blob.size === 0) {
          cleanup();
          setState('error');
          setError('The capture produced no audio. You can record again or type the request instead.');
          return;
        }
        const buffer = await blob.arrayBuffer();
        recordedBytes.current = new Uint8Array(buffer);
        setRecorded({
          bytes: recordedBytes.current,
          mediaType: blob.type.split(';')[0] || 'audio/webm',
          durationMs: Math.max(1, Date.now() - startedAt.current),
          url: URL.createObjectURL(blob),
          mediaId: null
        });
        setState('review');
      };
      recorder.start();

      // Activity meter: sound above the threshold resets the inactivity timer, so a silent recording still
      // stops after ten seconds while audible speech is never cut off.
      const context = new (window.AudioContext || window.webkitAudioContext)();
      audioContext.current = context;
      const source = context.createMediaStreamSource(mic);
      const node = context.createAnalyser();
      node.fftSize = 1024;
      source.connect(node);
      analyser.current = node;
      const samples = new Uint8Array(node.fftSize);

      const tick = () => {
        if (!analyser.current) return;
        analyser.current.getByteTimeDomainData(samples);
        let sum = 0;
        for (let i = 0; i < samples.length; i += 1) {
          const value = (samples[i] - 128) / 128;
          sum += value * value;
        }
        const rms = Math.sqrt(sum / samples.length);
        setActivity(Number(rms.toFixed(3)));
        if (rms > ACTIVITY_THRESHOLD) lastActivity.current = Date.now();
        if (Date.now() - lastActivity.current > IDLE_STOP_MS) {
          stop();
          return;
        }
        raf.current = requestAnimationFrame(tick);
      };
      raf.current = requestAnimationFrame(tick);
      timer.current = setInterval(() => setElapsed(Date.now() - startedAt.current), 250);

      // Browser recognition is opportunistic only: it fills the composer text when the browser
      // supports it and is never presented as a server transcript.
      const Recognition = window.SpeechRecognition || window.webkitSpeechRecognition;
      if (Recognition) {
        const recognition = new Recognition();
        recognition.continuous = true;
        recognition.interimResults = true;
        recognition.onresult = (event) => {
          let words = '';
          for (let i = 0; i < event.results.length; i += 1) words += event.results[i][0].transcript;
          setTranscript(words.trim());
        };
        recognition.start();
        recorder.addEventListener('stop', () => recognition.stop(), { once: true });
      }
    } catch (err) {
      cleanup();
      setState('error');
      setError(
        err?.name === 'NotAllowedError'
          ? 'The microphone was blocked. Type the request instead - nothing about the request changes.'
          : 'The microphone could not be started. Type the request instead.'
      );
    }
  };

  // The parent's send button submits a recording waiting in the review card. The optional words are what
  // the caller edited in the composer; without them the browser's recognised words are used.
  const submit = async (overrideTranscript) => {
    if (!recorded) return null;
    setState('uploading');
    setError('');
    try {
      const mediaKey = recorded.mediaId || newIdempotencyKey();
      const uploaded = await api.uploadRecording(recorded.bytes, recorded.mediaType, mediaKey, recorded.durationMs);
      const mediaId = uploaded.body.recording.media_id;
      setRecorded((current) => (current ? { ...current, mediaId } : current));

      const words = (overrideTranscript !== undefined ? overrideTranscript : transcript).trim();
      let targetDraft = draftId;
      if (!targetDraft) {
        targetDraft = await onDraftNeeded(words || 'Recorded request');
      }
      const attached = await api.attachRecording(targetDraft, mediaId, words);
      if (recorded.url) URL.revokeObjectURL(recorded.url);
      setRecorded(null);
      setTranscript('');
      transcribeRequested.current = false;
      setTranscribing(false);
      setTranscriptSource('');
      setState('idle');
      setElapsed(0);
      setActivity(0);
      setPosition(0);
      onAttached?.(attached.draft, 'recording');
      return attached.draft;
    } catch (err) {
      setState('error');
      // The capture is kept, so the retry uses the same media identity.
      setError(`${err.message} The recording is still here: retry or delete it.`);
      return null;
    }
  };

  const discard = async () => {
    if (recorded?.mediaId) {
      try {
        await api.discardRecording(recorded.mediaId);
      } catch {
        /* discarding is best effort; the policy still governs the stored object */
      }
    }
    if (audioEl.current) {
      audioEl.current.pause();
      audioEl.current = null;
    }
    if (recorded?.url) URL.revokeObjectURL(recorded.url);
    setRecorded(null);
    recordedBytes.current = null;
    setTranscript('');
    transcribeRequested.current = false;
    setTranscribing(false);
    setTranscriptSource('');
    setPlaying(false);
    setPosition(0);
    setState('idle');
    setError('');
    setElapsed(0);
  };

  const cancelRecording = () => {
    cleanup();
    chunks.current = [];
    setElapsed(0);
    setActivity(0);
    setTranscript('');
    setState('idle');
  };

  // Let the parent's composer know a recording is waiting, and expose the submit/discard controls.
  useEffect(() => {
    const pending = state === 'review' && Boolean(recorded);
    onPendingChange?.(pending);
    if (apiRef) {
      apiRef.current = pending ? { pending: true, submit, discard } : null;
    }
    return () => {
      if (apiRef && pending) apiRef.current = null;
    };
  }, [state, recorded, apiRef, onPendingChange, submit]);

  // Words recognised while recording go straight into the composer input, as the reference review does.
  const transcriptSent = useRef(false);
  const onTranscriptRef = useRef(onTranscript);
  const onLanguageRef = useRef(onLanguage);
  useEffect(() => {
    onTranscriptRef.current = onTranscript;
    onLanguageRef.current = onLanguage;
  });
  useEffect(() => {
    if (state === 'review' && transcript && !transcriptSent.current) {
      transcriptSent.current = true;
      onTranscriptRef.current?.(transcript);
    }
    if (state === 'idle') transcriptSent.current = false;
  }, [state, transcript]);

  // Server transcription: when a capture lands in review, ask the backend (Sarvam Saaras v4 when a key is
  // configured). A 200 replaces the browser's words with the provider transcript; a 503 keeps the honest
  // "type the words yourself" path. Nothing is invented when the provider fails. The request is guarded so
  // a parent re-render with a fresh callback identity cannot cancel or repeat it.
  useEffect(() => {
    if (state !== 'review' || !recorded || transcribeRequested.current) return undefined;
    transcribeRequested.current = true;
    let active = true;
    setTranscribing(true);
    api
      .transcribeRecording(recorded.bytes, recorded.mediaType)
      .then(({ ok, status, body }) => {
        if (!active) return;
        if (ok && body?.transcript) {
          transcriptSent.current = false;
          setTranscript(body.transcript);
          onLanguageRef.current?.(body.language_code || '');
          setTranscriptSource(
            body.provider === 'sarvam'
              ? `Sarvam ${body.model}${body.language_code ? ` · ${body.language_code}` : ''}`
              : 'Configured speech provider'
          );
        } else if (status === 503) {
          setTranscriptSource('');
          setCapability('Speech-to-text is unavailable in this build, so your own words are what reaches the desk.');
        } else if (body?.message) {
          setTranscriptSource('');
          setCapability(`Transcription was not produced: ${body.message}`);
        }
      })
      .catch(() => {
        /* a failed transcription never blocks the caller: the recording and the typed words still work */
      })
      .finally(() => {
        if (active) setTranscribing(false);
      });
    return () => {
      active = false;
    };
  }, [state, recorded]);

  const togglePlay = () => {
    if (!recorded?.url) return;
    if (playing) {
      audioEl.current?.pause();
      setPlaying(false);
      return;
    }
    if (!audioEl.current) {
      const audio = new Audio(recorded.url);
      audio.onended = () => {
        setPlaying(false);
        setPosition(0);
      };
      audio.ontimeupdate = () => {
        const total = (audio.duration || recorded.durationMs / 1000 || 1) * 1000;
        setPosition(Math.min(100, (audio.currentTime * 1000 / total) * 100));
      };
      audioEl.current = audio;
    }
    audioEl.current.currentTime = 0;
    audioEl.current.play().then(() => setPlaying(true)).catch(() => setPlaying(false));
  };

  const replay = () => {
    if (!audioEl.current) {
      togglePlay();
      return;
    }
    audioEl.current.currentTime = 0;
    audioEl.current.play().then(() => setPlaying(true)).catch(() => setPlaying(false));
  };

  const clock = (ms) => {
    const total = Math.max(0, Math.round(ms / 1000));
    return `${Math.floor(total / 60)}:${String(total % 60).padStart(2, '0')}`;
  };

  const bars = WAVE_BARS.map((base) => Math.max(3, Math.min(base, 4 + Math.round(activity * 900))));

  return (
    <div className="recorder-wrap">
      {state === 'recording' ? (
        <>
          <div className="record-card" role="status">
            <span className="record-mic" aria-hidden="true">
              <Mic size={20} />
            </span>
            <div className="record-body">
              <span className="record-title">Recording your message</span>
              <span className="record-meter">
                <span>{clock(elapsed)}</span>
                <span className="record-wave" aria-hidden="true">
                  {bars.map((height, index) => (
                    <span key={index} style={{ height: `${height}px` }} />
                  ))}
                </span>
              </span>
            </div>
            <button className="record-stop" type="button" onClick={stop}>
              <Square size={11} fill="currentColor" />
              Stop
            </button>
            <button className="record-close" type="button" aria-label="Cancel recording" onClick={cancelRecording}>
              <X size={16} />
            </button>
          </div>
          <p className="record-caption">Live captions are unavailable. Keep recording; speech review runs when you stop.</p>
        </>
      ) : null}

      {state === 'review' && recorded ? (
        <div className="record-card" role="status">
          <button className="record-play" type="button" onClick={togglePlay} aria-label={playing ? 'Pause recording' : 'Play recording'}>
            {playing ? <Pause size={18} /> : <Play size={18} />}
          </button>
          <div className="record-body">
            <span className="record-title">Your voice message</span>
            <span className="record-progress" aria-hidden="true">
              <span style={{ width: `${position}%` }} />
            </span>
            <span className="record-meta">
              <span>
                {clock((recorded.durationMs * position) / 100)} / {clock(recorded.durationMs)}
              </span>
              <span>{transcribing ? 'Transcribing…' : transcriptSource || 'Audio saved'}</span>
            </span>
          </div>
          <button className="record-icon" type="button" aria-label="Replay recording" onClick={replay}>
            <RotateCcw size={16} />
          </button>
          <button
            className="record-icon record-icon-danger"
            type="button"
            aria-label="Delete recording"
            onClick={discard}
          >
            <Trash2 size={16} />
          </button>
        </div>
      ) : null}

      {state === 'uploading' ? <p className="record-caption">Uploading the original audio…</p> : null}

      {state === 'idle' ? (
        <button
          className="composer-mic"
          type="button"
          onClick={start}
          disabled={disabled}
          aria-label="Record a voice message"
          title={capability || 'Record a voice message'}
        >
          <Mic size={19} />
        </button>
      ) : null}

      {error ? <p className="caller-error">{error}</p> : null}
    </div>
  );
}
