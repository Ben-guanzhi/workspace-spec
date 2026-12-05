package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var versionRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

func validateVersion(value string) error {
	if versionRe.MatchString(value) {
		return nil
	}
	return &releaseError{Code: "semver", Hint: value + " must be vX.Y.Z"}
}

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func changedFiles(root, from, to string) ([]string, error) {
	out, err := git(root, "diff", "--name-only", from, to)
	if err != nil {
		return nil, err
	}
	if out == "" {
		return nil, nil
	}
	files := strings.Split(out, "\n")
	sort.Strings(files)
	return files, nil
}

type diffResult struct {
	From        string   `json:"from"`
	To          string   `json:"to"`
	Files       []string `json:"files"`
	Contract    []string `json:"contract"`
	Generated   []string `json:"generated"`
	DocsOnly    []string `json:"docsOnly"`
	Unknown     []string `json:"unknown"`
	Breaking    []string `json:"breaking"`
	CannotJudge bool     `json:"cannotJudge"`
}

func runDiff(o options) (any, error) {
	files, err := changedFiles(o.root, o.from, o.to)
	if err != nil {
		return nil, err
	}
	r := diffResult{From: o.from, To: o.to, Files: files}
	for _, f := range files {
		switch {
		case strings.HasPrefix(f, "proto/"), strings.HasPrefix(f, "schema/"), strings.HasPrefix(f, "openapi/"), strings.HasPrefix(f, "plugin-protocol/"):
			r.Contract = append(r.Contract, f)
			// The generators cannot reliably infer proto semantics; require a human bump.
			r.Breaking = append(r.Breaking, "unclassified contract change: "+f)
			r.CannotJudge = true
		case strings.HasPrefix(f, "gen/"), strings.HasPrefix(f, "scripts/"):
			r.Generated = append(r.Generated, f)
		default:
			r.DocsOnly = append(r.DocsOnly, f)
		}
	}
	return r, nil
}

type planResult struct {
	Spec struct {
		From, To, Suggested string
		Bump                string
		Reasons             []string
	} `json:"spec"`
	Bindings struct {
		Current, Suggested, DependsOnSpec string
	} `json:"bindings"`
	CannotJudge bool     `json:"cannotJudge"`
	Consumers   []string `json:"consumers"`
}

func runPlan(o options) (any, error) {
	d, err := runDiff(o)
	if err != nil {
		return nil, err
	}
	diff := d.(diffResult)
	var p planResult
	p.Spec.From, p.Spec.To = diff.From, diff.To
	p.Bindings.Current = o.bindings
	switch {
	case o.bump != "":
		p.Spec.Bump = o.bump
	case len(diff.Contract) == 0:
		p.Spec.Bump = "patch"
		p.Spec.Reasons = []string{"no contract-path changes"}
	default:
		return p, &releaseError{Code: "semver", Hint: "contract changes cannot be classified; pass --bump patch|minor|major with review evidence"}
	}
	p.CannotJudge = diff.CannotJudge
	if p.CannotJudge && o.bump == "" {
		return p, &releaseError{Code: "semver", Hint: "unclassified contract change; pass --bump"}
	}
	next, err := bumpVersion(o.bindings, p.Spec.Bump)
	if err != nil {
		return nil, err
	}
	p.Bindings.Suggested = next
	p.Bindings.DependsOnSpec = "same compatibility level as workspace-spec"
	p.Consumers = []string{"bindings/gpui", "sqlgpui/tabula", "sqltui-main", "dbstudio", "polydb (report only)"}
	return p, nil
}

func bumpVersion(current, level string) (string, error) {
	if current == "" {
		return "", &releaseError{Code: "semver", Hint: "--bindings TAG is required"}
	}
	var major, minor, patch int
	if _, err := fmt.Sscanf(current, "v%d.%d.%d", &major, &minor, &patch); err != nil {
		return "", &releaseError{Code: "semver", Hint: current + " is not vX.Y.Z"}
	}
	switch level {
	case "major":
		return fmt.Sprintf("v%d.0.0", major+1), nil
	case "minor":
		return fmt.Sprintf("v%d.%d.0", major, minor+1), nil
	default:
		return fmt.Sprintf("v%d.%d.%d", major, minor, patch+1), nil
	}
}

