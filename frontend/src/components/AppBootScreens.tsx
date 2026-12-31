// AppBootScreens (extracted from App.tsx for the 300-line budget):
// full-viewport connecting + server-unreachable screens on the brand shell.
import BrandLogo from "./BrandLogo";

export function BootConnectingScreen() {
  return (
    <div className="h-full grid place-items-center dot-grid p-6" style={{ background: "var(--shell-header-bg)" }}>
      <div className="flex flex-col items-center gap-3">
        <BrandLogo size={40} className="animate-pulse" />
        <p className="text-[12px] text-white/70">Connecting to AetherDrive…</p>
      </div>
    </div>
  );
}

export function BootErrorScreen({ message, onRetry }: { message: string; onRetry: () => void }) {
  return (
    <div className="h-full grid place-items-center dot-grid p-6" style={{ background: "var(--shell-header-bg)" }}>
      <div className="card rounded-panel px-6 py-5 max-w-sm text-center" style={{ color: "var(--text-primary)" }}>
        <p className="text-[14px] font-semibold">Server unreachable</p>
        <p className="text-[12px] text-secondary mt-1.5">{message}</p>
        <button
          onClick={onRetry}
          className="micro mt-4 h-8 px-4 rounded-md bg-accent text-[var(--accent-fg)] text-[12px] font-semibold"
        >
          Retry
        </button>
      </div>
    </div>
  );
}
