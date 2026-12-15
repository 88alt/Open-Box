package mihomo

// mihomo 部署的 auto_redirect 降级(对齐上游 v0.1.462 打包文件 index.mjs 的两处):
//   - :86  ci=async(e,t,r)  入口 nft 预检:nft --check --file;失败抛 "进内核前放行规则未通过 nftables 校验：…"
//           (带 entryFirewallFailed)。511 实测:第一次报 no buffer space available 不重试,直接降级
//           (462 的 PM 抬 rmem 重试在 511 上没有;按 511 不做)
//   - :94  HE              启动期 TUN 失败:错误文本命中 vC(retryableTun)时停内核、等 1.5s 再起一次
//   - :105 n_ 的降级闭包 $  版本>=openbox.8 且 auto-redirect===true 且没有绕过端口、没有启用的终端分流
//           → 关掉 tun.autoRedirect 重新装配、复检入口 nft,成功返回 warning 文案
//   - :108                  启动期 TUN 错误命中 TC(redirectTunFailure)时走同一个 $ 降级

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// redirectFallbackWarning 是降级成功后响应 warning 字段与 state message 的文案(index.mjs:105 的 R,逐字)。
const redirectFallbackWarning = "nftables 自动重定向不可用，Mihomo 已改用纯 TUN 兼容模式。终端需要使用本机或可用的 DNS 地址。"

// redirectPortsKeepMsg 是「有绕过端口/终端分流时不许降级」的提示尾巴(index.mjs:105 逐字)。
const redirectPortsKeepMsg = "当前端口或终端分流设置需要保留，请修复 nftables 后重试"

var (
	// tunRetryableRe 是 index.mjs:92 的 vC。
	tunRetryableRe = regexp.MustCompile(`(?i)device or resource busy|file exists|no buffer space available|cannot allocate memory|resource temporarily unavailable`)
	// redirectTunRe 是 index.mjs:92 的 TC。
	redirectTunRe = regexp.MustCompile(`(?i)auto[- ]redirect:\s*(?:setup nftables|missing nftables support|reload fw4 rules|apply fw4 rules|write fw4 rules|prepare fw4 rules)`)
	// openboxBuildRe 是 index.mjs:92 的 BE。
	openboxBuildRe = regexp.MustCompile(`-openbox\.(\d+)`)
	// nftOptUnsupportedRe 是 index.mjs:83 eE 的回退条件(--check/--file 不被支持时改用 nft -c -f)。
	nftOptUnsupportedRe = regexp.MustCompile(`(?i)(?:unrecognized|unknown|invalid) option.*--(?:check|file)`)
	spacesRe            = regexp.MustCompile(`\s+`)
)

// openboxBuildOfVersion 从 mihomo -v 里解析 -openbox.N 的 N(N 为 0 表示认不出)。
func openboxBuildOfVersion(line string) int {
	m := openboxBuildRe.FindStringSubmatch(line)
	if m == nil {
		return 0
	}
	n, _ := strconv.Atoi(m[1])
	return n
}

// openboxBuild 读当前 mihomo 的 openbox 序号。Version 为 nil 时直接跑 mihomo -v。
func (d *Deployer) openboxBuild(ctx context.Context) int {
	var line string
	if d.Version != nil {
		line = d.Version(ctx)
	} else if d.Mihomo != "" {
		line = singbox.ReadMihomoVersion(ctx, d.Mihomo).Raw
	}
	return openboxBuildOfVersion(line)
}

// BypassPortsConfiguredFromProfile 是降级条件里的「有绕过端口」(index.mjs:53 qo/Ua + :105 f=!!Ua(d.ports)):
// 只看 bypassPorts / bypassPortsWhitelist(bypassPortsMode==="whitelist" 时取后者),不读 nodePorts。
func BypassPortsConfiguredFromProfile(profile map[string]any) bool {
	return NormalizePorts(BypassPortsOf(profile).Ports) != ""
}

// ClientRoutesEnabledFromProfile 是降级条件里的「有启用的终端分流」(index.mjs:105 u.clientRoutes?.some(M=>M&&M.enabled!==!1))。
func ClientRoutesEnabledFromProfile(profile map[string]any) bool {
	list, _ := profile["clientRoutes"].([]any)
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if b, isBool := m["enabled"].(bool); isBool && !b {
			continue
		}
		return true
	}
	return false
}

