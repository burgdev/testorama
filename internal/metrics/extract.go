package metrics

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// Cardinality cap (mirrors TESTORAMA_CASE_DURATION_CAP): the number of
// distinct series (case x name x identity dims) a project may accumulate.
// New series beyond the cap are dropped-and-logged; existing series keep
// appending — a deliberate change is safe in both directions (the cap only
// gates NEW series; existing ones persist).
const (
	DefaultCardinalityCap = 10_000
	cardinalityCapEnv     = "TESTORAMA_METRICS_CARDINALITY_CAP"
)

// CardinalityCapFromEnv resolves the deployment cap. Invalid values warn
// and keep the default — a typo must not take extraction down.
func CardinalityCapFromEnv(log *slog.Logger) int {
	v := strings.TrimSpace(os.Getenv(cardinalityCapEnv))
	if v == "" {
		return DefaultCardinalityCap
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		if log != nil {
			log.Warn("invalid "+cardinalityCapEnv+", using default",
				"err", err, "value", v, "default", DefaultCardinalityCap)
		}
		return DefaultCardinalityCap
	}
	return n
}

// Attachment is one stored attachment handed to extraction by the ingest
// pipeline (post-store, post-commit — best-effort by contract).
type Attachment struct {
	ResultFile string // the producing result's source filename
	Name       string // attachment display name
	Source     string // attachment file name within the testRun
	Mime       string // declared mime (+metrics marker preserved verbatim)
	Content    []byte
}

// resultCtx is the resolved producing result of one attachment.
type resultCtx struct {
	resultID string
	caseID   string
	startMs  int64
}

// seriesKey identifies one series: case x metric name x identity dims.
type seriesKey struct {
	caseID   string
	name     string
	identity string
}

// summaryKey identifies one per-run summary tuple: testRun x case x name.
type summaryKey struct {
	testRunID string
	caseID    string
	name      string
}

// parsedAtt is one attachment's parse outcome bound to its result context.
type parsedAtt struct {
	att    Attachment
	rc     resultCtx
	points []Point
}

// Extractor runs the post-store extraction pass. Constructed once by the
// ingest service; every method is best-effort (log + skip on failure) —
// extraction NEVER fails an upload; the attachment stays a normal
// attachment (raw bytes committed append-only before extraction runs).
type Extractor struct {
	db  *db.DB
	log *slog.Logger
	cap int
}

// NewExtractor builds an Extractor; log nil = slog.Default().
func NewExtractor(d *db.DB, log *slog.Logger) *Extractor {
	if log == nil {
		log = slog.Default()
	}
	return &Extractor{db: d, log: log, cap: CardinalityCapFromEnv(log)}
}

