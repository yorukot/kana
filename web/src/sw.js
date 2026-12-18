// Service worker. The build replaces the two placeholders (see vite.config.ts).
//
// It caches only the public application shell: scripts, styles, fonts, icons
// and pronunciation audio. Requests to /api/ are never touched, so no private
// data can end up in this cache. Offline learning data lives in IndexedDB.
const CACHE = 'kana-' + '__VERSION__'
const PRECACHE = ['__PRECACHE__']

self.addEventListener('install', (event) => {
  // "no-cache" revalidates with the server, so unchanged files cost a 304.
  event.waitUntil(
    caches.open(CACHE).then((cache) => cache.addAll(PRECACHE.map((url) => new Request(url, { cache: 'no-cache' })))),
  )
  // No skipWaiting(): the page decides when to switch, never mid-session.

  // Let API requests skip the worker entirely where the browser can. Chrome
  // otherwise never activates an update while such a request is under way.
  // Last, so a browser that refuses the rule still has the files above.
  event.addRoutes?.({ condition: { urlPattern: { pathname: '/api/*' } }, source: 'network' })?.catch(() => {})
})

self.addEventListener('message', (event) => {
  if (event.data === 'activate') self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((key) => key.startsWith('kana-') && key !== CACHE).map((key) => caches.delete(key))))
      .then(() => self.clients.claim()),
  )
})

self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)
  if (request.method !== 'GET' || url.origin !== self.location.origin || url.pathname.startsWith('/api/')) return
  // Every page is the same document; routing happens in the browser.
  const key = request.mode === 'navigate' ? '/' : url.pathname
  event.respondWith(
    caches
      .open(CACHE)
      .then((cache) => cache.match(key))
      .then((hit) => hit ?? fetch(request)),
  )
})
