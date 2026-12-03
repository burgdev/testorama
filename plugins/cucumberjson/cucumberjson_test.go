package main

// cucumberjson_test.go — oracle-parity tests: the vendored allure3
// cucumberjsondata fixtures (testdata/oracle/, see NOTICE.md) convert to
// exactly what allure3's reader tests pin: names/fullName composition,
// step naming placeholders, the status map, fixed per-status messages,
// traces (kept on passed steps, absent on passed tests), attachment
// naming/typing/ordering, RFC 4180 CSV quoting, tags, backgrounds.
// Plus the spec extension (before/after hooks ride the case) and the
// plugin's own laws (deterministic uuids, detection).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// convertFixture runs the convert over one vendored oracle fixture and
// returns the scratch dir + the parsed results.
func convertFixture(t *testing.T, rel string) (string, []allureResult) {
	t.Helper()
	src := filepath.Join("testdata", "oracle", filepath.FromSlash(rel))
	scratch := t.TempDir()
	out, err := convert(convertParams{Format: formatID, Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {})
	if err != nil {
		t.Fatalf("convert %s: %v", rel, err)
	}
	if out.Results == 0 {
		t.Fatalf("convert %s: no results", rel)
	}
	return scratch, readResults(t, scratch)
}

func readResults(t *testing.T, scratch string) []allureResult {
	t.Helper()
	ents, err := os.ReadDir(scratch)
	if err != nil {
		t.Fatal(err)
	}
	var res []allureResult
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), "-result.json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // test scratch dir
		if err != nil {
			t.Fatal(err)
		}
		var r allureResult
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		res = append(res, r)
	}
	sort.Slice(res, func(i, j int) bool { return res[i].Name < res[j].Name })
	return res
}

func one(t *testing.T, rel string) allureResult {
	t.Helper()
	_, res := convertFixture(t, rel)
	if len(res) != 1 {
		t.Fatalf("%s: got %d results, want 1", rel, len(res))
	}
	return res[0]
}

func labelsNamed(r allureResult, name string) []string {
	var out []string
	for _, l := range r.Labels {
		if l.Name == name {
			out = append(out, l.Value)
		}
	}
	return out
}

// --- names / fullName composition (oracle: reference/names) ---------------------

func TestNamesWellDefined(t *testing.T) {
	r := one(t, "reference/names/wellDefined.json")
	if r.Name != "Passed test" || r.FullName != "features/foo.feature#Passed test" {
		t.Fatalf("name/fullName: %q / %q", r.Name, r.FullName)
	}
	if got := labelsNamed(r, "feature"); len(got) != 1 || got[0] != "Foo" {
		t.Fatalf("feature label: %v", got)
	}
}

func TestScenarioNameMissing(t *testing.T) {
	r := one(t, "reference/names/scenarioNameMissing.json")
	if r.Name != testNamePlaceholder {
		t.Fatalf("name: %q", r.Name)
	}
	if r.FullName != "features/foo.feature#foo;passed-test" {
		t.Fatalf("fullName: %q", r.FullName)
	}
}

func TestScenarioNameIdMissingFallsBackToDigest(t *testing.T) {
	// The oracle randomUUIDs here; Testorama derives a deterministic
	// digest instead (re-imports must dedupe) — README divergence note.
	r := one(t, "reference/names/scenarioNameIdMissing.json")
	if r.Name != testNamePlaceholder {
		t.Fatalf("name: %q", r.Name)
	}
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(r.FullName) {
		t.Fatalf("fullName not a deterministic digest: %q", r.FullName)
	}
}

func TestFeatureNameMissingNoFeatureLabel(t *testing.T) {
	r := one(t, "reference/names/featureNameMissing.json")
	if got := labelsNamed(r, "feature"); len(got) != 0 {
		t.Fatalf("feature label: %v", got)
	}
}

func TestFeaturePartFallbacks(t *testing.T) {
	cases := map[string]string{
		"reference/names/featureUriMissing.json":       "Foo#Passed test",
		"reference/names/featureUriEmpty.json":         "Foo#Passed test",
		"reference/names/featureUriNameMissing.json":   "foo#Passed test",
		"reference/names/featureUriNameIdMissing.json": "foo;passed-test",
		"reference/names/scenarioNameOnly.json":        "Passed test",
	}
	for rel, want := range cases {
		if got := one(t, rel).FullName; got != want {
			t.Errorf("%s: fullName %q, want %q", rel, got, want)
		}
	}
}

