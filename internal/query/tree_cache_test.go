// Tree response cache tests (fable B5-08): the hit path serves the
// SAME built response (zero recompute), a run-marker bump invalidates
// (the outbox IS the invalidation hook), and the bypass laws hold —
// defect mode and custom grouping tokens never populate the cache, a
// hidden run 404s at the gate before any cached shape is reachable.
// The pure LRU (eviction order, promotion) is pinned separately.
//
// The DB-backed seams share ONE service (one migration — the package
// also carries load-sensitive perf pins, and six fresh boots measurably
// tip their bars); each subtest owns a distinct project/run so the
// shared cache is the only thing they observe together.
package query

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

// seedTreeCacheWorld boots the shared service and the two projects the
// subtests use: "cachep" (classic groupings + label dictionary) and
// "caches" (settings-wired, for the custom token).
func seedTreeCacheWorld(t *testing.T) *Service {
	t.Helper()
	s := newSettingsTestService(t)
	ctx := context.Background()
	for _, p := range []string{"cachep", "caches"} {
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, p, p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO label_values (project_id, kind, value) VALUES
			('cachep', 'suite', 'S1'), ('caches', 'suite', 'S1'), ('caches', 'platform', 'Elara')`); err != nil {
		t.Fatal(err)
	}
	return s
}

// seedTreeRun seeds one run + n latest results with a suite label each,
// and one outbox event (the marker source). rid comes from the shared
// counter — test_results.rid is UNIQUE across the whole shared DB.
var treeSeedRID int64 = 1000

func nextTreeRID() int64 { treeSeedRID += 100; return treeSeedRID }

func seedTreeRun(t *testing.T, s *Service, project, run string, n int) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, ?, ?, ?)`),
		run, project, "ref-"+run, 1); err != nil {
		t.Fatal(err)
	}
	base := nextTreeRID()
	for i := 0; i < n; i++ {
		seedTreeResult(t, s, project, run, base+int64(i), "passed")
	}
	if err := seedOutboxEvent(t, s, project, run, "ev-"+run+"-1"); err != nil {
		t.Fatal(err)
	}
}

func seedTreeResult(t *testing.T, s *Service, project, run string, rid int64, status string) {
	t.Helper()
	ctx := context.Background()
	resID := fmt.Sprintf("res_%s_%d", run, rid)
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, first_seen_at)
			VALUES (?, ?, ?, 'history-id', ?)`),
		"case-"+resID, project, "case-"+resID, rid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		rid, resID, run, project, "case-"+resID, resID+".json", rid, status, "test "+resID, rid); err != nil {
		t.Fatal(err)
	}
	var lid int64
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM label_values WHERE project_id = ? AND kind = 'suite' AND value = 'S1'`),
		project).Scan(&lid); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)`), rid, lid); err != nil {
		t.Fatal(err)
	}
}

func seedOutboxEvent(t *testing.T, s *Service, project, run, id string) error {
	_, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, payload, created_at)
		 VALUES (?, 'result.ingested', ?, ?, '{}', 1)`), id, project, run)
	return err
}

