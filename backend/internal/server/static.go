package server

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
)

// SPAHandler 永远返回 index.html,不判方法也不判路径。
//
// 上游 v0.1.509 的 GET /api(以及 POST /api)落到的就是前端入口页(实测 200 + index.html),
// 因为它的静态回落挂在路由之前;这里用一个显式处理器复刻这个行为,免得 /api 被
// ServeMux 当成 "/api/" 子树根做 301。
func SPAHandler(dir string) http.Handler {
	fsys := os.DirFS(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !serveFile(w, r, fsys, "index.html") {
			http.Error(w, "前端文件不存在,请用 --web-dir 指定 panel/dist 目录: "+dir, http.StatusServiceUnavailable)
		}
	})
}

// StaticHandler 提供前端构建产物(panel/dist)。
//   - 存在的文件原样返回;
//   - 其余一切(GET 找不到的文件、非 GET 方法)都回落到 index.html。
//
// 这条「无条件回落」是对齐上游 v0.1.509 的实测行为:GET /assets/nope-123.js、GET /nope.png、
// POST /、PUT /overview、POST /sub/<token> 在 .5 上全是 200 + index.html,而 .7(v0.1.462)
// 是 404。两版不一致,按口径对齐 509。自研以前对「带扩展名但不存在」返回 404、对非 GET
// 返回 405,都与 509 不同,已去掉。
//
// index.html 不缓存;assets/ 下是带哈希的文件,长期缓存。
func StaticHandler(dir string) http.Handler {
	fsys := os.DirFS(dir)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		// 显式 /index.html 重定向到 /(301,查询串原样带过去):实测 v0.1.509 的 GET/PUT/DELETE
		// /index.html 都是 301 到 /,那是 http.FileServer 对 index.html 的规范化行为。
		// v0.1.462 是 GET 200 / PUT 404,两版不一致,按口径对齐 509。
		if name == "index.html" {
			target := "/"
			if q := r.URL.RawQuery; q != "" {
				target += "?" + q
			}
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		if name == "" {
			name = "index.html"
		}
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			if serveFile(w, r, fsys, name) {
				return
			}
		}
		if !serveFile(w, r, fsys, "index.html") {
			http.Error(w, "前端文件不存在,请用 --web-dir 指定 panel/dist 目录: "+dir, http.StatusServiceUnavailable)
		}
	})
}

// serveFile 尝试返回 fsys 里的普通文件;不存在(或是目录)返回 false。
//
// 上游发布包里的 panel/dist 有一部分文件**只有 .gz 预压缩版**(入口用的 index-*.js / vendor-*.js、
// 若干 css 都是),没有同名未压缩文件。以前这里只按精确文件名找,于是 index.html 引用的入口脚本
// 全部 404、面板整页白屏(2026-11-27 在真机上踩到)。现在的规则:
//   - 有未压缩文件就原样返回(和以前一样);
//   - 没有、且有 <name>.gz、并且客户端接受 gzip 时,返回 .gz 并带上 Content-Encoding: gzip;
//   - 客户端不接受 gzip 时仍按缺失处理(不去解压,保持实现简单,浏览器都接受 gzip)。
func serveFile(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string) bool {
	// 有预压缩 .gz 且客户端接受 gzip 时优先返回 .gz（对齐 511 的预压缩资产行为）；
	// 否则回退到未压缩原文件，保持不支持 gzip 的客户端可用。
	if gz, ok := openGzipFallback(r, fsys, name); ok {
		defer gz.f.Close()
		rs, ok := gz.f.(io.ReadSeeker)
		if !ok {
			return false
		}
		writeStatic(w, r, name, rs, gz.info, true)
		return true
	}
	f, err := fsys.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		return false
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		return false
	}
	writeStatic(w, r, name, rs, info, false)
	return true
}

// writeStatic 设缓存头并把内容吐出去;precompressed 为真时标记响应用 gzip 编码。
// 注意 ServeContent 会按扩展名猜 Content-Type,这里传的是**原始文件名**(不带 .gz),
// 所以 .js 仍然被认成 JavaScript、.css 仍然是 CSS,不会因为压缩后缀变成 octet-stream。
func writeStatic(w http.ResponseWriter, r *http.Request, name string, rdr io.ReadSeeker, info fs.FileInfo, precompressed bool) {
	if precompressed {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Add("Vary", "Accept-Encoding")
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	http.ServeContent(w, r, path.Base(name), info.ModTime(), rdr)
}

type gzipFile struct {
	f    fs.File
	info fs.FileInfo
}

// openGzipFallback 在只有 <name>.gz 时返回它;客户端(或 HEAD 请求)不接受 gzip 时不算命中。
// HEAD 也要求客户端声明 gzip:否则头部会声称 gzip,而后续 GET 又拿不到,前后不一致。
func openGzipFallback(r *http.Request, fsys fs.FS, name string) (gzipFile, bool) {
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		return gzipFile{}, false
	}
	f, err := fsys.Open(name + ".gz")
	if err != nil {
		return gzipFile{}, false
	}
	info, err := f.Stat()
	if err != nil || info.IsDir() {
		f.Close()
		return gzipFile{}, false
	}
	return gzipFile{f: f, info: info}, true
}
