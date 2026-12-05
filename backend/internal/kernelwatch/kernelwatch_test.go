package kernelwatch

// 这套判定是从上游 v0.1.462 system/deploy.mjs 第 8~9 步抄过来的,所以测试直接按上游的五个场景写:
// 晚崩回滚、晚崩降级成功、新部署开始就停手、在跑但 auto_redirect 崩了、读不到状态算没在跑。
// 时间都调成毫秒级:这些逻辑跟真实时长无关,跟顺序和条件有关。

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	lineAutoRedirect = `Fri Dec  4 21:35:08 2026 daemon.err sing-box[200]: FATAL start service: start inbound/tun[tun-in]: auto-redirect: setup nftables: exit status 1`
	lineTunStart     = `Fri Dec  4 21:35:08 2026 daemon.err sing-box[200]: FATAL start service: start inbound/tun[tun-in]: starting TUN interface: device or resource busy`
	lineTransient    = `Fri Dec  4 21:35:08 2026 daemon.err sing-box[200]: FATAL start service: start inbound/tun[tun-in]: auto-redirect: setup nftables: no buffer space available`
	lineNoise        = `Fri Dec  4 21:35:08 2026 daemon.info sing-box[200]: inbound/tun[tun-in]: started at tun0`
)

func TestMarkOfAndLastFatal(t *testing.T) {
	before := []string{lineNoise, lineAutoRedirect}
	mark := MarkOf(before)
	if mark.Last != lineAutoRedirect {
		t.Fatalf("标记应是最后一行,得到 %q", mark.Last)
	}
	if !mark.Pids["200"] {
		t.Fatalf("标记里该记下已经出现过的进程号,得到 %v", mark.Pids)
	}

	// 标记之后新进程的 FATAL 才算这次的
	lines := append(append([]string{}, before...), lineTunStart)
	got := LastFatal(lines, mark, false)
	if !strings.Contains(got, "device or resource busy") {
		t.Fatalf("该取到标记之后那条 FATAL,得到 %q", got)
	}
	// 前缀与色码要去掉,只留内核自己那句话
	if strings.HasPrefix(got, "Fri Dec") || strings.Contains(got, "sing-box[200]:") {
		t.Fatalf("syslog 前缀没去掉:%q", got)
	}
}

func TestLastFatalIgnoresOldPidWhenMarkRotated(t *testing.T) {
	// logread 是环形缓冲:标记那一行被挤掉了,只能按「没出现过的进程号」认
	lines := []string{withPid(lineTunStart, 300), lineNoise}
	mark := MarkOf([]string{lineNoise, lineAutoRedirect}) // 只见过 200
	got := LastFatal(lines, mark, false)
	if !strings.Contains(got, "device or resource busy") {
		t.Fatalf("缓冲转一圈后该按新进程号认 FATAL,得到 %q", got)
	}
}

// withPid 换掉日志行里的进程号(同一个常量要分别扮演新旧进程)。
func withPid(line string, pid int) string {
	return logPid.ReplaceAllString(line, "sing-box["+strconv.Itoa(pid)+"]")
}

func TestLastFatalNewPidsOnlySkipsOldKernel(t *testing.T) {
	// 旧内核被停掉时晚到的 FATAL 也在标记后面,不算这次的原因
	mark := MarkOf([]string{lineNoise})
	lines := []string{lineAutoRedirect} // 200 是旧进程
	if got := LastFatal(lines, mark, true); got != "" {
		t.Fatalf("旧进程的 FATAL 不该算这次的,得到 %q", got)
	}
}

func TestRetryTunStartOnlyOnce(t *testing.T) {
	r := &Retry{Comm: Comm{Name: "sing-box"}}
	wait, again := r.Next(lineTunStart)
	if !again || wait != StartRetrySettle {
		t.Fatalf("起 tun 撞旧状态应再起一次(等 %s),得到 %s/%v", StartRetrySettle, wait, again)
	}
	if _, again := r.Next(lineTunStart); again {
		t.Fatal("原样再起只该试一次,第二次该放手去降级/回滚")
	}
}

