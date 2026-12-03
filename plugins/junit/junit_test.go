package main

// junit_test.go — the migrated JUnit conversion tests (from
// internal/importfmt/junit_test.go) plus the plugin's own convert and
// wire-round-trip coverage. The conformance suite (plugins/conformance)
// drives the full protocol; these pin the FORMAT semantics.

import (
	"bufio"
	"context"
	"encoding/json"
	"time"

	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const sampleSuites = `<?xml version="1.0" encoding="UTF-8"?>
<testsuites name="suite-root" timestamp="2026-11-01T10:00:00Z">
  <testsuite name="checkout" timestamp="2026-11-01T10:00:01Z" time="0.35">
    <properties>
      <property name="browser" value="chromium"/>
    </properties>
    <testcase name="places order" classname="shop.Checkout" time="0.25"/>
    <testcase name="rejects empty cart" classname="shop.Checkout" time="0.10">
      <failure message="expected 400" type="AssertionError">stack line 1
stack line 2</failure>
    </testcase>
    <testcase name="skipped legacy" classname="shop.Checkout">
      <skipped message="not migrated"/>
    </testcase>
    <testcase name="flaky retry" classname="shop.Checkout" time="0.5">
      <flakyFailure message="first attempt failed" type="AssertionError"/>
    </testcase>
    <testcase name="system streams" classname="shop.Checkout" time="0.01">
      <system-out>hello stdout</system-out>
      <system-err>hello stderr</system-err>
    </testcase>
  </testsuite>
</testsuites>`

const sampleBareSuite = `<?xml version="1.0"?>
<testsuite name="surefire" tests="1" failures="0" errors="1" timestamp="2026-11-02T08:30:00">
  <testcase name="explodes" classname="app.Service" time="0.02">
    <error message="boom" type="NullPointerException">NPE at App.java:3</error>
  </testcase>
</testsuite>`

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestProbeJUnitFile(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"TEST-a.xml":   sampleSuites,
		"coverage.xml": `<?xml version="1.0"?><coverage line-rate="0.5"></coverage>`,
		"notes.txt":    "plain",
	})
	cases := map[string]bool{
		"TEST-a.xml":   true,
		"coverage.xml": false,
		"notes.txt":    false,
	}
	for name, want := range cases {
		got, err := probeJUnitFile(filepath.Join(dir, name), 64<<10)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != want {
			t.Errorf("probe(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestDetectDirAndFile(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"sub/TEST-x.xml": sampleBareSuite,
		"other.txt":      "x",
	})
	v, err := detect(detectParams{Format: "junit", Path: dir})
	if err != nil || !v["detected"].(bool) {
		t.Fatalf("dir detect failed: %+v %v", v, err)
	}
	v, err = detect(detectParams{Format: "junit", Path: filepath.Join(dir, "sub", "TEST-x.xml")})
	if err != nil || !v["detected"].(bool) {
		t.Fatalf("file detect failed: %+v %v", v, err)
	}
	v, err = detect(detectParams{Format: "junit", Path: filepath.Join(dir, "other.txt")})
	if err != nil || v["detected"].(bool) {
		t.Fatalf("txt must not detect: %+v %v", v, err)
	}
	if _, err := detect(detectParams{Format: "otr", Path: dir}); err == nil {
		t.Fatal("wrong format id must error")
	}
}

// readResults loads every *-result.json a convert wrote.
func readResults(t *testing.T, scratch string) []map[string]any {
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
		raw, err := os.ReadFile(filepath.Join(scratch, e.Name())) //nolint:gosec // G304: the test's own scratch (t.TempDir()) joined with a DirEntry name ReadDir listed from that same scratch, a base name without a separator (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: %v", e.Name(), err)
		}
		out = append(out, m)
	}
	return out
}

