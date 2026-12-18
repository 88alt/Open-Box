//go:build !linux

package socketmark

import (
	"net"
)

// NewDialer 在非 Linux 平台不设置 SO_MARK(没有内核 tun 回环问题)。
func NewDialer() *net.Dialer { return &net.Dialer{} }

func directResolver() *net.Resolver { return nil }
