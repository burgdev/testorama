package ops

// access_review_test.go: the code review's pins (openspec
// add-access-aware-retention).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// TestAccessGraceQuotaSweepOverAHeldRun: the quota job runs the same purge over its own summary.
func TestAccessGraceQuotaSweepOverAHeldRun(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, hash := e.seedAccessRun("L1", 400, namedBytes("held.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	if _, err := RunQuota(context.Background(), e.d, e.store, e.view, QuotaOptions{Now: func() time.Time { return e.fakeNow }}); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("held run gone")
	}
}

// TestAccessGraceNeverReadDiesAtATTLUnderTheGrace: design R2: a write is not an access.
func TestAccessGraceNeverReadDiesAtATTLUnderTheGrace(t *testing.T) {
	seed := func(e *gcEnv, name string, size, age int) {
		e.seed(seedSpec{testRunAgeDays: age, results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "failed", age}}, attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{name, "text/plain", size, age, "res.json"}}})
	}
	t.Run("large 7d at 8 days", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, nil)
		e.view.Global.LargeSizeBytes = 128
		seed(e, "big.bin", 400, 8)
		e.runGC()
		if !e.attDeleted("a1") {
			t.Error("never read, 8 days old, large TTL 7: still standing")
		}
	})
	t.Run("purge_after 1 at 10 days", func(t *testing.T) {
		e := newGCEnv(t, Ladder{}, []Rule{mustRule(t, "*.log", false, 1)})
		seed(e, "x.log", 40, 10)
		e.runGC()
		if !e.attDeleted("a1") {
			t.Error("never read, 10 days old, purge_after 1: still standing")
		}
	})
}

// TestAccessGraceLongerThanTheEpochHoldsNoNeverReadRun: design R2: 0 holds
// nothing, whatever the grace; a read run still stands.
func TestAccessGraceLongerThanTheEpochHoldsNoNeverReadRun(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.view.Global.AccessGraceDays = 36500
	e.seedAccessRun("L1", 400, namedBytes("a.bin", 200))
	e.seedAccessRun("L2", 400, namedBytes("b.bin", 200))
	e.seedFloorFillers()
	e.stampRun("L2", e.fakeNow.Add(-300*24*time.Hour).Unix())
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Error("a never-read run past its TTL still stands")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L2'`); n != 1 {
		t.Error("a read run is gone")
	}
}

// TestAccessGraceSparedRunKeepsNoTombstonePostgres: a stamp flushed between the tombstone insert and the run delete.
func TestAccessGraceSparedRunKeepsNoTombstonePostgres(t *testing.T) {
	e := newPGGCEnv(t)
	e.seedAccessRun("L1", 400, namedBytes("a.bin", 200))
	e.seedFloorFillers()
	e.exec(`CREATE FUNCTION hold_window() RETURNS trigger AS $$ BEGIN PERFORM pg_sleep(3); RETURN NULL; END $$ LANGUAGE plpgsql`)
	e.exec(`CREATE TRIGGER hold_window AFTER INSERT ON run_purge_tombstones FOR EACH STATEMENT EXECUTE FUNCTION hold_window()`)
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 400; i++ {
			var n int
			_ = e.d.Read.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM pg_stat_activity WHERE wait_event = 'PgSleep'`).Scan(&n)
			if n > 0 {
				r := NewAccessRecorder(e.d, AccessOptions{Now: func() time.Time { return e.fakeNow }})
				r.TouchRun("L1")
				done <- r.Flush(context.Background())
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		done <- fmt.Errorf("never saw the window")
	}()
	s := e.runGC()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	runs := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`)
	tombs := e.count(`SELECT COUNT(*) FROM run_purge_tombstones WHERE run_id = 'L1'`)
	t.Logf("runs=%d tombstones=%d deleted=%d", runs, tombs, s.TestRunsDeleted)
	if runs != 1 {
		t.Fatal("the interleaving did not spare the run: the cell proves nothing")
	}
	if tombs != 0 {
		t.Error("a SURVIVING run carries a purge tombstone")
	}
}

// TestAccessGraceDeleteIntentRawIsNotCountedHeld: design R9 at the raw tier.
func TestAccessGraceDeleteIntentRawIsNotCountedHeld(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, hash := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	e.exec(`UPDATE testruns SET hidden = 1, purge = 1, hidden_at = ? WHERE id = 'L1'`, e.ago(30))
	s := e.runGC()
	if s.AccessHeldRawResults != 0 || s.AccessHeldRawBytes != 0 {
		t.Errorf("held raw results/bytes = %d/%d for a run deleted in the same sweep", s.AccessHeldRawResults, s.AccessHeldRawBytes)
	}
}

