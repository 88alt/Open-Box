package singbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/geodata"
	"github.com/timeflysoon/Open-Box/backend/internal/store"
)

// 配置里的 route.rule_set 会引用一批本地文件(type=local)。sing-box 启动和 `sing-box check` 都要求它们存在,
// 所以部署之前要先把能生成的文件落盘。这里按 tag 把它们分成几类:
//
//	node-direct  obnode-direct / obnode-direct-ip:订阅节点的服务器域名 / 地址,走直连(源码 JSON,内容来自 Built.DirectHosts)
//	flip-flag    obflip-<id> / obflip-fallback:站点集「此刻走直连还是走代理」的开关(源码 JSON,内容取决于路由状态)
//	flip-dynamic obflip-byp-* / obflip-need-*:热切换的动态集(二进制 .srs,初始是占位,之后由热切换功能改写)
//	ruleset      其余(geoip-* / geosite-* / 用户规则集链接编成的 .srs):内容来自规则库或用户的名单
//
// 本文件负责内容完全确定的部分:node-direct、flip-dynamic 的占位,从随包规则库拷贝的 geoip-* / geosite-*,
// 以及 flip-flag(开关状态由 core 随配置给出,见 Built.FlipFlags)。用户规则集链接编成的 .srs 在 Missing 里如实报告。
const (
	KindNodeDirect  Kind = "node-direct"
	KindFlipFlag    Kind = "flip-flag"
	KindFlipDynamic Kind = "flip-dynamic"
	KindRuleset     Kind = "ruleset"

	nodeDirectDomainTag = "obnode-direct"
	nodeDirectIPTag     = "obnode-direct-ip"
	flipPrefix          = "obflip-"
	flipBypassPrefix    = "obflip-byp-"
	flipNeedPrefix      = "obflip-need-"

	// 空名单的占位(文档保留的域名 / 地址,真实流量碰不到):规则集不能真空,内核不建集合,之后再填就报错。
	placeholderDomain = "obnode-direct.invalid"
	placeholderCIDR4  = "192.0.2.255/32"
	placeholderCIDR6  = "2001:db8:ffff::ffff/128"

	compileTimeout = 30 * time.Second
	// 规则集源码里的 version:和内核 1.13 / 1.14 都认的 3 一致。
	ruleSetSourceVersion = 3

	// 从规则库拷贝的 .srs 的体积上限(与 geodata 解码上限一致)。
	maxGeoCopy = 32 << 20
	// 二进制规则集(.srs)的文件头:"SRS" 加一个版本字节。
	srsMagic = "SRS"
)

// Kind 是本地规则集文件的类别。
type Kind string

// LocalSet 是配置里一条本地规则集。
type LocalSet struct {
	Tag    string
	Format string // source / binary
	Path   string
}

// LocalSets 按出现顺序列出 cfg.route.rule_set 里的本地条目(同 tag 只留第一条)。
func LocalSets(cfg map[string]any) []LocalSet {
	route, _ := cfg["route"].(map[string]any)
	list, _ := route["rule_set"].([]any)
	seen := map[string]bool{}
	out := []LocalSet{}
	for _, o := range list {
		m, _ := o.(map[string]any)
		if m == nil || m["type"] != "local" {
			continue
		}
		tag, _ := m["tag"].(string)
		path, _ := m["path"].(string)
		format, _ := m["format"].(string)
		if tag == "" || path == "" || seen[tag] {
			continue
		}
		seen[tag] = true
		out = append(out, LocalSet{Tag: tag, Format: format, Path: path})
	}
	return out
}

// Classify 按 tag 判断类别。
func Classify(s LocalSet) Kind {
	switch {
	case s.Tag == nodeDirectDomainTag || s.Tag == nodeDirectIPTag:
		return KindNodeDirect
	case strings.HasPrefix(s.Tag, flipBypassPrefix) || strings.HasPrefix(s.Tag, flipNeedPrefix):
		return KindFlipDynamic
	case strings.HasPrefix(s.Tag, flipPrefix):
		return KindFlipFlag
	}
	return KindRuleset
}

