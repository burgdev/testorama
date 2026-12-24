// export_test.go — the static awesome export's contract (openspec
// add-offline-report task 4c): the full synthesized file set lands on
// disk, and the bytes are the SAME bytes the report mount serves — the
// export IS the mount's data, allure-generate parity with our
// synthesizer as the single source.
package offline

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/reports"
)

// TestExportWritesStaticReport: boot → export → every golden data file,
// per-result documents, attachments, the shell + brand assets; a
// non-empty destination refuses (generate parity is a fresh dir).
func TestExportWritesStaticReport(t *testing.T) {
	s := bootFixture(t)
	dst := filepath.Join(t.TempDir(), "site")
	if err := s.Export(context.Background(), dst); err != nil {
		t.Fatalf("export: %v", err)
	}

	// the synthesized file set (the golden fetch contract's paths)
	for _, p := range dataFiles {
		if _, err := os.Stat(filepath.Join(dst, filepath.FromSlash(p))); err != nil {
			t.Errorf("export missing %s: %v", p, err)
		}
	}
	// the shell
	idx, err := os.ReadFile(filepath.Join(dst, "index.html")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with a constant file name of the report (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("index.html: %v", err)
	}
	if !strings.Contains(string(idx), "window.allureReportOptions") {
		t.Fatal("index.html lacks the shell's options boot script")
	}
	if strings.Contains(string(idx), "googletagmanager") {
		t.Fatal("the shell must not carry the CLI template's analytics tags")
	}
	// P1's export leg (openspec fix-awesome-trace-popup): the open guard
	// (window.open, document.open — hardened by fix-popup-guard-hardening)
	// rides into the export with the shell — a static folder
	// carries no response header, which is why a header could never be
	// the cure — before the bundle's <script src>, without a nonce (the
	// export is served without our CSP header).
	js, css := shellEntryPoints(t)
	assertExportOpenGuard(t, string(idx), js)
	// D7's export leg (openspec add-trace-blocked-notice, P19): the trace
	// notice rides into the export with the shell — its style element, its
	// closed dialog and its script, the script bare (a static folder carries
	// no CSP header), right after the guard's and before the bundle's.
	assertExportTraceNotice(t, string(idx))
	// D8's export leg (openspec fix-embedded-report-download-window, P24d):
	// the attachment fetch guard rides into the export with the shell — its
	// script, bare (no CSP header on a static folder), right after the
	// notice's and before the bundle's; the shell's seven script tags.
	assertExportAttachmentFetchGuard(t, string(idx))
	// the vendored shell's entrypoints resolve through the manifest: main.js
	// is required, main.css optional (the 3.34.1 manifest carries none — its
	// CSS is injected at run time), brand.css is ours.
	shellAssets := []string{js, "brand.css"}
	if css != "" {
		shellAssets = append(shellAssets, css)
	}
	for _, a := range shellAssets {
		if _, err := os.Stat(filepath.Join(dst, a)); err != nil {
			t.Errorf("export missing shell asset %s: %v", a, err)
		}
	}
	// the vendored tree's notice (openspec update-vendored-allure-report
	// task 7.4, the export's leg): the SAME file the binary serves beside
	// brand.css — generated from the licence inventory, never hand-written.
	notice, _, ok := reports.BrandFile(reports.VendoredNoticeName)
	if !ok {
		t.Fatalf("the vendored tree's notice %s is not among the embedded assets", reports.VendoredNoticeName)
	}
	written, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(reports.VendoredNoticeName))) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with a constant name of the report's embedded brand assets (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("the export does not write %s: %v", reports.VendoredNoticeName, err)
	}
	if !bytes.Equal(written, notice) {
		t.Errorf("the exported %s differs from the embedded one (%d vs %d bytes)", reports.VendoredNoticeName, len(written), len(notice))
	}
	if !strings.Contains(string(written), "elkjs 0.9.3") || !strings.Contains(string(written), "# Eclipse Public License - v 2.0") {
		t.Errorf("the exported notice lacks elkjs's entry or the Eclipse Public License text")
	}
	// per-result documents: one per ATTEMPT (the index ids)
	ids := exportResultIDs(t, dst)
	n := countFiles(t, filepath.Join(dst, "data", "test-results"))
	if n != len(ids) {
		t.Fatalf("test-results files = %d, index ids = %d", n, len(ids))
	}
	// attachments (the fixture's png lands under data/attachments)
	atts := countFiles(t, filepath.Join(dst, "data", "attachments"))
	if atts < 1 {
		t.Fatal("no attachment blobs exported")
	}
	// summary.json is the CLI-parity root file and carries the counters
	sum, err := os.ReadFile(filepath.Join(dst, "summary.json")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with a constant file name of the report (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("summary.json: %v", err)
	}
	if !strings.Contains(string(sum), "\"total\"") {
		t.Fatalf("summary.json missing totals: %s", sum)
	}

	// re-export into the non-empty dir refuses (a polluted folder would
	// serve stale files next to the new report)
	if err := s.Export(context.Background(), dst); err == nil {
		t.Fatal("export into a non-empty dir must refuse")
	}
}

