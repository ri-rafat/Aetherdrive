// Offline land-grid data for the dot-matrix world map (Phase 5A).
// 72 columns × 36 rows, equirectangular: col = (lng+180)/5, row = (90-lat)/5.
// LAND_SPANS lists inclusive [startCol, endCol] land spans per row — a
// compact, human-editable encoding of a simplified world land mask.
// Zero external assets; the renderer expands spans into dot circles.

export const MAP_COLS = 72;
export const MAP_ROWS = 36;
export const MAP_CELL = 10; // px per grid cell in the 720x360 viewBox

/** Per-row inclusive land spans [startCol, endCol, ...]. */
export const LAND_SPANS: number[][] = [
  /* r0  85N */ [],
  /* r1  80N */ [27, 29],
  /* r2  75N */ [12, 24, 26, 31, 50, 60],
  /* r3  70N */ [4, 26, 27, 31, 37, 39, 40, 70],
  /* r4  65N */ [5, 26, 27, 30, 36, 39, 40, 70],
  /* r5  60N */ [6, 25, 33, 34, 36, 39, 40, 68],
  /* r6  55N */ [7, 25, 33, 34, 35, 40, 41, 66],
  /* r7  50N */ [8, 24, 34, 40, 41, 64, 65, 66],
  /* r8  45N */ [9, 23, 35, 40, 41, 63, 64, 65, 66],
  /* r9  40N */ [10, 22, 33, 35, 40, 43, 44, 64, 65, 65],
  /* r10 35N */ [11, 20, 32, 43, 44, 62],
  /* r11 30N */ [12, 18, 32, 44, 45, 47, 52, 53, 62],
  /* r12 25N */ [14, 18, 33, 44, 45, 46, 48, 52, 53, 60],
  /* r13 20N */ [15, 18, 19, 21, 33, 43, 49, 51, 54, 59, 60, 61],
  /* r14 15N */ [17, 19, 33, 43, 49, 50, 55, 58, 60, 61],
  /* r15 10N */ [18, 21, 34, 43, 56, 58, 58, 60],
  /* r16  5N */ [18, 24, 34, 42, 57, 62],
  /* r17  0  */ [18, 25, 35, 42, 57, 63],
  /* r18 -5  */ [18, 26, 35, 42, 59, 64],
  /* r19 -10 */ [18, 26, 36, 41, 61, 64],
  /* r20 -15 */ [19, 26, 36, 41, 42, 42, 60, 65],
  /* r21 -20 */ [19, 25, 36, 40, 42, 42, 58, 66],
  /* r22 -25 */ [19, 24, 37, 40, 58, 66],
  /* r23 -30 */ [20, 23, 37, 39, 59, 65],
  /* r24 -35 */ [20, 22, 60, 64, 68, 69],
  /* r25 -40 */ [20, 21, 68, 69],
  /* r26 -45 */ [68, 69],
  /* r27 -50 */ [],
  /* r28 -55 */ [],
  /* r29 -60 */ [],
  /* r30 -65 */ [],
  /* r31 -70 */ [],
  /* r32 -75 */ [],
  /* r33 -80 */ [],
  /* r34 -85 */ [],
  /* r35 -90 */ [],
];

/** lat/lng centroids for every country the residency picker supports. */
export const COUNTRY_POINTS: Record<string, { lat: number; lng: number; name: string }> = {
  BD: { lat: 23.685, lng: 90.356, name: "Bangladesh" },
  US: { lat: 39.78, lng: -100.445, name: "United States" },
  GB: { lat: 54.78, lng: -2.01, name: "United Kingdom" },
  DE: { lat: 51.16, lng: 10.45, name: "Germany" },
  SG: { lat: 1.352, lng: 103.82, name: "Singapore" },
  IN: { lat: 21.76, lng: 78.87, name: "India" },
  JP: { lat: 36.57, lng: 138.25, name: "Japan" },
  AU: { lat: -25.27, lng: 133.78, name: "Australia" },
  CA: { lat: 56.13, lng: -106.35, name: "Canada" },
  FR: { lat: 46.6, lng: 2.21, name: "France" },
  NL: { lat: 52.13, lng: 5.29, name: "Netherlands" },
  AE: { lat: 24.45, lng: 54.38, name: "United Arab Emirates" },
  CN: { lat: 35.86, lng: 104.19, name: "China" },
  BR: { lat: -9.77, lng: -53.09, name: "Brazil" },
  RU: { lat: 61.52, lng: 99.57, name: "Russia" },
  ZA: { lat: -28.9, lng: 24.96, name: "South Africa" },
  IT: { lat: 42.5, lng: 12.5, name: "Italy" },
  ES: { lat: 40.42, lng: -3.7, name: "Spain" },
  CH: { lat: 46.8, lng: 8.22, name: "Switzerland" },
  SE: { lat: 61.9, lng: 14.1, name: "Sweden" },
  NO: { lat: 61.0, lng: 8.83, name: "Norway" },
  FI: { lat: 63.24, lng: 25.92, name: "Finland" },
  PL: { lat: 51.9, lng: 19.14, name: "Poland" },
  TR: { lat: 38.96, lng: 35.24, name: "Türkiye" },
  KR: { lat: 36.5, lng: 127.85, name: "South Korea" },
  ID: { lat: -2.48, lng: 117.89, name: "Indonesia" },
  MY: { lat: 4.04, lng: 102.28, name: "Malaysia" },
  TH: { lat: 15.57, lng: 101.03, name: "Thailand" },
  VN: { lat: 14.05, lng: 108.2, name: "Vietnam" },
  PH: { lat: 12.87, lng: 121.77, name: "Philippines" },
  PK: { lat: 29.68, lng: 69.96, name: "Pakistan" },
  LK: { lat: 7.87, lng: 80.77, name: "Sri Lanka" },
  NP: { lat: 28.39, lng: 84.12, name: "Nepal" },
  EG: { lat: 26.82, lng: 30.8, name: "Egypt" },
  NG: { lat: 9.08, lng: 8.675, name: "Nigeria" },
  KE: { lat: 0.02, lng: 37.9, name: "Kenya" },
  AR: { lat: -35.67, lng: -63.66, name: "Argentina" },
  MX: { lat: 23.63, lng: -102.55, name: "Mexico" },
  NZ: { lat: -41.79, lng: 172.83, name: "New Zealand" },
  IE: { lat: 53.41, lng: -8.24, name: "Ireland" },
  PT: { lat: 39.39, lng: -8.22, name: "Portugal" },
  BE: { lat: 50.64, lng: 4.66, name: "Belgium" },
  AT: { lat: 47.51, lng: 14.55, name: "Austria" },
  DK: { lat: 56.26, lng: 9.5, name: "Denmark" },
  IL: { lat: 31.04, lng: 34.85, name: "Israel" },
  SA: { lat: 24.71, lng: 46.67, name: "Saudi Arabia" },
};

/** Equirectangular projection: lng [-180,180] → x [0,720], lat [90,-90] → y [0,360]. */
export function project(lat: number, lng: number): { x: number; y: number } {
  return { x: ((lng + 180) / 360) * 720, y: ((90 - lat) / 180) * 360 };
}