// --- step names (oracle: reference/stepNames, behave) ---------------------------

func TestStepNames(t *testing.T) {
	cases := []struct {
		rel  string
		want string
	}{
		{"reference/stepNames/wellDefined.json", "Then pass"},
		{"reference/stepNames/keywordMissing.json", "pass"},
		{"reference/stepNames/keywordInvalid.json", "pass"},
		{"reference/stepNames/nameMissing.json", "Then <the step's name is not defined>"},
		{"reference/stepNames/nameInvalid.json", "Then <the step's name is not defined>"},
		{"reference/stepNames/nameKeywordMissing.json", stepNamePlaceholder},
		{"reference/stepNames/nameKeywordWithWhitespaces.json", "Then pass"},
		{"behave/stepNames/noSpaceAfterKeyword.json", "Then pass"},
	}
	for _, c := range cases {
		r := one(t, c.rel)
		if len(r.Steps) != 1 || r.Steps[0].Name != c.want {
			t.Errorf("%s: steps %+v, want one named %q", c.rel, r.Steps, c.want)
		}
	}
}

// --- step statuses + fixed messages (oracle: reference/stepStatuses) ------------

func TestStepStatuses(t *testing.T) {
	cases := []struct {
		rel     string
		status  string
		message string
	}{
		{"reference/stepStatuses/passed.json", "passed", ""},
		{"reference/stepStatuses/failed.json", "failed", "The step failed"},
		{"reference/stepStatuses/unknown.json", "unknown", "The result of the step is unknown"},
		{"reference/stepStatuses/skipped.json", "skipped", "The step was skipped because the previous step hadn't passed"},
		{"reference/stepStatuses/pending.json", "skipped", "The step signalled pending during execution"},
		{"reference/stepStatuses/undefined.json", "broken", "The step didn't match any definition"},
		{"reference/stepStatuses/ambiguous.json", "broken", "The step matched more than one definition"},
		{"reference/stepStatuses/missingResult.json", "unknown", "The result of the step is unknown"},
		{"reference/stepStatuses/missingStatus.json", "unknown", "The result of the step is unknown"},
		{"reference/stepStatuses/invalidStatus.json", "unknown", "The result of the step is unknown"},
	}
	for _, c := range cases {
		r := one(t, c.rel)
		if len(r.Steps) != 1 {
			t.Fatalf("%s: %d steps", c.rel, len(r.Steps))
		}
		s := r.Steps[0]
		if s.Status != c.status {
			t.Errorf("%s: status %q, want %q", c.rel, s.Status, c.status)
		}
		got := ""
		if s.StatusDet != nil {
			got = s.StatusDet.Message
		}
		if got != c.message {
			t.Errorf("%s: message %q, want %q", c.rel, got, c.message)
		}
	}
}

// --- test statuses from the worst step (oracle: reference/scenarioStatuses) ------

func TestScenarioStatuses(t *testing.T) {
	type want struct {
		status  string
		message string
	}
	cases := map[string]want{
		"reference/scenarioStatuses/noSteps.json":           {"unknown", "Step results are missing"},
		"reference/scenarioStatuses/failed.json":            {"failed", "The step 'Then fail' failed"},
		"reference/scenarioStatuses/undefined.json":         {"broken", "The step 'Then undefined' didn't match any definition"},
		"reference/scenarioStatuses/ambiguous.json":         {"broken", "The step 'Then ambiguous' matched more than one definition"},
		"reference/scenarioStatuses/unknown.json":           {"unknown", "The result of the step 'Then unknown' is unknown"},
		"reference/scenarioStatuses/pending.json":           {"skipped", "The step 'Then pend' signalled pending during execution"},
		"reference/scenarioStatuses/skipped.json":           {"skipped", "One or more steps of the scenario were skipped"},
		"reference/scenarioStatuses/noStepResult.json":      {"unknown", "The result of the step 'Then unknown' is unknown"},
		"reference/scenarioStatuses/invalidStepStatus.json": {"unknown", "The result of the step 'Then unknown' is unknown"},
	}
	for rel, w := range cases {
		r := one(t, rel)
		if r.Status != w.status {
			t.Errorf("%s: status %q, want %q", rel, r.Status, w.status)
		}
		got := ""
		if r.StatusDet != nil {
			got = r.StatusDet.Message
		}
		if got != w.message {
			t.Errorf("%s: message %q, want %q", rel, got, w.message)
		}
	}
	// A passed scenario carries NO statusDetails (oracle pin).
	r := one(t, "reference/scenarioStatuses/passed.json")
	if r.Status != "passed" || r.StatusDet != nil {
		t.Fatalf("passed scenario: %+v", r)
	}
}

