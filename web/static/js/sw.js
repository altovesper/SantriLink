// Service worker for the wali and gate PWAs. Static files come from cache
// first; pages and the gate key list come from the network first and fall
// back to the last copy, so a pass or the scanner still opens without signal.
const CACHE = 'santrilink-v3';
const SHELL = ['/static/brand-mark.svg', '/static/icon-192.png'];

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting()));
});

self.addEventListener('activate', (e) => {
  // A registration left over from older builds covered the whole site;
  // retire it so only the /wali and /gerbang registrations remain.
  if (new URL(self.registration.scope).pathname === '/') {
    e.waitUntil(self.registration.unregister());
    return;
  }
  e.waitUntil(
    caches.keys()
      .then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener('fetch', (e) => {
  const url = new URL(e.request.url);
  if (e.request.method !== 'GET' || url.origin !== location.origin) return;
  if (new URL(self.registration.scope).pathname === '/') return;
  const phone = url.pathname.startsWith('/wali') || url.pathname.startsWith('/gerbang');
  if (url.pathname.startsWith('/static/')) {
    e.respondWith(
      caches.match(e.request).then((hit) => hit || fetch(e.request).then((res) => {
        if (res.ok) {
          const copy = res.clone();
          caches.open(CACHE).then((c) => c.put(e.request, copy));
        }
        return res;
      // If the server is briefly unreachable, an older copy of the same
      // file is better than a page without its stylesheet.
      }).catch(() => caches.match(e.request, { ignoreSearch: true }).then((old) => old || Response.error()))),
    );
  } else if (phone) {
    e.respondWith(
      fetch(e.request).then((res) => {
        if (res.ok) {
          const copy = res.clone();
          caches.open(CACHE).then((c) => c.put(e.request, copy));
        }
        return res;
      }).catch(() => caches.match(e.request).then((hit) => hit || new Response(
        'Tidak ada sinyal dan halaman ini belum pernah dibuka. Coba lagi saat tersambung.',
        { status: 503, headers: { 'Content-Type': 'text/plain; charset=utf-8' } },
      ))),
    );
  }
});
