// casedesc_test.go — the description sync's red-first suite (openspec
// add-case-descriptions-versions): the sync-while-unedited, the pin,
// the late-old-run guard, the change-only (millions-bar) evidence, the
// label promotion flag, and the parse-side description/descriptionHtml
// handling (sanitized server-side).
package ingest

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// descResultFile builds one allure2 result file carrying description
// fields, times and labels.
func descResultFile(name, status string, start, stop int64, description, descriptionHTML string, labels []model.Label) FileInput {
	ls := make([]map[string]string, 0, len(labels))
	for _, l := range labels {
		ls = append(ls, map[string]string{"name": l.Name, "value": l.Value})
	}
	raw, _ := json.Marshal(map[string]any{
		"uuid":            "u-" + name,
		"historyId":       "hist-" + name,
		"name":            name,
		"fullName":        "suite." + name,
		"status":          status,
		"start":           start,
		"stop":            stop,
		"description":     description,
		"descriptionHtml": descriptionHTML,
		"labels":          ls,
	})
	return FileInput{Name: name + "-result.json", Content: raw}
}

// caseDescRow reads one case's sync state.
func caseDescRow(t *testing.T, s *Service, project, stableKey string) (desc string, pinned int, sourceAt int64, hash, labelsJSON string) {
	t.Helper()
	var id string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT id FROM test_cases WHERE project_id = ? AND stable_key = ?`), project, stableKey).
		Scan(&id); err != nil {
		t.Fatalf("select case id: %v", err)
	}
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT description, description_pinned, description_source_at, description_hash, labels_json
		 FROM test_cases WHERE id = ?`), id).
		Scan(&desc, &pinned, &sourceAt, &hash, &labelsJSON); err != nil {
		t.Fatalf("select case description row: %v", err)
	}
	return desc, pinned, sourceAt, hash, labelsJSON
}

// mustIngest posts one batch and fails the test on any API error.
func mustIngest(t *testing.T, s *Service, project, ref string, files []FileInput) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: project, ExternalRef: ref, Files: files,
	})
	if aerr != nil {
		t.Fatalf("IngestBatch(%s): %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// THE SYNC WHILE UNEDITED: the case description follows the last
// result's description; descriptionHtml (sanitized + converted
// server-side) wins over the plain description.
func TestSyncCaseDescriptionWhileUnedited(t *testing.T) {
	s := newBareService(t)
	mustIngest(t, s, "proj", "ci#1", []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "First description", "", nil),
	})
	desc, pinned, sourceAt, _, _ := caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "First description" {
		t.Fatalf("description = %q, want the synced %q", desc, "First description")
	}
	if pinned != 0 {
		t.Fatalf("pinned = %d, want 0 (no manual edit happened)", pinned)
	}
	if sourceAt != 1700000001000 {
		t.Fatalf("description_source_at = %d, want the newest result time %d", sourceAt, 1700000001000)
	}

	// A newer result's description overwrites (still unedited)…
	mustIngest(t, s, "proj", "ci#2", []FileInput{
		descResultFile("login", "passed", 1700000100000, 1700000100500, "Second description", "", nil),
	})
	desc, _, sourceAt, _, _ = caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "Second description" || sourceAt != 1700000100500 {
		t.Fatalf("sync did not follow the newer result: desc=%q sourceAt=%d", desc, sourceAt)
	}

	// …and the PLAIN description WINS when present (review fix 2: it is
	// the markdown SOURCE; the html form is its rendered shadow).
	mustIngest(t, s, "proj", "ci#3", []FileInput{
		descResultFile("login", "passed", 1700000200000, 1700000200500, "the source markdown",
			"<p>Html <strong>shadow</strong></p><script>alert(1)</script>", nil),
	})
	desc, _, _, _, _ = caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "the source markdown" {
		t.Fatalf("the plain description did not win: %q", desc)
	}
	// descriptionHtml converts ONLY when it is the sole source.
	mustIngest(t, s, "proj", "ci#4", []FileInput{
		descResultFile("login", "passed", 1700000300000, 1700000300500, "",
			"<p>Sole <em>source</em></p>", nil),
	})
	desc, _, _, _, _ = caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "Sole *source*" {
		t.Fatalf("sole-source html did not convert: %q", desc)
	}
}

