//go:build !linux

package kernelgen

import (
	"net"

	"github.com/timeflysoon/Open-Box/backend/internal/socketmark"
)

// newDirectLookupDialer 在非 Linux 平台不设置 SO_MARK(没有内核 tun 回环问题)。
func newDirectLookupDialer() *net.Dialer { return socketmark.NewDialer() }
