package ingest

// executor_props_test.go — the executor/properties-at-creation law: the
// wrapper's executor context + environment.properties-derived props attach
// AT RUN CREATION / FIRST BATCH (before any test results import), so the
// run is never blank mid-flight and EVERY finish path — explicit, implicit
// batch, heartbeat timeout (the live manager's sweep, pinned in
// internal/live) — inherits them. Precedence: the wrapper executor wins on
// its keys (it knows the real CI context); file props fill the rest.

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/json"
	"testing"
)

// wrapperExec is a realistic wrapper executor block (executorFromEnv shape
// on a GitHub runner).
const wrapperExec = `{"type":"testorama-agent","name":"testorama-agent","buildName":"ci-tests","buildOrder":42,"buildUrl":"https://ci.test/acme/ci-tests/actions/runs/77"}`

// propsOf loads a testRun's properties as "key=value" strings (source
// annotated), the assertion currency of this file.
func propsOf(t *testing.T, s *Service, testRunID string) map[string]string {
	t.Helper()
	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT key, value, source FROM testrun_properties WHERE testrun_id = ?`), testRunID)
	if err != nil {
		t.Fatalf("load props: %v", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]string{}
	for rows.Next() {
		var k, v, src string
		if err := rows.Scan(&k, &v, &src); err != nil {
			t.Fatalf("scan prop: %v", err)
		}
		out[k+"/"+src] = v
	}
	return out
}

// rowCountOf counts property rows for one key across sources (the
// no-duplication assertion).
func rowCountOf(t *testing.T, s *Service, testRunID, key string) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM testrun_properties WHERE testrun_id = ? AND key = ?`),
		testRunID, key).Scan(&n); err != nil {
		t.Fatalf("count props %s: %v", key, err)
	}
	return n
}

