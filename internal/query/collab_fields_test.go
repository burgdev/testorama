package query

// collab_fields_test.go — the collaboration RSQL surface (add-case-
// collaboration slice 3.2): member set filters (owner / reviewer /
// watcher / member) and the comment-body substring filter compile to
// parameterized EXISTS probes; complements are NOT EXISTS (an owner-less
// case honestly matches "not owned by x"); comment terms escape LIKE
// wildcards so a user's % is literal.

import (
	"strings"
	"testing"
)

// compileCase parses + compiles one filter against the case registry.
func compileCase(t *testing.T, filter string) (string, []any, error) {
	t.Helper()
	ast, err := ParseFilter(filter)
	if err != nil {
		return "", nil, err
	}
	return compileFilter(ast, resolveCase)
}

func TestCompileCaseMemberFilters(t *testing.T) {
	t.Parallel()
	ownerSub := caseFields["owner"].sub
	memberSub := caseFields["member"].sub

	sqlStr, args := mustCompileCase(t, "owner==u-1")
	if sqlStr != fillSub(ownerSub, "= ?") {
		t.Fatalf("owner==: %q", sqlStr)
	}
	if len(args) != 1 || args[0] != "u-1" {
		t.Fatalf("owner== args: %v", args)
	}

	sqlStr, args = mustCompileCase(t, "owner!=u-1")
	if sqlStr != "NOT "+fillSub(ownerSub, "= ?") {
		t.Fatalf("owner!=: %q", sqlStr)
	}
	if len(args) != 1 || args[0] != "u-1" {
		t.Fatalf("owner!= args: %v", args)
	}

	sqlStr, args = mustCompileCase(t, "member=in=(u-1,u-2)")
	want := fillSub(memberSub, "IN (?,?)")
	if sqlStr != want {
		t.Fatalf("member=in=: %q want %q", sqlStr, want)
	}
	if len(args) != 2 || args[0] != "u-1" || args[1] != "u-2" {
		t.Fatalf("member=in= args: %v", args)
	}

	// watcher=out=(u-1): the complement of the watcher probe.
	sqlStr, _ = mustCompileCase(t, "watcher=out=(u-1)")
	if sqlStr != "NOT "+fillSub(caseFields["watcher"].sub, "= ?") {
		t.Fatalf("watcher=out=: %q", sqlStr)
	}

	// reviewer shares the shape.
	sqlStr, _ = mustCompileCase(t, "reviewer==u-9")
	if !strings.Contains(sqlStr, "cm.role = 'reviewer'") || !strings.HasPrefix(sqlStr, "EXISTS") {
		t.Fatalf("reviewer==: %q", sqlStr)
	}

	// Membership has no order: range operators refuse.
	for _, f := range []string{"owner=gt=u-1", "member=lt=u-1"} {
		if _, _, err := compileCase(t, f); err == nil {
			t.Fatalf("%q should refuse range operators", f)
		}
	}
	// Value lists only with =in=/=out=.
	if _, _, err := compileCase(t, "owner==u-1,u-2"); err == nil {
		t.Fatal("owner with an =-list should refuse")
	}
}

func TestCompileCaseCommentFilter(t *testing.T) {
	t.Parallel()
	sqlStr, args := mustCompileCase(t, "comment==Flaky")
	if !strings.HasPrefix(sqlStr, "EXISTS (SELECT 1 FROM case_comments cc") {
		t.Fatalf("comment== shape: %q", sqlStr)
	}
	if !strings.Contains(sqlStr, "cc.deleted_at IS NULL") {
		t.Fatalf("comment== must skip deleted bodies: %q", sqlStr)
	}
	if !strings.Contains(sqlStr, `LIKE ? ESCAPE '\'`) {
		t.Fatalf("comment== must be an escaped LIKE: %q", sqlStr)
	}
	if len(args) != 1 || args[0] != "%flaky%" {
		t.Fatalf("comment== args: %v", args)
	}

	// Wildcards in the term are literal.
	_, args = mustCompileCase(t, `comment==100%_done`)
	if args[0] != `%100\%\_done%` {
		t.Fatalf("wildcard escaping: %v", args)
	}
	// A backslash in the term escapes itself.
	_, args = mustCompileCase(t, `comment==a\b`)
	if args[0] != `%a\\b%` {
		t.Fatalf("backslash escaping: %v", args)
	}

	// The complement: NOT EXISTS (no comment mentions x — a case with
	// zero comments honestly matches).
	sqlStr, _ = mustCompileCase(t, "comment!=flaky")
	if !strings.HasPrefix(sqlStr, "NOT EXISTS (SELECT 1 FROM case_comments cc") {
		t.Fatalf("comment!= shape: %q", sqlStr)
	}

	// One search term; lists and ranges refuse.
	for _, f := range []string{"comment=in=(a,b)", "comment=gt=x", "comment=out=(a,b)"} {
		if _, _, err := compileCase(t, f); err == nil {
			t.Fatalf("%q should refuse", f)
		}
	}
}

func TestCompileCaseCollabOrderRejected(t *testing.T) {
	t.Parallel()
	// Set/substring filters are not columns: ordering refuses honestly
	// rather than emitting empty ORDER BY expressions.
	for _, field := range []string{"owner", "member", "reviewer", "watcher", "comment"} {
		_, _, aerr := parseOrder([]string{field + ":asc"}, resolveCase, "name", "asc")
		if aerr == nil || aerr.Code != "bad-order" {
			t.Fatalf("order by %s = %v, want bad-order", field, aerr)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	t.Parallel()
	if got := escapeLike(`a\b%c_d`); got != `a\\b\%c\_d` {
		t.Fatalf("escapeLike: %q", got)
	}
	if got := escapeLike("plain"); got != "plain" {
		t.Fatalf("escapeLike plain: %q", got)
	}
}

// mustCompileCase is compileCase with a fatal on error.
func mustCompileCase(t *testing.T, filter string) (string, []any) {
	t.Helper()
	sqlStr, args, err := compileCase(t, filter)
	if err != nil {
		t.Fatalf("compile %q: %v", filter, err)
	}
	return sqlStr, args
}

// fillSub substitutes the value predicate into a kSet template the way
// compileSetCmp does (test-local shorthand).
func fillSub(sub, val string) string {
	return strings.Replace(sub, "%s", val, 1)
}
