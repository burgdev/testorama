package server_test

// it_executor_props_test.go — the executor/properties-at-creation law over
// the HTTP surface: the create body carries the wrapper executor context
// (pins at creation, before any results), the X-Testrun-Executor header
// attaches it on ANY batch upload (the batch-created lanes), and the three
// finish paths keep both property lanes. The explicit/implicit/timeout
// finish-path service-level pins live in internal/ingest and internal/live;
// this file pins the wire plumbing that feeds them.

import (
	"archive/zip"
	"bytes"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const execBody = `{"external_ref":"%s","executor":{"type":"testorama-agent","name":"testorama-agent","buildName":"ci-tests","buildOrder":42,"buildUrl":"https://ci.test/runs/42"}}`
const execHeader = `{"type":"testorama-agent","name":"testorama-agent","buildName":"ci-tests","buildOrder":42,"buildUrl":"https://ci.test/runs/42"}`

// zipOf builds a real in-memory zip of name→content entries.
func zipOf(t *testing.T, entries map[string]string) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf
}

func propsOfRun(t *testing.T, e *env, testRunID string) map[string]string {
	t.Helper()
	rows := queryStrings(t, e,
		`SELECT key || '=' || value FROM testrun_properties WHERE testrun_id = ? ORDER BY key`, testRunID)
	out := map[string]string{}
	for _, kv := range rows {
		k, v, _ := strings.Cut(kv, "=")
		out[k] = v
	}
	return out
}

// TestCreateBodyExecutorPinsAtCreation: the create-body executor lands on
// a freshly created LIVE run — never blank mid-flight — and an explicit
// finish with the same context neither duplicates nor rewrites it.
func TestCreateBodyExecutorPinsAtCreation(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/testruns",
		strings.NewReader(fmt.Sprintf(execBody, "ex#1"))))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create = %d: %v", resp.StatusCode, body)
	}
	id := body["id"].(string)

	props := propsOfRun(t, e, id)
	for key, want := range map[string]string{
		"executor.name": "testorama-agent",
		"executor.type": "testorama-agent",
		"build.name":    "ci-tests",
		"build.order":   "42",
		"build.url":     "https://ci.test/runs/42",
	} {
		if got := props[key]; got != want {
			t.Errorf("%s at creation = %q, want %q", key, got, want)
		}
	}

	// Explicit finish with the SAME context: idempotent, one row per key.
	resp, fbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/testruns/"+id+"/finish",
		strings.NewReader(`{"executor":`+execHeader+`}`)))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("finish = %d: %v", resp.StatusCode, fbody)
	}
	if rows := queryStrings(t, e,
		`SELECT key FROM testrun_properties WHERE testrun_id = ? GROUP BY key HAVING COUNT(*) > 1`, id); len(rows) > 0 {
		t.Fatalf("duplicated property keys after finish: %v", rows)
	}
	if got := propsOfRun(t, e, id)["executor.name"]; got != "testorama-agent" {
		t.Errorf("executor.name after finish = %q, want unchanged", got)
	}
}

// TestUploadExecutorHeaderImplicitFinish: the batch lane (testo upload
// against the project-level uploads endpoint) creates AND implicitly
// finishes the run in one request — the X-Testrun-Executor header plus the
// zip's environment.properties both attach before the implicit finish
// fires (the demo's props:0 fixture bug).
func TestUploadExecutorHeaderImplicitFinish(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	req := mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/uploads?testrun_ref=ex%232",
		bytes.NewReader(zipOf(t, map[string]string{
			"environment.properties": "ci.exit_code=0\nhost=runner-7\n",
		}).Bytes()))
	req.Header.Set("Content-Type", "application/zip")
	req.Header.Set("X-Testrun-Executor", execHeader)
	resp, body := e.do(t, req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	if body["lifecycle"] != "finished" {
		t.Fatalf("lifecycle = %v, want finished (implicit batch)", body["lifecycle"])
	}
	id := body["testrunId"].(string)
	props := propsOfRun(t, e, id)
	for key, want := range map[string]string{
		"executor.name": "testorama-agent",
		"build.order":   "42",
		"ci.exit_code":  "0",
		"host":          "runner-7",
	} {
		if got := props[key]; got != want {
			t.Errorf("%s after implicit finish = %q, want %q", key, got, want)
		}
	}
}

// TestUploadExecutorHeaderLiveBatch: the header also attaches on the
// testRun-scoped live lane (testo watch batches) — mid-run arrival on a
// run whose zip carries no environment.properties at all.
func TestUploadExecutorHeaderLiveBatch(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	_, cbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/testruns",
		strings.NewReader(`{"external_ref":"ex#3"}`)))
	id := cbody["id"].(string)

	req := mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/testruns/"+id+"/uploads",
		bytes.NewReader(zipOf(t, map[string]string{
			"a-result.json": `{"uuid":"a","name":"a","status":"passed","start":1,"stop":2}`,
		}).Bytes()))
	req.Header.Set("Content-Type", "application/zip")
	req.Header.Set("X-Testrun-Executor", execHeader)
	resp, body := e.do(t, req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("live upload = %d: %v", resp.StatusCode, body)
	}
	if body["lifecycle"] != "live" {
		t.Fatalf("lifecycle = %v, want live", body["lifecycle"])
	}
	props := propsOfRun(t, e, id)
	if got := props["executor.name"]; got != "testorama-agent" {
		t.Errorf("executor.name after live batch = %q, want attached on arrival", got)
	}
	if got := props["build.url"]; got != "https://ci.test/runs/42" {
		t.Errorf("build.url after live batch = %q, want the wrapper CI context", got)
	}
}

// TestUploadExecutorHeaderInvalid: a malformed executor header fails the
// batch with the same bad-executor 400 the finish endpoint gives.
func TestUploadExecutorHeaderInvalid(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	req := mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/exlab/uploads?testrun_ref=ex%234",
		bytes.NewReader(zipOf(t, map[string]string{
			"environment.properties": "ci.exit_code=0\n",
		}).Bytes()))
	req.Header.Set("Content-Type", "application/zip")
	req.Header.Set("X-Testrun-Executor", `{"name":`)
	resp, body := e.do(t, req)
	if resp.StatusCode != http.StatusBadRequest || body["error"] != "bad-executor" {
		t.Fatalf("invalid executor = %d %v, want 400 bad-executor", resp.StatusCode, body)
	}
}
