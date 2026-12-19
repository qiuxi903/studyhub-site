// 极简 Service Worker：整站外壳预缓存（可离线打开），页面导航网络优先；
// 不缓存 /api 与视频流。构建时 vite.config.js 会把缓存名改写成带构建戳的版本，
// 新版本上线后浏览器据此发现更新并提示刷新。
const CACHE = 'studyhub-shell-dev'
// 由构建脚本在文件末尾追加：self.__PRECACHE = ['/assets/xxx.js', ...]
const ASSETS = self.__PRECACHE || []
const SHELL = ['/', '/favicon.svg', '/manifest.webmanifest', '/icon-192.svg']

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE)
      .then((c) => c.addAll(SHELL).catch(() => null))
      .then(() => caches.open(CACHE).then((c) => Promise.all(ASSETS.map((u) => c.add(u).catch(() => null)))))
      .then(() => self.skipWaiting())
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches.keys().then((keys) => Promise.all(keys.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim())
  )
})

self.addEventListener('fetch', (event) => {
  const req = event.request
  if (req.method !== 'GET') return
  const url = new URL(req.url)
  if (url.origin !== self.location.origin) return
  if (url.pathname.startsWith('/api/') || url.pathname.startsWith('/media/') || url.pathname.startsWith('/poster/')) return
  if (req.mode === 'navigate') {
    event.respondWith(
      fetch(req)
        .then((res) => {
          const copy = res.clone()
          caches.open(CACHE).then((c) => c.put('/', copy)).catch(() => null)
          return res
        })
        .catch(() => caches.match('/'))
    )
    return
  }
  if (url.pathname.startsWith('/assets/')) {
    // 构建产物带内容哈希，可以放心地缓存优先
    event.respondWith(
      caches.match(req).then((hit) => hit || fetch(req).then((res) => {
        const copy = res.clone()
        caches.open(CACHE).then((c) => c.put(req, copy)).catch(() => null)
        return res
      }))
    )
  }
})