func TestTreeCacheSeams(t *testing.T) {
	t.Parallel()
	s := seedTreeCacheWorld(t)
	ctx := context.Background()

	t.Run("hit serves the same build, marker bump invalidates", func(t *testing.T) {
		seedTreeRun(t, s, "cachep", "run_a", 2)
		res1, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_a", TreeOpts{GroupBy: "suite"})
		if aerr != nil {
			t.Fatalf("first tree: %v", aerr)
		}
		if res1.Results != 2 || len(res1.Children) != 1 {
			t.Fatalf("first tree = %+v, want 1 group over 2 results", res1)
		}
		if s.treeCache.len() != 1 {
			t.Fatalf("cache len after first build = %d, want 1", s.treeCache.len())
		}
		res2, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_a", TreeOpts{GroupBy: "suite"})
		if aerr != nil {
			t.Fatalf("second tree: %v", aerr)
		}
		if res1 != res2 {
			t.Fatal("second request rebuilt the tree — want the cached pointer")
		}
		// A write that bumps the run marker (new result + new outbox
		// row): the next request MUST recompute and reflect the data.
		seedTreeResult(t, s, "cachep", "run_a", nextTreeRID(), "failed")
		if err := seedOutboxEvent(t, s, "cachep", "run_a", "ev-run_a-2"); err != nil {
			t.Fatal(err)
		}
		res3, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_a", TreeOpts{GroupBy: "suite"})
		if aerr != nil {
			t.Fatalf("post-write tree: %v", aerr)
		}
		if res3 == res1 {
			t.Fatal("marker bump served the stale cached pointer")
		}
		if res3.Results != 3 || res3.Children[0].Counters.Failed != 1 {
			t.Fatalf("post-write tree = %+v, want 3 results / 1 failed", res3)
		}
		if s.treeCache.len() != 2 {
			t.Fatalf("cache len after invalidating write = %d, want 2", s.treeCache.len())
		}
	})

	t.Run("distinct request shapes are distinct keys", func(t *testing.T) {
		seedTreeRun(t, s, "cachep", "run_b", 1)
		before := s.treeCache.len()
		for _, gb := range []string{"behaviors", "package"} {
			if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_b", TreeOpts{GroupBy: gb}); aerr != nil {
				t.Fatalf("%s tree: %v", gb, aerr)
			}
		}
		if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_b", TreeOpts{GroupBy: "suite", Filter: "status==passed"}); aerr != nil {
			t.Fatalf("filtered tree: %v", aerr)
		}
		if got := s.treeCache.len() - before; got != 3 {
			t.Fatalf("new cache entries = %d, want 3 distinct shapes (behaviors, package, filtered)", got)
		}
	})

	t.Run("defect mode never cached", func(t *testing.T) {
		seedTreeRun(t, s, "cachep", "run_c", 2)
		before := s.treeCache.len()
		// group_by=defect token and group=defect mode both bypass: no
		// defect-plane write bumps any run marker (defect.updated is
		// project-scoped), so these shapes must stay per-request
		// computes.
		for _, o := range []TreeOpts{
			{GroupBy: "defect"},
			{Group: "defect", GroupBy: "suite"},
		} {
			if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_c", o); aerr != nil {
				t.Fatalf("%+v tree: %v", o, aerr)
			}
		}
		if s.treeCache.len() != before {
			t.Fatalf("defect-mode tree populated the cache (len %d → %d) — stale-defect risk", before, s.treeCache.len())
		}
	})

	t.Run("custom token never cached", func(t *testing.T) {
		if aerr := s.SetProjectSettings(ctx, model.DefaultOrgID, "caches", "alice", map[string]json.RawMessage{
			CustomGroupingKey: mustJSON(t, []CustomGrouping{{
				ID: "plat", Name: "Platform tree", Levels: []string{"platform", "subplatform"},
			}})}); aerr != nil {
			t.Fatal(aerr)
		}
		seedTreeRun(t, s, "caches", "run_d", 1)
		// the run_d result carries the suite label; give it a platform
		// label too so the custom tree has a real group.
		var lid int64
		if err := s.db.Read.QueryRowContext(ctx,
			`SELECT id FROM label_values WHERE project_id = 'caches' AND kind = 'platform'`).Scan(&lid); err != nil {
			t.Fatal(err)
		}
		var platRID int64
		if err := s.db.Read.QueryRowContext(ctx,
			`SELECT rid FROM test_results WHERE testrun_id = 'run_d' LIMIT 1`).Scan(&platRID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)`, platRID, lid); err != nil {
			t.Fatal(err)
		}
		before := s.treeCache.len()
		if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "caches", "run_d", TreeOpts{GroupBy: "custom:plat"}); aerr != nil {
			t.Fatalf("custom tree: %v", aerr)
		}
		if s.treeCache.len() != before {
			t.Fatalf("custom-token tree populated the cache (len %d → %d) — settings changes bump no marker", before, s.treeCache.len())
		}
	})

	t.Run("hidden run still 404s before the cache", func(t *testing.T) {
		seedTreeRun(t, s, "cachep", "run_e", 1)
		if _, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_e", TreeOpts{GroupBy: "suite"}); aerr != nil {
			t.Fatalf("warm tree: %v", aerr)
		}
		// Hide the run directly: the gate's own read must refuse — the
		// cache is never a way around the visibility seam.
		if _, err := s.db.Write.ExecContext(ctx, `UPDATE testruns SET hidden = 1 WHERE id = 'run_e'`); err != nil {
			t.Fatal(err)
		}
		_, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "cachep", "run_e", TreeOpts{GroupBy: "suite"})
		if aerr == nil || aerr.Status != 404 {
			t.Fatalf("hidden run tree err = %v, want the gate's 404", aerr)
		}
	})
}

func TestTreeLRUEvictionAndPromotion(t *testing.T) {
	t.Parallel()
	c := newTreeLRU(2)
	mk := func(n int) *TreeResult { return &TreeResult{GroupBy: "suite", Results: int64(n)} }
	k1, k2, k3, k4 := treeCacheKey{run: "r1"}, treeCacheKey{run: "r2"}, treeCacheKey{run: "r3"}, treeCacheKey{run: "r4"}

	c.put(k1, mk(1))
	c.put(k2, mk(2))
	if got := c.get(k1); got == nil || got.Results != 1 {
		t.Fatalf("k1 get = %v, want the stored entry (promotes k1)", got)
	}
	c.put(k3, mk(3)) // over cap: evicts the least-recent = k2
	if c.len() != 2 {
		t.Fatalf("len = %d, want 2 after eviction", c.len())
	}
	if got := c.get(k2); got != nil {
		t.Fatalf("k2 survived eviction (got %v)", got)
	}
	if got := c.get(k1); got == nil {
		t.Fatal("k1 was promoted by the earlier get — must survive k3's insert")
	}
	c.put(k4, mk(4)) // evicts k3 now (k1 most recent, k3 least)
	if c.get(k3) != nil || c.get(k1) == nil || c.get(k4) == nil {
		t.Fatal("eviction order wrong after promotion")
	}
	if c.misses == 0 || c.hits == 0 {
		t.Fatalf("stats: hits=%d misses=%d, want both counted", c.hits, c.misses)
	}
}

func TestTreeLRUNilSafe(t *testing.T) {
	t.Parallel()
	var c *treeLRU
	if got := c.get(treeCacheKey{}); got != nil {
		t.Fatal("nil cache get must be a miss, not a panic")
	}
	c.put(treeCacheKey{}, &TreeResult{}) // must not panic
	if c.len() != 0 {
		t.Fatal("nil cache stays empty")
	}
}
