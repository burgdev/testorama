// Query service: endpoint logic for spec 04 (lists, detail, facets,
// suggest, saved filters, CSV export). All SQL is parameterized; property
// access is read-only against the core tables written by ingest.
package query

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Guard-rail constants (spec 04 failure table).
const (
	DefaultLimit    = 50
	MaxLimit        = 1000
	MaxOffset       = 100000
	MaxGroupKeys    = 10000
	DefaultExportCap = 100000
)

// ListOpts carries the shared list-endpoint query params.
type ListOpts struct {
	Filter    string
	Order     []string
	Limit     int
	Offset    int
	After     string
	GroupBy   string
	Top       int
	Format    string
	StartFrom string
	StartTo   string
}

// Service serves the read API.
type Service struct {
	db  *db.DB
	log *slog.Logger

	exportCap int

	mu    sync.Mutex
	jobs  map[string]*ExportJob
}

// NewService builds the query service. exportCap <= 0 → default 100k.
func NewService(d *db.DB, exportCap int) *Service {
	if exportCap <= 0 {
		exportCap = DefaultExportCap
	}
	return &Service{db: d, log: slog.Default(), exportCap: exportCap, jobs: map[string]*ExportJob{}}
}

// Envelope --------------------------------------------------------------------

type pageInfo struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset,omitempty"`
	Total  int64 `json:"total"`
}
type pageLinks struct {
	Next string `json:"next,omitempty"`
}
type envelope struct {
	Data   any        `json:"data"`
	Page   *pageInfo  `json:"page,omitempty"`
	Links  *pageLinks `json:"links,omitempty"`
}

func listEnvelope(items any, total int64, limit, offset int, next string) envelope {
	e := envelope{Data: items, Page: &pageInfo{Limit: limit, Total: total}}
	if offset > 0 {
		e.Page.Offset = offset
	}
	if next != "" {
		e.Links = &pageLinks{Next: next}
	}
	return e
}

// Launch types ----------------------------------------------------------------

