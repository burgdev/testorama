package reports

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/model"
)

// TestRunMeta is the testRun row the report is synthesized from.
type TestRunMeta struct {
	ID          string
	ProjectID   string
	ExternalRef string
	Title       string
	Lifecycle   string // live | finished | closed
	Verdict     string
	CreatedAt   int64
	StartedAt   int64
	EndedAt     int64
	FinishedAt  int64
	ResultSeq   int64
	Total       int64
	Passed      int64
	Failed      int64
	Broken      int64
	Skipped     int64
	Unknown     int64
	Flaky       int64
	// Fail-knowledge snapshot counters (add-run-verdict-known-fails):
	// stored at the finish transition, never rewritten. Verdict above is
	// the PRESENTED verdict derived from them.
	KnownFails int64
	NewFails   int64

	Props map[string]string // testRun properties; per key the last source wins
}

// Live reports whether the testRun still accepts results (live
// re-synthesis: data comes straight from the DB, there is no report cache to
// invalidate — spec 06).
func (m *TestRunMeta) Live() bool { return m.Lifecycle == "live" }

// Prop reads one testRun property ("" when absent).
func (m *TestRunMeta) Prop(key string) string {
	if m == nil || m.Props == nil {
		return ""
	}
	return m.Props[key]
}

// Label is one test_labels row.
type Label struct {
	Name  string
	Value string
}

// AttachmentRow is one attachments-table row for a result.
type AttachmentRow struct {
	ResultID string
	Name     string
	Mime     string
	Size     int64
	Hash     string
	Ref      string // storage key (blobs/<sha256>)
	// Missing: the blobs ledger says the bytes are gone — its row is
	// flagged missing, or the reference is tombstoned and its row was
	// dropped with the object (the sweep's step). Read from the ledger,
	// never probed in storage (openspec fix-storage-trust-registered-
	// blobs, design §6: the truth table). Placeholder, never fabricated.
	Missing bool
	// Sources (openspec fix-attachments-swapped, design R2) holds the source
	// files whose link landed this row under this name: the run's
	// attachment_sources rows for (result, name, hash), each the ref's
	// identity as the adapter wrote it. A row keeps none when it was linked
	// before the table (a run from before), when it is a replaced file's
	// earlier row, or when its ref writes no source row (it names no source,
	// or its name and source pass ingest.AttRefKeyMax): the resolver's third
	// step and the Test body's second rule read that. Folded by store.results
	// once per build, sorted by source.
	Sources []string
}

// ResultRow is one test_results row (attempts included — retries ride along;
// IsLatest marks the attempt the report's tree shows).
type ResultRow struct {
	ID         string
	CaseID     string
	Seq        int64
	Status     string
	Name       string
	FullName   string
	Stage      string
	Message    string
	Trace      string
	StartMs    int64
	StopMs     int64
	DurationMs int64
	RetryOf    string
	IsLatest   bool
	Flaky      bool
	HistoryID  string
	CreatedAt  int64

	Parameters string // raw JSON (allure2 parameters)
	// StepsRaw is the STORED steps payload: a zstd frame since storage
	// v2 (legacy rows keep plain JSON) — decode through StepsJSON at
	// detail time only, never during the run-wide load (add-storage-v2:
	// 10.4 MiB of the specimen's test_results was steps_json nobody
	// reads off the detail path).
	StepsRaw []byte
	Links    string // raw JSON (allure2 links)
	// SourceUUID is the result file's own `uuid` field as written (openspec
	// add-allure2-container-ingest, design §4): the key the run's
	// result_containers rows pair on (Snapshot.containers). Empty for a
	// file without one and every non-Allure-2 format.
	SourceUUID string

	CaseName      string
	CaseFullName  string
	CaseStableKey string

	Labels      []Label
	Attachments []AttachmentRow
}

// StepsJSON decodes the stored step tree (transparent to legacy
// plain-JSON rows; undecodable frames surface raw — rendering what is
// there beats fabricating empty steps).
func (r *ResultRow) StepsJSON() string {
	return db.DecompressContentString(r.StepsRaw)
}

// Label returns the first value of a label ("" when absent).
func (r *ResultRow) Label(name string) string {
	for _, l := range r.Labels {
		if l.Name == name && l.Value != "" {
			return l.Value
		}
	}
	return ""
}

