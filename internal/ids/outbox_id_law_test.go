package ids_test

// outbox_id_law_test.go — THE OUTBOX ID LAW as a static guard
// (fix-outbox-random-id-strand, P6; the internal/testutil/cienv precedent:
// repoRoot, go/parser, ast.Inspect, per-symbol non-zero floors).
//
// Every production writer of event_outbox mints a time-ordered id
// (ids.NewEvent or an ids.EventSequencer), never the random ids.New: the
// notify router tails the outbox by id behind the last routed id, and the
// live tail waters at the greatest id — an id-ordered tail never returns to
// an id below its cursor, so a random id strands itself (0.6 %) or, once
// seen, silences every later event (99.4 %). Before the fix three writers
// minted random ids (a tracker note, the ops alarms, the run pin events).
//
// The walk covers every non-test .go file of the module. A SITE is a call
// whose SQL carries INSERT INTO event_outbox — a literal, a concatenation,
// a package const, a LOCAL string binding of the enclosing function, or a
// one-argument rebinder around such text. A VIOLATION is (A) ids.New or
// ids.NewWithPrefix — resolved by the internal/ids import path, an aliased
// import included — anywhere in the site's value arguments; (B) the id
// column's placeholder argument naming a local the enclosing function binds
// to ids.New anywhere (a later rebinding included: conservative by design);
// (C) an events.Event (by import path) whose ID is fed by ids.New — a
// composite-literal key or an assignment to .ID of a carrier (a parameter
// or result typed events.Event, a binding whose initializer calls the
// `events` package or is a composite literal of it, a `var` of the type
// (declared or inferred), a copy; function literals included).
//
// Outside the walk — a code-review item, said plainly: an id that reaches a
// site's owning helper through a plain string parameter (the helper's
// callers are invisible to the walker), a same-package function that
// returns ids.New (none exists today), and values that ride a named slice
// bound outside the enclosing function (a slice bound inside it is flagged
// conservatively by B). Also outside it: SQL kept in a package-level `var`
// or assembled by `fmt.Sprintf` (not a site — the latter's own call counts
// as a phantom one), the minter held as a function value (`newID :=
// ids.New`), and an id written into a named slice by index.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

const (
	idsImportPath    = "github.com/burgdev/testorama/internal/ids"
	eventsImportPath = "github.com/burgdev/testorama/internal/events"
	// minOutboxInsertSites: the anti-vacuous floor (today the walk finds 20
	// sites; a removed site is a refactor the guard makes visible).
	minOutboxInsertSites = 18
)

var (
	outboxInsertRe  = regexp.MustCompile(`(?i)INSERT\s+INTO\s+event_outbox\b`)
	outboxColumnsRe = regexp.MustCompile(`(?i)INSERT\s+INTO\s+event_outbox\s*\(([^)]*)\)`)
	valuesRe        = regexp.MustCompile(`(?i)\bVALUES\s*\(`)
)

// outboxCensus: the 18 files that carry an outbox insert site today. A site
// must be seen in EACH — a new site adds its file; a removed one is a
// refactor the guard makes visible. A floor of 18 alone admits a walker
// blind to a whole two-site package (internal/ops, internal/triage).
var outboxCensus = []string{
	"internal/ingest/service.go",
	"internal/live/alarm.go",
	"internal/live/finisher.go",
	"internal/ops/jobs.go",
	"internal/ops/quota.go",
	"internal/query/casedesc.go",
	"internal/query/dashboards.go",
	"internal/query/milestones.go",
	"internal/query/requirements.go",
	"internal/server/routes_plugin.go",
	"internal/server/routes_query.go",
	"internal/server/routes_remoteimport.go",
	"internal/server/routes_schedules.go",
	"internal/server/routes_storage.go",
	"internal/server/tus.go",
	"internal/tracker/webhook.go",
	"internal/triage/events.go",
	"internal/triage/jsdetector_service.go",
}

type outboxSite struct {
	path string
	line int
}

type outboxViolation struct {
	path string
	line int
	how  string
}

// walkTerminationBound: the walk takes under two seconds on this tree; a
// walk still running after this is a non-terminating fixed point (a carrier
// arm that reports growth without adding a name) — fail fast instead of
// hanging the package.
const walkTerminationBound = 60 * time.Second

