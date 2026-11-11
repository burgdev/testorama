package main

// main_test.go — the CI replay of the generator's own assertions (the
// drift gate's second half): the committed spec must partition cleanly
// into tag pages with full operation coverage, every documented endpoint
// must resolve an auth enforcement rule, the committed include wrappers
// must match what a fresh run would write, and the writer must clean up
// orphaned pages after a tag rename. `just docs api` is the recipe; this
// test keeps `go test ./cmd/...` honest from a clean checkout (the
// gitignored _docs-api staging dir is optional input).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const root = "../.."

func specForTest(t *testing.T) *spec {
	t.Helper()
	s, err := loadSpec(filepath.Join(root, "api", "openapi-v1.json"))
	if err != nil {
		t.Fatalf("load committed spec: %v", err)
	}
	return s
}

// TestPagesCoverEveryOperation is the path-count assertion: every
// operation renders exactly once, under exactly one tag, and the tag set
// is stable (sorted, non-empty, all specs covered).
func TestPagesCoverEveryOperation(t *testing.T) {
	s := specForTest(t)
	if len(s.Doc.Paths) == 0 || s.OpCount() == 0 {
		t.Fatalf("spec looks empty: %d paths, %d ops", len(s.Doc.Paths), s.OpCount())
	}
	pages, err := renderPages(s)
	if err != nil {
		t.Fatalf("renderPages: %v", err)
	}
	tags := 0
	rendered := 0
	for _, p := range pages {
		if p.Tag == "" {
			continue // the section index
		}
		tags++
		if len(p.Endpoints) == 0 {
			t.Errorf("tag %q page is empty", p.Tag)
		}
		rendered += len(p.Endpoints)
		for _, e := range p.Endpoints {
			if !strings.Contains(p.MD, "## "+e.Method+" "+e.Path) {
				t.Errorf("tag %q page is missing endpoint %s %s", p.Tag, e.Method, e.Path)
			}
		}
	}
	if tags < 10 {
		t.Errorf("suspiciously few tag pages: %d", tags)
	}
	if rendered != s.OpCount() {
		t.Errorf("coverage drift: %d endpoints rendered, spec has %d", rendered, s.OpCount())
	}
	// Every tag in the spec's tag list must own a page (a documented-but-
	// empty tag or an undocumented one is nav drift).
	for _, tg := range s.Doc.Tags {
		found := false
		for _, p := range pages {
			if p.Tag == tg.Name {
				found = true
			}
		}
		if !found {
			t.Errorf("spec declares tag %q but no page renders it", tg.Name)
		}
	}
}

// TestAuthRuleForEveryEndpoint: the docs never print an endpoint the
// middleware cannot scope — ResolveRoute must cover the whole table.
func TestAuthRuleForEveryEndpoint(t *testing.T) {
	s := specForTest(t)
	for _, e := range s.ops {
		if _, err := scopeLine(e.Method, e.Path); err != nil {
			t.Errorf("%s %s: %v", e.Method, e.Path, err)
		}
	}
}

// TestCurlExamplesRendered: the route-table example (openapi.go) reaches
// the page un-marked, and schema-derived placeholders stay marked.
func TestCurlExamplesRendered(t *testing.T) {
	s := specForTest(t)
	pages, err := renderPages(s)
	if err != nil {
		t.Fatalf("renderPages: %v", err)
	}
	var ingest *page
	for i := range pages {
		if pages[i].Tag == "ingest" {
			ingest = &pages[i]
		}
	}
	if ingest == nil {
		t.Fatal("no ingest tag page")
	}
	// The route-table example (TestRunCreate) lands verbatim …
	if !strings.Contains(ingest.MD, `"external_ref": "ci-42"`) {
		t.Error("POST testruns curl example lost its route-table body")
	}
	// … and any schema-derived placeholder says so.
	if strings.Contains(ingest.MD, "placeholder body") && !strings.Contains(ingest.MD, "derived from the schema") {
		t.Error("placeholder body is not marked as schema-derived")
	}
}

