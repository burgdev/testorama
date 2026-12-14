// Storage-analytics + retention amendments (openspec
// add-storage-analytics-retention): the pin rung, the org keep-floor, the
// >50% mass-deletion guard + confirm token, shorten-only project
// overrides, sweep-before-quota ordering, pinned quota-unreachable, and
// the usage_snapshots/DB-bytes surface (A1–A7).
package ops

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// --- A1: shorten-only project overrides ------------------------------------------

func TestProjectOverrideShortenOnly(t *testing.T) {
	// The fix-first ruling: a stale LONGER override CLAMPS to the org
	// default with a loud warning — never an org-wide halt (the house
	// self-heal precedent). A clean project in the same dir keeps its own
	// (shorter) override; resolution succeeds for both.
	extend := 400 // past every default
	short := 5
	bigMB := 5000
	dir := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"greedy":  {Retention: config.ProjectRetentionFile{TestRunDays: &extend}},
		"bigtier": {Retention: config.ProjectRetentionFile{LargeSizeMB: &bigMB}},
		"lean":    {Retention: config.ProjectRetentionFile{RawPassedDays: &short}},
	}}
	view, err := ResolveRetention(EnvLadder{}, dir)
	if err != nil {
		t.Fatalf("a stale longer override must clamp, not halt the org: %v", err)
	}
	// The stale overrides resolve to the ORG DEFAULT (the whole project
	// retention surface, ladder included).
	if got := view.LadderFor("greedy"); got != DefaultLadder() {
		t.Fatalf("stale testrun_days override must clamp to the org default: %+v", got)
	}
	if got := view.LadderFor("bigtier"); got != DefaultLadder() {
		t.Fatalf("a larger large_size_mb is also an extension — must clamp: %+v", got)
	}
	// The clean project keeps its own shorter override.
	if got := view.LadderFor("lean").RawPassedDays; got != 5 {
		t.Fatalf("clean shortening override must apply: %d", got)
	}
}

// TestProjectOverrideClampDropsRules: the clamp is whole — a stale
// override project resolves to the org default INCLUDING rules, so a
// rule that was only legal under the (stale) longer ladder does not
// ride the clamped ladder this run.
func TestProjectOverrideClampDropsRules(t *testing.T) {
	extend := 400
	sixty := 60 // legal only under the stale 400d attachments floor
	dir := &config.DirConfig{Projects: map[string]config.ProjectFile{
		"greedy": {
			Retention:   config.ProjectRetentionFile{AttachmentsDays: &extend},
			Attachments: config.ProjectAttachmentsFile{Rules: []config.AttachmentRuleFile{{Pattern: "type:video/*", PurgeAfterDays: &sixty}}},
		},
	}}
	view, err := ResolveRetention(EnvLadder{}, dir)
	if err != nil {
		t.Fatalf("clamp must resolve: %v", err)
	}
	if got := view.LadderFor("greedy"); got != DefaultLadder() {
		t.Fatalf("clamped ladder: %+v", got)
	}
	if len(view.RulesFor("greedy")) != 0 {
		t.Fatalf("a clamped project carries no rules this run: %+v", view.RulesFor("greedy"))
	}
}

// --- the pin rung (A1/A4) ----------------------------------------------------------

// pinRun pins/unpins by SQL (the API lane pins through the server; the
// sweep only reads the flag).
func (e *gcEnv) pinRun(id string, pin bool) {
	e.t.Helper()
	v := 0
	if pin {
		v = 1
	}
	e.exec(`UPDATE testruns SET pinned = ? WHERE id = ?`, v, id)
}

func TestSweepPinExemptsEveryTTLTier(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	b := namedBytes("big.bin", 200)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
		attachments: []struct {
			name, mime string
			size, age  int
			onFile     string
		}{
			{"big.bin", "application/octet-stream", len(b), 400, "res.json"}},
	})
	e.seedFloorFillers()
	e.pinRun("L1", true)
	s := e.runGC()
	if s.TestRunsDeleted != 0 || s.ResultsDeleted != 0 || s.AttachmentsTombstoned != 0 {
		t.Fatalf("a pinned run must be exempt from every TTL tier: %+v", s)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1' AND pinned = 1`); n != 1 {
		t.Fatal("pinned run row must survive")
	}
	if e.rawPruned("r1") || e.attDeleted("a1") {
		t.Fatal("pinned run's raw and attachment refs must survive the sweep")
	}
	// Unpin: the next sweep applies the ladder.
	e.pinRun("L1", false)
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("unpinned expired run must purge on the next sweep")
	}
}

