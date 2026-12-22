package main

// docs_build_cache_test.go — THE TEETH of the cold docs build (openspec
// fix-docs-build-stale-include, design R4): two cells, both run by Tier 1's
// sweep, because the behavioural pin (the docs leg's second build,
// `just battery-docs`) runs after landings and takes minutes while the
// mutant must red in seconds wherever the devtool's tests run.
//
// THE STATIC PIN (a unit pin: the justfile read in process, the idiom of
// TestJustfileWebGatesCarryThePoolCap — a recipe's body sliced from its
// header to the next header) pins three facts:
//
//	L1  `_docs-build` runs the site's production build with the docs
//	    framework's persistent-cache switch on the build line
//	    (`DOCUSAURUS_NO_PERSISTENT_CACHE=1 pnpm run build`), and no
//	    command of the recipe removes `node_modules/.cache` or
//	    `.docusaurus` (the pin reads commands, not prose: a comment may
//	    name them);
//	L2  `_docs-serve`, the preview server, carries no such switch (it
//	    keeps its own configuration and its own cache);
//	L3  `battery-docs` carries the probe's two calls in design R3's
//	    order: the first build, the drift check, `plant`, the second
//	    build, `verify`.
//
// THE PROBE'S OWN REFUSALS (an integration cell: it starts node, the idiom
// of TestDocsShotsGate — the script run on a tree the test fabricates
// under t.TempDir(), no docs build) pin the probe's contract (design R5):
//
//	L4  `plant` exits 0 and the include gains the marker when the first
//	    build's page shows the anchor; it exits 1 naming the pair when the
//	    page's source does not name the include, when the include carries
//	    no anchor line, or when the first build's page does not show the
//	    anchor (rot, or a build that embeds nothing: never a pass);
//	L5  `verify` exits 0 when the marked line is on the second build's
//	    page (its tags stripped) and the marked tag is in
//	    `search-index.json`; it exits 1 naming the page, the include and
//	    the marker when either lacks it.
//
// THE NAMED MUTANTS (each planted in a scratch copy of the justfile or of
// the script, never in the tree; the red lines are in the change's
// evidence.md):
//
//	M1 the switch dropped from `_docs-build`'s build line  → L1 reds;
//	M2 a removal over a cache directory added to `_docs-build` → L1 reds;
//	M3 the switch added to `_docs-serve`                → L2 reds;
//	M4 a probe call dropped from `battery-docs` (plant
//	   or verify), or the second build dropped → L3 reds;
//	M5 the `plant` call moved before the drift check     → L3 reds;
//	M6 a `verify` that exits 0 on a missing marker       → the refusals red;
//	M7 a `verify` that reads the page alone              → the refusals red;
//	M8 a `plant` that skips the anchor check             → the refusals red.
//
// node is the script's own tool: absent, the refusals cell skips naming it
// (a skip is reported, never silent).

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// recipeLine is a command line of a recipe's body with its one-based
// line number inside the body.
type recipeLine struct {
	n    int
	line string
}

// justfileRecipeBody reads the justfile as text and returns one recipe's
// body, line by line: from the recipe's header (its name, then a space, a
// parameter list or the colon) to the next non-blank line that starts at
// column 0 (the next recipe's comment block, its [group] line or its
// header). A recipe the justfile no longer carries is fatal, never a pass.
func justfileRecipeBody(t *testing.T, name string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "justfile"))
	if err != nil {
		t.Fatal(err)
	}
	header := regexp.MustCompile(`^` + regexp.QuoteMeta(name) + `(\s|:)`)
	lines := strings.Split(string(raw), "\n")
	start := -1
	for i, line := range lines {
		if header.MatchString(line) {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("justfile: no recipe named %q — renamed? the pin follows the recipe's name (fix-docs-build-stale-include, R4)", name)
	}
	var body []string
	for _, line := range lines[start+1:] {
		if strings.TrimSpace(line) != "" && line[0] != ' ' && line[0] != '\t' {
			break // the body ended: the next recipe's words start at column 0
		}
		body = append(body, strings.TrimSpace(line))
	}
	return body
}

// justfileCommands keeps a recipe body's command lines (its comments,
// shebangs included, and its blank lines dropped: the pin reads commands,
// not prose), each with its one-based line number inside the body.
func justfileCommands(body []string) []recipeLine {
	var out []recipeLine
	for i, line := range body {
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, recipeLine{i + 1, line})
		}
	}
	return out
}

