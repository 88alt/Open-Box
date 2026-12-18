//go:build linux

package kernelgen

import (
	"net"

	"github.com/timeflysoon/Open-Box/backend/internal/socketmark"
)

// newDirectLookupDialer 给装配期查询订阅/节点域名的 socket 打上内核出站标记。
// 返回的 Dialer 只用于 lookupDirectHosts 的解析,不改变进程里其它连接。
func newDirectLookupDialer() *net.Dialer { return socketmark.NewDialer() }
