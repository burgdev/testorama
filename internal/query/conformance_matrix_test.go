// B3-02 (fable Block 3): the compile conformance matrix. Every field
// kind × operator, on every list surface, must be either a FilterError
// (a 400 naming the pair) or SQL that EXECUTES — the "?" count equal to
// the arg count and a real query on the dialect. branch~=main compiled
// to "p.value ? ?" (two args, three placeholders — a 500 on both
// dialects) before; this test is the gate that makes that class of bug
// loud. The Postgres twin lives in conformance_matrix_postgres_test.go.
package query

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// matrixOperators is the full RSQL grammar (rsql.go validOps).
var matrixOperators = []string{"==", "!=", "=gt=", "=ge=", "=lt=", "=le=", "=in=", "=out=", "=isnull=", "~="}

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

// TestCompilePlaceholderParity: every static field × operator compiles
// to SQL whose placeholder count equals its arg count (the compile-level
// half of the matrix; execution is the service-level half below).
func TestCompilePlaceholderParity(t *testing.T) {
	t.Parallel()
	registries := []struct {
		name    string
		resolve resolver
		fields  map[string]fieldDef
	}{
		{"testRun", resolveTestRun, testRunFields},
		{"result", resolveResult, resultFields},
		{"case", resolveCase, caseFields},
	}
	for _, reg := range registries {
		for name, def := range reg.fields {
			// The static resolver maps unknown names to the property
			// fallback; exercise one untyped key per registry directly.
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
// or executes; ANY other status is a failure of the matrix.
func runMatrixSurface(t *testing.T, s *Service, surface, filter string) {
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
	}
	if aerr == nil {
		return
	}
	if aerr.Status != 400 {
		t.Fatalf("[%s] %q: status %d (%s) — a field×operator pair must 400 or execute, never this", surface, filter, aerr.Status, aerr.Code)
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

// TestCompileConformanceMatrix is the durable gate (SQLite lane): every
// registry field, one untyped key, one key per confirmed type × every
// operator, executed end to end.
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
	// The result surface lists within one run: give it a real one.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES ('run-matrix', 'matrix', 'matrix#1', 1)`)); err != nil {
		t.Fatal(err)
	}
	seedMatrixTypes(t, s)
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
	}
	for _, sf := range surfaces {
		for name, def := range sf.fields {
			for _, op := range matrixOperators {
				for _, list := range []bool{false, true} {
					runMatrixSurface(t, s, sf.surface, fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, list)))
				}
			}
		}
	}
	// The untyped key and the typed lanes on the testRun surface (where
	// the property predicates live).
	for name, def := range typedKeys {
		for _, op := range matrixOperators {
			for _, list := range []bool{false, true} {
				runMatrixSurface(t, s, "testRun", fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, list)))
			}
		}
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
	// testrun.<field> composition on the result surface.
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
			runMatrixSurface(t, s, "result", fmt.Sprintf("%s%s%s", name, op, matrixValueFor(name, def, false)))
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
