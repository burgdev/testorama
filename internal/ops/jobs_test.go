package ops

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
	"github.com/burgdev/testorama/internal/testutil/wait"
)

// openOpsDB boots a migrated SQLite DB + fs store (temp dirs): the
// database is a copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate.
func openOpsDB(t *testing.T) (*db.DB, *storage.FS) {
	t.Helper()
	dir := t.TempDir()
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, dir, "ops.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	return d, st
}

func registry(t *testing.T, d *db.DB, ttl time.Duration, now func() time.Time) *Registry {
	t.Helper()
	return NewRegistry(d, RegistryOptions{LeaseTTL: ttl, Now: now})
}

func TestJobFinishedMetrics(t *testing.T) {
	// The metric smell fix (add-storage-ops): duration belongs to a proper
	// histogram; the counter is a plain {job, outcome} total. Pin both
	// series on the scrape surface so neither regresses.
	d, _ := openOpsDB(t)
	m := obs.NewMetrics(nil, 0)
	reg := NewRegistry(d, RegistryOptions{Metrics: m})
	if err := reg.Register(Job{Name: "noop", Run: func(context.Context) (map[string]any, error) {
		return map[string]any{"n": 1}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.RunOnce(context.Background(), "noop"); err != nil {
		t.Fatal(err)
	}
	fams, err := m.Registry().Gather()
	if err != nil {
		t.Fatal(err)
	}
	series := map[string]map[string]bool{}
	for _, f := range fams {
		name := f.GetName()
		if name != "testorama_job_finished_total" && name != "testorama_job_finished_duration_seconds" {
			continue
		}
		if series[name] == nil {
			series[name] = map[string]bool{}
		}
		for _, mm := range f.GetMetric() {
			sig := ""
			for _, lp := range mm.GetLabel() {
				sig += lp.GetName() + "=" + lp.GetValue() + ","
			}
			series[name][sig] = true
		}
	}
	want := "job=noop,outcome=ok,"
	if !series["testorama_job_finished_total"][want] {
		t.Fatalf("job_finished_total missing series {job=noop,outcome=ok}: %v", series)
	}
	if !series["testorama_job_finished_duration_seconds"][want] {
		t.Fatalf("job_finished_duration_seconds histogram missing series {job=noop,outcome=ok}: %v", series)
	}
}

func TestClaimJobLeaseExclusivityAndSteal(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	// The clock is the seam, never the wall (TestClaimJobStealMargin's
	// shape below): the database is a copy of the template, and the write
	// pool's first statement opens its connection inside the first claim
	// (130 to 200 ms under the race detector), so a lease stamped with a
	// wall reading taken before that call is born expired under a 50 ms
	// TTL. The claim's subject is the lease's arithmetic over the
	// timestamps it is given, which this pins.
	t0 := time.Now()
	ttl := 50 * time.Millisecond

	_, ok, err := d.ClaimJob(ctx, "gc", "worker-a", ttl, func() time.Time { return t0 })
	if err != nil || !ok {
		t.Fatalf("first claim: %v %v", ok, err)
	}
	// A second worker cannot claim while the lease is live.
	_, ok, err = d.ClaimJob(ctx, "gc", "worker-b", ttl, func() time.Time { return t0.Add(ttl / 2) })
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("double claim must be rejected")
	}
	// After expiry the lease is stealable (crashed worker recovery).
	_, stolen, err := d.ClaimJob(ctx, "gc", "worker-b", ttl, func() time.Time { return t0.Add(2 * ttl) })
	if err != nil || !stolen {
		t.Fatalf("steal on expiry: %v %v", stolen, err)
	}
	// Heartbeat from the deposed owner fails; the new owner's succeeds.
	if _, hb, _ := d.HeartbeatJob(ctx, "gc", "worker-a", ttl, func() time.Time { return t0.Add(2 * ttl) }); hb {
		t.Fatal("deposed owner must not renew")
	}
	if _, hb, err := d.HeartbeatJob(ctx, "gc", "worker-b", ttl, func() time.Time { return t0.Add(3 * ttl) }); err != nil || !hb {
		t.Fatalf("owner renew: %v %v", hb, err)
	}
	// Release + immediate re-claim by anyone.
	if err := d.ReleaseJob(ctx, "gc", "worker-b", t0.Add(4*ttl).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := d.ClaimJob(ctx, "gc", "worker-a", ttl, func() time.Time { return t0.Add(4 * ttl) }); !ok {
		t.Fatal("claim after release must succeed")
	}
	// Runs counted per successful claim.
	rows, err := d.ListJobs(ctx)
	if err != nil || len(rows) != 1 {
		t.Fatalf("list: %v %v", rows, err)
	}
	if rows[0].Runs != 3 {
		t.Fatalf("runs = %d, want 3 (claim, steal, reclaim)", rows[0].Runs)
	}
}

func TestRunOnceRecordsAuditAndEvent(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	r := registry(t, d, time.Minute, time.Now)
	if err := r.Register(Job{Name: "noop", Interval: 0, Run: func(context.Context) (map[string]any, error) {
		return map[string]any{"things": 2}, nil
	}}); err != nil {
		t.Fatal(err)
	}
	summary, err := r.RunOnce(ctx, "noop")
	if err != nil {
		t.Fatal(err)
	}
	if summary["things"].(int) != 2 || summary["outcome"] != "ok" {
		t.Fatalf("summary: %+v", summary)
	}
	var action string
	if err := d.Read.QueryRowContext(ctx, `SELECT action FROM audit_log`).Scan(&action); err != nil || action != "job.run" {
		t.Fatalf("audit row: %v %q", err, action)
	}
	var typ string
	var payload []byte
	if err := d.Read.QueryRowContext(ctx,
		`SELECT event_type, payload FROM event_outbox`).Scan(&typ, &payload); err != nil || typ != "job.finished" {
		t.Fatalf("event row: %v %q", err, typ)
	}
	var p map[string]any
	if err := json.Unmarshal(payload, &p); err != nil {
		t.Fatal(err)
	}
	if p["job"] != "noop" || p["outcome"] != "ok" || p["things"].(float64) != 2 {
		t.Fatalf("event payload: %+v", p)
	}
	// Lease released: another registry takes the job immediately.
	r2 := registry(t, d, time.Minute, time.Now)
	_ = r2
	if _, ok, _ := d.ClaimJob(ctx, "noop", "other", time.Second, func() time.Time { return time.Now() }); !ok {
		t.Fatal("lease must be free after RunOnce")
	}
}

func TestRunOnceUnknownJob(t *testing.T) {
	d, _ := openOpsDB(t)
	r := registry(t, d, time.Minute, time.Now)
	if _, err := r.RunOnce(context.Background(), "nope"); err == nil {
		t.Fatal("unknown job must error")
	}
}

// TestQuietWhenAuditNoiseLaw (add-audit-followups): a QuietWhen no-op
// OK run writes NO job.run audit row but KEEPS the job.finished event;
// a doing-work run and a FAILED run (even when QuietWhen would match)
// both keep their audit row. The law exists because the 30 s
// schedule.tick audited ~2.9k due=0 rows/day of clock noise.
func TestQuietWhenAuditNoiseLaw(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	r := registry(t, d, time.Minute, time.Now)

	quiet := func(sum map[string]any) bool {
		due, _ := sum["due"].(int)
		return due == 0
	}
	noop := func(context.Context) (map[string]any, error) {
		return map[string]any{"due": 0, "fired": 0}, nil // the no-op tick shape
	}
	if err := r.Register(Job{Name: "tick-quiet", Run: noop, QuietWhen: quiet}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register(Job{Name: "tick-busy", Run: func(context.Context) (map[string]any, error) {
		return map[string]any{"due": 1, "fired": 1}, nil // a firing pass
	}, QuietWhen: quiet}); err != nil {
		t.Fatal(err)
	}
	failErr := errors.New("tick store read failed")
	if err := r.Register(Job{Name: "tick-dead", Run: func(context.Context) (map[string]any, error) {
		return map[string]any{"due": 0, "fired": 0}, failErr // fails AS a no-op shape
	}, QuietWhen: quiet}); err != nil {
		t.Fatal(err)
	}

	countAudit := func() int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	countEvents := func() int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM event_outbox`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// No-op OK pass: no audit row, event row present.
	if _, err := r.RunOnce(ctx, "tick-quiet"); err != nil {
		t.Fatal(err)
	}
	if n := countAudit(); n != 0 {
		t.Fatalf("quiet no-op pass must write no job.run audit row, got %d", n)
	}
	if n := countEvents(); n != 1 {
		t.Fatalf("quiet no-op pass still writes its job.finished event, got %d", n)
	}

	// Doing-work pass: audited.
	if _, err := r.RunOnce(ctx, "tick-busy"); err != nil {
		t.Fatal(err)
	}
	if n := countAudit(); n != 1 {
		t.Fatalf("a firing pass must keep its job.run audit row, got %d", n)
	}

	// Failed pass: ALWAYS audited, QuietWhen notwithstanding.
	if _, err := r.RunOnce(ctx, "tick-dead"); err == nil {
		t.Fatal("tick-dead must fail")
	}
	if n := countAudit(); n != 2 {
		t.Fatalf("a failed pass must keep its job.run audit row even in no-op shape, got %d", n)
	}
}

// TestRegistryStealAfterWorkerDeath: worker A claims and dies (no release,
// no heartbeat); after lease expiry worker B's registry picks the job up —
// exactly-once per tick, at-least-one after crashes.
func TestRegistryStealAfterWorkerDeath(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	var mu sync.Mutex
	ran := map[string]int{}
	job := Job{Name: "gc", Interval: 0, Run: func(context.Context) (map[string]any, error) {
		mu.Lock()
		ran["gc"]++
		mu.Unlock()
		return map[string]any{}, nil
	}}
	// One clock for both registries and the seed claim, moved by hand: the
	// database is a copy of the template, and the write pool's first
	// statement opens its connection inside the seed claim (130 to 200 ms
	// under the race detector), so a wall-clock lease of 80 ms is expired
	// before the live worker's first look. The registry's clock is its
	// seam (RegistryOptions.Now); the expiry is a fact of the timestamps.
	now := time.Now()
	clock := func() time.Time { return now }
	dead := registry(t, d, 80*time.Millisecond, clock)
	_ = dead.Register(job) // a test registry's registration of the test's own job: a refusal would surface in the claim asserted below (fix-lint-gosec, R-LG-2)
	live := registry(t, d, 80*time.Millisecond, clock)
	_ = live.Register(job) // a test registry's registration of the test's own job: a refusal would surface in the claim asserted below (fix-lint-gosec, R-LG-2)

	// The dead worker claims but never runs/heartbeats/releases.
	if _, ok, err := d.ClaimJob(ctx, "gc", "dead", 80*time.Millisecond, func() time.Time { return now }); !ok || err != nil {
		t.Fatalf("seed claim: %v %v", ok, err)
	}
	// While the lease is live the live worker's run is skipped.
	if _, err := live.RunOnce(ctx, "gc"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	if n := ran["gc"]; n != 0 {
		mu.Unlock()
		t.Fatalf("job must not run under a live foreign lease, ran %d", n)
	}
	mu.Unlock()
	// Lease expires; the live worker steals and runs.
	now = now.Add(200 * time.Millisecond)
	if _, err := live.RunOnce(ctx, "gc"); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if ran["gc"] != 1 {
		t.Fatalf("job must run after lease expiry, ran %d", ran["gc"])
	}
}

// TestHeartbeatLostAbortsRun: a run outliving its lease (partitioned
// worker) loses the heartbeat race and is canceled — the outcome records
// "error", never a silent overlap.
func TestHeartbeatLostAbortsRun(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	r := NewRegistry(d, RegistryOptions{
		InstanceID: "slow",
		LeaseTTL:   150 * time.Millisecond,
	})
	runStart := make(chan struct{})
	err := r.Register(Job{Name: "hang", Interval: 0, Run: func(rc context.Context) (map[string]any, error) {
		close(runStart)
		<-rc.Done() // simulate a long run; the steal must cancel it
		return nil, rc.Err()
	}})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, rerr := r.RunOnce(ctx, "hang")
		done <- rerr
	}()
	<-runStart
	// Steal mid-run; the next heartbeat from "slow" fails and cancels.
	if _, ok, serr := d.ClaimJob(ctx, "hang", "thief", time.Minute, func() time.Time { return time.Now().Add(time.Hour) }); !ok || serr != nil {
		t.Fatalf("steal: %v %v", ok, serr)
	}
	select {
	case rerr := <-done:
		if rerr == nil {
			t.Fatal("canceled run must report an error outcome")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("run was not aborted after lease loss")
	}
	// The aborted worker's late FinishJob is owner-guarded: the thief
	// owns the lease row now, so the stolen worker's write must no-op
	// and the thief's outcome is the one that lands.
	if err := d.FinishJob(ctx, "hang", "slow", "error", time.Second); err == nil {
		t.Fatal("stolen worker's FinishJob must no-op (owner guard)")
	}
	if err := d.FinishJob(ctx, "hang", "thief", "ok", time.Second); err != nil {
		t.Fatalf("thief finish: %v", err)
	}
	var outcome string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT last_outcome FROM jobs WHERE name = 'hang'`).Scan(&outcome); err != nil || outcome != "ok" {
		t.Fatalf("outcome: %v %q", err, outcome)
	}
}

func TestPruneAudit(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 12, 14, 3, 55, 321_000_000, time.UTC)
	old, fresh := now.Add(-200*24*time.Hour).UnixMilli(), now.UnixMilli()
	oldID, freshID := ids.New(), ids.New()
	for _, row := range []struct {
		id string
		ts int64
	}{
		{oldID, old},
		{freshID, fresh},
	} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO audit_log (id, actor, action, target, old_value, new_value, source_ip, created_at)
			 VALUES (?, 'system', 'x', '', '', '', '', ?)`), row.id, row.ts); err != nil {
			t.Fatal(err)
		}
	}
	n, err := pruneAudit(ctx, d, 180, func() time.Time { return now })
	if err != nil || n != 1 {
		t.Fatalf("prune: %d %v", n, err)
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT id, created_at FROM audit_log`)
	if err != nil {
		t.Fatalf("select surviving audit rows: %v", err)
	}
	defer rows.Close()
	type survivor struct {
		id        string
		createdAt int64
	}
	var kept []survivor
	for rows.Next() {
		var s survivor
		if err := rows.Scan(&s.id, &s.createdAt); err != nil {
			t.Fatalf("scan surviving audit row: %v", err)
		}
		kept = append(kept, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate surviving audit rows: %v", err)
	}
	if len(kept) != 1 || kept[0].id != freshID || kept[0].createdAt != fresh {
		t.Fatalf("surviving audit rows = %+v, want exactly [{id:%s createdAt:%d}] (old id=%s must be pruned)",
			kept, freshID, fresh, oldID)
	}
}

func TestGCIntervalFromEnv(t *testing.T) {
	t.Setenv("TESTORAMA_GC_INTERVAL", "0")
	if v, err := GCIntervalFromEnv(nil); err != nil || v != 0 {
		t.Fatalf("0 disables: %v %v", v, err)
	}
	t.Setenv("TESTORAMA_GC_INTERVAL", "6h")
	if v, err := GCIntervalFromEnv(nil); err != nil || v != 6*time.Hour {
		t.Fatalf("6h: %v %v", v, err)
	}
	t.Setenv("TESTORAMA_GC_INTERVAL", "nope")
	if _, err := GCIntervalFromEnv(nil); err == nil {
		t.Fatal("malformed interval must error")
	}
}

// TestGCAnchorFromEnv: the spec-09 maintenance-window anchor resolves
// daily 02:00 by default, HH:MM verbatim, off disables, malformed fails.
func TestGCAnchorFromEnv(t *testing.T) {
	t.Setenv("TESTORAMA_GC_AT", "")
	if v, err := GCAnchorFromEnv(nil); err != nil || v != DefaultGCAnchor {
		t.Fatalf("default: %q %v", v, err)
	}
	t.Setenv("TESTORAMA_GC_AT", "3:30")
	if v, err := GCAnchorFromEnv(nil); err != nil || v != "3:30" {
		t.Fatalf("3:30: %q %v", v, err)
	}
	t.Setenv("TESTORAMA_GC_AT", "off")
	if v, err := GCAnchorFromEnv(nil); err != nil || v != "" {
		t.Fatalf("off: %q %v", v, err)
	}
	t.Setenv("TESTORAMA_GC_AT", "nope")
	if _, err := GCAnchorFromEnv(nil); err == nil {
		t.Fatal("malformed anchor must fail loudly")
	}
}

// TestRegisterDefaultsGCAnchor: the default gc schedule is the spec-09
// maintenance window — daily 02:00 local, anchored; env and DefaultDeps
// override; malformed env fails RegisterDefaults (boot-time validation).
func TestRegisterDefaultsGCAnchor(t *testing.T) {
	findGC := func(r *Registry) Job {
		t.Helper()
		for _, j := range r.Jobs() {
			if j.Name == JobGC {
				return j
			}
		}
		t.Fatal("gc job not registered")
		return Job{}
	}
	t.Setenv("TESTORAMA_GC_AT", "")
	d, _ := openOpsDB(t)
	r := registry(t, d, time.Minute, time.Now)
	if err := (DefaultDeps{DB: d, GCInterval: time.Hour}).RegisterDefaults(r); err != nil {
		t.Fatal(err)
	}
	if got := findGC(r); got.Anchor != DefaultGCAnchor || got.Interval != time.Hour {
		t.Fatalf("gc schedule = %q/%v, want 02:00 anchored hourly", got.Anchor, got.Interval)
	}
	t.Setenv("TESTORAMA_GC_AT", "3:30")
	r2 := registry(t, d, time.Minute, time.Now)
	if err := (DefaultDeps{DB: d, GCInterval: time.Hour}).RegisterDefaults(r2); err != nil {
		t.Fatal(err)
	}
	if got := findGC(r2); got.Anchor != "3:30" {
		t.Fatalf("env anchor = %q, want 3:30", got.Anchor)
	}
	t.Setenv("TESTORAMA_GC_AT", "off")
	r3 := registry(t, d, time.Minute, time.Now)
	if err := (DefaultDeps{DB: d, GCInterval: time.Hour}).RegisterDefaults(r3); err != nil {
		t.Fatal(err)
	}
	if got := findGC(r3); got.Anchor != "" {
		t.Fatalf("off = %q, want unanchored", got.Anchor)
	}
	// Deps field wins over env.
	r4 := registry(t, d, time.Minute, time.Now)
	if err := (DefaultDeps{DB: d, GCInterval: time.Hour, GCAnchor: "4:15"}).RegisterDefaults(r4); err != nil {
		t.Fatal(err)
	}
	if got := findGC(r4); got.Anchor != "4:15" {
		t.Fatalf("deps anchor = %q, want 4:15", got.Anchor)
	}
	t.Setenv("TESTORAMA_GC_AT", "bogus")
	r5 := registry(t, d, time.Minute, time.Now)
	if err := (DefaultDeps{DB: d, GCInterval: time.Hour}).RegisterDefaults(r5); err == nil {
		t.Fatal("malformed TESTORAMA_GC_AT must fail RegisterDefaults")
	}
}

// TestRegisterRejectsBadAnchor: anchors validate at registration (boot).
func TestRegisterRejectsBadAnchor(t *testing.T) {
	d, _ := openOpsDB(t)
	r := registry(t, d, time.Minute, time.Now)
	for _, bad := range []string{"25:00", "02:60", "2", "o'clock"} {
		err := r.Register(Job{Name: "x", Interval: time.Hour, Anchor: bad,
			Run: func(context.Context) (map[string]any, error) { return nil, nil }})
		if err == nil {
			t.Fatalf("anchor %q must be rejected at Register", bad)
		}
	}
	if err := r.Register(Job{Name: "x", Interval: time.Hour, Anchor: "02:00",
		Run: func(context.Context) (map[string]any, error) { return nil, nil }}); err != nil {
		t.Fatalf("valid anchor: %v", err)
	}
}

// TestParseClockAndNextWindow: the maintenance-window schedule math —
// next wall-clock occurrence, strictly-after boundary, catch-up skips
// missed windows, sub-daily intervals repeat from the anchored slot.
func TestParseClockAndNextWindow(t *testing.T) {
	if h, m, err := parseClock("02:00"); err != nil || h != 2 || m != 0 {
		t.Fatalf("parse 02:00: %d %d %v", h, m, err)
	}
	if h, m, err := parseClock("23:59"); err != nil || h != 23 || m != 59 {
		t.Fatalf("parse 23:59: %d %d %v", h, m, err)
	}
	for _, bad := range []string{"24:00", "02:60", "0200", "", "2:3:4", "-1:00"} {
		if _, _, err := parseClock(bad); err == nil {
			t.Errorf("parseClock(%q) must fail", bad)
		}
	}
	loc := time.Local
	at := func(h, m int) time.Time { return time.Date(2025, 3, 10, h, m, 0, 0, loc) }
	day := func(d, h, m int) time.Time { return time.Date(2025, 3, d, h, m, 0, 0, loc) }
	// Before the window: today's slot.
	if got, want := nextWindow(at(1, 0), 2, 0, 24*time.Hour), day(10, 2, 0); !got.Equal(want) {
		t.Fatalf("before window: got %v want %v", got, want)
	}
	// After the window: tomorrow's slot.
	if got, want := nextWindow(at(3, 30), 2, 0, 24*time.Hour), day(11, 2, 0); !got.Equal(want) {
		t.Fatalf("after window: got %v want %v", got, want)
	}
	// Exactly at the slot: strictly after → the next interval slot.
	if got, want := nextWindow(at(2, 0), 2, 0, 24*time.Hour), day(11, 2, 0); !got.Equal(want) {
		t.Fatalf("at slot: got %v want %v", got, want)
	}
	// Three days of downtime: missed windows are skipped, not replayed.
	if got, want := nextWindow(day(13, 5, 0), 2, 0, 24*time.Hour), day(14, 2, 0); !got.Equal(want) {
		t.Fatalf("downtime catch-up: got %v want %v", got, want)
	}
	// Sub-daily interval: anchored at 02:00, repeats every 6h from the slot.
	if got, want := nextWindow(at(3, 0), 2, 0, 6*time.Hour), at(8, 0); !got.Equal(want) {
		t.Fatalf("sub-daily: got %v want %v", got, want)
	}
	if got, want := nextWindow(at(9, 0), 2, 0, 6*time.Hour), at(14, 0); !got.Equal(want) {
		t.Fatalf("sub-daily later: got %v want %v", got, want)
	}
}

// TestClaimJobStealMargin (add-storage-ops review): a lease must be past
// expiry by the drift margin before another worker may steal it — a thief
// whose clock runs slightly ahead must not abort a healthy run. Once past
// the margin, the steal goes through.
func TestClaimJobStealMargin(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	t0 := time.Now()
	if _, ok, err := d.ClaimJob(ctx, "gc", "a", time.Hour, func() time.Time { return t0 }); !ok || err != nil {
		t.Fatalf("seed claim: %v %v", ok, err)
	}
	// Expired but inside the margin: no steal.
	if _, ok, _ := d.ClaimJob(ctx, "gc", "b", time.Hour, func() time.Time { return t0.Add(time.Hour + 10*time.Second) }); ok {
		t.Fatal("steal within the drift margin must be rejected")
	}
	// Past the margin: steal.
	if _, ok, err := d.ClaimJob(ctx, "gc", "b", time.Hour, func() time.Time { return t0.Add(time.Hour + db.JobStealMargin) }); err != nil || !ok {
		t.Fatalf("steal past the margin: %v %v", ok, err)
	}
}

// TestBootSlotsStagger: RunOnStart boot passes get deterministic,
// alphabetical slots — the registered pair (audit-prune, quota) must land
// on DIFFERENT slots so a restart never fires both boot passes at once,
// and jobs without RunOnStart get no slot at all.
func TestBootSlotsStagger(t *testing.T) {
	slots := bootSlots([]Job{
		{Name: "quota", RunOnStart: true},
		{Name: "gc"},
		{Name: "audit-prune", RunOnStart: true},
	})
	if len(slots) != 2 {
		t.Fatalf("slots = %v, want exactly the two RunOnStart jobs", slots)
	}
	if slots["audit-prune"] != 5*time.Second {
		t.Errorf("audit-prune slot = %v, want 5s (the base boot slot)", slots["audit-prune"])
	}
	if slots["quota"] != 15*time.Second {
		t.Errorf("quota slot = %v, want 15s (staggered past audit-prune)", slots["quota"])
	}
	if _, ok := slots["gc"]; ok {
		t.Error("gc has no RunOnStart — it must get no boot slot")
	}
}

// TestEnsureJobRunsAfterStart pins the hot-reload lane (add-volume-watcher):
// a job ensured AFTER Start gets its own loop and runs on its interval;
// RemoveJob stops the loop and unregisters the name.
func TestEnsureJobRunsAfterStart(t *testing.T) {
	d, _ := openOpsDB(t)
	reg := registry(t, d, 500*time.Millisecond, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	reg.Start(ctx) // empty registry — nothing scheduled yet

	var runs atomic.Int64
	if err := reg.EnsureJob(ctx, Job{
		Name: "dyn", Interval: 20 * time.Millisecond, RunOnStart: true,
		Run: func(context.Context) (map[string]any, error) {
			runs.Add(1)
			return nil, nil
		},
	}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, 2*time.Second, func() bool { return runs.Load() >= 2 })
	base := runs.Load()

	reg.RemoveJob("dyn")
	waitFor(t, 2*time.Second, func() bool {
		for _, j := range reg.Jobs() {
			if j.Name == "dyn" {
				return false
			}
		}
		return true
	})
	time.Sleep(150 * time.Millisecond) // a few former ticks pass
	if since := runs.Load() - base; since != 0 {
		t.Fatalf("removed job kept running: +%d runs after RemoveJob", since)
	}
	if _, err := reg.RunOnce(context.Background(), "dyn"); err == nil {
		t.Fatal("RunOnce on a removed job must report unknown")
	}
}

// ── the lease's law, read from a ledger (fix-job-lease-lifetime, item 3) ──
//
// What a steal preserves is the LEASE's law — no run BEGINS while
// another's lease is live (unexpired past the steal margin: the claim's
// own predicate), and the dispossessed run aborts at its next heartbeat —
// never "two run functions never in flight at once": the abort lags one
// beat, so the challenger's run is already in flight when the dispossessed
// one still is. An assertion that the FIRST holder always wins (the
// standing `aRuns+bRuns == 1` after a 200 ms window) reds on every lawful
// steal — CI's recorded red: both counters at one after the holder's
// lease-lost warning, a stalled heartbeat letting the lease lapse past
// its margin. Nine hundred fifty race iterations never reproduced the
// stall, and a stall is not the tool: the steal is FORCED here instead, by
// construction, through the RegistryOptions.Now seam.

// The arithmetic under test, all at the standing TTL.
const (
	exclTTL    = 400 * time.Millisecond
	exclBeat   = exclTTL / 3            // 133 ms: the heartbeat's cadence (the registry's beat)
	exclTick   = 40 * time.Millisecond  // the job's interval: each registry's ticks against the other's lease
	exclWindow = 200 * time.Millisecond // five ticks: the defect's opportunity, never the oracle
	exclDrift  = 100 * time.Millisecond // the ε past TTL + margin the challenger's clock is switched to
)

// exclMargin is the steal margin the claim applies at this TTL —
// db.JobStealMargin capped at a quarter of the TTL (100 ms here) — read
// the way ClaimJob reads it.
func exclMargin() time.Duration {
	m := db.JobStealMargin
	if q := exclTTL / 4; q < m {
		m = q
	}
	return m
}

// exclEntry is one run in the ledger.
type exclEntry struct {
	worker      string
	enteredReal time.Time // one timeline, for interval intersection
	// claimClock is the row's last_run_at as the run's own entry read it:
	// the clock reading its own claim compared with (the claim stamps
	// last_run_at from the same reading as lease_until), unix ms — the
	// claim's OWN comparison restated with no slack for the claim-to-entry
	// delay an entry-clock law (the seed's) would need on a stalled box.
	claimClock   int64
	exitedReal   time.Time // zero while in flight; stamped under the ledger's lock
	leaseUntil   int64     // the jobs row's lease_until (unix ms) as the run's OWN entry read it
	ownerAtEntry string    // the row's owner as the run's own entry read it
	rowErr       error     // the entry's read of the row failed — a harness fault: the law reads nothing it cannot
}

// exclLedger records every run's entry and exit under one lock (the spec
// pass's first probe stamped the exit bare and the detector reported the
// overlap check's read).
type exclLedger struct {
	mu      sync.Mutex
	entries []*exclEntry
}

// block is the registries' run function: the entry is recorded — the real
// time and the row read on the read pool as the run's own entry saw it
// (its owner, its stamp, the claim's clock reading) — then the run holds
// its lease like a long watcher until its context ends, and the exit is
// stamped under the lock.
func (l *exclLedger) block(worker string, d *db.DB) func(context.Context) (map[string]any, error) {
	return func(ctx context.Context) (map[string]any, error) {
		e := &exclEntry{worker: worker, enteredReal: time.Now()}
		rows, err := d.ListJobs(context.Background())
		switch {
		case err != nil:
			e.rowErr = err
		case len(rows) != 1:
			e.rowErr = fmt.Errorf("%d jobs rows, want 1", len(rows))
		default:
			e.leaseUntil, e.ownerAtEntry, e.claimClock = rows[0].LeaseUntil, rows[0].Owner, rows[0].LastRunAt
		}
		l.mu.Lock()
		l.entries = append(l.entries, e)
		l.mu.Unlock()
		<-ctx.Done()
		l.mu.Lock()
		e.exitedReal = time.Now()
		l.mu.Unlock()
		return nil, nil
	}
}

// counts reads the ledger: the runs in flight, the exited, the entered.
func (l *exclLedger) counts() (live, exited, entered int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.entries {
		if e.exitedReal.IsZero() {
			live++
		} else {
			exited++
		}
	}
	return live, exited, len(l.entries)
}

// enteredBy counts the ledger's entries of one worker.
func (l *exclLedger) enteredBy(worker string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, e := range l.entries {
		if e.worker == worker {
			n++
		}
	}
	return n
}

// exitedBy counts the ledger's exited entries of one worker.
func (l *exclLedger) exitedBy(worker string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, e := range l.entries {
		if e.worker == worker && !e.exitedReal.IsZero() {
			n++
		}
	}
	return n
}

// inFlightWorker names the one run in flight, or "" when not exactly one.
func (l *exclLedger) inFlightWorker() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	worker, live := "", 0
	for _, e := range l.entries {
		if e.exitedReal.IsZero() {
			live++
			worker = e.worker
		}
	}
	if live != 1 {
		return ""
	}
	return worker
}

// overlaps reads L1 over the whole ledger — NO UNLAWFUL OVERLAP: for every
// pair in flight at one instant on the real timeline (the earlier run not
// exited when the later entered; an OPEN earlier run counts as in flight
// through now), the later run's claim, by ITS registry's clock (the
// row's last_run_at as its own entry read it), is at or past the earlier
// run's lease_until — as the earlier run's entry read it — plus the
// margin. This is the claim's own predicate restated (lease_until ≤
// claimNow − margin; the earlier run's entry stamp is never above the
// row's stamp at the later claim, since renewals only move it FORWARD),
// so every lawful steal satisfies it with no slack bought by timing, and
// under the forced drift the later run's clock is AHEAD and the law reads
// the larger lapse, as the product does. A run that enters while the row
// already names ANOTHER owner is itself unlawful: no claim can lawfully
// take a lease between a run's claim and its first statement (its
// heartbeat renews every beat, and a lease lapses only TTL + margin past
// its last renewal), so a second claim landing in that gap broke the
// guard — a lease handed to both reads this way whenever the loser's
// claim lands between the winner's claim and its row read (the seed left
// the case unchecked; a dropped guard escaped it by a coin flip).
//
// The third return is the number of DISTINCT later entries among the
// overlaps read — the steals, lawful or not: the count a consistent
// reading of the window agrees with (readWindow).
func (l *exclLedger) overlaps(now time.Time) (unlawful, lawful []string, steals int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, e := range l.entries {
		if e.rowErr != nil {
			return nil, nil, 0, fmt.Errorf("%s's entry: %w", e.worker, e.rowErr)
		}
	}
	later := map[*exclEntry]bool{}
	for i, a := range l.entries {
		for _, b := range l.entries[i+1:] {
			end := a.exitedReal
			if end.IsZero() {
				end = now
			}
			if !b.enteredReal.Before(end) {
				continue // no overlap: the earlier run had exited before the later entered
			}
			later[b] = true
			if a.ownerAtEntry != a.worker {
				unlawful = append(unlawful, fmt.Sprintf("UNLAWFUL overlap: %s entered while the row already named %s — dispossessed at its own entry, a second claim landed between its claim and its first statement", a.worker, a.ownerAtEntry))
				continue
			}
			lapse := time.Duration(b.claimClock-a.leaseUntil) * time.Millisecond
			if lapse < exclMargin() {
				unlawful = append(unlawful, fmt.Sprintf("UNLAWFUL overlap: %s's claim read its clock %v past %s's lease_until, before the %v margin", b.worker, lapse, a.worker, exclMargin()))
			} else {
				lawful = append(lawful, fmt.Sprintf("lawful steal: %s's claim read its clock %v past %s's lease_until (>= the %v margin)", b.worker, lapse, a.worker, exclMargin()))
			}
		}
	}
	return unlawful, lawful, len(later), nil
}

// checkL1 reads L1 and fails the test on an unlawful overlap or an entry
// that could not read its row; the lawful overlaps are returned for the
// record with the count of steals read.
func (l *exclLedger) checkL1(t *testing.T, when string) (int, []string) {
	t.Helper()
	unlawful, lawful, steals, err := l.overlaps(time.Now())
	if err != nil {
		t.Fatalf("the lease ledger at %s: a run's entry could not read the row: %v", when, err)
	}
	for _, u := range unlawful {
		t.Fatalf("lease not exclusive (%s): %s", when, u)
	}
	return steals, lawful
}

// leaseRow reads the one jobs row.
func leaseRow(t *testing.T, d *db.DB) db.JobRow {
	t.Helper()
	rows, err := d.ListJobs(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatalf("the jobs table must hold the one row: %+v (err %v)", rows, err)
	}
	return rows[0]
}

// readWindow is PHASE 1's whole assertion — the ledger's laws and a count
// CONSISTENT with them: L1 first, so a lease handed to both reds HERE on
// every run, deterministically; then the count agrees with the lawful
// steals read — entered == 1 + steals and exited == steals — with exactly
// one run in flight and the row naming it. A lawful steal read inside the
// window is the load event CI recorded (a heartbeat let lapse past its
// margin: the lease's own law, kept) — LOGGED as such, never the oracle;
// every dispossessed run's exit is waited for (L2) before the count is
// read, so the window's wall-clock length under load decides nothing
// (R1: a count and a row that disagree — a thief that has claimed but not
// entered, a holder not yet aborted — are read again through the one wait
// helper, never failed). The run in flight is phase 2's holder; the first
// cut's standing count (entered == 1, whatever the laws read) was itself a
// pace-dependent oracle that CI's stall reds.
func (l *exclLedger) readWindow(t *testing.T, d *db.DB) (holder string, steals int, lawful []string) {
	t.Helper()
	steals, lawful = l.checkL1(t, "the window's end")
	if steals > 0 {
		t.Logf("phase 1: a LAWFUL steal inside the window — the load event CI recorded (a heartbeat let lapse past its margin; the window is the defect's opportunity, never the oracle): %v", lawful)
		// L2 — every dispossessed run exits: the abort fires at its next heartbeat.
		// quiet box: 104–114 ms under -race, one beat (the seed's fixround/30-lawful-steal-in-window-x5.log)
		wait.For(t, wait.Bound{What: "the dispossessed run exits inside the window (the abort at its next heartbeat)", Quiet: exclBeat, Multiple: 15}, func() bool {
			live, exited, _ := l.counts()
			return live == 1 && exited == steals
		})
	}
	for round := 0; ; round++ {
		live, exited, entered := l.counts()
		holder = l.inFlightWorker()
		row := leaseRow(t, d)
		if entered == 1+steals && exited == steals && live == 1 && row.Owner == holder {
			break
		}
		if round == 2 {
			t.Fatalf("lease not exclusive (phase 1): the count must agree with the lawful steals read — entered=%d (want 1 + %d steals), exited=%d (want %d), live=%d (want 1), the row naming %q (want %q); the overlaps read: %v", entered, steals, exited, steals, live, row.Owner, holder, lawful)
		}
		before := entered + exited
		wait.For(t, wait.Bound{What: "the ledger's next entry or exit (a count and a row that disagree are re-read, never failed)", Quiet: exclBeat, Multiple: 5}, func() bool {
			_, x, n := l.counts()
			return n+x > before
		})
		steals, lawful = l.checkL1(t, "the window's end, re-read")
	}
	if steals == 0 {
		t.Logf("phase 1: one run in flight (%s holds; the other registry's ticks inside the window skipped against the live lease); the row names %s", holder, leaseRow(t, d).Owner)
	} else {
		_, exited, entered := l.counts()
		t.Logf("phase 1: %d runs entered, %d exited after %d lawful steal(s) inside the window; one run in flight (%s holds); the row names %s", entered, exited, steals, holder, leaseRow(t, d).Owner)
	}
	return holder, steals, lawful
}

// TestEnsureJobLeaseExclusive: the same job name ensured on two registries
// (one DB — a replica set) keeps the LEASE's law, in two phases, and after
// the current holder's job is removed the other takes over by the run's
// RELEASE (the server-ops requirement "A job's release outlives its loop's
// cancellation"). Every run enters a ledger (worker, real time, its
// registry's clock, the row as its own entry read it) and exits under its
// lock; the assertion is the ledger's three laws: L1 no unlawful overlap,
// L2 every dispossessed run ends, L3 exactly one run in flight with the
// row naming it.
//
// PHASE 1 is the plain contention with BOTH clocks real — each registry's
// RegistryOptions.Now a closure over a variable the test owns, zero here —
// so after the window (the defect's opportunity, never the oracle) exactly
// one run is in flight and the row names it; a lease handed to both (the
// claim's guard dropped) reds L1 HERE, on every run, with no rig. PHASE 2
// switches the CHALLENGER's clock past TTL + margin + ε — the drift the
// margin bounds, exceeded on purpose — so its next tick finds the holder's
// lease lapsed and steals, lawfully: the ledger shows ONE overlap, lawful
// by L1; the dispossessed run exits at its next heartbeat (L2); the row
// names the challenger (L3). The test is thereby GREEN under the very
// steal that reds the standing assertion on CI — the cure's proof, by
// construction, with no stall and no rig.
//
// THE HANDOVER is by the RELEASE: the drift returned to zero first (one
// clock from here), then RemoveJob on the CURRENT holder — its loop's
// context cancelled, the run returning at once, the release landing under
// a context of its own — and the takeover awaited as that fact
// (`lease_until` reads 0, a state the expiry never writes) and never as an
// expiry; the taker's entry follows at its next tick.
func TestEnsureJobLeaseExclusive(t *testing.T) {
	d, _ := openOpsDB(t)
	// No warm-up write: the write pool opens its connection lazily inside
	// the first claim, and the lease that claim writes is live at its
	// commit (the lease is measured from its write), so the cold pool
	// steals nothing; the first claim's wait is paid inside its
	// transaction.
	var driftA, driftB atomic.Int64 // phase 1: both zero — both clocks real
	clockA := func() time.Time { return time.Now().Add(time.Duration(driftA.Load())) }
	clockB := func() time.Time { return time.Now().Add(time.Duration(driftB.Load())) }
	a := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: exclTTL, Now: clockA})
	b := NewRegistry(d, RegistryOptions{InstanceID: "worker-b", LeaseTTL: exclTTL, Now: clockB})
	regs := map[string]*Registry{"worker-a": a, "worker-b": b}
	drifts := map[string]*atomic.Int64{"worker-a": &driftA, "worker-b": &driftB}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var l exclLedger
	if err := a.EnsureJob(ctx, Job{Name: "watch", Interval: exclTick, Run: l.block("worker-a", d)}); err != nil {
		t.Fatal(err)
	}
	if err := b.EnsureJob(ctx, Job{Name: "watch", Interval: exclTick, Run: l.block("worker-b", d)}); err != nil {
		t.Fatal(err)
	}

	// PHASE 1 — the plain contention, both clocks real.
	// The first claim lands inside one tick plus the claim's own write (the
	// write pool's lazy open paid inside its transaction) and the entry's
	// row read.
	// quiet box: 247–256 ms under -race on this box (the cold pool's first
	// write paid inside the transaction; the seed's 154–174 ms with the
	// warm-up write, 56-item2-two-phase-warm-x5.log, 2026-12-20); beside
	// another lane's compile, 898 ms once in 200 — the multiple is 20.
	wait.For(t, wait.Bound{What: "the first claim lands (one of the two registries runs the job)", Quiet: 250 * time.Millisecond, Multiple: 20}, func() bool {
		_, _, entered := l.counts()
		return entered >= 1
	})
	time.Sleep(exclWindow)                  // the window: the defect's opportunity — five of the other registry's ticks against the held lease
	holder, steals, _ := l.readWindow(t, d) // the ledger's laws, and a count that agrees with them: a lawful steal inside the window is logged there, never the oracle

	// PHASE 2 — the steal, through the injected clock: the challenger is the
	// registry whose run is not in flight (phase 1's holder, whatever the
	// window saw); its clock goes past TTL + margin.
	challenger := "worker-b"
	if holder == "worker-b" {
		challenger = "worker-a"
	}
	drifts[challenger].Store(int64(exclTTL + exclMargin() + exclDrift))
	// Its next tick finds the holder's lease lapsed and steals. The waited
	// fact is the FORCED STEAL itself — the one overlap more than the
	// window read — never "the challenger has entered", which a steal
	// inside the window already satisfies.
	// quiet box: 31–43 ms under -race, one tick (the seed's 20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the forced steal (the one overlap more than the window read)", Quiet: 50 * time.Millisecond, Multiple: 20}, func() bool {
		_, _, n, err := l.overlaps(time.Now())
		return err == nil && n == steals+1
	})
	forced, lawfulForced := l.checkL1(t, "after the forced steal")
	if forced != steals+1 {
		t.Fatalf("phase 2: the forced steal must be the one overlap more than the window read — steals=%d, want %d; the overlaps read: %v", forced, steals+1, lawfulForced)
	}
	lawful := lawfulForced
	// L2 — the dispossessed run ends: the abort fires at its next heartbeat.
	// quiet box: 104–113 ms under -race, one beat (the seed's 20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the dispossessed run exits (the abort at its next heartbeat)", Quiet: exclBeat, Multiple: 15}, func() bool {
		return l.exitedBy(holder) >= 1
	})
	// L3 — one run in flight, the row names it.
	if w := l.inFlightWorker(); w != challenger {
		t.Fatalf("phase 2: the one run in flight must be the challenger %s, got %q", challenger, w)
	}
	if row := leaseRow(t, d); row.Owner != challenger {
		t.Fatalf("phase 2: the lease row must name the challenger %s, got %+v", challenger, row)
	}
	_, exited, entered := l.counts()
	t.Logf("phase 2: %d runs entered, %d exited; %v; the row names %s", entered, exited, lawful, challenger)

	// THE HANDOVER — the drift off first, so one clock runs from here (left
	// on, the challenger's lease stands TTL + margin + ε ahead, and the
	// taker's real clock could not tell a release from an expiry).
	drifts[challenger].Store(0)
	// The challenger's first renewal on the real clock: its next heartbeat tick.
	// quiet box: 22–33 ms under -race (the seed's 20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the challenger's first renewal on the real clock (the drift off)", Quiet: exclBeat, Multiple: 15}, func() bool {
		rows, err := d.ListJobs(context.Background())
		return err == nil && len(rows) == 1 && rows[0].Owner == challenger && time.Until(time.UnixMilli(rows[0].LeaseUntil)) < exclTTL
	})
	// The taker (the former holder) is the other registry. Its loop stops
	// first, so the released state is STABLE for the wait — a fact, never a
	// window raced by the taker's next 40 ms tick — and it is re-armed
	// once the release is read: its first tick then claims the released
	// lease, the takeover at its next tick.
	taker := "worker-a"
	if challenger == "worker-a" {
		taker = "worker-b"
	}
	regs[taker].RemoveJob("watch")
	tRemove := time.Now()
	regs[challenger].RemoveJob("watch") // cancels the holder's loop context: the run returns at once and the release lands under a context of its own
	// THE FACT: the row's lease_until reads 0 — released, a state the expiry
	// never writes (an expired lease keeps its past stamp until another
	// worker claims). The cancelled loop context threaded through the
	// release leaves the stamp in place and the handover waits for the
	// expiry plus the margin — red here.
	// quiet box: 2–4 ms under -race (the spec pass's 03-probeC: 3 ms); on
	// this box beside another lane's compile, 236 ms once in 200 — the
	// multiple is 300 so a saturated box cannot end the wait; nothing
	// claims until the taker is re-armed below, so the fact is stable.
	wait.For(t, wait.Bound{What: "the release lands after RemoveJob (lease_until reads 0: the handover is the release's)", Quiet: 3 * time.Millisecond, Multiple: 300}, func() bool {
		return leaseRow(t, d).LeaseUntil == 0
	})
	if n := l.exitedBy(challenger); n != 1 {
		t.Fatalf("the handover: the holder's run must have returned on the removal (exits=%d, want 1)", n)
	}
	if err := regs[taker].EnsureJob(ctx, Job{Name: "watch", Interval: exclTick, Run: l.block(taker, d)}); err != nil {
		t.Fatal(err)
	}
	// The taker's entry at its next tick.
	// quiet box: 40–44 ms under -race, one tick
	wait.For(t, wait.Bound{What: "the taker's entry after the handover (its next tick claims the released lease)", Quiet: exclTick, Multiple: 25}, func() bool {
		return l.enteredBy(taker) >= 2
	})
	handover := time.Since(tRemove)
	// The law read once more over the whole ledger at the close (the seed's D3).
	l.checkL1(t, "at the close")
	if row := leaseRow(t, d); row.Owner != taker {
		t.Fatalf("the lease row must move to %s after the takeover, got %+v", taker, row)
	}
	if w := l.inFlightWorker(); w != taker {
		t.Fatalf("after the takeover the one run in flight must be %s, got %q", taker, w)
	}
	_, _, entered = l.counts()
	t.Logf("the two-phase body green: %d runs entered in all (%d lawful steal(s) inside the window, then the forced one); %v; the handover %v after RemoveJob — by the release (lease_until read 0), the taker's entry at its next tick", entered, steals, lawful, handover.Round(time.Millisecond))
}

