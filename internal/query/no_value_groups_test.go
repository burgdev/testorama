package query

// add-no-value-groups — the no value group at the property and label
// levels, the empty compare on every property kind, the derived route and
// the widget batch's band reservation. The pins P1 to P8, P15 to P17
// (API legs), P18 (API leg), P19 and P20 of the change's design 4, on
// both engines: SQLite and Postgres (the loud skip without docker). Each
// pin names its mutant in the comment above it.

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// nvRun is one fixture testrun: its verdict, its external ref ("-" = NULL),
// its run properties, the label values on its LATEST result, the label
// values on a NON-latest result, and its derived rows.
type nvRun struct {
	id, verdict, ref string
	props            [][2]string
	labels, oldLabel []string
	derived          [][2]string
}

var nvRID int64 = 100

// seedNV writes one project's fixture.
func seedNV(t *testing.T, s *Service, project string, runs []nvRun) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", project, err)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, project, project)
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, project, "test",
		model.LabelKind{Kind: "env", DisplayName: "environment", Status: model.LabelKindConfirmed}); aerr != nil {
		t.Fatalf("seed env kind: %v", aerr)
	}
	result := func(run nvRun, latest int, labels []string) {
		nvRID++
		rid := nvRID
		resID := fmt.Sprintf("nvres-%d", rid)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
			VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, "case-"+resID, project, "sk-"+resID, "fn-"+resID, "n-"+resID, run.id)
		must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, name, full_name, created_at)
			VALUES (?, ?, ?, ?, ?, 'f.json', 1, ?, ?, ?, ?, 1)`, rid, resID, run.id, project, "case-"+resID, run.verdict, latest, "n-"+resID, "fn-"+resID)
		for i, v := range labels {
			must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (?, ?, 'env', ?, 0)`, rid*10+int64(i), resID, v)
		}
	}
	for i, r := range runs {
		created := int64(1000 * (i + 1))
		var ref any = "ref-" + r.id
		if r.ref == "-" {
			ref = nil
		} else if r.ref != "" {
			ref = r.ref
		}
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
			cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails)
			VALUES (?, ?, ?, 'finished', ?, ?, ?, ?, 5, 1, 0, 0, 0, 6, 0, 0, 0)`,
			r.id, project, ref, "title-"+r.id, r.verdict, created, created)
		for _, kv := range r.props {
			var num any // the write-time numeric projection
			if n, ok := model.PropNumValue(kv[1]); ok {
				num = n
			}
			must(`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value) VALUES (?, ?, ?, 'file', ?)`, r.id, kv[0], kv[1], num)
		}
		for _, kv := range r.derived {
			must(`INSERT INTO testrun_derived (testrun_id, key, value, num_value) VALUES (?, ?, ?, ?)`, r.id, kv[0], kv[1], nil)
		}
		if len(r.labels) > 0 {
			result(r, 1, r.labels)
		}
		if len(r.oldLabel) > 0 {
			result(r, 0, r.oldLabel)
		}
	}
}

// nvGroup is one answered group: its values in the grouping's order.
type nvGroup struct {
	vals string // joined with " · "
	n    int64
}

func nvList(t *testing.T, s *Service, project, keys string) []nvGroup {
	t.Helper()
	list, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, project, ListOpts{GroupBy: keys, Limit: 100})
	if aerr != nil {
		t.Fatalf("list group_by=%q: %d %s %s", keys, aerr.Status, aerr.Code, aerr.Message)
	}
	var out []nvGroup
	for _, g := range list.Groups {
		vals := make([]string, 0, 3)
		for _, k := range strings.Split(keys, ",") {
			vals = append(vals, g.Group[k])
		}
		out = append(out, nvGroup{strings.Join(vals, " · "), g.TestRuns})
	}
	return out
}

func nvSum(gs []nvGroup) (n int64) {
	for _, g := range gs {
		n += g.n
	}
	return n
}

func nvCounts(gs []nvGroup) map[string]int64 {
	m := map[string]int64{}
	for _, g := range gs {
		m[g.vals] = g.n
	}
	return m
}

// nvBuckets answers the widget batch's buckets under a window limit.
func nvBuckets(t *testing.T, s *Service, project, keys string, limit int) []nvGroup {
	t.Helper()
	res, aerr := s.WidgetData(context.Background(), model.DefaultOrgID, project, []WidgetDataQuery{
		{Ref: "bar", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: keys, Window: WidgetWindow{Limit: limit}}},
	})
	if aerr != nil || res[0].Error != nil {
		t.Fatalf("widget group_by=%q: %v %v", keys, aerr, res[0].Error)
	}
	var out []nvGroup
	for _, b := range res[0].Data.(*CountsBarData).Buckets {
		out = append(out, nvGroup{b.Key, b.TestRuns})
	}
	return out
}

func nvIDs(t *testing.T, s *Service, project, filter string) []string {
	t.Helper()
	list, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, project, ListOpts{Filter: filter, Limit: 100, Order: []string{"id"}})
	if aerr != nil {
		t.Fatalf("list filter=%q: %d %s %s", filter, aerr.Status, aerr.Code, aerr.Message)
	}
	ids := []string{}
	for _, it := range list.Items {
		ids = append(ids, it.ID)
	}
	return ids
}

func nvEq(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s:\n got %v\nwant %v", what, got, want)
	}
}

func p(kv ...string) [][2]string {
	var out [][2]string
	for i := 0; i+1 < len(kv); i += 2 {
		out = append(out, [2]string{kv[i], kv[i+1]})
	}
	return out
}

func seedNVAll(t *testing.T, s *Service) {
	t.Helper()
	// nva: the law table (seven testruns of six results each).
	seedNV(t, s, "nva", []nvRun{
		{id: "a", verdict: "failed", props: p("PLATFORM", "im910", "env.os", "linux"), labels: []string{"staging"}},
		{id: "b", verdict: "failed", props: p("PLATFORM", "elara", "env.os", "linux"), labels: []string{"prod"}},
		{id: "c", verdict: "passed"},
		{id: "d", verdict: "passed", props: p("PLATFORM", "im910")},
		{id: "e", verdict: "passed", props: p("PLATFORM", "")},            // a stored empty value
		{id: "g", verdict: "passed", oldLabel: []string{"old"}},           // the kind only on a non-latest result
		{id: "h", verdict: "passed", labels: []string{"staging", "prod"}}, // two values on the latest result
	})
	// nvb: the band limit (twelve testruns, four valued bands, two valueless).
	var b []nvRun
	for i, n := range []int{4, 3, 2, 1} {
		for j := 0; j < n; j++ {
			b = append(b, nvRun{id: fmt.Sprintf("b%d-%d", i, j), verdict: "passed", props: p("PLATFORM", fmt.Sprintf("p%d", i))})
		}
	}
	b = append(b, nvRun{id: "bn1", verdict: "passed"}, nvRun{id: "bn2", verdict: "passed"})
	seedNV(t, s, "nvb", b)
	// nvc: the parent's rank (design P16).
	var c []nvRun
	for j := 0; j < 10; j++ {
		c = append(c, nvRun{id: fmt.Sprintf("l%d", j), verdict: "passed", props: p("PLATFORM", "linux")})
	}
	c = append(c,
		nvRun{id: "m1", verdict: "passed", props: p("PLATFORM", "mac", "env.os", "x")},
		nvRun{id: "m2", verdict: "passed", props: p("PLATFORM", "mac", "env.os", "x")},
		nvRun{id: "n1", verdict: "passed"})
	seedNV(t, s, "nvc", c)
	// nvd: the typed empty compare (build.order, a confirmed int key).
	seedNV(t, s, "nvd", []nvRun{
		{id: "r1", verdict: "passed", props: p("build.order", "7.0", "retries", "3")},
		{id: "r2", verdict: "passed", props: p("build.order", "", "retries", "")},
		{id: "r3", verdict: "passed"},
	})
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO property_keys (project_id, key, parent_key, type, status, updated_at) VALUES ('nvd', 'retries', '', 'int', 'confirmed', 1)`)); err != nil {
		t.Fatal(err)
	}
	// nve: a nullable column (external_ref).
	seedNV(t, s, "nve", []nvRun{
		{id: "e1", verdict: "passed", ref: "r-a"}, {id: "e2", verdict: "passed", ref: "r-b"},
		{id: "e3", verdict: "passed", ref: "r-c"}, {id: "e4", verdict: "passed", ref: "-"}, {id: "e5", verdict: "passed", ref: "-"},
	})
	// nvf: a derived key (version.major under a semver parent).
	seedNV(t, s, "nvf", []nvRun{
		{id: "f1", verdict: "passed", props: p("version", "1.2.3"), derived: p("version.major", "1")},
		{id: "f2", verdict: "passed", props: p("version", "1.4.0"), derived: p("version.major", "1")},
		{id: "f3", verdict: "passed", props: p("version", "2.0.0"), derived: p("version.major", "2")},
		{id: "f4", verdict: "passed", props: p("version", "junk")},
	})
	for _, q := range []string{
		`INSERT INTO property_keys (project_id, key, parent_key, type, regex, status, updated_at) VALUES ('nvf', 'version', '', 'semver', '(?P<major>\d+)', 'confirmed', 1)`,
		`INSERT INTO property_keys (project_id, key, parent_key, type, status, updated_at) VALUES ('nvf', 'version.major', 'version', 'int', 'inferred', 1)`,
	} {
		if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(q)); err != nil {
			t.Fatal(err)
		}
	}
}

