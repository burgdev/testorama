// B3-02 (fable Block 3): the compile conformance matrix. Every field
// kind × operator, on every list surface, must be either a FilterError
// (a 400 naming the pair) or SQL that EXECUTES — the "?" count equal to
// the arg count and a real query on the dialect. branch~=main compiled
// to "p.value ? ?" (two args, three placeholders — a 500 on both
// dialects) before; this test is the gate that makes that class of bug
// loud. The Postgres twin lives in conformance_matrix_postgres_test.go.
//
// B3R2-07 closed the matrix's own gaps: the operator list is DERIVED
// from the grammar (validOps — a new operator rides automatically), the
// two missing resolvers (resolveRequirement, resolveHistoryField) are
// in, the untyped property lanes get numeric/date/junk literal shapes
// (the num_value ordering branch and the date-only lexical branch run
// in the matrix, not only in props_num_test), and the fixture is
// POPULATED — one run per value shape, with properties, derived rows,
// results, cases, requirements and milestones in place. Postgres
// catches type errors at plan time but raises cast and overflow errors
// only on ROWS: an empty dataset could never surface the row-level
// class behind the original B3-01 Postgres leg. A cell that breaks on
// a populated row fails naming the surface, field and operator.
package query

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// matrixOperators is DERIVED from the grammar (fable B3R2-07(7)): the
// matrix walks rsql.go's validOps, so an operator added to the grammar
// rides the matrix automatically. The old hand copy could drift — a
// new grammar operator absent from the matrix reached sqlOp's "?"
// default with no failing cell.
var matrixOperators = grammarOperators()

func grammarOperators() []string {
	ops := make([]string, 0, len(validOps))
	for op := range validOps {
		ops = append(ops, op)
	}
	sort.Strings(ops)
	return ops
}

// historyFields is the history surface's registry view:
// resolveHistoryField maps `created` to the RUN's created_at
// (l.created_at — the history page orders by it) and everything else
// rides the results registry.
var historyFields = func() map[string]fieldDef {
	m := make(map[string]fieldDef, len(resultFields)+1)
	for k, v := range resultFields {
		m[k] = v
	}
	m["created"] = fieldDef{expr: "l.created_at", kind: kDateMs}
	return m
}()

// matrixValueFor picks a representative value for a field def: every
// operator gets a value its field's kind can meaningfully carry — cells
// whose value is invalid (lifecycle==exploded) legitimately 400; the
// matrix accepts that, it refuses nothing-but-500s.
func matrixValueFor(name string, d fieldDef, list bool) string {
	v := "main"
	switch d.kind {
	case kNumber:
		v = "1"
	case kBool, kIsNull:
		v = "true"
	case kDateMs:
		v = "2026-01-01"
	case kPropNum:
		v = "40"
	case kFTS:
		v = "timeout"
	case kMilestone:
		v = "@current"
	case kPropTyped:
		switch d.propType {
		case "int", "float":
			v = "1"
		case "date":
			v = "2026-01-01"
		case "commit":
			v = "abc1234"
		case "semver":
			v = "1.2.3"
		}
	}
	if d.kind == kVocab && len(d.vocab) > 0 {
		v = d.vocab[0]
	}
	if list {
		return "(" + v + ",other)"
	}
	return v
}

// matrixShapeValues is the value-shape axis of the POPULATED fixture
// (fable B3R2-07(1)): every shape the property planes can carry, per
// key, as real rows — junk text, mixed junk, extremes, date shapes.
// The num_value projection is maintained by the seeder under the same
// strict grammar the ingest writer uses (model.PropNumProjection), so
// junk and out-of-range shapes store NULL, never a coerced 0.
var matrixShapeValues = []string{
	"abc", "12abc", "", // junk text — no numeric projection
	"10", "2.5", "-7", "1e5", // strict-grammar numerics
	"1500000001",               // above Postgres int4 (the B3R2-01 overflow shape)
	"1700000000000",            // 13-digit ms (the heartbeat / date-ms shape)
	"9999999999999999999",      // 19 digits: int64-overflow TEXT, float64-exact projection
	"1e999",                    // grammar-valid, out of float64 range — NULL projection
	"2026-01-01",               // date-only (the lexical branch)
	"2026-12-31T23:59:59.999Z", // RFC3339
}

