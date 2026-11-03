// Requirements read/write API (openspec add-requirements-traceability,
// slice 1): CRUD + RSQL list, per-requirement coverage detail, manual and
// import links (code links are ingest-owned — this surface refuses to
// create or delete them), the untested list (untested=true filter), the
// traceability matrix with CSV export, and the per-project extraction
// config (settings plane). Every mutation writes an outbox event in the
// same transaction (SSE rides the existing stream) and the caller audits.
package query

import (
	"context"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/template"
)

// Requirement item + coverage -------------------------------------------------

// RequirementItem is one requirement row with its coverage rollup.
type RequirementItem struct {
	ID          string `json:"id"`
	ProjectID   string `json:"projectId"`
	Key         string `json:"key"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      string `json:"status"`
	Source      string `json:"source"`
	ExternalURL string `json:"externalUrl"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
	UpdatedBy   string `json:"updatedBy"`
	Cases       int64  `json:"cases"`       // distinct linked cases (any source)
	Passed      int64  `json:"passed"`      // linked cases whose latest verdict passed
	CoveragePct any    `json:"coveragePct"` // passed/cases*100; nil when no cases (never-run)
}

// RequirementCase is one linked case in the detail view.
type RequirementCase struct {
	CaseID        string   `json:"caseId"`
	StableKey     string   `json:"stableKey"`
	Name          string   `json:"name"`
	FullName      string   `json:"fullName"`
	CurrentStatus string   `json:"currentStatus"` // case-plane latest verdict ('' pre-aggregate)
	Sources       []string `json:"sources"`       // claim sources on this pair (code|manual|import)
	LastSeen      int64    `json:"lastSeen"`
}

// RequirementDetail is the detail view: the entity plus its linked cases.
type RequirementDetail struct {
	RequirementItem
	Cases []RequirementCase `json:"cases"`
}

// Coverage subqueries (shared by select, filter and order projections).
const (
	reqCasesSub  = `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl WHERE rl.requirement_id = q.id)`
	reqPassedSub = `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl JOIN case_aggregates a ON a.case_id = rl.case_id AND a.current_status = 'passed' WHERE rl.requirement_id = q.id)`
	reqCoverSub  = `(CASE WHEN ` + reqCasesSub + ` > 0 THEN CAST(` + reqPassedSub + ` AS DOUBLE PRECISION) / ` + reqCasesSub + ` * 100 ELSE NULL END)`
)

var (
	requirementStatusVocab = []string{model.RequirementDraft, model.RequirementActive, model.RequirementDeprecated}
	requirementSourceVocab = []string{model.RequirementSourceManual, model.RequirementSourceCode, model.RequirementSourceImport}
	reqLinkSourceVocab     = []string{model.ReqLinkCode, model.ReqLinkManual, model.ReqLinkImport}
)

// requirementFields is the RSQL field registry for requirement lists.
var requirementFields = map[string]fieldDef{
	"key":          {expr: "q.key", kind: kString},
	"title":        {expr: "q.title", kind: kString},
	"status":       {expr: "q.status", kind: kVocab, vocab: requirementStatusVocab},
	"source":       {expr: "q.source", kind: kVocab, vocab: requirementSourceVocab},
	"external_url": {expr: "q.external_url", kind: kString},
	"created":      {expr: "q.created_at", kind: kDateMs},
	"updated":      {expr: "q.updated_at", kind: kDateMs},
	"cases":        {expr: reqCasesSub, kind: kNumber},
	"passed":       {expr: reqPassedSub, kind: kNumber},
	"coverage":     {expr: reqCoverSub, kind: kNumber, nullable: true},
	"untested":     {expr: reqCasesSub + ` = 0`, kind: kBool},
	"id":           {expr: "q.id", kind: kString},
}

func resolveRequirement(name string) (fieldDef, bool) {
	d, ok := requirementFields[name]
	return d, ok
}

