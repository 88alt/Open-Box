package route

import (
	"errors"
	"io"
	"net"
	"testing"
)

func TestOpenBoxNormalStreamCloseLogClassification(t *testing.T) {
	normal := []error{
		io.EOF,
		net.ErrClosed,
		errors.New("stream 128 canceled by remote with error code 0"),
		errors.New("stream 4 canceled by local with error code 0"),
		errors.New("hysteria2: stream 9 canceled by remote with error code 0: EOF"),
	}
	for _, err := range normal {
		if !isNormalStreamCloseError(err) {
			t.Fatalf("expected normal close classification for %q", err)
		}
	}

	realErrors := []error{
		errors.New("stream 128 canceled by remote with error code 1"),
		errors.New("stream 128 canceled by remote with error code 0x100"),
		errors.New("stream 128 canceled by remote with error code 01"),
		errors.New("dial tcp 1.2.3.4:443: i/o timeout"),
		errors.New("connect: connection refused"),
	}
	for _, err := range realErrors {
		if isNormalStreamCloseError(err) {
			t.Fatalf("expected real error classification for %q", err)
		}
	}
}
