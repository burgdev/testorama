package live

// resume_window_test.go — the resume window check's three arms
// (openspec fix-live-stream-resume-reset, part (a)): a Last-Event-ID the
// outbox cannot resume is reset with the side named — below the oldest
// retained event, above the newest retained event, or nothing retained —
// while an id inside the window (the newest included) resumes normally.
// The above-newest arm is the fix: the server never issued such an id;
// only a removed row (the outbox repair) or a restored database puts a
// client there, and before the fix every live frame was dropped behind
// it (the server IT's S1 pins the wire; this pins the check itself).

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func TestCheckResumeWindowArms(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	m := New(d, Options{})
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	insert := func(id string) {
		must(`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
			VALUES (?, 'defect.created', 'acme', '', 'system', '{}', 1)`, id)
	}
	check := func(label, id string, wantReset bool, wantReason string) {
		t.Helper()
		reset, reason, err := m.CheckResumeWindow(ctx, id)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		if reset != wantReset || (reset && reason != wantReason) {
			t.Fatalf("%s: id %q got reset=%v reason=%q, want reset=%v reason=%q", label, id, reset, reason, wantReset, wantReason)
		}
	}

	// nothing retained: any client id resets (the outbox is empty)
	check("nothing retained", "e1", true, ResetNothingRetained)

	for _, id := range []string{"e1", "e2", "e3"} {
		insert(id)
	}
	check("no Last-Event-ID", "", false, "")
	check("below the oldest retained", "e0", true, ResetBelowOldest)
	check("inside the window", "e2", false, "")
	check("equal to the newest resumes normally", "e3", false, "")
	check("above the newest retained", "e4", true, ResetAboveNewest)
	check("far above, a random-id row's shape", "ffffffffffff00000000000000000003", true, ResetAboveNewest)
}
