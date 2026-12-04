package rulelist

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDetectBinary(t *testing.T) {
	cases := []struct {
		name string
		in   []byte
		want BinaryKind
	}{
		{"srs", []byte("SRS\x02xxxx"), BinarySRS},
		{"mrs(zstd 帧)", []byte{0x28, 0xB5, 0x2F, 0xFD, 0x00, 0x01}, BinaryMRS},
		{"文本", []byte("DOMAIN,example.com\n"), BinaryNone},
		{"太短", []byte("SRS"), BinaryNone},
		{"空", nil, BinaryNone},
	}
	for _, c := range cases {
		if got := DetectBinary(c.in); got != c.want {
			t.Errorf("%s: DetectBinary = %v, 想要 %v", c.name, got, c.want)
		}
	}
}

func TestSRSSourceToText(t *testing.T) {
	raw := []byte(`{"version":3,"rules":[
		{"domain":["a.example.com"],"domain_suffix":["example.org","example.net"]},
		{"domain_keyword":"kw","domain_regex":["^x\\d+$"],"ip_cidr":["1.2.3.0/24","2001:db8::/32"]},
		{"type":"logical","mode":"and","rules":[{"domain":["skip.example"]}]},
		{"port":[443]}
	]}`)
	text, err := srsSourceToText(raw)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{TypeDomain, "a.example.com"},
		{TypeDomainSuffix, "example.org"},
		{TypeDomainSuffix, "example.net"},
		{TypeDomainKeyword, "kw"},
		{TypeDomainRegex, `^x\d+$`},
		{TypeIPCIDR, "1.2.3.0/24"},
		{TypeIPCIDR, "2001:db8::/32"},
	}
	if !reflect.DeepEqual(res.Entries, want) {
		t.Fatalf("条目 = %v, 想要 %v", res.Entries, want)
	}
	if _, err := srsSourceToText([]byte("不是 JSON")); err == nil {
		t.Fatal("坏 JSON 应报错")
	}
}

// 装了解码器:二进制内容先解码再解析;没装:照旧报 ErrBinary;解码失败:原样带出原因。
func TestServiceDecodesBinary(t *testing.T) {
	bin := []byte("SRS\x02\x00payload") // 含 NUL,和真实 .srs 一样会被 looksBinary 认出
	fetch := func(context.Context, string) ([]byte, error) { return bin, nil }

	if _, err := NewService(fetch).Load(context.Background(), "http://x/a.srs"); !errors.Is(err, ErrBinary) {
		t.Fatalf("没装解码器应报 ErrBinary, 得到 %v", err)
	}

	var gotKind BinaryKind
	dec := func(_ context.Context, k BinaryKind, b []byte) ([]byte, error) {
		gotKind = k
		return []byte("DOMAIN-SUFFIX,example.com\nIP-CIDR,10.0.0.0/8\n"), nil
	}
	s := NewService(fetch).WithDecoder(dec)
	res, err := s.Load(context.Background(), "http://x/a.srs")
	if err != nil {
		t.Fatal(err)
	}
	if gotKind != BinarySRS || len(res.Entries) != 2 {
		t.Fatalf("kind=%v entries=%v", gotKind, res.Entries)
	}
	if txt, err := s.LoadRaw(context.Background(), "http://x/a.srs"); err != nil || txt == "" {
		t.Fatalf("LoadRaw = %q, %v", txt, err)
	}

	boom := errors.New("sing-box 解码 .srs 失败: x")
	s = NewService(fetch).WithDecoder(func(context.Context, BinaryKind, []byte) ([]byte, error) { return nil, boom })
	if _, err := s.Load(context.Background(), "http://x/a.srs"); !errors.Is(err, boom) {
		t.Fatalf("解码失败应原样带出, 得到 %v", err)
	}

	// 文本内容不经过解码器
	called := false
	text := func(context.Context, string) ([]byte, error) { return []byte("DOMAIN,a.com\n"), nil }
	s = NewService(text).WithDecoder(func(context.Context, BinaryKind, []byte) ([]byte, error) { called = true; return nil, nil })
	if _, err := s.Load(context.Background(), "http://x/a.list"); err != nil || called {
		t.Fatalf("文本名单不该走解码器: err=%v called=%v", err, called)
	}
}

// 以下两个用真实内核做端到端:PATH 里没有就跳过。

func TestExecDecoderSRS(t *testing.T) {
	sb, err := exec.LookPath("sing-box")
	if err != nil {
		t.Skip("没有 sing-box")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "in.json")
	srs := filepath.Join(dir, "in.srs")
	// 域名和 IP 混在一份里:正是「官方版直接下载的 .srs」的形状
	if err := os.WriteFile(src, []byte(`{"version":3,"rules":[{"domain_suffix":["example.com"],"ip_cidr":["1.2.3.0/24"]}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sb, "rule-set", "compile", "--output", srs, src).CombinedOutput(); err != nil {
		t.Skipf("编译 .srs 失败: %v %s", err, out)
	}
	body, _ := os.ReadFile(srs)
	if DetectBinary(body) != BinarySRS {
		t.Fatalf("编出来的文件没被认成 .srs")
	}
	text, err := ExecDecoder("", "", dir)(context.Background(), BinarySRS, body)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{{TypeDomainSuffix, "example.com"}, {TypeIPCIDR, "1.2.3.0/24"}}
	if !reflect.DeepEqual(res.Entries, want) {
		t.Fatalf("条目 = %v, 想要 %v", res.Entries, want)
	}
}

func TestExecDecoderMRS(t *testing.T) {
	mh, err := exec.LookPath("mihomo")
	if err != nil {
		t.Skip("没有 mihomo")
	}
	dir := t.TempDir()
	for _, c := range []struct {
		behavior, text string
		want           []Entry
	}{
		{"domain", "+.example.com\nwww.example.org\n", []Entry{{TypeDomainSuffix, "example.com"}, {TypeDomain, "www.example.org"}}},
		{"ipcidr", "1.2.3.0/24\n2001:db8::/32\n", []Entry{{TypeIPCIDR, "1.2.3.0/24"}, {TypeIPCIDR, "2001:db8::/32"}}},
	} {
		in, out := filepath.Join(dir, c.behavior+".txt"), filepath.Join(dir, c.behavior+".mrs")
		if err := os.WriteFile(in, []byte(c.text), 0o600); err != nil {
			t.Fatal(err)
		}
		if o, err := exec.Command(mh, "convert-ruleset", c.behavior, "text", in, out).CombinedOutput(); err != nil {
			t.Skipf("编 .mrs 失败: %v %s", err, o)
		}
		body, _ := os.ReadFile(out)
		if DetectBinary(body) != BinaryMRS {
			t.Fatalf("%s: 没被认成 .mrs", c.behavior)
		}
		text, err := ExecDecoder("", "", dir)(context.Background(), BinaryMRS, body)
		if err != nil {
			t.Fatalf("%s: %v", c.behavior, err)
		}
		res, err := Parse(text)
		if err != nil {
			t.Fatalf("%s: %v", c.behavior, err)
		}
		if !reflect.DeepEqual(res.Entries, c.want) {
			t.Fatalf("%s: 条目 = %v, 想要 %v", c.behavior, res.Entries, c.want)
		}
	}
}

func TestExecDecoderMissingBinary(t *testing.T) {
	d := ExecDecoder("/nonexistent/sing-box", "/nonexistent/mihomo", t.TempDir())
	for _, k := range []BinaryKind{BinarySRS, BinaryMRS} {
		if _, err := d(context.Background(), k, []byte("x")); err == nil {
			t.Errorf("kind=%v: 内核不存在应报错", k)
		}
	}
}
