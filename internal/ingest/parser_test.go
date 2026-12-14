package ingest

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// TestParseAllure2Result checks the allure2 normalizer against the committed
// PoC-shaped fixture: statuses, malformed-label skipping, attachments,
// executor external_ref, and environment.properties hardening (spec 02).
func TestParseAllure2Result(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "00-login-passed-result.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	r, err := ParseAllure2Result("00-login-passed-result.json", data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if r.Status != model.StatusPassed {
		t.Errorf("status = %q, want passed", r.Status)
	}
	if r.TestCaseID != "tc-login-1" || r.HistoryID != "hist-login-1" {
		t.Errorf("ids: testCaseId=%q historyId=%q", r.TestCaseID, r.HistoryID)
	}
	// Hardening (PoC lesson): the value-less "story" label must be skipped.
	for _, l := range r.Labels {
		if l.Name == "story" {
			t.Errorf("malformed label survived normalization: %+v", l)
		}
	}
	if len(r.Labels) != 3 { // suite, severity, epic
		t.Errorf("labels = %+v, want 3 clean labels", r.Labels)
	}
	if len(r.Attachments) != 1 || r.Attachments[0].Source != "screenshot-1-attachment.png" {
		t.Errorf("attachments = %+v", r.Attachments)
	}
	if r.Normalizer != Allure2Normalizer {
		t.Errorf("normalizer = %q, want %q", r.Normalizer, Allure2Normalizer)
	}
	if r.StartMs == 0 || r.StopMs <= r.StartMs {
		t.Errorf("timing: start=%d stop=%d", r.StartMs, r.StopMs)
	}
	// Stable-key chain: ALLURE_ID/testCaseId wins (spec 01).
	key, kind := r.StableKey()
	if key != "tc:tc-login-1" || kind != model.KeyTestCaseID {
		t.Errorf("stable key = (%q, %s), want (tc:tc-login-1, %s)", key, kind, model.KeyTestCaseID)
	}
}

// TestParseAllure2UnknownStatusTolerated maps an alien status to unknown
// instead of failing (missing fields defaulted — PoC hardening).
func TestParseAllure2UnknownStatusTolerated(t *testing.T) {
	raw := []byte(`{"name":"weird","fullName":"weird test","status":"cancelled"}`)
	r, err := ParseAllure2Result("x-result.json", raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if r.Status != model.StatusUnknown {
		t.Errorf("status = %q, want unknown", r.Status)
	}
}

// TestParseExecutor checks the PoC-proven external_ref default
// (CI job + build order) and executor-derived testRun properties.
func TestParseExecutor(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "executor.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	_, ref, props := ParseExecutor(data)
	if want := "ci-tests#42"; ref != want {
		t.Errorf("external_ref = %q, want %q", ref, want)
	}
	seen := map[string]string{}
	for _, p := range props {
		seen[p.Key+"|"+p.Source] = p.Value
	}
	if seen["executor.name|executor"] != "github" {
		t.Errorf("executor props = %v", seen)
	}
	if seen["build.order|executor"] != "42" {
		t.Errorf("build.order missing: %v", seen)
	}
}

// TestParseExecutorRefNoDoubleOrder pins the '#667#667' doubling guard:
// when buildName (or its fallback name) already carries the build order
// — ending with '#'+buildOrder, or being the bare order — the ref must
// not re-append it. Shapes straight from the incident: the user's CI
// wrote '#667' into buildName with buildOrder 667.
func TestParseExecutorRefNoDoubleOrder(t *testing.T) {
	cases := []struct {
		name string
		json string
		want string
	}{
		{"buildName is #order", `{"buildName":"#667","buildOrder":667}`, "#667"},
		{"buildName is job #order", `{"buildName":"main #667","buildOrder":667}`, "main #667"},
		{"buildName equals the bare order", `{"buildName":"667","buildOrder":667}`, "667"},
		// A DIFFERENT trailing order still composes — the guard is exact,
		// not a blind suffix strip.
		{"trailing order differs", `{"buildName":"main #666","buildOrder":667}`, "main #666#667"},
		// The plain shape (composition) stays untouched.
		{"plain job name", `{"buildName":"ci-tests","buildOrder":42}`, "ci-tests#42"},
		// buildName absent → name fallback composes too.
		{"name fallback", `{"name":"jenkins-job","buildOrder":7}`, "jenkins-job#7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, ref, _ := ParseExecutor([]byte(tc.json))
			if ref != tc.want {
				t.Errorf("external_ref = %q, want %q", ref, tc.want)
			}
		})
	}
}

