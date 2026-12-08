package query

// fix-label-leaf-expansion — the label kind addressable in the testrun filter
// (the leaf fetch), the pins P1 to P5b and P7 of the change's design 4, on both
// engines (SQLite and Postgres; the loud skip without docker is bootBadgePG's).
// Each pin names its mutant in the comment above it.

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// llRun is one fixture testrun: its verdict and its results. A result is
// (latest?, hidden?, label values of kind env).
type llRes struct {
	latest, hidden bool
	env            []string
	other          [][2]string // extra (kind, value) pairs on the result
}

type llRun struct {
	id, verdict string
	props       [][2]string
	results     []llRes
}

var llRID int64 = 5000

func seedLL(t *testing.T, s *Service, project string, kinds []model.LabelKind, runs []llRun) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", project, err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, project, project)
	for _, k := range kinds {
		if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, project, "test", k); aerr != nil {
			t.Fatalf("seed kind %s: %v", k.Kind, aerr)
		}
	}
	for i, r := range runs {
		created := int64(1000 * (i + 1))
		must(`INSERT INTO testruns (id, project_id, lifecycle, title, verdict, finished_at, created_at,
			cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails)
			VALUES (?, ?, 'finished', ?, ?, ?, ?, 5, 1, 0, 0, 0, 6, 0, 0, 0)`,
			r.id, project, "title-"+r.id, r.verdict, created, created)
		for _, kv := range r.props {
			must(`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value) VALUES (?, ?, ?, 'file', NULL)`, r.id, kv[0], kv[1])
		}
		for _, res := range r.results {
			llRID++
			rid := llRID
			resID := fmt.Sprintf("llres-%d", rid)
			latest, hidden := 0, 0
			if res.latest {
				latest = 1
			}
			if res.hidden {
				hidden = 1
			}
			must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
				VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, "case-"+resID, project, "sk-"+resID, "fn-"+resID, "n-"+resID, r.id)
			must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, hidden, name, full_name, created_at)
				VALUES (?, ?, ?, ?, ?, 'f.json', 1, 'passed', ?, ?, ?, ?, 1)`, rid, resID, r.id, project, "case-"+resID, latest, hidden, "n-"+resID, "fn-"+resID)
			i := int64(0)
			for _, v := range res.env {
				must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (?, ?, 'env', ?, 0)`, rid*10+i, resID, v)
				i++
			}
			for _, kv := range res.other {
				must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (?, ?, ?, ?, 0)`, rid*10+i, resID, kv[0], kv[1])
				i++
			}
		}
	}
}

func llIDs(s *Service, project, filter string) ([]string, int) {
	list, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, project, ListOpts{Filter: filter, Limit: 100, Order: []string{"id"}})
	if aerr != nil {
		return nil, aerr.Status
	}
	ids := []string{}
	for _, it := range list.Items {
		ids = append(ids, it.ID)
	}
	return ids, 200
}

func seedLLAll(t *testing.T, s *Service) {
	t.Helper()
	l := func(env ...string) llRes { return llRes{latest: true, env: env} }
	kinds := []model.LabelKind{
		{Kind: "env", DisplayName: "environment", Status: model.LabelKindConfirmed},
		{Kind: "build-number", Status: model.LabelKindConfirmed},
		{Kind: "secret", Status: model.LabelKindConfirmed, Hidden: true},
		{Kind: "wip", Status: model.LabelKindDraft},
	}
	aOther := [][2]string{{"build-number", "canary"}, {"secret", "sv"}, {"wip", "wv"}}
	seedLL(t, s, "lla", kinds, []llRun{
		{id: "a", verdict: "failed", results: []llRes{l("linux"), l("linux"), {latest: true, env: []string{"linux"}, other: aOther}}},
		{id: "b", verdict: "passed", props: p("label.secret", "p", "label.wip", "q"), results: []llRes{{latest: false, env: []string{"linux"}}, l()}},
		{id: "c", verdict: "passed", results: []llRes{{latest: true, hidden: true, env: []string{"linux"}}}},
		{id: "d", verdict: "passed", results: []llRes{l("mac")}},
		{id: "e", verdict: "failed", results: []llRes{l("linux"), l("mac")}},
		{id: "f", verdict: "passed", props: p("label.env", "propval"), results: []llRes{l()}},
		{id: "g", verdict: "passed", results: []llRes{l("")}},
		{id: "h", verdict: "passed", results: []llRes{l("", "linux")}},
	})
	// a confirmed property named label.env (the typed overlay) on f.
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO property_keys (project_id, key, parent_key, type, status, updated_at) VALUES ('lla', 'label.env', '', 'text', 'confirmed', 1)`)); err != nil {
		t.Fatal(err)
	}
	// llb: no env kind; a dotted run property label.ghost.
	seedLL(t, s, "llb", nil, []llRun{
		{id: "x", verdict: "passed", props: p("label.ghost", "g"), results: []llRes{l()}},
		{id: "y", verdict: "passed", results: []llRes{l("linux")}},
	})
}