func TestOutboxInsertSitesMintTimeOrderedIds(t *testing.T) {
	root := repoRoot(t)
	type walkResult struct {
		sites      []outboxSite
		violations []outboxViolation
		err        error
	}
	done := make(chan walkResult, 1)
	go func() {
		sites, violations, err := walkOutboxWriters(root)
		done <- walkResult{sites, violations, err}
	}()
	var res walkResult
	select {
	case res = <-done:
	case <-time.After(walkTerminationBound):
		t.Fatalf("outbox id law: the walk did not finish within %s — a non-terminating fixed point or walk; failing fast instead of hanging the package", walkTerminationBound)
	}
	if res.err != nil {
		t.Fatalf("outbox id law: %v", res.err)
	}
	sites, violations := res.sites, res.violations

	byFile := map[string]int{}
	for _, s := range sites {
		byFile[s.path]++
	}
	if len(sites) < minOutboxInsertSites {
		t.Errorf("outbox id law: %d INSERT INTO event_outbox sites found, floor %d — the walker went blind",
			len(sites), minOutboxInsertSites)
	}
	for _, f := range outboxCensus {
		if byFile[f] == 0 {
			t.Errorf("outbox id law: no insert site seen in %s (a census file) — the walker is blind to it, or the site moved: update outboxCensus with the file that now holds it", f)
		}
	}
	for _, v := range violations {
		t.Errorf("outbox id law: %s:%d binds ids.New() into INSERT INTO event_outbox (%s) — outbox ids are time-ordered (ids.NewEvent or an ids.EventSequencer)",
			v.path, v.line, v.how)
	}
	files := make([]string, 0, len(byFile))
	for f := range byFile {
		files = append(files, f)
	}
	sort.Strings(files)
	t.Logf("outbox id law: %d insert sites in %d files, %d violations", len(sites), len(byFile), len(violations))
}

// repoRoot walks up to the module's go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("repo root (go.mod) not found above the working directory")
		}
		dir = parent
	}
}

// walkOutboxWriters: every top-level directory of the module; _-prefixed
// (the worktree's _work build trees), hidden, testdata, node_modules and
// web/ directories skipped; each package directory scanned once.
func walkOutboxWriters(root string) ([]outboxSite, []outboxViolation, error) {
	var sites []outboxSite
	var violations []outboxViolation
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != root {
			name := d.Name()
			rel, _ := filepath.Rel(root, path)
			top := strings.Split(rel, string(filepath.Separator))[0]
			if strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") ||
				name == "testdata" || name == "node_modules" || top == "web" {
				return filepath.SkipDir
			}
		}
		fs, vs, err := scanPackage(root, path)
		if err != nil {
			return err
		}
		sites = append(sites, fs...)
		violations = append(violations, vs...)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("walk %s: %w", root, err)
	}
	return sites, violations, nil
}

// pkgFile is one parsed non-test file with its import table (local name →
// import path).
type pkgFile struct {
	rel     string
	fset    *token.FileSet
	file    *ast.File
	imports map[string]string
}

// onImport: a selector whose package identifier resolves, by import path,
// to the package with the given path.
func (p *pkgFile) onImport(x *ast.SelectorExpr, path string) bool {
	pkg, ok := x.X.(*ast.Ident)
	if !ok {
		return false
	}
	return p.imports[pkg.Name] == path
}

// isRandomIDCall: a call to ids.New or ids.NewWithPrefix — by import path,
// never by the package's name (an aliased import is still the minter).
func (p *pkgFile) isRandomIDCall(fun ast.Expr) bool {
	switch f := fun.(type) {
	case *ast.SelectorExpr:
		if !p.onImport(f, idsImportPath) {
			return false
		}
		return f.Sel.Name == "New" || f.Sel.Name == "NewWithPrefix"
	case *ast.Ident:
		// a dot import of the ids package: the bare minter
		if p.imports["."] == idsImportPath {
			return f.Name == "New" || f.Name == "NewWithPrefix"
		}
	}
	return false
}

// eventType: the type expression names events.Event by import path (or the
// bare type under a dot import of the events package).
func (p *pkgFile) eventType(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.SelectorExpr:
		return p.onImport(x, eventsImportPath) && x.Sel.Name == "Event"
	case *ast.Ident:
		return p.imports["."] == eventsImportPath && x.Name == "Event"
	}
	return false
}