// TestAccessRecorderFlushSparesTheIngestPostgres: the flush closes no lock cycle with an ingest transaction.
func TestAccessRecorderFlushSparesTheIngestPostgres(t *testing.T) {
	e := newPGGCEnv(t)
	_, hash := e.seedAccessRun("L1", 400, namedBytes("a.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	ctx := context.Background()
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE testruns SET result_seq = 5 WHERE id = 'L1'`); err != nil {
		t.Fatal(err)
	}
	e.seedBlobRow("zz-slow", 1, 400)
	e.exec(`CREATE FUNCTION slow_row() RETURNS trigger AS $$ BEGIN IF NEW.hash = 'zz-slow' THEN PERFORM pg_sleep(0.8); END IF; RETURN NEW; END $$ LANGUAGE plpgsql`)
	e.exec(`CREATE TRIGGER slow_row BEFORE UPDATE ON blobs FOR EACH ROW EXECUTE FUNCTION slow_row()`)
	r := NewAccessRecorder(e.d, AccessOptions{Now: func() time.Time { return e.fakeNow }})
	r.TouchBlob(model.DefaultOrgID, hash)
	r.TouchBlob(model.DefaultOrgID, "zz-slow") // sorts after the hex hash: the rest of a large set
	r.TouchRun("L1")
	done := make(chan error, 1)
	go func() { done <- r.Flush(ctx) }()
	time.Sleep(300 * time.Millisecond)
	_, ierr := tx.Exec(`UPDATE blobs SET refcount = refcount + 1 WHERE hash = $1`, hash)
	if ierr == nil {
		ierr = tx.Commit()
	} else {
		_ = tx.Rollback()
	}
	t.Logf("ingest: %v; flush: %v", ierr, <-done)
	if ierr != nil {
		t.Error("the ingest transaction died for a stamp flush")
	}
}

// TestAccessGraceJobPayloadCarriesTheHeldReport pins design §4: the gc job's
// payload carries every access_* key of the summary, with its value.
func TestAccessGraceJobPayloadCarriesTheHeldReport(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, hash := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	now := func() time.Time { return e.fakeNow }
	r := registry(t, e.d, time.Minute, now)
	if err := (DefaultDeps{DB: e.d, Store: e.store, GCDryRun: true, Now: now,
		Retention: func() (RetentionView, error) { return e.view, nil }}).RegisterDefaults(r); err != nil {
		t.Fatal(err)
	}
	payload, err := r.RunOnce(context.Background(), JobGC)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(GCSummary{})
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]any{}
	if err := json.Unmarshal(raw, &keys); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for k := range keys {
		if !strings.HasPrefix(k, "access_") {
			continue
		}
		seen++
		if _, ok := payload[k]; !ok {
			t.Errorf("the payload lacks %s", k)
		}
	}
	if seen != 13 {
		t.Fatalf("the summary names %d access_* keys, want 13", seen)
	}
	for k, want := range map[string]int64{"access_grace_days": 14, "access_held_testruns": 1, "access_held_testrun_bytes": 200,
		"access_held_results": 1, "access_held_result_bytes": 200, "access_held_attachments": 1, "access_held_attachment_bytes": 200, "access_held_raw_results": 1} {
		if payload[k] != want {
			t.Errorf("payload %s = %v, want %d", k, payload[k], want)
		}
	}
}

// TestAccessRecorderWedgedCloseReturns pins the server-ops scenario "Close
// flushes the access recorder": a flush that cannot take the writer returns
// at the bound and keeps its entries.
func TestAccessRecorderWedgedCloseReturns(t *testing.T) {
	e := newRecorderEnv(t)
	tx, err := e.d.Write.BeginTx(context.Background(), nil) // the one writer, held
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	e.r.TouchRun(e.runID)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- e.r.Close(ctx) }()
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("a wedged close answered %v, want the deadline", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a wedged flush hung Close")
	}
	if n := e.r.lenEntries(); n != 1 {
		t.Fatalf("touched set = %d after a wedged close, want 1", n)
	}
}

// TestAccessGraceEveryArmHoldsTheRun pins design §3.2: each source of a
// run's effective access holds the run alone, and the guard's projection
// reads the same set as the purge.
func TestAccessGraceEveryArmHoldsTheRun(t *testing.T) {
	arms := map[string]func(e *gcEnv, at int64){
		"the run's own read": func(e *gcEnv, at int64) { e.stampRun("L1", at) },
		"a run artifact's blob": func(e *gcEnv, at int64) {
			e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as, last_accessed_at)
			        VALUES (?, 'art-hash', 10, 0, 1, ?, 'blob', ?)`, model.DefaultOrgID, e.ago(400), at)
			e.exec(`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, content, hash, ref, source, created_at)
			        VALUES (1, 'ra1', ?, 'p1', 'L1', 'attachment', 'a.bin', 'application/octet-stream', 10, '', 'art-hash', ?, 'api', ?)`,
				model.DefaultOrgID, storage.BlobKey(model.DefaultOrgID, "art-hash"), e.ago(400))
		},
		"a pack": func(e *gcEnv, at int64) {
			e.exec(`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, format_version, created_at, missing_at, last_accessed_at)
			        VALUES ('b-L1', ?, 'p1', 'L1', 'p/p1/l/L1/packs/b-L1', 'x', 10, 1, 1, ?, 0, ?)`, model.DefaultOrgID, e.ago(400), at)
		},
	}
	for name, arm := range arms {
		t.Run(name, func(t *testing.T) {
			e := newGCEnv(t, Ladder{}, nil)
			e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
			e.seedFloorFillers()
			arm(e, e.fakeNow.Add(-24*time.Hour).Unix())
			s := e.runGC()
			if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 || s.AccessHeldTestRuns != 1 {
				t.Fatalf("run rows %d, held %d; want 1 and 1", n, s.AccessHeldTestRuns)
			}
			if s.RunsProjected != 0 {
				t.Fatalf("the guard projected %d deletions, want 0 (the purge's own set)", s.RunsProjected)
			}
		})
	}
}