// TestCreatePinsExecutorPropsAtCreation: the create-body executor lands AT
// CREATION, before any test results import — a freshly created live run is
// never props-blank mid-flight (the fixture-run demo bug: every finish
// path except the explicit one used to end with props:0).
func TestCreatePinsExecutorPropsAtCreation(t *testing.T) {
	s := newBareService(t)
	v, created, aerr := s.CreateTestRun(context.Background(), model.DefaultOrgID, "proj", "ci#1", "",
		json.RawMessage(wrapperExec))
	if aerr != nil {
		t.Fatalf("CreateTestRun: %d %s", aerr.Status, aerr.Message)
	}
	if !created {
		t.Fatal("expected a fresh create")
	}
	props := propsOf(t, s, v.ID)
	for key, want := range map[string]string{
		"executor.name/executor": "testorama-agent",
		"executor.type/executor": "testorama-agent",
		"build.name/executor":    "ci-tests",
		"build.order/executor":   "42",
		"build.url/executor":     "https://ci.test/acme/ci-tests/actions/runs/77",
	} {
		if got := props[key]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	// The idempotent re-create (wrapper re-prepared, CI retry) also lands
	// the context: known keys keep their FIRST value, nothing duplicates.
	if _, _, aerr := s.CreateTestRun(context.Background(), model.DefaultOrgID, "proj", "ci#1", "",
		json.RawMessage(`{"name":"other","buildOrder":99}`)); aerr != nil {
		t.Fatalf("re-create: %d %s", aerr.Status, aerr.Message)
	}
	props = propsOf(t, s, v.ID)
	if got := props["executor.name/executor"]; got != "testorama-agent" {
		t.Errorf("executor.name after re-create = %q, want the first value", got)
	}
	if n := rowCountOf(t, s, v.ID, "executor.name"); n != 1 {
		t.Errorf("executor.name rows after re-create = %d, want 1", n)
	}
}

// TestImplicitBatchFinishKeepsExecutorAndFileProps: path 2 of 3 — a
// project-level upload whose batch creates AND implicitly finishes the run
// (the testo upload batch lane) carries the wrapper executor (batch
// request) + environment.properties (file) and finishes with BOTH attached.
func TestImplicitBatchFinishKeepsExecutorAndFileProps(t *testing.T) {
	s := newBareService(t)
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#2",
		Executor: json.RawMessage(wrapperExec),
		Files: []FileInput{
			{Name: "environment.properties", Content: []byte("ci.exit_code=0\nhost=runner-7\n")},
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if res.Lifecycle != "finished" {
		t.Fatalf("lifecycle = %s, want finished (implicit batch)", res.Lifecycle)
	}
	var reason string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT finish_reason FROM testruns WHERE id = ?`), res.TestRunID).Scan(&reason); err != nil {
		t.Fatalf("read finish_reason: %v", err)
	}
	if reason != "implicit-batch" {
		t.Fatalf("finish_reason = %q, want implicit-batch", reason)
	}
	props := propsOf(t, s, res.TestRunID)
	for key, want := range map[string]string{
		"executor.name/executor": "testorama-agent",
		"build.order/executor":   "42",
		"ci.exit_code/file":      "0",
		"host/file":              "runner-7",
	} {
		if got := props[key]; got != want {
			t.Errorf("%s = %q, want %q (implicit finish must inherit both lanes)", key, got, want)
		}
	}
}

// TestExplicitFinishDoesNotDuplicate: path 1 of 3 — the wrapper pins the
// executor at creation, then sends the SAME context on the explicit
// finish: idempotent, one row per key, values unchanged.
func TestExplicitFinishDoesNotDuplicate(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	v, _, aerr := s.CreateTestRun(ctx, model.DefaultOrgID, "proj", "ci#3", "", json.RawMessage(wrapperExec))
	if aerr != nil {
		t.Fatalf("create: %d %s", aerr.Status, aerr.Message)
	}
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", TestRunID: v.ID,
		Files: []FileInput{{Name: "environment.properties", Content: []byte("ci.exit_code=0\n")}},
	})
	if aerr != nil {
		t.Fatalf("live batch: %d %s", aerr.Status, aerr.Message)
	}
	if res.Lifecycle != "live" {
		t.Fatalf("lifecycle = %s, want live", res.Lifecycle)
	}
	// Props already attached mid-flight, before any finish.
	if props := propsOf(t, s, v.ID); props["build.name/executor"] != "ci-tests" || props["ci.exit_code/file"] != "0" {
		t.Fatalf("props before finish = %v, want executor + file lanes attached", props)
	}
	if _, aerr := s.FinishTestRun(ctx, model.DefaultOrgID, "proj", v.ID, "", json.RawMessage(wrapperExec)); aerr != nil {
		t.Fatalf("finish: %d %s", aerr.Status, aerr.Message)
	}
	for _, key := range []string{"executor.name", "executor.type", "build.name", "build.order", "build.url", "report.url"} {
		if n := rowCountOf(t, s, v.ID, key); n > 1 {
			t.Errorf("key %s has %d rows after finish, want ≤ 1 (no duplication)", key, n)
		}
	}
	props := propsOf(t, s, v.ID)
	if got := props["executor.name/executor"]; got != "testorama-agent" {
		t.Errorf("executor.name after finish = %q, want the creation value", got)
	}
}

// TestBatchExecutorAttachesMidRun: the wrapper executor rides ANY batch —
// a live run created WITHOUT context (foreign client) gets it on the next
// wrapper batch, and a batch carrying environment.properties attaches the
// file lane on arrival while the run is still live.
func TestBatchExecutorAttachesMidRun(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	// Foreign client creates the run with env props only.
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#4", Live: true,
		Files: []FileInput{{Name: "environment.properties", Content: []byte("ci.exit_code=0\nhost=runner-7\n")}},
	})
	if aerr != nil {
		t.Fatalf("foreign batch: %d %s", aerr.Status, aerr.Message)
	}
	if res.Lifecycle != "live" {
		t.Fatalf("lifecycle = %s, want live", res.Lifecycle)
	}
	// Wrapper batch lands mid-run: executor context attaches on arrival —
	// and CLAIMS its keys (build.url below) from the file lane.
	res2, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", TestRunID: res.TestRunID,
		Executor: json.RawMessage(wrapperExec),
		Files:    []FileInput{{Name: "environment.properties", Content: []byte("ci.exit_code=0\nhost=runner-7\nbuild.url=https://file.test/wrong\n")}},
	})
	if aerr != nil {
		t.Fatalf("wrapper batch: %d %s", aerr.Status, aerr.Message)
	}
	if res2.Lifecycle != "live" {
		t.Fatalf("lifecycle after wrapper batch = %s, want still live", res2.Lifecycle)
	}
	props := propsOf(t, s, res.TestRunID)
	if got := props["executor.name/executor"]; got != "testorama-agent" {
		t.Errorf("executor.name after mid-run batch = %q, want attached on arrival", got)
	}
	// Precedence: the file lane carried a DIFFERENT build.url — the
	// wrapper context wins on its keys, and no file row shadows it.
	if got := props["build.url/executor"]; got != "https://ci.test/acme/ci-tests/actions/runs/77" {
		t.Errorf("build.url = %q, want the wrapper's CI context", got)
	}
	if n := rowCountOf(t, s, res.TestRunID, "build.url"); n != 1 {
		t.Errorf("build.url rows = %d, want 1 (wrapper claimed the key)", n)
	}
	// File props fill the rest: the file-only keys keep their lane.
	if got := props["host/file"]; got != "runner-7" {
		t.Errorf("host = %q, want the file lane value", got)
	}
}

// TestWrapperExecutorBeatsEarlierFileProps: the arrival-order-proof
// precedence law. File props land FIRST (build.url from
// environment.properties), the wrapper executor lands LATER — the wrapper
// still wins on its keys; the file-only keys keep updating in place.
func TestWrapperExecutorBeatsEarlierFileProps(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#5", Live: true,
		Files: []FileInput{{Name: "environment.properties",
			Content: []byte("build.url=https://file.test/wrong\nci.exit_code=1\n")}},
	})
	if aerr != nil {
		t.Fatalf("file-first batch: %d %s", aerr.Status, aerr.Message)
	}
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", TestRunID: res.TestRunID, Executor: json.RawMessage(wrapperExec),
		Files: []FileInput{{Name: "environment.properties",
			Content: []byte("build.url=https://file.test/still-wrong\nci.exit_code=0\n")}},
	}); aerr != nil {
		t.Fatalf("wrapper batch: %d %s", aerr.Status, aerr.Message)
	}
	props := propsOf(t, s, res.TestRunID)
	if got := props["build.url/executor"]; got != "https://ci.test/acme/ci-tests/actions/runs/77" {
		t.Errorf("build.url = %q, want the wrapper's value (claim works on late arrival)", got)
	}
	if n := rowCountOf(t, s, res.TestRunID, "build.url"); n != 1 {
		t.Errorf("build.url rows = %d, want 1 (the file row was claimed)", n)
	}
	// The file-only key still updates in place (the CI-retry law).
	if got := props["ci.exit_code/file"]; got != "0" {
		t.Errorf("ci.exit_code = %q, want the re-uploaded value", got)
	}
}

// TestBatchExecutorInvalidJSONRejected: a malformed executor block fails
// the batch up front (400 bad-executor, mirroring the finish endpoint),
// never silently swallowed.
func TestBatchExecutorInvalidJSONRejected(t *testing.T) {
	s := newBareService(t)
	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#6", Executor: json.RawMessage(`{"name":`),
		Files: []FileInput{{Name: "environment.properties", Content: []byte("a=b\n")}},
	})
	if aerr == nil || aerr.Status != 400 || aerr.Code != "bad-executor" {
		t.Fatalf("invalid executor: %v, want 400 bad-executor", aerr)
	}
	if _, _, aerr := s.CreateTestRun(context.Background(), model.DefaultOrgID, "proj", "ci#7", "", json.RawMessage(`nope`)); aerr == nil || aerr.Code != "bad-executor" {
		t.Fatalf("invalid create executor: %v, want 400 bad-executor", aerr)
	}
}
