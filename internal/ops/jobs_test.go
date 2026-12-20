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

// TestEnsureJobLeaseExclusive: the same job name ensured on two registries
// (one DB — a replica set) runs on exactly one — whoever wins the initial
// claim — and after the holder's job is removed (graceful release), the
// other takes over.
func TestEnsureJobLeaseExclusive(t *testing.T) {
	d, _ := openOpsDB(t)
	a := NewRegistry(d, RegistryOptions{InstanceID: "worker-a", LeaseTTL: 400 * time.Millisecond})
	b := NewRegistry(d, RegistryOptions{InstanceID: "worker-b", LeaseTTL: 400 * time.Millisecond})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var aRuns, bRuns atomic.Int64
	block := func(counter *atomic.Int64) func(context.Context) (map[string]any, error) {
		return func(ctx context.Context) (map[string]any, error) {
			counter.Add(1)
			<-ctx.Done() // hold the lease like a long-running watcher
			return nil, nil
		}
	}
	if err := a.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: block(&aRuns)}); err != nil {
		t.Fatal(err)
	}
	if err := b.EnsureJob(ctx, Job{Name: "watch", Interval: 40 * time.Millisecond, Run: block(&bRuns)}); err != nil {
		t.Fatal(err)
	}
	// Exactly one replica runs the job; the claim race has no favorite.
	waitFor(t, 2*time.Second, func() bool { return aRuns.Load()+bRuns.Load() == 1 })
	holder, challenger := "worker-a", "worker-b"
	holderReg, challengerRuns := a, &bRuns
	if bRuns.Load() == 1 {
		holder, challenger = "worker-b", "worker-a"
		holderReg, challengerRuns = b, &aRuns
	}
	time.Sleep(200 * time.Millisecond) // the loser keeps ticking against the held lease
	if aRuns.Load()+bRuns.Load() != 1 {
		t.Fatalf("lease not exclusive: a=%d b=%d", aRuns.Load(), bRuns.Load())
	}
	rows, err := d.ListJobs(context.Background())
	if err != nil || len(rows) != 1 || rows[0].Owner != holder {
		t.Fatalf("lease row must be held by %s, got %+v (err %v)", holder, rows, err)
	}

	holderReg.RemoveJob("watch") // graceful: aborts the run, releases the lease
	waitFor(t, 2*time.Second, func() bool { return challengerRuns.Load() == 1 })
	rows, err = d.ListJobs(context.Background())
	if err != nil || len(rows) != 1 || rows[0].Owner != challenger {
		t.Fatalf("lease row must move to %s after takeover, got %+v (err %v)", challenger, rows, err)
	}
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