// TrendPoint is one prior testRun in the synthesized history (spec 06
// "history synthesis": aggregates are the sanctioned input — counters only,
// nothing fabricated). StartedAt/EndedAt carry the run window for the
// synthesized history-trend points (created_at fallback applied by the
// synthesizer); ReportURL is the run's report.url property when present
// (trend points link out to prior builds' reports, Allure-2 parity).
type TrendPoint struct {
	TestRunID   string
	ExternalRef string
	Title       string
	Branch      string
	CreatedAt   int64
	StartedAt   int64
	EndedAt     int64
	ReportURL   string
	Total       int64
	Passed      int64
	Failed      int64
	Broken      int64
	Skipped     int64
	Unknown     int64
}

// MetricRef is one extracted metric a result carried into the metrics
// table (add-metric-history): the tier-2 shell augmentation and the UI's
// result pane read these to offer series links + sparklines WITHOUT
// touching attachment blobs — the refs survive raw pruning.
type MetricRef struct {
	ResultID string `json:"-"`
	Name     string `json:"name"`
	Unit     string `json:"unit,omitempty"`
	Type     string `json:"type"`
}

// metricsForTestRun lists the distinct metric refs per result for one
// testRun (one indexed read — ix_metric_rows_testrun; the extraction hook
// wrote them at ingest, pruning never touches this table).
func (st *store) metricsForTestRun(ctx context.Context, testRun string) (map[string][]MetricRef, error) {
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT DISTINCT result_id, name, unit, type
		FROM metric_rows WHERE testrun_id = ?`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load metric refs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]MetricRef{}
	for rows.Next() {
		var m MetricRef
		if err := rows.Scan(&m.ResultID, &m.Name, &m.Unit, &m.Type); err != nil {
			return nil, fmt.Errorf("reports: scan metric ref: %w", err)
		}
		out[m.ResultID] = append(out[m.ResultID], m)
	}
	for _, ms := range out {
		sort.Slice(ms, func(i, j int) bool { return ms[i].Name < ms[j].Name })
	}
	return out, rows.Err()
}

// CaseHistoryItem is a case's latest result in some testRun (drives the
// per-result history view). RunCreatedAt is the owning run's created_at —
// the run-level fallback timestamp for entries whose result rows carry no
// start (the vendored viewer's History tab derives every date from
// stop/start+duration and renders "Unknown date" without them).
type CaseHistoryItem struct {
	CaseID       string
	ResultID     string
	TestRunID    string
	Status       string
	DurationMs   int64
	StartMs      int64
	StopMs       int64
	CreatedAt    int64
	RunCreatedAt int64
}

// store is the read-only data plane of the synthesizer (queries mirror the
// query package's hand-SQL style; SQLite/Postgres portable via Rebind).
type store struct {
	db *db.DB
}

// ErrTestRunNotFound marks a missing (or foreign-project) testRun.
var ErrTestRunNotFound = errors.New("reports: testRun not found")

// loadTestRun reads the testRun row plus properties. project narrows the
// lookup when non-empty ("" = resolve by id alone — the testrun report mount
// carries no project segment; the resolved project feeds the guard).
func (st *store) loadTestRun(ctx context.Context, project, testRun string) (*TestRunMeta, error) {
	var m TestRunMeta
	var ext, title, verdict sql.NullString
	var started, ended, finished sql.NullInt64
	where := "id = ?"
	args := []any{testRun}
	if project != "" {
		where = "id = ? AND project_id = ?"
		args = append(args, project)
	}
	err := st.db.Read.QueryRowContext(ctx, st.db.Rebind(`
		SELECT id, project_id, external_ref, title, lifecycle, verdict,
		       created_at, started_at, ended_at, finished_at, result_seq,
		       cnt_total, cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_flaky,
		       cnt_known_fails, cnt_new_fails
		FROM testruns WHERE `+where), args...).Scan(
		&m.ID, &m.ProjectID, &ext, &title, &m.Lifecycle, &verdict,
		&m.CreatedAt, &started, &ended, &finished, &m.ResultSeq,
		&m.Total, &m.Passed, &m.Failed, &m.Broken, &m.Skipped, &m.Unknown, &m.Flaky,
		&m.KnownFails, &m.NewFails)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTestRunNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("reports: load testRun: %w", err)
	}
	m.ExternalRef, m.Title = ext.String, title.String
	// Verdict is the PRESENTED verdict (failed | unstable | passed |
	// no-results) from the stored coarse verdict + fail counters — same
	// mapping as every read surface (model.PresentedVerdict,
	// add-run-verdict-known-fails; no-results from fix-honest-verdicts).
	m.Verdict = model.PresentedVerdict(verdict.String, m.NewFails, m.KnownFails, m.Total)
	m.StartedAt, m.EndedAt, m.FinishedAt = started.Int64, ended.Int64, finished.Int64

	// Properties: per key the LAST source wins (same rule as the query
	// package's testRun detail).
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(
		`SELECT key, value FROM testrun_properties WHERE testrun_id = ? ORDER BY key, source`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load testRun props: %w", err)
	}
	defer func() { _ = rows.Close() }()
	m.Props = map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("reports: scan testRun prop: %w", err)
		}
		m.Props[k] = v
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reports: testRun props: %w", err)
	}
	return &m, nil
}

// testRunProjectID is the viewer guard's cheap read: the owning project from
// one indexed row — no results/props/aggregates scan. A missing (or
// foreign-project) testRun is ErrTestRunNotFound, the same no-oracle miss a
// full Build produces.
func (st *store) testRunProjectID(ctx context.Context, testRun string) (string, error) {
	var project string
	err := st.db.Read.QueryRowContext(ctx, st.db.Rebind(
		`SELECT project_id FROM testruns WHERE id = ?`), testRun).Scan(&project)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrTestRunNotFound
	}
	if err != nil {
		return "", fmt.Errorf("reports: load testRun project: %w", err)
	}
	return project, nil
}

// results loads every result row of the testRun (attempts + latest) with
// labels and attachment rows attached.
func (st *store) results(ctx context.Context, testRun string) ([]ResultRow, error) {
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT r.id, r.case_id, r.seq, r.status, r.name, r.full_name, r.stage, r.message, r.trace,
		       r.start_ms, r.stop_ms, r.duration_ms, r.retry_of, r.is_latest, r.flaky, r.history_id,
		       r.parameters_json, r.steps_json, r.links_json, r.created_at, r.source_uuid,
		       c.full_name, c.stable_key, c.name
		FROM test_results r
		JOIN test_cases c ON c.id = r.case_id
		WHERE r.testrun_id = ? AND r.hidden = 0
		ORDER BY r.seq`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load results: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ResultRow
	byID := map[string]int{}
	for rows.Next() {
		var r ResultRow
		var latest int
		if err := rows.Scan(&r.ID, &r.CaseID, &r.Seq, &r.Status, &r.Name, &r.FullName, &r.Stage,
			&r.Message, &r.Trace, &r.StartMs, &r.StopMs, &r.DurationMs, &r.RetryOf, &latest,
			&r.Flaky, &r.HistoryID, &r.Parameters, &r.StepsRaw, &r.Links, &r.CreatedAt, &r.SourceUUID,
			&r.CaseFullName, &r.CaseStableKey, &r.CaseName); err != nil {
			return nil, fmt.Errorf("reports: scan result: %w", err)
		}
		r.IsLatest = latest == 1
		byID[r.ID] = len(out)
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reports: results: %w", err)
	}
	if len(out) == 0 {
		return out, nil
	}

	// Storage v2: the dictionary join (run results → rid pairs →
	// dictionary rowid), ORDER BY keeping the reader's stable pair
	// order on TEXT value.
	labelRows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT r.id, lv.kind, lv.value
		FROM test_results r
		JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = ?
		ORDER BY r.id, lv.kind, lv.value`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load labels: %w", err)
	}
	defer func() { _ = labelRows.Close() }()
	for labelRows.Next() {
		var rid, name, value string
		if err := labelRows.Scan(&rid, &name, &value); err != nil {
			return nil, fmt.Errorf("reports: scan label: %w", err)
		}
		if i, ok := byID[rid]; ok {
			out[i].Labels = append(out[i].Labels, Label{Name: name, Value: value})
		}
	}
	if err := labelRows.Err(); err != nil {
		return nil, fmt.Errorf("reports: labels: %w", err)
	}

	// The ledger's answer rides the row (one left join on the ledger's
	// primary key): the truth table of design §6 — a live reference is
	// missed when its row is flagged; a tombstoned reference is missed
	// when its row is gone (the sweep drops it with the object) or
	// flagged, and not while its row stands (the bytes are alive, kept by
	// another ref or awaiting the sweep). No storage request.
	//
	// THE PACK RULES (openspec add-ingest-batch-packs, design §6): a live
	// attachment whose row names a member of a FLAGGED PACK is missed (the
	// pack's flag is the ledger flag's sibling: a primary-key probe per
	// row through the member index, no request on the pack); a TOMBSTONED
	// packed attachment is missed from its tombstone — its bytes cannot be
	// reclaimed alone and leave with the pack, so the placeholder is the
	// honest answer where a blob's grace window is not.
	attRows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT a.result_id, a.name, a.mime, a.size, a.hash, a.ref,
		       CASE WHEN b.missing_at > 0 THEN 1 ELSE 0 END,
		       CASE WHEN a.deleted_at IS NOT NULL AND (b.hash IS NULL OR a.ref LIKE 'p/%/packs/%') THEN 1 ELSE 0 END,
		       CASE WHEN a.deleted_at IS NULL AND a.ref IN (`+flaggedPackMemberRefsSQL+`) THEN 1 ELSE 0 END
		FROM attachments a
		LEFT JOIN blobs b ON b.org_id = a.org_id AND b.hash = a.hash
		WHERE a.testrun_id = ?
		ORDER BY a.result_id, a.name, a.hash`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load attachments: %w", err)
	}
	defer func() { _ = attRows.Close() }()
	for attRows.Next() {
		var a AttachmentRow
		var flagged, dropped, packFlagged int
		if err := attRows.Scan(&a.ResultID, &a.Name, &a.Mime, &a.Size, &a.Hash, &a.Ref, &flagged, &dropped, &packFlagged); err != nil {
			return nil, fmt.Errorf("reports: scan attachment: %w", err)
		}
		a.Missing = flagged == 1 || dropped == 1 || packFlagged == 1
		// Serving transparency (add-metric-history): the +metrics MIME
		// marker survives verbatim in the DB (its job is ingest-side carrier
		// detection); the synthesized viewer data presents the base type so
		// the vendored viewer (prefix-matches text/, exact-matches
		// application/json) renders metric attachments exactly like any
		// other CSV/JSON.
		a.Mime = metrics.NormalizeServeMime(a.Mime)
		if i, ok := byID[a.ResultID]; ok {
			out[i].Attachments = append(out[i].Attachments, a)
		}
	}
	if err := attRows.Err(); err != nil {
		return nil, fmt.Errorf("reports: attachments: %w", err)
	}

	// A REF KEEPS ITS FILE (openspec fix-attachments-swapped, design R2):
	// the run's attachment_sources rows, read once beside the attachments
	// and folded into the row they name (result, name and hash): the
	// sources whose link landed those bytes under that name. A run from
	// before the table answers none, and such a row keeps none: the
	// resolver answers it as the base did. Ordered, so the fold is
	// deterministic.
	srcRows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT result_id, name, hash, source FROM attachment_sources
		WHERE testrun_id = ?
		ORDER BY result_id, name, hash, source`), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load attachment sources: %w", err)
	}
	defer func() { _ = srcRows.Close() }()
	rowAt := make(map[attKey]*AttachmentRow)
	for i := range out {
		for j := range out[i].Attachments {
			a := &out[i].Attachments[j]
			rowAt[attKey{result: a.ResultID, name: a.Name, hash: a.Hash}] = a
		}
	}
	for srcRows.Next() {
		var k attKey
		var source string
		if err := srcRows.Scan(&k.result, &k.name, &k.hash, &source); err != nil {
			return nil, fmt.Errorf("reports: scan attachment source: %w", err)
		}
		if a, ok := rowAt[k]; ok {
			a.Sources = append(a.Sources, source)
		}
	}
	if err := srcRows.Err(); err != nil {
		return nil, fmt.Errorf("reports: attachment sources: %w", err)
	}
	return out, nil
}

// attKey names one attachments row of a run: its result, name and hash
// (the table's UNIQUE key): the row a ref's source names.
type attKey struct {
	result, name, hash string
}

// priorTestRuns loads the project's recent testRuns (candidate trend points;
// the synthesizer filters them per the history policy). limit bounds the scan
// (newest first).
func (st *store) priorTestRuns(ctx context.Context, project, excludeID string, limit int) ([]TrendPoint, error) {
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT l.id, COALESCE(l.external_ref, ''), COALESCE(l.title, ''), l.created_at,
		       COALESCE(l.started_at, 0), COALESCE(l.ended_at, 0),
		       l.cnt_total, l.cnt_passed, l.cnt_failed, l.cnt_broken, l.cnt_skipped, l.cnt_unknown,
		       COALESCE((SELECT p.value FROM testrun_properties p
		                 WHERE p.testrun_id = l.id AND p.key = 'branch'
		                 ORDER BY p.source DESC LIMIT 1), ''),
		       COALESCE((SELECT p.value FROM testrun_properties p
		                 WHERE p.testrun_id = l.id AND p.key = 'report.url'
		                 ORDER BY p.source DESC LIMIT 1), '')
		FROM testruns l
		WHERE l.project_id = ? AND l.id != ? AND l.cnt_total > 0 AND l.hidden = 0
		ORDER BY l.created_at DESC
		LIMIT ?`), project, excludeID, limit)
	if err != nil {
		return nil, fmt.Errorf("reports: load prior testRuns: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []TrendPoint
	for rows.Next() {
		var t TrendPoint
		if err := rows.Scan(&t.TestRunID, &t.ExternalRef, &t.Title, &t.CreatedAt,
			&t.StartedAt, &t.EndedAt,
			&t.Total, &t.Passed, &t.Failed, &t.Broken, &t.Skipped, &t.Unknown, &t.Branch, &t.ReportURL); err != nil {
			return nil, fmt.Errorf("reports: scan prior testRun: %w", err)
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reports: prior testRuns: %w", err)
	}
	return out, nil
}

// caseHistory loads, for each of caseIDs, the latest result of every testRun
// the case appeared in (newest first, bounded) — the per-result history view.
func (st *store) caseHistory(ctx context.Context, caseIDs []string, perCase int) (map[string][]CaseHistoryItem, error) {
	out := map[string][]CaseHistoryItem{}
	if len(caseIDs) == 0 {
		return out, nil
	}
	ph := make([]string, len(caseIDs))
	args := make([]any, len(caseIDs))
	for i, id := range caseIDs {
		ph[i] = "?"
		args[i] = id
	}
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT r.case_id, r.id, r.testrun_id, r.status, r.duration_ms, r.start_ms, r.stop_ms,
		       r.created_at, l.created_at
		FROM test_results r
		JOIN testruns l ON l.id = r.testrun_id
		WHERE r.is_latest = 1 AND r.hidden = 0 AND l.hidden = 0 AND r.case_id IN (`+strings.Join(ph, ",")+`)
		ORDER BY r.created_at DESC`), args...)
	if err != nil {
		return nil, fmt.Errorf("reports: load case history: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var it CaseHistoryItem
		if err := rows.Scan(&it.CaseID, &it.ResultID, &it.TestRunID, &it.Status,
			&it.DurationMs, &it.StartMs, &it.StopMs, &it.CreatedAt, &it.RunCreatedAt); err != nil {
			return nil, fmt.Errorf("reports: scan case history: %w", err)
		}
		if len(out[it.CaseID]) < perCase {
			out[it.CaseID] = append(out[it.CaseID], it)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reports: case history: %w", err)
	}
	return out, nil
}

// statsVersion is the case-stats freshness stamp for the ETag (spec 06:
// ETag from testRun counters + case-stats hash).
func (st *store) statsVersion(ctx context.Context, testRun string) (int64, error) {
	var v sql.NullInt64
	err := st.db.Read.QueryRowContext(ctx, st.db.Rebind(`
		SELECT MAX(u.updated_at) FROM case_aggregates u
		WHERE u.case_id IN (SELECT case_id FROM test_results WHERE testrun_id = ?)`), testRun).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("reports: stats version: %w", err)
	}
	return v.Int64, nil
}

// attStamp is the attachment freshness input for the ETag/memo (add-ui-
// complete fix): (row count, max stored_at) over the testRun's attachment
// rows, and the run's FLAGGED SET (fix-storage-trust-registered-blobs,
// design §6). Attachment linkage does NOT move testRun counters or
// result_seq — a result's declared ref links to a blob that arrives in a
// LATER batch (spec 02/05 out-of-order tolerance) — so without this input
// a memoized snapshot would keep serving stale attachment lists (and
// stale missed flags) forever. One cheap aggregate per freshness check.
//
// The flagged set moves the stamp when a flag is set or cleared after a
// cached build (the next fetch rebuilds and `missed` follows the ledger).
// It costs no join while nothing is flagged: the flagged rows are few, so
// the partial index ix_blobs_missing answers "is anything flagged?" and
// the run's attachments are joined against it only then. The flag digest
// is over the sorted (hash, missing_at) pairs — a flag moved between two
// rows, set and cleared, never collides with an earlier set.
//
// The run's TOMBSTONES ride the stamp too (add-ingest-batch-packs, design
// §6: a tombstoned packed attachment is missed from its tombstone): a
// reference tombstoned after a cached build moves it, so the next fetch
// rebuilds and `missed` follows the tombstone — no read and no sweep
// needed, the condition the landing read found the memo serving stale. A
// blob reference's tombstone rebuilds to its standing answer (its row
// stands: not missed) once, per tombstone. The count and the newest
// deleted_at are the input: a tombstone moves one of them, and no door
// un-tombstones.
//
// The run's ATTACHMENT_SOURCES ride it too (openspec
// fix-attachments-swapped, design R4): a ref linked again moves to other
// bytes with NO new attachments row (the insert is a no-op on the table's
// UNIQUE key), so without them a memoized snapshot would keep serving the
// ref's earlier file. Their count and newest stored_at are two scalar
// subqueries beside the attachments aggregate (one round trip; each rides
// ix_attachment_sources_run), folded into `flags` BEFORE the early answer
// for an instance with nothing flagged, so every path carries them. A run
// with no source row keeps its flags, and so its ETag, byte for byte.
func (st *store) attStamp(ctx context.Context, testRun string) (count, maxStored int64, flags string, err error) {
	var c, max, tombN, tombMax, srcN, srcMax sql.NullInt64
	err = st.db.Read.QueryRowContext(ctx, st.db.Rebind(`
		SELECT COUNT(*), MAX(stored_at), COUNT(deleted_at), MAX(deleted_at),
		       (SELECT COUNT(*) FROM attachment_sources WHERE testrun_id = ?),
		       (SELECT MAX(stored_at) FROM attachment_sources WHERE testrun_id = ?)
		FROM attachments WHERE testrun_id = ?`), testRun, testRun, testRun).
		Scan(&c, &max, &tombN, &tombMax, &srcN, &srcMax)
	if err != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp: %w", err)
	}
	flags = "-"
	if tombN.Int64 > 0 {
		flags = fmt.Sprintf("t%d:%d", tombN.Int64, tombMax.Int64)
	}
	if srcN.Int64 > 0 {
		if flags != "-" {
			flags += ":"
		}
		flags += fmt.Sprintf("s%d:%d", srcN.Int64, srcMax.Int64)
	}
	var any int
	err = st.db.Read.QueryRowContext(ctx, st.db.Rebind(
		`SELECT 1 WHERE EXISTS (SELECT 1 FROM blobs WHERE missing_at > 0)
		   OR EXISTS (SELECT 1 FROM raw_packs WHERE missing_at > 0) LIMIT 1`)).Scan(&any)
	if errors.Is(err, sql.ErrNoRows) {
		return c.Int64, max.Int64, flags, nil // nothing flagged anywhere: no join
	}
	if err != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp (flag scan): %w", err)
	}
	// The run's flagged-PACK set rides the stamp too (add-ingest-batch-
	// packs): a pack flagged or cleared after a cached build moves it, so
	// the next fetch rebuilds and `missed` follows the pack's row.
	prows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(
		`SELECT p.storage_key, p.missing_at FROM raw_packs p
		 WHERE p.testrun_id = ? AND p.missing_at > 0
		 ORDER BY p.storage_key`), testRun)
	if err != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged packs): %w", err)
	}
	defer func() { _ = prows.Close() }()
	packFlags := ""
	for prows.Next() {
		var key string
		var at int64
		if serr := prows.Scan(&key, &at); serr != nil {
			return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged packs): %w", serr)
		}
		packFlags += fmt.Sprintf("%s:%d\n", key, at)
	}
	if rerr := prows.Err(); rerr != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged packs): %w", rerr)
	}
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(`
		SELECT a.hash, b.missing_at FROM attachments a
		JOIN blobs b ON b.org_id = a.org_id AND b.hash = a.hash
		WHERE a.testrun_id = ? AND b.missing_at > 0
		ORDER BY a.hash`), testRun)
	if err != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged set): %w", err)
	}
	defer func() { _ = rows.Close() }()
	h := sha256.New()
	for rows.Next() {
		var hash string
		var at int64
		if serr := rows.Scan(&hash, &at); serr != nil {
			return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged set): %w", serr)
		}
		fmt.Fprintf(h, "%s:%d\n", hash, at)
	}
	if rerr := rows.Err(); rerr != nil {
		return 0, 0, "", fmt.Errorf("reports: attachment stamp (flagged set): %w", rerr)
	}
	if len(packFlags) > 0 {
		fmt.Fprint(h, packFlags)
	}
	digest := hex.EncodeToString(h.Sum(nil))[:16]
	if flags == "-" {
		flags = digest
	} else {
		flags = flags + ":" + digest
	}
	return c.Int64, max.Int64, flags, nil
}

// flaggedPackMemberRefsSQL selects the refs of every member of every
// flagged pack: a live attachments row naming one is missed (design §6).
const flaggedPackMemberRefsSQL = `(SELECT p.storage_key || '/' || m.hash FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id WHERE p.missing_at != 0)`

// containerFixtures is one landed container version's entries, decoded:
// the befores and the afters as the adapter wrote them — the stage shape
// convStageList converts (name, status, statusDetails, steps, attachments,
// start, stop; openspec add-allure2-container-ingest, design §9).
type containerFixtures struct {
	Befores []map[string]any
	Afters  []map[string]any
}

// containers loads the run's result_containers rows in ONE query per
// snapshot (design §9 THE READ), in the registry's order (the landing
// time, then the file name) so the merge's document order is the
// registry's, grouped by the child uuid they pair: a result's rows are containers[r.SourceUUID]. The stored
// arrays are compressed-content frames (the steps_json codec): decode
// transparently, tolerate a legacy plain-JSON row.
func (st *store) containers(ctx context.Context, testRun string) (map[string][]*containerFixtures, error) {
	rows, err := st.db.Read.QueryContext(ctx, st.db.Rebind(db.ResultContainersForRun()), testRun)
	if err != nil {
		return nil, fmt.Errorf("reports: load containers: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]*containerFixtures{}
	for rows.Next() {
		var child string
		var befores, afters []byte
		if err := rows.Scan(&child, &befores, &afters); err != nil {
			return nil, fmt.Errorf("reports: scan container: %w", err)
		}
		c := &containerFixtures{}
		if b, ok := db.DecompressContent(befores); ok {
			_ = json.Unmarshal(b, &c.Befores) // an undecodable array reads as no entries
		}
		if a, ok := db.DecompressContent(afters); ok {
			_ = json.Unmarshal(a, &c.Afters)
		}
		out[child] = append(out[child], c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("reports: containers: %w", err)
	}
	return out, nil
}

// containerStamp is the run's container-rows half of the freshness stamp
// (openspec add-allure2-container-ingest, design §9 THE STAMP): the
// count and the newest created_at over the run's result_containers — one
// aggregate through the (testrun_id, …) index's prefix, as attStamp's
// inputs ride. A container's batch moves no counter and no result_seq,
// so without this input the memoized SnapshotFor and the document's ETag
// would serve the pre-container snapshot after a late or changed
// container (a replacement writes new rows: the newest created_at moves;
// a no-op writes none: nothing moves).
func (st *store) containerStamp(ctx context.Context, testRun string) (count, maxCreated int64, err error) {
	var c, mx sql.NullInt64
	err = st.db.Read.QueryRowContext(ctx, st.db.Rebind(db.ContainerStamp()), testRun).Scan(&c, &mx)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("reports: container stamp: %w", err)
	}
	return c.Int64, mx.Int64, nil
}

// attachmentByHash reads one attachment row by blob hash (live lookup —
// no memo; the attachment URL answers from current DB+storage state, so
// late-arriving blobs serve immediately).
func (st *store) attachmentByHash(ctx context.Context, testRun, hash string) (AttachmentRow, bool) {
	var a AttachmentRow
	err := st.db.Read.QueryRowContext(ctx, st.db.Rebind(`
		SELECT name, mime, size, hash, ref FROM attachments
		WHERE testrun_id = ? AND hash = ? LIMIT 1`), testRun, hash).
		Scan(&a.Name, &a.Mime, &a.Size, &a.Hash, &a.Ref)
	if err != nil {
		return a, false
	}
	a.Mime = metrics.NormalizeServeMime(a.Mime)
	return a, true
}

// sortedKeys is the deterministic map-iteration helper for stable JSON.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