func TestRetryTransientThreeTimes(t *testing.T) {
	r := &Retry{Comm: Comm{Name: "sing-box", AutoRedirectFatal: AutoRedirectFatal}, AutoRedirect: true}
	for i, want := range TransientWaits {
		wait, again := r.Next(lineTransient)
		if !again || wait != want {
			t.Fatalf("第 %d 次临时性错误应等 %s 再起,得到 %s/%v", i+1, want, wait, again)
		}
	}
	if _, again := r.Next(lineTransient); again {
		t.Fatal("临时性错误最多三次,第四次该放手")
	}
}

func TestRetryGivesUpOnUnknownFatal(t *testing.T) {
	r := &Retry{Comm: Comm{Name: "sing-box"}}
	if _, again := r.Next("FATAL 别的问题"); again {
		t.Fatal("认不出来的 FATAL 不该盲目重试")
	}
	if _, again := r.Next(""); again {
		t.Fatal("没有 FATAL 就没有重试的依据")
	}
}

// watcher 造一个可控的盯防:所有等待都变成毫秒,状态按脚本返回。
func watcher(t *testing.T, running []bool, fatals []string, autoRedirect bool) (*Watcher, *[]string) {
	t.Helper()
	old := LateWaits
	LateWaits = []time.Duration{time.Millisecond}
	t.Cleanup(func() { LateWaits = old })

	steps := 0
	actions := &[]string{}
	w := &Watcher{
		Comm:         Comm{Name: "sing-box"},
		AutoRedirect: autoRedirect,
		Status: func(context.Context) (bool, error) {
			if steps < len(running) {
				return running[steps], nil
			}
			return running[len(running)-1], nil
		},
		Mark: func(context.Context) Mark { return MarkOf(nil) },
		Fatal: func(_ context.Context, _ Mark, _ bool) string {
			i := steps
			if i >= len(fatals) {
				i = len(fatals) - 1
			}
			return fatals[i]
		},
		Rebuild: func(context.Context) error { *actions = append(*actions, "rebuild"); return nil },
		Restart: func(context.Context) error { *actions = append(*actions, "restart"); return nil },
		Rollback: func(context.Context) string {
			*actions = append(*actions, "rollback")
			return "已恢复直连"
		},
		Sleep: func(context.Context, time.Duration) bool {
			steps++
			return true
		},
	}
	return w, actions
}

func TestWatcherStaysQuietWhileRunning(t *testing.T) {
	w, actions := watcher(t, []bool{true}, []string{""}, false)
	if out := w.Run(context.Background()); out != nil {
		t.Fatalf("一直在跑就不该写回状态,得到 %+v", out)
	}
	if len(*actions) != 0 {
		t.Fatalf("一直在跑不该动内核,得到 %v", *actions)
	}
}

func TestWatcherLateCrashRollsBack(t *testing.T) {
	w, actions := watcher(t, []bool{false}, []string{lineTunStart}, false)
	out := w.Run(context.Background())
	if out == nil || out.OK {
		t.Fatalf("晚崩该回滚并报失败,得到 %+v", out)
	}
	if out.Stage != "verify" {
		t.Fatalf("阶段应是 verify,得到 %q", out.Stage)
	}
	if !strings.Contains(out.Message, "内核启动后崩溃") || !strings.Contains(out.Message, "device or resource busy") {
		t.Fatalf("提示该带上内核原话,得到 %q", out.Message)
	}
	if !strings.Contains(out.Message, "已恢复直连") {
		t.Fatalf("提示该带上回滚结果,得到 %q", out.Message)
	}
	if got := strings.Join(*actions, ","); got != "rollback" {
		t.Fatalf("该只回滚、不该降级,得到 %s", got)
	}
}

func TestWatcherLateCrashWithoutFatal(t *testing.T) {
	// 被杀 / OOM 没留日志:上游那句「内核启动后未在运行」
	w, _ := watcher(t, []bool{false}, []string{""}, false)
	out := w.Run(context.Background())
	if out == nil || out.OK || !strings.Contains(out.Message, "内核启动后未在运行") {
		t.Fatalf("没有 FATAL 时该报「未在运行」,得到 %+v", out)
	}
}

