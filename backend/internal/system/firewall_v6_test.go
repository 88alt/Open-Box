package system

import (
	"context"
	"strings"
	"testing"
)

// fakeUCI 是只认 firewall.openbox_v6block 的假 uci。
type fakeUCI struct {
	opts     map[string]string
	ruleType string
	calls    []string
}

func (f *fakeUCI) run(_ context.Context, name string, args ...string) (RunResult, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if name == "/etc/init.d/firewall" {
		return RunResult{}, nil
	}
	if name != "uci" {
		return RunResult{Code: 127}, nil
	}
	trimmed := args
	if len(trimmed) > 0 && trimmed[0] == "-q" {
		trimmed = trimmed[1:]
	}
	if len(trimmed) == 0 {
		return RunResult{Code: 1}, nil
	}
	switch trimmed[0] {
	case "get":
		if len(trimmed) < 2 {
			return RunResult{Code: 1}, nil
		}
		key := strings.TrimPrefix(trimmed[1], "firewall.")
		if key == "openbox_v6block" {
			if f.ruleType == "" {
				return RunResult{Code: 1}, nil
			}
			return RunResult{Stdout: f.ruleType}, nil
		}
		if k, ok := strings.CutPrefix(key, "openbox_v6block."); ok {
			v, has := f.opts[k]
			if !has {
				return RunResult{Code: 1}, nil
			}
			return RunResult{Stdout: v}, nil
		}
		return RunResult{Code: 1}, nil
	case "delete":
		f.ruleType, f.opts = "", map[string]string{}
		return RunResult{}, nil
	case "set":
		kv := strings.SplitN(trimmed[1], "=", 2)
		if len(kv) != 2 {
			return RunResult{Code: 1}, nil
		}
		if kv[0] == "firewall.openbox_v6block" {
			f.ruleType = kv[1]
			return RunResult{}, nil
		}
		if k, ok := strings.CutPrefix(kv[0], "firewall.openbox_v6block."); ok {
			if f.opts == nil {
				f.opts = map[string]string{}
			}
			f.opts[k] = kv[1]
			return RunResult{}, nil
		}
		return RunResult{}, nil
	case "commit":
		return RunResult{}, nil
	}
	return RunResult{Code: 1}, nil
}

// IPv6 关着时:第一次写规则并 reload,第二次什么都不做。
func TestEnsureIPv6BlockWritesOnce(t *testing.T) {
	f := &fakeUCI{opts: map[string]string{}}
	s := &Services{Kind: InitOpenWrt, Run: f.run}
	changed, err := s.EnsureIPv6Block(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if !changed {
		t.Fatal("第一次应当写入")
	}
	if f.ruleType != "rule" || f.opts["family"] != "ipv6" || f.opts["target"] != "REJECT" ||
		f.opts["src"] != "lan" || f.opts["dest"] != "wan" {
		t.Fatalf("规则不对: %+v", f.opts)
	}
	reloads := 0
	for _, c := range f.calls {
		if strings.Contains(c, "/etc/init.d/firewall reload") {
			reloads++
		}
	}
	if reloads != 1 {
		t.Errorf("应当 reload 一次,实际 %d", reloads)
	}

	f.calls = nil
	changed, err = s.EnsureIPv6Block(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if changed || hasMutation(f.calls) {
		t.Errorf("已经一致时不该再动 uci: changed=%v calls=%v", changed, f.calls)
	}
}

// IPv6 打开:删掉规则并 reload;本来没有就什么都不做。
func TestEnsureIPv6BlockRemoves(t *testing.T) {
	f := &fakeUCI{opts: map[string]string{"family": "ipv6"}}
	f.ruleType = "rule"
	s := &Services{Kind: InitOpenWrt, Run: f.run}
	changed, err := s.EnsureIPv6Block(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || f.ruleType != "" {
		t.Fatalf("应当删除: changed=%v type=%q", changed, f.ruleType)
	}

	empty := &fakeUCI{opts: map[string]string{}}
	s2 := &Services{Kind: InitOpenWrt, Run: empty.run}
	changed, err = s2.EnsureIPv6Block(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if changed || hasMutation(empty.calls) {
		t.Errorf("没有规则时不该动: changed=%v calls=%v", changed, empty.calls)
	}
}

// Debian / Docker 没有 fw4:一条都不写。
func TestEnsureIPv6BlockSkipsNonOpenWrt(t *testing.T) {
	f := &fakeUCI{opts: map[string]string{}}
	s := &Services{Kind: InitSystemd, Run: f.run}
	changed, err := s.EnsureIPv6Block(context.Background(), true)
	if err != nil {
		t.Fatal(err)
	}
	if changed || len(f.calls) != 0 {
		t.Errorf("systemd 平台不该动 uci: %v", f.calls)
	}
}

// hasMutation 报告有没有写操作(set / delete / commit / reload)。
func hasMutation(calls []string) bool {
	for _, c := range calls {
		if strings.Contains(c, " set ") || strings.Contains(c, " delete ") ||
			strings.Contains(c, " commit ") || strings.Contains(c, "reload") {
			return true
		}
	}
	return false
}
