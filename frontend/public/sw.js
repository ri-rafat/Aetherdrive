/* AetherDrive privacy-safe service worker (Phase 11C).
   ONLY immutable static assets under /assets/* are cached (cache-first,
   versioned cache cleaned on activate). /api/*, /webdav/*, /s/*, and all
   authenticated HTML navigation pass straight to the network so private
   user files and auth tokens are NEVER stored in the SW cache. */
const CACHE = "aetherdrive-assets-v1";

self.addEventListener("install", (event) => {
  self.skipWaiting();
  event.waitUntil(Promise.resolve());
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (event) => {
  const req = event.request;
  if (req.method !== "GET") return;
  const url = new URL(req.url);
  if (url.origin !== self.location.origin) return;
  if (!url.pathname.startsWith("/assets/")) return; // network-only for everything else
  event.respondWith(
    caches.open(CACHE).then((cache) =>
      cache.match(req).then((hit) => {
        if (hit) return hit;
        return fetch(req).then((res) => {
          if (res && res.ok) cache.put(req, res.clone());
          return res;
        });
      }),
    ),
  );
});
