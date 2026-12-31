// Profile & Navigation Dropdown Menu — flagship 280px popover anchored
// below the header avatar. Dynamic theme avatar (var(--accent)), compact
// role pill, generously padded rows, clean dividers, About AetherDrive.
import { useEffect, useRef } from "react";
import {
  LogOut, Palette, ShieldCheck, Users, Settings as SettingsIcon, Info, Lock, Download,
} from "lucide-react";
import { createPortal } from "react-dom";
import UserAvatar from "./UserAvatar";
import type { User } from "../api/types";
import { useInstallPrompt } from "../utils/pwa";

interface ProfileMenuProps {
  open: boolean;
  user: User;
  onOpenChange: (open: boolean) => void;
  onPersonal: () => void;
  onPrivacy: () => void;
  onAppearance: () => void;
  onAbout: () => void;
  onAdmin: () => void;
  onAccounts: () => void;
  onLogout: () => void;
}

export default function ProfileMenu({
  open,
  user,
  onOpenChange,
  onPersonal,
  onPrivacy,
  onAppearance,
  onAbout,
  onAdmin,
  onAccounts,
  onLogout,
}: ProfileMenuProps) {
  const menuRef = useRef<HTMLDivElement>(null);
  const { canInstall, install } = useInstallPrompt();

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onOpenChange(false);
    };
    const onDown = (e: MouseEvent) => {
      const target = e.target as Element | null;
      if (target?.closest?.("[data-profile-trigger]")) return;
      if (menuRef.current && !menuRef.current.contains(target as Node)) {
        onOpenChange(false);
      }
    };
    window.addEventListener("keydown", onKey);
    document.addEventListener("mousedown", onDown);
    return () => {
      window.removeEventListener("keydown", onKey);
      document.removeEventListener("mousedown", onDown);
    };
  }, [open, onOpenChange]);

  if (!open) return null;

  const isAdmin = user.role === "admin";
  const displayName = user.display_name || user.username;
  const run = (fn: () => void) => () => {
    onOpenChange(false);
    fn();
  };
  const item =
    "micro w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-left text-[14px] font-medium text-secondary hover:bg-white/5 hover:text-primary";

  return createPortal(
    <div
      ref={menuRef}
      role="menu"
      aria-label="Profile menu"
      className="menu-pop ad-pop-in fixed z-[60] w-[280px] max-w-[calc(100vw-24px)] rounded-2xl bg-elevated shadow-pop border border-subtle p-1.5"
      style={{ top: "58px", right: "12px" }}
    >
      <div className="flex items-center gap-3 px-3 py-3">
        <div data-profile-avatar="true" className="shrink-0">
          <UserAvatar user={user} size={38} solid />
        </div>
        <div className="min-w-0 flex-1">
          <p className="text-[14.5px] font-semibold truncate leading-tight">{displayName}</p>
          <p className="text-[12.5px] text-secondary truncate mt-0.5">{user.email}</p>
          <span
            className={`inline-flex items-center mt-1.5 px-2 py-0.5 rounded-full text-[11px] font-semibold ${
              isAdmin ? "bg-accent/15 text-accent" : "bg-white/10 text-secondary"
            }`}
          >
            {isAdmin ? "Admin" : "User"}
          </span>
        </div>
      </div>

      <div className="my-1 border-t border-subtle" />

      <button onClick={run(onPersonal)} className={item} role="menuitem">
        <SettingsIcon size={16} strokeWidth={1.7} className="shrink-0" />
        Personal settings
      </button>
      <button onClick={run(onPrivacy)} className={item} role="menuitem">
        <Lock size={16} strokeWidth={1.7} className="shrink-0" />
        Privacy
      </button>
      <button onClick={run(onAppearance)} className={item} role="menuitem">
        <Palette size={16} strokeWidth={1.7} className="shrink-0" />
        Appearance &amp; theme
      </button>

      {isAdmin && (
        <>
          <div className="my-1 border-t border-subtle" />
          <button onClick={run(onAdmin)} className={item} role="menuitem">
            <ShieldCheck size={16} strokeWidth={1.7} className="shrink-0" />
            Administration settings
          </button>
          <button onClick={run(onAccounts)} className={item} role="menuitem">
            <Users size={16} strokeWidth={1.7} className="shrink-0" />
            Accounts
          </button>
        </>
      )}

      {canInstall && (
        <button
          onClick={() => { void install().then(() => onOpenChange(false)); }}
          className={item}
          role="menuitem"
          data-install-app="true"
        >
          <Download size={16} strokeWidth={1.7} className="shrink-0" />
          Install App
        </button>
      )}

      <div className="my-1 border-t border-subtle" />
      <button onClick={run(onAbout)} className={item} role="menuitem">
        <Info size={16} strokeWidth={1.7} className="shrink-0" />
        About AetherDrive
      </button>

      <div className="my-1 border-t border-subtle" />
      <button
        onClick={run(onLogout)}
        className="micro w-full flex items-center gap-3 px-3 py-2.5 rounded-xl text-left text-[14px] font-medium text-danger hover:bg-danger/10"
        role="menuitem"
      >
        <LogOut size={16} strokeWidth={1.7} className="shrink-0" />
        Log out
      </button>
    </div>,
    document.body,
  );
}