func scanPackage(root, dir string) ([]outboxSite, []outboxViolation, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", dir, err)
	}
	fset := token.NewFileSet()
	var files []*pkgFile
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		path := filepath.Join(dir, n)
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return nil, nil, fmt.Errorf("parse %s: %w", path, perr)
		}
		rel, _ := filepath.Rel(root, path)
		pf := &pkgFile{rel: rel, fset: fset, file: f, imports: map[string]string{}}
		for _, im := range f.Imports {
			ip, _ := strconv.Unquote(im.Path.Value)
			name := ""
			if im.Name != nil {
				name = im.Name.Name
			} else {
				name = ip[strings.LastIndex(ip, "/")+1:]
			}
			pf.imports[name] = ip
		}
		files = append(files, pf)
	}
	consts := packageConsts(files)
	var sites []outboxSite
	var violations []outboxViolation
	for _, pf := range files {
		fs, vs := pf.scan(consts)
		sites = append(sites, fs...)
		violations = append(violations, vs...)
	}
	return sites, violations, nil
}

// packageConsts maps every package-level string const to its static text
// (chains resolved in a few passes).
func packageConsts(files []*pkgFile) map[string]string {
	out := map[string]string{}
	type pending struct {
		name string
		expr ast.Expr
		pf   *pkgFile
	}
	var queue []pending
	for _, pf := range files {
		for _, decl := range pf.file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						queue = append(queue, pending{n.Name, vs.Values[i], pf})
					}
				}
			}
		}
	}
	for pass := 0; pass < 4; pass++ {
		grew := false
		var rest []pending
		for _, q := range queue {
			if s, ok := q.pf.staticString(q.expr, out, nil); ok {
				out[q.name] = s
				grew = true
			} else {
				rest = append(rest, q)
			}
		}
		queue = rest
		if !grew {
			break
		}
	}
	return out
}

// staticString: the compile-time text of an expression built from string
// literals, concatenations, parentheses, LOCAL string bindings, package
// consts, and one-argument wrappers around such text (a rebinder).
func (p *pkgFile) staticString(e ast.Expr, consts, locals map[string]string) (string, bool) {
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			s, err := strconv.Unquote(x.Value)
			return s, err == nil
		}
	case *ast.ParenExpr:
		return p.staticString(x.X, consts, locals)
	case *ast.BinaryExpr:
		if x.Op == token.ADD {
			a, ok1 := p.staticString(x.X, consts, locals)
			b, ok2 := p.staticString(x.Y, consts, locals)
			if ok1 && ok2 {
				return a + b, true
			}
		}
	case *ast.Ident:
		if s, ok := locals[x.Name]; ok {
			return s, true
		}
		if s, ok := consts[x.Name]; ok {
			return s, true
		}
	case *ast.CallExpr:
		if len(x.Args) == 1 {
			return p.staticString(x.Args[0], consts, locals)
		}
	}
	return "", false
}

// localStrings: the function's string bindings — `:=`, `var`, and a
// function-local `const` — by name (source order, so a binding may use an
// earlier one).
func (p *pkgFile) localStrings(body *ast.BlockStmt, consts map[string]string) map[string]string {
	out := map[string]string{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.AssignStmt:
			if len(st.Lhs) == len(st.Rhs) {
				for i, lhs := range st.Lhs {
					if id, ok := lhs.(*ast.Ident); ok {
						if s, ok := p.staticString(st.Rhs[i], consts, out); ok {
							out[id.Name] = s
						}
					}
				}
			}
		case *ast.DeclStmt:
			gd, ok := st.Decl.(*ast.GenDecl)
			if !ok {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if i < len(vs.Values) {
						if s, ok := p.staticString(vs.Values[i], consts, out); ok {
							out[n.Name] = s
						}
					}
				}
			}
		}
		return true
	})
	return out
}

// idValuePos: the 1-based index, among the VALUES list's `?` placeholders,
// of the id column's value (0 when that value is a literal or the list does
// not parse). Literals before the placeholder are skipped; the context
// argument before the SQL is never a value.
func idValuePos(insertSQL string) int {
	m := outboxColumnsRe.FindStringSubmatch(insertSQL)
	if m == nil {
		return 0
	}
	col := 0
	for i, c := range strings.Split(m[1], ",") {
		if strings.EqualFold(strings.TrimSpace(c), "id") {
			col = i + 1
		}
	}
	if col == 0 {
		return 0
	}
	v := valuesRe.FindStringIndex(insertSQL)
	if v == nil {
		return 0
	}
	items := splitTop(insertSQL[v[1]:])
	if col-1 >= len(items) {
		return 0
	}
	n := 0
	for _, it := range items[:col-1] {
		n += strings.Count(it, "?")
	}
	if strings.Count(items[col-1], "?") != 1 {
		return 0
	}
	return n + 1
}

