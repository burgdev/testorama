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
	"github.com/burgdev/testorama/internal/units"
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
// The hidden-entity seam (add-deletion-hiding): hidden CASES never count
// toward a requirement's cases/passed/coverage — a hidden case's rows
// leave the case surfaces, requirements coverage included.
const (
	reqCasesSub  = `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl JOIN test_cases hc ON hc.id = rl.case_id AND hc.hidden = 0 WHERE rl.requirement_id = q.id)`
	reqPassedSub = `(SELECT COUNT(DISTINCT rl.case_id) FROM requirement_links rl JOIN test_cases hc ON hc.id = rl.case_id AND hc.hidden = 0 JOIN case_aggregates a ON a.case_id = rl.case_id AND a.current_status = 'passed' WHERE rl.requirement_id = q.id)` //nolint:gosec // G101: a SQL constant of the coverage projection, the match is the word Passed of its name (the count of passed cases), never a credential (fix-lint-gosec, R-LG-9)
	reqCoverSub  = `(CASE WHEN ` + reqCasesSub + ` > 0 THEN CAST(` + reqPassedSub + ` AS DOUBLE PRECISION) / ` + reqCasesSub + ` * 100 ELSE NULL END)`
)

var (
	requirementStatusVocab = []string{model.RequirementDraft, model.RequirementActive, model.RequirementDeprecated}
	requirementSourceVocab = []string{model.RequirementSourceManual, model.RequirementSourceCode, model.RequirementSourceImport}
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
	"untested":     {expr: `(CASE WHEN ` + reqCasesSub + ` = 0 THEN 1 ELSE 0 END)`, kind: kBool},
	"id":           {expr: "q.id", kind: kString},
	// case==<id> (openspec fix-case-view task 4): the case-directed read
	// the case view's Requirements tab rides — set membership over
	// requirement_links (any source; the boundary gates CASE-derived
	// values elsewhere, the link rows themselves are project data)
	"case": {kind: kSet, label: "linked case (case id)",
		sub: `EXISTS (SELECT 1 FROM requirement_links rl2 WHERE rl2.requirement_id = q.id AND rl2.case_id %s)`},
}

func resolveRequirement(name string) (fieldDef, bool) {
	d, ok := requirementFields[name]
	return d, ok
}

