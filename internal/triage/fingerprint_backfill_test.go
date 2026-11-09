package triage

// fingerprint_backfill_test.go — the flip-law gates (openspec
// add-triage-fingerprint-scope): the recompute pass moves stored
// identity under the current effective config, never auto-merges
// colliding defects, folds colliding OPEN suggestions, skips seedless
// rows loudly, and is idempotent. The identical portable SQL runs on
// SQLite (always) and Postgres (testcontainers, docker-skip noted) —
// parity by construction.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// bfEnv is a match env (full result seeding) for flip stories driven
// through the matcher.
type bfEnv struct {
	matchEnv
}

func newBfEnv(t *testing.T) *bfEnv {
	t.Helper()
	e := newMatchEnv(t)
	return &bfEnv{matchEnv: *e}
}

// TestBackfillFlipScopedToUnscoped — the upgrade story in one test: a
// CASE-SCOPED deployment (the historical default) splits the same
// failure across two cases into two defects; the owner's ruling flips
// the posture; the admin recompute completes the flip: both defects
// re-derive to the SAME unscoped fingerprint (still two defects —
// never an auto-merge; matching prefers the ordered first), and a
// fresh failure of the shape attaches again instead of over-splitting.
func TestBackfillFlipScopedToUnscoped(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	// The deployment ran case-scoped (triage.yaml), two cases, same
	// failure shape.
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "expected 'OK' got 'CARD_DECLINED'"
	trace := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"
	seed := func(rid, cid string) {
		e.seedResultFull(t, rid, cid, "failed", msg, trace)
	}
	seed("r1", "c1")
	e.consumer.initCursor(ctx)
	if err := e.consumer.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	seed("r2", "c2")
	if err := e.consumer.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("scoped posture: want 2 open suggestions (one per case), got %d (err %v)", len(items), err)
	}
	out1, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	out2, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[1].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	d1, d2 := out1.Defect, out2.Defect
	if d1.Fingerprint == d2.Fingerprint {
		t.Fatal("scoped posture did not split the cases — the fixture is wrong")
	}

	// THE FLIP: the owner's ruling (unscoped default) lands as the
	// global row; the admin runs the recompute.
	unscoped := false
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &unscoped}); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DefectsMoved != 2 {
		t.Fatalf("recompute moved %d defects, want 2 (both re-derived under the unscoped formula)", rep.DefectsMoved)
	}
	if rep.DefectsSkippedSeedless != 0 {
		t.Fatalf("recompute skipped %d seedless defects, want 0", rep.DefectsSkippedSeedless)
	}

	// Both defects still exist (NEVER an auto-merge) and now share the
	// fingerprint; the stored signatures carry the root-cause window.
	var fps []string
	rows, err := e.d.Read.QueryContext(ctx, e.d.Rebind(
		`SELECT fingerprint FROM defects WHERE id IN (?, ?) ORDER BY created_at, id`), d1.ID, d2.ID)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var fp string
		_ = rows.Scan(&fp)
		fps = append(fps, fp)
	}
	rows.Close()
	if len(fps) != 2 || fps[0] != fps[1] {
		t.Fatalf("recompute did not collapse the identity: %v (want one shared unscoped fingerprint, two defects)", fps)
	}

	// A FRESH failure of the shape attaches again (the flip completed —
	// no silent over-split), to the ordered-first defect.
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	if err := e.consumer.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	var stamped string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT COALESCE(defect_id,'') FROM test_results WHERE id = 'r3'`)).Scan(&stamped); err != nil {
		t.Fatal(err)
	}
	if stamped == "" {
		t.Fatal("the fresh failure after the flip produced no attach — the flip over-split silently (the forbidden outcome)")
	}
	if stamped != d1.ID && stamped != d2.ID {
		t.Fatalf("the fresh failure attached to %q, want one of the recomputed twins (%s / %s)", stamped, d1.ID, d2.ID)
	}

	// Idempotence: the second pass moves nothing.
	rep2, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.DefectsMoved != 0 || rep2.SuggestionsFolded != 0 {
		t.Fatalf("second recompute was not free: moved %d, folded %d (want 0/0)", rep2.DefectsMoved, rep2.SuggestionsFolded)
	}
}

// TestBackfillFoldsCollidingSuggestions: two open suggestions whose
// recomputed fingerprints collide fold into ONE open row (the queue is
// an aggregate — occurrences summed), never a defect merge.
func TestBackfillFoldsCollidingSuggestions(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "expected 'OK' got 'DECLINED'"
	trace := "at ShopTests.pay (pay.spec.ts:7)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.consumer.initCursor(ctx)
	_ = e.consumer.pollOnce(ctx)
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	_ = e.consumer.pollOnce(ctx)

	before, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(before) != 2 {
		t.Fatalf("scoped posture: want 2 open suggestions, got %d (err %v)", len(before), err)
	}

	// Flip to unscoped + recompute: both rows re-derive to one identity.
	unscoped := false
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &unscoped}); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SuggestionsFolded != 1 {
		t.Fatalf("recompute folded %d suggestions, want 1", rep.SuggestionsFolded)
	}
	after, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(after) != 1 {
		t.Fatalf("post-recompute queue has %d open fingerprint rows, want 1 (err %v)", len(after), err)
	}
	if after[0].Occurrences != 2 {
		t.Fatalf("the folded row carries %d occurrences, want 2 (aggregated)", after[0].Occurrences)
	}
}

// TestBackfillSkipsSeedlessLoudly: a defect with no occurrence and no
// stored seed keeps its identity (the report names it — never a guess).
func TestBackfillSkipsSeedlessLoudly(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	// the project row the create's existence check wants
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	d, err := e.svc.CreateDefect(ctx, "user:t", "p1", "orphan defect", "product", "fp-stale", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	// ensure the project row exists for CreateDefect (it does not check).
	rep, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DefectsSkippedSeedless != 1 {
		t.Fatalf("recompute skipped %d seedless defects, want 1", rep.DefectsSkippedSeedless)
	}
	if len(rep.SkippedDefectIDs) != 1 || rep.SkippedDefectIDs[0] != d.ID {
		t.Fatalf("the report must name the seedless defect, got %v", rep.SkippedDefectIDs)
	}
	var fp string
	_ = e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT fingerprint FROM defects WHERE id = ?`), d.ID).Scan(&fp)
	if fp != "fp-stale" {
		t.Fatalf("the seedless defect's identity moved: %q, want the stored %q", fp, "fp-stale")
	}
}

