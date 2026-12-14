package main

// docs_mdx_test.go: the generated CLI and config references must COMPILE
// as MDX (add-test-strategy task 7.2; design 9.2: each generator package
// carries a compile oracle for its page beside its drift test, in
// Tier 1). internal/plugin/docs_mdx_test.go, the plugin reference's
// oracle, is the model: this file copies its shape for the two pages
// this package generates and judges them nowhere else.
//
// THE HAZARD. The docs site embeds both pages as MDX: a bare `<...>`
// outside a code span, a fence or a comment reads as a JSX tag, and a
// bare `{...}` as a JavaScript expression (in the plugin reference a
// type shape like plugin:<slug> failed the whole docs build, and a
// regex's {1,32} silently rendered as "32"). The drift tests in
// main_test.go check that names and shapes are present, not that the
// page compiles, so a gate stayed green on pages MDX cannot read.
//
// WHY THE DOCS BUILD STAYS GREEN ON SUCH A PAGE (read from
// docs-site/remark/snippets.mjs): the include re-parses the staged page
// as plain CommonMark, where <head> is raw HTML and {KEY} is text, and
// degrades raw HTML to literal text before splicing it into the wrapper.
// The site therefore renders a page that is not the page as MDX: an
// embed that handed it to MDX directly would stop on an <8hex> or a <=,
// and would silently drop a <key> or render {KEY} as a bare identifier
// (all measured against the docs site's own compiler). The law judges
// the page as MDX, whatever the include survives today.
//
// THE PAGES, and where the generator writes them (run(), in order):
//
//	docs-site/.generated/docs-cli/cli.md     the CLI reference: every
//	                                           command's help, captured from
//	                                           the binary's own -h output
//	docs-site/.generated/docs-cli/config.md  the config reference: the key
//	                                           table rendered from
//	                                           schemas/config.latest.json
//
// Both are the pages' CONTENT: gitignored staging (one docs home, openspec
// fix-repo-layout R-RL3), which the committed HAND-WRITTEN docs-site
// wrappers (docs-site/docs/reference/<name>.md) embed through
// remark/snippets.mjs, and what both legs judge. run() writes nothing
// else: the wrappers are hand-written and committed.
//
// WHAT IS JUDGED: what the generator EMITS NOW. generateInto calls run()
// (the real emit path) into a root the test owns under its temp dir, laid
// out as the recipe lays the repository out for it: the committed schema
// copied in. The committed staging under docs-site/.generated/ is never
// read and no tracked page is written; the testing package removes the
// root on every exit path.
//
// TWO LEGS, plus the oracles of the oracle itself:
//   - the scanner (needs no toolchain; runs everywhere): no bare `<`, `{`
//     or `}` outside an inline code span, a fence or an HTML comment; the
//     failure names the file and every line;
//   - the compiler: the docs site's own @mdx-js/mdx on the generated page
//     with the plugins @docusaurus/mdx-loader gives it (core MDX rejects
//     EVERY HTML comment, these pages' headers included; the loader adds
//     @slorber/remark-comment beside GFM), and the compiled page must
//     still carry the names it is about. It SKIPS, naming what to
//     install, where the toolchain is absent (an archive copy, a job
//     without the docs site's dependencies) and never reads a missing
//     package or an unreadable page as a verdict on the page.
//
//     WHAT IS PINNED, and what is not (law L4). Pinned: the FUNCTION's
//     verdict split, mdxCompile returning a skip that names what to
//     install, never a page defect, for an absent toolchain, whole or
//     one package at a time (TestGeneratedReferenceMDXSkipsWhenTheToolchainIsAbsent);
//     and the LEG's skip-versus-pass, the leg's one decision
//     (mdxLegVerdict) run as a subtest on each verdict with Skipped()
//     read after t.Run returns (the same test: a bare return where the
//     leg should skip fails it, naming the law). NOT pinned: the skip's
//     TEXT. A skip's message cannot be read from inside the package
//     (t.Skip() with no message skips just the same, and nothing here
//     can tell the two apart), so the message is a convention, kept in
//     mdxVerdict.skipReason and handed to t.Skip verbatim. And Tier 1
//     without -v shows neither the skip nor its text: a package whose
//     compile leg skipped prints `ok`, the same as one whose leg ran.
//     That gap is the ledger's, the entry "A gate that prints only
//     "ok" never shows that an oracle was skipped"
//     (openspec/FOLLOWUPS.md: the recipes zone of the test strategy);
//   - the mutant (law L4): a bare <slug> planted in a SCRATCH COPY of
//     each page reds the scanner, and the compiler where the toolchain
//     is, both naming the planted line.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// generatedPage is one page this package generates: where run() stages
// its content under the root it is given (repo-relative), the committed
// docs-site page that embeds that content, and what the compiled page
// must still carry verbatim (the names the page is about).
type generatedPage struct {
	name    string
	content string
	wrapper string
	says    func(md string) []string
}

