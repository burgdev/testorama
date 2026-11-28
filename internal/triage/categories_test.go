package triage

// categories_test.go — the add-categories-import gates. Every test pins
// a shape the review corrected into the lane: the INGEST seam (the
// seeder reads the STORED RAW categories file, never the parsers), the
// Allure 2 full-match law (anchored drafts), matchedStatuses/catch-all
// semantics, the .js static extractor (parse, never execute), the
// settings plane (import.categories, project > global, default ON) and
// the confirm integration (the draft becomes the born defect's pattern
// override, the convergence pass attaches the run's other members).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// catEnv is a consumer env seeded with a run of failed/broken results
// plus the categories file — the world after one ingest batch.
type catEnv struct {
	*matchEnv
}

func newCatEnv(t *testing.T) *catEnv {
	t.Helper()
	return &catEnv{newMatchEnv(t)}
}

// seed inserts one failed/broken result row (the seeder reads
// test_results directly — no outbox event needed).
func (e *catEnv) seed(t *testing.T, resultID, caseID, status, message, trace string) {
	t.Helper()
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, 'p1', ?, 'history-id', ?, ?, ?)`, []any{caseID, "sk-" + caseID, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', ?, 'r.json', 1, ?, ?, ?, ?, ?)`,
			[]any{resultID, caseID, status, "sk-" + caseID, message, trace, now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(context.Background(), s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
}

// seedFile drives the seeder exactly the ingest hook would: one call,
// the stored raw file bytes, org + project + the importing run.
func (e *catEnv) seedFile(t *testing.T, name, content string) {
	t.Helper()
	if err := e.svc.SeedCategories(context.Background(), "org_00000000000000000000000001",
		"p1", "l1", []ingest.CategoriesFile{{Name: name, Content: []byte(content)}}); err != nil {
		t.Fatalf("SeedCategories: %v", err)
	}
}

// categorySuggestions lists the project's kind=category rows.
func (e *catEnv) categorySuggestions(t *testing.T) []Suggestion {
	t.Helper()
	items, _, err := e.svc.ListSuggestions(context.Background(), "p1", "all", "category", "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// oneCategory returns the single category suggestion (nil-safe).
func (e *catEnv) oneCategory(t *testing.T) *Suggestion {
	items := e.categorySuggestions(t)
	if len(items) != 1 {
		t.Fatalf("expected exactly one category suggestion, got %d", len(items))
	}
	return &items[0]
}

const catTimeoutsJSON = `[
  { "name": "Timeouts", "messageRegex": ".*timeout.*", "traceRegex": ".*", "matchedStatuses": ["failed", "broken"] },
  { "name": "Product defects", "matchedStatuses": ["failed"] },
  { "name": "Everything", "messageRegex": ".*", "traceRegex": ".*" },
  { "name": "Ignored tests", "matchedStatuses": ["skipped"] }
]`

// TestCategorySeedsExactlyOneSuggestion — the core scenario: a category
// whose regex matches failures of the IMPORTING RUN seeds exactly one
// kind=category suggestion (name as title, regexes as the DRAFT pair),
// and re-importing the same file does not duplicate it (idempotence
// keyed on project + name + pattern pair).
func TestCategorySeedsExactlyOneSuggestion(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "connection timeout after 30s", "at Net.dial (x.ts:1)")
	e.seed(t, "r2", "c2", "failed", "boom unrelated", "at Other.code (x.ts:2)")
	e.seedFile(t, "categories.json", catTimeoutsJSON)

	sg := e.oneCategory(t)
	if sg.Title != "Timeouts" {
		t.Fatalf("title = %q, want the category name", sg.Title)
	}
	if sg.Kind != "category" || sg.State != "open" {
		t.Fatalf("kind/state = %s/%s, want category/open", sg.Kind, sg.State)
	}
	if sg.DraftPattern == nil {
		t.Fatal("the draft pair must be pre-filled")
	}
	if !strings.Contains(sg.DraftPattern.Message, "timeout") {
		t.Fatalf("draft message pattern = %q, want the category regex (anchored)", sg.DraftPattern.Message)
	}
	if sg.DraftPattern.Trace != "" {
		t.Fatalf("draft trace pattern = %q, want empty (a .* side is a wildcard, dropped)", sg.DraftPattern.Trace)
	}
	if sg.Occurrences != 1 {
		t.Fatalf("occurrences = %d, want 1 (only the matching failure)", sg.Occurrences)
	}
	if sg.ResultID != "r1" {
		t.Fatalf("sample result = %q, want r1 (the matching failure)", sg.ResultID)
	}

	// Idempotence: the same file again (re-import / noop re-upload).
	e.seedFile(t, "categories.json", catTimeoutsJSON)
	if got := len(e.categorySuggestions(t)); got != 1 {
		t.Fatalf("re-import must not duplicate: %d category rows", got)
	}
	sg2 := e.oneCategory(t)
	if sg2.ID != sg.ID || sg2.Occurrences != 1 {
		t.Fatalf("re-import must be a no-op, got id %s occurrences %d", sg2.ID, sg2.Occurrences)
	}

	// The catch-alls never seeded: "Product defects" (the DEFAULT shape,
	// statuses only), "Everything" (.* on both sides), "Ignored tests"
	// (matchedStatuses without failed/broken — never seeds).
}

// TestCategoryFullMatchAnchored — Allure 2 compiles category regexes
// with Pattern.DOTALL and matches FULL strings (.matches(), not find);
// our override engine is find-based. The seeded draft must therefore
// carry the anchor so a confirm behaves exactly like Allure: "timeout"
// matches, "a timeout happened" does NOT (unanchored find would match).
func TestCategoryFullMatchAnchored(t *testing.T) {
	rules, warns := parseCategoriesFile("categories.json", []byte(
		`[{ "name": "Exact", "messageRegex": "time.out" }]`))
	if len(warns) != 0 || len(rules) != 1 {
		t.Fatalf("rules=%d warns=%v", len(rules), warns)
	}
	pat := rules[0].msgRe.String()
	if !strings.Contains(pat, "^(?:") || !strings.HasSuffix(pat, ")$") {
		t.Fatalf("draft pattern %q must be the anchored full-match form", pat)
	}
	if !rules[0].msgRe.MatchString("time_out") {
		t.Fatal("full match: the exact-length string must match")
	}
	if rules[0].msgRe.MatchString("a timeout happened") {
		t.Fatal("full match: a containing string must NOT match (Allure .matches() semantics)")
	}
	// DOTALL parity: Java compiles with Pattern.DOTALL — the . must span
	// newlines in a multi-line text.
	if !strings.Contains(pat, "(?s)") || !rules[0].msgRe.MatchString("time\nout") {
		t.Fatal("the anchor must carry (?s) so . spans newlines like Java's DOTALL")
	}
}

// TestCategoryMatchedStatusesRespected — a category gates per status:
// matchedStatuses ["failed"] must count only the failed result of the
// importing run, never the broken one.
func TestCategoryMatchedStatusesRespected(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "db timeout", "at A (x:1)")
	e.seed(t, "r2", "c2", "broken", "db timeout", "at B (x:2)")
	e.seedFile(t, "categories.json",
		`[{ "name": "Failed timeouts", "messageRegex": ".*timeout.*", "matchedStatuses": ["failed"] }]`)
	sg := e.oneCategory(t)
	if sg.Occurrences != 1 || sg.ResultID != "r1" {
		t.Fatalf("statuses must gate per-result: occurrences=%d sample=%s", sg.Occurrences, sg.ResultID)
	}
	// absent matchedStatuses = any status (Allure: empty list matches all)
	e.seedFile(t, "categories.json",
		`[{ "name": "Any timeouts", "messageRegex": ".*timeout.*" }]`)
	items := e.categorySuggestions(t)
	if len(items) != 2 {
		t.Fatalf("the second category is another row (name differs): %d", len(items))
	}
	for _, sg := range items {
		if sg.Title == "Any timeouts" && sg.Occurrences != 2 {
			t.Fatalf("absent matchedStatuses must match failed AND broken: %d", sg.Occurrences)
		}
	}
}

// TestCategoryJavaOnlyRegexWarnsAndSkips — a look-ahead is legal Java
// regex and illegal RE2: the category warns and skips, the rest of the
// file still seeds.
func TestCategoryJavaOnlyRegexWarnsAndSkips(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "timeout of 5s", "at A (x:1)")
	e.seedFile(t, "categories.json", `[
	  { "name": "Lookahead", "messageRegex": "timeout(?=of)" },
	  { "name": "Plain", "messageRegex": ".*timeout.*" }
	]`)
	sg := e.oneCategory(t)
	if sg.Title != "Plain" {
		t.Fatalf("the RE2-rejected category must skip, got %q", sg.Title)
	}
}