// requirementWhere compiles the RSQL filter under the project predicate.
// resolve is the field registry — the boundary-gated map when a
// standing filter applies (coverage subqueries count visible cases
// only), the package consts otherwise.
func requirementWhere(project string, ast node, resolve resolver) (string, []any, *ingest.APIError) {
	where := "q.project_id = ?"
	args := []any{project}
	if ast != nil {
		fsql, fargs, err := compileFilter(ast, resolve)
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

// --- standing-filter visibility (add-user-management slice 3) -------------------
//
// Requirements are human-entered project entities — the requirement ROW
// stays visible under a boundary; what the boundary gates is every
// CASE-derived value: coverage counts, the detail's linked-case list,
// the matrix columns/cells and the link write paths. A case counts iff
// it appears in at least one visible testRun (the same case-visibility
// rule the cases list uses). The gating rides a `visible_cases` CTE so
// the coverage subqueries carry no embedded parameters — the fragment's
// args bind once, at a known position, ahead of the filter's own args.
type reqBoundary struct {
	with     string              // "WITH visible_cases AS (...)" prefix; "" = no boundary
	withArgs []any               // CTE args: project + the boundary fragment's args
	runFrag  string              // the raw testruns fragment (matrix run columns)
	fields   map[string]fieldDef // gated field registry; nil = package consts
}

// reqBoundary resolves the request's boundary for the requirements
// surface. The zero value (with == "") means unrestricted: callers fall
// back to the ungated consts.
func (s *Service) reqBoundary(ctx context.Context, project string) (*reqBoundary, *ingest.APIError) {
	vis, aerr := s.visibility(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	frag, vargs, aerr := visFragment(vis)
	if aerr != nil {
		return nil, aerr
	}
	if frag == "" {
		return &reqBoundary{}, nil
	}
	b := &reqBoundary{
		with: "WITH visible_cases AS (SELECT DISTINCT r.case_id FROM test_results r " +
			"JOIN testruns l ON l.id = r.testrun_id WHERE r.project_id = ? AND " + frag + ")",
		withArgs: append([]any{project}, vargs...),
		runFrag:  frag,
	}
	cases := `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl ` +
		`JOIN visible_cases vc ON vc.case_id = rl.case_id WHERE rl.requirement_id = q.id)`
	passed := `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl ` +
		`JOIN visible_cases vc ON vc.case_id = rl.case_id ` +
		`JOIN case_aggregates a ON a.case_id = rl.case_id AND a.current_status = 'passed' ` +
		`WHERE rl.requirement_id = q.id)`
	cover := `(CASE WHEN ` + cases + ` > 0 THEN CAST(` + passed + ` AS DOUBLE PRECISION) / ` + cases + ` * 100 ELSE NULL END)`
	b.fields = make(map[string]fieldDef, len(requirementFields))
	for k, d := range requirementFields {
		switch k {
		case "cases":
			d.expr = cases
		case "passed":
			d.expr = passed
		case "coverage":
			d.expr = cover
		case "untested":
			d.expr = cases + ` = 0`
		}
		b.fields[k] = d
	}
	return b, nil
}

// resolve returns the surface's field registry (gated under a boundary).
func (b *reqBoundary) resolve() resolver {
	if b == nil || b.fields == nil {
		return resolveRequirement
	}
	return func(name string) (fieldDef, bool) {
		d, ok := b.fields[name]
		return d, ok
	}
}

// caseCheck renders the gated case-existence lookup for link writes:
// a case outside the caller's boundary behaves EXACTLY like a missing
// one (same refusal), so the write path is not an existence oracle.
// Args: b's withArgs, then the case id, then the project.
func (b *reqBoundary) caseCheck() (string, []any) {
	if b == nil || b.with == "" {
		return `SELECT 1 FROM test_cases WHERE id = ? AND project_id = ?`, nil
	}
	return b.with + " SELECT 1 FROM test_cases WHERE id = ? AND project_id = ? " +
		"AND id IN (SELECT case_id FROM visible_cases)", b.withArgs
}

const requirementCols = `q.id, q.project_id, q.key, q.title, q.description, q.status, q.source,
	q.external_url, q.created_at, q.updated_at, q.updated_by, ` +
	reqCasesSub + `, ` + reqPassedSub

// requirementSelectCols renders the column list (gated under a boundary:
// coverage counts visible cases only).
func requirementSelectCols(b *reqBoundary) string {
	if b == nil || b.fields == nil {
		return requirementCols
	}
	return `q.id, q.project_id, q.key, q.title, q.description, q.status, q.source,
	q.external_url, q.created_at, q.updated_at, q.updated_by, ` +
		b.fields["cases"].expr + `, ` + b.fields["passed"].expr
}

func scanRequirement(sc interface{ Scan(...any) error }) (*RequirementItem, error) {
	var it RequirementItem
	if err := sc.Scan(&it.ID, &it.ProjectID, &it.Key, &it.Title, &it.Description, &it.Status,
		&it.Source, &it.ExternalURL, &it.CreatedAt, &it.UpdatedAt, &it.UpdatedBy,
		&it.Cases, &it.Passed); err != nil {
		return nil, err
	}
	if it.Cases > 0 {
		it.CoveragePct = float64(it.Passed) / float64(it.Cases) * 100
	}
	return &it, nil
}

// ListRequirements serves GET /projects/{p}/requirements: RSQL filter
// (status==active, untested==true, coverage=lt=50, …), order, offset paging.
func (s *Service) ListRequirements(ctx context.Context, project string, o ListOpts) ([]RequirementItem, int64, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, 0, aerr
	}
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return nil, 0, aerr
	}
	where, args, aerr := requirementWhere(project, ast, b.resolve())
	if aerr != nil {
		return nil, 0, aerr
	}
	countQ := "SELECT COUNT(*) FROM requirements q WHERE " + where
	countArgs := args
	if b.with != "" {
		countQ = b.with + countQ
		countArgs = append(append([]any{}, b.withArgs...), args...)
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(countQ), countArgs...).Scan(&total); err != nil {
		return nil, 0, s.internalQ(err)
	}
	cols, _, aerr := parseOrder(o.Order, b.resolve(), "key", "asc")
	if aerr != nil {
		return nil, 0, aerr
	}
	limit, offset := o.Limit, o.Offset
	if limit <= 0 {
		limit = DefaultLimit
	}
	q := b.with + "SELECT " + requirementSelectCols(b) + " FROM requirements q WHERE " + where +
		" ORDER BY " + orderClause(cols, "q.id") + " LIMIT ? OFFSET ?"
	allArgs := args
	if b.with != "" {
		allArgs = append(append([]any{}, b.withArgs...), args...)
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), append(allArgs, limit, offset)...)
	if err != nil {
		return nil, 0, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	var items []RequirementItem
	for rows.Next() {
		it, serr := scanRequirement(rows)
		if serr != nil {
			return nil, 0, s.internalQ(serr)
		}
		items = append(items, *it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, s.internalQ(err)
	}
	return items, total, nil
}

// RequirementCount is the CSV-export pre-count for the list surface.
func (s *Service) RequirementCount(ctx context.Context, project string, o ListOpts) (int64, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return 0, aerr
	}
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return 0, aerr
	}
	where, args, aerr := requirementWhere(project, ast, b.resolve())
	if aerr != nil {
		return 0, aerr
	}
	q := "SELECT COUNT(*) FROM requirements q WHERE " + where
	if b.with != "" {
		q = b.with + q
		args = append(append([]any{}, b.withArgs...), args...)
	}
	var total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...).Scan(&total); err != nil {
		return 0, s.internalQ(err)
	}
	return total, nil
}

