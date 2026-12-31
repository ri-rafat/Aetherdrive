// QuickAccessStrip — a clean horizontal strip of recent files shown at the
// top of the All files view (toggle: Files settings → Additional settings →
// "Show quick-access recent strip"). Pure text/compact tiles, zero images.
import { useEffect, useState } from "react";
import { Clock, Star } from "lucide-react";
import { listFiles } from "../../api/files";
import type { File as FileModel } from "../../api/types";
import { FileTypeIcon } from "./fileIcons";
import { formatRelativeTime } from "../../lib/format";

export default function QuickAccessStrip({
  onOpen,
}: {
  onOpen: (f: FileModel) => void;
}) {
  const [items, setItems] = useState<FileModel[] | null>(null);

  useEffect(() => {
    let alive = true;
    listFiles({ view: "recent", limit: 8 })
      .then((d) => {
        const files = d.items.filter((i) => !i.is_folder).slice(0, 8);
        if (alive) setItems(files);
      })
      .catch(() => { if (alive) setItems([]); });
    return () => { alive = false; };
  }, []);

  if (!items || items.length === 0) return null;

  return (
    <div data-quick-access-strip="true" className="mb-4">
      <div className="flex items-center gap-1.5 mb-2 text-[12px] font-semibold uppercase tracking-[0.08em] text-tertiary">
        <Clock size={12} strokeWidth={2} />
        Quick access
      </div>
      <div className="flex gap-2 overflow-x-auto pb-1.5" role="list" aria-label="Recent files">
        {items.map((f) => (
          <button
            key={f.id}
            role="listitem"
            onClick={() => onOpen(f)}
            title={f.name}
            className="micro shrink-0 w-[140px] rounded-xl border border-[var(--border-subtle)] bg-[var(--canvas-surface)] hover:bg-[var(--canvas-bg)] px-3 py-2.5 text-left transition-colors"
          >
            <span className="flex items-center gap-1.5">
              <FileTypeIcon file={f} size={16} />
              {f.is_starred && <Star size={10} className="text-amber-400 fill-amber-400" />}
            </span>
            <span className="block mt-1.5 text-[12.5px] font-medium text-primary truncate">{f.name}</span>
            <span className="block text-[11px] text-tertiary truncate">{formatRelativeTime(f.updated_at)}</span>
          </button>
        ))}
      </div>
    </div>
  );
}