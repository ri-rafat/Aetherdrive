// applyFilePrefs (Phase 5C) — pure view transform for the Files explorer:
// hides dotfiles when "Show hidden files" is off, then sorts favorites and
// folders to the top per the user's persisted preferences. Never mutates.
import type { File as FileModel } from "../../api/types";
import type { FilePrefs } from "../../stores/filePrefs";

const isHidden = (f: FileModel) => f.name.startsWith(".");

const extOf = (name: string) => {
  const i = name.lastIndexOf(".");
  return i > 0 ? name.slice(i).toLowerCase() : "";
};

/** Sort comparator honoring sortFoldersFirst + sortFavoritesFirst. */
export function sortFileItems(items: FileModel[], prefs: FilePrefs): FileModel[] {
  return [...items].sort((a, b) => {
    if (prefs.sortFoldersFirst && a.is_folder !== b.is_folder) {
      return a.is_folder ? -1 : 1;
    }
    if (prefs.sortFavoritesFirst && a.is_starred !== b.is_starred) {
      return a.is_starred ? -1 : 1;
    }
    return 0; // keep the server's name/size/date ordering within buckets
  });
}

/** Filter + sort the raw listing into the rows the explorer renders. */
export function applyFilePrefs(items: FileModel[], prefs: FilePrefs): FileModel[] {
  const visible = prefs.showHiddenFiles ? items : items.filter((f) => !isHidden(f));
  return sortFileItems(visible, prefs);
}

/** Filename with the extension suffix hidden when the preference is off. */
export function displayFileName(f: FileModel, prefs: FilePrefs): string {
  if (f.is_folder || prefs.showFileExtensions) return f.name;
  const ext = extOf(f.name);
  return ext ? f.name.slice(0, f.name.length - ext.length) : f.name;
}

/** Short human type label for the optional Type column. */
export function fileTypeLabel(f: FileModel): string {
  if (f.is_folder) return "Folder";
  const mime = f.mime_type || "";
  if (mime.startsWith("image/")) return "Image";
  if (mime.startsWith("video/")) return "Video";
  if (mime.startsWith("audio/")) return "Audio";
  if (mime === "application/zip" || mime === "application/x-zip-compressed") return "Archive";
  if (mime.startsWith("text/") || mime === "application/pdf") return "Document";
  const ext = extOf(f.name);
  return ext ? ext.slice(1).toUpperCase() : "File";
}