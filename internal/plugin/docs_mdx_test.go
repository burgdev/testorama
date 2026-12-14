package plugin

// docs_mdx_test.go — the generated reference must COMPILE as MDX, and
// compile to the text it says (P-11 and P-14, the docs lane's findings):
// docs-site builds the page with Docusaurus, whose MDX reads a bare `<…>`
// outside a code span or a fence as a JSX tag, and a bare `{…}` as a
// JavaScript expression. A type shape like plugin:<slug> in a capability
// description failed the whole docs build ("Expected a closing tag for
// <slug>"); a regex like {1,32} in a description silently rendered as
// "32". The drift test checks that names are present, not that the page
// compiles or what it says, so every gate stayed green.
//
// Two rows, plus the oracles of the compiler row's own skip logic:
//   - a scanner: no bare `<`, `{` or `}` outside a code span, a fence or an
//     HTML comment (needs no toolchain; runs everywhere);
//   - the real compiler: the docs site's own @mdx-js/mdx on the real page
//     with the plugins Docusaurus's loader gives it (core MDX rejects
//     EVERY HTML comment, including this page's two header ones;
//     @docusaurus/mdx-loader adds @slorber/remark-comment, a micromark
//     extension that lets `<!-- -->` parse and strips it, beside GFM), and
//     the compiled page must carry the generation regex `{1,32}` verbatim.
//   The compiler half skips, naming what to install, when its toolchain is
//     missing (an archive copy, a CI job without the docs site's
//     dependencies) and never reads a missing package or a missing page as
//     a verdict on the page; both halves of that split are pinned below.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// referencePath is the generated page, relative to this package.
const referencePath = "../../docs-site/docs/reference/plugins.md"

// bareMdxMarkers returns the 1-based lines of a markdown page on which a
// `<`, `{` or `}` sits outside an inline code span, a fenced block or an
// HTML comment: where MDX would read the first as a JSX tag and the other
// two as a JavaScript expression (a regex's {1,32} rendered as "32", P-14).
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

// The scanner: no bare `<`, `{` or `}` anywhere MDX would read it.
func TestProtocolReferenceHasNoBareMarkers(t *testing.T) {
	raw, err := os.ReadFile(referencePath)
	if err != nil {
		t.Fatalf("generated reference missing (%s): %v; run `go generate ./internal/plugin`", referencePath, err)
	}
	if bad := bareMdxMarkers(string(raw)); len(bad) > 0 {
		lines := strings.Split(string(raw), "\n")
		var where []string
		for _, n := range bad {
			if n <= len(lines) {
				where = append(where, strings.TrimSpace(lines[n-1]))
			}
		}
		t.Fatalf("%d line(s) carry a bare '<', '{' or '}' outside code, where MDX reads a JSX tag or a JavaScript expression:\n  %s", len(bad), strings.Join(where, "\n  "))
	}
}

// Two TEST knobs: forced, the docs site's packages look uninstalled
// whatever is on disk, so the compiler half's skip paths can be exercised
// on a machine that has the toolchain (their own oracles, below).
// mdxCompilerAbsent hides every package; mdxAbsentPackage, when set, hides
// the one package it names ("mdx" for @mdx-js/mdx, "remark-gfm",
// "@slorber/remark-comment").
var (
	mdxCompilerAbsent atomic.Bool
	mdxAbsentPackage  atomic.Pointer[string]
)

// mdxMissingReason is the compiler half's skip when the docs site's MDX
// toolchain is not installed: what is missing, and how to install it.
const mdxMissingReason = "MDX compile: the docs site's @mdx-js/mdx is not installed; `pnpm install` in docs-site installs it (frozen lockfile; about 2 GB, a minute or two)"

