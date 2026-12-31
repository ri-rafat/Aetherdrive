// Real zoomable cartographic world map (Phase 5C): lazily loaded
// world-atlas TopoJSON (countries-110m) converted to GeoJSON with
// topojson-client and rendered as ~177 authentic country polygons on a
// 960x480 clamped-Mercator grid. 100% client-side — zero tile requests,
// zero backend load. Smooth wheel zoom, pointer drag pan, +/−/Focus/Reset
// toolbar, scale-compensated strokes + pin, and a high-contrast corner pill.
import { useEffect, useRef, useState } from "react";
import { Crosshair, Minus, Plus, RotateCcw } from "lucide-react";
import { COUNTRY_POINTS } from "./worldMapData";
import {
  MAP_W, MAP_H, featureToPath, numericIdFor, projectGeo,
} from "../utils/worldGeo";

/** Minimal world-atlas TopoJSON shape (avoids heavy spec typings). */
interface TopoLike {
  objects: { countries: { type: string } };
}
interface TopoFeature {
  id?: string | number;
  properties?: { name?: string };
  geometry?: { type: string; coordinates: unknown };
}

export { COUNTRY_POINTS, projectGeo as project };

interface CountryShape {
  id: string;
  name: string;
  d: string;
}

interface View { s: number; tx: number; ty: number }

const MIN_S = 1;
const MAX_S = 8;
const FOCUS_S = 4.5;

function clampView(s: number, tx: number, ty: number): View {
  const cs = Math.min(MAX_S, Math.max(MIN_S, s));
  return {
    s: cs,
    tx: Math.min(0, Math.max(MAP_W * (1 - cs), tx)),
    ty: Math.min(0, Math.max(MAP_H * (1 - cs), ty)),
  };
}

const WORLD_VIEW: View = { s: 1, tx: 0, ty: 0 };

interface WorldMapSvgProps {
  countryCode: string;
  city?: string;
  className?: string;
}

