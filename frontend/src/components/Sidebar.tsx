// Translucent collapsible sidebar (04_UI_DESIGN_SYSTEM.md pillar #1):
// 248px expanded / 68px icon rail, Workspace vs Administration section
// grouping, active nav pill with left accent, storage quota card, and
// the user profile popover at the bottom. Collapse state persists.
import { useEffect, useState } from "react";
import {
  ChevronsLeft,
  Home,
  LogOut,
  Share2,
  ShieldCheck,
  Trash2,
  UserCog,
} from "lucide-react";
import QuotaRing from "./QuotaRing";
import BrandLogo from "./BrandLogo";
import { Avatar } from "./controls";
import type { QuotaSummary, User } from "../api/types";

export type View = "files" | "shared" | "trash" | "admin";

const COLLAPSE_KEY = "aetherdrive-sidebar-collapsed";

interface SidebarProps {
  view: View;
  onNavigate: (view: View) => void;
  user: User;
  quota: QuotaSummary | null;
  siteName: string;
  onAccount: () => void;
  onLogout: () => void;
}

interface NavItem {
  icon: typeof Home;
  label: string;
  id: View;
  adminOnly?: boolean;
}

const WORKSPACE: NavItem[] = [
  { icon: Home, label: "My Files", id: "files" },
  { icon: Share2, label: "Shared", id: "shared" },
  { icon: Trash2, label: "Trash", id: "trash" },
];

const ADMINISTRATION: NavItem[] = [
  { icon: ShieldCheck, label: "Admin Panel", id: "admin", adminOnly: true },
];

function NavButton({
  item,
  active,
  collapsed,
  onNavigate,
}: {
  item: NavItem;
  active: boolean;
  collapsed: boolean;
  onNavigate: (v: View) => void;
}) {
  const Icon = item.icon;
  return (
    <button
      onClick={() => onNavigate(item.id)}
      title={collapsed ? item.label : undefined}
      aria-current={active ? "page" : undefined}
      className={`micro relative w-full flex items-center gap-2.5 rounded-lg text-[13px] ${
        collapsed ? "justify-center px-0 py-2" : "px-3 py-2"
      } ${
        active
          ? "bg-accent/[0.14] text-accent font-medium"
          : "text-secondary hover:text-primary hover:bg-white/[0.04]"
      }`}
    >
      {active && (
        <span
          aria-hidden
          className="absolute left-0 top-1/2 -translate-y-1/2 h-4 w-[3px] rounded-r-full bg-accent"
        />
      )}
      <Icon size={16} strokeWidth={1.75} className="shrink-0" />
      {!collapsed && <span className="truncate">{item.label}</span>}
    </button>
  );
}