// splitTop splits the VALUES list (given after its opening parenthesis) by
// commas at depth zero — quotes respected — up to its closing parenthesis.
func splitTop(s string) []string {
	var out []string
	depth, start := 1, 0
	inS, inD, inB := false, false, false
	for i, r := range s {
		switch {
		case inS:
			inS = r != '\''
		case inD:
			inD = r != '"'
		case inB:
			inB = r != '`'
		case r == '\'':
			inS = true
		case r == '"':
			inD = true
		case r == '`':
			inB = true
		case r == '(':
			depth++
		case r == ')':
			depth--
			if depth == 0 {
				return append(out, s[start:i])
			}
		case r == ',' && depth == 1:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

func (p *pkgFile) hasRandomIDCall(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if ce, ok := n.(*ast.CallExpr); ok && p.isRandomIDCall(ce.Fun) {
			found = true
		}
		return !found
	})
	return found
}

// localBoundToRandomID: ANY binding of the name in the function to a random
// id call — a short var decl, a var, or an assignment, a later rebinding
// included (conservative by design).
func (p *pkgFile) localBoundToRandomID(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		switch st := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range st.Lhs {
				id, ok := lhs.(*ast.Ident)
				if !ok || id.Name != name {
					continue
				}
				if len(st.Lhs) == len(st.Rhs) {
					if p.hasRandomIDCall(st.Rhs[i]) {
						found = true
					}
				} else {
					for _, rhs := range st.Rhs {
						if p.hasRandomIDCall(rhs) {
							found = true
						}
					}
				}
			}
		case *ast.DeclStmt:
			gd, ok := st.Decl.(*ast.GenDecl)
			if !ok {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, n := range vs.Names {
					if n.Name == name && i < len(vs.Values) && p.hasRandomIDCall(vs.Values[i]) {
						found = true
					}
				}
			}
		}
		return !found
	})
	return found
}

// fromEvents: an initializer that makes its binding an events.Event carrier —
// a call on the events package or a composite literal of events.Event.
func (p *pkgFile) fromEvents(x ast.Expr) bool {
	switch e := x.(type) {
	case *ast.CallExpr:
		sel, ok := e.Fun.(*ast.SelectorExpr)
		return ok && p.onImport(sel, eventsImportPath)
	case *ast.CompositeLit:
		return p.eventType(e.Type)
	}
	return false
}

// eventCarriers: the names the function binds to an events.Event by import
// path — a parameter or result typed events.Event / *events.Event (the
// function's own signature and every function literal's inside it), a `:=`
// or `var` whose initializer is from the events package (fromEvents), a
// `var` of the type, or a copy of one.
func (p *pkgFile) eventCarriers(fd *ast.FuncDecl) map[string]bool {
	out := map[string]bool{}
	typed := func(e ast.Expr) bool {
		if st, ok := e.(*ast.StarExpr); ok {
			e = st.X
		}
		return p.eventType(e)
	}
	var types []*ast.FuncType
	if fd.Type != nil {
		types = append(types, fd.Type)
	}
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if fl, ok := n.(*ast.FuncLit); ok {
			types = append(types, fl.Type)
		}
		return true
	})
	for _, ft := range types {
		for _, f := range ft.Params.List {
			if typed(f.Type) {
				for _, n := range f.Names {
					out[n.Name] = true
				}
			}
		}
		if ft.Results != nil {
			for _, f := range ft.Results.List {
				if typed(f.Type) {
					for _, n := range f.Names {
						out[n.Name] = true
					}
				}
			}
		}
	}
	for grew := true; grew; {
		grew = false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch st := n.(type) {
			case *ast.AssignStmt:
				if len(st.Lhs) != len(st.Rhs) {
					return true
				}
				for i, lhs := range st.Lhs {
					id, ok := lhs.(*ast.Ident)
					if !ok || out[id.Name] {
						continue
					}
					switch x := st.Rhs[i].(type) {
					case *ast.CallExpr, *ast.CompositeLit:
						if p.fromEvents(x) {
							out[id.Name] = true
							grew = true
						}
					case *ast.Ident:
						if out[x.Name] {
							out[id.Name] = true
							grew = true
						}
					case *ast.StarExpr:
						if rid, ok := x.X.(*ast.Ident); ok && out[rid.Name] {
							out[id.Name] = true
							grew = true
						}
					}
				}
			case *ast.DeclStmt:
				gd, ok := st.Decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.VAR {
					return true
				}
				for _, spec := range gd.Specs {
					vs, ok := spec.(*ast.ValueSpec)
					if !ok {
						continue
					}
					for i, n := range vs.Names {
						if out[n.Name] {
							continue // a known carrier: no growth, so the fixed point still converges
						}
						// the DECLARED type (`var ev events.Event`), or — with no
						// type — an initializer that is a call on the events package
						// or a composite literal of it (`var e = events.New(…)`)
						if typed(vs.Type) || (vs.Type == nil && i < len(vs.Values) && p.fromEvents(vs.Values[i])) {
							out[n.Name] = true
							grew = true
						}
					}
				}
			}
			return true
		})
	}
	return out
}

