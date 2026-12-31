// File action handlers for the Files explorer: create/rename/star/download/
// trash/restore/bulk operations plus per-row action wiring. All network
// mutations go through /api/v1/files/* and dispatch files-changed on success.
import { useState } from "react";
import * as filesApi from "../../api/files";
import type { File as FileModel } from "../../api/types";
import { toast } from "../../components/Toast";
import type { FileActionHandlers } from "./FileActions";
import type { FilesBrowser } from "./useFilesBrowser";
import { errMessage } from "./fileIcons";
import type { ConfirmState, NameState } from "./FilesModals";
import { downloadBulkZip, downloadZipIds, triggerDownload } from "./uploadHelpers";
import { readFilePrefs } from "../../stores/filePrefs";

const extOf = (name: string) => {
  const i = name.lastIndexOf(".");
  return i > 0 ? name.slice(i).toLowerCase() : "";
};

export function useFileActions(
  browser: FilesBrowser,
  parentForCreate: string | null,
  onFolderChange: (id: string | null) => void,
) {
  const [nameState, setNameState] = useState<NameState | null>(null);
  const [modalError, setModalError] = useState<string | null>(null);
  const [moveCopy, setMoveCopy] = useState<{ files: FileModel[]; mode: "move" | "copy" } | null>(null);
  const [tagTarget, setTagTarget] = useState<FileModel | null>(null);
  const [detailsTarget, setDetailsTarget] = useState<FileModel | null>(null);
  const [previewTarget, setPreviewTarget] = useState<FileModel | null>(null);
  const [shareTarget, setShareTarget] = useState<FileModel | null>(null);
  const [confirm, setConfirm] = useState<ConfirmState | null>(null);
  const [busy, setBusy] = useState(false);
  const [downloadBusy, setDownloadBusy] = useState(false);

  const submitName = async (name: string) => {
    if (!nameState) return;
    setBusy(true);
    setModalError(null);
    try {
      if (nameState.kind === "folder") {
        await filesApi.createFolder({ parent_id: parentForCreate, name });
        toast(`Folder "${name}" created`);
      } else if (nameState.kind === "note") {
        await filesApi.createNote({ parent_id: parentForCreate, name, kind: nameState.noteKind });
        toast(`Note "${name}" created`);
      } else {
        await renameFile(nameState.file, name);
      }
      setNameState(null);
      browser.notifyChanged();
    } catch (e) {
      setModalError(errMessage(e, "Action failed"));
    } finally {
      setBusy(false);
    }
  };

  const renameFile = async (file: FileModel, name: string) => {
    // Phase 5C preference: confirm before a rename changes the extension.
    if (readFilePrefs().warnExtensionChange && extOf(file.name) !== extOf(name)) {
      const ok = window.confirm(
        `"${file.name}" will become "${name}" — the file extension changes. Continue?`,
      );
      if (!ok) throw new Error("cancelled");
    }
    await filesApi.patchFile(file.id, { name });
    if (detailsTarget?.id === file.id) setDetailsTarget(null);
    toast("Renamed");
  };

  const toggleStar = async (f: FileModel) => {
    try {
      await filesApi.patchFile(f.id, { is_starred: !f.is_starred });
      setDetailsTarget((prev) => (prev && prev.id === f.id ? { ...prev, is_starred: !prev.is_starred } : prev));
      browser.notifyChanged();
    } catch (e) {
      toast(errMessage(e, "Star update failed"), "error");
    }
  };

  const handleDownload = async (f: FileModel) => {
    try {
      if (f.is_folder) await downloadZipIds([f.id], `${f.name}.zip`);
      else triggerDownload(filesApi.downloadUrl(f.id));
    } catch (e) {
      toast(errMessage(e, "Download failed"), "error");
    }
  };

  const handleRestore = async (f: FileModel) => {
    try {
      await filesApi.restoreFile(f.id);
      toast("Restored");
      browser.notifyChanged();
    } catch (e) {
      toast(errMessage(e, "Restore failed"), "error");
    }
  };

  const askConfirm = (title: string, message: string, confirmLabel: string, run: () => Promise<void>) =>
    setConfirm({ title, message, confirmLabel, run });

  const runConfirm = async () => {
    if (!confirm) return;
    setBusy(true);
    try {
      await confirm.run();
      setConfirm(null);
    } catch (e) {
      toast(errMessage(e, "Action failed"), "error");
    } finally {
      setBusy(false);
    }
  };

  const selectedItems = browser.items.filter((i) => browser.selected.has(i.id));
  const ids = selectedItems.map((i) => i.id);
  const splitIds = () => ({
    file_ids: selectedItems.filter((i) => !i.is_folder).map((i) => i.id),
    folder_ids: selectedItems.filter((i) => i.is_folder).map((i) => i.id),
  });

  const bulkDownload = () => {
    if (!selectedItems.length || downloadBusy) return;
    setDownloadBusy(true);
    const { file_ids, folder_ids } = splitIds();
    void downloadBulkZip(file_ids, folder_ids)
      .then(() => toast("ZIP export started"))
      .catch((e) => toast(errMessage(e, "ZIP failed"), "error"))
      .finally(() => setDownloadBusy(false));
  };

  const bulkStar = () => {
    if (!selectedItems.length) return;
    void filesApi.bulkStar({ ...splitIds(), starred: true })
      .then(() => { browser.notifyChanged(); toast("Added to favorites"); })
      .catch((e) => toast(errMessage(e), "error"));
  };

  const bulkRestore = () => {
    if (!ids.length) return;
    void filesApi.bulkFiles({ action: "restore", ids })
      .then(() => { browser.setSelected(new Set()); browser.notifyChanged(); toast("Restored"); })
      .catch((e) => toast(errMessage(e), "error"));
  };

  const bulkDelete = () => {
    if (!ids.length) return;
    if (browser.isTrash) {
      askConfirm(
        `Delete ${ids.length} item${ids.length === 1 ? "" : "s"} permanently?`,
        "This cannot be undone.",
        "Delete forever",
        async () => {
          await filesApi.bulkFiles({ action: "delete_permanent", ids });
          browser.setSelected(new Set());
          browser.notifyChanged();
          toast("Deleted permanently");
        },
      );
    } else {
      const run = async () => {
        await filesApi.bulkTrash(splitIds());
        browser.setSelected(new Set());
        browser.notifyChanged();
        toast("Moved to Trash");
      };
      if (readFilePrefs().warnBeforeDelete) {
        askConfirm(
          `Move ${ids.length} item${ids.length === 1 ? "" : "s"} to Trash?`,
          "You can restore them from Deleted files.",
          "Move to Trash",
          run,
        );
      } else {
        void run();
      }
    }
  };

  const actions: FileActionHandlers = {
    onOpenFolder: (f) => onFolderChange(f.id),
    onPreview: (f) => setPreviewTarget(f),
    onDownload: (f) => void handleDownload(f),
    onShare: (f) => setShareTarget(f),
    onRename: (f) => { setModalError(null); setNameState({ kind: "rename", file: f }); },
    onMoveCopy: (f, mode) => setMoveCopy({ files: [f], mode }),
    onTags: (f) => setTagTarget(f),
    onDetails: (f) => setDetailsTarget(f),
    onToggleStar: (f) => void toggleStar(f),
    onTrash: (f) => {
      const run = async () => {
        await filesApi.deleteFile(f.id);
        browser.notifyChanged();
        toast("Moved to Trash");
      };
      if (readFilePrefs().warnBeforeDelete) {
        askConfirm(
          `Move "${f.name}" to Trash?`,
          "You can restore it from Deleted files.",
          "Move to Trash",
          run,
        );
      } else {
        void run();
      }
    },
    onRestore: (f) => void handleRestore(f),
    onPermanentDelete: (f) => askConfirm(
      `Delete "${f.name}" permanently?`,
      "This cannot be undone.",
      "Delete forever",
      async () => {
        await filesApi.deleteFile(f.id, true);
        if (detailsTarget?.id === f.id) setDetailsTarget(null);
        browser.notifyChanged();
        toast("Deleted permanently");
      },
    ),
  };

  const onEmptyTrash = () =>
    askConfirm("Empty Trash?", "All deleted items will be permanently removed.", "Empty Trash", async () => {
      await filesApi.emptyTrash();
      browser.setSelected(new Set());
      browser.notifyChanged();
      toast("Trash emptied");
    });

  return {
    nameState, setNameState, modalError, setModalError, moveCopy, setMoveCopy,
    tagTarget, setTagTarget, detailsTarget, setDetailsTarget,
    previewTarget, setPreviewTarget, shareTarget, setShareTarget, confirm, setConfirm, busy,
    submitName, toggleStar, handleDownload, actions, onEmptyTrash, runConfirm,
    bulk: { selectedItems, bulkDownload, bulkStar, bulkRestore, bulkDelete, downloadBusy },
  };
}
