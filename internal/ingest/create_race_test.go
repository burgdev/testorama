// create_race_test.go — PG-2 (fix-pg2-markers): the concurrent
// first-sighting create. 8 parallel creators against one FRESH project
// (each first-sighting it, distinct external_refs) must all succeed —
// the pre-fix code lost the projects-INSERT race, rolled the attempt's
// transaction back, then fell through to the testruns INSERT on the
// DEAD transaction and answered `insert testRun: sql: transaction has
// already been committed or rolled back` as a 500 (the Postgres re-run
// saw 6 of 8 die this way; any non-CLI client sees the raw 500).
//
// The race is dialect-independent: SQLite's single serialized writer
// only narrows the window — the losing creator still executes the same
// explicit-rollback-then-continue code path (the barrier sends every
// worker through the existence probe before the winner's commit), so
// the probe reproduces the Postgres shape on the default test backend.
package ingest

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// createOutcome is one worker's result, reported through a channel
// (no shared-memory writes from the goroutines).
type createOutcome struct {
	worker  int
	created bool
	aerr    *APIError
}

// runConcurrentCreates releases `workers` goroutines from one barrier,
// each creating a run on the fresh `project`; returns the outcomes. A
// 503 busy-class answer (storage-busy / create-race-busy — the SPECCED
// SQLite contention answer, never the dead-tx 500 this test gates) is
// retried with backoff, exactly like a real sharded-CI client: the
// PG-2 contract under test is "races resolve, no 500s", not "no
// contention" — a saturated host may legitimately busy.
func runConcurrentCreates(t *testing.T, s *Service, project string, workers, round int, sharedRef bool) []createOutcome {
	t.Helper()
	ctx := context.Background()
	var barrier sync.WaitGroup
	barrier.Add(1)
	var wg sync.WaitGroup
	outcomes := make(chan createOutcome, workers)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			barrier.Wait() // everyone's existence probe runs before any commit
			ref := fmt.Sprintf("ci#%d-%d", round, w)
			if sharedRef {
				ref = fmt.Sprintf("ci#%d-shared", round)
			}
			var o createOutcome
			for try := 0; ; try++ {
				_, didCreate, aerr := s.CreateTestRun(ctx, model.DefaultOrgID, project, ref, "", nil, "", "")
				o = createOutcome{worker: w, created: didCreate, aerr: aerr}
				if aerr == nil || aerr.Status != 503 || try >= 8 {
					break
				}
				time.Sleep(50 * time.Millisecond * time.Duration(try+1)) // the client's retry ladder
			}
			outcomes <- o
		}(w)
	}
	barrier.Done()
	wg.Wait()
	close(outcomes)
	out := make([]createOutcome, 0, workers)
	for o := range outcomes {
		out = append(out, o)
	}
	return out
}

// TestCreateTestRunConcurrentFirstSighting is the PG-2 gate: the
// project race (distinct external_refs — the sharded-CI start where
// every shard first-sights the same fresh project).
func TestCreateTestRunConcurrentFirstSighting(t *testing.T) {
	s := newBareService(t)
	const rounds, workers = 6, 8
	for r := 0; r < rounds; r++ {
		project := fmt.Sprintf("raceproj-%d", r)
		for _, o := range runConcurrentCreates(t, s, project, workers, r, false) {
			if o.aerr != nil {
				t.Fatalf("round %d worker %d: concurrent first-sighting create failed: %d %s (%s) — %s",
					r, o.worker, o.aerr.Status, o.aerr.Message, o.aerr.Code,
					"a lost race must retry on a fresh transaction, never surface the dead-tx error")
			}
		}
		// Every worker's run landed: the project was first-sighted once
		// and each distinct external_ref resolved to its own run.
		var runs, projects int
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT COUNT(*) FROM testruns WHERE project_id = ?`), project).Scan(&runs); err != nil {
			t.Fatal(err)
		}
		if runs != workers {
			t.Fatalf("round %d: %d runs in project %s, want %d", r, runs, project, workers)
		}
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT COUNT(*) FROM projects WHERE id = ?`), project).Scan(&projects); err != nil {
			t.Fatal(err)
		}
		if projects != 1 {
			t.Fatalf("round %d: project %s exists %d times, want 1", r, project, projects)
		}
	}
}

// TestCreateTestRunConcurrentIdentityRace is the same gate on the
// identity race: one shared external_ref — exactly one creator wins,
// every loser must land the IDEMPOTENT path (the winner's committed
// row), never a dead-tx error from the post-rollback fall-through.
func TestCreateTestRunConcurrentIdentityRace(t *testing.T) {
	s := newBareService(t)
	const rounds, workers = 6, 8
	for r := 0; r < rounds; r++ {
		project := fmt.Sprintf("idproj-%d", r)
		created := 0
		for _, o := range runConcurrentCreates(t, s, project, workers, r, true) {
			if o.aerr != nil {
				t.Fatalf("round %d worker %d: identity-race create failed: %d %s (%s)",
					r, o.worker, o.aerr.Status, o.aerr.Message, o.aerr.Code)
			}
			if o.created {
				created++
			}
		}
		if created != 1 {
			t.Fatalf("round %d: created=true count = %d, want exactly 1 (the winner; losers land idempotent)", r, created)
		}
		// Exactly one run row behind the shared external_ref.
		var runs int
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT COUNT(*) FROM testruns WHERE project_id = ?`), project).Scan(&runs); err != nil {
			t.Fatal(err)
		}
		if runs != 1 {
			t.Fatalf("round %d: %d runs in project %s, want 1 (shared external_ref)", r, runs, project)
		}
	}
}