// assertExportOpenGuard is P1's export leg: the export's index.html
// carries the shell's open guard — the inline script whose body wraps
// window.open and document.open and names the refusals (an about:
// destination, the host after normalization) — exactly once, without
// a nonce attribute, BEFORE the bundle's <script src> (the design's §5:
// document order is execution order), its body carrying the hardening's
// law strings (fix-popup-guard-hardening). Mutants M1 (the guard removed)
// and M5 (the guard placed after the bundle) red here.
func assertExportOpenGuard(t *testing.T, page, js string) {
	t.Helper()
	re := regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)
	ms := re.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("index.html: script elements read = %d, <script tags = %d", len(ms), strings.Count(page, "<script"))
	}
	guard, bundle := -1, -1
	for i, m := range ms {
		attrs := strings.TrimSpace(page[m[2]:m[3]])
		body := page[m[4]:m[5]]
		if strings.Contains(body, "window.open") && strings.Contains(body, `"trace.playwright.dev"`) {
			if guard >= 0 {
				t.Fatalf("index.html: the window.open guard's script appears twice")
			}
			guard = i
			for _, law := range []string{
				`window.open`,                     // it wraps the browser's open
				`"about:"`,                        // a blank document, by protocol
				`parsed.hostname.toLowerCase()`,   // the host's case folded first (an opaque host keeps it)
				`host === "trace.playwright.dev"`, // …then its trailing dots stripped: the normalized compare
				`document.open`,                   // the same rule on document.open
				`args.length >= 3`,                // …with three or more arguments: the window-open form
			} {
				if !strings.Contains(body, law) {
					t.Errorf("index.html: the guard's body lacks %s", law)
				}
			}
			if strings.Contains(attrs, "nonce=") {
				t.Errorf("index.html: the export is served without our CSP header, yet the guard carries a nonce: <script %s>", attrs)
			}
		}
		if strings.Contains(attrs, `src="`+js+`"`) {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatal("index.html: the export carries no window.open guard")
	}
	if bundle < 0 {
		t.Fatalf("index.html: the vendored bundle %s is not referenced", js)
	}
	if guard > bundle {
		t.Errorf("index.html: the guard (script #%d) follows the bundle (script #%d)", guard, bundle)
	}
}

