package live

// coalesce_test.go — B5-06's frame coalescing (fix-b5-tier3): the SSE
// plane (live tail AND Last-Event-ID replay) carries exactly ONE summary
// frame per committed batch (`batch.ingested`) and never the per-result
// `result.ingested` flood — a 50k batch must not overflow a healthy
// subscriber's 1,024-frame buffer, whatever N. The outbox itself keeps
// per-result rows (the triage consumer, notify router and tracker plane
// tail event_outbox directly); only the wire coalesces.
import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// TestTailAndReplayCoalesceResultFrames: a committed batch's N
// result.ingested rows plus its batch.ingested summary reach a
// subscriber as exactly ONE frame on the live tail, and the same window
// replays coalesced for a resuming client — ids still advancing past
// every skipped row.
func TestTailAndReplayCoalesceResultFrames(t *testing.T) {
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
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO orgs (id, slug, created_at) VALUES ('org_x', 'org-x', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, 'acme', ?, ?)`),
		"r1", "r1#1", time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}

	// The burst: testrun.started, 500 result.ingested rows, one
	// batch.ingested summary — ids strictly increasing (the outbox
	// contract), like commitBatch's sequencer emits.
	insRow := func(id, typ string) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
			 VALUES (?, 'org_x', ?, 'acme', 'r1', 'system', '{}', ?)`),
			id, typ, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	const n = 500
	ids := make([]string, 0, n+2)
	for i := 0; i < n+2; i++ {
		ids = append(ids, "evt_c"+
			// zero-pad so lexical order == insertion order
			func(i int) string {
				s := "0000000"
				num := []byte(s)
				str := []byte(itoa(i))
				copy(num[len(num)-len(str):], str)
				return string(num)
			}(i))
	}
	insRow(ids[0], "testrun.started")
	for i := 1; i <= n; i++ {
		insRow(ids[i], "result.ingested")
	}
	insRow(ids[n+1], "batch.ingested")

	m := New(d, Options{PollInterval: time.Hour}) // polls driven by hand
	sub := m.Subscribe([]string{"project.acme"}, "")
	defer m.Unsubscribe(sub)

	// LIVE TAIL: one poll over the burst.
	if err := m.pollOnce(ctx); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
	var batchFrames, resultFrames, total int
	deadline := time.After(2 * time.Second)
loop:
	for {
		select {
		case f := <-sub.Frames():
			total++
			switch f.Event {
			case "batch.ingested":
				batchFrames++
				if f.ID != ids[n+1] {
					t.Fatalf("coalesced frame id = %q, want the summary row's id %q", f.ID, ids[n+1])
				}
			case "result.ingested":
				resultFrames++
			}
		case <-deadline:
			break loop
		}
	}
	if resultFrames != 0 {
		t.Fatalf("live tail broadcast %d result.ingested frames — the wire must coalesce to batch summaries", resultFrames)
	}
	if batchFrames != 1 {
		t.Fatalf("live tail broadcast %d batch.ingested frames, want exactly 1 (total frames seen: %d)", batchFrames, total)
	}

	// REPLAY: a client resuming from BEFORE the burst gets the same
	// coalescing — never the per-result flood — with ids past every
	// skipped row.
	m2 := New(d, Options{})
	sub2 := m2.Subscribe([]string{"project.acme"}, "")
	frames, err := m2.Replay(ctx, sub2, ids[0])
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	var rBatch, rResult int
	for _, f := range frames {
		switch f.Event {
		case "batch.ingested":
			rBatch++
		case "result.ingested":
			rResult++
		}
	}
	if rResult != 0 {
		t.Fatalf("replay carried %d result.ingested frames — replay must coalesce like the tail", rResult)
	}
	if rBatch != 1 {
		t.Fatalf("replay carried %d batch.ingested frames, want 1", rBatch)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