func TestWatcherFallsBackToPureTun(t *testing.T) {
	// auto_redirect 崩了:先降级重建 + 重启,3 秒后确认在跑 → 报成功但带降级说明
	w, actions := watcher(t, []bool{false, false, true}, []string{lineAutoRedirect, lineAutoRedirect, ""}, true)
	out := w.Run(context.Background())
	if out == nil || !out.OK {
		t.Fatalf("降级后起来了就该报成功,得到 %+v", out)
	}
	if !strings.Contains(out.Message, "纯 tun") {
		t.Fatalf("提示该说明已降级成纯 tun,得到 %q", out.Message)
	}
	if got := strings.Join(*actions, ","); got != "rebuild,restart" {
		t.Fatalf("该先重建再重启,得到 %s", got)
	}
}

func TestWatcherRunningButAutoRedirectFatal(t *testing.T) {
	// auto_redirect 崩了会被 procd 立刻拉起来,状态照样「在跑」(#426)—— 在跑也要读 FATAL
	w, actions := watcher(t, []bool{true, true, true}, []string{"", lineAutoRedirect, ""}, true)
	out := w.Run(context.Background())
	if out == nil || !out.OK {
		t.Fatalf("在跑但 auto_redirect 崩过,该降级后报成功,得到 %+v", out)
	}
	if got := strings.Join(*actions, ","); got != "rebuild,restart" {
		t.Fatalf("该先重建再重启,得到 %s", got)
	}
}

func TestWatcherFallbackFailedRollsBack(t *testing.T) {
	w, actions := watcher(t, []bool{false, false, false}, []string{lineAutoRedirect, lineAutoRedirect, lineAutoRedirect}, true)
	out := w.Run(context.Background())
	if out == nil || out.OK {
		t.Fatalf("降级也没起来就该报失败,得到 %+v", out)
	}
	if got := strings.Join(*actions, ","); got != "rebuild,restart,rollback" {
		t.Fatalf("该走「重建 → 重启 → 回滚」,得到 %s", got)
	}
}

func TestWatcherStopsWhenStale(t *testing.T) {
	// 又有新的部署开始了:这次盯防过时,不该再去动内核
	w, actions := watcher(t, []bool{false}, []string{lineTunStart}, false)
	w.IsStale = func() bool { return true }
	if out := w.Run(context.Background()); out != nil {
		t.Fatalf("过时的盯防该什么都不做,得到 %+v", out)
	}
	if len(*actions) != 0 {
		t.Fatalf("过时的盯防不该动内核,得到 %v", *actions)
	}
}

func TestWatcherKeepsWatchingForLateFatal(t *testing.T) {
	// 第一眼还在跑,第二眼才崩:得继续盯,不能看完一眼就收工
	old := LateWaits
	LateWaits = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { LateWaits = old })

	calls := 0
	w := &Watcher{
		Comm: Comm{Name: "sing-box"},
		Status: func(context.Context) (bool, error) {
			calls++
			return calls == 1, nil
		},
		Mark:     func(context.Context) Mark { return MarkOf(nil) },
		Fatal:    func(context.Context, Mark, bool) string { return lineTunStart },
		Rollback: func(context.Context) string { return "已恢复直连" },
		Sleep:    func(context.Context, time.Duration) bool { return true },
	}
	out := w.Run(context.Background())
	if out == nil || out.OK {
		t.Fatalf("第二眼发现崩了就该回滚,得到 %+v", out)
	}
	if calls < 2 {
		t.Fatalf("该看不止一眼,只看了 %d 眼", calls)
	}
}

func TestFallbackWarningQuotesKernel(t *testing.T) {
	got := FallbackWarning("auto-redirect: setup nftables: exit status 1")
	for _, want := range []string{"纯 tun", "auto_redirect", "auto-redirect: setup nftables: exit status 1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("降级说明里该有 %q,得到 %q", want, got)
		}
	}
}
