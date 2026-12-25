package ops

// access_gc_test.go — the access grace's sweep pins (openspec
// add-access-aware-retention, design §7.1-3, §7.7, §7.15-17 and §4's
// held-back report): a never-read run dies at its TTL exactly as the
// age-only ladder did; a run read yesterday stands past its TTL until
// the first sweep past the access; the grace at 0 is today's ladder; a
// shared blob's read holds every referring tier; the sweep's own probes
// (maintenance reads) never stamp; the dry run reports the held set and
// writes nothing; the quota walk stays access-blind.

import (
	"context"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// seedAccessWorld seeds one finished run (id) at ageDays with a passed
// result and one shared attachment blob (hash), 400d-stale by default.
// The blobs ledger row is written directly (the seed's raw-SQL shape) so
// the stamp columns exist to assert on.
func (e *gcEnv) seedAccessRun(id string, ageDays int, content []byte) (attID, hash string) {
	e.t.Helper()
	if e.count(`SELECT COUNT(*) FROM projects WHERE id = 'p1'`) == 0 {
		e.exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, e.ago(ageDays+10))
	}
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES (?, 'p1', 'l', 'finished', 'explicit', ?, ?)`, id, e.ago(ageDays), e.ago(ageDays+1))
	e.exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	        VALUES (?, 'p1', ?, 'full-name-hash', 'suite.login', 'login', ?)`, "c-"+id, "k-"+id, e.ago(ageDays+10))
	e.exec(`INSERT INTO upload_batches (id, project_id, testrun_id, created_at) VALUES (?, 'p1', ?, ?)`, "b-"+id, id, e.ago(ageDays))
	rid := "r-" + id
	e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, full_name, created_at)
	        VALUES (?, ?, ?, 'p1', ?, 'res.json', 1, 'passed', 'suite.login', ?)`,
		e.rid(), rid, id, "c-"+id, e.ago(ageDays))
	e.exec(`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES (?, ?, ?, 'p1', 'res.json', 1, 'h', ?, ?, 'stored', ?)`,
		"f"+rid, "b-"+id, id, len(content), "p/p1/l/"+id+"/raw/res.json-v1", e.ago(ageDays))
	hash = attachmentHash(e.t, content)
	attID = "a-" + id
	e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (?, ?, 'p1', ?, ?, 'att.bin', 'application/octet-stream', ?, ?, ?, ?)`,
		e.rid(), attID, id, rid, len(content), hash, storage.BlobKey(model.DefaultOrgID, hash), e.ago(ageDays))
	if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
		e.t.Fatal(err)
	}
	return attID, hash
}

// seedBlobRow writes the blobs ledger row for a seeded attachment blob
// (the shared object's own row: the stamp column the byte planes write).
func (e *gcEnv) seedBlobRow(hash string, size, ageDays int) {
	e.t.Helper()
	e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as)
	        VALUES (?, ?, ?, 0, 1, ?, 'blob')`, model.DefaultOrgID, hash, size, e.ago(ageDays))
}

// stampRun sets one run's access stamp (seconds).
func (e *gcEnv) stampRun(id string, at int64) {
	e.t.Helper()
	e.exec(`UPDATE testruns SET last_accessed_at = ? WHERE id = ?`, at, id)
}

// runStamp reads one run's access stamp (seconds).
func (e *gcEnv) runStamp(id string) int64 {
	e.t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT last_accessed_at FROM testruns WHERE id = ?`), id).Scan(&n); err != nil {
		e.t.Fatalf("run stamp %s: %v", id, err)
	}
	return n
}

