// useFilesShortcuts (Phase 5C) — real working keyboard shortcuts for the
// Files explorer. Active only when no input/textarea/select/contentEditable
// is focused and no dialog is open (Escape still works to close overlays).
//   V            toggle List / Grid view
//   Ctrl+A       select all items in the current folder
//   Escape       deselect all / close the details drawer
//   F2           rename the single selected item
//   Delete       move selected item(s) to Trash
//   Space        quick-preview the selected file
//   Alt+ArrowUp  go to the parent folder
//   ?            open Files settings on the Keyboard shortcuts tab
import { useEffect } from "react";
import type { File as FileModel } from "../../api/types";
import type { FilesBrowser } from "./useFilesBrowser";
import type { useFileActions } from "./useFileActions";

type Actions = ReturnType<typeof useFileActions>;

interface ShortcutDeps {
  b: FilesBrowser;
  a: Actions;
  items: FileModel[];
  onFolderChange: (id: string | null) => void;
  onLayoutToggle: () => void;
}

const isFormTarget = (t: EventTarget | null) => {
  const el = t as HTMLElement | null;
  if (!el) return false;
  const tag = el.tagName;
  return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || el.isContentEditable;
};

export function useFilesShortcuts({
  b, a, items, onFolderChange, onLayoutToggle,
}: ShortcutDeps) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const dialogOpen = !!document.querySelector('[role="dialog"]');
      if (e.key === "Escape") {
        if (!dialogOpen) {
          a.setDetailsTarget(null);
          b.setSelected(new Set());
        }
        return;
      }
      if (dialogOpen || isFormTarget(e.target)) return;
      if (b.isShares) return;

      if (e.key === "?") {
        e.preventDefault();
        window.dispatchEvent(
          new CustomEvent("aetherdrive:files-settings", { detail: { tab: "shortcuts" } }),
        );
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "a") {
        e.preventDefault();
        b.setSelected(new Set(items.map((i) => i.id)));
        return;
      }
      if (e.altKey && e.key === "ArrowUp") {
        e.preventDefault();
        if (b.breadcrumbs.length > 1) onFolderChange(b.breadcrumbs[b.breadcrumbs.length - 2].id);
        else onFolderChange(null);
        return;
      }
      if (e.ctrlKey || e.metaKey || e.altKey) return;

      switch (e.key) {
        case "v":
        case "V":
          e.preventDefault();
          onLayoutToggle();
          break;
        case " ": {
          if (b.selected.size !== 1) return;
          const f = items.find((i) => b.selected.has(i.id));
          if (!f || f.is_folder) return;
          e.preventDefault();
          a.setPreviewTarget(f);
          break;
        }
        case "F2": {
          if (b.selected.size !== 1) return;
          const f = items.find((i) => b.selected.has(i.id));
          if (!f) return;
          e.preventDefault();
          a.setModalError(null);
          a.setNameState({ kind: "rename", file: f });
          break;
        }
        case "Delete": {
          if (!b.selected.size) return;
          e.preventDefault();
          // bulkDelete honors the warnBeforeDelete preference itself.
          a.bulk.bulkDelete();
          break;
        }
        default:
          break;
      }
    };

    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [b, a, items, onFolderChange, onLayoutToggle]); // eslint-disable-line react-hooks/exhaustive-deps
}