func checkNoValue(t *testing.T, s *Service) {
	seedNVAll(t, s)

	// P1 (mutant: the inner join kept: no "" group, the sum 3), P2 (mutant:
	// the COALESCE dropped: the NULL and the stored '' answer as two groups),
	// P6 (mutant: the order term dropped: the 4-run no value group sorts
	// first by count).
	t.Run("P1 P2 P6 platform", func(t *testing.T) {
		gs := nvList(t, s, "nva", "PLATFORM")
		nvEq(t, "PLATFORM groups", gs, []nvGroup{{"im910", 2}, {"elara", 1}, {"", 4}})
		nvEq(t, "the sum is the filtered set", nvSum(gs), int64(7))
	})

	// P4 (mutant: any law that moves a valued run): the landed sums.
	t.Run("P4 valued runs unchanged", func(t *testing.T) {
		nvEq(t, "env.os", nvCounts(nvList(t, s, "nva", "env.os")), map[string]int64{"linux": 2, "": 5})
		nvEq(t, "PLATFORM valued", nvCounts(nvList(t, s, "nva", "PLATFORM"))["im910"], int64(2))
	})

	// P3 (mutant: the label CTE's is_latest probe dropped: g joins "old"),
	// P20 (mutant: a no value test that also catches valued runs, or a dedup
	// to one group: h counted in "" or once).
	t.Run("P3 P20 label level", func(t *testing.T) {
		gs := nvList(t, s, "nva", "label.env")
		nvEq(t, "label.env", gs, []nvGroup{{"prod", 2}, {"staging", 2}, {"", 4}})
		nvEq(t, "a multi-valued run counts once per value: 7 runs + h twice", nvSum(gs), int64(8))
	})

	// P5 (mutant: a LEFT JOIN or coalesce on a column level; the uncast flag
	// on the bigint level, which errors on Postgres).
	t.Run("P5 columns untouched", func(t *testing.T) {
		for _, k := range []string{"verdict", "lifecycle", "passed"} {
			gs := nvList(t, s, "nva", k)
			for _, g := range gs {
				if g.vals == "" {
					t.Fatalf("group_by=%s answered a no value group: %v", k, gs)
				}
			}
			nvEq(t, k+" sums to the filtered set", nvSum(gs), int64(7))
		}
	})

	// P7 (mutant: an order-dependent coalesce or filter).
	t.Run("P7 order invariance", func(t *testing.T) {
		count := func(keys string, swap bool) map[string]int64 {
			m := map[string]int64{}
			for _, g := range nvList(t, s, "nva", keys) {
				v := strings.Split(g.vals, " · ")
				if swap {
					v[0], v[1] = v[1], v[0]
				}
				m[strings.Join(v, " · ")] = g.n
			}
			return m
		}
		nvEq(t, "PLATFORM,verdict vs verdict,PLATFORM", count("PLATFORM,verdict", false), count("verdict,PLATFORM", true))
		nvEq(t, "a no value row is there", count("PLATFORM,verdict", false)[" · passed"], int64(4))
	})

	// P6 deeper: the no value group last under every parent, in either order.
	t.Run("P6 last under each parent", func(t *testing.T) {
		gs := nvList(t, s, "nva", "verdict,PLATFORM")
		last := map[string]string{}
		seenEmpty := map[string]bool{}
		for _, g := range gs {
			v := strings.Split(g.vals, " · ")
			if seenEmpty[v[0]] {
				t.Fatalf("a valued group follows the no value group under %q: %v", v[0], gs)
			}
			if v[1] == "" {
				seenEmpty[v[0]] = true
			}
			last[v[0]] = v[1]
		}
		nvEq(t, "each parent ends with its no value group", last, map[string]string{"failed": "im910", "passed": ""})
	})

	// P8 (mutant: the old inner-join behaviour at level 2).
	t.Run("P8 deeper level", func(t *testing.T) {
		c := nvCounts(nvList(t, s, "nva", "PLATFORM,verdict,env.os"))
		nvEq(t, "d sits in the no value group under its PLATFORM", c["im910 · passed · "], int64(1))
		nvEq(t, "valued count unchanged", c["im910 · failed · linux"], int64(1))
		nvEq(t, "the level sum", nvSum(nvList(t, s, "nva", "PLATFORM,verdict,env.os")), int64(7))
	})

	// P9 (mutant: a widget path that filters the empty key out).
	t.Run("P9 widget buckets equal the list", func(t *testing.T) {
		for _, keys := range []string{"PLATFORM", "label.env", "PLATFORM,verdict"} {
			nvEq(t, "buckets "+keys, nvBuckets(t, s, "nva", keys, 30), nvList(t, s, "nva", keys))
		}
	})

	// P10, P11, P15 (mutant: the reservation dropped: the band, arriving
	// last, is the first cut; the band sorted into the middle).
	t.Run("P10 P11 P15 band limit", func(t *testing.T) {
		got := nvBuckets(t, s, "nvb", "PLATFORM,verdict", 3)
		nvEq(t, "leveled limit 3", got, []nvGroup{{"p0 · passed", 4}, {"p1 · passed", 3}, {" · passed", 2}})
		flat := nvBuckets(t, s, "nvb", "PLATFORM", 3)
		nvEq(t, "flat limit 3", flat, []nvGroup{{"p0", 4}, {"p1", 3}, {"", 2}})
		// the bands fit the limit: the sum is the window's run count.
		fit := nvBuckets(t, s, "nvb", "PLATFORM", 5)
		nvEq(t, "fit: the sum is the window (12)", nvSum(fit), int64(12))
		nvEq(t, "fit: the no value bucket last", fit[len(fit)-1], nvGroup{"", 2})
	})

	// P16 (mutant: every level's flag leading the ORDER BY: mac ranks first
	// and the 10-run linux band is cut at limit 2).
	t.Run("P16 the parent's rank", func(t *testing.T) {
		nvEq(t, "PLATFORM,env.os order", nvList(t, s, "nvc", "PLATFORM,env.os"),
			[]nvGroup{{"linux · ", 10}, {"mac · x", 2}, {" · ", 1}})
		nvEq(t, "limit 2 keeps linux and the no value band",
			nvBuckets(t, s, "nvc", "PLATFORM,env.os", 2), []nvGroup{{"linux · ", 10}, {" · ", 1}})
	})

	// P17 (mutant: the numeric lane parsing '' first: the 400 comes back).
	t.Run("P17 typed empty compare", func(t *testing.T) {
		for _, k := range []string{"build_order", "retries"} {
			nvEq(t, k+" the OR link", nvIDs(t, s, "nvd", fmt.Sprintf("(%s=='',%s=isnull=true)", k, k)), []string{"r2", "r3"})
			nvEq(t, k+" the empty compare alone", nvIDs(t, s, "nvd", k+"==''"), []string{"r2"})
		}
		nvEq(t, "a non-empty numeric compare stays numeric", nvIDs(t, s, "nvd", "build_order==7"), []string{"r1"})
		nvEq(t, "build_order groups", nvCounts(nvList(t, s, "nvd", "build_order")), map[string]int64{"7.0": 1, "": 2})
	})

	// P18 (mutant: the NULL-unsafe flag, gv = '': the NULL group sorts first
	// on SQLite).
	t.Run("P18 nullable column", func(t *testing.T) {
		gs := nvList(t, s, "nve", "external_ref")
		nvEq(t, "external_ref: the NULL-ref group last", gs[len(gs)-1], nvGroup{"", 2})
		nvEq(t, "four groups", len(gs), 4)
	})

	// P19 (mutant: the CTE reading testrun_properties for the derived key:
	// one no value group holding every run).
	t.Run("P19 derived route", func(t *testing.T) {
		nvEq(t, "version.major", nvList(t, s, "nvf", "version.major"), []nvGroup{{"1", 2}, {"2", 1}, {"", 1}})
	})
}

func TestNoValueGroups(t *testing.T) {
	t.Run("sqlite", func(t *testing.T) { checkNoValue(t, newDashTestService(t)) })
	t.Run("postgres", func(t *testing.T) { checkNoValue(t, bootBadgePG(t)) })
}
