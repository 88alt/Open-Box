//go:build linux

package egresscountry

// hasSocketMark 报告这个平台能不能给连接打 SO_MARK(Linux 的 netfilter 标记)。
// 能打标记的平台上,sing-box 的 route.default_mark 才会被接受;别的平台写了就是配置不合法。
func hasSocketMark() bool { return true }