func checkLabelLeaf(t *testing.T, s *Service) {
	seedLLAll(t, s)
	// helpers(t) binds the assertions to one subtest's t.
	helpers := func(t *testing.T) (func(project, filter string, ids ...string), func(project, filter string)) {
		want := func(project, filter string, ids ...string) {
			t.Helper()
			got, st := llIDs(s, project, filter)
			if st != 200 {
				t.Fatalf("%s %q: status %d", project, filter, st)
			}
			nvEq(t, project+" "+filter, got, append([]string{}, ids...))
		}
		refused := func(project, filter string) {
			t.Helper()
			if _, st := llIDs(s, project, filter); st != 400 {
				t.Fatalf("%s %q: status %d, want 400", project, filter, st)
			}
		}
		return want, refused
	}
	// P1 — mutants: the property path kept (0 rows); the is_latest probe
	// dropped (b answers); the hidden probe dropped (c answers).
	t.Run("P1", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		want("lla", "label.env==linux", "a", "e", "h")
		want("lla", "label.env==mac", "d", "e")
		want("lla", "'label.env'==linux", "a", "e", "h")
	})
	// P2 — mutants: IN ('') alone; the anti-join alone; NOT EXISTS (value <> '').
	t.Run("P2", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		want("lla", "label.env==''", "b", "c", "f", "g", "h")
		groups := nvList(t, s, "lla", "label.env")
		if got := nvCounts(groups)[""]; got != 5 {
			t.Fatalf("the no value group counts %d, want 5 (the leaf's runs)", got)
		}
	})
	// P3 — mutants: the NOT dropped; =out= negating each value apart; the probe
	// ORed into the rest; the empty literal in a list read as IN ('').
	t.Run("P3", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		want("lla", "label.env!=linux", "b", "c", "d", "f", "g")
		want("lla", "label.env=in=(mac,'')", "b", "c", "d", "e", "f", "g", "h")
		want("lla", "label.env=out=(mac,'')", "a")
		want("lla", "verdict==failed;label.env==linux", "a", "e")
		want("lla", "verdict==passed;label.env==linux", "h")
	})
	// P4 — mutants: the typed overlay consulted before the registry (f answers
	// the property's value); every label.* routed unconditionally (the hidden
	// and draft kinds' label values answer).
	t.Run("P4", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		want("lla", "label.env==propval")
		want("lla", "label.secret==sv")
		want("lla", "label.secret==p", "b")
		want("lla", "label.wip==wv")
		want("lla", "label.wip==q", "b")
		want("llb", "label.ghost==g", "x")
		want("llb", "label.env==linux")
	})
	// P5 — mutants: isnull falling through to the property path (every run);
	// the ordering operators or ~= accepted.
	t.Run("P5", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		for _, f := range []string{"label.env=isnull=true", "label.env=isnull=false", "label.env=gt=a", "label.env=ge=a", "label.env=lt=a", "label.env~=a"} {
			refused("lla", f)
		}
		_, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "lla", ListOpts{Order: []string{"label.env:asc"}, Limit: 10})
		if aerr == nil || aerr.Status != 400 {
			t.Fatalf("order=label.env:asc: %v, want 400", aerr)
		}
	})
	// P7 — mutants: the property path kept for the hyphenated kind (0 rows);
	// the bare spelling accepted (the grammar widened).
	t.Run("P7", func(t *testing.T) {
		want, refused := helpers(t)
		_, _ = want, refused
		want("lla", "'label.build-number'==canary", "a")
		refused("lla", "label.build-number==canary")
	})
}

