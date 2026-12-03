package ingest

// analytics_test.go — the ingest-side analytics seams (openspec
// add-analytics-foundations, section 1): milestone derivation on every
// property write (manual always wins — the engine's law, untouched),
// the message_key + ai_verdict result-insert stamps, property_keys
// first-seen, derived-group maintenance, and the auto-create cap guard
// (capped is an outcome, never a batch failure).

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// milestoneState reads the run's assignment columns.
func milestoneState(t *testing.T, s *Service, testRunID string) (sql.NullString, sql.NullString) {
	t.Helper()
	var id, source sql.NullString
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT milestone_id, milestone_source FROM testruns WHERE id = ?`), testRunID).
		Scan(&id, &source); err != nil {
		t.Fatalf("read milestone state: %v", err)
	}
	return id, source
}

func milestoneIDByName(t *testing.T, s *Service, project, name string) string {
	t.Helper()
	var id string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT id FROM milestones WHERE project_id = ? AND name = ?`), project, name).Scan(&id); err != nil {
		t.Fatalf("milestone %q: %v", name, err)
	}
	return id
}

// envBatch uploads one environment.properties as a project-level batch
// (implicit finish) — the property-write lane under test.
func envBatch(t *testing.T, s *Service, externalRef, body string) *BatchResult {
	t.Helper()
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: externalRef,
		Files: []FileInput{{Name: "environment.properties", Content: []byte(body)}},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch(%s): %d %s (%s)", externalRef, aerr.Status, aerr.Message, aerr.Code)
	}
	return res
}

// TestDeriveMilestoneOnPropertyWrite: the default source rule (key
// `milestone`, whole value) auto-materializes on first sight and assigns
// on the property write; a changed value moves the run; a manual
// assignment is NEVER overwritten by a later property write.
func TestDeriveMilestoneOnPropertyWrite(t *testing.T) {
	s := newBareService(t)
	res := envBatch(t, s, "ci#1", "milestone=1.2.3\n")

	id, source := milestoneState(t, s, res.TestRunID)
	if !id.Valid || id.String != milestoneIDByName(t, s, "proj", "1.2.3") {
		t.Fatalf("milestone_id = %v, want the auto-materialized 1.2.3 entity", id)
	}
	if !source.Valid || source.String != "source" {
		t.Fatalf("milestone_source = %v, want source (derived)", source)
	}

	// The auto-materialized entity's guard rails: origin ingest, open.
	var origin, status string
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT origin, status FROM milestones WHERE id = ?`), id.String).Scan(&origin, &status); err != nil {
		t.Fatal(err)
	}
	if origin != "ingest" || status != "open" {
		t.Fatalf("auto-materialized = %s/%s, want ingest/open", origin, status)
	}

	// A changed value on a later property write MOVES the run.
	res2 := envBatch(t, s, "ci#1", "milestone=2.0.0\n")
	id2, source2 := milestoneState(t, s, res2.TestRunID)
	if !id2.Valid || id2.String != milestoneIDByName(t, s, "proj", "2.0.0") {
		t.Fatalf("milestone_id after re-derive = %v, want 2.0.0", id2)
	}
	if !source2.Valid || source2.String != "source" {
		t.Fatalf("milestone_source after re-derive = %v, want source", source2)
	}

	// MANUAL ALWAYS WINS: an operator assignment survives later property
	// writes (the engine skips manual rows; ingest never fights it).
	manual := milestoneIDByName(t, s, "proj", "1.2.3")
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`UPDATE testruns SET milestone_id = ?, milestone_source = 'manual' WHERE id = ?`),
		manual, res2.TestRunID); err != nil {
		t.Fatal(err)
	}
	res3 := envBatch(t, s, "ci#1", "milestone=3.0.0\n")
	id3, source3 := milestoneState(t, s, res3.TestRunID)
	if !id3.Valid || id3.String != manual || !source3.Valid || source3.String != "manual" {
		t.Fatalf("manual assignment overwritten: id=%v source=%v — manual must win", id3, source3)
	}
	// The 3.0.0 entity was still materialized by the derive attempt? No —
	// a manual run never reaches resolution (skipped), so 3.0.0 must NOT
	// exist as an entity.
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM milestones WHERE project_id = ? AND name = '3.0.0'`), "proj").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("a manual assignment must skip derivation entirely (no 3.0.0 entity)")
	}
}

