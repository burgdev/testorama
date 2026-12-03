package main

// otr_test.go — the OTR conversion tests. Fixtures exercise both
// flavors (hierarchical + event-based), schema 0.2.0 namespaces, the
// JUnit extension node types, Java sources/throwables, infrastructure,
// timing/durations, and all three attachment kinds — pinned against
// the oracle mapping (allure3 PR #1117).

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const hierarchicalDoc = `<?xml version="1.0" encoding="UTF-8"?>
<h:execution xmlns:h="https://schemas.opentest4j.org/reporting/hierarchy/0.2.0"
             xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0"
             xmlns:j="https://schemas.opentest4j.org/reporting/java/0.2.0"
             xmlns:junit="https://schemas.junit.org/open-test-reporting">
  <c:infrastructure>
    <c:hostName>ci-runner-7</c:hostName>
    <c:userName>ci</c:userName>
    <c:operatingSystem>Linux 6.1</c:operatingSystem>
    <c:cpuCores>8</c:cpuCores>
    <j:javaVersion>21.0.5</j:javaVersion>
  </c:infrastructure>
  <h:root name="engine" start="2026-11-01T09:00:00Z" duration="PT2M">
    <h:child name="Api tests" start="2026-11-01T09:00:01Z" duration="PT1M30S">
      <c:metadata>
        <junit:type>CONTAINER</junit:type>
        <c:tags><c:tag>api</c:tag></c:tags>
      </c:metadata>
      <h:child name="fetches user" start="2026-11-01T09:00:02Z" duration="PT2.5S">
        <c:metadata><junit:type>TEST</junit:type></c:metadata>
        <c:sources>
          <j:classSource className="api.UserApiTest">
            <j:filePosition line="42"/>
          </j:classSource>
          <j:methodSource className="api.UserApiTest" methodName="fetchesUser" methodParameterTypes=""/>
        </c:sources>
        <c:attachments>
          <c:output source="response-body">{"id": 1}</c:output>
        </c:attachments>
        <c:result status="SUCCESSFUL"/>
      </h:child>
      <h:child name="rejects bad token" start="2026-11-01T09:00:05Z" duration="PT0.4S">
        <c:metadata><junit:type>TEST</junit:type></c:metadata>
        <c:result status="FAILED">
          <c:reason>401 expected</c:reason>
          <j:throwable type="AssertionError">AssertionError: expected 401
  at api.UserApiTest.rejectsBadToken(UserApiTest.java:77)</j:throwable>
        </c:result>
      </h:child>
    </h:child>
    <h:child name="Setup container" start="2026-11-01T09:00:00Z" duration="PT1S">
      <c:metadata><junit:type>CONTAINER</junit:type></c:metadata>
      <c:result status="ERRORED">
        <c:reason>database unreachable</c:reason>
      </c:result>
      <h:child name="migrated schema" start="2026-11-01T09:00:00Z" duration="PT0.8S">
        <c:metadata><junit:type>CONTAINER_AND_TEST</junit:type></c:metadata>
        <c:result status="SUCCESSFUL"/>
      </h:child>
    </h:child>
  </h:root>
</h:execution>`

const eventBasedDoc = `<?xml version="1.0" encoding="UTF-8"?>
<e:events xmlns:e="https://schemas.opentest4j.org/reporting/events/0.2.0"
          xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <e:started id="root" name="engine" time="2026-11-02T10:00:00Z"/>
  <e:started id="s1" name="suite one" parentId="root" time="2026-11-02T10:00:01Z">
    <c:metadata><c:tags><c:tag>smoke</c:tag></c:tags></c:metadata>
  </e:started>
  <e:started id="t1" name="passes" parentId="s1" time="2026-11-02T10:00:02Z"/>
  <e:reported id="t1" time="2026-11-02T10:00:02.100Z">
    <c:attachments>
      <c:data time="2026-11-02T10:00:02.100Z">
        <c:entry key="env">staging</c:entry>
        <c:entry key="shard">3</c:entry>
      </c:data>
    </c:attachments>
  </e:reported>
  <e:finished id="t1" time="2026-11-02T10:00:03Z">
    <c:result status="SUCCESSFUL"/>
  </e:finished>
  <e:started id="t2" name="skipped one" parentId="s1" time="2026-11-02T10:00:04Z"/>
  <e:finished id="t2" time="2026-11-02T10:00:04Z">
    <c:result status="SKIPPED"><c:reason>flaky guard</c:reason></c:result>
  </e:finished>
  <e:started id="t3" name="aborted" parentId="s1" time="2026-11-02T10:00:05Z"/>
  <e:finished id="t3" time="2026-11-02T10:00:06Z">
    <c:result status="ABORTED"/>
  </e:finished>
  <e:finished id="s1" time="2026-11-02T10:00:07Z"/>
  <e:finished id="root" time="2026-11-02T10:00:07Z"/>
</e:events>`

