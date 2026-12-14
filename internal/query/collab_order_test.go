// Case-comment deterministic same-millisecond ordering pins (openspec
// fix-comments-lifecycle-id-tie): P1 same-ms roots/replies + truthful
// created_at + uint32 sequence wrap, P2 backward wall-clock steps
// (including fresh empty-tail case isolating M2), P3 cross-instance
// lower-nonce floor + legacy random IDs + far-future cross-case isolation
// and tick non-collision, P4 concurrent same-ms creates under -race.
package query

import (
	"context"
	"fmt"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

func seedCollabOrderCase(t *testing.T, d *db.DB, project, caseID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1) ON CONFLICT (id) DO NOTHING`),
		project, project); err != nil {
		t.Fatalf("seed project %s: %v", project, err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES (?, ?, ?, 'history-id', ?, ?, '', 1)`),
		caseID, project, "sk:"+caseID, "suite."+caseID, caseID); err != nil {
		t.Fatalf("seed case %s: %v", caseID, err)
	}
}

func assertHex32ID(t *testing.T, id string) {
	t.Helper()
	if len(id) != 32 || strings.Trim(id, "0123456789abcdef") != "" {
		t.Fatalf("comment id %q is not 32 lowercase hex chars", id)
	}
}

// splitCommentLevels checks ListComments' interleaving invariant (every
// reply rides immediately under its own root) and returns the ordered
// root IDs plus ordered reply IDs grouped by root.
func splitCommentLevels(t *testing.T, items []CommentItem) ([]string, map[string][]string) {
	t.Helper()
	var roots []string
	replies := map[string][]string{}
	curRoot := ""
	for i, it := range items {
		if it.ParentID == "" {
			curRoot = it.ID
			roots = append(roots, it.ID)
			continue
		}
		if curRoot == "" || it.ParentID != curRoot {
			t.Fatalf("item %d (%s) has parent %q but follows root %q", i, it.ID, it.ParentID, curRoot)
		}
		replies[curRoot] = append(replies[curRoot], it.ID)
	}
	return roots, replies
}

func assertIDSliceEq(t *testing.T, label string, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len=%d want %d (got=%v want=%v)", label, len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s[%d]: got %s want %s (got=%v want=%v)", label, i, got[i], want[i], got, want)
		}
	}
}

func reverseStrings(in []string) []string {
	out := make([]string, len(in))
	for i := range in {
		out[i] = in[len(in)-1-i]
	}
	return out
}

