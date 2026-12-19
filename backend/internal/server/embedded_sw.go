package server

// 511(v0.1.511)实测:/sw.js 与 /registerSW.js 由后端路由直接返回这两段固定脚本
// (取自 .5 真机响应;与 462 明文 index.mjs 的 A4/E4 常量一致,511 去掉了首尾多余空行),
// 不读 panel/dist 里的同名文件:511 的 sw.js 是「自注销 + 清 caches」,registerSW.js 会注销全部 SW。
// 这样 511/462 的前端不会长期缓存旧版本。
const upstreamSWJS = `self.addEventListener('install', () => {
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil((async () => {
    const cacheKeys = await caches.keys()
    await Promise.all(cacheKeys.map((cacheKey) => caches.delete(cacheKey)))
    await self.registration.unregister()
    const clientsList = await self.clients.matchAll({
      type: 'window',
      includeUncontrolled: true,
    })
    await Promise.all(
      clientsList.map((client) => {
        if ('navigate' in client) {
          return client.navigate(client.url)
        }
        return Promise.resolve()
      }),
    )
  })())
})`

const upstreamRegisterSWJS = `if ('serviceWorker' in navigator) {
  navigator.serviceWorker.getRegistrations()
    .then((registrations) =>
      Promise.allSettled(registrations.map((registration) => registration.unregister())),
    )
    .then(() => ('caches' in window ? caches.keys() : Promise.resolve([])))
    .then((cacheKeys) => Promise.allSettled(cacheKeys.map((cacheKey) => caches.delete(cacheKey))))
    .catch(() => {})
}`