// TestDocsBuildRecipeCarriesTheColdSwitch is the static pin (L1 to L3 in
// the file header; its mutants M1 to M5).
func TestDocsBuildRecipeCarriesTheColdSwitch(t *testing.T) {
	const sw = "DOCUSAURUS_NO_PERSISTENT_CACHE=1"
	const buildLine = sw + " pnpm run build"
	const probe = `docs-include-freshness.mjs`
	const why = "(fix-docs-build-stale-include, design R1)"
	const whyLeg = "(fix-docs-build-stale-include, design R3)"

	// L1: _docs-build builds cold through the framework's own switch and
	// removes no cache directory.
	removal := regexp.MustCompile(`\b(rm|rmdir)\b|-delete`)
	builds := 0
	for _, c := range justfileCommands(justfileRecipeBody(t, "_docs-build")) {
		if strings.Contains(c.line, "pnpm run build") {
			builds++
			if !strings.Contains(c.line, buildLine) {
				t.Errorf("justfile: the _docs-build recipe's build line carries no \"%s\": %q — the bundler would reuse an earlier build's cache, and a changed include would stay invisible %s", buildLine, c.line, why)
			}
		}
		if removal.MatchString(c.line) && (strings.Contains(c.line, "node_modules/.cache") || strings.Contains(c.line, ".docusaurus")) {
			t.Errorf("justfile: the _docs-build recipe removes a cache directory: %q — the recipe removes nothing; a developer frees the dead packs by hand %s", c.line, why)
		}
	}
	if builds != 1 {
		t.Errorf("justfile: the _docs-build recipe runs `pnpm run build` on %d lines; want exactly 1, carrying \"%s\" — the site's production build is invoked once, cold %s", builds, buildLine, why)
	}

	// L2: the preview server keeps its own configuration and its own cache.
	starts := 0
	for _, c := range justfileCommands(justfileRecipeBody(t, "_docs-serve")) {
		if strings.Contains(c.line, "DOCUSAURUS_NO_PERSISTENT_CACHE") {
			t.Errorf("justfile: the _docs-serve recipe carries the persistent-cache switch: %q — the preview server is outside the cold law %s", c.line, why)
		}
		if strings.Contains(c.line, "docusaurus start") {
			starts++
		}
	}
	if starts != 1 {
		t.Errorf("justfile: the _docs-serve recipe runs `docusaurus start` on %d lines; want exactly 1 — the pin reads the preview server's own line %s", starts, why)
	}

	// L3: the docs leg's two probe calls, in R3's order.
	var first, drift, plant, second, verify = -1, -1, -1, -1, -1
	drifts := 0
	for _, c := range justfileCommands(justfileRecipeBody(t, "battery-docs")) {
		switch {
		case strings.Contains(c.line, "just _docs-build"):
			switch {
			case first < 0:
				first = c.n
			case second < 0:
				second = c.n
			default:
				t.Errorf("justfile: the battery-docs recipe runs `just _docs-build` a third time: body line %d %q — the leg builds twice %s", c.n, c.line, whyLeg)
			}
		case strings.Contains(c.line, "status --porcelain"):
			drifts++
			drift = c.n
		case strings.Contains(c.line, probe+`" plant `):
			plant = c.n
		case strings.Contains(c.line, probe+`" verify `):
			verify = c.n
		}
	}
	if drifts == 0 {
		t.Error("justfile: the battery-docs recipe carries no `git status --porcelain` — the drift check is gone, and the probe runs after it " + whyLeg)
	}
	if first < 0 || second < 0 {
		count := 0
		if first >= 0 {
			count++
		}
		if second >= 0 {
			count++
		}
		t.Errorf("justfile: the battery-docs recipe runs `just _docs-build` on %d lines; want 2 (the build, then the probe's second build) %s", count, whyLeg)
	}
	if plant < 0 {
		t.Errorf("justfile: the battery-docs recipe carries no \"%s\" plant call — the marker is never planted and the second build proves nothing %s", probe, whyLeg)
	}
	if verify < 0 {
		t.Errorf("justfile: the battery-docs recipe carries no \"%s\" verify call — a stale second build would pass %s", probe, whyLeg)
	}
	// all five found: only their order is left to read (the first build,
	// the drift check, plant, the second build, verify).
	found := first > 0 && drift > 0 && plant > 0 && second > 0 && verify > 0
	ordered := first < drift && drift < plant && plant < second && second < verify
	if found && !ordered {
		t.Errorf("justfile: the battery-docs recipe's order is build %d, drift %d, plant %d, build %d, verify %d (body lines); want the first build, the drift check, plant, the second build, verify — the probe's edit is a tracked change, so it comes after the drift check %s", first, drift, plant, second, verify, whyLeg)
	}
}

