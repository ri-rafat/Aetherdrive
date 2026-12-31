// Command Palette / Instant Search (Ctrl+K). Live search across files +
// folders (GET /api/v1/files?q=) plus working quick actions: Go to Trash,
// Create Folder, Open Settings, Switch Theme. Zero images.
import { useCallback, useEffect, useRef, useState } from "react";
import { Search, Folder, Trash2, FileText, Settings } from "lucide-react";
import * as filesApi from "../api/files";
import type { File as ApiFile } from "../api/types";

interface CommandPaletteProps {
  isOpen: boolean;
  onClose: () => void;
  onAction: (action: string) => void;
  onOpenFile: (file: ApiFile) => void;
}

type ActionDef = { id: string; label: string; hint: string; icon: React.ElementType };
type Entry =
  | { kind: "action"; action: ActionDef }
  | { kind: "file"; item: ApiFile };

const ACTIONS: ActionDef[] = [
  { id: "trash", label: "Go to Trash", hint: "Soft-deleted items", icon: Trash2 },
  { id: "new-folder", label: "Create Folder", hint: "New folder in current dir", icon: Folder },
  { id: "settings", label: "Open Settings", hint: "Personal settings hub", icon: Settings },
];

export default function CommandPalette({ isOpen, onClose, onAction, onOpenFile }: CommandPaletteProps) {
  const [query, setQuery] = useState("");
  const [files, setFiles] = useState<ApiFile[]>([]);
  const [selectedIdx, setSelectedIdx] = useState(-1);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (!isOpen) return;
    setQuery("");
    setSelectedIdx(-1);
    inputRef.current?.focus();
  }, [isOpen]);

  useEffect(() => {
    if (!isOpen) return;
    let alive = true;
    const t = setTimeout(async () => {
      if (!query.trim()) {
        if (alive) setFiles([]);
        return;
      }
      try {
        const data = await filesApi.listFiles({ q: query, limit: 8 });
        if (alive) setFiles(data.items);
      } catch {
        if (alive) setFiles([]);
      }
    }, 140);
    return () => {
      alive = false;
      clearTimeout(t);
    };
  }, [query, isOpen]);

  const runAction = useCallback(
    (id: string) => {
      onAction(id);
      onClose();
    },
    [onAction, onClose],
  );

  const openFile = useCallback(
    (file: ApiFile) => {
      onOpenFile(file);
      onClose();
    },
    [onOpenFile, onClose],
  );

  if (!isOpen) return null;

  const q = query.trim().toLowerCase();
  const shownActions = ACTIONS.filter((a) => !q || a.label.toLowerCase().includes(q));
  const entries: Entry[] = [
    ...shownActions.map((a) => ({ kind: "action" as const, action: a })),
    ...files.map((f) => ({ kind: "file" as const, item: f })),
  ];
  const total = entries.length;

  const move = (delta: number) =>
    setSelectedIdx((p) => {
      if (total === 0) return -1;
      let n = p + delta;
      if (n < 0) n = total - 1;
      if (n >= total) n = 0;
      return n;
    });

  const select = (entry: Entry) => {
    if (entry.kind === "action") runAction(entry.action.id);
    else openFile(entry.item);
  };

  const handleKey = (e: React.KeyboardEvent) => {
    if (e.key === "Escape") onClose();
    else if (e.key === "ArrowDown") {
      e.preventDefault();
      move(1);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      move(-1);
    } else if (e.key === "Enter") {
      e.preventDefault();
      const entry = entries[selectedIdx];
      if (entry) select(entry);
      else onClose();
    }
  };

  return (
    <div className="fixed inset-0 z-[70] flex items-start justify-center p-4 pt-[10vh]" onClick={onClose}>
      <div className="fixed inset-0 bg-black/40 backdrop-blur-sm" aria-hidden="true" />
      <div
        className="relative w-full max-w-2xl hairline rounded-2xl bg-elevated shadow-pop flex flex-col"
        role="dialog"
        aria-modal="true"
        aria-label="Command palette"
        onKeyDown={handleKey}
        onClick={(e) => e.stopPropagation()}
      >
        <div className="px-4 py-3 border-b border-subtle">
          <div className="relative">
            <Search size={15} strokeWidth={1.6} className="absolute left-3 top-1/2 -translate-y-1/2 text-secondary/60" />
            <input
              ref={inputRef}
              autoFocus
              autoComplete="off"
              placeholder="Search files, folders, and more…"
              value={query}
              onChange={(e) => {
                setQuery(e.target.value);
                setSelectedIdx(-1);
              }}
              className="w-full h-10 pl-10 pr-4 rounded-xl hairline bg-input text-[14px] text-primary placeholder:text-secondary/60 focus:outline-none focus:ring-1 focus:ring-accent"
            />
          </div>
        </div>
        <div className="overflow-y-auto max-h-[55vh] px-3 py-2">
          <p className="px-2 text-[12px] uppercase tracking-wider text-tertiary mb-1.5">
            {query.trim() ? "Results" : "Quick actions"}
          </p>
          {entries.map((entry, i) => {
            const label = entry.kind === "action" ? entry.action.label : entry.item.name;
            const hint =
              entry.kind === "action"
                ? entry.action.hint
                : entry.item.is_folder
                  ? "folder"
                  : entry.item.mime_type || "file";
            const Icon = entry.kind === "action" ? entry.action.icon : entry.item.is_folder ? Folder : FileText;
            return (
              <button
                key={entry.kind === "action" ? "a-" + entry.action.id : "f-" + entry.item.id}
                onClick={() => select(entry)}
                className={`micro w-full flex items-center gap-3 px-3 py-2 rounded-lg text-left text-[13px] ${
                  selectedIdx === i ? "bg-accent/20 text-primary" : "text-secondary hover:text-primary hover:bg-white/5"
                }`}
              >
                <Icon size={14} strokeWidth={1.6} className="shrink-0" />
                <span className="flex-1 truncate">{label}</span>
                {hint && <span className="text-[11px] text-tertiary truncate max-w-[45%]">{hint}</span>}
              </button>
            );
          })}
          {entries.length === 0 && (
            <div className="px-3 py-6 text-center text-[12px] text-secondary">No matches</div>
          )}
        </div>
        <div className="px-4 py-2.5 border-t border-subtle text-[11px] text-tertiary">
          ↑↓ navigate · Enter open · Esc close
        </div>
      </div>
    </div>
  );
}