// waitFor polls cond until true or the deadline expires (fails the test).
// 10 ms cadence — fast enough for lease/takeover timing, cheap enough to
// run beside -race.
func waitFor(t *testing.T, d time.Duration, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("condition not met within %s", d)
}

// recLogger records formatted messages (the closed-DB test's observable).
type recLogger struct {
	mu   *sync.Mutex
	msgs *[]string
}

func (l recLogger) Enabled(context.Context, slog.Level) bool { return true }
func (l recLogger) Handle(_ context.Context, r slog.Record) error {
	l.mu.Lock()
	*l.msgs = append(*l.msgs, r.Message+" job="+fmt.Sprint(attrVal(r, "job")))
	l.mu.Unlock()
	return nil
}
func (l recLogger) WithAttrs([]slog.Attr) slog.Handler { return l }
func (l recLogger) WithGroup(string) slog.Handler      { return l }

func attrVal(r slog.Record, key string) any {
	var out any
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			out = a.Value.Any()
		}
		return true
	})
	return out
}

// TestJobLoopStopsOnClosedDB (review fix round): a registry outliving
// its DB (a test harness closing the pool without stopping the server)
// used to log "job failed ... database is closed" on every tick forever.
// Now the closed pool is terminal: one "job loop stopping" line, then
// silence — the same doctrine as the tracker plane / live manager.
func TestJobLoopStopsOnClosedDB(t *testing.T) {
	d, _ := openOpsDB(t)
	var mu sync.Mutex
	var msgs []string
	lg := slog.New(recLogger{mu: &mu, msgs: &msgs})
	r := NewRegistry(d, RegistryOptions{Log: lg})
	if err := r.Register(Job{Name: "ticker", Interval: 10 * time.Millisecond,
		Run: func(context.Context) (map[string]any, error) { return nil, nil }}); err != nil {
		t.Fatal(err)
	}
	r.Start(context.Background())
	_ = d.Close()
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		stopped := strings.Contains(strings.Join(msgs, "\n"), "job loop stopping")
		mu.Unlock()
		if stopped {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("job loop did not stop after the DB closed")
		}
		time.Sleep(5 * time.Millisecond)
	}
	// Silence after the stop: no further records of any kind.
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	base := len(msgs)
	mu.Unlock()
	time.Sleep(200 * time.Millisecond)
	mu.Lock()
	after := len(msgs)
	mu.Unlock()
	if after != base {
		t.Fatalf("job loop kept logging after stop: %d -> %d records", base, after)
	}
	// And no per-tick failure spam ever accumulated beyond the stop line.
	mu.Lock()
	defer mu.Unlock()
	failed := 0
	for _, m := range msgs {
		if strings.Contains(m, "job failed") {
			failed++
		}
	}
	if failed > 2 { // the close races at most one in-flight tick
		t.Fatalf("closed-DB 'job failed' spam: %d records — the stop line must bound it", failed)
	}
}