// mdxLoaderPlugins are the remark plugins @docusaurus/mdx-loader gives its
// compiler beside core MDX: GFM for the tables, and the comment extension
// without which every HTML comment is a parse error. Each is REQUIRED: the
// probe page below exercises both, and an absent one is a skip naming it,
// never a page defect (P-15b).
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
	direct := filepath.Join("..", "..", "docs-site", "node_modules", scope, name)
	if _, err := os.Stat(filepath.Join(direct, "package.json")); err == nil {
		return direct
	}
	store := name + "@*"
	if scope != "" {
		store = scope + "+" + store
	}
	nested, _ := filepath.Glob(filepath.Join("..", "..", "docs-site", "node_modules", ".pnpm", store, "node_modules", scope, name))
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
// the header comments: P-15b). The page is read INSIDE the page's try
// (a missing page is the page's failure, never a skip: P-15a), compiled,
// and its compiled code must carry the generation regex `{1,32}` verbatim
// (P-14: with the braces bare, MDX read them as a JavaScript expression
// and the page said "32"). Exit codes: 3 = the probe failed (the
// toolchain), 2 = the page (unreadable, rejected, or wrong), 0 = compiled
// (the code on stdout).
func mdxCompile(ctx context.Context, page string) mdxVerdict {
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
		"catch (e) { console.log('PAGE-FAILED: ' + String(e.message)); process.exit(2); }" +
		"process.stdout.write(code);"
	//nolint:gosec // the test's own toolchain: node from PATH, the docs site's compiler, the page under test
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", script, pageAbs)
	out, err := cmd.CombinedOutput()
	if err == nil {
		if !strings.Contains(string(out), "{1,32}") {
			return mdxVerdict{pageErr: "the compiled page does not carry the generation regex `{1,32}` verbatim: MDX read the bare braces as a JavaScript expression (P-14)"}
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

// The real compiler: the docs site's @mdx-js/mdx compiles the page with
// the loader's plugins, and the compiled code carries `{1,32}` verbatim,
// or the row fails with the parser's own words. Skips, naming what to
// install, when the toolchain is not installed: that is not a verdict on
// the page. The scanner row above needs no toolchain and runs everywhere.
func TestProtocolReferenceCompilesAsMDX(t *testing.T) {
	v := mdxCompile(t.Context(), referencePath)
	if v.skipReason != "" {
		t.Skip(v.skipReason)
	}
	if v.pageErr != "" {
		t.Fatalf("the generated reference does not compile as MDX (Docusaurus fails the docs build on it): %s", v.pageErr)
	}
}

// requireMDXToolchain is the knob oracles' gate: it runs the compiler row
// unmodified and, when that run skips for the toolchain, skips the oracle
// with the same reason. The knob cases need the toolchain to tell one
// package's absence apart from the compiler's (P-16: on a bare copy every
// knob case reads as "the compiler is missing", and an oracle asserting
// otherwise turns the gate red for the environment, the very class this
// row fixes). A page failure of the unmodified run is the row's own to
// report and does not gate the knob cases.
func requireMDXToolchain(t *testing.T) {
	t.Helper()
	if v := mdxCompile(t.Context(), referencePath); v.skipReason != "" {
		t.Skip("the compiler row's selective behaviour needs its toolchain, absent here: " + v.skipReason)
	}
}

// The skip path's oracle, every package: with the toolchain forced absent
// whole, or one loader plugin at a time, the compiler half skips, naming
// the missing package and how to install it, and never reports a page
// defect (P-15b: a plugin silently left out used to fail the real page as
// "Unexpected character `!`"). The probe page is pinned first, everywhere:
// it must carry an HTML comment and a table, the two plugins' ground; that
// needs no toolchain. The knob cases run only where the toolchain is.
func TestProtocolReferenceMDXSkipsWhenTheToolchainIsAbsent(t *testing.T) {
	if !strings.Contains(mdxProbePage, "<!--") || !strings.Contains(mdxProbePage, "| --- |") {
		t.Fatalf("the probe page must exercise both loader plugins (an HTML comment and a table): %q", mdxProbePage)
	}
	requireMDXToolchain(t)
	mdxCompilerAbsent.Store(true)
	v := mdxCompile(t.Context(), referencePath)
	mdxCompilerAbsent.Store(false)
	if v.pageErr != "" || !strings.Contains(v.skipReason, "@mdx-js/mdx") || !strings.Contains(v.skipReason, "pnpm install") {
		t.Fatalf("no toolchain at all: a skip naming the compiler and its install, never a page defect: %+v", v)
	}
	for _, pkg := range mdxLoaderPlugins {
		mdxAbsentPackage.Store(&pkg.name)
		v := mdxCompile(t.Context(), referencePath)
		mdxAbsentPackage.Store(nil)
		if v.pageErr != "" || !strings.Contains(v.skipReason, pkg.name) || !strings.Contains(v.skipReason, "pnpm install") {
			t.Fatalf("%s absent: a skip naming it and its install, never a page defect: %+v", pkg.name, v)
		}
	}
}

// A missing page is the page's failure, never a skip (P-15a: the read sat
// outside the page's try, node exited 1, and the row skipped as if the
// toolchain were absent). Where the toolchain itself is absent, the
// missing page skips for that, rightly; so the oracle runs only where the
// row's unmodified run did not skip (P-16).
func TestProtocolReferenceMDXMissingPageFails(t *testing.T) {
	requireMDXToolchain(t)
	v := mdxCompile(t.Context(), filepath.Join(t.TempDir(), "absent.md"))
	if v.skipReason != "" || v.pageErr == "" || !strings.Contains(v.pageErr, "PAGE-UNREADABLE") {
		t.Fatalf("a missing page fails the row; it is not a toolchain matter: %+v", v)
	}
}
