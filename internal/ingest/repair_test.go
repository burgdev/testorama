// repair_test.go — the fix-upload-dedup collapse pass (openspec
// fix-upload-dedup). The fixture reproduces the OWNER SHAPE honestly: the
// pre-law ingest landing the same report bytes a second time under
// different filenames (every file a new registry version, every result a
// new row, one boilerplate message_key repeating). The duplicate landing
// is simulated at the row level with exactly the fields the old write
// path produced (new id/filename/seq, chained retry_of, flipped
// is_latest, identical parsed content) — the modern IngestBatch refuses
// to multiply (upload_dedupe_test.go pins that law), so the multiplied
// shape only exists as historical data, which is precisely what the
// repair exists for.
package ingest

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// simulatePreLawRelanding duplicates every visible result row of the run
// once, the way the pre-law upload path did: a fresh filename per
// landing, a fresh id, the next seq slots, retry_of chained onto the
// case's current latest (which loses is_latest to the twin), identical
// parsed content.
func simulatePreLawRelanding(t *testing.T, s *Service, testRunID string, now int64) {
	t.Helper()
	ctx := context.Background()
	q := s.db.Rebind

	var maxSeq int64
	if err := s.db.Read.QueryRowContext(ctx, q(
		`SELECT COALESCE(MAX(seq), 0) FROM test_results WHERE testrun_id = ?`), testRunID).Scan(&maxSeq); err != nil {
		t.Fatal(err)
	}

	rows, err := s.db.Read.QueryContext(ctx, q(`
		SELECT id, case_id, filename, seq, is_latest FROM test_results
		WHERE testrun_id = ? AND hidden = 0 ORDER BY seq, id`), testRunID)
	if err != nil {
		t.Fatal(err)
	}
	type srcRow struct {
		id, caseID, filename string
		seq                  int64
	}
	var srcs []srcRow
	for rows.Next() {
		var r srcRow
		var latest int
		if err := rows.Scan(&r.id, &r.caseID, &r.filename, &r.seq, &latest); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		srcs = append(srcs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	// The case's current latest (the retry_of anchor the old path used).
	caseLatest := map[string]string{}
	for _, r := range srcs {
		var prev string
		if err := s.db.Read.QueryRowContext(ctx, q(
			`SELECT id FROM test_results WHERE testrun_id = ? AND case_id = ? AND is_latest = 1`),
			testRunID, r.caseID).Scan(&prev); err == nil {
			caseLatest[r.caseID] = prev
		}
	}

	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for i, r := range srcs {
		dupName := fmt.Sprintf("results-session2/%s", r.filename)
		newID := resultIDFor(testRunID, dupName, 1, now+int64(i)+1)
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, created_at)
			SELECT ?, ?, org_id, testrun_id, project_id, case_id, ?, ?, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				?, 1, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, ?
			FROM test_results WHERE id = ?`),
			model.InternalRid(newID), newID, dupName, maxSeq+int64(i)+1,
			caseLatest[r.caseID], now+int64(i)+1, r.id); err != nil {
			t.Fatalf("seed duplicate of %s: %v", r.id, err)
		}
		if prev := caseLatest[r.caseID]; prev != "" {
			if _, err := tx.ExecContext(ctx, q(
				`UPDATE test_results SET is_latest = 0 WHERE id = ?`), prev); err != nil {
				t.Fatal(err)
			}
		}
		caseLatest[r.caseID] = newID
	}
	if _, err := tx.ExecContext(ctx, q(
		`UPDATE testruns SET result_seq = ? WHERE id = ?`), maxSeq+int64(len(srcs)), testRunID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func visibleResults(t *testing.T, s *Service, testRunID string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND hidden = 0`), testRunID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// TestRepairCollapsesMultipliedRun is the owner's gate: a run whose every
// result re-landed once (2× rows, phantom retries) collapses to its true
// set; counters, latest flags and retry chains re-thread onto the visible
// attempts; a re-run finds nothing (idempotent); the dry-run writes
// nothing.
func TestRepairCollapsesMultipliedRun(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#42", Files: files})
	if aerr != nil {
		t.Fatalf("upload: %d %s", aerr.Status, aerr.Message)
	}
	run := res.TestRunID
	simulatePreLawRelanding(t, s, run, res.Counts.Total+1_000_000)
	if got := visibleResults(t, s, run); got != 6 {
		t.Fatalf("setup: %d visible rows after simulated re-landing, want 6", got)
	}

	// Dry-run: reports the collapse, writes nothing.
	dry, err := s.RepairUploadDuplicates(ctx, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Applied {
		t.Fatal("dry-run report claims applied")
	}
	if dry.RunsAffected != 1 || dry.ResultsCollapsed != 3 {
		t.Fatalf("dry-run = affected %d collapsed %d, want 1 run / 3 rows", dry.RunsAffected, dry.ResultsCollapsed)
	}
	if got := visibleResults(t, s, run); got != 6 {
		t.Fatalf("dry-run changed the data: %d visible rows, want 6", got)
	}

	// Apply: the run collapses to its true set.
	rep, err := s.RepairUploadDuplicates(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.RunsAffected != 1 || rep.ResultsCollapsed != 3 {
		t.Fatalf("apply = affected %d collapsed %d, want 1 run / 3 rows", rep.RunsAffected, rep.ResultsCollapsed)
	}
	if got := visibleResults(t, s, run); got != 3 {
		t.Fatalf("visible rows after repair = %d, want 3 (the true set)", got)
	}
	var hidden int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND hidden = 1 AND hidden_reason = ?`),
		run, repairHideReason).Scan(&hidden); err != nil {
		t.Fatal(err)
	}
	if hidden != 3 {
		t.Fatalf("hidden rows = %d, want 3 soft-hidden with reason %q", hidden, repairHideReason)
	}
	// The is_latest law (upload-dedup review finding 1): a hidden row
	// never keeps the latest flag. Every collapsed twin here WAS the
	// latest landing of its case (the re-landing flipped is_latest onto
	// the twin), so this pins the hide statement's is_latest = 0 directly
	// — a hidden latest row is exactly the shape that once contributed
	// phantom defect occurrences through the is_latest-only join.
	var hiddenLatest int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND hidden = 1 AND is_latest = 1`),
		run).Scan(&hiddenLatest); err != nil {
		t.Fatal(err)
	}
	if hiddenLatest != 0 {
		t.Fatalf("%d hidden rows still carry is_latest = 1 (latest is a visible-chain property)", hiddenLatest)
	}

	// Counters re-derived: the run's true verdict shape (login passed,
	// checkout failed→passed = flaky).
	var passed, flaky, total int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT cnt_passed, cnt_flaky, cnt_total FROM testruns WHERE id = ?`), run).
		Scan(&passed, &flaky, &total); err != nil {
		t.Fatal(err)
	}
	if passed != 2 || flaky != 1 || total != 2 {
		t.Fatalf("counters after repair = passed %d flaky %d total %d, want 2/1/2", passed, flaky, total)
	}

	// Chains re-threaded: exactly one visible latest per case, every
	// retry_of points at a VISIBLE row of the same case.
	var badLatest, dangling int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM (
			SELECT case_id FROM test_results WHERE testrun_id = ? AND hidden = 0 AND is_latest = 1
			GROUP BY case_id HAVING COUNT(*) != 1)`), run).Scan(&badLatest); err != nil {
		t.Fatal(err)
	}
	if badLatest != 0 {
		t.Fatalf("%d cases without exactly one visible latest", badLatest)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM test_results r WHERE r.testrun_id = ? AND r.hidden = 0
		 AND r.retry_of != '' AND NOT EXISTS (
			SELECT 1 FROM test_results p WHERE p.id = r.retry_of AND p.hidden = 0 AND p.case_id = r.case_id)`),
		run).Scan(&dangling); err != nil {
		t.Fatal(err)
	}
	if dangling != 0 {
		t.Fatalf("%d visible rows chain into hidden/foreign rows", dangling)
	}
	// The kept earliest per identity: the ORIGINAL filenames survive.
	for _, f := range files {
		var n int
		if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
			`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND filename = ? AND hidden = 0`),
			run, f.Name).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("original landing %s has %d visible rows after repair, want 1 (earliest per identity)", f.Name, n)
		}
	}

	// Case layer recomputed through the repair seam (no events, updated
	// reason recorded).
	var reason string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT updated_reason FROM case_aggregates ca
		 JOIN test_cases tc ON tc.id = ca.case_id
		 WHERE tc.project_id = 'p' AND tc.stable_key IN (
			SELECT DISTINCT stable_key FROM test_results WHERE testrun_id = ?)
		 LIMIT 1`), run).Scan(&reason); err != nil {
		t.Fatal(err)
	}
	if reason != "repair" {
		t.Fatalf("case aggregate updated_reason = %q, want repair", reason)
	}

	// Idempotent: a re-run finds nothing to collapse.
	again, err := s.RepairUploadDuplicates(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if again.RunsAffected != 0 || again.ResultsCollapsed != 0 {
		t.Fatalf("re-run = affected %d collapsed %d, want 0/0 (idempotent)", again.RunsAffected, again.ResultsCollapsed)
	}
	if got := visibleResults(t, s, run); got != 3 {
		t.Fatalf("visible rows after re-run = %d, want 3 (no further change)", got)
	}
}