func TestSweepPinNeverUnhides(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	e.seedFloorFillers()
	e.exec(`UPDATE testruns SET hidden = 1, hidden_by = 'u', hidden_at = ?, hidden_reason = 'ops' WHERE id = 'L1'`,
		e.ago(500))
	e.pinRun("L1", true)
	e.runGC()
	var hidden int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT hidden FROM testruns WHERE id = 'L1'`).Scan(&hidden); err != nil || hidden != 1 {
		t.Fatalf("pin must never un-hide (hidden=%d err=%v)", hidden, err)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("pinned hidden run must survive the TTL sweep")
	}
}

func TestSweepHiddenStillSweeps(t *testing.T) {
	// hidden ≠ retained: a hidden run WITHOUT purge intent still dies on
	// its TTL (hiding changes visibility, not retention).
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	e.seedFloorFillers()
	e.exec(`UPDATE testruns SET hidden = 1, hidden_by = 'u', hidden_at = ?, hidden_reason = 'ops' WHERE id = 'L1'`,
		e.ago(500))
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("hidden runs still sweep on TTL")
	}
}

func TestSweepDeleteIntentIsPinBlind(t *testing.T) {
	// An explicit DELETE (hide + purge past the grace window) is the
	// deletion machinery's own confirmed irreversible action: a pin cannot
	// cancel it (documented decision; the pin API cannot resurrect either).
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 1,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 1}},
	})
	e.seedFloorFillers()
	e.exec(`UPDATE testruns SET hidden = 1, purge = 1, hidden_by = 'u', hidden_at = ? WHERE id = 'L1'`,
		e.ago(30)) // past the grace window
	e.pinRun("L1", true)
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("purge-marked run past grace must hard-delete even while pinned")
	}
}

// --- A6: keep-floor + mass-deletion guard ------------------------------------------

func TestSweepKeepFloor(t *testing.T) {
	// Three equally expired runs: the 2 newest org-wide survive the floor,
	// the oldest goes. Even a degenerate ladder keeps a viable history.
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('F1', 'p1', 'f', 'finished', 'explicit', ?, ?)`, e.ago(399), e.ago(399))
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('F2', 'p1', 'f', 'finished', 'explicit', ?, ?)`, e.ago(398), e.ago(398))
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != OrgKeepFloor {
		t.Fatalf("keep-floor: %d runs must survive, left %d", OrgKeepFloor, n)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the oldest run is outside the floor and must purge")
	}
}

func TestSweepMassDeletionGuardAndConfirm(t *testing.T) {
	// 6 runs, 5 expired: the keep-floor shields the 2 newest (FRESH + F4),
	// so the projection is 4/6 > 50% — the enforcing sweep refuses without
	// the token; the dry run REPORTS it and the token; the confirmed run
	// proceeds; a stale token (changed world) refuses again.
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	for i, id := range []string{"F1", "F2", "F3", "F4"} {
		age := 399 - i // distinct ages: the floor's newest-2 are deterministic
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		        VALUES (?, 'p1', 'f', 'finished', 'explicit', ?, ?)`, id, e.ago(age), e.ago(age))
	}
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('FRESH', 'p1', 'f', 'finished', 'explicit', ?, ?)`, e.ago(1), e.ago(1))

	e.opts.DryRun = true
	dry := e.runGC()
	if !dry.MassDeletion || dry.ConfirmToken == "" {
		t.Fatalf("dry run must report the mass deletion + token: %+v", dry)
	}
	if dry.RunsTotal != 6 || dry.RunsProjected != 4 {
		t.Fatalf("projection: %+v", dry)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 6 {
		t.Fatal("dry run must not mutate")
	}

	e.opts.DryRun = false
	_, err := RunGC(context.Background(), e.d, e.store, e.view, e.opts)
	if !errors.Is(err, ErrSweepConfirmRequired) {
		t.Fatalf("enforcing run without the token must refuse, got %v", err)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 6 {
		t.Fatal("refused sweep must not mutate")
	}

	e.opts.Confirm = dry.ConfirmToken
	s := e.runGC()
	if s.TestRunsDeleted != 4 {
		t.Fatalf("confirmed sweep must delete the projection: %+v", s)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 2 {
		t.Fatalf("post-confirm world: %d runs left (keep-floor = 2)", n)
	}
}

func TestSweepConfirmTokenBindsToTheProjection(t *testing.T) {
	// The token is a hash of the projected run set: the world moving
	// between preview and execution invalidates it (safe-by-design).
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	for i, id := range []string{"F1", "F2", "F3", "F4"} {
		age := 399 - i
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		        VALUES (?, 'p1', 'f', 'finished', 'explicit', ?, ?)`, id, e.ago(age), e.ago(age))
	}
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('FRESH', 'p1', 'f', 'finished', 'explicit', ?, ?)`, e.ago(1), e.ago(1))
	e.opts.DryRun = true
	token := e.runGC().ConfirmToken
	e.opts.DryRun = false
	// The world moves: the fresh run ages past the ladder → the
	// projection now includes FRESH → a different set → the old token
	// must not confirm it.
	e.exec(`UPDATE testruns SET created_at = ? WHERE id = 'FRESH'`, e.ago(400))
	e.opts.Confirm = token
	if _, err := RunGC(context.Background(), e.d, e.store, e.view, e.opts); !errors.Is(err, ErrSweepConfirmRequired) {
		t.Fatalf("a stale token (changed projection) must refuse, got %v", err)
	}
}

// --- A5: sweep-before-quota + pinned unreachable -----------------------------------

func TestQuotaSweepRunsBeforeEvaluation(t *testing.T) {
	// A retention-expired run exists; the quota job's phase 0 (the pre-
	// quota sweep) takes it BEFORE evaluation — the summary carries the
	// sweep's deletions, and no quota is needed for the bytes to leave.
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "a", mime: "text/plain", size: 100, ageDays: 5}})
	ladder := e.view.Global
	ladder.TestRunDays = 210 // covers raw_failed+grace; L-p1 (391d) expires
	e.view.Global = ladder
	e.seedFloorFillersQuota(t)
	s := e.runQuota()
	if s.SweepRunsDeleted != 1 {
		t.Fatalf("pre-quota sweep must purge the expired run first: %+v", s)
	}
	var runs int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM testruns WHERE id = 'L-p1'`).Scan(&runs); err != nil || runs != 0 {
		t.Fatalf("pre-quota sweep must purge the expired run (left %d err %v)", runs, err)
	}
}