// assertExportTraceNotice is P19's export leg (openspec
// add-trace-blocked-notice): the export's index.html carries D7's three parts
// of ours, each exactly once — the style element (the rule .tor-trace-notice),
// the closed <dialog id="tor-trace-notice"> between the guard's script and the
// notice's own (the script runs at parse and finds it), and the script (the
// inline script whose body carries the marker tor-trace-notice) right after
// the guard's and before the bundle's <script src>, WITHOUT a nonce attribute
// (the export is served without our CSP header). Mutants M19 (a part dropped:
// REQUIRED PRESENT) and a late script red here; the nonce'd leg is the
// server's.
func assertExportTraceNotice(t *testing.T, page string) {
	t.Helper()
	styles := 0
	for _, m := range shellStyleRe.FindAllStringSubmatchIndex(page, -1) {
		if strings.Contains(page[m[4]:m[5]], ".tor-trace-notice {") {
			styles++
		}
	}
	if styles != 1 {
		t.Errorf("index.html: <style> elements carrying the trace notice's root rule = %d, want exactly one (D7's style element, REQUIRED PRESENT)", styles)
	}
	if head := strings.Index(page, "</head>"); strings.Index(page, ".tor-trace-notice {") > head {
		t.Error("index.html: the trace notice's style element is not in the head")
	}
	dialogs := shellDialogRe.FindAllStringSubmatchIndex(page, -1)
	if len(dialogs) != 1 {
		t.Fatalf("index.html: <dialog> elements = %d, want exactly one (the trace notice's, D7)", len(dialogs))
	}
	d := dialogs[0]
	if !strings.Contains(page[d[2]:d[3]], `id="tor-trace-notice" role="alertdialog"`) {
		t.Errorf("index.html: the <dialog> is not the trace notice's alertdialog: <dialog%s>", page[d[2]:d[3]])
	}
	re := regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)
	ms := re.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("index.html: script elements read = %d, <script tags = %d", len(ms), strings.Count(page, "<script"))
	}
	guard, notice, bundle := -1, -1, -1
	for i, m := range ms {
		body := page[m[4]:m[5]]
		if strings.Contains(body, "window.open") && strings.Contains(body, `"trace.playwright.dev"`) {
			guard = i
		}
		if strings.Contains(body, "tor-trace-notice") {
			if notice >= 0 {
				t.Fatal("index.html: the trace notice's script appears twice")
			}
			notice = i
		}
		if strings.Contains(page[m[2]:m[3]], "src=") {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatal("index.html: the export carries no window.open guard")
	}
	if notice < 0 {
		t.Fatal("index.html: the export carries no trace notice script (D7, REQUIRED PRESENT)")
	}
	if bundle < 0 {
		t.Fatal("index.html: the export carries no bundle <script src>")
	}
	if d[0] < ms[guard][1] || d[1] > ms[notice][0] {
		t.Error("index.html: the trace notice's dialog is not between the guard's script and its own")
	}
	if notice != guard+1 {
		t.Errorf("index.html: the trace notice's script (script #%d) is not right after the guard's (script #%d)", notice, guard)
	}
	if notice > bundle {
		t.Errorf("index.html: the trace notice's script (script #%d) follows the bundle (script #%d)", notice, bundle)
	}
	attrs := strings.TrimSpace(page[ms[notice][2]:ms[notice][3]])
	if strings.Contains(attrs, "nonce=") {
		t.Errorf("index.html: the export is served without our CSP header, yet the trace notice's script carries a nonce: <script %s>", attrs)
	}
	if strings.Count(page, " nonce=") != 0 {
		t.Errorf("index.html: the export carries %d nonce attributes, want none", strings.Count(page, " nonce="))
	}
}

// assertExportAttachmentFetchGuard is D8's export leg (openspec
// fix-embedded-report-download-window, P24d): the export's index.html
// carries the attachment fetch guard — the inline script whose body carries
// the marker tor-attachment-fetch-guard — exactly once, WITHOUT a nonce
// attribute, right after the trace notice's script and before the bundle's
// <script src>; the document carries seven script tags (six inline: options,
// base-href, the open guard, the trace notice, the attachment fetch guard,
// data-ready — and the vendored bundle). Mutants MF1 (the script dropped)
// and MF7 (it placed after the bundle) red here; the nonce'd leg is the
// server's.
func assertExportAttachmentFetchGuard(t *testing.T, page string) {
	t.Helper()
	re := regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)
	ms := re.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("index.html: script elements read = %d, <script tags = %d", len(ms), strings.Count(page, "<script"))
	}
	if len(ms) != 7 {
		t.Errorf("index.html: script tags = %d, want 7 (6 inline + the vendored bundle; the attachment fetch guard dropped reds here — MF1)", len(ms))
	}
	notice, fetchGuard, bundle := -1, -1, -1
	for i, m := range ms {
		body := page[m[4]:m[5]]
		if strings.Contains(body, "tor-trace-notice") {
			notice = i
		}
		if strings.Contains(body, "tor-attachment-fetch-guard") {
			if fetchGuard >= 0 {
				t.Fatal("index.html: the attachment fetch guard's script appears twice")
			}
			fetchGuard = i
		}
		if strings.Contains(page[m[2]:m[3]], "src=") {
			bundle = i
		}
	}
	if notice < 0 {
		t.Fatal("index.html: the export carries no trace notice script (D7)")
	}
	if fetchGuard < 0 {
		t.Fatal("index.html: the export carries no attachment fetch guard script (D8, REQUIRED PRESENT — MF1)")
	}
	if bundle < 0 {
		t.Fatal("index.html: the export carries no bundle <script src>")
	}
	if fetchGuard != notice+1 {
		t.Errorf("index.html: the attachment fetch guard's script (script #%d) is not right after the trace notice's (script #%d)", fetchGuard, notice)
	}
	if fetchGuard > bundle {
		t.Errorf("index.html: the attachment fetch guard's script (script #%d) follows the bundle (script #%d)", fetchGuard, bundle)
	}
	attrs := strings.TrimSpace(page[ms[fetchGuard][2]:ms[fetchGuard][3]])
	if strings.Contains(attrs, "nonce=") {
		t.Errorf("index.html: the export is served without our CSP header, yet the attachment fetch guard carries a nonce: <script %s>", attrs)
	}
}

