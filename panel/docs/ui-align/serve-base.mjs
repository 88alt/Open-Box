#!/usr/bin/env node
/**
 * 上游基准页的静态服务 + /api 反代(UI-ALIGN.md 第 28~29 行要求的两件事)。
 *
 * 为什么不能用 python -m http.server:
 *   1. 上游 dist 的大文件是 `.gz` 预压缩版,浏览器请求的是**不带 .gz 的名字**,
 *      必须由服务端补 `Content-Encoding: gzip`,否则资源 404、页面白屏。
 *   2. 基准页要调 `/api/...` 才能渲染出内容(登录、服务状态、订阅……),需要反代到真机后端。
 *
 * 用法:
 *   node panel/docs/ui-align/serve-base.mjs --dist <dist 目录> --target http://192.168.2.5:3036 --port 8802
 */
import { createServer, request as httpRequest } from 'node:http'
import { createReadStream, existsSync, statSync } from 'node:fs'
import { extname, join, normalize } from 'node:path'

function arg(name, def = '') {
  const i = process.argv.indexOf('--' + name)
  return i > 0 && process.argv[i + 1] ? process.argv[i + 1] : def
}

const DIST = arg('dist')
const TARGET = arg('target', 'http://192.168.2.5:3036')
const PORT = Number(arg('port', '8802'))

if (!DIST || !existsSync(DIST)) {
  console.error('缺少 --dist 或目录不存在')
  process.exit(1)
}

const targetUrl = new URL(TARGET)

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.webp': 'image/webp',
  '.ico': 'image/x-icon',
  '.woff2': 'font/woff2',
  '.woff': 'font/woff',
  '.ttf': 'font/ttf',
}

// 反代 /api 与 /client 到真机后端
function proxy(req, res) {
  const opts = {
    hostname: targetUrl.hostname,
    port: targetUrl.port || 80,
    path: req.url,
    method: req.method,
    headers: { ...req.headers, host: targetUrl.host },
  }
  const upstream = httpRequest(opts, (r) => {
    res.writeHead(r.statusCode || 502, r.headers)
    r.pipe(res)
  })
  upstream.on('error', (e) => {
    res.writeHead(502, { 'content-type': 'text/plain' })
    res.end('proxy error: ' + e.message)
  })
  req.pipe(upstream)
}

// 静态文件:优先精确名,退到 `<name>.gz`(补 Content-Encoding)
function serveStatic(req, res) {
  const urlPath = decodeURIComponent((req.url || '/').split('?')[0])
  let file = join(DIST, normalize(urlPath).replace(/^(\.\.[/\\])+/, ''))
  if (!existsSync(file) || statSync(file).isDirectory()) {
    // 前端路由:回落到 index.html
    const indexPath = join(DIST, 'index.html')
    if (urlPath === '/' || !extname(urlPath)) {
      file = indexPath
    } else if (existsSync(file + '.gz')) {
      res.writeHead(200, {
        'content-type': MIME[extname(urlPath)] || 'application/octet-stream',
        'content-encoding': 'gzip',
        'cache-control': 'no-cache',
      })
      createReadStream(file + '.gz').pipe(res)
      return
    } else {
      res.writeHead(404)
      res.end('not found: ' + urlPath)
      return
    }
  }
  res.writeHead(200, {
    'content-type': MIME[extname(file)] || 'application/octet-stream',
    'cache-control': 'no-cache',
  })
  createReadStream(file).pipe(res)
}

createServer((req, res) => {
  if ((req.url || '').startsWith('/api/') || (req.url || '').startsWith('/client/')) {
    proxy(req, res)
    return
  }
  serveStatic(req, res)
}).listen(PORT, '127.0.0.1', () => {
  console.log(`base ready: http://127.0.0.1:${PORT}  (dist=${DIST}, api→${TARGET})`)
})