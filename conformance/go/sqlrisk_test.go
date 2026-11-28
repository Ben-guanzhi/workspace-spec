// Package conformance runs the language-neutral cases in ../sqlrisk-levels.json
// against the REAL kernel (dbcore/sqlrisk). Rust bindings must produce the same
// JSON output byte-for-byte; CI enforces the matrix.
package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ben-guanzhi/dbcore/sqlrisk"
)

type riskCase struct {
	SQL           string `json:"sql"`
	ExpectedLevel string `json:"expectedLevel"`
	UnboundedScan *bool  `json:"unboundedScan,omitempty"`
}

func TestSQLRiskLevelsMatchSharedCases(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "sqlrisk-levels.json"))
	if err != nil {
		t.Fatalf("read conformance cases: %v", err)
	}
	var cases []riskCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("decode conformance cases: %v", err)
	}
	if len(cases) == 0 {
		t.Fatal("conformance cases are empty")
	}
	for _, tc := range cases {
		got := sqlrisk.Assess(tc.SQL)
		if string(got.Level) != tc.ExpectedLevel {
			t.Errorf("sqlrisk.Assess(%q).Level = %q, want %q", tc.SQL, got.Level, tc.ExpectedLevel)
		}
		if tc.UnboundedScan != nil && got.UnboundedScan != *tc.UnboundedScan {
			t.Errorf("sqlrisk.Assess(%q).UnboundedScan = %v, want %v", tc.SQL, got.UnboundedScan, *tc.UnboundedScan)
		}
	}
}

// TestSQLRiskJSONShape pins the serialized Risk shape so the Rust binding can
// compare bytes rather than parsing and reformatting.
func TestSQLRiskJSONShape(t *testing.T) {
	got, err := json.Marshal(sqlrisk.Assess("SELECT * FROM t"))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var shape struct {
		Level         string `json:"level"`
		Summary       string `json:"summary"`
		UnboundedScan bool   `json:"unboundedScan"`
	}
	if err := json.Unmarshal(got, &shape); err != nil {
		t.Fatalf("round-trip shape: %v", err)
	}
	if shape.Level != "read" || !shape.UnboundedScan {
		t.Errorf("unexpected canonical shape: %s", got)
	}
	// Log the full JSON for the Rust side to mirror byte-for-byte.
	t.Logf("canonical risk JSON: %s", got)
}
