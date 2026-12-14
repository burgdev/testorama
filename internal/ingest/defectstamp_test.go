package ingest

// defectstamp_test.go — the ingest-side half of the match-on-insert
// stamp (DATA BUG B1): the hook fires INSIDE the batch transaction for
// failed/broken results only, carries the full matcher input, and a nil
// matcher leaves ingest exactly as before. The triage-side battery
// (real matcher, stamps, occurrences) lives in internal/triage.

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// fakeMatcher records every call; the test asserts on the calls after
// the batch commits (they happen inside the tx, so a hook that wrote
// outside it would fail the stamp assertions below by construction).
type fakeMatcher struct {
	calls []DefectMatchInput
	err   error
}

func (f *fakeMatcher) MatchFailureTx(_ context.Context, _ *sql.Tx, in DefectMatchInput) error {
	if f.err != nil {
		return f.err
	}
	f.calls = append(f.calls, in)
	return nil
}

// failedFixtureContent clones the checkout-failed fixture with a
// unique uuid so repeated uploads are distinct results; historyId +
// testCaseId stay identical (the SAME case across runs — exactly the
// persistent-failure shape the stamp must catch).
const failedFixtureUUID = "9a0f6c3e-2222-4bbb-9002-000000000002"

func failedFixtureContent(t *testing.T, uuid string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "01-checkout-failed-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(data), failedFixtureUUID, uuid, 1)
	if body == string(data) {
		t.Fatalf("fixture surgery: uuid %q not found", failedFixtureUUID)
	}
	return []byte(body)
}

// uploadOne uploads one failed result as its own batch (fresh ref =
// fresh run) and returns the batch result.
func uploadOne(t *testing.T, s *Service, ref string) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: ref,
		Files: []FileInput{{Name: "failed-result.json", Content: failedFixtureContent(t, ref)}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch %s: %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// TestDefectStampHookFailsOnlyFailures: the hook sees failed/broken
// results with the full input shape and never passed/skipped ones.
func TestDefectStampHookFailsOnlyFailures(t *testing.T) {
	s := newBareService(t)
	m := &fakeMatcher{}
	s.AttachDefectMatcher(m)

	passed, err := os.ReadFile(filepath.Join("testdata", "allure2", "00-login-passed-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#1",
		Files: []FileInput{
			{Name: "passed-result.json", Content: passed},
			{Name: "failed-result.json", Content: failedFixtureContent(t, "u1")},
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	if res.TestRunID == "" {
		t.Fatal("expected a testRun in the batch result")
	}

	if len(m.calls) != 1 {
		t.Fatalf("hook must fire for the failed result only, got %d calls", len(m.calls))
	}
	c := m.calls[0]
	if c.ProjectID != "proj" || c.Status != "failed" || c.ResultID == "" || c.CaseID == "" || c.TestRunID == "" {
		t.Fatalf("hook input incomplete: %+v", c)
	}
	if c.Message != "expected 'OK' got 'CARD_DECLINED'" {
		t.Fatalf("hook must carry the raw message, got %q", c.Message)
	}
	if c.StableKey == "" || c.CreatedAt == 0 {
		t.Fatalf("hook must carry the stable key + created_at, got %+v", c)
	}
}

// TestDefectStampHookBrokenStatus: broken (not just failed) results
// ride the stamp path too.
func TestDefectStampHookBrokenStatus(t *testing.T) {
	s := newBareService(t)
	m := &fakeMatcher{}
	s.AttachDefectMatcher(m)

	data := failedFixtureContent(t, "u2")
	// failed → broken (one word, one occurrence in the fixture).
	body := string(data)
	body = replaceOnce(t, body, `"status": "failed"`, `"status": "broken"`)
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#b",
		Files: []FileInput{{Name: "broken-result.json", Content: []byte(body)}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s", aerr.Status, aerr.Message)
	}
	_ = res
	if len(m.calls) != 1 || m.calls[0].Status != "broken" {
		t.Fatalf("hook must fire once for the broken result: %+v", m.calls)
	}
}

// TestDefectStampNilMatcherIsInert: no matcher attached — the batch
// path behaves exactly as before (no panic, no calls).
func TestDefectStampNilMatcherIsInert(t *testing.T) {
	s := newBareService(t)
	if s.defectMatcher() != nil {
		t.Fatal("harness: bare service must have no matcher attached")
	}
	uploadOne(t, s, "ci#2")
	// no assertion beyond "did not panic"; the result must exist.
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM test_results WHERE status = 'failed'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("failed result missing (n=%d err=%v)", n, err)
	}
}

// TestDefectStampHookErrorFailsBatch: a matcher error aborts the batch
// — a half-stamped ingest is never committed.
func TestDefectStampHookErrorFailsBatch(t *testing.T) {
	s := newBareService(t)
	s.AttachDefectMatcher(&fakeMatcher{err: fmt.Errorf("boom")})

	_, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#err",
		Files: []FileInput{{Name: "failed-result.json", Content: failedFixtureContent(t, "u3")}},
	})
	if aerr == nil {
		t.Fatal("a matcher error must fail the batch")
	}
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM test_results WHERE project_id = 'proj'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("batch must roll back entirely on a stamp error (n=%d err=%v)", n, err)
	}
}

// replaceOnce swaps the first occurrence (fixture surgery helper).
func replaceOnce(t *testing.T, body, from, to string) string {
	t.Helper()
	idx := indexOf(body, from)
	if idx < 0 {
		t.Fatalf("fixture surgery: %q not found", from)
	}
	return body[:idx] + to + body[idx+len(from):]
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