const olderNamespaceDoc = `<?xml version="1.0"?>
<e:events xmlns:e="https://schemas.opentest4j.org/reporting/events/0.1.0">
  <e:started id="x" name="old" time="2026-01-01T00:00:00Z"/>
</e:events>`

func writeDoc(t *testing.T, name, body string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func loadResults(t *testing.T, scratch string) []map[string]any {
	t.Helper()
	ents, err := os.ReadDir(scratch)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), "-result.json") {
			continue
		}
		raw, _ := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with a DirEntry name ReadDir listed from that same scratch, a base name without a separator (fix-lint-gosec, R-LG-4)
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		out = append(out, m)
	}
	return out
}

func labelValue(r map[string]any, name string) (string, bool) {
	labels, _ := r["labels"].([]any)
	for _, l := range labels {
		m, _ := l.(map[string]any)
		if m["name"] == name {
			return m["value"].(string), true
		}
	}
	return "", false
}

func TestParseTreeNamespaces(t *testing.T) {
	root, err := parseXMLTree([]byte(hierarchicalDoc))
	if err != nil {
		t.Fatal(err)
	}
	if root.Name != "execution" || root.Namespace != nsHierarchy {
		t.Fatalf("root wrong: %s %s", root.Name, root.Namespace)
	}
}

func TestDurationMillis(t *testing.T) {
	anchor := parseISOTime("2026-11-01T09:00:00Z")
	cases := []struct {
		in   string
		want int64
	}{
		{"PT2.5S", 2500},
		{"PT1M30S", 90000},
		{"PT2M", 120000},
		{"P1D", 86400000},
	}
	for _, tc := range cases {
		got, ok := durationMillis(tc.in, anchor)
		if !ok || got != tc.want {
			t.Errorf("durationMillis(%q) = %d,%v want %d", tc.in, got, ok, tc.want)
		}
	}
	// Calendar durations walk a calendar against the node's start —
	// without an anchor they are REFUSED (the oracle's law; an epoch
	// walk would invent a year of milliseconds).
	if _, ok := durationMillis("P1Y", 0); ok {
		t.Error("calendar duration without a start anchor must be invalid")
	}
	if _, ok := durationMillis("P2M", 0); ok {
		t.Error("calendar duration without a start anchor must be invalid")
	}
	// With an anchor, one calendar month lands on the same day next
	// month (Nov 1 → Dec 1 = 30 days).
	if got, ok := durationMillis("P1M", parseISOTime("2026-11-01T00:00:00Z")); !ok || got != 30*86400000 {
		t.Errorf("P1M from Nov 1 = %d,%v want %d", got, ok, 30*86400000)
	}
	if _, ok := durationMillis("", anchor); ok {
		t.Error("empty duration must be invalid")
	}
	if _, ok := durationMillis("PT", anchor); ok {
		t.Error("T with no components must be invalid")
	}
}