// P1: frozen-clock 20 roots + 10 replies preserve truthful created_at,
// strictly increasing 32-hex IDs, per-level asc/desc creation order, and
// clean uint32 commentSeq wrap.
func TestCollabCommentOrderSameMillisecondAndWrap(t *testing.T) {
	t.Parallel()

	t.Run("same-ms-roots-and-replies", func(t *testing.T) {
		t.Parallel()
		s := newReqTestService(t)
		const fixedMs int64 = 1_700_000_000_000
		s.commentNow = func() int64 { return fixedMs }
		seedCollabOrderCase(t, s.db, "proj", "case-p1")
		ctx := context.Background()

		var wantRoots []string
		prevID := ""
		for i := 0; i < 20; i++ {
			it, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-p1",
				"user:alice", "Alice", fmt.Sprintf("root-%02d", i), nil, "")
			if aerr != nil {
				t.Fatalf("create root %d: %v", i, aerr)
			}
			assertHex32ID(t, it.ID)
			if it.CreatedAt != fixedMs {
				t.Fatalf("root %d createdAt=%d, want truthful %d (zero drift)", i, it.CreatedAt, fixedMs)
			}
			if prevID != "" && it.ID <= prevID {
				t.Fatalf("root %d id=%s not > prev=%s", i, it.ID, prevID)
			}
			prevID = it.ID
			wantRoots = append(wantRoots, it.ID)
		}

		var wantReplies []string
		for i := 0; i < 10; i++ {
			it, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-p1",
				"user:bob", "Bob", fmt.Sprintf("reply-%02d", i), nil, wantRoots[0])
			if aerr != nil {
				t.Fatalf("create reply %d: %v", i, aerr)
			}
			assertHex32ID(t, it.ID)
			if it.CreatedAt != fixedMs {
				t.Fatalf("reply %d createdAt=%d, want truthful %d (zero drift)", i, it.CreatedAt, fixedMs)
			}
			if it.ID <= prevID {
				t.Fatalf("reply %d id=%s not > prev=%s", i, it.ID, prevID)
			}
			prevID = it.ID
			wantReplies = append(wantReplies, it.ID)
		}

		asc, total, rootsTotal, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-p1", 100, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments asc: %v", aerr)
		}
		if total != 30 || rootsTotal != 20 {
			t.Fatalf("asc totals: total=%d roots=%d, want 30/20", total, rootsTotal)
		}
		gotAscRoots, gotAscReplies := splitCommentLevels(t, asc)
		assertIDSliceEq(t, "asc roots", gotAscRoots, wantRoots)
		assertIDSliceEq(t, "asc replies[root0]", gotAscReplies[wantRoots[0]], wantReplies)

		desc, dTotal, dRootsTotal, derr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-p1", 100, 0, true)
		if derr != nil {
			t.Fatalf("ListComments desc: %v", derr)
		}
		if dTotal != 30 || dRootsTotal != 20 {
			t.Fatalf("desc totals: total=%d roots=%d, want 30/20", dTotal, dRootsTotal)
		}
		gotDescRoots, gotDescReplies := splitCommentLevels(t, desc)
		assertIDSliceEq(t, "desc roots", gotDescRoots, reverseStrings(wantRoots))
		assertIDSliceEq(t, "desc replies[root0]", gotDescReplies[wantRoots[0]], reverseStrings(wantReplies))
	})

	t.Run("seq-wrap-uint32", func(t *testing.T) {
		t.Parallel()
		const fixedMs int64 = 1_700_000_000_000
		ctx := context.Background()

		// Wrap after a pre-wrap comment on the same case.
		s1 := newReqTestService(t)
		s1.commentNow = func() int64 { return fixedMs }
		s1.commentLastMs = fixedMs
		s1.commentSeq = math.MaxUint32 - 1
		seedCollabOrderCase(t, s1.db, "proj", "case-wrap-same")

		pre, aerr := s1.CreateComment(ctx, model.DefaultOrgID, "proj", "case-wrap-same",
			"user:alice", "Alice", "before wrap", nil, "")
		if aerr != nil {
			t.Fatalf("pre-wrap create: %v", aerr)
		}
		if pre.CreatedAt != fixedMs || !strings.HasSuffix(pre.ID, "ffffffff") {
			t.Fatalf("pre-wrap = (ts=%d id=%s), want ts=%d suffix=ffffffff", pre.CreatedAt, pre.ID, fixedMs)
		}

		post, aerr := s1.CreateComment(ctx, model.DefaultOrgID, "proj", "case-wrap-same",
			"user:alice", "Alice", "after wrap", nil, "")
		if aerr != nil {
			t.Fatalf("post-wrap create: %v", aerr)
		}
		assertHex32ID(t, post.ID)
		if post.CreatedAt != fixedMs+1 {
			t.Fatalf("post-wrap createdAt=%d, want %d", post.CreatedAt, fixedMs+1)
		}
		if !strings.HasSuffix(post.ID, "00000001") {
			t.Fatalf("post-wrap id=%s, want trailing seq 00000001", post.ID)
		}
		if post.ID <= pre.ID {
			t.Fatalf("post-wrap id=%s not > pre=%s", post.ID, pre.ID)
		}
		asc, _, _, aerr := s1.ListComments(ctx, model.DefaultOrgID, "proj", "case-wrap-same", 10, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments after wrap: %v", aerr)
		}
		assertIDSliceEq(t, "wrap asc", []string{asc[0].ID, asc[1].ID}, []string{pre.ID, post.ID})

		// Wrap on a fresh empty case (independent of DB tail floor).
		s2 := newReqTestService(t)
		s2.commentNow = func() int64 { return fixedMs }
		s2.commentLastMs = fixedMs
		s2.commentSeq = math.MaxUint32
		seedCollabOrderCase(t, s2.db, "proj", "case-wrap-empty")

		fresh, aerr := s2.CreateComment(ctx, model.DefaultOrgID, "proj", "case-wrap-empty",
			"user:alice", "Alice", "empty wrap", nil, "")
		if aerr != nil {
			t.Fatalf("empty-case wrap create: %v", aerr)
		}
		if fresh.CreatedAt != fixedMs+1 || !strings.HasSuffix(fresh.ID, "00000001") {
			t.Fatalf("empty-case wrap = (ts=%d id=%s), want ts=%d suffix=00000001",
				fresh.CreatedAt, fresh.ID, fixedMs+1)
		}
	})
}