// ── the pins of fix-job-lease-lifetime ──
//
// Two product facts of one surface, the jobs registry's leases, each
// reproduced by construction and pinned by behaviour (the spec's design
// §7): a lease could be BORN EXPIRED because its writers stamped it from
// a clock read before the write's waits (P1, three legs); a removed job's
// release rode the cancelled loop's context, so the handover waited for
// the lease's expiry (P2, P3, P6); the release is run-scoped by the stamp
// its run wrote (P5). Every wait names its fact and its quiet time (law
// L3, internal/testutil/wait); a hold or a window that is the
// construction's own duration says so.

// jobRowNamed reads one jobs row by name through the read pool.
func jobRowNamed(t *testing.T, d *db.DB, name string) db.JobRow {
	t.Helper()
	rows, err := d.ListJobs(context.Background())
	if err != nil {
		t.Fatalf("list jobs: %v", err)
	}
	for _, r := range rows {
		if r.Name == name {
			return r
		}
	}
	return db.JobRow{}
}

// warmReadSide opens the read pool's first connection before a pin's
// construction, so the lease read after a writer's return measures the
// writer's residual alone, never a lazy pool open (design §7, N1).
func warmReadSide(t *testing.T, d *db.DB) {
	t.Helper()
	if _, err := d.ListJobs(context.Background()); err != nil {
		t.Fatalf("warm the read side: %v", err)
	}
}

