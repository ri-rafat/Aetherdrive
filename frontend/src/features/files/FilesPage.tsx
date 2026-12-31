// FilesPage — real file browser (/files, /uploads, /tags). Hidden file inputs
// are ALWAYS mounted at this stable root so uploads/drag-drop reliably enqueue.
import {
  useEffect, useMemo, useRef, useState,
  type ChangeEvent, type DragEvent, type MouseEvent,
} from "react";
import { UploadCloud } from "lucide-react";
import type { File as FileModel } from "../../api/types";
import { toast } from "../../components/Toast";
import FileToolbar from "./FileToolbar";
import BulkActionBar from "./BulkActionBar";
import FileTable from "./FileTable";
import FileGrid from "./FileGrid";
import EmptyFolderState from "./EmptyFolderState";
import FilesPageOverlays from "./FilesPageOverlays";
import FileContextMenu, { type ContextMenuState } from "./FileContextMenu";
import SharesPage from "../shares/SharesPage";
import { errMessage } from "./fileIcons";
import { useFilesBrowser, type FilesNavId } from "./useFilesBrowser";
import { useFileActions } from "./useFileActions";
import { useFilesShortcuts } from "./useFilesShortcuts";
import { applyFilePrefs } from "./applyFilePrefs";
import { useFilePrefs } from "../../stores/filePrefs";
import { uploadPlainFiles } from "./uploadHelpers";
import { walkDataTransfer, walkFileList } from "../../utils/folderWalk";
import { enqueueWalked } from "../../stores/uploadsBatch";
import QuickAccessStrip from "./QuickAccessStrip";
import TrashRetentionNotice from "./TrashRetentionNotice";

export type { FilesNavId } from "./useFilesBrowser";

interface FilesPageProps {
  navItem: FilesNavId;
  currentFolderId: string | null;
  onFolderChange: (id: string | null) => void;
}

const TITLES: Record<FilesNavId, string> = {
  all: "My Files", recent: "Recent", favorites: "Favorites",
  tags: "Tags", shares: "Shares", trash: "Deleted files",
};

