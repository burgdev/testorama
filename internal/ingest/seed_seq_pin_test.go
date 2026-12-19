package ingest

// seed_seq_pin_test.go — THE STATIC PIN on seedDefect's counter
// (openspec fix-test-mechanics-batch-9, item 1; design §1).
//
// WHY A READ OF THE CODE. Go's race detector reports a pair of unordered
// writes to a word only when the second lands inside the first
// goroutine's next few sync operations; between two seedDefect calls
// stand a dozen sqlite and database/sql locks, so on the tip (the plain
// counter) the three parallel tests reported 0 of 20 runs (quiet and
// rig) and a barrier-released wave of single seeds 2 of 10. A red under
// repetition is evidence, never the oracle (law L4): the oracle reads
// the helper.
//
// THE RULES, each failure naming its file and position:
//
//   - THE HELPER: the package function seedDefect exists in the
//     package's _test.go files. Gone, the read fails naming it.
//   - NO PLAIN WRITE: no increment, decrement or assignment in its body,
//     at any depth, targets an identifier declared at package level in
//     the package's test files. `seedSeq++`, `seedSeq += 1` and
//     `seedSeq = seedSeq + 1` are this.
//   - THE POINTER SHAPE: the address of such an identifier is taken
//     NOWHERE in the helper except as the first argument of a call into
//     sync/atomic, resolved by import path (an identifier standing for any
//     other package is refused by name, alias or look-alike; an address
//     stashed in a local — `p := &seedSeq; *p++` — is a write site the
//     plain-write rule cannot see, so the address itself is refused:
//     fix-test-mechanics-batch-9's code review, D2).
//   - THE TYPE SHAPE: a method call on such an identifier (an atomic
//     counter's Add or Load) is lawful only while the identifier's
//     declared type is atomic.T with atomic imported from sync/atomic: a
//     plain counter with a hand-made Add method is the copy form of the
//     plain write.
//   - NO PLAIN READ of an atomic counter: an identifier of the atomic
//     type, or one whose address the helper hands to sync/atomic, is not
//     read bare in the helper (a bare read beside atomic writes is the
//     same race on the reading side).
//
// A helper that touches no package-level variable passes — the per-test
// sequence. THE READ IS NOT A BAN ON AN EQUIVALENT REWRITE: a sequence
// the test owns, or another atomic shape, updates this read in the SAME
// change, under review. It is the record that the race-free shape was
// chosen.

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"strings"
	"testing"
)

// seedHelper is the helper whose counter the read holds.
const seedHelper = "seedDefect"

// seedReAnchorNote closes every failure of the read's rules.
const seedReAnchorNote = "an equivalent race-free shape (a sequence each test owns, or another atomic form) updates this read in the SAME change, under review: the read is the record that the race-free shape was chosen, not a ban on a correct rewrite"

// exprTextOf renders n as the source a reader knows, for a message.
func exprTextOf(fset *token.FileSet, n ast.Node) string {
	if n == nil {
		return ""
	}
	var sb strings.Builder
	if err := printer.Fprint(&sb, fset, n); err != nil {
		return "<unprintable>"
	}
	return sb.String()
}

// identOf is the identifier e names, parentheses aside; nil for any
// other expression.
func identOf(e ast.Expr) *ast.Ident {
	for {
		if p, ok := e.(*ast.ParenExpr); ok {
			e = p.X
			continue
		}
		id, _ := e.(*ast.Ident)
		return id
	}
}

