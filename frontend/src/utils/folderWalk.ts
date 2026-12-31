// Recursive directory walking for drag-and-drop + webkitdirectory inputs.
export interface WalkedFile {
  file: File;
  relativeDir: string;
  relativePath: string;
}

export interface WalkResult {
  files: WalkedFile[];
  dirs: string[];
}

type FsEntry = FileSystemEntry & {
  createReader?: () => FileSystemDirectoryReader;
};

function entryReadAll(reader: FileSystemDirectoryReader): Promise<FileSystemEntry[]> {
  return new Promise((resolve, reject) => {
    const out: FileSystemEntry[] = [];
    const read = () => reader.readEntries((batch) => {
      if (batch.length === 0) { resolve(out); return; }
      out.push(...batch);
      read();
    }, reject);
    read();
  });
}

function entryFile(entry: FileSystemFileEntry): Promise<File> {
  return new Promise((resolve, reject) => entry.file(resolve, reject));
}

async function walkEntry(entry: FsEntry, parentDir: string, out: WalkResult, dirs: Set<string>): Promise<void> {
  if (entry.isFile) {
    const file = await entryFile(entry as FileSystemFileEntry);
    const relativePath = parentDir ? `${parentDir}/${file.name}` : file.name;
    out.files.push({ file, relativeDir: parentDir, relativePath });
    return;
  }
  const dirName = entry.name;
  const dirPath = parentDir ? `${parentDir}/${dirName}` : dirName;
  dirs.add(dirPath);
  const reader = (entry as FsEntry).createReader?.();
  if (!reader) return;
  const children = await entryReadAll(reader);
  for (const child of children) {
    await walkEntry(child as FsEntry, dirPath, out, dirs);
  }
}

/** Walk a DataTransfer synchronously captured before any await. */
export async function walkDataTransfer(dt: DataTransfer): Promise<WalkResult> {
  const out: WalkResult = { files: [], dirs: [] };
  const dirs = new Set<string>();
  const entries: FsEntry[] = [];
  const items = Array.from(dt.items || []);
  for (const item of items) {
    if (item.kind !== "file") continue;
    const entry = (item as DataTransferItem & { webkitGetAsEntry?: () => FsEntry | null }).webkitGetAsEntry?.();
    if (entry) entries.push(entry);
  }
  if (entries.length === 0) {
    const files = Array.from(dt.files || []);
    out.files = files.map((file) => ({
      file, relativeDir: "", relativePath: file.name,
    }));
    return out;
  }
  for (const entry of entries) await walkEntry(entry, "", out, dirs);
  out.dirs = Array.from(dirs).sort((a, b) => a.split("/").length - b.split("/").length || a.localeCompare(b));
  return out;
}

/** Parse a webkitdirectory <input type=file> selection. */
export function walkFileList(list: FileList | File[]): WalkResult {
  const out: WalkResult = { files: [], dirs: [] };
  const dirs = new Set<string>();
  for (const file of Array.from(list)) {
    const rel = (file as File & { webkitRelativePath?: string }).webkitRelativePath || file.name;
    const parts = rel.split("/").filter(Boolean);
    parts.pop();
    const relativeDir = parts.join("/");
    let cur = "";
    for (const part of parts) {
      cur = cur ? `${cur}/${part}` : part;
      dirs.add(cur);
    }
    out.files.push({ file, relativeDir, relativePath: rel });
  }
  out.dirs = Array.from(dirs).sort((a, b) => a.split("/").length - b.split("/").length || a.localeCompare(b));
  return out;
}
