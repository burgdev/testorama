// Report-settings query tests (report-integration slice 2): the
// per-project default group_by — not-found defaults, upsert roundtrip,
// and the closed-grouper validation that keeps a bogus value a 400
// instead of a 500 from the migration CHECK. DB-backed against a real
// migrated SQLite like the sibling settings tests.
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func TestReportSettingsDefaultAndRoundtrip(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// not-found: zero-value defaults (group_by = suite), not an error
	cfg, aerr := s.GetReportSettings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatalf("get default: %v", aerr)
	}
	if cfg.DefaultGroupBy != "suite" || cfg.ProjectID != "proj" {
		t.Fatalf("default settings: %+v", cfg)
	}

	// PUT roundtrip: set behaviors, read it back
	set, aerr := s.SetReportSettings(ctx, model.DefaultOrgID, "proj", "alice", model.ReportSettings{DefaultGroupBy: "behaviors"})
	if aerr != nil {
		t.Fatalf("set: %v", aerr)
	}
	if set.DefaultGroupBy != "behaviors" || set.UpdatedBy != "alice" || set.UpdatedAt == 0 {
		t.Fatalf("set result: %+v", set)
	}
	got, aerr := s.GetReportSettings(ctx, model.DefaultOrgID, "proj")
	if aerr != nil || got.DefaultGroupBy != "behaviors" || got.UpdatedBy != "alice" {
		t.Fatalf("read back: %+v %v", got, aerr)
	}

	// upsert again (ON CONFLICT path): value changes, row stays single
	if _, aerr := s.SetReportSettings(ctx, model.DefaultOrgID, "proj", "bob", model.ReportSettings{DefaultGroupBy: "file"}); aerr != nil {
		t.Fatalf("upsert: %v", aerr)
	}
	got, _ = s.GetReportSettings(ctx, model.DefaultOrgID, "proj")
	if got.DefaultGroupBy != "file" || got.UpdatedBy != "bob" {
		t.Fatalf("upsert read back: %+v", got)
	}

	// empty value falls back to the suite default (not a validation error)
	if set, aerr = s.SetReportSettings(ctx, model.DefaultOrgID, "proj", "alice", model.ReportSettings{DefaultGroupBy: ""}); aerr != nil {
		t.Fatalf("empty set: %v", aerr)
	}
	if set.DefaultGroupBy != "suite" {
		t.Fatalf("empty did not default to suite: %+v", set)
	}
}

func TestReportSettingsBogusGrouperRejected(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedSettingsProject(t, s)
	ctx := context.Background()

	// a bogus grouper is a client error (400), caught before the DB CHECK
	// constraint turns it into an opaque 500
	_, aerr := s.SetReportSettings(ctx, model.DefaultOrgID, "proj", "alice", model.ReportSettings{DefaultGroupBy: "nonsense"})
	if aerr == nil || aerr.Status != 400 {
		t.Fatalf("bogus grouper not 400: %v", aerr)
	}
	if aerr.Code != "bad-group-by" {
		t.Fatalf("bogus grouper code: %q", aerr.Code)
	}

	// the write never landed — the project still reads the suite default
	got, _ := s.GetReportSettings(ctx, model.DefaultOrgID, "proj")
	if got.DefaultGroupBy != "suite" {
		t.Fatalf("rejected write leaked: %+v", got)
	}

	// each known grouper is accepted; the helper agrees
	for _, g := range []string{"suite", "behaviors", "package", "file"} {
		if !ValidReportGroupBy(g) {
			t.Fatalf("helper rejected known grouper %q", g)
		}
		if _, aerr := s.SetReportSettings(ctx, model.DefaultOrgID, "proj", "alice", model.ReportSettings{DefaultGroupBy: g}); aerr != nil {
			t.Fatalf("known grouper %q rejected: %v", g, aerr)
		}
	}
	if ValidReportGroupBy("nonsense") {
		t.Fatal("helper accepted a bogus grouper")
	}
}