// TestCategoryJSStaticExtractorNeverExecutes — the .js variant parses
// WITHOUT execution: a plain module.exports array literal (single
// quotes, trailing commas, regex literals) seeds; anything dynamic
// (function matcher, template interpolation, computed export, top-level
// side-effect code) warns and skips — never runs.
func TestCategoryJSStaticExtractorNeverExecutes(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "ECONNRESET while dialing", "at Net (x:1)")

	// The JSON-compatible module shape seeds — including JS-only syntax
	// (the .* wrappers are the v2 full-match idiom).
	e.seedFile(t, "categories.js", `
const sideEffectFree = 1; // tolerated: a static declaration, never executed
module.exports = [
  { name: 'Net errors', messageRegex: '.*ECONNRESET.*', },
];`)
	sg := e.oneCategory(t)
	if sg.Title != "Net errors" || sg.DraftPattern == nil ||
		!strings.Contains(sg.DraftPattern.Message, "ECONNRESET") {
		t.Fatalf("static .js array must seed: %+v", sg)
	}

	// The Allure 3 config shape rides the same static reader: an
	// exported defineConfig({categories:{rules:[...]}}) with regex
	// literals and object matchers seeds; the FUNCTION matcher rule
	// warns and skips, the object-matcher rule survives.
	e.seedFile(t, "categories.mjs", `
export default defineConfig({
  categories: { rules: [
    { name: 'Api down', matchers: { statuses: ['failed'], message: /ECONNRESET/ } },
    { name: 'Dynamic', matchers: (data) => data.status === 'failed' },
  ] },
});`)
	items := e.categorySuggestions(t)
	var apiDown *Suggestion
	for i := range items {
		if items[i].Title == "Api down" {
			apiDown = &items[i]
		}
		if items[i].Title == "Dynamic" {
			t.Fatal("a predicate matcher must warn and skip, never execute")
		}
	}
	if apiDown == nil {
		t.Fatalf("the object-matcher rule must seed (find semantics, unanchored): %+v", items)
	}
	if apiDown.Occurrences != 1 {
		t.Fatalf("the v3 rule matched the run's failure: %d", apiDown.Occurrences)
	}

	// Dynamic exports refuse wholesale: computed arrays, interpolation,
	// require() — the file parses NOTHING and never executes.
	for name, src := range map[string]string{
		"computed.js":   `module.exports = buildCategories();`,
		"spread.js":     `module.exports = [...base, { name: 'X', messageRegex: 'y' }];`,
		"interp.js":     "module.exports = [{ name: `${env}`, messageRegex: 'y' }];",
		"required.js":   `const fs = require('fs'); module.exports = JSON.parse(fs.readFileSync('c.json'));`,
		"sideeffect.js": `process.env.LEAK && globalThis.__ran && fetch('http://evil'); module.exports = [{ name: 'S', messageRegex: 's' }];`,
	} {
		before := len(e.categorySuggestions(t))
		e.seedFile(t, name, src)
		after := e.categorySuggestions(t)
		if len(after) != before {
			t.Fatalf("%s: a dynamic file must seed nothing (before %d, after %d)", name, before, len(after))
		}
		for _, sg := range after {
			if sg.Title == "S" || sg.Title == "X" {
				t.Fatalf("%s: dynamic entry leaked into the queue", name)
			}
		}
	}
}