// holdWritePool takes every connection the write pool has and holds them
// until the returned func runs: the next write through the pool waits.
func holdWritePool(t *testing.T, ctx context.Context, d *db.DB, conns int) (release func()) {
	t.Helper()
	held := make([]*sql.Conn, 0, conns)
	for i := 0; i < conns; i++ {
		c, err := d.Write.Conn(ctx)
		if err != nil {
			t.Fatalf("hold the write pool's connection %d: %v", i+1, err)
		}
		held = append(held, c)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			for _, c := range held {
				_ = c.Close()
			}
		})
	}
}

// assertLeaseLive reads the row after a writer's return and fails unless
// its stamp is the one the writer returned and is ahead of the real
// clock by at least half the TTL — the lease is live at the commit. A
// lease stamped from before its write's wait reads negative (born
// expired by the wait minus the TTL).
func assertLeaseLive(t *testing.T, pin, leg string, d *db.DB, name string, ttl time.Duration, wrote int64) {
	t.Helper()
	row := jobRowNamed(t, d, name)
	remaining := time.Until(time.UnixMilli(row.LeaseUntil))
	t.Logf("%s [%s]: the stamp read after the return has %v of its %v TTL left", pin, leg, remaining.Round(time.Millisecond), ttl)
	if row.LeaseUntil != wrote {
		t.Errorf("%s [%s]: the stamp on the row (%d) is not the one the writer returned (%d)", pin, leg, row.LeaseUntil, wrote)
	}
	if remaining < ttl/2 {
		t.Fatalf("%s RED [%s]: the lease is NOT live at the commit — %v left of a %v TTL, want at least %v: the stamp was taken before the write's wait, and the wait outlasted the TTL (a lease born expired)", pin, leg, remaining.Round(time.Millisecond), ttl, ttl/2)
	}
}

