// PublicPreview — safe inline preview for a single public-shared file
// (images/audio/video/PDF/text only). Streams from the token-scoped
// download endpoint with inline=1; no HTML is ever rendered.
import { useEffect, useState } from "react";
import * as sharesApi from "../../api/shares";

export default function PublicPreview({ mime, token, name }: { mime: string; token: string; name: string }) {
  const url = sharesApi.publicDownloadUrl(token, "", true);
  if (mime.startsWith("image/")) {
    return <img src={url} alt={name} className="mt-4 w-full rounded-xl border border-subtle max-h-64 object-contain bg-canvas/40" />;
  }
  if (mime.startsWith("audio/")) {
    return <audio controls src={url} className="mt-4 w-full" aria-label={name} />;
  }
  if (mime.startsWith("video/")) {
    return <video controls src={url} className="mt-4 w-full rounded-xl border border-subtle max-h-64" aria-label={name} />;
  }
  if (mime === "application/pdf") {
    return <iframe src={url} title={name} className="mt-4 w-full h-64 rounded-xl border border-subtle" />;
  }
  if (mime.startsWith("text/")) {
    return (
      <pre className="mt-4 max-h-48 overflow-auto rounded-xl border border-subtle bg-canvas/40 px-3.5 py-2.5 text-[12px] text-secondary whitespace-pre-wrap">
        <TextPreview url={url} />
      </pre>
    );
  }
  return null;
}

function TextPreview({ url }: { url: string }) {
  const [text, setText] = useState("");
  useEffect(() => {
    let alive = true;
    fetch(url)
      .then((r) => r.text())
      .then((t) => { if (alive) setText(t.slice(0, 4000)); })
      .catch(() => { /* preview is best-effort */ });
    return () => { alive = false; };
  }, [url]);
  return <>{text || "Loading preview…"}</>;
}