func TestQuotaPinnedUnreachable(t *testing.T) {
	// Over quota with the only over-quota bytes pinned: enforcement may
	// not touch the pinned run, the scope reports quota-unreachable — a
	// defined state, not a hang, and nothing is deleted.
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "a", mime: "text/plain", size: 100, ageDays: 5}})
	e.view.Quota.Projects["p1"] = 1 // byte quota of 1: permanently over
	e.pinQuotaRun(t, "L-p1", true)
	s := e.runQuota()
	if len(s.Unreachable) != 1 || s.Unreachable[0] != "p1" {
		t.Fatalf("pinned-only over-quota must report unreachable: %+v", s.Unreachable)
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE deleted_at IS NULL`); n == 0 {
		t.Fatal("pinned attachments must not be tombstoned by quota")
	}
}

// --- A2/A3/A7: snapshots, probes, dedupe math --------------------------------------

func TestDBBytesProbe(t *testing.T) {
	d, _ := openOpsDB(t)
	n, method, err := DBBytes(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if n <= 0 {
		t.Fatalf("whole-DB bytes must be positive, got %d", n)
	}
	if method != DBBytesSQLite {
		t.Fatalf("sqlite probe must label itself, got %q", method)
	}
}

func TestProjectDBBytesEstimate(t *testing.T) {
	d, _ := openOpsDB(t)
	now := time.Now().UnixMilli()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('pa', 'A', ?)`, now)
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('pb', 'B', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at) VALUES ('c1', 'pa', 'k', 'full-name-hash', 's.t', 't', ?)`, now)
	// A owns 3 of the 4 counted rows → ~3/4 of the whole DB.
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES ('l1', 'pa', 'x', 'finished', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at) VALUES (abs(random()), 'r1', 'l1', 'pa', 'c1', 'f', 1, 'passed', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at) VALUES (abs(random()), 'r2', 'l1', 'pa', 'c1', 'f', 2, 'passed', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES ('l2', 'pb', 'x', 'finished', ?)`, now)
	per, err := ProjectDBBytes(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	whole, _, err := DBBytes(context.Background(), d)
	if err != nil {
		t.Fatal(err)
	}
	if per["pa"] <= 0 || per["pb"] <= 0 {
		t.Fatalf("both projects must carry an estimate: %+v", per)
	}
	if per["pa"]+per["pb"] > whole {
		t.Fatalf("allocation must not exceed the whole DB (%d + %d > %d)", per["pa"], per["pb"], whole)
	}
	if per["pa"] <= per["pb"] {
		t.Fatalf("the row-heavier project must carry the heavier estimate: %+v", per)
	}
}