// claimWaitsForPoolPin is P1-a on one dialect (design §7): the write
// pool's every connection — SQLite's one (SetMaxOpenConns(1),
// openSQLite), Postgres's eight (startPG) — held by the test for longer
// than the TTL while a worker claims with the REAL clock, then released.
// The claim returns claimed, and the row's lease_until read after the
// return is ahead of the real clock by at least half the TTL: the lease
// is live at the commit. Under the product's former order (the clock
// sampled at the call, before the write paid the pool's lazy first
// connection — M1-a) the stamp is in the past by the wait minus the TTL.
func claimWaitsForPoolPin(t *testing.T, d *db.DB, conns int, leg string) {
	t.Helper()
	ctx := context.Background()
	const ttl, hold = 1200 * time.Millisecond, 3 * time.Second
	warmReadSide(t, d)
	release := holdWritePool(t, ctx, d, conns)
	defer release()
	type res struct {
		until    int64
		claimed  bool
		err      error
		returned time.Time
	}
	done := make(chan res, 1)
	waitBase := d.Write.Stats().WaitCount
	called := time.Now()
	go func() {
		until, ok, err := d.ClaimJob(ctx, "gc", "worker-a", ttl, time.Now)
		done <- res{until, ok, err, time.Now()}
	}()
	// The claim's write is waiting for the pool — the pool's own count of
	// waiting requests moves — so the hold starts at a fact, and the wait
	// the claim pays is the hold's whole length.
	// quiet box: the claim's goroutine reaches the pool in under 1 ms.
	wait.For(t, wait.Bound{What: "the claim's write waits for the pool's connection", Quiet: 5 * time.Millisecond, Multiple: 200}, func() bool {
		return d.Write.Stats().WaitCount > waitBase
	})
	time.Sleep(hold) // THE HOLD: the construction's own duration, longer than the TTL — never an oracle
	release()
	r := <-done
	if r.err != nil || !r.claimed {
		t.Fatalf("P1-a [%s]: the claim after a %v wait for the pool: claimed=%v err=%v", leg, hold, r.claimed, r.err)
	}
	t.Logf("P1-a [%s]: the claim returned %v after its call (the hold %v under a %v TTL)", leg, r.returned.Sub(called).Round(time.Millisecond), hold, ttl)
	assertLeaseLive(t, "P1-a", leg, d, "gc", ttl, r.until)
}