// ── the probe's own refusals: the script on a fabricated tree ──

const (
	freshnessProbe    = "scripts/docs-include-freshness.mjs"
	freshnessPage     = "docs-site/docs/send-results/volume.md"
	freshnessInclude  = "examples/config/volume-watch/docker-compose.yml"
	freshnessBuilt    = "docs-site/build/send-results/volume/index.html"
	freshnessIndex    = "docs-site/build/search-index.json"
	freshnessMarker   = "-docs-freshness-probe"
	freshnessTag      = "v0.1.0-alpha.5"
	freshnessMarked   = freshnessTag + freshnessMarker
	freshnessPairLine = "    image: ghcr.io/burgdev/testorama:" + freshnessTag + "\n"
)

// freshnessSource: the page's source names the include in a fenced
// snippet, as the handbook's volume page does.
const freshnessSource = "# Mounted volumes\n\n## The compose stack\n\n```yaml\n--8<-- \"examples/config/volume-watch/docker-compose.yml:compose\"\n```\n"

// freshnessCompose: the include as the tree carries it (the compose
// section of the volume-watcher stack, its image line the anchor), and the
// same include once `plant` has marked the anchor line's tag: the tree
// between the leg's two builds, which every `verify` reads.
const freshnessComposeHead = "# The volume-watcher stack.\n# --8<-- [start:compose]\nservices:\n  testorama:\n"

const freshnessComposeTail = "    command: serve\n# --8<-- [end:compose]\n"

const freshnessCompose = freshnessComposeHead + freshnessPairLine + freshnessComposeTail

const freshnessComposeMarked = freshnessComposeHead + "    image: ghcr.io/burgdev/testorama:" + freshnessMarked + "\n" + freshnessComposeTail

// freshnessHTML: a built page whose highlighter splits the tag across
// spans (the site's does: the stem, the dot, the rest), so nothing but a
// tag-stripped read finds the line. tag "" leaves the page without the
// anchor line altogether.
func freshnessHTML(tag string) string {
	page := "<!DOCTYPE html><html><head><title>Mounted volumes</title></head><body><article>\n" +
		"<h2>The compose stack</h2><pre><code>\n" +
		"<span class=\"token-line\"><span class=\"token plain\">services</span><span class=\"token punctuation\">:</span><br></div>\n"
	if tag != "" {
		dot := strings.LastIndex(tag, ".")
		stem, rest := tag[:dot], tag[dot+1:]
		page += "<span class=\"token-line\"><span class=\"token plain\">  testorama</span><span class=\"token punctuation\">:</span><br></div>\n" +
			"<span class=\"token-line\"><span class=\"token plain\">    </span><span class=\"token key atrule\">image</span><span class=\"token punctuation\">:</span>" +
			"<span class=\"token plain\"> ghcr.io/burgdev/testorama</span><span class=\"token punctuation\">:</span>" +
			"<span class=\"token plain\">" + stem + "</span><span class=\"token punctuation\">.</span><span class=\"token plain\">" + rest + "</span><br></div>\n"
	}
	return page + "<span class=\"token-line\"><span class=\"token plain\">    </span><span class=\"token key atrule\">command</span><span class=\"token punctuation\">:</span><span class=\"token plain\"> serve</span><br></div>\n" +
		"</code></pre></article></body></html>\n"
}

// freshnessSearchIndex: the search plugin's index, its content entry
// holding the page's text as the plugin extracts it from the built HTML
// (whitespace run together); "" writes no index at all.
func freshnessSearchIndex(tag string) string {
	if tag == "" {
		return ""
	}
	return `[{"documents":[{"i":1,"t":"Abort a tus upload","u":"/testorama/api/x"}],"index":{}},` +
		`{"documents":[{"i":6704,"t":"services: testorama: image: ghcr.io/burgdev/testorama:` + tag + ` command: serve","s":"The compose stack","u":"/testorama/send-results/volume","h":"#the-compose-stack","p":1}],"index":{}}]` + "\n"
}

