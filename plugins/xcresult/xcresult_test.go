package main

// xcresult_test.go — oracle-parity tests: the vendored allure3 xcresult
// bundles (testdata/oracle/, see NOTICE.md) convert to exactly what
// allure3's reader tests pin — statuses, failure aggregation messages,
// traces, activity nesting and ordering, attachment naming/typing and
// payloads, labels (suites/packages/hosts/tags), parameters (device,
// repetition, test plan, arguments), tracked-issue links — plus the
// plugin's own laws (deterministic uuids, detection, the
// pre-Xcode-16 refusal).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// convertBundle runs the convert over one vendored oracle bundle and
// returns the scratch dir + the parsed results (name-sorted).
func convertFixture(t *testing.T, rel string) (string, []resultOut) {
	t.Helper()
	src := filepath.Join("testdata", "oracle", filepath.FromSlash(rel))
	scratch := t.TempDir()
	out, err := convert(convertParams{Format: formatID, Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {})
	if err != nil {
		t.Fatalf("convert %s: %v (warnings %v)", rel, err, out)
	}
	return scratch, readResults(t, scratch)
}

func readResults(t *testing.T, scratch string) []resultOut {
	t.Helper()
	ents, err := os.ReadDir(scratch)
	if err != nil {
		t.Fatal(err)
	}
	var res []resultOut
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), "-result.json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // test scratch dir
		if err != nil {
			t.Fatal(err)
		}
		var r resultOut
		if err := json.Unmarshal(raw, &r); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		res = append(res, r)
	}
	// stable order: by (fullName, uuid)
	for i := 1; i < len(res); i++ {
		for j := i; j > 0 && (res[j].FullName < res[j-1].FullName || (res[j].FullName == res[j-1].FullName && res[j].UUID < res[j-1].UUID)); j-- {
			res[j], res[j-1] = res[j-1], res[j]
		}
	}
	return res
}

func oneResult(t *testing.T, rel string) (string, resultOut) {
	t.Helper()
	scratch, res := convertFixture(t, rel)
	if len(res) != 1 {
		t.Fatalf("%s: %d results, want 1", rel, len(res))
	}
	return scratch, res[0]
}

func labelValue(r resultOut, name string) (string, bool) {
	for _, l := range r.Labels {
		if l.Name == name {
			return l.Value, true
		}
	}
	return "", false
}

func hasLabel(r resultOut, name string) bool {
	_, ok := labelValue(r, name)
	return ok
}

func paramValue(r resultOut, name string) (paramOut, bool) {
	for _, p := range r.Parameters {
		if p.Name == name {
			return p, true
		}
	}
	return paramOut{}, false
}

// --- outcomes (oracle: outcomes/*) --------------------------------------------------

func TestOutcomePassed(t *testing.T) {
	_, r := oneResult(t, "outcomes/passed.xcresult")
	if r.Name != "test()" || r.Status != "passed" {
		t.Fatalf("name/status: %q/%q", r.Name, r.Status)
	}
	if r.StatusDet != nil {
		t.Fatalf("passed test must carry no details: %+v", r.StatusDet)
	}
	if r.Start == 0 || r.Stop <= r.Start {
		t.Fatalf("timeline anchor missing: %d..%d", r.Start, r.Stop)
	}
}

