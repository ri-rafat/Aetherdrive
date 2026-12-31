// 48px top header (Phase 8A balanced proportions): the ONE unified PanelLeft
// sidebar toggle flush left, compact brand, App Switcher + Night Mode
// buttons, crisp 15px active section label, centered Ctrl/K search, and a
// clean 28px circular avatar. Always on the deep brand shade.
import { useEffect, useRef, useState } from "react";
import {
  BellIcon, GridLauncherIcon, HeaderFolder, HeaderSearchIcon, MoonIcon,
  SettingsIcon, SunIcon, UsersIcon,
} from "./HeaderIcons";
import BrandLogo from "./BrandLogo";
import UserAvatar from "./UserAvatar";
import ProfileMenu from "./ProfileMenu";
import CommandPalette from "./CommandPalette";
import HeaderSearch from "./HeaderSearch";
import TransferPill from "./TransferPill";
import SidebarToggle from "./SidebarToggle";
import AppLauncherMenu from "./AppLauncherMenu";
import NotificationsMenu from "./NotificationsMenu";
import OnlineUsersMenu from "./OnlineUsersMenu";
import { listNotifications } from "../api/notifications";
import type { File as FileModel, User } from "../api/types";

type WorkspaceView = "files" | "settings" | "admin";

/** Phase 9A: modern precision icon button — refined 32px rounded square. */
const HEADER_BTN =
  "ad-press group h-8 w-8 grid place-items-center rounded-full shrink-0 text-white hover:bg-white/15 transition-colors";

interface AppHeaderProps {
  siteName: string;
  workspace: WorkspaceView;
  isAdmin: boolean;
  user: User;
  nightMode: boolean;
  /** False when the admin locked theming — personal Night toggle hidden. */
  allowUserTheming?: boolean;
  /** Phase 6B: unified sidebar collapse state + the ONE header toggle. */
  sidebarCollapsed: boolean;
  onToggleSidebar: () => void;
  /** Exact active launcher tile id (nav-files / nav-shared / …). */
  launcherActive: string;
  onToggleNightMode: () => void;
  onOpenFiles: () => void;
  onOpenSettings: () => void;
  onOpenAdmin: () => void;
  onOpenAccounts: () => void;
  onOpenShared: () => void;
  onOpenRecent: () => void;
  onOpenBackups: () => void;
  onPersonal: () => void;
  onPrivacy: () => void;
  onAppearance: () => void;
  onAbout: () => void;
  onLogout: () => void;
  onPaletteAction: (action: string) => void;
  onOpenFile: (file: FileModel) => void;
  /** 1-click notification navigation (admin inbox + files targets). */
  onNavigateAction: (actionUrl: string) => void;
}