// TestCompilePlaceholderParity: every static field × operator compiles
// to SQL whose placeholder count equals its arg count (the compile-level
// half of the matrix; execution is the service-level half below). All
// five field resolvers ride the loop (B3R2-07(3)): the testRun, result
// and case registries, the requirements registry, and the history view's
// resolver (created → the run's created_at over the results registry).
func TestCompilePlaceholderParity(t *testing.T) {
	t.Parallel()
	trFields := make(map[string]fieldDef, len(testRunFields)+1)
	for k, v := range testRunFields {
		trFields[k] = v
	}
	trFields["mx.untyped"] = fieldDef{prop: "mx.untyped", kind: kProp} // the property fallback
	registries := []struct {
		name    string
		resolve resolver
		fields  map[string]fieldDef
	}{
		{"testRun", resolveTestRun, trFields},
		{"result", resolveResult, resultFields},
		{"case", resolveCase, caseFields},
		{"requirement", resolveRequirement, requirementFields},
		{"history", resolveHistoryField, historyFields},
		{"defect", resolveDefect, defectFields},
	}
	for _, reg := range registries {
		for name, def := range reg.fields {
			for _, op := range matrixOperators {
				for _, list := range []bool{false, true} {
					filter := fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, list))
					ast, perr := parseFilterString(filter)
					if perr != nil {
						continue // a parse refusal is a 400 cell: legal (lists on non-list ops)
					}
					sqlStr, args, cerr := compileFilter(ast, reg.resolve)
					if cerr != nil {
						continue // a 400 cell: legal
					}
					if got, want := countPlaceholders(sqlStr), len(args); got != want {
						t.Errorf("%s: %q compiled to %d placeholders with %d args:\n%s",
							reg.name, filter, got, want, sqlStr)
					}
				}
			}
		}
	}
}

func parseFilterString(s string) (node, error) { return ParseFilter(s) }

// runMatrixSurface executes every field × operator through the real
// list endpoint on the given service: each cell is a 400 (FilterError)
// or executes; ANY other status is a failure of the matrix naming the
// surface, field and operator (a populated-row cast/overflow error
// surfaces as a 500 here — the B3-01/B3R2-01 class, B3R2-07(1)).
func runMatrixSurface(t *testing.T, s *Service, surface, field, op, filter string) {
	t.Helper()
	ctx := context.Background()
	var aerr *ingest.APIError
	switch surface {
	case "testRun":
		_, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "matrix", ListOpts{Filter: filter, Limit: 5})
	case "result":
		_, aerr = s.ListResults(ctx, model.DefaultOrgID, "matrix", "run-matrix", ListOpts{Filter: filter, Limit: 5})
	case "case":
		_, aerr = s.ListCases(ctx, model.DefaultOrgID, "matrix", ListOpts{Filter: filter, Limit: 5})
	case "requirement":
		_, _, aerr = s.ListRequirements(ctx, model.DefaultOrgID, "matrix", ListOpts{Filter: filter, Limit: 5})
	case "history":
		_, aerr = s.CaseHistory(ctx, model.DefaultOrgID, "matrix", "case-matrix", ListOpts{Filter: filter, Limit: 5})
	}
	if aerr == nil {
		return
	}
	if aerr.Status != 400 {
		t.Fatalf("[%s] %s %s (%q): status %d (%s) — a field×operator pair must 400 or execute, never this",
			surface, field, op, filter, aerr.Status, aerr.Code)
	}
}

