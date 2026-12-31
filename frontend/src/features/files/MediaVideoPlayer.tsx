// Phase 9B — zero-server-load video & audio player.
// Native formats stream straight from /download?inline=1 (browser GPU decode,
// HTTP 206). Exotic formats (or a codec error) mint a 15-minute signed stream
// token and show a friendly external-player card.
import { useEffect, useRef, useState } from "react";
import { Copy, Download, ExternalLink, PlayCircle } from "lucide-react";
import { createStreamToken, downloadUrl } from "../../api/files";
import type { File as FileModel } from "../../api/types";

const EXOTIC = /\.(mkv|avi|wmv|flv|ts|vob|3gp)$/i;
const AUDIO = /\.(mp3|wav|ogg|m4a|flac|aac|opus)$/i;
const SPEEDS = [0.75, 1, 1.25, 1.5, 2];

const BTN =
  "ad-press inline-flex items-center justify-center gap-2 h-10 px-4 rounded-lg text-[13px] font-semibold transition-colors";

export default function MediaVideoPlayer({ file }: { file: FileModel }) {
  const isAudio = AUDIO.test(file.name) || file.mime_type.startsWith("audio/");
  const [external, setExternal] = useState(() => EXOTIC.test(file.name));
  const [streamUrl, setStreamUrl] = useState("");
  const [tokenErr, setTokenErr] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const mediaRef = useRef<HTMLVideoElement & HTMLAudioElement>(null);
  const nativeSrc = downloadUrl(file.id, true);

  useEffect(() => {
    setExternal(EXOTIC.test(file.name));
    setStreamUrl("");
    setTokenErr(null);
  }, [file.id, file.name]);

  // Mint the signed direct stream URL as soon as the external card is needed.
  useEffect(() => {
    if (!external) return;
    let alive = true;
    createStreamToken(file.id)
      .then((t) => { if (alive) setStreamUrl(t.stream_path); })
      .catch((e: Error) => { if (alive) setTokenErr(e.message); });
    return () => { alive = false; };
  }, [external, file.id]);

  // Keyboard shortcuts: Space play/pause, ←/→ seek ±5s, F fullscreen, M mute.
  useEffect(() => {
    if (external) return;
    const onKey = (e: KeyboardEvent) => {
      const el = mediaRef.current;
      if (!el) return;
      const tag = (e.target as HTMLElement)?.tagName;
      if (tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT") return;
      if (e.key === " ") { e.preventDefault(); if (el.paused) void el.play(); else el.pause(); }
      else if (e.key === "ArrowLeft") { e.preventDefault(); el.currentTime = Math.max(0, el.currentTime - 5); }
      else if (e.key === "ArrowRight") { e.preventDefault(); el.currentTime = Math.min(el.duration || 1e9, el.currentTime + 5); }
      else if (e.key.toLowerCase() === "f") { void el.requestFullscreen?.().catch(() => {}); }
      else if (e.key.toLowerCase() === "m") { el.muted = !el.muted; }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [external]);

  const setSpeed = (v: number) => {
    if (mediaRef.current) mediaRef.current.playbackRate = v;
    setSpeedState(v);
  };
  const [speedState, setSpeedState] = useState(1);

  const fullUrl = streamUrl ? window.location.origin + streamUrl : "";
  const copyUrl = async () => {
    if (!fullUrl) return;
    try { await navigator.clipboard.writeText(fullUrl); setCopied(true); setTimeout(() => setCopied(false), 1600); }
    catch { /* clipboard unavailable */ }
  };

  if (external) {
    return (
      <div
        className="flex-1 min-h-0 grid place-items-center px-5"
        data-media-external-card="true"
      >
        <div className="w-full max-w-md rounded-2xl border border-white/10 bg-white/[0.04] p-6 text-center space-y-4">
          <div className="mx-auto w-12 h-12 rounded-full bg-white/10 grid place-items-center text-white">
            <PlayCircle size={24} strokeWidth={1.7} />
          </div>
          <div className="space-y-1.5">
            <h3 className="text-[16px] font-semibold text-white">
              This video format plays best in a desktop or mobile player
            </h3>
            <p className="text-[13px] text-white/65 leading-relaxed">
              Stream it directly at full quality with zero load on your server.
            </p>
          </div>
          {tokenErr ? (
            <p className="text-[12.5px] text-rose-300">Stream link failed — {tokenErr}</p>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1">
              <a
                href={fullUrl ? `vlc://${fullUrl}` : "#"}
                onClick={(e) => { if (!fullUrl) e.preventDefault(); }}
                className={`${BTN} bg-white text-slate-900 hover:bg-white/90`}
                data-external-vlc="true"
              >
                <ExternalLink size={15} strokeWidth={1.9} /> Open in VLC
              </a>
              <button
                type="button"
                onClick={() => void copyUrl()}
                disabled={!fullUrl}
                className={`${BTN} bg-white/10 text-white hover:bg-white/20 disabled:opacity-50`}
                data-external-copy="true"
              >
                <Copy size={15} strokeWidth={1.9} /> {copied ? "Copied!" : "Copy Direct Stream URL"}
              </button>
              <a
                href={downloadUrl(file.id)}
                className={`${BTN} bg-white/10 text-white hover:bg-white/20`}
                data-external-download="true"
              >
                <Download size={15} strokeWidth={1.9} /> Download File
              </a>
            </div>
          )}
        </div>
      </div>
    );
  }

  return (
    <div className="flex-1 min-h-0 flex flex-col" data-media-video-player="true">
      <div className="flex-1 min-h-0 grid place-items-center bg-black overflow-hidden">
        {isAudio ? (
          <div className="w-full max-w-xl px-6 space-y-5 text-center">
            <p className="text-[15px] font-semibold text-white truncate">{file.name}</p>
            <audio
              ref={mediaRef}
              src={nativeSrc}
              controls
              preload="metadata"
              onError={() => setExternal(true)}
              className="w-full"
            />
          </div>
        ) : (
          <video
            ref={mediaRef}
            key={file.id}
            src={nativeSrc}
            controls
            playsInline
            preload="metadata"
            onError={() => setExternal(true)}
            className="max-h-full max-w-full bg-black"
          />
        )}
      </div>

      {!isAudio && (
        <div className="shrink-0 flex flex-wrap items-center gap-2 px-4 py-2.5 border-t border-white/10">
          <span className="flex items-center gap-1.5 text-[12px] text-emerald-300/90 font-medium">
            <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" />
            Direct stream · 0% server load
          </span>
          <div className="ml-auto flex items-center gap-1" data-speed-selector="true">
            {SPEEDS.map((s) => (
              <button
                key={s}
                type="button"
                onClick={() => setSpeed(s)}
                className={`ad-press h-7 px-2 rounded-md text-[12px] font-semibold tnum transition-colors ${
                  speedState === s ? "bg-white/20 text-white" : "text-white/60 hover:text-white hover:bg-white/10"
                }`}
              >
                {s}×
              </button>
            ))}
          </div>
          {typeof document !== "undefined" && !!(document as any).pictureInPictureEnabled && (
            <button
              type="button"
              onClick={() => void mediaRef.current?.requestPictureInPicture?.().catch(() => {})}
              className="ad-press h-7 px-2.5 rounded-md text-[12px] font-semibold text-white/70 hover:text-white hover:bg-white/10"
            >
              PiP
            </button>
          )}
        </div>
      )}
    </div>
  );
}
