// deschtml_carry_test.go — the source gap's red-first suite (openspec
// add-case-descriptions-versions, task 0): the report formats carry
// description/descriptionHtml through to the emitted result files (the
// entity fields were dropped before; the ingest parse now consumes
// them from the emitted result-file shape).
package importfmt

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// TestReportCarriesDescription: an allure2 report entity's description
// + descriptionHtml land in the emitted result file bytes.
func TestReportCarriesDescription(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data", "test-cases"), 0o755); err != nil {
		t.Fatal(err)
	}
	entity := `{
		"uid": "8d4e2f1a9c3b7e60",
		"name": "login",
		"fullName": "suite.login",
		"historyId": "hist-login",
		"status": "passed",
		"time": {"start": 1700000000000, "stop": 1700000001000},
		"description": "Plain markdown source",
		"descriptionHtml": "<p>Html <em>wins</em></p>"
	}`
	if err := os.WriteFile(filepath.Join(dir, "data", "test-cases", "8d4e2f1a9c3b7e60.json"), []byte(entity), 0o644); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(dir, Options{})
	if err != nil {
		t.Fatalf("open local: %v", err)
	}
	defer loc.Close()
	out, err := Allure2ReportFormat{}.Import(context.Background(), loc, Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	desc, html, ok := emittedDesc(t, out.Files)
	if !ok || desc != "Plain markdown source" || html != "<p>Html <em>wins</em></p>" {
		t.Fatalf("the report import dropped the description fields (desc=%q html=%q)", desc, html)
	}
}

// TestAllure3CarriesDescription: an allure3 record's description lands
// in the emitted result file bytes.
func TestAllure3CarriesDescription(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data", "test-results"), 0o755); err != nil {
		t.Fatal(err)
	}
	rec := `{
		"id": "1c0ffee9876543210fedcba",
		"name": "checkout",
		"fullName": "suite.checkout",
		"historyId": "hist-checkout",
		"start": 1700000000000,
		"stop": 1700000001000,
		"status": "passed",
		"description": "Allure3 markdown description",
		"descriptionHtml": "<p>Allure3 <strong>html</strong></p>"
	}`
	if err := os.WriteFile(filepath.Join(dir, "data", "test-results", "1c0ffee9876543210fedcba.json"), []byte(rec), 0o644); err != nil {
		t.Fatal(err)
	}
	loc, err := OpenLocal(dir, Options{})
	if err != nil {
		t.Fatalf("open local: %v", err)
	}
	defer loc.Close()
	out, err := Allure3ReportFormat{}.Import(context.Background(), loc, Options{})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	desc, html, ok := emittedDesc(t, out.Files)
	if !ok || desc != "Allure3 markdown description" || html != "<p>Allure3 <strong>html</strong></p>" {
		t.Fatalf("the allure3 import dropped the description fields (desc=%q html=%q)", desc, html)
	}
}

// emittedDesc probes one emitted result file's description fields (the
// bytes are HTML-escaped JSON — json.Marshal's \u003c — so assertions
// decode instead of matching raw bytes).
func emittedDesc(t *testing.T, files []ingest.FileInput) (desc, html string, ok bool) {
	t.Helper()
	for _, f := range files {
		if !strings.HasSuffix(f.Name, "-result.json") {
			continue
		}
		var rf struct {
			Description     string `json:"description"`
			DescriptionHTML string `json:"descriptionHtml"`
		}
		if err := json.Unmarshal(f.Content, &rf); err != nil {
			t.Fatalf("decode %s: %v", f.Name, err)
		}
		if rf.Description != "" || rf.DescriptionHTML != "" {
			return rf.Description, rf.DescriptionHTML, true
		}
	}
	return "", "", false
}
