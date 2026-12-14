package subs

import (
	"errors"
	"strings"
	"testing"
)

func TestShareCurlError511Shape(t *testing.T) {
	got := shareCurlError("http://127.0.0.1:9/nope", errors.New("无法连接订阅服务器 127.0.0.1(对方拒绝连接,端口没开或地址写错了)"))
	want := "curl: (7) Failed to connect to 127.0.0.1 port 9 after 0 ms: Error"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestShareFetchError511Shape(t *testing.T) {
	got := shareFetchError("http://127.0.0.1:9/nope", errors.New("无法连接订阅服务器 127.0.0.1(对方拒绝连接,端口没开或地址写错了)"))
	want := `failed to fetch subscription: Get "[已隐藏]": dial tcp 127.0.0.1:9: connect: connection refused`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if !strings.Contains(shareFetchError("https://example.com/x", errors.New("timeout")), "context deadline exceeded") {
		t.Fatal("https default port / timeout not mapped")
	}
}