func TestLabelLeaf(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) { checkLabelLeaf(t, newDashTestService(t)) })
	t.Run("postgres", func(t *testing.T) { checkLabelLeaf(t, bootBadgePG(t)) })
}

// P5b — mutant: the parseOrder guard dropped (an empty order expression would
// reach ORDER BY).
func TestLabelLeafParseOrderGuard(t *testing.T) {
	stub := func(name string) (fieldDef, bool) { return fieldDef{prop: "env", kind: kLabelSet}, true }
	_, _, aerr := parseOrder([]string{"label.env:asc"}, stub, "created", "desc")
	if aerr == nil || aerr.Status != 400 || !strings.Contains(aerr.Message, "label.env") {
		t.Fatalf("parseOrder over a label-lane def: %v, want a 400 naming the field", aerr)
	}
}

// llListSQL compiles a testrun filter the way the testruns list, groups, facets
// and counts do (compileTestRunWhere: the project predicate, the hidden seam,
// the filter) and wraps it in the list's shape over `testruns l`.
func llListSQL(t *testing.T, s *Service, project, filter string) (string, []any) {
	t.Helper()
	ast, err := ParseFilter(filter)
	if err != nil {
		t.Fatalf("ParseFilter(%q): %v", filter, err)
	}
	where, args, aerr := s.compileTestRunWhere(context.Background(), model.DefaultOrgID, project, ast, false)
	if aerr != nil {
		t.Fatalf("compileTestRunWhere(%q): %v", filter, aerr)
	}
	return "SELECT l.id FROM testruns l WHERE " + where, args
}

// llResultsSQL compiles a testrun-prefixed filter the way the results and
// history lists do (resultFieldResolver over the `l` join) and wraps it in the
// results-over-runs shape the surfaces run.
func llResultsSQL(t *testing.T, s *Service, project string, scope []string, filter string) (string, []any) {
	t.Helper()
	ast, err := ParseFilter(filter)
	if err != nil {
		t.Fatalf("ParseFilter(%q): %v", filter, err)
	}
	resolve, aerr := s.resultFieldResolver(context.Background(), model.DefaultOrgID, project, scope, ast)
	if aerr != nil {
		t.Fatalf("resolver: %v", aerr)
	}
	fsql, args, cerr := compileFilter(ast, resolve)
	if cerr != nil {
		t.Fatalf("compile %q: %v", filter, cerr)
	}
	return "SELECT DISTINCT r.testrun_id FROM test_results r JOIN testruns l ON l.id = r.testrun_id WHERE l.project_id = '" + project + "' AND (" + fsql + ")", args
}

// llPlan answers the engine's plan text for a query (EXPLAIN QUERY PLAN on
// SQLite, EXPLAIN on Postgres), every row's cells joined.
func llPlan(t *testing.T, s *Service, q string, args []any) string {
	t.Helper()
	prefix := "EXPLAIN "
	if s.db.Dialect == "sqlite" {
		prefix = "EXPLAIN QUERY PLAN "
	}
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(prefix+q), args...)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []string
	for rows.Next() {
		cells := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range cells {
			ptrs[i] = &cells[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		for _, c := range cells {
			out = append(out, c.String)
		}
		out = append(out, "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("plan rows: %v", err)
	}
	return strings.Join(out, " ")
}

// llRunsOver runs the results-over-runs query and answers the distinct run ids.
func llRunsOver(t *testing.T, s *Service, q string, args []any) []string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(q+" ORDER BY 1"), args...)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("run rows: %v", err)
	}
	return ids
}

