package system

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestStaleIPRules(t *testing.T) {
	out := `0:	from all lookup local
8998:	from all fwmark 0x2000000 goto 9010 [unresolved]
9000:	from all fwmark 0x2023 lookup 2022
9010:	from all fwmark 0x2023 goto 9020 [unresolved]
32765:	from all lookup main
32766:	from all lookup main
40000:	from all fwmark 0x1 goto 50000 [unresolved]
`
	if got, want := StaleIPRules(out), []int{8998, 9010}; !reflect.DeepEqual(got, want) {
		t.Errorf("悬空规则 = %v, 期望 %v", got, want)
	}
}

func TestStaleIPRulesIgnoresNothingToDo(t *testing.T) {
	for _, out := range []string{"", "0:\tfrom all lookup local\n", "9010: from all goto 9020\n"} {
		if got := StaleIPRules(out); len(got) != 0 {
			t.Errorf("%q: 不该认出悬空规则, 得到 %v", out, got)
		}
	}
}

func TestSweepStaleIPRules(t *testing.T) {
	var calls [][]string
	run := func(_ context.Context, name string, args ...string) (RunResult, error) {
		calls = append(calls, append([]string{name}, args...))
		if name == "ip" && len(args) == 2 && args[0] == "rule" && args[1] == "show" {
			return RunResult{Stdout: "8998:\tfrom all fwmark 0x2000000 goto 9010 [unresolved]\n9010:\tfrom all fwmark 0x2023 lookup 2022\n"}, nil
		}
		return RunResult{}, nil
	}
	got, err := SweepStaleIPRules(context.Background(), run)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{8998}; !reflect.DeepEqual(got, want) {
		t.Errorf("删除的优先级 = %v, 期望 %v", got, want)
	}
	want := [][]string{{"ip", "rule", "show"}, {"ip", "rule", "del", "pref", "8998"}}
	if !reflect.DeepEqual(calls, want) {
		t.Errorf("命令 = %v, 期望 %v", calls, want)
	}
}

func TestSweepStaleIPRulesReadFailure(t *testing.T) {
	_, err := SweepStaleIPRules(context.Background(), func(context.Context, string, ...string) (RunResult, error) {
		return RunResult{}, errors.New("ip: not found")
	})
	if err == nil {
		t.Fatal("读不到规则表应当返回错误")
	}
}