func TestConvertSuitesDialectMapping(t *testing.T) {
	src := writeTree(t, map[string]string{"TEST-a.xml": sampleSuites})
	scratch := t.TempDir()
	out, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {})
	if err != nil {
		t.Fatal(err)
	}
	if out.Results != 5 {
		t.Fatalf("want 5 results, got %d", out.Results)
	}
	results := readResults(t, scratch)
	byName := map[string]map[string]any{}
	for _, r := range results {
		byName[r["name"].(string)] = r
	}
	// Normative dialect mapping.
	if byName["places order"]["status"] != "passed" {
		t.Errorf("passed case wrong: %v", byName["places order"]["status"])
	}
	fail := byName["rejects empty cart"]
	if fail["status"] != "failed" {
		t.Errorf("failure case wrong: %v", fail["status"])
	}
	det := fail["statusDetails"].(map[string]any)
	if det["message"] != "expected 400" {
		t.Errorf("failure message wrong: %v", det["message"])
	}
	if !strings.Contains(det["trace"].(string), "stack line 1") {
		t.Errorf("failure trace wrong: %v", det["trace"])
	}
	if byName["skipped legacy"]["status"] != "skipped" {
		t.Errorf("skipped case wrong: %v", byName["skipped legacy"]["status"])
	}
	flaky := byName["flaky retry"]
	if flaky["status"] != "passed" {
		t.Errorf("flaky case status wrong: %v", flaky["status"])
	}
	// Flakiness rides a label (the allure2 result schema has no field).
	labels := flaky["labels"].([]any)
	foundFlaky := false
	for _, l := range labels {
		m := l.(map[string]any)
		if m["name"] == "flaky" && m["value"] == "true" {
			foundFlaky = true
		}
	}
	if !foundFlaky {
		t.Errorf("flaky label missing: %v", labels)
	}
	// Suite label + deterministic identity.
	first := byName["places order"]
	if first["fullName"] != "shop.Checkout.places order" {
		t.Errorf("fullName wrong: %v", first["fullName"])
	}
	if first["uuid"] == "" || first["historyId"] == "" {
		t.Errorf("deterministic identity missing: %v", first)
	}
	if first["start"].(float64) == 0 {
		t.Errorf("suite timestamp not anchored: %v", first["start"])
	}
	// Suite properties → environment.properties.
	env, err := os.ReadFile(filepath.Join(scratch, "environment.properties")) //nolint:gosec // G304: the test's own scratch (t.TempDir()) and a constant name the convert wrote (fix-lint-gosec, R-LG-4)
	if err != nil || !strings.Contains(string(env), "browser=chromium") {
		t.Fatalf("environment.properties wrong: %q %v", env, err)
	}
	// system-err became the trace of the streaming case.
	streamed := byName["system streams"]
	if !strings.Contains(streamed["statusDetails"].(map[string]any)["trace"].(string), "hello stderr") {
		t.Errorf("system-err not mapped to trace: %v", streamed)
	}
	// Checksums cover every file.
	if len(out.Checksums) != out.Files {
		t.Fatalf("checksums (%d) != files (%d)", len(out.Checksums), out.Files)
	}
}

func TestConvertBareSuiteAndSingleFile(t *testing.T) {
	// Directory flavor.
	src := writeTree(t, map[string]string{"surefire.xml": sampleBareSuite})
	out, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: t.TempDir()}, func() bool { return false }, func(int, int) {})
	if err != nil || out.Results != 1 {
		t.Fatalf("bare suite convert: %+v %v", out, err)
	}
	// Single-file flavor (the single-XML transport).
	single := filepath.Join(src, "surefire.xml")
	out, err = convert(convertParams{Format: "junit", Path: single, ScratchDir: t.TempDir()}, func() bool { return false }, func(int, int) {})
	if err != nil || out.Results != 1 {
		t.Fatalf("single-file convert: %+v %v", out, err)
	}
}

func TestConvertDeterministicIdentity(t *testing.T) {
	// The same tree converted twice yields IDENTICAL uuids (re-import
	// dedupe through the idempotent upserts).
	src := writeTree(t, map[string]string{"TEST-a.xml": sampleSuites})
	s1, s2 := t.TempDir(), t.TempDir()
	if _, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: s1}, func() bool { return false }, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	if _, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: s2}, func() bool { return false }, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	r1, r2 := readResults(t, s1), readResults(t, s2)
	if len(r1) != len(r2) {
		t.Fatal("result count drifted")
	}
	for i := range r1 {
		if r1[i]["uuid"] != r2[i]["uuid"] {
			t.Fatalf("uuid drifted between converts: %v vs %v", r1[i]["uuid"], r2[i]["uuid"])
		}
	}
}

// TestConvertNestedSuiteUUIDsUnique is the collision regression: two
// NESTED suites whose testcases share the same in-suite index must
// still get distinct uuids. The pre-fix code stamped the uuid with
// the in-suite idx while naming the FILE with a per-file counter —
// same uuid, two files, one silently "deduped" result at ingest.
func TestConvertNestedSuiteUUIDsUnique(t *testing.T) {
	xml := `<?xml version="1.0"?>
<testsuites name="root" timestamp="2026-11-05T09:00:00Z">
  <testsuite name="outer">
    <testcase name="first-in-outer" classname="o" time="0.1"/>
    <testsuite name="inner">
      <testcase name="first-in-inner" classname="i" time="0.1"/>
      <testcase name="second-in-inner" classname="i" time="0.1"/>
    </testsuite>
    <testcase name="second-in-outer" classname="o" time="0.1"/>
  </testsuite>
</testsuites>`
	src := writeTree(t, map[string]string{"TEST-nested.xml": xml})
	scratch := t.TempDir()
	if _, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: scratch}, func() bool { return false }, func(int, int) {}); err != nil {
		t.Fatal(err)
	}
	results := readResults(t, scratch)
	if len(results) != 4 {
		t.Fatalf("want 4 results, got %d", len(results))
	}
	seen := map[string]bool{}
	for _, r := range results {
		uuid, _ := r["uuid"].(string)
		if uuid == "" || seen[uuid] {
			t.Fatalf("uuid collision or missing: %q (seen %v)", uuid, seen)
		}
		seen[uuid] = true
		// The uuid must be the file's stem — the uuid↔file identity the
		// scratch contract promises (deterministic scratch names).
		if _, err := os.Stat(filepath.Join(scratch, uuid+"-result.json")); err != nil {
			t.Errorf("no file for uuid %s: %v", uuid, err)
		}
	}
}