// TestSeedDefectWritesItsCounterRaceFree reads seedDefect and holds its
// counter to the rules above. Every _test.go file is PARSED (mode 0):
// the rules read the helper's body and the package's declarations.
func TestSeedDefectWritesItsCounterRaceFree(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	// pkgVar is one package-level var of a test file: where it is
	// declared, as what, under which imports.
	type pkgVar struct {
		file     string
		typeText string
		imports  map[string]string // import identifier → path, in the declaring file
	}
	vars := map[string]*pkgVar{}
	importsOf := func(f *ast.File) map[string]string {
		im := map[string]string{}
		for _, i := range f.Imports {
			path := strings.Trim(i.Path.Value, `"`)
			id := path
			if i.Name != nil {
				id = i.Name.Name
			} else if s := strings.LastIndex(path, "/"); s >= 0 {
				id = path[s+1:]
			}
			im[id] = path
		}
		return im
	}
	type parsedFile struct {
		name    string
		imports map[string]string
		file    *ast.File
	}
	var files []parsedFile
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		im := importsOf(f)
		files = append(files, parsedFile{name: name, imports: im, file: f})
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for _, n := range vs.Names {
					if n.Name == "_" { // a blank import assertion is no variable
						continue
					}
					vars[n.Name] = &pkgVar{file: name, typeText: exprTextOf(fset, vs.Type), imports: im}
				}
			}
		}
	}
	if len(files) == 0 {
		t.Fatalf("no _test.go file under the package directory: the read reads the wrong place")
	}
	isPkgVar := func(name string) bool { _, ok := vars[name]; return ok }
	// isAtomicTyped reports whether the package-level var name is declared
	// as atomic.T with atomic imported from sync/atomic in its own file.
	isAtomicTyped := func(name string) bool {
		v, ok := vars[name]
		if !ok || v.typeText == "" {
			return false
		}
		dot := strings.Index(v.typeText, ".")
		if dot < 0 || strings.Contains(v.typeText[dot+1:], ".") {
			return false
		}
		return v.imports[v.typeText[:dot]] == "sync/atomic"
	}

	// THE HELPER.
	var helper *ast.FuncDecl
	var helperFile parsedFile
	for _, pf := range files {
		for _, d := range pf.file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == seedHelper {
				helper, helperFile = fn, pf
			}
		}
	}
	if helper == nil {
		t.Fatalf("no package function %s in the package's _test.go files: the seed moved or was renamed, and its counter is unowned. %s", seedHelper, seedReAnchorNote)
	}
	isSyncAtomic := func(id string) bool { return helperFile.imports[id] == "sync/atomic" }
	pos := func(n ast.Node) string { return fset.Position(n.Pos()).String() }

	// One walk collects what the rules read.
	var calls []*ast.CallExpr
	var idents []*ast.Ident
	var addrs []*ast.UnaryExpr // every address-of in the helper, at any depth
	var writes []ast.Node      // the statements that write: to check against the package-level names
	lhsOf := map[*ast.Ident]bool{}
	receiverOf := map[*ast.Ident]bool{}
	ast.Inspect(helper.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			calls = append(calls, x)
		case *ast.Ident:
			idents = append(idents, x)
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				addrs = append(addrs, x)
			}
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok {
				receiverOf[id] = true
			}
		case *ast.AssignStmt:
			writes = append(writes, x)
			for _, l := range x.Lhs {
				if id := identOf(l); id != nil {
					lhsOf[id] = true
				}
			}
		case *ast.IncDecStmt:
			writes = append(writes, x)
			if id := identOf(x.X); id != nil {
				lhsOf[id] = true
			}
		}
		return true
	})

	// THE POINTER SHAPE: every call whose first argument is a package-level
	// identifier or its address, and every address-of on such an identifier
	// wherever it stands (D2: an address stashed in a local reaches a write
	// site the plain-write rule cannot see).
	lawfulAddr := map[*ast.Ident]bool{} // the identifiers whose address went to sync/atomic
	atomicWritten := map[string]bool{}
	for _, c := range calls {
		if len(c.Args) == 0 {
			continue
		}
		arg0 := c.Args[0]
		target := identOf(arg0)
		isAddr := false
		if u, ok := arg0.(*ast.UnaryExpr); ok && u.Op == token.AND {
			target = identOf(u.X)
			isAddr = true
		}
		if target == nil || !isPkgVar(target.Name) {
			continue
		}
		// The call is lawful only as pkg.F(…) with pkg imported from
		// sync/atomic, resolved by path.
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
			if pkg, ok := sel.X.(*ast.Ident); ok && isSyncAtomic(pkg.Name) {
				if isAddr {
					lawfulAddr[target] = true
				}
				atomicWritten[target.Name] = true
				continue
			}
		}
		t.Errorf("%s: %s hands %s%s to %s, which is not sync/atomic (resolved by import path): a counter written or read through any other function is a plain access. %s",
			pos(c), seedHelper, map[bool]string{true: "the address of ", false: ""}[isAddr], target.Name, exprTextOf(fset, c.Fun), seedReAnchorNote)
	}
	for _, a := range addrs {
		target := identOf(a.X)
		if target == nil || !isPkgVar(target.Name) || lawfulAddr[target] {
			continue
		}
		t.Errorf("%s: %s takes the address of the package-level %s outside a sync/atomic call: the address reaches a write site the plain-write rule cannot see (`p := &%s; *p++` is the plain increment behind a local). The counter's address goes to sync/atomic alone, as a call's first argument. %s",
			pos(a), seedHelper, target.Name, target.Name, seedReAnchorNote)
	}

	// THE TYPE SHAPE: a method called on a package-level identifier.
	for _, c := range calls {
		sel, ok := c.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		recv, ok := sel.X.(*ast.Ident)
		if !ok || !isPkgVar(recv.Name) || isSyncAtomic(recv.Name) {
			continue
		}
		if !isAtomicTyped(recv.Name) {
			t.Errorf("%s: %s calls %s.%s on the package-level %s, declared %s in %s: a hand-made Add on a plain counter is the plain write's copy form; the counter's type is an atomic type, or the helper writes no package-level variable. %s",
				pos(c), seedHelper, recv.Name, sel.Sel.Name, recv.Name, vars[recv.Name].typeText, vars[recv.Name].file, seedReAnchorNote)
		}
	}

	// NO PLAIN WRITE.
	for _, w := range writes {
		var lhs []ast.Expr
		switch x := w.(type) {
		case *ast.AssignStmt:
			lhs = x.Lhs
		case *ast.IncDecStmt:
			lhs = []ast.Expr{x.X}
		}
		for _, l := range lhs {
			if id := identOf(l); id != nil && isPkgVar(id.Name) {
				kind := "assigns"
				if _, inc := w.(*ast.IncDecStmt); inc {
					kind = "increments"
				}
				t.Errorf("%s: %s %s the package-level %s with a plain statement (%s): tests marked t.Parallel() reach this helper, and two plain writes to one word are the data race CI read under -race. The counter is written through sync/atomic (an atomic type's method, or sync/atomic's function on its address), or the helper writes no package-level variable. %s",
					pos(w), seedHelper, kind, id.Name, exprTextOf(fset, w), seedReAnchorNote)
			}
		}
	}

	// NO PLAIN READ of an atomic counter: an occurrence that is neither a
	// method's receiver nor the address handed to sync/atomic nor a write's
	// target (already named).
	plainReads := 0
	for _, id := range idents {
		if !isPkgVar(id.Name) || receiverOf[id] || lhsOf[id] || lawfulAddr[id] {
			continue
		}
		if !isAtomicTyped(id.Name) && !atomicWritten[id.Name] {
			continue
		}
		plainReads++
		t.Errorf("%s: %s reads the package-level %s bare, beside its atomic writes: a plain read of a counter other goroutines write atomically is the same race on the reading side; read it through the atomic type's Load or the Add's own answer. %s",
			pos(id), seedHelper, id.Name, seedReAnchorNote)
	}

	if t.Failed() {
		return
	}
	touched := map[string]bool{}
	for _, c := range calls {
		if sel, ok := c.Fun.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && isPkgVar(id.Name) && !isSyncAtomic(id.Name) {
				touched[id.Name+" ("+vars[id.Name].typeText+", "+exprTextOf(fset, sel)+")"] = true
			}
		}
	}
	for name := range atomicWritten {
		touched[name+" (through sync/atomic)"] = true
	}
	if len(touched) == 0 {
		t.Logf("%s (%s) touches no package-level variable: the per-test sequence shape", seedHelper, helperFile.name)
		return
	}
	for shape := range touched {
		t.Logf("%s (%s): %s — race-free", seedHelper, helperFile.name, shape)
	}
}