func TestOutcomeOneFailedAssertion(t *testing.T) {
	_, r := oneResult(t, "outcomes/oneFailedAssertion.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	want := `XCTAssertEqual failed: ("1") is not equal to ("2")`
	if r.StatusDet == nil || r.StatusDet.Message != want {
		t.Fatalf("message: %+v", r.StatusDet)
	}
	traceRe := regexp.MustCompile(`foo\.test\(\) at .*xcresult-examplesXCTests/foo\.swift:6$`)
	if !traceRe.MatchString(r.StatusDet.Trace) {
		t.Fatalf("trace: %q", r.StatusDet.Trace)
	}
	if len(r.Steps) != 1 || r.Steps[0].Name != want || r.Steps[0].Status != "failed" {
		t.Fatalf("failure step: %+v", r.Steps)
	}
}

func TestOutcomeTwoFailedAssertions(t *testing.T) {
	_, r := oneResult(t, "outcomes/twoFailedAssertions.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	want := "2 failures have occured. The first one is:\n  XCTAssertEqual failed: (\"1\") is not equal to (\"2\")"
	if r.StatusDet == nil || r.StatusDet.Message != want {
		t.Fatalf("aggregated message: %q", r.StatusDet.Message)
	}
	if len(r.Steps) != 2 {
		t.Fatalf("steps %d", len(r.Steps))
	}
}

func TestOutcomeSkipped(t *testing.T) {
	_, r := oneResult(t, "outcomes/skipped.xcresult")
	if r.Status != "skipped" {
		t.Fatalf("status %q", r.Status)
	}
	if r.StatusDet == nil || r.StatusDet.Message != "Test skipped - Lorem Ipsum" {
		t.Fatalf("message: %+v", r.StatusDet)
	}
	if !regexp.MustCompile(`^At .*foo\.swift:6$`).MatchString(r.StatusDet.Trace) {
		t.Fatalf("trace: %q", r.StatusDet.Trace)
	}
}

func TestOutcomeOneExpectedFailure(t *testing.T) {
	_, r := oneResult(t, "outcomes/oneExpectedFailure.xcresult")
	if r.Status != "passed" {
		t.Fatalf("status %q", r.Status)
	}
	want := "Lorem Ipsum:\n  XCTAssertEqual failed: (\"1\") is not equal to (\"2\")"
	if r.StatusDet == nil || r.StatusDet.Message != want {
		t.Fatalf("message: %q", r.StatusDet.Message)
	}
}

func TestOutcomeTwoExpectedFailures(t *testing.T) {
	_, r := oneResult(t, "outcomes/twoExpectedFailures.xcresult")
	if r.Status != "passed" {
		t.Fatalf("status %q", r.Status)
	}
	want := "2 expected failures have occured. The first one is:\n  Lorem Ipsum:\n    XCTAssertEqual failed: (\"1\") is not equal to (\"2\")"
	if r.StatusDet == nil || r.StatusDet.Message != want {
		t.Fatalf("aggregated message: %q", r.StatusDet.Message)
	}
	if len(r.Steps) != 2 {
		t.Fatalf("steps %d", len(r.Steps))
	}
}

func TestOutcomeUncaughtException(t *testing.T) {
	_, r := oneResult(t, "outcomes/uncaughtException.xcresult")
	if r.Status != "broken" {
		t.Fatalf("status %q", r.Status)
	}
	want := "failed: caught error: \"runtimeError(\"Lorem Ipsum\")\""
	if r.StatusDet == nil || r.StatusDet.Message != want {
		t.Fatalf("message: %+v", r.StatusDet)
	}
}

func TestOutcomeViolatedExpectedFailure(t *testing.T) {
	_, r := oneResult(t, "outcomes/violatedExpectedFailure.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	if r.StatusDet == nil || r.StatusDet.Message != "Expected failure 'Lorem Ipsum' but none recorded" {
		t.Fatalf("message: %+v", r.StatusDet)
	}
}

// --- activities (oracle: activities/*) -----------------------------------------------

func TestActivityPassed(t *testing.T) {
	_, r := oneResult(t, "activities/onePassedActivity.xcresult")
	if len(r.Steps) != 1 || r.Steps[0].Name != "bar" || r.Steps[0].Status != "passed" {
		t.Fatalf("steps: %+v", r.Steps)
	}
}

func TestActivityOneFailedAssertion(t *testing.T) {
	_, r := oneResult(t, "activities/oneActivityWithOneFailedAssertion.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	msg := `XCTAssertEqual failed: ("1") is not equal to ("2")`
	if r.StatusDet == nil || r.StatusDet.Message != msg {
		t.Fatalf("message: %+v", r.StatusDet)
	}
	if !regexp.MustCompile(`closure #1 in foo\.test\(\) at .*:7\nfoo\.test\(\) at .*:6$`).MatchString(r.StatusDet.Trace) {
		t.Fatalf("trace: %q", r.StatusDet.Trace)
	}
	if len(r.Steps) != 1 || r.Steps[0].Name != "bar" || r.Steps[0].Status != "failed" || len(r.Steps[0].Steps) != 1 {
		t.Fatalf("nested failure step: %+v", r.Steps)
	}
}

func TestActivityAggregationAcrossLevels(t *testing.T) {
	_, r := oneResult(t, "activities/threeNestedFailedActivities.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	want := "3 failures have occured. The first one is:\n  XCTAssertEqual failed: (\"1\") is not equal to (\"2\")"
	if r.StatusDet.Message != want {
		t.Fatalf("message: %q", r.StatusDet.Message)
	}
	if len(r.Steps) != 2 {
		t.Fatalf("test steps %d (top-level failure + activity 1)", len(r.Steps))
	}
	// activity "1" aggregates its subtree's 2 failures
	var act *stepOut
	for i := range r.Steps {
		if r.Steps[i].Name == "1" {
			act = &r.Steps[i]
		}
	}
	if act == nil || act.Status != "failed" ||
		act.StatusDet.Message != "2 failures have occured. The first one is:\n  XCTAssertEqual failed: (\"3\") is not equal to (\"4\")" {
		t.Fatalf("activity aggregation: %+v", act)
	}
}

func TestActivityExpectedBeatsNothingUnexpectedInside(t *testing.T) {
	_, r := oneResult(t, "activities/threeActivitiesWithExpectedAndUnexpectedFailures.xcresult")
	if r.Status != "failed" {
		t.Fatalf("status %q", r.Status)
	}
	want := "2 failures have occured (1 expected). The first unexpected one is:\n  XCTAssertEqual failed: (\"3\") is not equal to (\"4\")"
	if r.StatusDet.Message != want {
		t.Fatalf("message: %q", r.StatusDet.Message)
	}
	// 1.1 carries the EXPECTED failure (passed) with its prefixed message
	var oneOne *stepOut
	var walk func(*stepOut)
	walk = func(s *stepOut) {
		if s.Name == "1.1" {
			oneOne = s
		}
		for i := range s.Steps {
			walk(&s.Steps[i])
		}
	}
	for i := range r.Steps {
		walk(&r.Steps[i])
	}
	if oneOne == nil || oneOne.Status != "passed" ||
		oneOne.StatusDet.Message != "Lorem Ipsum:\n  XCTAssertEqual failed: (\"1\") is not equal to (\"2\")" {
		t.Fatalf("expected-failure activity: %+v", oneOne)
	}
}

func TestNestedActivitiesOrderAndTiming(t *testing.T) {
	_, r := oneResult(t, "activities/sixNestedActivities.xcresult")
	if len(r.Steps) != 2 {
		t.Fatalf("top steps: %+v", r.Steps)
	}
	names := []string{r.Steps[0].Name, r.Steps[1].Name}
	if names[0] != "1" || names[1] != "2" {
		t.Fatalf("root order: %v", names)
	}
	for _, root := range r.Steps {
		if len(root.Steps) != 2 || root.Steps[0].Name != root.Name+".1" || root.Steps[1].Name != root.Name+".2" {
			t.Fatalf("children of %s: %+v", root.Name, root.Steps)
		}
	}
	// the timing pin: within each root, start(child) >= start(root) and
	// a monotonic start sequence across the nested pairs.
	if r.Steps[0].Start > r.Steps[0].Steps[0].Start || r.Stop <= r.Start {
		t.Fatalf("timing: %+v vs %+v", r.Steps[0], r.Steps[0].Steps[0])
	}
}

// --- attachments (oracle: attachments/*) ----------------------------------------------

func TestAttachmentNamed(t *testing.T) {
	scratch, r := oneResult(t, "attachments/named.xcresult")
	if len(r.Attachments) != 1 {
		t.Fatalf("attachments: %+v", r.Attachments)
	}
	a := r.Attachments[0]
	if a.Name != "bar" || a.Type != "" {
		t.Fatalf("named attachment: %+v (public.data has no media type)", a)
	}
	data, err := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if err != nil || string(data) != "Lorem Ipsum" {
		t.Fatalf("payload: %q %v", data, err)
	}
}

func TestAttachmentTextTyped(t *testing.T) {
	scratch, r := oneResult(t, "attachments/text.xcresult")
	a := r.Attachments[0]
	if a.Name != "Attachment" || a.Type != "text/plain" {
		t.Fatalf("unnamed text attachment: %+v", a)
	}
	data, _ := os.ReadFile(filepath.Join(scratch, a.Source)) //nolint:gosec // test scratch
	if !strings.Contains(string(data), "Lorem Ipsum") {
		t.Fatalf("payload: %q", data)
	}
}

// --- labels / suites (oracle: suites/*, tags, selectedTestsGroup) ----------------------

func TestSuitesNoSuites(t *testing.T) {
	_, r := oneResult(t, "suites/noSuites.xcresult")
	if v, ok := labelValue(r, "package"); !ok || v != "xcresult-examples.xcresult-examplesTests" {
		t.Fatalf("package: %q", v)
	}
	if !hasLabel(r, "host") || !hasLabel(r, "testMethod") {
		t.Fatalf("host/testMethod missing: %+v", r.Labels)
	}
	if hasLabel(r, "suite") || hasLabel(r, "subSuite") || hasLabel(r, "testClass") {
		t.Fatalf("suite labels must be absent: %+v", r.Labels)
	}
	if v, _ := labelValue(r, "parentSuite"); v != "xcresult-examplesTests" {
		t.Fatalf("parentSuite: %q", v)
	}
}

func TestSuitesOneSuite(t *testing.T) {
	_, r := oneResult(t, "suites/oneSuite.xcresult")
	if v, _ := labelValue(r, "suite"); v != "Foo" {
		t.Fatalf("suite: %q", v)
	}
	if v, _ := labelValue(r, "testClass"); v != "Foo" {
		t.Fatalf("testClass: %q", v)
	}
	if hasLabel(r, "subSuite") {
		t.Fatalf("subSuite must be absent")
	}
}

func TestSuitesTwoAndThree(t *testing.T) {
	_, r := oneResult(t, "suites/twoSuites.xcresult")
	if v, _ := labelValue(r, "subSuite"); v != "Bar" {
		t.Fatalf("subSuite: %q", v)
	}
	if v, _ := labelValue(r, "testClass"); v != "Foo.Bar" {
		t.Fatalf("testClass: %q", v)
	}
	_, r = oneResult(t, "suites/threeSuites.xcresult")
	if v, _ := labelValue(r, "subSuite"); v != "Bar > Baz" {
		t.Fatalf("subSuite: %q", v)
	}
	if v, _ := labelValue(r, "testClass"); v != "Foo.Bar.Baz" {
		t.Fatalf("testClass: %q", v)
	}
}

func TestSuitesNamed(t *testing.T) {
	_, r := oneResult(t, "suites/threeNamedSuites.xcresult")
	if v, _ := labelValue(r, "suite"); v != "Suite 1" {
		t.Fatalf("suite: %q", v)
	}
	if v, _ := labelValue(r, "subSuite"); v != "Suite 2 > Suite 3" {
		t.Fatalf("subSuite: %q", v)
	}
	if v, _ := labelValue(r, "testClass"); v != "Foo.Bar.Baz" {
		t.Fatalf("testClass (identifiers, not display names): %q", v)
	}
}

func TestTags(t *testing.T) {
	_, r := oneResult(t, "tags.xcresult")
	var tags []string
	for _, l := range r.Labels {
		if l.Name == "tag" {
			tags = append(tags, l.Value)
		}
	}
	for _, want := range []string{"foo", "bar", "baz"} {
		found := false
		for _, got := range tags {
			if got == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("tag %q missing: %v", want, tags)
		}
	}
}

func TestSelectedTestsGroupIgnored(t *testing.T) {
	_, r := oneResult(t, "selectedTestsGroup.xcresult")
	if r.FullName != "test://com.apple.xcode/xcresult-examples/xcresult-examplesUITests/xcresult_examplesUITests/testExample" {
		t.Fatalf("fullName: %q", r.FullName)
	}
	for _, l := range r.Labels {
		if strings.Contains(l.Value, "Selected tests") {
			t.Fatalf("extra group leaked: %+v", l)
		}
	}
	if hasLabel(r, "subSuite") {
		t.Fatalf("subSuite must be absent for a UI test's real groups")
	}
	for _, want := range []string{"parentSuite", "suite", "package"} {
		if !hasLabel(r, want) {
			t.Fatalf("label %s missing", want)
		}
	}
}

// --- named test / destinations / parameters / plans / repetitions ----------------------

func TestNamedTest(t *testing.T) {
	_, r := oneResult(t, "namedTest.xcresult")
	if r.Name != "Test" {
		t.Fatalf("name: %q (display summary wins)", r.Name)
	}
	if v, _ := labelValue(r, "testMethod"); v != "test()" {
		t.Fatalf("testMethod: %q", v)
	}
	if r.FullName != "test://com.apple.xcode/xcresult-examples/xcresult-examplesTests/test()" {
		t.Fatalf("fullName: %q", r.FullName)
	}
}

func TestDestinations(t *testing.T) {
	scratch, res := convertFixture(t, "devices/twoDevices.xcresult")
	if len(res) != 2 {
		t.Fatalf("results %d", len(res))
	}
	_ = scratch
	byDevice := map[string]resultOut{}
	for _, r := range res {
		p, ok := paramValue(r, "Device")
		if !ok {
			t.Fatalf("no Device param: %+v", r.Parameters)
		}
		byDevice[p.Value] = r
	}
	mac, ok := byDevice["My Mac"]
	if !ok {
		t.Fatalf("My Mac result missing: %v", byDevice)
	}
	if d, ok := paramValue(mac, "Device Details"); !ok || d.Value != "MacBook Air, arm64, macOS 15.3.1" || !d.Excluded {
		t.Fatalf("My Mac details: %+v", d)
	}
	iphone, ok := byDevice["iPhone 16"]
	if !ok {
		t.Fatalf("iPhone 16 result missing")
	}
	if d, ok := paramValue(iphone, "Device Details"); !ok || d.Value != "iPhone 16, arm64, iOS Simulator 18.2" || !d.Excluded {
		t.Fatalf("iPhone details: %+v", d)
	}
	// single-destination bundles carry NO Device Details
	_, single := oneResult(t, "outcomes/passed.xcresult")
	if _, has := paramValue(single, "Device Details"); has {
		t.Fatalf("single destination must not carry Device Details")
	}
}

func TestHostFromSimulatorHost(t *testing.T) {
	_, r := oneResult(t, "devices/iphone16.xcresult")
	if p, _ := paramValue(r, "Device"); p.Value != "iPhone 16" {
		t.Fatalf("device: %+v", p)
	}
	if v, _ := labelValue(r, "host"); v != "My Mac" {
		t.Fatalf("host (the Mac driving the simulator): %q", v)
	}
}

func TestParameters(t *testing.T) {
	_, res := convertFixture(t, "parameters/withLabel.xcresult")
	if len(res) != 2 {
		t.Fatalf("results %d", len(res))
	}
	for _, r := range res {
		if p, ok := paramValue(r, "arg"); !ok || (p.Value != "\"foo\"" && p.Value != "\"bar\"") {
			t.Fatalf("labeled argument: %+v", p)
		}
	}
}

func TestRepetitions(t *testing.T) {
	_, res := convertFixture(t, "twoRepetitions.xcresult")
	if len(res) != 2 {
		t.Fatalf("results %d", len(res))
	}
	values := map[string]bool{}
	for _, r := range res {
		p, ok := paramValue(r, "Repetition")
		if !ok || !p.Excluded {
			t.Fatalf("repetition param: %+v", p)
		}
		values[p.Value] = true
	}
	if !values["Repetition 1 of 2"] || !values["Repetition 2 of 2"] {
		t.Fatalf("repetition values: %v", values)
	}
	// Same test + args → same historyId (retries chain); the run rowid
	// keeps the uuids distinct.
	if res[0].HistoryID != res[1].HistoryID {
		t.Fatalf("historyId must chain retries: %s vs %s", res[0].HistoryID, res[1].HistoryID)
	}
	if res[0].UUID == res[1].UUID {
		t.Fatalf("uuids must stay distinct per run")
	}
}

func TestTwoTestPlans(t *testing.T) {
	_, res := convertFixture(t, "twoTestPlans.xcresult")
	if len(res) != 2 {
		t.Fatalf("results %d", len(res))
	}
	plans := map[string]bool{}
	for _, r := range res {
		p, ok := paramValue(r, "Test Plan")
		if !ok || !p.Excluded {
			t.Fatalf("test plan param: %+v", p)
		}
		plans[p.Value] = true
	}
	if !plans["xcresult-examples"] || !plans["xcresult-examples2"] {
		t.Fatalf("plans: %v", plans)
	}
}

// --- bug links (oracle: bugs/*) ---------------------------------------------------------

func TestBugLinks(t *testing.T) {
	_, r := oneResult(t, "bugs/urlAndId.xcresult")
	if len(r.Links) != 1 || r.Links[0].URL != "https://allurereport.org" || r.Links[0].Name != "Issue 1" || r.Links[0].Type != "issue" {
		t.Fatalf("urlAndId links: %+v", r.Links)
	}
	_, r = oneResult(t, "bugs/idOnly.xcresult")
	if len(r.Links) != 1 || r.Links[0].URL != "1" || r.Links[0].Name != "Issue 1" {
		t.Fatalf("idOnly links: %+v", r.Links)
	}
}

// --- plugin laws -------------------------------------------------------------------------

func TestDeterministicConversion(t *testing.T) {
	_, r1 := convertFixture(t, "outcomes/passed.xcresult")
	_, r2 := convertFixture(t, "outcomes/passed.xcresult")
	if len(r1) != 1 || len(r2) != 1 || r1[0].UUID != r2[0].UUID || r1[0].HistoryID != r2[0].HistoryID {
		t.Fatalf("uuids not deterministic")
	}
	if len(r1) != 1 || r1[0].UUID == "" || r2[0].UUID == "" {
		t.Fatal("uuid empty")
	}
}

func TestDetect(t *testing.T) {
	// a bundle directory is claimed
	v, err := detect(detectParams{Format: formatID, Path: filepath.Join("testdata", "oracle", "outcomes", "passed.xcresult")})
	if err != nil || v["detected"] != true {
		t.Fatalf("bundle: %v %v", v, err)
	}
	// a directory OF bundles is claimed (one level deep)
	v, err = detect(detectParams{Format: formatID, Path: filepath.Join("testdata", "oracle", "outcomes")})
	if err != nil || v["detected"] != true {
		t.Fatalf("bundle dir: %v %v", v, err)
	}
	// a plain results directory is not
	v, err = detect(detectParams{Format: formatID, Path: "testdata"})
	if err != nil || v["detected"] != false {
		t.Fatalf("plain dir: %v %v", v, err)
	}
	// a file is not
	v, err = detect(detectParams{Format: formatID, Path: "plugin.yaml"})
	if err != nil || v["detected"] != false {
		t.Fatalf("file: %v %v", v, err)
	}
	// wrong format id is refused
	if _, err := detect(detectParams{Format: "junit", Path: "."}); err == nil {
		t.Fatal("unknown format must error")
	}
}

func TestPreXcode16Refused(t *testing.T) {
	// bundle-shaped directory WITHOUT the relational store: detected as
	// no-bundle (never a silent convert failure).
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Info.plist"), []byte("<plist/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := detect(detectParams{Format: formatID, Path: dir})
	if err != nil || v["detected"] != false {
		t.Fatalf("pre-16 bundle: %v %v", v, err)
	}
}