// TestAccessGraceNeverReadRunDiesAtTTL pins design §7.1: an old run never
// read since its write dies at its TTL exactly as the age-only ladder did
// (its stamp reads 0, the effective access is its creation, which is past
// the grace), and the guard's projection counts it the same way.
func TestAccessGraceNeverReadRunDiesAtTTL(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil) // the default ladder, grace 14 ON
	e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedFloorFillers()
	s := e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("a never-read run past its TTL must die exactly as the age-only ladder took it")
	}
	if s.TestRunsDeleted != 1 || s.RunsProjected != 1 {
		t.Fatalf("summary: deleted %d projected %d, want 1/1 (the guard counts it the same way)", s.TestRunsDeleted, s.RunsProjected)
	}
	if s.AccessHeldTestRuns != 0 || s.AccessHeldAttachments != 0 {
		t.Fatalf("held counts on a never-read world: %+v", s)
	}
}

// TestAccessGraceRunReadYesterdayStands pins design §7.2: a run read
// yesterday stands past its TTL while the grace stands (counted in the
// summary, its log line naming the effective access), and the deletion
// completes on the first sweep past the access.
func TestAccessGraceRunReadYesterdayStands(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	attID, hash := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	// Read yesterday: the run's own stamp.
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	s := e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("a run read yesterday must stand past its TTL while the grace stands")
	}
	if e.attGone(attID) {
		t.Fatal("the held run's attachment tombstone must be held with it (the ref keeps the blob alive)")
	}
	if s.AccessHeldTestRuns != 1 || s.AccessHeldAttachments != 1 {
		t.Fatalf("held counts = testruns %d attachments %d, want 1/1", s.AccessHeldTestRuns, s.AccessHeldAttachments)
	}
	// R10: the held bytes are the DB's own figures — the distinct blob
	// bytes the held run's live refs pin (the 200-byte row).
	if s.AccessHeldTestRunBytes != 200 || s.AccessHeldAttachmentBytes != 200 {
		t.Fatalf("held bytes = testrun %d attachment %d, want 200/200 (the DB's own figures)", s.AccessHeldTestRunBytes, s.AccessHeldAttachmentBytes)
	}
	if s.AccessHeldRawResults != 1 {
		t.Fatalf("held raw results = %d, want 1 (the result past its raw TTL is held)", s.AccessHeldRawResults)
	}
	// The first sweep past the access completes the deletion (15 days on:
	// yesterday + 15d is past the 14d grace).
	e.fakeNow = e.fakeNow.Add(15 * 24 * time.Hour)
	s2 := e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the first sweep past the access must complete the deletion")
	}
	if s2.AccessHeldTestRuns != 0 {
		t.Fatalf("held testruns after the access passed = %d, want 0", s2.AccessHeldTestRuns)
	}
}

// TestAccessGraceOffIsTheAgeOnlyLadder pins design §7.3: at
// access_grace_days = 0 every tier deletes on age alone and every
// held-back count is zero — the ladder's behaviour before this change.
func TestAccessGraceOffIsTheAgeOnlyLadder(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.view.Global.AccessGraceDays = 0
	attID, _ := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedFloorFillers()
	// Read NOW: at the grace off this must not matter.
	e.stampRun("L1", e.fakeNow.Unix())
	s := e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the grace at 0 must be the age-only ladder: the run dies on age alone")
	}
	if e.attGone(attID) == false && e.count(`SELECT COUNT(*) FROM attachments WHERE id = ?`, attID) != 0 {
		t.Fatal("the attachments tier went with the run's death")
	}
	if s.AccessHeldTestRuns != 0 || s.AccessHeldAttachments != 0 || s.AccessHeldRawResults != 0 ||
		s.AccessHeldResults != 0 || s.AccessHeldPacks != 0 || s.AccessHeldBlobs != 0 {
		t.Fatalf("held counts at the grace off: %+v", s)
	}
}

