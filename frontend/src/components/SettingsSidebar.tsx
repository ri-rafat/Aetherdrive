// Settings / Admin sidebar: Personal + Administration sections, plus a
// bottom SYSTEM / ABOUT section linking to About AetherDrive. Always-light
// shell text on the dark matte shell frame.
import {
  User, Palette, Settings as SettingsIcon, Activity, BarChart3,
  Users as UsersIcon, Layout, Lock, ShieldCheck, Share2, DatabaseBackup,
  Sparkles,
} from "lucide-react";
import MobileDrawerHeader from "./MobileDrawerHeader";

type Section = "personal" | "administration" | "about";

type Item = { id: string; label: string; icon: React.ElementType; adminOnly?: boolean; };

const PERSONAL: Item[] = [
  { id: "profile", label: "Profile", icon: User },
  { id: "security", label: "Security & sessions", icon: Lock },
  { id: "privacy", label: "Privacy", icon: ShieldCheck },
  { id: "appearance", label: "Appearance & theme", icon: Palette },
];

const ADMINISTRATION: Item[] = [
  { id: "overview", label: "Overview & health", icon: Layout, adminOnly: true },
  { id: "basic", label: "Basic settings", icon: SettingsIcon, adminOnly: true },
  { id: "registration", label: "Registration & policies", icon: UsersIcon, adminOnly: true },
  { id: "theming", label: "Theming", icon: Palette, adminOnly: true },
  { id: "sharing", label: "Sharing", icon: Share2, adminOnly: true },
  { id: "accounts", label: "Accounts (Users)", icon: User, adminOnly: true },
  { id: "backups", label: "Backups", icon: DatabaseBackup, adminOnly: true },
  { id: "logs", label: "Activity logs", icon: Activity, adminOnly: true },
  { id: "metrics", label: "System metrics", icon: BarChart3, adminOnly: true },
];

interface SettingsSidebarProps {
  isAdmin: boolean;
  section: Section;
  item: string;
  onItem: (id: string, section: Section) => void;
  collapsed: boolean;
  /** Mobile (<768px) slide-over drawer state. Desktop ignores it. */
  mobileOpen?: boolean;
  onCloseMobile?: () => void;
}

export default function SettingsSidebar({
  isAdmin, section, item, onItem,
  collapsed: collapsedProp, mobileOpen = false, onCloseMobile,
}: SettingsSidebarProps) {
  const collapsed = collapsedProp && !mobileOpen;
  const closeMobile = () => onCloseMobile?.();
  const adminItems = ADMINISTRATION.filter((i) => !i.adminOnly || isAdmin);

  const itemClass = (active: boolean) =>
    `micro flex items-center gap-2.5 w-full h-[42px] px-3 rounded-xl text-[15px] transition-colors ${
      collapsed ? "justify-center" : ""
    } ${
      active
        ? "font-semibold bg-shell-active text-shell-active-text"
        : "font-medium text-[var(--sidebar-text)] hover:bg-shell-hover"
    }`;

  return (
    <>
    {mobileOpen && (
      <div
        data-sidebar-backdrop="true"
        className="fixed inset-0 z-40 bg-slate-950/50 backdrop-blur-[1px] md:hidden"
        onClick={closeMobile}
        aria-hidden="true"
      />
    )}
    <aside
      data-settings-sidebar="true"
      data-mobile-open={mobileOpen ? "true" : "false"}
      className={`fixed inset-y-0 left-0 z-50 w-[280px] max-w-[85vw] flex flex-col h-full min-h-0 shrink-0 overflow-hidden bg-[var(--shell-sidebar-bg)] border-r border-[var(--border-subtle)] shadow-[0_16px_48px_rgba(0,0,0,0.35)] transition-transform duration-300 md:static md:z-auto md:w-[252px] md:bg-transparent md:border-r-0 md:shadow-none md:translate-x-0 md:visible ${
        mobileOpen ? "translate-x-0 visible" : "-translate-x-full invisible"
      }`}
      style={{ width: mobileOpen ? undefined : collapsed ? 68 : 252 }}
    >
      <MobileDrawerHeader title="Settings" onClose={closeMobile} />
      {/* Fixed top block — never sticky/overlapping, so the first nav item
          below can never be clipped at the top. Phase 7: always "Settings". */}
      <div className="hidden md:flex items-center gap-2.5 h-12 shrink-0 px-4" data-settings-sidebar-header="true">
        {!collapsed && (
          <span className="font-semibold text-[15px] tracking-tight truncate flex-1 text-[var(--sidebar-text)]">
            Settings
          </span>
        )}
      </div>

      <nav className="flex-1 min-h-0 overflow-y-auto overflow-x-hidden px-2.5 py-2 space-y-4" aria-label="Settings sections">
        <div className="space-y-0.5">
          {!collapsed && (
            <p className="px-3 pb-1.5 text-[12px] font-bold uppercase tracking-[0.1em] text-[var(--sidebar-text-muted)]">
              Personal
            </p>
          )}
          {PERSONAL.map((it) => (
            <button
              key={it.id}
              onClick={() => { onItem(it.id, "personal"); closeMobile(); }}
              title={collapsed ? it.label : undefined}
              aria-label={it.label}
              className={itemClass(section === "personal" && item === it.id)}
            >
              <it.icon size={17} strokeWidth={2.2} className="shrink-0" />
              {!collapsed && <span className="truncate flex-1 text-left">{it.label}</span>}
            </button>
          ))}
        </div>

        {adminItems.length > 0 && (
          <div className="space-y-0.5">
            {!collapsed && (
              <p className="px-3 pb-1.5 text-[12px] font-bold uppercase tracking-[0.1em] text-[var(--sidebar-text-muted)]">
                Administration
              </p>
            )}
            {adminItems.map((it) => (
              <button
                key={it.id}
                onClick={() => { onItem(it.id, "administration"); closeMobile(); }}
                title={collapsed ? it.label : undefined}
                aria-label={it.label}
                className={itemClass(section === "administration" && item === it.id)}
              >
                <it.icon size={17} strokeWidth={2.2} className="shrink-0" />
                {!collapsed && <span className="truncate flex-1 text-left">{it.label}</span>}
              </button>
            ))}
          </div>
        )}
      </nav>

      {/* SYSTEM / ABOUT section pinned to the bottom */}
      <div className="px-2.5 pb-3 pt-2 space-y-0.5 shrink-0" style={{ borderTop: "1px solid var(--border-subtle)" }}>
        {!collapsed && (
          <p className="px-3 pb-1.5 text-[12px] font-bold uppercase tracking-[0.1em] text-[var(--sidebar-text-muted)]">
            System
          </p>
        )}
        <button
          onClick={() => { onItem("about", "about"); closeMobile(); }}
          title={collapsed ? "About AetherDrive" : undefined}
          aria-label="About AetherDrive"
          className={itemClass(section === "about")}
        >
          <Sparkles size={17} strokeWidth={2.2} className="shrink-0" />
          {!collapsed && <span className="truncate flex-1 text-left">About AetherDrive</span>}
        </button>
      </div>
    </aside>
    </>
  );
}
