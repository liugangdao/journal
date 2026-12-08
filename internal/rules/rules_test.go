package rules

import (
	"reflect"
	"strings"
	"testing"
)

func v1() Version { return Current.Versions[0] }

func allChecked(setup string) Checklist {
	c := Checklist{VegasDir: "long", Checks: map[string]bool{}}
	for _, it := range v1().Items {
		if it.Setup == "" || it.Setup == setup {
			c.Checks[it.Key] = true
		}
	}
	return c
}

func TestCurrentValid(t *testing.T) {
	if err := Current.Validate(); err != nil {
		t.Fatal(err)
	}
	if Current.Name != "Vegas 顺势" || v1().No != 1 {
		t.Fatalf("名称或版本号不对：%q %d", Current.Name, v1().No)
	}
	if !strings.HasPrefix(v1().Rules, "看到一个K线图，应该要做什么呢") || !strings.HasSuffix(v1().Rules, "回调的幅度指示") {
		t.Fatal("规则原文首尾不对")
	}
}

func TestNormalizeFillsMissing(t *testing.T) {
	c, err := v1().Normalize(Breakout, Checklist{VegasDir: "long", Checks: map[string]bool{"no_chop": true}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"no_chop", "after_climax", "lines_drawn", "bo_trend_clear", "bo_bars_ok", "stop_order", "stop_placed", "accept_loss"}
	if len(c.Checks) != len(want) {
		t.Fatalf("键数 %d，期望 %d：%v", len(c.Checks), len(want), c.Checks)
	}
	for _, k := range want {
		if _, ok := c.Checks[k]; !ok {
			t.Fatalf("缺少 %s", k)
		}
	}
	if !c.Checks["no_chop"] || c.Checks["lines_drawn"] {
		t.Fatal("值不对")
	}
	if c, err = v1().Normalize(Pullback, Checklist{VegasDir: "short"}); err != nil || len(c.Checks) != 9 {
		t.Fatalf("nil map 应补齐：%v %v", c, err)
	}
}

func TestNormalizeRejectsOtherSetup(t *testing.T) {
	_, err := v1().Normalize(Breakout, Checklist{VegasDir: "long", Checks: map[string]bool{"pb_second_entry": true}})
	if err == nil || !strings.Contains(err.Error(), "pb_second_entry") {
		t.Fatalf("应拒绝：%v", err)
	}
}

func TestNormalizeRejects(t *testing.T) {
	cases := []struct {
		setup string
		c     Checklist
	}{
		{"x", Checklist{VegasDir: "long"}},
		{Breakout, Checklist{VegasDir: ""}},
		{Breakout, Checklist{VegasDir: "long", Checks: map[string]bool{"foo": true}}},
	}
	for i, tc := range cases {
		if _, err := v1().Normalize(tc.setup, tc.c); err == nil {
			t.Fatalf("case %d 应报错", i)
		}
	}
}

func TestViolations(t *testing.T) {
	climax := allChecked(Breakout)
	climax.Checks["after_climax"] = false
	short := allChecked(Breakout)
	short.VegasDir = "short"
	pb := allChecked(Pullback)
	pb.Checks["pb_signal_bar"] = false
	cases := []struct {
		name  string
		setup string
		c     Checklist
		devs  []string
		want  []string
	}{
		{"全勾", Breakout, allChecked(Breakout), nil, []string{}},
		{"方向相反", Breakout, short, nil, []string{"vegas_dir"}},
		{"注意项不算", Breakout, climax, nil, []string{}},
		{"回调信号K", Pullback, pb, nil, []string{"pb_signal_bar"}},
		{"偏差按定义顺序", Breakout, allChecked(Breakout), []string{"early_exit", "moved_stop"}, []string{"moved_stop", "early_exit"}},
	}
	for _, tc := range cases {
		got := v1().Violations("long", tc.setup, tc.c, tc.devs)
		if got == nil || !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%s：%v，期望 %v", tc.name, got, tc.want)
		}
	}
	none := Checklist{VegasDir: "short", Checks: map[string]bool{}}
	got := v1().Violations("long", Breakout, none, nil)
	if got[0] != VegasDirKey || len(got) != 8 {
		t.Fatalf("全不勾：%v", got)
	}
}