// TestAccessGraceSharedBlobReadHoldsEveryReferringTier pins design §7.7
// (the propagation the owner's rule needs): a blob read through one run's
// byte plane holds the OTHER run's attachment tier — run B past its
// attachments TTL with no read of its own, B's live ref naming the same
// shared blob, is held by the blob's stamp.
func TestAccessGraceSharedBlobReadHoldsEveryReferringTier(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// Two runs sharing ONE blob (the same content bytes).
	content := namedBytes("shared.bin", 200)
	attA, hash := e.seedAccessRun("LA", 400, content)
	attB, _ := e.seedAccessRun("LB", 400, content)
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	// The blob was read through run A's byte plane YESTERDAY (the stamp
	// the plane landed after the flush); neither run was read itself.
	e.exec(`UPDATE blobs SET last_accessed_at = ? WHERE hash = ?`, e.fakeNow.Add(-24*time.Hour).Unix(), hash)
	s := e.runGC()
	// B's ref is held (the blob's stamp propagates to B's effective
	// access); so is A's — one shared read holds every referring tier.
	if e.attGone(attB) {
		t.Fatal("the shared blob's read must hold run B's attachment tier (the stamp propagates)")
	}
	if e.attGone(attA) {
		t.Fatal("the shared blob's read holds A's tier too (the same effective access)")
	}
	if s.AccessHeldAttachments != 2 {
		t.Fatalf("held attachments = %d, want 2 (both runs' refs are held by the one shared read)", s.AccessHeldAttachments)
	}
	if s.AccessHeldAttachmentBytes != 400 {
		t.Fatalf("held attachment bytes = %d, want 400 (each tier's own held set: 2 × the 200-byte declared size)", s.AccessHeldAttachmentBytes)
	}
}

// TestAccessGraceMaintenanceReadsNeverStamp pins design §7.15: the
// sweep's verify probes (and its listings) read the world and leave every
// stamp unchanged — the closed list of stamping call sites is the serving
// handlers alone. The seeded live ledger row whose object is absent
// forces one real presence probe.
func TestAccessGraceMaintenanceReadsNeverStamp(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedFloorFillers()
	// Pin the run: never-read and past its TTL it would DIE in the same
	// sweep (the age-only law), and the cell reads its stamp after — the
	// pin keeps the row in the world without any read.
	e.exec(`UPDATE testruns SET pinned = 1 WHERE id = 'L1'`)
	// A live ledger row with no object: the verify phase probes it.
	e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as)
	        VALUES (?, 'orphan-probe-hash', 10, 0, 1, ?, 'blob')`, model.DefaultOrgID, e.ago(400))
	e.runGC()
	// No probe or listing stamped anything: the run's stamp and every
	// blobs row's stamp are unchanged (0 = never read).
	if got := e.runStamp("L1"); got != 0 {
		t.Fatalf("the sweep's probes stamped the run: %d, want 0 (internal reads never stamp)", got)
	}
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM blobs WHERE last_accessed_at != 0`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("the sweep's probes stamped %d blob rows, want 0 (err %v)", n, err)
	}
}

// TestAccessGraceDryRunReportsTheHeldSetAndWritesNothing pins design
// §7.16: the dry run computes and reports the held counts and bytes
// (the same code path) without writing — no tombstone, no delete, no
// stamp movement.
func TestAccessGraceDryRunReportsTheHeldSetAndWritesNothing(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	attID, hash := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	e.opts.DryRun = true
	s := e.runGC()
	if s.AccessHeldTestRuns != 1 || s.AccessHeldAttachments != 1 || s.AccessHeldRawResults != 1 {
		t.Fatalf("the dry run's held report: testruns %d attachments %d raw %d, want 1/1/1",
			s.AccessHeldTestRuns, s.AccessHeldAttachments, s.AccessHeldRawResults)
	}
	if s.AccessHeldTestRunBytes != 200 || s.AccessHeldAttachmentBytes != 200 {
		t.Fatalf("the dry run's held bytes: testrun %d attachment %d, want 200/200", s.AccessHeldTestRunBytes, s.AccessHeldAttachmentBytes)
	}
	// Writes nothing.
	if e.attGone(attID) {
		t.Fatal("the dry run tombstoned a held ref — it writes nothing")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("the dry run deleted the held run — it writes nothing")
	}
	if n := e.count(`SELECT COUNT(*) FROM run_purge_tombstones`); n != 0 {
		t.Fatal("the dry run wrote a run-purge tombstone — it writes nothing")
	}
	if got := e.runStamp("L1"); got != e.fakeNow.Add(-24*time.Hour).Unix() {
		t.Fatalf("the dry run moved the run's stamp: %d", got)
	}
}