func (p *pkgFile) scan(consts map[string]string) ([]outboxSite, []outboxViolation) {
	var sites []outboxSite
	var violations []outboxViolation
	for _, decl := range p.file.Decls {
		fd, isFunc := decl.(*ast.FuncDecl)
		if isFunc && fd.Body == nil {
			continue
		}
		var node ast.Node = decl
		locals := map[string]string{}
		var carriers map[string]bool
		if isFunc {
			node = fd.Body
			locals = p.localStrings(fd.Body, consts)
			carriers = p.eventCarriers(fd)
		}
		ast.Inspect(node, func(n ast.Node) bool {
			// (C) an events.Event whose ID is fed by a random id
			if as, ok := n.(*ast.AssignStmt); ok && isFunc && len(as.Lhs) == len(as.Rhs) {
				for i, lhs := range as.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "ID" {
						continue
					}
					recv, ok := sel.X.(*ast.Ident)
					if !ok || !carriers[recv.Name] {
						continue
					}
					if p.hasRandomIDCall(as.Rhs[i]) {
						violations = append(violations, outboxViolation{p.rel, p.fset.Position(as.Pos()).Line,
							"clause C: " + recv.Name + ".ID is fed a random id"})
					} else if rid, ok := as.Rhs[i].(*ast.Ident); ok && p.localBoundToRandomID(fd.Body, rid.Name) {
						violations = append(violations, outboxViolation{p.rel, p.fset.Position(as.Pos()).Line,
							"clause C: " + recv.Name + ".ID names a local bound to a random id"})
					}
				}
			}
			if cl, ok := n.(*ast.CompositeLit); ok && isFunc && p.eventType(cl.Type) {
				for _, elt := range cl.Elts {
					if kv, ok := elt.(*ast.KeyValueExpr); ok {
						k, ok := kv.Key.(*ast.Ident)
						if !ok || k.Name != "ID" {
							continue
						}
						if p.hasRandomIDCall(kv.Value) {
							violations = append(violations, outboxViolation{p.rel, p.fset.Position(kv.Pos()).Line,
								"clause C: events.Event{ID: …} is fed a random id"})
						} else if rid, ok := kv.Value.(*ast.Ident); ok && p.localBoundToRandomID(fd.Body, rid.Name) {
							violations = append(violations, outboxViolation{p.rel, p.fset.Position(kv.Pos()).Line,
								"clause C: events.Event{ID: …} names a local bound to a random id"})
						}
					}
				}
			}

			// (A) / (B): an outbox insert site
			ce, ok := n.(*ast.CallExpr)
			if !ok || len(ce.Args) < 2 {
				return true // a one-argument call around the SQL text is a rebinder, not a statement
			}
			sqlIdx, sqlText := -1, ""
			for i, a := range ce.Args {
				if s, ok := p.staticString(a, consts, locals); ok && outboxInsertRe.MatchString(s) {
					sqlIdx, sqlText = i, s
					break
				}
			}
			if sqlIdx < 0 {
				return true
			}
			line := p.fset.Position(ce.Pos()).Line
			sites = append(sites, outboxSite{p.rel, line})
			args := ce.Args[sqlIdx+1:] // the value arguments follow the SQL text
			for _, a := range args {
				if p.hasRandomIDCall(a) {
					violations = append(violations, outboxViolation{p.rel, line, "clause A: passed directly"})
					return true
				}
			}
			if !isFunc {
				return true
			}
			if pos := idValuePos(sqlText); pos >= 1 && pos <= len(args) {
				if id, ok := args[pos-1].(*ast.Ident); ok && id.Name != "_" && p.localBoundToRandomID(fd.Body, id.Name) {
					violations = append(violations, outboxViolation{p.rel, line,
						"clause B: the id argument " + id.Name + " is a local bound to it"})
				}
			}
			return true
		})
	}
	return sites, violations
}
