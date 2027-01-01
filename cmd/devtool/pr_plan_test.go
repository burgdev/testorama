package main

// pr_plan_test.go: THE PINS OF THE PULL REQUEST'S CI SHAPE (openspec
// add-pr-workflow, R6 and R7). scripts/pr-plan.sh runs DIRECTLY in scratch
// repositories, on a merge commit as GitHub checks one out; a journey leg runs
// through the real scripts/journey-shards.sh with its fakes; the `ci`
// aggregator's step runs as ci.yaml states it; and the source readers are read
// from this tree's own test files.
//
// THE SOURCE READERS are the Go tests that read a file outside their own
// package: scripts/pr-plan.sh lists them by name, and the reader below finds
// them, so a new one cannot stay off the list. A declaration of a package's
// test files reads outside when it holds a path that climbs out of the package
// to something that exists, a filepath.Join that climbs from the working
// directory, a walk up to go.mod, or `git rev-parse --show-toplevel`; and so
// does every declaration that names one that does (a helper, a constant, a
// method; TestMain taints every test of its package).
//
// NAMED MUTANTS, each red here: M1 a changed package dropped; M2 the server
// shards off on a Go change; M3 the last push's diff read instead of the whole
// pull request's; M4 a rename read without its source; M5 an unreadable diff
// answers light; M6 a touched journey file left out; M7 web/src with no file
// passes; M8 touch-floors unfiltered passes; M9 `skipped` accepted for a
// selected leg; M10 a journey leg missing from `needs`; M25 a reader dropped
// from the list; M26 DEVELOPMENT.md answered light with no reader leg; M27
// scale dealt to a leg; M28 a filter matching nothing passes; M29 a filter
// narrows its neighbour; M30 the viewer-cookie files dealt to a seeded world;
// M35 the diff taken from main's tip to the pull request's head; M38
// demo-seed.sh, or a Go file alone, changed with a journey named, and no
// journey leg.
import (
	"encoding/json"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type readerDecl struct {
	names  []string // the names others reach it by
	test   string   // set for a Test, Fuzz or Example function
	node   ast.Node
	direct bool
}

// sourceReaders answers the readers of the tree at root, package directory to
// test names, and the root's *.md files a test names.
func sourceReaders(t *testing.T, root string) (readers map[string][]string, markdown []string) {
	t.Helper()
	rootMD := map[string]bool{}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			rootMD[e.Name()] = true
		}
	}
	dirs := map[string][]string{}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", "testdata", "vendor", "_work":
				return filepath.SkipDir
			}
			if rel != "." {
				if strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
					return filepath.SkipDir // its own module: no leg of ./... holds it
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		// a file the default build leaves out runs in no plain `go test`
		ok, err := build.Default.MatchFile(filepath.Dir(path), d.Name())
		if err != nil || !ok {
			return err
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		dirs[dir] = append(dirs[dir], path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	readers = map[string][]string{}
	named := map[string]bool{}
	for dir, files := range dirs {
		fset := token.NewFileSet()
		var decls []*readerDecl
		for _, path := range files {
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			decls = append(decls, readerDecls(file)...)
		}
		tainted := map[string]bool{}
		done := map[*readerDecl]bool{}
		for _, d := range decls {
			var md []string
			d.direct, md = readsOutside(root, dir, d.node)
			for _, name := range md {
				named[name] = true
			}
		}
		for again := true; again; {
			again = false
			for _, d := range decls {
				if done[d] || (!d.direct && !namesOne(d.node, tainted)) {
					continue
				}
				done[d], again = true, true
				for _, name := range d.names {
					tainted[name] = true
				}
			}
		}
		for _, d := range decls {
			if d.test != "" && (done[d] || tainted["TestMain"]) {
				readers[dir] = append(readers[dir], d.test)
			}
		}
		sort.Strings(readers[dir])
	}
	for name := range named {
		markdown = append(markdown, name)
	}
	sort.Strings(markdown)
	return readers, markdown
}

// readerDecls splits a file into its top-level declarations.
func readerDecls(file *ast.File) []*readerDecl {
	var decls []*readerDecl
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			out := &readerDecl{node: d}
			name := d.Name.Name
			switch {
			case d.Recv != nil:
				out.names = []string{"." + name}
			case name == "TestMain":
				out.names = []string{name}
			default:
				out.names = []string{name}
				for _, prefix := range []string{"Test", "Fuzz", "Example"} {
					if strings.HasPrefix(name, prefix) {
						out.test = name
					}
				}
			}
			decls = append(decls, out)
		case *ast.GenDecl:
			if d.Tok != token.CONST && d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				value, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				out := &readerDecl{node: value}
				for _, id := range value.Names {
					if id.Name != "_" {
						out.names = append(out.names, id.Name)
					}
				}
				decls = append(decls, out)
			}
		}
	}
	return decls
}

func stringLit(n ast.Node) (string, bool) {
	lit, ok := n.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(lit.Value)
	return v, err == nil
}

// climbsOut reports whether rel, read from the package directory, names
// something of the tree that lies outside that directory.
func climbsOut(root, dir, rel string) bool {
	pkg := filepath.Join(root, dir)
	to := filepath.Join(pkg, filepath.FromSlash(rel))
	inTree, err := filepath.Rel(root, to)
	if err != nil || strings.HasPrefix(inTree, "..") {
		return false
	}
	inPkg, err := filepath.Rel(pkg, to)
	if err != nil || !strings.HasPrefix(inPkg, "..") {
		return false
	}
	_, err = os.Stat(to)
	return err == nil
}

// upOnly reports whether a path only climbs: where a `go build` is run from.
func upOnly(rel string) bool {
	for _, part := range strings.Split(filepath.ToSlash(filepath.Clean(rel)), "/") {
		if part != ".." {
			return false
		}
	}
	return true
}

