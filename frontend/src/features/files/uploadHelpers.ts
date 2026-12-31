// Upload + download helpers for the Files explorer. Folder upload creates
// the real folder hierarchy first, then streams each file through the
// chunked uploader store (5 MB chunks, zero RAM buffering). Errors bubble
// up (and are also toasted by the uploader store) — never swallowed.
import * as filesApi from "../../api/files";
import { addFiles } from "../../stores/uploads";

function notify() {
  window.dispatchEvent(new Event("aetherdrive:files-changed"));
}

/** Copy the FileList synchronously (before the input value is reset). */
export async function uploadPlainFiles(list: FileList | File[], parentId: string | null) {
  const files = Array.from(list);
  if (files.length === 0) return;
  const target = parentId || null;
  await addFiles(files, target);
  notify();
}

async function findExistingFolder(parentId: string | null, name: string): Promise<string | null> {
  const listing = await filesApi.listFiles({ parent_id: parentId, type: "folder", limit: 500 });
  const hit = listing.items.find(
    (i) => i.is_folder && i.name.toLowerCase() === name.toLowerCase(),
  );
  return hit ? hit.id : null;
}

export async function uploadFolderTree(list: FileList | File[], baseParent: string | null) {
  const files = Array.from(list);
  if (files.length === 0) return;
  const base = baseParent || null;
  const folderIds = new Map<string, string | null>([["", base]]);

  for (const file of files) {
    const rel = file.webkitRelativePath || file.name;
    const parts = rel.split("/").filter(Boolean);
    parts.pop(); // drop filename → directory segments
    let path = "";
    let parent = base;
    for (const part of parts) {
      const next = path ? `${path}/${part}` : part;
      if (!folderIds.has(next)) {
        let id: string | null = null;
        try {
          const created = await filesApi.createFolder({ parent_id: parent, name: part });
          id = created.id;
        } catch {
          id = await findExistingFolder(parent, part).catch(() => null);
        }
        if (id) folderIds.set(next, id);
      }
      const resolved = folderIds.get(next);
      if (resolved) parent = resolved;
      path = next;
    }
    const target = folderIds.get(parts.join("/")) ?? base;
    await addFiles([file], target);
  }
  notify();
}

async function saveZipResponse(res: Response, filename: string) {
  if (!res.ok) {
    let msg = `ZIP export failed (HTTP ${res.status})`;
    try {
      const j = await res.json();
      if (j?.error?.message) msg = j.error.message;
    } catch { /* non-JSON */ }
    throw new Error(msg);
  }
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export async function downloadZipIds(ids: string[], filename = "aetherdrive-export.zip") {
  const res = await fetch("/api/v1/files/download-zip", {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ids }),
  });
  await saveZipResponse(res, filename);
}

/** Phase 11B: streaming zip.Store archive over mixed file + folder ids. */
export async function downloadBulkZip(
  fileIds: string[], folderIds: string[], filename = "aetherdrive-export.zip",
) {
  const res = await fetch("/api/v1/files/bulk/download", {
    method: "POST",
    credentials: "include",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ file_ids: fileIds, folder_ids: folderIds, archive_name: filename }),
  });
  await saveZipResponse(res, filename);
}

export function triggerDownload(url: string) {
  const a = document.createElement("a");
  a.href = url;
  a.rel = "noopener";
  document.body.appendChild(a);
  a.click();
  a.remove();
}
