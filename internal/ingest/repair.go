// RepairUploadDuplicates: the one-off collapse for runs multiplied by the
// pre-law upload path (openspec fix-upload-dedup). Historical re-uploads
// of the same report bytes under different filenames landed every file as
// a new registry version and multiplied the run's results into phantom
// retries; ingest now dedupes by content hash, and this pass collapses
// what already landed.
//
// Identity is the PARSED CONTENT of a row, not its filename (filenames
// differ per landing by construction): case, status, message, trace,
// parameters, decoded steps, duration and execution timing — everything a
// byte-identical re-land would carry identically. A real retry re-runs
// the test (fresh timing at minimum) and never collapses.
//
// Per identity the EARLIEST landing (lowest seq) is kept; the rest are
// soft-hidden exactly like a human result-hide (hidden_by=system,
// hidden_reason=upload-duplicate-repair — reversible, never a hard
// delete). is_latest and the retry_of chain re-thread onto the visible
// attempts (a hidden row never keeps the latest flag), the run's counters re-derive through the existing verdict
// seam (RefreshVerdict live / RefreshCounters frozen — the hide-path
// split), and the case layer recomputes through Maintain with
// ReasonRepair (no status-changed events: a repair must not replay
// history — but ONE run-scoped testrun.repair_applied marker frame
// lands per affected run inside the collapse tx, fix-pg2-markers: the
// tree cache keys on the run's outbox marker, and the collapse
// reshapes the tree).
//
// Idempotent by construction: after a collapse every identity has one
// visible row, so a re-run reports zero. Dry-run mode reports what would
// collapse without writing.
package ingest

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
)

// repairHideReason lands in test_results.hidden_reason (free text, no
// CHECK — the same block ReasonHide writes) so an operator can tell a
// repair hide from a human one at every hidden-row surface.
const repairHideReason = "upload-duplicate-repair"

// repairHideActor stamps hidden_by for the collapse (system action; the
// audit-visible actor vocabulary the auto-unhide resurrection shares).
const repairHideActor = "system"

// UploadDuplicateRun reports one run's collapse (or would-be collapse in
// dry-run).
type UploadDuplicateRun struct {
	TestRunID        string `json:"testrunId"`
	ProjectID        string `json:"projectId"`
	ResultsScanned   int64  `json:"resultsScanned"`
	ResultsCollapsed int64  `json:"resultsCollapsed"`
	CasesAffected    int64  `json:"casesAffected"`
}

// UploadDuplicatesReport is the repair's full accounting.
type UploadDuplicatesReport struct {
	Applied          bool                 `json:"applied"`
	Project          string               `json:"project,omitempty"`
	RunsScanned      int64                `json:"runsScanned"`
	RunsAffected     int64                `json:"runsAffected"`
	ResultsScanned   int64                `json:"resultsScanned"`
	ResultsCollapsed int64                `json:"resultsCollapsed"`
	Runs             []UploadDuplicateRun `json:"runs"`
	StartedAt        int64                `json:"startedAt"`
	FinishedAt       int64                `json:"finishedAt"`
}

// repairRow is one visible result row of a run, carrying exactly the
// parsed-content identity inputs (no filename: filenames differ per
// landing by construction).
type repairRow struct {
	id       string
	caseID   string
	seq      int64
	status   string
	message  string
	trace    string
	params   string
	steps    []byte
	duration int64
	startMs  int64
	stopMs   int64
	identity string
}