// readsOutside reads one declaration: whether it reads outside its package,
// and the root's *.md files it reads (a name that resolves to the root, or a
// bare name beside a climb to the root). A climb made to `go build` another
// package (to the directory the build runs from) compiles it as an import
// does: the plan's folder rule and main's battery hold that, so it is no read.
func readsOutside(root, dir string, node ast.Node) (reads bool, markdown []string) {
	var paths, bare []string
	isRootMD := func(name string) bool {
		if !strings.HasSuffix(name, ".md") || strings.ContainsAny(name, "/\\") {
			return false
		}
		_, err := os.Stat(filepath.Join(root, name))
		return err == nil
	}
	var found, getwd, goMod, climbs, builds bool
	ast.Inspect(node, func(n ast.Node) bool {
		if v, ok := stringLit(n); ok {
			switch {
			case strings.HasPrefix(v, "../"):
				paths = append(paths, v)
			case v == "--show-toplevel":
				found = true
			case v == "go.mod":
				goMod = true
			case v == "build":
				builds = true
			case isRootMD(v):
				bare = append(bare, v)
			}
			return true
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		from, ok := sel.X.(*ast.Ident)
		if !ok {
			return true
		}
		if from.Name == "os" && sel.Sel.Name == "Getwd" {
			getwd = true
		}
		if sel.Sel.Name != "Join" || (from.Name != "filepath" && from.Name != "path") {
			return true
		}
		var lead []string
		for _, arg := range call.Args {
			v, ok := stringLit(arg)
			if !ok {
				break
			}
			lead = append(lead, v)
		}
		if len(lead) > 0 && strings.HasPrefix(lead[0], "..") {
			paths = append(paths, filepath.Join(lead...))
		}
		for _, arg := range call.Args {
			if v, ok := stringLit(arg); ok && v == ".." {
				climbs = true
			}
		}
		return true
	})
	toRoot := false
	for _, p := range paths {
		if !climbsOut(root, dir, p) || (builds && upOnly(p)) {
			continue
		}
		found = true
		to := filepath.Join(root, dir, filepath.FromSlash(p))
		if to == filepath.Clean(root) {
			toRoot = true
		} else if filepath.Dir(to) == filepath.Clean(root) && isRootMD(filepath.Base(to)) {
			markdown = append(markdown, filepath.Base(to))
		}
	}
	if toRoot {
		markdown = append(markdown, bare...)
	}
	return found || (getwd && !builds && (goMod || climbs)), markdown
}

// namesOne reports whether node names a tainted declaration of its package: a
// package-level identifier, or a method by its name. A local of the same name
// is not the package's declaration.
func namesOne(node ast.Node, tainted map[string]bool) bool {
	local := localNames(node)
	found := false
	var walk func(ast.Node) bool
	walk = func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if tainted["."+x.Sel.Name] {
				found = true
			}
			ast.Inspect(x.X, walk)
			return false
		case *ast.Ident:
			if tainted[x.Name] && !local[x.Name] {
				found = true
			}
		}
		return true
	}
	ast.Inspect(node, walk)
	return found
}

// localNames is what a declaration declares inside itself.
func localNames(node ast.Node) map[string]bool {
	local := map[string]bool{}
	add := func(exprs ...ast.Expr) {
		for _, e := range exprs {
			if id, ok := e.(*ast.Ident); ok {
				local[id.Name] = true
			}
		}
	}
	addNames := func(ids []*ast.Ident) {
		for _, id := range ids {
			local[id.Name] = true
		}
	}
	fn, ok := node.(*ast.FuncDecl)
	if !ok {
		return local
	}
	ast.Inspect(fn, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			if x.Tok == token.DEFINE {
				add(x.Lhs...)
			}
		case *ast.RangeStmt:
			if x.Tok == token.DEFINE {
				add(x.Key, x.Value)
			}
		case *ast.ValueSpec:
			addNames(x.Names)
		case *ast.Field:
			addNames(x.Names)
		}
		return true
	})
	return local
}

// ── the plan on scratch repositories ─────────────────────────────────────

type planRepo struct{ *fastPathRepo }

// newPlanRepo is a small module with the plan's two scripts: a heavy package,
// the server, two sweep packages and a command; internal/b's tests name
// deploy/, the server's name schemas/.
func newPlanRepo(t *testing.T) planRepo {
	t.Helper()
	for _, tool := range []string{"bash", "git", "go", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("pr-plan pin: %s is not on PATH (%v)", tool, err)
		}
	}
	r := planRepo{newFastPathRepo(t)}
	r.git("checkout", "-q", "-B", "main")
	for _, script := range []string{"pr-plan.sh", "go-sweep-shard.sh"} {
		r.writeFile("scripts/"+script, readText(t, "../../scripts/"+script))
	}
	r.writeFile("go.mod", "module example.test/m\n\ngo 1.24\n")
	r.writeFile("scripts/test-heavy.txt", "# the heavy rows\n\n# slow\ninternal/heavy 25m\n")
	for _, pkg := range []string{"internal/a", "internal/b", "internal/c", "internal/heavy", "internal/server", "cmd/tool"} {
		name := filepath.Base(pkg)
		r.writeFile(pkg+"/"+name+".go", "package "+name+"\n")
		r.writeFile(pkg+"/"+name+"_test.go", "package "+name+"\n")
	}
	r.writeFile("internal/b/chart_test.go", "package b\n\nconst chart = \"../../deploy/chart.yaml\"\n")
	r.writeFile("internal/server/schema_test.go", "package server\n\nvar schemas = []string{\"..\", \"..\", \"schemas\"}\n")
	for path, body := range map[string]string{
		"internal/a/testdata/x.json":         "{}\n",
		"internal/a/migrations/1.sql":        "select 1;\n",
		"deploy/chart.yaml":                  "a: 1\n",
		"schemas/config.json":                "{}\n",
		"justfile":                           "x:\n",
		".github/workflows/ci.yaml":          "name: ci\n",
		"DEVELOPMENT.md":                     "# dev\n",
		"README.md":                          "# readme\n",
		"_typos.toml":                        "\n",
		"web/src/App.vue":                    "<template/>\n",
		"web/scripts/demo-seed.sh":           "true\n",
		"web/tests/journey/helpers.ts":       "export {}\n",
		"openspec/changes/old/pr-checks.txt": "a.e2e.ts\n",
	} {
		r.writeFile(path, body)
	}
	// sizes, largest first: touch-floors, then f, e, d, c, b, a
	for i, name := range []string{"a", "b", "c", "d", "e", "f", "touch-floors", "touch-floors-settings", "scale", "viewerCookie", "viewerCookieLoop"} {
		r.writeFile("web/tests/journey/"+name+".e2e.ts", strings.Repeat("// cell\n", i+1))
	}
	r.commitAll("base")
	return r
}