// TestMessageKeyWrittenAtResultInsert: the frozen projection column
// matches model.ResultMessageKey(status, message) for every result of a
// batch — passed and failed alike (empty messages participate).
func TestMessageKeyWrittenAtResultInsert(t *testing.T) {
	s := newBareService(t)
	res := uploadBatch(t, s) // the allure2 fixtures (passed + failed)

	rows, err := s.db.Read.QueryContext(context.Background(), s.db.Rebind(
		`SELECT status, COALESCE(message,''), message_key FROM test_results WHERE testrun_id = ?`),
		res.TestRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	n := 0
	for rows.Next() {
		var status, message, key string
		if err := rows.Scan(&status, &message, &key); err != nil {
			t.Fatal(err)
		}
		if key == "" {
			t.Errorf("result %d: message_key empty", n)
		}
		if want := model.ResultMessageKey(status, message); key != want {
			t.Errorf("message_key = %s, want %s (status=%q message=%q)", key, want, status, message)
		}
		n++
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if n < 2 {
		t.Fatalf("expected the fixtures' results, got %d", n)
	}
}

// aiVerdictResultFile builds one allure2 result file whose aiVerdict
// field carries raw (a JSON string escaped into the file JSON).
func aiVerdictResultFile(name, raw string) FileInput {
	body := fmt.Sprintf(`{"name":"ai case","fullName":"AI.ai case","status":"failed",
		"statusDetails":{"message":"boom"},"aiVerdict":%s}`, mustJSONString(raw))
	return FileInput{Name: name, Content: []byte(body)}
}

func mustJSONString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// TestAIVerdictStampAndBound: a valid contract payload stores canonical;
// an over-4KiB payload and a non-contract payload store ” — the column
// is optional and never fails the batch.
func TestAIVerdictStampAndBound(t *testing.T) {
	s := newBareService(t)
	oversized := `{"verdict":"` + strings.Repeat("x", 5000) + `"}`
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#9",
		Files: []FileInput{
			aiVerdictResultFile("v1-result.json", `{"verdict":"flaky infra","nextAction":"rerun"}`),
			aiVerdictResultFile("v2-result.json", oversized),
			aiVerdictResultFile("v3-result.json", `not-a-verdict-object`),
			aiVerdictResultFile("v4-result.json", `{"verdict":"  "}`),
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s) — an optional column never fails a batch", aerr.Status, aerr.Message, aerr.Code)
	}
	want := map[string]string{
		"v1-result.json": `{"verdict":"flaky infra","nextAction":"rerun"}`,
		"v2-result.json": "",
		"v3-result.json": "",
		"v4-result.json": "",
	}
	for filename, w := range want {
		var got string
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT ai_verdict FROM test_results WHERE testrun_id = ? AND filename = ?`),
			res.TestRunID, filename).Scan(&got); err != nil {
			t.Fatalf("%s: %v", filename, err)
		}
		if got != w {
			t.Errorf("%s ai_verdict = %q, want %q", filename, got, w)
		}
	}
}

// aiVerdictObjectResultFile builds one allure2 result file whose
// aiVerdict field is a RAW JSON value (object form — what
// examples/plugins/ai-verdict emits), not the string-encoded carrier.
func aiVerdictObjectResultFile(name, rawJSON string) FileInput {
	body := fmt.Sprintf(`{"name":"ai case","fullName":"AI.ai case","status":"failed",
		"statusDetails":{"message":"boom"},"aiVerdict":%s}`, rawJSON)
	return FileInput{Name: name, Content: []byte(body)}
}

// TestAIVerdictObjectFormNotQuarantined: the format doc's OBJECT wire
// form (the plugin writes {"verdict":…} directly) stores canonical and
// never quarantines the file — a string-typed field used to fail the
// whole unmarshal ('json: cannot unmarshal object into Go struct
// field') over an optional column. A non-contract object (no verdict)
// stores ” the same way the string form's junk does.
func TestAIVerdictObjectFormNotQuarantined(t *testing.T) {
	s := newBareService(t)
	res, aerr := s.IngestBatch(context.Background(), model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "ci#9",
		Files: []FileInput{
			aiVerdictObjectResultFile("o1-result.json", `{"verdict":"flaky infra","nextAction":"rerun"}`),
			aiVerdictObjectResultFile("o2-result.json", `{"nextAction":"no verdict here"}`),
		},
	})
	if aerr != nil {
		t.Fatalf("IngestBatch: %d %s (%s) — the object form never fails a batch", aerr.Status, aerr.Message, aerr.Code)
	}
	for _, f := range res.Files {
		if f.Status != OutcomeStored {
			t.Errorf("%s status = %s (%s), want stored — the object form must not quarantine", f.Filename, f.Status, f.Detail)
		}
	}
	want := map[string]string{
		"o1-result.json": `{"verdict":"flaky infra","nextAction":"rerun"}`,
		"o2-result.json": "",
	}
	for filename, w := range want {
		var got string
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT ai_verdict FROM test_results WHERE testrun_id = ? AND filename = ?`),
			res.TestRunID, filename).Scan(&got); err != nil {
			t.Fatalf("%s: %v", filename, err)
		}
		if got != w {
			t.Errorf("%s ai_verdict = %q, want %q", filename, got, w)
		}
	}
}