// GetRequirement serves the detail view: entity + linked cases with the
// claim sources on each pair. {id} accepts the requirement id or its key.
// Under a boundary the coverage rollup and the case list count visible
// cases only.
func (s *Service) GetRequirement(ctx context.Context, project, id string) (*RequirementDetail, *ingest.APIError) {
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	q := "SELECT " + requirementSelectCols(b) + " FROM requirements q WHERE q.project_id = ? AND (q.id = ? OR q.key = ?)"
	args := []any{project, id, id}
	if b.with != "" {
		q = b.with + q
		args = append(append([]any{}, b.withArgs...), args...)
	}
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(q), args...)
	it, serr := scanRequirement(row)
	if errors.Is(serr, sql.ErrNoRows) {
		return nil, notFound("requirement", id)
	}
	if serr != nil {
		return nil, s.internalQ(serr)
	}
	cases, cerr := s.requirementCases(ctx, project, it.ID, b)
	if cerr != nil {
		return nil, s.internalQ(cerr)
	}
	return &RequirementDetail{RequirementItem: *it, Cases: cases}, nil
}

// requirementCases lists the linked cases (deterministic order), with the
// claim sources per pair aggregated. Under a boundary only cases in
// visible testRuns are listed — invisible linked cases are simply absent.
func (s *Service) requirementCases(ctx context.Context, project, reqID string, b *reqBoundary) ([]RequirementCase, error) {
	q := `
		SELECT c.id, c.stable_key, c.name, c.full_name,
		       COALESCE(a.current_status, ''), COALESCE(a.last_seen, 0), rl.source
		FROM requirement_links rl
		JOIN test_cases c ON c.id = rl.case_id
		LEFT JOIN case_aggregates a ON a.case_id = c.id`
	args := []any{reqID}
	if b != nil && b.with != "" {
		q = b.with + q + ` JOIN visible_cases vc ON vc.case_id = c.id
		WHERE rl.requirement_id = ?
		ORDER BY c.full_name, c.id, rl.source`
		args = append(append([]any{}, b.withArgs...), reqID)
	} else {
		q += `
		WHERE rl.requirement_id = ?
		ORDER BY c.full_name, c.id, rl.source`
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []RequirementCase
	byID := map[string]int{}
	for rows.Next() {
		var c RequirementCase
		var src string
		if err := rows.Scan(&c.CaseID, &c.StableKey, &c.Name, &c.FullName,
			&c.CurrentStatus, &c.LastSeen, &src); err != nil {
			return nil, err
		}
		if i, ok := byID[c.CaseID]; ok {
			out[i].Sources = append(out[i].Sources, src)
			continue
		}
		c.Sources = []string{src}
		byID[c.CaseID] = len(out)
		out = append(out, c)
	}
	return out, rows.Err()
}

// --- mutations -----------------------------------------------------------------

// body guards for the CRUD surface.
const (
	maxRequirementKeyLen         = 256
	maxRequirementTitleLen       = 512
	maxRequirementDescriptionLen = 65536
	maxRequirementURLLen         = 2048
)

func badReq(code, format string, a ...any) *ingest.APIError {
	return &ingest.APIError{Status: 400, Code: code, Message: fmt.Sprintf(format, a...)}
}

// validExternalURL gates stored URLs to absolute http(s) — the same scheme
// rule rendered run links enforce.
func validExternalURL(u string) bool {
	parsed, err := url.Parse(u)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}

// emitReqEvent writes one outbox row inside the caller's transaction
// (in-tx monotonic ids — the triage discipline).
func (s *Service) emitReqEvent(ctx context.Context, tx *sql.Tx, seq *ids.EventSequencer,
	typ, projectID, actor string, payload map[string]any) error {
	if actor == "" {
		actor = "system"
	}
	raw, err := jsonMarshalReq(payload)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, ?, ?, '', ?, ?, ?)`),
		seq.Next(), typ, projectID, actor, raw, nowMsReq())
	return err
}

// CreateRequirement mints a manual-source entity (title/description/
// status/external_url; status defaults to draft).
func (s *Service) CreateRequirement(ctx context.Context, project, actor, key, title, description, status, externalURL string) (*RequirementItem, *ingest.APIError) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, badReq("bad-requirement-key", "a requirement needs a key (e.g. REQ-42)")
	}
	if len(key) > maxRequirementKeyLen {
		return nil, badReq("bad-requirement-key", "key longer than %d chars", maxRequirementKeyLen)
	}
	if len(title) > maxRequirementTitleLen || len(description) > maxRequirementDescriptionLen {
		return nil, badReq("bad-requirement", "title/description too long (max %d/%d)", maxRequirementTitleLen, maxRequirementDescriptionLen)
	}
	if status == "" {
		status = model.RequirementDraft
	}
	if !model.ValidRequirementStatus(status) {
		return nil, badReq("bad-requirement-status", "status must be draft|active|deprecated, got %q", status)
	}
	if externalURL = strings.TrimSpace(externalURL); externalURL != "" {
		if len(externalURL) > maxRequirementURLLen || !validExternalURL(externalURL) {
			return nil, badReq("bad-requirement-url", "external_url must be an absolute http(s) URL")
		}
	}
	now := nowMsReq()
	id := ids.New()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO requirements (id, project_id, key, title, description, status, source, external_url, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, 'manual', ?, ?, ?, ?)`),
		id, project, key, title, description, status, externalURL, now, now, actor); err != nil {
		if isUniqueViolationReq(err) {
			return nil, &ingest.APIError{Status: 409, Code: "requirement-exists",
				Message:  fmt.Sprintf("requirement key %q already exists in this project", key),
				Guidance: "PATCH the existing requirement instead"}
		}
		if isForeignKeyErrReq(err) {
			return nil, notFound("project", project)
		}
		return nil, s.internalQ(err)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventRequirementCreated, project, actor,
		map[string]any{"requirementId": id, "key": key, "source": model.RequirementSourceManual}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	it, aerr := s.GetRequirement(ctx, project, id)
	if aerr != nil {
		return nil, aerr
	}
	return &it.RequirementItem, nil
}