// TestAccessGraceQuotaWalkStaysAccessBlind pins design §7.17 (R8): an
// over-quota scope whose oldest deletable data was read within the grace
// still tombstones — the quota is the SPACE trigger, not the age
// trigger; the object sweeps (not the walk) hold recently read bytes.
func TestAccessGraceQuotaWalkStaysAccessBlind(t *testing.T) {
	e := newQuotaEnv(t)
	atts := []qAtt{
		{name: "large-new", mime: "application/octet-stream", size: 200, ageDays: 2},
		{name: "large-old", mime: "application/octet-stream", size: 200, ageDays: 30},
	}
	e.seedProject("p1", atts)
	e.bootstrapLedger()
	// A quota the ATTACHMENTS tier alone meets (400 used, 250 ceiling:
	// the oldest large ref tombstones, 200 stays) — so the pin reads the
	// walk's own tombstone, not a result-row cascade.
	e.view.Quota.Projects["p1"] = 250
	// The oldest deletable blob's run was READ NOW (within the grace):
	// the run's stamp is fresh — the walk must not care.
	e.exec(`UPDATE testruns SET last_accessed_at = ? WHERE id = 'L-p1'`, e.fakeNow.Unix())
	s := e.runQuota()
	// The oldest large ref is tombstoned BY THE WALK: its row stands,
	// tombstoned (a cascade would have taken the row whole).
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE id = 'a-p1-1' AND deleted_at IS NOT NULL`); n != 1 {
		t.Fatalf("the quota walk must stay access-blind: the oldest large ref must stand tombstoned by the walk (%d rows, summary %+v)", n, s)
	}
	if !e.attLive("a-p1-0") {
		t.Fatal("the newer large ref must stay live (the quota is met)")
	}
	if u, err := ProjectUsage(context.Background(), e.d, "p1"); err != nil || u != 200 {
		t.Fatalf("usage after enforcement = %d (%v), want 200", u, err)
	}
	if len(s.Unreachable) != 0 {
		t.Fatalf("unreachable = %v, want none (the walk is not held)", s.Unreachable)
	}
}

// --- the migration's effective read at the sweep's comparison (§7.18's
// third arm, over the ops seam): a blobs row's stamp reads 0 → its
// effective access is its own write.

func TestAccessGraceBlobSweepHoldsRecentlyReadUnreferencedBlob(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedFloorFillers()
	// An UNREFERENCED blob (no live ref row) with a ledger row, its
	// object past the sweep's 7-day window, read yesterday: the sweep's
	// own access condition holds it (R7 — the lanes that release without
	// the grace), and the first sweep past the access takes it.
	content := namedBytes("unref.bin", 90)
	hash := attachmentHash(e.t, content)
	if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
		e.t.Fatal(err)
	}
	e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, stored_as)
	        VALUES (?, ?, 90, 0, 0, ?, 'blob')`, model.DefaultOrgID, hash, e.ago(400))
	e.exec(`UPDATE blobs SET last_accessed_at = ? WHERE hash = ?`, e.fakeNow.Add(-24*time.Hour).Unix(), hash)
	s := e.runGC()
	if s.AccessHeldBlobs != 1 || s.AccessHeldBlobBytes != 90 {
		t.Fatalf("held blobs = %d/%d, want 1/90 (the unreferenced blob stands one grace)", s.AccessHeldBlobs, s.AccessHeldBlobBytes)
	}
	if !e.blobExists(hash) {
		t.Fatal("the recently read unreferenced blob must stand one grace past its last reference's release")
	}
	// The first sweep past the access takes it.
	e.fakeNow = e.fakeNow.Add(15 * 24 * time.Hour)
	s2 := e.runGC()
	if s2.AccessHeldBlobs != 0 || e.blobExists(hash) {
		t.Fatalf("the first sweep past the access must take the unreferenced blob (held %d)", s2.AccessHeldBlobs)
	}
}