// TestCappedDeriveWarningRidesBatchResponse: the auto-create cap
// holding a run unassigned is an OUTCOME the batch response carries
// (the engine comment's 'ingest responses' half) — never a failure, and
// the stale-keep law holds (the prior source-derived assignment stays).
func TestCappedDeriveWarningRidesBatchResponse(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	envBatch(t, s, "ci#1", "milestone=1.2.3\n") // project + entity #1 (open, ingest)
	// Fill the cap: model.MilestoneAutoCreateCap open ingest-origin
	// entities in total (the first batch's 1.2.3 is #1).
	for i := 1; i < model.MilestoneAutoCreateCap; i++ {
		fillerID := fmt.Sprintf("mst_capfill_%03d", i)
		fillerName := fmt.Sprintf("filler.%03d", i)
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO milestones (id, org_id, project_id, name, kind, status, origin, created_at, updated_at, updated_by)
			 VALUES (?, ?, 'proj', ?, 'milestone', 'open', 'ingest', 1, 1, 'system')`),
			fillerID, model.DefaultOrgID, fillerName); err != nil {
			t.Fatalf("cap filler %d: %v", i, err)
		}
	}
	res := envBatch(t, s, "ci#1", "milestone=9.9.9\n")
	found := false
	for _, w := range res.Warnings {
		if strings.Contains(w, "cap") {
			found = true
		}
	}
	if !found {
		t.Fatalf("batch response warnings = %v, want the auto-create cap guard-rail text", res.Warnings)
	}
	// STALE-KEEP: the run keeps its prior source-derived assignment.
	id, _ := milestoneState(t, s, res.TestRunID)
	if !id.Valid || id.String != milestoneIDByName(t, s, "proj", "1.2.3") {
		t.Fatalf("milestone_id after capped derive = %v, want the stale-kept 1.2.3 assignment", id)
	}
	// The capped name never materialized.
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM milestones WHERE project_id = 'proj' AND name = '9.9.9'`)).Scan(&n); err != nil || n != 0 {
		t.Fatalf("9.9.9 materialized despite the cap: count=%d err=%v", n, err)
	}
}