func TestUsageSnapshotsOrgUnionAndTrend(t *testing.T) {
	// A3's pinned scenario: two projects share ONE blob. Each project's
	// figure counts it fully; the org row counts it ONCE (union of
	// distinct hashes) — per-project figures are non-additive by law.
	d, _ := openOpsDB(t)
	// Fixed mid-day UTC clock RELATIVE TO TODAY: a wall-clock `now`
	// flaked whenever the run crossed UTC midnight (now and now.Add(1h)
	// landed on different bucket days and the "one bucket" assertions
	// saw two) — but the original ABSOLUTE pin (2026-11-10) rotted out
	// of the 7-day history window on 2026-11-17 (cutoff = today-6):
	// mid-day-of-today keeps both properties — one bucket day, never
	// stale.
	today := time.Now().UTC()
	now := time.Date(today.Year(), today.Month(), today.Day(), 12, 0, 0, 0, time.UTC)
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	for _, p := range []string{"pa", "pb"} {
		exec(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`, p, p, now.UnixMilli())
		exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		      VALUES (?, ?, 'k', 'full-name-hash', 's.t', 't', ?)`, "c-"+p, p, now.UnixMilli())
		exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, ?, 'x', 'finished', ?)`,
			"L"+p, p, now.UnixMilli())
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at) VALUES (abs(random()), ?, ?, ?, ?, 'f', 1, 'passed', ?)`,
			"r"+p, "L"+p, p, "c-"+p, now.UnixMilli())
	}
	const size = 1000
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('shared', ?, 0, 2, ?)`, size, now.UnixMilli())
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a1', 'pa', 'Lpa', 'rpa', 'shot.png', 'image/png', ?, 'shared', 'blobs/shared', ?)`, size, now.UnixMilli())
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a2', 'pb', 'Lpb', 'rpb', 'shot.png', 'image/png', ?, 'shared', 'blobs/shared', ?)`, size, now.UnixMilli())

	per, err := ProjectUsageAll(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	global, err := GlobalUsage(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if per["pa"] != size || per["pb"] != size {
		t.Fatalf("each project counts the shared blob fully: %+v", per)
	}
	if global != size {
		t.Fatalf("the org row is the UNION (counts the hash once): %d", global)
	}

	// Snapshot write is idempotent per day; the trend reads back both the
	// org row and each project row.
	if err := WriteUsageSnapshots(ctx, d, now, per, global); err != nil {
		t.Fatal(err)
	}
	later := now.Add(time.Hour)
	if err := WriteUsageSnapshots(ctx, d, later, per, global); err != nil {
		t.Fatal(err)
	}
	orgTrend, err := UsageHistory(ctx, d, "", 7)
	if err != nil || len(orgTrend) != 1 {
		t.Fatalf("org trend: %v %+v", err, orgTrend)
	}
	if orgTrend[0].BlobBytes != size || orgTrend[0].Day != now.UTC().Format("2006-01-02") {
		t.Fatalf("org trend point: %+v", orgTrend[0])
	}
	paTrend, err := UsageHistory(ctx, d, "pa", 7)
	if err != nil || len(paTrend) != 1 || paTrend[0].BlobBytes != size {
		t.Fatalf("project trend: %v %+v", err, paTrend)
	}
	if n := countSnapshots(t, d, `SELECT COUNT(*) FROM usage_snapshots`); n != 3 {
		t.Fatalf("one row per project + the org row, upserted: %d", n)
	}
}

func TestPinnedUsageAll(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('pa', 'A', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at) VALUES ('c1', 'pa', 'k', 'full-name-hash', 's.t', 't', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at, pinned) VALUES ('l1', 'pa', 'x', 'finished', ?, 1)`, now)
	exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at, pinned) VALUES ('l2', 'pa', 'x', 'finished', ?, 0)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at) VALUES (abs(random()), 'r1', 'l1', 'pa', 'c1', 'f', 1, 'passed', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at) VALUES (abs(random()), 'r2', 'l2', 'pa', 'c1', 'f', 1, 'passed', ?)`, now)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h1', 100, 0, 1, ?)`, now)
	exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('h2', 50, 0, 1, ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a1', 'pa', 'l1', 'r1', 'p.png', 'image/png', 100, 'h1', 'blobs/h1', ?)`, now)
	exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	      VALUES (abs(random()), 'a2', 'pa', 'l2', 'r2', 'u.png', 'image/png', 50, 'h2', 'blobs/h2', ?)`, now)
	got, err := PinnedUsageAll(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if got["pa"] != 100 || got[""] != 100 {
		t.Fatalf("only the pinned run's bytes are pin-protected: %+v", got)
	}
}

// --- helpers ------------------------------------------------------------------------

func countSnapshots(t *testing.T, d *db.DB, q string) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), q).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

// seedFloorFillersQuota inserts two fresh runs into the quota world so the
// keep-floor does not shield the seeded expired run from the pre-quota
// sweep.
func (e *quotaEnv) seedFloorFillersQuota(t *testing.T) {
	t.Helper()
	for _, id := range []string{"F1", "F2"} {
		if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
			`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
			 VALUES (?, 'p1', 'f', 'finished', 'explicit', ?, ?)`), id, e.ago(1), e.ago(2)); err != nil {
			t.Fatalf("filler: %v", err)
		}
	}
}

func (e *quotaEnv) pinQuotaRun(t *testing.T, id string, pin bool) {
	t.Helper()
	v := 0
	if pin {
		v = 1
	}
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
		`UPDATE testruns SET pinned = ? WHERE id = ?`), v, id); err != nil {
		t.Fatalf("pin: %v", err)
	}
}

// --- fix-first #1: the pre-quota sweep honors the grace window ---------------------

// TestQuotaPreSweepHonorsGraceDays: the quota job's pre-sweep carries
// GraceDays (DefaultGCGraceDays) — a hidden+purge DELETE marker younger
// than the 7-day undo window survives the pre-quota sweep; one past the
// window dies. Without the fix the cutoff collapsed to "now" and every
// DELETE marker died immediately.
func TestQuotaPreSweepHonorsGraceDays(t *testing.T) {
	mk := func(markerAgeDays int) *quotaEnv {
		e := newQuotaEnv(t)
		e.seedProject("p1", []qAtt{{name: "a.bin", mime: "text/plain", size: 100, ageDays: 3}})
		// Keep the run itself OUT of every TTL tier (seedProject dates it
		// 391d old — past the default 365d run TTL): only the DELETE-intent
		// branch can touch it, which is exactly what's under test.
		ladder := e.view.Global
		ladder.TestRunDays = 400
		e.view.Global = ladder
		e.seedFloorFillersQuota(t)
		e.exec(`UPDATE testruns SET hidden = 1, purge = 1, hidden_by = 'u', hidden_at = ? WHERE id = 'L-p1'`,
			e.ago(markerAgeDays))
		return e
	}
	young := mk(2) // inside the 7-day grace window
	if _, err := RunQuota(context.Background(), young.d, young.store, young.view, young.opts); err != nil {
		t.Fatal(err)
	}
	if n := young.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L-p1'`); n != 1 {
		t.Fatal("a DELETE marker inside the grace window must survive the pre-quota sweep")
	}
	old := mk(30) // past the grace window
	if _, err := RunQuota(context.Background(), old.d, old.store, old.view, old.opts); err != nil {
		t.Fatal(err)
	}
	if n := old.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L-p1'`); n != 0 {
		t.Fatal("a DELETE marker past the grace window must die in the pre-quota sweep")
	}
}