// UpdateRequirement patches title/description/status/external_url (nil =
// keep). Manual edits to code-provisioned stubs are exactly the supported
// enrichment path — they are never overwritten by re-provisioning.
func (s *Service) UpdateRequirement(ctx context.Context, project, id, actor string,
	title, description, status, externalURL *string) (*RequirementItem, *ingest.APIError) {
	cur, aerr := s.GetRequirement(ctx, project, id)
	if aerr != nil {
		return nil, aerr
	}
	var sets []string
	var args []any
	add := func(col, val string) {
		sets = append(sets, col+" = ?")
		args = append(args, val)
	}
	if title != nil {
		if len(*title) > maxRequirementTitleLen {
			return nil, badReq("bad-requirement", "title too long (max %d)", maxRequirementTitleLen)
		}
		add("title", *title)
	}
	if description != nil {
		if len(*description) > maxRequirementDescriptionLen {
			return nil, badReq("bad-requirement", "description too long (max %d)", maxRequirementDescriptionLen)
		}
		add("description", *description)
	}
	if status != nil {
		if !model.ValidRequirementStatus(*status) {
			return nil, badReq("bad-requirement-status", "status must be draft|active|deprecated, got %q", *status)
		}
		add("status", *status)
	}
	if externalURL != nil {
		u := strings.TrimSpace(*externalURL)
		if u != "" && (len(u) > maxRequirementURLLen || !validExternalURL(u)) {
			return nil, badReq("bad-requirement-url", "external_url must be an absolute http(s) URL")
		}
		add("external_url", u)
	}
	now := nowMsReq()
	add("updated_at", strconv.FormatInt(now, 10))
	add("updated_by", actor)
	args = append(args, cur.ID)
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		"UPDATE requirements SET "+strings.Join(sets, ", ")+" WHERE id = ?"), args...); err != nil {
		return nil, s.internalQ(err)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventRequirementUpdated, project, actor,
		map[string]any{"requirementId": cur.ID, "key": cur.Key}); err != nil {
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	updated, aerr := s.GetRequirement(ctx, project, cur.ID)
	if aerr != nil {
		return nil, aerr
	}
	return &updated.RequirementItem, nil
}

