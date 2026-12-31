// Persisted per-user Files preferences (Phase 5C) — stored in localStorage
// under "aetherdrive:file-prefs" and wired live into the Files explorer,
// sidebar, table, grid, and settings modal. Tiny external store pattern
// (useSyncExternalStore) so every consumer re-renders on change instantly.
import { useSyncExternalStore } from "react";

export interface FilePrefs {
  sortFavoritesFirst: boolean;
  sortFoldersFirst: boolean;
  showFolderTree: boolean;
  defaultView: "all" | "recent" | "favorites";
  showHiddenFiles: boolean;
  showTypeColumn: boolean;
  showFileExtensions: boolean;
  cropGridPreviews: boolean;
  warnExtensionChange: boolean;
  warnBeforeDelete: boolean;
  /** Additional settings: quick-access recent files strip on All files. */
  showQuickAccessStrip: boolean;
}

export const FILE_PREFS_KEY = "aetherdrive:file-prefs";

export const DEFAULT_FILE_PREFS: FilePrefs = {
  sortFavoritesFirst: true,
  sortFoldersFirst: true,
  showFolderTree: true,
  defaultView: "all",
  showHiddenFiles: false,
  showTypeColumn: false,
  showFileExtensions: true,
  cropGridPreviews: true,
  warnExtensionChange: true,
  warnBeforeDelete: false,
  showQuickAccessStrip: true,
};

function load(): FilePrefs {
  try {
    const raw = localStorage.getItem(FILE_PREFS_KEY);
    if (!raw) return { ...DEFAULT_FILE_PREFS };
    const parsed = JSON.parse(raw) as Partial<FilePrefs>;
    const merged = { ...DEFAULT_FILE_PREFS, ...parsed };
    if (!["all", "recent", "favorites"].includes(merged.defaultView)) {
      merged.defaultView = "all";
    }
    return merged;
  } catch {
    return { ...DEFAULT_FILE_PREFS };
  }
}

let state: FilePrefs = load();
const listeners = new Set<() => void>();

function emit() {
  listeners.forEach((fn) => fn());
}

function subscribe(fn: () => void) {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

/** Live snapshot hook — re-renders whenever any preference changes. */
export function useFilePrefs(): FilePrefs {
  return useSyncExternalStore(subscribe, () => state, () => state);
}

/** Plain read for non-hook call sites (initial state, action handlers). */
export function readFilePrefs(): FilePrefs {
  return state;
}

export function setFilePref<K extends keyof FilePrefs>(key: K, value: FilePrefs[K]) {
  if (state[key] === value) return;
  state = { ...state, [key]: value };
  try {
    localStorage.setItem(FILE_PREFS_KEY, JSON.stringify(state));
  } catch { /* storage full/blocked — keep in-memory */ }
  emit();
}

export function resetFilePrefs() {
  state = { ...DEFAULT_FILE_PREFS };
  try {
    localStorage.removeItem(FILE_PREFS_KEY);
  } catch { /* ignore */ }
  emit();
}