export default function AppHeader({
  siteName, workspace, isAdmin, user, nightMode, allowUserTheming = true,
  sidebarCollapsed, onToggleSidebar, launcherActive,
  onToggleNightMode, onOpenFiles, onOpenSettings,
  onOpenAdmin, onOpenAccounts, onOpenShared, onOpenRecent, onOpenBackups,
  onPersonal, onPrivacy, onAppearance, onAbout, onLogout, onPaletteAction, onOpenFile,
  onNavigateAction,
}: AppHeaderProps) {
  const [paletteOpen, setPaletteOpen] = useState(false);
  const [profileOpen, setProfileOpen] = useState(false);
  const [launcherOpen, setLauncherOpen] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [onlineOpen, setOnlineOpen] = useState(false);
  const [unread, setUnread] = useState(0);
  const launcherRef = useRef<HTMLButtonElement>(null);
  const bellRef = useRef<HTMLButtonElement>(null);
  const onlineRef = useRef<HTMLButtonElement>(null);

  // Live unread badge: poll every 30s (menu open also refreshes via callback).
  useEffect(() => {
    let alive = true;
    const poll = () => listNotifications()
      .then((d) => { if (alive) setUnread(d.unread_count); })
      .catch(() => { /* badge keeps last known count */ });
    void poll();
    const id = window.setInterval(poll, 30000);
    return () => { alive = false; window.clearInterval(id); };
  }, []);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") {
        e.preventDefault();
        setPaletteOpen(true);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const sectionLabel =
    workspace === "files" ? "Files" : workspace === "admin" ? "Administration" : "Settings";
  const isFilesSection = workspace === "files";

  return (
    <header
      data-app-header="true"
      className="h-12 shrink-0 flex items-center gap-1.5 px-2.5 sm:px-3 relative z-40"
      style={{ background: "var(--shell-header-bg)", color: "#FFFFFF" }}
      data-site-name={siteName}
    >
      {/* Left: ONE unified sidebar toggle + brand + app switcher + label.
          Phase 6C: shrinkable (min-w-0 + truncate label) so the header
          never overflows 360-375px phones. */}
      <div className="flex items-center gap-1 min-w-0">
        <SidebarToggle collapsed={sidebarCollapsed} onToggle={onToggleSidebar} />

        <button
          type="button"
          onClick={onOpenFiles}
          aria-label="AetherDrive home"
          title={siteName}
          className={HEADER_BTN}
        >
          <BrandLogo size={22} />
        </button>

        <button
          ref={launcherRef}
          type="button"
          onClick={() => setLauncherOpen((o) => !o)}
          aria-label="App switcher"
          aria-haspopup="menu"
          aria-expanded={launcherOpen}
          title="Apps"
          className={HEADER_BTN}
        >
          <GridLauncherIcon />
        </button>
        <AppLauncherMenu
          open={launcherOpen}
          isAdmin={isAdmin}
          activeId={launcherActive}
          anchorEl={launcherRef.current}
          onClose={() => setLauncherOpen(false)}
          onOpenFiles={onOpenFiles}
          onOpenShared={onOpenShared}
          onOpenRecent={onOpenRecent}
          onOpenSettings={onOpenSettings}
          onOpenPrivacy={onPrivacy}
          onOpenAbout={onAbout}
          onOpenAdmin={onOpenAdmin}
          onOpenAccounts={onOpenAccounts}
          onOpenBackups={onOpenBackups}
        />

        <span className="mx-1 h-4 w-px bg-white/15 shrink-0" aria-hidden="true" />

        <span
          data-header-label="true"
          className="group flex items-center gap-1.5 px-1 text-[15px] font-semibold text-white truncate min-w-0"
        >
          {isFilesSection ? <HeaderFolder /> : <SettingsIcon />}
          <span className="truncate">{sectionLabel}</span>
        </span>
      </div>

      {/* Center (>= md): sleek 32px search pill. (< md): ONE clean 36x36
          Search icon in the right cluster opens the CommandPalette. */}
      <HeaderSearch paletteOpen={paletteOpen} onOpen={() => setPaletteOpen(true)} />

      {/* Right: mobile search + compact night toggle + transfer pill + avatar */}
      <div className="flex items-center gap-1 shrink-0 ml-auto md:ml-0">
        <button
          type="button"
          onClick={() => setPaletteOpen(true)}
          aria-label="Search"
          data-header-search-mobile="true"
          className={`md:hidden ${HEADER_BTN}`}
        >
          <HeaderSearchIcon />
        </button>
        {allowUserTheming && (
          <button
            type="button"
            onClick={onToggleNightMode}
            aria-label="Toggle Night Mode"
            aria-pressed={nightMode}
            title={nightMode ? "Light mode" : "Dark mode"}
            data-night-toggle="true"
            className="ad-press group h-8 w-8 rounded-full hover:bg-white/15 flex items-center justify-center text-white shrink-0"
          >
            {nightMode ? <SunIcon /> : <MoonIcon />}
          </button>
        )}

        <button
          ref={bellRef}
          type="button"
          onClick={() => setNotifOpen((o) => !o)}
          aria-label="Notifications"
          aria-expanded={notifOpen}
          title="Notifications"
          data-notifications-trigger="true"
          className={`${HEADER_BTN} relative`}
        >
          <BellIcon />
          {unread > 0 && (
            <span
              data-notifications-badge="true"
              className="absolute -top-0.5 -right-0.5 min-w-[16px] h-4 px-0.5 rounded-full bg-rose-500 text-white text-[9.5px] font-bold grid place-items-center tnum leading-none"
            >
              {unread > 99 ? "99+" : unread}
            </span>
          )}
        </button>

        {isAdmin && (
          <button
            ref={onlineRef}
            type="button"
            onClick={() => setOnlineOpen((o) => !o)}
            aria-label="Online users"
            aria-expanded={onlineOpen}
            title="Online users"
            data-online-users-trigger="true"
            className={HEADER_BTN}
          >
            <UsersIcon />
          </button>
        )}

        <TransferPill compact />

        <button
          type="button"
          data-profile-trigger
          onClick={() => setProfileOpen((p) => !p)}
          className="ad-press h-8 w-8 grid place-items-center rounded-full shrink-0 hover:bg-white/15 transition-colors"
          aria-label="Profile & navigation menu"
          aria-expanded={profileOpen}
          title={user.display_name || user.username}
        >
          <UserAvatar user={user} size={28} solid />
        </button>
      </div>

      {paletteOpen && (
        <CommandPalette
          isOpen
          onClose={() => setPaletteOpen(false)}
          onAction={onPaletteAction}
          onOpenFile={onOpenFile}
        />
      )}
      <NotificationsMenu
        open={notifOpen}
        isAdmin={isAdmin}
        anchorEl={bellRef.current}
        onClose={() => setNotifOpen(false)}
        onNavigate={onNavigateAction}
        onUnreadChange={setUnread}
      />
      {isAdmin && (
        <OnlineUsersMenu
          open={onlineOpen}
          isAdmin={isAdmin}
          anchorEl={onlineRef.current}
          onClose={() => setOnlineOpen(false)}
        />
      )}
      <ProfileMenu
        open={profileOpen}
        user={user}
        onOpenChange={setProfileOpen}
        onPersonal={onPersonal}
        onPrivacy={onPrivacy}
        onAppearance={onAppearance}
        onAbout={onAbout}
        onAdmin={onOpenAdmin}
        onAccounts={onOpenAccounts}
        onLogout={onLogout}
      />
    </header>
  );
}