// requirementWhere compiles the RSQL filter under the project predicate.
// resolve is the field registry — the boundary-gated map when a
// standing filter applies (coverage subqueries count visible cases
// only), the package consts otherwise.
func requirementWhere(org, project string, ast node, resolve resolver) (string, []any, *ingest.APIError) {
	where := "q.project_id = ? AND q.org_id = ?"
	args := []any{project, org}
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
func (s *Service) reqBoundary(ctx context.Context, org, project string) (*reqBoundary, *ingest.APIError) {
	vis, aerr := s.visibility(ctx, org, project)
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
		// The hidden-entity seam rides the CTE exactly like visCaseFragment
		// (query/visibility.go): hidden runs' results and hidden results
		// never make a case visible — and hidden cases never count (the
		// per-case predicate below).
		with: "WITH visible_cases AS (SELECT DISTINCT r.case_id FROM test_results r " +
			"JOIN testruns l ON l.id = r.testrun_id JOIN test_cases vc2 ON vc2.id = r.case_id AND vc2.hidden = 0 " +
			"WHERE r.project_id = ? AND r.org_id = ? AND r.hidden = 0 AND l.hidden = 0 AND " + frag + ")",
		withArgs: append([]any{project, org}, vargs...),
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
			d.expr = `(CASE WHEN ` + cases + ` = 0 THEN 1 ELSE 0 END)`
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
func (s *Service) ListRequirements(ctx context.Context, org, project string, o ListOpts) ([]RequirementItem, int64, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return nil, 0, aerr
	}
	b, aerr := s.reqBoundary(ctx, org, project)
	if aerr != nil {
		return nil, 0, aerr
	}
	where, args, aerr := requirementWhere(org, project, ast, b.resolve())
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
func (s *Service) RequirementCount(ctx context.Context, org, project string, o ListOpts) (int64, *ingest.APIError) {
	ast, aerr := parseFilterAST(o)
	if aerr != nil {
		return 0, aerr
	}
	b, aerr := s.reqBoundary(ctx, org, project)
	if aerr != nil {
		return 0, aerr
	}
	where, args, aerr := requirementWhere(org, project, ast, b.resolve())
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
func (s *Service) GetRequirement(ctx context.Context, org, project, id string) (*RequirementDetail, *ingest.APIError) {
	b, aerr := s.reqBoundary(ctx, org, project)
	if aerr != nil {
		return nil, aerr
	}
	q := "SELECT " + requirementSelectCols(b) + " FROM requirements q WHERE q.project_id = ? AND q.org_id = ? AND (q.id = ? OR q.key = ?)"
	args := []any{project, org, id, id}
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
	cases, cerr := s.requirementCases(ctx, org, project, it.ID, b)
	if cerr != nil {
		return nil, s.internalQ(cerr)
	}
	return &RequirementDetail{RequirementItem: *it, Cases: cases}, nil
}

// requirementCases lists the linked cases (deterministic order), with the
// claim sources per pair aggregated. Under a boundary only cases in
// visible testRuns are listed — invisible linked cases are simply absent.
func (s *Service) requirementCases(ctx context.Context, org, project, reqID string, b *reqBoundary) ([]RequirementCase, error) {
	q := `
		SELECT c.id, c.stable_key, c.name, c.full_name,
		       COALESCE(a.current_status, ''), COALESCE(a.last_seen, 0), rl.source
		FROM requirement_links rl
		JOIN test_cases c ON c.id = rl.case_id
		LEFT JOIN case_aggregates a ON a.case_id = c.id`
	args := []any{reqID}
	// The hidden-entity seam: hidden cases never list under a requirement.
	q += ` WHERE c.hidden = 0 AND rl.requirement_id = ?`
	if b != nil && b.with != "" {
		q = b.with + ` SELECT c.id, c.stable_key, c.name, c.full_name,
		       COALESCE(a.current_status, ''), COALESCE(a.last_seen, 0), rl.source
		FROM requirement_links rl
		JOIN test_cases c ON c.id = rl.case_id AND c.hidden = 0
		LEFT JOIN case_aggregates a ON a.case_id = c.id` +
			` JOIN visible_cases vc ON vc.case_id = c.id
		WHERE rl.requirement_id = ?
		ORDER BY c.full_name, c.id, rl.source`
		args = append(append([]any{}, b.withArgs...), reqID)
	} else {
		q += `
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
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, '', ?, ?, ?)`),
		seq.Next(), projectID, typ, projectID, actor, raw, nowMsReq())
	return err
}

// CreateRequirement mints a manual-source entity (title/description/
// status/external_url; status defaults to draft).
func (s *Service) CreateRequirement(ctx context.Context, org, project, actor, key, title, description, status, externalURL string) (*RequirementItem, *ingest.APIError) {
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
		INSERT INTO requirements (id, org_id, project_id, key, title, description, status, source, external_url, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'manual', ?, ?, ?, ?)`),
		id, org, project, key, title, description, status, externalURL, now, now, actor); err != nil {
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
	it, aerr := s.GetRequirement(ctx, org, project, id)
	if aerr != nil {
		return nil, aerr
	}
	return &it.RequirementItem, nil
}

// UpdateRequirement patches title/description/status/external_url (nil =
// keep). Manual edits to code-provisioned stubs are exactly the supported
// enrichment path — they are never overwritten by re-provisioning.
func (s *Service) UpdateRequirement(ctx context.Context, org, project, id, actor string,
	title, description, status, externalURL *string) (*RequirementItem, *ingest.APIError) {
	cur, aerr := s.GetRequirement(ctx, org, project, id)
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
	updated, aerr := s.GetRequirement(ctx, org, project, cur.ID)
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
func (s *Service) DeleteRequirement(ctx context.Context, org, project, id, actor string) *ingest.APIError {
	cur, aerr := s.GetRequirement(ctx, org, project, id)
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
		`DELETE FROM requirements WHERE id = ? AND project_id = ? AND org_id = ?`), cur.ID, project, org); err != nil {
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
func (s *Service) AddRequirementLinks(ctx context.Context, org, project, id, actor string,
	caseIDs []string, source string) ([]string, *ingest.APIError) {
	if source == "" {
		source = model.ReqLinkManual
	}
	if source != model.ReqLinkManual && source != model.ReqLinkImport {
		return nil, badReq("bad-link-source",
			"source must be manual or import (code links are managed by result reconciliation)")
	}
	cur, aerr := s.GetRequirement(ctx, org, project, id)
	if aerr != nil {
		return nil, aerr
	}
	b, aerr := s.reqBoundary(ctx, org, project)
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
			INSERT INTO requirement_links (org_id, requirement_id, case_id, project_id, source, created_at, created_by)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (requirement_id, case_id, source) DO NOTHING`),
			org, cur.ID, caseID, project, source, now, actor)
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
func (s *Service) RemoveRequirementLink(ctx context.Context, org, project, id, caseID, source, actor string) *ingest.APIError {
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
	cur, aerr := s.GetRequirement(ctx, org, project, id)
	if aerr != nil {
		return aerr
	}
	b, aerr := s.reqBoundary(ctx, org, project)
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

// matrixReqChunk caps one requirement IN (...) batch of the matrix's
// grouped cell pass (the bounded-batch law every IN-list read in this
// package follows; paramsChunk is the sibling).
const matrixReqChunk = 200

// RequirementMatrix builds the grid. Only testRuns with ≥1 result among
// ANY linked case become columns (newest first, capped at 100).
func (s *Service) RequirementMatrix(ctx context.Context, org, project string, o ListOpts) (*RequirementMatrix, *ingest.APIError) {
	items, _, aerr := s.ListRequirements(ctx, org, project, o)
	if aerr != nil {
		return nil, aerr
	}
	b, aerr := s.reqBoundary(ctx, org, project)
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
		WHERE l.project_id = ? AND l.hidden = 0 AND rl.project_id = ?`
	runArgs := []any{project, project}
	if b.runFrag != "" {
		runQ += " AND " + b.runFrag
		// withArgs = [project, org, frag args...] — the run walker binds
		// project itself; the org rides the CTE, not this fragment.
		runArgs = append(runArgs, b.withArgs[2:]...)
	}
	runQ += " ORDER BY l.created_at DESC, l.id DESC LIMIT ?"
	runArgs = append(runArgs, matrixRunsCap)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(runQ), runArgs...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var run MatrixRun
		if err := rows.Scan(&run.ID, &run.ExternalRef, &run.Title, &run.CreatedAt, &run.Verdict); err != nil {
			return nil, s.internalQ(err)
		}
		m.Runs = append(m.Runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	if len(m.Runs) == 0 {
		return m, nil
	}
	// TASK 0(c) (optimize-read-paths): every LISTED requirement carries
	// a Cells entry from the start — an EMPTY map for requirements with
	// no linked-case results in the selected runs, never a MISSING key.
	// The batched rewrite silently narrowed the wire (entries were
	// created lazily, only for requirements that had cell rows); the
	// pre-batch wire answered cells for every requirement and clients
	// read m.Cells[reqID] per row — 'no functionality drops'.
	for _, it := range items {
		m.Cells[it.ID] = map[string]MatrixCell{}
	}
	// Cell pass: DISTINCT case counts per (requirement, run) over the
	// in-run latest (is_latest = 1) results of linked cases — ONE grouped
	// query per requirement chunk (optimize-db-schema: the per-requirement
	// loop was an N+1 — a 500-requirement page paid one aggregate query per
	// requirement; the grid is a GROUP BY over (requirement, run), bounded
	// to the SELECTED run ids, chunked over the requirement IN-list like
	// every bounded batch in this package).
	runIDs := make([]string, len(m.Runs))
	ph := make([]string, len(m.Runs))
	for i, r := range m.Runs {
		runIDs[i] = r.ID
		ph[i] = "?"
	}
	inList := strings.Join(ph, ", ")
	for start := 0; start < len(items); start += matrixReqChunk {
		end := start + matrixReqChunk
		if end > len(items) {
			end = len(items)
		}
		chunk := items[start:end]
		reqPh := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1+len(runIDs))
		for i, it := range chunk {
			reqPh[i] = "?"
			args = append(args, it.ID)
		}
		args = append(args, project)
		for _, id := range runIDs {
			args = append(args, id)
		}
		crow, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
			SELECT rl.requirement_id, r.testrun_id,
			       COUNT(DISTINCT r.case_id),
			       COUNT(DISTINCT CASE WHEN r.status = 'passed' THEN r.case_id END)
			FROM test_results r
			JOIN requirement_links rl ON rl.case_id = r.case_id AND rl.requirement_id IN (`+strings.Join(reqPh, ", ")+`)
			WHERE r.is_latest = 1 AND r.hidden = 0 AND r.project_id = ? AND r.testrun_id IN (`+inList+`)
			GROUP BY rl.requirement_id, r.testrun_id`), args...)
		if err != nil {
			return nil, s.internalQ(err)
		}
		for crow.Next() {
			var reqID, runID string
			var c MatrixCell
			if err := crow.Scan(&reqID, &runID, &c.Cases, &c.Passed); err != nil {
				_ = crow.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the requirement-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, s.internalQ(err)
			}
			cells, ok := m.Cells[reqID]
			if !ok {
				cells = map[string]MatrixCell{}
				m.Cells[reqID] = cells
			}
			cells[runID] = c
		}
		_ = crow.Close()
		if err := crow.Err(); err != nil {
			_ = crow.Close()
			return nil, s.internalQ(err)
		}
	}
	return m, nil
}