// generatedPages, in run()'s order.
var generatedPages = []generatedPage{
	{"cli.md", "docs-site/.generated/docs-cli/cli.md", "docs-site/docs/reference/cli.md", cliSays},
	{"config.md", "docs-site/.generated/docs-cli/config.md", "docs-site/docs/reference/config.md", configSays},
}

// snippetRef: how the wrapper's snippet line names the page — the
// content path relative to docs-site/, one of the plugin's bases (the
// page dir, docs-site/docs/reference/, is the first). The two must agree
// by construction: a content path outside docs-site/ could not be named
// this way, and the wrappers commit this exact line (R-RL3).
func (p generatedPage) snippetRef() string {
	rel, ok := strings.CutPrefix(p.content, "docs-site/")
	if !ok {
		panic("generatedPage.content must live under docs-site/ (the wrappers' snippet lines resolve against docs-site/): " + p.content)
	}
	return rel
}

// cliSays: every command heading the capture writes.
func cliSays(string) []string {
	var out []string
	for _, cmd := range flattenTree() {
		out = append(out, "testorama "+cmd)
	}
	return out
}

// configSays: every env var the table names, once each.
func configSays(md string) []string {
	seen := map[string]bool{}
	var out []string
	for _, env := range envRe.FindAllString(md, -1) {
		if !seen[env] {
			seen[env] = true
			out = append(out, env)
		}
	}
	sort.Strings(out)
	return out
}

// generateInto runs the REAL generator (run: both pages) into a fresh root
// under the test's temp dir, laid out the way the _docs-cli recipe lays
// the repository out for it: the committed schema in place. It fails when
// a committed docs-site wrapper no longer embeds the file run() stages:
// then this oracle would judge a page nothing builds. The root goes with
// the test on every exit path (t.TempDir).
func generateInto(t *testing.T) string {
	t.Helper()
	requireTestoramaBin(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "schemas"), 0o750); err != nil {
		t.Fatalf("the scratch root: %v", err)
	}
	schema, err := os.ReadFile(filepath.Join(root, "schemas", "config.latest.json"))
	if err != nil {
		t.Fatalf("committed config schema missing: %v", err)
	}
	//nolint:gosec // the test's own scratch root (t.TempDir): the committed schema copied in, never a path from elsewhere
	if err := os.WriteFile(filepath.Join(dir, "schemas", "config.latest.json"), schema, 0o600); err != nil {
		t.Fatalf("the scratch root's schema copy: %v", err)
	}
	if err := run(t.Context(), dir, testoramaBin); err != nil {
		t.Fatalf("the generator failed on the committed schema and the freshly built binary: %v", err)
	}
	for _, page := range generatedPages {
		//nolint:gosec // the page the generator just wrote under the test's own root (t.TempDir), never a path from elsewhere
		raw, err := os.ReadFile(filepath.Join(dir, page.content))
		if err != nil {
			t.Fatalf("the generator did not write %s: %v", page.content, err)
		}
		if len(raw) == 0 {
			t.Fatalf("the generator wrote an empty %s", page.content)
		}
		wrapper, err := os.ReadFile(filepath.Join(root, page.wrapper))
		if err != nil {
			t.Fatalf("the docs site's wrapper %s missing: %v", page.wrapper, err)
		}
		if carrier := "--8<-- \"" + page.snippetRef() + "\""; !strings.Contains(string(wrapper), carrier) {
			t.Fatalf("%s no longer embeds %s (the snippet carrier %q is gone): the compile oracle would judge a page nothing builds", page.wrapper, page.content, carrier)
		}
	}
	return dir
}

