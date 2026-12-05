package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestWriteTSRoundTripFixture writes the shared cross-language fixture in the
// CONTRACT form (the L0 proto wire shape): columns carry the is_primary_key /
// comment fields, risk levels use the contract enum wire spellings (LEVEL_*).
// The Rust/TS round-trip run then asserts the generated bindings parse this
// same file, so the three languages compare bytes.
func TestWriteTSRoundTripFixture(t *testing.T) {
	pages := []map[string]any{
		{
			"columns": []map[string]any{
				{
					"is_primary_key": true,
					"name":           "id",
					"type":           "INT4",
					"nullable":       false,
					"comment":        "",
				},
				{
					"name":           "name",
					"type":           "VARCHAR",
					"nullable":       true,
					"comment":        "",
					"is_primary_key": false,
				},
			},
			"rows": [][]any{
				{json.Number("1"), "alice"},
				{nil, "bob"},
			},
			"endCursor": []string{"1"},
			"hasMore":   true,
		},
	}

	risks := []map[string]any{
		{
			"level":        "LEVEL_READ",
			"summary":      "只读查询",
			"reasons":      []string{"没有 LIMIT/TOP/FETCH：结果可能很大（执行时会按连接的行数上限截断）"},
			"unboundedScan": true,
		},
		{
			"level":        "LEVEL_WRITE",
			"summary":      "UPDATE（带 WHERE）",
			"reasons":      []string{"UPDATE 带 WHERE 条件，影响范围由条件决定"},
			"unboundedScan": false,
		},
		{
			"level":        "LEVEL_DESTRUCTIVE",
			"summary":      "DELETE 没有 WHERE：整表改写",
			"reasons":      []string{"DELETE 没有 WHERE 条件，会作用到表的每一行", "这类语句通常无法撤销；建议先 SELECT 同样的条件确认范围"},
			"unboundedScan": false,
		},
	}

	// 保留既有 contexts：上下文包是独立 fixture（由 context round-trip 用例消费），
	// writer 只负责刷新 pages/risks。此前版本整体覆盖文件，导致 contexts 丢失——
	// 每次跑 go test ./... 都会无声抹掉契约数据（v9 提交前修复）。
	out := filepath.Join("..", "fixtures", "roundtrip.json")
	fixture := map[string]any{"pages": pages, "risks": risks}
	if existing, err := os.ReadFile(out); err == nil {
		var prev map[string]any
		if json.Unmarshal(existing, &prev) == nil {
			if ctx, ok := prev["contexts"]; ok {
				fixture["contexts"] = ctx
			}
		}
	}
	raw, err := json.MarshalIndent(fixture, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, append(raw, '\n'), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	t.Logf("wrote %s (%d bytes)", out, len(raw))
}
