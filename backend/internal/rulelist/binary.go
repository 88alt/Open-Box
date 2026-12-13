package rulelist

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// 二进制名单(sing-box .srs、mihomo .mrs)的解码。
//
// 后端自己不解析这两种二进制格式,而是交给已安装的内核:
//   - .srs:`sing-box rule-set decompile`,得到规则集源码 JSON,再摊成下面 Parse 认得的文本行;
//   - .mrs:`mihomo convert-ruleset <behavior> mrs <in> <out>`,直接导出文本(一行一条,
//     域名类是 `+.example.com` / `example.com`,IP 类是网段)。mrs 文件头里写着 behavior,
//     传错会报 invalid behavior,所以 domain、ipcidr 各试一次。
//
// 解码出来的文本和手写的文本名单走同一套 Parse,于是后面的域名 / IP 拆分、
// 编成 .srs、两个内核的规则集准备全部不用改。

// BinaryKind 是二进制名单的种类。
type BinaryKind int

const (
	BinaryNone BinaryKind = iota
	BinarySRS
	BinaryMRS
)

const (
	decodeTimeout   = 60 * time.Second
	maxDecodedBytes = 64 << 20
	maxDiagBytes    = 4096
)

// DetectBinary 按文件头认二进制名单:.srs 以 "SRS" 开头,.mrs 是 zstd 帧(魔数 28 B5 2F FD)。
func DetectBinary(b []byte) BinaryKind {
	switch {
	case len(b) > 4 && b[0] == 'S' && b[1] == 'R' && b[2] == 'S':
		return BinarySRS
	case len(b) > 4 && b[0] == 0x28 && b[1] == 0xB5 && b[2] == 0x2F && b[3] == 0xFD:
		return BinaryMRS
	}
	return BinaryNone
}

// Decoder 把二进制名单解成 Parse 认得的文本。
type Decoder func(ctx context.Context, kind BinaryKind, body []byte) ([]byte, error)

// ExecDecoder 用已安装的内核解码。singBox / mihomo 为空时按名字在 PATH 里找;
// tmpDir 放临时文件(空 = 系统临时目录),用完即删。
func ExecDecoder(singBox, mihomo, tmpDir string) Decoder {
	return func(ctx context.Context, kind BinaryKind, body []byte) ([]byte, error) {
		switch kind {
		case BinarySRS:
			return decodeSRS(ctx, orDefault(singBox, "sing-box"), tmpDir, body)
		case BinaryMRS:
			return decodeMRS(ctx, orDefault(mihomo, "mihomo"), tmpDir, body)
		}
		return nil, ErrBinary
	}
}

func orDefault(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return v
}

type diagWriter struct {
	buf bytes.Buffer
}

func (w *diagWriter) Write(p []byte) (int, error) {
	if room := maxDiagBytes - w.buf.Len(); room > 0 {
		if len(p) > room {
			w.buf.Write(p[:room])
		} else {
			w.buf.Write(p)
		}
	}
	return len(p), nil
}

// run 跑一次内核命令;失败时把(截短的)输出带进错误。
func run(ctx context.Context, exe string, args ...string) error {
	cctx, cancel := context.WithTimeout(ctx, decodeTimeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, exe, args...)
	dw := &diagWriter{}
	cmd.Stdout, cmd.Stderr = dw, dw
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if cctx.Err() != nil {
			return fmt.Errorf("解码超时(%s)", decodeTimeout)
		}
		msg := strings.TrimSpace(dw.buf.String())
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxDecodedBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxDecodedBytes {
		return nil, fmt.Errorf("解码结果超过 %d MiB", maxDecodedBytes>>20)
	}
	return b, nil
}