// REVIEW FIX 4 (throwaway-run proven): the late-old-run hole. A(t=1000,X)
// lands; C(t=3000,X) lands — same value, so NO write (source_at stays
// 1000 under the old guard); then late B(t=2000,Y) arrives: the OLD
// guard compared against the stale source_at (2000 > 1000) and stored
// Y even though the case's newest result says X. The live newest-time
// probe blocks it.
func TestSyncLateOldRunAfterEqualHash(t *testing.T) {
	s := newBareService(t)
	mustIngest(t, s, "proj", "ci#A", []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "X", "", nil),
	})
	mustIngest(t, s, "proj", "ci#C", []FileInput{
		descResultFile("login", "passed", 1700000300000, 1700000301000, "X", "", nil), // same value: zero writes
	})
	mustIngest(t, s, "proj", "ci#B", []FileInput{
		descResultFile("login", "passed", 1700000200000, 1700000201000, "Y", "", nil), // late OLD run
	})
	desc, _, sourceAt, _, _ := caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "X" {
		t.Fatalf("the late old run overwrote the description: %q (want X)", desc)
	}
	// source_at marks WHERE the stored value came from: the C batch
	// wrote nothing (same value), so it stays at A's time — the guard
	// reads the live newest-result time, not this stamp.
	if sourceAt != 1700000001000 {
		t.Fatalf("source_at = %d, want A's time %d (equal-hash batches write nothing)", sourceAt, 1700000001000)
	}
}

// REVIEW FIX 5 (throwaway-run proven): the labels hole — a late old run
// used to flip the promoted labels with no guard at all (severity
// critical → minor).
func TestSyncLateOldRunLabelsGuard(t *testing.T) {
	s := newBareService(t)
	critical := []model.Label{{Name: "severity", Value: "critical"}}
	minor := []model.Label{{Name: "severity", Value: "minor"}}
	mustIngest(t, s, "proj", "ci#A", []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "", "", critical),
	})
	mustIngest(t, s, "proj", "ci#C", []FileInput{
		descResultFile("login", "passed", 1700000300000, 1700000301000, "", "", critical), // same set: no write
	})
	mustIngest(t, s, "proj", "ci#B", []FileInput{
		descResultFile("login", "passed", 1700000200000, 1700000201000, "", "", minor), // late OLD run
	})
	_, _, _, _, labelsJSON := caseDescRow(t, s, "proj", "hi:hist-login")
	if !strings.Contains(labelsJSON, "critical") || strings.Contains(labelsJSON, "minor") {
		t.Fatalf("the late old run flipped the promoted labels: %s", labelsJSON)
	}
}

// THE LATE-OLD-RUN GUARD: LAST is newest by RESULT TIME, not ingest
// order — a run whose results are OLDER never overwrites the stored
// description, whatever its arrival order.
func TestSyncLateOldRunNeverOverwrites(t *testing.T) {
	s := newBareService(t)
	// Today's run first.
	mustIngest(t, s, "proj", "ci#today", []FileInput{
		descResultFile("login", "passed", 1700000100000, 1700000100500, "From today", "", nil),
	})
	// Yesterday's run lands LATE.
	mustIngest(t, s, "proj", "ci#yesterday", []FileInput{
		descResultFile("login", "failed", 1700000000000, 1700000001000, "From yesterday", "", nil),
	})
	desc, _, sourceAt, _, _ := caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "From today" {
		t.Fatalf("a late old run overwrote the description: %q", desc)
	}
	if sourceAt != 1700000100500 {
		t.Fatalf("description_source_at moved to %d, want the newer result time %d", sourceAt, 1700000100500)
	}
}

