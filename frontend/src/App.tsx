// App shell — Phase 8A Nextcloud-grade frame (Phase 9B real URL routing).
// The viewport root is painted in --shell-header-bg on ALL FOUR sides
// (48px header + 8px strips). Inside sits ONE unified 16px workspace frame.
import { useEffect, useState } from "react";
import { BootConnectingScreen, BootErrorScreen } from "./components/AppBootScreens";
import AppAuthGate from "./components/AppAuthGate";
import AppHeader from "./components/AppHeader";
import FilesSidebar from "./components/FilesSidebar";
import SettingsSidebar from "./components/SettingsSidebar";
import TransferPill from "./components/TransferPill";
import FilesPage, { type FilesNavId } from "./features/files/FilesPage";
import FilesSettingsModal, { type FilesSettingsTab } from "./features/files/FilesSettingsModal";
import { readFilePrefs } from "./stores/filePrefs";
import SettingsHub from "./features/settings/SettingsHub";
import SetupPage from "./features/auth/SetupPage";
import { ToastHost } from "./components/Toast";
import { useAuth, authActions } from "./stores/auth";
import { useTheme } from "./stores/theme";
import type { File as FileModel } from "./api/types";
import {
  parseRoute, pathFor, navigate, defaultRoute,
  type RouteState, type SettingsSection,
} from "./utils/router";

type WorkspaceView = "files" | "settings" | "admin";

function initialRoute(): RouteState {
  if (typeof window === "undefined") return defaultRoute("all");
  const parsed = parseRoute(window.location.pathname, window.location.search);
  if (parsed) return parsed;
  const v = readFilePrefs().defaultView;
  return defaultRoute(v === "recent" || v === "favorites" ? v : "all");
}

