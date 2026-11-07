package metrics

// perf.go — Allure 3 performance-metric files (openspec add-perf-metrics
// slice 1; allurereport.org/docs/performance-metrics): run-level numeric
// measurements from the results directory.
//
//   - Files: any *-perf.json, or performance.json, next to the result
//     files. Each is a JSON array of {id, key, value, start, stop}:
//     id = the measured object (page, endpoint — keep it stable across
//     runs), key = the metric name (aggregated per key in the report),
//     value = the measurement, start/stop = Unix-ms timestamps.
//   - STRICT parse per the doc: ALL fields required; a measurement with
//     a missing (or null) field, a non-numeric value, or a timestamp
//     outside the int64 Unix-ms range (the float→int64 conversion is
//     implementation-defined garbage there) is IGNORED and counted —
//     never fatal, never a quarantine (there is nothing else in the
//     file to corrupt; the whole file rides raw storage).
//   - Storage: RUN-ANCHORED rows — result_id/case_id '' + scope 'run'
//     (the requirement_coverage_pct anchoring, now first-class), the
//     object id as the series identity, key -> name, value, start/stop.
//     Series = ('' case, name, {"id": object}) so Delta/Trend and the
//     existing charts/history queries cover both scopes with no fork.
//   - Per-run summaries generalize to per-(scope, identity, name): run
//     rows summarize through the SAME recomputeSummary — per (object,
//     key) min/max/mean/p95 within the run; the run surface aggregates
//     those per key (average-per-key-per-run — exactly what Allure
//     saves into history).
//   - Declared carriers: a perf file name is an unambiguous declaration
//     (like the long-CSV reserved header), so perf extraction runs in
//     BOTH auto and strict modes; off stays off.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// Series scopes: a row anchors to a result's case ('case') or to the
// testRun itself ('run').
const (
	ScopeCase string = "case"
	ScopeRun  string = "run"
)

// scopeOf derives a tuple's scope from its case id — ” is the
// run-anchored sentinel (see 00018).
func scopeOf(caseID string) string {
	if caseID == "" {
		return ScopeRun
	}
	return ScopeCase
}

// IsPerfFileName reports whether name (a base file name) is an Allure 3
// performance-metric file: *-perf.json or performance.json.
func IsPerfFileName(name string) bool {
	return name == "performance.json" || strings.HasSuffix(name, "-perf.json")
}

// PerfMeasurement is one parsed perf-file entry.
type PerfMeasurement struct {
	ID      string  // measured object, stable across runs
	Key     string  // metric name
	Value   float64 // the measurement
	StartMs int64   // Unix-ms start
	StopMs  int64   // Unix-ms stop
}

// perfIdentity is the canonical series identity of one measured object.
func perfIdentity(objectID string) string {
	b, err := json.Marshal(map[string]string{"id": objectID}) // sorted keys
	if err != nil {
		return "{}"
	}
	return string(b)
}

// ParsePerfFile parses one perf file strictly per the doc. File-level
// failures (not JSON, not an array) return an error; entry-level
// problems (missing/null fields, non-numeric value, empty id/key) are
// ignored and counted in the second return value — the import report's
// "ignored, never fatal" convention.
func ParsePerfFile(data []byte) ([]PerfMeasurement, int, error) {
	var entries []json.RawMessage
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, 0, fmt.Errorf("perf: not a JSON array: %w", err)
	}
	out := make([]PerfMeasurement, 0, len(entries))
	ignored := 0
	get := func(m map[string]json.RawMessage, k string) (json.RawMessage, bool) {
		v, ok := m[k]
		if !ok || string(v) == "null" {
			return nil, false // absent or null = missing
		}
		return v, true
	}
	for _, raw := range entries {
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil {
			ignored++ // entry is not an object — ignored, never fatal
			continue
		}
		idRaw, ok1 := get(m, "id")
		keyRaw, ok2 := get(m, "key")
		valRaw, ok3 := get(m, "value")
		startRaw, ok4 := get(m, "start")
		stopRaw, ok5 := get(m, "stop")
		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
			ignored++
			continue
		}
		var id, key string
		var value float64
		var start, stop float64
		if json.Unmarshal(idRaw, &id) != nil || id == "" ||
			json.Unmarshal(keyRaw, &key) != nil || key == "" ||
			json.Unmarshal(valRaw, &value) != nil || // string/bool/object value: non-numeric, ignored
			json.Unmarshal(startRaw, &start) != nil ||
			json.Unmarshal(stopRaw, &stop) != nil {
			ignored++
			continue
		}
		startMs, okStart := msRound(start)
		stopMs, okStop := msRound(stop)
		if !okStart || !okStop {
			ignored++ // absurd timestamps (out of int64 ms-since-epoch), counted
			continue
		}
		out = append(out, PerfMeasurement{
			ID: id, Key: key, Value: value,
			StartMs: startMs, StopMs: stopMs,
		})
	}
	return out, ignored, nil
}

// msRound rounds a parsed Unix-ms number to an integer timestamp (the
// doc types start/stop as number; fractional ms round half away from
// zero — same convention as captured_at offsets in extract.go). Values
// outside the int64 range (or NaN/Inf — start/stop are ms-since-epoch,
// and the float→int64 conversion there is implementation-defined
// garbage) are REJECTED with false; the caller ignores and counts the
// entry, never fails the file.
func msRound(v float64) (int64, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) ||
		v >= float64(math.MaxInt64) || v < float64(math.MinInt64) {
		return 0, false
	}
	if v > 0 {
		return int64(v + 0.5), true
	}
	return int64(v - 0.5), true
}