// seedMatrixTypes registers one CONFIRMED property key per type plus a
// derived group key, so the typed lanes ride the matrix too.
func seedMatrixTypes(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	rows := []struct{ key, parent, typ string }{
		{"mx.int", "", "int"},
		{"mx.float", "", "float"},
		{"mx.commit", "", "commit"},
		{"mx.semver", "", "semver"},
		{"mx.date", "", "date"},
		{"mx.enum", "", "enum"},
		{"mx.text", "", "text"},
		{"mx.version.major", "mx.version", "int"},
	}
	for _, r := range rows {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
				values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
			VALUES (?, 'matrix', ?, ?, ?, '', 'confirmed', 1, 1, 1, 1, 1, 'matrix')`),
			model.DefaultOrgID, r.key, r.parent, r.typ); err != nil {
			t.Fatalf("seed property_key %s: %v", r.key, err)
		}
	}
}

// matrixPropKeys are the property keys whose rows carry every value
// shape: the seven confirmed keys, the derived group's parent, and
// mx.untyped (deliberately UNREGISTERED — the kProp fallback lane).
// build.name / build.order ride the same rows (the registry's kProp /
// kPropNum fields).
var matrixPropKeys = []string{
	"mx.int", "mx.float", "mx.commit", "mx.semver", "mx.date", "mx.enum",
	"mx.text", "mx.version", "mx.untyped", "build.name", "build.order",
}

// seedMatrixRows populates the fixture (fable B3R2-07(1)): the matrix
// used to execute against an EMPTY dataset — one run, no properties, no
// results — so row-level cast/overflow errors (the class behind the
// original B3-01 Postgres leg and B3R2-01) could never surface. Now
// every lane sees real rows: one run per value shape with property rows
// under every key (num_value maintained under the writer's strict
// grammar), derived rows (numeric projections AND junk-text rows with
// NULL projections), results with extreme durations and boundary dates,
// a case with its aggregate, owner member and comment, requirements
// (one linked — the coverage subqueries walk rows), and a milestone
// with an alias assigned to the result-surface run.
func seedMatrixRows(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	ex := func(what, sqlStr string, args ...any) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(sqlStr), args...); err != nil {
			t.Fatalf("seed %s: %v", what, err)
		}
	}
	// Boundary date-ms values for the kDateMs columns: epoch edges, the
	// 2024/2025 day boundary, the 13-digit heartbeat shape, year 2100.
	created := []int64{0, 1, 1735689599999, 1735689600000, 1700000000000, 4102444800000}
	lifecycles := []string{"live", "finished", "closed"}
	verdicts := []string{"passed", "failed", "broken", "skipped"}
	for i, v := range matrixShapeValues {
		runID := fmt.Sprintf("run-mx-%d", i)
		c := created[i%len(created)]
		var finished any
		if lifecycles[i%3] != "live" {
			finished = c + 1
		}
		ex("shape run", `
			INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, verdict,
				created_at, started_at, finished_at, cnt_passed, cnt_failed, cnt_total)
			VALUES (?, 'matrix', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			runID, "matrix#shape"+strconv.Itoa(i), "shape "+v, lifecycles[i%3],
			verdicts[i%4], c, c, finished, int64(i%3), int64(i%2), int64(i%3+i%2))
		for _, key := range matrixPropKeys {
			ex("prop row", `
				INSERT INTO testrun_properties (org_id, testrun_id, key, value, source, num_value)
				VALUES (?, ?, ?, ?, 'file', ?)`,
				model.DefaultOrgID, runID, key, v, model.PropNumProjection(v))
		}
		// Derived rows: the numeric projection where the shape carries
		// one, junk-text rows (NULL projection) where it does not — the
		// derived lane sees both, like a type-drifted group value.
		var num any
		if n, ok := model.PropNumValue(v); ok {
			num = n
		}
		ex("derived row", `
			INSERT INTO testrun_derived (org_id, testrun_id, key, value, num_value)
			VALUES (?, ?, 'mx.version.major', ?, ?)`, model.DefaultOrgID, runID, v, num)
	}
	// The result surface's run (the seeded run-matrix): counters and a
	// failed verdict walk the presented-verdict branches; the milestone
	// assignment + alias make the milestone lanes walk rows (the
	// milestone rows land first — run-matrix references mst-matrix).
	ex("milestone", `
		INSERT INTO milestones (id, org_id, project_id, name, created_at, updated_at)
		VALUES ('mst-matrix', ?, 'matrix', 'v1.0', 1, 1)`, model.DefaultOrgID)
	ex("milestone alias", `
		INSERT INTO milestone_aliases (project_id, org_id, milestone_id, name, created_at)
		VALUES ('matrix', ?, 'mst-matrix', 'GA', 1)`, model.DefaultOrgID)
	ex("result run", `
		INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, verdict,
			created_at, started_at, finished_at, cnt_passed, cnt_failed, cnt_new_fails, cnt_total,
			milestone_id, milestone_source)
		VALUES ('run-matrix', 'matrix', 'matrix#1', 'the matrix run', 'finished', 'failed',
			1700000000000, 1700000000000, 1700000000999, 1, 2, 1, 3, 'mst-matrix', 'manual')`)
	// The case plane: a case with its aggregate, an owner member and a
	// comment (the kSet/kSub EXISTS shapes walk rows, not empty sets).
	ex("user", `
		INSERT INTO users (id, org_id, login, created_at)
		VALUES ('usr_matrixuser0000000000000000', ?, 'matrix-owner', 1)`, model.DefaultOrgID)
	ex("case", `
		INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name,
			first_seen_testrun_id, first_seen_at)
		VALUES ('case-matrix', 'matrix', 'hi:matrix', 'history-id', 'Suite.matrix', 'matrix', 'run-matrix', 1)`)
	ex("case aggregate", `
		INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, last_testrun_id, runs, flaky_ever)
		VALUES ('case-matrix', 'matrix', 'failed', 1700000000000, 'run-matrix', 2, 1)`)
	ex("case member", `
		INSERT INTO case_members (case_id, user_id, org_id, role, display_name, added_at, added_by)
		VALUES ('case-matrix', 'usr_matrixuser0000000000000000', ?, 'owner', 'matrix-owner', 1, 'matrix')`,
		model.DefaultOrgID)
	ex("case comment", `
		INSERT INTO case_comments (id, org_id, project_id, case_id, author, body, created_at)
		VALUES ('cmt-matrix', ?, 'matrix', 'case-matrix', 'user:usr_matrixuser0000000000000000', 'flaky on the boundary', 1)`,
		model.DefaultOrgID)
	// Results with extreme durations (BIGINT-legal) and boundary dates.
	for i, r := range []struct {
		id, status string
		duration   int64
		start      int64
	}{
		{"res-mx-1", "passed", 1500000001, 1735689599999},
		{"res-mx-2", "failed", 1, 1735689600000},
		{"res-mx-3", "broken", 9007199254740993, 1700000000000},
	} {
		ex("result", `
			INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
				name, full_name, start_ms, stop_ms, duration_ms, created_at)
			VALUES (?, ?, 'run-matrix', 'matrix', 'case-matrix', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			int64(i), r.id, r.id+".json", i, r.status, "case "+r.id, "Suite."+r.id,
			r.start, r.start+r.duration, r.duration, 1700000000000+int64(i))
	}
	// Requirements: one linked to the case (the coverage subqueries walk
	// requirement_links + case_aggregates rows), one draft/unlinked.
	ex("requirement", `
		INSERT INTO requirements (id, org_id, project_id, key, title, status, source, created_at, updated_at)
		VALUES ('req-matrix-1', ?, 'matrix', 'REQ-1', 'the matrix requirement', 'active', 'manual', 1, 1)`,
		model.DefaultOrgID)
	ex("requirement", `
		INSERT INTO requirements (id, org_id, project_id, key, title, status, source, created_at, updated_at)
		VALUES ('req-matrix-2', ?, 'matrix', 'REQ-2', 'the untested one', 'draft', 'manual', 2, 2)`,
		model.DefaultOrgID)
	ex("requirement link", `
		INSERT INTO requirement_links (requirement_id, case_id, org_id, project_id, source, created_at, created_by)
		VALUES ('req-matrix-1', 'case-matrix', ?, 'matrix', 'manual', 1, 'matrix')`, model.DefaultOrgID)
}

// TestCompileConformanceMatrix is the durable gate (SQLite lane): every
// registry field, one untyped key, one key per confirmed type × every
// operator, executed end to end over a POPULATED dataset.
func TestCompileConformanceMatrix(t *testing.T) {
	t.Parallel()
	s := newMatrixService(t)
	runConformanceMatrix(t, s)
}

func newMatrixService(t *testing.T) *Service {
	t.Helper()
	s := newMstTestService(t)
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('matrix', 'matrix', 1)`); err != nil {
		t.Fatal(err)
	}
	seedMatrixTypes(t, s)
	// seedMatrixRows provides the result surface's run (run-matrix, with
	// counters, verdict and milestone — the populated fixture).
	seedMatrixRows(t, s)
	return s
}