// Extract processes one batch's stored attachments under the project
// toggle. One transaction covers the whole pass — delete+insert of the
// batch's attachment rows, the testRun-scoped orphan sweep (rows whose
// result was replaced/deleted) and the affected per-run summary
// recomputes — all-or-nothing and idempotent on re-upload (deterministic
// row ids converge to the same state).
func (x *Extractor) Extract(ctx context.Context, projectID, testRunID string, atts []Attachment) {
	if len(atts) == 0 {
		return
	}
	cfg, err := loadConfig(ctx, x.db, projectID)
	if err != nil {
		x.log.Error("metrics: load config", "project", projectID, "err", err.Error())
		return
	}
	if cfg.Mode == ModeOff {
		return
	}

	// Resolve producing results (id, case, start_ms): one read per
	// distinct result file, latest seq wins — mirrors ingest's
	// resultIDForFile. A result that has not landed yet (out-of-order)
	// is skipped; the next batch retries.
	resultFiles := map[string]bool{}
	for _, a := range atts {
		resultFiles[a.ResultFile] = true
	}
	results := make(map[string]resultCtx, len(resultFiles))
	// Fallback anchor for timestamp-less results: the EARLIEST positive
	// start_ms of the batch (min — deterministic under map iteration order;
	// a "first seen" anchor would flip between replays and land the rows
	// on different captured_at / deterministic ids).
	anchor := int64(0)
	for file := range resultFiles {
		rc, rerr := x.resultFor(ctx, testRunID, file)
		if rerr != nil {
			continue
		}
		results[file] = rc
		if rc.startMs > 0 && (anchor == 0 || rc.startMs < anchor) {
			anchor = rc.startMs
		}
	}

	// Parse carriers under the mode.
	identityKeys := cfg.IdentityKeys()
	var batch []parsedAtt
	newSeries := map[seriesKey]bool{}
	for _, a := range atts {
		rc, ok := results[a.ResultFile]
		if !ok {
			continue
		}
		points, _, perr := DetectAndParse(a.Name, a.Mime, a.Content, cfg.Mode)
		if perr != nil {
			// Strict errors: logged, never fatal — the attachment stays a
			// normal attachment and the upload already succeeded.
			x.log.Warn("metrics: extraction failed for attachment",
				"project", projectID, "testrun", testRunID,
				"attachment", a.Source, "err", perr.Error())
			continue
		}
		if points == nil {
			continue // not a metric carrier
		}
		for _, p := range points {
			newSeries[seriesKey{rc.caseID, p.Name, identityJSON(p.Dims, identityKeys)}] = true
		}
		batch = append(batch, parsedAtt{att: a, rc: rc, points: points})
	}
	if len(batch) == 0 {
		return
	}

	// Cardinality cap: admit new series while the cap holds; beyond it,
	// drop-and-log the whole series (existing series keep appending).
	dropped := x.admitSeries(ctx, projectID, newSeries)
	if len(dropped) > 0 {
		x.log.Warn("metrics: cardinality cap reached — new series dropped (drop-and-log; raise "+
			cardinalityCapEnv+" to admit more)",
			"project", projectID, "cap", x.cap, "dropped", len(dropped),
			"example", fmt.Sprintf("%s/%s", firstKey(dropped).name, firstKey(dropped).identity))
		for i := range batch {
			kept := batch[i].points[:0]
			for _, p := range batch[i].points {
				if !dropped[seriesKey{batch[i].rc.caseID, p.Name, identityJSON(p.Dims, identityKeys)}] {
					kept = append(kept, p)
				}
			}
			batch[i].points = kept
		}
	}

	// Unit drift: a series whose incoming unit differs from the stored one
	// stores its rows flagged (quarantine), never silently merged.
	quarantined := x.detectUnitDrift(ctx, batch, identityKeys)

	tx, terr := x.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		x.log.Error("metrics: extract tx", "err", terr.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := func(s string) string { return x.db.Rebind(s) }
	now := time.Now().UnixMilli()
	affected := map[summaryKey]bool{}

	// TestRun-scoped orphan sweep — DENSE rows only: a dense row is an
	// index of its attachment blob and prunes with its result row, whether
	// that result was replaced (a replaced file's vanished extra attempts)
	// or purged by retention/quota. Scalar rows SURVIVE the sweep: history
	// outlives attachments (spec 03) — a retention purge of result rows
	// must not take the forever-lived scalars with it. Replacement
	// convergence for scalars holds via the per-(result, attachment)
	// delete below: a replaced file re-lands on the same deterministic
	// result id (ingest's resultIDFor), so its stale scalars are superseded
	// there. Swept tuples recompute below.
	orphanTuples, serr := distinctTuples(ctx, tx, q,
		`SELECT DISTINCT case_id, name FROM metric_rows WHERE testrun_id = ? AND dense = 1 AND result_id NOT IN
		 (SELECT id FROM test_results WHERE testrun_id = ?)`, testRunID, testRunID)
	if serr != nil {
		x.log.Error("metrics: orphan select", "err", serr.Error())
		return
	}
	if len(orphanTuples) > 0 {
		if _, err := tx.ExecContext(ctx, q(
			`DELETE FROM metric_rows WHERE testrun_id = ? AND dense = 1 AND result_id NOT IN
			 (SELECT id FROM test_results WHERE testrun_id = ?)`), testRunID, testRunID); err != nil {
			x.log.Error("metrics: orphan sweep", "err", err.Error())
			return
		}
		for _, t := range orphanTuples {
			affected[summaryKey{testRunID, t[0], t[1]}] = true
		}
	}

	for i := range batch {
		b := &batch[i]
		// Idempotent re-extraction: same (result, attachment) converges.
		priorTuples, perr := distinctTuples(ctx, tx, q, x.db.Rebind(
			`SELECT DISTINCT case_id, name FROM metric_rows WHERE result_id = ? AND attachment = ?`),
			b.rc.resultID, b.att.Source)
		if perr != nil {
			x.log.Error("metrics: prior rows select", "err", perr.Error())
			return
		}
		if _, err := tx.ExecContext(ctx, q(
			`DELETE FROM metric_rows WHERE result_id = ? AND attachment = ?`),
			b.rc.resultID, b.att.Source); err != nil {
			x.log.Error("metrics: delete prior rows", "err", err.Error())
			return
		}
		for _, t := range priorTuples {
			affected[summaryKey{testRunID, t[0], t[1]}] = true
		}
		for idx, p := range b.points {
			base := b.rc.startMs
			if base <= 0 {
				base = anchor // deterministic stored anchor, never wall-now
			}
			captured := base + int64(math.Round(p.OffsetSec*1000))
			identity := identityJSON(p.Dims, identityKeys)
			if _, err := tx.ExecContext(ctx, q(`
				INSERT INTO metric_rows (id, project_id, testrun_id, result_id, case_id, attachment,
					name, unit, type, value_num, value_str, captured_at, dims_json, identity_json,
					dense, quarantine, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
				rowID(testRunID, b.rc.resultID, b.att.Source, p.Name, captured, idx),
				projectID, testRunID, b.rc.resultID, b.rc.caseID, b.att.Source,
				p.Name, p.Unit, string(p.Type), nullableFloat(p), p.ValueStr,
				captured, dimsJSONOf(p.Dims), identity,
				boolInt(p.Dense), boolInt(quarantined[seriesKey{b.rc.caseID, p.Name, identity}]), now); err != nil {
				x.log.Error("metrics: insert row", "err", err.Error())
				return
			}
			affected[summaryKey{testRunID, b.rc.caseID, p.Name}] = true
		}
	}

	// Recompute per-run summaries for every affected (testRun, case, name)
	// tuple — the reduce-at-ingest sibling of case_aggregates.
	keys := make([]summaryKey, 0, len(affected))
	for k := range affected {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].caseID != keys[j].caseID {
			return keys[i].caseID < keys[j].caseID
		}
		return keys[i].name < keys[j].name
	})
	for _, k := range keys {
		if err := x.recomputeSummary(ctx, tx, projectID, k, now); err != nil {
			x.log.Error("metrics: summary recompute",
				"case", k.caseID, "metric", k.name, "err", err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		x.log.Error("metrics: extract commit", "err", err.Error())
	}
}

// resultFor resolves the latest result row of one result file.
func (x *Extractor) resultFor(ctx context.Context, testRunID, file string) (resultCtx, error) {
	var rc resultCtx
	err := x.db.Read.QueryRowContext(ctx, x.db.Rebind(
		`SELECT id, case_id, start_ms FROM test_results
		 WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`), testRunID, file).
		Scan(&rc.resultID, &rc.caseID, &rc.startMs)
	return rc, err
}

// admitSeries counts the project's existing distinct series (live rows and
// forever-lived summaries — dense rows may already have pruned) and marks
// which of the batch's NEW series are admitted under the cap. Returns the
// DROPPED series set.
//
// Carve-out: requirement coverage snapshots (name
// requirement_coverage_pct, empty case_id — written by ingest's
// SnapshotRequirementCoverage straight into metric_rows) are EXCLUDED
// from the count. They bypass admission by design: they are bounded by
// the requirements table, not by user data, and must never crowd real
// performance series out of the cap. The name+empty-case predicate keeps
// a user series that happens to share the name counted normally.
func (x *Extractor) admitSeries(ctx context.Context, projectID string, incoming map[seriesKey]bool) map[seriesKey]bool {
	const notSnapshot = ` AND NOT (name = 'requirement_coverage_pct' AND case_id = '')`
	var existing int
	err := x.db.Read.QueryRowContext(ctx, x.db.Rebind(`
		SELECT COUNT(*) FROM (
			SELECT DISTINCT case_id, name, identity_json FROM metric_rows WHERE project_id = ?`+notSnapshot+`
			UNION
			SELECT DISTINCT case_id, name, identity_json FROM metric_run_summaries WHERE project_id = ?`+notSnapshot+`
		) t`), projectID, projectID).Scan(&existing)
	if err != nil {
		x.log.Error("metrics: series count", "err", err.Error())
		// Fail-open is deliberate (review F4): a DB error counting series
		// must not take extraction down — worst case is one batch admitted
		// past the cap. The error is logged either way.
		return nil
	}
	budget := x.cap - int(existing)
	dropped := map[seriesKey]bool{}
	// Deterministic admission order (sorted series keys) — same batch, same
	// outcome regardless of map iteration.
	keys := make([]seriesKey, 0, len(incoming))
	for k := range incoming {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].caseID != keys[j].caseID {
			return keys[i].caseID < keys[j].caseID
		}
		if keys[i].name != keys[j].name {
			return keys[i].name < keys[j].name
		}
		return keys[i].identity < keys[j].identity
	})
	for _, k := range keys {
		exists, eerr := x.seriesExists(ctx, k)
		if eerr != nil {
			x.log.Error("metrics: series exists check", "err", eerr.Error())
			continue // fail open for this series
		}
		if exists {
			continue // existing series append regardless of budget
		}
		if budget > 0 {
			budget--
			continue
		}
		dropped[k] = true
	}
	return dropped
}

func (x *Extractor) seriesExists(ctx context.Context, k seriesKey) (bool, error) {
	var one int
	err := x.db.Read.QueryRowContext(ctx, x.db.Rebind(
		`SELECT 1 FROM metric_rows WHERE case_id = ? AND name = ? AND identity_json = ? LIMIT 1`),
		k.caseID, k.name, k.identity).Scan(&one)
	if err == nil {
		return true, nil
	}
	if err != sql.ErrNoRows {
		return false, err
	}
	err = x.db.Read.QueryRowContext(ctx, x.db.Rebind(
		`SELECT 1 FROM metric_run_summaries WHERE case_id = ? AND name = ? AND identity_json = ? LIMIT 1`),
		k.caseID, k.name, k.identity).Scan(&one)
	if err == nil {
		return true, nil
	}
	if err == sql.ErrNoRows {
		return false, nil
	}
	return false, err
}

// detectUnitDrift flags (case, name, identity) series whose incoming unit
// differs from the stored one. Stored units come from live rows AND
// forever-lived summaries.
func (x *Extractor) detectUnitDrift(ctx context.Context, batch []parsedAtt, identityKeys []string) map[seriesKey]bool {
	incoming := map[seriesKey]string{}
	for _, b := range batch {
		for _, p := range b.points {
			k := seriesKey{b.rc.caseID, p.Name, identityJSON(p.Dims, identityKeys)}
			if prev, ok := incoming[k]; !ok || prev == "" {
				incoming[k] = p.Unit
			}
		}
	}
	flagged := map[seriesKey]bool{}
	for k, unit := range incoming {
		if unit == "" {
			continue // unit-less carriers (wide CSV) cannot drift
		}
		existing, ok, err := x.storedUnit(ctx, k)
		if err != nil {
			x.log.Error("metrics: stored unit lookup", "err", err.Error())
			continue
		}
		if ok && existing != "" && existing != unit {
			flagged[k] = true
		}
	}
	return flagged
}

// storedUnit resolves the series' canonical unit: the most recent
// ACCEPTED (non-quarantined) unit among live rows, falling back to the
// forever-lived summaries. quarantine=0 keeps a drifted unit from
// becoming canonical through the row lookup; the summaries fallback is
// clean by construction — recomputeSummary excludes quarantined rows.
func (x *Extractor) storedUnit(ctx context.Context, k seriesKey) (string, bool, error) {
	var unit string
	err := x.db.Read.QueryRowContext(ctx, x.db.Rebind(
		`SELECT unit FROM metric_rows
		 WHERE case_id = ? AND name = ? AND identity_json = ? AND quarantine = 0 AND unit != ''
		 ORDER BY captured_at DESC LIMIT 1`), k.caseID, k.name, k.identity).Scan(&unit)
	if err == nil {
		return unit, true, nil
	}
	if err != sql.ErrNoRows {
		return "", false, err
	}
	err = x.db.Read.QueryRowContext(ctx, x.db.Rebind(
		`SELECT unit FROM metric_run_summaries
		 WHERE case_id = ? AND name = ? AND identity_json = ? AND unit != ''
		 ORDER BY last_at DESC LIMIT 1`), k.caseID, k.name, k.identity).Scan(&unit)
	if err == nil {
		return unit, true, nil
	}
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	return "", false, err
}

// distinctTuples runs a (case_id, name) DISTINCT select inside the extract
// transaction (delete bookkeeping for the summary recompute).
func distinctTuples(ctx context.Context, tx *sql.Tx, rebind func(string) string, query string, args ...any) ([][2]string, error) {
	rows, err := tx.QueryContext(ctx, rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out [][2]string
	for rows.Next() {
		var caseID, name string
		if err := rows.Scan(&caseID, &name); err != nil {
			return nil, err
		}
		out = append(out, [2]string{caseID, name})
	}
	return out, rows.Err()
}

// recomputeSummary rebuilds the per-run summaries of one (testRun, case,
// name) tuple from the stored rows — the same function a future
// rebuild/reconcile path calls. Non-number series keep count + first/last
// only (NULL stats).
func (x *Extractor) recomputeSummary(ctx context.Context, tx *sql.Tx, projectID string, k summaryKey, now int64) error {
	// Quarantined rows never merge into the summaries: drift-flagged
	// points would corrupt the forever-lived min/max/mean/p95 (and taint
	// the canonical-unit lookup through the summaries fallback). They stay
	// raw history, surfaced via the registry's unitConflict.
	//
	// Note: when every row of an identity is quarantined no upsert runs —
	// any prior summary (the canonical-unit record) deliberately stands.
	rows, err := tx.QueryContext(ctx, x.db.Rebind(
		`SELECT unit, type, value_num, captured_at, identity_json FROM metric_rows
		 WHERE testrun_id = ? AND case_id = ? AND name = ? AND quarantine = 0`), k.testRunID, k.caseID, k.name)
	if err != nil {
		return err
	}
	type agg struct {
		unit    string // unit of the LAST point (latest captured_at)
		cnt     int64
		nums    []float64
		firstAt int64
		lastAt  int64
	}
	byIdentity := map[string]*agg{}
	var order []string
	for rows.Next() {
		var unit, typ, identity string
		var value sql.NullFloat64
		var captured int64
		if err := rows.Scan(&unit, &typ, &value, &captured, &identity); err != nil {
			_ = rows.Close()
			return err
		}
		a, ok := byIdentity[identity]
		if !ok {
			a = &agg{}
			byIdentity[identity] = a
			order = append(order, identity)
		}
		a.cnt++
		if a.firstAt == 0 || captured < a.firstAt {
			a.firstAt = captured
		}
		if captured > a.lastAt {
			a.lastAt = captured
			a.unit = unit
		}
		if typ == string(TypeNumber) && value.Valid {
			a.nums = append(a.nums, value.Float64)
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	_ = rows.Close()

	for _, identity := range order {
		a := byIdentity[identity]
		if a.cnt == 0 {
			continue
		}
		sort.Float64s(a.nums)
		var minV, maxV, meanV, p95V sql.NullFloat64
		if len(a.nums) > 0 {
			sum := 0.0
			for _, v := range a.nums {
				sum += v
			}
			minV = sql.NullFloat64{Float64: a.nums[0], Valid: true}
			maxV = sql.NullFloat64{Float64: a.nums[len(a.nums)-1], Valid: true}
			meanV = sql.NullFloat64{Float64: sum / float64(len(a.nums)), Valid: true}
			p95V = sql.NullFloat64{Float64: nearestRank(a.nums, 95), Valid: true}
		}
		if _, err := tx.ExecContext(ctx, x.db.Rebind(`
			INSERT INTO metric_run_summaries (id, project_id, testrun_id, case_id, name, unit,
				identity_json, cnt, min, max, mean, p95, first_at, last_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (testrun_id, case_id, name, identity_json) DO UPDATE SET
				unit = excluded.unit, cnt = excluded.cnt, min = excluded.min, max = excluded.max,
				mean = excluded.mean, p95 = excluded.p95, first_at = excluded.first_at,
				last_at = excluded.last_at, updated_at = excluded.updated_at`),
			summaryID(k.testRunID, k.caseID, k.name, identity), projectID,
			k.testRunID, k.caseID, k.name, a.unit, identity,
			a.cnt, minV, maxV, meanV, p95V, a.firstAt, a.lastAt, now); err != nil {
			return err
		}
	}
	return nil
}

// nearestRank is the nearest-rank percentile over a sorted slice (same
// convention as the case layer's duration percentiles).
func nearestRank(sorted []float64, pct int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(float64(pct) / 100 * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(sorted) {
		rank = len(sorted)
	}
	return sorted[rank-1]
}

func nullableFloat(p Point) sql.NullFloat64 {
	if p.Type == TypeCategorical {
		return sql.NullFloat64{}
	}
	return sql.NullFloat64{Float64: p.ValueNum, Valid: true}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func firstKey(set map[seriesKey]bool) seriesKey {
	for k := range set {
		return k
	}
	return seriesKey{}
}

// Deterministic ids: rows derive from (testRun, result, attachment, metric,
// captured_at, seq), summaries from (testRun, case, name, identity) — a
// re-extraction or rebuild of the same inputs lands on identical ids.
func hash24(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:12])
}

func rowID(testRunID, resultID, att, name string, captured int64, seq int) string {
	return "m" + hash24(fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d\x00%d",
		testRunID, resultID, att, name, captured, seq))
}

func summaryID(testRunID, caseID, name, identity string) string {
	return "ms" + hash24(fmt.Sprintf("%s\x00%s\x00%s\x00%s", testRunID, caseID, name, identity))
}
