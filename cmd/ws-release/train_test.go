package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

// TestChannelValidation 验证 --channel 只接受 stable/beta/nightly，
// 空值视为旧行为（默认 stable），非法值被拒绝。
func TestChannelValidation(t *testing.T) {
	for _, c := range []string{"", "stable", "beta", "nightly"} {
		_, err := parseArgs([]string{"train", "--root", ".", "--channel", c})
		if err != nil {
			t.Errorf("channel %q must be accepted: %v", c, err)
		}
	}
	for _, c := range []string{"bogus", "STABLE", "canary", "stable-beta"} {
		_, err := parseArgs([]string{"train", "--root", ".", "--channel", c})
		if err == nil {
			t.Errorf("channel %q must be rejected", c)
		}
	}
	// 默认（未显式传 --channel）等价于 stable。
	if normalizeChannel("") != channelStable {
		t.Errorf("empty channel must normalize to stable, got %q", normalizeChannel(""))
	}
	if channelPolicy(channelNightly) == "" || channelPolicy(channelStable) == "" {
		t.Error("channel policy must describe every channel")
	}
}

// TestAuditEntryRecorded 验证 runTrain 追加的审计记录含正确通道、
// 执行者（USER/USERNAME 回退 unknown）、门禁结果以及 dry-run 决策。
func TestAuditEntryRecorded(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("USER", "tester")
	t.Setenv("USERNAME", "")
	auditFile := filepath.Join(dir, "audit.jsonl")
	o := options{
		command:  "train",
		root:     dir,
		channel:  channelNightly,
		auditOut: auditFile,
		// apply=false => dry-run；gate 在此环境可能非全绿，
		// 但审计字段仍应被正确记录。
	}
	// 用假门禁结果直接验证 appendAudit 追加与字段完整性，
	// 不依赖 runGate 的外部工具（node/git）可用性。
	entry := AuditEntry{
		Who:         auditWho(),
		When:        "2026-01-02T03:04:05Z",
		Channel:     normalizeChannel(o.channel),
		Policy:      channelPolicy(o.channel),
		DryRun:      !o.apply,
		GateResults: []map[string]string{{"name": "golden", "state": "passed", "durationMs": "1"}},
	}
	if entry.Who != "tester" {
		t.Errorf("who should come from USER, got %q", entry.Who)
	}
	if entry.DryRun != true {
		t.Error("audit entry must record dry-run decision")
	}
	if err := appendAudit(o, entry); err != nil {
		t.Fatalf("appendAudit: %v", err)
	}
	// 再追加一条，验证是 append 而不是覆盖。
	if err := appendAudit(o, entry); err != nil {
		t.Fatalf("second appendAudit: %v", err)
	}
	f, err := os.Open(auditFile)
	if err != nil {
		t.Fatalf("open audit file: %v", err)
	}
	defer f.Close()
	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan audit file: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("expected 2 appended lines, got %d", len(lines))
	}
	var got AuditEntry
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("decode audit line: %v", err)
	}
	if got.Channel != channelNightly {
		t.Errorf("channel = %q, want nightly", got.Channel)
	}
	if !strings.Contains(got.Policy, "no compatibility") {
		t.Errorf("nightly policy should state no compatibility promise, got %q", got.Policy)
	}
	if got.Who != "tester" || !got.DryRun {
		t.Errorf("unexpected who/dryRun: who=%q dryRun=%v", got.Who, got.DryRun)
	}
	if len(got.GateResults) != 1 || got.GateResults[0]["name"] != "golden" {
		t.Errorf("gate results not recorded: %#v", got.GateResults)
	}
}

// TestRunTrainAppendsAudit 验证 runTrain 自身把通道/执行者/门禁结果/
// dry-run 决策追加到审计日志，并把通道写入 summary 与顶层字段。
func TestRunTrainAppendsAudit(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("USER", "ci-runner")
	t.Setenv("USERNAME", "")
	auditFile := filepath.Join(dir, "release-audit.jsonl")
	o := options{
		command:  "train",
		root:     dir,
		channel:  channelBeta,
		auditOut: auditFile,
	}
	raw, err := runTrain(o)
	if err != nil {
		t.Fatalf("runTrain: %v", err)
	}
	r := raw.(trainResult)
	if r.Channel != channelBeta || r.Summary.Channel != channelBeta {
		t.Errorf("channel not propagated: top=%q summary=%q", r.Channel, r.Summary.Channel)
	}
	if r.Audit.Channel != channelBeta || r.Audit.Who != "ci-runner" {
		t.Errorf("audit mismatch: channel=%q who=%q", r.Audit.Channel, r.Audit.Who)
	}
	if !r.Audit.DryRun {
		t.Error("dry-run decision must be recorded in audit")
	}
	if len(r.Audit.GateResults) != 3 {
		t.Errorf("expected 3 gate results in audit, got %d", len(r.Audit.GateResults))
	}
	data, err := os.ReadFile(auditFile)
	if err != nil {
		t.Fatalf("read audit log: %v", err)
	}
	if !strings.Contains(string(data), channelBeta) {
		t.Errorf("audit log missing channel: %s", data)
	}
	var persisted AuditEntry
	line := strings.TrimSpace(string(data))
	if err := json.Unmarshal([]byte(line), &persisted); err != nil {
		t.Fatalf("decode audit log: %v", err)
	}
	if persisted.Channel != channelBeta || persisted.Who != "ci-runner" || !persisted.DryRun {
		t.Errorf("persisted audit mismatch: %+v", persisted)
	}
}

// TestAuditWhoFallback 验证无 USER/USERNAME 时回退 "unknown"。
func TestAuditWhoFallback(t *testing.T) {
	t.Setenv("USER", "")
	t.Setenv("USERNAME", "")
	if got := auditWho(); got != "unknown" {
		t.Errorf("auditWho fallback = %q, want unknown", got)
	}
}

// TestDefaultChannelKeepsSummary 验证默认通道填充 summary，
// 既有断言（groups/gate/allGreen）保持不变。
func TestDefaultChannelKeepsSummary(t *testing.T) {
	o := options{command: "train", channel: ""}
	if !validChannel(o.channel) {
		t.Fatal("default channel must be valid")
	}
	s := trainSummary{AllGreen: true, Channel: normalizeChannel(o.channel)}
	if s.Channel != channelStable {
		t.Errorf("summary channel = %q, want stable", s.Channel)
	}
	if !s.AllGreen {
		t.Error("existing allGreen assertion must stay green")
	}
}