// P2: backward wall-clock steps keep (CreatedAt, ID) strictly increasing
// on the same case AND clamp a fresh empty-tail case to commentLastMs
// (isolating single-site mutant M2 from DB tail floor M3a).
func TestCollabCommentOrderBackwardClockStep(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	const baseMs int64 = 1_700_000_005_000
	var clock atomic.Int64
	clock.Store(baseMs)
	s.commentNow = clock.Load

	seedCollabOrderCase(t, s.db, "proj", "case-a")
	seedCollabOrderCase(t, s.db, "proj", "case-b")
	ctx := context.Background()

	c1, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-a", "user:a", "A", "step-1", nil, "")
	if aerr != nil {
		t.Fatalf("c1: %v", aerr)
	}
	clock.Store(baseMs - 50)
	c2, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-a", "user:a", "A", "step-2", nil, "")
	if aerr != nil {
		t.Fatalf("c2: %v", aerr)
	}
	clock.Store(baseMs - 100)
	c3, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-a", "user:a", "A", "step-3", nil, "")
	if aerr != nil {
		t.Fatalf("c3: %v", aerr)
	}

	for i, c := range []*CommentItem{c1, c2, c3} {
		if c.CreatedAt != baseMs {
			t.Fatalf("case-a comment %d createdAt=%d, want clamped %d", i+1, c.CreatedAt, baseMs)
		}
	}
	if c1.ID >= c2.ID || c2.ID >= c3.ID {
		t.Fatalf("case-a IDs not strictly increasing: %s, %s, %s", c1.ID, c2.ID, c3.ID)
	}
	asc, _, _, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-a", 10, 0, false)
	if aerr != nil {
		t.Fatalf("ListComments asc: %v", aerr)
	}
	desc, _, _, derr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-a", 10, 0, true)
	if derr != nil {
		t.Fatalf("ListComments desc: %v", derr)
	}
	assertIDSliceEq(t, "backward asc", []string{asc[0].ID, asc[1].ID, asc[2].ID}, []string{c1.ID, c2.ID, c3.ID})
	assertIDSliceEq(t, "backward desc", []string{desc[0].ID, desc[1].ID, desc[2].ID}, []string{c3.ID, c2.ID, c1.ID})

	// Fresh empty-tail Case B at T-50: DB tail is absent, so only the
	// local commentLastMs clamp keeps CreatedAt == baseMs (isolates M2).
	clock.Store(baseMs - 50)
	cb, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-b", "user:a", "A", "fresh-after-step", nil, "")
	if aerr != nil {
		t.Fatalf("case-b create: %v", aerr)
	}
	if cb.CreatedAt != baseMs {
		t.Fatalf("fresh case-b createdAt=%d, want clamped %d (M2)", cb.CreatedAt, baseMs)
	}
	if cb.ID <= c3.ID {
		t.Fatalf("fresh case-b id=%s not > c3=%s", cb.ID, c3.ID)
	}
}

