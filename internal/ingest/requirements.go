// Requirement extraction & reconciliation (openspec
// add-requirements-traceability, slice 1). Runs at case-commit inside the
// ingest batch transaction: per AFFECTED case, the case's LATEST result
// (case-plane semantics: the most recently ingested testRun-latest
// result, the same row case_aggregates.current_status reads) reconciles
// the case↔requirement links with source='code':
//
//   - a matching label/link present in the latest result  → upsert the
//     code link + auto-provision the requirement stub;
//   - absent from the latest result (removed from code, or extraction
//     for that source disabled) → the code link is DELETED;
//   - manual/import links are NEVER touched;
//   - idempotent: re-ingesting the same content is a no-op (the diff is
//     empty — no writes, no events).
package ingest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/template"
)

// reqQueryer is the read surface the requirement reads need (satisfied
// by *sql.Tx inside the batch transaction).
type reqQueryer interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// requirementIDFor mints the deterministic requirement id from (project,
// key) — same rebuild-parity discipline as cases/results.
func requirementIDFor(projectID, key string) string {
	return "req" + hash24(projectID+"\x00"+key)
}

// reqExtractor is one COMPILED traceability source (the named-sources
// model: a project's effective list is its own sources plus the global
// ones it has not hidden). A nil label/linkType disables that source's
// seam; a nil pattern means the whole (trimmed) value is the key.
type reqExtractor struct {
	label    string
	linkType string
	pattern  *regexp.Regexp
	urlTpl   string
}

// reqExtractorsDisabled reports whether EVERY source is inert (no label
// seam, no link seam anywhere) — the reconciliation still runs (it clears
// stale code links) but never reads results.
func reqExtractorsDisabled(xs []*reqExtractor) bool {
	for _, x := range xs {
		if x.label != "" || x.linkType != "" {
			return false
		}
	}
	return true
}

