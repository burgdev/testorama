package query

// fix-grouped-cte-join — the dashboards' UI review F1: a COLUMN dimension
// (verdict, lifecycle, external_ref) before a property or label dimension
// answered 500 ("no such table: g0"; Postgres: relation "g0" does not
// exist) on GET /projects/{p}/testruns and on POST /projects/{p}/
// dashboards/data. runGroupsCore names each grouping CTE by the KEY's
// index but joined them by the CTE slice's position; a builtin key makes
// no CTE, so past a column level the join named a table never declared.
//
// The pins (design §4): every ordered grouping of the table answers on
// both surfaces (P1–P4), each group carries exactly the grouping's keys
// and six results per testrun (P5), the groups are the levels' laws —
// checked group by group against an oracle built from the fixture, and
// summed (P6) — and the widget batch's buckets equal the list's groups
// bucket by bucket (P7). Both engines: SQLite (newDashTestService) and
// Postgres (bootBadgePG; the loud skip without docker).

import (
	"context"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// cteJoinRun is one fixture testrun and the value each dimension reads
// for it ("" = the testrun carries no value: no group at that level).
type cteJoinRun struct {
	id, verdict, platform, label string
	props                        [][2]string
}

// cteJoinRuns: four finished testruns of six results each.
//   - cj-a: failed, PLATFORM=im910, env.os=linux, RUN_INDEX=1,
//     build.name=b1; its latest result carries the label env=staging
//   - cj-b: failed, PLATFORM=elara, env.os=linux, RUN_INDEX=2,
//     build.name=b2; its latest result carries the label env=prod
//   - cj-c: passed, NO property, NO label — the testrun without the
//     dimension
//   - cj-d: passed, PLATFORM=im910, RUN_INDEX=3, build.name=b1; NO
//     env.os, no label (a LEFT JOIN at the env.os level would count it)
var cteJoinRuns = []cteJoinRun{
	{"cj-a", "failed", "im910", "staging", [][2]string{{"env.os", "linux"}, {"RUN_INDEX", "1"}, {"build.name", "b1"}}},
	{"cj-b", "failed", "elara", "prod", [][2]string{{"env.os", "linux"}, {"RUN_INDEX", "2"}, {"build.name", "b2"}}},
	{"cj-c", "passed", "", "", nil},
	{"cj-d", "passed", "im910", "", [][2]string{{"RUN_INDEX", "3"}, {"build.name", "b1"}}},
}

// value is the oracle's read of one dimension for this testrun.
func (r cteJoinRun) value(key string) string {
	switch key {
	case "verdict":
		return r.verdict // counters carry no known/new fails: presented = stored
	case "lifecycle":
		return "finished"
	case "external_ref":
		return "ref-" + r.id
	case "PLATFORM":
		return r.platform
	case "label.env":
		return r.label
	}
	for _, kv := range r.props {
		if kv[0] == key {
			return kv[1]
		}
	}
	return ""
}

// seedCteJoinFixture writes cteJoinRuns. The rids are explicit integers
// (Postgres will not cast random()'s double into BIGINT).
func seedCteJoinFixture(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	seedDashProject(t, s)
	if _, aerr := s.UpsertLabelKind(ctx, model.DefaultOrgID, "proj", "test",
		model.LabelKind{Kind: "env", DisplayName: "environment", Status: model.LabelKindConfirmed}); aerr != nil {
		t.Fatalf("seed env kind: %v", aerr)
	}
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	for i, r := range cteJoinRuns {
		created := int64(1000 * (i + 1))
		must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
			cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails)
			VALUES (?, 'proj', ?, 'finished', ?, ?, ?, ?, 5, 1, 0, 0, 0, 6, 0, 0, 0)`,
			r.id, "ref-"+r.id, "title-"+r.id, r.verdict, created, created)
		props := r.props
		if r.platform != "" {
			props = append([][2]string{{"PLATFORM", r.platform}}, props...)
		}
		for _, kv := range props {
			must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`, r.id, kv[0], kv[1])
		}
		if r.label != "" {
			rid := int64(i + 1)
			resID := "cjres-" + r.id
			must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
				VALUES (?, 'proj', ?, 'full-name-hash', ?, ?, ?, 1)`, "case-"+resID, "sk-"+resID, "fn-"+resID, "n-"+resID, r.id)
			must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, name, full_name, created_at)
				VALUES (?, ?, ?, 'proj', ?, 'f.json', 1, ?, 1, ?, ?, 1)`, rid, resID, r.id, "case-"+resID, r.verdict, "n-"+resID, "fn-"+resID)
			must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (?, ?, 'env', ?, 0)`, rid, resID, r.label)
		}
	}
}

// cteJoinGroupKey is a group's values in the grouping's order, joined the
// way the widget batch names its buckets (runGroupBuckets).
func cteJoinGroupKey(vals []string) string { return strings.Join(vals, " · ") }

// cteJoinOracle: the groups the levels' laws name — a testrun joins the
// group of its values when EVERY level has one (an inner join per CTE
// level; a column level always has one), counted once per group.
func cteJoinOracle(keys []string) map[string]int64 {
	want := map[string]int64{}
next:
	for _, r := range cteJoinRuns {
		vals := make([]string, 0, len(keys))
		for _, k := range keys {
			v := r.value(k)
			if v == "" {
				continue next
			}
			vals = append(vals, v)
		}
		want[cteJoinGroupKey(vals)]++
	}
	return want
}

// cteJoinCase: one ordered grouping and the testruns its groups sum to
// under today's laws (a property level the testruns carrying it; a label
// level the testruns whose latest results carry a value; a column-only
// order every testrun). refused records the base's 500 — documentation;
// every row must answer under the fix.
type cteJoinCase struct {
	keys    string
	refused bool
	runs    int64
}

var cteJoinCases = []cteJoinCase{
	// the review's six refusals, and their reverses (which answered)
	{"verdict,PLATFORM", true, 3},
	{"PLATFORM,verdict", false, 3},
	{"verdict,env.os", true, 2},
	{"env.os,verdict", false, 2},
	{"lifecycle,PLATFORM", true, 3},
	{"PLATFORM,lifecycle", false, 3},
	{"external_ref,PLATFORM", true, 3},
	{"PLATFORM,external_ref", false, 3},
	{"verdict,RUN_INDEX", true, 3},
	{"RUN_INDEX,verdict", false, 3},
	{"external_ref,build.name", true, 3},
	{"build.name,external_ref", false, 3},
	// the two column-only orders (no CTE at all)
	{"verdict,lifecycle", false, 4},
	{"lifecycle,external_ref", false, 4},
	// the label dimension after a column (its CTE is g1), and before
	{"verdict,label.env", true, 2},
	{"label.env,verdict", false, 2},
	// three levels with a column first and in the middle: the CTEs are
	// g1/g2 and g0/g2 — the base joined g0/g1
	{"PLATFORM,verdict,env.os", true, 2},
	{"verdict,PLATFORM,env.os", true, 2},
}

// checkCteJoinCases runs every case through both surfaces.
func checkCteJoinCases(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	for _, tc := range cteJoinCases {
		t.Run(tc.keys, func(t *testing.T) {
			keys := strings.Split(tc.keys, ",")
			want := cteJoinOracle(keys)
			var wantSum int64
			for _, n := range want {
				wantSum += n
			}
			if wantSum != tc.runs { // the table and the oracle agree on the law
				t.Fatalf("group_by=%q: the oracle sums to %d testruns, the table says %d", tc.keys, wantSum, tc.runs)
			}

			// The testruns list (P1–P6).
			list, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "proj", ListOpts{GroupBy: tc.keys, Limit: 100})
			if aerr != nil {
				t.Fatalf("testruns list group_by=%q: %d %s %s", tc.keys, aerr.Status, aerr.Code, aerr.Message)
			}
			got := map[string]int64{}
			results := map[string]int64{}
			for _, g := range list.Groups {
				if len(g.Group) != len(keys) {
					t.Fatalf("group %v carries %d keys, the grouping has %d", g.Group, len(g.Group), len(keys))
				}
				vals := make([]string, 0, len(keys))
				for _, k := range keys {
					v, ok := g.Group[k]
					if !ok {
						t.Fatalf("group %v lacks the level %q", g.Group, k)
					}
					vals = append(vals, v)
				}
				gk := cteJoinGroupKey(vals)
				if _, dup := got[gk]; dup {
					t.Fatalf("group %q answered twice: %+v", gk, list.Groups)
				}
				if g.Counters.Total != 6*g.TestRuns {
					t.Fatalf("group %q: %d results for %d testruns (want 6 per testrun)", gk, g.Counters.Total, g.TestRuns)
				}
				got[gk] = g.TestRuns
				results[gk] = g.Counters.Total
			}
			if !equalGroupCounts(got, want) {
				t.Fatalf("testruns list group_by=%q:\n got %v\nwant %v", tc.keys, got, want)
			}

			// The widget batch: a runs counts-bar under the same groupBy (P7).
			res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
				{Ref: "bar", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: tc.keys}},
			})
			if aerr != nil {
				t.Fatalf("widget data group_by=%q: %d %s %s", tc.keys, aerr.Status, aerr.Code, aerr.Message)
			}
			if res[0].Error != nil {
				t.Fatalf("widget data group_by=%q: %s %s", tc.keys, res[0].Error.Code, res[0].Error.Message)
			}
			bar, ok := res[0].Data.(*CountsBarData)
			if !ok {
				t.Fatalf("counts-bar shape: %T", res[0].Data)
			}
			buckets := map[string]int64{}
			for _, b := range bar.Buckets {
				if _, dup := buckets[b.Key]; dup {
					t.Fatalf("bucket %q answered twice: %+v", b.Key, bar.Buckets)
				}
				buckets[b.Key] = b.TestRuns
				if b.Results != results[b.Key] {
					t.Fatalf("bucket %q: %d results, the list's group %d", b.Key, b.Results, results[b.Key])
				}
			}
			if !equalGroupCounts(buckets, got) {
				t.Fatalf("group_by=%q: the buckets are not the list's groups:\nbuckets %v\n groups %v", tc.keys, buckets, got)
			}
		})
	}
}

func equalGroupCounts(a, b map[string]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for k, n := range a {
		if m, ok := b[k]; !ok || m != n {
			return false
		}
	}
	return true
}

// TestGroupedCTEJoin: SQLite — every ordered grouping answers on both
// surfaces with the groups the levels' laws name.
func TestGroupedCTEJoin(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedCteJoinFixture(t, s)
	checkCteJoinCases(t, s)
}

// TestGroupedCTEJoinPostgres: the same pins on Postgres (the base answered
// `relation "g0" does not exist` for the same join).
func TestGroupedCTEJoinPostgres(t *testing.T) {
	s := bootBadgePG(t)
	seedCteJoinFixture(t, s)
	checkCteJoinCases(t, s)
}