// WriteRequirementMatrixCSV streams the matrix as CSV: one row per
// requirement, one column per testRun (cell "p/t"; empty when the run has
// no linked-case results), coverage columns last; coverage_pct is one
// decimal, rounded down (openspec fix-rounding-csv-tui).
func (s *Service) WriteRequirementMatrixCSV(ctx context.Context, w io.Writer, org, project string, o ListOpts) (int, *ingest.APIError) {
	m, aerr := s.RequirementMatrix(ctx, org, project, o)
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
			// rounded down: "100.0" only when every linked case passed
			row = append(row, units.RateTenth(float64(it.Passed)/float64(it.Cases)))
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

// --- named traceability sources (add-settings-ux G1-G4) -------------------------
//
// The single-config-row world becomes a NAMED, multi-entry sources[]
// model with two planes: the GLOBAL base list (project_id = '', managed
// on the global plane) and per-project adds. A project inherits every
// global source (provenance global) and may HIDE one — hide + add only,
// never modify. The engine walks the EFFECTIVE list: global minus hidden
// + project, enabled only. Default-empty: nothing extracts until a
// source exists (fresh installs seed nothing; the 00025 migration seeds
// the implicit 'requirement' default as an explicit global source ONCE
// on upgrading deployments, hiding it for projects that had their own
// row — bit-identical extraction across the upgrade).

// Requirement source provenance planes.
const (
	ReqSourceOriginGlobal  = "global"
	ReqSourceOriginProject = "project"
)

// RequirementSource is one named traceability source. In the project
// view, origin carries the plane (global sources are inherited, never
// modifiable there) and hidden marks a global source this project hid.
type RequirementSource struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	LabelName   string `json:"labelName"`
	LinkType    string `json:"linkType"`
	KeyPattern  string `json:"keyPattern"`
	URLTemplate string `json:"urlTemplate"`
	Enabled     bool   `json:"enabled"`
	Position    int    `json:"position"`
	Origin      string `json:"origin"`           // global | project
	Hidden      bool   `json:"hidden,omitempty"` // globals in a project view: hidden here
	UpdatedAt   int64  `json:"updatedAt"`
	UpdatedBy   string `json:"updatedBy"`

	// plane is the owning project_id ('' = the global plane) as loaded
	// by getReqSourceRow — internal ownership state for the update/delete
	// guards, never serialized (Origin is the API-facing projection).
	plane string
}