// P3: cross-instance forced lower-nonce floor, legacy "ffff..." random-ID
// row, far-future cross-case non-poisoning, and non-resetting commentSeq
// across a wall-clock tick when two cases share the same future floor.
func TestCollabCommentOrderCrossInstanceLegacyAndIsolation(t *testing.T) {
	t.Parallel()
	const baseMs int64 = 1_700_000_010_000
	ctx := context.Background()

	t.Run("two-services-forced-lower-nonce", func(t *testing.T) {
		t.Parallel()
		d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "test.db"))
		if err != nil {
			t.Fatalf("open db: %v", err)
		}
		t.Cleanup(func() { _ = d.Close() })
		seedCollabOrderCase(t, d, "proj", "case-ha")

		s1 := NewService(d, ExportOptions{})
		s1.commentNow = func() int64 { return baseMs }
		s1.commentNonce = [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
		s1.commentNonceReady = true

		s2 := NewService(d, ExportOptions{})
		s2.commentNow = func() int64 { return baseMs }
		s2.commentNonce = [6]byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
		s2.commentNonceReady = true

		c1, aerr := s1.CreateComment(ctx, model.DefaultOrgID, "proj", "case-ha", "user:a", "A", "pod-1", nil, "")
		if aerr != nil {
			t.Fatalf("s1 create: %v", aerr)
		}
		c2, aerr := s2.CreateComment(ctx, model.DefaultOrgID, "proj", "case-ha", "user:b", "B", "pod-2-a", nil, "")
		if aerr != nil {
			t.Fatalf("s2 first create: %v", aerr)
		}
		c3, aerr := s2.CreateComment(ctx, model.DefaultOrgID, "proj", "case-ha", "user:b", "B", "pod-2-b", nil, "")
		if aerr != nil {
			t.Fatalf("s2 second create: %v", aerr)
		}

		asc, _, _, aerr := s1.ListComments(ctx, model.DefaultOrgID, "proj", "case-ha", 10, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments asc: %v", aerr)
		}
		desc, _, _, derr := s1.ListComments(ctx, model.DefaultOrgID, "proj", "case-ha", 10, 0, true)
		if derr != nil {
			t.Fatalf("ListComments desc: %v", derr)
		}
		assertIDSliceEq(t, "ha asc", []string{asc[0].ID, asc[1].ID, asc[2].ID}, []string{c1.ID, c2.ID, c3.ID})
		assertIDSliceEq(t, "ha desc", []string{desc[0].ID, desc[1].ID, desc[2].ID}, []string{c3.ID, c2.ID, c1.ID})
	})

	t.Run("legacy-random-ffff-row", func(t *testing.T) {
		t.Parallel()
		s := newReqTestService(t)
		s.commentNow = func() int64 { return baseMs }
		seedCollabOrderCase(t, s.db, "proj", "case-legacy")

		const legacyID = "ffffffffffffffffffffffffffffffff"
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at)
			VALUES (?, ?, 'proj', 'case-legacy', 'user:old', 'Old', 'legacy', ?)`),
			legacyID, model.DefaultOrgID, baseMs); err != nil {
			t.Fatalf("seed legacy comment: %v", err)
		}

		c2, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-legacy", "user:new", "New", "fresh", nil, "")
		if aerr != nil {
			t.Fatalf("create after legacy: %v", aerr)
		}
		if c2.CreatedAt != baseMs+1 {
			t.Fatalf("post-legacy createdAt=%d, want %d", c2.CreatedAt, baseMs+1)
		}
		asc, _, _, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-legacy", 10, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments asc: %v", aerr)
		}
		desc, _, _, derr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-legacy", 10, 0, true)
		if derr != nil {
			t.Fatalf("ListComments desc: %v", derr)
		}
		assertIDSliceEq(t, "legacy asc", []string{asc[0].ID, asc[1].ID}, []string{legacyID, c2.ID})
		assertIDSliceEq(t, "legacy desc", []string{desc[0].ID, desc[1].ID}, []string{c2.ID, legacyID})
	})

	t.Run("far-future-isolation-and-tick-non-collision", func(t *testing.T) {
		t.Parallel()
		s := newReqTestService(t)
		var clock atomic.Int64
		clock.Store(baseMs)
		s.commentNow = clock.Load

		seedCollabOrderCase(t, s.db, "proj", "case-fut-a")
		seedCollabOrderCase(t, s.db, "proj", "case-fut-b")
		seedCollabOrderCase(t, s.db, "proj", "case-clean-c")

		const futureMs = baseMs + 86_400_000
		const seedA = "00000000000000000000000000000001"
		const seedB = "00000000000000000000000000000002"
		for _, row := range [][2]string{{"case-fut-a", seedA}, {"case-fut-b", seedB}} {
			if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
				INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at)
				VALUES (?, ?, 'proj', ?, 'user:seed', 'Seed', 'future', ?)`),
				row[1], model.DefaultOrgID, row[0], futureMs); err != nil {
				t.Fatalf("seed future row %v: %v", row, err)
			}
		}

		// Case A is floored to futureMs; Case C stays at truthful baseMs (kills M3b).
		ca1, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-fut-a", "user:a", "A", "after-fut-a", nil, "")
		if aerr != nil {
			t.Fatalf("case-fut-a create: %v", aerr)
		}
		if ca1.CreatedAt < futureMs {
			t.Fatalf("case-fut-a createdAt=%d, want >= %d", ca1.CreatedAt, futureMs)
		}
		cc1, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-clean-c", "user:c", "C", "clean-c", nil, "")
		if aerr != nil {
			t.Fatalf("case-clean-c create: %v", aerr)
		}
		if cc1.CreatedAt != baseMs {
			t.Fatalf("case-clean-c createdAt=%d, want unpoisoned %d (M3b)", cc1.CreatedAt, baseMs)
		}

		// Advance clock T -> T+1 and post on Case B (also floored to futureMs).
		// Resetting commentSeq on ms advance would collide ca1.ID == cb1.ID (kills M3c).
		clock.Store(baseMs + 1)
		cb1, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-fut-b", "user:b", "B", "after-fut-b", nil, "")
		if aerr != nil {
			t.Fatalf("case-fut-b create after tick (M3c): %v", aerr)
		}
		if cb1.ID == ca1.ID {
			t.Fatalf("cross-case PK collision on %s (M3c)", cb1.ID)
		}
		ascA, _, _, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-fut-a", 10, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments case-fut-a: %v", aerr)
		}
		ascB, _, _, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-fut-b", 10, 0, false)
		if aerr != nil {
			t.Fatalf("ListComments case-fut-b: %v", aerr)
		}
		assertIDSliceEq(t, "fut-a asc", []string{ascA[0].ID, ascA[1].ID}, []string{seedA, ca1.ID})
		assertIDSliceEq(t, "fut-b asc", []string{ascB[0].ID, ascB[1].ID}, []string{seedB, cb1.ID})
	})
}