func TestHierarchicalConvert(t *testing.T) {
	path := writeDoc(t, "report.otrxml", hierarchicalDoc)
	scratch := t.TempDir()
	out, err := convertOTR(path, scratch, func() bool { return false }, func(int, int) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	// TEST nodes: fetches user, rejects bad token; CONTAINER_AND_TEST:
	// migrated schema. The failed CONTAINER (Setup container) is a
	// warning, not a result.
	if out.Results != 3 {
		t.Fatalf("want 3 results, got %d (%+v)", out.Results, out)
	}
	if len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], "database unreachable") {
		t.Fatalf("container failure must warn: %v", out.Warnings)
	}
	results := loadResults(t, scratch)
	byName := map[string]map[string]any{}
	for _, r := range results {
		byName[r["name"].(string)] = r
	}
	fetch := byName["fetches user"]
	if fetch["status"] != "passed" {
		t.Errorf("status wrong: %v", fetch["status"])
	}
	// Suite labels: ancestors are engine, Api tests → parentSuite/suite.
	if v, ok := labelValue(fetch, "parentSuite"); !ok || v != "engine" {
		t.Errorf("parentSuite wrong: %v %v", v, ok)
	}
	if v, ok := labelValue(fetch, "suite"); !ok || v != "Api tests" {
		t.Errorf("suite wrong: %v %v", v, ok)
	}
	// Tags from the CONTAINER ancestor.
	if v, ok := labelValue(fetch, "tag"); !ok || v != "api" {
		t.Errorf("tag label wrong: %v %v", v, ok)
	}
	// Infrastructure labels.
	if v, ok := labelValue(fetch, "host"); !ok || v != "ci-runner-7" {
		t.Errorf("host label wrong: %v %v", v, ok)
	}
	if v, ok := labelValue(fetch, "javaVersion"); !ok || v != "21.0.5" {
		t.Errorf("javaVersion label wrong: %v %v", v, ok)
	}
	// Java source identity + labels + position.
	if v, ok := labelValue(fetch, "testClass"); !ok || v != "api.UserApiTest" {
		t.Errorf("testClass wrong: %v %v", v, ok)
	}
	if v, ok := labelValue(fetch, "testMethod"); !ok || v != "fetchesUser" {
		t.Errorf("testMethod wrong: %v %v", v, ok)
	}
	if v, ok := labelValue(fetch, "package"); !ok || v != "api" {
		t.Errorf("package wrong: %v %v", v, ok)
	}
	// fullName: JSON array of [sourceIdentity, engine, Api tests, name].
	fn := fetch["fullName"].(string)
	if !strings.HasPrefix(fn, "[") {
		t.Errorf("fullName must be the JSON-array form: %v", fn)
	}
	var parts []string
	if err := json.Unmarshal([]byte(fn), &parts); err != nil {
		t.Fatal(err)
	}
	if len(parts) != 4 || !strings.Contains(parts[0], "fetchesUser") {
		t.Errorf("fullName parts wrong: %v", parts)
	}
	// Timing: start + duration (2.5s).
	if fetch["start"].(float64) == 0 || fetch["stop"].(float64)-fetch["start"].(float64) != 2500 {
		t.Errorf("timing wrong: %v→%v", fetch["start"], fetch["stop"])
	}
	// Output attachment written.
	atts := fetch["attachments"].([]any)
	if len(atts) != 1 {
		t.Fatalf("attachments wrong: %v", atts)
	}
	src := atts[0].(map[string]any)["source"].(string)
	if _, err := os.Stat(filepath.Join(scratch, src)); err != nil {
		t.Fatalf("attachment file missing: %v", err)
	}
	// Failure details.
	bad := byName["rejects bad token"]
	if bad["status"] != "failed" {
		t.Errorf("failed status wrong: %v", bad["status"])
	}
	det := bad["statusDetails"].(map[string]any)
	if det["message"] != "401 expected" {
		t.Errorf("message must prefer reason: %v", det["message"])
	}
	if !strings.Contains(det["trace"].(string), "at api.UserApiTest") {
		t.Errorf("trace wrong: %v", det["trace"])
	}
	// CONTAINER_AND_TEST converted as a result.
	if _, ok := byName["migrated schema"]; !ok {
		t.Error("CONTAINER_AND_TEST node must become a result")
	}
}