// RequirementSourceInput is the create/update body. On update the name
// and the four extraction fields are a FULL replace ("" is a meaningful
// value — the off toggle — so merge-patch would be ambiguous); enabled
// and position are optional (nil = keep current).
type RequirementSourceInput struct {
	Name        string `json:"name"`
	LabelName   string `json:"labelName"`
	LinkType    string `json:"linkType"`
	KeyPattern  string `json:"keyPattern"`
	URLTemplate string `json:"urlTemplate"`
	Enabled     *bool  `json:"enabled"`
	Position    *int   `json:"position"`
}

const maxReqSourceNameLen = 128

// normalizeReqSource validates + normalizes a source body (the
// normalizeReqConfig rules for the extraction fields, plus the name).
func normalizeReqSource(in RequirementSourceInput) (name string, cfg model.RequirementExtractionConfig, aerr *ingest.APIError) {
	name = strings.TrimSpace(in.Name)
	if name == "" {
		return "", cfg, badReq("bad-source-name", "a source needs a name (e.g. requirements, PRs, change-requests)")
	}
	if len(name) > maxReqSourceNameLen {
		return "", cfg, badReq("bad-source-name", "name longer than %d chars", maxReqSourceNameLen)
	}
	cfg, aerr = normalizeReqConfig(model.RequirementExtractionConfig{
		LabelName: in.LabelName, LinkType: in.LinkType,
		KeyPattern: in.KeyPattern, URLTemplate: in.URLTemplate})
	if aerr != nil {
		return "", model.RequirementExtractionConfig{}, aerr
	}
	return name, cfg, nil
}

// nextReqSourcePosition appends after the plane's current tail. Read on
// the WRITE connection INSIDE the caller's create transaction: the write
// pool holds the write lock from BEGIN (SQLite _txlock=immediate), so the
// read sees the committed tail and two concurrent creates in one plane
// cannot mint the same position (Postgres read-committed stays
// best-effort — equal positions are legal and order deterministically by
// (position, name, id)).
func (s *Service) nextReqSourcePosition(ctx context.Context, tx *sql.Tx, plane string) (int, error) {
	var next int
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(MAX(position) + 1, 0) FROM requirement_sources WHERE project_id = ?`),
		plane).Scan(&next)
	return next, err
}

// getReqSourceRow loads one source by id (any plane) for the internal
// callers (hide, plane guards).
func (s *Service) getReqSourceRow(ctx context.Context, id string) (*RequirementSource, error) {
	row := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, updated_at, updated_by
		FROM requirement_sources WHERE id = ?`), id)
	var src RequirementSource
	var plane string
	var enabled int
	if err := row.Scan(&src.ID, &plane, &src.Name, &src.LabelName, &src.LinkType, &src.KeyPattern,
		&src.URLTemplate, &enabled, &src.Position, &src.UpdatedAt, &src.UpdatedBy); err != nil {
		return nil, err
	}
	src.Enabled = enabled == 1
	src.plane = plane
	if plane == "" {
		src.Origin = ReqSourceOriginGlobal
	} else {
		src.Origin = ReqSourceOriginProject
	}
	return &src, nil
}