// merge makes the commit GitHub checks out: the branch merged onto main.
func (r planRepo) merge() {
	r.t.Helper()
	r.git("checkout", "-q", "main")
	r.git("merge", "-q", "--no-ff", "-m", "merge", "pr")
}

// pr is a pull request of one commit that changes the paths.
func (r planRepo) pr(paths ...string) {
	r.t.Helper()
	r.git("checkout", "-q", "-B", "pr", "main")
	for _, path := range paths {
		r.touch(path)
	}
	r.commitAll("change")
	r.merge()
}

// touch edits a path: a Go file stays one go can list.
func (r planRepo) touch(path string) {
	r.t.Helper()
	if strings.HasSuffix(path, ".go") {
		r.writeFile(path, readOr(filepath.Join(r.dir, path))+"// changed\n")
		return
	}
	r.writeFile(path, "changed\n")
}

// plan runs the script on the checked out commit.
func (r planRepo) plan(env ...string) (map[string]string, string, error) {
	r.t.Helper()
	cmd := exec.Command("bash", "scripts/pr-plan.sh")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "EVENT_NAME=pull_request", "RUN=true", "GOWORK=off", "SWEEP_PACKAGES=")
	cmd.Env = append(cmd.Env, env...)
	var errOut strings.Builder
	cmd.Stderr = &errOut
	out, err := cmd.Output()
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if key, value, ok := strings.Cut(line, "="); ok {
			got[key] = value
		}
	}
	return got, errOut.String(), err
}

// sweepOf is the packages the planned shards run, as the sweep step reads them.
func (r planRepo) sweepOf(got map[string]string) []string {
	r.t.Helper()
	var shards []int
	if err := json.Unmarshal([]byte(got["sweep_shards"]), &shards); err != nil {
		r.t.Fatalf("sweep_shards %q: %v", got["sweep_shards"], err)
	}
	var pkgs []string
	for _, shard := range shards {
		cmd := exec.Command("bash", "scripts/go-sweep-shard.sh", strconv.Itoa(shard), "6") //nolint:gosec // G204: as above
		cmd.Dir = r.dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "SWEEP_PACKAGES="+got["sweep_packages"])
		out, err := cmd.Output()
		if err != nil {
			r.t.Fatalf("go-sweep-shard.sh %d: %v", shard, err)
		}
		mine := strings.Fields(string(out))
		// a narrowed deal starts no empty shard
		if len(mine) == 0 && got["sweep_packages"] != "" {
			r.t.Errorf("shard %d is started and holds no package", shard)
		}
		for _, p := range mine {
			pkgs = append(pkgs, strings.TrimPrefix(p, "example.test/m/"))
		}
	}
	sort.Strings(pkgs)
	return pkgs
}

// legs is what a plan selected, in one line.
func (r planRepo) legs(got map[string]string) string {
	r.t.Helper()
	var on []string
	for _, key := range []string{"web", "readers", "server", "dogfood"} {
		switch got[key] {
		case "true":
			on = append(on, key)
		case "false":
		default:
			r.t.Errorf("%s = %q, want true or false", key, got[key])
		}
	}
	if got["has_sweep"] == "true" {
		on = append(on, "sweep:"+strings.Join(r.sweepOf(got), ","))
	}
	if got["has_heavy"] == "true" {
		on = append(on, "heavy:"+got["heavy_json"])
	}
	if got["has_journeys"] == "true" {
		on = append(on, "journeys")
	}
	return strings.Join(on, " ")
}

const (
	goLegs  = "web readers server dogfood"
	allGo   = goLegs + ` sweep:cmd/tool,internal/a,internal/b,internal/c heavy:["internal/heavy"]`
	unknown = goLegs + ` sweep:cmd/tool,internal/a,internal/b,internal/c heavy:["internal/heavy"]`
)

// TestPRPlanRows: R6's table, row by row.
func TestPRPlanRows(t *testing.T) {
	for name, row := range map[string]struct {
		paths []string
		want  string
	}{
		"the light set":                {[]string{"openspec/changes/x/proposal.md", "_work/brief.md", "docs/n.md", "README.md"}, ""},
		"a root *.md a Go test reads":  {[]string{"DEVELOPMENT.md"}, "readers"},
		"a root file that is no md":    {[]string{"_typos.toml"}, "web readers"},
		"a view":                       {[]string{"web/package.json"}, "web readers"},
		"a Go package":                 {[]string{"internal/a/a.go"}, goLegs + " sweep:internal/a"},
		"a command":                    {[]string{"cmd/tool/tool.go"}, goLegs + " sweep:cmd/tool"},
		"testdata under internal":      {[]string{"internal/a/testdata/x.json"}, goLegs + " sweep:internal/a"},
		"a SQL file":                   {[]string{"internal/a/migrations/1.sql"}, goLegs + " sweep:internal/a"},
		"a heavy row":                  {[]string{"internal/heavy/heavy.go"}, goLegs + ` heavy:["internal/heavy"]`},
		"the server":                   {[]string{"internal/server/server.go"}, goLegs},
		"a folder a package names":     {[]string{"deploy/chart.yaml"}, "web readers sweep:internal/b"},
		"a folder the server names":    {[]string{"schemas/config.json"}, "web readers server"},
		"go.mod":                       {[]string{"go.mod.new", "go.sum"}, allGo},
		"the justfile":                 {[]string{"justfile"}, allGo},
		"ci.yaml":                      {[]string{".github/workflows/ci.yaml"}, allGo},
		"the heavy manifest's comment": {[]string{"scripts/go-sweep-shard.sh.d", "scripts/server-slow-it.txt"}, allGo},
		"a viewer-cookie file":         {[]string{"web/tests/journey/viewerCookie.e2e.ts"}, "web readers dogfood"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newPlanRepo(t)
			r.pr(row.paths...)
			got, errOut, err := r.plan()
			if err != nil {
				t.Fatalf("pr-plan.sh: %v\n%s", err, errOut)
			}
			if legs := r.legs(got); legs != row.want {
				t.Errorf("%v selects %q, want %q\n%s", row.paths, legs, row.want, errOut)
			}
		})
	}
}