// freshnessTree fabricates the clone under t.TempDir(): the page's
// source, the include, the built page and the search index (an empty
// index writes none).
func freshnessTree(t *testing.T, source, compose, page, index string) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(rel)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, rel), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(freshnessPage, source)
	write(freshnessInclude, compose)
	write(freshnessBuilt, page)
	if index != "" {
		write(freshnessIndex, index)
	}
	return root
}

// freshnessRun runs the probe on the fabricated clone and returns its
// stdout, stderr and exit code.
func freshnessRun(t *testing.T, clone, verb string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(nodeAvailable(t), freshnessProbe, verb, clone) //nolint:gosec // G204: node from PATH on the repository's own script and the test's own arguments; no untrusted input
	cmd.Dir = "../.."
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	rc := 0
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		rc = ee.ExitCode()
	case err != nil:
		t.Fatalf("node %s %s: %v", verb, clone, err)
	}
	return out.String(), errb.String(), rc
}

// freshnessRed fails unless the probe exited 1 with every wanted word on
// stderr (a red names what it reds over) and nothing on stdout.
func freshnessRed(t *testing.T, step, out, errb string, rc int, want ...string) {
	t.Helper()
	if rc != 1 {
		t.Errorf("%s: exit %d; want 1 (a refusal is never a pass)\nstdout:\n%s\nstderr:\n%s", step, rc, out, errb)
	}
	for _, w := range want {
		if !strings.Contains(errb, w) {
			t.Errorf("%s: the red line does not name %q:\nstderr:\n%s", step, w, errb)
		}
	}
	if out != "" {
		t.Errorf("%s: a refusal printed on stdout:\n%s", step, out)
	}
	if !strings.Contains(errb, "battery-docs: ") {
		t.Errorf("%s: no line carries the leg's prefix:\nstderr:\n%s", step, errb)
	}
}

