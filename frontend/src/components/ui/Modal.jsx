import { useEffect, useRef } from 'react';
import { X } from 'lucide-react';

// Shared modal with the reference's dark translucent backdrop, close control and Escape dismissal. The caller
// supplies the actual fields/actions, so a dialog never pretends an unsupported write exists.
export function Modal({ title, description, children, onClose, className = '', labelledBy = 'dialog-title' }) {
  const ref = useRef(null);
  useEffect(() => {
    const previous = document.activeElement;
    const first = ref.current?.querySelector('input, select, textarea, button');
    first?.focus();
    const onKey = (event) => {
      if (event.key === 'Escape') {
        event.preventDefault();
        onClose();
      }
      if (event.key === 'Tab' && ref.current) {
        const focusable = [...ref.current.querySelectorAll('input,select,textarea,button,a,[tabindex="0"]')].filter((el) => !el.disabled);
        if (!focusable.length) return;
        const firstItem = focusable[0];
        const lastItem = focusable[focusable.length - 1];
        if (event.shiftKey && document.activeElement === firstItem) {
          event.preventDefault();
          lastItem.focus();
        } else if (!event.shiftKey && document.activeElement === lastItem) {
          event.preventDefault();
          firstItem.focus();
        }
      }
    };
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('keydown', onKey);
      previous?.focus?.();
    };
  }, [onClose]);

  return (
    <div className="modal-backdrop" role="presentation" onMouseDown={(event) => {
      if (event.target === event.currentTarget) onClose();
    }}>
      <section ref={ref} className={`modal ${className}`} role="dialog" aria-modal="true" aria-labelledby={labelledBy}>
        <header className="modal-head">
          <div>
            <h2 id={labelledBy}>{title}</h2>
            {description ? <p className="muted m-0">{description}</p> : null}
          </div>
          <button className="icon-button" type="button" aria-label="Close dialog" onClick={onClose}>
            <X size={18} />
          </button>
        </header>
        {children}
      </section>
    </div>
  );
}

export function ModalActions({ children }) {
  return <div className="modal-actions">{children}</div>;
}
