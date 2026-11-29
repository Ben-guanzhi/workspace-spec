package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ben-guanzhi/dbcore/sqlrisk"
)

// TestWriteTSRoundTripFixture serializes REAL kernel outputs (sqlrisk, grid
// page shapes) into the fixture the TS round-trip script consumes. This is the
// Go half of the cross-language matrix: whatever bytes the kernel emits here
// must parse into the generated bindings byte-identically.
func TestWriteTSRoundTripFixture(t *testing.T) {
	risks := []sqlrisk.Risk{
		sqlrisk.Assess("SELECT * FROM t"),
		sqlrisk.Assess("UPDATE t SET a=1 WHERE id=2"),
		sqlrisk.Assess("DELETE FROM t"),
	}

	// The grid page shape uses the same JSON tags the wire carries; build it
	// from plain kernel types rather than a live connection.
	pages := []map[string]any{
		{
			"columns": []map[string]any{
				{"name": "id", "type": "INT4", "nullable": false, "isPrimaryKey": true},
				{"name": "name", "type": "VARCHAR", "nullable": true},
			},
			"rows": [][]any{
				{json.Number("1"), "alice"},
				{nil, "bob"},
			},
			"endCursor": []string{"1"},
			"hasMore":   true,
		},
	}

	fixture := map[string]any{"risks": risks, "pages": pages}
	raw, err := json.MarshalIndent(fixture, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	out := filepath.Join("..", "fixtures", "roundtrip.json")
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, raw, 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	t.Logf("wrote %s (%d bytes)", out, len(raw))
}
