package ops

// access_held_test.go — the held-back report's own pins (openspec
// add-access-aware-retention, design §4 and §7.16): every per-tier figure
// read on its own, on both engines; the delete-intent lane's runs are not
// "held"; a shared blob counts once within a tier; the two object-plane
// pieces (the pack's own grace, a packed member's raw bytes); and the run
// read too late to be held keeps its objects.

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// heldReportPin is the held report's body over whichever engine newEnv
// boots: one run read yesterday (held at every tier it stands past) beside
// one never read (dies). Each figure must name the HELD run alone.
func heldReportPin(t *testing.T, newEnv func(*testing.T) *gcEnv) {
	e := newEnv(t)
	var logs bytes.Buffer
	e.opts.Log = slog.New(slog.NewTextHandler(&logs, nil))
	_, hash := e.seedAccessRun("L1", 400, namedBytes("held.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	_, dyingHash := e.seedAccessRun("L2", 400, namedBytes("dying.bin", 300))
	e.seedBlobRow(dyingHash, 300, 400)
	e.seedFloorFillers()
	read := e.fakeNow.Add(-24 * time.Hour).Unix()
	e.stampRun("L1", read)

	s := e.runGC()
	if s.Errors != 0 {
		t.Fatalf("the sweep logged errors: %d\n%s", s.Errors, logs.String())
	}
	got := [6]int64{s.AccessHeldTestRuns, s.AccessHeldTestRunBytes, s.AccessHeldResults,
		s.AccessHeldResultBytes, s.AccessHeldAttachments, s.AccessHeldAttachmentBytes}
	if want := [6]int64{1, 200, 1, 200, 1, 200}; got != want {
		t.Fatalf("held testruns/bytes, results/bytes, attachments/bytes = %v, want %v (the read run alone)", got, want)
	}
	// The operator's why: the held run's line names its effective access.
	at := "effective_access=" + time.Unix(read, 0).UTC().Format(time.RFC3339)
	if !strings.Contains(logs.String(), "run=L1 "+at) {
		t.Fatalf("the held run's log line must carry %q:\n%s", at, logs.String())
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id IN ('L1','L2')`); n != 1 {
		t.Fatalf("runs left = %d, want the held one alone", n)
	}
}

// TestAccessGraceHeldLineNamesTheReadNotAWrite pins design R2 at the log
// line: the effective access is the newest READ. A never-read pack written
// after the run's last read does not replace it.
func TestAccessGraceHeldLineNamesTheReadNotAWrite(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	var logs bytes.Buffer
	e.opts.Log = slog.New(slog.NewTextHandler(&logs, nil))
	e.seedAccessRun("L1", 400, namedBytes("held.bin", 200))
	e.seedFloorFillers()
	read := e.fakeNow.Add(-10 * 24 * time.Hour).Unix()
	e.stampRun("L1", read)
	e.exec(`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, format_version, created_at, missing_at, last_accessed_at)
	        VALUES ('b-L1', ?, 'p1', 'L1', 'p/p1/l/L1/packs/b-L1', 'x', 10, 1, 1, ?, 0, 0)`, model.DefaultOrgID, e.ago(2))
	e.runGC()
	at := "effective_access=" + time.Unix(read, 0).UTC().Format(time.RFC3339)
	if !strings.Contains(logs.String(), "run=L1 "+at) {
		t.Fatalf("the held run's log line must carry %q:\n%s", at, logs.String())
	}
}

func TestAccessGraceHeldReport(t *testing.T) {
	heldReportPin(t, func(t *testing.T) *gcEnv { return newGCEnv(t, Ladder{}, nil) })
}

func TestAccessGraceHeldReportPostgres(t *testing.T) {
	heldReportPin(t, newPGGCEnv)
}

// TestAccessGraceDeleteIntentIsNotCountedHeld pins design R9: an explicit
// delete past its undo window takes a run read yesterday, and nothing of
// it is reported as held by the grace.
func TestAccessGraceDeleteIntentIsNotCountedHeld(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, hash := e.seedAccessRun("L1", 400, namedBytes("att.bin", 200))
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("L1", e.fakeNow.Add(-24*time.Hour).Unix())
	e.exec(`UPDATE testruns SET hidden = 1, purge = 1, hidden_at = ? WHERE id = 'L1'`, e.ago(30))
	s := e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the delete-intent lane is access-blind: the run must die")
	}
	got := [3]int64{s.AccessHeldTestRuns, s.AccessHeldResults, s.AccessHeldAttachments}
	if got != [3]int64{} {
		t.Fatalf("held testruns, results, attachments = %v for a deleted run, want none", got)
	}
}

// TestAccessGraceHeldBytesCountASharedBlobOnce pins design §4: within a
// tier a shared blob counts once, across the IN-list chunks too.
func TestAccessGraceHeldBytesCountASharedBlobOnce(t *testing.T) {
	old := inListChunk
	inListChunk = 1
	t.Cleanup(func() { inListChunk = old })
	e := newGCEnv(t, Ladder{}, nil)
	content := namedBytes("shared.bin", 200)
	_, hash := e.seedAccessRun("LA", 400, content)
	e.seedAccessRun("LB", 400, content)
	e.seedBlobRow(hash, 200, 400)
	e.seedFloorFillers()
	e.stampRun("LA", e.fakeNow.Add(-24*time.Hour).Unix())
	e.stampRun("LB", e.fakeNow.Add(-24*time.Hour).Unix())
	s := e.runGC()
	got := [3]int64{s.AccessHeldTestRunBytes, s.AccessHeldResultBytes, s.AccessHeldAttachmentBytes}
	// The attachments tier sums its refs' declared sizes (design §4).
	if want := [3]int64{200, 200, 400}; got != want {
		t.Fatalf("held testrun, result, attachment bytes = %v, want %v", got, want)
	}
}

// TestAccessGracePackSweepHoldsRecentlyReadUnheldPack pins the storage
// delta's scenario "A recently read unheld pack stands one grace".
func TestAccessGracePackSweepHoldsRecentlyReadUnheldPack(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 20})
	key, _ := e.seedPack(t, "2123456789abcdef0123456789abcdef", 30, map[string][]byte{
		"unheld.txt": []byte("nothing names these bytes"),
	})
	var size int64
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT size FROM raw_packs WHERE storage_key = ?`, key).Scan(&size); err != nil {
		t.Fatal(err)
	}
	e.exec(`UPDATE raw_packs SET last_accessed_at = ? WHERE storage_key = ?`,
		e.fakeNow.Add(-24*time.Hour).Unix(), key)
	s := e.runGC()
	if s.AccessHeldPacks != 1 || s.AccessHeldPackBytes != size || s.PacksDeleted != 0 {
		t.Fatalf("held packs = %d/%d deleted %d, want 1/%d and 0", s.AccessHeldPacks, s.AccessHeldPackBytes, s.PacksDeleted, size)
	}
	e.fakeNow = e.fakeNow.Add(15 * 24 * time.Hour)
	if s2 := e.runGC(); s2.PacksDeleted != 1 || s2.AccessHeldPacks != 0 {
		t.Fatalf("the first sweep past the access must take the pack: deleted %d held %d", s2.PacksDeleted, s2.AccessHeldPacks)
	}
}

// TestAccessGraceHeldRawBytesOfAPackedMember pins design R10: a held raw
// result whose file is a pack member counts the member's recorded size.
func TestAccessGraceHeldRawBytesOfAPackedMember(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 20, results: []struct {
		file   string
		status string
		age    int
	}{{"a-result.json", "passed", 20}}})
	raw := []byte(`{"name":"a","status":"passed","start":1,"stop":2}`)
	_, refs := e.seedPack(t, "3123456789abcdef0123456789abcdef", 20, map[string][]byte{"a-result.json": raw})
	e.exec(`UPDATE upload_files SET storage_key = ? WHERE testrun_id = 'L1'`, refs["a-result.json"])
	e.exec(`UPDATE testruns SET last_accessed_at = ? WHERE id = 'L1'`, e.fakeNow.Add(-24*time.Hour).Unix())
	s := e.runGC()
	if s.AccessHeldRawResults != 1 || s.AccessHeldRawBytes != int64(len(raw)) {
		t.Fatalf("held raw = %d results / %d bytes, want 1 / %d", s.AccessHeldRawResults, s.AccessHeldRawBytes, len(raw))
	}
}

