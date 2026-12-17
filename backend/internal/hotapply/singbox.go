package hotapply

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/timeflysoon/Open-Box/backend/internal/hotswap"
	"github.com/timeflysoon/Open-Box/backend/internal/kernelhttp"
	"github.com/timeflysoon/Open-Box/backend/internal/singbox"
)

// Doer 是发一次内核控制接口请求(测试里换成假的)。
type Doer func(ctx context.Context, method, path string, body []byte, secret string) (status int, resp []byte, err error)

// DoHTTP 是真实的请求:走控制接口共享连接池(与其它控制接口调用一致),60 秒超时(上游同值)。
func DoHTTP(addr, secret string) Doer {
	return func(ctx context.Context, method, path string, body []byte, _ string) (int, []byte, error) {
		cctx, cancel := context.WithTimeout(ctx, 60*time.Second)
		defer cancel()
		u := url.URL{Scheme: "http", Host: addr}
		if i := strings.IndexByte(path, '?'); i >= 0 {
			// 控制接口的查询参数(如 mihomo PUT /configs?force=true)不能塞进 Path:
			// url.URL.String 会把 ? 编码成 %3F,服务器按路径匹配直接回 404。
			u.Path, u.RawQuery = path[:i], path[i+1:]
		} else {
			u.Path = path
		}
		req, err := http.NewRequestWithContext(cctx, method, u.String(), bytes.NewReader(body))
		if err != nil {
			return 0, nil, err
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if secret != "" {
			req.Header.Set("Authorization", "Bearer "+secret)
		}
		resp, err := kernelhttp.Do(req)
		if err != nil {
			return 0, nil, err
		}
		data, rerr := kernelhttp.ReadBody(resp, 1<<20)
		if rerr != nil {
			return 0, nil, rerr
		}
		return resp.StatusCode, data, nil
	}
}

// SingBoxSwap 是 sing-box 的在线换出站流程。
type SingBoxSwap struct {
	// ConfigFile 是正式配置(config.json):既是「内核正在跑的」,也是换成功之后要写回去的。
	ConfigFile string
	// Build 按此刻的设置现算一份配置。
	Build func(ctx context.Context) (*singbox.Built, error)
	// Check 把一份待应用的配置交给 `sing-box check`。
	Check func(ctx context.Context, data []byte) error
	// WriteConfig 原子写 ConfigFile(0600)。
	WriteConfig func(data []byte) error
	// WriteNodeDirect 重写「订阅和节点站点直连」的规则集(内容变了才写),返回改写过的 tag。
	WriteNodeDirect func(ctx context.Context, cfg map[string]any, direct any) ([]string, error)
	// Controller 从正式配置里读控制地址和 secret。
	Controller func() (addr, secret string, err error)
	// Do 发请求(默认见 DoHTTP)。
	Do Doer
	// SyncPlan 非 nil:换成功之后把新的故障转移计划交给调用方(它负责比对、落盘、让管理器重载)。
	// 组的成员列表跟着节点走,节点增删之后计划里留着旧 tag,故障转移会去选一个内核里不存在的名字。
	SyncPlan func(ctx context.Context, plan any)
}

// Apply 跑一次。失败时 config.json 一个字节都不动。
func (s *SingBoxSwap) Apply(ctx context.Context, track NodeTracker, deploying func() bool) Result {
	raw, err := os.ReadFile(s.ConfigFile)
	if err != nil {
		// 内核在跑但没有配置:不是我们能判断的情形,交给「待重启」那套
		return Result{OK: true, Skipped: "not-deployed"}
	}
	var deployed map[string]any
	if err := json.Unmarshal(raw, &deployed); err != nil {
		return Result{OK: true, Skipped: "not-deployed"}
	}
	built, err := s.Build(ctx)
	if err != nil {
		return Result{OK: false, Reason: "generate", Message: err.Error()}
	}
	if built == nil || built.Config == nil {
		return Result{OK: false, Reason: "generate", Message: "没有生成出配置"}
	}
	fresh := built.Config

	plan, err := hotswap.PlanOutboundUpdate(deployed, fresh)
	if err != nil {
		// 没法在线换(endpoint/出站换种类、依赖成环):留给重启
		return Result{OK: false, Reason: "plan", Message: err.Error()}
	}
	total := plan.Total()

	next := deployed
	if total > 0 {
		next = hotswap.WithOutbounds(deployed, fresh)
		data, err := json.Marshal(next)
		if err != nil {
			return Result{OK: false, Reason: "generate", Message: "序列化配置失败:" + err.Error()}
		}
		if err := s.Check(ctx, data); err != nil {
			return Result{OK: false, Reason: "validate", Message: "sing-box 校验未通过:" + err.Error()}
		}
		addr, secret, err := s.Controller()
		if err != nil {
			return Result{OK: false, Reason: "kernel", Message: err.Error()}
		}
		do := s.Do
		if do == nil {
			do = DoHTTP(addr, secret)
		}
		status, resp, err := do(ctx, http.MethodPut, "/openbox/outbounds", plan.Body(), secret)
		if err != nil {
			return Result{OK: false, Reason: "kernel", Message: "内核接口不通:" + err.Error()}
		}
		// 老内核(tcp12 及以前)没有这个接口:只能重启
		if status == http.StatusNotFound {
			return Result{OK: false, Reason: "kernel-old", Message: "内核版本太老,不支持在线替换节点"}
		}
		if status < 200 || status >= 300 {
			// 409 / 400:内核核对没过,什么都没动;500:建到一半失败,前面的已经换了 —— 两种都留给重启收拾,
			// 配置文件不动(运行中的配置和新的还是不一样,「待重启」会提示)
			return Result{OK: false, Reason: "kernel-error", Message: kernelMessage(resp, status)}
		}
		if deploying != nil && deploying() {
			// 部署刚好开始了:它会按同一批输入重写 config.json,这次不写(内核里的出站已经是新的,
			// 盘上那份交给部署;它部署成功时会整份记指纹,不会留下「待重启」)
			return Result{OK: true, Changed: total}
		}
		if err := s.WriteConfig(data); err != nil {
			return Result{OK: false, Reason: "error", Message: "配置文件写不回去:" + err.Error()}
		}
	}

	if total > 0 && s.SyncPlan != nil {
		s.SyncPlan(ctx, built.Failover)
	}

	// 订阅和节点站点直连的规则集:内容变了才写,内核自己重新加载(source 格式 + fswatch)
	var nodeDirect []string
	if built.DirectHosts != nil && s.WriteNodeDirect != nil {
		written, err := s.WriteNodeDirect(ctx, next, built.DirectHosts)
		if err != nil {
			return Result{OK: false, Reason: "error", Message: "写节点直连规则集失败:" + err.Error()}
		}
		nodeDirect = written
	}

	if total == 0 && len(nodeDirect) == 0 {
		return Result{OK: true}
	}
	// 内核里的出站已经是新的(或者节点直连的名单已经写进规则集):把「节点」这一组记成已应用。
	// DNS / 分流 / 入站还是旧配置,那几组继续报。
	if track != nil {
		// 记不上只影响右上角提示(会多报一次重启),不影响这次换的结果
		_ = track.RecordNodes(ctx)
	}
	return Result{
		OK: true, Changed: total,
		Created: plan.Created, Replaced: plan.Replaced, Removed: plan.Remove,
		NodeDirect: nodeDirect,
	}
}

// kernelMessage 从内核的响应里抠出 message(老内核的 404 不是 JSON,这里兜住)。
func kernelMessage(resp []byte, status int) string {
	var body struct {
		Message string `json:"message"`
	}
	if err := json.Unmarshal(resp, &body); err == nil && body.Message != "" {
		return body.Message
	}
	return fmt.Sprintf("HTTP %d", status)
}