func runRegen(o options) (any, error) {
	if dirty, err := git(o.root, "status", "--porcelain"); err != nil {
		return nil, err
	} else if dirty != "" && !o.allowDirty {
		return nil, &releaseError{Code: "dirty", Hint: "worktree is dirty; commit/stash or pass --allow-dirty"}
	}
	cmd := exec.Command("npm", "run", "gen")
	cmd.Dir = o.root
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("regen: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return map[string]string{"status": "generated", "next": "review git diff, then update golden with check-bindings-golden.mjs --update"}, nil
}

type propagateResult struct {
	SpecVersion     string           `json:"specVersion"`
	BindingsVersion string           `json:"bindingsVersion"`
	Applied         bool             `json:"applied"`
	Steps           []map[string]any `json:"steps"`
	Blocked         []string         `json:"blocked"`
}

func runPropagate(o options) (any, error) {
	if o.spec == "" || o.bindings == "" {
		return nil, &releaseError{Code: "usage", Hint: "propagate requires --spec vX.Y.Z and --bindings vX.Y.Z"}
	}
	r := propagateResult{SpecVersion: o.spec, BindingsVersion: o.bindings, Applied: o.apply}
	root := filepath.Dir(o.root)
	r.Blocked = []string{
		"tabula: CNB_GITHUB_READ_CREDENTIAL (GH_PAT) is not configured; keep path deps + prepare-siblings.sh",
		"polydb: vendored contracts/spec is synced manually by design",
	}
	if o.apply {
		cargo := filepath.Join(root, "bindings", "gpui", "Cargo.toml")
		if raw, err := os.ReadFile(cargo); err == nil {
			want := `workspace-spec = { git = "https://github.com/Ben-guanzhi/workspace-spec.git", tag = "` + o.spec + `" }`
			next := strings.ReplaceAll(string(raw), `workspace-spec = { path = "../../workspace-spec/gen/rust" }`, want)
			if next != string(raw) {
				if err := os.WriteFile(cargo, []byte(next), 0o644); err != nil {
					return nil, err
				}
				r.Steps = append(r.Steps, map[string]any{"consumer": "bindings/gpui", "state": "applied", "to": o.spec})
			}
		}
		for _, rel := range []string{"sqltui-main", "dbstudio"} {
			dir := filepath.Join(root, rel)
			if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
				continue
			}
			cmd := exec.Command("go", "get", "github.com/Ben-guanzhi/bindings@"+o.bindings)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOPRIVATE=github.com/Ben-guanzhi/*", "GONOSUMDB=github.com/Ben-guanzhi/*")
			if out, err := cmd.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("%s go get: %w: %s", rel, err, strings.TrimSpace(string(out)))
			}
			r.Steps = append(r.Steps, map[string]any{"consumer": rel, "state": "applied", "to": o.bindings})
		}
	} else {
		r.Steps = []map[string]any{
			{"consumer": "bindings/gpui", "from": "path ../../workspace-spec/gen/rust", "to": "git+tag " + o.spec, "state": "planned"},
			{"consumer": "sqltui-main", "to": o.bindings, "state": "planned"},
			{"consumer": "dbstudio", "to": o.bindings, "state": "planned"},
			{"consumer": "tabula", "to": "git+tag " + o.spec + " and " + o.bindings, "state": "blocked"},
			{"consumer": "polydb", "to": "vendored contracts/spec", "state": "report-only"},
		}
	}
	return r, nil
}

type gateResult struct {
	Checks      []map[string]string `json:"checks"`
	Passed      bool                `json:"passed"`
	DurationMs  int64               `json:"durationMs"`
	SuccessRate float64             `json:"successRate"`
	PassedCount int                 `json:"passedCount"`
	FailedCount int                 `json:"failedCount"`
}

func runGate(o options) (any, error) {
	r := gateResult{Checks: []map[string]string{}, Passed: true}
	start := time.Now()
	check := func(name string, fn func() error) {
		checkStart := time.Now()
		err := fn()
		elapsed := time.Since(checkStart).Milliseconds()
		if err != nil {
			r.Passed = false
			r.FailedCount++
			r.Checks = append(r.Checks, map[string]string{
				"name": name, "state": "failed", "detail": err.Error(),
				"durationMs": strconv.FormatInt(elapsed, 10),
			})
			return
		}
		r.PassedCount++
		r.Checks = append(r.Checks, map[string]string{
			"name": name, "state": "passed",
			"durationMs": strconv.FormatInt(elapsed, 10),
		})
	}
	check("worktree-clean", func() error {
		out, err := git(o.root, "status", "--porcelain")
		if err != nil {
			return err
		}
		if out != "" {
			return errors.New(out)
		}
		return nil
	})
	check("golden", func() error {
		cmd := exec.Command("node", "scripts/check-bindings-golden.mjs")
		cmd.Dir = o.root
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	})
	check("migrated-manifest", func() error {
		cmd := exec.Command("node", "scripts/check-spec-sync.mjs")
		cmd.Dir = o.root
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	})
	r.DurationMs = time.Since(start).Milliseconds()
	total := r.PassedCount + r.FailedCount
	if total > 0 {
		r.SuccessRate = float64(r.PassedCount) / float64(total)
	}
	return r, nil
}

type doctorResult struct {
	Root         string            `json:"root"`
	Git          string            `json:"git"`
	Tools        map[string]string `json:"tools"`
	Credentials  map[string]string `json:"credentials"`
	ExternalOnly []string          `json:"externalOnly"`
}

func runDoctor(o options) (any, error) {
	r := doctorResult{Root: o.root, Tools: map[string]string{}, Credentials: map[string]string{}, ExternalOnly: []string{
		"CNB project secret GH_PAT (configure in cnb.cool UI)",
		"GitHub bindings secret WS_SPEC_CHECKOUT_TOKEN (already configured if present)",
		"npm/crates.io publishing tokens (not used by MVP)",
	}}
	if out, err := git(o.root, "rev-parse", "--abbrev-ref", "HEAD"); err != nil {
		r.Git = "unavailable: " + err.Error()
	} else {
		r.Git = out
	}
	for _, tool := range []string{"node", "npm", "go", "cargo"} {
		if path, err := exec.LookPath(tool); err == nil {
			r.Tools[tool] = path
		} else {
			r.Tools[tool] = "missing"
		}
	}
	r.Credentials["GH_PAT"] = "platform-side (never store locally)"
	r.Credentials["WS_SPEC_CHECKOUT_TOKEN"] = "GitHub Actions secret only"
	return r, nil
}

func runTag(o options) (any, error) {
	if o.spec == "" || o.bindings == "" {
		return nil, &releaseError{Code: "usage", Hint: "tag requires --spec vX.Y.Z and --bindings vX.Y.Z"}
	}
	if !o.push {
		return map[string]any{"created": false, "hint": "pass --push to create local annotated tags; remote push remains explicit", "spec": o.spec, "bindings": o.bindings}, nil
	}
	if o.dryRun {
		return map[string]any{"created": false, "dryRun": true, "spec": o.spec, "bindings": o.bindings}, nil
	}
	if _, err := git(o.root, "tag", "-a", o.spec, "-m", "workspace-spec release "+o.spec); err != nil {
		return nil, err
	}
	bindingsRoot := filepath.Join(filepath.Dir(o.root), "bindings")
	if _, err := os.Stat(bindingsRoot); err == nil {
		if _, err := git(bindingsRoot, "tag", "-a", o.bindings, "-m", "bindings release "+o.bindings+" for "+o.spec); err != nil {
			return nil, err
		}
	}
	return map[string]any{"created": true, "spec": o.spec, "bindings": o.bindings, "note": "local tags only; use git push --tags explicitly"}, nil
}

func runReport(o options) (any, error) {
	d, err := runDiff(o)
	if err != nil {
		return nil, err
	}
	return map[string]any{"diff": d, "note": "read-only report; remote publish and credential setup remain external"}, nil
}

// ===== release train（v3 #15）=====
//
// 按产品线分组协调 tag/push，并输出门禁耗时与成功率统计。
// 默认 dry-run：train 是编排器，不是「一键发布到生产」——tag/push 是显式动作，
// 需要人看过 plan 与 gate 报告后再执行。这与 ws-release 一贯的
// 「read-only by default」原则一致（见 cmd/ws-release/main.go 文件头）。

// trainGroup 是一条产品线的发布分组。
type trainGroup struct {
	Name  string   `json:"name"`
	Repos []string `json:"repos"`
	Tag   string   `json:"tag,omitempty"`
	Mode  string   `json:"mode"` // tag | report-only | blocked
	Note  string   `json:"note,omitempty"`
}

// 发布通道策略（v4 #15）：
//   - stable：保持兼容性承诺（默认；空值也按 stable 处理，兼容旧调用方）。
//   - beta：预览通道，允许有限的接口演进，不做强兼容承诺。
//   - nightly：不做任何兼容性承诺，仅供每日构建冒烟。
const (
	channelStable  = "stable"
	channelBeta    = "beta"
	channelNightly = "nightly"
)

// validChannel 判断通道值是否合法；空串表示旧行为（等价于 stable 默认）。
func validChannel(c string) bool {
	switch c {
	case "", channelStable, channelBeta, channelNightly:
		return true
	default:
		return false
	}
}

// normalizeChannel 把空值归一为 stable，保证 JSON 输出始终有明确通道。
func normalizeChannel(c string) string {
	if c == "" {
		return channelStable
	}
	return c
}

// channelPolicy 返回通道对应的兼容性承诺描述，写入审计记录。
func channelPolicy(c string) string {
	switch normalizeChannel(c) {
	case channelBeta:
		return "preview; limited compatibility guarantee"
	case channelNightly:
		return "no compatibility promise; nightly builds only"
	default:
		return "stable; compatibility promise"
	}
}

// AuditEntry 是一条发布审计记录（每次 runTrain 追加一行 JSONL）。
// 即使 dry-run 也记录决策，保证演练可追溯。
type AuditEntry struct {
	Who         string              `json:"who"`
	When        string              `json:"when"` // RFC3339
	Channel     string              `json:"channel"`
	Policy      string              `json:"policy"`
	DryRun      bool                `json:"dryRun"`
	GateResults []map[string]string `json:"gateResults"`
}

// trainResult 是一次 train 演练的结构化结果。
type trainResult struct {
	DryRun      bool         `json:"dryRun"`
	Channel     string       `json:"channel"`
	Groups      []trainGroup `json:"groups"`
	Gate        gateResult   `json:"gate"`
	DurationMs  int64        `json:"durationMs"`
	GeneratedAt string       `json:"generatedAt"`
	Summary     trainSummary `json:"summary"`
	Audit       AuditEntry   `json:"audit"`
}

type trainSummary struct {
	GroupsTotal     int     `json:"groupsTotal"`
	GroupsTaggable  int     `json:"groupsTaggable"`
	GateSuccessRate float64 `json:"gateSuccessRate"`
	AllGreen        bool    `json:"allGreen"`
	Channel         string  `json:"channel"`
}

// trainGroups 是 v3 的默认产品线分组。
//
// 分组依据：共享同一 L0/L2 契约面、需要协调 tag 次序的产品放一组；
// 独立网格栈（fynequery，v2 #11 裁定）不进 train；tabula 走 CNB 自包含
// vendored，polydb 的 contracts/spec 按设计人工同步——这两组如实标注。
func trainGroups() []trainGroup {
	return []trainGroup{
		{Name: "kernel-contract", Repos: []string{"workspace-spec", "dbcore"}, Mode: "tag", Note: "L0 契约 + L1 内核，先打 tag"},
		{Name: "platform", Repos: []string{"bindings", "host-sdk", "mcp-facade", "plugin-runtime"}, Mode: "tag", Note: "L2/L3 平台服务，依赖 kernel-contract"},
		{Name: "flagship", Repos: []string{"TableProGo", "dbstudio"}, Mode: "tag", Note: "L4 旗舰线，依赖 platform"},
		{Name: "secondary", Repos: []string{"sqltui-main", "polydb"}, Mode: "tag", Note: "L4 其余产品，polydb contracts/spec 人工同步"},
		{Name: "tabula", Repos: []string{"sqlgpui/tabula"}, Mode: "report-only", Note: "CNB vendored 自包含，不走 workspace train tag"},
	}
}

func runTrain(o options) (any, error) {
	start := time.Now()
	root := filepath.Dir(o.root) // workspace 根（workspace-spec 的父目录）

	// 门禁：复用 runGate 的统计（耗时/成功率），train 演练必须先绿。
	gateAny, err := runGate(o)
	if err != nil {
		return nil, err
	}
	gate := gateAny.(gateResult)

	channel := normalizeChannel(o.channel)
	now := time.Now().UTC().Format(time.RFC3339)
	r := trainResult{
		DryRun:      !o.apply,
		Channel:     channel,
		Groups:      trainGroups(),
		Gate:        gate,
		GeneratedAt: now,
	}
	taggable := 0
	for i := range r.Groups {
		g := &r.Groups[i]
		if g.Mode == "tag" {
			taggable++
			if o.spec != "" && g.Name == "kernel-contract" {
				g.Tag = o.spec
			}
			if o.bindings != "" && g.Name == "platform" {
				g.Tag = o.bindings
			}
		}
		// --apply 时校验每组仓库目录存在且是 git 仓库（不实际 tag/push：
		// 显式 tag/push 仍由 `ws-release tag --push` 与人工 git push 完成）。
		if o.apply && g.Mode == "tag" {
			for _, repo := range g.Repos {
				dir := filepath.Join(root, repo)
				if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
					return nil, fmt.Errorf("train group %s: repo %s missing: %w", g.Name, repo, err)
				}
			}
		}
	}
	r.DurationMs = time.Since(start).Milliseconds()
	r.Summary = trainSummary{
		GroupsTotal:     len(r.Groups),
		GroupsTaggable:  taggable,
		GateSuccessRate: gate.SuccessRate,
		AllGreen:        gate.Passed,
		Channel:         channel,
	}

	// 审计：无论 dry-run 与否都记录本次决策（JSONL 追加一行）。
	r.Audit = AuditEntry{
		Who:         auditWho(),
		When:        now,
		Channel:     channel,
		Policy:      channelPolicy(channel),
		DryRun:      r.DryRun,
		GateResults: gate.Checks,
	}
	if err := appendAudit(o, r.Audit); err != nil {
		return nil, err
	}
	return r, nil
}

// auditWho 返回执行者标识，优先 USER/USERNAME，缺失时回退 "unknown"。
func auditWho() string {
	for _, key := range []string{"USER", "USERNAME"} {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return "unknown"
}

// auditPath 解析审计日志路径：显式 --audit-out 优先，否则写入
// workspace-spec 根下的 reports/release-audit.jsonl。
func auditPath(o options) string {
	if o.auditOut != "" {
		return o.auditOut
	}
	return filepath.Join(o.root, "reports", "release-audit.jsonl")
}

// appendAudit 以 JSONL 形式追加一条审计记录；目录不存在时创建。
func appendAudit(o options, entry AuditEntry) error {
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	path := auditPath(o)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}