// S1/S2 (the security review): the probe is row-independent, evaluated ONCE per
// statement on each engine, on BOTH surfaces — the list's shape (`label.<kind>`
// over `testruns l`: S1) and the results-filter shape (`testrun.label.<kind>`
// over the l join: S2). The proof is the engine's plan: SQLite plans an
// uncorrelated LIST SUBQUERY (a correlated probe prints CORRELATED); Postgres
// evaluates every probe as a hashed SubPlan (a re-run prints `(SubPlan n)` or
// `alternatives:`) and NEVER as a Semi Join — a bare top-level IN is pulled up
// into one, run per outer row on either surface, which is why the valued part
// is fenced as NOT (l.id NOT IN (...)) (fix round 2, F1). Mutants, each red on
// both engines: the probe made row-dependent again (`AND lv.project_id =
// l.project_id`: SQLite CORRELATED, Postgres a per-row SubPlan); the fence
// dropped, the bare IN back (Postgres a join at the valued form).
func TestLabelLeafEvaluatedOnce(t *testing.T) {
	check := func(t *testing.T, s *Service) {
		seedLLAll(t, s)
		perrow := regexp.MustCompile(`\(SubPlan \d+\)|alternatives:`)
		shapes := []struct {
			name, field string
			sql         func(string) (string, []any)
		}{
			{"list", "label.env", func(f string) (string, []any) { return llListSQL(t, s, "lla", f) }},
			{"results", "testrun.label.env", func(f string) (string, []any) {
				return llResultsSQL(t, s, "lla", []string{"lla"}, f)
			}},
		}
		for _, sh := range shapes {
			for _, op := range []string{"==''", "==linux", "!=linux", "=in=(mac,'')", "=out=(mac,'')"} {
				f := sh.field + op
				q, a := sh.sql(f)
				plan := llPlan(t, s, q, a)
				what := sh.name + " " + f
				if s.db.Dialect == "sqlite" {
					if strings.Contains(plan, "CORRELATED") || !strings.Contains(plan, "LIST SUBQUERY") {
						t.Errorf("%s: the probe is not one uncorrelated list subquery:\n%s", what, plan)
					}
					continue
				}
				switch {
				case strings.Contains(plan, "Semi Join"):
					t.Errorf("%s: the probe is pulled up into a semi join, run per outer row:\n%s", what, plan)
				case perrow.MatchString(plan):
					t.Errorf("%s: the probe is re-run per row (a non-hashed SubPlan):\n%s", what, plan)
				case !strings.Contains(plan, "label_values") || !strings.Contains(plan, "hashed SubPlan"):
					t.Errorf("%s: no hashed SubPlan over the probe:\n%s", what, plan)
				}
			}
		}
	}
	t.Run("sqlite", func(t *testing.T) { check(t, newDashTestService(t)) })
	t.Run("postgres", func(t *testing.T) {
		check(t, bootBadgePG(t))
	})
	// P1 seeds only its own big project: the planner sizes the probe as the
	// rows per distinct label, so the small landed seed must not dilute it.
	t.Run("postgres hashed by testruns", func(t *testing.T) { checkLabelLeafHashByRuns(t, bootBadgePG(t)) })
}

// llPlanWorkMem is llPlan on Postgres inside a transaction with the given
// work_mem set LOCAL, so hash_mem (2 x work_mem) is the statement's budget.
func llPlanWorkMem(t *testing.T, s *Service, workMem, q string, args []any) string {
	t.Helper()
	ctx := context.Background()
	tx, err := s.db.Read.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SET LOCAL work_mem = '"+workMem+"'"); err != nil {
		t.Fatalf("set work_mem: %v", err)
	}
	rows, err := tx.QueryContext(ctx, s.db.Rebind("EXPLAIN "+q), args...)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("plan rows: %v", err)
	}
	return strings.Join(out, "\n")
}

