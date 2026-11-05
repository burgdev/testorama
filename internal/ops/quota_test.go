// Quota integration tests (openspec add-storage-quotas): ledger backfill
// (the real migration SQL), dedup-aware accounting, enforcement ordering
// (tier ladder, oldest-first, age-blind), keep-rule protection + the
// unreachable flag, drift reconciliation, soft-limit observability, and
// quota-off-by-default. Fixtures reuse the storage-ops world (direct-SQL
// seeds + fs store, injected clock far in the future so ages are stable).
package ops

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// quotaEnv is the multi-project quota world (gcEnv's shape, but keyed by
// project so cross-project dedup and age-ordered walks are expressible).
type quotaEnv struct {
	t       *testing.T
	d       *db.DB
	store   *storage.FS
	fakeNow time.Time
	view    RetentionView
	opts    QuotaOptions
	m       *obs.Metrics
}

func newQuotaEnv(t *testing.T) *quotaEnv {
	t.Helper()
	d, store := openOpsDB(t)
	return newQuotaEnvDB(t, d, store)
}

// newQuotaEnvDB builds the quota world over an existing (migrated) DB —
// the Postgres parity test injects its container DB here.
func newQuotaEnvDB(t *testing.T, d *db.DB, store *storage.FS) *quotaEnv {
	t.Helper()
	ladder := DefaultLadder()
	ladder.LargeSizeBytes = 128 // tiny world: >128B is "large"
	e := &quotaEnv{
		t:       t,
		d:       d,
		store:   store,
		fakeNow: time.Now().Add(400 * 24 * time.Hour),
		view: RetentionView{
			Global:   ladder,
			Projects: map[string]ProjectRetention{},
			Quota:    QuotaView{Projects: map[string]int64{}},
		},
	}
	e.opts = QuotaOptions{
		Now:     func() time.Time { return e.fakeNow },
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Metrics: obs.NewMetrics(nil, 0),
	}
	e.m = e.opts.Metrics
	return e
}

func (e *quotaEnv) ago(days int) int64 {
	return e.fakeNow.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()
}

func (e *quotaEnv) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(q), args...); err != nil {
		e.t.Fatalf("seed %q: %v", q, err)
	}
}

// qAtt is one seeded attachment ref; content defaults to namedBytes(name,
// size) so tests can recompute the hash, or is shared explicitly for
// cross-project dedup. sizeZero seeds a legacy row (blob exists, size 0).
type qAtt struct {
	name     string
	mime     string
	size     int
	ageDays  int
	content  []byte
	sizeZero bool
}

// seedProject creates project/testRun/case/results plus one attachment ref
// per qAtt (with its blob object in the store) on the first result.
func (e *quotaEnv) seedProject(p string, atts []qAtt) {
	e.t.Helper()
	e.exec(`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`, p, p, e.ago(400))
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES (?, ?, 'l', 'finished', 'explicit', ?, ?)`, "L-"+p, p, e.ago(390), e.ago(391))
	e.exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	        VALUES (?, ?, ?, 'full-name-hash', 'suite.login', 'login', ?)`, "c-"+p, p, "k-"+p, e.ago(400))
	e.exec(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, runs, updated_at)
	        VALUES (?, ?, 'passed', ?, 1, ?)`, "c-"+p, p, e.ago(5), e.ago(5))
	for i, f := range []string{"f1.json", "f2.json"} {
		e.exec(`INSERT INTO test_results (id, testrun_id, project_id, case_id, filename, seq, status, full_name, created_at)
		        VALUES (?, ?, ?, ?, ?, ?, 'passed', 'suite.login', ?)`,
			fmt.Sprintf("r%d-%s", i+1, p), "L-"+p, p, "c-"+p, f, i+1, e.ago(30))
	}
	for i, a := range atts {
		content := a.content
		if content == nil {
			content = namedBytes(a.name, a.size)
		}
		hash := attachmentHash(e.t, content)
		if _, _, err := e.store.PutIfAbsent(context.Background(), "blobs/"+hash, bytesReader(content)); err != nil {
			e.t.Fatal(err)
		}
		size := a.size
		if a.sizeZero {
			size = 0
		}
		e.exec(`INSERT INTO attachments (id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			fmt.Sprintf("a-%s-%d", p, i), p, "L-"+p, "r1-"+p, a.name, a.mime, size, hash, "blobs/"+hash, e.ago(a.ageDays))
	}
}

// bootstrapLedger mirrors a fresh migration backfill for direct-seeded
// worlds (the job's reconcile sub-pass does the same on every run).
func (e *quotaEnv) bootstrapLedger() {
	e.t.Helper()
	if _, _, err := ReconcileLedger(context.Background(), e.d, nil); err != nil {
		e.t.Fatalf("reconcile: %v", err)
	}
}

func (e *quotaEnv) runQuota() *QuotaSummary {
	e.t.Helper()
	s, err := RunQuota(context.Background(), e.d, e.store, e.view, e.opts)
	if err != nil {
		e.t.Fatalf("quota: %v", err)
	}
	return s
}

