//go:build !linux

package egresscountry

// hasSocketMark 报告这个平台能不能给连接打 SO_MARK:只有 Linux 有,其它平台一律不加 default_mark。
func hasSocketMark() bool { return false }