// --- fix-first #2: dry-run writes no snapshot --------------------------------------

// TestQuotaDryRunWritesNoSnapshot: preview never mutates — snapshots
// included. An enforcing run on the same day writes the bucket.
func TestQuotaDryRunWritesNoSnapshot(t *testing.T) {
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "a.bin", mime: "text/plain", size: 100, ageDays: 3}})
	e.opts.DryRun = true
	s := e.runQuota()
	if s.SnapshotWritten {
		t.Fatal("dry-run must not report a snapshot write")
	}
	if n := e.count(`SELECT COUNT(*) FROM usage_snapshots`); n != 0 {
		t.Fatalf("dry-run wrote %d snapshot rows", n)
	}
	e.opts.DryRun = false
	s = e.runQuota()
	if !s.SnapshotWritten {
		t.Fatal("enforcing run must write the snapshot")
	}
	if n := e.count(`SELECT COUNT(*) FROM usage_snapshots`); n != 2 { // p1 + the org row
		t.Fatalf("enforcing run must write one row per project + the org row, got %d", n)
	}
}

// --- fix-first ruling #5: the refusal is visible ------------------------------------

// TestQuotaSweepRefusedSurfacesGuard: when the >50% guard refuses the
// pre-quota sweep, the quota job's OWN summary carries mass_deletion +
// confirm_token (job.finished payload + audit row answer "why did
// enforcement skip" by themselves), enforcement deleted nothing, and the
// read-only reporting still emitted (snapshot written).
func TestQuotaSweepRefusedSurfacesGuard(t *testing.T) {
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "a.bin", mime: "text/plain", size: 100, ageDays: 3}})
	ladder := e.view.Global
	ladder.TestRunDays = 210 // L-p1 (391d) is TTL-expired
	e.view.Global = ladder
	// A >50% world: 6 runs total, 5 expired (2 shielded by the floor) →
	// projection 4/6.
	for i, id := range []string{"F1", "F2", "F3", "F4"} {
		age := 399 - i
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		        VALUES (?, 'p1', 'f', 'finished', 'explicit', ?, ?)`, id, e.ago(age), e.ago(age))
	}
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('FRESH', 'p1', 'f', 'finished', 'explicit', ?, ?)`, e.ago(1), e.ago(1))
	e.view.Quota.Projects["p1"] = 1 // tiny quota: enforcement would act

	s := e.runQuota()
	if !s.SweepRefused || !s.MassDeletion || s.ConfirmToken == "" {
		t.Fatalf("the refusal must surface mass_deletion + confirm_token in the quota summary: %+v", s)
	}
	if s.SweepRunsDeleted != 0 {
		t.Fatalf("a refused sweep deleted nothing: %+v", s)
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE deleted_at IS NOT NULL`); n != 0 {
		t.Fatal("enforcement must skip entirely on a refused sweep (no tombstones)")
	}
	if !s.SnapshotWritten {
		t.Fatal("read-only reporting (snapshot) still emits on a refused run")
	}
	// The token is actionable: an enforcing gc run with it confirms.
	gcOpts := GCOptions{Confirm: s.ConfirmToken, Now: func() time.Time { return e.fakeNow }}
	gcs, err := RunGC(context.Background(), e.d, e.store, e.view, gcOpts)
	if err != nil || gcs.TestRunsDeleted != 4 {
		t.Fatalf("the surfaced token must confirm the sweep: %+v %v", gcs, err)
	}
}

// --- fix-first #4: swept run is tombstoned and cannot re-import ----------------------

// TestSweepTombstonesThenReImport: the deletion-interplay law end to end.
// Stage 1: the attachments layer expires first — the ref TOMBSTONES
// (deleted_at) while the run row lives: the tombstone is the marker that
// survives until the row cascade, and a second sweep pass does not
// resurrect it. Stage 2: the run row expires — the cascade hard-deletes
// the tombstones with it. Stage 3 ("re-import"): the same external_ref +
// the same blob content land again as a NEW run (fresh identity, live
// ref, the blob re-billed) — the OLD run id never comes back.
func TestSweepTombstonesThenReImport(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	b := namedBytes("big.bin", 200)
	hash := attachmentHash(t, b)
	e.seed(seedSpec{testRunAgeDays: 60,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 60}},
		attachments: []struct {
			name, mime string
			size, age  int
			onFile     string
		}{{"big.bin", "application/octet-stream", len(b), 60, "res.json"}},
	})
	e.exec(`UPDATE testruns SET external_ref = 'ci#1' WHERE id = 'L1'`)

	// Stage 1: attachments floor (30d) hit, run row (365d) not yet.
	e.runGC()
	if !e.attDeleted("a1") {
		t.Fatal("expired attachment ref must tombstone at the floor tier")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("run row must live past the attachments tier")
	}
	e.runGC() // a second pass must not resurrect the tombstone
	if !e.attDeleted("a1") {
		t.Fatal("tombstones are sticky: a second sweep cannot resurrect a purged ref")
	}

	// Stage 2: age the run past testrun_days and sweep — the cascade
	// hard-deletes the tombstoned rows with the run. The fillers stay at
	// their seeded timestamps (2d before the ORIGINAL fakeNow = 322d old
	// at the new now): still younger than L1 (381d), so the floor shields
	// them, not L1.
	e.opts = GCOptions{Now: func() time.Time { return e.fakeNow.Add(320 * 24 * time.Hour) }, MaxDeletesPerSec: 0}
	e.seedFloorFillers()
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the expired run row must purge, cascading its tombstones away")
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE id = 'a1'`); n != 0 {
		t.Fatal("the tombstone dies with its run row (the cascade)")
	}

	// Stage 3: "re-import" — same external_ref, same blob content: a NEW
	// run row (fresh identity), a live ref, the blob re-billed. The old
	// id stays gone: a re-import cannot resurrect the swept run.
	now := e.opts.Now().UnixMilli()
	e.exec(`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('NEW1', 'p1', 'ci#1', 'l', 'finished', 'explicit', ?, ?)`, now, now)
	e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
	        VALUES (abs(random()), 'r9', 'NEW1', 'p1', 'c1', 'res.json', 9, 'passed', ?)`, now)
	e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (abs(random()), 'a9', 'p1', 'NEW1', 'r9', 'big.bin', 'application/octet-stream', ?, ?, 'blobs/'+?, ?)`,
		len(b), hash, hash, now)
	if _, _, err := e.store.PutIfAbsent(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(b)); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the swept run must stay gone (re-import never resurrects)")
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE id = 'a9' AND deleted_at IS NULL`); n != 1 {
		t.Fatal("the re-imported content lands as a NEW live ref")
	}
	// And the re-imported run is a first-class citizen of the next sweep
	// (young, nothing expires; the blob ledger bills it again via the
	// quota reconcile path — refcount visibility is the ingest lane's).
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'NEW1'`); n != 1 {
		t.Fatal("the young re-imported run must survive the sweep")
	}
}

