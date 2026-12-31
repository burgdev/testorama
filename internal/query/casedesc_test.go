// casedesc_test.go — the manual surface's red-first suite (openspec
// add-case-descriptions-versions): the pin, the reset-to-latest, the
// tagged revision append (the version label's qualified key), the ONE
// changelog timeline (revisions render through the audit read), and
// the settings-key validation.
package query

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
)

// seedDescCase inserts the project, one case and its aggregate row;
// returns the case id. The case starts description-less (a case that
// never carried a description is the honest zero state).
func seedDescCase(t *testing.T, s *Service) string {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
	caseID := "cdesc1"
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES (?, 'proj', 'hi:h1', 'history-id', 'suite.login', 'login', '', 1)`, caseID); err != nil {
		t.Fatal(err)
	}
	return caseID
}

// seedDescResult lands one result row (+ its optional description and
// labels) on the given run so the reset/tag reads have data.
func seedDescResult(t *testing.T, s *Service, caseID, testRunID string, start, stop int64, description string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO testruns (id, org_id, project_id, lifecycle, created_at) VALUES (?, 'org_00000000000000000000000001', 'proj', 'finished', ?)`,
		testRunID, start); err != nil {
		t.Fatal(err)
	}
	rid := int64(len(testRunID))*1000 + stop%997
	resID := "res_" + testRunID
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
			name, full_name, start_ms, stop_ms, duration_ms, created_at)
		 VALUES (?, ?, 'org_00000000000000000000000001', ?, 'proj', ?, ?, 1, 'passed', 'login', 'suite.login', ?, ?, ?, ?)`,
		rid, resID, testRunID, caseID, testRunID+"-result.json", start, stop, stop-start, start); err != nil {
		t.Fatal(err)
	}
	if description != "" {
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO result_descriptions (result_rid, testrun_id, case_id, description, created_at)
			 VALUES (?, ?, ?, ?, ?)`, rid, testRunID, caseID, description, start); err != nil {
			t.Fatal(err)
		}
	}
}

func setProjectSetting(t *testing.T, s *Service, key string, value any) {
	t.Helper()
	raw, _ := json.Marshal(value)
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by)
		 VALUES ('proj', ?, ?, 1, 'test')
		 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`,
		key, string(raw)); err != nil {
		t.Fatal(err)
	}
}

// THE PIN: a manual edit writes the description, sets the pin, appends
// revision 1 (tagged when the version label is configured), and lands
// in the ONE changelog timeline through its audit row.
func TestSetCaseDescriptionPinsAndRevises(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	setProjectSetting(t, s, model.CaseVersionLabelKey, "property:app_version")
	seedDescResult(t, s, caseID, "run-1", 1700000000000, 1700000001000, "Auto description")
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-1', 'app_version', '2.4.1', 'file')`); err != nil {
		t.Fatal(err)
	}

	rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:alice", "Manual edit")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Number != 1 || rev.Kind != model.CaseRevisionDescription {
		t.Fatalf("revision = %+v, want number 1 kind description", rev)
	}
	// THE TAG CAPTURE (property scope): the run property of the case's
	// latest result rides the revision beside its increment.
	if rev.Tag != "2.4.1" {
		t.Fatalf("revision tag = %q, want 2.4.1 (property:app_version of the latest result's run)", rev.Tag)
	}
	if !strings.HasPrefix(rev.ID, "crev_") {
		t.Fatalf("revision id %q does not follow the crev_ entity-prefix law", rev.ID)
	}

	view, aerr := s.CaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID)
	if aerr != nil {
		t.Fatalf("CaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if !view.Pinned || view.Description != "Manual edit" {
		t.Fatalf("view after edit = %+v, want pinned manual description", view)
	}

	// The ONE timeline: the changelog (Activity) renders the edit
	// through its audit row — revision id, number, tag carried.
	entries, total, aerr := s.CaseChangelog(context.Background(), "org_00000000000000000000000001", "proj", caseID, 20, 0)
	if aerr != nil {
		t.Fatalf("CaseChangelog: %d %s", aerr.Status, aerr.Message)
	}
	if total != 1 || len(entries) != 1 || entries[0].Action != model.AuditCaseDescriptionEdit {
		t.Fatalf("changelog = %d %+v, want the one description-edit audit row", total, entries)
	}
	if !strings.Contains(string(entries[0].After), `"tag":"2.4.1"`) ||
		!strings.Contains(string(entries[0].After), `"number":1`) {
		t.Fatalf("audit row does not join the revision tag/number: %s", entries[0].After)
	}
}