// TestRepairSparesRealRetries: a run whose multiple attempts are REAL
// (distinct content per attempt — the parity dir's failed→passed chain)
// collapses nothing.
func TestRepairSparesRealRetries(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#7", Files: parityFiles(t)})
	if aerr != nil {
		t.Fatalf("upload: %d %s", aerr.Status, aerr.Message)
	}
	rep, err := s.RepairUploadDuplicates(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.RunsAffected != 0 || rep.ResultsCollapsed != 0 {
		t.Fatalf("repair = affected %d collapsed %d, want 0/0 (real attempts are not duplicates)", rep.RunsAffected, rep.ResultsCollapsed)
	}
	if got := visibleResults(t, s, res.TestRunID); got != 3 {
		t.Fatalf("visible rows = %d, want 3 (untouched)", got)
	}
}

// TestRepairNeutralizesSessionAttachmentRefs is THE OWNER-SHAPE pin:
// a report generator that re-numbers its files per upload session embeds
// session-derived attachment SOURCE names inside the steps (the
// specimen: 53,340 upload_files, 53,340 distinct content hashes, zero
// noop rows — every byte-level identity diverges while the parsed
// attempt is the same execution). The repair's identity neutralizes the
// source refs: such re-landings collapse; a REAL retry (changed step
// timing) still never collapses.
func TestRepairNeutralizesSessionAttachmentRefs(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	login, err := readFileFixture("00-login-passed-result.json")
	if err != nil {
		t.Fatal(err)
	}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: []FileInput{{Name: "00000177-result.json", Content: login}},
	})
	if aerr != nil {
		t.Fatalf("upload: %d %s", aerr.Status, aerr.Message)
	}
	run := res.TestRunID

	stepsWithSource := func(session string) string {
		return fmt.Sprintf(`[{"name":"open login page","status":"passed","start":1767139200000,"stop":1767139200800,`+
			`"attachments":[{"name":"log","source":"%s-04-attachment.txt","type":"text/plain"}]}]`, session)
	}
	seedTwin := func(name, session string, now int64) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, created_at)
			SELECT ?, ?, org_id, testrun_id, project_id, case_id, ?, seq + ?, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				retry_of, 0, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, ?, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, ?
			FROM test_results WHERE testrun_id = ? AND filename = '00000177-result.json'`),
			model.InternalRid(name), name, name, now, []byte(stepsWithSource(session)), now, run); err != nil {
			t.Fatalf("seed twin %s: %v", name, err)
		}
	}

	// The original landing's steps get session-1 attachment refs; two
	// further landings carry the SAME attempt with session-2/3 refs. All
	// three are one attempt; only the storage names differ.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE test_results SET steps_json = ? WHERE testrun_id = ? AND filename = ?`),
		[]byte(stepsWithSource("00000177")), run, "00000177-result.json"); err != nil {
		t.Fatal(err)
	}
	seedTwin("00002977-result.json", "00002977", 1_767_139_300_000)
	seedTwin("00005877-result.json", "00005877", 1_767_139_600_000)
	if got := visibleResults(t, s, run); got != 3 {
		t.Fatalf("setup: %d visible rows, want 3", got)
	}

	rep, err := s.RepairUploadDuplicates(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.ResultsCollapsed != 2 {
		t.Fatalf("repair collapsed %d, want 2 (the session-renamed twins are one attempt)", rep.ResultsCollapsed)
	}
	if got := visibleResults(t, s, run); got != 1 {
		t.Fatalf("visible rows after repair = %d, want 1 (the true attempt)", got)
	}

	// A real retry — same case, same everything EXCEPT fresh step
	// timing — is a distinct attempt and never collapses.
	retry := strings.Replace(stepsWithSource("00000177"),
		`"stop":1767139200800`, `"stop":1767139201900`, 1)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
			name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
			retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
			parameters_json, steps_json, links_json, attachments_json, normalizer,
			message_key, ai_verdict, message_id, trace_id, created_at)
		SELECT ?, ?, org_id, testrun_id, project_id, case_id, ?, seq + 100, status,
			name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
			retry_of, 0, flaky, flaky_hint, history_id, test_case_id, stable_key,
			parameters_json, ?, links_json, attachments_json, normalizer,
			message_key, ai_verdict, message_id, trace_id, ?
		FROM test_results WHERE testrun_id = ? AND filename = '00000177-result.json'`),
		model.InternalRid("00006177-result.json"), "00006177-result.json", "00006177-result.json",
		[]byte(retry), 1_767_139_900_000, run); err != nil {
		t.Fatal(err)
	}
	rep2, err := s.RepairUploadDuplicates(ctx, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.ResultsCollapsed != 0 {
		t.Fatalf("re-run collapsed %d, want 0 (the fresh-timing attempt is real)", rep2.ResultsCollapsed)
	}
	if got := visibleResults(t, s, run); got != 2 {
		t.Fatalf("visible rows = %d, want 2 (one attempt + one real retry)", got)
	}
}

// TestRepairProjectScope: --project scopes the scan; other projects'
// runs are not even counted.
func TestRepairProjectScope(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p1", ExternalRef: "r1", Files: parityFiles(t)})
	if aerr != nil {
		t.Fatalf("p1: %d %s", aerr.Status, aerr.Message)
	}
	simulatePreLawRelanding(t, s, res1.TestRunID, 2_000_000)
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p2", ExternalRef: "r2", Files: parityFiles(t)}); aerr != nil {
		t.Fatalf("p2: %d %s", aerr.Status, aerr.Message)
	}

	rep, err := s.RepairUploadDuplicates(ctx, "p1", true)
	if err != nil {
		t.Fatal(err)
	}
	if rep.RunsScanned != 1 || rep.RunsAffected != 1 || rep.ResultsCollapsed != 3 {
		t.Fatalf("scoped repair = scanned %d affected %d collapsed %d, want 1/1/3", rep.RunsScanned, rep.RunsAffected, rep.ResultsCollapsed)
	}
	if rep.Project != "p1" {
		t.Fatalf("report project = %q, want p1", rep.Project)
	}
	if got := visibleResults(t, s, res1.TestRunID); got != 3 {
		t.Fatalf("p1 run rows = %d, want 3 (collapsed)", got)
	}
}
