// Per-row "•••" action menu for files/folders — uses the shared Portaled
// DropdownMenu (document.body, fixed, z-60, flips upward) so it is never
// clipped inside table or grid overflow containers.
import { useMemo } from "react";
import {
  Download, Eye, FolderOpen, MoreHorizontal, Pencil, Tag, Info, Star,
  Trash2, RotateCcw, FolderInput, Copy, AlertTriangle, Share2,
} from "lucide-react";
import type { File as FileModel } from "../../api/types";
import DropdownMenu, { useDropdown, type MenuItem } from "../../components/DropdownMenu";

export interface FileActionHandlers {
  onOpenFolder: (f: FileModel) => void;
  onPreview: (f: FileModel) => void;
  onDownload: (f: FileModel) => void;
  onShare: (f: FileModel) => void;
  onRename: (f: FileModel) => void;
  onMoveCopy: (f: FileModel, mode: "move" | "copy") => void;
  onTags: (f: FileModel) => void;
  onDetails: (f: FileModel) => void;
  onToggleStar: (f: FileModel) => void;
  onTrash: (f: FileModel) => void;
  onRestore: (f: FileModel) => void;
  onPermanentDelete: (f: FileModel) => void;
}

interface FileActionsProps {
  file: FileModel;
  isTrash: boolean;
  handlers: FileActionHandlers;
}

export default function FileActions({ file, isTrash, handlers }: FileActionsProps) {
  const dd = useDropdown();

  const items = useMemo<MenuItem[]>(() => {
    const list: MenuItem[] = [
      file.is_folder
        ? { id: "open", label: "Open folder", icon: FolderOpen, onSelect: () => handlers.onOpenFolder(file) }
        : { id: "preview", label: "Preview", icon: Eye, onSelect: () => handlers.onPreview(file) },
      {
        id: "download",
        label: file.is_folder ? "Download ZIP" : "Download",
        icon: Download,
        onSelect: () => handlers.onDownload(file),
      },
    ];
    if (!isTrash) {
      list.push(
        { id: "share", label: "Share", icon: Share2, onSelect: () => handlers.onShare(file) },
        { id: "rename", label: "Rename", icon: Pencil, onSelect: () => handlers.onRename(file) },
        { id: "move", label: "Move", icon: FolderInput, onSelect: () => handlers.onMoveCopy(file, "move") },
        { id: "copy", label: "Copy", icon: Copy, onSelect: () => handlers.onMoveCopy(file, "copy") },
        { id: "tags", label: "Manage tags", icon: Tag, onSelect: () => handlers.onTags(file) },
        { id: "details", label: "Details", icon: Info, onSelect: () => handlers.onDetails(file) },
        {
          id: "star",
          label: file.is_starred ? "Remove favorite" : "Add to favorites",
          icon: Star,
          onSelect: () => handlers.onToggleStar(file),
        },
        {
          id: "trash",
          label: "Move to Trash",
          icon: Trash2,
          tone: "danger",
          separatorBefore: true,
          onSelect: () => handlers.onTrash(file),
        },
      );
    } else {
      list.push(
        { id: "restore", label: "Restore", icon: RotateCcw, tone: "success", separatorBefore: true, onSelect: () => handlers.onRestore(file) },
        { id: "delete-permanent", label: "Delete permanently", icon: AlertTriangle, tone: "danger", onSelect: () => handlers.onPermanentDelete(file) },
      );
    }
    return list;
  }, [file, isTrash, handlers]);

  return (
    <>
      <button
        ref={dd.triggerRef}
        type="button"
        onClick={dd.toggle}
        aria-label={`Actions for ${file.name}`}
        aria-haspopup="menu"
        aria-expanded={dd.open}
        className="micro w-7 h-7 grid place-items-center rounded-lg text-tertiary hover:text-primary hover:bg-white/5 shrink-0"
      >
        <MoreHorizontal size={15} strokeWidth={1.75} />
      </button>
      <DropdownMenu
        open={dd.open}
        anchorEl={dd.anchor}
        onClose={dd.close}
        items={items}
        label={`Actions for ${file.name}`}
        width={208}
        align="right"
      />
    </>
  );
}