// THE TAG CAPTURE (label scope): label:<kind> reads the case's latest
// result's labels.
func TestRevisionTagFromLabel(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	setProjectSetting(t, s, model.CaseVersionLabelKey, "label:epic")
	seedDescResult(t, s, caseID, "run-1", 1700000000000, 1700000001000, "")
	// Label rows through the storage-v2 dictionary.
	ctx := context.Background()
	var lvID int64
	if err := s.db.Write.QueryRowContext(ctx, s.db.Rebind(
		`INSERT INTO label_values (project_id, kind, value) VALUES ('proj', 'epic', 'Checkout')
		 RETURNING id`)).Scan(&lvID); err != nil {
		t.Skipf("RETURNING unsupported: %v", err)
	}
	var rid int64
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT rid FROM test_results WHERE case_id = ?`, caseID).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)`, rid, lvID); err != nil {
		t.Fatal(err)
	}
	rev, aerr := s.SetCaseDescription(ctx, "org_00000000000000000000000001", "proj", caseID, "user:bob", "Edit")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Tag != "Checkout" {
		t.Fatalf("revision tag = %q, want Checkout (label:epic of the latest result)", rev.Tag)
	}
}

// THE RESET: un-pins and re-syncs from the case's newest result by
// result time; the pin revision records it.
func TestResetCaseDescriptionResyncs(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescResult(t, s, caseID, "run-old", 1700000000000, 1700000001000, "Old run description")
	seedDescResult(t, s, caseID, "run-new", 1700000100000, 1700000100500, "New run description")

	if _, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:alice", "Manual edit"); aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	view, rev, aerr := s.ResetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:alice")
	if aerr != nil {
		t.Fatalf("ResetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if view.Pinned {
		t.Fatal("reset did not clear the pin")
	}
	if view.Description != "New run description" {
		t.Fatalf("reset description = %q, want the newest result's %q", view.Description, "New run description")
	}
	if view.SourceAt != 1700000100500 {
		t.Fatalf("reset sourceAt = %d, want 1700000100500", view.SourceAt)
	}
	if rev.Kind != model.CaseRevisionPin {
		t.Fatalf("reset revision kind = %q, want pin", rev.Kind)
	}
	// Numbers increment per case: edit=1, reset=2.
	revs, total, aerr := s.ListCaseRevisions(context.Background(), "org_00000000000000000000000001", "proj", caseID, 20, 0)
	if aerr != nil || total != 2 {
		t.Fatalf("revisions = %d %+v (aerr %v), want 2", total, revs, aerr)
	}
	if revs[0].Number != 2 || revs[1].Number != 1 {
		t.Fatalf("revision numbers = %d,%d, want 2,1 newest-first", revs[0].Number, revs[1].Number)
	}
}

// Bounds: the honest 400 over the cap; unknown/other-project cases 404.
func TestSetCaseDescriptionBounds(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	if _, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "u", strings.Repeat("x", model.MaxCaseDescriptionBytes+1)); aerr == nil || aerr.Status != 400 {
		t.Fatalf("over-cap description = %v, want 400", aerr)
	}
	if _, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", "nope", "u", "x"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unknown case = %v, want 404", aerr)
	}
}

// The settings key: ""/label:<k>/property:<k> pass; junk 400s.
func TestCaseVersionLabelSettingValidation(t *testing.T) {
	for _, ok := range []string{`""`, `"label:epic"`, `"property:app_version"`} {
		if aerr := validateSettingValue(model.CaseVersionLabelKey, json.RawMessage(ok)); aerr != nil {
			t.Fatalf("%s should validate: %s", ok, aerr.Message)
		}
	}
	for _, bad := range []string{`"epic"`, `"label:"`, `"property:"`, `"foo:bar"`, `"label:bad kind!"`, `123`} {
		if aerr := validateSettingValue(model.CaseVersionLabelKey, json.RawMessage(bad)); aerr == nil {
			t.Fatalf("%s should be rejected", bad)
		}
	}
}

// ParseCaseVersionKey round-trips the qualified forms.
func TestCaseVersionKeyParse(t *testing.T) {
	v, err := model.ParseCaseVersionKey("label:epic")
	if err != nil || v.Scope != "label" || v.Key != "epic" || v.String() != "label:epic" {
		t.Fatalf("label parse = %+v %v", v, err)
	}
	v, err = model.ParseCaseVersionKey("  ")
	if err != nil || !v.Off() {
		t.Fatalf("blank parse = %+v %v, want off", v, err)
	}
	if _, err := model.ParseCaseVersionKey("label:no spaces allowed!"); err == nil {
		t.Fatal("invalid kind shape should fail")
	}
}