// TestCategoriesImportSettingPlanes — import.categories: default ON,
// project > global, OFF skips the file entirely (no parse, no rows).
func TestCategoriesImportSettingPlanes(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "timeout once", "at A (x:1)")
	set := func(q string, as ...any) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(context.Background(), q, as...); err != nil {
			t.Fatalf("setting: %v", err)
		}
	}
	simple := `[{ "name": "T", "messageRegex": ".*timeout.*" }]`

	// default ON
	e.seedFile(t, "categories.json", simple)
	if len(e.categorySuggestions(t)) != 1 {
		t.Fatal("default must be ON")
	}

	// global OFF, project absent → OFF
	set(`INSERT INTO settings (name, value, updated_at, updated_by) VALUES ('import.categories', 'false', 0, 't')
	     ON CONFLICT(name) DO UPDATE SET value = 'false'`)
	if _, err := e.d.Write.ExecContext(context.Background(),
		`DELETE FROM project_settings WHERE project_id = 'p1'`); err != nil {
		t.Fatal(err)
	}
	e.seedFile(t, "categories.json", simple)
	if n := len(e.categorySuggestions(t)); n != 1 {
		t.Fatalf("pre-existing row stays, but OFF must seed nothing new: %d", n)
	}

	// project ON overrides global OFF
	set(`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
	     VALUES ('p1', 'import.categories', 'true', 0, 't')
	     ON CONFLICT(project_id, key) DO UPDATE SET value = 'true'`)
	e.seed(t, "r2", "c2", "failed", "timeout twice", "at B (x:2)")
	e.seedFile(t, "categories.json", simple)
	sg := e.oneCategory(t)
	if sg.Occurrences != 2 {
		t.Fatalf("project > global: the row must have bumped to the run's matches: %d", sg.Occurrences)
	}
}