// stampOnMessage is a log sink that stamps a run the moment the sweep logs
// msg: a reader's flush landing between the sweep's list of dying runs and
// its delete.
type stampOnMessage struct {
	msg   string
	stamp func()
}

func (h stampOnMessage) Enabled(context.Context, slog.Level) bool { return true }
func (h stampOnMessage) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h stampOnMessage) WithGroup(string) slog.Handler            { return h }
func (h stampOnMessage) Handle(_ context.Context, r slog.Record) error {
	if strings.Contains(r.Message, h.msg) {
		h.stamp()
	}
	return nil
}

// TestAccessGraceLateReadKeepsTheSurvivingRunsObjects: a run the delete
// spares must keep everything under its storage prefix.
func TestAccessGraceLateReadKeepsTheSurvivingRunsObjects(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seedAccessRun("LH", 400, namedBytes("held.bin", 200))
	e.seedAccessRun("LD", 400, namedBytes("dying.bin", 300))
	e.seedFloorFillers()
	e.stampRun("LH", e.fakeNow.Add(-24*time.Hour).Unix())
	kept := "p/p1/l/LD/report/index.html"
	if _, err := e.store.Put(context.Background(), kept, bytes.NewReader([]byte("run-lifetime object"))); err != nil {
		t.Fatal(err)
	}
	fired := false
	e.opts.Log = slog.New(stampOnMessage{msg: "held by the access grace", stamp: func() {
		fired = true
		e.stampRun("LD", e.fakeNow.Unix())
	}})
	s := e.runGC()
	if !fired {
		t.Fatal("the hook never ran: the cell proves nothing")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'LD'`); n != 1 {
		t.Fatalf("the late-read run must survive the delete (rows %d, summary %+v)", n, s)
	}
	ok, err := e.store.Exists(context.Background(), kept)
	if err != nil || !ok {
		t.Fatalf("the surviving run's object was swept with the dying prefixes (exists %v, err %v)", ok, err)
	}
}