// REVIEW FIX 6 (throwaway-run proven): the global plane. The config
// writer stores PLAIN strings — the JSON-only decode read every stored
// global cases.version_label as off. The test writes through the REAL
// config.Settings.Set, then proves the revision tag captures the run
// property.
func TestCaseVersionLabelGlobalPlaneTakesEffect(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescResult(t, s, caseID, "run-g1", 1700000000000, 1700000001000, "Auto")
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-g1', 'app_version', '3.1.0', 'file')`); err != nil {
		t.Fatal(err)
	}
	// The global writer: config.Settings.Set stores the PLAIN string.
	cs := config.NewSettings(s.db, nil)
	if _, err := cs.Set(context.Background(), model.CaseVersionLabelKey, "property:app_version", false, "test", ""); err != nil {
		t.Fatalf("config settings set: %v", err)
	}
	// No project row: the global plane must resolve.
	rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:g", "Manual")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Tag != "3.1.0" {
		t.Fatalf("global-plane tag = %q, want 3.1.0 (the plain-stored setting never took effect before fix 6)", rev.Tag)
	}
}

// REVIEW FIX 8: the hidden-run law — results of hidden runs never drive
// the reset source or the version tag (hiddenRunPred/hiddenResultPred
// everywhere else).
func TestResetAndTagIgnoreHiddenRuns(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	// An OLD hidden run carrying a description + a label + a property.
	seedDescResult(t, s, caseID, "run-hidden", 1700000000000, 1700000001000, "From the hidden run")
	if _, err := s.db.Write.ExecContext(context.Background(),
		`UPDATE testruns SET hidden = 1 WHERE id = 'run-hidden'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-hidden', 'app_version', '0.1.0', 'file')`); err != nil {
		t.Fatal(err)
	}
	// A VISIBLE newer run with no description.
	seedDescResult(t, s, caseID, "run-visible", 1700000900000, 1700000901000, "")

	setProjectSetting(t, s, model.CaseVersionLabelKey, "property:app_version")
	rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:h", "Manual")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Tag == "0.1.0" {
		t.Fatalf("the hidden run's property drove the version tag (fix 8): %q", rev.Tag)
	}
	view, _, aerr := s.ResetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:h")
	if aerr != nil {
		t.Fatalf("ResetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if view.Description == "From the hidden run" {
		t.Fatalf("the hidden run's description drove the reset source (fix 8): %q", view.Description)
	}
	if view.SourceAt != 1700000901000 {
		t.Fatalf("reset sourceAt = %d, want the visible run's time %d", view.SourceAt, 1700000901000)
	}
}

// --- the effective version label (openspec effective-version-label) -------------
//
// The resolver (caseVersionLabelTx) answers the revision's tag AND the
// project's effective read: C1 to C5 pin its answer through the read
// (Service.CaseVersionLabel) and through the revision a manual edit
// writes next, so the read can never state a label the server does not
// apply.

// seedDescTagSources lands one visible result whose run carries the
// property app_version=3.1.0 and, on the result, the label epic=Checkout:
// the two address spaces a qualified key reads (property: | label:).
func seedDescTagSources(t *testing.T, s *Service, caseID string) {
	t.Helper()
	seedDescResult(t, s, caseID, "run-tag", 1700000000000, 1700000001000, "")
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('run-tag', 'app_version', '3.1.0', 'file')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO label_values (project_id, kind, value) VALUES ('proj', 'epic', 'Checkout')`); err != nil {
		t.Fatal(err)
	}
	var lvID, rid int64
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT id FROM label_values WHERE project_id = 'proj' AND kind = 'epic' AND value = 'Checkout'`).Scan(&lvID); err != nil {
		t.Fatal(err)
	}
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT rid FROM test_results WHERE case_id = ?`, caseID).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)`, rid, lvID); err != nil {
		t.Fatal(err)
	}
}