func TestConvertNoJUnitReports(t *testing.T) {
	src := writeTree(t, map[string]string{"coverage.xml": `<coverage/>`})
	_, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: t.TempDir()}, func() bool { return false }, func(int, int) {})
	if err == nil || !strings.Contains(err.Error(), "no JUnit XML") {
		t.Fatalf("want no-results error, got %v", err)
	}
}

func TestConvertCancelAborts(t *testing.T) {
	src := writeTree(t, map[string]string{"TEST-a.xml": sampleSuites})
	called := false
	_, err := convert(convertParams{Format: "junit", Path: src, ScratchDir: t.TempDir()},
		func() bool { called = true; return true }, // cancelled immediately
		func(int, int) {})
	if err == nil || !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("want cancel error, got %v", err)
	}
	if !called {
		t.Fatal("cancel flag never consulted")
	}
}

// TestProtocolRoundTrip drives the plugin BINARY over raw stdio: the
// full handshake + describe + detect + convert exchange, exactly as a
// host performs it (the conformance suite generalizes this).
func TestProtocolRoundTrip(t *testing.T) {
	bin := buildSelf(t)
	src := writeTree(t, map[string]string{"TEST-a.xml": sampleSuites})

	cmd := exec.CommandContext(context.Background(), bin) //nolint:gosec // test harness spawning the repo's own freshly built plugin binary
	cmd.Env = []string{"TESTORAMA_PLUGIN_ID=testorama.junit"}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _, _ = cmd.Process.Wait() }()
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 256<<10), 64<<20)
	send := func(frame any) {
		raw, _ := json.Marshal(frame)
		_, _ = stdin.Write(append(raw, '\n'))
	}
	recv := func(id int64) map[string]any {
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var f struct {
				ID     int64           `json:"id"`
				Result json.RawMessage `json:"result"`
				Error  *struct {
					Message string `json:"message"`
				} `json:"error"`
				Method string `json:"method"`
			}
			if err := json.Unmarshal([]byte(line), &f); err != nil {
				t.Fatalf("unreadable frame: %v", err)
			}
			if f.Method != "" { // notification (progress/log)
				continue
			}
			if f.ID != id {
				continue
			}
			if f.Error != nil {
				t.Fatalf("id %d errored: %s", id, f.Error.Message)
			}
			var m map[string]any
			if err := json.Unmarshal(f.Result, &m); err != nil {
				t.Fatal(err)
			}
			return m
		}
		t.Fatal("stdout closed")
		return nil
	}

	// initialize (current-host shape).
	send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{
		"host": map[string]any{"name": "testorama", "version": "test"},
		"api":  "1.1.0", "apiRange": ">=1.0.0 <2.0.0",
		"capabilities": []any{"provider:results.format"},
	}})
	init := recv(1)
	if init["api"] != "1.1.0" {
		t.Fatalf("negotiated %v, want 1.1.0", init["api"])
	}
	send(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})

	send(map[string]any{"jsonrpc": "2.0", "id": 2, "method": "format.describe", "params": map[string]any{}})
	desc := recv(2)
	fmts := desc["formats"].([]any)
	if len(fmts) != 1 || fmts[0].(map[string]any)["id"] != "junit" {
		t.Fatalf("describe wrong: %v", desc)
	}

	send(map[string]any{"jsonrpc": "2.0", "id": 3, "method": "format.detect", "params": map[string]any{
		"format": "junit", "path": src, "maxReadBytes": 65536,
	}})
	det := recv(3)
	if det["detected"] != true {
		t.Fatalf("detect wrong: %v", det)
	}

	scratch := t.TempDir()
	send(map[string]any{"jsonrpc": "2.0", "id": 4, "method": "format.convert", "params": map[string]any{
		"format": "junit", "path": src, "scratchDir": scratch,
	}})
	conv := recv(4)
	if conv["results"].(float64) != 5 {
		t.Fatalf("convert wrong: %v", conv)
	}

	send(map[string]any{"jsonrpc": "2.0", "method": "shutdown", "params": map[string]any{}})
	_ = stdin.Close()
	// The plugin must exit 0 promptly on shutdown.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("shutdown exit: %v", err)
		}
	case <-timeoutAfterSeconds(10):
		t.Fatal("plugin did not exit on shutdown")
	}
}

func timeoutAfterSeconds(n int) <-chan struct{} {
	ch := make(chan struct{})
	go func() {
		<-timeAfter(time.Duration(n) * time.Second)
		close(ch)
	}()
	return ch
}

var timeAfter = time.After

func buildSelf(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	out := filepath.Join(dir, "junit")
	cmd := exec.Command("go", "build", "-o", out, ".") //nolint:gosec // G204: the suite's own go build of the plugin under test (cmd.Dir the package dir) into the test's temp dir (fix-lint-gosec, R-LG-6)
	cmd.Dir = mustwd()
	if raw, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, raw)
	}
	return out
}

func mustwd() string {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return wd
}
