package server

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strconv"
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
		// 511 实测:/index.html 与任意目录下的 .../index.html 都 301 到相对 ./ (无正文、无 Content-Type);
		// /index.html/ 定向到 ../index.html。462 是 200/404,两版不一致,按口径对齐 511。
		if strings.HasSuffix(r.URL.Path, "/index.html") {
			loc := "./"
			if q := r.URL.RawQuery; q != "" {
				loc += "?" + q
			}
			if r.URL.Path != "/index.html" {
				w.Header().Set("Cache-Control", "no-cache")
			}
			writeEmptyRedirect(w, loc)
			return
		}
		if r.URL.Path == "/index.html/" {
			loc := "../index.html"
			if q := r.URL.RawQuery; q != "" {
				loc += "?" + q
			}
			writeEmptyRedirect(w, loc)
			return
		}
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		// 511 实测:/API/health、/Api/health 等大小写变体不是 API 路由,也不回落 index,
		// 而是纯文本 404(静态回落只接受非 /api/ 前缀的路径,忽略大小写)。
		if strings.HasPrefix(strings.ToLower(name), "api/") {
			http.NotFound(w, r)
			return
		}
		if name == "" {
			name = "index.html"
		}
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && name == "sw.js" {
			serveInline(w, r, upstreamSWJS)
			return
		}
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) && name == "registerSW.js" {
			serveInline(w, r, upstreamRegisterSWJS)
			return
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

func serveInline(w http.ResponseWriter, r *http.Request, body string) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = io.WriteString(w, body)
	}
}

func writeEmptyRedirect(w http.ResponseWriter, loc string) {
	w.Header().Set("Location", loc)
	w.Header().Set("Content-Length", "0")
	w.WriteHeader(http.StatusMovedPermanently)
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
	// 511 实测:只有 assets/ 下的预压缩文件走 gzip；顶层 index.html/sw.js/图标等即使存在 .gz
	// 也返回未压缩原文件(否则入口页会多出 Content-Encoding/Vary 与 chunked,和 .5 不一致)。
	if strings.HasPrefix(name, "assets/") {
		if gz, ok := openGzipFallback(r, fsys, name); ok {
			defer gz.f.Close()
			rs, ok := gz.f.(io.ReadSeeker)
			if !ok {
				return false
			}
			writeStatic(w, r, name, rs, gz.info, true)
			return true
		}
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
	switch {
	case strings.HasPrefix(name, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case name == "index.html":
		w.Header().Set("Cache-Control", "no-cache")
	case name == "sw.js" || name == "registerSW.js":
		// 511 的 Service Worker 入口:application/javascript + no-store。
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	}
	// Go 新版对 .ico 猜 image/vnd.microsoft.icon;511 实测回 image/x-icon。
	if strings.HasSuffix(strings.ToLower(name), ".ico") {
		w.Header().Set("Content-Type", "image/x-icon")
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