// PerfFile is one stored perf file handed to extraction (source = the
// file's name within the testRun, the raw bytes verbatim).
type PerfFile struct {
	Source  string
	Content []byte
}

// parsedPerf is one file's parse outcome.
type parsedPerf struct {
	source string
	ms     []PerfMeasurement
}

// ExtractPerf stores one batch's perf files as run-anchored metric rows
// under the project toggle (auto | strict — perf file names are declared
// carriers; off extracts nothing). Best-effort by the extraction
// contract: parse failures and DB hiccups log and skip, never fail an
// upload. Idempotent: rows carry deterministic ids and each file's
// prior rows are deleted first, so a re-import of the same content
// converges to the same state (no-op).
func (x *Extractor) ExtractPerf(ctx context.Context, projectID, testRunID string, files []PerfFile) {
	if len(files) == 0 {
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

	var batch []parsedPerf
	newSeries := map[seriesKey]bool{}
	for _, f := range files {
		ms, ignored, perr := ParsePerfFile(f.Content)
		if perr != nil {
			x.log.Warn("metrics: perf file not parseable — skipped",
				"project", projectID, "testrun", testRunID, "file", f.Source, "err", perr.Error())
			continue
		}
		if ignored > 0 {
			x.log.Info("metrics: perf file carried ignored measurements",
				"project", projectID, "testrun", testRunID, "file", f.Source, "ignored", ignored)
		}
		// A valid file with ZERO measurements still rides the batch: a
		// re-import that emptied the file (or whose entries all dropped)
		// must DELETE the file's prior rows — leaving them would freeze
		// the old measurements as ghosts (summaries sweep in recompute).
		for _, m := range ms {
			newSeries[seriesKey{"", m.Key, perfIdentity(m.ID)}] = true
		}
		batch = append(batch, parsedPerf{source: f.Source, ms: ms})
	}
	if len(batch) == 0 {
		return
	}

	// Cardinality cap: perf series are user data and count normally
	// (only requirement-coverage snapshots bypass admission).
	dropped := x.admitSeries(ctx, projectID, newSeries)
	if len(dropped) > 0 {
		x.log.Warn("metrics: cardinality cap reached — new perf series dropped",
			"project", projectID, "cap", x.cap, "dropped", len(dropped))
		for i := range batch {
			kept := batch[i].ms[:0]
			for _, m := range batch[i].ms {
				if !dropped[seriesKey{"", m.Key, perfIdentity(m.ID)}] {
					kept = append(kept, m)
				}
			}
			batch[i].ms = kept
		}
	}

	tx, terr := x.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		x.log.Error("metrics: perf tx", "err", terr.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	q := func(s string) string { return x.db.Rebind(s) }
	now := time.Now().UnixMilli()
	affected := map[summaryKey]bool{}

	for _, b := range batch {
		// Idempotent re-import: the same file's prior rows converge.
		priorNames, perr := distinctRunNames(ctx, tx, q,
			`SELECT DISTINCT name FROM metric_rows WHERE testrun_id = ? AND scope = 'run' AND attachment = ?`,
			testRunID, b.source)
		if perr != nil {
			x.log.Error("metrics: perf prior rows select", "err", perr.Error())
			return
		}
		if _, err := tx.ExecContext(ctx, q(
			`DELETE FROM metric_rows WHERE testrun_id = ? AND scope = 'run' AND attachment = ?`),
			testRunID, b.source); err != nil {
			x.log.Error("metrics: delete prior perf rows", "err", err.Error())
			return
		}
		for _, n := range priorNames {
			affected[summaryKey{testRunID, "", n}] = true
		}
		for idx, m := range b.ms {
			identity := perfIdentity(m.ID)
			rowId := rowID(testRunID, "", b.source, m.Key, m.StartMs, idx)
			if _, err := tx.ExecContext(ctx, q(`
				INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
					name, unit, type, value_num, value_str, captured_at, dims_json, identity_json,
					dense, quarantine, created_at, scope, stop_at)
				VALUES (?, ?, ?, ?, '', '', ?, ?, '', 'number', ?, '', ?, ?, ?, 0, 0, ?, 'run', ?)`),
				model.InternalRid(rowId), rowId,
				projectID, testRunID, b.source,
				m.Key, m.Value, m.StartMs, identity, identity, now, m.StopMs); err != nil {
				x.log.Error("metrics: insert perf row", "err", err.Error())
				return
			}
			affected[summaryKey{testRunID, "", m.Key}] = true
		}
	}

	// Same summary machinery as case scope: per-(identity, name) within
	// the run — for perf rows, per (measured object, key).
	names := make([]string, 0, len(affected))
	for k := range affected {
		names = append(names, k.name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := x.recomputeSummary(ctx, tx, projectID, summaryKey{testRunID, "", name}, now, true); err != nil {
			x.log.Error("metrics: perf summary recompute", "metric", name, "err", err.Error())
			return
		}
	}
	if err := tx.Commit(); err != nil {
		x.log.Error("metrics: perf extract commit", "err", err.Error())
	}
}

// distinctRunNames selects the distinct metric names of one testRun's
// run-anchored rows inside the extract transaction (delete bookkeeping
// for the summary recompute).
func distinctRunNames(ctx context.Context, tx *sql.Tx, rebind func(string) string, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}
