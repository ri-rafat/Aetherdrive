// worldGeo (Phase 5C) — pure-TS cartography helpers for the real zoomable
// world map. Converts world-atlas TopoJSON country features into crisp SVG
// paths on a 960x480 Mercator-style grid with latitude clamped to [-58°,
// +80°], maps ISO alpha-2 codes to ISO-3166-1 numeric ids, and computes
// per-country bounding boxes for the Focus auto-zoom. Zero dependencies.

export const MAP_W = 960;
export const MAP_H = 480;
const LAT_MAX = 80;
const LAT_MIN = -58;

/** Mercator y for a clamped latitude, scaled so [-58°, 80°] fills 480px. */
function mercatorY(lat: number): number {
  const clamped = Math.max(LAT_MIN, Math.min(LAT_MAX, lat));
  const rad = (clamped * Math.PI) / 180;
  const m = Math.log(Math.tan(Math.PI / 4 + rad / 2));
  const mMax = Math.log(Math.tan(Math.PI / 4 + (LAT_MAX * Math.PI) / 360));
  const mMin = Math.log(Math.tan(Math.PI / 4 + (LAT_MIN * Math.PI) / 360));
  return ((mMax - m) / (mMax - mMin)) * MAP_H;
}

/** Project lon/lat degrees to viewBox coordinates. */
export function projectGeo(lat: number, lng: number): { x: number; y: number } {
  let x = ((lng + 180) / 360) * MAP_W;
  // Wrap longitudes into [-180, 180] so polygons never streak across the map.
  if (x < 0) x += MAP_W;
  if (x >= MAP_W) x -= MAP_W;
  return { x, y: mercatorY(lat) };
}

/** Build one SVG path `d` string from a GeoJSON polygon/multiPolygon. */
export function featureToPath(geom: { type: string; coordinates: unknown }): string {
  const polys: number[][][][] =
    geom.type === "Polygon"
      ? [geom.coordinates as number[][][]]
      : geom.type === "MultiPolygon"
        ? (geom.coordinates as number[][][][])
        : [];
  const parts: string[] = [];
  for (const poly of polys) {
    for (const ring of poly) {
      let prevX: number | null = null;
      let d = "";
      for (const [lng, lat] of ring) {
        const { x, y } = projectGeo(lat, lng);
        // Break the path across the antimeridian instead of drawing a streak.
        if (prevX !== null && Math.abs(x - prevX) > MAP_W / 2) {
          parts.push(d);
          d = "";
        }
        d += `${d ? "L" : "M"}${x.toFixed(1)},${y.toFixed(1)}`;
        prevX = x;
      }
      if (d) parts.push(`${d}Z`);
    }
  }
  return parts.join("");
}

/** Bounding box (viewBox coords) of a feature, for Focus auto-zoom. */
export function featureBBox(geom: { type: string; coordinates: unknown }): {
  x: number; y: number; w: number; h: number;
} | null {
  let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
  // Explicit nested loops (no Array#flat) keep tsc happy and allocation-free.
  const polys: number[][][][] =
    geom.type === "Polygon"
      ? [geom.coordinates as number[][][]]
      : geom.type === "MultiPolygon"
        ? (geom.coordinates as number[][][][])
        : [];
  for (const poly of polys) {
   for (const ring of poly) {
    for (const [lng, lat] of ring) {
      const { x, y } = projectGeo(lat, lng);
      if (x < minX) minX = x;
      if (x > maxX) maxX = x;
      if (y < minY) minY = y;
      if (y > maxY) maxY = y;
    }
   }
  }
  if (!isFinite(minX)) return null;
  return { x: minX, y: minY, w: maxX - minX, h: maxY - minY };
}

/** ISO-3166-1 alpha-2 → numeric id (world-atlas country feature ids). */
export const ALPHA2_TO_NUMERIC: Record<string, string> = {
  BD: "050", US: "840", GB: "826", DE: "276", SG: "702", IN: "356",
  JP: "392", AU: "036", CA: "124", FR: "250", NL: "528", AE: "784",
  CN: "156", BR: "076", RU: "643", ZA: "710", IT: "380", ES: "724",
  CH: "756", SE: "752", NO: "578", FI: "246", PL: "616", TR: "792",
  KR: "410", ID: "360", MY: "458", TH: "764", VN: "704", PH: "608",
  PK: "586", LK: "144", NP: "524", EG: "818", NG: "566", KE: "404",
  AR: "032", MX: "484", NZ: "554", IE: "372", PT: "620", BE: "056",
  AT: "040", DK: "208", IL: "376", SA: "682",
};

/** Numeric id → alpha-2 (reverse lookup for highlighting). */
export const NUMERIC_TO_ALPHA2: Record<string, string> = Object.fromEntries(
  Object.entries(ALPHA2_TO_NUMERIC).map(([a2, num]) => [num, a2]),
);

/** Resolve a 2-letter code to its world-atlas numeric feature id. */
export function numericIdFor(alpha2: string): string | null {
  return ALPHA2_TO_NUMERIC[alpha2.toUpperCase()] ?? null;
}