// --- traces (oracle: reference/traces) -------------------------------------------

func TestTracesFailed(t *testing.T) {
	r := one(t, "reference/traces/failed.json")
	if r.StatusDet == nil || r.StatusDet.Message != "The step 'Then fail' failed" || r.StatusDet.Trace != "Lorem Ipsum" {
		t.Fatalf("test details: %+v", r.StatusDet)
	}
	if len(r.Steps) != 1 || r.Steps[0].StatusDet == nil ||
		r.Steps[0].StatusDet.Message != "The step failed" || r.Steps[0].StatusDet.Trace != "Lorem Ipsum" {
		t.Fatalf("step details: %+v", r.Steps)
	}
}

func TestPassedStepTraceKeptAtStepLevelOnly(t *testing.T) {
	r := one(t, "reference/traces/passed.json")
	if r.StatusDet != nil {
		t.Fatalf("passed test must carry no details: %+v", r.StatusDet)
	}
	if len(r.Steps) != 1 || r.Steps[0].StatusDet == nil || r.Steps[0].StatusDet.Trace != "Lorem Ipsum" {
		t.Fatalf("step must keep its trace: %+v", r.Steps)
	}
}

// --- doc strings (oracle: reference/docstrings) ----------------------------------

func TestDocStringAttachments(t *testing.T) {
	scratch, res := convertFixture(t, "reference/docstrings/missingContentType.json")
	s := res[0].Steps[0]
	if len(s.Attachments) != 1 {
		t.Fatalf("attachments: %+v", s.Attachments)
	}
	a := s.Attachments[0]
	if a.Name != "Description" || a.Type != "text/markdown" {
		t.Fatalf("docstring attachment: %+v", a)
	}
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if string(data) != "Lorem Ipsum" {
		t.Fatalf("content %q", data)
	}
}

func TestDocStringExplicitContentType(t *testing.T) {
	_, res := convertFixture(t, "reference/docstrings/explicitContentType.json")
	a := res[0].Steps[0].Attachments[0]
	if a.Type != "application/json" {
		t.Fatalf("type %q", a.Type)
	}
}

func TestDocStringEmptySkipped(t *testing.T) {
	for _, rel := range []string{
		"reference/docstrings/emptyValue.json",
		"reference/docstrings/whitespaceOnlyValue.json",
	} {
		if _, res := convertFixture(t, rel); len(res[0].Steps[0].Attachments) != 0 {
			t.Errorf("%s: expected no attachments", rel)
		}
	}
}

// --- data tables (oracle: reference/dataTables) -----------------------------------

func TestDataTableCSV(t *testing.T) {
	scratch, res := convertFixture(t, "reference/dataTables/wellDefined.json")
	a := res[0].Steps[0].Attachments[0]
	if a.Name != "Data" || a.Type != "text/csv" {
		t.Fatalf("attachment: %+v", a)
	}
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if string(data) != "\"col1\",\"col2\"\r\n\"val1\",\"val2\"" {
		t.Fatalf("csv %q", data)
	}
}

func TestDataTableQuoteEscaping(t *testing.T) {
	scratch, res := convertFixture(t, "reference/dataTables/quotes.json")
	a := res[0].Steps[0].Attachments[0]
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if string(data) != "\"col1\",\"col2\"\r\n\"va\"\"l1\",\"\"\"val2\"\"\"" {
		t.Fatalf("csv %q", data)
	}
}

func TestDataTableIllFormedCells(t *testing.T) {
	scratch, res := convertFixture(t, "reference/dataTables/cellInvalid.json")
	a := res[0].Steps[0].Attachments[0]
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if string(data) != "\"col1\",\"col2\"\r\n\"val1\",\"\"" {
		t.Fatalf("csv %q", data)
	}
}

// --- embeddings (oracle: reference/embeddings, cucumberjvm) ----------------------

func TestEmbedding(t *testing.T) {
	scratch, res := convertFixture(t, "reference/embeddings/wellDefined.json")
	a := res[0].Steps[0].Attachments[0]
	if a.Name != "Embedding" || a.Type != "text/plain" {
		t.Fatalf("attachment: %+v", a)
	}
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if string(data) != "Hello!" {
		t.Fatalf("payload %q", data)
	}
}

