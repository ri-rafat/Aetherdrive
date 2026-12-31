// Files sidebar (Files mode): uncluttered Nextcloud-style layout on the
// dark matte shell frame (--shell-bg). Search input → tight h-9 nav list
// with a crisp 3px left accent bar on the active pill → open breathing
// space → borderless storage footer. Collapse is controlled by the ONE
// PanelLeft button in the unified top header (AppHeader).
import { useCallback, useEffect, useState } from "react";
import {
  Search, Folder, Clock, Star, Tag, Share, Trash2, Settings as SettingsIcon,
  ChevronRight, X, HardDrive,
} from "lucide-react";
import { formatBytes } from "../lib/format";
import type { QuotaSummary, TreeNode } from "../api/types";
import { getTree } from "../api/files";
import FolderTree from "./FolderTree";
import MobileDrawerHeader from "./MobileDrawerHeader";
import { useFilePrefs } from "../stores/filePrefs";
import { useAuth } from "../stores/auth";

type NavId = "all" | "recent" | "favorites" | "tags" | "shares" | "trash";

interface FilesSidebarProps {
  view: NavId;
  onNavigate: (id: NavId) => void;
  currentFolderId: string | null;
  onOpenFolder: (id: string | null) => void;
  quota: QuotaSummary | null;
  onSettings: () => void;
  collapsed: boolean;
  /** Mobile (<768px) slide-over drawer state. Desktop ignores it. */
  mobileOpen?: boolean;
  onCloseMobile?: () => void;
}

const NAV: { id: NavId; icon: React.ElementType; label: string }[] = [
  { id: "all", icon: Folder, label: "All files" },
  { id: "recent", icon: Clock, label: "Recent" },
  { id: "favorites", icon: Star, label: "Favorites" },
  { id: "tags", icon: Tag, label: "Tags" },
  { id: "shares", icon: Share, label: "Shares" },
];