// --- the scanner ---------------------------------------------------------------

// bareMdxMarkers returns the 1-based lines of a markdown page on which a
// `<`, `{` or `}` sits outside an inline code span, a fenced block or an
// HTML comment: where MDX would read the first as a JSX tag and the other
// two as a JavaScript expression (the plugin reference's scanner, in
// shape). One thing beside the model, CommonMark's backslash escape: a
// marker right after a backslash (`\<`, `\{`) is the literal character to
// MDX, not a tag or an expression, so the generator may neutralize prose
// that way; `\\` is an escaped backslash, and a marker after it is bare.
func bareMdxMarkers(md string) []int {
	var bad []int
	inFence := false
	for n, line := range strings.Split(md, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		inCode := false
		for i := 0; i < len(line); i++ {
			switch {
			case line[i] == '`':
				inCode = !inCode
			case !inCode && line[i] == '\\' && i+1 < len(line) && isPunct(line[i+1]):
				i++ // an escaped character, the marker included
			case line[i] == '<' && !inCode && strings.HasPrefix(line[i:], "<!--"):
				if end := strings.Index(line[i:], "-->"); end >= 0 {
					i += end + len("-->") - 1
				} else {
					i = len(line)
				}
				continue
			case !inCode && strings.ContainsRune("<{}", rune(line[i])):
				if len(bad) == 0 || bad[len(bad)-1] != n+1 {
					bad = append(bad, n+1) // once per line, whatever it carries
				}
			}
		}
	}
	return bad
}