func TestTwoEmbeddingsNumbered(t *testing.T) {
	_, res := convertFixture(t, "reference/embeddings/twoEmbeddings.json")
	atts := res[0].Steps[0].Attachments
	if len(atts) != 2 || atts[0].Name != "Embedding 1" || atts[1].Name != "Embedding 2" {
		t.Fatalf("attachments: %+v", atts)
	}
}

func TestEmbeddingEmptyDataStillAttaches(t *testing.T) {
	scratch, res := convertFixture(t, "reference/embeddings/dataMissing.json")
	atts := res[0].Steps[0].Attachments
	if len(atts) != 1 {
		t.Fatalf("attachments: %+v", atts)
	}
	data, _ := os.ReadFile(filepath.Join(scratch, atts[0].Source)) //nolint:gosec // test scratch
	if len(data) != 0 {
		t.Fatalf("payload %q", data)
	}
}

func TestEmbeddingMimeFallback(t *testing.T) {
	_, res := convertFixture(t, "reference/embeddings/mediaTypeMissing.json")
	if a := res[0].Steps[0].Attachments[0]; a.Type != "application/octet-stream" {
		t.Fatalf("type %q", a.Type)
	}
}

func TestCucumberJVNNamedEmbedding(t *testing.T) {
	_, res := convertFixture(t, "cucumberjvm/embeddings/named.json")
	if a := res[0].Steps[0].Attachments[0]; a.Name != "Foo" {
		t.Fatalf("name %q", a.Name)
	}
	_, res = convertFixture(t, "cucumberjvm/embeddings/nameInvalid.json")
	if a := res[0].Steps[0].Attachments[0]; a.Name != "Embedding" {
		t.Fatalf("fallback name %q", a.Name)
	}
}

// --- Cucumber-JS step arguments (oracle: cucumberjs) ------------------------------

func TestCucumberJSArguments(t *testing.T) {
	scratch, res := convertFixture(t, "cucumberjs/stepArguments/twoWellDefinedArguments.json")
	atts := res[0].Steps[0].Attachments
	if len(atts) != 2 {
		t.Fatalf("attachments: %+v", atts)
	}
	if atts[0].Name != "Description" || atts[0].Type != "text/markdown" {
		t.Fatalf("docstring arg: %+v", atts[0])
	}
	if atts[1].Name != "Data" || atts[1].Type != "text/csv" {
		t.Fatalf("datatable arg: %+v", atts[1])
	}
	data, _ := os.ReadFile(filepath.Join(scratch, atts[1].Source)) //nolint:gosec // test scratch
	if string(data) != "\"col1\",\"col2\"\r\n\"val1\",\"val2\"" {
		t.Fatalf("csv %q", data)
	}
}

// --- tags / backgrounds / descriptions (oracle: reference) ------------------------

func TestTags(t *testing.T) {
	r := one(t, "reference/tags/feature.json")
	if got := labelsNamed(r, "tag"); len(got) != 2 || got[0] != "tag1" || got[1] != "tag2" {
		t.Fatalf("feature tags: %v", got)
	}
	r = one(t, "reference/tags/scenario.json")
	if got := labelsNamed(r, "tag"); len(got) != 2 || got[0] != "tag1" || got[1] != "tag2" {
		t.Fatalf("scenario tags: %v", got)
	}
}

func TestBackgroundsIgnored(t *testing.T) {
	r := one(t, "reference/backgrounds/wellDefined.json")
	if r.Name != "Baz" {
		t.Fatalf("background must not convert; got %q", r.Name)
	}
}

func TestDescription(t *testing.T) {
	r := one(t, "reference/descriptions/valid.json")
	if r.Description != "Lorem Ipsum" {
		t.Fatalf("description %q", r.Description)
	}
}

// --- spec extension: hooks ride the case (this change's proposal) ----------------

const hooksDoc = `[
  {
    "uri": "features/hooks.feature",
    "keyword": "Feature",
    "name": "Hooks",
    "elements": [
      {
        "id": "hooks;scenario",
        "keyword": "Scenario",
        "name": "With hooks",
        "type": "scenario",
        "before": [
          {"keyword": "Before", "name": "boot db", "result": {"status": "passed", "duration": 2000000},
           "embeddings": [{"data": "bG9n", "mime_type": "text/plain", "name": "boot log"}]}
        ],
        "steps": [
          {"keyword": "Then ", "name": "pass", "result": {"status": "passed", "duration": 5000000}}
        ],
        "after": [
          {"keyword": "After", "name": "teardown", "result": {"status": "passed", "duration": 1000000}}
        ]
      }
    ]
  }
]`