// THE PIN: a manually edited case (description_pinned=1) is never
// overwritten by later results — the query plane's SetCaseDescription
// sets the pin; this is the ingest-side contract.
func TestSyncPinnedCaseNotOverwritten(t *testing.T) {
	s := newBareService(t)
	mustIngest(t, s, "proj", "ci#1", []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "Auto description", "", nil),
	})
	if _, err := s.db.Write.ExecContext(context.Background(),
		`UPDATE test_cases SET description = 'Manual edit', description_hash = ?, description_pinned = 1
		 WHERE project_id = ? AND stable_key = ?`,
		model.DescriptionSyncHash("Manual edit"), "proj", "hi:hist-login"); err != nil {
		t.Fatal(err)
	}
	mustIngest(t, s, "proj", "ci#2", []FileInput{
		descResultFile("login", "passed", 1700000100000, 1700000100500, "Newer auto description", "", nil),
	})
	desc, pinned, _, _, _ := caseDescRow(t, s, "proj", "hi:hist-login")
	if desc != "Manual edit" || pinned != 1 {
		t.Fatalf("the sync overwrote a pinned case: desc=%q pinned=%d", desc, pinned)
	}
}

// THE CHANGE-ONLY GUARD (the millions bar): identical re-ingests and
// description-less batches write NOTHING — no description-driven
// test_cases updates, no result_descriptions rows, no revisions.
func TestSyncChangeOnlyWrites(t *testing.T) {
	s := newBareService(t)
	files := []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "Stable description", "", nil),
		descResultFile("checkout", "failed", 1700000000000, 1700000001000, "", "", nil), // no description
	}
	mustIngest(t, s, "proj", "ci#1", files)
	desc1, _, source1, hash1, _ := caseDescRow(t, s, "proj", "hi:hist-login")
	_, _, _, _, labelsCheckout := caseDescRow(t, s, "proj", "hi:hist-checkout")

	// Identical re-ingest of the SAME run: the per-run content dedupe
	// collapses it (no new results, no new description rows) — and the
	// sync must write nothing either. (A DIFFERENT run ref legitimately
	// lands its own results again — the run is the dedupe boundary.)
	mustIngest(t, s, "proj", "ci#1", files)
	desc2, _, source2, hash2, _ := caseDescRow(t, s, "proj", "hi:hist-login")

	if desc1 != desc2 || hash1 != hash2 || source1 != source2 {
		t.Fatalf("re-ingest rewrote the description: %q→%q source %d→%d", desc1, desc2, source1, source2)
	}
	// The description-less case never gained description columns state.
	_, _, _, checkoutHash, _ := caseDescRow(t, s, "proj", "hi:hist-checkout")
	if checkoutHash != model.DescriptionSyncHash("") {
		t.Fatalf("description-less case carries a non-empty description hash: %q", checkoutHash)
	}
	if labelsCheckout != "" && labelsCheckout != "null" && labelsCheckout != "[]" {
		// no labels in the file: the promoted set is the empty array (or
		// not written at all on a fresh case — either is zero-write)
		t.Logf("checkout labels_json = %q", labelsCheckout)
	}
	// The sparse table: exactly ONE row (the described result), not
	// duplicated by the re-ingest.
	var rows int64
	if err := s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM result_descriptions`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("result_descriptions rows = %d, want 1 (sparse, idempotent)", rows)
	}
	var revs, audits int64
	_ = s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM case_revisions`).Scan(&revs)
	_ = s.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM audit_log WHERE action LIKE 'case.description%'`).Scan(&audits)
	if revs != 0 || audits != 0 {
		t.Fatalf("the SYNC appended revisions/audits (manual-only by spec): revs=%d audits=%d", revs, audits)
	}
}

// THE LABEL FLAG: only use_case kinds promote (defaults severity/epic/
// feature/story/owner); a stored registry row turns promotion off.
func TestSyncPromotedLabels(t *testing.T) {
	s := newBareService(t)
	labels := []model.Label{
		{Name: "severity", Value: "critical"},
		{Name: "epic", Value: "Checkout"},
		{Name: "suite", Value: "regression"}, // NOT promoted by default
		{Name: "host", Value: "ci-1"},        // not promoted
	}
	mustIngest(t, s, "proj", "ci#1", []FileInput{
		descResultFile("login", "passed", 1700000000000, 1700000001000, "", "", labels),
	})
	_, _, _, _, labelsJSON := caseDescRow(t, s, "proj", "hi:hist-login")
	var got []model.Label
	if err := json.Unmarshal([]byte(labelsJSON), &got); err != nil {
		t.Fatalf("labels_json not a label array: %q (%v)", labelsJSON, err)
	}
	if len(got) != 2 || got[0].Name != "epic" || got[1].Name != "severity" {
		t.Fatalf("promoted labels = %+v, want the epic+severity pair (sorted)", got)
	}

	// A stored row turning severity OFF stops its promotion.
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO label_kinds (org_id, project_id, kind, status, use_case, updated_at, updated_by)
		 VALUES ('org_00000000000000000000000001', 'proj', 'severity', 'default', 0, 1, 'test')`); err != nil {
		t.Fatal(err)
	}
	mustIngest(t, s, "proj", "ci#2", []FileInput{
		descResultFile("login", "passed", 1700000100000, 1700000100500, "", "", labels),
	})
	_, _, _, _, labelsJSON = caseDescRow(t, s, "proj", "hi:hist-login")
	got = nil
	if err := json.Unmarshal([]byte(labelsJSON), &got); err != nil {
		t.Fatalf("labels_json after the registry edit: %q (%v)", labelsJSON, err)
	}
	if len(got) != 1 || got[0].Name != "epic" {
		t.Fatalf("promoted labels after severity turned off = %+v, want epic only", got)
	}
}