// TestPRPlanWholeDiff: what the squash will change on main, and nothing else.
func TestPRPlanWholeDiff(t *testing.T) {
	check := func(t *testing.T, r planRepo, want string, env ...string) {
		t.Helper()
		got, errOut, err := r.plan(env...)
		if err != nil {
			t.Fatalf("pr-plan.sh: %v\n%s", err, errOut)
		}
		if legs := r.legs(got); legs != want {
			t.Errorf("selects %q, want %q\n%s", legs, want, errOut)
		}
	}
	t.Run("a Go change under a later docs commit", func(t *testing.T) {
		r := newPlanRepo(t)
		r.git("checkout", "-q", "-B", "pr", "main")
		r.writeFile("internal/a/a.go", "package a // changed\n")
		r.commitAll("code")
		r.writeFile("docs/n.md", "note\n")
		r.commitAll("docs")
		r.merge()
		check(t, r, goLegs+" sweep:internal/a")
	})
	t.Run("main moved go.mod after the branch was cut", func(t *testing.T) {
		r := newPlanRepo(t)
		r.git("checkout", "-q", "-B", "pr", "main")
		r.writeFile("web/package.json", "{}\n")
		r.commitAll("view")
		r.git("checkout", "-q", "main")
		r.writeFile("go.mod", "module example.test/m\n\ngo 1.25\n")
		r.writeFile("internal/c/c.go", "package c // main's\n")
		r.commitAll("main moves")
		r.merge()
		check(t, r, "web readers")
	})
	t.Run("a Go file renamed into docs", func(t *testing.T) {
		r := newPlanRepo(t)
		r.git("checkout", "-q", "-B", "pr", "main")
		r.writeFile("docs/keep.md", "\n")
		r.git("mv", "internal/a/a.go", "docs/a.go")
		r.commitAll("move")
		r.merge()
		check(t, r, goLegs+" sweep:internal/a")
	})
	t.Run("a commit that is no merge", func(t *testing.T) {
		r := newPlanRepo(t)
		r.writeFile("docs/n.md", "note\n")
		r.commitAll("docs")
		check(t, r, unknown)
	})
	t.Run("no first parent to read", func(t *testing.T) {
		r := newPlanRepo(t)
		r.git("checkout", "-q", "--orphan", "lone")
		r.commitAll("lone")
		check(t, r, unknown)
	})
	t.Run("the fast path's light push", func(t *testing.T) {
		r := newPlanRepo(t)
		r.pr("internal/a/a.go")
		check(t, r, "", "RUN=false")
	})
}

// ── the journeys ─────────────────────────────────────────────────────────

const journeyDir = "web/tests/journey/"

type planLeg struct {
	Number int    `json:"number"`
	Lines  string `json:"lines"`
}

// journeys runs the plan on a pull request that changes the paths and states
// checks (when not empty); it answers the legs' lines and the plan's failure.
func journeys(t *testing.T, checks string, paths ...string) (legs []planLeg, dogfood bool, errOut string, err error) {
	t.Helper()
	r := newPlanRepo(t)
	if checks != "" {
		r.git("checkout", "-q", "-B", "pr", "main")
		for _, path := range paths {
			r.touch(path)
		}
		r.writeFile("openspec/changes/x/pr-checks.txt", checks)
		r.commitAll("change")
		r.merge()
	} else {
		r.pr(paths...)
	}
	got, errOut, err := r.plan()
	if err != nil {
		return nil, false, errOut, err
	}
	if e := json.Unmarshal([]byte(got["journeys_json"]), &legs); e != nil {
		t.Fatalf("journeys_json %q: %v", got["journeys_json"], e)
	}
	if (got["has_journeys"] == "true") != (len(legs) > 0) {
		t.Errorf("has_journeys = %s with %d legs", got["has_journeys"], len(legs))
	}
	return legs, got["dogfood"] == "true", errOut, nil
}

func readOr(path string) string {
	b, _ := os.ReadFile(path) //nolint:gosec // G304: a file of the test's own scratch repository
	return string(b)
}

func legLines(legs []planLeg) []string {
	var lines []string
	for _, leg := range legs {
		lines = append(lines, strings.Split(leg.Lines, "\n")...)
	}
	sort.Strings(lines)
	return lines
}