// TestClaimJobWaitsForPoolWritesLiveLease — P1-a, SQLite's leg: a claim
// that waits for the pool writes a live lease (the server-ops requirement
// "A job lease is measured from its write").
func TestClaimJobWaitsForPoolWritesLiveLease(t *testing.T) {
	d, _ := openOpsDB(t)
	claimWaitsForPoolPin(t, d, 1, "sqlite: the pool's only connection held")
}

// TestClaimJobWaitsForLockWritesLiveLease — P1-b, SQLite's leg: a claim
// that waits for the database's WRITE LOCK writes a live lease. A second
// handle over the same file (the replica shape: two serves, or `job run`
// on cron beside the server) holds the lock for longer than the TTL; the
// claimant's own write connection is warmed FIRST, so the wait is the
// transaction's (BEGIN IMMEDIATE's) for the lock, never a connection
// opening under it. This leg alone tells "the clock inside the
// transaction" from "the clock after the connection" (M1-b: a cure that
// takes the connection, reads the clock and executes without a
// transaction leaves the lock's wait after the reading — red here, green
// on the pool leg).
func TestClaimJobWaitsForLockWritesLiveLease(t *testing.T) {
	dir := t.TempDir()
	path := dbtemplate.Copy(t, dir, "ops.db")
	ctx := context.Background()
	one, err := db.Open(ctx, "sqlite://"+path) // the claimant
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = one.Close() })      // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	two, err := db.Open(ctx, "sqlite://"+path) // the second handle over the file
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = two.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	// The claimant's write connection warmed first: opened under no lock,
	// its pragmas paid — so the wait below is BEGIN IMMEDIATE's.
	if c, err := one.Write.Conn(ctx); err != nil {
		t.Fatal(err)
	} else if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	warmReadSide(t, one)
	const ttl, hold = 1200 * time.Millisecond, 3 * time.Second
	tx, err := two.Write.BeginTx(ctx, nil) // BEGIN IMMEDIATE on this DSN: the database's write lock, held
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	type res struct {
		until    int64
		claimed  bool
		err      error
		returned time.Time
	}
	done := make(chan res, 1)
	called := time.Now()
	go func() {
		until, ok, err := one.ClaimJob(ctx, "gc", "worker-a", ttl, time.Now)
		done <- res{until, ok, err, time.Now()}
	}()
	// The claimant's connection is taken and its BEGIN IMMEDIATE waits
	// for the lock: the pool's in-use count reads one — the hold starts at
	// that fact, and the wait the claim pays is the hold's whole length.
	// quiet box: under 1 ms.
	wait.For(t, wait.Bound{What: "the claim's transaction holds the claimant's connection, waiting for the lock", Quiet: 5 * time.Millisecond, Multiple: 200}, func() bool {
		return one.Write.Stats().InUse == 1
	})
	time.Sleep(hold) // THE HOLD: the construction's own duration, longer than the TTL — never an oracle
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	r := <-done
	if r.err != nil || !r.claimed {
		t.Fatalf("P1-b: the claim after a %v wait for the write lock: claimed=%v err=%v", hold, r.claimed, r.err)
	}
	t.Logf("P1-b [sqlite: the write lock held by the second handle]: the claim returned %v after its call (the hold %v under a %v TTL)", r.returned.Sub(called).Round(time.Millisecond), hold, ttl)
	assertLeaseLive(t, "P1-b", "sqlite: the write lock held by the second handle", one, "gc", ttl, r.until)
}

// renewWaitsForPoolPin is P1-c on one dialect (design §7): a holder
// renews (HeartbeatJob) while the write pool's every connection is held
// for longer than the TTL, then released. The renewed lease_until is live
// at the commit: a renewal write stalled past the TTL no longer stamps a
// lease already in the past on a LIVE holder (the first fact's other
// face: the holder dispossessed at the next tick by its own late
// renewal). Its mutant M1-c (the renewal's clock read before its
// transaction) leaves the stamp in the past.
func renewWaitsForPoolPin(t *testing.T, d *db.DB, conns int, leg string) {
	t.Helper()
	ctx := context.Background()
	const ttl, hold = 1200 * time.Millisecond, 3 * time.Second
	until, ok, err := d.ClaimJob(ctx, "gc", "worker-a", ttl, time.Now)
	if err != nil || !ok {
		t.Fatalf("P1-c [%s]: the claim before the renewal: claimed=%v err=%v", leg, ok, err)
	}
	warmReadSide(t, d)
	release := holdWritePool(t, ctx, d, conns)
	defer release()
	type res struct {
		until    int64
		ok       bool
		err      error
		returned time.Time
	}
	done := make(chan res, 1)
	waitBase := d.Write.Stats().WaitCount
	called := time.Now()
	go func() {
		u, ok, err := d.HeartbeatJob(ctx, "gc", "worker-a", ttl, time.Now)
		done <- res{u, ok, err, time.Now()}
	}()
	// The renewal's write is waiting for the pool: the pool's own count of
	// waiting requests moves. quiet box: under 1 ms.
	wait.For(t, wait.Bound{What: "the renewal's write waits for the pool's connection", Quiet: 5 * time.Millisecond, Multiple: 200}, func() bool {
		return d.Write.Stats().WaitCount > waitBase
	})
	time.Sleep(hold) // THE HOLD: the construction's own duration, longer than the TTL — never an oracle
	release()
	r := <-done
	if r.err != nil || !r.ok {
		t.Fatalf("P1-c [%s]: the renewal after a %v wait for the pool: ok=%v err=%v", leg, hold, r.ok, r.err)
	}
	t.Logf("P1-c [%s]: the renewal returned %v after its call (the hold %v under a %v TTL; the claim's stamp %d, the renewal's %d)", leg, r.returned.Sub(called).Round(time.Millisecond), hold, ttl, until, r.until)
	assertLeaseLive(t, "P1-c", leg, d, "gc", ttl, r.until)
}