// loadReqExtractors reads the project's EFFECTIVE source list (G1-G4):
// the project's own enabled sources plus the enabled global sources the
// project has NOT hidden, walked global-first then project (the base
// list, then the project's adds) — within a plane by (position, name,
// id). A source whose stored key_pattern no longer compiles (hand-edited
// row, dialect restore) degrades to whole-match — loud, never fatal for
// the batch. An empty effective list is the documented default-empty
// world: reconciliation still runs, it just clears stale code links.
func (s *Service) loadReqExtractors(ctx context.Context, q reqQueryer, projectID string) ([]*reqExtractor, error) {
	rows, err := q.QueryContext(ctx, s.db.Rebind(`
		SELECT s.label_name, s.link_type, s.key_pattern, s.url_template
		FROM requirement_sources s
		WHERE s.enabled = 1 AND (
			s.project_id = ?
			OR (s.project_id = '' AND NOT EXISTS (
				SELECT 1 FROM requirement_source_hides h
				WHERE h.project_id = ? AND h.source_id = s.id)))
		ORDER BY s.project_id = '' DESC, s.position, s.name, s.id`),
		projectID, projectID)
	if err != nil {
		return nil, fmt.Errorf("requirement sources: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var xs []*reqExtractor
	for rows.Next() {
		var label, linkType, pat, urlTpl string
		if err := rows.Scan(&label, &linkType, &pat, &urlTpl); err != nil {
			return nil, fmt.Errorf("requirement sources: %w", err)
		}
		x := &reqExtractor{label: strings.TrimSpace(label), linkType: strings.TrimSpace(linkType), urlTpl: strings.TrimSpace(urlTpl)}
		if p := strings.TrimSpace(pat); p != "" {
			re, cerr := regexp.Compile(p)
			if cerr != nil {
				s.log.Warn("requirement key_pattern invalid; using whole-match keys",
					"project", projectID, "pattern", p, "err", cerr.Error())
			} else {
				x.pattern = re
			}
		}
		xs = append(xs, x)
	}
	return xs, rows.Err()
}

// reqClaim is one extracted requirement key plus the capture groups and
// URL template of the FIRST effective source that claimed it (groups[0]
// = whole matched value; nil pattern → [value]).
type reqClaim struct {
	key    string
	groups []string
	urlTpl string
}

// scanNote is one ignored extraction value (recorded, never fatal).
type scanNote struct {
	source string // label | link
	value  string
}

// keyOf resolves one candidate value to a requirement key. No pattern →
// the whole trimmed value. Pattern → must match; group 1 when the pattern
// has capture groups, else the whole match. Empty keys (blank values,
// empty-group matches) are ignored like non-matches.
func (x *reqExtractor) keyOf(value string) (reqClaim, bool) {
	v := strings.TrimSpace(value)
	if v == "" {
		return reqClaim{}, false
	}
	if x.pattern == nil {
		return reqClaim{key: v, groups: []string{v}, urlTpl: x.urlTpl}, true
	}
	m := x.pattern.FindStringSubmatch(v)
	if m == nil {
		return reqClaim{}, false
	}
	key := m[0]
	if len(m) > 1 { // capture groups → g1 is the key
		key = m[1]
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return reqClaim{}, false
	}
	return reqClaim{key: key, groups: m, urlTpl: x.urlTpl}, true
}

// externalURL renders the stub's external_url for one claim via the
// link-template engine ({g1}.. group vars) using the claiming source's
// template. No template, an incomplete render (template wants groups the
// pattern does not carry) or a non-http(s) result yield "" — the URL is
// enrichable later, never fatal.
func (c reqClaim) externalURL() string {
	if c.urlTpl == "" {
		return ""
	}
	groups := map[string]any{}
	for i, g := range c.groups {
		groups[fmt.Sprintf("%d", i)] = g
	}
	rendered, err := template.Render(c.urlTpl, template.Context{template.GroupNamespace: groups})
	if err != nil || !rendered.Complete() {
		return ""
	}
	if u, perr := url.Parse(rendered.Text); perr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return "" // same scheme gate as rendered run links
	}
	return rendered.Text
}

// extract derives the claimed requirement keys from one result's labels +
// links. Sources are independent: label source reads labels with
// name == label_name; link source reads links with type == link_type, key
// from the link NAME with the URL as fallback (the @allure.link model).
func (x *reqExtractor) extract(labels []model.Label, links []model.Link) (map[string]reqClaim, []scanNote) {
	claims := map[string]reqClaim{}
	var notes []scanNote
	add := func(source, value string) {
		claim, ok := x.keyOf(value)
		if !ok {
			if v := strings.TrimSpace(value); v != "" {
				notes = append(notes, scanNote{source: source, value: v})
			}
			return
		}
		if _, seen := claims[claim.key]; !seen {
			claims[claim.key] = claim
		}
	}
	if x.label != "" {
		for _, l := range labels {
			if l.Name == x.label {
				add("label", l.Value)
			}
		}
	}
	if x.linkType != "" {
		for _, lk := range links {
			if lk.Type != x.linkType {
				continue
			}
			v := lk.Name
			if strings.TrimSpace(v) == "" {
				v = lk.URL // name-less link: the URL is the carrier
			}
			add("link", v)
		}
	}
	return claims, notes
}

// latestRequirementSource loads one case's latest result (id + stored
// links JSON) — the same case-plane "current" semantics as
// case_aggregates.current_status: newest (created_at, seq, id) among the
// per-testRun latest (is_latest = 1) rows.
func (s *Service) latestRequirementSource(ctx context.Context, q reqQueryer, caseID string) (resultID, linksJSON string, err error) {
	err = q.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, links_json FROM test_results
		WHERE case_id = ? AND is_latest = 1
		ORDER BY created_at DESC, seq DESC, id DESC LIMIT 1`), caseID).
		Scan(&resultID, &linksJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "[]", nil
	}
	return resultID, linksJSON, err
}

// latestLabels reads one result's label pairs.
func (s *Service) latestLabels(ctx context.Context, q reqQueryer, resultID string) ([]model.Label, error) {
	rows, err := q.QueryContext(ctx, s.db.Rebind(
		`SELECT name, value FROM test_labels WHERE result_id = ?`), resultID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []model.Label
	for rows.Next() {
		var l model.Label
		if err := rows.Scan(&l.Name, &l.Value); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// recordScanNotes persists ignored values (bounded per case: the latest
// result's non-matching values only, deduplicated). The last_result_id
// guard keeps a re-ingest of the same result idempotent — the
// occurrences counter increments only for a genuinely new result.
func (s *Service) recordScanNotes(ctx context.Context, tx *sql.Tx, projectID, caseID string,
	notes []scanNote, resultID string, now int64) error {
	for _, n := range notes {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_scan_notes (project_id, source, value, occurrences,
				first_seen_at, last_seen_at, last_result_id, last_case_id)
			VALUES (?, ?, ?, 1, ?, ?, ?, ?)
			ON CONFLICT (project_id, source, value) DO UPDATE SET
				occurrences = occurrences + CASE WHEN last_result_id = excluded.last_result_id THEN 0 ELSE 1 END,
				last_seen_at = excluded.last_seen_at,
				last_result_id = excluded.last_result_id,
				last_case_id = excluded.last_case_id`),
			projectID, n.source, n.value, now, now, resultID, caseID); err != nil {
			return fmt.Errorf("requirement scan note: %w", err)
		}
	}
	return nil
}