// isPunct is CommonMark's escapable character: ASCII punctuation.
func isPunct(c byte) bool {
	return c > 0x20 && c < 0x7f && !isAlnum(c)
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

// The scanner's own ground, needing no toolchain: it lists a bare marker
// by line and nothing else. Beside the plugin reference's cases, two
// rules of its own are pinned here. CommonMark's backslash escape: a
// marker right after a backslash is the literal character to MDX and must
// not be listed; an escaped backslash before one leaves it bare and
// listed. And that a code span CLOSES: a marker after a closed span is
// bare and listed. The last line is that rule's: a toggle that never
// closes (the mutant `inCode = true` for `inCode = !inCode`) scans
// nothing past a line's first backtick, and every config row opens with
// a backticked key, so without it the mutant survives the whole package.
func TestBareMdxMarkersGround(t *testing.T) {
	const page = "# title\n" +
		"prose with a bare <slug> and {KEY}\n" +
		"`<in a code span> {code}`\n" +
		"<!-- <commented> {commented} -->\n" +
		"```text\n<fenced> {fenced}\n```\n" +
		"an escaped \\<tag> and \\{braces\\} pass\n" +
		"an escaped backslash \\\\ leaves <bare>\n" +
		"a closed `code` span, then <bare> and {bare}\n"
	if got, want := bareMdxMarkers(page), []int{2, 9, 10}; !slices.Equal(got, want) {
		t.Fatalf("lines with a bare marker: got %v, want %v:\n%s", got, want, page)
	}
	// The escapable set is CommonMark's: every ASCII punctuation
	// character, underscore and tilde included.
	for c := byte(0x21); c < 0x7f; c++ {
		if isAlnum(c) {
			continue
		}
		if !isPunct(c) {
			t.Errorf("isPunct(%q): false, want true (ASCII punctuation is escapable)", c)
		}
	}
	for _, c := range []byte{' ', '\t', 'a', 'Z', '0', 0x80, 0xff} {
		if isPunct(c) {
			t.Errorf("isPunct(%q): true, want false", c)
		}
	}
}

// scannerRed is the scanner's failure text: the file, the count, and
// every line with its number and its text.
func scannerRed(page, md string, bad []int) string {
	lines := strings.Split(md, "\n")
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %d line(s) carry a bare '<', '{' or '}' outside a code span, a fence or a comment, where MDX reads a JSX tag or a JavaScript expression:", page, len(bad))
	for _, n := range bad {
		if n <= len(lines) {
			fmt.Fprintf(&b, "\n  %s:%d: %s", page, n, strings.TrimSpace(lines[n-1]))
		}
	}
	return b.String()
}

// The scanner: no bare `<`, `{` or `}` anywhere MDX would read it, on
// what the generator emits now. Needs no toolchain: it runs everywhere.
func TestGeneratedReferencesHaveNoBareMarkers(t *testing.T) {
	dir := generateInto(t)
	for _, page := range generatedPages {
		t.Run(page.name, func(t *testing.T) {
			//nolint:gosec // the page the generator just wrote under the test's own root (t.TempDir), never a path from elsewhere
			raw, err := os.ReadFile(filepath.Join(dir, page.content))
			if err != nil {
				t.Fatalf("the generated page: %v", err)
			}
			if bad := bareMdxMarkers(string(raw)); len(bad) > 0 {
				t.Fatal(scannerRed(page.content, string(raw), bad))
			}
		})
	}
}

// --- the compiler --------------------------------------------------------------

// Two TEST knobs: forced, the docs site's packages look uninstalled
// whatever is on disk, so the compiler leg's skip paths can be exercised
// on a machine that has the toolchain (their own oracles, below).
// mdxCompilerAbsent hides every package; mdxAbsentPackage, when set,
// hides the one package it names ("mdx" for @mdx-js/mdx, "remark-gfm",
// "@slorber/remark-comment").
var (
	mdxCompilerAbsent atomic.Bool
	mdxAbsentPackage  atomic.Pointer[string]
)

// mdxMissingReason is the compiler leg's skip when the docs site's MDX
// toolchain is not installed: what is missing, and how to install it.
const mdxMissingReason = "MDX compile: the docs site's @mdx-js/mdx is not installed; `pnpm install` in docs-site installs it (frozen lockfile; about 2 GB, a minute or two)"

// mdxLoaderPlugins are the remark plugins @docusaurus/mdx-loader gives its
// compiler beside core MDX: GFM for the config table, and the comment
// extension without which every HTML comment is a parse error (both
// pages open with one). Each is REQUIRED: the probe page below exercises
// both, and an absent one is a skip naming it, never a page defect.
var mdxLoaderPlugins = []struct{ scope, name string }{
	{"", "remark-gfm"},
	{"@slorber", "remark-comment"},
}

// mdxProbePage is compiled before the real page, with the same plugins: an
// HTML comment only remark-comment lets through, and a table remark-gfm
// shapes. If this fails, the toolchain is at fault, not the page.
const mdxProbePage = "# probe\n\n<!-- an HTML comment only the loader's remark-comment extension lets through -->\n\n| Resource | Description |\n| --- | --- |\n| `provider:x` | a table remark-gfm shapes |\n"

// docsSitePackage finds one of the docs site's packages: a direct
// dependency under docs-site/node_modules, or pnpm's nested store. scope
// is the package's scope ("" for none) and name its name; "" when the
// package is not installed (or the test knob says so).
func docsSitePackage(scope, name string) string {
	if mdxCompilerAbsent.Load() {
		return ""
	}
	if hidden := mdxAbsentPackage.Load(); hidden != nil && *hidden == name {
		return ""
	}
	direct := filepath.Join(root, "docs-site", "node_modules", scope, name)
	if _, err := os.Stat(filepath.Join(direct, "package.json")); err == nil {
		return direct
	}
	store := name + "@*"
	if scope != "" {
		store = scope + "+" + store
	}
	nested, _ := filepath.Glob(filepath.Join(root, "docs-site", "node_modules", ".pnpm", store, "node_modules", scope, name))
	if len(nested) > 0 {
		return nested[0]
	}
	return ""
}

// mdxVerdict is what one run of the docs site's MDX compiler says. Exactly
// one field is set: a skip when the TOOLCHAIN is missing or cannot run
// (never a verdict on the page), or the failure when the compiler ran and
// the page could not be read, is rejected, or does not say what it must.
type mdxVerdict struct {
	skipReason string
	pageErr    string
}

// mdxCompile runs the docs site's compiler on one page, with the plugins
// Docusaurus's loader gives it, and judges only the page. The probe page
// comes FIRST, in the same run: any failure there (node absent, a package
// not installed, an import that cannot resolve) is a skip naming what to
// install. Every loader plugin is required by name before anything runs:
// an absent one is a skip too (a probe without a comment would pass
// without remark-comment, and the real page would then be rejected for
// its header comment). The page is read INSIDE the page's try (a missing
// page is the page's failure, never a skip), compiled, and its compiled
// code must carry every entry of mustSay verbatim. Exit codes: 3 = the
// probe failed (the toolchain), 2 = the page (unreadable, rejected, or
// wrong), 0 = compiled (the code on stdout). A rejection names the line
// and column the parser stopped at.
func mdxCompile(ctx context.Context, page string, mustSay ...string) mdxVerdict {
	node, err := exec.LookPath("node")
	if err != nil {
		return mdxVerdict{skipReason: "MDX compile: node is not on PATH (the docs site's compiler runs on node; `pnpm install` in docs-site installs the compiler itself)"}
	}
	if docsSitePackage("@mdx-js", "mdx") == "" {
		return mdxVerdict{skipReason: mdxMissingReason}
	}
	mdxAbs, err := filepath.Abs(docsSitePackage("@mdx-js", "mdx"))
	if err != nil {
		return mdxVerdict{skipReason: mdxMissingReason + " (" + err.Error() + ")"}
	}
	var plugins []string
	for _, pkg := range mdxLoaderPlugins {
		dir := docsSitePackage(pkg.scope, pkg.name)
		if dir == "" {
			return mdxVerdict{skipReason: "MDX compile: the docs site's " + pkg.name + " is not installed; `pnpm install` in docs-site installs it (@docusaurus/mdx-loader's plugin set, required to compile the page the way the docs build does)"}
		}
		abs, err := filepath.Abs(dir)
		if err != nil {
			return mdxVerdict{skipReason: "MDX compile: the docs site's " + pkg.name + ": " + err.Error()}
		}
		plugins = append(plugins, strconv.Quote(filepath.Join(abs, "index.js")))
	}
	pageAbs, err := filepath.Abs(page)
	if err != nil {
		return mdxVerdict{pageErr: "the page's path: " + err.Error()}
	}
	script := "import {compile} from " + strconv.Quote(filepath.Join(mdxAbs, "index.js")) + ";" +
		"import {readFile} from 'node:fs/promises';" +
		"const remarkPlugins = await Promise.all([" + strings.Join(plugins, ",") + "].map((p) => import(p).then((m) => m.default)));" +
		"try { await compile(" + strconv.Quote(mdxProbePage) + ", {format: 'mdx', remarkPlugins}); }" +
		"catch (e) { console.log('PROBE-FAILED: ' + String(e.message).split('\\n')[0]); process.exit(3); }" +
		"let source;" +
		"try { source = await readFile(process.argv.at(-1), 'utf8'); }" +
		"catch (e) { console.log('PAGE-UNREADABLE: ' + String(e.message).split('\\n')[0]); process.exit(2); }" +
		"let code;" +
		"try { code = String(await compile(source, {format: 'mdx', remarkPlugins})); }" +
		"catch (e) { console.log('PAGE-FAILED: ' + String(e.message) + ' (line ' + e.line + ', column ' + e.column + ')'); process.exit(2); }" +
		"process.stdout.write(code);"
	//nolint:gosec // the test's own toolchain: node from PATH, the docs site's compiler, the page under test
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", script, pageAbs)
	out, err := cmd.CombinedOutput()
	if err == nil {
		for _, want := range mustSay {
			if !strings.Contains(string(out), want) {
				return mdxVerdict{pageErr: "the compiled page does not carry `" + want + "` verbatim: MDX did not read it as the text the page says"}
			}
		}
		return mdxVerdict{}
	}
	if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 2 {
		return mdxVerdict{pageErr: strings.TrimSpace(string(out))}
	}
	return mdxVerdict{skipReason: mdxMissingReason + " (the probe could not run: " + firstLine(string(out)) + ")"}
}

// firstLine is a node error's first line, for a skip reason.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(s)
}

