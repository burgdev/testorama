package live

// finisher_test.go — the executor/properties-at-creation law, timeout
// finish path (path 3 of 3): a live run whose executor context + file
// props attached at creation / batch arrival is auto-finished by the
// heartbeat-timeout finisher with BOTH lanes intact. The finisher never
// touches property rows — preservation is the contract; this pin keeps
// it honest against any future finish-path rewrite.

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// TestFinisherHeartbeatDelaysTimeout: the write/read pairing behind
// B3R2-01 on the default dialect — a heartbeat written by the REAL
// writer carries the num_value projection (bb1a78c) and the finisher's
// stale predicate reads that projection: a run stale by CREATION
// stays live while its heartbeat is fresh, lapses to a timeout finish
// once the heartbeat goes old, a file-sourced junk _heartbeat_at
// (NULL projection — what the ingest seam stores for junk text). Junk
// neither errors nor delays on the same pass, and a file-sourced
// FAR-FUTURE numeric _heartbeat_at (grammar-valid, projected — B3R3-01)
// can no longer pin its run live forever: the heartbeat term reads
// heartbeat-SOURCED rows only (the writer's own marker).
func TestFinisherHeartbeatDelaysTimeout(t *testing.T) {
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
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	insRun := func(id string, created int64) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, 'acme', ?, ?)`),
			id, id+"#1", created); err != nil {
			t.Fatal(err)
		}
	}
	insRun("run-delayed", now-3600_000) // stale by creation alone
	insRun("run-junk", now-3600_000)    // junk heartbeat must not delay
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
		 VALUES (?, ?, 'not-a-timestamp', 'file', ?)`),
		"run-junk", HeartbeatPropKey, model.PropNumProjection("not-a-timestamp")); err != nil {
		t.Fatal(err)
	}
	// A results file can also carry a grammar-valid FAR-FUTURE numeric
	// _heartbeat_at (B3R3-01): projected, finite, and 4000 days out. It
	// must not win the heartbeat MAX — the file lane sits BESIDE the
	// heartbeat row (PK: testrun_id, key, source), so the finisher
	// weighs heartbeat-SOURCED rows only.
	insRun("run-far-future", now-3600_000)
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
		 VALUES (?, ?, '9999999999999', 'file', ?)`),
		"run-far-future", HeartbeatPropKey, model.PropNumProjection("9999999999999")); err != nil {
		t.Fatal(err)
	}

	m := New(d, Options{HeartbeatTimeout: 15 * time.Minute})
	// A FRESH heartbeat through the real writer: the delayed run stays
	// live; the junk run finishes in the same pass.
	if _, err := m.Heartbeat(ctx, "acme", "run-delayed"); err != nil {
		t.Fatalf("heartbeat (real writer): %v", err)
	}
	if err := m.finishTimedOut(ctx); err != nil {
		t.Fatalf("finisher pass: %v", err)
	}
	if got := queryFirst(t, d, `SELECT lifecycle FROM testruns WHERE id = ?`, "run-delayed"); got != "live" {
		t.Fatalf("run-delayed lifecycle after fresh heartbeat = %q, want live (a written heartbeat must delay the finisher)", got)
	}
	if got := queryFirst(t, d, `SELECT lifecycle FROM testruns WHERE id = ?`, "run-junk"); got != "finished" {
		t.Fatalf("run-junk lifecycle = %q, want finished (junk heartbeat text never delays)", got)
	}
	if got := queryFirst(t, d, `SELECT lifecycle FROM testruns WHERE id = ?`, "run-far-future"); got != "finished" {
		t.Fatalf("run-far-future lifecycle = %q, want finished (a file-sourced far-future _heartbeat_at must not pin the run live — B3R3-01)", got)
	}

	// The heartbeat lapses (value + projection backdated together —
	// what an old heartbeat row looks like): the delayed run now
	// finishes with reason=timeout.
	old := strconv.FormatInt(now-1800_000, 10)
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE testrun_properties SET value = ?, num_value = ? WHERE testrun_id = ? AND key = ?`),
		old, model.PropNumProjection(old), "run-delayed", HeartbeatPropKey); err != nil {
		t.Fatal(err)
	}
	if err := m.finishTimedOut(ctx); err != nil {
		t.Fatalf("finisher pass after lapse: %v", err)
	}
	if got := queryFirst(t, d, `SELECT lifecycle FROM testruns WHERE id = ?`, "run-delayed"); got != "finished" {
		t.Fatalf("run-delayed lifecycle after lapsed heartbeat = %q, want finished", got)
	}
	if got := queryFirst(t, d, `SELECT finish_reason FROM testruns WHERE id = ?`, "run-delayed"); got != "timeout" {
		t.Fatalf("run-delayed finish_reason = %q, want timeout", got)
	}
}

// TestTimeoutFinisherPreservesExecutorAndProps: create a run with the
// wrapper executor context (the create-body lane), land one live batch
// carrying environment.properties, let the run go stale — the sweep
// finishes it (reason=timeout) and the run keeps executor + file props.
func TestTimeoutFinisherPreservesExecutorAndProps(t *testing.T) {
	core := newVolumeCore(t, 400*time.Millisecond)
	ctx := context.Background()
	// The core's ingest service runs with auto-create OFF (the volume
	// mapping owns that decision); seed the project row directly so the
	// CREATE lane — not a batch — brings the run up.
	if _, err := core.d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
		time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}

	v, created, aerr := core.svc.CreateTestRun(ctx, model.DefaultOrgID, "acme", "nightly#9", "",
		json.RawMessage(`{"type":"testorama-agent","name":"testorama-agent","buildName":"ci-tests","buildOrder":9,"buildUrl":"https://ci.test/runs/9"}`), "", "")
	if aerr != nil {
		t.Fatalf("create: %d %s", aerr.Status, aerr.Message)
	}
	if !created {
		t.Fatal("expected a fresh create")
	}
	if _, aerr := core.svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "acme", TestRunID: v.ID, Live: true,
		Files: []ingest.FileInput{{
			Name: "environment.properties", Content: []byte("ci.exit_code=0\nhost=runner-9\n"),
		}},
	}); aerr != nil {
		t.Fatalf("live batch: %d %s", aerr.Status, aerr.Message)
	}

	// Stale run → the finisher's guarded claim lands reason=timeout.
	pollFor(t, 10*time.Second, func() (bool, string) {
		lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, v.ID)
		return lc == "finished", "testrun not auto-finished yet (lifecycle=" + lc + ")"
	})
	if reason := queryFirst(t, core.d, `SELECT finish_reason FROM testruns WHERE id = ?`, v.ID); reason != "timeout" {
		t.Fatalf("finish_reason = %q, want timeout", reason)
	}

	// Both property lanes survive the timeout finish untouched.
	prop := func(key, source string) string {
		return queryFirst(t, core.d,
			`SELECT COALESCE((SELECT value FROM testrun_properties WHERE testrun_id = ? AND key = ? AND source = ?), '')`,
			v.ID, key, source)
	}
	for key, want := range map[string]string{
		"executor.name": "testorama-agent",
		"build.name":    "ci-tests",
		"build.order":   "9",
		"build.url":     "https://ci.test/runs/9",
	} {
		if got := prop(key, "executor"); got != want {
			t.Errorf("%s (executor lane) after timeout finish = %q, want %q", key, got, want)
		}
	}
	for key, want := range map[string]string{
		"ci.exit_code": "0",
		"host":         "runner-9",
	} {
		if got := prop(key, "file"); got != want {
			t.Errorf("%s (file lane) after timeout finish = %q, want %q", key, got, want)
		}
	}
}