// TestCategoryConfirmCreatesDefectWithPattern — the spec's scenario:
// confirming the category suggestion creates the defect with the
// pattern applied (born match_source override), and the convergence
// pass attaches the run's OTHER matching failures (the members law).
func TestCategoryConfirmCreatesDefectWithPattern(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "http timeout on checkout", "at Pay (x:1)")
	e.seed(t, "r2", "c2", "failed", "http timeout on login", "at Auth (x:2)")
	e.seedFile(t, "categories.json", `[{ "name": "HTTP timeouts", "messageRegex": ".*http timeout.*" }]`)
	sg := e.oneCategory(t)

	if _, err := e.svc.ConfirmSuggestion(context.Background(), "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "HTTP timeouts")
	if d.MatchSource != MatchOverride {
		t.Fatalf("match_source = %s, want override (the draft becomes the born pattern)", d.MatchSource)
	}
	// the born pattern is a TIER-0 CUSTOM row now (add-custom-patterns:
	// the override columns retired; the pattern row is the provenance)
	if got := e.count(t, `SELECT COUNT(*) FROM custom_patterns
		 WHERE target_defect_id = ? AND mode = 'replace' AND auto_merge = 1 AND active = 1
		   AND message_re LIKE '%http timeout%'`, d.ID); got != 1 {
		t.Fatalf("born custom pattern rows = %d, want 1 (the anchored category regex)", got)
	}
	// the row resolved terminal
	items := e.categorySuggestions(t)
	if items[0].State != "confirmed" {
		t.Fatalf("state = %s, want confirmed", items[0].State)
	}
	// the convergence pass attached the OTHER matching failure too
	awaitRetriage(t, e.svc, d.ID)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, d.ID); got < 2 {
		t.Fatalf("the members law: both matching failures attach, got %d", got)
	}
	// re-import after confirm: the config identity never re-mints
	e.seedFile(t, "categories.json", `[{ "name": "HTTP timeouts", "messageRegex": ".*http timeout.*" }]`)
	if got := len(e.categorySuggestions(t)); got != 1 {
		t.Fatalf("a confirmed category must not re-mint on re-import: %d rows", got)
	}
}