// mdxLegVerdict is the compile leg's ONE decision on a verdict: a skip
// naming what to install when the toolchain is absent (never a verdict
// on the page), the leg's failure when the page is at fault, nothing
// when it compiled. Because the decision lives here alone, the oracle of
// the leg itself (TestGeneratedReferenceMDXSkipsWhenTheToolchainIsAbsent)
// can run it as a subtest and read Skipped after t.Run returns: a skip
// is a skip, never a silent pass (law L4). A bare return in place of
// the t.Skip would pass the leg quietly wherever the toolchain is absent.
func mdxLegVerdict(t *testing.T, page string, v mdxVerdict) {
	t.Helper()
	if v.skipReason != "" {
		t.Skip(v.skipReason)
	}
	if v.pageErr != "" {
		t.Fatalf("%s does not compile as MDX (the page the docs site embeds; design 9.2): %s", page, v.pageErr)
	}
}

// The real compiler: the docs site's @mdx-js/mdx compiles what the
// generator emits now, with the loader's plugins, and the compiled page
// carries the names it is about, or the leg fails with the parser's own
// words and the line it stopped at. Skips, naming what to install, when
// the toolchain is not installed: that is not a verdict on the page. The
// scanner row above needs no toolchain and runs everywhere.
func TestGeneratedReferencesCompileAsMDX(t *testing.T) {
	dir := generateInto(t)
	for _, page := range generatedPages {
		t.Run(page.name, func(t *testing.T) {
			path := filepath.Join(dir, page.content)
			//nolint:gosec // the page the generator just wrote under the test's own root (t.TempDir), never a path from elsewhere
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("the generated page: %v", err)
			}
			mdxLegVerdict(t, page.content, mdxCompile(t.Context(), path, page.says(string(raw))...))
		})
	}
}

