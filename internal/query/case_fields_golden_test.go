// Case-fields golden contract (openspec add-ui-nav FIX): the web
// FilterBuilder ships a STATIC case-field list (CASE_FIELDS) because the
// suggest API is testrun-driven. That copy must not drift from this
// package's caseFields registry — the server 400s on unknown case fields,
// so drift = broken filters. This test exports the registry's names +
// closed vocabularies to web/tests/fixtures/case-fields.json; the vitest
// suite pins the builder's CASE_FIELDS against the SAME file. Either side
// changing without the golden (and the other side) fails CI.
//
// Regenerate after an intentional change:
//
//	go test ./internal/query -run TestCaseFieldsGolden -update
package query

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

var goldenUpdate = flag.Bool("update", false, "rewrite golden fixtures")

type caseFieldEntry struct {
	Name   string   `json:"name"`
	Kind   string   `json:"kind"`
	Values []string `json:"values"`
}

func kindTag(k fieldKind) string {
	switch k {
	case kString:
		return "string"
	case kNumber:
		return "number"
	case kDateMs:
		return "date"
	case kBool:
		return "bool"
	case kVocab:
		return "vocab"
	default:
		return "other"
	}
}

func TestCaseFieldsGolden(t *testing.T) {
	t.Parallel()
	var entries []caseFieldEntry
	for name, def := range caseFields {
		e := caseFieldEntry{Name: name, Kind: kindTag(def.kind)}
		switch def.kind {
		case kVocab:
			e.Values = append([]string{}, def.vocab...)
		case kBool:
			e.Values = []string{"true", "false"}
		}
		entries = append(entries, e)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	got, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')

	goldenPath := filepath.Join("..", "..", "web", "tests", "fixtures", "case-fields.json")
	if *goldenUpdate {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil { //nolint:gosec // G301: the committed golden's directory (web/tests/fixtures, tracked in the repository): 0755 is the tree's directory mode, kept for the web test runner that reads the fixture beside it (fix-lint-gosec, R-LG-3)
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, got, 0o644); err != nil { //nolint:gosec // G306: the committed golden (web/tests/fixtures/case-fields.json) rewritten under -update: 0644 is the tree's file mode, kept for the web tests and the repository (fix-lint-gosec, R-LG-3)
			t.Fatal(err)
		}
		t.Logf("golden rewritten: %s", goldenPath)
		return
	}
	want, err := os.ReadFile(goldenPath) //nolint:gosec // G304: the test's own committed golden, a repository-relative constant joined to web/tests/fixtures/case-fields.json (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("golden missing (%s): run `go test ./internal/query -run TestCaseFieldsGolden -update` and commit it with the fields.go change: %v", goldenPath, err)
	}
	if string(want) != string(got) {
		t.Fatalf("caseFields registry drifted from web/tests/fixtures/case-fields.json.\nIf intentional: update the golden (-update), regenerate, and update FilterBuilder CASE_FIELDS in the same change.\n--- golden ---\n%s--- registry ---\n%s", want, got)
	}
}