func runConformanceMatrix(t *testing.T, s *Service) {
	t.Helper()
	typedKeys := map[string]fieldDef{
		"mx.int":           {kind: kPropTyped, prop: "mx.int", propType: "int"},
		"mx.float":         {kind: kPropTyped, prop: "mx.float", propType: "float"},
		"mx.commit":        {kind: kPropTyped, prop: "mx.commit", propType: "commit"},
		"mx.semver":        {kind: kPropTyped, prop: "mx.semver", propType: "semver"},
		"mx.date":          {kind: kPropTyped, prop: "mx.date", propType: "date"},
		"mx.enum":          {kind: kPropTyped, prop: "mx.enum", propType: "enum"},
		"mx.text":          {kind: kPropTyped, prop: "mx.text", propType: "text"},
		"mx.version.major": {kind: kPropTyped, prop: "mx.version.major", propType: "int", derived: true},
	}
	surfaces := []struct {
		surface string
		fields  map[string]fieldDef
	}{
		{"testRun", testRunFields},
		{"result", resultFields},
		{"case", caseFields},
		{"requirement", requirementFields},
		{"history", historyFields},
	}
	for _, sf := range surfaces {
		for name, def := range sf.fields {
			for _, op := range matrixOperators {
				for _, list := range []bool{false, true} {
					runMatrixSurface(t, s, sf.surface, name, op,
						fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, list)))
				}
			}
		}
	}
	// The untyped key and the typed lanes on the testRun surface (where
	// the property predicates live).
	for name, def := range typedKeys {
		for _, op := range matrixOperators {
			for _, list := range []bool{false, true} {
				runMatrixSurface(t, s, "testRun", name, op,
					fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, list)))
			}
		}
	}
	// The untyped-key literal shapes (fable B3R2-07(2)): kProp fields
	// used to see only the default "main" literal, so the num_value
	// ordering branch and the date-only lexical branch of
	// compilePropertyCmp never ran in the matrix. Every shape × every
	// operator, against POPULATED rows — a shape that would coerce or
	// cast at query time fails here naming the pair (the quoted empty
	// literal executes the empty-string row; the bare one is a parse
	// 400, both legal cells).
	for _, key := range []string{"mx.untyped", "build_name"} {
		for _, lit := range matrixShapeValues {
			for _, op := range matrixOperators {
				runMatrixSurface(t, s, "testRun", key, op, fmt.Sprintf("%s%s%s", key, op, lit))
			}
		}
		runMatrixSurface(t, s, "testRun", key, OpEq, key+`==""`)
	}
	// The literal-edge dimension (fable B3R2-03): one grammar for
	// writes and literals — non-finite and non-decimal spellings are a
	// 400 naming the field on every numeric lane (registry-declared
	// build_order, confirmed int/float keys, the derived int group, and
	// the built-in number columns), never a bound NaN: SQLite binds NaN
	// as NULL (a filter returns no rows) while Postgres float8 orders
	// NaN above everything (the same filter returns every row).
	for _, lit := range []string{"inf", "-inf", "nan", "0x1p3", "0x10", "1e999", "abc"} {
		for _, f := range []string{"build_order", "mx.int", "mx.float", "mx.version.major", "passed"} {
			for _, op := range []string{"==", "=gt=", "=in="} {
				runMatrixLiteral400(t, s, "testRun", fmt.Sprintf("%s%s%s", f, op, lit), f)
			}
		}
		runMatrixLiteral400(t, s, "result", "duration=gt="+lit, "duration")
	}
	// testrun.<field> composition on the result and history surfaces
	// (the history resolver inherits run fields through the l join).
	for _, surface := range []string{"result", "history"} {
		for _, name := range []string{"testrun.build", "testrun.retries", "testrun.mx.int", "testrun.lifecycle"} {
			var def fieldDef
			switch name {
			case "testrun.lifecycle":
				def = testRunFields["lifecycle"]
			case "testrun.mx.int":
				def = fieldDef{kind: kPropTyped, prop: "mx.int", propType: "int"}
			case "testrun.build":
				def = fieldDef{prop: "build", kind: kProp}
			default:
				def = fieldDef{prop: "retries", kind: kProp}
			}
			for _, op := range matrixOperators {
				runMatrixSurface(t, s, surface, name, op,
					fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, false)))
			}
		}
	}
}

