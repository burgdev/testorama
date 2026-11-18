// Grouping fix tests (openspec fix-dashboards-grouping): the board
// dimension on EVERY groupable widget (B1 — trend/stack/pie answer
// BUCKETS, not the per-run series the groupBy used to silently
// ignore), the label.<kind> dimension on runs surfaces (B2 — label
// values live in the labels join, never testrun_properties; the old
// property-key read answered empty), and the runs-list group_by
// speaking the same resolution.
package query

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedGroupFixture: two runs on im910/elara platforms (as run
// properties) whose latest results carry env labels (real registry
// labels through the v2 tables) — the platform half exercises the
// property path, the env half the labels-join path.
func seedGroupFixture(t *testing.T, s *Service) {
	t.Helper()
	seedDashProject(t, s)
	// a CONFIRMED env label kind (a real project registers its env
	// dimension; defaults carry no env) — the registry row is what makes
	// label.env groupable through the labels join
	if _, aerr := s.UpsertLabelKind(context.Background(), model.DefaultOrgID, "proj", "test",
		model.LabelKind{Kind: "env", DisplayName: "environment", Status: model.LabelKindConfirmed}); aerr != nil {
		t.Fatalf("seed env kind: %v", aerr)
	}
	dashRun(t, s, "g-old", 1000, cnt{p: 8, f: 1, b: 1, known: 1, newF: 1, flaky: 1}, "im910")
	dashRun(t, s, "g-new", 2000, cnt{p: 6, f: 2, b: 0, sk: 2, known: 0, newF: 2, flaky: 3}, "elara")
	dashResult(t, s, "gres-1", "g-old", "failed", "env", "staging")
	dashResult(t, s, "gres-2", "g-new", "passed", "env", "prod")
}

func TestWidgetGroupedModes(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedGroupFixture(t, s)
	ctx := context.Background()

	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "trend", Type: WidgetVerdictTrend, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
		{Ref: "quality", Type: WidgetQualityStack, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
		{Ref: "pie", Type: WidgetVerdictPie, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
		{Ref: "kpi", Type: WidgetKpi, Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "pass_rate", GroupBy: "label.platform"}},
	})
	if aerr != nil {
		t.Fatalf("widget data: %v", aerr)
	}
	byRef := map[string]WidgetDataResult{}
	for _, r := range res {
		byRef[r.Ref] = r
		if r.Error != nil {
			t.Fatalf("%s errored: %s %s", r.Ref, r.Error.Code, r.Error.Message)
		}
	}

	// B1: a grouped trend answers BUCKETS (one per platform value, the
	// counters summed over the group's runs), never the per-run series
	trend, ok := byRef["trend"].Data.(*CountsBarData)
	if !ok {
		t.Fatalf("grouped trend shape: %T (want *CountsBarData)", byRef["trend"].Data)
	}
	if trend.Source != WidgetSourceRuns || trend.GroupBy != "label.platform" || len(trend.Buckets) != 2 {
		t.Fatalf("grouped trend: %+v", trend)
	}
	var totalPassed int64
	for _, b := range trend.Buckets {
		totalPassed += b.Counts.Passed
		if b.TestRuns != 1 {
			t.Fatalf("bucket %s testRuns: %d", b.Key, b.TestRuns)
		}
	}
	if totalPassed != 14 { // 8 + 6
		t.Fatalf("grouped trend summed passed: %d", totalPassed)
	}

	// the quality buckets carry the flaky/known/new sums (the grouped
	// quality stack renders exactly these)
	quality := byRef["quality"].Data.(*CountsBarData)
	var flaky int64
	for _, b := range quality.Buckets {
		flaky += b.Counts.Flaky
	}
	if flaky != 4 || len(quality.Buckets) != 2 {
		t.Fatalf("grouped quality buckets: %+v", quality.Buckets)
	}

	// a grouped pie answers run counts per group value
	pie := byRef["pie"].Data.(*CountsBarData)
	if len(pie.Buckets) != 2 {
		t.Fatalf("grouped pie buckets: %+v", pie.Buckets)
	}
	for _, b := range pie.Buckets {
		if b.TestRuns != 1 {
			t.Fatalf("grouped pie bucket %s: %+v", b.Key, b)
		}
	}

	// a kpi under a board grouping keeps its scalar answer (the latest
	// run's pass rate) — scalars never re-bucket
	kpi, ok := byRef["kpi"].Data.(KpiValue)
	if !ok || kpi.Kpi != "pass_rate" || kpi.TestRunID != "g-new" {
		t.Fatalf("kpi under grouping: %+v", byRef["kpi"].Data)
	}
}

// TestGroupByLabelKind: the label.<kind> dimension groups runs through
// the labels join (each run joins the group of every label value its
// latest results carry) — on the widget surfaces AND the runs list.
func TestGroupByLabelKind(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedGroupFixture(t, s)
	ctx := context.Background()

	// the widget path: counts-bar over runs grouped by label.env
	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "byenv", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.env"}},
		{Ref: "trend", Type: WidgetVerdictTrend, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.env"}},
	})
	if aerr != nil {
		t.Fatalf("widget data: %v", aerr)
	}
	byenv, ok := res[0].Data.(*CountsBarData)
	if !ok || len(byenv.Buckets) != 2 {
		t.Fatalf("counts-bar by label.env: %+v", res[0].Data)
	}
	vals := map[string]int64{}
	for _, b := range byenv.Buckets {
		vals[b.Key] = b.TestRuns
	}
	if vals["staging"] != 1 || vals["prod"] != 1 {
		t.Fatalf("label.env buckets: %+v", byenv.Buckets)
	}
	trend, ok := res[1].Data.(*CountsBarData)
	if !ok || len(trend.Buckets) != 2 {
		t.Fatalf("grouped trend by label.env: %+v", res[1].Data)
	}

	// the runs list path: ?group_by=label.env answers the same groups
	list, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{GroupBy: "label.env", Limit: 100})
	if aerr != nil {
		t.Fatalf("list group_by label.env: %v", aerr)
	}
	if len(list.Groups) != 2 {
		t.Fatalf("list groups: %+v", list.Groups)
	}
	for _, g := range list.Groups {
		if g.Group["label.env"] != "staging" && g.Group["label.env"] != "prod" {
			t.Fatalf("list group value: %+v", g.Group)
		}
	}

	// a multi-key group mixing a label dim and a property dim still
	// answers (the composite key path)
	if _, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{GroupBy: "label.env,label.platform", Limit: 100}); aerr != nil {
		t.Fatalf("mixed multi-key group: %v", aerr)
	}
}

// TestWidgetGroupedUnknownLabelKindFallsBack: a label.* key that is NOT
// a registry kind stays a property read (today's law — the seed's
// label.platform is a run property, not a registry label; grouping by
// it must keep answering).
func TestWidgetGroupedUnknownLabelKindFallsBack(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedGroupFixture(t, s)
	ctx := context.Background()
	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "byplatform", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
	})
	if aerr != nil {
		t.Fatalf("widget data: %v", aerr)
	}
	d := res[0].Data.(*CountsBarData)
	if len(d.Buckets) != 2 {
		t.Fatalf("property fallback buckets: %+v", d.Buckets)
	}
}
