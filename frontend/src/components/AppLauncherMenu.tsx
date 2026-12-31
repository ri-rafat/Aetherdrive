// AppLauncherMenu (Phase 6B/6C flagship) — elevated 296px circular-badge
// app launcher: a balanced 3-column grid where EVERY tile carries a 44x44
// rounded-full icon badge painted 100% with theme tokens (NO rainbow tints):
// inactive = --accent-soft fill + --accent icon, active = --accent fill +
// --accent-fg icon + soft accent ring + bold label. Short crisp
// NEVER-truncated 1-word labels. Pure text/DOM, zero images.
import { useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import {
  Clock, DatabaseBackup, Folder as FolderIcon, Gauge, Info,
  Settings as SettingsIcon, Share2, ShieldCheck, Users as UsersIcon,
} from "lucide-react";

interface LauncherItem {
  id: string;
  label: string;
  icon: React.ElementType;
  onSelect: () => void;
}

interface Props {
  open: boolean;
  isAdmin: boolean;
  /** Exact active tile id (nav-files / nav-shared / …) or "" for none. */
  activeId: string;
  anchorEl: HTMLElement | null;
  onClose: () => void;
  onOpenFiles: () => void;
  onOpenShared: () => void;
  onOpenRecent: () => void;
  onOpenSettings: () => void;
  onOpenPrivacy: () => void;
  onOpenAbout: () => void;
  onOpenAdmin: () => void;
  onOpenAccounts: () => void;
  onOpenBackups: () => void;
}

export default function AppLauncherMenu({
  open, isAdmin, activeId, anchorEl, onClose,
  onOpenFiles, onOpenShared, onOpenRecent, onOpenSettings, onOpenPrivacy,
  onOpenAbout, onOpenAdmin, onOpenAccounts, onOpenBackups,
}: Props) {
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onClose(); };
    const onDown = (e: MouseEvent) => {
      const t = e.target as Node;
      if (menuRef.current?.contains(t) || anchorEl?.contains(t)) return;
      onClose();
    };
    window.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [open, anchorEl, onClose]);

  if (!open) return null;

  // Every tile is painted with the SAME theme accent tokens — zero rainbow.
  // Overview / Accounts / Backups exist ONLY for admins (isAdmin gate).
  const items: LauncherItem[] = [
    { id: "nav-files", label: "Files", icon: FolderIcon, onSelect: onOpenFiles },
    { id: "nav-shared", label: "Shared", icon: Share2, onSelect: onOpenShared },
    { id: "nav-recent", label: "Recent", icon: Clock, onSelect: onOpenRecent },
    { id: "nav-settings", label: "Settings", icon: SettingsIcon, onSelect: onOpenSettings },
    { id: "nav-privacy", label: "Privacy", icon: ShieldCheck, onSelect: onOpenPrivacy },
    { id: "nav-about", label: "About", icon: Info, onSelect: onOpenAbout },
  ];
  if (isAdmin) {
    items.push(
      { id: "nav-admin", label: "Overview", icon: Gauge, onSelect: onOpenAdmin },
      { id: "nav-accounts", label: "Accounts", icon: UsersIcon, onSelect: onOpenAccounts },
      { id: "nav-backups", label: "Backups", icon: DatabaseBackup, onSelect: onOpenBackups },
    );
  }

  const a = anchorEl?.getBoundingClientRect();
  const left = a ? Math.max(8, Math.min(a.left, window.innerWidth - 306)) : 12;
  const top = a ? a.bottom + 6 : 52;

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label="App launcher"
      data-app-launcher="true"
      data-dropdown-menu="true"
      className="menu-pop ad-pop-in fixed z-[60] w-[296px] max-w-[94vw] rounded-2xl bg-elevated shadow-pop p-3.5"
      style={{ top, left, border: "1px solid var(--border-subtle)" }}
    >
      <div className="grid grid-cols-3 gap-2">
        {items.map((it) => {
          const active = activeId === it.id;
          return (
            <button
              key={it.id}
              type="button"
              role="menuitem"
              data-launcher-item={it.id}
              onClick={() => { onClose(); it.onSelect(); }}
              className="flex flex-col items-center gap-1.5 rounded-xl py-2.5 px-1.5 bg-transparent hover:bg-[var(--canvas-surface)] transition-colors"
            >
              <span
                data-launcher-badge="true"
                aria-hidden="true"
                className={`h-11 w-11 rounded-full grid place-items-center shrink-0 transition-colors ${
                  active
                    ? "bg-[color:var(--accent)] text-[color:var(--accent-fg)] ring-2 ring-[color:color-mix(in_srgb,var(--accent)_25%,transparent)]"
                    : "bg-[color:var(--accent-soft)] text-[color:var(--accent)]"
                }`}
              >
                <it.icon size={21} strokeWidth={1.75} />
              </span>
              <span
                data-launcher-label="true"
                className={`text-[12.5px] text-center leading-tight whitespace-nowrap ${
                  active ? "font-bold text-accent" : "font-medium text-secondary"
                }`}
              >
                {it.label}
              </span>
            </button>
          );
        })}
      </div>
    </div>,
    document.body,
  );
}