// TestCategoryDormantNeverSeeds — a category whose regex matches ZERO
// failures of the importing run stays dormant: no row (the queue never
// carries a suggestion without evidence).
func TestCategoryDormantNeverSeeds(t *testing.T) {
	e := newCatEnv(t)
	e.seed(t, "r1", "c1", "failed", "totally different", "at A (x:1)")
	e.seedFile(t, "categories.json", `[{ "name": "Ghost", "messageRegex": ".*timeout.*" }]`)
	if got := len(e.categorySuggestions(t)); got != 0 {
		t.Fatalf("dormant category must not seed: %d", got)
	}
}

// TestParseCategoriesFileShapes — the pure reader's table-driven gates:
// every skip class returns a warning naming the category, and the
// seedable shapes normalize to the anchored draft pair.
func TestParseCategoriesFileShapes(t *testing.T) {
	cases := []struct {
		name    string
		content string
		rules   int
		warnHas []string
	}{
		{"v2 array", `[{"name":"A","messageRegex":"x.*"}]`, 1, nil},
		{"v3 rules array", `[{"name":"A","matchers":{"message":"x.*"}}]`, 1, nil},
		{"v3 config object", `{"categories":{"rules":[{"name":"A","matchers":{"message":"x.*"}}]}}`, 1, nil},
		{"v3 bare array", `{"categories":[{"name":"A","matchers":{"message":"x.*"}}]}`, 1, nil},
		{"catch-all no regex", `[{"name":"A","matchedStatuses":["failed"]}]`, 0, nil},
		{"catch-all dotstar", `[{"name":"A","messageRegex":".*","traceRegex":".*"}]`, 0, nil},
		{"statuses without failed/broken", `[{"name":"A","messageRegex":"x.*","matchedStatuses":["skipped"]}]`, 0, nil},
		{"flaky-carrying skips", `[{"name":"A","messageRegex":"x.*","flaky":true}]`, 0, []string{"flaky"}},
		{"v3 unseedable matcher key", `[{"name":"A","matchers":{"message":"x.*","labels":{"sev":"crit"}}}]`, 0, []string{"labels"}},
		{"v3 expression matcher", `[{"name":"A","matchers":"data.status == 'failed'"}]`, 0, []string{"expression"}},
		{"v3 array matcher", `[{"name":"A","matchers":[{"statuses":["failed"]}]}]`, 0, []string{"array"}},
		{"name expression skips", `[{"name":"Cat {{date}}","matchers":{"message":"x.*"}}]`, 0, []string{"expression"}},
		{"RE2 rejection", `[{"name":"A","messageRegex":"x(?=y)"}]`, 0, []string{"compile"}},
		{"no name skips", `[{"messageRegex":"x.*"}]`, 0, []string{"name"}},
		{"bad json whole-file", `not json at all`, 0, []string{"not valid JSON"}},
	}
	for _, tc := range cases {
		rules, warns := parseCategoriesFile("categories.json", []byte(tc.content))
		if len(rules) != tc.rules {
			t.Errorf("%s: rules = %d, want %d (warns %v)", tc.name, len(rules), tc.rules, warns)
		}
		for _, want := range tc.warnHas {
			found := false
			for _, w := range warns {
				if strings.Contains(w, want) {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: no warning mentions %q (warns %v)", tc.name, want, warns)
			}
		}
	}
}
