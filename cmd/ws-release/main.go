// Command ws-release plans and coordinates workspace-spec releases.
//
// Read-only by default: diff, plan, doctor and report never edit the worktree.
// regen and propagate are explicit mutation commands. tag is local unless
// --push is passed. The CLI never publishes to npm or crates.io.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type options struct {
	command    string
	from       string
	to         string
	bump       string
	spec       string
	bindings   string
	root       string
	json       bool
	out        string
	allowDirty bool
	push       bool
	apply      bool
	dryRun     bool
	channel    string // release channel: stable | beta | nightly (empty = legacy/stable default)
	auditOut   string // audit log path; empty = default reports/release-audit.jsonl
}

type releaseError struct {
	Code string `json:"code"`
	Hint string `json:"hint"`
}

func (e *releaseError) Error() string {
	if e.Hint != "" {
		return e.Code + ": " + e.Hint
	}
	return e.Code
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fail(err)
	}
	root, err := findSpecRoot(opts.root)
	if err != nil {
		fail(err)
	}
	opts.root = root
	opts.from = defaultRef(opts.from, "HEAD")
	opts.to = defaultRef(opts.to, "HEAD")

	result, err := run(opts)
	if err != nil {
		fail(err)
	}
	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fail(err)
	}
	encoded = append(encoded, '\n')
	if opts.out != "" {
		if err := os.WriteFile(opts.out, encoded, 0o644); err != nil {
			fail(err)
		}
	}
	if opts.json || opts.out != "" {
		_, _ = os.Stdout.Write(encoded)
	} else {
		fmt.Print(renderText(opts.command, result))
	}
}