// ledger returns (size, refcount, exists) for one hash.
func (e *quotaEnv) ledger(hash string) (size, refcount int64, ok bool) {
	e.t.Helper()
	err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT size, refcount FROM blobs WHERE hash = ?`), hash).Scan(&size, &refcount)
	if err == sql.ErrNoRows {
		return 0, 0, false
	}
	if err != nil {
		e.t.Fatalf("ledger: %v", err)
	}
	return size, refcount, true
}

// attLive reports the attachment row's live/tombstoned state (gone counts
// as not-live).
func (e *quotaEnv) attLive(id string) bool {
	var n sql.NullInt64
	err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT deleted_at FROM attachments WHERE id = ?`), id).Scan(&n)
	if err == sql.ErrNoRows {
		return false
	}
	if err != nil {
		e.t.Fatalf("att %s: %v", id, err)
	}
	return !n.Valid || n.Int64 == 0
}

func (e *quotaEnv) count(q string, args ...any) int {
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(q), args...).Scan(&n); err != nil {
		e.t.Fatalf("count %q: %v", q, err)
	}
	return n
}

// gauge reads one capped-gauge sample by metric name + label set
// (matched BY NAME — Gather returns labels sorted, not in registration
// order; an absent label reads as "").
func gauge(t *testing.T, m *obs.Metrics, name string, want map[string]string) float64 {
	t.Helper()
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fams {
		if f.GetName() != name {
			continue
		}
		for _, mm := range f.GetMetric() {
			got := map[string]string{}
			for _, l := range mm.GetLabel() {
				got[l.GetName()] = l.GetValue()
			}
			match := true
			for k, v := range want {
				if got[k] != v { // absent label reads as ""
					match = false
					break
				}
			}
			if match {
				return mm.GetGauge().GetValue()
			}
		}
	}
	t.Fatalf("gauge %s%v not found", name, want)
	return 0
}

// --- migration backfill (the real 00008 SQL) ------------------------------------

// applyMigration00008 executes the committed migration's Down then Up
// sections against d (the backfill path only runs when attachment rows
// predate the migration — this replays it over a seeded world).
func applyMigration00008(t *testing.T, d *db.DB) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "db", "migrations", "00008_storage_quotas.sql"))
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	run := func(section string) {
		// Strip full-line comments first: the header block carries
		// semicolons inside prose, and a naive ";" split would shatter it.
		var sb strings.Builder
		for _, line := range strings.Split(section, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "--") {
				continue
			}
			sb.WriteString(line)
			sb.WriteString("\n")
		}
		for _, stmt := range strings.Split(sb.String(), ";") {
			if !strings.ContainsAny(stmt, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") {
				continue // whitespace-only segment
			}
			if _, err := d.Write.ExecContext(context.Background(), d.Rebind(stmt)); err != nil {
				t.Fatalf("migration stmt %.60q…: %v", stmt, err)
			}
		}
	}
	upDown := strings.SplitN(string(raw), "-- +goose Down", 2)
	if len(upDown) != 2 {
		t.Fatal("migration missing -- +goose Down")
	}
	run(upDown[1])                                       // Down (drop table + indexes)
	run(strings.SplitN(upDown[0], "-- +goose Up", 2)[1]) // Up (recreate + backfill)
}

func TestQuotaLedgerBackfill(t *testing.T) {
	e := newQuotaEnv(t)
	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	hGone := attachmentHash(t, namedBytes("gone", 50))
	hLegacy := attachmentHash(t, namedBytes("legacy", 30))
	e.seedProject("p1", []qAtt{
		{name: "shared-a", mime: "text/plain", size: 100, ageDays: 12, content: shared},
		{name: "shared-b", mime: "text/plain", size: 100, ageDays: 10, content: shared},
		{name: "tomb", mime: "text/plain", size: 50, ageDays: 40, content: namedBytes("gone", 50)},
		{name: "legacy-a", mime: "text/plain", size: 30, ageDays: 9, sizeZero: true, content: namedBytes("legacy", 30)},
		{name: "legacy-b", mime: "text/plain", size: 30, ageDays: 8, sizeZero: true, content: namedBytes("legacy", 30)},
	})
	e.seedProject("p2", []qAtt{
		{name: "shared-c", mime: "text/plain", size: 100, ageDays: 5, content: shared},
	})
	// Tombstone p1's "tomb" ref BEFORE the ledger exists (pre-migration
	// world: the backfill must not count it).
	e.exec(`UPDATE attachments SET deleted_at = ? WHERE name = 'tomb'`, e.ago(1))

	applyMigration00008(t, e.d)

	// Shared blob: refcount 3 (two p1 refs + one p2 ref), real size wins,
	// stored_at = oldest ref.
	size, rc, ok := e.ledger(hShared)
	if !ok || size != 100 || rc != 3 {
		t.Errorf("shared blob ledger = (%d, %d, %v), want (100, 3, true)", size, rc, ok)
	}
	var storedAt int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT MIN(stored_at) FROM attachments WHERE hash = ?`), hShared).Scan(&storedAt); err != nil {
		t.Fatal(err)
	}
	var gotAt int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT stored_at FROM blobs WHERE hash = ?`), hShared).Scan(&gotAt); err != nil {
		t.Fatal(err)
	}
	if gotAt != storedAt {
		t.Errorf("backfill stored_at = %d, want oldest ref %d", gotAt, storedAt)
	}
	// Tombstoned-only hash: no row (refcount 0 = not counted anywhere).
	if _, _, ok := e.ledger(hGone); ok {
		t.Error("tombstoned-only hash must not get a ledger row")
	}
	// Legacy zero-size rows: row exists, size 0 (the ledger cannot invent
	// sizes) — documented undercount, healed on the next real re-put.
	size, rc, ok = e.ledger(hLegacy)
	if !ok || size != 0 || rc != 2 {
		t.Errorf("legacy blob ledger = (%d, %d, %v), want (0, 2, true)", size, rc, ok)
	}
	if n := e.count(`SELECT COUNT(*) FROM blobs`); n != 2 {
		t.Errorf("blobs rows = %d, want 2 (shared + legacy only)", n)
	}
	// And the backfilled numbers ARE the usage queries' numbers.
	if g, _ := GlobalUsage(context.Background(), e.d); g != 100 {
		t.Errorf("global usage after backfill = %d, want 100 (dedup once, legacy row counts 0)", g)
	}
}

