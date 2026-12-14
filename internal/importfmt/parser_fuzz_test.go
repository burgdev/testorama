// parser_fuzz_test.go — the untrusted-input parser fuzz targets (openspec
// add-security-gates tasks 5.2/5.3): every importfmt parser that eats
// bytes a REMOTE SOURCE controls gets a Go native fuzz target, seeded
// from the in-tree fixtures (design D5: "each target seeds its corpus
// from existing test inputs"). The laws go one step past no-panic where
// the parser carries a security boundary:
//
//   - parseListing: accepted entries are single clean segments under the
//     base directory (the containment half of the fetch boundary);
//   - parseA3IndexBody: accepted ids pass the uid charset (an id must
//     never be able to reshape a path);
//   - safeRel / validManifestEntry: the fetch-boundary law itself —
//     anything accepted cannot escape the location root;
//   - the a3 shell probe: ParseA3ShellExecutor parses EXACTLY like the
//     stream's own importA3Shell (the drift law the export exists for).
//
// The slug-resolution half of 5.3 lives in internal/orgs (the live orgs
// lane); URL-SEGMENT resolution in THIS package (safeRel/validUID/
// validManifestEntry — hostile manifest entries, report uids, archive
// names steering fetches) is what these targets pin. The upload/tus
// header half lives in internal/server (sanitizeUploadName + the tusd
// metadata header) — it_security_fuzz_test.go there.
//
// Run time-boxed: just _sec-fuzz (per-target boxes), or focused:
//
//	just testf FuzzParseListing ./internal/importfmt -fuzz FuzzParseListing
package importfmt

import (
	"net/url"
	"os"
	"path"
	"strings"
	"testing"
)

// seedFile loads one in-tree fixture for a corpus seed (missing fixture
// skips the seed, never the target).
func seedFile(f *testing.F, rel string) {
	b, err := os.ReadFile(rel) //nolint:gosec // G304: rel, a committed fixture of this package named by a repository-relative constant at every call (testdata/...) (fix-lint-gosec, R-LG-4)
	if err != nil {
		return
	}
	f.Add(b)
}

// seedStrings adds string seeds (raw strings, not []byte).
func seedStrings(f *testing.F, seeds ...string) {
	for _, s := range seeds {
		f.Add(s)
	}
}

// FuzzXMLRootElement — the JUnit transport probe (untrusted prefix bytes
// from a remote source): never panics on any prefix.
func FuzzXMLRootElement(f *testing.F) {
	seedFile(f, "testdata/junit/TEST-demo.ShopTest.xml")
	seedFile(f, "testdata/junit/junit-pytest-xunit2.xml")
	for _, s := range []string{
		"<testsuites>", "<testsuite>", "<?xml version=\"1.0\"?><testsuites>",
		"\xef\xbb\xbf<testsuites>", "<!-- c --><!DOCTYPE d><testsuites>",
		"<a><b>", "<", "<x/", "\x00\x01\x02", strings.Repeat("<", 4096),
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, prefix []byte) {
		name, ok := xmlRootElement(prefix)
		if ok && isJUnitRootElement(name) {
			// A JUnit root only ever reports for genuinely JUnit-shaped
			// roots — pin the two dialect names.
			if name != "testsuites" && name != "testsuite" {
				t.Fatalf("JUnit probe matched unexpected root %q", name)
			}
		}
	})
}

// FuzzParseListing — the HTML directory-listing parser (an untrusted
// listing page): never panics, and every ACCEPTED entry is one clean
// child segment under the listed directory (deeper/parent/off-site
// anchors are filtered — the fetch boundary's first half).
func FuzzParseListing(f *testing.F) {
	seedFile(f, "testdata/report/index.html")
	seedFile(f, "testdata/allure3-report/index.html")
	for _, s := range []string{
		`<a href="file.json">f</a>`,
		`<a href="dir/">d</a><a href="../up">u</a><a href="/abs">a</a>`,
		`<a href="https://off.example/x">o</a><a href="mailto:a@b">m</a>`,
		`<a href="a%2e%2e%2fb">p</a><a href="?C=N;O=D">sort</a>`,
		`<tr><td><a href="r.json">r</a></td><td>1.2K</td><td>2024-01-15</td></tr>`,
		`<a href='x'>single quotes</a>`,
		`<a href="\x00">nul</a>`,
		strings.Repeat(`<a href="a">x</a>`, 512),
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		base, _ := url.Parse("https://src.example/reports/")
		entries, ok := parseListing(body, base)
		if !ok {
			return
		}
		// THIS layer owns the single-child-segment law (deeper, parent,
		// self, off-site and degenerate anchors are filtered); hostile
		// characters INSIDE a segment (backslash, escapes, control bytes)
		// are the FETCH boundary's belt (safeRel, FuzzSafeRel).
		for _, e := range entries {
			if e.Path == "" || e.Path == "." || e.Path == ".." ||
				strings.Contains(e.Path, "/") {
				t.Fatalf("listing accepted a non-child entry %q (escapes the listed dir)", e.Path)
			}
		}
	})
}

// FuzzParseA3ShellOptions — the shell HTML's allureReportOptions parser:
// never panics, and the exported identity probe agrees with it exactly
// (the drift law: a copied parse in the probe is the bug the export
// exists to prevent).
func FuzzParseA3ShellOptions(f *testing.F) {
	seedFile(f, "testdata/allure3-report/index.html")
	seedFile(f, "testdata/allure3-rich/index.html")
	seedFile(f, "testdata/report/index.html")
	for _, s := range []string{
		`window.allureReportOptions = {"reportName":"x"};`,
		`allureReportOptions = {"executor":{"url":"https://ci"},"runSummary":{"start":1,"stop":2}};</script>`,
		`allureReportOptions`,
		`allureReportOptions {`,
		`allureReportOptions = null;`,
		`allureReportOptions = {"executor":`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, html []byte) {
		opts, ok := parseA3ShellOptions(html)
		exec, ok2 := ParseA3ShellExecutor(html)
		if ok != ok2 {
			t.Fatalf("probe drift: parseA3ShellOptions ok=%v but ParseA3ShellExecutor ok=%v", ok, ok2)
		}
		if ok && (string(opts.Executor) != string(exec)) {
			t.Fatalf("probe drift: executor %q vs %q", opts.Executor, exec)
		}
	})
}