// insertReqSource writes one source row; unique name collisions in the
// same plane answer 409 with rename guidance.
func (s *Service) insertReqSource(ctx context.Context, tx *sql.Tx, org, plane, id string, name string,
	cfg model.RequirementExtractionConfig, enabled bool, position int, actor string) *ingest.APIError {
	flag := 0
	if enabled {
		flag = 1
	}
	now := nowMsReq()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		id, org, plane, name, cfg.LabelName, cfg.LinkType, cfg.KeyPattern, cfg.URLTemplate,
		flag, position, now, now, actor); err != nil {
		if isUniqueViolationReq(err) {
			return &ingest.APIError{Status: 409, Code: "source-exists",
				Message:  fmt.Sprintf("source %q already exists in this plane", name),
				Guidance: "source names are unique within their plane — rename or PATCH the existing source"}
		}
		return s.internalQ(err)
	}
	return nil
}

// --- global plane (the base list projects inherit) -------------------------------

// ListGlobalRequirementSources serves GET /config/requirements-sources.
func (s *Service) ListGlobalRequirementSources(ctx context.Context) ([]RequirementSource, *ingest.APIError) {
	return s.listReqSources(ctx, "", "")
}

// CreateGlobalRequirementSource serves POST /config/requirements-sources
// (appends at the plane's tail).
func (s *Service) CreateGlobalRequirementSource(ctx context.Context, actor string, in RequirementSourceInput) (*RequirementSource, *ingest.APIError) {
	// The global plane is INSTANCE-level config (the base list every
	// project inherits, admin-gated); its rows sit in the default org
	// like the migration-seeded defaults until the settings-tiers slice
	// moves the plane org-scope.
	org := model.DefaultOrgID
	name, cfg, aerr := normalizeReqSource(in)
	if aerr != nil {
		return nil, aerr
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if in.Position != nil && *in.Position < 0 {
		return nil, badReq("bad-source-position", "position must be >= 0")
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	position := 0
	if in.Position != nil {
		position = *in.Position
	} else if position, err = s.nextReqSourcePosition(ctx, tx, ""); err != nil {
		return nil, s.internalQ(err)
	}
	id := ids.New()
	if aerr := s.insertReqSource(ctx, tx, org, "", id, name, cfg, enabled, position, actor); aerr != nil {
		return nil, aerr
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src, gerr := s.getReqSourceRow(ctx, id)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// UpdateGlobalRequirementSource serves PATCH /config/requirements-sources/{id}.
func (s *Service) UpdateGlobalRequirementSource(ctx context.Context, id, actor string, in RequirementSourceInput) (*RequirementSource, *ingest.APIError) {
	cur, err := s.getReqSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("requirement-source", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if cur.Origin != ReqSourceOriginGlobal {
		return nil, badReq("source-not-global", "source %s lives on the project plane — PATCH it under the owning project", id)
	}
	return s.updateReqSource(ctx, "", cur, actor, in)
}

// DeleteGlobalRequirementSource serves DELETE /config/requirements-sources/{id}.
// Hides of the source cascade away with it.
func (s *Service) DeleteGlobalRequirementSource(ctx context.Context, id string) *ingest.APIError {
	cur, err := s.getReqSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("requirement-source", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if cur.Origin != ReqSourceOriginGlobal {
		return badReq("source-not-global", "source %s lives on the project plane — DELETE it under the owning project", id)
	}
	return s.deleteReqSource(ctx, "", id)
}

// --- project plane (adds + hides, never modifies a global) ------------------------

// ListProjectRequirementSources serves GET /projects/{p}/requirements/
// sources: the project's own sources plus every global source (provenance
// global) with its hidden flag — one list, the order the engine walks
// (globals first, then the project's adds).
func (s *Service) ListProjectRequirementSources(ctx context.Context, org, project string) ([]RequirementSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	return s.listReqSources(ctx, project, project)
}

// listReqSources is the shared lister. hideProject != "" adds the
// hidden flags of that project's hides (the project view); ordering is
// the effective walk order: global plane first, then the given plane.
func (s *Service) listReqSources(ctx context.Context, plane, hideProject string) ([]RequirementSource, *ingest.APIError) {
	q := `
		SELECT s.id, s.name, s.label_name, s.link_type, s.key_pattern, s.url_template,
		       s.enabled, s.position, s.updated_at, s.updated_by,
		       CASE WHEN s.project_id = '' THEN 1 ELSE 0 END`
	args := []any{}
	if hideProject != "" {
		q += `, EXISTS(SELECT 1 FROM requirement_source_hides h WHERE h.project_id = ? AND h.source_id = s.id)`
		args = append(args, hideProject)
	}
	q += `
		FROM requirement_sources s
		WHERE s.project_id = ? OR s.project_id = ''
		ORDER BY s.project_id = '' DESC, s.position, s.name, s.id`
	args = append(args, plane)
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(q), args...)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []RequirementSource{}
	for rows.Next() {
		var src RequirementSource
		var isGlobal, enabled int
		targets := []any{&src.ID, &src.Name, &src.LabelName, &src.LinkType, &src.KeyPattern,
			&src.URLTemplate, &enabled, &src.Position, &src.UpdatedAt, &src.UpdatedBy, &isGlobal}
		if hideProject != "" {
			targets = append(targets, &src.Hidden)
		}
		if err := rows.Scan(targets...); err != nil {
			return nil, s.internalQ(err)
		}
		src.Enabled = enabled == 1
		if isGlobal == 1 {
			src.Origin = ReqSourceOriginGlobal
		} else {
			src.Origin = ReqSourceOriginProject
		}
		out = append(out, src)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// CreateProjectRequirementSource serves POST /projects/{p}/requirements/
// sources — the project's own add (appends at the tail).
func (s *Service) CreateProjectRequirementSource(ctx context.Context, org, project, actor string, in RequirementSourceInput) (*RequirementSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	name, cfg, aerr := normalizeReqSource(in)
	if aerr != nil {
		return nil, aerr
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	if in.Position != nil && *in.Position < 0 {
		return nil, badReq("bad-source-position", "position must be >= 0")
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	position := 0
	if in.Position != nil {
		position = *in.Position
	} else if position, err = s.nextReqSourcePosition(ctx, tx, project); err != nil {
		return nil, s.internalQ(err)
	}
	id := ids.New()
	if aerr := s.insertReqSource(ctx, tx, org, project, id, name, cfg, enabled, position, actor); aerr != nil {
		return nil, aerr
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src, gerr := s.getReqSourceRow(ctx, id)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// UpdateProjectRequirementSource serves PATCH /projects/{p}/requirements/
// sources/{id}. Only the project's OWN source may be patched — a global
// id is refused (the decided model: a project hides or adds, never
// modifies a global).
func (s *Service) UpdateProjectRequirementSource(ctx context.Context, org, project, id, actor string, in RequirementSourceInput) (*RequirementSource, *ingest.APIError) {
	cur, err := s.getReqSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("requirement-source", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if cur.Origin == ReqSourceOriginGlobal {
		return nil, &ingest.APIError{Status: 409, Code: "source-not-project-owned",
			Message:  fmt.Sprintf("source %q is global — a project never modifies it", cur.Name),
			Guidance: "hide it for this project (POST /requirements/sources/{id}/hide) or manage it on the global plane (/api/v1/config/requirements-sources)"}
	}
	// Ownership: the id must live on THIS project's plane. A source
	// owned by a different project is indistinguishable from a missing
	// one — 404, never a cross-project read (the WHERE plane guard on
	// the UPDATE alone would silently match 0 rows and answer the
	// foreign row with 200).
	if cur.plane != project {
		return nil, notFound("requirement-source", id)
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	return s.updateReqSource(ctx, project, cur, actor, in)
}

// updateReqSource applies a full-replace patch (name + extraction
// fields; enabled/position nil = keep current) inside the given plane.
func (s *Service) updateReqSource(ctx context.Context, plane string, cur *RequirementSource, actor string, in RequirementSourceInput) (*RequirementSource, *ingest.APIError) {
	name, cfg, aerr := normalizeReqSource(in)
	if aerr != nil {
		return nil, aerr
	}
	enabled := cur.Enabled
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	position, hasPosition := 0, false
	if in.Position != nil {
		if *in.Position < 0 {
			return nil, badReq("bad-source-position", "position must be >= 0")
		}
		position, hasPosition = *in.Position, true
	}
	now := nowMsReq()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	sets := `name = ?, label_name = ?, link_type = ?, key_pattern = ?, url_template = ?, enabled = ?, updated_at = ?, updated_by = ?`
	args := []any{name, cfg.LabelName, cfg.LinkType, cfg.KeyPattern, cfg.URLTemplate, enabled, now, actor}
	if hasPosition {
		sets += `, position = ?`
		args = append(args, position)
	}
	args = append(args, cur.ID, plane)
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`UPDATE requirement_sources SET `+sets+` WHERE id = ? AND project_id = ?`), args...)
	if err != nil {
		if isUniqueViolationReq(err) {
			return nil, &ingest.APIError{Status: 409, Code: "source-exists",
				Message:  fmt.Sprintf("source %q already exists in this plane", name),
				Guidance: "source names are unique within their plane — pick another name"}
		}
		return nil, s.internalQ(err)
	}
	// The plane-scoped WHERE can legitimately match 0 rows when the row
	// was deleted (or re-owned) between the load and this write — the
	// honest answer is 404, not a re-read that answers a foreign row
	// (mirrors deleteReqSource).
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		return nil, notFound("requirement-source", cur.ID)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src, gerr := s.getReqSourceRow(ctx, cur.ID)
	if gerr != nil {
		return nil, s.internalQ(gerr)
	}
	return src, nil
}

// DeleteProjectRequirementSource serves DELETE /projects/{p}/requirements/
// sources/{id} — the project's own source only (a global id is refused
// with the same never-modify guidance; deleting it belongs to the global
// plane).
func (s *Service) DeleteProjectRequirementSource(ctx context.Context, org, project, id string) *ingest.APIError {
	cur, err := s.getReqSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return notFound("requirement-source", id)
	}
	if err != nil {
		return s.internalQ(err)
	}
	if cur.Origin == ReqSourceOriginGlobal {
		return &ingest.APIError{Status: 409, Code: "source-not-project-owned",
			Message:  fmt.Sprintf("source %q is global — a project never deletes it", cur.Name),
			Guidance: "hide it for this project (POST /requirements/sources/{id}/hide) or manage it on the global plane (/api/v1/config/requirements-sources)"}
	}
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	return s.deleteReqSource(ctx, project, id)
}

func (s *Service) deleteReqSource(ctx context.Context, plane, id string) *ingest.APIError {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM requirement_sources WHERE id = ? AND project_id = ?`), id, plane)
	if err != nil {
		return s.internalQ(err)
	}
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		return notFound("requirement-source", id)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// HideGlobalRequirementSource serves POST /projects/{p}/requirements/
// sources/{id}/hide: the project's ONLY say over a global source. Only a
// global source can be hidden (hiding a project source is a no-op with
// the source itself — refuse with guidance). Idempotent.
func (s *Service) HideGlobalRequirementSource(ctx context.Context, org, project, id, actor string) (*RequirementSource, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	src, err := s.getReqSourceRow(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, notFound("requirement-source", id)
	}
	if err != nil {
		return nil, s.internalQ(err)
	}
	if src.Origin != ReqSourceOriginGlobal {
		// Ownership BEFORE classification (add-integration-hardening KNOWN
		// GAP, closed by add-review-hygiene task 10): a PROJECT source is
		// invisible to foreign projects — answering 400 source-not-global
		// there leaked existence + kind (a 400 vs 404 oracle the foreign-id
		// matrix had accepted). The foreign answer is the same 404 a
		// missing id gives; the OWNING project keeps the honest guidance.
		if src.plane != project {
			return nil, notFound("requirement-source", id)
		}
		return nil, badReq("source-not-global",
			"source %s is a project source — disable or delete it instead of hiding it", id)
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
	INSERT INTO requirement_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
	VALUES (?, ?, ?, ?, ?)
	ON CONFLICT (project_id, source_id) DO NOTHING`),
		org, project, id, nowMsReq(), actor); err != nil {
		// The source's hide-FK fires when the global was deleted between
		// the load and this write — the honest answer is the same 404 a
		// fresh load would give (the internalQ/unique-violation mapping
		// precedent, CreateRequirement's project-FK included).
		if isForeignKeyErrReq(err) {
			return nil, notFound("requirement-source", id)
		}
		return nil, s.internalQ(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, s.internalQ(err)
	}
	src.Hidden = true
	return src, nil
}

// UnhideGlobalRequirementSource serves DELETE /projects/{p}/requirements/
// sources/{id}/hide (idempotent-per-GUIDANCE: a missing hide is the
// honest 404, mirroring the link-delete posture).
func (s *Service) UnhideGlobalRequirementSource(ctx context.Context, org, project, id string) *ingest.APIError {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return aerr
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM requirement_source_hides WHERE project_id = ? AND source_id = ?`), project, id)
	if err != nil {
		return s.internalQ(err)
	}
	if n, rerr := res.RowsAffected(); rerr == nil && n == 0 {
		return notFound("hidden-source", id)
	}
	if err := tx.Commit(); err != nil {
		return s.internalQ(err)
	}
	return nil
}

// --- extraction config (settings plane — single-config compat layer) -------------
//
// The named-sources model supersedes the single-config surface; these
// endpoints stay mounted for the shipped UI and old scripts: GET answers
// the FIRST EFFECTIVE source's fields (zero config when the effective
// list is empty — default-empty, G4), PUT writes the project's own
// source named 'requirement' AND hides the seeded global default when it
// exists, preserving the old single-config semantics: an explicit config
// was exactly that config, never config-plus-default.

// ReqConfigNamespaces are the namespaces a url_template may reference:
// group vars ({g0} = whole match, {g1..} = capture groups) plus the
// deployment's {var.*} layer.
var ReqConfigNamespaces = []string{template.GroupNamespace, "var"}

// effectiveReqSources reads the project's effective source rows (the
// same walk the ingest engine performs: enabled, global minus hidden +
// project, global-first).
func (s *Service) effectiveReqSources(ctx context.Context, org, project string) ([]RequirementSource, *ingest.APIError) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT s.id, s.name, s.label_name, s.link_type, s.key_pattern, s.url_template,
		       s.enabled, s.position, s.updated_at, s.updated_by
		FROM requirement_sources s
		WHERE s.enabled = 1 AND (
			s.project_id = ?
			OR (s.project_id = '' AND NOT EXISTS (
				SELECT 1 FROM requirement_source_hides h
				WHERE h.project_id = ? AND h.source_id = s.id)))
		ORDER BY s.project_id = '' DESC, s.position, s.name, s.id`),
		project, project)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = rows.Close() }()
	out := []RequirementSource{}
	for rows.Next() {
		var src RequirementSource
		var enabled int
		if err := rows.Scan(&src.ID, &src.Name, &src.LabelName, &src.LinkType, &src.KeyPattern,
			&src.URLTemplate, &enabled, &src.Position, &src.UpdatedAt, &src.UpdatedBy); err != nil {
			return nil, s.internalQ(err)
		}
		src.Enabled = enabled == 1
		out = append(out, src)
	}
	if err := rows.Err(); err != nil {
		return nil, s.internalQ(err)
	}
	return out, nil
}

// GetRequirementConfig reads the compat single-config view: the first
// effective source's fields, zero config when the effective list is
// empty (default-empty — nothing extracts until a source exists). An
// unknown PROJECT 404s (aligned with PUT) — defaults are a per-project
// surface, not an existence oracle.
func (s *Service) GetRequirementConfig(ctx context.Context, org, project string) (model.RequirementExtractionConfig, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return model.RequirementExtractionConfig{}, aerr
	}
	srcs, aerr := s.effectiveReqSources(ctx, org, project)
	if aerr != nil {
		return model.RequirementExtractionConfig{}, aerr
	}
	if len(srcs) == 0 {
		return model.RequirementExtractionConfig{}, nil
	}
	return model.RequirementExtractionConfig{
		LabelName: srcs[0].LabelName, LinkType: srcs[0].LinkType,
		KeyPattern: srcs[0].KeyPattern, URLTemplate: srcs[0].URLTemplate}, nil
}

// SetRequirementConfig validates and stores the compat single-config
// view: upsert the project's own source named 'requirement' (the
// migration's mapping, inverted) and hide the seeded global 'requirement'
// default when present — the old contract was "an explicit row IS the
// extraction", not "row plus inherited default".
func (s *Service) SetRequirementConfig(ctx context.Context, org, project, actor string,
	cfg model.RequirementExtractionConfig) (*model.RequirementExtractionConfig, *ingest.APIError) {
	if aerr := s.projectExistsRow(ctx, org, project); aerr != nil {
		return nil, aerr
	}
	stored, aerr := normalizeReqConfig(cfg)
	if aerr != nil {
		return nil, aerr
	}
	now := nowMsReq()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, s.internalQ(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
		VALUES (?, ?, ?, 'requirement', ?, ?, ?, ?, 1, 0, ?, ?, ?)
		ON CONFLICT (project_id, name) DO UPDATE SET label_name = excluded.label_name,
			link_type = excluded.link_type, key_pattern = excluded.key_pattern,
			url_template = excluded.url_template, updated_at = excluded.updated_at,
			updated_by = excluded.updated_by`),
		ids.New(), org, project, stored.LabelName, stored.LinkType, stored.KeyPattern, stored.URLTemplate, now, now, actor); err != nil {
		return nil, s.internalQ(err)
	}
	// Preserve the old single-config semantics against the seeded global
	// default: the explicit row replaced the implicit default entirely.
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO requirement_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
		SELECT ?, s.id, ?, ?, ? FROM requirement_sources s
		WHERE s.project_id = '' AND s.name = 'requirement'
		ON CONFLICT (project_id, source_id) DO NOTHING`),
		org, project, now, actor); err != nil {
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
func (s *Service) ScanNotes(ctx context.Context, org, project string, limit int) ([]map[string]any, *ingest.APIError) {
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