export default function WorldMapSvg({ countryCode, city, className = "" }: WorldMapSvgProps) {
  const [shapes, setShapes] = useState<CountryShape[] | null>(null);
  const [view, setView] = useState<View>(WORLD_VIEW);
  const svgRef = useRef<SVGSVGElement>(null);
  const dragRef = useRef<{ x: number; y: number; tx: number; ty: number } | null>(null);

  // Lazy-load the ~35 KB gzipped cartography chunk ONLY when the map opens.
  useEffect(() => {
    let alive = true;
    (async () => {
      const [topoMod, topoClient] = await Promise.all([
        import("world-atlas/countries-110m.json"),
        import("topojson-client"),
      ]);
      const topo = topoMod.default as unknown as TopoLike;
      const fc = topoClient.feature(
        topo as never, topo.objects.countries as never,
      ) as unknown as { features: TopoFeature[] };
      if (!alive) return;
      setShapes(
        fc.features
          .filter((f) => f.geometry)
          .map((f, i) => ({
            id: String(f.id ?? `country-${i}`),
            name: f.properties?.name ?? "",
            d: featureToPath(f.geometry as { type: string; coordinates: unknown }),
          })),
      );
    })().catch(() => setShapes([]));
    return () => { alive = false; };
  }, []);

  const numericId = numericIdFor(countryCode);
  const point = COUNTRY_POINTS[countryCode] ?? COUNTRY_POINTS.BD;

  // Highlighted country centroid: real polygon bbox, else lat/lng fallback.
  const center = (() => {
    const shape = shapes?.find((sh) => sh.id === numericId);
    if (shape) {
      const nums = shape.d.match(/-?\d+(\.\d+)?/g)?.map(Number) ?? [];
      if (nums.length >= 4) {
        let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
        for (let i = 0; i + 1 < nums.length; i += 2) {
          minX = Math.min(minX, nums[i]); maxX = Math.max(maxX, nums[i]);
          minY = Math.min(minY, nums[i + 1]); maxY = Math.max(maxY, nums[i + 1]);
        }
        return { x: (minX + maxX) / 2, y: (minY + maxY) / 2 };
      }
    }
    return projectGeo(point.lat, point.lng);
  })();

  const focusCountry = () => {
    setView(clampView(FOCUS_S, MAP_W / 2 - FOCUS_S * center.x, MAP_H / 2 - FOCUS_S * center.y));
  };

  // Native wheel listener (non-passive) so preventDefault stops page scroll.
  useEffect(() => {
    const el = svgRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const rect = el.getBoundingClientRect();
      const vx = ((e.clientX - rect.left) / rect.width) * MAP_W;
      const vy = ((e.clientY - rect.top) / rect.height) * MAP_H;
      setView((v) => {
        const s = Math.min(MAX_S, Math.max(MIN_S, v.s * (e.deltaY < 0 ? 1.25 : 0.8)));
        const k = s / v.s;
        return clampView(s, vx - (vx - v.tx) * k, vy - (vy - v.ty) * k);
      });
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, [shapes]);

  const onPointerDown = (e: React.PointerEvent<SVGSVGElement>) => {
    (e.target as Element).setPointerCapture?.(e.pointerId);
    dragRef.current = { x: e.clientX, y: e.clientY, tx: view.tx, ty: view.ty };
  };
  const onPointerMove = (e: React.PointerEvent<SVGSVGElement>) => {
    const d = dragRef.current;
    const el = svgRef.current;
    if (!d || !el) return;
    const rect = el.getBoundingClientRect();
    const kx = MAP_W / rect.width;
    const ky = MAP_H / rect.height;
    setView((v) => clampView(v.s, d.tx + (e.clientX - d.x) * kx, d.ty + (e.clientY - d.y) * ky));
  };
  const onPointerUp = () => { dragRef.current = null; };

  const toolBtn =
    "micro w-7 h-7 grid place-items-center rounded-md text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--canvas-surface)] transition-colors";

  return (
    <div className={`relative w-full ${className}`} data-world-map-frame="true">
      <svg
        ref={svgRef}
        data-world-map="true"
        data-world-map-country={countryCode}
        data-highlighted-country={countryCode.toUpperCase()}
        data-world-map-zoom={view.s.toFixed(1)}
        viewBox={`0 0 ${MAP_W} ${MAP_H}`}
        className="w-full h-auto block select-none touch-none cursor-grab active:cursor-grabbing rounded-xl"
        role="img"
        aria-label={`World map with server location highlighted at ${point.name}`}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerLeave={onPointerUp}
      >
        <rect x="0" y="0" width={MAP_W} height={MAP_H} fill="var(--canvas-bg, #F1F5F9)" />
        <g transform={`translate(${view.tx} ${view.ty}) scale(${view.s})`}>
          <g
            data-world-map-continents="true"
            fill="currentColor"
            className="text-slate-400/30"
            stroke="var(--border-subtle, rgba(15,23,42,0.18))"
            strokeWidth={0.5 / view.s}
            strokeLinejoin="round"
          >
            {(shapes ?? []).map((sh) => (
              <path
                key={sh.id}
                data-country={sh.id}
                data-country-name={sh.name}
                d={sh.d}
                fill={sh.id === numericId ? "var(--accent)" : "currentColor"}
                fillOpacity={sh.id === numericId ? 0.92 : 1}
                stroke={sh.id === numericId ? "var(--accent)" : undefined}
                strokeWidth={sh.id === numericId ? 1.1 / view.s : undefined}
              />
            ))}
          </g>
          {/* Animated accent pin — scale-compensated so it never blows up. */}
          <g data-world-map-pin="true" transform={`translate(${center.x} ${center.y}) scale(${1 / view.s})`}>
            <circle cx="0" cy="0" r="14" fill="var(--accent)" opacity="0.16">
              <animate attributeName="r" values="10;20;10" dur="2.6s" repeatCount="indefinite" />
              <animate attributeName="opacity" values="0.28;0.06;0.28" dur="2.6s" repeatCount="indefinite" />
            </circle>
            <circle cx="0" cy="0" r="5.5" fill="var(--accent)" stroke="#FFFFFF" strokeWidth="1.8" />
            <circle cx="0" cy="0" r="1.8" fill="#FFFFFF" />
          </g>
        </g>
      </svg>

      {/* Floating glass toolbar — top right. */}
      <div
        data-world-map-toolbar="true"
        className="absolute top-2 right-2 flex items-center gap-0.5 rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-glass)] backdrop-blur px-1 py-0.5 shadow-sm"
      >
        <button type="button" data-map-zoom-in="true" aria-label="Zoom in" title="Zoom in" className={toolBtn}
          onClick={() => setView((v) => clampView(v.s * 1.5, MAP_W / 2 - (MAP_W / 2 - v.tx) * 1.5, MAP_H / 2 - (MAP_H / 2 - v.ty) * 1.5))}>
          <Plus size={14} strokeWidth={2} />
        </button>
        <button type="button" data-map-zoom-out="true" aria-label="Zoom out" title="Zoom out" className={toolBtn}
          onClick={() => setView((v) => clampView(v.s / 1.5, MAP_W / 2 - (MAP_W / 2 - v.tx) / 1.5, MAP_H / 2 - (MAP_H / 2 - v.ty) / 1.5))}>
          <Minus size={14} strokeWidth={2} />
        </button>
        <button type="button" data-map-focus="true" aria-label="Focus server country" title="Focus server country" className={toolBtn}
          onClick={focusCountry}>
          <Crosshair size={14} strokeWidth={2} />
        </button>
        <button type="button" data-map-reset="true" aria-label="Reset view" title="Reset view (1x full world)" className={toolBtn}
          onClick={() => setView(WORLD_VIEW)}>
          <RotateCcw size={13} strokeWidth={2} />
        </button>
      </div>

      {/* High-contrast location pill — bottom left, always readable. */}
      <div
        data-world-map-pill="true"
        data-world-map-zoom-label={`${view.s.toFixed(1)}×`}
        className="absolute bottom-2 left-2 inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-[11.5px] font-semibold shadow-sm bg-[var(--map-pill-bg)] text-[var(--map-pill-fg)] border-[var(--map-pill-border)]"
      >
        <span className="truncate max-w-[220px]">
          {point.name}{city ? ` · ${city}` : ""}
        </span>
        <span className="opacity-70 tnum">{countryCode.toUpperCase()}</span>
        <span className="opacity-90 tnum">{view.s.toFixed(1)}×</span>
      </div>
    </div>
  );
}