// P4: concurrent root-only creates at frozen T under -race (executed in
// both focused -race runs and Tier 2 `just check`): zero errors, K distinct
// IDs, root-only asc/desc slices are exact mirrors; plus a direct concurrent
// nextCommentStamp leg modeling Postgres's multi-connection Write pool where
// BeginTx does not serialize writers (kills M4 under -race).
func TestCollabCommentOrderConcurrentSameMillisecond(t *testing.T) {
	t.Parallel()
	const fixedMs int64 = 1_700_000_020_000
	const workers = 24

	// Leg 1: concurrent nextCommentStamp on one Service (on SQLite,
	// d.Write.SetMaxOpenConns(1) serializes BeginTx; on Postgres
	// SetMaxOpenConns(8) enters nextCommentStamp concurrently — this leg
	// directly exercises s.commentMu under -race on both dialects).
	stampSvc := &Service{commentNow: func() int64 { return fixedMs }}
	stampStart := make(chan struct{})
	var stampWG sync.WaitGroup
	stampIDs := make([]string, workers)
	stampTS := make([]int64, workers)
	for i := 0; i < workers; i++ {
		stampWG.Add(1)
		go func(idx int) {
			defer stampWG.Done()
			<-stampStart
			stampIDs[idx], stampTS[idx] = stampSvc.nextCommentStamp(false, 0, "")
		}(i)
	}
	close(stampStart)
	stampWG.Wait()

	stampSeen := make(map[string]bool, workers)
	for i := 0; i < workers; i++ {
		assertHex32ID(t, stampIDs[i])
		if stampTS[i] != fixedMs {
			t.Fatalf("concurrent stamp %d ts=%d, want %d", i, stampTS[i], fixedMs)
		}
		if stampSeen[stampIDs[i]] {
			t.Fatalf("duplicate concurrent stamp id %s", stampIDs[i])
		}
		stampSeen[stampIDs[i]] = true
	}

	// Leg 2: end-to-end concurrent CreateComment on one case + ListComments mirror.
	s := newReqTestService(t)
	s.commentNow = func() int64 { return fixedMs }
	seedCollabOrderCase(t, s.db, "proj", "case-conc")
	ctx := context.Background()

	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make([]error, workers)
	ids := make([]string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			it, aerr := s.CreateComment(ctx, model.DefaultOrgID, "proj", "case-conc",
				"user:worker", "Worker", fmt.Sprintf("conc-%02d", idx), nil, "")
			if aerr != nil {
				errs[idx] = fmt.Errorf("worker %d: %s", idx, aerr.Message)
				return
			}
			ids[idx] = it.ID
		}(i)
	}
	close(start)
	wg.Wait()

	seen := make(map[string]bool, workers)
	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("concurrent create failed: %v", errs[i])
		}
		assertHex32ID(t, ids[i])
		if seen[ids[i]] {
			t.Fatalf("duplicate comment id %s", ids[i])
		}
		seen[ids[i]] = true
	}

	asc, total, rootsTotal, aerr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-conc", 100, 0, false)
	if aerr != nil {
		t.Fatalf("ListComments asc: %v", aerr)
	}
	desc, _, _, derr := s.ListComments(ctx, model.DefaultOrgID, "proj", "case-conc", 100, 0, true)
	if derr != nil {
		t.Fatalf("ListComments desc: %v", derr)
	}
	if total != workers || rootsTotal != workers || len(asc) != workers || len(desc) != workers {
		t.Fatalf("counts: total=%d roots=%d asc=%d desc=%d want %d", total, rootsTotal, len(asc), len(desc), workers)
	}
	ascIDs := make([]string, workers)
	descIDs := make([]string, workers)
	for i := 0; i < workers; i++ {
		if asc[i].CreatedAt != fixedMs {
			t.Fatalf("asc[%d] createdAt=%d, want %d", i, asc[i].CreatedAt, fixedMs)
		}
		if i > 0 && asc[i].ID <= asc[i-1].ID {
			t.Fatalf("asc[%d] id=%s not > asc[%d] id=%s", i, asc[i].ID, i-1, asc[i-1].ID)
		}
		ascIDs[i] = asc[i].ID
		descIDs[i] = desc[i].ID
	}
	assertIDSliceEq(t, "root-only desc mirrors asc", descIDs, reverseStrings(ascIDs))
}