// LaunchItem is one row of the launches list.
type LaunchItem struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"projectId"`
	ExternalRef  string       `json:"externalRef,omitempty"`
	Title        string       `json:"title,omitempty"`
	Lifecycle    string       `json:"lifecycle"`
	Verdict      string       `json:"verdict,omitempty"`
	FinishReason string       `json:"finishReason,omitempty"`
	CreatedAt    int64        `json:"createdAt"`
	StartedAt    int64        `json:"startedAt,omitempty"`
	EndedAt      int64        `json:"endedAt,omitempty"`
	FinishedAt   int64        `json:"finishedAt,omitempty"`
	Counters     model.Counts `json:"counters"`
	ResultSeq    int64        `json:"resultSeq"`
}

// LaunchGroup is one group_by bucket.
type LaunchGroup struct {
	Group       map[string]string `json:"group"`
	Launches    int64             `json:"launches"`
	Counters    model.Counts      `json:"counters"`
	SuccessRatio float64          `json:"successRatio"`
}

const launchCols = `l.id, l.project_id, l.external_ref, l.title, l.lifecycle, l.finish_reason,
	l.verdict, l.created_at, l.started_at, l.ended_at, l.finished_at,
	l.cnt_passed, l.cnt_failed, l.cnt_broken, l.cnt_skipped, l.cnt_unknown,
	l.cnt_total, l.cnt_flaky, l.result_seq`

func scanLaunch(scanner interface{ Scan(...any) error }, extra []any) (LaunchItem, error) {
	var it LaunchItem
	var ref, reason, verdict sql.NullString
	var started, ended, finished sql.NullInt64
	targets := []any{&it.ID, &it.ProjectID, &ref, &it.Title, &it.Lifecycle, &reason, &verdict,
		&it.CreatedAt, &started, &ended, &finished,
		&it.Counters.Passed, &it.Counters.Failed, &it.Counters.Broken, &it.Counters.Skipped,
		&it.Counters.Unknown, &it.Counters.Total, &it.Counters.Flaky, &it.ResultSeq}
	targets = append(targets, extra...)
	if err := scanner.Scan(targets...); err != nil {
		return it, err
	}
	it.ExternalRef, it.FinishReason, it.Verdict = ref.String, reason.String, verdict.String
	it.StartedAt, it.EndedAt, it.FinishedAt = started.Int64, ended.Int64, finished.Int64
	return it, nil
}

// LaunchListResult carries rows plus the next-page cursor for link building.
type LaunchListResult struct {
	Items     []LaunchItem
	Total     int64
	NextAfter string
	Limit     int
	Offset    int
	Groups    []LaunchGroup // group_by mode (Items empty)
	GroupKeys []string
}

func (s *Service) internalQ(err error) *ingest.APIError {
	corr := ids.New()[:12]
	s.log.Error("query internal error", "correlationId", corr, "err", err.Error())
	return &ingest.APIError{Status: 500, Code: "internal",
		Message: "internal error; quote correlation id " + corr + " when reporting this"}
}

// parseFilterAST parses + validates the filter, injecting start_from/start_to
// sugar (spec 04) as start predicates.
func parseFilterAST(o ListOpts) (node, *ingest.APIError) {
	ast, err := ParseFilter(o.Filter)
	if err != nil {
		fe, ok := err.(*FilterError)
		if !ok {
			return nil, &ingest.APIError{Status: 400, Code: "bad-filter", Message: err.Error()}
		}
		return nil, apiErrFilter(fe)
	}
	var extra []node
	if o.StartFrom != "" {
		extra = append(extra, &cmpNode{field: "start", op: OpGe, values: []string{o.StartFrom}})
	}
	if o.StartTo != "" {
		extra = append(extra, &cmpNode{field: "start", op: OpLe, values: []string{o.StartTo}})
	}
	if len(extra) > 0 {
		all := append(extra, ast)
		if ast != nil {
			all = append([]node{ast}, extra...)
		}
		ast = &andNode{children: all}
	}
	return ast, nil
}

func compileLaunchWhere(project string, ast node) (string, []any, *ingest.APIError) {
	where := "l.project_id = ?"
	args := []any{project}
	if ast != nil {
		fsql, fargs, err := compileFilter(ast, resolveLaunch)
		if err != nil {
			return "", nil, toAPIErr(err)
		}
		if fsql != "" {
			where += " AND (" + fsql + ")"
			args = append(args, fargs...)
		}
	}
	return where, args, nil
}

func toAPIErr(err error) *ingest.APIError {
	var ae *ingest.APIError
	if errorsAs(err, &ae) {
		return ae
	}
	if fe, ok := err.(*FilterError); ok {
		return apiErrFilter(fe)
	}
	return &ingest.APIError{Status: 500, Code: "internal", Message: err.Error()}
}

func errorsAs(err error, target **ingest.APIError) bool {
	if e, ok := err.(*ingest.APIError); ok {
		*target = e
		return true
	}
	return false
}

func notFound(what, id string) *ingest.APIError {
	return &ingest.APIError{Status: 404, Code: what + "-not-found", Message: "no such " + what + ": " + id}
}

// Launches --------------------------------------------------------------------

// ListLaunches serves GET /projects/{p}/launches (list, group_by, cursor, CSV).
func (s *Service) ListLaunches(ctx context.Context, project string, o ListOpts) (*LaunchListResult, *ingest.APIError) {
	if o.Offset > MaxOffset {
		return nil, &ingest.APIError{Status: 400, Code: "offset-too-deep",
			Message: fmt.Sprintf("offset %d exceeds the %d limit", o.Offset, MaxOffset),
			Guidance: "use the ?after= keyset cursor for deep paging"}
	}
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, aerr
	}
	where, args, aerr := compileLaunchWhere(project, ast)
	if aerr != nil {
		return nil, aerr
	}

	if o.GroupBy != "" {
		groups, keys, aerr := s.launchGroups(ctx, project, where, args, o)
		if aerr != nil {
			return nil, aerr
		}
		return &LaunchListResult{Groups: groups, GroupKeys: keys, Total: int64(len(groups)), Limit: o.Limit}, nil
	}

	// Total for the envelope.
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		"SELECT COUNT(*) FROM launches l WHERE "+where), args...).Scan(&total); err != nil {
		return nil, s.internalQ(err)
	}

	cols, fingerprint, aerr := parseOrder(o.Order, resolveLaunch, "created", "desc")
	if aerr != nil {
		return nil, aerr
	}
	curVals, aerr := decodeCursor(o.After, fingerprint, len(cols))
	if aerr != nil {
		return nil, aerr
	}
	qargs := append([]any{}, args...)
	if curVals != nil {
		qargs = append(qargs, toAny(curVals)...)
		where += " AND " + tupleWhere(cols, curVals, "l.id", &qargs)
	}
	qargs = append(qargs, o.Limit+1, o.Offset)

	var exprs []string
	for _, c := range cols[:len(cols)-1] {
		exprs = append(exprs, c.expr)
	}
	query := "SELECT " + launchCols
	if len(exprs) > 0 {
		query += ", " + strings.Join(exprs, ", ")
	}
	query += " FROM launches l WHERE " + where + " ORDER BY " + orderClause(cols, "l.id") +
		" LIMIT ? OFFSET ?"

	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(query), qargs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()

	res := &LaunchListResult{Limit: o.Limit, Offset: o.Offset, Total: total}
	for rows.Next() {
		extra := make([]any, len(exprs))
		ptrs := make([]any, len(exprs))
		for i := range extra {
			ptrs[i] = &extra[i]
		}
		it, err := scanLaunch(rows, ptrs)
		if err != nil {
			return nil, s.internalQ(err)
		}
		res.Items = append(res.Items, it)
		if len(res.Items) == o.Limit+1 {
			break
		}
		_ = extra // values consumed below on last row
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if len(res.Items) == o.Limit+1 {
		res.Items = res.Items[:o.Limit]
		res.NextAfter = "pending" // replaced by handler with real cursor
		res.LastRowExtras = nil
	}
	return res, nil
}

func toAny(vals []*string) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}
