package system

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// 真机 `ubus call service list` 的形状(截取关键字段):服务名 → instances → 实例 → command。
const procdListSample = `{
  "obxkd": {
    "instances": {
      "instance1": {"running": true, "pid": 31114, "command": ["/opt/open-box/bin/sing-box", "-c", "/tmp/obx-kd/etc/config.json"]}
    }
  },
  "openbox": {
    "instances": {
      "instance1": {"running": true, "pid": 6183, "command": ["/opt/open-box/bin/mihomo", "-d", "/opt/open-box/data/mihomo", "-f", "/opt/open-box/etc/mihomo.yaml"]}
    }
  },
  "openbox-panel": {
    "instances": {
      "instance1": {"running": true, "pid": 27086, "command": ["/opt/open-box/bin/openbox-panel", "serve"]}
    }
  },
  "dnsmasq": {
    "instances": {
      "instance1": {"running": true, "pid": 900, "command": ["/usr/sbin/dnsmasq", "-C", "/var/etc/dnsmasq.conf"]}
    }
  },
  "empty": {"instances": {}}
}`

func TestParseProcdServices(t *testing.T) {
	list, err := ParseProcdServices(procdListSample)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 5 {
		t.Fatalf("服务数不对:%d %+v", len(list), list)
	}
	if list[0].Name != "dnsmasq" { // 按名字排过序
		t.Fatalf("没排序:%+v", list)
	}
	if _, err := ParseProcdServices("not json"); err == nil {
		t.Fatal("不是 JSON 应该报错")
	}
}

func TestFindProcdLeftovers(t *testing.T) {
	list, err := ParseProcdServices(procdListSample)
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"openbox": true, "openbox-panel": true}
	// obxkd 的 init 脚本早就删了;其余没有脚本的按「没有脚本」处理。
	scripts := map[string]bool{"openbox": true, "openbox-panel": true}
	stale, kept := FindProcdLeftovers(list, "/opt/open-box/bin", known, func(n string) bool { return scripts[n] })
	if len(stale) != 1 || stale[0].Name != "obxkd" {
		t.Fatalf("应该只剩 obxkd:%+v", stale)
	}
	if !strings.HasPrefix(stale[0].Command, "/opt/open-box/bin/sing-box") {
		t.Fatalf("命令行不对:%q", stale[0].Command)
	}
	if len(kept) != 0 {
		t.Fatalf("不该有 kept:%+v", kept)
	}

	// 脚本还在:用户有意再挂一个实例,不替用户删,只报上来。
	scripts["obxkd"] = true
	stale, kept = FindProcdLeftovers(list, "/opt/open-box/bin", known, func(n string) bool { return scripts[n] })
	if len(stale) != 0 || len(kept) != 1 || kept[0].Name != "obxkd" {
		t.Fatalf("脚本还在时不该删:%+v / %+v", stale, kept)
	}

	// 不是我们 bin 下的程序:一个字都不动。
	if stale, kept := FindProcdLeftovers(list, "/usr/local/bin", known, nil); len(stale) != 0 || len(kept) != 0 {
		t.Fatalf("别的程序的同名服务不能碰:%+v / %+v", stale, kept)
	}
}

func TestReapProcdLeftovers(t *testing.T) {
	var calls []string
	run := func(_ context.Context, name string, args ...string) (RunResult, error) {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		switch {
		case len(args) == 3 && args[0] == "call" && args[1] == "service" && args[2] == "list":
			return RunResult{Stdout: procdListSample}, nil
		case len(args) == 4 && args[0] == "call" && args[1] == "service" && args[2] == "delete":
			return RunResult{}, nil
		}
		return RunResult{Code: 1, Stderr: "不认识的命令"}, nil
	}
	deleted, kept, err := ReapProcdLeftovers(context.Background(), run, nil, "/opt/open-box/bin", "openbox", "openbox-panel")
	if err != nil {
		t.Fatal(err)
	}
	if len(deleted) != 1 || deleted[0] != "obxkd" || len(kept) != 0 {
		t.Fatalf("清理结果不对:deleted=%v kept=%v", deleted, kept)
	}
	want := `ubus call service delete {"name":"obxkd"}`
	found := false
	for _, c := range calls {
		if c == want {
			found = true
		}
		if strings.Contains(c, "delete") && !strings.Contains(c, `"obxkd"`) {
			t.Fatalf("不该删别的服务:%s", c)
		}
	}
	if !found {
		t.Fatalf("没有调用 delete:%v", calls)
	}
}

func TestReapProcdLeftoversUbusUnavailable(t *testing.T) {
	run := func(context.Context, string, ...string) (RunResult, error) {
		return RunResult{}, errors.New("exec: \"ubus\": executable file not found")
	}
	if _, _, err := ReapProcdLeftovers(context.Background(), run, nil, "/opt/open-box/bin", "openbox"); err == nil {
		t.Fatal("没有 ubus 应该报错")
	}
	// 退出码非 0(没有权限等)也一样报错,不猜成「没有残留」。
	run2 := func(context.Context, string, ...string) (RunResult, error) {
		return RunResult{Code: 2, Stderr: "Permission denied"}, nil
	}
	if _, _, err := ReapProcdLeftovers(context.Background(), run2, nil, "/opt/open-box/bin", "openbox"); err == nil {
		t.Fatal("ubus 失败应该报错")
	}
}