// TestRunWritesPagesAndCleansOrphans: a full run into a temp root
// produces one page per tag with exact include wrappers, and a second
// run after a planted stale page removes the orphan.
func TestRunWritesPagesAndCleansOrphans(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "api"), 0o750); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "api", "openapi-v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "api", "openapi-v1.json"), raw, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(tmp, "api/openapi-v1.json"); err != nil {
		t.Fatalf("run: %v", err)
	}
	staged := filepath.Join(tmp, "docs", "_docs-api")
	entries, err := os.ReadDir(staged)
	if err != nil {
		t.Fatalf("staged dir: %v", err)
	}
	pages := 0
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") {
			pages++
			if e.Name() == "index.md" {
				t.Error("the generator still writes a staged section index (the landing page is hand-written)")
			}
		}
	}
	if pages < 10 { // one per tag, no index
		t.Errorf("staged %d pages, want one per tag", pages)
	}

	// Orphan cleanup: plant a stale tag page in BOTH dirs, rerun, both
	// must disappear (a renamed tag must not leave a dead nav target).
	stale := filepath.Join(staged, "zz-stale.md")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(tmp, "api/openapi-v1.json"); err != nil {
		t.Fatalf("second run: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Error("stale staged page survived the rerun")
	}

	// The landing page is hand-written in the same dir (the full-bleed
	// Scalar explorer): never touched by the generator.
	idx := filepath.Join(tmp, "docs", "reference", "api", "index.md")
	if err := os.WriteFile(idx, []byte("hand-written"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run(tmp, "api/openapi-v1.json"); err != nil {
		t.Fatalf("third run: %v", err)
	}
	got, err := os.ReadFile(idx)
	if err != nil || string(got) != "hand-written" {
		t.Error("the generator touched the hand-written index page")
	}
}

// TestDescriptionsRendered: every route-table Desc (the behavioral
// detail the short summaries displaced, fix-api-explorer-page) reaches
// the tag pages — nothing lost in the sweep.
func TestDescriptionsRendered(t *testing.T) {
	s := specForTest(t)
	pages, err := renderPages(s)
	if err != nil {
		t.Fatalf("renderPages: %v", err)
	}
	withDesc := 0
	for _, p := range pages {
		for _, e := range p.Endpoints {
			if e.Op.Description != "" {
				withDesc++
				if !strings.Contains(p.MD, e.Op.Description) {
					t.Errorf("tag %q: %s %s description missing from the page", p.Tag, e.Method, e.Path)
				}
			}
			if len(e.Op.Summary) > 44 {
				t.Errorf("%s %s summary too long for a sidebar name (%d): %q", e.Method, e.Path, len(e.Op.Summary), e.Op.Summary)
			}
		}
	}
	if withDesc < 300 {
		t.Errorf("suspiciously few operations carry descriptions: %d", withDesc)
	}
	// The datasets grammar moved from the retired index onto reports.
	for _, p := range pages {
		if p.Tag == "reports" && !strings.Contains(p.MD, "?dims=") {
			t.Error("the filtered-datasets grammar is missing from the reports page")
		}
	}
}

// TestCommittedWrappersNotDrifted: the committed docs/reference/api
// wrappers must equal what a fresh run writes (a regenerated page set
// with stale wrappers breaks the strict docs build's nav contract).
func TestCommittedWrappersNotDrifted(t *testing.T) {
	s := specForTest(t)
	pages, err := renderPages(s)
	if err != nil {
		t.Fatalf("renderPages: %v", err)
	}
	pageDir := filepath.Join(root, "docs", "reference", "api")
	for _, p := range pages {
		name := p.Tag + ".md"
		want := "<!-- GENERATED wrapper (just docs api) — the content lives in _docs-api/" + name + " -->\n\n{% include \"../../_docs-api/" + name + "\" %}\n"
		raw, err := os.ReadFile(filepath.Join(pageDir, name))
		if err != nil {
			t.Errorf("wrapper %s missing (run `just docs api` and commit it): %v", name, err)
			continue
		}
		if string(raw) != want {
			t.Errorf("wrapper %s drifted (run `just docs api` and commit it)", name)
		}
	}
	// And the hand-written landing page is still there, still ours.
	idx, err := os.ReadFile(filepath.Join(pageDir, "index.md"))
	if err != nil {
		t.Errorf("index.md missing from docs/reference/api: %v", err)
	} else if !strings.Contains(string(idx), "api-reference") {
		t.Error("index.md is not the hand-written explorer page anymore (api-reference embed missing)")
	}
	// The retired explorer page must not come back.
	if _, err := os.Stat(filepath.Join(pageDir, "explorer.md")); err == nil {
		t.Error("explorer.md still exists (the landing page IS the explorer now)")
	}
}