// --- fix-first #3: the floor shields non-live runs only -----------------------------

// TestKeepFloorExcludesLiveRuns: live runs never consume floor slots
// (they are TTL-exempt already) — with 2 live runs as the org's newest,
// the finished history still gets its OrgKeepFloor shield. Hidden runs
// DO count toward the floor (hidden ≠ retained: they are real runs).
func TestKeepFloorExcludesLiveRuns(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400, // OLD1: TTL-expired
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	// The org's newest two are LIVE (still ingesting) — without the
	// fix they consumed the floor slots and OLD1 lost its shield.
	for _, id := range []string{"LV1", "LV2"} {
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at)
		        VALUES (?, 'p1', 'live', 'live', ?)`, id, e.ago(1))
	}
	// The finished shield set: OLD1 + MID (the 2 newest NON-LIVE runs).
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('MID', 'p1', 'm', 'finished', 'explicit', ?, ?)`, e.ago(399), e.ago(399))
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES ('OLDER', 'p1', 'o', 'finished', 'explicit', ?, ?)`, e.ago(400), e.ago(400))
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 4 { // 2 live + the 2-newest-non-live floor (MID, OLDER)
		t.Fatalf("live runs must not consume floor slots: %d runs left", n)
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the oldest non-live run outside the floor must purge")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'OLDER'`); n != 1 {
		t.Fatal("OLDER is the 2nd-newest non-live run — the floor shields it")
	}
	// Hidden runs count toward the floor: hide MID, and the floor still
	// shields exactly the two newest non-live (hidden) runs.
	e.exec(`UPDATE testruns SET hidden = 1, hidden_by = 'u', hidden_at = ? WHERE id = 'MID'`, e.ago(1))
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 4 {
		t.Fatalf("hidden runs are real runs and stay shielded by the floor: %d left", n)
	}
}
