// shell_breakout_test.go — the run-5 MED regression (script breakout):
// the inline window.allureReportOptions boot script carries
// uploader-controlled values (executor.name / build.name / build.url /
// the report name itself ride testrun properties), so no interpolated
// value may ever close the <script> element. The offline export serves
// this shape WITHOUT a CSP nonce — the encoding itself is the barrier
// (json.Marshal's HTML escaping), and these tests pin it.
package reports_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// hostileOptions carries the audit's demonstrated payload in every
// string slot (plus a data: URL variant and a bare </script).
func hostileOptions() reports.ShellOptions {
	return reports.ShellOptions{
		ReportName:  `x</script><script>alert(1)</script>`,
		CacheKey:    `k</script><script>alert(2)</script>`,
		ReportUUID:  "run-1",
		Executor:    `x</script><script>alert(3)</script>`,
		ExecutorURL: `https://e/</script><script>alert(4)</script>`,
		// No nonce: the offline-export shape (the strictest context).
	}
}

func TestShellInlineOptionsNoScriptBreakout(t *testing.T) {
	t.Parallel()
	page := string(reports.ShellHTML(hostileOptions()))

	// The demonstrated breakout sequence must NOT appear inside the boot
	// script's values (the only literal "</script>" occurrences are the
	// shell's OWN closing tags — count them and require the hostile
	// payload forms absent entirely).
	if strings.Contains(page, "</script><script>alert(") {
		t.Fatalf("script breakout present in the shell: hostile values must be escaped, not verbatim")
	}
	// No raw angle-bracket payload of any hostile value survives in the
	// script context: every <,>,& in marshaled strings is written as the
	// \u escape the release's own stringifyForInlineScript writes (upper-case
	// hex — the CLI's bytes; Go's encoder would write \u003c).
	if !strings.Contains(page, `\u003C/script\u003E\u003Cscript\u003Ealert(3)\u003C/script\u003E`) {
		t.Fatalf("executor value must round-trip JSON-escaped (\\u003C form), got:\n%s", page)
	}
}

// TestShellOptionsParseBack: the escaping must not corrupt the VALUES —
// the vendored viewer JSON.parses the options object, so every hostile
// string must decode back to its original bytes.
func TestShellOptionsParseBack(t *testing.T) {
	t.Parallel()
	o := hostileOptions()
	page := string(reports.ShellHTML(o))
	start := strings.Index(page, "window.allureReportOptions = ")
	// The CLI's template closes the line with a bare newline (no semicolon).
	end := strings.Index(page[start:], "\n")
	blob := page[start+len("window.allureReportOptions = ") : start+end]
	var decoded struct {
		ReportName string `json:"reportName"`
		CacheKey   string `json:"cacheKey"`
		Executor   struct {
			Name     string `json:"name"`
			BuildURL string `json:"buildUrl"`
		} `json:"executor"`
	}
	if err := json.Unmarshal([]byte(blob), &decoded); err != nil {
		t.Fatalf("options must stay valid JSON: %v\n%s", err, blob)
	}
	if decoded.ReportName != o.ReportName || decoded.CacheKey != o.CacheKey ||
		decoded.Executor.Name != o.Executor || decoded.Executor.BuildURL != o.ExecutorURL {
		t.Fatalf("escaped values must decode back byte-identical:\n%+v", decoded)
	}
}

// TestShellBenignShapeUnchanged: for benign inputs the marshaled object
// keeps the CLI-parity shape (same keys, same executor branch) — the
// fix changes escaping, not the contract.
func TestShellBenignShapeUnchanged(t *testing.T) {
	t.Parallel()
	withExec := string(reports.ShellHTML(reports.ShellOptions{
		ReportName: "suite", CacheKey: "etag", ReportUUID: "run-1",
		Executor: "ci", ExecutorURL: "https://ci.example/1", BuildOrder: 7,
	}))
	for _, want := range []string{
		`"id":"awesome"`,
		`"reportName":"suite"`,
		`"cacheKey":"etag"`,
		`"executor":{"name":"ci","buildOrder":7,"buildName":"ci","buildUrl":"https://ci.example/1","reportName":"ci"}`,
		`"sections":["charts","timeline"]`,
	} {
		if !strings.Contains(withExec, want) {
			t.Errorf("benign options shape drifted, missing %s in:\n%s", want, withExec)
		}
	}
	// Empty executor stays the "{}" branch.
	none := string(reports.ShellHTML(reports.ShellOptions{ReportName: "s", ReportUUID: "r"}))
	if !strings.Contains(none, `"executor":{}`) {
		t.Errorf("empty executor must stay {}: %s", none)
	}
}
