// Minimal toast host: instant save/action feedback with zero browser
// alert()/confirm() usage anywhere in the app (04_UI_DESIGN_SYSTEM.md).
// Tiny external store (useSyncExternalStore) — same pattern as the auth
// store, no dependencies. Transform/opacity-only entrance animation.
import { useEffect, useSyncExternalStore } from "react";
import { CheckCircle2, XCircle } from "lucide-react";

type Tone = "success" | "error";

interface ToastMsg {
  id: number;
  text: string;
  tone: Tone;
}

let nextId = 1;
let toasts: ToastMsg[] = [];
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((l) => l());
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function getSnapshot(): ToastMsg[] {
  return toasts;
}

/** Show a toast. Auto-dismisses after `ms` (default 2600). */
export function toast(text: string, tone: Tone = "success", ms = 2600): void {
  const id = nextId++;
  toasts = [...toasts, { id, text, tone }];
  emit();
  setTimeout(() => {
    toasts = toasts.filter((t) => t.id !== id);
    emit();
  }, ms);
}

export function ToastHost() {
  const msgs = useSyncExternalStore(subscribe, getSnapshot, getSnapshot);

  // Esc dismisses all toasts (keyboard parity with modals).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && toasts.length > 0) {
        toasts = [];
        emit();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  if (msgs.length === 0) return null;
  return (
    <div
      className="fixed bottom-5 left-1/2 -translate-x-1/2 z-[60] flex flex-col items-center gap-2 pointer-events-none"
      role="status"
      aria-live="polite"
    >
      {msgs.map((t) => (
        <div
          key={t.id}
          className="toast-pop flex items-center gap-2 pl-3 pr-4 py-2 rounded-full hairline bg-elevated text-[12px] font-medium"
        >
          {t.tone === "success" ? (
            <CheckCircle2 size={14} strokeWidth={2} className="text-success shrink-0" />
          ) : (
            <XCircle size={14} strokeWidth={2} className="text-danger shrink-0" />
          )}
          <span className="text-primary">{t.text}</span>
        </div>
      ))}
    </div>
  );
}