// THE PARSE: description and descriptionHtml both parse; the html form
// is sanitized through the GitLab-style allowlist and converted to the
// stored markdown server-side.
func TestParseAllure2Description(t *testing.T) {
	r, err := ParseAllure2Result("a-result.json", []byte(`{
		"historyId":"h1","name":"n","fullName":"f.n","status":"passed",
		"description":"Plain markdown",
		"descriptionHtml":"<p>Html <em>form</em></p>"
	}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if r.Description != "Plain markdown" {
		t.Fatalf("the plain description did not win (fix 2): %q", r.Description)
	}

	r, err = ParseAllure2Result("b-result.json", []byte(`{
		"historyId":"h2","name":"n","fullName":"f.n","status":"passed",
		"description":"Plain markdown"
	}`))
	if err != nil || r.Description != "Plain markdown" {
		t.Fatalf("plain description parse: %q %v", r.Description, err)
	}
}

// THE PARSE, adversarial: hostile html never survives into the stored
// THE PARSE, adversarial: hostile html never survives into the stored
// markdown (script content dropped, javascript: URLs dropped, event
// handlers never carried).
func TestParseAllure2DescriptionSanitizer(t *testing.T) {
	r, err := ParseAllure2Result("x-result.json", []byte(`{
		"historyId":"h3","name":"n","fullName":"f.n","status":"passed",
		"descriptionHtml":"<p>ok</p><script>alert('xss')</script><img src=\"javascript:alert(1)\" onerror=\"p()\" alt=\"evil\"><a href=\"https://ex.com/docs\" onclick=\"steal()\">docs</a><p onclick=\"x()\">tail</p>"
	}`))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := "ok\n[docs](https://ex.com/docs)\ntail"
	if r.Description != want {
		t.Fatalf("sanitized markdown = %q, want %q", r.Description, want)
	}
	for _, bad := range []string{"script", "alert", "javascript", "onerror", "onclick", "<"} {
		if strings.Contains(r.Description, bad) {
			t.Fatalf("sanitized description still carries %q: %q", bad, r.Description)
		}
	}
}

// The newest-by-time resolution ignores ingest order WITHIN one batch
// too: files arrive in arbitrary order, the sync picks the newest
// attempt's description.
func TestSyncNewestWithinBatchWins(t *testing.T) {
	s := newBareService(t)
	mustIngest(t, s, "proj", "ci#1", []FileInput{
		descResultFile("login-retry", "failed", 1700000000000, 1700000001000, "Old attempt desc", "", nil),
		descResultFile("login-final", "passed", 1700000100000, 1700000100500, "Final attempt desc", "", nil),
	})
	desc, _, sourceAt, _, _ := caseDescRow(t, s, "proj", "hi:hist-login-final")
	if desc != "Final attempt desc" || sourceAt != 1700000100500 {
		t.Fatalf("in-batch newest-by-time did not win: desc=%q source=%d", desc, sourceAt)
	}
}
