const CACHE = 'perspective-postcards-v7';
const files = [
  './',
  './index.html',
  './style.css',
  './assets/paper-grain.webp',
  './assets/select.ogg',
  './model.mjs',
  './scenery.mjs',
  './game.mjs',
  './collection.mjs',
  './xr.mjs',
  './icon.svg',
  './icon-192.png',
  './icon-512.png',
  './manifest.webmanifest',
];
self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE)
      .then((cache) => cache.addAll(files))
      .then(() => self.skipWaiting()),
  );
});
self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((names) =>
        Promise.all(
          names
            .filter((n) => n.startsWith('perspective-postcards-') && n !== CACHE)
            .map((n) => caches.delete(n)),
        ),
      )
      .then(() => self.clients.claim()),
  );
});
self.addEventListener('fetch', (event) => {
  const url = new URL(event.request.url);
  if (url.origin !== location.origin || event.request.method !== 'GET') return;
  event.respondWith(
    caches.open(CACHE).then(async (cache) => {
      const actual = await cache.match(event.request, { ignoreSearch: true });
      if (actual) return actual;
      try {
        return await fetch(event.request);
      } catch {
        if (event.request.mode === 'navigate') return await cache.match('./index.html');
        return Response.error();
      }
    }),
  );
});