export default function App() {
  const { status, user, quota, hydrated, bootError } = useAuth();
  const theme = useTheme();
  const start = initialRoute();
  const [workspace, setWorkspace] = useState<WorkspaceView>(start.workspace);
  const [navItem, setNavItem] = useState<FilesNavId>(start.navItem);
  const [folderId, setFolderId] = useState<string | null>(start.folderId);
  const [mode, setMode] = useState<"login" | "register">(
    typeof window !== "undefined" && window.location.pathname.startsWith("/register") ? "register" : "login",
  );
  const [settingsSection, setSettingsSection] = useState<SettingsSection>(start.section);
  const [settingsItem, setSettingsItem] = useState<string>(start.item);
  const [tab, setTab] = useState<string>(start.tab);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [mobileSidebarOpen, setMobileSidebarOpen] = useState(false);
  const [filesSettings, setFilesSettings] = useState<{ open: boolean; tab: FilesSettingsTab }>({ open: false, tab: "general" });

  const applyRoute = (r: RouteState) => {
    setWorkspace(r.workspace);
    setNavItem(r.navItem);
    setFolderId(r.folderId);
    setSettingsSection(r.section);
    setSettingsItem(r.item);
    setTab(r.tab);
  };

  // Browser Back / Forward restore the exact workspace, section, and tab.
  useEffect(() => {
    const onPop = () => {
      const r = parseRoute(window.location.pathname, window.location.search);
      if (r) {
        setWorkspace(r.workspace);
        setNavItem(r.navItem);
        setFolderId(r.folderId);
        setSettingsSection(r.section);
        setSettingsItem(r.item);
        setTab(r.tab);
      }
    };
    window.addEventListener("popstate", onPop);
    return () => window.removeEventListener("popstate", onPop);
  }, []);

  useEffect(() => {
    const onOpen = (e: Event) => {
      const t = (e as CustomEvent).detail?.tab as FilesSettingsTab | undefined;
      setFilesSettings({ open: true, tab: t ?? "general" });
    };
    window.addEventListener("aetherdrive:files-settings", onOpen);
    return () => window.removeEventListener("aetherdrive:files-settings", onOpen);
  }, []);

  useEffect(() => { authActions.bootstrap(); }, []);
  useEffect(() => { if (status?.site_name) document.title = status.site_name; }, [status?.site_name]);
  useEffect(() => {
    if (status) {
      if (status.allow_user_theming === false) {
        theme.applyThemeLock(status.default_accent_hex, status.default_night_mode);
      } else {
        theme.releaseThemeLock();
        theme.hydrateInstanceDefaults(status.default_accent_hex, status.default_night_mode);
      }
    }
  }, [status]); // eslint-disable-line react-hooks/exhaustive-deps

  const isAdmin = user?.role === "admin";

  // Merge a partial route change into the live state and push its URL.
  const go = (next: Partial<RouteState>) => {
    const route: RouteState = {
      workspace, navItem, folderId, section: settingsSection, item: settingsItem, tab, ...next,
    };
    applyRoute(route);
    navigate(pathFor(route));
  };
  const openFiles = () => go({ workspace: "files", navItem: "all", folderId: null, tab: "" });
  const openSettings = () => go({ workspace: "settings", section: "personal", item: "profile", tab: "" });
  const openPersonal = (item: string) => go({ workspace: "settings", section: "personal", item, tab: "" });
  const openAbout = () => go({ workspace: "settings", section: "about", item: "about", tab: "" });
  const openAdminItem = (item: string, nextTab = "") => {
    if (!isAdmin) return;
    go({ workspace: "admin", section: "administration", item, tab: nextTab });
  };
  const openAdmin = () => openAdminItem("overview");
  const openAccounts = () => openAdminItem("accounts");
  const openBackups = () => openAdminItem("backups");
  const handleLogout = async () => {
    try {
      await authActions.logout();
    } finally {
      go({ workspace: "files", navItem: "all", folderId: null });
    }
  };
  const handleNavigate = (id: FilesNavId) =>
    go({ workspace: "files", navItem: id, folderId: null, tab: "" });
  const handleFolder = (id: string | null) =>
    go({
      workspace: "files",
      navItem: navItem === "all" || navItem === "tags" ? navItem : "all",
      folderId: id, tab: "",
    });
  const handleSettingsItem = (id: string, sec: SettingsSection) => {
    if (sec === "administration" && !isAdmin) return;
    go({
      workspace: sec === "administration" ? "admin" : "settings",
      section: sec, item: id, tab: "",
    });
  };
  const handleTab = (nextTab: string) => go({ tab: nextTab });
  const handlePaletteAction = (action: string) => {
    if (action === "trash") handleNavigate("trash");
    else if (action === "new-folder") {
      go({ workspace: "files", navItem: "all", folderId: null });
      setTimeout(() => window.dispatchEvent(new Event("aetherdrive:new-folder")), 0);
    } else if (action === "settings") openSettings();
  };
  const handleOpenFile = (f: FileModel) =>
    go({ workspace: "files", navItem: "all", folderId: f.is_folder ? f.id : f.parent_id ?? null, tab: "" });
  const toggleSidebar = () => {
    if (typeof window !== "undefined" && window.matchMedia("(max-width: 767px)").matches) {
      setMobileSidebarOpen((o) => !o);
    } else {
      setSidebarCollapsed((c) => !c);
    }
  };
  const handleNavigateAction = (url: string) => {
    if (url === "system:about" || url.startsWith("/about")) openAbout();
    else if (url.startsWith("/admin/accounts")) openAccounts();
    else if (url.startsWith("/admin")) openAdmin();
    else if (url.includes("view=trash") || url.includes("/trash")) handleNavigate("trash");
    else openFiles();
    setMobileSidebarOpen(false);
  };

  if (!hydrated) return <BootConnectingScreen />;
  if (bootError && !status) {
    return <BootErrorScreen message={bootError} onRetry={() => authActions.bootstrap()} />;
  }
  if (status?.needs_setup) return <SetupPage />;
  if (!user) {
    return (
      <AppAuthGate
        mode={status?.allow_registration === false ? "login" : mode}
        status={status}
        onRegister={() => setMode("register")}
        onBackToLogin={() => setMode("login")}
      />
    );
  }

  const isFiles = workspace === "files";
  const launcherActive = isFiles
    ? navItem === "shares" ? "nav-shared" : navItem === "recent" ? "nav-recent" : "nav-files"
    : workspace === "admin"
      ? settingsItem === "accounts" ? "nav-accounts" : settingsItem === "backups" ? "nav-backups" : "nav-admin"
      : settingsSection === "about" ? "nav-about"
        : settingsItem === "privacy" ? "nav-privacy" : "nav-settings";

  return (
    <div className="h-full flex flex-col min-h-0 bg-[var(--shell-header-bg)]" style={{ background: "var(--shell-header-bg)" }}>
      <AppHeader
        siteName={status?.site_name ?? "AetherDrive"}
        workspace={workspace}
        isAdmin={!!isAdmin}
        user={user}
        nightMode={theme.nightMode}
        allowUserTheming={status?.allow_user_theming !== false}
        sidebarCollapsed={sidebarCollapsed}
        onToggleSidebar={toggleSidebar}
        onToggleNightMode={theme.toggleNightMode}
        onOpenFiles={openFiles}
        onOpenSettings={openSettings}
        onOpenAdmin={openAdmin}
        onOpenAccounts={openAccounts}
        onOpenShared={() => handleNavigate("shares")}
        onOpenRecent={() => handleNavigate("recent")}
        onOpenBackups={openBackups}
        launcherActive={launcherActive}
        onPersonal={() => openPersonal("profile")}
        onPrivacy={() => openPersonal("privacy")}
        onAppearance={() => openPersonal("appearance")}
        onAbout={openAbout}
        onLogout={() => void handleLogout()}
        onPaletteAction={handlePaletteAction}
        onOpenFile={handleOpenFile}
        onNavigateAction={handleNavigateAction}
      />

      <div className="flex-1 flex min-h-0 px-2 pb-2 bg-[var(--shell-header-bg)]">
        <div
          data-workspace-frame="true"
          className="flex-1 flex min-h-0 rounded-[16px] overflow-hidden bg-[var(--shell-sidebar-bg)] shadow-[0_10px_32px_rgba(0,0,0,0.22)]"
        >
          {isFiles ? (
            <FilesSidebar
              view={navItem}
              onNavigate={handleNavigate}
              currentFolderId={folderId}
              onOpenFolder={handleFolder}
              quota={quota ?? null}
              onSettings={() => setFilesSettings({ open: true, tab: "general" })}
              collapsed={sidebarCollapsed}
              mobileOpen={mobileSidebarOpen}
              onCloseMobile={() => setMobileSidebarOpen(false)}
            />
          ) : (
            <SettingsSidebar
              isAdmin={!!isAdmin}
              section={settingsSection}
              item={settingsItem}
              onItem={handleSettingsItem}
              collapsed={sidebarCollapsed}
              mobileOpen={mobileSidebarOpen}
              onCloseMobile={() => setMobileSidebarOpen(false)}
            />
          )}

          <main
            id="file-canvas"
            className="flex-1 min-w-0 bg-[var(--canvas-bg)] overflow-hidden rounded-[16px] border border-[var(--border-subtle)]"
            style={{ color: "var(--text-primary)" }}
          >
            <div
              id="main-canvas"
              className={`h-full min-w-0 ${
                isFiles ? "overflow-y-auto overflow-x-hidden" : "overflow-hidden"
              }`}
            >
              {isFiles ? (
                <FilesPage
                  navItem={navItem}
                  currentFolderId={folderId}
                  onFolderChange={handleFolder}
                />
              ) : (
                <SettingsHub
                  isAdmin={!!isAdmin}
                  section={settingsSection}
                  item={settingsItem}
                  tab={tab}
                  onTabChange={handleTab}
                  theme={theme}
                />
              )}
            </div>
          </main>
        </div>
      </div>

      <FilesSettingsModal
        open={filesSettings.open}
        initialTab={filesSettings.tab}
        onClose={() => setFilesSettings((s) => ({ ...s, open: false }))}
      />
      <TransferPill />
      <ToastHost />
    </div>
  );
}