// reconcileRequirements is the case-commit hook: for every affected case,
// align the source='code' links with the case's latest result per the
// project's EFFECTIVE source list (global base minus hidden + project
// adds). Emit goes through the batch's outbox sequencer (atomic with the
// batch). Sorting keeps write order deterministic.
func (s *Service) reconcileRequirements(ctx context.Context, tx *sql.Tx, projectID, testRunID string,
	caseIDs []string, xs []*reqExtractor, now int64, emit func(events.Event) error) error {
	if len(caseIDs) == 0 {
		return nil
	}
	ids := append([]string(nil), caseIDs...)
	sort.Strings(ids)
	for _, caseID := range ids {
		if err := s.reconcileCase(ctx, tx, projectID, testRunID, caseID, xs, now, emit); err != nil {
			return err
		}
	}
	return nil
}

// reconcileCase reconciles ONE case (see reconcileRequirements).
func (s *Service) reconcileCase(ctx context.Context, tx *sql.Tx, projectID, testRunID, caseID string,
	xs []*reqExtractor, now int64, emit func(events.Event) error) error {
	var claims map[string]reqClaim
	if !reqExtractorsDisabled(xs) {
		resultID, linksJSON, err := s.latestRequirementSource(ctx, tx, caseID)
		if err != nil {
			return fmt.Errorf("requirement latest result for %s: %w", caseID, err)
		}
		var links []model.Link
		if linksJSON != "" {
			if err := json.Unmarshal([]byte(linksJSON), &links); err != nil {
				return fmt.Errorf("requirement links for %s: %w", caseID, err)
			}
		}
		var labels []model.Label
		needLabels := false
		for _, x := range xs {
			if x.label != "" {
				needLabels = true
				break
			}
		}
		if needLabels {
			if labels, err = s.latestLabels(ctx, tx, resultID); err != nil {
				return fmt.Errorf("requirement labels for %s: %w", caseID, err)
			}
		}
		// Union across sources: the FIRST effective source to claim a key
		// wins it (its capture groups + URL template provision the stub) —
		// the base-list order, deterministic per project.
		claims = map[string]reqClaim{}
		var notes []scanNote
		for _, x := range xs {
			c, n := x.extract(labels, links)
			for k, v := range c {
				if _, seen := claims[k]; !seen {
					claims[k] = v
				}
			}
			notes = append(notes, n...)
		}
		if err := s.recordScanNotes(ctx, tx, projectID, caseID, notes, resultID, now); err != nil {
			return err
		}
	} else {
		claims = map[string]reqClaim{}
	}

	// Existing code links of this case: key → requirement id.
	existing := map[string]string{}
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`
		SELECT r.key, rl.requirement_id
		FROM requirement_links rl JOIN requirements r ON r.id = rl.requirement_id
		WHERE rl.case_id = ? AND rl.source = 'code'`), caseID)
	if err != nil {
		return fmt.Errorf("requirement links for %s: %w", caseID, err)
	}
	for rows.Next() {
		var key, reqID string
		if err := rows.Scan(&key, &reqID); err != nil {
			_ = rows.Close()
			return err
		}
		existing[key] = reqID
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	// Removed from code → drop the code link (manual/import untouched).
	for _, key := range sortedKeys(existing) {
		if _, ok := claims[key]; ok {
			continue
		}
		reqID := existing[key]
		if _, err := tx.ExecContext(ctx, s.db.Rebind(
			`DELETE FROM requirement_links WHERE requirement_id = ? AND case_id = ? AND source = 'code'`),
			reqID, caseID); err != nil {
			return fmt.Errorf("remove requirement link: %w", err)
		}
		if err := emit(events.New(model.EventRequirementUnlinked, projectID, testRunID,
			map[string]any{"requirementId": reqID, "key": key, "caseId": caseID, "source": model.ReqLinkCode})); err != nil {
			return err
		}
	}

	// Present in code → upsert the link (+ provision the stub).
	for _, key := range sortedClaimKeys(claims) {
		if _, ok := existing[key]; ok {
			continue
		}
		claim := claims[key]
		reqID, err := s.ensureRequirementStub(ctx, tx, projectID, key, claim, now, emit)
		if err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
			VALUES (?, ?, ?, 'code', ?, 'system')
			ON CONFLICT (requirement_id, case_id, source) DO NOTHING`),
			reqID, caseID, projectID, now)
		if err != nil {
			return fmt.Errorf("insert requirement link: %w", err)
		}
		if n, rerr := res.RowsAffected(); rerr == nil && n == 1 {
			if err := emit(events.New(model.EventRequirementLinked, projectID, testRunID,
				map[string]any{"requirementId": reqID, "key": key, "caseId": caseID, "source": model.ReqLinkCode})); err != nil {
				return err
			}
		}
	}
	return nil
}

// ensureRequirementStub provisions the requirement entity for a code
// claim. Existing rows are NEVER rewritten (manual edits to stubs are
// preserved on re-provision); the one enrichment: an empty external_url
// fills in when the claiming source's template renders (a stub
// provisioned before a template was configured catches up).
func (s *Service) ensureRequirementStub(ctx context.Context, tx *sql.Tx, projectID, key string,
	claim reqClaim, now int64, emit func(events.Event) error) (string, error) {
	var id, extURL string
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, external_url FROM requirements WHERE project_id = ? AND key = ?`),
		projectID, key).Scan(&id, &extURL)
	switch {
	case err == nil:
		if extURL == "" {
			if u := claim.externalURL(); u != "" {
				if _, err := tx.ExecContext(ctx, s.db.Rebind(
					`UPDATE requirements SET external_url = ?, updated_at = ? WHERE id = ? AND external_url = ''`),
					u, now, id); err != nil {
					return "", fmt.Errorf("enrich requirement url: %w", err)
				}
			}
		}
		return id, nil
	case errors.Is(err, sql.ErrNoRows):
		id = requirementIDFor(projectID, key)
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO requirements (id, project_id, key, title, description, status, source, external_url, created_at, updated_at, updated_by)
			VALUES (?, ?, ?, '', '', 'draft', 'code', ?, ?, ?, 'system')`),
			id, projectID, key, claim.externalURL(), now, now); err != nil {
			if isUniqueViolation(err) {
				// Concurrent provision won the unique (project, key):
				// re-read the winner's id — links must land on it.
				if rerr := tx.QueryRowContext(ctx, s.db.Rebind(
					`SELECT id FROM requirements WHERE project_id = ? AND key = ?`), projectID, key).Scan(&id); rerr != nil {
					return "", fmt.Errorf("requirement provision race: %w", rerr)
				}
				return id, nil
			}
			return "", fmt.Errorf("provision requirement: %w", err)
		}
		if err := emit(events.New(model.EventRequirementCreated, projectID, "", map[string]any{
			"requirementId": id, "key": key, "source": model.RequirementSourceCode})); err != nil {
			return "", err
		}
		return id, nil
	default:
		return "", fmt.Errorf("select requirement: %w", err)
	}
}

// SnapshotRequirementCoverage records coverage % into the metrics
// history (add-requirements-traceability riding the add-metric-history
// infra): for a finished testRun, one scalar point per requirement with
// ≥1 linked case (name requirement_coverage_pct, dims {"requirement":
// key}) plus one project aggregate point (dims {"scope": "project"}).
// Verdicts read the maintained case_aggregates.current_status (the
// case-plane latest verdict). The aggregate counts each linked case ONCE
// globally (DISTINCT over all requirements — consistent with the
// DISTINCT-pair counting everywhere else): a case linked to two
// requirements contributes to both per-requirement rows but only once to
// the project ratio. Row ids are deterministic per (testRun,
// requirement) and the write is an upsert — a straggler batch landing on
// an already-finished run refreshes the snapshot instead of duplicating
// it. Best-effort by contract: post-commit, own transaction, log-and-drop
// (coverage history must never fail or retry an upload).
func (s *Service) SnapshotRequirementCoverage(ctx context.Context, org, projectID, testRunID string) {
	type covRow struct {
		id, key       string
		cases, passed int64
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT r.id, r.key,
		       COUNT(DISTINCT rl.case_id) AS cases,
		       COUNT(DISTINCT CASE WHEN a.current_status = 'passed' THEN rl.case_id END) AS passed
		FROM requirements r
		JOIN requirement_links rl ON rl.requirement_id = r.id
		LEFT JOIN case_aggregates a ON a.case_id = rl.case_id
		WHERE r.project_id = ?
		GROUP BY r.id, r.key`), projectID)
	if err != nil {
		s.log.Warn("requirement coverage snapshot: read", "project", projectID, "err", err.Error())
		return
	}
	var covs []covRow
	for rows.Next() {
		var c covRow
		if err := rows.Scan(&c.id, &c.key, &c.cases, &c.passed); err != nil {
			_ = rows.Close()
			s.log.Warn("requirement coverage snapshot: scan", "project", projectID, "err", err.Error())
			return
		}
		covs = append(covs, c)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		s.log.Warn("requirement coverage snapshot: iterate", "project", projectID, "err", err.Error())
		return
	}
	if len(covs) == 0 {
		return // no linked requirements: no noise points
	}
	// Project aggregate: DISTINCT cases across ALL requirements (a case
	// linked to N requirements counts once — NOT the claim-weighted sum).
	var sumCases, sumPassed int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COUNT(DISTINCT rl.case_id),
		       COUNT(DISTINCT CASE WHEN a.current_status = 'passed' THEN rl.case_id END)
		FROM requirement_links rl
		LEFT JOIN case_aggregates a ON a.case_id = rl.case_id
		WHERE rl.project_id = ?`), projectID).Scan(&sumCases, &sumPassed); err != nil {
		s.log.Warn("requirement coverage snapshot: aggregate read", "project", projectID, "err", err.Error())
		return
	}
	now := nowMillis()
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		s.log.Warn("requirement coverage snapshot: tx", "project", projectID, "err", err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	writePoint := func(id, dims string, pct float64) error {
		_, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
				name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at, scope)
			VALUES (?, ?, ?, ?, '', '', '', 'requirement_coverage_pct', '%', 'number', ?, '', ?, ?, ?, 0, 0, ?, 'run')
			ON CONFLICT (id) DO UPDATE SET value_num = excluded.value_num,
				captured_at = excluded.captured_at, created_at = excluded.created_at`),
			model.InternalRid(id), id, projectID, testRunID, pct, now, dims, dims, now)
		return err
	}
	for _, c := range covs {
		if c.cases <= 0 {
			continue // zero-case requirements are the untested list, not a 0% point
		}
		dimsB, _ := jsonMarshal(map[string]string{"requirement": c.key})
		if err := writePoint("reqcov:"+testRunID+":"+c.id, string(dimsB),
			float64(c.passed)/float64(c.cases)*100.0); err != nil {
			s.log.Warn("requirement coverage snapshot: write", "project", projectID, "err", err.Error())
			return
		}
	}
	dimsB, _ := jsonMarshal(map[string]string{"scope": "project"})
	if err := writePoint("reqcov:"+testRunID+":project", string(dimsB),
		float64(sumPassed)/float64(sumCases)*100.0); err != nil {
		s.log.Warn("requirement coverage snapshot: write aggregate", "project", projectID, "err", err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		s.log.Warn("requirement coverage snapshot: commit", "project", projectID, "err", err.Error())
	}
}
func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func sortedClaimKeys(m map[string]reqClaim) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
