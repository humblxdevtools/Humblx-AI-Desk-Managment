import { useEffect, useState } from 'react';
import { Volume2 } from 'lucide-react';
import { Modal, ModalActions } from './ui/Modal.jsx';
import { Button, Input } from './ui/index.js';

/* General Desk review and confirmation from 2026-12-09/general-desk-review. Corrections go through the same
 * answer endpoint as the blocking question, so the exact recap revision is what gets confirmed and saved.
 */
export default function RequestReviewDialog({ draft, onClose, onConfirm, onCorrect, busy }) {
  const [editing, setEditing] = useState(false);
  const [room, setRoom] = useState(draft?.location?.label || '');
  const [quantity, setQuantity] = useState(String(draft?.tasks?.[0]?.items?.[0]?.quantity || ''));

  useEffect(() => {
    setRoom(draft?.location?.label || '');
    setQuantity(String(draft?.tasks?.[0]?.items?.[0]?.quantity || ''));
  }, [draft]);

  const task = draft?.tasks?.[0];
  const item = task?.items?.[0];
  const hear = () => {
    if (window.speechSynthesis) {
      window.speechSynthesis.cancel();
      window.speechSynthesis.speak(new SpeechSynthesisUtterance(`${item?.name || task?.summary || 'Request'}${item?.quantity ? `, quantity ${item.quantity}` : ''}${draft?.location?.label ? `, ${draft.location.label}` : ''}`));
    }
  };

  return (
    <Modal title="Confirm request details" description="Check your request and delivery room. Confirm when both are correct." onClose={onClose} className="review-modal">
      <div className="modal-body">
        {(draft?.tasks || []).map((entry) => (
          <div key={entry.task_key} className="review-request-row">
            <span className="review-bullet" aria-hidden="true">•</span>
            <div><strong>{entry.summary}</strong><span className="muted"> · {entry.service_label || entry.service_code}{draft.location?.label ? ` · ${draft.location.label}` : ''}</span></div>
            <Button variant="secondary" size="sm" type="button" onClick={() => setEditing(true)}>Correct room or quantity</Button>
          </div>
        ))}
        {item ? <p className="review-item">{item.quantity ?? 'Not stated'} {item.unit || ''} {item.name}</p> : null}
        {editing ? (
          <form className="review-edit" onSubmit={async (event) => { event.preventDefault(); await onCorrect({ room, quantity }); setEditing(false); }}>
            <label className="field"><span>Room or delivery location</span><Input value={room} onChange={(event) => setRoom(event.target.value)} placeholder="e.g. Room 203" /></label>
            {item ? <label className="field"><span>Quantity</span><Input type="number" min="0.1" step="1" value={quantity} onChange={(event) => setQuantity(event.target.value)} /></label> : null}
            <div className="toolbar-row"><Button type="submit" disabled={busy}>Apply correction</Button><Button variant="secondary" type="button" onClick={() => setEditing(false)}>Cancel correction</Button></div>
          </form>
        ) : null}
        <p className="muted m-0">Review the details above. Submission revalidates them against the active hospital catalog, then finds an available member of the responsible team.</p>
      </div>
      <ModalActions>
        <Button variant="secondary" type="button" onClick={hear}><Volume2 size={16} />Hear request</Button>
        <Button variant="secondary" type="button" onClick={onClose}>Back to chat</Button>
        <Button variant="secondary" type="button" onClick={() => onClose('cancel')}>Cancel request</Button>
        <Button type="button" disabled={busy || !draft?.commit_allowed} onClick={onConfirm}>Confirm and submit request</Button>
      </ModalActions>
    </Modal>
  );
}