// setInstanceSetting writes the instance's row of the label's name as the
// storage holds it: the stored text (plain or JSON-quoted) and the flag.
func setInstanceSetting(t *testing.T, s *Service, stored string, secret bool) {
	t.Helper()
	flag := 0
	if secret {
		flag = 1
	}
	if _, err := s.db.Write.ExecContext(context.Background(),
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, ?, ?, 1, 'test')
		 ON CONFLICT(name) DO UPDATE SET value = excluded.value, secret = excluded.secret`,
		model.CaseVersionLabelKey, stored, flag); err != nil {
		t.Fatal(err)
	}
}

// readCaseVersionLabel is the project's effective read of the label.
func readCaseVersionLabel(t *testing.T, s *Service) CaseVersionLabelView {
	t.Helper()
	v, aerr := s.CaseVersionLabel(context.Background(), "proj")
	if aerr != nil {
		t.Fatalf("CaseVersionLabel: %d %s", aerr.Status, aerr.Message)
	}
	return v
}

// labelValue renders the view's value as the tables spell it: the
// string, or nil for the null of a flagged row.
func labelValue(v CaseVersionLabelView) any {
	if v.Value == nil {
		return nil
	}
	return *v.Value
}

// C1: the resolver's answer for every line of F1's table, an instance row
// stored plain and stored JSON-quoted alike; and in each case a revision
// written next carries the tag that answer implies. Mutants: the project's
// "" taken as no row (the project's off lines keep an instance row
// standing, so a fall-through would answer it); the read given its own
// walk that skips the JSON-quoted form.
func TestCaseVersionLabelResolverTable(t *testing.T) {
	const noRow = "\x00no row"
	cases := []struct {
		name       string
		project    any    // nil: no project row; else the value setProjectSetting stores (JSON)
		instance   string // noRow: no instance row; else the stored text
		secret     bool
		wantValue  any // the string, or nil for null
		wantSource string
		wantTag    string
	}{
		{"the project's label kind", "label:epic", noRow, false, "label:epic", "project", "Checkout"},
		{"the project's property", "property:app_version", noRow, false, "property:app_version", "project", "3.1.0"},
		{"the project's off over an instance key", "", "label:epic", false, "", "project", ""},
		{"the project's text that is no key over an instance key", "not a key", "label:epic", false, "", "project", ""},
		{"the instance's key, stored plain", nil, "property:app_version", false, "property:app_version", "global", "3.1.0"},
		{"the instance's key, stored JSON-quoted", nil, `"label:epic"`, false, "label:epic", "global", "Checkout"},
		{"the instance's empty row", nil, `""`, false, "", "global", ""},
		{"the instance's text that is no key", nil, "not a key", false, "", "global", ""},
		{"the instance's flagged row over a text that is no key", nil, "not a key", true, "", "global", ""},
		{"the instance's flagged row over a key", nil, "property:app_version", true, nil, "global", "3.1.0"},
		{"no row on either plane", nil, noRow, false, "", "default", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newReqTestService(t)
			caseID := seedDescCase(t, s)
			seedDescTagSources(t, s, caseID)
			if tc.project != nil {
				setProjectSetting(t, s, model.CaseVersionLabelKey, tc.project)
			}
			if tc.instance != noRow {
				setInstanceSetting(t, s, tc.instance, tc.secret)
			}
			v := readCaseVersionLabel(t, s)
			if got := labelValue(v); got != tc.wantValue || v.Source != tc.wantSource {
				t.Fatalf("CaseVersionLabel = {%v %s}, want {%v %s}", got, v.Source, tc.wantValue, tc.wantSource)
			}
			rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:t", "Manual")
			if aerr != nil {
				t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
			}
			if rev.Tag != tc.wantTag {
				t.Fatalf("revision tag = %q, want %q (the tag the answer implies)", rev.Tag, tc.wantTag)
			}
		})
	}
}

// C2: a user preference and a space row named cases.version_label move
// nothing: the label asks two planes, never the list's. Mutant: the key
// added to overlappingKeys and the read taken from the list (the user's
// row would answer first).
func TestCaseVersionLabelIgnoresUserAndSpaceRows(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescTagSources(t, s, caseID)
	ctx := context.Background()
	// The caller's preference: an open store that accepts the name.
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO user_prefs (principal, key, value, updated_at, updated_by) VALUES ('user:x', ?, '"property:pref"', 1, 'test')`,
		model.CaseVersionLabelKey); err != nil {
		t.Fatal(err)
	}
	// The project's space: a space row of the same name.
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO spaces (id, name, created_at) VALUES ('spc_00000000000000000000000001', 'A space', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`UPDATE projects SET space_id = 'spc_00000000000000000000000001' WHERE id = 'proj'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO space_settings (space_id, key, value, updated_at, updated_by) VALUES ('spc_00000000000000000000000001', ?, '"label:space"', 1, 'test')`,
		model.CaseVersionLabelKey); err != nil {
		t.Fatal(err)
	}
	setInstanceSetting(t, s, "property:app_version", false)
	v := readCaseVersionLabel(t, s)
	if labelValue(v) != "property:app_version" || v.Source != "global" {
		t.Fatalf("CaseVersionLabel = {%v %s}, want {property:app_version global}: a user or space row of the name moved it",
			labelValue(v), v.Source)
	}
	rev, aerr := s.SetCaseDescription(ctx, "org_00000000000000000000000001", "proj", caseID, "user:x", "Manual")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Tag != "3.1.0" {
		t.Fatalf("revision tag = %q, want 3.1.0 (the instance's key, never the preference's)", rev.Tag)
	}
}