export default function FilesSidebar({
  view,
  onNavigate,
  currentFolderId,
  onOpenFolder,
  quota,
  onSettings,
  collapsed: collapsedProp,
  mobileOpen = false,
  onCloseMobile,
}: FilesSidebarProps) {
  // On mobile the drawer always renders expanded (272px), never icon-only.
  const collapsed = collapsedProp && !mobileOpen;
  const closeMobile = () => onCloseMobile?.();
  const prefs = useFilePrefs();
  const { status } = useAuth();
  const siteName = status?.site_name || "AetherDrive";
  const [filter, setFilter] = useState("");
  const [treeOpen, setTreeOpen] = useState(false);
  const [tree, setTree] = useState<TreeNode[]>([]);
  const [trashCount, setTrashCount] = useState(0);
  const [treeLoading, setTreeLoading] = useState(true);

  const loadTree = useCallback(async () => {
    try {
      const data = await getTree();
      setTree(data.tree);
      setTrashCount(data.trash_count);
    } catch {
      /* keep last known tree */
    } finally {
      setTreeLoading(false);
    }
  }, []);

  useEffect(() => {
    loadTree();
    const onChange = () => { void loadTree(); };
    window.addEventListener("aetherdrive:files-changed", onChange);
    return () => window.removeEventListener("aetherdrive:files-changed", onChange);
  }, [loadTree]);

  const navCls = (active: boolean) =>
    `micro relative flex items-center gap-2.5 w-full h-[42px] px-3 rounded-lg text-[15px] transition-colors ${
      collapsed ? "justify-center" : ""
    } ${
      active
        ? "font-semibold bg-shell-active text-shell-active-text"
        : "font-medium text-[var(--sidebar-text)] hover:bg-shell-hover"
    }`;

  /** Nextcloud-Hub-style 3px left accent bar on the active nav pill. */
  const activeBar = (active: boolean) =>
    active && !collapsed ? (
      <span
        aria-hidden="true"
        className="absolute left-0 top-1.5 bottom-1.5 w-[3px] rounded-full bg-accent"
      />
    ) : null;

  const quotaLabel = quota
    ? `${formatBytes(quota.used_bytes)} of ${quota.quota_bytes < 0 ? "Unlimited" : formatBytes(quota.quota_bytes)}${quota.used_bytes > 0 || quota.quota_bytes >= 0 ? " used" : ""}`
    : "0 B of Unlimited";
  const pct = quota && quota.percent != null ? Math.min(Math.max(quota.percent, 0), 100) : 0;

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
      data-files-sidebar="true"
      data-mobile-open={mobileOpen ? "true" : "false"}
      className={`fixed inset-y-0 left-0 z-50 w-[280px] max-w-[85vw] flex flex-col h-full min-h-0 shrink-0 overflow-hidden bg-[var(--shell-sidebar-bg)] border-r border-[var(--border-subtle)] shadow-[0_16px_48px_rgba(0,0,0,0.35)] transition-transform duration-300 md:static md:z-auto md:w-[252px] md:bg-transparent md:border-r-0 md:shadow-none md:translate-x-0 md:visible ${
        mobileOpen ? "translate-x-0 visible" : "-translate-x-full invisible"
      }`}
      style={{ width: mobileOpen ? undefined : collapsed ? 68 : 252 }}
    >
      <MobileDrawerHeader title={siteName} onClose={closeMobile} />
      {/* Search input starts cleanly at the top (no redundant headings). */}
      {!collapsed && (
        <div className="px-3 pt-1.5 pb-2 shrink-0">
          <div className="relative">
            <Search size={16} strokeWidth={2.2} className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--sidebar-text-muted)]" aria-hidden="true" />
            <input
              autoComplete="off"
              placeholder="Search here"
              aria-label="Filter sidebar"
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              data-sidebar-search="true"
              className="w-full h-10 pl-9 pr-8 rounded-lg border border-[var(--sidebar-input-border)] bg-[var(--sidebar-input-bg)] text-[14.5px] font-medium text-[var(--sidebar-input-text)] placeholder:text-[var(--sidebar-input-placeholder)] shadow-[0_1px_2px_rgba(15,23,42,0.06)] focus:outline-none focus:border-accent"
            />
            {filter && (
              <button
                onClick={() => setFilter("")}
                aria-label="Clear filter"
                className="micro absolute right-2.5 top-1/2 -translate-y-1/2 text-[var(--sidebar-text-muted)] hover:text-[var(--sidebar-text)]"
              >
                <X size={14} strokeWidth={2.1} />
              </button>
            )}
          </div>
        </div>
      )}

      {collapsed && (
        <div className="px-2.5 pt-1.5 pb-2 shrink-0 grid place-items-center">
          <Search size={18} strokeWidth={2.2} className="text-[var(--sidebar-text-muted)]" />
        </div>
      )}

      {/* Comfortable nav list */}
      <nav className="shrink-0 max-h-[58%] overflow-y-auto overflow-x-hidden px-2.5 py-1 space-y-1">
        {NAV.map((item) => {
          const active = view === item.id;
          return (
            <button
              key={item.id}
              onClick={() => { onNavigate(item.id); closeMobile(); }}
              title={collapsed ? item.label : undefined}
              className={navCls(active)}
            >
              {activeBar(active)}
              <item.icon size={17} strokeWidth={2.2} className="shrink-0" />
              {!collapsed && (
                <span className="truncate flex-1 text-left">{item.label}</span>
              )}
            </button>
          );
        })}

        {!collapsed && prefs.showFolderTree && (
          <div className="pt-1" data-folder-tree-section="true">
            <button
              onClick={() => setTreeOpen((o) => !o)}
              className="micro flex items-center gap-2 w-full h-[42px] px-3 rounded-lg text-[15px] font-medium text-[var(--sidebar-text)] hover:bg-shell-hover transition-colors"
            >
              <Folder size={17} strokeWidth={2.2} className="shrink-0" />
              <span className="flex-1 text-left truncate">Folder tree</span>
              <ChevronRight
                size={14}
                strokeWidth={2.2}
                className={`text-[var(--sidebar-text-muted)] transition-transform duration-150 ${treeOpen ? "rotate-90" : ""}`}
              />
            </button>
            {treeOpen && (
              <div className="px-1 pb-1 max-h-64 overflow-y-auto">
                <button
                  onClick={() => { onOpenFolder(null); closeMobile(); }}
                  className={`micro w-full text-left h-[42px] px-3 rounded-lg text-[15px] font-medium ${
                    view === "all" && currentFolderId === null
                      ? "text-shell-active-text bg-shell-active"
                      : "text-[var(--sidebar-text)] hover:bg-shell-hover"
                  }`}
                >
                  All files (root)
                </button>
                {treeLoading ? (
                  <p className="px-3 py-1.5 text-[12.5px] text-[var(--sidebar-text-muted)]">Loading folders…</p>
                ) : tree.length === 0 ? (
                  <p className="px-3 py-1.5 text-[12.5px] text-[var(--sidebar-text-muted)]">No folders yet</p>
                ) : (
                  <FolderTree
                    nodes={tree}
                    filter={filter}
                    currentFolderId={currentFolderId}
                    onOpenFolder={(id) => { onOpenFolder(id); closeMobile(); }}
                  />
                )}
              </div>
            )}
          </div>
        )}
      </nav>

      {/* True open breathing space between nav and footer utility block */}
      <div className="flex-1 min-h-[16px]" aria-hidden="true" />

      {/* Refined minimal footer: Deleted files · borderless storage meter · Files settings */}
      <div className="px-2.5 pb-3 space-y-1.5 shrink-0">
        <button
          onClick={() => { onNavigate("trash"); closeMobile(); }}
          title={collapsed ? "Deleted files" : undefined}
          className={navCls(view === "trash")}
        >
          {activeBar(view === "trash")}
          <Trash2 size={17} strokeWidth={2.2} className="shrink-0" />
          {!collapsed && <span className="flex-1 text-left truncate">Deleted files</span>}
          {!collapsed && trashCount > 0 && (
            <span className="text-[12px] font-semibold text-accent tnum">{trashCount}</span>
          )}
        </button>

        {!collapsed && (
          <div className="px-3 pt-1.5 pb-2" data-storage-quota="true">
            <div className="flex items-center gap-2 text-[var(--sidebar-text-muted)]">
              <HardDrive size={14} strokeWidth={2.2} className="shrink-0" />
              <span className="text-[12.5px] font-medium tnum truncate flex-1">{quotaLabel}</span>
            </div>
            <div className="w-full h-[3px] rounded-full bg-[var(--shell-hover)] overflow-hidden mt-2">
              <div
                className="h-full w-full bg-accent rounded-full origin-left transition-transform duration-300 ease-out"
                style={{ transform: `scaleX(${pct / 100})` }}
              />
            </div>
          </div>
        )}

        <button
          onClick={() => { onSettings(); closeMobile(); }}
          title={collapsed ? "Files settings" : undefined}
          className={`micro w-full flex items-center gap-2.5 h-[42px] px-3 rounded-lg text-[15px] font-medium text-[var(--sidebar-text)] hover:bg-shell-hover transition-colors ${
            collapsed ? "justify-center" : ""
          }`}
        >
          <SettingsIcon size={17} strokeWidth={2.2} className="shrink-0" />
          {!collapsed && <span className="truncate flex-1 text-left">Files settings</span>}
        </button>
      </div>
    </aside>
    </>
  );
}
