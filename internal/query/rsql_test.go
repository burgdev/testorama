// RSQL parser/compiler unit tests (spec 04 grammar + semantics).
package query

import (
	"errors"
	"strings"
	"testing"
)

func parse(t *testing.T, s string) node {
	t.Helper()
	n, err := ParseFilter(s)
	if err != nil {
		t.Fatalf("ParseFilter(%q): %v", s, err)
	}
	return n
}

func TestParseBasics(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   string
		want string
	}{
		{"platform==linux", `platform == linux`},
		{"branch!=main", `branch != main`},
		{"failed=gt=0", `failed =gt= 0`},
		{"build_order=ge=42", `build_order =ge= 42`},
		{"start=lt=2026-09-01", `start =lt= 2026-09-01`},
		{"os_build=in=(4.1.0,4.2.0)", `os_build =in= [4.1.0 4.2.0]`},
		{"os_build=out=(4.1.0,4.2.0,9.9)", `os_build =out= [4.1.0 4.2.0 9.9]`},
		{"a==1;b==2", `(a == 1) AND (b == 2)`},
		{"a==1,b==2", `(a == 1) OR (b == 2)`},
		{"a==1;b==2,c==3", `((a == 1) AND (b == 2)) OR (c == 3)`}, // AND binds tighter
		{"(a==1,b==2);c==3", `((a == 1) OR (b == 2)) AND (c == 3)`},
		{"a==1;(b==2,c==3)", `(a == 1) AND ((b == 2) OR (c == 3))`},
		{"name=='hello;world'", `name == hello;world`},
		{`name=="quo\"te"`, `name == quo"te`},
		{"lifecycle==finished;verdict==failed", `(lifecycle == finished) AND (verdict == failed)`},
		{"testrun.branch==main", `testrun.branch == main`},
	}
	for _, c := range cases {
		got := render(parse(t, c.in))
		if got != c.want {
			t.Errorf("ParseFilter(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func render(n node) string {
	switch t := n.(type) {
	case *andNode:
		parts := make([]string, len(t.children))
		for i, c := range t.children {
			parts[i] = "(" + render(c) + ")"
		}
		return strings.Join(parts, " AND ")
	case *orNode:
		parts := make([]string, len(t.children))
		for i, c := range t.children {
			parts[i] = "(" + render(c) + ")"
		}
		return strings.Join(parts, " OR ")
	case *cmpNode:
		if len(t.values) == 1 {
			return t.field + " " + t.op + " " + t.values[0]
		}
		return t.field + " " + t.op + " [" + strings.Join(t.values, " ") + "]"
	}
	return "?"
}

func TestParseErrors(t *testing.T) {
	t.Parallel()
	cases := []string{
		"platform==",         // missing value
		"platform",           // missing operator
		"platform=xx=1",      // unknown operator
		"platform=",          // bare '='
		"platform!1",         // '!' without '='
		"(platform==linux",   // unbalanced paren
		"platform==linux)",   // stray closer
		"platform===(linux)", // list without in/out
		"platform==in=(a,b)", // list on == rejected (parser)
		"platform=in=(a,b",   // unterminated list
		"'unterminated==x",   // unterminated quote
		"platform==a b",      // bare value with space
		"==linux",            // no field
		"3x==1",              // invalid field name
	}
	for _, c := range cases {
		if n, err := ParseFilter(c); err == nil {
			t.Errorf("ParseFilter(%q) unexpectedly ok: %#v", c, n)
		}
	}
	// Error detail includes position/token (spec 04).
	_, err := ParseFilter("platform=xx=1")
	var fe *FilterError
	if !errors.As(err, &fe) {
		t.Fatalf("want FilterError, got %T", err)
	}
	if fe.Position == 0 || !strings.Contains(fe.Error(), "position") {
		t.Errorf("FilterError lacks position detail: %+v", fe)
	}
}

func TestParseEmpty(t *testing.T) {
	t.Parallel()
	if n, err := ParseFilter(""); n != nil || err != nil {
		t.Errorf("empty filter should be nil,nil")
	}
	if n, err := ParseFilter("   "); n != nil || err != nil {
		t.Errorf("blank filter should be nil,nil")
	}
}

// compileFor compiles against the testRun registry and returns the SQL.
func compileFor(t *testing.T, filter string) (string, []any) {
	t.Helper()
	ast, err := ParseFilter(filter)
	if err != nil {
		t.Fatalf("parse %q: %v", filter, err)
	}
	sqlStr, args, err := compileFilter(ast, resolveTestRun)
	if err != nil {
		t.Fatalf("compile %q: %v", filter, err)
	}
	return sqlStr, args
}

func TestCompileBuiltins(t *testing.T) {
	t.Parallel()
	cases := []struct {
		filter   string
		wantFrag string
		wantArgs []any
	}{
		{"lifecycle==finished", "l.lifecycle = ?", []any{"finished"}},
		{"verdict!=passed", presentedVerdictSQL + " <> ?", []any{"passed"}},
		{"verdict==unstable", presentedVerdictSQL + " = ?", []any{"unstable"}},
		{"failed=ge=3", "l.cnt_failed >= ?", []any{float64(3)}},
		{"known_fails=gt=0", "l.cnt_known_fails > ?", []any{float64(0)}},
		{"new_fails=gt=0", "l.cnt_new_fails > ?", []any{float64(0)}},
		{"group==acme", "l.project_id = ?", []any{"acme"}},
		{"lifecycle=in=(live,finished)", "l.lifecycle IN (?,?)", []any{"live", "finished"}},
	}
	for _, c := range cases {
		sqlStr, args := compileFor(t, c.filter)
		if sqlStr != c.wantFrag {
			t.Errorf("%q compiled to %q, want %q", c.filter, sqlStr, c.wantFrag)
		}
		if len(args) != len(c.wantArgs) {
			t.Errorf("%q args %v, want %v", c.filter, args, c.wantArgs)
			continue
		}
		for i := range args {
			if args[i] != c.wantArgs[i] {
				t.Errorf("%q args[%d] = %v (%T), want %v", c.filter, i, args[i], args[i], c.wantArgs[i])
			}
		}
	}
}

func TestCompilePropertyInnerJoinEveryOperator(t *testing.T) {
	t.Parallel()
	// Spec 04: key-scoped predicates are inner-join for EVERY operator —
	// EXISTS, never OR IS NULL.
	for _, f := range []string{"branch==main", "branch!=main", "branch=out=(dev)", "branch=gt=abc"} {
		sqlStr, _ := compileFor(t, f)
		if !strings.HasPrefix(sqlStr, "EXISTS (SELECT 1 FROM testrun_properties p") {
			t.Errorf("%q should compile to EXISTS, got %q", f, sqlStr)
		}
		if strings.Contains(sqlStr, "IS NULL") {
			t.Errorf("%q must not have NULL-accepting semantics, got %q", f, sqlStr)
		}
	}
	sqlStr, args := compileFor(t, "branch==main")
	if sqlStr != "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value = ?)" {
		t.Errorf("unexpected property SQL: %q", sqlStr)
	}
	if args[0] != "branch" || args[1] != "main" {
		t.Errorf("property args %v", args)
	}
}

func TestCompileNumericPropertyCoercion(t *testing.T) {
	t.Parallel()
	// fable B3-01: ordering with a numeric literal reads the WRITE-TIME
	// projection (p.num_value), never a query-time CAST.
	sqlStr, args := compileFor(t, "build_order=gt=40")
	if strings.Contains(sqlStr, "CAST") {
		t.Errorf("numeric property must not cast at query time: %q", sqlStr)
	}
	if !strings.Contains(sqlStr, "p.num_value IS NOT NULL AND p.num_value > ?") {
		t.Errorf("numeric property should read the projection: %q", sqlStr)
	}
	if args[1] != float64(40) {
		t.Errorf("numeric arg %v (%T)", args[1], args[1])
	}
	// String value on a plain key stays lexical.
	sqlStr, _ = compileFor(t, "env==staging")
	if strings.Contains(sqlStr, "num_value") {
		t.Errorf("string property should not touch the projection: %q", sqlStr)
	}
	// Untyped equality is EXACT STRING comparison (the ruling):
	// build==42 compiles to p.value = ?, never a numeric lane.
	sqlStr, args = compileFor(t, "build==42")
	if sqlStr != "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ? AND p.value = ?)" {
		t.Errorf("untyped equality must be string comparison: %q", sqlStr)
	}
	if args[1] != "42" {
		t.Errorf("equality arg %v (%T), want the string verbatim", args[1], args[1])
	}
}

func TestCompileDateExpansion(t *testing.T) {
	t.Parallel()
	sqlStr, args := compileFor(t, "start=ge=2026-09-01")
	if sqlStr != "l.started_at >= ?" {
		t.Errorf("ge day-start: %q", sqlStr)
	}
	if args[0] != int64(1788220800000) { // 2026-09-01T00:00:00Z in ms
		t.Errorf("day start ms = %v", args[0])
	}
	sqlStr, args = compileFor(t, "start==2026-09-01")
	if sqlStr != "(l.started_at >= ? AND l.started_at <= ?)" {
		t.Errorf("day == range: %q", sqlStr)
	}
	if args[1].(int64)-args[0].(int64) != 86399999 {
		t.Errorf("day range = %v..%v", args[0], args[1])
	}
	// Date fields reject in/out (guidance to ranges).
	if _, _, err := compileFilter(parse(t, "start=in=(2026-09-01,2026-09-02)"), resolveTestRun); err == nil {
		t.Errorf("date =in= should be rejected")
	}
}

func TestCompileVocabValidation(t *testing.T) {
	t.Parallel()
	if _, _, err := compileFilter(parse(t, "lifecycle==exploded"), resolveTestRun); err == nil {
		t.Errorf("invalid lifecycle should 400")
	}
	if _, _, err := compileFilter(parse(t, "verdict==green"), resolveTestRun); err == nil {
		t.Errorf("invalid verdict should 400")
	}
	// The verdict vocabulary is the PRESENTED set (failed | unstable |
	// passed — add-run-verdict-known-fails). Coarse column values that no
	// longer present (broken/unknown/skipped) are not filterable on
	// `verdict`; legacy rows match failed/passed per the mapping.
	for _, legacy := range []string{"broken", "unknown", "skipped"} {
		if _, _, err := compileFilter(parse(t, "verdict=="+legacy), resolveTestRun); err == nil {
			t.Errorf("verdict==%s must 400 (presented vocabulary only)", legacy)
		}
	}
	if _, _, err := compileFilter(parse(t, "failed==many"), resolveTestRun); err == nil {
		t.Errorf("non-numeric counter value should 400")
	}
}

func TestCompileInListGuard(t *testing.T) {
	t.Parallel()
	vals := make([]string, 1001)
	for i := range vals {
		vals[i] = "v"
	}
	filter := "branch=in=(" + strings.Join(vals, ",") + ")"
	ast := parse(t, filter)
	_, _, err := compileFilter(ast, resolveTestRun)
	if err == nil {
		t.Fatal("1001-value =in= must be rejected")
	}
	if !strings.Contains(err.Error(), "1001") {
		t.Errorf("guard error should mention the size: %v", err)
	}
	vals = vals[:1000]
	filter = "branch=in=(" + strings.Join(vals, ",") + ")"
	if _, _, err := compileFilter(parse(t, filter), resolveTestRun); err != nil {
		t.Fatalf("1000-value =in= must pass: %v", err)
	}
}

func TestCursorRoundtrip(t *testing.T) {
	t.Parallel()
	cols, fp, aerr := parseOrder([]string{"failed:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// cols: failed desc, created desc (default appended? no — explicit order replaces default), id desc
	v1, v2 := "3", "l_abc"
	enc := encodeCursor(fp, []*string{&v1, &v2})
	dec, aerr := decodeCursor(enc, fp, len(cols))
	if aerr != nil {
		t.Fatal(aerr)
	}
	if len(dec) != 2 || *dec[0] != "3" || *dec[1] != "l_abc" {
		t.Errorf("roundtrip mismatch: %v", dec)
	}
	// Wrong fingerprint → 400.
	if _, aerr := decodeCursor(enc, "other", len(cols)); aerr == nil {
		t.Errorf("fingerprint mismatch must 400")
	}
	// NULL cursor value roundtrips as nil.
	enc = encodeCursor(fp, []*string{nil, &v2})
	dec, aerr = decodeCursor(enc, fp, len(cols))
	if aerr != nil || dec[0] != nil {
		t.Errorf("null cursor value: %v %v", dec, aerr)
	}
}

// TestOrderClauseNullsPlacement pins the explicit NULLS clause per order
// column: SQLite placement (NULLS FIRST on ASC, NULLS LAST on DESC) must be
// spelled out because Postgres defaults differ — the keyset tupleWhere
// matches SQLite's placement on both dialects.
func TestOrderClauseNullsPlacement(t *testing.T) {
	t.Parallel()
	cols, _, aerr := parseOrder([]string{"finished:asc", "failed:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	got := orderClause(cols, "l.id")
	// finished is nullable → NULLS FIRST; failed is NOT NULL → no clause; id tiebreaker never NULL.
	want := "l.finished_at ASC NULLS FIRST, l.cnt_failed DESC, l.id DESC"
	if got != want {
		t.Fatalf("orderClause = %q, want %q", got, want)
	}

	cols, _, aerr = parseOrder([]string{"finished:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if got, want := orderClause(cols, "l.id"), "l.finished_at DESC NULLS LAST, l.id DESC"; got != want {
		t.Fatalf("orderClause = %q, want %q", got, want)
	}
}

// TestOrderVerdictSeverity pins order=verdict semantics
// (add-run-verdict-known-fails): the sort key is the SEVERITY rank
// (passed=0 < unstable=1 < failed=2), not the presented string, whose
// alphabetical order (failed < passed < unstable) is meaningless. The
// keyset cursor must walk the same rank expression with NUMERIC value
// coercion (a string cursor over an integer CASE would miscompare on
// both dialects).
func TestOrderVerdictSeverity(t *testing.T) {
	t.Parallel()
	cols, _, aerr := parseOrder([]string{"verdict:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if got, want := orderClause(cols, "l.id"), verdictOrderSQL+" DESC NULLS LAST, l.id DESC"; got != want {
		t.Fatalf("orderClause = %q, want %q", got, want)
	}
	if !cols[0].numeric {
		t.Fatalf("verdict order column must be numeric (severity rank) for cursor coercion")
	}
	// Cursor coercion: a rank cursor value parses as a number, not a string.
	v, err := coerceCursorVal(cols[0], "2")
	if err != nil || v.(float64) != 2 {
		t.Fatalf("coerceCursorVal(verdict rank) = %v %v, want 2", v, err)
	}
	// Keyset predicate compares the rank expression with a numeric arg.
	cv := "1"
	id := "l_1"
	var args []any
	got := tupleWhere(cols, []*string{&cv, &id}, "l.id", &args)
	if !strings.Contains(got, verdictOrderSQL+" < ?") {
		t.Fatalf("tupleWhere must compare the rank expression:\n%s", got)
	}
	if len(args) < 2 || args[0].(float64) != 1 {
		t.Fatalf("tupleWhere args = %v, want leading numeric rank value", args)
	}
	// ASC: healthiest first; NULL (live, no verdict yet) sorts FIRST.
	cols, _, aerr = parseOrder([]string{"verdict:asc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if got, want := orderClause(cols, "l.id"), verdictOrderSQL+" ASC NULLS FIRST, l.id ASC"; got != want {
		t.Fatalf("asc orderClause = %q, want %q", got, want)
	}
}

// TestOrderIDDefaultsAsc pins `order=id` → explicit ASC (no hidden DESC flip).
func TestOrderIDDefaultsAsc(t *testing.T) {
	t.Parallel()
	cols, fp, aerr := parseOrder([]string{"id"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	if fp != "id:asc" || cols[0].dir != "ASC" {
		t.Fatalf("order=id → %q / dir %q, want id:asc / ASC", fp, cols[0].dir)
	}
}

// TestTupleWhereNullSemantics pins the keyset predicate shapes for nullable
// order columns — the SQLite-placement contract on both dialects.
func TestTupleWhereNullSemantics(t *testing.T) {
	t.Parallel()
	cols, _, aerr := parseOrder([]string{"finished:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	// Non-NULL cursor value: NULL rows (sorted last) must be unioned in.
	v := "1000"
	var args []any
	got := tupleWhere(cols, []*string{&v, &v}, "l.id", &args)
	want := "(l.finished_at < ? OR (l.finished_at = ? AND (l.id < ?)) OR l.finished_at IS NULL)"
	if got != want {
		t.Fatalf("desc non-null cursor:\ngot  %s\nwant %s", got, want)
	}
	if len(args) != 3 { // finished <, finished =, id <
		t.Fatalf("args = %v, want 3", args)
	}
	// NULL cursor value in DESC: stay inside the NULL group.
	id := "l_1"
	args = nil
	got = tupleWhere(cols, []*string{nil, &id}, "l.id", &args)
	if got != "(l.finished_at IS NULL AND (l.id < ?))" {
		t.Fatalf("desc null cursor: %s", got)
	}
	// ASC, NULL cursor: NULL group tail + every non-NULL.
	cols, _, aerr = parseOrder([]string{"finished:asc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	args = nil
	got = tupleWhere(cols, []*string{nil, &id}, "l.id", &args)
	if got != "((l.finished_at IS NULL AND (l.id > ?)) OR l.finished_at IS NOT NULL)" {
		t.Fatalf("asc null cursor: %s", got)
	}
}

// TestBadCursorMessageOrderOnly: the fingerprint covers the order only, so
// the mismatch error must say "order", not bind it to the filter.
func TestBadCursorMessageOrderOnly(t *testing.T) {
	t.Parallel()
	_, fp, aerr := parseOrder([]string{"created:desc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	_, aerr = decodeCursor("!!!", fp, 2) // not base64 → different path
	if aerr == nil || !strings.Contains(aerr.Message, "base64") {
		t.Fatalf("non-base64 cursor: %v", aerr)
	}
	_, aerr = decodeCursor("garbage", fp, 2) // decodes but is not JSON
	if aerr == nil || !strings.Contains(aerr.Message, "malformed") {
		t.Fatalf("garbage cursor: %v", aerr)
	}
	_, otherFp, aerr := parseOrder([]string{"created:asc"}, resolveTestRun, "created", "desc")
	if aerr != nil {
		t.Fatal(aerr)
	}
	enc := encodeCursor(otherFp, []*string{&fp, &fp})
	_, aerr = decodeCursor(enc, fp, 2)
	if aerr == nil || !strings.Contains(aerr.Message, "different order") {
		t.Fatalf("order-mismatch message: %v", aerr)
	}
	if aerr != nil && strings.Contains(aerr.Message, "filter") {
		t.Fatalf("message must not blame the filter: %v", aerr)
	}
}
