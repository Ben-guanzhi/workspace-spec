package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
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
	Checks []map[string]string `json:"checks"`
	Passed bool                `json:"passed"`
}

func runGate(o options) (any, error) {
	r := gateResult{Checks: []map[string]string{}, Passed: true}
	check := func(name string, fn func() error) {
		if err := fn(); err != nil {
			r.Passed = false
			r.Checks = append(r.Checks, map[string]string{"name": name, "state": "failed", "detail": err.Error()})
			return
		}
		r.Checks = append(r.Checks, map[string]string{"name": name, "state": "passed"})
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