// FuzzParseA3IndexBody — the test-results.json index parser (the static
// host's id enumeration): never panics, and every ACCEPTED id passes the
// uid charset law (an id that reshapes a path must never come out).
func FuzzParseA3IndexBody(f *testing.F) {
	seedFile(f, "testdata/allure3-report/test-results.json")
	seedFile(f, "testdata/allure3-rich/test-results.json")
	for _, s := range []string{
		`{"byId":{"abc-1":{},"../escape":{},"a%2fb":{}}}`,
		`{"results":[{"id":"r1"},{"id":"../../up"}]}`,
		`[{"id":"x"}]`,
		`{"testResults":{"byId":{"y":{}}}}`,
		`{"byId":null}`, `[]`, `{`, ``, `{"byId":{"":{}}}`,
		strings.Repeat(`{"results":[{"id":"z"}]}`, 64),
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		ids, ok := parseA3IndexBody(body)
		if !ok {
			return
		}
		for _, id := range ids {
			if !validUID(id) {
				t.Fatalf("index accepted a non-uid id %q (it could reshape a fetch path)", id)
			}
		}
	})
}

// FuzzSafeRel — the URL-SEGMENT resolution law (task 5.3's in-zone half):
// whatever hostile segment arrives, safeRel never panics and anything it
// ACCEPTS cannot escape the location root (no absolute, no "..", no
// backslash, no percent-escape, already clean).
func FuzzSafeRel(f *testing.F) {
	seedStrings(f,
		"widgets/summary.json", "index.html", "a/b/c.txt",
		"../escape", "..\\win", "/abs", "%2e%2e/x", "a//b", "./x", "x/.",
		"..%2f..%2fetc%2fpasswd", "\x00\x01", "", "a/b/../c",
		strings.Repeat("a/", 256)+"b",
	)
	f.Fuzz(func(t *testing.T, p string) {
		rel, err := safeRel(p)
		if err != nil {
			return // refused: fine
		}
		if rel == "" {
			return // the location root itself: accepted by design
		}
		if strings.Contains(rel, "\\") || strings.HasPrefix(rel, "/") {
			t.Fatalf("safeRel accepted %q → %q (absolute or backslash)", p, rel)
		}
		for _, seg := range strings.Split(rel, "/") {
			if seg == ".." {
				t.Fatalf("safeRel accepted %q → %q ('..' segment survives)", p, rel)
			}
		}
		if hasPercentEscape(rel) {
			t.Fatalf("safeRel accepted %q → %q (percent escape survives)", p, rel)
		}
		if c := path.Clean(rel); c != rel {
			t.Fatalf("safeRel accepted %q → %q (not clean: %q)", p, rel, c)
		}
	})
}

// FuzzValidManifestEntry — the manifest-entry gate over safeRel: an
// accepted entry is uid-segmented AND passes safeRel (both belts, one
// law).
func FuzzValidManifestEntry(f *testing.F) {
	seedStrings(f,
		"abc-123-result.json", "a/b/c.json", "index.html",
		"../x", "/x", "a/../b", "a\\b", "%41", ".", "..",
		strings.Repeat("a/", 200)+"b",
	)
	f.Fuzz(func(t *testing.T, p string) {
		if !validManifestEntry(p) {
			return
		}
		for _, seg := range strings.Split(p, "/") {
			if !validUID(seg) {
				t.Fatalf("validManifestEntry accepted %q (segment %q is not a uid)", p, seg)
			}
		}
		if _, err := safeRel(p); err != nil {
			t.Fatalf("validManifestEntry accepted %q but safeRel refuses it (%v)", p, err)
		}
	})
}

// FuzzZipEOCD — the zip central-directory scanners (untrusted range
// reads of a remote archive): never panic, never index out of bounds on
// any tail bytes / extra-field bytes.
func FuzzZipEOCD(f *testing.F) {
	f.Add([]byte("PK\x05\x06" + strings.Repeat("\x00", 18)))
	f.Add([]byte(strings.Repeat("PK\x06\x06", 8)))
	f.Add([]byte("PK\x05\x06\x00\x00\x00\x00\x01\x00\x01\x00"))
	f.Add([]byte{0x50, 0x4b})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, tail []byte) {
		findEOCD(tail) // law: never panics on any byte slice
		// zip64Fields parses one extra-field record; (0,0,0) is its
		// "nothing usable" answer — anything else must fit an int64.
		comp, uncomp, localOff, _ := zip64Fields(tail, 1, 2, 3)
		if comp < -1 || uncomp < -1 || localOff < -1 {
			t.Fatalf("zip64Fields produced nonsense: %d %d %d", comp, uncomp, localOff)
		}
		// With every 32-bit field saturated the record's 8-byte fields are
		// read: a value above MaxInt64 is the corrupt-record error, and
		// anything converted is non-negative (the bound sits before the
		// conversion, fix-lint-gosec R-LG-1).
		comp, uncomp, localOff, zerr := zip64Fields(tail, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF)
		if zerr == nil && (comp < 0 || uncomp < 0 || localOff < 0) {
			t.Fatalf("zip64Fields converted a field above MaxInt64 to %d %d %d", comp, uncomp, localOff)
		}
	})
}