// TestRootCauseGroupSurface — addendum 2's feed: the group lists the
// OTHER mergeable defects sharing this defect's root-cause signature
// (the bottom window), honors the visibility gate (a foreign defect is
// a plain 404), and answers empty for a root-cause-less defect.
func TestRootCauseGroupSurface(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	// Two per-test variants (per-test MESSAGE lines — the realistic
	// conquest shape: each test names its own endpoint — same raise
	// chain, different entry frames) under the TOP anchor = two defects
	// that SHARE the root-cause identity.
	msgOf := func(test string) string {
		return "GET https://api.conquest.example/v2/payments/" + test + "/declined returned 402"
	}
	variant := func(test string) string {
		return "at Fixture." + test + " (conquest_spec.ts:11)\n" +
			"at ShopTests." + test + " (shop.spec.ts:42)\n" +
			"at raise chain.gateway (gw.go:3)\n" +
			"at raise chain.payments (pay.go:88)\n" +
			"at raise chain.retry (retry.go:12)"
	}
	mk := func(rid, cid, test string) *Defect {
		e.seedResultFull(t, rid, cid, "failed", msgOf(test), variant(test))
		e.consumer.initCursor(ctx)
		if err := e.consumer.pollOnce(ctx); err != nil {
			t.Fatal(err)
		}
		items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
		if err != nil || len(items) != 1 {
			t.Fatalf("want 1 open suggestion, got %d (err %v)", len(items), err)
		}
		out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
		if err != nil {
			t.Fatal(err)
		}
		return out.Defect
	}
	d1 := mk("r1", "c1", "testA")
	d2 := mk("r2", "c2", "testB")
	if d1.ID == d2.ID {
		t.Fatal("the top-anchored variants merged into one defect — the fixture is wrong")
	}

	g, err := e.svc.RootCauseGroup(ctx, "p1", d1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if g.DefectTotal != 1 || len(g.Defects) != 1 || g.Defects[0].ID != d2.ID {
		t.Fatalf("root-cause group = %+v, want exactly the other variant (%s)", g, d2.ID)
	}
	if g.Defects[0].Title == "" || g.Defects[0].Occurrences < 1 {
		t.Fatalf("group member is not display-ready: %+v", g.Defects[0])
	}
	// the open suggestion count rides along (r3 joins the chain)
	e.seedResultFull(t, "r3", "c3", "failed", msgOf("testC"), variant("testC"))
	_ = e.consumer.pollOnce(ctx)
	g2, err := e.svc.RootCauseGroup(ctx, "p1", d1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if g2.OpenSuggestions != 1 {
		t.Fatalf("open suggestion count = %d, want 1 (the third variant rides the chain)", g2.OpenSuggestions)
	}

	// A foreign defect is the honest 404.
	if _, err := e.svc.RootCauseGroup(ctx, "no-such-project", d1.ID); err == nil {
		t.Fatal("a foreign project's group read must fail, not leak")
	}
}

// --- the dual-dialect parity gates ---------------------------------------------

// runFingerprintBackfillGates seeds the dialect-agnostic fixture and
// asserts the recompute pass's portable SQL end to end: defect
// re-derivation, twin survival (no auto-merge), suggestion re-key and
// idempotence.
func runFingerprintBackfillGates(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	exec := func(q string, as ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), as...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('pg1', 'pg1', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, created_at) VALUES ('pgl1', 'pg1', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('pgc1', 'pg1', 'sk-a', 'history-id', 'Case.A', 'A', ?)`, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('pgc2', 'pg1', 'sk-b', 'history-id', 'Case.B', 'B', ?)`, now)
	msg := "expected 'OK' got 'DECLINED'"
	trace := "at ShopTests.checkout (shop.spec.ts:42)"
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	svc := NewService(d, DefaultSettings())
	for i, r := range []struct {
		rid, cid, sk string
		num          int64
	}{{"pgr1", "pgc1", "sk-a", 781}, {"pgr2", "pgc2", "sk-b", 782}} {
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
			  stable_key, message, trace, created_at) VALUES (?, ?, 'pgl1', 'pg1', ?, 'r.json', 1, 'failed', ?, ?, ?, ?)`,
			r.num, r.rid, r.cid, r.sk, msg, trace, now)
		// Two case-scoped-era defects (the historical split), each seeded by
		// its own result's occurrence.
		fp := Fingerprint(scoped, r.sk, "failed", msg, trace)
		exec(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message,
			  created_by, created_at, updated_at, occurrences) VALUES (?, 'pg1', ?, 'known', 'product', ?, ?, 'seed', ?, ?, 1)`,
			"pgd"+string(rune('1'+i)), "defect "+string(rune('1'+i)), fp, msg, now+int64(i), now)
		exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			  VALUES (?, ?, 'pg1', ?, 'pgl1', ?)`, "pgd"+string(rune('1'+i)), r.rid, r.cid, now)
	}
	// One open suggestion keyed to the stale scoped formula of defect 1.
	exec(`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, case_id, result_id,
		  category, state, sample_status, sample_message, sample_trace, occurrences, last_result_id,
		  first_seen_at, last_seen_at, updated_at)
		  VALUES ('pgs1', 'pg1', 'fingerprint', ?, 'pgc1', 'pgr1', 'product', 'open', 'failed', ?, ?, 1, 'pgr1', ?, ?, ?)`,
		Fingerprint(scoped, "sk-a", "failed", msg, trace), msg, trace, now, now, now)

	rep, err := svc.BackfillFingerprints(ctx, "pg1", 10)
	if err != nil {
		t.Fatalf("BackfillFingerprints: %v", err)
	}
	// Fix round M-f: the open suggestion's recomputed (unscoped) identity
	// is owned by the active recomputed twins — the row ABSORBS (resolved
	// confirmed, its result attached) instead of merely re-keying: had the
	// failure arrived under the current formula it would have attached.
	if rep.DefectsMoved != 2 || rep.DefectsSkippedSeedless != 0 || rep.SuggestionsAbsorbed != 1 || rep.SuggestionsRekeyed != 0 {
		t.Fatalf("report = moved %d, seedless %d, absorbed %d, rekeyed %d; want 2/0/1/0",
			rep.DefectsMoved, rep.DefectsSkippedSeedless, rep.SuggestionsAbsorbed, rep.SuggestionsRekeyed)
	}
	var n, fpA, suggOpen int64
	var svState, svDefect string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT (SELECT COUNT(*) FROM defects WHERE project_id='pg1'),
		        (SELECT COUNT(*) FROM defects d1, defects d2 WHERE d1.id='pgd1' AND d2.id='pgd2' AND d1.fingerprint=d2.fingerprint),
		        (SELECT COUNT(*) FROM triage_suggestions WHERE project_id='pg1' AND state='open'),
		        (SELECT state FROM triage_suggestions WHERE id='pgs1'),
		        (SELECT COALESCE(defect_id,'') FROM triage_suggestions WHERE id='pgs1')`),
	).Scan(&n, &fpA, &suggOpen, &svState, &svDefect); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("the recompute must keep both defects (never an auto-merge), got %d", n)
	}
	if fpA != 1 {
		t.Fatal("the recomputed twins must share the unscoped fingerprint")
	}
	if suggOpen != 0 || svState != "confirmed" || svDefect != "pgd1" {
		t.Fatalf("the absorbed suggestion must resolve confirmed onto the ordered-first owner: open=%d state=%q defect=%q",
			suggOpen, svState, svDefect)
	}

	rep2, err := svc.BackfillFingerprints(ctx, "pg1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.DefectsMoved != 0 || rep2.SuggestionsRekeyed != 0 || rep2.SuggestionsFolded != 0 || rep2.SuggestionsAbsorbed != 0 {
		t.Fatalf("idempotence broken: second pass moved %d / rekeyed %d / folded %d / absorbed %d",
			rep2.DefectsMoved, rep2.SuggestionsRekeyed, rep2.SuggestionsFolded, rep2.SuggestionsAbsorbed)
	}
}