func TestEventBasedConvert(t *testing.T) {
	path := writeDoc(t, "events.otrxml", eventBasedDoc)
	scratch := t.TempDir()
	out, err := convertOTR(path, scratch, func() bool { return false }, func(int, int) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if out.Results != 3 {
		t.Fatalf("want 3 results (passes, skipped one, aborted), got %d", out.Results)
	}
	results := loadResults(t, scratch)
	byName := map[string]map[string]any{}
	for _, r := range results {
		byName[r["name"].(string)] = r
	}
	// Untyped leaf nodes are results; untyped interior nodes group.
	if byName["passes"]["status"] != "passed" {
		t.Errorf("passes wrong: %v", byName["passes"]["status"])
	}
	if byName["skipped one"]["status"] != "skipped" {
		t.Errorf("skipped wrong: %v", byName["skipped one"]["status"])
	}
	if byName["aborted"]["status"] != "skipped" {
		t.Errorf("ABORTED must map to skipped: %v", byName["aborted"]["status"])
	}
	// Data attachment: the oracle's shape — a JSON ARRAY of {key,value}
	// entry objects (document order, duplicate keys legal).
	atts := byName["passes"]["attachments"].([]any)
	if len(atts) != 1 {
		t.Fatalf("attachments wrong: %v", atts)
	}
	src := atts[0].(map[string]any)["source"].(string)
	raw, _ := os.ReadFile(filepath.Join(scratch, src)) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with the attachment source the plugin under test wrote into it (its own generated name) (fix-lint-gosec, R-LG-4)
	var entries []struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("data attachment not the oracle array shape: %s %v", raw, err)
	}
	vals := map[string]string{}
	for _, e := range entries {
		vals[e.Key] = e.Value
	}
	if len(entries) != 2 || vals["env"] != "staging" || vals["shard"] != "3" {
		t.Fatalf("data attachment entries wrong: %s", raw)
	}
	// Timing from started/finished: 10:00:02 → 10:00:03 = 1000ms.
	p := byName["passes"]
	if p["stop"].(float64)-p["start"].(float64) != 1000 {
		t.Errorf("event timing wrong: %v→%v", p["start"], p["stop"])
	}
}

// TestStartlessNodeDurationNoInventedStop pins the oracle's timing
// law: a node with a duration but NO start keeps stop undefined (0) —
// never an invented 1970-epoch stop. A calendar duration on a
// startless node is refused outright (see TestDurationMillis).
func TestStartlessNodeDurationNoInventedStop(t *testing.T) {
	doc := `<?xml version="1.0"?>
<h:execution xmlns:h="https://schemas.opentest4j.org/reporting/hierarchy/0.2.0" xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <h:root name="engine">
    <h:child name="anchored" start="2026-11-05T10:00:00Z" duration="PT1S">
      <c:result status="SUCCESSFUL"/>
    </h:child>
    <h:child name="startless" duration="PT2S">
      <c:result status="SUCCESSFUL"/>
    </h:child>
  </h:root>
</h:execution>`
	path := writeDoc(t, "report.otrxml", doc)
	scratch := t.TempDir()
	if _, err := convertOTR(path, scratch, func() bool { return false }, func(int, int) {}, func() {}); err != nil {
		t.Fatal(err)
	}
	results := loadResults(t, scratch)
	byName := map[string]map[string]any{}
	for _, r := range results {
		byName[r["name"].(string)] = r
	}
	if _, ok := byName["anchored"]["stop"]; !ok {
		t.Fatalf("anchored node must carry stop: %v", byName["anchored"])
	}
	if _, ok := byName["startless"]["stop"]; ok {
		t.Fatalf("startless node must not invent a 1970-epoch stop: %v", byName["startless"])
	}
}

// TestOutputAttachmentWithoutSourceSkipped pins the oracle's
// tolerance law: an <output> attachment with no source attribute has
// no name — it is skipped, never attached with an empty name.
func TestOutputAttachmentWithoutSourceSkipped(t *testing.T) {
	doc := `<?xml version="1.0"?>
<e:events xmlns:e="https://schemas.opentest4j.org/reporting/events/0.2.0" xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <e:started id="t" name="outputs" time="2026-11-03T00:00:00Z"/>
  <e:reported id="t" time="2026-11-03T00:00:00Z">
    <c:attachments>
      <c:output source="named">some output</c:output>
      <c:output>anonymous output</c:output>
    </c:attachments>
  </e:reported>
  <e:finished id="t" time="2026-11-03T00:00:01Z"><c:result status="SUCCESSFUL"/></e:finished>
</e:events>`
	path := writeDoc(t, "events.otrxml", doc)
	scratch := t.TempDir()
	if _, err := convertOTR(path, scratch, func() bool { return false }, func(int, int) {}, func() {}); err != nil {
		t.Fatal(err)
	}
	results := loadResults(t, scratch)
	if len(results) != 1 {
		t.Fatalf("want 1 result, got %d", len(results))
	}
	atts, ok := results[0]["attachments"].([]any)
	if !ok || len(atts) != 1 {
		t.Fatalf("only the sourced output attaches: %v", results[0]["attachments"])
	}
	if got := atts[0].(map[string]any)["name"]; got != "named" {
		t.Fatalf("attachment name wrong: %v", got)
	}
}