// P1 (fix-label-leaf-hash-by-runs), Postgres: with work_mem 64kB (hash_mem
// 128 kB) and about 5k (result, env) pairs (the budget holds about 4k rows of this
// width) over a handful of testruns, the
// list's shape still plans every probe a hashed SubPlan: the probe is sized by
// testruns (DISTINCT), not by results. Mutant: DISTINCT dropped reds `list
// label.env==linux` and `list label.env==` the empty value (a plain SubPlan over a
// Materialize).
func checkLabelLeafHashByRuns(t *testing.T, s *Service) {
	kinds := []model.LabelKind{{Kind: "env", Status: model.LabelKindConfirmed}}
	var runs []llRun
	for i := 0; i < 4; i++ {
		var rs []llRes
		for j := 0; j < 1300; j++ {
			rs = append(rs, llRes{latest: true, env: []string{"linux"}})
		}
		runs = append(runs, llRun{id: fmt.Sprintf("big%d", i), verdict: "passed", results: rs})
	}
	seedLL(t, s, "llbig", kinds, runs)
	for _, tbl := range []string{"label_values", "result_labels", "test_results", "testruns"} {
		if _, err := s.db.Write.ExecContext(context.Background(), "ANALYZE "+tbl); err != nil {
			t.Fatalf("analyze %s: %v", tbl, err)
		}
	}
	perrow := regexp.MustCompile(`\(SubPlan \d+\)|alternatives:`)
	for _, op := range []string{"==''", "==linux", "!=linux", "=in=(linux,'')", "=out=(linux,'')"} {
		f := "label.env" + op
		q, a := llListSQL(t, s, "llbig", f)
		plan := llPlanWorkMem(t, s, "64kB", q, a)
		what := "list " + f
		switch {
		case strings.Contains(plan, "Semi Join"):
			t.Errorf("%s: pulled up into a semi join:\n%s", what, plan)
		case perrow.MatchString(plan):
			t.Errorf("%s: the probe is not hashed at hash_mem 128 kB (sized by results?):\n%s", what, plan)
		case !strings.Contains(plan, "hashed SubPlan"):
			t.Errorf("%s: no hashed SubPlan over the probe:\n%s", what, plan)
		}
	}
}

// The results and history filters carry the label lane too (`testrun.label.*`
// through resultFieldResolver): the same membership as the testruns list, and
// the probe's project scope holds even with no outer project predicate (a run of
// another project carrying the same kind and value never answers: mutant, the
// scope dropped, reds the leak leg).
func TestLabelLeafResultsAndScope(t *testing.T) {
	check := func(t *testing.T, s *Service) {
		seedLLAll(t, s)
		for filter, want := range map[string][]string{
			"testrun.label.env==linux":       {"a", "e", "h"},
			"testrun.label.env==''":          {"b", "c", "f", "g", "h"},
			"testrun.label.env!=linux":       {"b", "c", "d", "f", "g"},
			"testrun.label.env=out=(mac,'')": {"a"},
		} {
			q, a := llResultsSQL(t, s, "lla", []string{"lla"}, filter)
			got := llRunsOver(t, s, q, a)
			// c's only result is a hidden latest one; the result query itself does
			// not filter hidden results, so every run with a result appears.
			nvEq(t, "results "+filter, got, want)
		}
		// the leak leg: scope lla, NO outer project predicate; llb's run y carries
		// env=linux in the same store.
		ast, _ := ParseFilter("label.env==linux")
		resolve, aerr := s.testRunFieldResolver(context.Background(), model.DefaultOrgID, "lla", []string{"lla"}, ast)
		if aerr != nil {
			t.Fatal(aerr)
		}
		fsql, args, err := compileFilter(ast, resolve)
		if err != nil {
			t.Fatal(err)
		}
		got := llRunsOver(t, s, "SELECT l.id AS testrun_id FROM testruns l WHERE "+fsql, args)
		nvEq(t, "scope lla over every run", got, []string{"a", "e", "h"})
	}
	t.Run("sqlite", func(t *testing.T) { check(t, newDashTestService(t)) })
	t.Run("postgres", func(t *testing.T) { check(t, bootBadgePG(t)) })
}
