// Ambient module declarations for lazily imported static data files that
// ship as raw JSON inside node_modules (Phase 5C cartography). Vite resolves
// and code-splits them at build time; TypeScript only needs the shape here.
declare module "world-atlas/countries-110m.json" {
  const topology: unknown;
  export default topology;
}