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
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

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
		json.RawMessage(`{"type":"testorama-agent","name":"testorama-agent","buildName":"ci-tests","buildOrder":9,"buildUrl":"https://ci.test/runs/9"}`))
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
