import { useCallback, useEffect, useRef, useState } from 'react';
import { api, newIdempotencyKey } from '../lib/api.js';

// F3 record capture for the caller composer. It owns the microphone, the activity meter, the ten-second
// inactivity stop and the independent upload state, and it reports honest capability: this local build has
// no speech provider, so a recording can be submitted with the caller's own words and no invented transcript.
const IDLE_STOP_MS = 10000;
const ACTIVITY_THRESHOLD = 0.018;

export default function Recorder({ draftId, onAttached, onDraftNeeded, disabled }) {
  const [state, setState] = useState('idle'); // idle | recording | review | uploading | error
  const [elapsed, setElapsed] = useState(0);
  const [activity, setActivity] = useState(0);
  const [transcript, setTranscript] = useState('');
  const [recorded, setRecorded] = useState(null); // { bytes, mediaType, durationMs, url, mediaId }
  const [error, setError] = useState('');
  const [capability, setCapability] = useState('');

  const mediaRecorder = useRef(null);
  const stream = useRef(null);
  const chunks = useRef([]);
  const audioContext = useRef(null);
  const analyser = useRef(null);
  const raf = useRef(0);
  const lastActivity = useRef(Date.now());
  const startedAt = useRef(0);
  const timer = useRef(0);
  const recordedBytes = useRef(null);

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

  // The recording notice follows the configured policy; capability text is always explicit.
  useEffect(() => {
    let cancelled = false;
    api
      .callerPolicy()
      .then((policy) => {
        if (!cancelled) {
          setCapability(
            `${policy.notice} Speech-to-text is unavailable in this local build, so your own words are what reaches the desk.`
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
    setElapsed(0);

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

      // Browser recognition is opportunistic only: it fills the editable review text when the browser
      // supports it and is never presented as a server transcript.
      const Recognition = window.SpeechRecognition || window.webkitSpeechRecognition;
      if (Recognition) {
        const recognition = new Recognition();
        recognition.continuous = true;
        recognition.interimResults = true;
        recognition.onresult = (event) => {
          let text = '';
          for (let i = 0; i < event.results.length; i += 1) text += event.results[i][0].transcript;
          setTranscript(text.trim());
        };
        recognition.start();
        recorder.addEventListener('stop', () => recognition.stop(), { once: true });
      }
    } catch (err) {
      cleanup();
      setState('error');
      setError(
        err?.name === 'NotAllowedError'
          ? 'The microphone was blocked. Type the request instead — nothing about the request changes.'
          : 'The microphone could not be started. Type the request instead.'
      );
    }
  };

  const submit = async () => {
    if (!recorded) return;
    setState('uploading');
    setError('');
    try {
      const mediaKey = recorded.mediaId || newIdempotencyKey();
      const uploaded = await api.uploadRecording(recorded.bytes, recorded.mediaType, mediaKey, recorded.durationMs);
      const mediaId = uploaded.body.recording.media_id;
      setRecorded({ ...recorded, mediaId });

      let targetDraft = draftId;
      if (!targetDraft) {
        targetDraft = await onDraftNeeded(transcript || 'Recorded request');
      }
      const attached = await api.attachRecording(targetDraft, mediaId, transcript.trim());
      setState('idle');
      setElapsed(0);
      setActivity(0);
      onAttached(attached.draft, 'recording');
    } catch (err) {
      setState('error');
      // The capture is kept, so the retry uses the same media identity.
      setError(`${err.message} The recording is still here: retry the upload or type the request.`);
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
    if (recorded?.url) URL.revokeObjectURL(recorded.url);
    setRecorded(null);
    recordedBytes.current = null;
    setTranscript('');
    setState('idle');
    setError('');
    setElapsed(0);
  };

  return (
    <div className="recorder">
      {state === 'recording' ? (
        <>
          <div className="record-row">
            <span className="record-dot" aria-hidden="true" />
            <span className="mono">{(elapsed / 1000).toFixed(1)}s</span>
            <span className="activity" aria-hidden="true">
              <span style={{ width: `${Math.min(100, activity * 400)}%` }} />
            </span>
            <button className="button" type="button" onClick={stop}>
              Stop
            </button>
          </div>
          <p className="muted">
            Recording. It stops on Stop or after {IDLE_STOP_MS / 1000} seconds without speech activity. {capability}
          </p>
        </>
      ) : null}

      {state === 'review' && recorded ? (
        <>
          <audio className="media" controls src={recorded.url} />
          <label className="field">
            <span>Reviewed words (edit before sending)</span>
            <textarea
              rows={2}
              value={transcript}
              onChange={(event) => setTranscript(event.target.value)}
              placeholder="Type what you said, or what the desk should read"
            />
          </label>
          <div className="answer-row">
            <button className="button" type="button" onClick={submit}>
              Submit recording
            </button>
            <button className="button button-secondary" type="button" onClick={discard}>
              Discard
            </button>
            <button className="button button-secondary" type="button" onClick={start}>
              Record again
            </button>
          </div>
          <p className="muted">
            {(recorded.bytes.length / 1024).toFixed(0)} KB captured · {(recorded.durationMs / 1000).toFixed(1)}s ·
            saving keeps these bytes as the original, so the desk replay is your own audio.
          </p>
        </>
      ) : null}

      {state === 'uploading' ? <p className="muted">Uploading the original audio…</p> : null}

      {state === 'idle' ? (
        <div className="answer-row">
          <button className="button button-secondary" type="button" onClick={start} disabled={disabled}>
            Record a message
          </button>
          <span className="muted">Or type below. {capability}</span>
        </div>
      ) : null}

      {error ? <p className="error-text">{error}</p> : null}
    </div>
  );
}