export default function Sidebar({
  view,
  onNavigate,
  user,
  quota,
  siteName,
  onAccount,
  onLogout,
}: SidebarProps) {
  const [menuOpen, setMenuOpen] = useState(false);
  const [collapsed, setCollapsed] = useState<boolean>(() => {
    const saved = localStorage.getItem(COLLAPSE_KEY);
    if (saved !== null) return saved === "1";
    return window.innerWidth < 768; // narrow viewports start collapsed
  });

  useEffect(() => {
    localStorage.setItem(COLLAPSE_KEY, collapsed ? "1" : "0");
  }, [collapsed]);

  const isAdmin = user.role === "admin";
  const adminItems = ADMINISTRATION.filter((i) => !i.adminOnly || isAdmin);

  return (
    <aside
      className={`glass relative flex flex-col border-r border-subtle shrink-0 transition-[width] duration-200 ease-out ${
        collapsed ? "w-[68px]" : "w-[248px]"
      }`}
    >
      {/* Workspace header */}
      <div
        className={`flex items-center gap-2.5 h-14 border-b border-subtle shrink-0 ${
          collapsed ? "justify-center px-2" : "px-4"
        }`}
      >
        <BrandLogo size={24} className="shrink-0" />
        {!collapsed && (
          <span className="font-semibold -tracking-[0.02em] text-[14px] truncate">
            {siteName}
          </span>
        )}
      </div>

      {/* Navigation with section grouping */}
      <nav className="flex-1 px-2.5 py-4 space-y-4 overflow-y-auto overflow-x-hidden">
        <div className="space-y-0.5">
          {!collapsed && (
            <p className="px-3 pb-1.5 text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary">
              Workspace
            </p>
          )}
          {WORKSPACE.map((item) => (
            <NavButton
              key={item.id}
              item={item}
              active={view === item.id}
              collapsed={collapsed}
              onNavigate={onNavigate}
            />
          ))}
        </div>

        {adminItems.length > 0 && (
          <div className="space-y-0.5">
            {!collapsed && (
              <p className="px-3 pb-1.5 text-[12px] font-semibold uppercase tracking-[0.14em] text-tertiary">
                Administration
              </p>
            )}
            {adminItems.map((item) => (
              <NavButton
                key={item.id}
                item={item}
                active={view === item.id}
                collapsed={collapsed}
                onNavigate={onNavigate}
              />
            ))}
          </div>
        )}
      </nav>

      {/* Bottom: storage quota card + profile */}
      <div className={`px-2.5 pb-3 space-y-2 shrink-0 ${collapsed ? "px-2" : ""}`}>
        <QuotaRing quota={quota} collapsed={collapsed} />

        <div className="relative">
          {menuOpen && (
            <>
              <div className="fixed inset-0 z-30" onClick={() => setMenuOpen(false)} />
              <div className="menu-pop ad-pop-in absolute bottom-full left-0 right-0 mb-2 z-40 hairline rounded-panel bg-elevated py-1.5">
                <button
                  onClick={() => {
                    setMenuOpen(false);
                    onAccount();
                  }}
                  className="micro w-full flex items-center gap-2.5 px-3 py-2 text-[13px] text-secondary hover:text-primary hover:bg-white/[0.05]"
                >
                  <UserCog size={15} strokeWidth={1.75} />
                  Account Security
                </button>
                <button
                  onClick={() => {
                    setMenuOpen(false);
                    onLogout();
                  }}
                  className="micro w-full flex items-center gap-2.5 px-3 py-2 text-[13px] text-danger hover:bg-danger/10"
                >
                  <LogOut size={15} strokeWidth={1.75} />
                  Sign Out
                </button>
              </div>
            </>
          )}
          <button
            onClick={() => setMenuOpen((open) => !open)}
            aria-label="Profile menu"
            className={`micro w-full flex items-center gap-2.5 rounded-lg py-2 hover:bg-white/[0.05] ${
              collapsed ? "justify-center px-0" : "px-2"
            }`}
          >
            <Avatar name={user.display_name || user.username} size={30} />
            {!collapsed && (
              <>
                <span className="min-w-0 flex-1 text-left">
                  <span className="block text-[13px] font-medium truncate">
                    {user.display_name || user.username}
                  </span>
                  <span className="block text-[11px] text-tertiary truncate">
                    {isAdmin ? "Administrator" : "Member"}
                  </span>
                </span>
                <ChevronsLeft size={14} className="text-tertiary shrink-0" strokeWidth={1.75} />
              </>
            )}
          </button>
        </div>

        <button
          onClick={() => setCollapsed((c) => !c)}
          aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
          className={`micro w-full flex items-center justify-center gap-2 rounded-lg py-1.5 text-tertiary hover:text-primary hover:bg-white/[0.05] text-[11px]`}
        >
          <ChevronsLeft
            size={14}
            strokeWidth={1.75}
            className={`transition-transform duration-200 ${collapsed ? "rotate-180" : ""}`}
          />
          {!collapsed && <span>Collapse</span>}
        </button>
      </div>

    </aside>
  );
}