// --- the oracles of the oracle -------------------------------------------------

// plantedSlug is the mutant of law L4: a line carrying a bare <slug>,
// where MDX reads a JSX tag. It is planted on line 1 of a scratch copy,
// as a paragraph of its own, so both legs name line 1 for it.
const plantedSlug = "a bare <slug> in prose, where MDX reads a JSX tag"

// The mutant (law L4): the planted line in a SCRATCH COPY of each
// generated page reds the scanner naming the file and the line, and the
// compiler where the toolchain is installed (it skips, with its reason,
// where it is not) naming the line too. The generated page itself is
// never touched: the copy sits under the test's temp dir.
//
// The compiler half needs a page that itself compiles. The parser reports
// the first error it RAISES, and an unclosed tag is raised only at the end
// of the document, after every error the page already carries (measured:
// a <slug> on line 1 of a page with an <8hex> further down reports the
// <8hex>). So where the page does not compile, the planted line cannot be
// told apart and this oracle says so instead of guessing: that red is the
// compile leg's own (TestGeneratedReferencesCompileAsMDX) and names its
// line. The scanner half needs no such precondition: it lists every line.
func TestGeneratedReferenceOracleRedsOnABareSlug(t *testing.T) {
	dir := generateInto(t)
	for _, page := range generatedPages {
		t.Run(page.name, func(t *testing.T) {
			path := filepath.Join(dir, page.content)
			//nolint:gosec // the page the generator just wrote under the test's own root (t.TempDir), never a path from elsewhere
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("the generated page: %v", err)
			}
			mutant := plantedSlug + "\n\n" + string(raw)
			scratch := filepath.Join(t.TempDir(), page.name)
			//nolint:gosec // the test's own scratch copy (t.TempDir): the generated page with one planted line, never a path from elsewhere
			if err := os.WriteFile(scratch, []byte(mutant), 0o600); err != nil {
				t.Fatalf("the scratch copy: %v", err)
			}
			const plantedLine = 1
			bad := bareMdxMarkers(mutant)
			if len(bad) == 0 || bad[0] != plantedLine {
				t.Fatalf("the scanner let the bare <slug> on line %d through (its lines: %v)", plantedLine, bad)
			}
			t.Logf("the scanner's red on the scratch copy (its first line):\n  %s:%d: %s", page.content, bad[0], plantedSlug)

			if v := mdxCompile(t.Context(), path); v.skipReason != "" {
				t.Skipf("the compiler leg needs its toolchain, absent here: %s", v.skipReason)
			} else if v.pageErr != "" {
				t.Fatalf("the page itself does not compile (%s): until it does, the compiler's red on the scratch copy names the page's own line, not the planted one; that red is TestGeneratedReferencesCompileAsMDX's to report", v.pageErr)
			}
			v := mdxCompile(t.Context(), scratch)
			if v.pageErr == "" {
				t.Fatal("the compiler accepted the scratch copy: the bare <slug> did not red it")
			}
			t.Logf("the compiler's red on the scratch copy:\n  %s", v.pageErr)
			if !strings.Contains(v.pageErr, "(line "+strconv.Itoa(plantedLine)+",") {
				t.Fatalf("the compiler's red does not name the planted line %d: %s", plantedLine, v.pageErr)
			}
		})
	}
}

