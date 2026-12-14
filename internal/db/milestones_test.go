// Milestone engine tests (SQL half, add-analytics-foundations review
// fixes): the same-name auto-materialize race recovery (unique violation
// re-resolves instead of failing the batch), the manual-guarded engine
// writes (a manual assignment that lands mid-derivation wins — 0 rows =
// skipped), and the keyset-bounded ReDeriveChunk (chunks advance past
// rows that stay source-derived; the oldest-N window used to re-walk
// the same rows forever).
package db

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func newMilestoneTestDB(t *testing.T) *DB {
	t.Helper()
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "mst.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

func seedMstDBProject(t *testing.T, d *DB, id string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, id, id); err != nil {
		t.Fatal(err)
	}
}

func seedMstDBRun(t *testing.T, d *DB, project, id string, created int64) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES (?, ?, ?, ?)`,
		id, project, "ref-"+id, created); err != nil {
		t.Fatal(err)
	}
}

// TestAutoMaterializeSameNameRaceRecovery: the second materialize of the
// same name loses the INSERT's unique constraint and must re-resolve to
// the winner's id — a concurrent same-name batch never fails (item 6).
func TestAutoMaterializeSameNameRaceRecovery(t *testing.T) {
	d := newMilestoneTestDB(t)
	seedMstDBProject(t, d, "p1")
	ctx := context.Background()
	first, created, err := d.autoMaterializeMilestone(ctx, d.Write, model.DefaultOrgID,
		"p1", "1.2", model.MilestoneKindMilestone, 100, 0)
	if err != nil || !created || first == "" {
		t.Fatalf("first materialize: %s %v %v", first, created, err)
	}
	// The race loser: the name resolve (engine-side) would have found it,
	// but a concurrent insert landed between resolve and INSERT — the
	// INSERT violates, and the recovery must ride the winner.
	second, created2, err := d.autoMaterializeMilestone(ctx, d.Write, model.DefaultOrgID,
		"p1", "1.2", model.MilestoneKindMilestone, 200, 0)
	if err != nil {
		t.Fatalf("race recovery must never error: %v", err)
	}
	if !created2 || second != first {
		t.Fatalf("race recovery must re-resolve to the winner: got %q created=%v want %q", second, created2, first)
	}
	// One entity, one name.
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM milestones WHERE project_id = 'p1'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("entity count after race: %d %v", n, err)
	}
}

// TestEngineWritesManualGuarded: both engine writes carry the manual
// guard — a run whose milestone_source reads 'manual' by write time
// yields 0 affected rows (wrote=false) and keeps the manual pair
// (item 7, the interleaving semantics).
func TestEngineWritesManualGuarded(t *testing.T) {
	d := newMilestoneTestDB(t)
	seedMstDBProject(t, d, "p1")
	ctx := context.Background()
	run := "run1"
	seedMstDBRun(t, d, "p1", run, 100)
	mst, _, err := d.autoMaterializeMilestone(ctx, d.Write, model.DefaultOrgID,
		"p1", "1.2", model.MilestoneKindMilestone, 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	// A manual assignment lands AFTER the engine's read (simulated by
	// writing it directly before the guarded engine writes).
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE testruns SET milestone_id = ?, milestone_source = 'manual' WHERE id = ?`,
		mst, run); err != nil {
		t.Fatal(err)
	}
	wrote, err := engineAssignMilestone(ctx, d, d.Write, run, mst)
	if err != nil {
		t.Fatal(err)
	}
	if wrote {
		t.Fatal("guarded assign must not write over a manual row")
	}
	wrote, err = engineClearMilestone(ctx, d, d.Write, run)
	if err != nil {
		t.Fatal(err)
	}
	if wrote {
		t.Fatal("guarded clear must not clear a manual row")
	}
	var id, src string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(milestone_id,''), COALESCE(milestone_source,'') FROM testruns WHERE id = ?`,
		run).Scan(&id, &src); err != nil {
		t.Fatal(err)
	}
	if id != mst || src != model.TestRunMilestoneSourceManual {
		t.Fatalf("manual row must survive guarded engine writes: %q %q", id, src)
	}
	// The guard admits NULL and 'source' rows (the engine's own lanes).
	run2 := "run2"
	seedMstDBRun(t, d, "p1", run2, 200)
	wrote, err = engineAssignMilestone(ctx, d, d.Write, run2, mst)
	if err != nil || !wrote {
		t.Fatalf("assign over unassigned must write: %v %v", wrote, err)
	}
	wrote, err = engineClearMilestone(ctx, d, d.Write, run2)
	if err != nil || !wrote {
		t.Fatalf("clear over source-derived must write: %v %v", wrote, err)
	}
}

// TestReDeriveChunkKeysetAdvances: the chunk walk is keyset-bounded — a
// chunk of rows that STAY source-derived after re-derivation is not
// re-walked by the next chunk (the oldest-N window bug), and the cursor
// walks to completion (item 5).
func TestReDeriveChunkKeysetAdvances(t *testing.T) {
	d := newMilestoneTestDB(t)
	seedMstDBProject(t, d, "p1")
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		id := string(rune('a'+i)) + "run"
		seedMstDBRun(t, d, "p1", id, int64(100+i))
		if _, err := d.Write.ExecContext(ctx,
			`INSERT INTO testrun_properties (org_id, testrun_id, key, value, source) VALUES (?, ?, 'milestone', ?, 'file')`,
			model.DefaultOrgID, id, "1."+string(rune('0'+i))); err != nil {
			t.Fatal(err)
		}
		// Pre-derive every run to its own milestone: all five stay
		// source-derived no matter what the walk does.
		if _, err := d.DeriveTestRunMilestone(ctx, d.Write, model.DefaultOrgID, "p1", id, int64(100+i)); err != nil {
			t.Fatal(err)
		}
	}
	seen := map[string]bool{}
	var afterAt int64
	var afterID string
	total := 0
	for round := 0; ; round++ {
		walked, outcomes, err := d.ReDeriveChunk(ctx, d.Write, model.DefaultOrgID, "p1",
			afterAt, afterID, 2, true, 999)
		if err != nil {
			t.Fatal(err)
		}
		if len(walked) == 0 {
			break // completion: the cursor walked past the last row
		}
		if len(outcomes) != len(walked) {
			t.Fatalf("round %d: outcomes %d walked %d", round, len(outcomes), len(walked))
		}
		for _, w := range walked {
			if seen[w.ID] {
				t.Fatalf("keyset re-walked %s — the oldest-N window never advanced", w.ID)
			}
			seen[w.ID] = true
		}
		last := walked[len(walked)-1]
		afterAt, afterID = last.CreatedAt, last.ID
		total += len(walked)
		if round > 5 {
			t.Fatal("chunk loop must terminate")
		}
	}
	if total != 5 || len(seen) != 5 {
		t.Fatalf("walk coverage: walked %d distinct %d (want 5/5)", total, len(seen))
	}
	// Completion probe: nothing after the last cursor.
	more, err := d.ReDeriveMore(ctx, d.Read, "p1", afterAt, afterID)
	if err != nil || more {
		t.Fatalf("more probe after completion: %v %v", more, err)
	}
	// And from zero: rows remain.
	more, err = d.ReDeriveMore(ctx, d.Read, "p1", 0, "")
	if err != nil || !more {
		t.Fatalf("more probe from start: %v %v", more, err)
	}
}
