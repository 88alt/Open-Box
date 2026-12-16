#!/usr/bin/env node
// 为 Vite 构建产物生成 .gz 预压缩副本（对齐 511 发布产物形态，配合 backend/internal/server/static.go 优先返回 .gz）。
import { readdirSync, statSync, readFileSync, writeFileSync } from 'node:fs'
import { join, extname } from 'node:path'
import { gzipSync } from 'node:zlib'

const root = join(process.cwd(), 'dist')
const exts = new Set(['.js', '.css', '.html', '.svg', '.json', '.webmanifest'])
const minBytes = 1024
let count = 0
let saved = 0
function walk(dir) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    const st = statSync(p)
    if (st.isDirectory()) { walk(p); continue }
    if (!exts.has(extname(name).toLowerCase()) || st.size < minBytes) continue
    const gz = gzipSync(readFileSync(p), { level: 9 })
    if (gz.length < st.size) {
      writeFileSync(p + '.gz', gz)
      count++
      saved += st.size - gz.length
    }
  }
}
walk(root)
console.log(`[precompress] wrote ${count} .gz files, saved ${saved} bytes`)