func TestValidDeviations(t *testing.T) {
	if err := v1().ValidDeviations([]string{"moved_stop"}); err != nil {
		t.Fatal(err)
	}
	if v1().ValidDeviations([]string{"x"}) == nil || v1().ValidDeviations([]string{"moved_stop", "moved_stop"}) == nil {
		t.Fatal("应报错")
	}
}

func TestValidateDefinition(t *testing.T) {
	item := Item{Key: "a", Section: "背景", Label: "A", Kind: Rule}
	ver := func(change func(*Version)) Version {
		v := Version{No: 1, Rules: "r", Setups: []string{Breakout}, ExitPlans: []string{"trail"}, Items: []Item{item}}
		if change != nil {
			change(&v)
		}
		return v
	}
	ok := Definition{Name: "x", Versions: []Version{ver(nil)}}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	three := ver(nil)
	three.No = 3
	gap := Definition{Name: "x", Versions: []Version{ver(nil), three}}
	dup := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.Items = []Item{item, item} })}}
	noName := Definition{Versions: []Version{ver(nil)}}
	badSetup := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.Items = []Item{{Key: "b", Kind: Rule, Setup: "zz"}} })}}
	otherSetup := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.Items = []Item{{Key: "b", Kind: Rule, Setup: Pullback}} })}}
	noSetups := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.Setups = nil })}}
	unknownSetup := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.Setups = []string{"zz"} })}}
	noPlans := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.ExitPlans = nil })}}
	unknownPlan := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.ExitPlans = []string{"zz"} })}}
	targetNoMM := Definition{Name: "x", Versions: []Version{ver(func(v *Version) { v.TargetRequired = true })}}
	empty := Definition{Name: "x"}
	for i, d := range []Definition{gap, dup, noName, badSetup, otherSetup, noSetups, unknownSetup, noPlans, unknownPlan, targetNoMM, empty} {
		if d.Validate() == nil {
			t.Fatalf("case %d 应报错", i)
		}
	}
}

func TestVersion2(t *testing.T) {
	v2, ok := Current.Version(2)
	if !ok || len(Current.Versions) != 2 {
		t.Fatal("应有 v2 且为当前版本")
	}
	if !reflect.DeepEqual(v2.Setups, []string{RangeBreakout}) || !reflect.DeepEqual(v2.ExitPlans, []string{MeasuredMove}) || !v2.TargetRequired {
		t.Fatalf("v2 的 Setup 或出场计划不对：%v %v %v", v2.Setups, v2.ExitPlans, v2.TargetRequired)
	}
	if !strings.HasPrefix(v2.Rules, "Vegas 顺势 v2：") || !strings.HasSuffix(v2.Rules, "可以手动平仓。") {
		t.Fatal("v2 规则原文首尾不对")
	}
	if _, err := v2.Normalize(Breakout, Checklist{VegasDir: "long"}); err == nil {
		t.Fatal("v2 不应接受 v1 的突破前高")
	}
	c, err := v2.Normalize(RangeBreakout, Checklist{VegasDir: "long"})
	if err != nil || len(c.Checks) != len(v2.Items) {
		t.Fatalf("v2 清单应补齐全部条目：%v %v", c, err)
	}
	if got := v2.Violations("long", RangeBreakout, c, nil); len(got) != len(v2.Items) {
		t.Fatalf("全不勾应全部违规：%v", got)
	}
	if _, err := v1().Normalize(RangeBreakout, Checklist{VegasDir: "long"}); err == nil {
		t.Fatal("v1 不应接受窄幅区间突破")
	}
}

func TestGuide(t *testing.T) {
	g := v1().Guide
	if len(g) < 8 {
		t.Fatalf("展示版分组太少：%d", len(g))
	}
	for _, sec := range g {
		if sec.Title == "" || len(sec.Points) == 0 {
			t.Fatalf("分组不完整：%+v", sec)
		}
	}
	bad := Definition{Name: "x", Versions: []Version{{No: 1, Guide: []GuideSection{{Title: ""}}}}}
	if bad.Validate() == nil {
		t.Fatal("空标题的分组应报错")
	}
}