// --- accounting ------------------------------------------------------------------

func TestQuotaDedupAccounting(t *testing.T) {
	e := newQuotaEnv(t)
	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	hSolo := attachmentHash(t, namedBytes("solo", 60))
	e.seedProject("p1", []qAtt{
		{name: "shared", mime: "text/plain", size: 100, ageDays: 10, content: shared},
		{name: "solo", mime: "text/plain", size: 60, ageDays: 3},
	})
	e.seedProject("p2", []qAtt{
		{name: "shared", mime: "text/plain", size: 100, ageDays: 5, content: shared},
	})
	e.bootstrapLedger()

	ctx := context.Background()
	// Global: the shared blob costs ONCE (dedup) — 100 + 60.
	if g, err := GlobalUsage(ctx, e.d); err != nil || g != 160 {
		t.Fatalf("global usage = %d (%v), want 160", g, err)
	}
	// Per project: the shared blob counts fully for BOTH projects.
	if u, err := ProjectUsage(ctx, e.d, "p1"); err != nil || u != 160 {
		t.Fatalf("p1 usage = %d (%v), want 160", u, err)
	}
	if u, err := ProjectUsage(ctx, e.d, "p2"); err != nil || u != 100 {
		t.Fatalf("p2 usage = %d (%v), want 100", u, err)
	}
	if _, rc, _ := e.ledger(hShared); rc != 2 {
		t.Errorf("shared blob refcount = %d, want 2", rc)
	}
	if _, rc, _ := e.ledger(hSolo); rc != 1 {
		t.Errorf("solo blob refcount = %d, want 1", rc)
	}

	// Quota off (default): the job still reports usage via gauges.
	s := e.runQuota()
	if s.GlobalUsed != 160 {
		t.Errorf("summary global_used = %d, want 160", s.GlobalUsed)
	}
	if s.Tombstoned != 0 || len(s.Unreachable) != 0 {
		t.Errorf("quota off must enforce nothing: tombstoned=%d unreachable=%v", s.Tombstoned, s.Unreachable)
	}
	if v := gauge(t, e.m, "testorama_storage_usage_bytes", map[string]string{"scope": "global"}); v != 160 {
		t.Errorf("usage gauge global = %v, want 160", v)
	}
	if v := gauge(t, e.m, "testorama_storage_usage_bytes", map[string]string{"scope": "project", "project": "p1"}); v != 160 {
		t.Errorf("usage gauge p1 = %v, want 160", v)
	}
	if v := gauge(t, e.m, "testorama_storage_usage_bytes", map[string]string{"scope": "project", "project": "p2"}); v != 100 {
		t.Errorf("usage gauge p2 = %v, want 100", v)
	}
}

// --- enforcement: tier ladder, oldest-first, age-blind ---------------------------

func TestQuotaEnforcementOrderOldestFirst(t *testing.T) {
	// World: two "large" blobs (>128B) and three floor blobs with tangled
	// ages — the small-oldest is OLDER than both larges. Tier order beats
	// age; within a tier, oldest-first. Sizes: 200+200+50+50+50 = 550.
	atts := func() []qAtt {
		return []qAtt{
			{name: "large-new", mime: "application/octet-stream", size: 200, ageDays: 2},
			{name: "small-new", mime: "text/plain", size: 50, ageDays: 5},
			{name: "large-old", mime: "application/octet-stream", size: 200, ageDays: 10},
			{name: "small-mid", mime: "text/plain", size: 50, ageDays: 20},
			{name: "small-oldest", mime: "text/plain", size: 50, ageDays: 30},
		}
	}
	cases := []struct {
		name      string
		quota     int64
		wantGone  []string // attachment ids gone (tombstoned)
		wantUsage int64
	}{
		{"large tier first, oldest large within tier", 350, []string{"a-p1-2"}, 350},
		{"large tier exhausted before floor", 150, []string{"a-p1-0", "a-p1-2"}, 150},
		{"floor tier oldest-first after larges", 100, []string{"a-p1-0", "a-p1-2", "a-p1-4"}, 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newQuotaEnv(t)
			e.seedProject("p1", atts())
			e.bootstrapLedger()
			e.view.Quota.Projects["p1"] = c.quota

			resultsBefore := e.count(`SELECT COUNT(*) FROM test_results`)
			casesBefore := e.count(`SELECT COUNT(*) FROM case_aggregates`)
			s := e.runQuota()

			gone := map[string]bool{}
			for i := range atts() {
				id := fmt.Sprintf("a-p1-%d", i)
				if !e.attLive(id) {
					gone[id] = true
				}
			}
			if len(gone) != len(c.wantGone) {
				t.Fatalf("tombstoned = %v, want %v (summary %+v)", gone, c.wantGone, s)
			}
			for _, id := range c.wantGone {
				if !gone[id] {
					t.Errorf("attachment %s must be tombstoned (gone set: %v)", id, gone)
				}
			}
			if u, err := ProjectUsage(context.Background(), e.d, "p1"); err != nil || u != c.wantUsage {
				t.Fatalf("usage after enforcement = %d (%v), want %d", u, err, c.wantUsage)
			}
			if len(s.Unreachable) != 0 {
				t.Errorf("unreachable = %v, want none", s.Unreachable)
			}
			// Results and aggregates stay queryable (spec scenario).
			if n := e.count(`SELECT COUNT(*) FROM test_results`); n != resultsBefore {
				t.Errorf("result rows = %d, want %d (quota never touches rows)", n, resultsBefore)
			}
			if n := e.count(`SELECT COUNT(*) FROM case_aggregates`); n != casesBefore {
				t.Errorf("case aggregates = %d, want %d (aggregates live forever)", n, casesBefore)
			}
			// Tombstones are metadata-preserving: rows survive with deleted_at.
			if n := e.count(`SELECT COUNT(*) FROM attachments`); n != 5 {
				t.Errorf("attachment rows = %d, want 5 (tombstone, not delete)", n)
			}
		})
	}
}