// Missing 是没能落盘的本地规则集,以及原因。
type Missing struct {
	Tag    string `json:"tag"`
	Kind   Kind   `json:"kind"`
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// FilesReport 是一次落盘的结果。
type FilesReport struct {
	Written []string  `json:"written"` // 本次新写或改写的文件
	Kept    []string  `json:"kept"`    // 已存在、按约定保留不动的文件(热切换的动态集)
	Missing []Missing `json:"missing"` // 没能处理的:后面的部署步骤据此决定能不能继续
	// Degraded 是「能继续、但功能退化」的项:典型是规则库里没有某个分类
	// (发布包默认不含规则库),用空规则集占位。不阻断切换,但要报给用户看。
	Degraded []Missing `json:"degraded,omitempty"`
}

// OK 表示配置引用的本地规则集都已就位。
func (r *FilesReport) OK() bool { return len(r.Missing) == 0 }

// Files 把配置引用的本地规则集落盘。
type Files struct {
	SingBox string // sing-box 可执行文件,编译占位 .srs 用;空 = "sing-box"
	GeoDir  string // 随包规则库目录(只读,<分类名>.srs);空 = 没有规则库,geoip-* / geosite-* 如实报缺
}

// 热切换开关文件的内容(source 格式)。和 core 的 FlipFlagOn / FlipFlagOff 逐字节一致:
// 开 = 此刻不是直连(走代理或拒绝),network 对 tcp / udp 都命中,等于「匹配一切」;关 = 一条永远不会命中的域名。
const (
	flipFlagOnSource  = `{"version":3,"rules":[{"network":["tcp","udp"]}]}`
	flipFlagOffSource = `{"version":3,"rules":[{"domain":["obflip-off.invalid"]}]}`
)

// WriteLocalSets 不带开关状态:flip-flag 一律报缺。部署用 WriteLocalSetsFlip。
func (f Files) WriteLocalSets(ctx context.Context, cfg map[string]any, direct any) (*FilesReport, error) {
	return f.WriteLocalSetsFlip(ctx, cfg, direct, nil)
}

// WriteLocalSetsFlip 处理 cfg 引用的本地规则集:
//   - node-direct:每次按 direct(Built.DirectHosts)改写,没有地址时写占位;
//   - flip-dynamic:不存在才写占位(用 sing-box 编译),已存在的不动,免得覆盖热切换写进去的内容;
//   - ruleset 里的 geoip-* / geosite-*:从规则库目录拷到配置指定的路径(内容相同则不动),规则库里没有就报缺;
//   - flip-flag:按 flips(Built.FlipFlags)写开 / 关两种内容之一,每次部署都按最新状态改写(内容相同则不动);
//     flips 为 nil(core 没给)或没有这个 tag 就报缺;
//   - 其余 ruleset(用户规则集链接):这里生成不了,报在 Missing 里(原因写明白)。
//
// 单个文件失败不会中断其它文件,都记在 Missing 里;只有 ctx 取消这类整体性错误才返回 error。
func (f Files) WriteLocalSetsFlip(ctx context.Context, cfg map[string]any, direct any, flips map[string]bool) (*FilesReport, error) {
	rep := &FilesReport{Written: []string{}, Kept: []string{}, Missing: []Missing{}}
	domains, cidrs := directHostLists(direct)
	for _, s := range LocalSets(cfg) {
		if err := ctx.Err(); err != nil {
			return rep, err
		}
		kind := Classify(s)
		miss := func(reason string) {
			rep.Missing = append(rep.Missing, Missing{Tag: s.Tag, Kind: kind, Path: s.Path, Reason: reason})
		}
		switch kind {
		case KindNodeDirect:
			if s.Format != "source" {
				miss("格式应为 source,配置里是 " + s.Format)
				continue
			}
			data, err := nodeDirectSource(s.Tag, domains, cidrs)
			if err != nil {
				miss(err.Error())
				continue
			}
			if err := writeFile(s.Path, data); err != nil {
				miss(err.Error())
				continue
			}
			rep.Written = append(rep.Written, s.Path)
		case KindFlipDynamic:
			if s.Format != "binary" {
				miss("格式应为 binary,配置里是 " + s.Format)
				continue
			}
			if _, err := os.Stat(s.Path); err == nil {
				rep.Kept = append(rep.Kept, s.Path)
				continue
			}
			if err := f.writePlaceholderSRS(ctx, s.Path); err != nil {
				miss(err.Error())
				continue
			}
			rep.Written = append(rep.Written, s.Path)
		case KindFlipFlag:
			if s.Format != "source" {
				miss("格式应为 source,配置里是 " + s.Format)
				continue
			}
			on, known := flips[s.Tag]
			if !known {
				miss("core 没有给出这个开关此刻的状态(flipFlags 里没有它)")
				continue
			}
			data := []byte(flipFlagOffSource)
			if on {
				data = []byte(flipFlagOnSource)
			}
			if old, err := os.ReadFile(s.Path); err == nil && string(old) == string(data) {
				rep.Kept = append(rep.Kept, s.Path)
				continue
			}
			if err := writeFile(s.Path, data); err != nil {
				miss(err.Error())
				continue
			}
			rep.Written = append(rep.Written, s.Path)
		default:
			if !geodata.ValidTag(s.Tag) {
				// 用户规则集链接编成的 list-*:由 ListFiles.Sync 在生成配置前落盘,这里只确认文件在
				if hasSRS(s.Path) {
					rep.Kept = append(rep.Kept, s.Path)
				} else {
					miss("用户规则集链接的 .srs 还没有生成(拉取失败或没有走部署流程的规则集准备)")
				}
				continue
			}
			if s.Format != "binary" {
				miss("格式应为 binary,配置里是 " + s.Format)
				continue
			}
			changed, err := f.copyGeo(s.Tag, s.Path)
			var noClass *geoMissingError
			switch {
			case errors.As(err, &noClass):
				// 规则库没带这个分类(发布包默认不含规则库,见 packaging/versions.env 的 INCLUDE_GEODATA)。
				// 这时不能整体失败:一行 geosite-cn 缺失就让内核切不过去,用户连启动都做不到。
				// 写一个**空规则集**占位并记进 Degraded —— 该分类不命中任何东西,但内核能起来,
				// 其余分流照常工作,面板把「哪些分类退化了」显示给用户。
				if werr := f.writeGeoPlaceholderSRS(ctx, s.Tag, s.Path); werr != nil {
					miss("规则库里没有分类 " + s.Tag + ",且写占位规则集失败: " + werr.Error())
					continue
				}
				rep.Degraded = append(rep.Degraded, Missing{Tag: s.Tag, Kind: kind, Path: s.Path, Reason: "规则库里没有分类 " + s.Tag + ",已用空规则集占位(该分类不生效)"})
				rep.Written = append(rep.Written, s.Path)
			case err != nil:
				miss(err.Error())
			case changed:
				rep.Written = append(rep.Written, s.Path)
			default:
				rep.Kept = append(rep.Kept, s.Path)
			}
		}
	}
	return rep, nil
}

// directHostLists 从 core 返回的 directHosts({domains, cidrs} 或 null)取出两份名单。
func directHostLists(v any) (domains, cidrs []string) {
	m, _ := v.(map[string]any)
	pick := func(key string) []string {
		list, _ := m[key].([]any)
		out := []string{}
		for _, x := range list {
			if s, ok := x.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return pick("domains"), pick("cidrs")
}

type ruleSetSource struct {
	Version int              `json:"version"`
	Rules   []map[string]any `json:"rules"`
}

func marshalSource(rule map[string]any) ([]byte, error) {
	return json.Marshal(ruleSetSource{Version: ruleSetSourceVersion, Rules: []map[string]any{rule}})
}

// nodeDirectSource 生成 obnode-direct / obnode-direct-ip 的源码 JSON;名单为空时用占位。
func nodeDirectSource(tag string, domains, cidrs []string) ([]byte, error) {
	switch tag {
	case nodeDirectDomainTag:
		if len(domains) == 0 {
			domains = []string{placeholderDomain}
		}
		return marshalSource(map[string]any{"domain": domains})
	case nodeDirectIPTag:
		if len(cidrs) == 0 {
			cidrs = []string{placeholderCIDR4}
		}
		return marshalSource(map[string]any{"ip_cidr": cidrs})
	}
	return nil, fmt.Errorf("不认识的 node-direct 规则集 %q", tag)
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	if err := store.WriteFileAtomic(path, data, 0o600); err != nil {
		return fmt.Errorf("写文件失败: %w", err)
	}
	return nil
}

// writePlaceholderSRS 用 `sing-box rule-set compile` 把占位源码编成 .srs 再原子放到 path。
// 用已安装的内核编,得到的二进制格式版本和它一致。
func (f Files) writePlaceholderSRS(ctx context.Context, path string) error {
	src, err := marshalSource(map[string]any{"ip_cidr": []string{placeholderCIDR4, placeholderCIDR6}})
	if err != nil {
		return err
	}
	_, err = compileSRS(ctx, f.SingBox, path, src, "placeholder.json")
	return err
}

// writeGeoPlaceholderSRS 给规则库里缺失的 geosite-* / geoip-* 写空规则集占位。
//
// geosite-* 会被 DNS 规则引用,占位必须是纯域名:里面放 ip_cidr 的话,sing-box 1.14 起 DNS 规则里引用它就是
// Legacy Address Filter Fields,启动直接 FATAL(validate dns rule[N]: ... deprecated in sing-box 1.14.0)。
// geoip-* 只出现在路由规则里,占位仍用 ip_cidr(与 geoip 的内容形状一致)。
func (f Files) writeGeoPlaceholderSRS(ctx context.Context, tag, path string) error {
	if !strings.HasPrefix(tag, "geosite-") {
		return f.writePlaceholderSRS(ctx, path)
	}
	src, err := marshalSource(map[string]any{"domain": []string{"geosite-placeholder.invalid"}})
	if err != nil {
		return err
	}
	_, err = compileSRS(ctx, f.SingBox, path, src, "placeholder.json")
	return err
}

// compileSRS 把规则集源码 JSON 编成 .srs,原子放到 path。已有的文件内容完全相同则不改写(changed=false)。
// label 用来替换错误信息里的临时文件路径。
func compileSRS(ctx context.Context, singBox, path string, src []byte, label string) (changed bool, err error) {
	bin := singBox
	if bin == "" {
		bin = "sing-box"
	}
	exe, err := exec.LookPath(bin)
	if err != nil {
		return false, ErrNoSingBox
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, fmt.Errorf("创建目录失败: %w", err)
	}
	in, err := os.CreateTemp(dir, ".compile-*.json")
	if err != nil {
		return false, fmt.Errorf("创建临时文件失败: %w", err)
	}
	inName := in.Name()
	defer os.Remove(inName)
	if _, err := in.Write(src); err != nil {
		in.Close()
		return false, fmt.Errorf("写临时文件失败: %w", err)
	}
	if err := in.Close(); err != nil {
		return false, err
	}
	outName := inName + ".srs"
	defer os.Remove(outName)

	cctx, cancel := context.WithTimeout(ctx, compileTimeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, exe, "rule-set", "compile", "--output", outName, inName)
	lw := &limitedWriter{max: maxCheckOut}
	cmd.Stdout, cmd.Stderr = lw, lw
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if cctx.Err() != nil {
			return false, fmt.Errorf("sing-box rule-set compile 超时(%s)", compileTimeout)
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			msg := strings.TrimSpace(lw.buf.String())
			if msg == "" {
				msg = ee.Error()
			}
			return false, fmt.Errorf("sing-box rule-set compile 失败: %s", strings.ReplaceAll(msg, inName, label))
		}
		return false, fmt.Errorf("运行 sing-box 失败: %w", err)
	}
	data, err := os.ReadFile(outName)
	if err != nil {
		return false, fmt.Errorf("读编译结果失败: %w", err)
	}
	if len(data) == 0 {
		return false, errors.New("sing-box rule-set compile 没有产出文件")
	}
	if old, err := os.ReadFile(path); err == nil && string(old) == string(data) {
		return false, nil
	}
	if err := writeFile(path, data); err != nil {
		return false, err
	}
	return true, nil
}

// copyGeo 把规则库里的 <tag>.srs 拷到 dst(拷贝而不是软链:规则库目录可能在别的分区、随升级替换,
// 软链断了内核会起不来)。dst 已存在且内容完全相同则不动,返回 changed=false。
// 只做文件头检查("SRS"),不解码:解码是 sing-box check 的事,出错会在校验阶段暴露。
// geoMissingError 表示规则库目录里没有某个分类的 .srs。
// 单独成一种错误:调用方要能区分「规则库缺这一类」和「文件坏了 / 读不出来」——
// 前者可以用空规则集降级,后者不能。
type geoMissingError struct{ Tag string }

func (e *geoMissingError) Error() string { return "规则库里没有分类 " + e.Tag }

func (f Files) copyGeo(tag, dst string) (changed bool, err error) {
	if f.GeoDir == "" {
		return false, errors.New("没有配置规则库目录(-geo-dir),没法放入 " + tag)
	}
	src := filepath.Join(f.GeoDir, tag+".srs")
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() {
		return false, &geoMissingError{Tag: tag}
	}
	if fi.Size() > maxGeoCopy {
		return false, fmt.Errorf("规则库里的 %s 太大(超过 %d MiB)", tag, maxGeoCopy>>20)
	}
	if same, _ := sameFile(src, dst); same {
		return false, nil // 目标就是规则库里的那个文件(规则集目录直接指向规则库)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return false, fmt.Errorf("读规则库里的 %s 失败: %w", tag, err)
	}
	if len(data) < len(srsMagic)+1 || string(data[:len(srsMagic)]) != srsMagic {
		return false, fmt.Errorf("规则库里的 %s 不是有效的 .srs 文件", tag)
	}
	if old, err := os.ReadFile(dst); err == nil && string(old) == string(data) {
		return false, nil
	}
	if err := writeFile(dst, data); err != nil {
		return false, err
	}
	return true, nil
}

func sameFile(a, b string) (bool, error) {
	fa, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	fb, err := os.Stat(b)
	if err != nil {
		return false, err
	}
	return os.SameFile(fa, fb), nil
}

// hasSRS 报告 path 是不是一个文件头合格的 .srs。
func hasSRS(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, len(srsMagic)+1)
	n, _ := f.Read(head)
	return n == len(head) && string(head[:len(srsMagic)]) == srsMagic
}
