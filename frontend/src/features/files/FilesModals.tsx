// All modal dialogs for the Files explorer (mounted only when active):
// name entry (new folder / new note / rename), move-copy, tag manager,
// quick preview, and the custom confirm modal.
import type { File as FileModel } from "../../api/types";
import { ConfirmModal } from "../../components/Modal";
import NameModal from "./NameModal";
import MoveCopyModal from "./MoveCopyModal";
import TagManagerModal from "./TagManagerModal";
import QuickPreviewModal from "./QuickPreviewModal";

export type NameState =
  | { kind: "folder" }
  | { kind: "note"; noteKind: "markdown" | "text" }
  | { kind: "rename"; file: FileModel };

export interface ConfirmState {
  title: string;
  message: string;
  confirmLabel: string;
  run: () => Promise<void>;
}

interface FilesModalsProps {
  nameState: NameState | null;
  modalError: string | null;
  busy: boolean;
  onSubmitName: (name: string) => void;
  onCloseName: () => void;
  moveCopy: { files: FileModel[]; mode: "move" | "copy" } | null;
  onCloseMoveCopy: () => void;
  onDoneMoveCopy: (mode: "move" | "copy") => void;
  tagTarget: FileModel | null;
  onCloseTags: () => void;
  onTagsChanged: () => void;
  previewTarget: FileModel | null;
  previewFiles?: FileModel[];
  onClosePreview: () => void;
  confirm: ConfirmState | null;
  onCloseConfirm: () => void;
  onConfirm: () => void;
}

export default function FilesModals({
  nameState, modalError, busy, onSubmitName, onCloseName,
  moveCopy, onCloseMoveCopy, onDoneMoveCopy,
  tagTarget, onCloseTags, onTagsChanged,
  previewTarget, previewFiles, onClosePreview,
  confirm, onCloseConfirm, onConfirm,
}: FilesModalsProps) {
  return (
    <>
      {nameState && (
        <NameModal
          title={
            nameState.kind === "folder" ? "New folder"
              : nameState.kind === "note"
                ? (nameState.noteKind === "markdown" ? "New markdown note" : "New text note")
                : `Rename "${nameState.file.name}"`
          }
          label={nameState.kind === "folder" ? "Folder name" : nameState.kind === "note" ? "File name" : "New name"}
          initialValue={
            nameState.kind === "note"
              ? (nameState.noteKind === "markdown" ? "Untitled.md" : "Untitled.txt")
              : nameState.kind === "rename" ? nameState.file.name : ""
          }
          submitLabel={nameState.kind === "rename" ? "Rename" : "Create"}
          busy={busy}
          error={modalError}
          onSubmit={onSubmitName}
          onClose={onCloseName}
        />
      )}

      {moveCopy && (
        <MoveCopyModal
          files={moveCopy.files}
          mode={moveCopy.mode}
          onClose={onCloseMoveCopy}
          onDone={() => onDoneMoveCopy(moveCopy.mode)}
        />
      )}

      {tagTarget && (
        <TagManagerModal
          file={tagTarget}
          onClose={onCloseTags}
          onChanged={onTagsChanged}
        />
      )}

      {previewTarget && (
        <QuickPreviewModal file={previewTarget} files={previewFiles} onClose={onClosePreview} />
      )}

      {confirm && (
        <ConfirmModal
          title={confirm.title}
          message={confirm.message}
          confirmLabel={confirm.confirmLabel}
          danger
          busy={busy}
          onClose={onCloseConfirm}
          onConfirm={onConfirm}
        />
      )}
    </>
  );
}