// TestParseEnvironmentProperties skips malformed lines (PoC lesson).
func TestParseEnvironmentProperties(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "environment.properties"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	props := ParseEnvironmentProperties(data)
	got := map[string]string{}
	for _, p := range props {
		got[p.Key] = p.Value
	}
	for k, want := range map[string]string{"branch": "main", "env": "staging", "platform": "linux", "device": "thinkpad-x1"} {
		if got[k] != want {
			t.Errorf("prop %s = %q, want %q", k, got[k], want)
		}
	}
	if len(props) != 4 {
		t.Errorf("props = %v, want exactly 4 (malformed line skipped)", props)
	}
}

// TestParseJUnitBasic pins the normative dialect mapping: failure→failed,
// error→broken, skipped→skipped, else passed; suite properties become testRun
// properties; the offset-less timestamp is UTC.
func TestParseJUnitBasic(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "junit", "junit-basic.xml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	out, err := ParseJUnit("junit-basic.xml", data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(out.Results) != 4 {
		t.Fatalf("results = %d, want 4", len(out.Results))
	}
	want := []model.Status{model.StatusPassed, model.StatusFailed, model.StatusBroken, model.StatusSkipped}
	for i, r := range out.Results {
		if r.Status != want[i] {
			t.Errorf("result %d (%s): status = %q, want %q", i, r.Name, r.Status, want[i])
		}
		if r.Normalizer != JUnitNormalizer {
			t.Errorf("normalizer = %q", r.Normalizer)
		}
	}
	if out.Results[1].Message == "" || out.Results[2].Message == "" {
		t.Errorf("failure/error messages not extracted: %+v", out.Results)
	}
	propMap := map[string]string{}
	for _, p := range out.TestRunProps {
		propMap[p.Key] = p.Value
	}
	if propMap["branch"] != "feature/login" || propMap["env"] != "staging" {
		t.Errorf("testRun props = %v", out.TestRunProps)
	}
	// Offset-less "2026-01-02T03:04:05" parsed as UTC.
	if out.StartedMs == 0 {
		t.Errorf("suite timestamp not parsed")
	}
	// JUnit never emits unknown and carries no CI metadata (spec 02).
	if out.ExternalRef != "" {
		t.Errorf("external_ref = %q, want empty", out.ExternalRef)
	}
	// Stable key falls back to hash(fullName).
	key, kind := out.Results[0].StableKey()
	if kind != model.KeyFullNameHash || key == "" {
		t.Errorf("stable key = (%q, %s), want full-name-hash", key, kind)
	}
}

// TestParseJUnitSurefireFlaky maps Surefire flakyFailure/rerunFailure to
// passed+flaky (spec 02 dialect table).
func TestParseJUnitSurefireFlaky(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "junit", "junit-surefire.xml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	out, err := ParseJUnit("junit-surefire.xml", data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(out.Results) != 2 {
		t.Fatalf("results = %d, want 2", len(out.Results))
	}
	r := out.Results[0] // the flakyFailure case
	if r.Status != model.StatusPassed || !r.FlakyHint {
		t.Errorf("flaky case: status=%q flakyHint=%v, want passed+flaky", r.Status, r.FlakyHint)
	}
	if out.Results[1].FlakyHint {
		t.Errorf("clean case flagged flaky")
	}
}

// TestParseJUnitNested walks nested suites and flattens the suite path.
func TestParseJUnitNested(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "junit", "junit-nested.xml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	out, err := ParseJUnit("junit-nested.xml", data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(out.Results) != 3 {
		t.Fatalf("results = %d, want 3", len(out.Results))
	}
	if out.Results[0].Labels[0].Value != "unit / auth" {
		t.Errorf("suite label = %q, want nested path", out.Results[0].Labels[0].Value)
	}
	if out.Results[0].FullName != "auth token.refreshes before expiry" {
		t.Errorf("fullName = %q", out.Results[0].FullName)
	}
	if out.TestRunProps[0].Key != "node" {
		t.Errorf("testRun props = %v", out.TestRunProps)
	}
}

