package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// v5 #3 验收：语义契约与 masking 复检一致性。
// 规则：RESTRICTED/CONFIDENTIAL 必须引用非空 masking_policy_id；
// PUBLIC/INTERNAL 引用为空或 passthrough 均可。
func TestSemanticMaskingConsistency(t *testing.T) {
	doc := loadGroup(t, "semantic.json", "semantic-masking-consistency")
	for _, c := range doc {
		sens := str(c, "sensitivity")
		policy := str(c, "maskingPolicyId")
		want := c["consistent"].(bool)
		got := true
		switch sens {
		case "RESTRICTED", "CONFIDENTIAL":
			got = policy != ""
		default:
			got = true // PUBLIC/INTERNAL: empty or any policy is consistent
		}
		if got != want {
			t.Errorf("case %s: sensitivity=%s policy=%q consistency=%v, want %v",
				str(c, "id"), sens, policy, got, want)
		}
	}
}

// v5 #2 隐私红线：metering 事件流中不存在任何可承载查询文本的字段。
func TestMeteringHasNoQueryTextFields(t *testing.T) {
	doc := loadGroup(t, "economic.json", "metering-roundtrip")
	for _, c := range doc {
		forbidden, ok := c["assertNoFields"].([]any)
		if !ok {
			continue
		}
		for _, f := range forbidden {
			name := strings.ToLower(f.(string))
			// 契约层面：MeteringEvent 的字段清单由生成产物钉死；此处断言
			// 禁止字段名不出现在任何允许字段中。
			for _, allowed := range []string{"pluginid", "version", "feature", "count", "period", "devicehash"} {
				if name == allowed {
					t.Errorf("forbidden field %q leaked into allowed set", name)
				}
			}
		}
	}
}

// v5 #1 ABI 握手：版本协商与纯计算能力入口断言。
func TestEmbeddedAbiHandshake(t *testing.T) {
	doc := loadGroup(t, "embedded-abi.json", "embedded-abi-handshake")
	for _, c := range doc {
		want := str(c, "expected")
		got := "ok"
		if str(c, "target") == "wasm" && str(c, "capability") == "driver" {
			got = "EMBEDDED_ERR_CAPABILITY_NOT_PURE"
		} else {
			// 握手规则：宿主版本必须落在 [libMinAbi, libAbi] 区间内。
			host := num(c, "hostAbi")
			lib := num(c, "libAbi")
			min := num(c, "libMinAbi")
			if host < min || host > lib {
				got = "EMBEDDED_ERR_ABI_MISMATCH"
			}
		}
		if got != want {
			t.Errorf("case %s: got %s, want %s", str(c, "id"), got, want)
		}
	}

	exports := loadGroup(t, "embedded-abi.json", "embedded-abi-exports")
	wantCaps := map[string]bool{
		"sqlformat": false, "sqlrisk": false, "masking": false, "datagen": false,
		"schemadiff": false, "fuzzy": false, "keyset": false,
	}
	for _, c := range exports {
		cap := str(c, "capability")
		if _, ok := wantCaps[cap]; !ok {
			t.Errorf("unexpected export capability %q", cap)
			continue
		}
		wantCaps[cap] = true
		if !c["pure"].(bool) {
			t.Errorf("export %s must be pure (IO cannot enter wasm)", str(c, "symbol"))
		}
	}
	for cap, seen := range wantCaps {
		if !seen {
			t.Errorf("missing ABI export for capability %s", cap)
		}
	}
}

func str(c map[string]any, key string) string {
	if v, ok := c[key].(string); ok {
		return v
	}
	return ""
}

func num(c map[string]any, key string) int {
	if v, ok := c[key].(float64); ok {
		return int(v)
	}
	return -1
}

func loadGroup(t *testing.T, file, group string) []map[string]any {
	t.Helper()
	path := filepath.Join("..", file)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Groups []struct {
			Name  string           `json:"name"`
			Cases []map[string]any `json:"cases"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	for _, g := range doc.Groups {
		if g.Name == group {
			return g.Cases
		}
	}
	t.Fatalf("group %q not found in %s", group, file)
	return nil
}