// TestPropertyKeysFirstSeen: the registry grows inferred rows at first
// sight (type from the winning value); a re-upload never rewrites them
// (insert-only — the scan and the settings override own the row).
func TestPropertyKeysFirstSeen(t *testing.T) {
	s := newBareService(t)
	res := envBatch(t, s, "ci#1", "build.order=42\nhost=runner-7\nversion=1.2.3\n")
	row := func(key string) (typ, status string, seen int64) {
		t.Helper()
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT type, status, values_seen FROM property_keys WHERE project_id = ? AND key = ?`),
			"proj", key).Scan(&typ, &status, &seen); err != nil {
			t.Fatalf("property_keys %s: %v", key, err)
		}
		return typ, status, seen
	}
	_ = res
	for key, wantType := range map[string]string{
		"build.order": "int", "host": "text", "version": "semver",
	} {
		typ, status, seen := row(key)
		if status != "inferred" {
			t.Errorf("%s status = %s, want inferred", key, status)
		}
		if typ != wantType {
			t.Errorf("%s type = %s, want %s (inferred on first seen)", key, typ, wantType)
		}
		if seen != 1 {
			t.Errorf("%s values_seen = %d, want 1 (first seen)", key, seen)
		}
	}
	// Re-upload with different values: the first-seen row is untouched.
	envBatch(t, s, "ci#1", "build.order=43\nhost=runner-8\nversion=2.0.0\n")
	if typ, _, seen := row("build.order"); typ != "int" || seen != 1 {
		t.Errorf("re-upload rewrote the registry row: type=%s seen=%d — discovery must be insert-only", typ, seen)
	}
}

// TestDerivedPropsIncremental: a CONFIRMED regex key's named groups
// materialize into testrun_derived at the property write (the bounded
// incremental; the project pass stays the reconcile surface).
func TestDerivedPropsIncremental(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	// The project must exist before the registry seed (property_keys is
	// FK-bound to projects) — one warm-up batch creates it.
	envBatch(t, s, "ci#0", "warm=1\n")
	now := int64(1767139200000)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'proj', 'version', '', 'semver', ?, 'confirmed', 0, 0, 0, ?, ?, 'operator')`),
		model.DefaultOrgID, model.SemverPresetPattern, now, now); err != nil {
		t.Fatalf("seed confirmed key: %v", err)
	}
	res := envBatch(t, s, "ci#1", "version=1.2.3-rc.4\n")
	derived := map[string]struct {
		value string
		num   sql.NullFloat64
	}{}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value, num_value FROM testrun_derived WHERE testrun_id = ?`), res.TestRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		var num sql.NullFloat64
		if err := rows.Scan(&k, &v, &num); err != nil {
			t.Fatal(err)
		}
		derived[k] = struct {
			value string
			num   sql.NullFloat64
		}{v, num}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]struct {
		value string
		numOK bool
		num   float64
	}{
		"version.major":      {"1", true, 1},
		"version.minor":      {"2", true, 2},
		"version.patch":      {"3", true, 3},
		"version.prerelease": {"rc.4", false, 0},
	} {
		got, ok := derived[k]
		if !ok {
			t.Errorf("derived %s missing (got %v)", k, derived)
			continue
		}
		if got.value != want.value {
			t.Errorf("derived %s = %q, want %q", k, got.value, want.value)
		}
		if got.num.Valid != want.numOK || (want.numOK && got.num.Float64 != want.num) {
			t.Errorf("derived %s num = %v (valid=%v), want %v (valid=%v)", k, got.num.Float64, got.num.Valid, want.num, want.numOK)
		}
	}
	// A non-matching value writes nothing new for that key's groups.
	res2 := envBatch(t, s, "ci#2", "version=not-semver\n")
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM testrun_derived WHERE testrun_id = ?`), res2.TestRunID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("non-matching version derived %d rows, want 0", n)
	}
}

// TestMilestoneCapNeverFailsBatch: past the 100-open-ingest-milestone
// cap the run stays at its last assignment and the batch SUCCEEDS (the
// guard rail is an outcome, never an ingest failure).
func TestMilestoneCapNeverFailsBatch(t *testing.T) {
	s := newBareService(t)
	var lastRes *BatchResult
	for i := 1; i <= 101; i++ {
		lastRes = envBatch(t, s, "ci#1", fmt.Sprintf("milestone=v%d\n", i))
	}
	var open int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT COUNT(*) FROM milestones WHERE project_id = 'proj' AND origin = 'ingest' AND status = 'open'`)).
		Scan(&open); err != nil {
		t.Fatal(err)
	}
	if open != 100 {
		t.Fatalf("open auto-created milestones = %d, want the 100 cap", open)
	}
	id, _ := milestoneState(t, s, lastRes.TestRunID)
	if !id.Valid || id.String != milestoneIDByName(t, s, "proj", "v100") {
		t.Fatalf("capped run milestone = %v, want it to stay at v100", id)
	}
}

// TestWinningPropValuesPrecedence: the local reducer follows the shared
// precedence law (api > ci > executor > transform > file) with
// last-wins inside a rank (the file lane's upsert semantics).
func TestWinningPropValuesPrecedence(t *testing.T) {
	got := winningPropValues([]model.Property{
		{Key: "k", Value: "file", Source: "file"},
		{Key: "k", Value: "file2", Source: "file"},
		{Key: "k", Value: "exec", Source: "executor"},
		{Key: "k", Value: "ci", Source: "ci"},
		{Key: "other", Value: "", Source: "api"}, // empty never wins
	})
	want := map[string]string{"k": "ci"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("winner[%s] = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["other"]; ok {
		t.Error("an empty value must never win a key")
	}
}