// TestPRPlanJourneys: the touched and the named files, the filter, the files
// that select no leg.
func TestPRPlanJourneys(t *testing.T) {
	for name, row := range map[string]struct {
		checks string
		paths  []string
		want   []string
	}{
		"a touched file and a named one": {"b.e2e.ts\n", []string{journeyDir + "a.e2e.ts"}, []string{"a.e2e.ts", "b.e2e.ts"}},
		"a view with a named file":       {"# the proof\n\nc.e2e.ts\n", []string{"web/src/App.vue"}, []string{"c.e2e.ts"}},
		"none, with its reason":          {"none: a comment only\n", []string{"web/src/App.vue"}, nil},
		"a filter":                       {"touch-floors.e2e.ts :: Test runs\na.e2e.ts\n", []string{"web/src/App.vue"}, []string{"a.e2e.ts", "touch-floors.e2e.ts :: Test runs"}},
		"a touched file under a filter":  {"touch-floors.e2e.ts :: Test runs\n", []string{journeyDir + "touch-floors.e2e.ts"}, []string{"touch-floors.e2e.ts :: Test runs"}},
		"scale is run by hand":           {"scale.e2e.ts\na.e2e.ts\n", []string{"web/src/App.vue"}, []string{"a.e2e.ts"}},
		"the viewer-cookie files":        {"viewerCookie.e2e.ts\nviewerCookieLoop.e2e.ts\n", []string{"web/src/App.vue"}, nil},
		"demo-seed.sh with a name":       {"a.e2e.ts\n", []string{"web/scripts/demo-seed.sh"}, []string{"a.e2e.ts"}},
		"a Go file alone with a name":    {"a.e2e.ts\n", []string{"internal/a/a.go"}, []string{"a.e2e.ts"}},
		"a shared file with a name":      {"a.e2e.ts\n", []string{journeyDir + "helpers.ts"}, []string{"a.e2e.ts"}},
		"a Go file alone, nothing named": {"", []string{"internal/a/a.go"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			legs, dogfood, errOut, err := journeys(t, row.checks, row.paths...)
			if err != nil {
				t.Fatalf("pr-plan.sh: %v\n%s", err, errOut)
			}
			if got := legLines(legs); !slices.Equal(got, row.want) {
				t.Errorf("the legs run %q, want %q\n%s", got, row.want, errOut)
			}
			if name == "the viewer-cookie files" && !dogfood {
				t.Errorf("the viewer-cookie files do not select e2e-dogfood")
			}
			if name == "scale is run by hand" && !strings.Contains(errOut, "run by hand") {
				t.Errorf("the plan does not say scale is run by hand:\n%s", errOut)
			}
		})
	}
}

// TestPRPlanJourneyReds: the plan fails, naming the cure.
func TestPRPlanJourneyReds(t *testing.T) {
	for name, row := range map[string]struct {
		checks string
		paths  []string
		says   string
	}{
		"web/src with no file":            {"", []string{"web/src/App.vue"}, "pr-checks.txt"},
		"a shared file with no file":      {"", []string{journeyDir + "helpers.ts"}, "pr-checks.txt"},
		"demo-seed.sh with no file":       {"", []string{"web/scripts/demo-seed.sh"}, "pr-checks.txt"},
		"a list that names nothing":       {"# nothing\n", []string{"web/src/App.vue"}, "pr-checks.txt"},
		"none without a reason":           {"none:\n", []string{"web/src/App.vue"}, "no reason"},
		"a named file that is not there":  {"gone.e2e.ts\n", []string{"web/src/App.vue"}, "no web/tests/journey/gone.e2e.ts"},
		"a line that is no file":          {"../../go.mod\n", []string{"web/src/App.vue"}, "is not"},
		"touch-floors named whole":        {"touch-floors.e2e.ts\n", []string{"web/src/App.vue"}, "title filter"},
		"touch-floors-settings whole":     {"touch-floors-settings.e2e.ts\n", []string{"web/src/App.vue"}, "title filter"},
		"touch-floors touched, no filter": {"", []string{journeyDir + "touch-floors.e2e.ts"}, "title filter"},
	} {
		t.Run(name, func(t *testing.T) {
			legs, _, errOut, err := journeys(t, row.checks, row.paths...)
			if err == nil {
				t.Fatalf("the plan passed with the legs %q\n%s", legLines(legs), errOut)
			}
			if !strings.Contains(errOut, row.says) {
				t.Errorf("the red does not say %q:\n%s", row.says, errOut)
			}
		})
	}
}

// TestPRPlanJourneyLists: which pr-checks.txt speaks.
func TestPRPlanJourneyLists(t *testing.T) {
	r := newPlanRepo(t)
	r.git("checkout", "-q", "-B", "pr", "main")
	r.writeFile("openspec/changes/archive/old/.keep", "\n")
	r.git("mv", "openspec/changes/old/pr-checks.txt", "openspec/changes/archive/old/pr-checks.txt")
	r.commitAll("archive")
	r.merge()
	got, errOut, err := r.plan()
	if err != nil || got["has_journeys"] != "false" {
		t.Errorf("a list the archive only moved names journeys: %v %v\n%s", got, err, errOut)
	}
}

// TestPRPlanJourneyDeal: whole files on at most four legs, each file once, the
// largest alone on its leg.
func TestPRPlanJourneyDeal(t *testing.T) {
	legs, _, errOut, err := journeys(t, "a.e2e.ts\nb.e2e.ts\nc.e2e.ts\nd.e2e.ts\ne.e2e.ts\nf.e2e.ts\n", "web/src/App.vue")
	if err != nil {
		t.Fatalf("pr-plan.sh: %v\n%s", err, errOut)
	}
	if len(legs) != 4 {
		t.Fatalf("%d legs, want 4: %v", len(legs), legs)
	}
	want := []string{"a.e2e.ts", "b.e2e.ts", "c.e2e.ts", "d.e2e.ts", "e.e2e.ts", "f.e2e.ts"}
	if got := legLines(legs); !slices.Equal(got, want) {
		t.Errorf("the legs run %q, want each file once", got)
	}
	for i, lines := range []string{"f.e2e.ts", "e.e2e.ts", "d.e2e.ts\na.e2e.ts", "c.e2e.ts\nb.e2e.ts"} {
		if legs[i].Number != i+1 || legs[i].Lines != lines {
			t.Errorf("leg %d = %+v, want %q", i+1, legs[i], lines)
		}
	}
}

