import { useCallback, useEffect, useState } from 'react';
import { api, fetchMediaBlob } from '../lib/api.js';

// Authorised audio player: the bytes are fetched with the session token and turned into an object URL, so
// no public media URL exists. Serving the bytes is not evidence that a human heard them.
export function AudioPlayer({ path, label, kind = 'caller' }) {
  const [url, setUrl] = useState('');
  const [playing, setPlaying] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    let created = '';
    fetchMediaBlob(path, kind)
      .then((objectUrl) => {
        if (cancelled) {
          URL.revokeObjectURL(objectUrl);
          return;
        }
        created = objectUrl;
        setUrl(objectUrl);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
      if (created) URL.revokeObjectURL(created);
    };
  }, [kind, path]);

  if (error) return <p className="error-text">{error}</p>;
  if (!url) return <p className="muted">Loading {label}…</p>;

  return (
    <div className="media-row">
      <button
        className="button button-secondary"
        type="button"
        onClick={(event) => {
          const audio = event.currentTarget.nextElementSibling;
          if (audio.paused) {
            audio.play();
            setPlaying(true);
          } else {
            audio.pause();
            setPlaying(false);
          }
        }}
      >
        {playing ? 'Pause' : 'Play'} {label}
      </button>
      <audio className="media" src={url} controls onPlay={() => setPlaying(true)} onPause={() => setPlaying(false)} />
    </div>
  );
}

// Authorised image preview for one reference photo.
export function PhotoImage({ path, label, kind = 'caller' }) {
  const [url, setUrl] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    let created = '';
    fetchMediaBlob(path, kind)
      .then((objectUrl) => {
        if (cancelled) {
          URL.revokeObjectURL(objectUrl);
          return;
        }
        created = objectUrl;
        setUrl(objectUrl);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
      if (created) URL.revokeObjectURL(created);
    };
  }, [kind, path]);

  if (error) return <p className="error-text">{error}</p>;
  if (!url) return <p className="muted">Loading {label}…</p>;
  return <img className="photo-preview" src={url} alt={label} />;
}

// U16: the desk media review for one request.
export function DeskMediaPanel({ reference, hideHeading = false }) {
  const [data, setData] = useState(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setBusy(true);
    try {
      const result = await api.staffMedia(reference);
      setData(result);
      setError('');
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }, [reference]);

  useEffect(() => {
    load();
  }, [load]);

  if (error) return <p className="error-text">{error}</p>;
  if (!data) return <p className="muted">Loading media…</p>;

  const recordings = data.recordings || [];
  const photos = data.photos || [];

  return (
    <div className="task-card">
      {hideHeading ? null : <h3>Media and context</h3>}
      {recordings.length === 0 && photos.length === 0 ? (
        <p className="muted">This request has no recording or photo.</p>
      ) : null}

      {recordings.map((recording) => (
        <div key={recording.media_id} className="media-block">
          <p className="muted">
            Caller original · {(recording.byte_length / 1024).toFixed(0)} KB · {(recording.duration_ms / 1000).toFixed(1)}s ·{' '}
            {recording.status}
            {recording.legal_hold ? ' · under legal hold' : ''}
            {recording.has_bytes ? '' : ' · the stored object is gone'}
          </p>
          {recording.has_bytes ? (
            <AudioPlayer path={`/api/v1/tickets/${reference}/voice-media/${recording.media_id}`} label="original" kind="staff" />
          ) : null}
          <p className="muted">
            Reviewed words: {recording.original_transcript || '(none — speech-to-text is unavailable in this build)'}
          </p>
        </div>
      ))}

      {photos.map((photo) => (
        <div key={photo.photo_id} className="media-block">
          <p className="muted">
            {photo.file_name} · {photo.width}×{photo.height} · {(photo.byte_length / 1024).toFixed(0)} KB
            {photo.caption ? ` · “${photo.caption}”` : ''}
          </p>
          <PhotoImage path={`/api/v1/tickets/${reference}/photos/${photo.photo_id}`} label={photo.file_name} kind="staff" />
        </div>
      ))}

      <p className="muted">
        {data.notice} Photos are for human reference only: they never enter extraction.
      </p>
      <button className="button button-secondary" type="button" onClick={load} disabled={busy}>
        Refresh media
      </button>
    </div>
  );
}

// U16 (Call): the desk reviews both-speaker archives with their honest coverage label.
export function CallArchivePanel({ reference, hideHeading = false }) {
  const [archives, setArchives] = useState(null);
  const [error, setError] = useState('');

  useEffect(() => {
    let cancelled = false;
    api
      .staffCallArchives(reference)
      .then((result) => {
        if (!cancelled) setArchives(result.archives || []);
      })
      .catch((err) => {
        if (!cancelled) setError(err.message);
      });
    return () => {
      cancelled = true;
    };
  }, [reference]);

  if (error) return <p className="error-text">{error}</p>;
  if (!archives) return null;
  if (archives.length === 0) {
    return (
      <div className="task-card">
        {hideHeading ? null : <h3>Call archives</h3>}
        <p className="muted">This request did not come from a browser call.</p>
      </div>
    );
  }

  return (
    <div className="task-card">
      {hideHeading ? null : <h3>Call archives</h3>}
      {archives.map((archive) => (
        <div key={archive.call_id} className="media-block">
          <p className="muted">
            {new Date(archive.started_at).toLocaleString()} � {archive.audio_mode} � {archive.status} � coverage{' '}
            <strong>{archive.coverage.state}</strong>
            {archive.coverage.limited ? ' (limited)' : ''}
          </p>
          <p className="muted">{archive.coverage.notice}</p>
          <ul className="timeline">
            {(archive.segments || []).map((segment) => (
              <li key={segment.segment_id}>
                <strong>{segment.speaker === 'CALLER' ? 'Caller' : 'Assistant'}:</strong> {segment.text}
                <span className="muted">
                  {' '}
                  � {segment.status}
                  {segment.has_bytes ? ` � ${(segment.duration_ms / 1000).toFixed(1)}s original` : ' � no stored audio'}
                  {segment.playback_state !== 'NOT_REPORTED' ? ` � playback ${segment.playback_state}` : ''}
                </span>
                {segment.has_bytes ? (
                  <AudioPlayer
                    path={`/api/v1/tickets/${reference}/call-archives/${archive.call_id}/${segment.segment_id}`}
                    label={`${segment.speaker.toLowerCase()} original`}
                    kind="staff"
                  />
                ) : null}
              </li>
            ))}
          </ul>
        </div>
      ))}
    </div>
  );
}

export default DeskMediaPanel;
