// Phase 11B: viewport-safe right-click context menu. Rendered in a portal
// to document.body and clamped inside the viewport so it never clips off the
// right or bottom edge. Smart selection awareness: right-clicking an item
// that is part of a multi-selection exposes bulk actions instead of single.
import { useEffect, useLayoutEffect, useMemo, useRef, useState, type ElementType } from "react";
import { createPortal } from "react-dom";
import {
  AlertTriangle, Download, Eye, FolderInput, FolderOpen, Info,
  Pencil, RotateCcw, Share2, Star, Trash2,
} from "lucide-react";
import type { File as FileModel } from "../../api/types";
import type { FileActionHandlers } from "./FileActions";

export interface ContextMenuState {
  x: number;
  y: number;
  file: FileModel;
  bulk: boolean;
}

interface CtxItem {
  id: string;
  label: string;
  icon: ElementType;
  hint?: string;
  tone?: "danger" | "success";
  separatorBefore?: boolean;
  onSelect: () => void;
}

interface FileContextMenuProps {
  menu: ContextMenuState;
  isTrash: boolean;
  selectedCount: number;
  handlers: FileActionHandlers;
  onBulkDownload: () => void;
  onBulkMove: () => void;
  onBulkStar: () => void;
  onBulkDelete: () => void;
  onBulkRestore: () => void;
  onClose: () => void;
}

export default function FileContextMenu({
  menu, isTrash, selectedCount, handlers,
  onBulkDownload, onBulkMove, onBulkStar, onBulkDelete, onBulkRestore, onClose,
}: FileContextMenuProps) {
  const ref = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ left: menu.x, top: menu.y });

  // Clamp the menu inside the viewport once its real size is known.
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const r = el.getBoundingClientRect();
    const left = Math.max(8, Math.min(menu.x, window.innerWidth - r.width - 12));
    const top = Math.max(8, Math.min(menu.y, window.innerHeight - r.height - 12));
    setPos({ left: Math.round(left), top: Math.round(top) });
  }, [menu.x, menu.y]);

  useEffect(() => {
    const onDown = (e: MouseEvent) => {
      if (ref.current?.contains(e.target as Node)) return;
      onClose();
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    const onScroll = () => onClose();
    document.addEventListener("mousedown", onDown);
    window.addEventListener("keydown", onKey);
    window.addEventListener("scroll", onScroll, true);
    window.addEventListener("resize", onScroll);
    return () => {
      document.removeEventListener("mousedown", onDown);
      window.removeEventListener("keydown", onKey);
      window.removeEventListener("scroll", onScroll, true);
      window.removeEventListener("resize", onScroll);
    };
  }, [onClose]);

  const items = useMemo<CtxItem[]>(() => {
    const f = menu.file;
    const run = (fn: () => void) => () => { onClose(); fn(); };
    if (menu.bulk) {
      const n = selectedCount;
      if (isTrash) {
        return [
          { id: "restore", label: `Restore ${n} items`, icon: RotateCcw, tone: "success", onSelect: run(onBulkRestore) },
          { id: "delete", label: `Delete ${n} items permanently`, icon: AlertTriangle, tone: "danger", onSelect: run(onBulkDelete) },
        ];
      }
      return [
        { id: "bulk-download", label: `Download ${n} items as ZIP`, icon: Download, onSelect: run(onBulkDownload) },
        { id: "bulk-move", label: `Move ${n} items`, icon: FolderInput, onSelect: run(onBulkMove) },
        { id: "bulk-star", label: "Star selected", icon: Star, onSelect: run(onBulkStar) },
        { id: "bulk-trash", label: `Move ${n} items to Trash`, icon: Trash2, tone: "danger", separatorBefore: true, onSelect: run(onBulkDelete) },
      ];
    }
    if (isTrash) {
      return [
        { id: "restore", label: "Restore", icon: RotateCcw, tone: "success", onSelect: run(() => handlers.onRestore(f)) },
        { id: "delete-permanent", label: "Delete permanently", icon: AlertTriangle, tone: "danger", onSelect: run(() => handlers.onPermanentDelete(f)) },
      ];
    }
    const starLabel = f.is_starred ? "Unstar" : "Star";
    const list: CtxItem[] = f.is_folder
      ? [
          { id: "open", label: "Open", icon: FolderOpen, onSelect: run(() => handlers.onOpenFolder(f)) },
          { id: "download", label: "Download as ZIP", icon: Download, onSelect: run(() => handlers.onDownload(f)) },
        ]
      : [
          { id: "preview", label: "Preview", icon: Eye, onSelect: run(() => handlers.onPreview(f)) },
          { id: "download", label: "Download", icon: Download, onSelect: run(() => handlers.onDownload(f)) },
        ];
    list.push(
      { id: "share", label: "Share", icon: Share2, onSelect: run(() => handlers.onShare(f)) },
      { id: "star", label: starLabel, icon: Star, onSelect: run(() => handlers.onToggleStar(f)) },
      { id: "rename", label: "Rename", icon: Pencil, hint: "F2", onSelect: run(() => handlers.onRename(f)) },
      { id: "move", label: "Move / Copy", icon: FolderInput, onSelect: run(() => handlers.onMoveCopy(f, "move")) },
    );
    if (!f.is_folder) {
      list.push({ id: "details", label: "Details & Versions", icon: Info, onSelect: run(() => handlers.onDetails(f)) });
    }
    list.push(
      { id: "trash", label: "Move to Trash", icon: Trash2, hint: "Del", tone: "danger", separatorBefore: true, onSelect: run(() => handlers.onTrash(f)) },
    );
    return list;
  }, [menu, isTrash, selectedCount, handlers, onBulkDownload, onBulkMove, onBulkStar, onBulkDelete, onBulkRestore, onClose]);

  return createPortal(
    <div
      ref={ref}
      role="menu"
      aria-label="Item actions"
      data-file-context-menu="true"
      className="menu-pop ad-pop-in fixed z-50 min-w-[216px] max-w-[min(280px,calc(100vw-24px))] rounded-xl bg-elevated shadow-pop border border-subtle py-1.5"
      style={{ left: pos.left, top: pos.top }}
      onContextMenu={(e) => e.preventDefault()}
    >
      {items.map((it) => {
        const Icon = it.icon;
        const tone = it.tone === "danger" ? "text-danger" : it.tone === "success" ? "text-success" : "text-primary";
        return (
          <div key={it.id}>
            {it.separatorBefore && <div className="my-1 border-t border-subtle" />}
            <button
              type="button"
              role="menuitem"
              data-context-action={it.id}
              onClick={it.onSelect}
              className={`w-full flex items-center gap-2.5 px-3 py-2 text-[13px] font-medium hover:bg-white/5 ${tone}`}
            >
              <Icon size={15} strokeWidth={1.9} className="shrink-0" />
              <span className="flex-1 text-left truncate">{it.label}</span>
              {it.hint && (
                <kbd className="text-[10.5px] font-semibold text-tertiary border border-subtle rounded px-1.5 py-0.5">
                  {it.hint}
                </kbd>
              )}
            </button>
          </div>
        );
      })}
    </div>,
    document.body,
  );
}