// TestDocsFreshnessProbeRefusals is the integration cell (L4 and L5 in
// the file header; its mutants M6 to M8): the probe's own refusals on a
// fabricated tree, no docs build.
func TestDocsFreshnessProbeRefusals(t *testing.T) {
	// L4: plant on a first build's page that shows the anchor: exit 0, the
	// include gains the marker, and nothing else in the file moves.
	green := freshnessTree(t, freshnessSource, freshnessCompose, freshnessHTML(freshnessTag), freshnessSearchIndex(freshnessTag))
	out, errb, rc := freshnessRun(t, green, "plant")
	if rc != 0 || errb != "" || !strings.Contains(out, "battery-docs: ") || !strings.Contains(out, freshnessMarker) || !strings.Contains(out, freshnessInclude) {
		t.Fatalf("plant on a page with the anchor: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 0, a battery-docs line naming the marker and the include, nothing on stderr", rc, out, errb)
	}
	after, err := os.ReadFile(filepath.Join(green, freshnessInclude)) //nolint:gosec // G304: the include the probe edited under the test's own t.TempDir(); no untrusted input
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(after), strings.Replace(freshnessCompose, "testorama:"+freshnessTag+"\n", "testorama:"+freshnessMarked+"\n", 1); got != want {
		t.Errorf("plant rewrote the include beyond the anchor line's tag:\n got %q\nwant %q", got, want)
	}
	// a second plant would double the marker: refused, naming the include
	out, errb, rc = freshnessRun(t, green, "plant")
	freshnessRed(t, "plant twice", out, errb, rc, freshnessInclude, freshnessMarker)

	// L5: verify on a second build's page and index that both carry the
	// marked line: exit 0. Every verify tree carries the marked include (the
	// tree between the leg's two builds).
	fresh := freshnessTree(t, freshnessSource, freshnessComposeMarked, freshnessHTML(freshnessMarked), freshnessSearchIndex(freshnessMarked))
	out, errb, rc = freshnessRun(t, fresh, "verify")
	if rc != 0 || errb != "" || !strings.Contains(out, "battery-docs: ") || !strings.Contains(out, freshnessMarked) {
		t.Fatalf("verify on a fresh page and index: exit %d\nstdout:\n%s\nstderr:\n%s\nwant exit 0 and a battery-docs line naming the marked tag", rc, out, errb)
	}

	// THE DEFECT, FABRICATED (M6): the tree carries the marker, and the
	// second build kept the first's page and index: verify exits 1 naming
	// the page, the include and the marker.
	stale := freshnessTree(t, freshnessSource, freshnessComposeMarked, freshnessHTML(freshnessTag), freshnessSearchIndex(freshnessTag))
	out, errb, rc = freshnessRun(t, stale, "verify")
	freshnessRed(t, "verify on a stale page and index", out, errb, rc, freshnessBuilt, freshnessIndex, freshnessInclude, freshnessMarker)
	// M7: the marker on the page and not in the index.
	half := freshnessTree(t, freshnessSource, freshnessComposeMarked, freshnessHTML(freshnessMarked), freshnessSearchIndex(freshnessTag))
	out, errb, rc = freshnessRun(t, half, "verify")
	freshnessRed(t, "verify with the marker on the page and not in the index", out, errb, rc, freshnessBuilt, freshnessIndex, freshnessInclude, freshnessMarker)
	if !strings.Contains(errb, freshnessIndex) {
		t.Errorf("the red names the index it read without the marker:\nstderr:\n%s", errb)
	}
	// the symmetric lie: the index carries it and the page does not.
	half = freshnessTree(t, freshnessSource, freshnessComposeMarked, freshnessHTML(freshnessTag), freshnessSearchIndex(freshnessMarked))
	out, errb, rc = freshnessRun(t, half, "verify")
	freshnessRed(t, "verify with the marker in the index and not on the page", out, errb, rc, freshnessBuilt, freshnessIndex, freshnessInclude, freshnessMarker)
	// no index at all: never a pass.
	none := freshnessTree(t, freshnessSource, freshnessComposeMarked, freshnessHTML(freshnessMarked), "")
	out, errb, rc = freshnessRun(t, none, "verify")
	freshnessRed(t, "verify without an index", out, errb, rc, freshnessBuilt, freshnessIndex, freshnessInclude, freshnessMarker)

	// ROT, NEVER A PASS (M8): the first build's page does not show the
	// anchor (a page built from another tree, or one that embeds nothing):
	// plant exits 1 naming the pair.
	rotted := freshnessTree(t, freshnessSource, freshnessCompose, freshnessHTML("v0.1.0-alpha.4"), "")
	out, errb, rc = freshnessRun(t, rotted, "plant")
	freshnessRed(t, "plant on a page without the anchor", out, errb, rc, freshnessPage, freshnessInclude, freshnessBuilt)
	// the page's source no longer names the include.
	rotted = freshnessTree(t, "# Mounted volumes\n\nNo stack here.\n", freshnessCompose, freshnessHTML(freshnessTag), "")
	out, errb, rc = freshnessRun(t, rotted, "plant")
	freshnessRed(t, "plant on a page whose source names no include", out, errb, rc, freshnessPage, freshnessInclude)
	// the include carries no anchor line.
	rotted = freshnessTree(t, freshnessSource, strings.Replace(freshnessCompose, freshnessPairLine, "    image: my-test-image\n", 1), freshnessHTML(freshnessTag), "")
	out, errb, rc = freshnessRun(t, rotted, "plant")
	freshnessRed(t, "plant on an include without the anchor line", out, errb, rc, freshnessPage, freshnessInclude)
	// no built page at all.
	rotted = freshnessTree(t, freshnessSource, freshnessCompose, freshnessHTML(freshnessTag), "")
	if err := os.Remove(filepath.Join(rotted, freshnessBuilt)); err != nil {
		t.Fatal(err)
	}
	out, errb, rc = freshnessRun(t, rotted, "plant")
	freshnessRed(t, "plant without a built page", out, errb, rc, freshnessPage, freshnessInclude, freshnessBuilt)

	// usage: an unknown verb or a missing clone is refused as such (exit 2).
	if _, errb, rc = freshnessRun(t, fresh, "peek"); rc != 2 || !strings.Contains(errb, "usage") {
		t.Errorf("an unknown verb: exit %d, stderr %q; want exit 2 and a usage line", rc, errb)
	}
}
