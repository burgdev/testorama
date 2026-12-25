package db

// ingestplans.go — add-ingest-batching (opus review fix 2): the
// ingest-path statements whose QUERY PLANS are law live HERE, as shared
// builders — the production callers and the EXPLAIN-asserting tests
// (internal/ingest/att_explain_test.go) render the SAME string, so a
// pin deleted or a shape reshaped fails the suite at EXPLAIN time
// instead of surviving as hand-copied SQL in a test file (the review's
// "tests that can't fail").
//
// The SQLite pins exist because sqlite_stat1 is absent on fresh
// databases (never ANALYZE'd): the planner serves the per-file
// `ORDER BY seq DESC LIMIT 1` shapes off ix_results_testrun
// (testrun_id, seq) to dodge the sort and WALKS the run's rows
// newest-first — ~240× the ix_results_filename cost at the 4000 shape
// (EXPLAIN-verified, the change's growth audit). Postgres keeps its
// own planner (autovacuum ANALYZEs; INDEXED BY is SQLite syntax and
// does not exist there) — the builders render the unpinned statement
// for every non-SQLite dialect.

// sqliteIndexPin renders the dialect-gated INDEXED BY clause: SQLite
// gets the pin, every other dialect gets "" (its planner is trusted).
func sqliteIndexPin(dialect string, index string) string {
	if dialect == DialectSQLite {
		return " INDEXED BY " + index
	}
	return ""
}

// LatestResultIDByFilename is the per-file latest-result probe behind
// tus's resolveLinks (internal/server/tus.go): the id of the run's
// newest row carrying filename.
func LatestResultIDByFilename(dialect string) string {
	return `SELECT id FROM test_results` + sqliteIndexPin(dialect, "ix_results_filename") + `
 WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`
}

// LatestResultCtxByFilename is the per-file latest-result probe behind
// metrics' resultFor (internal/metrics/extract.go): the id, case and
// start_ms of the run's newest row carrying filename.
func LatestResultCtxByFilename(dialect string) string {
	return `SELECT id, case_id, start_ms FROM test_results` + sqliteIndexPin(dialect, "ix_results_filename") + `
 WHERE testrun_id = ? AND filename = ? ORDER BY seq DESC LIMIT 1`
}

// LatestResultsForCases is the retry-chain seed chunk's case-led probe
// (internal/ingest latestResultsForCasesTx): marks is the joined
// bind-placeholder list for the case-id IN set. Unpinned, SQLite
// (stat1 absent) walks ix_results_testrun filtering the case set —
// 34.6µs/row at the 10k shape vs 3.2µs at 600 (growth-audit evidence)
// — so the SQLite render carries the ix_results_case pin.
func LatestResultsForCases(dialect string, marks string) string {
	return `SELECT case_id, id FROM test_results` + sqliteIndexPin(dialect, "ix_results_case") + `
 WHERE testrun_id = ? AND is_latest = 1 AND case_id IN (` + marks + `)
 ORDER BY seq`
}

// ResultIDsForFiles is the resolution map's chunked filename IN-probe
// (internal/ingest resultIDsForFiles): marks is the joined
// bind-placeholder list. Deliberately UNPINNED — the equality shape
// (testrun_id + filename IN) plans through ix_results_filename by
// index shape, and the EXPLAIN test pins that fact; the caller folds
// max-seq per filename in Go.
func ResultIDsForFiles(marks string) string {
	return `SELECT filename, id, seq FROM test_results
 WHERE testrun_id = ? AND filename IN (` + marks + `)`
}

// LandedRefsScan is the run's landed-registry scan (internal/ingest
// runLandedRefsTx): newest-wins is folded in Go, so the statement must
// stay SORT-free — the ORDER BY it dropped forced a TEMP B-TREE over
// the run's whole registry every batch (72ms at the 10k shape).
func LandedRefsScan() string {
	return `SELECT content_hash, version, storage_key, created_at FROM upload_files
 WHERE testrun_id = ? AND status != 'noop'`
}

// RefIndexIncrement is the cached declared-ref index's incremental
// fold probe (internal/ingest refIndexFor): exactly ix_results_testrun
// (testrun_id, seq) — the ONE ingest-path statement for which that
// index is right; the EXPLAIN test pins it.
func RefIndexIncrement() string {
	return `SELECT id, filename, attachments_json, seq FROM test_results
 WHERE testrun_id = ? AND seq > ?`
}

// ResultContainersForChildren is the result batch's orphan-container
// read (internal/ingest commitBatch, the container-first arrival order of
// openspec add-allure2-container-ingest, design §8): the rows naming the
// batch's results' source uuids, ONE statement per chunk. marks is the
// joined bind-placeholder list. Unpinned: the equality shape (testrun_id
// + child_uuid IN) plans through ix_result_containers_child by index
// shape, and the ingest's EXPLAIN test pins that fact.
func ResultContainersForChildren(marks string) string {
	return `SELECT child_uuid, befores_json, afters_json FROM result_containers
 WHERE testrun_id = ? AND child_uuid IN (` + marks + `)`
}

// ResultsForSourceUUIDs is the container batch's children-to-rows probe
// (internal/ingest commitBatch, the result-first arrival order of
// add-allure2-container-ingest, design §8): the result rows whose source
// uuid a landed container names, ONE statement per chunk over the
// batch's children (P9: never per child). The WHERE states that
// source_uuid is not empty beside the IN list — SQLite serves the partial
// index ix_results_source_uuid only to a query that implies its WHERE
// (INDEXED BY over the IN list alone fails "no query solution"; unpinned
// it scans: the spec review's sqlite-partial-index-probe.log) — and the
// SQLite render pins the index; the EXPLAIN test pins the plan.
func ResultsForSourceUUIDs(dialect string, marks string) string {
	return `SELECT id, filename, source_uuid FROM test_results` + sqliteIndexPin(dialect, "ix_results_source_uuid") + `
 WHERE testrun_id = ? AND source_uuid <> '' AND source_uuid IN (` + marks + `)`
}

// ContainerStamp is the report's freshness-stamp aggregate over a run's
// container rows (internal/reports attStamp, design §9 THE STAMP): the
// count and the newest created_at — the (testrun_id, …) index's prefix.
func ContainerStamp() string {
	return `SELECT COUNT(*), COALESCE(MAX(created_at), 0) FROM result_containers WHERE testrun_id = ?`
}

// ResultContainersForRun is the report's one-per-snapshot read of a run's
// container rows (internal/reports store.go, design §9 THE READ), in the
// registry's order — the landing time, then the registry file name (two
// containers of one batch share their landing; the name is the
// registry's own key) — so the merge's document order is deterministic:
// the clock places the timed entries, the registry order places the rest.
func ResultContainersForRun() string {
	return `SELECT child_uuid, befores_json, afters_json FROM result_containers
 WHERE testrun_id = ? ORDER BY created_at, filename`
}
