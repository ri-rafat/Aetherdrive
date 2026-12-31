// Data + filter + selection state for the Files explorer. Loads listings
// from /api/v1/files, tags from /api/v1/tags, and reloads on the global
// "aetherdrive:files-changed" event (mutations + finished uploads).
import { useCallback, useEffect, useState } from "react";
import * as filesApi from "../../api/files";
import type { ListFilesParams } from "../../api/files";
import type { BreadcrumbCrumb, File as FileModel, Summary, Tag } from "../../api/types";
import { authActions } from "../../stores/auth";
import { errMessage } from "./fileIcons";

export type FilesNavId = "all" | "recent" | "favorites" | "tags" | "shares" | "trash";

export function useFilesBrowser(navItem: FilesNavId, currentFolderId: string | null) {
  const [items, setItems] = useState<FileModel[]>([]);
  const [breadcrumbs, setBreadcrumbs] = useState<BreadcrumbCrumb[]>([]);
  const [summary, setSummary] = useState<Summary>({ folder_count: 0, file_count: 0, total_bytes: 0 });
  const [trashCount, setTrashCount] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [typeFilter, setTypeFilter] = useState("");
  const [modifiedFilter, setModifiedFilter] = useState("");
  const [tagFilter, setTagFilter] = useState("");
  const [sort, setSort] = useState<"name" | "size" | "updated_at">("name");
  const [order, setOrder] = useState<"asc" | "desc">("asc");
  const [layout, setLayout] = useState<"list" | "grid">("list");
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [anchorId, setAnchorId] = useState<string | null>(null);
  const [tags, setTags] = useState<Tag[]>([]);
  const [reloadTick, setReloadTick] = useState(0);

  const isTrash = navItem === "trash";
  const isShares = navItem === "shares";
  const isAllView = navItem === "all";
  const view =
    navItem === "recent" ? "recent" : navItem === "favorites" ? "favorites"
      : isTrash ? "trash" : "all";
  const scopedParent = navItem === "all" || navItem === "tags" ? currentFolderId : null;

  const notifyChanged = useCallback(() => {
    window.dispatchEvent(new Event("aetherdrive:files-changed"));
  }, []);

  const loadTags = useCallback(async () => {
    try {
      const data = await filesApi.listTags();
      setTags(data.tags);
    } catch { /* keep current tag list */ }
  }, []);

  const loadFiles = useCallback(async () => {
    if (isShares) { setLoading(false); return; }
    setLoading(true);
    setError(null);
    try {
      const data = await filesApi.listFiles({
        parent_id: scopedParent,
        view: view as ListFilesParams["view"],
        type: (typeFilter || undefined) as ListFilesParams["type"],
        modified: (modifiedFilter || undefined) as ListFilesParams["modified"],
        tag_id: tagFilter || undefined,
        sort, order,
      });
      setItems(data.items);
      setBreadcrumbs(data.breadcrumbs);
      setSummary(data.summary);
      setTrashCount(data.trash_count);
      setSelected((prev) => new Set(data.items.filter((i) => prev.has(i.id)).map((i) => i.id)));
    } catch (e) {
      setError(errMessage(e, "Failed to load files"));
    } finally {
      setLoading(false);
    }
  }, [isShares, view, scopedParent, typeFilter, modifiedFilter, tagFilter, sort, order, reloadTick]);

  useEffect(() => { void loadFiles(); }, [loadFiles]);

  useEffect(() => {
    void loadTags();
    const onChanged = () => {
      setReloadTick((t) => t + 1);
      void loadTags();
      void authActions.refreshMe();
    };
    window.addEventListener("aetherdrive:files-changed", onChanged);
    return () => window.removeEventListener("aetherdrive:files-changed", onChanged);
  }, [loadTags]);

  useEffect(() => { setSelected(new Set()); }, [navItem, currentFolderId]);

  const toggleSelect = (id: string, checked: boolean) =>
    setSelected((prev) => {
      const next = new Set(prev);
      if (checked) next.add(id); else next.delete(id);
      return next;
    });

  const toggleAll = (checked: boolean) =>
    setSelected(checked ? new Set(items.map((i) => i.id)) : new Set());

  // Phase 11B: Ctrl/Cmd+Click toggles, Shift+Click selects the inclusive
  // range from the last anchor item in the current listing order.
  const handleModifierSelect = (
    id: string,
    mod: { ctrlKey?: boolean; metaKey?: boolean; shiftKey?: boolean },
  ) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (mod.shiftKey && anchorId) {
        const order = items.map((i) => i.id);
        const from = order.indexOf(anchorId);
        const to = order.indexOf(id);
        if (from >= 0 && to >= 0) {
          const lo = Math.min(from, to);
          const hi = Math.max(from, to);
          for (let i = lo; i <= hi; i++) next.add(order[i]);
        } else next.add(id);
      } else if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
    setAnchorId(id);
  };

  const onSort = (field: "name" | "size" | "updated_at") => {
    if (sort === field) setOrder((o) => (o === "asc" ? "desc" : "asc"));
    else { setSort(field); setOrder(field === "name" ? "asc" : "desc"); }
  };

  return {
    items, breadcrumbs, summary, trashCount, loading, error, tags,
    selected, setSelected, toggleSelect, toggleAll, handleModifierSelect,
    typeFilter, setTypeFilter, modifiedFilter, setModifiedFilter, tagFilter, setTagFilter,
    sort, order, onSort, layout, setLayout,
    isTrash, isShares, isAllView, scopedParent, notifyChanged,
  };
}

export type FilesBrowser = ReturnType<typeof useFilesBrowser>;
