package live

// replay_hidden_test.go — the run-3 regression
// (sse-replay-hidden-run-frames): the Last-Event-ID resume path applies
// the SAME hidden-run filter as the live tail — frames of HIDDEN runs
// are never replayed to reconnecting subscribers, while unhidden frames
// (and run-less project frames) still are.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

func TestReplayHiddenRunFrames(t *testing.T) {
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
	sub := m.Subscribe([]string{"project.acme"}, "")

	must := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UnixMilli()
	must(`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`, now)
	must(`INSERT INTO testruns (id, project_id, hidden, created_at) VALUES ('run-secret', 'acme', 1, ?)`, now)
	must(`INSERT INTO testruns (id, project_id, hidden, created_at) VALUES ('run-live', 'acme', 0, ?)`, now)
	must(`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES ('e1', 'testrun.finished', 'acme', 'run-secret', 'system', '{"counts":{"failed":7}}', ?)`, now)
	must(`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES ('e2', 'testrun.finished', 'acme', 'run-live', 'system', '{"counts":{"failed":1}}', ?)`, now)
	must(`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES ('e3', 'defect.created', 'acme', '', 'system', '{"title":"d"}', ?)`, now)

	frames, err := m.Replay(ctx, sub, "")
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	var secret, live, runless bool
	for _, f := range frames {
		if f.TestRunID == "run-secret" {
			secret = true
		}
		if f.TestRunID == "run-live" {
			live = true
		}
		if f.TestRunID == "" && f.Event == "defect.created" {
			runless = true
		}
	}
	if secret {
		t.Fatal("HIDDEN run's frame replayed — the resume path must filter hidden runs like the live tail")
	}
	if !live {
		t.Fatal("unhidden run's frame missing from replay")
	}
	if !runless {
		t.Fatal("run-less project frame missing from replay")
	}

	// Mirror control: with the run unhidden the same resume returns it
	// (the filter is the hidden flag, not the run id).
	must(`UPDATE testruns SET hidden = 0 WHERE id = 'run-secret'`)
	frames, err = m.Replay(ctx, sub, "")
	if err != nil {
		t.Fatalf("replay after unhide: %v", err)
	}
	secret = false
	for _, f := range frames {
		if f.TestRunID == "run-secret" {
			secret = true
		}
	}
	if !secret {
		t.Fatal("unhidden run's frame still filtered after unhide")
	}
}