func TestQuotaKeepRuleConflictUnreachable(t *testing.T) {
	e := newQuotaEnv(t)
	rule, err := ParseRule("*.log", true, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	ladder := e.view.Global
	e.view.Projects["p1"] = ProjectRetention{Ladder: ladder, Rules: []Rule{rule}}
	e.seedProject("p1", []qAtt{
		{name: "keep-a.log", mime: "text/plain", size: 200, ageDays: 10},
		{name: "keep-b.log", mime: "text/plain", size: 200, ageDays: 2},
		{name: "free.bin", mime: "application/octet-stream", size: 50, ageDays: 5},
	})
	e.bootstrapLedger()
	e.view.Quota.Projects["p1"] = 50 // 450 used: only free.bin (50B) is deletable

	s := e.runQuota()
	if len(s.Unreachable) != 1 || s.Unreachable[0] != "p1" {
		t.Fatalf("unreachable = %v, want [p1]", s.Unreachable)
	}
	if !e.attLive("a-p1-0") || !e.attLive("a-p1-1") {
		t.Error("keep-rule-protected attachments must NEVER be deleted")
	}
	if e.attLive("a-p1-2") {
		t.Error("the unprotected ref must be tombstoned (everything deletable goes)")
	}
	if v := gauge(t, e.m, "testorama_quota_unreachable", map[string]string{"scope": "project", "project": "p1"}); v != 1 {
		t.Errorf("unreachable gauge = %v, want 1", v)
	}
	if st := e.m.QuotaRunState(); st == nil || len(st.Unreachable) != 1 || st.Unreachable[0] != "p1" {
		t.Errorf("run state unreachable = %+v, want [p1]", st)
	}
	// Blob objects untouched (enforcement tombstones; the sweep owns bytes).
	for _, id := range []string{"keep-a.log", "keep-b.log", "free.bin"} {
		h := attachmentHash(e.t, namedBytes(id, map[string]int{"keep-a.log": 200, "keep-b.log": 200, "free.bin": 50}[id]))
		ok, err := e.store.Exists(context.Background(), "blobs/"+h)
		if err != nil || !ok {
			t.Errorf("blob for %s must still exist in storage (err=%v)", id, err)
		}
	}
}

// --- drift reconcile ---------------------------------------------------------------

func TestQuotaDriftReconcile(t *testing.T) {
	e := newQuotaEnv(t)
	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	hSolo := attachmentHash(t, namedBytes("solo", 60))
	e.seedProject("p1", []qAtt{
		{name: "shared-a", mime: "text/plain", size: 100, ageDays: 10, content: shared},
		{name: "shared-b", mime: "text/plain", size: 100, ageDays: 9, content: shared},
		{name: "solo", mime: "text/plain", size: 60, ageDays: 3},
	})
	e.bootstrapLedger()

	// Tamper: refcount way off, a ledger row lost, a stale row injected.
	e.exec(`UPDATE blobs SET refcount = 99 WHERE hash = ?`, hShared)
	e.exec(`DELETE FROM blobs WHERE hash = ?`, hSolo)
	e.exec(`INSERT INTO blobs (hash, size, compressed_size, refcount, stored_at) VALUES ('deadbeef', 1, 0, 5, 1)`)

	s := e.runQuota() // quota off — reconcile still runs
	if _, rc, ok := e.ledger(hShared); !ok || rc != 2 {
		t.Errorf("shared refcount after reconcile = (%d, %v), want 2", rc, ok)
	}
	if size, rc, ok := e.ledger(hSolo); !ok || size != 60 || rc != 1 {
		t.Errorf("solo row re-created = (%d, %d, %v), want (60, 1, true)", size, rc, ok)
	}
	if _, _, ok := e.ledger("deadbeef"); ok {
		t.Error("stale ledger row (nothing references it) must be dropped")
	}
	if s.LedgerDrift < 2 {
		t.Errorf("drift report = %d, want ≥ 2 (tampered refcount + stale row)", s.LedgerDrift)
	}
	if s.LedgerFixed < 4 {
		t.Errorf("fixes = %d, want ≥ 4 (2 refcounts + 1 insert + 1 delete)", s.LedgerFixed)
	}
	// Post-reconcile usage is exact again.
	if g, _ := GlobalUsage(context.Background(), e.d); g != 160 {
		t.Errorf("global usage after reconcile = %d, want 160", g)
	}
}

// --- soft limit + off-by-default ----------------------------------------------------

func TestQuotaSoftLimitMetric(t *testing.T) {
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{
		{name: "video.webm", mime: "video/webm", size: 850, ageDays: 1},
	})
	e.bootstrapLedger()
	e.view.Quota.Projects["p1"] = 1000 // 850/1000 = 85% — soft, not hard

	s := e.runQuota()
	if s.Tombstoned != 0 {
		t.Errorf("soft limit must not enforce: tombstoned = %d", s.Tombstoned)
	}
	if len(s.SoftOver) != 1 || s.SoftOver[0] != "p1" {
		t.Errorf("soft_over = %v, want [p1]", s.SoftOver)
	}
	if v := gauge(t, e.m, "testorama_storage_usage_bytes", map[string]string{"scope": "project", "project": "p1"}); v != 850 {
		t.Errorf("usage gauge = %v, want 850", v)
	}
	if v := gauge(t, e.m, "testorama_quota_unreachable", map[string]string{"scope": "project", "project": "p1"}); v != 0 {
		t.Errorf("unreachable gauge = %v, want 0", v)
	}
	if st := e.m.QuotaRunState(); st == nil || len(st.SoftOver) != 1 {
		t.Errorf("run state soft = %+v, want [p1]", st)
	}
}