// TestPRPlanJourneyLeg: a leg runs through the real journey-shards.sh: a
// freshly seeded world, a filter on its own file alone, and a line that runs
// no cell is a red leg.
func TestPRPlanJourneyLeg(t *testing.T) {
	run := func(b shardsBox, lines string) (string, error) {
		b.write(filepath.Join("tree", "scripts", "pr-plan.sh"), readText(t, "../../scripts/pr-plan.sh"), 0o600)
		cmd := exec.Command(b.bash, b.path("tree", "scripts", "pr-plan.sh"), "--journeys-run") //nolint:gosec // G204: the repository's own script on a fixed argv
		cmd.Env = append(os.Environ(),
			"PATH="+b.path("bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
			"TMPDIR="+b.path("tmp"), "JOURNEY_SHARD_PORT=8901", "JOURNEY_SHARDS_SPLIT=", "JOURNEY_LINES="+lines,
			"FAKE_LOG="+b.path("log"), "FAKE_OUT="+b.path("out"), "FAKE_HOLDER=", "FAKE_SQUATTER=", "FAKE_LEFTOVER=")
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	b := newShardsBox(t)
	out, err := run(b, "a.e2e.ts\nb.e2e.ts :: Test runs")
	if err != nil {
		t.Fatalf("the leg: %v\n%s", err, out)
	}
	ran := strings.Split(strings.TrimSpace(b.read("log.pw1")), "\n")
	if len(ran) != 2 {
		t.Fatalf("the leg ran Playwright %d times, want the whole file's run and the filtered line's:\n%s", len(ran), out)
	}
	if strings.Contains(ran[0], "--grep") || !strings.HasSuffix(ran[0], ` /(a\.e2e\.ts)$`) {
		t.Errorf("the unfiltered file ran %q: no filter may narrow it", ran[0])
	}
	if !strings.Contains(ran[1], " --grep Test runs ") || !strings.HasSuffix(ran[1], ` /(b\.e2e\.ts)$`) {
		t.Errorf("the filtered line ran %q, want --grep on b.e2e.ts alone", ran[1])
	}
	if log := b.read("log"); strings.Contains(log, "apply ") {
		t.Errorf("a leg applied a world snapshot, want a fresh seed:\n%s", log)
	}

	empty := newShardsBox(t)
	empty.write(filepath.Join("out", "1.out"), "", 0o600)
	if out, err := run(empty, "a.e2e.ts :: no such title"); err == nil {
		t.Errorf("a line that ran no cell passed:\n%s", out)
	}
	failing := newShardsBox(t)
	failing.write(filepath.Join("out", "1.rc"), "1\n", 0o600)
	if out, err := run(failing, "a.e2e.ts\nb.e2e.ts :: x"); err == nil || strings.Count(failing.read("log.pw1"), "\n") != 2 {
		t.Errorf("a failed run: err %v, want a red leg after every line ran:\n%s", err, out)
	}
	if out, err := run(newShardsBox(t), ""); err == nil {
		t.Errorf("a leg with no line passed:\n%s", out)
	}
}

// ── ci.yaml ──────────────────────────────────────────────────────────────

// ciLegs: each leg the plan gates, its selector variable in `ci` and the
// plan's output it reads.
var ciLegs = map[string]struct{ result, selector, output string }{
	"go-sweep":     {"RES_SWEEP", "HAS_SWEEP", "has_sweep"},
	"go-heavy":     {"RES_HEAVY", "HAS_HEAVY", "has_heavy"},
	"go-server":    {"RES_SERVER", "SERVER", "server"},
	"go-readers":   {"RES_READERS", "READERS", "readers"},
	"web":          {"RES_WEB", "WEB", "web"},
	"web-security": {"RES_WEB_SECURITY", "WEB", "web"},
	"e2e-pg-s3":    {"RES_E2E_PG_S3", "WEB", "web"},
	"e2e-dogfood":  {"RES_E2E_DOGFOOD", "DOGFOOD", "dogfood"},
	"pr-journeys":  {"RES_PR_JOURNEYS", "HAS_JOURNEYS", "has_journeys"},
}

var ciAlways = map[string]string{"plan": "RES_PLAN", "ci-checks": "RES_CHECKS", "helm": "RES_HELM"}

// TestPRPlanCIAggregator runs the `ci` job's own step.
func TestPRPlanCIAggregator(t *testing.T) {
	jobs := workflowJobs(t, ciWorkflowPath)
	var needs []string
	for _, n := range jobs["ci"]["needs"].([]any) {
		needs = append(needs, n.(string))
	}
	for name := range jobs {
		if name != "ci" && !slices.Contains(needs, name) {
			t.Errorf("ci does not need %s: a red leg would merge", name)
		}
	}
	step := jobSteps(t, ciWorkflowPath, jobs["ci"])[0]
	env := stepEnv(step)
	for name, leg := range ciLegs {
		if env[leg.result] != "${{ needs."+name+".result }}" {
			t.Errorf("ci's %s = %v, want %s's result", leg.result, env[leg.result], name)
		}
		if env[leg.selector] != "${{ needs.plan.outputs."+leg.output+" }}" {
			t.Errorf("ci's %s = %v, want the plan's %s", leg.selector, env[leg.selector], leg.output)
		}
		if got, want := jobs[name]["if"], "needs.plan.outputs."+leg.output+" == 'true'"; got != want {
			t.Errorf("%s runs if %v, want %q: the job and `ci` read one selection", name, got, want)
		}
	}
	script, _ := step["run"].(string)
	// run answers whether the step passed; set overrides a run in which every
	// leg was selected and succeeded.
	run := func(set map[string]string) (bool, string) {
		vars := map[string]string{"EVENT_NAME": "pull_request", "RES_JOURNEYS": "skipped"}
		for _, res := range ciAlways {
			vars[res] = "success"
		}
		for _, leg := range ciLegs {
			vars[leg.result], vars[leg.selector] = "success", "true"
		}
		for k, v := range set {
			vars[k] = v
		}
		cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", script) //nolint:gosec // G204: the workflow's own step
		cmd.Env = os.Environ()
		for k, v := range vars {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
		out, err := cmd.CombinedOutput()
		return err == nil, string(out)
	}
	if ok, out := run(nil); !ok {
		t.Fatalf("every selected leg succeeded and `ci` is red:\n%s", out)
	}
	for _, res := range ciAlways {
		if ok, out := run(map[string]string{res: "skipped"}); ok {
			t.Errorf("%s skipped passes:\n%s", res, out)
		}
	}
	for name, leg := range ciLegs {
		for _, result := range []string{"skipped", "failure", "cancelled", ""} {
			if ok, out := run(map[string]string{leg.result: result}); ok {
				t.Errorf("%s selected and ended %q passes:\n%s", name, result, out)
			}
		}
		// a selector the plan did not write is a selection
		if ok, out := run(map[string]string{leg.result: "skipped", leg.selector: ""}); ok {
			t.Errorf("%s skipped with no selector passes:\n%s", name, out)
		}
		off := map[string]string{leg.selector: "false"}
		for _, other := range ciLegs {
			if other.selector == leg.selector {
				off[other.result] = "skipped"
			}
		}
		if ok, out := run(off); !ok {
			t.Errorf("%s not selected and skipped is red:\n%s", name, out)
		}
		off[leg.result] = "failure"
		if ok, out := run(off); ok {
			t.Errorf("%s not selected and failed passes:\n%s", name, out)
		}
	}
	// main and a manual run: every leg, whatever the plan says
	for _, event := range []string{"push", "workflow_dispatch"} {
		full := map[string]string{"EVENT_NAME": event, "RES_JOURNEYS": "success", "RES_READERS": "skipped", "READERS": "false", "RES_PR_JOURNEYS": "skipped", "HAS_JOURNEYS": "false"}
		if ok, out := run(full); !ok {
			t.Errorf("a %s with every leg green is red:\n%s", event, out)
		}
		for _, res := range []string{"RES_SWEEP", "RES_HEAVY", "RES_SERVER", "RES_WEB", "RES_WEB_SECURITY", "RES_E2E_PG_S3", "RES_E2E_DOGFOOD", "RES_JOURNEYS"} {
			set := map[string]string{res: "skipped", "WEB": "false", "SERVER": "false", "DOGFOOD": "false", "HAS_SWEEP": "false"}
			for k, v := range full {
				if k != res {
					set[k] = v
				}
			}
			if ok, out := run(set); ok {
				t.Errorf("a %s with %s skipped passes:\n%s", event, res, out)
			}
		}
	}
}

// TestPRPlanCIShape: what the legs take from the plan.
func TestPRPlanCIShape(t *testing.T) {
	jobs := workflowJobs(t, ciWorkflowPath)
	outputs, _ := jobs["plan"]["outputs"].(map[string]any)
	for _, key := range []string{"web", "readers", "has_sweep", "sweep_shards", "sweep_packages", "has_heavy", "heavy_json", "server", "dogfood", "expected_profiles", "has_journeys", "journeys_json"} {
		if got, want := outputs[key], "${{ steps.plan.outputs."+key+" }}"; got != want {
			t.Errorf("plan publishes %s = %v, want %s", key, got, want)
		}
	}
	var planStep string
	for _, step := range jobSteps(t, ciWorkflowPath, jobs["plan"]) {
		if step["id"] == "plan" {
			planStep = stepText(step)
			if got := stepEnv(step)["RUN"]; got != "${{ steps.fastpath.outputs.run }}" {
				t.Errorf("the plan step's RUN = %v, want the fast path's answer", got)
			}
		}
	}
	if !strings.Contains(planStep, "bash scripts/pr-plan.sh") {
		t.Errorf("plan does not run scripts/pr-plan.sh: %s", planStep)
	}
	matrix := func(job string) map[string]any {
		strategy, _ := jobs[job]["strategy"].(map[string]any)
		m, _ := strategy["matrix"].(map[string]any)
		return m
	}
	if got := matrix("go-sweep")["shard"]; got != "${{ fromJson(needs.plan.outputs.sweep_shards) }}" {
		t.Errorf("go-sweep's shards = %v, want the plan's", got)
	}
	// at the job, so the sweep step and the docker guard read one list
	if got := stepEnv(wfStep(jobs["go-sweep"]))["SWEEP_PACKAGES"]; got != "${{ needs.plan.outputs.sweep_packages }}" {
		t.Errorf("go-sweep's SWEEP_PACKAGES = %v, want the plan's list", got)
	}
	last := func(job string) wfStep {
		steps := jobSteps(t, ciWorkflowPath, jobs[job])
		return steps[len(steps)-1]
	}
	if got := stepText(last("go-readers")); !strings.Contains(got, "bash scripts/pr-plan.sh --readers-run") {
		t.Errorf("go-readers runs %q", got)
	}
	var leg wfStep
	for _, step := range jobSteps(t, ciWorkflowPath, jobs["pr-journeys"]) {
		if strings.Contains(stepText(step), "pr-plan.sh") {
			leg = step
		}
	}
	if got := stepText(leg); !strings.Contains(got, "bash scripts/pr-plan.sh --journeys-run") || leg["timeout-minutes"] != 25 {
		t.Errorf("the pull request's journey step runs %q bounded at %v, want --journeys-run at 25", got, leg["timeout-minutes"])
	}
	// the lines are the pull request's text: the environment carries them
	if got := stepEnv(leg)["JOURNEY_LINES"]; got != "${{ matrix.leg.lines }}" {
		t.Errorf("JOURNEY_LINES = %v", got)
	}
	if got := matrix("pr-journeys")["leg"]; got != "${{ fromJson(needs.plan.outputs.journeys_json) }}" {
		t.Errorf("pr-journeys' legs = %v, want the plan's", got)
	}
}

// ── the source readers' list ─────────────────────────────────────────────

// listedReaders reads the script's own list.
func listedReaders(t *testing.T, mode string) []string {
	t.Helper()
	out, err := exec.Command("bash", "../../scripts/pr-plan.sh", mode).Output() //nolint:gosec // G204: the repository's own script, the mode a constant of this file
	if err != nil {
		t.Fatalf("pr-plan.sh %s: %v", mode, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

// TestPRPlanReaders: every source reader is listed, and every listed name is a
// test of its package.
func TestPRPlanReaders(t *testing.T) {
	found, markdown := sourceReaders(t, "../..")
	listed := map[string]map[string]bool{}
	for _, line := range listedReaders(t, "--readers") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Fatalf("the list holds the line %q", line)
		}
		if listed[fields[0]] == nil {
			listed[fields[0]] = map[string]bool{}
		}
		for _, name := range fields[1:] {
			listed[fields[0]][name] = true
		}
	}
	for dir, names := range found {
		var missing []string
		for _, name := range names {
			if !listed[dir][name] {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			t.Errorf("tests of %s read files outside their package: add to readers() in scripts/pr-plan.sh the line\n%s %s", dir, dir, strings.Join(missing, " "))
		}
	}
	declared := regexp.MustCompile(`(?m)^func ((?:Test|Fuzz|Example)\w*)\(`)
	for dir, names := range listed {
		files, err := filepath.Glob(filepath.Join("../..", dir, "*_test.go"))
		if err != nil {
			t.Fatal(err)
		}
		there := map[string]bool{}
		for _, path := range files {
			for _, m := range declared.FindAllStringSubmatch(readText(t, path), -1) {
				there[m[1]] = true
			}
		}
		for name := range names {
			if !there[name] {
				t.Errorf("scripts/pr-plan.sh lists %s in %s, and there is no such test", name, dir)
			}
		}
	}
	md := listedReaders(t, "--readers-md")
	for _, name := range markdown {
		if !slices.Contains(md, name) {
			t.Errorf("a Go test reads the root's %s: add it to READERS_MD in scripts/pr-plan.sh", name)
		}
	}
}

// TestPRPlanReadersRun: the leg runs each package's listed tests by their
// whole names, without the race detector, and one red package reds the leg
// after the others ran.
func TestPRPlanReadersRun(t *testing.T) {
	r := newFastPathRepo(t)
	r.writeFile("scripts/pr-plan.sh", readText(t, "../../scripts/pr-plan.sh"))
	r.writeFile("bin/go", "#!/usr/bin/env bash\necho \"$*\" >>\"$FAKE_LOG\"\n[[ \"$*\" != *internal/auth ]]\n")
	if err := os.Chmod(filepath.Join(r.dir, "bin", "go"), 0o700); err != nil { //nolint:gosec // G302: the test's own stub has to run
		t.Fatal(err)
	}
	log := filepath.Join(r.dir, "log")
	cmd := exec.Command("bash", "scripts/pr-plan.sh", "--readers-run")
	cmd.Dir = r.dir
	cmd.Env = append(os.Environ(), "PATH="+filepath.Join(r.dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"), "FAKE_LOG="+log)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Errorf("a red package passed:\n%s", out)
	}
	want := map[string][]string{}
	var order []string
	for _, line := range listedReaders(t, "--readers") {
		fields := strings.Fields(line)
		if want[fields[0]] == nil {
			order = append(order, fields[0])
		}
		want[fields[0]] = append(want[fields[0]], fields[1:]...)
	}
	var calls []string
	for _, dir := range order {
		calls = append(calls, "test -count=1 -timeout 15m -run ^("+strings.Join(want[dir], "|")+")$ ./"+dir)
	}
	if got := strings.Split(strings.TrimSpace(readText(t, log)), "\n"); !slices.Equal(got, calls) {
		t.Errorf("the leg ran %d calls, want one a package, %d:\n%s", len(got), len(calls), strings.Join(got, "\n"))
	}
}

// TestPRPlanReaderRules: the reader on a tree of its own.
func TestPRPlanReaderRules(t *testing.T) {
	r := newFastPathRepo(t)
	r.writeFile("README.md", "\n")
	r.writeFile("HANDBOOK.md", "\n")
	r.writeFile("data/x", "\n")
	r.writeFile("pkg/testdata/x", "\n")
	r.writeFile("pkg/a_test.go", `package pkg

const outside = "../data/x"

type box struct{}

func (box) load() { _ = outside }

func helper() { box{}.load() }

func TestThroughHelpers(t *testing.T) { helper() }

func TestByConst(t *testing.T) { _ = outside }

func TestInside(t *testing.T) { _, _ = "testdata/x", "../nowhere" }

func TestFixtureName(t *testing.T) { _ = "README.md" }

func TestHandbook(t *testing.T) { _ = filepath.Join("..", "HANDBOOK.md") }

func TestBuildsASibling(t *testing.T) {
	cmd := exec.Command("go", "build", "./data")
	cmd.Dir = filepath.Join("..")
}
`)
	r.writeFile("walk/w_test.go", `package walk

func TestMain(m *testing.M) {
	dir, _ := os.Getwd()
	_ = filepath.Join(dir, "go.mod")
}

func TestAny(t *testing.T) {}
`)
	found, md := sourceReaders(t, r.dir)
	want := []string{"TestByConst", "TestHandbook", "TestThroughHelpers"}
	if !slices.Equal(found["pkg"], want) {
		t.Errorf("pkg's readers = %v, want %v", found["pkg"], want)
	}
	if !slices.Equal(found["walk"], []string{"TestAny"}) {
		t.Errorf("walk's readers = %v, want every test behind TestMain", found["walk"])
	}
	if !slices.Equal(md, []string{"HANDBOOK.md"}) {
		t.Errorf("the root's markdown = %v, want HANDBOOK.md alone", md)
	}
}
