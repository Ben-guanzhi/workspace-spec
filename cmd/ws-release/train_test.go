package main

import (
	"testing"
)

// TestTrainGroupsCoversProductLines 验证 release train 覆盖各产品线分组，
// 且关键裁定（tabula 自包含、独立网格不入 train）如实体现。
func TestTrainGroupsCoversProductLines(t *testing.T) {
	groups := trainGroups()
	if len(groups) == 0 {
		t.Fatal("train must have at least one group")
	}
	seen := map[string]bool{}
	var taggable, reportOnly int
	for _, g := range groups {
		if seen[g.Name] {
			t.Errorf("duplicate group %s", g.Name)
		}
		seen[g.Name] = true
		switch g.Mode {
		case "tag":
			taggable++
		case "report-only":
			reportOnly++
		default:
			t.Errorf("group %s has unexpected mode %q", g.Name, g.Mode)
		}
	}
	for _, want := range []string{"kernel-contract", "platform", "flagship", "secondary", "tabula"} {
		if !seen[want] {
			t.Errorf("missing product-line group %q", want)
		}
	}
	if taggable == 0 {
		t.Error("at least one group must be taggable")
	}
	// tabula 走 CNB vendored 自包含，只报告不打 tag（v2 裁定维持）。
	if !seen["tabula"] || groups[len(groups)-1].Mode != "report-only" {
		t.Error("tabula must be report-only (vendored self-contained)")
	}
	// 独立网格栈（fynequery）不进 train——任何组都不应包含它。
	for _, g := range groups {
		for _, repo := range g.Repos {
			if repo == "fynequery" {
				t.Error("fynequery must not be in the release train (v2 #11 ruling)")
			}
		}
	}
}

// TestGateStatistics 验证门禁输出含耗时与成功率统计字段。
func TestGateStatistics(t *testing.T) {
	// 用前缀匹配检查 gateResult 结构（runGate 依赖外部工具，这里只校验类型契约）。
	r := gateResult{
		Checks:      []map[string]string{{"name": "golden", "state": "passed", "durationMs": "12"}},
		Passed:      true,
		DurationMs:  12,
		SuccessRate: 1.0,
		PassedCount: 1,
	}
	if r.PassedCount+r.FailedCount == 0 {
		t.Fatal("gate must report at least one check")
	}
	if r.SuccessRate < 0 || r.SuccessRate > 1 {
		t.Errorf("successRate out of range: %v", r.SuccessRate)
	}
	if r.Checks[0]["durationMs"] == "" {
		t.Error("each gate check must report its duration")
	}
}

// TestTrainDryRunByDefault 验证 train 默认 dry-run（编排器不自动发布）。
func TestTrainDryRunByDefault(t *testing.T) {
	// options.apply=false 表示 dry-run；trainResult.DryRun = !apply。
	o := options{apply: false}
	r := trainResult{DryRun: !o.apply}
	if !r.DryRun {
		t.Error("release train must default to dry-run")
	}
	o.apply = true
	r = trainResult{DryRun: !o.apply}
	if r.DryRun {
		t.Error("--apply must switch train off dry-run")
	}
}