func TestFileAttachmentConfinement(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "payload.txt"), []byte("attached"), 0o600); err != nil {
		t.Fatal(err)
	}
	doc := `<?xml version="1.0"?>
<e:events xmlns:e="https://schemas.opentest4j.org/reporting/events/0.2.0" xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <e:started id="t" name="with file" time="2026-11-03T00:00:00Z"/>
  <e:reported id="t" time="2026-11-03T00:00:00Z">
    <c:attachments>
      <c:file path="payload.txt" mediaType="text/plain"/>
      <c:file path="../escape.txt" mediaType="text/plain"/>
      <c:file path="missing.txt" mediaType="text/plain"/>
    </c:attachments>
  </e:reported>
  <e:finished id="t" time="2026-11-03T00:00:01Z"><c:result status="SUCCESSFUL"/></e:finished>
</e:events>`
	path := filepath.Join(dir, "report.otrxml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := convertOTR(path, t.TempDir(), func() bool { return false }, func(int, int) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	if out.Results != 1 {
		t.Fatalf("results: %d", out.Results)
	}
	// The escaping and missing files warn; the good one attaches.
	if len(out.Warnings) != 2 {
		t.Fatalf("warnings: %v", out.Warnings)
	}
}

func TestDetectNamespaceRecognition(t *testing.T) {
	hi := writeDoc(t, "a.otrxml", hierarchicalDoc)
	ev := writeDoc(t, "b.otrxml", eventBasedDoc)
	old := writeDoc(t, "c.otrxml", olderNamespaceDoc)
	for _, p := range []string{hi, ev} {
		v, err := detect(detectParams{Format: "otr", Path: p})
		if err != nil || v["detected"] != true {
			t.Errorf("detect(%s) failed: %+v %v", p, v, err)
		}
	}
	// Older schema namespaces are NOT supported.
	v, err := detect(detectParams{Format: "otr", Path: old})
	if err != nil || v["detected"] != false {
		t.Errorf("0.1.0 must not detect: %+v %v", v, err)
	}
	// Non-OTR XML.
	junitish := writeDoc(t, "d.xml", `<testsuites><testsuite/></testsuites>`)
	v, err = detect(detectParams{Format: "otr", Path: junitish})
	if err != nil || v["detected"] != false {
		t.Errorf("junit must not detect: %+v %v", v, err)
	}
}

func TestConvertRejectsNonOTR(t *testing.T) {
	path := writeDoc(t, "x.otrxml", `<testsuites/>`)
	_, err := convertOTR(path, t.TempDir(), func() bool { return false }, func(int, int) {}, func() {})
	if err == nil || !strings.Contains(err.Error(), "not an open-test-reporting document") {
		t.Fatalf("want refusal, got %v", err)
	}
}

func TestConvertCancelAborts(t *testing.T) {
	path := writeDoc(t, "r.otrxml", hierarchicalDoc)
	_, err := convertOTR(path, t.TempDir(), func() bool { return true }, func(int, int) {}, func() {})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("want cancel error, got %v", err)
	}
}

func TestEventCycleBroken(t *testing.T) {
	// A parent cycle (a→b→a) must not hang the linker; the closing
	// edge is cut, one node becomes the root and the other its child
	// (oracle semantics: the leaf still converts as a result).
	doc := `<?xml version="1.0"?>
<e:events xmlns:e="https://schemas.opentest4j.org/reporting/events/0.2.0" xmlns:c="https://schemas.opentest4j.org/reporting/core/0.2.0">
  <e:started id="a" name="A" parentId="b" time="2026-11-04T00:00:00Z"/>
  <e:started id="b" name="B" parentId="a" time="2026-11-04T00:00:00Z"/>
  <e:finished id="a" time="2026-11-04T00:00:01Z"><c:result status="SUCCESSFUL"/></e:finished>
  <e:finished id="b" time="2026-11-04T00:00:01Z"><c:result status="SUCCESSFUL"/></e:finished>
</e:events>`
	path := writeDoc(t, "cycle.otrxml", doc)
	out, err := convertOTR(path, t.TempDir(), func() bool { return false }, func(int, int) {}, func() {})
	if err != nil {
		t.Fatal(err)
	}
	// The leaf of the broken cycle converts (the interior node groups).
	if out.Results != 1 {
		t.Fatalf("cycle must break into one root tree yielding 1 result, got %d", out.Results)
	}
}