export default function FilesPage({
  navItem,
  currentFolderId,
  onFolderChange,
}: FilesPageProps) {
  const b = useFilesBrowser(navItem, currentFolderId);
  const a = useFileActions(b, b.scopedParent, onFolderChange);
  const prefs = useFilePrefs();
  const items = useMemo(() => applyFilePrefs(b.items, prefs), [b.items, prefs]);
  const [dragOver, setDragOver] = useState(false);
  const [ctxMenu, setCtxMenu] = useState<ContextMenuState | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);
  const folderInputRef = useRef<HTMLInputElement>(null);

  const openContextMenu = (f: FileModel, e: MouseEvent) => {
    e.preventDefault();
    const bulk = b.selected.has(f.id) && b.selected.size > 1;
    if (!bulk) b.setSelected(new Set([f.id]));
    setCtxMenu({ x: e.clientX, y: e.clientY, file: f, bulk });
  };
  const onModifierSelect = (f: FileModel, e: MouseEvent) => b.handleModifierSelect(f.id, e);

  // Folder picker needs the non-standard directory attributes.
  useEffect(() => {
    const el = folderInputRef.current;
    if (!el) return;
    el.setAttribute("webkitdirectory", "");
    el.setAttribute("directory", "");
  }, []);

  useEffect(() => { a.setDetailsTarget(null); }, [navItem, currentFolderId]); // eslint-disable-line react-hooks/exhaustive-deps

  // Command palette "Create Folder" asks the explorer to open the modal.
  useEffect(() => {
    const onNewFolder = () => { a.setModalError(null); a.setNameState({ kind: "folder" }); };
    window.addEventListener("aetherdrive:new-folder", onNewFolder);
    return () => window.removeEventListener("aetherdrive:new-folder", onNewFolder);
  }, [a]);

  useFilesShortcuts({
    b, a, items,
    onFolderChange,
    onLayoutToggle: () => b.setLayout(b.layout === "list" ? "grid" : "list"),
  });

  const pickFiles = () => fileInputRef.current?.click();
  const pickFolder = () => folderInputRef.current?.click();

  const handleOpenFile = (f: FileModel) => {
    if (f.is_folder) onFolderChange(f.id);
    else a.setPreviewTarget(f);
  };

  const onUploadFiles = (fl: FileList) => {
    void uploadPlainFiles(fl, b.scopedParent).catch((e) => toast(errMessage(e, "Upload failed"), "error"));
  };
  const onUploadFolder = (fl: FileList) => {
    const walked = walkFileList(fl);
    void enqueueWalked(walked.files, b.scopedParent).catch((e) => toast(errMessage(e, "Folder upload failed"), "error"));
  };
  const onFilesChange = (e: ChangeEvent<HTMLInputElement>) => {
    const fl = e.target.files;
    if (fl && fl.length) onUploadFiles(fl);
    e.target.value = ""; // allow re-uploading the same file
  };
  const onFolderChangeInput = (e: ChangeEvent<HTMLInputElement>) => {
    const fl = e.target.files;
    if (fl && fl.length) onUploadFolder(fl);
    e.target.value = "";
  };

  const onDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setDragOver(false);
    if (b.isShares || b.isTrash) return;
    void walkDataTransfer(e.dataTransfer)
      .then((walked) => enqueueWalked(walked.files, b.scopedParent))
      .catch((err) => toast(errMessage(err, "Upload failed"), "error"));
  };

  return (
    <div
      className="h-full flex flex-col min-w-0 relative"
      onDragOver={(e) => {
        if (!b.isShares && !b.isTrash && e.dataTransfer.types.includes("Files")) {
          e.preventDefault();
          setDragOver(true);
        }
      }}
      onDragLeave={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setDragOver(false);
      }}
      onDrop={onDrop}
    >
      {b.isShares ? (
        <SharesPage />
      ) : (
        <>
          <FileToolbar
            title={TITLES[navItem]}
            isAllView={b.isAllView}
            isTrash={b.isTrash}
            breadcrumbs={b.breadcrumbs}
            trashCount={b.trashCount}
            canCreate={!b.isTrash}
            showFilters={!b.isTrash}
            typeFilter={b.typeFilter}
            modifiedFilter={b.modifiedFilter}
            tagFilter={b.tagFilter}
            tags={b.tags}
            layout={b.layout}
            onNavigateFolder={(id) => onFolderChange(id)}
            onTypeFilter={b.setTypeFilter}
            onModifiedFilter={b.setModifiedFilter}
            onTagFilter={b.setTagFilter}
            onLayout={b.setLayout}
            onPickFiles={pickFiles}
            onPickFolder={pickFolder}
            onNewFolder={() => { a.setModalError(null); a.setNameState({ kind: "folder" }); }}
            onNewNote={(noteKind) => { a.setModalError(null); a.setNameState({ kind: "note", noteKind }); }}
            onEmptyTrash={a.onEmptyTrash}
          />

          {a.bulk.selectedItems.length > 0 && (
            <BulkActionBar
              count={a.bulk.selectedItems.length}
              isTrash={b.isTrash}
              busy={a.bulk.downloadBusy}
              onDownloadZip={a.bulk.bulkDownload}
              onMove={() => a.setMoveCopy({ files: a.bulk.selectedItems, mode: "move" })}
              onStar={a.bulk.bulkStar}
              onRestore={a.bulk.bulkRestore}
              onDelete={a.bulk.bulkDelete}
              onClear={() => b.setSelected(new Set())}
            />
          )}

          {b.error && (
            <div className="mx-5 mt-3 rounded-lg bg-danger/10 border border-danger/20 px-3 py-2 text-[13px] text-danger">
              {b.error}
            </div>
          )}

          <div className="flex-1 overflow-y-auto overflow-x-hidden px-5 py-4">
            {b.isTrash && <TrashRetentionNotice />}
            {prefs.showQuickAccessStrip && b.isAllView && !b.isTrash && (
              <QuickAccessStrip onOpen={handleOpenFile} />
            )}
            {b.loading ? (
              <p className="text-[13.5px] text-secondary animate-pulse">Loading files…</p>
            ) : b.items.length === 0 ? (
              b.isAllView && !b.isTrash ? (
                <EmptyFolderState
                  onUpload={pickFiles}
                  onNewFolder={() => { a.setModalError(null); a.setNameState({ kind: "folder" }); }}
                />
              ) : (
                <div className="card rounded-panel py-12 px-4 text-center">
                  <h3 className="text-[15px] font-semibold">
                    {b.isTrash ? "Trash is empty" : "Nothing here yet"}
                  </h3>
                  <p className="text-[13px] text-secondary mt-1.5">
                    {b.isTrash ? "Deleted items will appear here." : "Use + New or drag and drop files to upload."}
                  </p>
                </div>
              )
            ) : b.layout === "list" ? (
              <FileTable
                items={items}
                summary={b.summary}
                selected={b.selected}
                isTrash={b.isTrash}
                sort={b.sort}
                order={b.order}
                onSort={b.onSort}
                onToggleSelect={b.toggleSelect}
                onToggleAll={b.toggleAll}
                onOpenFolder={(id) => onFolderChange(id)}
                onPreview={(f) => a.setPreviewTarget(f)}
                onContextMenu={openContextMenu}
                onModifierSelect={onModifierSelect}
                handlers={a.actions}
              />
            ) : (
              <FileGrid
                items={items}
                summary={b.summary}
                selected={b.selected}
                isTrash={b.isTrash}
                onToggleSelect={b.toggleSelect}
                onOpenFolder={(id) => onFolderChange(id)}
                onPreview={(f) => a.setPreviewTarget(f)}
                onContextMenu={openContextMenu}
                onModifierSelect={onModifierSelect}
                handlers={a.actions}
              />
            )}
          </div>
        </>
      )}

      {dragOver && !b.isShares && !b.isTrash && (
        <div className="pointer-events-none absolute inset-0 z-30 rounded-2xl border-2 border-dashed border-accent bg-accent/10 grid place-items-center">
          <div className="flex items-center gap-2 px-4 py-2 rounded-full bg-elevated shadow-pop text-[13px] text-primary">
            <UploadCloud size={15} className="text-accent" />
            Drop files here to upload to {b.breadcrumbs.length ? b.breadcrumbs[b.breadcrumbs.length - 1].name : "All files"}
          </div>
        </div>
      )}

      <FilesPageOverlays a={a} b={b} items={items} />

      {ctxMenu && (
        <FileContextMenu
          menu={ctxMenu}
          isTrash={b.isTrash}
          selectedCount={a.bulk.selectedItems.length}
          handlers={a.actions}
          onBulkDownload={a.bulk.bulkDownload}
          onBulkMove={() => a.setMoveCopy({ files: a.bulk.selectedItems, mode: "move" })}
          onBulkStar={a.bulk.bulkStar}
          onBulkDelete={a.bulk.bulkDelete}
          onBulkRestore={a.bulk.bulkRestore}
          onClose={() => setCtxMenu(null)}
        />
      )}

      {/* Stable root-mounted file inputs — never inside the "+ New" dropdown */}
      <input
        ref={fileInputRef}
        data-upload-input="files"
        type="file"
        multiple
        className="hidden"
        onChange={onFilesChange}
      />
      <input
        ref={folderInputRef}
        data-upload-input="folder"
        type="file"
        multiple
        className="hidden"
        onChange={onFolderChangeInput}
      />
    </div>
  );
}