// TestParseJUnitBareSuiteRoot: the maven-surefire flavor writes a bare
// <testsuite> root with no <testsuites> wrapper (genuine surefire 3.2.5
// output — see internal/importfmt/testdata/junit/PROVENANCE.md); the
// parser must decode it, and still reject non-JUnit roots (quarantine,
// not silent empty results).
func TestParseJUnitBareSuiteRoot(t *testing.T) {
	bare := `<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="demo.ShopTest" time="0.257" tests="2" failures="1" errors="0" skipped="0">
  <properties><property name="java.version" value="17"/></properties>
  <testcase name="addsItems" classname="demo.ShopTest" time="0.01"/>
  <testcase name="checkoutFails" classname="demo.ShopTest" time="0.02">
    <failure message="payment declined" type="java.lang.AssertionError">assertion text</failure>
  </testcase>
</testsuite>`
	out, err := ParseJUnit("TEST-demo.ShopTest.xml", []byte(bare))
	if err != nil {
		t.Fatalf("bare testsuite root must parse (surefire flavor): %v", err)
	}
	if len(out.Results) != 2 {
		t.Fatalf("results = %d, want 2", len(out.Results))
	}
	if out.Results[0].Status != model.StatusPassed || out.Results[1].Status != model.StatusFailed {
		t.Fatalf("statuses = %s/%s", out.Results[0].Status, out.Results[1].Status)
	}
	if out.TestRunProps[0].Key != "java.version" {
		t.Errorf("suite properties lost: %v", out.TestRunProps)
	}

	for _, root := range []string{"<coverage/>", "<html><body/></html>"} {
		if _, err := ParseJUnit("not-junit.xml", []byte(root)); err == nil {
			t.Fatalf("non-JUnit root %q must not parse", root)
		}
	}
}

// TestVerdictDerivation pins the coarse column order (spec 01 legacy
// order, stored on testruns.verdict) and the presented mapping
// (add-run-verdict-known-fails: fails + defect knowledge).
func TestVerdictDerivation(t *testing.T) {
	coarse := []struct {
		counts model.Counts
		want   model.Verdict
	}{
		{model.Counts{Failed: 1, Passed: 5}, model.VerdictFailed},
		{model.Counts{Broken: 1, Unknown: 2, Passed: 5}, model.VerdictBroken},
		{model.Counts{Unknown: 1, Passed: 5}, model.VerdictUnknown},
		{model.Counts{Passed: 5, Skipped: 2}, model.VerdictPassed},
		{model.Counts{Skipped: 2}, model.VerdictSkipped},
		{model.Counts{}, model.VerdictSkipped},
	}
	for _, c := range coarse {
		if got := c.counts.CoarseVerdict(); got != c.want {
			t.Errorf("coarseVerdict(%+v) = %q, want %q", c.counts, got, c.want)
		}
	}
	// The derivation (single source of truth): fails vs known fails.
	derive := []struct {
		fails, known int64
		want         model.Verdict
	}{
		{0, 0, model.VerdictPassed},   // empty run finished honestly = passed
		{0, 5, model.VerdictPassed},   // known can never exceed fails (clamped upstream)
		{3, 0, model.VerdictFailed},   // all unknown
		{3, 2, model.VerdictFailed},   // one unknown among known
		{3, 3, model.VerdictUnstable}, // every fail links an open defect
	}
	for _, c := range derive {
		if got := model.DeriveVerdict(c.fails, c.known); got != c.want {
			t.Errorf("deriveVerdict(fails=%d, known=%d) = %q, want %q", c.fails, c.known, got, c.want)
		}
	}
	// Presented mapping from stored (coarse, newFails, knownFails, total).
	// no-results (fix-honest-verdicts, audit C1): a finished run with
	// zero counters never presents passed.
	presented := []struct {
		coarse     string
		new, known int64
		total      int64
		want       string
	}{
		{"failed", 1, 1, 3, "failed"},   // at least one unknown fail
		{"failed", 0, 2, 2, "unstable"}, // all fails known
		{"broken", 0, 1, 1, "unstable"}, // broken counts as fail, known
		{"broken", 1, 0, 1, "failed"},   // broken, unknown
		{"failed", 0, 0, 0, "failed"},   // drift guard: fails, no counters
		{"passed", 0, 0, 3, "passed"},
		{"unknown", 0, 0, 2, "passed"},     // legacy: zero failing results
		{"skipped", 0, 0, 2, "passed"},     // legacy: skipped never counts
		{"skipped", 0, 0, 0, "no-results"}, // empty finished run (audit C1)
		{"unknown", 0, 0, 0, "no-results"}, // legacy empty row
		{"passed", 0, 0, 0, "no-results"},  // hand-written coarse passed, nothing uploaded
		{"failed", 1, 1, 0, "failed"},      // downgraded empty run stays failed
		{"", 0, 0, 0, ""},                  // live, nothing derived yet
		{"", 0, 0, 5, ""},                  // live with results: still no verdict
	}
	for _, c := range presented {
		if got := model.PresentedVerdict(c.coarse, c.new, c.known, c.total); got != c.want {
			t.Errorf("presentedVerdict(%q, new=%d, known=%d, total=%d) = %q, want %q", c.coarse, c.new, c.known, c.total, got, c.want)
		}
	}
}