// runMatrixLiteral400 asserts a literal-edge cell: a 400 naming the
// field (elsewhere the matrix accepts any 400-or-executes; these cells
// MUST be a 400 — accepting inf/nan would bind a NaN and split the
// dialects).
func runMatrixLiteral400(t *testing.T, s *Service, surface, filter, field string) {
	t.Helper()
	ctx := context.Background()
	var aerr *ingest.APIError
	switch surface {
	case "testRun":
		_, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "matrix", ListOpts{Filter: filter, Limit: 5})
	case "result":
		_, aerr = s.ListResults(ctx, model.DefaultOrgID, "matrix", "run-matrix", ListOpts{Filter: filter, Limit: 5})
	}
	if aerr == nil || aerr.Status != 400 {
		t.Fatalf("[%s] %q: the literal must be refused with a 400, got %+v", surface, filter, aerr)
	}
	if !strings.Contains(aerr.Message, field) {
		t.Fatalf("[%s] %q: the 400 must name the field %q: %s", surface, filter, field, aerr.Message)
	}
}

// TestPropertyContainsRefused: ~= on a property is a 400 whose guidance
// names == and the full-text fields (the B3-02 ruling); the message
// carries the pair, and =isnull= is implemented as key-absent.
func TestPropertyContainsRefused(t *testing.T) {
	t.Parallel()
	s := newMatrixService(t)
	ctx := context.Background()
	_, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "matrix", ListOpts{Filter: "branch~=main", Limit: 5})
	if aerr == nil || aerr.Status != 400 {
		t.Fatalf("branch~=main must 400, got %+v", aerr)
	}
	if !strings.Contains(aerr.Message, "==") || !strings.Contains(aerr.Message, "message~=") || !strings.Contains(aerr.Message, "branch") {
		t.Fatalf("the 400 must name the pair and the guidance: %s", aerr.Message)
	}

	sqlStr, args, err := compileFilter(parse(t, "branch=isnull=true"), resolveTestRun)
	if err != nil {
		t.Fatalf("=isnull= on a property must compile: %v", err)
	}
	want := "NOT EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ?)"
	if sqlStr != want || len(args) != 1 || args[0] != "branch" {
		t.Fatalf("branch=isnull=true = %q %v, want NOT EXISTS key-absent", sqlStr, args)
	}
	sqlStr, _, err = compileFilter(parse(t, "branch=isnull=false"), resolveTestRun)
	if err != nil {
		t.Fatalf("=isnull=false must compile: %v", err)
	}
	want = "EXISTS (SELECT 1 FROM testrun_properties p WHERE p.testrun_id = l.id AND p.key = ?)"
	if sqlStr != want {
		t.Fatalf("branch=isnull=false = %q, want EXISTS", sqlStr)
	}
}
