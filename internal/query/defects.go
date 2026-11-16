package query

// The defects list's filter seam (openspec fix-defects-surfaces, task 1).
//
// The defects LIST lives in internal/triage (its own service, its own
// WHERE builder) — but the RSQL GRAMMAR belongs here: the field
// registry (fields.go defectFields), the parser (rsql.go) and the
// compiler (compile.go) are the one law every list surface speaks
// (spec 04; the B3 operator-whitelist and placeholder-parity rules ride
// the same compiler for free). triage cannot import query (query →
// ingest → triage would cycle), so the SERVER handler compiles
// ?filter= here and hands triage the finished SQL fragment + args to
// AND into its WHERE — the same seam the badge route uses for counts.
//
// The fragment addresses the defects table by its own alias (defects.)
// so ListDefects can compose it verbatim.

import "github.com/burgdev/testorama/internal/ingest"

// CompileDefectFilter parses + compiles the defects list's ?filter=
// against the defect field registry. Empty filter answers an empty
// fragment (no clause). Errors are the parser/compiler's 400s verbatim
// (unknown field, closed-vocabulary value, operator whitelists).
func CompileDefectFilter(filter string) (string, []any, *ingest.APIError) {
	ast, err := ParseFilter(filter)
	if err != nil {
		return "", nil, toAPIErr(err)
	}
	if ast == nil {
		return "", nil, nil
	}
	sql, args, cerr := compileFilter(ast, resolveDefect)
	if cerr != nil {
		return "", nil, toAPIErr(cerr)
	}
	return sql, args, nil
}
