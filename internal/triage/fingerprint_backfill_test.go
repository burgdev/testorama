package triage

// fingerprint_backfill_test.go — the typed seeding pass's gates
// (openspec add-fingerprint-types; the flip-law FOLD pass retired with
// it — the flip scenarios now live in typed_fingerprints_test.go and
// lifecycle_codereview_test.go's typed carries): the pass seeds the
// builtin facts of pre-typed failing results, writes the every-type
// claims for existing defect members, never steals a claim another
// defect owns, and is idempotent. The identical portable SQL runs on
// SQLite (always) and Postgres (testcontainers, docker-skip noted) —
// parity by construction.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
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

// TestRootCauseGroupSurface — unchanged surface (the root-cause group
// is type-independent informational identity); kept from the retired
// change's suite.
func TestRootCauseGroupSurface(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	// Two defects sharing the raise chain (bottom window), different
	// first frames (top windows differ): the classic root-cause pair.
	common := "at Common.one (c1.ts:1)\nat Common.two (c2.ts:1)\nat Common.three (c3.ts:1)"
	topA := "at A.first (a.ts:1)\n" + common
	topB := "at B.first (b.ts:1)\n" + common
	e.seedResultFull(t, "ra1", "ca", "failed", "boom shared", topA)
	e.seedResultFull(t, "rb1", "cb", "failed", "boom shared", topB)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected two open suggestions, got %d (%v)", len(items), err)
	}
	dA, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[0].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	dB, err := e.svc.ConfirmSuggestion(ctx, "user:t", "p1", items[1].ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	g, err := e.svc.RootCauseGroup(ctx, "p1", dA.DefectID)
	if err != nil {
		t.Fatal(err)
	}
	if g.Key == "" {
		t.Fatal("the root-cause key must answer for a bottom-shared pair")
	}
	if g.DefectTotal < 1 {
		t.Fatalf("the group must see the sibling defect, total=%d", g.DefectTotal)
	}
	found := false
	for _, m := range g.Defects {
		if m.ID == dB.DefectID {
			found = true
		}
	}
	if !found {
		t.Fatalf("the group must list %s as a member: %+v", dB.DefectID, g.Defects)
	}
}

