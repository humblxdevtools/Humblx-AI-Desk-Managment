import { useEffect, useState } from 'react';
import { Camera, Image } from 'lucide-react';
import { Modal } from './ui/Modal.jsx';
import { Button } from './ui/index.js';

/* Caller photo flow from 06-caller/demo-only/popups. Camera uses getUserMedia only after the caller chooses
 * Camera, and a denied/unavailable device falls back to the file picker instead of inventing a synthetic image.
 */
export default function PhotoDialog({ onClose, onSelect, fileInputId = 'caller-photo-file' }) {
  const [camera, setCamera] = useState(false);
  const [stream, setStream] = useState(null);
  const [cameraError, setCameraError] = useState('');
  const [video, setVideo] = useState(null);

  useEffect(() => () => stream?.getTracks().forEach((track) => track.stop()), [stream]);
  useEffect(() => {
    if (video && stream) video.srcObject = stream;
  }, [stream, video]);

  const startCamera = async () => {
    setCameraError('');
    setCamera(true);
    try {
      const media = await navigator.mediaDevices.getUserMedia({ video: { facingMode: 'environment' } });
      setStream(media);
    } catch (error) {
      setCameraError(error?.name === 'NotAllowedError' ? 'Camera access was blocked. Choose Photos to attach an image instead.' : 'No camera is available. Choose Photos to attach an image instead.');
    }
  };

  const capture = () => {
    if (!video || !stream) return;
    const canvas = document.createElement('canvas');
    canvas.width = video.videoWidth || 1280;
    canvas.height = video.videoHeight || 720;
    canvas.getContext('2d').drawImage(video, 0, 0);
    canvas.toBlob((blob) => {
      if (blob) {
        onSelect(new File([blob], 'camera-photo.jpg', { type: 'image/jpeg' }));
        onClose();
      }
    }, 'image/jpeg', 0.9);
  };

  return (
    <Modal title={camera ? 'Take a photo' : 'Attach a photo'} description="Take a photo or choose one, then add a description before sending." onClose={onClose} className="photo-modal">
      <div className="modal-body">
        {!camera ? (
          <div className="photo-choice">
            <Button type="button" onClick={startCamera}><Camera size={19} />Camera</Button>
            <label className="button button-secondary" htmlFor={fileInputId}><Image size={19} />Photos</label>
            <input id={fileInputId} className="sr-only" type="file" accept="image/jpeg,image/png" onChange={(event) => {
              const file = event.target.files?.[0];
              if (file) { onSelect(file); onClose(); }
            }} />
          </div>
        ) : (
          <>
            <div className="camera-preview">
              {stream ? <video ref={setVideo} autoPlay playsInline muted aria-label="Camera preview" /> : <span>{cameraError || 'Opening the camera…'}</span>}
            </div>
            <div className="toolbar-row">
              <Button type="button" disabled={!stream} onClick={capture}><Camera size={17} />Take photo</Button>
              <Button variant="secondary" type="button" onClick={() => { stream?.getTracks().forEach((track) => track.stop()); setStream(null); setCamera(false); }}>Choose a photo instead</Button>
            </div>
          </>
        )}
        <p className="muted m-0">JPG or PNG · up to 4 photos · 8 MB each. The image is for the person helping you, not for AI extraction.</p>
      </div>
    </Modal>
  );
}