// C3: an instance row holding a marker text that is no key answers "",
// global; the marker is nowhere in the body. Mutant: the stored text sent
// when the parse fails.
func TestCaseVersionLabelInstanceTextThatIsNoKeyIsOff(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescTagSources(t, s, caseID)
	const marker = "marker-not-a-version-key"
	setInstanceSetting(t, s, marker, false)
	v := readCaseVersionLabel(t, s)
	if labelValue(v) != "" || v.Source != "global" {
		t.Fatalf("CaseVersionLabel = {%v %s}, want {\"\" global}: a text that is no key reads as off", labelValue(v), v.Source)
	}
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), marker) {
		t.Fatalf("the stored text reached the body: %s", body)
	}
	rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:t", "Manual")
	if aerr != nil {
		t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
	}
	if rev.Tag != "" {
		t.Fatalf("revision tag = %q, want untagged (the row is no key)", rev.Tag)
	}
}

// C4: a secret row answers null, global, its key nowhere in the body, the
// revision tagged; the same row with a text that is no key answers "",
// global, the text nowhere, the revision untagged. Mutants: the flag not
// read; a flagged text that is no key answered null.
func TestCaseVersionLabelSecretRowIsNotStated(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescTagSources(t, s, caseID)
	ctx := context.Background()
	edit := func(text string) *CaseRevisionItem {
		t.Helper()
		rev, aerr := s.SetCaseDescription(ctx, "org_00000000000000000000000001", "proj", caseID, "user:t", text)
		if aerr != nil {
			t.Fatalf("SetCaseDescription: %d %s", aerr.Status, aerr.Message)
		}
		return rev
	}
	setInstanceSetting(t, s, "property:app_version", true)
	v := readCaseVersionLabel(t, s)
	if v.Value != nil || v.Source != "global" {
		t.Fatalf("CaseVersionLabel = {%v %s}, want {null global}: a flagged row is write-only", labelValue(v), v.Source)
	}
	body, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "app_version") {
		t.Fatalf("the flagged row's key reached the body: %s", body)
	}
	if rev := edit("Manual"); rev.Tag != "3.1.0" {
		t.Fatalf("revision tag = %q, want 3.1.0 (the flagged row's key still tags the revision)", rev.Tag)
	}
	// The same flag over a text that is no key: the parse comes first —
	// off, its text nowhere, the revision untagged.
	const marker = "flagged-marker-not-a-key"
	setInstanceSetting(t, s, marker, true)
	v = readCaseVersionLabel(t, s)
	if labelValue(v) != "" || v.Source != "global" {
		t.Fatalf("CaseVersionLabel = {%v %s}, want {\"\" global}: a flagged text that is no key is off", labelValue(v), v.Source)
	}
	body, _ = json.Marshal(v)
	if strings.Contains(string(body), marker) {
		t.Fatalf("the flagged text reached the body: %s", body)
	}
	if rev := edit("Manual again"); rev.Tag != "" {
		t.Fatalf("revision tag = %q, want untagged (a flagged text that is no key is off)", rev.Tag)
	}
}

// C5: a project string that is no key answers "", project; the edit
// succeeds. Mutant: the parse error returned (the read would fail and
// the edit with it).
func TestCaseVersionLabelProjectTextThatIsNoKeyIsOff(t *testing.T) {
	s := newReqTestService(t)
	caseID := seedDescCase(t, s)
	seedDescTagSources(t, s, caseID)
	setInstanceSetting(t, s, "label:epic", false) // a fall-through would answer it
	setProjectSetting(t, s, model.CaseVersionLabelKey, "not a key")
	v := readCaseVersionLabel(t, s)
	if labelValue(v) != "" || v.Source != "project" {
		t.Fatalf("CaseVersionLabel = {%v %s}, want {\"\" project}: a corrupt project value is the project's off", labelValue(v), v.Source)
	}
	rev, aerr := s.SetCaseDescription(context.Background(), "org_00000000000000000000000001", "proj", caseID, "user:t", "Manual")
	if aerr != nil {
		t.Fatalf("SetCaseDescription on a corrupt project value: %d %s (the edit must succeed)", aerr.Status, aerr.Message)
	}
	if rev.Tag != "" {
		t.Fatalf("revision tag = %q, want untagged (the project's corrupt value is off)", rev.Tag)
	}
}