func fail(err error) {
	var re *releaseError
	if errors.As(err, &re) {
		if re.Hint != "" {
			fmt.Fprintln(os.Stderr, "error:", re.Code+"-", re.Hint)
		} else {
			fmt.Fprintln(os.Stderr, "error:", re.Code)
		}
	} else {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	os.Exit(1)
}

func defaultRef(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func parseArgs(args []string) (options, error) {
	var o options
	if len(args) == 0 {
		return o, &releaseError{Code: "usage", Hint: "expected diff, plan, regen, propagate, gate, doctor, tag, report, train or embedded"}
	}
	o.root = "."
	command := args[0]
	switch command {
	case "diff", "plan", "regen", "propagate", "gate", "doctor", "tag", "report", "train", "embedded", "retire":
	default:
		return o, &releaseError{Code: "usage", Hint: "unknown command " + command}
	}
	o.command = command
	args = args[1:]
	for i := 0; i < len(args); i++ {
		name := strings.TrimLeft(args[i], "-")
		value := ""
		hasValue := false
        if before, after, ok := strings.Cut(args[i], "="); ok {
            name, value, hasValue = strings.TrimLeft(before, "-"), after, true
        }
        nextValue := func() (string, error) {
            if hasValue {
                return value, nil
            }
            if i+1 >= len(args) {
                return "", &releaseError{Code: "usage", Hint: "--" + name + " requires a value"}
            }
            i++
            return args[i], nil
        }
        switch name {
        case "from":
            v, err := nextValue()
            if err != nil {
                return o, err
            }
            o.from = v
        case "to":
            v, err := nextValue()
            if err != nil {
                return o, err
            }
            o.to = v
        case "bump":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.bump = v
		case "spec":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.spec = v
		case "bindings":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.bindings = v
		case "root":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.root = v
		case "out":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.out = v
		case "channel":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.channel = v
		case "audit-out":
			v, err := nextValue()
			if err != nil {
				return o, err
			}
			o.auditOut = v
		case "json":
			o.json = true
		case "allow-dirty":
			o.allowDirty = true
		case "push":
			o.push = true
		case "apply":
			o.apply = true
		case "dry-run":
			o.dryRun = true
		case "help", "h":
			fmt.Printf("usage: ws-release <%s> [--from REF] [--to REF] [--bump patch|minor|major] [--spec TAG] [--bindings TAG] [--root DIR] [--channel stable|beta|nightly] [--audit-out FILE] [--json] [--out FILE] [--apply]\n", strings.Join([]string{"diff", "plan", "regen", "propagate", "gate", "doctor", "tag", "report", "train", "embedded"}, "|"))
			os.Exit(0)
		default:
			return o, &releaseError{Code: "usage", Hint: "unknown option --" + name}
		}
	}
	if o.bump != "" && o.bump != "patch" && o.bump != "minor" && o.bump != "major" {
		return o, &releaseError{Code: "semver", Hint: "--bump must be patch, minor or major"}
	}
	// 通道校验：空值视为旧行为（stable 默认），拒绝任何非法值。
	if !validChannel(o.channel) {
		return o, &releaseError{Code: "channel", Hint: "--channel must be stable, beta or nightly"}
	}
	if o.spec != "" {
		if err := validateVersion(o.spec); err != nil {
			return o, err
		}
	}
	if o.bindings != "" {
		if err := validateVersion(o.bindings); err != nil {
			return o, err
		}
	}
	if o.out != "" {
		if command == "doctor" || command == "gate" {
			return o, &releaseError{Code: "usage", Hint: "--out is supported by diff, plan, regen, propagate, tag and report"}
		}
	}
	return o, nil
}

func findSpecRoot(root string) (string, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(filepath.Join(absolute, "package.json")); err == nil && !info.IsDir() {
		return absolute, nil
	}
	return "", &releaseError{Code: "root", Hint: filepath.Join(absolute, "package.json") + " is missing; pass --root pointing at workspace-spec"}
}

func run(o options) (any, error) {
	switch o.command {
	case "diff":
		return runDiff(o)
	case "plan":
		return runPlan(o)
	case "regen":
		return runRegen(o)
	case "propagate":
		return runPropagate(o)
	case "gate":
		return runGate(o)
	case "doctor":
		return runDoctor(o)
	case "tag":
		return runTag(o)
	case "report":
		return runReport(o)
	case "train":
		return runTrain(o)
	case "embedded":
		return runEmbedded(o)
	case "retire":
		return runRetire(o)
	}
	return nil, &releaseError{Code: "usage", Hint: "unsupported command"}
}

func renderText(command string, value any) string {
	switch command {
	case "diff":
		return renderDiff(value.(diffResult))
	case "plan":
		return renderPlan(value.(planResult))
	case "doctor":
		return renderDoctor(value.(doctorResult))
	case "gate":
		return renderGate(value.(gateResult))
	case "embedded":
		return renderEmbedded(value.(embeddedReport))
	default:
		// The remaining commands produce structured mutation results. JSON is a
		// clearer default than inventing a second presentation format.
		encoded, _ := json.MarshalIndent(value, "", "  ")
		return string(encoded) + "\n"
	}
}

func renderDiff(v diffResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "diff %s..%s: %d file(s)\n", v.From, v.To, len(v.Files))
	fmt.Fprintf(&b, "contract=%d generated=%d docs=%d unknown=%d\n", len(v.Contract), len(v.Generated), len(v.DocsOnly), len(v.Unknown))
	for _, x := range v.Breaking {
		b.WriteString("  ! " + x + "\n")
	}
	return b.String()
}

func renderPlan(v planResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "spec bump: %s (%s)\n", v.Spec.Suggested, v.Spec.Bump)
	fmt.Fprintf(&b, "bindings: %s -> %s\n", v.Bindings.Current, v.Bindings.Suggested)
	for _, r := range v.Spec.Reasons {
		b.WriteString("  reason: " + r + "\n")
	}
	return b.String()
}

func renderDoctor(v doctorResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "root=%s branch=%s\n", v.Root, v.Git)
	for _, tool := range []string{"node", "npm", "go", "cargo"} {
		b.WriteString("  " + tool + ": " + v.Tools[tool] + "\n")
	}
	for _, x := range v.ExternalOnly {
		b.WriteString("  external: " + x + "\n")
	}
	return b.String()
}

func renderGate(v gateResult) string {
	var b strings.Builder
	for _, c := range v.Checks {
		fmt.Fprintf(&b, "%-8s %s %s\n", c["state"], c["name"], c["detail"])
	}
	fmt.Fprintf(&b, "passed=%v\n", v.Passed)
	return b.String()
}
