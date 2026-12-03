package dbtemplate

// The helper's own zone test (design 5, THE STATIC PIN; O9 of design 11):
// the package's non-test sources carry no token of the migration library
// and no statement of their own beyond the one checkpoint, which the
// allowlist below names. The pin reads the sources, so a comment cannot
// hide a call and a call cannot hide behind a constant. Under its mutant (a
// `goose.` token, or a statement, planted in a scratch copy of the helper)
// it is red, naming the file and the line.

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// allowlistedSQL is the helper's one statement of its own: the WAL
// checkpoint before the close (design 2, step 2). Anything else that reads
// as SQL in the non-test sources fails the pin, and an entry the sources
// no longer carry fails it too (a dead entry is a pin that checks nothing).
var allowlistedSQL = []string{"PRAGMA wal_checkpoint(TRUNCATE)"}

// forbiddenToken is the migration library's package name as a qualified
// call: the helper calls no function of it (design 5, ruling R-T3).
const forbiddenToken = "goose."

// forbiddenImport is the migration library's module path: the helper
// imports it under no name, an alias or a dot included (a call through an
// alias carries no forbiddenToken, so the token alone would read past it).
const forbiddenImport = "github.com/pressly/goose"

// statementStart matches a string literal that begins as a SQL statement.
var statementStart = regexp.MustCompile(`(?i)^\s*(SELECT|INSERT|UPDATE|DELETE|REPLACE|CREATE|DROP|ALTER|PRAGMA|VACUUM|ATTACH|DETACH|BEGIN|COMMIT|ROLLBACK|WITH)\b`)

func TestZoneHStaticPinNoMigrationLogicOfItsOwn(t *testing.T) {
	ents, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var sources []string
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		sources = append(sources, name)
	}
	if len(sources) == 0 {
		t.Fatal("no non-test Go source in the package: the pin walked nothing, refusing to pass")
	}
	slices.Sort(sources)

	seen := make(map[string]int)
	tokenHits := 0
	importHits := 0
	for _, name := range sources {
		data, err := os.ReadFile(name) //nolint:gosec // this package's own source, listed by the directory the test runs in: nothing is tainted
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), forbiddenToken) {
			tokenHits++
			t.Errorf("%s carries the token %q: the helper calls no function of the migration library and holds no migration logic of its own (design 5)", name, forbiddenToken)
		}
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, name, data, 0)
		if err != nil {
			t.Fatalf("%s does not parse: %v", name, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			text, err := strconv.Unquote(lit.Value)
			if err != nil || !statementStart.MatchString(text) {
				return true
			}
			text = strings.TrimSpace(text)
			seen[text]++
			if !slices.Contains(allowlistedSQL, text) {
				pos := fset.Position(lit.Pos())
				t.Errorf("%s:%d: a statement of the helper's own: %q (design 5: the template is built by db.Open and Migrate; the allowlist names the one checkpoint)", pos.Filename, pos.Line, text)
			}
			return true
		})
		for _, imp := range f.Imports {
			if path, perr := strconv.Unquote(imp.Path.Value); perr == nil && (path == forbiddenImport || strings.HasPrefix(path, forbiddenImport+"/")) {
				importHits++
				t.Errorf("%s imports %s: the helper calls no function of the migration library and holds no migration logic of its own (design 5)", name, path)
			}
		}
	}
	for _, stmt := range allowlistedSQL {
		if seen[stmt] == 0 {
			t.Errorf("the allowlist names %q, which the sources no longer carry: a dead entry is a pin that checks nothing", stmt)
		}
	}
	t.Logf("zone H pin: %d source file(s) read (%s); %d allowlisted statement(s), each carried; %d source file(s) carry the %s token; %d import %s", len(sources), strings.Join(sources, ", "), len(allowlistedSQL), tokenHits, forbiddenToken, importHits, forbiddenImport)
}
