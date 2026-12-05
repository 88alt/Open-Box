package mihomo

import (
	"math/big"

	"github.com/timeflysoon/Open-Box/backend/internal/entrybypass"
)

// 网段小工具的实现搬到了 internal/entrybypass(两个内核共用一份,见那里的包注释)。
// 这里保留原来的名字:入口旁路的各个调用点(entrydirect / entrynft / routeshape …)不用改。

// Range 是一段连续地址(含两端);Family 是 4 或 6。
type Range = entrybypass.Range

// CIDR 是解析后的网段(Net 已按前缀掩掉主机位)。
type CIDR = entrybypass.CIDR

// ParseCIDR 解析 `地址` 或 `地址/前缀`。
func ParseCIDR(s string) (CIDR, bool) { return entrybypass.ParseCIDR(s) }

// ParseRanges 解析一组网段,解析不了的丢掉。
func ParseRanges(cidrs ...string) []Range { return entrybypass.ParseRanges(cidrs...) }

// MergeRanges 合并重叠 / 相邻的区间。
func MergeRanges(in []Range) []Range { return entrybypass.MergeRanges(in) }

// SubtractRanges 算 a 减去 holes。
func SubtractRanges(a, holes []Range) (kept, removed []Range) {
	return entrybypass.SubtractRanges(a, holes)
}

// FormatIP 把地址写成文本。
func FormatIP(family int, v *big.Int) string { return entrybypass.FormatIP(family, v) }

// RangesToCIDRs 把区间拆成最少的网段。
func RangesToCIDRs(in []Range) []string { return entrybypass.RangesToCIDRs(in) }

// familyBits 是地址族的位数。
func familyBits(family int) int { return entrybypass.FamilyBits(family) }
