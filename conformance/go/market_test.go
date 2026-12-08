package conformance

// T5.1 市场目录的共享用例执行器（extension-lifecycle.json 的 market-catalog 组）。
//
// 市场目录（L0 契约 schema/market-catalog.schema.json）判别两种分发类型：
// plugin（进程外二进制，带 url+sha256）与 extension（进程内，随宿主编译，
// 携带 ExtensionManifest，不下载）。这组用例验的是目录结构本身——
// kind 判别、字段互斥（extension 不得带下载字段、plugin 不得缺摘要）、
// 以及版本历史（同一 metadata.id 的多个条目归为一个组件的历史）。
//
// 扩展的语义校验（manifest 内部对 schema/extension-manifest.schema.json 的
// 校验）由 roundtrip-manifest 门禁覆盖；这里只验目录层。

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// errCatalogInvalid 是目录结构不合法时 runner 报告的错误（对应用例的
// ERR_CATALOG_INVALID）。目录层的唯一失败面：kind 未知、字段互斥破坏、
// 插件缺摘要。
var errCatalogInvalid = errors.New("ERR_CATALOG_INVALID")

// marketCatalogCases 只解析 market-catalog 组。
func marketCatalogCases(t *testing.T) []struct {
	Name   string         `json:"name"`
	Rule   string         `json:"rule"`
	Input  map[string]any `json:"input"`
	Expect string         `json:"expect"`
	Code   string         `json:"code"`
	History map[string]any `json:"history"`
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
				Name    string         `json:"name"`
				Rule    string         `json:"rule"`
				Input   map[string]any `json:"input"`
				Expect  string         `json:"expect"`
				Code    string         `json:"code"`
				History map[string]any `json:"history"`
			} `json:"cases"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, g := range doc.Groups {
		if g.ID != "market-catalog" {
			continue
		}
		out := make([]struct {
			Name    string         `json:"name"`
			Rule    string         `json:"rule"`
			Input   map[string]any `json:"input"`
			Expect  string         `json:"expect"`
			Code    string         `json:"code"`
			History map[string]any `json:"history"`
		}, 0, len(g.Cases))
		for _, c := range g.Cases {
			out = append(out, struct {
				Name    string         `json:"name"`
				Rule    string         `json:"rule"`
				Input   map[string]any `json:"input"`
				Expect  string         `json:"expect"`
				Code    string         `json:"code"`
				History map[string]any `json:"history"`
			}(c))
		}
		return out
	}
	t.Fatal("market-catalog 组不存在")
	return nil
}

// loadFixture 读一个 schema fixture（相对 workspace-spec 根）。
func loadFixture(t *testing.T, rel string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode fixture %s: %v", rel, err)
	}
	return doc
}

// marketComponent 是目录条目的可比形状（只取校验需要的字段）。
type marketComponent struct {
	Kind     string `json:"kind"`
	Metadata struct {
		ID      string `json:"id"`
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"metadata"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// parseMarketCatalog 做目录层的结构校验（kind 判别 + 字段互斥）。
// manifest 内部语义不在这里验——那是 extension-manifest.schema.json 的门禁。
func parseMarketCatalog(doc map[string]any) (out []marketComponent, err error) {
	comps, ok := doc["components"].([]any)
	if !ok || len(comps) == 0 {
		return nil, errCatalogInvalid
	}
		seen := map[string]bool{}
		for _, c := range comps {
		m, ok := c.(map[string]any)
		if !ok {
			return nil, errCatalogInvalid
		}
		comp := marketComponent{}
		raw, _ := json.Marshal(m)
		if err := json.Unmarshal(raw, &comp); err != nil {
			return nil, errCatalogInvalid
		}
		switch comp.Kind {
		case "plugin":
			if comp.URL == "" || len(comp.SHA256) != 64 {
				return nil, errCatalogInvalid
			}
		case "extension":
			if comp.URL != "" || comp.SHA256 != "" {
				return nil, errCatalogInvalid
			}
			if _, ok := m["manifest"]; !ok {
				return nil, errCatalogInvalid
			}
		default:
			return nil, errCatalogInvalid
		}
		if comp.Metadata.ID == "" {
			return nil, errCatalogInvalid
		}
		if seen[comp.Metadata.ID+"|"+comp.Kind] {
			// 同一 id+kind 的两个版本条目是历史，不算错；但同一 id 混两种 kind
			// 说明目录把扩展和插件当成一个组件了。
			if seen[comp.Metadata.ID+"|plugin"] && seen[comp.Metadata.ID+"|extension"] {
				return nil, errCatalogInvalid
			}
		}
		seen[comp.Metadata.ID+"|"+comp.Kind] = true
		out = append(out, comp)
	}
	return out, nil
}

// versionHistory 按 metadata.id 分组，每个组件 newest first（semver 粗比较：
// major.minor.patch 的数值序；pre-release 不参与市场列表排序，如实并列展示）。
func versionHistory(comps []marketComponent) map[string][]string {
	hist := map[string][]string{}
	for _, c := range comps {
		hist[c.Metadata.ID] = append(hist[c.Metadata.ID], c.Metadata.Version)
	}
		for id := range hist {
			vers := hist[id]
			sort.Slice(vers, func(i, j int) bool { return semverGreater(vers[i], vers[j]) })
		}
	return hist
}

// semverGreater reports whether a > b (major.minor.patch numeric compare).
func semverGreater(a, b string) bool {
	ap := strings.SplitN(a, ".", 3)
	bp := strings.SplitN(b, ".", 3)
	for i := 0; i < 3; i++ {
		an, bn := 0, 0
		if i < len(ap) {
			an = atoiSafe(ap[i])
		}
		if i < len(bp) {
			bn = atoiSafe(bp[i])
		}
		if an != bn {
			return an > bn
		}
	}
	return false
}

func atoiSafe(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
	}
	return n
}

// TestMarketCatalogCases 执行 market-catalog 组的全部用例。
func TestMarketCatalogCases(t *testing.T) {
	for _, tc := range marketCatalogCases(t) {
		t.Run(tc.Name, func(t *testing.T) {
			fix, _ := tc.Input["fixture"].(string)
			doc := loadFixture(t, fix)
			comps, err := parseMarketCatalog(doc)
			rejected := err != nil
			switch tc.Expect {
			case "accept":
				if rejected {
					t.Fatalf("用例期望 accept, 得到 %v", err)
				}
				if len(comps) == 0 {
					t.Fatal("accept 但没有解析出任何条目")
				}
			case "reject":
				if !rejected {
					t.Fatal("用例期望 reject, 目录被接受")
				}
			case "history":
				if rejected {
					t.Fatalf("用例期望 history, 得到 %v", err)
				}
				want, _ := tc.History["component"].(string)
				got := map[string]bool{}
				for _, c := range comps {
					got[c.Metadata.ID] = true
				}
				if !got[want] {
					t.Errorf("版本历史里没有组件 %s", want)
				}
				hist := versionHistory(comps)
				vers := hist[want]
				wantVers, _ := tc.History["versions"].([]any)
				if len(vers) != len(wantVers) {
					t.Fatalf("历史长度 = %d, 期望 %d", len(vers), len(wantVers))
				}
				for i, w := range wantVers {
					if vers[i] != w.(string) {
						t.Errorf("历史[%d] = %s, 期望 %s (newest first)", i, vers[i], w)
					}
				}
			default:
				t.Fatalf("未知期望 %s", tc.Expect)
			}
		})
	}
}