// probePage writes the probe page under the test's temp dir and returns
// its path: the page every toolchain accepts, for the knob cases.
func probePage(t *testing.T) string {
	t.Helper()
	page := filepath.Join(t.TempDir(), "probe.md")
	if err := os.WriteFile(page, []byte(mdxProbePage), 0o600); err != nil {
		t.Fatalf("the probe page: %v", err)
	}
	return page
}

// requireMDXToolchain is the knob oracles' gate: it runs the compiler leg
// unmodified on the probe page and, when that run skips for the
// toolchain, skips the oracle with the same reason. The knob cases need
// the toolchain to tell one package's absence apart from the compiler's
// (on a bare copy every knob case reads as "the compiler is missing",
// and an oracle asserting otherwise turns the gate red for the
// environment, the very class this row fixes). The page is the probe
// itself, so the knob cases need neither the binary nor a generated page.
func requireMDXToolchain(t *testing.T, page string) {
	t.Helper()
	if v := mdxCompile(t.Context(), page); v.skipReason != "" {
		t.Skip("the compiler leg's selective behaviour needs its toolchain, absent here: " + v.skipReason)
	}
}

// The skip path's oracle, every package: with the toolchain forced absent
// whole, or one loader plugin at a time, the compiler leg skips, naming
// the missing package and how to install it, and never reports a page
// defect (a plugin silently left out would fail the real page as
// "Unexpected character `!`", for its header comment). The probe page is
// pinned first, everywhere: it must carry an HTML comment and a table,
// the two plugins' ground; that needs no toolchain. The LEG's own
// skip-versus-pass is pinned next, everywhere too: the knob decides the
// verdict whatever is on disk, so a forced-absent verdict needs no
// toolchain to force. The knob cases run only where the toolchain is.
func TestGeneratedReferenceMDXSkipsWhenTheToolchainIsAbsent(t *testing.T) {
	if !strings.Contains(mdxProbePage, "<!--") || !strings.Contains(mdxProbePage, "| --- |") {
		t.Fatalf("the probe page must exercise both loader plugins (an HTML comment and a table): %q", mdxProbePage)
	}
	page := probePage(t)

	// The leg's decision, run as a subtest on each verdict (law L4).
	// Skipped is read after t.Run returns: it is false for a pass, so a
	// leg that returned quietly where it should skip (the mutant: t.Skip
	// replaced by a bare return) fails here, naming the law, while the
	// real leg, which the subtests never touch, still says skip.
	leg := func(name string, v mdxVerdict) *testing.T {
		var sub *testing.T
		t.Run(name, func(s *testing.T) {
			sub = s
			mdxLegVerdict(s, page, v)
		})
		return sub
	}
	mdxCompilerAbsent.Store(true)
	forced := mdxCompile(t.Context(), page)
	mdxCompilerAbsent.Store(false)
	if forced.pageErr != "" || forced.skipReason == "" {
		t.Fatalf("the knob forced the toolchain absent and the compile did not skip: %+v", forced)
	}
	if s := leg("a skip verdict skips the leg, never a silent pass", forced); s == nil || !s.Skipped() {
		t.Fatalf("law L4: the compile leg on a forced-absent verdict did not skip (Skipped() read after the subtest returned): mdxLegVerdict must reach t.Skip; a bare return there passes silently wherever the toolchain is absent")
	}
	if s := leg("a compiled verdict passes the leg, neither skipped nor failed", mdxVerdict{}); s == nil || s.Skipped() || s.Failed() {
		t.Fatalf("law L4: the compile leg on a compiled verdict skipped or failed: an oracle that always skips judges nothing")
	}

	requireMDXToolchain(t, page)
	mdxCompilerAbsent.Store(true)
	v := mdxCompile(t.Context(), page)
	mdxCompilerAbsent.Store(false)
	if v.pageErr != "" || !strings.Contains(v.skipReason, "@mdx-js/mdx") || !strings.Contains(v.skipReason, "pnpm install") {
		t.Fatalf("no toolchain at all: a skip naming the compiler and its install, never a page defect: %+v", v)
	}
	for _, pkg := range mdxLoaderPlugins {
		mdxAbsentPackage.Store(&pkg.name)
		v := mdxCompile(t.Context(), page)
		mdxAbsentPackage.Store(nil)
		if v.pageErr != "" || !strings.Contains(v.skipReason, pkg.name) || !strings.Contains(v.skipReason, "pnpm install") {
			t.Fatalf("%s absent: a skip naming it and its install, never a page defect: %+v", pkg.name, v)
		}
	}
}

// A missing page is the page's failure, never a skip (the read sitting
// outside the page's try used to exit node with 1, and the leg skipped as
// if the toolchain were absent). Where the toolchain itself is absent,
// the missing page skips for that, rightly; so the oracle runs only where
// the unmodified run did not skip.
func TestGeneratedReferenceMDXMissingPageFails(t *testing.T) {
	requireMDXToolchain(t, probePage(t))
	v := mdxCompile(t.Context(), filepath.Join(t.TempDir(), "absent.md"))
	if v.skipReason != "" || v.pageErr == "" || !strings.Contains(v.pageErr, "PAGE-UNREADABLE") {
		t.Fatalf("a missing page fails the leg; it is not a toolchain matter: %+v", v)
	}
}
