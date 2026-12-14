package query

// fix-group-by-milestone-500: the milestone family (milestone,
// milestone.status, milestone.isnull) filters but is no column; as a
// group_by level it answered 500 (or, for milestone.isnull, raw ids under
// a boolean's name). runGroupsCore now refuses every built-in whose kind
// is not an allow-listed column kind with 400 bad-group-by naming the key.
//
// The pins P1-P7 (design 4), both surfaces (the testruns list and a runs
// counts-bar in the widget batch), both engines (SQLite; Postgres through
// bootBadgePG, the loud skip without docker).

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedGroupByRefusalFixture: the cte-join fixture plus one open milestone
// v1.0 assigned to cj-a, the run property milestone.note on cj-c, and
// build.order (7, 8, 7) on the three testruns carrying build.name.
func seedGroupByRefusalFixture(t *testing.T, s *Service) {
	t.Helper()
	seedCteJoinFixture(t, s)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO milestones (id, org_id, project_id, name, created_at, updated_at)
		VALUES ('mst-refusal', ?, 'proj', 'v1.0', 1, 1)`, model.DefaultOrgID)
	must(`UPDATE testruns SET milestone_id = 'mst-refusal', milestone_source = 'manual' WHERE id = 'cj-a'`)
	must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('cj-c', 'milestone.note', 'late', 'file')`)
	for id, v := range map[string]string{"cj-a": "7", "cj-b": "8", "cj-d": "7"} {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'build.order', ?, 'file')`, id, v)
	}
}

// refusalList answers the list's groups as {joined group values: testruns}.
func refusalList(t *testing.T, s *Service, groupBy, filter string) map[string]int64 {
	t.Helper()
	list, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "proj",
		ListOpts{GroupBy: groupBy, Filter: filter, Limit: 100})
	if aerr != nil {
		t.Fatalf("list group_by=%q filter=%q: %d %s %s", groupBy, filter, aerr.Status, aerr.Code, aerr.Message)
	}
	keys := strings.Split(groupBy, ",")
	got := map[string]int64{}
	for _, g := range list.Groups {
		vals := make([]string, 0, len(keys))
		for _, k := range keys {
			vals = append(vals, g.Group[k])
		}
		got[strings.Join(vals, " · ")] = g.TestRuns
	}
	return got
}

// refusalWant checks a group map against the wanted one.
func refusalWant(t *testing.T, what string, got, want map[string]int64) {
	t.Helper()
	if !equalGroupCounts(got, want) {
		t.Fatalf("%s:\n got %v\nwant %v", what, got, want)
	}
}

// refusedBoth asserts both surfaces answer 400 bad-group-by naming key.
func refusedBoth(t *testing.T, s *Service, groupBy, key string) {
	t.Helper()
	ctx := context.Background()
	_, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{GroupBy: groupBy, Limit: 100})
	if aerr == nil || aerr.Status != 400 || aerr.Code != "bad-group-by" || !strings.Contains(aerr.Message, `"`+key+`"`) {
		t.Fatalf("list group_by=%q: want 400 bad-group-by naming %q, got %+v", groupBy, key, aerr)
	}
	res, werr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "bar", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: groupBy}},
	})
	if werr != nil {
		t.Fatalf("widget group_by=%q: the batch failed whole: %d %s %s", groupBy, werr.Status, werr.Code, werr.Message)
	}
	if res[0].Error == nil || res[0].Error.Code != "bad-group-by" || !strings.Contains(res[0].Error.Message, `"`+key+`"`) {
		t.Fatalf("widget group_by=%q: want error bad-group-by naming %q, got %+v", groupBy, key, res[0])
	}
}

func checkGroupByRefusal(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()

	t.Run("P1 milestone refused on both surfaces", func(t *testing.T) {
		refusedBoth(t, s, "milestone", "milestone")
	})
	t.Run("P2 the siblings and the composed keys", func(t *testing.T) {
		refusedBoth(t, s, "milestone.status", "milestone.status")
		refusedBoth(t, s, "milestone.isnull", "milestone.isnull")
		refusedBoth(t, s, "verdict,milestone", "milestone")
		refusedBoth(t, s, "milestone,verdict", "milestone")
	})
	t.Run("P3 a batch with one refused widget", func(t *testing.T) {
		res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
			{Ref: "good", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "verdict"}},
			{Ref: "bad", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "milestone"}},
		})
		if aerr != nil {
			t.Fatalf("batch: %d %s %s", aerr.Status, aerr.Code, aerr.Message)
		}
		if res[0].Error != nil {
			t.Fatalf("the verdict widget errored: %+v", res[0].Error)
		}
		bar, ok := res[0].Data.(*CountsBarData)
		if !ok || len(bar.Buckets) != 2 {
			t.Fatalf("the verdict widget's buckets: %#v", res[0].Data)
		}
		if res[1].Error == nil || res[1].Error.Code != "bad-group-by" {
			t.Fatalf("the milestone widget: want error bad-group-by, got %+v", res[1])
		}
	})
	t.Run("P4 every column kind and the aliases still group", func(t *testing.T) {
		refusalWant(t, "verdict", refusalList(t, s, "verdict", ""), map[string]int64{"failed": 2, "passed": 2})
		refusalWant(t, "lifecycle", refusalList(t, s, "lifecycle", ""), map[string]int64{"finished": 4})
		refusalWant(t, "external_ref (kString)", refusalList(t, s, "external_ref", ""),
			map[string]int64{"ref-cj-a": 1, "ref-cj-b": 1, "ref-cj-c": 1, "ref-cj-d": 1})
		refusalWant(t, "created (kDateMs)", refusalList(t, s, "created", ""),
			map[string]int64{"1000": 1, "2000": 1, "3000": 1, "4000": 1})
		refusalWant(t, "total (kNumber)", refusalList(t, s, "total", ""), map[string]int64{"6": 4})
		refusalWant(t, "build_name", refusalList(t, s, "build_name", ""), map[string]int64{"b1": 2, "b2": 1, "": 1})
		refusalWant(t, "build_order", refusalList(t, s, "build_order", ""), map[string]int64{"7": 2, "8": 1, "": 1})
	})
	t.Run("P5 a property named milestone.note still groups", func(t *testing.T) {
		refusalWant(t, "milestone.note", refusalList(t, s, "milestone.note", ""), map[string]int64{"late": 1, "": 3})
	})
	t.Run("P6 the filters keep working", func(t *testing.T) {
		refusalWant(t, "isnull==true", refusalList(t, s, "verdict", "milestone.isnull==true"),
			map[string]int64{"failed": 1, "passed": 2})
		refusalWant(t, "milestone==v1.0 lifecycle", refusalList(t, s, "lifecycle", "milestone==v1.0"),
			map[string]int64{"finished": 1})
		refusalWant(t, "milestone==v1.0 verdict", refusalList(t, s, "verdict", "milestone==v1.0"),
			map[string]int64{"failed": 1})
		refusalWant(t, "milestone==@current", refusalList(t, s, "verdict", "milestone==@current"),
			map[string]int64{"failed": 1})
		refusalWant(t, "milestone.status==open", refusalList(t, s, "lifecycle", "milestone.status==open"),
			map[string]int64{"finished": 1})
		refusalWant(t, "milestone.status==released", refusalList(t, s, "lifecycle", "milestone.status==released"),
			map[string]int64{})
		list, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: "milestone==v1.0", Limit: 100})
		if aerr != nil || len(list.Items) != 1 {
			t.Fatalf("ungrouped milestone==v1.0: %+v %+v", list, aerr)
		}
	})
	t.Run("P7 the fourth-key and empty-key refusals", func(t *testing.T) {
		_, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj",
			ListOpts{GroupBy: "verdict,lifecycle,external_ref,id", Limit: 100})
		if aerr == nil || aerr.Status != 400 || !strings.Contains(aerr.Message, "at most 3") {
			t.Fatalf("four keys: %+v", aerr)
		}
		_, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{GroupBy: "verdict,,lifecycle", Limit: 100})
		if aerr == nil || aerr.Status != 400 || !strings.Contains(aerr.Message, "empty group_by key") {
			t.Fatalf("empty key: %+v", aerr)
		}
	})
}

// checkGroupByBool registers a synthetic kBool built-in (the registry has
// none), groups by it, and removes it by defer. The callers are top-level
// tests that neither they nor their subtests mark t.Parallel:
// testRunFields is the package map every parallel test reads.
func checkGroupByBool(t *testing.T, s *Service) {
	t.Helper()
	testRunFields["synthbool"] = fieldDef{expr: "(CASE WHEN l.cnt_failed > 0 THEN 1 ELSE 0 END)", kind: kBool}
	defer delete(testRunFields, "synthbool")
	refusalWant(t, "kBool built-in", refusalList(t, s, "synthbool", ""), map[string]int64{"1": 4})
}

func TestGroupByRefusal(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedGroupByRefusalFixture(t, s)
	checkGroupByRefusal(t, s)
}

// TestGroupByRefusalBool: NOT parallel (see checkGroupByBool).
func TestGroupByRefusalBool(t *testing.T) {
	s := newDashTestService(t)
	seedGroupByRefusalFixture(t, s)
	checkGroupByBool(t, s)
}

func TestGroupByRefusalPostgres(t *testing.T) {
	s := bootBadgePG(t)
	seedGroupByRefusalFixture(t, s)
	checkGroupByRefusal(t, s)
	checkGroupByBool(t, s)
}