func TestHooksRideTheCase(t *testing.T) {
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "hooks.json"), []byte(hooksDoc), 0o600); err != nil {
		t.Fatal(err)
	}
	scratch := t.TempDir()
	out, err := convert(convertParams{Format: formatID, Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {})
	if err != nil {
		t.Fatal(err)
	}
	if out.Results != 1 {
		t.Fatalf("results %d", out.Results)
	}
	res := readResults(t, scratch)[0]
	if len(res.Steps) != 3 {
		t.Fatalf("steps %+v (want before + step + after)", res.Steps)
	}
	if res.Steps[0].Name != "Before boot db" || res.Steps[2].Name != "After teardown" {
		t.Fatalf("hook step names: %+v", res.Steps)
	}
	if a := res.Steps[0].Attachments; len(a) != 1 || a[0].Name != "boot log" {
		t.Fatalf("hook embedding: %+v", a)
	}
}

func TestFailedBeforeHookFailsTheCase(t *testing.T) {
	doc := `[
  {"uri": "f.feature", "keyword": "Feature", "name": "F", "elements": [
    {"id": "f;s", "keyword": "Scenario", "name": "S", "type": "scenario",
     "before": [{"keyword": "Before", "name": "boot", "result": {"status": "failed", "error_message": "boom"}}],
     "steps": [{"keyword": "Then ", "name": "pass", "result": {"status": "passed"}}]}
  ]}
]`
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "f.json"), []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	scratch := t.TempDir()
	if _, err := convert(convertParams{Format: formatID, Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	res := readResults(t, scratch)[0]
	if res.Status != "failed" || res.StatusDet == nil || res.StatusDet.Trace != "boom" {
		t.Fatalf("hook failure must drive the case: %+v", res)
	}
}

// --- plugin laws ------------------------------------------------------------------

func TestDeterministicUUIDs(t *testing.T) {
	s1 := t.TempDir()
	s2 := t.TempDir()
	for _, s := range []string{s1, s2} {
		if _, err := convert(convertParams{Format: formatID, Path: filepath.Join("testdata", "oracle", "reference", "names"), ScratchDir: s}, func() bool { return false }, func(int, int) {}); err != nil {
			t.Fatal(err)
		}
	}
	r1, r2 := readResults(t, s1), readResults(t, s2)
	if len(r1) == 0 || len(r1) != len(r2) {
		t.Fatalf("result counts %d vs %d", len(r1), len(r2))
	}
	for i := range r1 {
		if r1[i].UUID != r2[i].UUID || r1[i].HistoryID != r2[i].HistoryID {
			t.Fatalf("uuids not deterministic: %v vs %v", r1[i].UUID, r2[i].UUID)
		}
	}
}

func TestDetect(t *testing.T) {
	ok, err := detect(detectParams{Format: formatID, Path: filepath.Join("testdata", "oracle", "reference", "names", "wellDefined.json")})
	if err != nil || ok["detected"] != true {
		t.Fatalf("cucumber file: %v %v", ok, err)
	}
	// A JSON OBJECT (allure2 result shape) and non-cucumber arrays are
	// NOT claimed — the feature-shaped probe is decisive.
	plain := t.TempDir()
	_ = os.WriteFile(filepath.Join(plain, "result.json"), []byte(`{"uuid":"x","name":"n","status":"passed"}`), 0o600)
	_ = os.WriteFile(filepath.Join(plain, "arr.json"), []byte(`[{"a":1}]`), 0o600)
	v, err := detect(detectParams{Format: formatID, Path: plain})
	if err != nil || v["detected"] != false {
		t.Fatalf("non-cucumber dir must not be claimed: %v %v", v, err)
	}
	// Directory detection walks to the feature file.
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join("testdata", "oracle", "reference", "names", "wellDefined.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sub", "cucumber.json"), raw, 0o600); err != nil { //nolint:gosec // t.TempDir test path, taint via raw fixture
		t.Fatal(err)
	}
	v, err = detect(detectParams{Format: formatID, Path: dir})
	if err != nil || v["detected"] != true {
		t.Fatalf("cucumber dir: %v %v", v, err)
	}
	// Wrong format id is refused.
	if _, err := detect(detectParams{Format: "junit", Path: plain}); err == nil {
		t.Fatal("unknown format must error")
	}
}