// DeleteRequirement removes the entity and its links (cascade). A
// requirement with LIVE source='code' claims refuses (409): the claim
// lives in the test code, so a delete would silently resurrect at the
// next ingest (re-provisioning is the by-design behavior of a code
// claim) — the same guidance pattern as the code-link delete 409.
// Manual/import-only entities (and code-stubbed entities whose claims
// are gone) delete freely; their links never resurrect.
func (s *Service) DeleteRequirement(ctx context.Context, project, id, actor string) *ingest.APIError {
	cur, aerr := s.GetRequirement(ctx, project, id)
	if aerr != nil {
		return aerr
	}
	var codeClaims int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM requirement_links WHERE requirement_id = ? AND source = 'code'`), cur.ID).Scan(&codeClaims); err != nil {
		return s.internalQ(err)
	}
	if codeClaims > 0 {
		return &ingest.APIError{Status: 409, Code: "requirement-in-code-use",
			Message:  fmt.Sprintf("requirement %q still has %d live source='code' claim(s) in the test code", cur.Key, codeClaims),
			Guidance: "remove the requirement label/link from the test code (or disable that extraction source in the project's requirement config), re-run to reconcile, then delete — otherwise the next ingest would resurrect it"}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM requirements WHERE id = ? AND project_id = ?`), cur.ID, project); err != nil {
		return s.internalQ(err)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventRequirementDeleted, project, actor,
		map[string]any{"requirementId": cur.ID, "key": cur.Key}); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// AddRequirementLinks links cases to a requirement with source manual or
