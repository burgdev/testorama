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
