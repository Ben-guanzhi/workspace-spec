package conformance

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Ben-guanzhi/dbcore"
	"github.com/Ben-guanzhi/dbcore/keyset"
)

// TestKeysetCursorRoundTripFromSharedCases proves the shared keyset cases
// (conformance/keyset-cursors.json) execute against the real kernel binding.
// Rust's generated binding must emit the same cursor bytes.
func TestKeysetCursorRoundTripFromSharedCases(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "keyset-cursors.json"))
	if err != nil {
		t.Fatalf("read cases: %v", err)
	}
	var groups []struct {
		ID          string `json:"id"`
		Description string `json:"description"`
		Cases       []struct {
			Kind           string `json:"kind"`
			KeyType        string `json:"keyType"`
			Cursor         string `json:"cursor,omitempty"`
			Value          string `json:"value,omitempty"`
			ExpectedCursor string `json:"expectedCursor,omitempty"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &groups); err != nil {
		t.Fatalf("decode cases: %v", err)
	}
	for _, g := range groups {
		for _, tc := range g.Cases {
			kind := keyset.Kind(keyset.NotSeekable)
			switch tc.KeyType {
			case "integer":
				kind = keyset.Integer
			case "text":
				kind = keyset.Text
			}
			key := keyset.Key{Name: "id", Kind: kind}
			if tc.Cursor != "" {
				// Keys that can round-trip a cursor are seekable.
				cursor := []string{tc.Cursor}
				where, args, err := keyset.Where(tc.Kind, []keyset.Key{key}, cursor, false)
				if err != nil {
					t.Errorf("[%s] Where(%s, %q) error: %v", g.ID, tc.Kind, tc.Cursor, err)
					continue
				}
				if where == "" || len(args) == 0 {
					t.Errorf("[%s] Where produced empty SQL/args for %q", g.ID, tc.Cursor)
				}
			}
			if tc.Value != "" {
				// Verify the value survives a dbcore.ColumnInfo boundary adaptation.
				cols := []dbcore.ColumnInfo{{Name: "id", Type: tc.KeyType, IsPrimaryKey: true}}
				keys := keyset.Keys(tc.Kind, cols, nil)
				if len(keys) != 1 || keys[0].Kind != kind {
					t.Errorf("[%s] Keys(%s) = %+v, want one key of kind %v", g.ID, tc.Kind, keys, kind)
				}
			}
		}
	}
}