func decodeSRS(ctx context.Context, bin, tmpDir string, body []byte) ([]byte, error) {
	exe, err := exec.LookPath(bin)
	if err != nil {
		return nil, errors.New("这是 sing-box 二进制名单(.srs),解码需要 sing-box 内核文件,当前没找到")
	}
	dir, err := os.MkdirTemp(tmpDir, "rulelist-*")
	if err != nil {
		return nil, fmt.Errorf("创建解码临时目录失败: %w", err)
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in.srs"), filepath.Join(dir, "out.json")
	if err := os.WriteFile(in, body, 0o600); err != nil {
		return nil, fmt.Errorf("写临时文件失败: %w", err)
	}
	if err := run(ctx, exe, "rule-set", "decompile", "--output", out, in); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("sing-box 解码 .srs 失败: %v", err)
	}
	raw, err := readLimited(out)
	if err != nil {
		return nil, fmt.Errorf("读取解码结果失败: %w", err)
	}
	text, err := srsSourceToText(raw)
	if err != nil {
		return nil, err
	}
	return text, nil
}

func decodeMRS(ctx context.Context, bin, tmpDir string, body []byte) ([]byte, error) {
	exe, err := exec.LookPath(bin)
	if err != nil {
		return nil, errors.New("这是 mihomo 二进制名单(.mrs),解码需要 mihomo 内核文件,当前没找到")
	}
	dir, err := os.MkdirTemp(tmpDir, "rulelist-*")
	if err != nil {
		return nil, fmt.Errorf("创建解码临时目录失败: %w", err)
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "in.mrs")
	if err := os.WriteFile(in, body, 0o600); err != nil {
		return nil, fmt.Errorf("写临时文件失败: %w", err)
	}
	var lastErr error
	for _, behavior := range []string{"domain", "ipcidr"} {
		out := filepath.Join(dir, "out-"+behavior+".txt")
		if err := run(ctx, exe, "convert-ruleset", behavior, "mrs", in, out); err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			lastErr = err
			continue
		}
		text, err := readLimited(out)
		if err != nil {
			return nil, fmt.Errorf("读取解码结果失败: %w", err)
		}
		return text, nil
	}
	if lastErr != nil {
		msg := lastErr.Error()
		if strings.Contains(msg, "unexpected EOF") || strings.Contains(msg, "truncated") || strings.Contains(msg, "incomplete") {
			return nil, errors.New("规则集文件不完整")
		}
		if strings.Contains(strings.ToLower(msg), "classical") {
			return nil, errors.New("不支持 classical 规则集")
		}
	}
	return nil, fmt.Errorf("mihomo 解码 .mrs 失败: %v", lastErr)
}

// srsSourceToText 把 sing-box 规则集源码 JSON 摊成 Parse 认得的文本行。
// 只取域名类和 ip_cidr;端口、进程名、logical 规则等名单文本表达不了,忽略。
func srsSourceToText(raw []byte) ([]byte, error) {
	var src struct {
		Rules []map[string]json.RawMessage `json:"rules"`
	}
	if err := json.Unmarshal(raw, &src); err != nil {
		return nil, fmt.Errorf("sing-box 的解码结果不是有效的规则集 JSON: %w", err)
	}
	prefix := []struct{ key, kind string }{
		{"domain", "DOMAIN"},
		{"domain_suffix", "DOMAIN-SUFFIX"},
		{"domain_keyword", "DOMAIN-KEYWORD"},
		{"domain_regex", "DOMAIN-REGEX"},
		{"ip_cidr", "IP-CIDR"},
	}
	var buf bytes.Buffer
	for _, r := range src.Rules {
		for _, p := range prefix {
			v, ok := r[p.key]
			if !ok {
				continue
			}
			for _, s := range stringsOf(v) {
				if s = strings.TrimSpace(s); s != "" {
					buf.WriteString(p.kind)
					buf.WriteByte(',')
					buf.WriteString(s)
					buf.WriteByte('\n')
				}
			}
		}
	}
	return buf.Bytes(), nil
}

// stringsOf 取 JSON 里的「字符串或字符串数组」。
func stringsOf(v json.RawMessage) []string {
	var one string
	if json.Unmarshal(v, &one) == nil {
		return []string{one}
	}
	var many []string
	if json.Unmarshal(v, &many) == nil {
		return many
	}
	return nil
}
