// Recursive expandable folder tree for the Files sidebar.
// Renders real nested folders from GET /api/v1/files/tree.
import { useState } from "react";
import { ChevronRight, Folder, FolderOpen } from "lucide-react";
import type { TreeNode } from "../api/types";

interface FolderTreeProps {
  nodes: TreeNode[];
  filter: string;
  currentFolderId: string | null;
  onOpenFolder: (id: string | null) => void;
  depth?: number;
}

function matches(node: TreeNode, f: string): boolean {
  if (!f) return true;
  const q = f.toLowerCase();
  return node.name.toLowerCase().includes(q) || node.children.some((c) => matches(c, q));
}

export default function FolderTree({
  nodes,
  filter,
  currentFolderId,
  onOpenFolder,
  depth = 0,
}: FolderTreeProps) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const shown = nodes.filter((n) => matches(n, filter));

  const toggle = (id: string) =>
    setExpanded((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });

  return (
    <div className="space-y-0.5">
      {shown.map((node) => {
        const hasKids = node.children.length > 0;
        const isOpen = expanded.has(node.id) || (!!filter && hasKids);
        const active = currentFolderId === node.id;
        return (
          <div key={node.id}>
            <div
              className={`group flex items-center gap-1 rounded-md pr-2 ${
                active ? "bg-shell-active text-shell-active-text" : "text-shell-muted hover:bg-shell-hover hover:text-shell-text"
              }`}
              style={{ paddingLeft: depth * 12 + 4 }}
            >
              <button
                onClick={() => hasKids && toggle(node.id)}
                aria-label={hasKids ? (isOpen ? `Collapse ${node.name}` : `Expand ${node.name}`) : undefined}
                tabIndex={hasKids ? 0 : -1}
                className={`micro w-5 h-6 grid place-items-center rounded shrink-0 ${
                  hasKids ? "text-shell-muted hover:text-shell-text" : "opacity-0 pointer-events-none"
                }`}
              >
                <ChevronRight
                  size={12}
                  strokeWidth={1.8}
                  className={`transition-transform duration-150 ${isOpen ? "rotate-90" : ""}`}
                />
              </button>
              <button
                onClick={() => onOpenFolder(node.id)}
                className="micro flex items-center gap-1.5 flex-1 min-w-0 py-1.5 text-left text-[12px]"
                title={node.name}
              >
                {isOpen && hasKids ? (
                  <FolderOpen size={13} strokeWidth={1.6} className="shrink-0 text-accent/80" />
                ) : (
                  <Folder size={13} strokeWidth={1.6} className="shrink-0 text-accent/70" />
                )}
                <span className="truncate">{node.name}</span>
              </button>
            </div>
            {hasKids && isOpen && (
              <FolderTree
                nodes={node.children}
                filter={filter}
                currentFolderId={currentFolderId}
                onOpenFolder={onOpenFolder}
                depth={depth + 1}
              />
            )}
          </div>
        );
      })}
    </div>
  );
}