// degradeToPureTun 对应 index.mjs:105 的降级闭包 $:
// 版本<8 或 auto-redirect 不为真 → 原样返回 cause;有绕过端口/启用的终端分流 → cause+"；…需要保留…";
// 重新装配 tun.autoRedirect=false 并对新入口规则复检 nft,成功返回新装配结果与 warning 文案。
func (d *Deployer) degradeToPureTun(ctx context.Context, res *BuildResult, cause error) (*BuildResult, string, error) {
	if res == nil || d.openboxBuild(ctx) < 8 || !autoRedirectOfMihomo(res.Config) {
		return nil, "", cause
	}
	if d.BypassPortsConfigured != nil && d.BypassPortsConfigured(ctx) {
		return nil, "", errors.New(cause.Error() + "；" + redirectPortsKeepMsg)
	}
	if d.ClientRoutesEnabled != nil && d.ClientRoutesEnabled(ctx) {
		return nil, "", errors.New(cause.Error() + "；" + redirectPortsKeepMsg)
	}
	if d.Rebuild == nil {
		return nil, "", cause
	}
	nb, err := d.Rebuild(ctx, map[string]any{"tun": map[string]any{"autoRedirect": false}})
	if err != nil {
		return nil, "", errors.New(cause.Error() + "；纯 TUN 兼容配置也未通过：" + err.Error())
	}
	if d.EntryPreflight != nil && strings.TrimSpace(nb.Entry) != "" {
		if err := d.EntryPreflight(ctx, nb.Entry); err != nil {
			return nil, "", errors.New(cause.Error() + "；纯 TUN 兼容配置也未通过：" + err.Error())
		}
	}
	return nb, redirectFallbackWarning, nil
}

// PreflightEntryNft 是 index.mjs:86 的 ci:把入口规则包进 table inet ob_check_<hex> 写临时文件,
// 跑 `nft --check --file`(不支持该选项时退回 `nft -c -f`)。失败直接返回错误;511 实测不重试。
func PreflightEntryNft(ctx context.Context, entry string) error {
	if strings.TrimSpace(entry) == "" {
		return nil
	}
	table := "ob_check_" + randomHex(6)
	path := filepath.Join(os.TempDir(), table+".nft")
	body := "table inet " + table + " {\n" + entry + "\n}\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return err
	}
	defer os.Remove(path)

	out, code := runNftCheck(ctx, path)
	if code == 0 {
		return nil
	}
	msg := strings.TrimSpace(out)
	if len(msg) > 500 {
		msg = msg[:500]
	}
	if msg == "" {
		msg = fmt.Sprintf("nft -c -f 退出码 %d，固件未返回错误详情", code)
	}
	return fmt.Errorf("进内核前放行规则未通过 nftables 校验：%s", msg)
}

// runNftCheck 跑 `nft --check --file`;输出为空或提示不支持该选项时退回 `nft -c -f`(index.mjs:83 eE)。
func runNftCheck(ctx context.Context, path string) (string, int) {
	out, code := execNft(ctx, "--check", "--file", path)
	if code != 0 && (strings.TrimSpace(out) == "" || nftOptUnsupportedRe.MatchString(out)) {
		if out2, code2 := execNft(ctx, "-c", "-f", path); code2 == 0 || strings.TrimSpace(out2) != "" {
			return out2, code2
		}
		return out, code
	}
	return out, code
}

func execNft(ctx context.Context, args ...string) (string, int) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, "nft", args...)
	var buf strings.Builder
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	out := buf.String()
	if err == nil {
		return out, 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out, ee.ExitCode()
	}
	if strings.TrimSpace(out) != "" {
		out += " " + err.Error()
	} else {
		out = err.Error()
	}
	return out, 1
}

// queryMihomoTunError 问 mihomo 的 GET /openbox/tun(index.mjs:94 的 y.error)。查不到/非 200 一律当空。
func queryMihomoTunError(ctx context.Context, addr, secret string) string {
	cctx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	u := url.URL{Scheme: "http", Host: dialControllerAddr(addr), Path: "/openbox/tun"}
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return ""
	}
	if secret != "" {
		req.Header.Set("Authorization", "Bearer "+secret)
	}
	resp, err := (&http.Client{Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	var v struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &v) != nil {
		return ""
	}
	return strings.TrimSpace(v.Error)
}

// tunFailureText 把 /openbox/tun 的 error 文本整理成 462 的样子(超过 1500 字取头 360 + 尾 1080,空白折叠)。
func tunFailureText(b string) string {
	s := b
	if len(b) > 1500 {
		s = b[:360] + " … " + b[len(b)-1080:]
	}
	return spacesRe.ReplaceAllString(s, " ")
}

