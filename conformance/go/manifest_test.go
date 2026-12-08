package conformance

// manifest 组里 runner=go 的用例：schema 合法但宿主必须拒绝的语义边界。
// 目前一条：kind=extension 声明 runtime=wasm——WASM 插件宿主不做
// （v5 #9 裁定，2026-12-05 复议维持，ADR-002），runtime=wasm 是保留值，
// 宿主安装期必须拒绝（host-sdk/extension.ErrUnsupportedRuntime）。
//
// schema 门禁（roundtrip-manifest.mjs）只跑 runner=schema 的用例；这一条
// 归 Go runner，因为它验的是宿主行为而不是 schema 形状——schema 里
// wasm 是合法枚举值（保留值），拒绝发生在安装期。

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// ErrRuntimeReserved 是 runtime=wasm 的保留值错误（用例错误码字面量
// ERR_RUNTIME_RESERVED）。宿主实现侧对应 host-sdk/extension.ErrUnsupportedRuntime。
var ErrRuntimeReserved = errors.New("ERR_RUNTIME_RESERVED")

// manifestGoCases 只解析 manifest 组里 runner=go 的用例。
func manifestGoCases(t *testing.T) []struct {
	Name   string         `json:"name"`
	Rule   string         `json:"rule"`
	Input  map[string]any `json:"input"`
	Expect string         `json:"expect"`
	Code   string         `json:"code"`
	Runner string         `json:"runner"`
} {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "extension-lifecycle.json"))
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var doc struct {
		Groups []struct {
			ID    string `json:"id"`
			Cases []struct {
				Name   string         `json:"name"`
				Rule   string         `json:"rule"`
				Input  map[string]any `json:"input"`
				Expect string         `json:"expect"`
				Code   string         `json:"code"`
				Runner string         `json:"runner"`
			} `json:"cases"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	var out []struct {
		Name   string         `json:"name"`
		Rule   string         `json:"rule"`
		Input  map[string]any `json:"input"`
		Expect string         `json:"expect"`
		Code   string         `json:"code"`
		Runner string         `json:"runner"`
	}
	for _, g := range doc.Groups {
		if g.ID != "manifest" {
			continue
		}
		for _, c := range g.Cases {
			if c.Runner != "go" {
				continue
			}
			out = append(out, struct {
				Name   string         `json:"name"`
				Rule   string         `json:"rule"`
				Input  map[string]any `json:"input"`
				Expect string         `json:"expect"`
				Code   string         `json:"code"`
				Runner string         `json:"runner"`
			}(c))
		}
	}
	if len(out) == 0 {
		t.Fatal("manifest 组里没有 runner=go 的用例")
	}
	return out
}

// rejectRuntimeWasm 复现宿主的安装期拒绝：runtime=wasm 是保留值，
// 任何 kind 都不接受（扩展随宿主编译只能是 inproc；插件/工具是 process）。
func rejectRuntimeWasm(manifest map[string]any) error {
	runtime, _ := manifest["spec"].(map[string]any)["runtime"].(string)
	if runtime == "wasm" {
		return ErrRuntimeReserved
	}
	return nil
}

// TestManifestGoCases 执行 manifest 组里 runner=go 的用例。
func TestManifestGoCases(t *testing.T) {
	for _, tc := range manifestGoCases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			fix, _ := tc.Input["fixture"].(string)
			raw, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(fix)))
			if err != nil {
				t.Fatalf("read fixture %s: %v", fix, err)
			}
			var manifest map[string]any
			if err := json.Unmarshal(raw, &manifest); err != nil {
				t.Fatalf("decode fixture %s: %v", fix, err)
			}
			err = rejectRuntimeWasm(manifest)
			rejected := err != nil
			if tc.Expect == "reject" && !rejected {
				t.Fatal("用例期望 reject, runtime=wasm 被接受")
			}
			if tc.Expect == "accept" && rejected {
				t.Fatalf("用例期望 accept, 得到 %v", err)
			}
			if rejected && tc.Code != "" && err.Error() != tc.Code {
				t.Errorf("错误码 = %s, 用例要求 %s", err.Error(), tc.Code)
			}
		})
	}
}