// TestHeartbeatJobWaitsForPoolWritesLiveLease — P1-c, SQLite's leg: a
// renewal that waits past the TTL writes a live lease.
func TestHeartbeatJobWaitsForPoolWritesLiveLease(t *testing.T) {
	d, _ := openOpsDB(t)
	renewWaitsForPoolPin(t, d, 1, "sqlite: the pool's only connection held")
}

// ── the release outlives the loop's cancellation ──

// blockRun is a run that holds its lease like a long-running watcher:
// it counts its entry, waits for its context's end, counts its exit and
// returns at once.
func blockRun(entries, exits *atomic.Int64) func(context.Context) (map[string]any, error) {
	return func(ctx context.Context) (map[string]any, error) {
		entries.Add(1)
		<-ctx.Done()
		if exits != nil {
			exits.Add(1)
		}
		return nil, nil
	}
}

// TestRemoveJobReleasesLeaseUnderCancelledLoop — P2: the release lands
// although the loop's context is cancelled the moment the call returns.
// Two registries over one database (the standing test's shape); the
// holder's RemoveJob cancels its loop; the row's lease_until reads 0 —
// a state the expiry never writes (an expired lease keeps its past stamp
// until another worker claims) — and the second registry's run begins at
// its next tick. The cancelled loop context threaded through the release
// (M2-a, the product's former line) leaves the stamp in place and the
// handover waits for the expiry plus the margin: red; the release dropped
// altogether (M2-b) reds the same fact.
func TestRemoveJobReleasesLeaseUnderCancelledLoop(t *testing.T) {
	d, _ := openOpsDB(t)
	a := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: 400 * time.Millisecond})
	b := NewRegistry(d, RegistryOptions{InstanceID: "worker-b", LeaseTTL: 400 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var aRuns, bRuns, aExits atomic.Int64
	if err := a.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: blockRun(&aRuns, &aExits)}); err != nil {
		t.Fatal(err)
	}
	// The first claim's run is in flight: a holds.
	// quiet box: 44–48 ms under -race, one tick plus the claim.
	wait.For(t, wait.Bound{What: "the holder's run is in flight", Quiet: 60 * time.Millisecond, Multiple: 25}, func() bool {
		return aRuns.Load() == 1
	})
	// The challenger's loop is armed with its first tick a whole second
	// out and the removal follows at once, so the released state stands
	// for that second — a fact the wait reads below, never a window raced
	// by the challenger's next tick (at a 40 ms tick the zero stands for
	// anywhere between nothing and 40 ms).
	if err := b.EnsureJob(ctx, Job{Name: "watch", Interval: time.Second, Run: blockRun(&bRuns, nil)}); err != nil {
		t.Fatal(err)
	}
	stampBefore := jobRowNamed(t, d, "watch").LeaseUntil
	tRemove := time.Now()
	a.RemoveJob("watch")
	// THE FACT: the row's lease_until reads 0. The expiry never writes it.
	// quiet box: the release lands 2–4 ms after RemoveJob under -race (the
	// spec pass's 03-probeC: 3 ms); on this box beside another lane's
	// compile, 236 ms once in 200 (91-race-lease-test-x200.log) — the
	// multiple is 300 so a saturated box cannot be the thing that ends
	// the wait; the bound stays inside the challenger's one-second tick.
	wait.For(t, wait.Bound{What: "the release lands under the cancelled loop (lease_until reads 0)", Quiet: 3 * time.Millisecond, Multiple: 300}, func() bool {
		return jobRowNamed(t, d, "watch").LeaseUntil == 0
	})
	t.Logf("P2: the release landed %v after RemoveJob (the stamp before it: %d, %v of life left)", time.Since(tRemove).Round(time.Millisecond), stampBefore, time.Duration(stampBefore-tRemove.UnixMilli())*time.Millisecond)
	if n := aExits.Load(); n != 1 {
		t.Fatalf("P2: the run must return at once on the removal (exits=%d, want 1)", n)
	}
	// The second registry's run begins at its next tick — the takeover by
	// the release, no expiry waited for.
	// The record line's margin marker is EXPECTED around 1x here: the
	// wait's fact is the challenger's first tick, a second out by
	// construction, and the quiet time is that tick.
	wait.For(t, wait.Bound{What: "the second registry's run begins at its next tick", Quiet: time.Second, Multiple: 3}, func() bool {
		return bRuns.Load() == 1
	})
	if row := jobRowNamed(t, d, "watch"); row.Owner != "worker-b" {
		t.Fatalf("P2: the lease row must name the second registry after the takeover, got %+v", row)
	}
	t.Logf("P2: the handover (the second registry's entry) %v after RemoveJob — by the release, never by an expiry (the earliest lawful steal was %v out)", time.Since(tRemove).Round(time.Millisecond), time.UnixMilli(stampBefore).Add(100*time.Millisecond).Sub(tRemove))
}

// TestRemoveJobStillAbortsTheRun — P3: the removal still aborts the run
// through the loop's context (the run's context stays the loop's child).
// A TTL with a long beat (1 s); the removal is taken right after a
// renewal is OBSERVED on the row (heartbeat_at moved), so the heartbeat's
// next tick is a whole beat away even if the test's steps to the removal
// stall for half of one: the run's return within half a beat (500 ms) is
// the removal's own abort, never the heartbeat's failure at that tick. A
// cure that detaches the RUN's context with the release's (M2-c) lets the
// run linger until that tick — red here while P2 stays green.
func TestRemoveJobStillAbortsTheRun(t *testing.T) {
	d, _ := openOpsDB(t)
	const ttl = 3 * time.Second
	const beat = ttl / 3
	r := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: ttl})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var entered, exitAt atomic.Int64
	err := r.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: func(ctx context.Context) (map[string]any, error) {
		entered.Add(1)
		<-ctx.Done()
		exitAt.Store(time.Now().UnixNano())
		return nil, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	// The run is in flight and its first renewal is on the row.
	// quiet box: 43–47 ms under -race (one tick), then one beat.
	wait.For(t, wait.Bound{What: "the run is in flight", Quiet: 60 * time.Millisecond, Multiple: 25}, func() bool {
		return entered.Load() == 1
	})
	hb0 := jobRowNamed(t, d, "watch").HeartbeatAt
	wait.For(t, wait.Bound{What: "the first renewal is on the row (heartbeat_at moved)", Quiet: beat, Multiple: 10}, func() bool {
		return jobRowNamed(t, d, "watch").HeartbeatAt > hb0
	})
	tRemove := time.Now()
	r.RemoveJob("watch")
	// The run has returned within a bound shorter than a beat: the wait's
	// limit IS half a beat (500 ms), so a run that waits for the
	// heartbeat's next tick (M2-c — a whole beat after the observed
	// renewal, so more than half a beat after a removal that follows it
	// promptly, stall or no) never meets it.
	// quiet box: under 1 ms under -race; the multiple is the half-beat's
	// own, the pin's law.
	wait.For(t, wait.Bound{What: "the run returns after the removal (the abort is the removal's own)", Quiet: 2 * time.Millisecond, Multiple: 250}, func() bool {
		return exitAt.Load() != 0
	})
	took := time.Duration(exitAt.Load() - tRemove.UnixNano())
	if took > beat/2 {
		t.Fatalf("P3 RED: the run returned %v after the removal, past half a beat (%v): the abort waited for the heartbeat's tick, not the removal's cancel", took.Round(time.Millisecond), beat/2)
	}
	t.Logf("P3: the run returned %v after the removal (half a beat is %v)", took.Round(time.Millisecond), beat/2)
}

// disposedRunLateReleasePin is P5 on one dialect (design §5, D3): the
// SAME registry removes a job and re-ensures it while the removed run
// lingers inside a step blind to its context; the new loop's boot pass
// claims at once by the owner arm with a stamp of its own; the disposed
// run's release lands after it. The row keeps the new run's stamp — it
// never reads 0 — and the new run is still in flight past its next
// beats, its renewals advancing. The compare dropped from ReleaseJob (M5:
// the owner alone) zeroes the new run's lease, and the new run aborts at
// its next beat on a false `job lease lost — aborting run`.
func disposedRunLateReleasePin(t *testing.T, d *db.DB, leg string) {
	t.Helper()
	const ttl = 400 * time.Millisecond
	const beat = ttl / 3
	r := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: ttl})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	linger := make(chan struct{})
	var e1, x1, e2, x2 atomic.Int64
	run1 := func(context.Context) (map[string]any, error) {
		e1.Add(1)
		<-linger // the step blind to its context: the removal's cancel is not consulted here
		x1.Add(1)
		return nil, nil
	}
	run2 := func(ctx context.Context) (map[string]any, error) {
		e2.Add(1)
		<-ctx.Done()
		x2.Add(1)
		return nil, nil
	}
	if err := r.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: run1}); err != nil {
		t.Fatal(err)
	}
	// quiet box: 44–48 ms under -race.
	wait.For(t, wait.Bound{What: "the first run is in flight", Quiet: 60 * time.Millisecond, Multiple: 25}, func() bool {
		return e1.Load() == 1
	})
	stamp1 := jobRowNamed(t, d, "watch").LeaseUntil
	r.RemoveJob("watch") // the cancel is signalled; run 1 lingers inside its blind step
	if err := r.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, RunOnStart: true, Run: run2}); err != nil {
		t.Fatal(err)
	}
	// The new loop's boot pass reclaims at once by the owner arm.
	// quiet box: 1–4 ms under -race.
	wait.For(t, wait.Bound{What: "the same instance's new run begins (its boot pass reclaims by the owner arm)", Quiet: 10 * time.Millisecond, Multiple: 50}, func() bool {
		return e2.Load() == 1
	})
	// The new run's stamp of its own: its FIRST renewal observed on the
	// row, so the stamp the disposed run carries (its own last) cannot be
	// the one on the row — the same-millisecond residual (design §5) is
	// out of the pin by construction.
	// quiet box: one beat (133 ms) under -race.
	stamp2 := jobRowNamed(t, d, "watch").LeaseUntil
	hb2 := jobRowNamed(t, d, "watch").HeartbeatAt
	wait.For(t, wait.Bound{What: "the new run's first renewal is on the row (a stamp of its own)", Quiet: beat, Multiple: 15}, func() bool {
		return jobRowNamed(t, d, "watch").HeartbeatAt > hb2
	})
	t.Logf("P5 [%s]: run 1's last stamp %d; the same instance re-claimed with the stamp %d, its first renewal %d", leg, stamp1, stamp2, jobRowNamed(t, d, "watch").LeaseUntil)
	close(linger) // run 1's blind step ends: its RunOnce proceeds to its release
	// quiet box: 1–3 ms under -race.
	wait.For(t, wait.Bound{What: "the disposed run's step ends (its release follows)", Quiet: 5 * time.Millisecond, Multiple: 60}, func() bool {
		return x1.Load() == 1
	})
	// THE WINDOW: three beats after the disposed run's exit, the row is
	// read continuously — the defect's opportunity (under M5 the disposed
	// run's release zeroes the new lease at once and the new run aborts at
	// its next beat), never the oracle: the reads are the facts.
	deadline := time.Now().Add(3 * beat)
	var zero bool
	var first, last int64
	reads := 0
	for time.Now().Before(deadline) && x2.Load() == 0 {
		if row := jobRowNamed(t, d, "watch"); row.Name != "" {
			if row.LeaseUntil == 0 {
				zero = true
			}
			if reads == 0 {
				first = row.LeaseUntil
			}
			last = row.LeaseUntil
			reads++
		}
		time.Sleep(3 * time.Millisecond)
	}
	t.Logf("P5 [%s]: after the disposed run's late release: %d reads of the row over three beats, the stamp %d → %d, read 0: %v; run 2 exited: %v", leg, reads, first, last, zero, x2.Load() > 0)
	if zero {
		t.Fatalf("P5 RED [%s]: the disposed run's late release ZEROED the new run's lease (read 0 across %d reads) — the same instance's own reclaim, dispossessed by its own ghost", leg, reads)
	}
	if x2.Load() != 0 {
		t.Fatalf("P5 RED [%s]: the new run aborted (exited) after the disposed run's release — a false lease lost", leg)
	}
	if reads == 0 || last <= first {
		t.Fatalf("P5 [%s]: the new run's renewals must advance across the window (reads=%d, %d → %d)", leg, reads, first, last)
	}
}

