package query

// The defect field registry's compile contract (openspec
// fix-defects-surfaces, task 1): the fragment addresses the defects
// table by its own alias, the kSet dimensions carry the
// occurrences/links joins, and CompileDefectFilter is the seam the
// server handler calls (triage composes the finished fragment — it
// cannot import this package without a cycle).

import (
	"strings"
	"testing"
)

func TestCompileDefectFilterTestrun(t *testing.T) {
	t.Parallel()
	sqlStr, args, aerr := CompileDefectFilter("testrun==trn_1")
	if aerr != nil {
		t.Fatalf("compile: %v", aerr)
	}
	if !strings.Contains(sqlStr, "defect_occurrences o") || !strings.Contains(sqlStr, "o.defect_id = defects.id") {
		t.Fatalf("the testrun join shape: %s", sqlStr)
	}
	if !strings.Contains(sqlStr, "o.testrun_id = ?") {
		t.Fatalf("the run predicate: %s", sqlStr)
	}
	if len(args) != 1 || args[0] != "trn_1" {
		t.Fatalf("args: %v", args)
	}
}

func TestCompileDefectFilterTestcaseSlots(t *testing.T) {
	t.Parallel()
	// four %s slots (links ∪ occurrences × id ∪ stable_key): an =in=
	// list renders IN (...) in EVERY slot with N args per slot — the
	// placeholder/arg parity law (compileSetCmp).
	sqlStr, args, aerr := CompileDefectFilter("testcase=in=(cs_1,cs_2)")
	if aerr != nil {
		t.Fatalf("compile: %v", aerr)
	}
	if got, want := strings.Count(sqlStr, "?"), len(args); got != want {
		t.Fatalf("placeholder/arg parity: %d placeholders, %d args\n%s", got, want, sqlStr)
	}
	for _, join := range []string{"defect_links dl", "defect_occurrences o", "tc.stable_key", "tc2.stable_key"} {
		if !strings.Contains(sqlStr, join) {
			t.Fatalf("missing %s in: %s", join, sqlStr)
		}
	}
	if strings.Count(sqlStr, "IN (?,?)") != 4 {
		t.Fatalf("the IN list must render in all four slots:\n%s", sqlStr)
	}
}

func TestCompileDefectFilterRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		filter string
		want   string
	}{
		{"flavor==salty", "unknown filter field"},
		{"status==exploded", "invalid value"},
		{"category==nope", "invalid value"},
		{"testrun=gt=run_1", "unsupported operator"},
		{"testcase=out=(a,b)", ""}, // =out= is legal (NOT the case universe)
	} {
		_, _, aerr := CompileDefectFilter(tc.filter)
		if tc.want == "" {
			if aerr != nil {
				t.Fatalf("%q: unexpected error %v", tc.filter, aerr)
			}
			continue
		}
		if aerr == nil || !strings.Contains(aerr.Message, tc.want) {
			t.Fatalf("%q: want error containing %q, got %v", tc.filter, tc.want, aerr)
		}
		if aerr.Status != 400 {
			t.Fatalf("%q: want 400, got %d", tc.filter, aerr.Status)
		}
	}
}

func TestCompileDefectFilterEmpty(t *testing.T) {
	t.Parallel()
	sqlStr, args, aerr := CompileDefectFilter("")
	if aerr != nil {
		t.Fatalf("empty filter: %v", aerr)
	}
	if sqlStr != "" || args != nil {
		t.Fatalf("empty filter must answer an empty fragment, got %q %v", sqlStr, args)
	}
}

// The title text field (openspec add-ui-page-anatomy, task 2.B's Go
// sub-zone): `title` is a NEW kText kind because no plain-column
// contains arm exists (kString goes compileColCmp to stringPred, which
// has no ~= case). ~= only, one term, `defects.title LIKE ? ESCAPE '\'`
// with the existing escapeLike: the SAME predicate ?q= applies in
// triage (title LIKE ?, per dialect), so the two reads agree on every
// plain word; the term's own % and _ are literal here where ?q= reads
// them as wildcards.
func TestDefectFilterTitleContains(t *testing.T) {
	t.Parallel()
	sqlStr, args, aerr := CompileDefectFilter("title~=card")
	if aerr != nil {
		t.Fatalf("compile: %v", aerr)
	}
	if sqlStr != `defects.title LIKE ? ESCAPE '\'` {
		t.Fatalf("the title predicate must be ?q='s own (title LIKE ?, escaped): %q", sqlStr)
	}
	if len(args) != 1 || args[0] != "%card%" {
		t.Fatalf("args: %v (want one, the term between two percent signs)", args)
	}
	// the term's wildcards are literal: % and _ escape, the search's
	// wildcards would not
	_, escArgs, aerr := CompileDefectFilter(`title~=50%_off`)
	if aerr != nil {
		t.Fatalf("compile a wildcard term: %v", aerr)
	}
	if len(escArgs) != 1 || escArgs[0] != `%50\%\_off%` {
		t.Fatalf("a wildcard term escapes its %% and _: %v", escArgs)
	}
}

func TestDefectFilterTitleComposes(t *testing.T) {
	t.Parallel()
	// the grammar's AND is `;` (rsql.go: `,` is OR): the bar's chips
	// serialize their chain with it, so the spec scenario's outcome
	// ("only the known defects whose title contains card") is this read
	sqlStr, args, aerr := CompileDefectFilter("title~=card;status==known")
	if aerr != nil {
		t.Fatalf("compile: %v", aerr)
	}
	if !strings.Contains(sqlStr, `defects.title LIKE ? ESCAPE '\'`) || !strings.Contains(sqlStr, "defects.state = ?") || !strings.Contains(sqlStr, " AND ") {
		t.Fatalf("the title term composes with the structured terms:\n%s", sqlStr)
	}
	if got, want := strings.Count(sqlStr, "?"), len(args); got != want {
		t.Fatalf("placeholder/arg parity: %d placeholders, %d args\n%s", got, want, sqlStr)
	}
	if args[0] != "%card%" || args[1] != "known" {
		t.Fatalf("args: %v", args)
	}
	// the bar's rawGrammar shape: each bare word its own title~= term,
	// joined with the grammar's AND ("card form" narrows to the titles
	// holding both words, in any position; never the phrase)
	both, bothArgs, aerr := CompileDefectFilter("title~=card;title~=form")
	if aerr != nil {
		t.Fatalf("compile two title terms: %v", aerr)
	}
	if strings.Count(both, `defects.title LIKE ? ESCAPE '\'`) != 2 || !strings.Contains(both, " AND ") {
		t.Fatalf("two title terms AND two predicates:\n%s", both)
	}
	if len(bothArgs) != 2 || bothArgs[0] != "%card%" || bothArgs[1] != "%form%" {
		t.Fatalf("two title terms' args: %v", bothArgs)
	}
}

func TestDefectFilterTitleRefusals(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		filter string
		want   string
	}{
		{"tittle~=card", "unknown filter field"}, // a near-miss key: the registry stays closed
		{"title==card", "unsupported operator"},  // the one operator the text field lacks
		{"title!=card", "unsupported operator"},
		{"title=in=(a,b)", "one search term"},
		{"title=gt=card", "unsupported operator"}, // a text has no order
	} {
		_, _, aerr := CompileDefectFilter(tc.filter)
		if aerr == nil || !strings.Contains(aerr.Message, tc.want) {
			t.Fatalf("%q: want error containing %q, got %v", tc.filter, tc.want, aerr)
		}
		if aerr.Status != 400 {
			t.Fatalf("%q: want 400, got %d", tc.filter, aerr.Status)
		}
	}
}
