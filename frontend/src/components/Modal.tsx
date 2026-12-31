// Modal primitive (Phase 10): 3-zone responsive shell — crisp header,
// comfortable scrollable body, optional sticky tinted footer. Centered on
// a blurred backdrop, Esc to close, backdrop mousedown to close, portaled
// into document.body at z-50. Render conditionally so it never mounts idle.
import { X } from "lucide-react";
import { useEffect, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { Button } from "./controls";

export type ModalSize = "sm" | "md" | "lg" | "xl";

const SIZES: Record<ModalSize, string> = {
  sm: "max-w-[420px]",
  md: "max-w-[520px]",
  lg: "max-w-[640px]",
  xl: "max-w-[780px]",
};

interface ModalProps {
  open?: boolean;
  title: string;
  subtitle?: string;
  onClose: () => void;
  children: ReactNode;
  size?: ModalSize;
  /** Legacy alias for `size="lg"` — kept so existing callers stay unchanged. */
  wide?: boolean;
  footer?: ReactNode;
}

export default function Modal({
  open = true,
  title,
  subtitle,
  onClose,
  children,
  size,
  wide,
  footer,
}: ModalProps) {
  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;
  const resolved = size ?? (wide ? "lg" : "md");

  return createPortal(
    <div
      className="modal-backdrop fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-5 bg-slate-950/55 backdrop-blur-[2px] ad-backdrop-in"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className={`w-full ${SIZES[resolved]} max-h-[min(90dvh,760px)] flex flex-col rounded-2xl bg-[var(--canvas-surface)] border border-[var(--border-subtle)] shadow-[0_24px_64px_rgba(0,0,0,0.28)] overflow-hidden ad-modal-in`}
      >
        <header className="shrink-0 px-5 sm:px-6 py-4 border-b border-[var(--border-subtle)] flex items-start justify-between gap-4">
          <div className="min-w-0">
            <h2 className="text-[16.5px] font-semibold leading-snug text-[var(--text-primary)] truncate">
              {title}
            </h2>
            {subtitle && (
              <p className="text-[13px] text-[var(--text-secondary)] mt-0.5">{subtitle}</p>
            )}
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close"
            className="micro ad-press h-8 w-8 shrink-0 rounded-full hover:bg-[var(--canvas-bg)] flex items-center justify-center text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors"
          >
            <X size={16} strokeWidth={1.75} />
          </button>
        </header>
        <div className="flex-1 min-h-0 overflow-y-auto px-5 sm:px-6 py-5 space-y-4">
          {children}
        </div>
        {footer && (
          <footer
            data-modal-footer="true"
            className="shrink-0 px-5 sm:px-6 py-3.5 border-t border-[var(--border-subtle)] bg-[var(--canvas-bg)]/70 flex flex-col-reverse sm:flex-row sm:items-center sm:justify-end gap-2.5"
          >
            {footer}
          </footer>
        )}
      </div>
    </div>,
    document.body,
  );
}

interface ConfirmProps {
  open?: boolean;
  title: string;
  message: string;
  confirmLabel: string;
  danger?: boolean;
  busy?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

export function ConfirmModal({
  open = true,
  title,
  message,
  confirmLabel,
  danger,
  busy,
  onConfirm,
  onClose,
}: ConfirmProps) {
  return (
    <Modal
      open={open}
      title={title}
      size="sm"
      onClose={onClose}
      footer={
        <>
          <Button type="button" variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button
            type="button"
            variant={danger ? "danger" : "primary"}
            busy={busy}
            onClick={onConfirm}
          >
            {confirmLabel}
          </Button>
        </>
      }
    >
      <p className="text-[13px] text-secondary leading-relaxed">{message}</p>
    </Modal>
  );
}
