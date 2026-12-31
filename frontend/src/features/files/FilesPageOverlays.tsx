// Phase 11B: extracted from FilesPage (300-line budget) — the share modal,
// details drawer and shared FilesModals stack.
import type { File as FileModel } from "../../api/types";
import { toast } from "../../components/Toast";
import DetailsDrawer from "./DetailsDrawer";
import FilesModals from "./FilesModals";
import ShareModal from "../shares/ShareModal";
import type { FilesBrowser } from "./useFilesBrowser";
import type { useFileActions } from "./useFileActions";

type Actions = ReturnType<typeof useFileActions>;

interface FilesPageOverlaysProps {
  a: Actions;
  b: FilesBrowser;
  items: FileModel[];
}

export default function FilesPageOverlays({ a, b, items }: FilesPageOverlaysProps) {
  return (
    <>
      {a.shareTarget && (
        <ShareModal file={a.shareTarget} onClose={() => a.setShareTarget(null)} />
      )}

      {a.detailsTarget && (
        <DetailsDrawer
          file={a.detailsTarget}
          pathLabel={(b.breadcrumbs.length ? "/" + b.breadcrumbs.map((c) => c.name).join("/") + "/" : "/") + a.detailsTarget.name}
          onClose={() => a.setDetailsTarget(null)}
          onPreview={(f: FileModel) => a.setPreviewTarget(f)}
          onDownload={(f) => void a.handleDownload(f)}
          onShare={(f) => a.setShareTarget(f)}
          onRename={(f) => { a.setDetailsTarget(null); a.setModalError(null); a.setNameState({ kind: "rename", file: f }); }}
          onTags={(f) => a.setTagTarget(f)}
          onToggleStar={(f) => void a.toggleStar(f)}
        />
      )}

      <FilesModals
        nameState={a.nameState}
        modalError={a.modalError}
        busy={a.busy}
        onSubmitName={(name) => void a.submitName(name)}
        onCloseName={() => { a.setNameState(null); a.setModalError(null); }}
        moveCopy={a.moveCopy}
        onCloseMoveCopy={() => a.setMoveCopy(null)}
        onDoneMoveCopy={(mode) => {
          a.setMoveCopy(null);
          b.setSelected(new Set());
          b.notifyChanged();
          toast(mode === "move" ? "Moved" : "Copied");
        }}
        tagTarget={a.tagTarget}
        onCloseTags={() => a.setTagTarget(null)}
        onTagsChanged={b.notifyChanged}
        previewTarget={a.previewTarget}
        previewFiles={items.filter((f) => !f.is_folder)}
        onClosePreview={() => a.setPreviewTarget(null)}
        confirm={a.confirm}
        onCloseConfirm={() => a.setConfirm(null)}
        onConfirm={() => void a.runConfirm()}
      />
    </>
  );
}
