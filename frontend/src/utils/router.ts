// Phase 9B — lightweight bidirectional client router (zero dependencies).
// Maps clean semantic URLs to app state so hard reloads (Ctrl+Shift+R),
// Back/Forward, and deep links restore the exact workspace + section.

export type WorkspaceView = "files" | "settings" | "admin";
export type SettingsSection = "personal" | "administration" | "about";
export type FilesNav = "all" | "recent" | "favorites" | "tags" | "shares" | "trash";

export interface RouteState {
  workspace: WorkspaceView;
  navItem: FilesNav;
  folderId: string | null;
  section: SettingsSection;
  item: string;
  tab: string;
}

const FILE_NAVS: FilesNav[] = ["recent", "favorites", "tags", "shares", "trash"];
const PERSONAL = ["profile", "security", "privacy", "appearance"];
const ADMIN = [
  "overview", "basic", "registration", "theming", "sharing",
  "accounts", "backups", "logs", "metrics",
];
const TABS: Record<string, Record<string, string>> = {
  basic: { general: "general", storage: "storage", encryption: "encryption", email: "email" },
  registration: {
    onboarding: "onboarding",
    identity: "username-email",
    "username-email": "username-email",
    username_email: "username-email",
    security: "security-uploads",
    "security-uploads": "security-uploads",
    security_uploads: "security-uploads",
  },
};

export function defaultRoute(nav: FilesNav = "all"): RouteState {
  return {
    workspace: "files", navItem: nav, folderId: null,
    section: "personal", item: "profile", tab: "",
  };
}

function normTab(item: string, raw: string): string {
  const map = TABS[item];
  if (!map || !raw) return "";
  return map[raw.toLowerCase()] || "";
}

export function parseRoute(pathname: string, search = ""): RouteState | null {
  const raw = (pathname || "/").replace(/\/+$/, "") || "/";
  const q = new URLSearchParams(search || "");
  const tabRaw = q.get("tab") || "";

  if (raw === "/" || raw === "/files" || raw === "/login" || raw === "/register") return defaultRoute("all");
  if (raw.startsWith("/files/")) {
    const seg = raw.slice("/files/".length);
    if ((FILE_NAVS as string[]).includes(seg)) return { ...defaultRoute(seg as FilesNav) };
    if (seg.startsWith("folder/") && seg.length > 7) {
      return {
        ...defaultRoute("all"),
        folderId: decodeURIComponent(seg.slice(7)),
      };
    }
    return null;
  }
  if (raw === "/settings") {
    return { workspace: "settings", navItem: "all", folderId: null, section: "personal", item: "profile", tab: "" };
  }
  if (raw.startsWith("/settings/")) {
    const item = raw.slice("/settings/".length);
    if (!PERSONAL.includes(item)) return null;
    return { workspace: "settings", navItem: "all", folderId: null, section: "personal", item, tab: "" };
  }
  if (raw === "/admin") {
    return { workspace: "admin", navItem: "all", folderId: null, section: "administration", item: "overview", tab: "" };
  }
  if (raw.startsWith("/admin/")) {
    const item = raw.slice("/admin/".length);
    if (!ADMIN.includes(item)) return null;
    return {
      workspace: "admin", navItem: "all", folderId: null,
      section: "administration", item, tab: normTab(item, tabRaw),
    };
  }
  if (raw === "/about") {
    return { workspace: "settings", navItem: "all", folderId: null, section: "about", item: "about", tab: "" };
  }
  return null;
}

export function pathFor(route: RouteState): string {
  if (route.workspace === "files") {
    if (route.navItem === "all") {
      return route.folderId ? `/files/folder/${encodeURIComponent(route.folderId)}` : "/files";
    }
    return `/files/${route.navItem}`;
  }
  if (route.section === "about") return "/about";
  if (route.workspace === "admin") {
    const tab = route.tab ? `?tab=${encodeURIComponent(route.tab)}` : "";
    return `/admin/${route.item}${tab}`;
  }
  return `/settings/${route.item}`;
}

export function navigate(path: string): void {
  if (typeof window === "undefined") return;
  if (window.location.pathname + window.location.search === path) return;
  window.history.pushState(null, "", path);
}