// import (the plugin/script tier). Code is ingest-owned: the API refuses
// it. Idempotent — existing pairs are kept, only new claims emit events.
func (s *Service) AddRequirementLinks(ctx context.Context, project, id, actor string,
	caseIDs []string, source string) ([]string, *ingest.APIError) {
	if source == "" {
		source = model.ReqLinkManual
	}
	if source != model.ReqLinkManual && source != model.ReqLinkImport {
		return nil, badReq("bad-link-source",
			"source must be manual or import (code links are managed by result reconciliation)")
	}
	cur, aerr := s.GetRequirement(ctx, project, id)
	if aerr != nil {
		return nil, aerr
	}
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	checkQ, checkPrefix := b.caseCheck()
	now := nowMsReq()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	var linked []string
	for _, caseID := range caseIDs {
		var stable string
		// The case lookup rides the boundary: an invisible case is the
		// SAME case-not-found as a missing one — no existence oracle.
		err := tx.QueryRowContext(ctx, s.db.Rebind(checkQ),
			append(append([]any{}, checkPrefix...), caseID, project)...).Scan(&stable)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, badReq("case-not-found", "no such case in project %s: %s", project, caseID)
		}
		if err != nil {
			return nil, s.internalQ(err)
		}
		res, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (requirement_id, case_id, source) DO NOTHING`),
			cur.ID, caseID, project, source, now, actor)
		if err != nil {
			return nil, s.internalQ(err)
		}
		if n, rerr := res.RowsAffected(); rerr == nil && n == 1 {
			linked = append(linked, caseID)
		}
	}
	if len(linked) > 0 {
		seq := ids.NewEventSequencer()
		for _, caseID := range linked {
			if err := s.emitReqEvent(ctx, tx, seq, model.EventRequirementLinked, project, actor,
				map[string]any{"requirementId": cur.ID, "key": cur.Key, "caseId": caseID, "source": source}); err != nil {
				return nil, s.internalQ(err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return linked, nil
}

// RemoveRequirementLink deletes one claim. Manual/import rows delete
// freely; a source='code' row is refused — the test code (or the
// extraction config) owns it, and a manual delete would be re-created at
// the next ingest.
func (s *Service) RemoveRequirementLink(ctx context.Context, project, id, caseID, source, actor string) *ingest.APIError {
	if source == "" {
		source = model.ReqLinkManual
	}
	if source == model.ReqLinkCode {
		return &ingest.APIError{Status: 409, Code: "code-link-readonly",
			Message:  "source='code' links mirror the case's latest result",
			Guidance: "remove the requirement label/link from the test code, or disable that extraction source in the project's requirement config"}
	}
	if source != model.ReqLinkManual && source != model.ReqLinkImport {
		return badReq("bad-link-source", "source must be manual or import, got %q", source)
	}
	cur, aerr := s.GetRequirement(ctx, project, id)
	if aerr != nil {
		return aerr
	}
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return aerr
	}
	// An invisible case's link is the SAME 404 as a missing link — the
	// delete path is not an existence oracle either.
	if b.with != "" {
		checkQ, checkPrefix := b.caseCheck()
		var one int
		cerr := s.db.Read.QueryRowContext(ctx, s.db.Rebind(checkQ),
			append(append([]any{}, checkPrefix...), caseID, project)...).Scan(&one)
		if errors.Is(cerr, sql.ErrNoRows) {
			return notFound("requirement-link", caseID)
		}
		if cerr != nil {
			return s.internalQ(cerr)
		}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM requirement_links WHERE requirement_id = ? AND case_id = ? AND source = ?`),
		cur.ID, caseID, source)
	if err != nil {
		return s.internalQ(err)
	}
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		return notFound("requirement-link", caseID)
	}
	seq := ids.NewEventSequencer()
	if err := s.emitReqEvent(ctx, tx, seq, model.EventRequirementUnlinked, project, actor,
		map[string]any{"requirementId": cur.ID, "key": cur.Key, "caseId": caseID, "source": source}); err != nil {
		return s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// --- traceability matrix ---------------------------------------------------------

// MatrixRun is one column: a testRun with results among linked cases.
type MatrixRun struct {
	ID          string `json:"id"`
	ExternalRef string `json:"externalRef"`
	Title       string `json:"title"`
	CreatedAt   int64  `json:"createdAt"`
	Verdict     string `json:"verdict"`
}

// MatrixCell is one requirement × testRun cell: how many of the
// requirement's linked cases ran in that testRun, and how many of their
// in-run latest results passed. Cases == 0 renders as an empty cell.
type MatrixCell struct {
	Cases  int64 `json:"cases"`
	Passed int64 `json:"passed"`
}

// RequirementMatrix is the requirement × testrun grid.
type RequirementMatrix struct {
	Runs         []MatrixRun                      `json:"runs"`
	Requirements []RequirementItem                `json:"requirements"`
	Cells        map[string]map[string]MatrixCell `json:"cells"` // req id → run id → cell
}

// matrixRunsCap bounds the columns (newest first).
const matrixRunsCap = 100

// RequirementMatrix builds the grid. Only testRuns with ≥1 result among
// ANY linked case become columns (newest first, capped at 100).
func (s *Service) RequirementMatrix(ctx context.Context, project string, o ListOpts) (*RequirementMatrix, *ingest.APIError) {
	items, _, aerr := s.ListRequirements(ctx, project, o)
	if aerr != nil {
		return nil, aerr
	}
	b, aerr := s.reqBoundary(ctx, project)
	if aerr != nil {
		return nil, aerr
	}
	m := &RequirementMatrix{Requirements: items, Cells: map[string]map[string]MatrixCell{}}
	if len(items) == 0 {
		m.Runs = []MatrixRun{}
		return m, nil
	}
	// Run columns ride the boundary directly (the fragment compiles in
	// the testruns `l` scope this query already walks); cells inherit
	// it — they are computed over the selected run ids only.
	runQ := `
		SELECT DISTINCT l.id, COALESCE(l.external_ref, ''), l.title, l.created_at, COALESCE(l.verdict, '')
		FROM testruns l
		JOIN test_results r ON r.testrun_id = l.id
		JOIN requirement_links rl ON rl.case_id = r.case_id
		WHERE l.project_id = ? AND rl.project_id = ?`
	runArgs := []any{project, project}
	if b.runFrag != "" {
		runQ += " AND " + b.runFrag
		runArgs = append(runArgs, b.withArgs[1:]...)
	}
	runQ += " ORDER BY l.created_at DESC, l.id DESC LIMIT ?"
	runArgs = append(runArgs, matrixRunsCap)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(runQ), runArgs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	for rows.Next() {
		var run MatrixRun
		if err := rows.Scan(&run.ID, &run.ExternalRef, &run.Title, &run.CreatedAt, &run.Verdict); err != nil {
			_ = rows.Close()
			return nil, s.internalQ(err)
		}
		m.Runs = append(m.Runs, run)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if len(m.Runs) == 0 {
		return m, nil
	}
	// Cell pass: DISTINCT case counts per (requirement, run) over the
	// in-run latest (is_latest = 1) results of linked cases. The per-req
	// query is bounded to the SELECTED run ids (IN-list) — one small
	// indexed lookup per requirement that computes exactly the shipped
	// columns, never the whole run history.
	runIDs := make([]string, len(m.Runs))
	ph := make([]string, len(m.Runs))
	for i, r := range m.Runs {
		runIDs[i] = r.ID
		ph[i] = "?"
	}
	inList := strings.Join(ph, ", ")
	for _, it := range items {
		args := make([]any, 0, 2+len(runIDs))
		args = append(args, it.ID, project)
		for _, id := range runIDs {
			args = append(args, id)
		}
		crow, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT r.testrun_id,
			       COUNT(DISTINCT r.case_id),
			       COUNT(DISTINCT CASE WHEN r.status = 'passed' THEN r.case_id END)
			FROM test_results r
			JOIN requirement_links rl ON rl.case_id = r.case_id AND rl.requirement_id = ?
			WHERE r.is_latest = 1 AND r.project_id = ? AND r.testrun_id IN (`+inList+`)
			GROUP BY r.testrun_id`), args...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		cells := map[string]MatrixCell{}
		for crow.Next() {
			var c MatrixCell
			var runID string
			if err := crow.Scan(&runID, &c.Cases, &c.Passed); err != nil {
				_ = crow.Close()
				return nil, s.internalQ(err)
			}
			cells[runID] = c
		}
		_ = crow.Close()
		if err := crow.Err(); err != nil {
			return nil, s.internalQ(err)
		}
		m.Cells[it.ID] = cells
	}
	return m, nil
}

// WriteRequirementMatrixCSV streams the matrix as CSV: one row per
// requirement, one column per testRun (cell "p/t"; empty when the run has
// no linked-case results), coverage columns last.
func (s *Service) WriteRequirementMatrixCSV(ctx context.Context, w io.Writer, project string, o ListOpts) (int, *ingest.APIError) {
	m, aerr := s.RequirementMatrix(ctx, project, o)
	if aerr != nil {
		return 0, aerr
	}
	cw := csv.NewWriter(w)
	header := []string{"key", "title", "status", "cases", "passed", "coverage_pct"}
	for _, run := range m.Runs {
		name := run.ExternalRef
		if name == "" {
			name = run.ID
		}
		header = append(header, "run:"+name)
	}
	_ = cw.Write(header)
	n := 0
	for _, it := range m.Requirements {
		row := []string{it.Key, it.Title, it.Status,
			strconv.FormatInt(it.Cases, 10), strconv.FormatInt(it.Passed, 10)}
		if it.CoveragePct == nil {
			row = append(row, "")
		} else {
			row = append(row, strconv.FormatFloat(it.CoveragePct.(float64), 'f', 1, 64))
		}
		for _, run := range m.Runs {
			if c, ok := m.Cells[it.ID][run.ID]; ok {
				row = append(row, fmt.Sprintf("%d/%d", c.Passed, c.Cases))
			} else {
				row = append(row, "")
			}
		}
		_ = cw.Write(row)
		n++
	}
	cw.Flush()
	return n, nil
}

// --- extraction config (settings plane) ------------------------------------------

// ReqConfigNamespaces are the namespaces a url_template may reference:
// group vars ({g0} = whole match, {g1..} = capture groups) plus the
// deployment's {var.*} layer.
var ReqConfigNamespaces = []string{template.GroupNamespace, "var"}

// GetRequirementConfig reads the per-project extraction config; an absent
// row answers the documented defaults. An unknown PROJECT 404s (aligned
// with PUT, which 404s via the config FK) — defaults are a per-project
// surface, not an existence oracle.
func (s *Service) GetRequirementConfig(ctx context.Context, project string) (model.RequirementExtractionConfig, *ingest.APIError) {
	var one int
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return model.RequirementExtractionConfig{}, notFound("project", project)
	}
	if err != nil {
		return model.RequirementExtractionConfig{}, s.internalQ(err)
	}
	cfg := model.DefaultRequirementExtractionConfig()
	var label, linkType, pat, urlTpl string
	err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT label_name, link_type, key_pattern, url_template FROM requirement_config WHERE project_id = ?`),
		project).Scan(&label, &linkType, &pat, &urlTpl)
	if errors.Is(err, sql.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return cfg, s.internalQ(err)
	}
	return model.RequirementExtractionConfig{
		LabelName: label, LinkType: linkType, KeyPattern: pat, URLTemplate: urlTpl}, nil
}

// SetRequirementConfig validates and stores the per-project extraction
// config (upsert). Validation is at save time — ingest degrades to
// whole-match if a stored pattern ever stops compiling.
func (s *Service) SetRequirementConfig(ctx context.Context, project, actor string,
	cfg model.RequirementExtractionConfig) (*model.RequirementExtractionConfig, *ingest.APIError) {
	stored, aerr := normalizeReqConfig(cfg)
	if aerr != nil {
		return nil, aerr
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := nowMsReq()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO requirement_config (project_id, label_name, link_type, key_pattern, url_template, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (project_id) DO UPDATE SET label_name = excluded.label_name,
			link_type = excluded.link_type, key_pattern = excluded.key_pattern,
			url_template = excluded.url_template, updated_at = excluded.updated_at, updated_by = excluded.updated_by`),
		project, stored.LabelName, stored.LinkType, stored.KeyPattern, stored.URLTemplate, now, actor); err != nil {
		if isForeignKeyErrReq(err) {
			return nil, notFound("project", project)
		}
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	return &stored, nil
}

// normalizeReqConfig validates + trims an extraction config (the save-time
// checks, shared by the API surface and the settings import — add-project-
// properties reuses the exact rules instead of restating them).
func normalizeReqConfig(cfg model.RequirementExtractionConfig) (model.RequirementExtractionConfig, *ingest.APIError) {
	label := strings.TrimSpace(cfg.LabelName)
	linkType := strings.TrimSpace(cfg.LinkType)
	pattern := strings.TrimSpace(cfg.KeyPattern)
	urlTpl := strings.TrimSpace(cfg.URLTemplate)
	for _, name := range []struct{ kind, val string }{{"label_name", label}, {"link_type", linkType}} {
		if name.val == "" {
			continue // "" = that source off — an independent toggle
		}
		if len(name.val) > 128 {
			return model.RequirementExtractionConfig{}, badReq("bad-requirement-config", "%s longer than 128 chars", name.kind)
		}
	}
	if pattern != "" {
		if len(pattern) > 512 {
			return model.RequirementExtractionConfig{}, badReq("bad-requirement-config", "key_pattern longer than 512 chars")
		}
		if _, err := regexp.Compile(pattern); err != nil {
			return model.RequirementExtractionConfig{}, badReq("bad-key-pattern", "key_pattern does not compile: %v", err)
		}
	}
	if urlTpl != "" {
		if len(urlTpl) > 2048 {
			return model.RequirementExtractionConfig{}, badReq("bad-requirement-config", "url_template longer than 2048 chars")
		}
		if err := template.Validate(urlTpl, ReqConfigNamespaces...); err != nil {
			return model.RequirementExtractionConfig{}, badReq("bad-url-template", "%v", err)
		}
	}
	return model.RequirementExtractionConfig{LabelName: label, LinkType: linkType, KeyPattern: pattern, URLTemplate: urlTpl}, nil
}

// ScanNotes lists the ignored extraction values (operator surface: why did
// my label not become a requirement?).
func (s *Service) ScanNotes(ctx context.Context, project string, limit int) ([]map[string]any, *ingest.APIError) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT source, value, occurrences, first_seen_at, last_seen_at, last_case_id
		FROM requirement_scan_notes WHERE project_id = ?
		ORDER BY last_seen_at DESC, source, value LIMIT ?`), project, limit)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []map[string]any{}
	for rows.Next() {
		var source, value, caseID string
		var occ, first, last int64
		if err := rows.Scan(&source, &value, &occ, &first, &last, &caseID); err != nil {
			return nil, s.internalQ(err)
		}
		out = append(out, map[string]any{
			"source": source, "value": value, "occurrences": occ,
			"firstSeenAt": first, "lastSeenAt": last, "caseId": caseID})
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// helpers ------------------------------------------------------------------------

func jsonMarshalReq(v any) ([]byte, error) { return json.Marshal(v) }

func nowMsReq() int64 { return time.Now().UnixMilli() }

func isUniqueViolationReq(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || // SQLite
		strings.Contains(msg, "duplicate key") || // Postgres
		strings.Contains(msg, "23505") // SQLSTATE unique_violation
}

func isForeignKeyErrReq(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "foreign key constraint") || strings.Contains(msg, "violates foreign key")
}
