const CACHE_NAME = "vault-edit-pwa-v21";
const STATIC_ASSETS = [
  "/",
  "/index.html",
  "/style.css?v=codemirror-editor-3",
  "/codemirror.bundle.js?v=codemirror-editor-3",
  "/app.js?v=codemirror-editor-3",
  "/manifest.json",
  "/icon.svg"
];

self.addEventListener("install", event => {
  event.waitUntil(
    caches.open(CACHE_NAME).then(cache => cache.addAll(STATIC_ASSETS))
  );
  self.skipWaiting();
});

self.addEventListener("activate", event => {
  event.waitUntil(
    caches.keys().then(keys => {
      const oldCaches = keys.filter(key => key.startsWith("vault-edit-pwa-") && key !== CACHE_NAME);
      return Promise.all(oldCaches.map(key => caches.delete(key))).then(() => oldCaches.length > 0);
    }).then(hadOldCache => self.clients.claim().then(() => hadOldCache))
      .then(hadOldCache => {
        if (!hadOldCache) return;
        return self.clients.matchAll({ type: "window" }).then(clients => Promise.all(
          clients.map(client => client.navigate(client.url))
        ));
      })
  );
});

self.addEventListener("fetch", event => {
  const url = new URL(event.request.url);
  if (url.pathname.startsWith("/api/")) return;
  if (event.request.method !== "GET") return;

  event.respondWith(
    fetch(event.request).then(response => {
      if (!response || response.status !== 200 || response.type === "opaque") {
        return response;
      }
      const copy = response.clone();
      caches.open(CACHE_NAME).then(cache => cache.put(event.request, copy));
      return response;
    }).catch(() => caches.match(event.request).then(cached => cached || Response.error()))
  );
});