// TestFingerprintBackfillGatesSQLite runs the parity gates on the
// default dialect (always).
func TestFingerprintBackfillGatesSQLite(t *testing.T) {
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "fp.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	runFingerprintBackfillGates(t, d)
}

// TestFingerprintBackfillGatesPostgres runs the SAME gates against a
// disposable Postgres — the recompute SQL must hold on both dialects.
// Skips with a note when docker is unavailable.
func TestFingerprintBackfillGatesPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — fingerprint recompute Postgres gates skipped (SQLite suite covers the logic): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	runFingerprintBackfillGates(t, d)
}

// --- fix-round gates (the fingerprint-scope review) ----------------------------

// captureHandler records every log record's message (test-only).
type captureHandler struct {
	mu       sync.Mutex
	messages []string
	levels   []slog.Level
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *captureHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.messages = append(h.messages, r.Message)
	h.levels = append(h.levels, r.Level)
	return nil
}
func (h *captureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *captureHandler) WithGroup(string) slog.Handler      { return h }

func (h *captureHandler) warns() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for i, m := range h.messages {
		if h.levels[i] == slog.LevelWarn {
			out = append(out, m)
		}
	}
	return out
}

// TestMergeTwinLandsOccurrencesInSurvivor — MUST-2, the reviewer's probe
// shape verbatim: THREE case-scoped twins (same failure shape, three
// cases), the flip + recompute collapses them onto one fingerprint,
// then the MIDDLE twin merges into the NEWEST — already-covered, no
// broadening — and the detached occurrences MUST land on the picked
// survivor C, never on the ordered-first twin A that matching alone
// would prefer.
//
// The three era defects are seeded directly (the parity-gate style):
// under the scoped formula the shared message line makes every later
// twin a MESSAGE-TIER candidate of the first defect (the queue's
// one-click merge), so minting them through live confirms would fold
// the twins before the flip — the merge behavior under test needs
// three standing defects, and the seeding shape is not its subject.
func TestMergeTwinLandsOccurrencesInSurvivor(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	exec := func(q string, as ...any) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(q), as...); err != nil {
			t.Fatalf("seed %q: %v", q, err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, now)
	exec(`INSERT INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, now)

	msg := "expected 'OK' got 'TWIN_DECLINED'"
	trace := "AssertionError: twin shape\n    at ShopTests.checkout (shop.spec.ts:42)"
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	ids := [3]string{}
	for i, c := range []string{"c1", "c2", "c3"} {
		cid, rid, sk := c, "r"+c[1:], "sk-"+c
		exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
			  VALUES (?, 'p1', ?, 'history-id', ?, ?, ?)`, cid, sk, "Case."+c, c, now)
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
			  stable_key, message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', ?, 'r.json', 1, 'failed', ?, ?, ?, ?)`,
			rid, cid, sk, msg, trace, now)
		// One case-scoped-era defect per case: distinct v1 fingerprints
		// (the stable key is in the hash), identical signatures, each
		// seeded by its own result's occurrence, deterministic order A<B<C.
		sig := SignatureParts(scoped, "failed", msg, trace)
		sigJSON, _ := jsonMarshal(sig)
		ids[i] = "tw" + c
		exec(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message, signature,
			  message_key, root_cause_key, created_by, created_at, updated_at, occurrences)
			  VALUES (?, 'p1', ?, 'known', 'product', ?, ?, ?, ?, ?, 'seed', ?, ?, 1)`,
			ids[i], "twin "+c, Fingerprint(scoped, sk, "failed", msg, trace), msg, string(sigJSON),
			MessageKey(scoped, "failed", msg), RootCauseKeyOf(sig), now+int64(1000+i), now)
		exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at)
			  VALUES (?, ?, 'p1', ?, 'l1', ?)`, ids[i], rid, cid, now)
	}
	A, B, C := ids[0], ids[1], ids[2]

	// THE FLIP + recompute: all three collapse onto the unscoped v2
	// fingerprint (twins — never an auto-merge).
	unscoped := false
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &unscoped}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.BackfillFingerprints(ctx, "p1", 10); err != nil {
		t.Fatal(err)
	}

	// Merge the MIDDLE twin into the NEWEST: identical signatures →
	// already-covered, no broadening, no override on the survivor.
	res, err := e.svc.MergeDefects(ctx, "user:t", "p1", B, C, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Reason != "already-covered" || res.Broadened {
		t.Fatalf("merge reason = %q broadened=%v, want already-covered/none", res.Reason, res.Broadened)
	}
	if res.Detached != 1 {
		t.Fatalf("detached %d, want 1 (the middle twin's single occurrence)", res.Detached)
	}

	// THE LAW: the occurrence lands on the SURVIVOR C — matching alone
	// would have handed it to the ordered-first twin A.
	var landed string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT defect_id FROM defect_occurrences WHERE result_id = 'r2'`)).Scan(&landed); err != nil {
		t.Fatal(err)
	}
	if landed != C {
		t.Fatalf("the merged twin's occurrence landed on %q, want the survivor %q (ordered-first twin is %q)",
			landed, C, A)
	}
	occOf := func(id string) int64 {
		var n int64
		_ = e.d.Read.QueryRowContext(ctx, e.d.Rebind(
			`SELECT occurrences FROM defects WHERE id = ?`), id).Scan(&n)
		return n
	}
	if occOf(A) != 1 || occOf(C) != 2 {
		t.Fatalf("occurrences after merge: A=%d C=%d, want A=1 C=2 (A untouched, C carries both)", occOf(A), occOf(C))
	}
	// The source is voided (never-match override); the survivor stays
	// computed — already-covered never wrote an override on it.
	if res.Source.MatchSource != MatchOverride || res.Defect.MatchSource != MatchComputed {
		t.Fatalf("match sources: source=%s survivor=%s, want override/computed",
			res.Source.MatchSource, res.Defect.MatchSource)
	}
}

// TestBackfillFoldIntoEarliestRow — M-c/M-d: two colliding open rows
// fold into the EARLIEST row by first_seen (id as the tiebreak), not
// into whichever row owns the new fingerprint first by scan order, and
// the folded row's defect pointer never overrides the survivor's own.
func TestBackfillFoldIntoEarliestRow(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "expected 'OK' got 'FOLD_DECLINED'"
	trace := "at ShopTests.pay (pay.spec.ts:7)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.consumer.initCursor(ctx)
	_ = e.consumer.pollOnce(ctx)
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	_ = e.consumer.pollOnce(ctx)

	// Scan order is (last_seen_at, id): pin the LATER-first-seen row to be
	// scanned FIRST, so the old scan-order fold would have kept the WRONG
	// row. earliest = the c1 row (first_seen 1000, last_seen 5000); the
	// c2 row is newer (first_seen 2000) but scanned first (last_seen 3000).
	pin := func(cid string, first, last int64) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`UPDATE triage_suggestions SET first_seen_at = ?, last_seen_at = ? WHERE case_id = ? AND state = 'open'`),
			first, last, cid); err != nil {
			t.Fatal(err)
		}
	}
	pin("c1", 1000, 5000)
	pin("c2", 2000, 3000)

	unscoped := false
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &unscoped}); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SuggestionsFolded != 1 {
		t.Fatalf("folded %d, want 1", rep.SuggestionsFolded)
	}
	after, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(after) != 1 {
		t.Fatalf("post-fold queue has %d open rows, want 1 (err %v)", len(after), err)
	}
	sv := after[0]
	if sv.CaseID != "c1" || sv.FirstSeenAt != 1000 {
		t.Fatalf("survivor = case %s first_seen %d, want the EARLIEST row (c1/1000) — the fold must not ride the scan order", sv.CaseID, sv.FirstSeenAt)
	}
	if sv.Occurrences != 2 {
		t.Fatalf("the survivor carries %d occurrences, want 2 (aggregated)", sv.Occurrences)
	}
	if sv.LastSeenAt != 5000 {
		t.Fatalf("the survivor's last_seen = %d, want the max 5000", sv.LastSeenAt)
	}
}

// TestBackfillAbsorbsSuggestionOwnedByDefect — M-f: an open suggestion
// whose recomputed identity an ACTIVE defect now owns resolves
// confirmed (its result attached, its case linked) instead of lingering
// in the queue — including the shape where the DEFECT moved onto the
// row's UNCHANGED fingerprint.
func TestBackfillAbsorbsSuggestionOwnedByDefect(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	msg := "expected 'OK' got 'ABSORB_DECLINED'"
	trace := "at ShopTests.pay (absorb.spec.ts:9)"

	// Unscoped era: c1's failure opens suggestion S (unscoped fp, open).
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.consumer.initCursor(ctx)
	_ = e.consumer.pollOnce(ctx)
	sugg, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(sugg) != 1 {
		t.Fatalf("want 1 open suggestion, got %d (err %v)", len(sugg), err)
	}
	S := sugg[0]

	// The deployment runs case-scoped for a while: c2's failure confirms
	// into defect D under the v1 formula (S stays open — its unscoped
	// fingerprint is a different identity under the scoped formula).
	scoped := true
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &scoped}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	_ = e.consumer.pollOnce(ctx)
	sugg2, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	var s2 *Suggestion
	for i := range sugg2 {
		if sugg2[i].CaseID == "c2" {
			s2 = &sugg2[i]
		}
	}
	if s2 == nil {
		t.Fatalf("scoped era: no open suggestion for c2 among %d rows", len(sugg2))
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", s2.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	D := out.Defect

	// THE FLIP back to the unscoped default + recompute: D recomputes
	// onto S's (unchanged) fingerprint and absorbs it.
	unscoped := false
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{CaseScoped: &unscoped}); err != nil {
		t.Fatal(err)
	}
	rep, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.DefectsMoved != 1 || rep.SuggestionsAbsorbed != 1 || rep.SuggestionsRekeyed != 0 {
		t.Fatalf("report = moved %d absorbed %d rekeyed %d, want 1/1/0", rep.DefectsMoved, rep.SuggestionsAbsorbed, rep.SuggestionsRekeyed)
	}

	// The queue row resolved confirmed onto the owner — the absorb-attach
	// shape: result attached, case linked.
	got, err := e.svc.GetSuggestion(ctx, "p1", S.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != SuggConfirmed || got.DefectID != D.ID {
		t.Fatalf("the absorbed row: state=%s defect=%q, want confirmed/%s", got.State, got.DefectID, D.ID)
	}
	var occ int64
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r1'`), D.ID).Scan(&occ); err != nil {
		t.Fatal(err)
	}
	if occ != 1 {
		t.Fatal("the absorbed suggestion's result must attach to the owning defect")
	}
	var links int64
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT COUNT(*) FROM defect_links WHERE defect_id = ? AND case_id = 'c1'`), D.ID).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Fatal("the absorbed suggestion's case must link to the owning defect")
	}
	open, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(open) != 0 {
		t.Fatalf("the queue must be empty after the absorb, got %d (err %v)", len(open), err)
	}

	// Idempotence: the second pass is free.
	rep2, err := e.svc.BackfillFingerprints(ctx, "p1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.DefectsMoved != 0 || rep2.SuggestionsAbsorbed != 0 || rep2.SuggestionsRekeyed != 0 || rep2.SuggestionsFolded != 0 {
		t.Fatalf("second pass not free: %+v", rep2)
	}
}

// TestFingerprintFormulaStampLaw — MUST-3: a fresh database is stamped
// v2 at boot; a database with defects and NO stamp is never silently
// stamped and warns on every boot naming the completion command; the
// recompute pass lands the stamp and the next boot is silent.
func TestFingerprintFormulaStampLaw(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	marker := func() string {
		var v string
		err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
			`SELECT value FROM settings WHERE name = ?`), FingerprintFormulaSetting).Scan(&v)
		if errors.Is(err, sql.ErrNoRows) {
			return ""
		}
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	// Fresh database: boot stamps v2.
	if err := e.svc.StampFingerprintFormula(ctx); err != nil {
		t.Fatal(err)
	}
	if v := marker(); v != FingerprintFormulaV2 {
		t.Fatalf("fresh boot must stamp %s=v2, got %q", FingerprintFormulaSetting, v)
	}

	// Upgraded shape: defects exist, marker absent — NO silent stamp, a
	// boot WARN naming the recompute command.
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateDefect(ctx, "user:t", "p1", "upgrade-era defect", "product", "fp-v1", nil, nil, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`DELETE FROM settings WHERE name = ?`), FingerprintFormulaSetting); err != nil {
		t.Fatal(err)
	}
	h := &captureHandler{}
	e.svc.log = slog.New(h)
	if err := e.svc.StampFingerprintFormula(ctx); err != nil {
		t.Fatal(err)
	}
	if v := marker(); v != "" {
		t.Fatalf("an upgraded database must NOT be silently stamped, got %q", v)
	}
	warns := h.warns()
	if len(warns) != 1 || !strings.Contains(warns[0], "fingerprint-recompute") {
		t.Fatalf("boot warns = %v, want exactly one WARN naming the recompute command", warns)
	}
	// Every boot: the warn repeats while the marker is absent.
	if err := e.svc.StampFingerprintFormula(ctx); err != nil {
		t.Fatal(err)
	}
	if warns = h.warns(); len(warns) != 2 {
		t.Fatalf("the boot WARN must fire on EVERY boot while unstamped, got %d", len(warns))
	}

	// The recompute completes the flip: the marker lands, the next boot
	// is silent.
	if _, err := e.svc.BackfillFingerprints(ctx, "p1", 10); err != nil {
		t.Fatal(err)
	}
	if v := marker(); v != FingerprintFormulaV2 {
		t.Fatalf("a completed recompute must stamp the marker, got %q", v)
	}
	h2 := &captureHandler{}
	e.svc.log = slog.New(h2)
	if err := e.svc.StampFingerprintFormula(ctx); err != nil {
		t.Fatal(err)
	}
	if w := h2.warns(); len(w) != 0 {
		t.Fatalf("a stamped database boots silent, got %v", w)
	}
}