func TestQuotaOffByDefaultCheapScan(t *testing.T) {
	// Quotas are off by default: the job must stay cheap (reconcile + two
	// indexed SUMs — zero storage-backend calls) and enforce nothing.
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "a.bin", mime: "text/plain", size: 200, ageDays: 1}})
	e.bootstrapLedger()

	s := e.runQuota()
	if s.GlobalQuota != 0 || s.Tombstoned != 0 || len(s.Unreachable) != 0 || len(s.SoftOver) != 0 {
		t.Errorf("quota-off summary = %+v, want no quotas, no enforcement, no flags", s)
	}
	if s.GlobalUsed != 200 {
		t.Errorf("usage still reported: global_used = %d, want 200", s.GlobalUsed)
	}
}

// --- global enforcement across projects (dedup-aware) --------------------------------

func TestQuotaGlobalEnforcementAcrossProjects(t *testing.T) {
	e := newQuotaEnv(t)
	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	hSolo := attachmentHash(t, namedBytes("solo", 50))
	e.seedProject("p1", []qAtt{
		{name: "shared", mime: "text/plain", size: 100, ageDays: 10, content: shared}, // oldest
		{name: "solo", mime: "text/plain", size: 50, ageDays: 1},
	})
	e.seedProject("p2", []qAtt{
		{name: "shared", mime: "text/plain", size: 100, ageDays: 5, content: shared},
	})
	e.bootstrapLedger()
	e.view.Quota.GlobalBytes = 100 // fleet 150 → free 50

	s := e.runQuota()
	// The shared blob only leaves the GLOBAL bill when its LAST ref dies:
	// p1's ref (oldest) frees nothing; p2's ref frees the blob. The solo
	// blob (youngest) survives.
	if e.attLive("a-p1-0") || e.attLive("a-p2-0") {
		t.Error("both refs of the shared blob must be tombstoned (dedup: the last ref frees the bytes)")
	}
	if !e.attLive("a-p1-1") {
		t.Error("the youngest blob must survive")
	}
	if g, _ := GlobalUsage(context.Background(), e.d); g != 50 {
		t.Errorf("global usage = %d, want 50", g)
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 50 {
		t.Errorf("p1 usage = %d, want 50", u)
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p2"); u != 0 {
		t.Errorf("p2 usage = %d, want 0", u)
	}
	if _, rc, _ := e.ledger(hShared); rc != 0 {
		t.Errorf("shared blob refcount = %d, want 0", rc)
	}
	if _, rc, _ := e.ledger(hSolo); rc != 1 {
		t.Errorf("solo blob refcount = %d, want 1", rc)
	}
	if len(s.Unreachable) != 0 {
		t.Errorf("unreachable = %v, want none", s.Unreachable)
	}
}

// --- GC-side ledger maintenance (tombstone --, sweep row drop) ----------------------

func TestQuotaLedgerMaintainedByGC(t *testing.T) {
	e := newQuotaEnv(t)
	shared := namedBytes("shared", 100)
	hShared := attachmentHash(t, shared)
	e.seedProject("p1", []qAtt{
		{name: "shared-a", mime: "text/plain", size: 100, ageDays: 40, content: shared},
		{name: "shared-b", mime: "text/plain", size: 100, ageDays: 39, content: shared},
	})
	e.bootstrapLedger()
	if _, rc, _ := e.ledger(hShared); rc != 2 {
		t.Fatalf("refcount before gc = %d, want 2", rc)
	}

	// RunGC at the fake clock: both refs are past attachments_days (30) →
	// tombstoned with the ledger decremented per row; the sweep then sees
	// zero live refs, the blob object is past grace → deleted, ledger row
	// dropped (guarded on refcount = 0).
	gcOpts := GCOptions{Now: func() time.Time { return e.fakeNow }, MaxDeletesPerSec: 0,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if _, err := RunGC(context.Background(), e.d, e.store, e.view, gcOpts); err != nil {
		t.Fatalf("gc: %v", err)
	}
	if _, rc, _ := e.ledger(hShared); rc != 0 {
		t.Errorf("refcount after gc tombstones = %d, want 0", rc)
	}
	if ok, _ := e.store.Exists(context.Background(), "blobs/"+hShared); ok {
		t.Error("blob object must be swept")
	}
	if _, _, ok := e.ledger(hShared); ok {
		t.Error("ledger row must be dropped with the swept object")
	}
	if g, _ := GlobalUsage(context.Background(), e.d); g != 0 {
		t.Errorf("global usage after gc = %d, want 0", g)
	}
}

// --- full-ladder enforcement (raw.passed → raw.failed → rows) ---------------------

// seedResult adds one result row to a seeded project (arbitrary status/age
// for the ladder tests); attachments land on it via seedAttOn.
func (e *quotaEnv) seedResult(p, id, file, status string, ageDays int) string {
	e.t.Helper()
	e.exec(`INSERT INTO test_results (id, testrun_id, project_id, case_id, filename, seq, status, full_name, created_at)
	        VALUES (?, ?, ?, ?, ?, 99, ?, 'suite.login', ?)`,
		id, "L-"+p, p, "c-"+p, file, status, e.ago(ageDays))
	return id
}

// seedAttOn seeds one attachment ref on a specific result (blob object in
// the store + row); the ledger learns it at the next reconcile.
func (e *quotaEnv) seedAttOn(p, resultID string, a qAtt) {
	e.t.Helper()
	content := a.content
	if content == nil {
		content = namedBytes(a.name, a.size)
	}
	hash := attachmentHash(e.t, content)
	if _, _, err := e.store.PutIfAbsent(context.Background(), "blobs/"+hash, bytesReader(content)); err != nil {
		e.t.Fatal(err)
	}
	size := a.size
	if a.sizeZero {
		size = 0
	}
	e.exec(`INSERT INTO attachments (id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"a-"+resultID+"-"+a.name, p, "L-"+p, resultID,
		a.name, a.mime, size, hash, "blobs/"+hash, e.ago(a.ageDays))
}

// rawPruned reports the result's raw_deleted_at state.
func (e *quotaEnv) rawPruned(id string) bool {
	e.t.Helper()
	var n sql.NullInt64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT raw_deleted_at FROM test_results WHERE id = ?`), id).Scan(&n); err != nil {
		e.t.Fatalf("raw state %s: %v", id, err)
	}
	return n.Valid && n.Int64 != 0
}

func (e *quotaEnv) resultExists(id string) bool {
	return e.count(`SELECT COUNT(*) FROM test_results WHERE id = ?`, id) == 1
}

// TestQuotaLadderRawAndRowsExhaustion: when the attachment tiers cannot
// reach the limit (keep rules hold the overage), enforcement keeps walking
// the ladder VERBATIM — raw.passed, then raw.failed (oldest-first,
// age-blind marks), then result rows (hard delete, keep-protected results
// spared) — and only then reports unreachable. The rows tier is the
// ladder's own "raw dies before rows" ordering made byte-honest: the
// unprotected results' raw was already sacrificed when their rows go.
func TestQuotaLadderRawAndRowsExhaustion(t *testing.T) {
	e := newQuotaEnv(t)
	// The pre-quota retention sweep (A5) must be a no-op here — this test
	// pins the QUOTA ladder walking to exhaustion age-blind, not the TTL
	// ladder: raise raw/result TTLs past every seeded age (30d).
	ladder := e.view.Global
	ladder.RawPassedDays, ladder.RawFailedDays, ladder.ResultGraceDays = 90, 180, 30
	ladder.TestRunDays = 210
	e.view.Global = ladder
	rule, err := ParseRule("*.log", true, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	e.view.Projects["p1"] = ProjectRetention{Ladder: e.view.Global, Rules: []Rule{rule}}
	// r1 (passed, oldest) carries the keep-protected blob; r3 (failed)
	// carries a deletable one. Usage 200 (keep.log) + 50 (free.bin) = 250.
	e.seedProject("p1", []qAtt{{name: "keep.log", mime: "text/plain", size: 200, ageDays: 10}})
	e.seedResult("p1", "r3-p1", "f3.json", "failed", 20)
	e.seedAttOn("p1", "r3-p1", qAtt{name: "free.bin", mime: "text/plain", size: 50, ageDays: 20})
	e.bootstrapLedger()
	e.view.Quota.Projects["p1"] = 100

	aggsBefore := e.count(`SELECT COUNT(*) FROM case_aggregates`)
	// Dry-run first: the rows tier hard-deletes r2/r3 below, so the raw
	// marks are observed in the plan pass (no mutation) and the end state
	// in the enforcing pass.
	e.opts.DryRun = true
	plan := e.runQuota()
	if plan.RawMarked != 3 || plan.RowsDeleted != 2 || plan.Tombstoned != 1 {
		t.Fatalf("dry-run plan = raw %d rows %d atts %d, want 3/2/1 (ladder walked verbatim)",
			plan.RawMarked, plan.RowsDeleted, plan.Tombstoned)
	}
	if len(plan.Unreachable) != 1 || plan.Unreachable[0] != "p1" {
		t.Fatalf("plan unreachable = %v, want [p1]", plan.Unreachable)
	}
	for _, id := range []string{"r1-p1", "r2-p1", "r3-p1"} {
		if e.rawPruned(id) || !e.resultExists(id) {
			t.Errorf("dry-run must leave %s untouched", id)
		}
	}
	e.opts.DryRun = false

	s := e.runQuota()
	if len(s.Unreachable) != 1 || s.Unreachable[0] != "p1" {
		t.Fatalf("unreachable = %v, want [p1] (keep rules hold 200B over the 100B limit)", s.Unreachable)
	}
	// Raw tiers ran to exhaustion, oldest-first, age-blind: every result's
	// raw is marked pruned (r1/r2 passed → raw.passed tier; r3 failed →
	// raw.failed tier) regardless of the 30/20-day ladder cutoffs.
	if !e.rawPruned("r1-p1") {
		t.Error("the surviving result's raw must be marked pruned (tier walked to exhaustion)")
	}
	if s.RawMarked != 3 {
		t.Errorf("raw_marked = %d, want 3", s.RawMarked)
	}
	// Rows tier: keep-protected r1 survives; the unprotected results die
	// (their attachments were already tombstoned, so the cascade frees no
	// ledger bytes — the keep-protected overage is what stays).
	if !e.resultExists("r1-p1") {
		t.Error("keep-protected result row must survive the rows tier")
	}
	if e.resultExists("r2-p1") || e.resultExists("r3-p1") {
		t.Error("unprotected result rows must be hard-deleted by the rows tier")
	}
	if s.RowsDeleted != 2 {
		t.Errorf("result_rows_deleted = %d, want 2", s.RowsDeleted)
	}
	if !e.attLive("a-p1-0") {
		t.Error("keep-rule attachment must stay live")
	}
	if e.attLive("a-r3-p1-free.bin") {
		t.Error("the unprotected ref must be tombstoned (everything deletable goes)")
	}
	// r3's row hard-delete cascaded its (tombstoned) attachment row away.
	if n := e.count(`SELECT COUNT(*) FROM attachments`); n != 1 {
		t.Errorf("attachment rows = %d, want 1 (keep.log only; r3's cascaded)", n)
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 200 {
		t.Errorf("usage after enforcement = %d, want 200 (the protected blob)", u)
	}
	if n := e.count(`SELECT COUNT(*) FROM case_aggregates`); n != aggsBefore {
		t.Errorf("case aggregates = %d, want %d (aggregates live forever)", n, aggsBefore)
	}
}

// TestQuotaLadderStopsBeforeRawWhenAttachmentsSuffice: a raw-heavy fleet
// whose quota is reachable inside the attachment tiers must reach
// under-quota WITHOUT sacrificing raw or rows — the walk stops the moment
// the scope is within its limit.
func TestQuotaLadderStopsBeforeRawWhenAttachmentsSuffice(t *testing.T) {
	e := newQuotaEnv(t)
	// The pre-quota retention sweep (A5) must be a no-op in this world —
	// this test pins the QUOTA tier order, not the TTL ladder: raise the
	// raw/result TTLs past every seeded age (10d) so only quota acts.
	ladder := e.view.Global
	ladder.RawPassedDays, ladder.RawFailedDays, ladder.ResultGraceDays = 90, 180, 30
	ladder.TestRunDays = 210
	e.view.Global = ladder
	e.seedProject("p1", []qAtt{
		{name: "old-a", mime: "text/plain", size: 100, ageDays: 30},
		{name: "old-b", mime: "text/plain", size: 100, ageDays: 20},
		{name: "new", mime: "text/plain", size: 100, ageDays: 2},
	})
	e.bootstrapLedger()
	e.view.Quota.Projects["p1"] = 150 // 300 used → free 200 → two oldest die

	s := e.runQuota()
	if len(s.Unreachable) != 0 {
		t.Fatalf("unreachable = %v, want none (quota reachable at the floor)", s.Unreachable)
	}
	if s.Tombstoned != 2 || s.BytesFreed != 200 {
		t.Errorf("tombstoned/freed = %d/%d, want 2/200", s.Tombstoned, s.BytesFreed)
	}
	if s.RawMarked != 0 || s.RowsDeleted != 0 {
		t.Errorf("raw/rows tiers must not run when attachments suffice: raw=%d rows=%d", s.RawMarked, s.RowsDeleted)
	}
	for _, id := range []string{"r1-p1", "r2-p1"} {
		if e.rawPruned(id) || !e.resultExists(id) {
			t.Errorf("result %s must keep its raw and its row", id)
		}
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 100 {
		t.Errorf("usage after enforcement = %d, want 100", u)
	}
}

// TestQuotaLiveTestRunExempt: a testRun still ingesting (lifecycle 'live')
// is never touched by any tier — attachments, raw and rows all survive
// until it finishes (the same guard as the gc purge); the next pass then
// applies the ladder.
func TestQuotaLiveTestRunExempt(t *testing.T) {
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "big.bin", mime: "application/octet-stream", size: 200, ageDays: 10}})
	e.bootstrapLedger()
	e.exec(`UPDATE testruns SET lifecycle = 'live', finished_at = NULL WHERE id = 'L-p1'`)
	e.view.Quota.Projects["p1"] = 50

	s := e.runQuota()
	if len(s.Unreachable) != 1 || s.Unreachable[0] != "p1" {
		t.Fatalf("unreachable = %v, want [p1] (live testRun holds the overage)", s.Unreachable)
	}
	if s.Tombstoned != 0 || s.RawMarked != 0 || s.RowsDeleted != 0 {
		t.Errorf("live testRun must be untouched: atts=%d raw=%d rows=%d", s.Tombstoned, s.RawMarked, s.RowsDeleted)
	}
	if !e.attLive("a-p1-0") || e.rawPruned("r1-p1") || !e.resultExists("r1-p1") {
		t.Error("live testRun attachments/raw/rows must all survive")
	}
	// The testRun finishes → the next pass enforces normally.
	e.exec(`UPDATE testruns SET lifecycle = 'finished', finish_reason = 'explicit', finished_at = ? WHERE id = 'L-p1'`, e.ago(1))
	s = e.runQuota()
	if len(s.Unreachable) != 0 {
		t.Fatalf("unreachable after finish = %v, want none", s.Unreachable)
	}
	if e.attLive("a-p1-0") {
		t.Error("finished testRun's over-quota ref must be tombstoned on the next pass")
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 0 {
		t.Errorf("usage after finish-run = %d, want 0", u)
	}
}

// --- ledger-size healing (one truth: enforcement sizes = usage sizes) ---------------

// TestQuotaLedgerSizeHealedEnforcement: legacy zero-size attachment rows
// with a HEALED ledger row (a re-put recorded the real size in blobs)
// must be enforceable — usage (blobs.size) says over quota, and the walk
// reads the same column, so the ref is actually freed. Before the
// blobs-join seeding the walk read attachments.size (0) and freed nothing
// silently while status reported over-quota.
func TestQuotaLedgerSizeHealedEnforcement(t *testing.T) {
	e := newQuotaEnv(t)
	e.seedProject("p1", []qAtt{{name: "legacy.bin", mime: "text/plain", size: 60, ageDays: 5, sizeZero: true}})
	e.bootstrapLedger()
	// Heal the ledger the way a re-put does: blobs.size now carries the
	// real byte count while the legacy attachment row still says 0.
	e.exec(`UPDATE blobs SET size = 60 WHERE size = 0`)
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 60 {
		t.Fatalf("usage from healed ledger = %d, want 60", u)
	}
	e.view.Quota.Projects["p1"] = 30

	s := e.runQuota()
	if s.Tombstoned != 1 || s.BytesFreed != 60 {
		t.Errorf("tombstoned/freed = %d/%d, want 1/60 (enforcement sees the healed size)", s.Tombstoned, s.BytesFreed)
	}
	if e.attLive("a-p1-0") {
		t.Error("the healed-size ref must be tombstoned")
	}
	if u, _ := ProjectUsage(context.Background(), e.d, "p1"); u != 0 {
		t.Errorf("usage after enforcement = %d, want 0", u)
	}
	if len(s.Unreachable) != 0 {
		t.Errorf("unreachable = %v, want none", s.Unreachable)
	}
}

// --- dry-run never mutates -----------------------------------------------------------

// TestQuotaDryRunMutatesNothing: dry-run is planning only — no reconcile
// (the ledger is read as-is, drift counters stay zero), no tombstones, no
// raw marks, no row deletes; the summary still reports what WOULD happen.
func TestQuotaDryRunMutatesNothing(t *testing.T) {
	e := newQuotaEnv(t)
	hBig := attachmentHash(e.t, namedBytes("big.bin", 200))
	e.seedProject("p1", []qAtt{{name: "big.bin", mime: "application/octet-stream", size: 200, ageDays: 10}})
	e.bootstrapLedger()
	e.exec(`UPDATE blobs SET refcount = 99 WHERE hash = ?`, hBig) // drifted ledger
	e.view.Quota.Projects["p1"] = 50

	e.opts.DryRun = true
	s := e.runQuota()
	if !s.DryRun {
		t.Fatal("test harness: dry-run flag not set")
	}
	if s.LedgerDrift != 0 || s.LedgerFixed != 0 {
		t.Errorf("dry-run must not reconcile: drift/fixed = %d/%d, want 0/0", s.LedgerDrift, s.LedgerFixed)
	}
	if _, rc, _ := e.ledger(hBig); rc != 99 {
		t.Errorf("dry-run must leave the drifted refcount alone: %d, want 99", rc)
	}
	if s.Tombstoned != 1 || s.BytesFreed != 200 {
		t.Errorf("dry-run plan = tombstoned %d freed %d, want 1/200", s.Tombstoned, s.BytesFreed)
	}
	if !e.attLive("a-p1-0") {
		t.Error("dry-run must not tombstone")
	}
	if e.rawPruned("r1-p1") || e.rawPruned("r2-p1") {
		t.Error("dry-run must not mark raw pruned")
	}
	if !e.resultExists("r1-p1") || !e.resultExists("r2-p1") {
		t.Error("dry-run must not delete rows")
	}
	if len(s.Unreachable) != 0 {
		t.Errorf("unreachable = %v, want none (plan reaches the limit)", s.Unreachable)
	}

	// The real run then fixes the drift and enforces.
	e.opts.DryRun = false
	s = e.runQuota()
	if s.LedgerDrift < 1 {
		t.Errorf("real run must reconcile the drifted ledger: drift = %d", s.LedgerDrift)
	}
	if _, rc, _ := e.ledger(hBig); rc != 0 {
		t.Errorf("refcount after real run = %d, want 0", rc)
	}
	if e.attLive("a-p1-0") {
		t.Error("real run must tombstone the over-quota ref")
	}
}
