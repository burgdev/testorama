// lease_test.go — the finisher's lease law (openspec add-upload-lease):
// a refreshed lease counts as testrun activity (the timeout finisher
// holds off past every batch-derived window), and the heartbeat
// endpoint refreshes an OPEN lease while never opening one itself.
package live

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// seedLiveRun boots the project + one live run through the create lane
// (no batches — creation is the run's only activity besides the lease).
func seedLiveRun(t *testing.T, core *volumeCore, ref string) string {
	t.Helper()
	ctx := context.Background()
	if _, err := core.d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	v, created, aerr := core.svc.CreateTestRun(ctx, model.DefaultOrgID, "acme", ref, "", nil)
	if aerr != nil || !created {
		t.Fatalf("create %s: %v %v", ref, aerr, created)
	}
	return v.ID
}

// TestLeaseRefreshDelaysTimeoutFinish: a run whose ONLY activity is a
// periodically refreshed lease outlives many heartbeat-timeout windows
// (the MAX counts lease_refreshed_at), then lapses honestly once the
// refreshing stops — reason timeout, never a zombie.
func TestLeaseRefreshDelaysTimeoutFinish(t *testing.T) {
	core := newVolumeCore(t, 400*time.Millisecond)
	id := seedLiveRun(t, core, "lease-quiet#1")
	ctx := context.Background()

	refresh := func() {
		if _, err := core.d.Write.ExecContext(ctx,
			core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`),
			time.Now().UnixMilli(), id); err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	until := time.Now().Add(1200 * time.Millisecond) // ~3× the timeout window
	for time.Now().Before(until) {
		refresh()
		time.Sleep(120 * time.Millisecond)
	}
	if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id); lc != "live" {
		t.Fatalf("refreshed lease must delay the timeout finish, lifecycle = %s", lc)
	}

	// The uploader dies: no more refreshes — the existing timeout law
	// takes over inside the window.
	pollFor(t, 10*time.Second, func() (bool, string) {
		lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id)
		return lc == "finished", "lapsed lease not finished yet (lifecycle=" + lc + ")"
	})
	if reason := queryFirst(t, core.d, `SELECT finish_reason FROM testruns WHERE id = ?`, id); reason != "timeout" {
		t.Fatalf("finish_reason = %q, want timeout", reason)
	}
}

// TestHeartbeatRefreshesOpenLease: the heartbeat endpoint stamps an
// OPEN lease with the same now (an uploader heartbeating through a long
// quiet phase keeps its lease warm), and NEVER opens one — a lease-less
// run's heartbeat leaves the column NULL.
func TestHeartbeatRefreshesOpenLease(t *testing.T) {
	core := newVolumeCore(t, 10*time.Second) // no finisher race
	id := seedLiveRun(t, core, "lease-beat#1")
	ctx := context.Background()

	// Lease-less heartbeat: activity recorded, lease stays unopened.
	if _, err := core.mgr.Heartbeat(ctx, "acme", id); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	if v := queryFirst(t, core.d, `SELECT COALESCE(lease_refreshed_at, 'none') FROM testruns WHERE id = ?`, id); v != "none" {
		t.Fatalf("heartbeat must not open a lease, lease_refreshed_at = %s", v)
	}

	// Open the lease, then heartbeat: the stamp advances with the beat.
	old := time.Now().UnixMilli() - 5_000
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), old, id); err != nil {
		t.Fatal(err)
	}
	at, err := core.mgr.Heartbeat(ctx, "acme", id)
	if err != nil {
		t.Fatalf("heartbeat on leased run: %v", err)
	}
	stamp := queryFirst(t, core.d, `SELECT lease_refreshed_at FROM testruns WHERE id = ?`, id)
	if want := strconv.FormatInt(at, 10); stamp != want {
		t.Fatalf("lease stamp after heartbeat = %s, want %s", stamp, want)
	}
}