// runFingerprintBackfillGates drives the typed seeding pass against a
// legacy world (the parity-gate seeding style: pre-typed rows seeded
// directly, no facts, no claims).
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
	msg := "expected 'OK' got 'DECLINED'"
	trace := "at ShopTests.checkout (shop.spec.ts:42)"
	svc := NewService(d, DefaultSettings())
	fp := Fingerprint(DefaultSettings().Fingerprint, "sk-a", "failed", msg, trace)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (781, 'pgr1', 'pgl1', 'pg1', 'pgc1', 'r.json', 1, 'failed', 'sk-a', ?, ?, ?)`,
		msg, trace, now)
	exec(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message,
		  created_by, created_at, updated_at, occurrences) VALUES ('pgd1', 'pg1', 'legacy defect', 'known', 'product', ?, ?, 'seed', ?, ?, 1)`,
		fp, msg, now, now)
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		  VALUES ('pgd1', 'pgr1', 'pg1', 'pgc1', 'pgl1', ?, 'match')`, now)

	rep, err := svc.BackfillFingerprints(ctx, "pg1", 10)
	if err != nil {
		t.Fatalf("BackfillFingerprints: %v", err)
	}
	if rep.ResultsScanned != 1 || rep.FactsSeeded != 1 {
		t.Fatalf("pass A: scanned %d seeded %d, want 1/1 (the legacy failing result gains its builtin facts)", rep.ResultsScanned, rep.FactsSeeded)
	}
	if rep.MembersScanned != 1 || rep.ClaimsSeeded != 1 {
		t.Fatalf("pass B: scanned %d claimed %d, want 1/1 (the legacy member gains its every-type claims)", rep.MembersScanned, rep.ClaimsSeeded)
	}
	// The typed world's shape: the project's ACTIVE sync types' facts
	// (the owner's active-set ruling: the default [top, bottom] + the
	// message identity — the dynamic count), claims in every active
	// type.
	active := activeFloorOf(t, svc, "pg1")
	var facts, claims int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT (SELECT COUNT(*) FROM result_fingerprints WHERE result_id = 'pgr1'),
		        (SELECT COUNT(*) FROM defect_fingerprint_aliases WHERE defect_id = 'pgd1')`),
	).Scan(&facts, &claims); err != nil {
		t.Fatal(err)
	}
	if facts != len(active) {
		t.Fatalf("facts = %d, want %d (the active sync types)", facts, len(active))
	}
	if claims != len(active) {
		t.Fatalf("claims = %d, want %d (one per active stored type)", claims, len(active))
	}

	// Idempotence: a free re-run seeds and claims nothing.
	rep2, err := svc.BackfillFingerprints(ctx, "pg1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.FactsSeeded != 0 || rep2.ClaimsSeeded != 0 {
		t.Fatalf("idempotence broken: second pass seeded %d / claimed %d", rep2.FactsSeeded, rep2.ClaimsSeeded)
	}

	// The claim-no-steal law: a member another defect already claimed
	// keeps its owner (the bulk pass never arbitrates by scan order).
	// The claim-no-steal law: a second defect's member sharing the SAME
	// shape's hashes must never let the pass arbitrate ownership by scan
	// order — pgd1 claimed first (the pass itself, above); the second
	// member's claims keep the FIRST owner (a bulk pass never steals;
	// the human merge paths are the only claim takeovers).
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('pgc2', 'pg1', 'sk-b', 'history-id', 'Case.B', 'B', ?)`, now)
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (782, 'pgr2', 'pgl1', 'pg1', 'pgc2', 'r.json', 1, 'failed', 'sk-b', ?, ?, ?)`,
		msg, trace, now)
	exec(`INSERT INTO defects (id, project_id, title, state, category, fingerprint, message,
		  created_by, created_at, updated_at, occurrences) VALUES ('pgd2', 'pg1', 'the other owner', 'known', 'product', ?, ?, 'seed', ?, ?, 0)`,
		fp, msg, now+1, now+1)
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		  VALUES ('pgd2', 'pgr2', 'pg1', 'pgc2', 'pgl1', ?, 'match')`, now)
	if _, err := svc.BackfillFingerprints(ctx, "pg1", 10); err != nil {
		t.Fatal(err)
	}
	var owner string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT defect_id FROM defect_fingerprint_aliases WHERE project_id = 'pg1' AND fp_type = ? AND fingerprint = ?`),
		FPTypeTop, fp).Scan(&owner); err != nil {
		t.Fatal(err)
	}
	if owner != "pgd1" {
		t.Fatalf("the seeding pass stole a claimed shape (owner=%s, want pgd1 — the first owner keeps it)", owner)
	}
}

func TestFingerprintBackfillGatesSQLite(t *testing.T) {
	// A copy of the template this binary migrated once (openspec
	// add-db-template-fixture, design 2), opened through db.Open with no
	// Migrate; the Postgres twin below keeps its own fresh migration.
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "fp.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runFingerprintBackfillGates(t, d)
}

// TestFingerprintBackfillGatesPostgres runs the SAME gates against a
// disposable Postgres — the seeding SQL must hold on both dialects.
// Skips with a note when docker is unavailable.
func TestFingerprintBackfillGatesPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — typed seeding Postgres gates skipped (SQLite suite covers the logic): %v", err)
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

// TestFingerprintFormulaStampLaw — the boot stamp's law is unchanged
// by the typed world (a fresh database stamps v2; an upgraded one
// warns until the seeding pass completes).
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
	// boot WARN naming the seeding command.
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
		t.Fatalf("boot warns = %v, want exactly one WARN naming the seeding command", warns)
	}
}
