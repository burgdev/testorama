package ops

import (
	"context"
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

	ok, err := d.ClaimJob(ctx, "gc", "worker-a", ttl, t0)
	if err != nil || !ok {
		t.Fatalf("first claim: %v %v", ok, err)
	}
	// A second worker cannot claim while the lease is live.
	ok, err = d.ClaimJob(ctx, "gc", "worker-b", ttl, t0.Add(ttl/2))
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("double claim must be rejected")
	}
	// After expiry the lease is stealable (crashed worker recovery).
	stolen, err := d.ClaimJob(ctx, "gc", "worker-b", ttl, t0.Add(2*ttl))
	if err != nil || !stolen {
		t.Fatalf("steal on expiry: %v %v", stolen, err)
	}
	// Heartbeat from the deposed owner fails; the new owner's succeeds.
	if hb, _ := d.HeartbeatJob(ctx, "gc", "worker-a", ttl, t0.Add(2*ttl)); hb {
		t.Fatal("deposed owner must not renew")
	}
	if hb, err := d.HeartbeatJob(ctx, "gc", "worker-b", ttl, t0.Add(3*ttl)); err != nil || !hb {
		t.Fatalf("owner renew: %v %v", hb, err)
	}
	// Release + immediate re-claim by anyone.
	if err := d.ReleaseJob(ctx, "gc", "worker-b"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := d.ClaimJob(ctx, "gc", "worker-a", ttl, t0.Add(4*ttl)); !ok {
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
	if ok, _ := d.ClaimJob(ctx, "noop", "other", time.Second, time.Now()); !ok {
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
	if ok, err := d.ClaimJob(ctx, "gc", "dead", 80*time.Millisecond, now); !ok || err != nil {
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
	if ok, serr := d.ClaimJob(ctx, "hang", "thief", time.Minute, time.Now().Add(time.Hour)); !ok || serr != nil {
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
	if ok, err := d.ClaimJob(ctx, "gc", "a", time.Hour, t0); !ok || err != nil {
		t.Fatalf("seed claim: %v %v", ok, err)
	}
	// Expired but inside the margin: no steal.
	if ok, _ := d.ClaimJob(ctx, "gc", "b", time.Hour, t0.Add(time.Hour+10*time.Second)); ok {
		t.Fatal("steal within the drift margin must be rejected")
	}
	// Past the margin: steal.
	if ok, err := d.ClaimJob(ctx, "gc", "b", time.Hour, t0.Add(time.Hour+db.JobStealMargin)); err != nil || !ok {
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

// ── the lease's law, read from a ledger (fix-test-mechanics-batch-11, item 2) ──
//
// What a steal preserves is the LEASE's law — no run BEGINS while another's
// lease is live (unexpired past the steal margin: the claim's own
// predicate), and the dispossessed run aborts at its next heartbeat — never
// "two run functions never in flight at once": the abort lags one beat, so
// the challenger's run is already in flight when the dispossessed one still
// is. An assertion that the FIRST holder always wins (the standing
// `aRuns+bRuns == 1` after a 200 ms window) reds on every lawful steal —
// CI's recorded red: both counters at one after the holder's lease-lost
// warning, a stalled heartbeat letting the lease lapse past its margin.
// Nine hundred fifty race iterations never reproduced the stall, and a
// stall is not the tool: the steal is FORCED here instead, by construction,
// through the RegistryOptions.Now seam.

// The arithmetic under test, all at the standing TTL.
const (
	exclTTL    = 400 * time.Millisecond
	exclBeat   = exclTTL / 3            // 133 ms: the heartbeat's cadence (the registry's beat)
	exclTick   = 40 * time.Millisecond  // the job's interval: the challenger's ticks against the held lease
	exclWindow = 200 * time.Millisecond // five challenger ticks: the defect's opportunity, never the oracle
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
	worker       string
	enteredReal  time.Time // one timeline, for interval intersection
	enteredClock time.Time // its registry's clock at entry — the clock its claim used
	exitedReal   time.Time // zero while in flight; stamped under the ledger's lock
	leaseUntil   int64     // the jobs row's lease_until (unix ms) as the run's OWN entry read it
	ownerAtEntry string    // the row's owner as the run's own entry read it
	rowErr       error     // the entry's read of the row failed — a harness fault: the law reads nothing it cannot
}

// exclLedger records every run's entry and exit under one lock (the spec
// pass's first probe stamped the exit bare and the detector reported the
// overlap check's read — design §2.4).
type exclLedger struct {
	mu      sync.Mutex
	entries []*exclEntry
}

// block is the registries' run function: the entry is recorded — the real
// time, the registry's clock, the row read on the read pool as the run's
// own entry saw it — then the run holds its lease like a long watcher until
// its context ends, and the exit is stamped under the lock.
func (l *exclLedger) block(worker string, d *db.DB, clock func() time.Time) func(context.Context) (map[string]any, error) {
	return func(ctx context.Context) (map[string]any, error) {
		e := &exclEntry{worker: worker, enteredReal: time.Now(), enteredClock: clock()}
		rows, err := d.ListJobs(context.Background())
		switch {
		case err != nil:
			e.rowErr = err
		case len(rows) != 1:
			e.rowErr = fmt.Errorf("%d jobs rows, want 1", len(rows))
		default:
			e.leaseUntil, e.ownerAtEntry = rows[0].LeaseUntil, rows[0].Owner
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
// through now), unless the earlier run was already dispossessed at its own
// entry (the row named another owner: recorded, unchecked — its own claim
// time is gone), the later run's entry, by ITS registry's clock, is at or
// past the earlier run's lease_until — as the earlier run's entry read it
// — plus the margin. This is the claim's own predicate restated
// (lease_until ≤ claimNow − margin, and later.enteredClock ≥ claimNow, and
// renewals only move lease_until FORWARD), so every lawful steal satisfies
// it with no slack for the claim-to-entry delay an entry-anchored law
// would need on a stalled box; under the forced drift the later run's clock
// is AHEAD and the law reads the larger lapse, as the product does.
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
				lawful = append(lawful, fmt.Sprintf("an overlap with a run dispossessed at its entry (%s: the row already named %s)", a.worker, a.ownerAtEntry))
				continue
			}
			lapse := b.enteredClock.Sub(time.UnixMilli(a.leaseUntil)).Round(time.Millisecond)
			if lapse < exclMargin() {
				unlawful = append(unlawful, fmt.Sprintf("UNLAWFUL overlap: %s entered %v past %s's lease_until, before the %v margin", b.worker, lapse, a.worker, exclMargin()))
			} else {
				lawful = append(lawful, fmt.Sprintf("lawful steal: %s entered %v past %s's lease_until (>= the %v margin)", b.worker, lapse, a.worker, exclMargin()))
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

// readWindow is PHASE 1's whole assertion — the ledger's laws and a count
// CONSISTENT with them (the code review's D1, fix-test-mechanics-batch-11's
// fix round): L1 first, so a lease handed to both reds HERE on every run,
// deterministically (the later run's entry BEFORE the earlier's
// lease_until — M2-a); then the count agrees with the lawful steals read —
// entered == 1 + steals and exited == steals — with exactly one run in
// flight and the row naming it. A lawful steal read inside the window is
// the load event CI recorded (a heartbeat let lapse past its margin: the
// lease's own law, kept) — LOGGED as such, never the oracle; every
// dispossessed run's exit is waited for (L2) before the count is read, so
// the window's wall-clock length under load decides nothing. The run in
// flight is phase 2's holder; the first cut's standing count (entered == 1,
// whatever the laws read) was itself a pace-dependent oracle that CI's
// stall reds.
func (l *exclLedger) readWindow(t *testing.T, d *db.DB) (holder string, steals int, lawful []string) {
	t.Helper()
	steals, lawful = l.checkL1(t, "the window's end")
	if steals > 0 {
		t.Logf("phase 1: a LAWFUL steal inside the window — the load event CI recorded (a heartbeat let lapse past its margin; the window is the defect's opportunity, never the oracle): %v", lawful)
		// L2 — every dispossessed run exits: the abort fires at its next heartbeat.
		// quiet box: 104–114 ms under -race, one beat (fixround/30-lawful-steal-in-window-x5.log)
		wait.For(t, wait.Bound{What: "the dispossessed run exits inside the window (the abort at its next heartbeat)", Quiet: exclBeat, Multiple: 15}, func() bool {
			live, exited, _ := l.counts()
			return live == 1 && exited == steals
		})
	}
	live, exited, entered := l.counts()
	if entered != 1+steals || exited != steals || live != 1 {
		t.Fatalf("lease not exclusive (phase 1): the count must agree with the lawful steals read — entered=%d (want 1 + %d steals), exited=%d (want %d), live=%d (want 1); the overlaps read: %v", entered, steals, exited, steals, live, lawful)
	}
	holder = l.inFlightWorker()
	row := leaseRow(t, d)
	if row.Owner != holder {
		t.Fatalf("phase 1: the lease row must name the one run in flight (%s), got %+v", holder, row)
	}
	if steals == 0 {
		t.Logf("phase 1: one run in flight (%s holds; the challenger's five ticks skipped against the live lease); the row names %s", holder, row.Owner)
		return holder, 0, lawful
	}
	t.Logf("phase 1: %d runs entered, %d exited after %d lawful steal(s) inside the window; one run in flight (%s holds); the row names %s", entered, exited, steals, holder, row.Owner)
	return holder, steals, lawful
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

// TestEnsureJobLeaseExclusive: the same job name ensured on two registries
// (one DB — a replica set) keeps the LEASE's law, in two phases, and after
// the current holder's job is removed the other takes over by the lease's
// expiry. Every run enters a ledger (worker, real time, its registry's
// clock, the row as its own entry read it) and exits under its lock; the
// assertion is the ledger's three laws: L1 no unlawful overlap, L2 every
// dispossessed run ends, L3 exactly one run in flight with the row naming it.
//
// PHASE 1 is the plain contention with BOTH clocks real — each registry's
// RegistryOptions.Now a closure over a variable the test owns, zero here —
// so the standing law stays in the tree: after the window (the defect's
// opportunity, never the oracle) exactly one run is in flight and the row
// names it; a lease handed to both (the claim's guard dropped) reds L1 HERE,
// on every run, with no rig. PHASE 2 switches the CHALLENGER's clock past
// TTL + margin + ε — the drift the margin bounds, exceeded on purpose — so
// its next tick finds the holder's lease lapsed and steals, lawfully: the
// ledger shows ONE overlap, lawful by L1; the dispossessed run exits at
// its next heartbeat (L2); the row names the challenger (L3). The test is
// thereby GREEN under the very steal that reds the standing assertion on
// CI — the cure's proof, by construction, with no stall and no rig.
//
// THE HANDOVER is by the lease's EXPIRY, and the body says so: the drift
// returns to zero first (one clock from here: the challenger's next
// heartbeat renews on the real clock — waited for), then RemoveJob on the
// CURRENT holder cancels its loop's context, and the ReleaseJob write
// RunOnce then makes rides that cancelled context and fails (RemoveJob's
// own doc allows either outcome) — so the lease the holder last renewed
// EXPIRES TTL + margin later by the taker's clock, whose next tick claims.
func TestEnsureJobLeaseExclusive(t *testing.T) {
	d, _ := openOpsDB(t)
	// THE WARM-UP WRITE. The write pool opens its connection lazily, so the
	// first statement through it pays the connection's pragmas (WAL among
	// them), the WAL files and the table's first page — 1.3 s under -race
	// on a loaded box (this lane's 51-item2-cell-x20.log, 1 of 20: the
	// first claim landed 1.3 s after ClaimJob had sampled its now). A
	// lease stamped that long before its own write lands is BORN EXPIRED
	// under the 400 ms TTL, and the challenger lawfully steals it inside
	// the window whatever the guard holds — the guard's law and a dropped
	// guard read alike there. One claim through the product's own path,
	// deleted before the registries start, pays that cost outside the
	// test's clock: phase 1's first lease is live when the challenger
	// ticks, on every run.
	if ok, err := d.ClaimJob(context.Background(), "warm-up", "warm-up", exclTTL, time.Now()); err != nil || !ok {
		t.Fatalf("the warm-up claim: ok=%v err=%v", ok, err)
	}
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`DELETE FROM jobs WHERE name = ?`), "warm-up"); err != nil {
		t.Fatalf("the warm-up row's removal: %v", err)
	}

	var driftA, driftB atomic.Int64 // phase 1: both zero — both clocks real
	clockA := func() time.Time { return time.Now().Add(time.Duration(driftA.Load())) }
	clockB := func() time.Time { return time.Now().Add(time.Duration(driftB.Load())) }
	a := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: exclTTL, Now: clockA})
	b := NewRegistry(d, RegistryOptions{InstanceID: "worker-b", LeaseTTL: exclTTL, Now: clockB})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var l exclLedger
	if err := a.EnsureJob(ctx, Job{Name: "watch", Interval: exclTick, Run: l.block("worker-a", d, clockA)}); err != nil {
		t.Fatal(err)
	}
	if err := b.EnsureJob(ctx, Job{Name: "watch", Interval: exclTick, Run: l.block("worker-b", d, clockB)}); err != nil {
		t.Fatal(err)
	}

	// PHASE 1 — the plain contention, both clocks real.
	// The first claim lands inside one tick plus the claim's warm write and
	// the entry's row read.
	// quiet box: 94–123 ms under -race (56-item2-two-phase-warm-x5.log,
	// 2026-12-20; 154–174 ms before the warm-up write, the cold first
	// write included — the spec pass's fix round read 155–307 ms)
	wait.For(t, wait.Bound{What: "the first claim lands (one of the two registries runs the job)", Quiet: 125 * time.Millisecond, Multiple: 10}, func() bool {
		_, _, entered := l.counts()
		return entered >= 1
	})
	time.Sleep(exclWindow)                       // the window: the defect's opportunity — five of the challenger's ticks against the held lease
	holder, steals, lawful := l.readWindow(t, d) // the ledger's laws, and a count that agrees with them: a lawful steal inside the window is logged, never the oracle

	// PHASE 2 — the steal, through the injected clock: the challenger is the
	// registry whose run is not in flight (phase 1's holder, whatever the
	// window saw); its clock goes past TTL + margin.
	challenger, challengerReg, challengerDrift := "worker-b", b, &driftB
	if holder == "worker-b" {
		challenger, challengerReg, challengerDrift = "worker-a", a, &driftA
	}
	challengerDrift.Store(int64(exclTTL + exclMargin() + exclDrift))
	// Its next tick finds the holder's lease lapsed and steals.
	// quiet box: 31–43 ms under -race, one tick (20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the challenger's entry (the steal, by its clock)", Quiet: 50 * time.Millisecond, Multiple: 20}, func() bool {
		return l.enteredBy(challenger) >= 1
	})
	forced, lawfulForced := l.checkL1(t, "after the steal")
	if forced != steals+1 {
		t.Fatalf("phase 2: the forced steal must be the one overlap more than the window read — steals=%d, want %d; the overlaps read: %v", forced, steals+1, lawfulForced)
	}
	lawful = lawfulForced
	// L2 — the dispossessed run ends: the abort fires at its next heartbeat.
	// quiet box: 104–113 ms under -race, one beat (20-item2-two-phase-cure-x5.log)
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
	// on, the challenger's lease stands 600 ms ahead and the expiry reads
	// 1.04–1.06 s in the real clock: the spec pass's log 24-).
	challengerDrift.Store(0)
	// The challenger's first renewal on the real clock: its next heartbeat tick.
	// quiet box: 22–33 ms under -race (20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the challenger's first renewal on the real clock (the drift off)", Quiet: exclBeat, Multiple: 15}, func() bool {
		rows, err := d.ListJobs(context.Background())
		return err == nil && len(rows) == 1 && rows[0].Owner == challenger && time.Until(time.UnixMilli(rows[0].LeaseUntil)) < exclTTL
	})
	challengerReg.RemoveJob("watch") // cancels the holder's loop context: the run returns, the release write fails on it, the lease EXPIRES
	t0 := time.Now()
	// The former holder's entry after the handover: the lease expires TTL +
	// margin past the holder's last renewal, and the taker's next tick
	// claims. The record line's margin<10x marker is EXPECTED here (≈4x):
	// the wait's fact IS the expiry — the quiet time is the mechanism's own
	// duration, plus one tick of the taker's alignment.
	// quiet box: 512–526 ms under -race (20-item2-two-phase-cure-x5.log)
	wait.For(t, wait.Bound{What: "the former holder's entry after the handover (the lease's expiry: TTL + margin past the holder's last renewal)", Quiet: exclTTL + exclMargin(), Multiple: 4}, func() bool {
		return l.enteredBy(holder) >= 2
	})
	handover := time.Since(t0)
	if row := leaseRow(t, d); row.Owner != holder {
		t.Fatalf("the lease row must move to %s after the takeover, got %+v", holder, row)
	}
	if w := l.inFlightWorker(); w != holder {
		t.Fatalf("after the takeover the one run in flight must be %s, got %q", holder, w)
	}
	_, _, entered = l.counts()
	t.Logf("the two-phase body green: %d runs entered in all (%d lawful steal(s) inside the window, then the forced one); %v; the handover %v after RemoveJob (by the lease's expiry)", entered, steals, lawful, handover.Round(time.Millisecond))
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