// neutralizeAttachmentSources rewrites every "source" value in the
// decoded steps tree to a constant placeholder and re-marshals —
// deterministically (Go encodes maps with sorted keys). The owner shape
// (fix-upload-dedup): a report generator that re-numbers its files per
// upload session embeds the session-derived attachment SOURCE names
// inside the steps (…-04-attachment.txt), so two landings of the same
// attempt differ ONLY by those refs — every byte-level hash diverges
// (the specimen: 53,340 upload_files, 53,340 distinct content hashes,
// zero noop rows) while the PARSED attempt is the same execution. The
// attachment NAMES stay (they are semantic — "screenshot", "log");
// only the storage-addressing source is per-landing noise.
func neutralizeAttachmentSources(steps []byte) []byte {
	var tree any
	if json.Unmarshal(steps, &tree) != nil {
		return steps // not JSON: hash the bytes as-is
	}
	var walk func(n any)
	walk = func(n any) {
		switch v := n.(type) {
		case map[string]any:
			if _, ok := v["source"]; ok {
				v["source"] = ""
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(tree)
	out, err := json.Marshal(tree)
	if err != nil {
		return steps
	}
	return out
}

// RepairUploadDuplicates scans every testrun (or one project's) for
// content-identical duplicate result rows and collapses them: keep the
// earliest per identity, hide the rest, re-derive counters and the case
// layer. apply=false reports only (nothing written). One transaction per
// affected run; a run with no duplicates is never written.
func (s *Service) RepairUploadDuplicates(ctx context.Context, project string, apply bool) (*UploadDuplicatesReport, error) {
	rep := &UploadDuplicatesReport{Applied: apply, Project: project, StartedAt: nowMillis()}
	defer func() { rep.FinishedAt = nowMillis() }()

	w, args := `1=1`, []any{}
	if project != "" {
		w, args = `project_id = ?`, []any{project}
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT id, project_id FROM testruns WHERE `+w+` ORDER BY created_at, id`), args...)
	if err != nil {
		return nil, fmt.Errorf("repair: scan testruns: %w", err)
	}
	type runRef struct{ id, project string }
	var runs []runRef
	for rows.Next() {
		var r runRef
		if err := rows.Scan(&r.id, &r.project); err != nil {
			rows.Close()
			return nil, fmt.Errorf("repair: scan testrun: %w", err)
		}
		runs = append(runs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repair: testruns: %w", err)
	}

	for _, r := range runs {
		entry, cerr := s.repairRun(ctx, r.id, r.project, apply)
		if cerr != nil {
			return nil, cerr
		}
		rep.RunsScanned++
		rep.ResultsScanned += entry.ResultsScanned
		if entry.ResultsCollapsed > 0 {
			rep.RunsAffected++
			rep.ResultsCollapsed += entry.ResultsCollapsed
			rep.Runs = append(rep.Runs, entry)
		}
	}
	return rep, nil
}

// repairRun collapses one run. Always returns the scan accounting, even
// on a dry run; writes only under apply and only when duplicates exist.
func (s *Service) repairRun(ctx context.Context, testRunID, project string, apply bool) (UploadDuplicateRun, error) {
	entry := UploadDuplicateRun{TestRunID: testRunID, ProjectID: project}

	rr, err := s.repairScanRun(ctx, testRunID)
	if err != nil {
		return entry, err
	}
	entry.ResultsScanned = int64(len(rr))
	keep := map[string]bool{}  // identity → kept row id
	hide := make([]string, 0)  // duplicate row ids, seq order
	cases := map[string]bool{} // cases with hidden rows
	for i := range rr {
		r := &rr[i]
		if !keep[r.identity] {
			keep[r.identity] = true
			continue
		}
		hide = append(hide, r.id)
		cases[r.caseID] = true
	}
	entry.ResultsCollapsed = int64(len(hide))
	entry.CasesAffected = int64(len(cases))
	if len(hide) == 0 || !apply {
		return entry, nil
	}

	_, err = retryOnBusy(ctx, busyRetryAttempts, busyRetryPause, func() (struct{}, error) {
		return struct{}{}, s.repairApplyRun(ctx, testRunID, project, hide, cases)
	})
	return entry, err
}

// repairScanRun loads a run's visible rows and stamps each with its
// content identity (sorted by seq: the earliest landing wins).
func (s *Service) repairScanRun(ctx context.Context, testRunID string) ([]repairRow, error) {
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT id, case_id, seq, status, message, trace, parameters_json,
		       steps_json, duration_ms, start_ms, stop_ms
		FROM test_results WHERE testrun_id = ? AND hidden = 0
		ORDER BY seq, id`), testRunID)
	if err != nil {
		return nil, fmt.Errorf("repair: scan results %s: %w", testRunID, err)
	}
	defer rows.Close()
	out := []repairRow{}
	for rows.Next() {
		var r repairRow
		var steps []byte
		if err := rows.Scan(&r.id, &r.caseID, &r.seq, &r.status, &r.message, &r.trace,
			&r.params, &steps, &r.duration, &r.startMs, &r.stopMs); err != nil {
			return nil, fmt.Errorf("repair: scan result row: %w", err)
		}
		// steps_json is zstd on storage-v2 rows and plain JSON on legacy
		// ones: identity rides the DECODED bytes (db.DecompressContent is
		// magic-prefix transparent), with per-landing attachment source
		// refs neutralized — see neutralizeAttachmentSources (the owner
		// shape's uuid-churning generator).
		if dec, ok := db.DecompressContent(steps); ok {
			r.steps = neutralizeAttachmentSources(dec)
		} else {
			r.steps = neutralizeAttachmentSources(steps)
		}
		r.identity = r.contentIdentity()
		out = append(out, r)
	}
	return out, rows.Err()
}

// contentIdentity hashes the row's parsed-content tuple: case, status,
// message, trace, parameters, source-neutralized steps, duration and
// execution timing. A re-landed attempt carries every field identically
// (modulo per-landing storage names); a real retry re-executes — fresh
// timing at minimum — and diverges.
func (r *repairRow) contentIdentity() string {
	h := sha256.New()
	for _, f := range []string{r.caseID, r.status, r.message, r.trace, r.params} {
		h.Write([]byte(f))
		h.Write([]byte{0})
	}
	h.Write(r.steps)
	h.Write([]byte{0})
	var buf [20]byte // int64 decimal fits in 20 bytes
	for _, n := range []int64{r.duration, r.startMs, r.stopMs} {
		h.Write(strconv.AppendInt(buf[:0], n, 10))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// repairApplyRun performs one run's collapse inside a transaction: hide
// the duplicates, re-thread is_latest and retry_of onto the visible
// attempts, re-derive the counters (verdict seam split by lifecycle) and
// recompute the case layer (ReasonRepair: no events replayed).
func (s *Service) repairApplyRun(ctx context.Context, testRunID, project string,
	hide []string, cases map[string]bool) error {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("repair: begin %s: %w", testRunID, err)
	}
	defer func() { _ = tx.Rollback() }()
	q := s.db.Rebind
	now := nowMillis()

	// Soft-hide exactly like the human hide path: the flag block is the
	// reversible record (purge stays off — the GC never owns a repair).
	// The hidden twin also loses the latest flag here — is_latest is a
	// property of the VISIBLE chain (the law the human seam shares), so a
	// hidden row is never the case's latest attempt; rethreadCaseTx
	// re-promotes the newest visible attempt below.
	for i := 0; i < len(hide); i += repairChunk {
		end := i + repairChunk
		if end > len(hide) {
			end = len(hide)
		}
		chunk := hide[i:end]
		marks := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, repairHideActor, now, repairHideReason)
		for j, id := range chunk {
			marks[j] = "?"
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx, q(
			`UPDATE test_results SET hidden = 1, is_latest = 0, hidden_by = ?, hidden_at = COALESCE(hidden_at, ?),
			 hidden_reason = ?, purge = 0 WHERE id IN (`+strings.Join(marks, ",")+`)`), args...); err != nil {
			return fmt.Errorf("repair: hide rows %s: %w", testRunID, err)
		}
	}

	// Re-thread the per-case chains onto the VISIBLE attempts: is_latest
	// follows the highest-seq visible row, retry_of follows the previous
	// visible attempt (a kept row may have chained onto a now-hidden
	// duplicate — the chain must never dangle into hidden rows).
	for caseID := range cases {
		if err := s.rethreadCaseTx(ctx, tx, testRunID, caseID); err != nil {
			return err
		}
	}

	// Counters through the hide-path seam: live runs re-derive the
	// verdict, frozen runs keep it and take plain counters (RefreshCounters
	// carries the known/new split through untouched).
	var lifecycle string
	if err := tx.QueryRowContext(ctx, q(
		`SELECT lifecycle FROM testruns WHERE id = ?`), testRunID).Scan(&lifecycle); err != nil {
		return fmt.Errorf("repair: read lifecycle %s: %w", testRunID, err)
	}
	if lifecycle == "live" {
		if _, err = RefreshVerdict(ctx, tx, q, project, testRunID); err != nil {
			return fmt.Errorf("repair: refresh verdict %s: %w", testRunID, err)
		}
	} else {
		if _, err = RefreshCounters(ctx, tx, q, testRunID); err != nil {
			return fmt.Errorf("repair: refresh counters %s: %w", testRunID, err)
		}
	}

	// Case layer through the SAME maintenance the ingest commit path uses
	// (ReasonRepair: aggregates recompute, no status-changed events fire).
	caseIDs := make([]string, 0, len(cases))
	for cid := range cases {
		caseIDs = append(caseIDs, cid)
	}
	emit := func(e events.Event) error { return s.emit(ctx, tx, e) }
	if err := s.cases.Maintain(ctx, tx, project, testRunID, caseIDs, now, testcase.ReasonRepair, emit); err != nil {
		return fmt.Errorf("repair: case maintain %s: %w", testRunID, err)
	}
	// The marker frame (fix-pg2-markers): the collapse reshapes the run's
	// tree — rows leave the visible set, is_latest re-threads — so ONE
	// run-scoped event inside the same tx moves the run's outbox marker
	// (the B5-08 tree cache's invalidation clock); a cached pre-collapse
	// tree recomputes on the next request. NOT a history replay: the case
	// layer above still fires no status-changed events; this single frame
	// is the invalidation signal.
	if err := emit(events.New(events.TestRunRepairApplied, project, testRunID,
		map[string]any{"reason": repairHideReason,
			"collapsed": len(hide), "cases": len(cases)})); err != nil {
		return fmt.Errorf("repair: marker event %s: %w", testRunID, err)
	}
	return tx.Commit()
}

// rethreadCaseTx rewrites one case's visible chain inside the caller's
// transaction (shared by the repair collapse and the human result-hide
// seam): is_latest on the newest visible attempt, retry_of linking each
// visible attempt to its predecessor (first attempt: no retry). Hidden
// rows are never touched — both hide paths clear the hidden row's
// is_latest flag themselves before re-threading.
func (s *Service) rethreadCaseTx(ctx context.Context, tx *sql.Tx, testRunID, caseID string) error {
	q := s.db.Rebind
	rows, err := tx.QueryContext(ctx, q(
		`SELECT id FROM test_results WHERE testrun_id = ? AND case_id = ? AND hidden = 0
		 ORDER BY seq, id`), testRunID, caseID)
	if err != nil {
		return fmt.Errorf("rethread: visible chain %s/%s: %w", testRunID, caseID, err)
	}
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("rethread: scan chain: %w", err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("rethread: chain rows: %w", err)
	}
	prev := ""
	for i, id := range ids {
		latest := 0
		if i == len(ids)-1 {
			latest = 1
		}
		if _, err := tx.ExecContext(ctx, q(
			`UPDATE test_results SET is_latest = ?, retry_of = ? WHERE id = ?`),
			latest, prev, id); err != nil {
			return fmt.Errorf("rethread: %s: %w", id, err)
		}
		prev = id
	}
	return nil
}

// repairChunk bounds one hide-statement's IN list (the label-pair
// chunking precedent).
const repairChunk = 500
