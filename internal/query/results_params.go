// results_params (openspec fix-compare-unified, opus M3's data
// dependency): the opt-in `parameters` field on the results list.
//
// The matrix compare rail needs every sibling's parameter values in
// ONE listing fetch (the owner's 18-variant case would otherwise cost
// 18 document fetches). service.go's ResultItem stays untouched (that
// file is co-owned by other lanes): this file ADDS the enriched item
// — ResultItem embedded, `parameters` beside it — and a Service
// method that lists through the ordinary ListResults and then
// hydrates the page's parameters in one batched read.
//
// Wire law: GET /testruns/{l}/results?fields=parameters answers the
// ordinary envelope with items carrying `parameters: [{name, value}]`
// (the same {name, value} grammar the synthesized document serves;
// absent when the result has none). Every other consumer of the list
// sees byte-identical output.
package query

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// ResultParam is one parameter pair on the wire — the document's own
// {name, value} grammar, values stringified by ingest at write time.
type ResultParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// ResultItemParams is the results-list item plus the opt-in parameters
// field (fields=parameters). Embedding keeps the base item's JSON
// byte-identical when the field is not requested.
type ResultItemParams struct {
	ResultItem
	// Parameters rides the wire only under ?fields=parameters; nil
	// never serializes (the omitempty law every optional carries).
	Parameters []ResultParam `json:"parameters,omitempty"`
}

// paramsChunk caps one IN (...) batch (the metrics lane's batchChunk
// law: bounded placeholder lists for SQLite/Postgres parity).
const paramsChunk = 200

// ListResultsParams serves the results list with the opt-in parameters
// field: the ordinary ListResults (unchanged paging/filter/order law)
// followed by one batched parameters_json read over the PAGE's ids.
// A parameter read failure is honest (the whole call fails): rows
// half-decorated with parameters would mislead the matrix rail's
// varying-params column set.
func (s *Service) ListResultsParams(ctx context.Context, org, project, testRun string, o ListOpts) (*ListResult[ResultItemParams], *ingest.APIError) {
	res, aerr := s.ListResults(ctx, org, project, testRun, o)
	if aerr != nil {
		return nil, aerr
	}
	out := &ListResult[ResultItemParams]{
		Items:     make([]ResultItemParams, 0, len(res.Items)),
		Total:     res.Total,
		NextAfter: res.NextAfter,
		Limit:     res.Limit,
		Offset:    res.Offset,
		State:     res.State,
	}
	ids := make([]string, 0, len(res.Items))
	for i := range res.Items {
		out.Items = append(out.Items, ResultItemParams{ResultItem: res.Items[i]})
		if res.Items[i].ID != "" {
			ids = append(ids, res.Items[i].ID)
		}
	}
	params, err := s.resultParamsByID(ctx, ids)
	if err != nil {
		return nil, s.internalQ(err)
	}
	for i := range out.Items {
		if ps, ok := params[out.Items[i].ID]; ok && len(ps) > 0 {
			out.Items[i].Parameters = ps
		}
	}
	return out, nil
}

// resultParamsByID reads parameters_json for the given result ids in
// bounded IN chunks — the same read pattern the metrics lane's
// parameters() uses (Go-side JSON parse, dialect-free SQL).
func (s *Service) resultParamsByID(ctx context.Context, ids []string) (map[string][]ResultParam, error) {
	out := map[string][]ResultParam{}
	for start := 0; start < len(ids); start += paramsChunk {
		end := start + paramsChunk
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[start:end]
		q := `SELECT id, COALESCE(parameters_json, '[]') FROM test_results WHERE id IN (` +
			strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",") + `)`
		args := make([]any, 0, len(chunk))
		for _, id := range chunk {
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id, raw string
			if err := rows.Scan(&id, &raw); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, err
			}
			var parsed []ResultParam
			if json.Unmarshal([]byte(raw), &parsed) == nil && len(parsed) > 0 {
				out[id] = parsed
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return out, nil
}
