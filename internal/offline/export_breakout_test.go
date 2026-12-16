// export_breakout_test.go — the offline lane of the run-5 MED (script
// breakout): `testo report PATH --export DIR` writes index.html from
// uploader-controlled executor properties (build.name / build.url ride
// the ingested executor.json). The exported folder is hostable on any
// static server WITHOUT our CSP — the shell's own encoding must be the
// barrier, and the written index.html must be breakout-free byte-for-byte.
package offline

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportShellBreakoutFree(t *testing.T) {
	dir := t.TempDir()
	// One minimal result + the hostile executor context: the audit's
	// demonstrated payload in every slot the shell interpolates.
	res := `{"uuid":"11111111-1111-4111-8111-111111111111","name":"test_login","status":"failed",
		"statusDetails":{"message":"boom"},"stage":"finished","start":1,"stop":2}
	`
	if err := os.WriteFile(filepath.Join(dir, "11111111-1111-4111-8111-111111111111-result.json"), []byte(res), 0o600); err != nil {
		t.Fatal(err)
	}
	ex := `{
	  "name":   "x</script><script>alert(1)</script>",
	  "type":   "ci",
	  "buildName":  "y</script><script>alert(2)</script>",
	  "buildOrder": 9,
	  "reportName": "z</script><script>alert(3)</script>",
	  "reportUrl":  "javascript:alert(4)",
	  "buildUrl":   "https://e/</script><script>alert(5)</script>"
	}`
	if err := os.WriteFile(filepath.Join(dir, "executor.json"), []byte(ex), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "environment.properties"), []byte("A=1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	s, err := Boot(context.Background(), dir, BootOptions{NoSweep: true})
	if err != nil {
		t.Fatalf("boot: %v", err)
	}
	defer s.Close()
	dst := filepath.Join(t.TempDir(), "site")
	if err := s.Export(context.Background(), dst); err != nil {
		t.Fatalf("export: %v", err)
	}
	idx, err := os.ReadFile(filepath.Join(dst, "index.html")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with the constant index.html (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	page := string(idx)

	// THE assertion: the demonstrated breakout never reaches the written
	// file — no hostile value can close the inline boot script.
	if strings.Contains(page, "</script><script>alert(") {
		t.Fatalf("script breakout present in the exported index.html")
	}
	// The uploader values ride ESCAPED (the \u003C form — the release's own
	// stringifyForInlineScript, the shell mirror's escaping) — visible as
	// data to the viewer, inert as markup. build.name wins the executor
	// slot (firstNonEmpty in Export), so the buildName payload is the one
	// that must appear escaped.
	if !strings.Contains(page, `\u003C/script\u003E\u003Cscript\u003Ealert(2)\u003C/script\u003E`) {
		t.Fatalf("executor value must appear in its JSON-escaped form:\n%s", page)
	}
	// And the exported shell carries no nonce (the offline shape) — the
	// encoding is the only barrier, which is why it must hold.
	if strings.Contains(page, " nonce=") {
		t.Fatalf("offline shell must not carry nonce attributes (no CSP header serves it)")
	}
}