// TestDisposedRunLateReleaseKeepsNewRunLease — P5, SQLite's leg.
func TestDisposedRunLateReleaseKeepsNewRunLease(t *testing.T) {
	d, _ := openOpsDB(t)
	disposedRunLateReleasePin(t, d, "sqlite")
}

// leaseLogger records every record with its level, time, message and
// attributes — the pins' observable for the zone's log lines.
type leaseLogger struct {
	mu      sync.Mutex
	records []leaseLogRec
}

type leaseLogRec struct {
	at    time.Time
	level slog.Level
	msg   string
	attrs map[string]any
}

func newLeaseLogger() *leaseLogger { return &leaseLogger{} }

func (l *leaseLogger) Enabled(context.Context, slog.Level) bool { return true }
func (l *leaseLogger) Handle(_ context.Context, r slog.Record) error {
	rec := leaseLogRec{at: r.Time, level: r.Level, msg: r.Message, attrs: map[string]any{}}
	r.Attrs(func(a slog.Attr) bool {
		rec.attrs[a.Key] = a.Value.Any()
		return true
	})
	l.mu.Lock()
	defer l.mu.Unlock()
	l.records = append(l.records, rec)
	return nil
}
func (l *leaseLogger) WithAttrs([]slog.Attr) slog.Handler { return l }
func (l *leaseLogger) WithGroup(string) slog.Handler      { return l }

// named returns every record of one level and message.
func (l *leaseLogger) named(level slog.Level, msg string) []leaseLogRec {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []leaseLogRec
	for _, r := range l.records {
		if r.level == level && r.msg == msg {
			out = append(out, r)
		}
	}
	return out
}

// releaseBoundMissPin is P6 on one dialect (design §5, D2): the release's
// bound shrunk through its package variable; the write lock — the
// database's on SQLite, the job's row on Postgres — held by another
// handle past it at the removal. The run returns at once; the release
// (detached, bounded) meets the held lock; ONE Warn is logged — `job
// lease release failed: the expiry covers the handover`, the job, the
// error — at the bound, and the row's stamp is unchanged while the lock
// stands: the expiry covers that handover. The Warn dropped (M6) leaves
// the miss silent. NO renewal may be in flight at the removal: an
// interrupted renewal retires the connection, and the release's write
// reopens one — into the opening pragma's own wait for the lock, which
// the bound cannot reach (§5). So the TTL's beat is long (5 s) and the
// removal follows the run's ENTRY at once: the heartbeat's first tick is
// a whole beat after the CLAIM, and an entry stalled by even half a beat
// (591 ms once in 200 under another lane's compile —
// superseded/93-race-jobs-family-x200.log, the red that taught this)
// still leaves seconds. Under a 500 ms beat the stall above brought the
// next tick to 113 ms after the observed renewal and the removal inside
// it: the reopen, and the Warn at the busy timeout instead of the bound.
//
// AFTER the lock goes, the two dialects differ, and only SQLite's fact is
// pinned: there the bound's statement never ran. On Postgres a write the
// bound cut stays pending in the server — pgx's default context handler
// (pgconn's DeadlineContextWatcherHandler, built by ParseConfig) sets the
// socket's deadline and returns without cancelling the statement — and
// may land when the lock is released (or die with the closed socket): the
// row's stamp is read and logged there, never asserted. Harmless either
// way under the run-scoped compare (a late release zeroes only the dead
// run's own stamp; a newer run's is not matched) — said here and in the
// handoff, a ruling of its own if the owner wants Postgres writes to
// cancel server-side.
func releaseBoundMissPin(t *testing.T, d *db.DB, leg string, lock func(ctx context.Context) (unlock func()), pendingMayLand bool) {
	t.Helper()
	const ttl = 15 * time.Second // beat 5 s: no heartbeat tick near the removal, entry stalled or not
	const bound = 200 * time.Millisecond
	old := jobReleaseTimeout
	jobReleaseTimeout = bound
	t.Cleanup(func() { jobReleaseTimeout = old })

	lg := newLeaseLogger()
	r := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: ttl, Log: slog.New(lg)})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var entered atomic.Int64
	if err := r.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: blockRun(&entered, nil)}); err != nil {
		t.Fatal(err)
	}
	// quiet box: 43–60 ms under -race; 591 ms once in 200 beside another
	// lane's compile.
	wait.For(t, wait.Bound{What: "the run is in flight (the removal right after the entry: the first heartbeat tick a whole beat after the claim)", Quiet: 60 * time.Millisecond, Multiple: 50}, func() bool {
		return entered.Load() == 1
	})
	unlock := lock(ctx)
	defer unlock()
	stampBefore := jobRowNamed(t, d, "watch").LeaseUntil
	tRemove := time.Now()
	r.RemoveJob("watch")
	// The Warn at the bound: the driver honours the deadline inside its
	// wait for the lock. The record line's margin marker is EXPECTED
	// around 1x: the wait's fact is the bound's own expiry; the multiple
	// leaves room for the loop's exit and the pool under load.
	wait.For(t, wait.Bound{What: "the release's miss is logged (one Warn at the bound)", Quiet: bound, Multiple: 25}, func() bool {
		return len(lg.named(slog.LevelWarn, "job lease release failed: the expiry covers the handover")) > 0
	})
	// The stamp while the lock still stands: unchanged — the release did
	// not land within its bound, and the expiry covers the handover.
	if row := jobRowNamed(t, d, "watch"); row.LeaseUntil != stampBefore {
		t.Fatalf("P6 [%s]: the row's stamp must be intact while the lock stands (the expiry covers the handover): %d, want %d", leg, row.LeaseUntil, stampBefore)
	}
	unlock()
	warns := lg.named(slog.LevelWarn, "job lease release failed: the expiry covers the handover")
	if len(warns) != 1 {
		t.Fatalf("P6 [%s]: exactly one release-failed Warn is owed, got %d (records: %+v)", leg, len(warns), lg.snapshot())
	}
	w := warns[0]
	took := w.at.Sub(tRemove)
	errAttr, _ := w.attrs["err"].(string)
	t.Logf("P6 [%s]: the Warn %v after RemoveJob (the bound %v): job=%v err=%q", leg, took.Round(time.Millisecond), bound, w.attrs["job"], errAttr)
	if w.attrs["job"] != "watch" || errAttr == "" {
		t.Errorf("P6 [%s]: the Warn must carry the job and the error: %+v", leg, w.attrs)
	}
	if took < bound-20*time.Millisecond || took > bound+2*time.Second {
		t.Errorf("P6 [%s]: the Warn must land AT the bound (%v): it landed %v after RemoveJob — before it, the write did not wait; far past it, the bound did not bound (the reopen corner's pragma wait runs to the busy timeout)", leg, bound, took.Round(time.Millisecond))
	}
	after := jobRowNamed(t, d, "watch").LeaseUntil
	switch {
	case !pendingMayLand:
		if after != stampBefore {
			t.Fatalf("P6 [%s]: the row's stamp must stay intact after the lock goes — the bound's statement never ran: %d, want %d", leg, after, stampBefore)
		}
	case after == stampBefore:
		t.Logf("P6 [%s]: after the lock goes the stamp is still %d — the pending statement died with the closed socket this time", leg, after)
	default:
		t.Logf("P6 [%s]: after the lock goes the stamp reads %d (the stamp before %d) — the bound's statement stayed pending server-side and landed with the lock's release; harmless under the run-scoped compare (the run's own stamp), said, not pinned", leg, after, stampBefore)
	}
}

func (l *leaseLogger) snapshot() []leaseLogRec {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]leaseLogRec(nil), l.records...)
}

// TestJobLeaseReleaseBoundMissIsLogged — P6, SQLite's leg: a second
// handle over the same file holds the database's write lock past the
// shrunk bound.
func TestJobLeaseReleaseBoundMissIsLogged(t *testing.T) {
	dir := t.TempDir()
	path := dbtemplate.Copy(t, dir, "ops.db")
	ctx := context.Background()
	one, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = one.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	two, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = two.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	releaseBoundMissPin(t, one, "sqlite: the write lock held by the second handle", func(ctx context.Context) (unlock func()) {
		tx, err := two.Write.BeginTx(ctx, nil) // BEGIN IMMEDIATE on this DSN: the database's write lock
		if err != nil {
			t.Fatal(err)
		}
		return func() { _ = tx.Rollback() }
	}, false)
}