// one <dialog> element of a shell document, as the pin reads it.
var shellDialogRe = regexp.MustCompile(`(?s)<dialog([^>]*)>(.*?)</dialog>`)

// one <style> element of a shell document, as the pin reads it.
var shellStyleRe = regexp.MustCompile(`(?s)<style([^>]*)>(.*?)</style>`)

// TestExportMatchesReportMount: the export's bytes are the report
// mount's bytes — one synthesizer, one truth (drift here means the
// static export silently diverged from the served viewer).
func TestExportMatchesReportMount(t *testing.T) {
	s := bootFixture(t)
	dst := filepath.Join(t.TempDir(), "site")
	if err := s.Export(context.Background(), dst); err != nil {
		t.Fatalf("export: %v", err)
	}
	ln, err := s.Listen(t.Context())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	// paths the mount serves relative to its awesome root
	mount := "/testruns/" + s.TestRun + "/report/awesome/"
	for _, p := range []string{
		"summary.json",
		"widgets/nav.json",
		"widgets/default/tree.json",
		"data/history-trend.json",
	} {
		resp, err := http.Get(ln.Base + mount + p)
		if err != nil {
			t.Fatalf("GET %s: %v", p, err)
		}
		served, rerr := io.ReadAll(resp.Body)
		_ = resp.Body.Close() // a read-side close of a test response: the body was read to its end; the close only releases the connection (fix-lint-gosec, R-LG-2)
		if rerr != nil || resp.StatusCode != 200 {
			t.Fatalf("GET %s: status %d err %v", p, resp.StatusCode, rerr)
		}
		written, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(p))) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with p, a name of the report's constant dataFiles list the test itself iterates (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("exported %s: %v", p, err)
		}
		if string(served) != string(written) {
			t.Errorf("%s: export bytes differ from the mount's synthesis", p)
		}
	}

	// one per-result document: same law, ids from the exported index
	ids := exportResultIDs(t, dst)
	if len(ids) == 0 {
		t.Fatal("no result ids in the exported index")
	}
	resp, err := http.Get(ln.Base + mount + "data/test-results/" + ids[0] + ".json")
	if err != nil {
		t.Fatalf("GET result doc: %v", err)
	}
	served, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close() // a read-side close of a test response: the body was read to its end; the close only releases the connection (fix-lint-gosec, R-LG-2)
	if resp.StatusCode != 200 {
		t.Fatalf("result doc status %d", resp.StatusCode)
	}
	written, err := os.ReadFile(filepath.Join(dst, "data", "test-results", ids[0]+".json")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with a result id the export itself wrote (read back from the test's own export) (fix-lint-gosec, R-LG-4)
	if err != nil || string(served) != string(written) {
		t.Errorf("result document %s: export differs from the mount", ids[0])
	}

	// one attachment: the export writes {hash}{ext}; the mount serves
	// the SAME bytes at both the bare hash and the extended name
	entries, _ := os.ReadDir(filepath.Join(dst, "data", "attachments"))
	if len(entries) == 0 {
		t.Fatal("no exported attachments")
	}
	name := entries[0].Name()
	hash := name
	if dot := strings.LastIndexByte(name, '.'); dot > 0 {
		hash = name[:dot]
	}
	written, err = os.ReadFile(filepath.Join(dst, "data", "attachments", name)) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with an attachment file name ReadDir listed from that export (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range []string{hash, name} {
		resp, err := http.Get(ln.Base + mount + "data/attachments/" + variant)
		if err != nil {
			t.Fatalf("GET attachment %s: %v", variant, err)
		}
		served, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close() // a read-side close of a test response: the body was read to its end; the close only releases the connection (fix-lint-gosec, R-LG-2)
		if resp.StatusCode == 200 && string(served) != string(written) {
			t.Errorf("attachment %s: export bytes differ from the mount", variant)
		}
	}
}

// --- helpers ----------------------------------------------------------------

// exportResultIDs reads the exported test-results index's ids.
func exportResultIDs(t *testing.T, dst string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dst, "test-results.json")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with the constant test-results.json (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("test-results.json: %v", err)
	}
	var doc struct {
		TestResults []struct {
			Uid  string `json:"uid"`
			Name string `json:"name"`
		} `json:"testResults"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode test-results.json: %v", err)
	}
	// the A2 index keys rows by uid/name pair; the FILE names are the
	// result ids the synthesizer addresses them by (nav.json carries
	// exactly those).
	nav, err := os.ReadFile(filepath.Join(dst, "widgets", "nav.json")) //nolint:gosec // G304: the test's own export destination (a t.TempDir()) joined with the constant widgets/nav.json (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("nav.json: %v", err)
	}
	var ids []string
	if err := json.Unmarshal(nav, &ids); err != nil {
		t.Fatalf("decode nav.json: %v", err)
	}
	return ids
}

func countFiles(t *testing.T, dir string) int {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return n
}

// shellEntryPoints resolves the vendored manifest's hashed entrypoints.
func shellEntryPoints(t *testing.T) (js, css string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "reports", "vendor", "awesome", "manifest.json"))
	if err != nil {
		t.Fatalf("vendored manifest: %v", err)
	}
	var m struct {
		MainJS  string `json:"main.js"`
		MainCSS string `json:"main.css"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	return m.MainJS, m.MainCSS
}

// TestParseI64GarbageIsZero pins parseI64's contract (R-LR-5, the
// explicit discard): "" and garbage answer 0, like the mount's own parse
// (routes_reports.go), so the Sscanf error carries nothing on this path.
func TestParseI64GarbageIsZero(t *testing.T) {
	for in, want := range map[string]int64{"": 0, " 7 ": 7, "v3": 0, "12x": 12, "-4": -4} {
		if got := parseI64(in); got != want {
			t.Errorf("parseI64(%q) = %d, want %d", in, got, want)
		}
	}
}

// TestExportDataFilesMatchGoldenContract pins the export's dataFiles list
// against the golden fetch contract (openspec update-vendored-allure-report,
// design §5 — THE EXPORT LIST): every concrete path the recording names is
// written by the offline export and nothing else — the two cannot drift
// again (the 3.16.0 list duplicated the synthesizer's set by hand). The
// parametrized paths ({id}) are enumerated from the snapshot by the export
// itself and are not the list's.
func TestExportDataFilesMatchGoldenContract(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "reports", "testdata", "golden-fetch-paths.json"))
	if err != nil {
		t.Fatalf("golden fixture: %v", err)
	}
	var golden struct {
		VendoredVersion string `json:"vendored_version"`
		DataPaths       []struct {
			Path string `json:"path"`
		} `json:"data_paths"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if golden.VendoredVersion != reports.VendoredVersion {
		t.Fatalf("the golden fixture records %q, the vendored build is %q", golden.VendoredVersion, reports.VendoredVersion)
	}
	listed := map[string]bool{}
	for _, p := range dataFiles {
		listed[p] = true
	}
	for _, dp := range golden.DataPaths {
		if strings.Contains(dp.Path, "{id}") {
			continue
		}
		if !listed[dp.Path] {
			t.Errorf("the recording names %s; the export's dataFiles does not — the offline export would not write it", dp.Path)
		}
		listed[dp.Path] = false
	}
	for p, still := range listed {
		if still {
			t.Errorf("the export's dataFiles writes %s, which the recording does not name", p)
		}
	}
}
