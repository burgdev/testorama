package triage

// openspec fix-triage-followups, design 2.3: T1 — THE BUDGET of the
// pattern verbs (SQLite: the write pool's one connection held elsewhere).
//
// THE LAW (design 2.2, B1): each pattern verb's write transaction, from
// BeginTx to Commit, runs under patternSaveBudget; past it database/sql
// rolls the transaction back (the single writer is released) and the
// verb answers 503 pattern-save-timeout — nothing changed. Only when the
// BUDGET expired under a live caller: a cancel of the caller's own
// context keeps the answer it always had (the control leg).
//
// One leg per verb (the eight of design 2.1): the test holds the write
// pool's one connection with its own transaction, shortens the budget to
// 200 ms and runs the verb in a goroutine under a 10 s watchdog (fifty
// times the bound). GREEN: the answer arrives within the watchdog, is an
// APIError 503 pattern-save-timeout, and after the test's rollback the
// pattern row and the defect are unchanged. M2a (the budget not applied
// in one verb): its leg hangs and the watchdog reds.
//
// The ninth leg, TestPatternVerbBudgetEndsAtTheCommit (the code review of
// record, F1): the budget ends AT THE COMMIT — the rows and the reload
// that follow are never dressed as the budget's 503.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// budgetSnapshot reads the pattern row and the defect a leg's verb
// would change, as two comparable strings.
func budgetSnapshot(t *testing.T, e *matchEnv, patternID, defectID string) (string, string) {
	t.Helper()
	ctx := context.Background()
	var pm, pt string
	var priority, active int
	var matchCount, updated int64
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT message_re, trace_re, priority, active, match_count, updated_at FROM custom_patterns WHERE id = ?`), patternID).
		Scan(&pm, &pt, &priority, &active, &matchCount, &updated); err != nil {
		t.Fatal(err)
	}
	pattern := fmt.Sprintf("pair=(%q,%q) priority=%d active=%d match_count=%d updated_at=%d", pm, pt, priority, active, matchCount, updated)
	var title, state, matchSource string
	var occurrences int
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT title, state, match_source, occurrences, updated_at FROM defects WHERE id = ?`), defectID).
		Scan(&title, &state, &matchSource, &occurrences, &updated); err != nil {
		t.Fatal(err)
	}
	defect := fmt.Sprintf("title=%q state=%s match_source=%s occurrences=%d updated_at=%d", title, state, matchSource, occurrences, updated)
	return pattern, defect
}

func TestPatternVerbBudget(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.ensureP1(t)
	// the world every leg's verb would change: a ref'd replace custom on
	// a defect (the gate set, so the clear reaches its writes), a second
	// defect (the merge's source) and a waiting plugin proposal.
	target, err := e.svc.CreateDefect(ctx, "human", "p1", "budget target", "", "fp-budget-target", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	source, err := e.svc.CreateDefect(ctx, "human", "p1", "budget source", "", "fp-budget-source", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr("budget rule"), TargetDefectID: strPtr(target.ID), Mode: strPtr(ModeReplace)})
	if err != nil {
		t.Fatal(err)
	}
	e.book(t, "acme", prop("k1", `budget\s+proposal`, ""))
	rule := e.ruleID(t, "acme", "k1")

	legs := []struct {
		name string
		run  func(ctx context.Context) error
	}{
		{"SavePatternOverride", func(ctx context.Context) error {
			_, err := e.svc.SavePatternOverride(ctx, "human", "p1", target.ID, "budget rule", `narrow\.rule`, "")
			return err
		}},
		{"ClearPatternOverride", func(ctx context.Context) error {
			_, err := e.svc.ClearPatternOverride(ctx, "human", "p1", target.ID, "")
			return err
		}},
		{"CreateCustomPattern", func(ctx context.Context) error {
			_, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`budget\s+fresh`)})
			return err
		}},
		{"UpdateCustomPattern", func(ctx context.Context) error {
			_, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", p.ID, CustomPatternInput{Priority: intPtr(7)})
			return err
		}},
		{"DeleteCustomPattern", func(ctx context.Context) error {
			return e.svc.DeleteCustomPattern(ctx, "human", "p1", p.ID)
		}},
		{"AcceptPluginRule", func(ctx context.Context) error {
			_, err := e.svc.AcceptPluginRule(ctx, "developer", "p1", rule, CustomPatternInput{})
			return err
		}},
		{"RevokePluginRule", func(ctx context.Context) error {
			return e.svc.RevokePluginRule(ctx, "developer", "p1", rule, "")
		}},
		{"MergeDefects", func(ctx context.Context) error {
			_, err := e.svc.MergeDefects(ctx, "human", "p1", source.ID, target.ID, "", false)
			return err
		}},
	}
	if len(legs) != 8 {
		t.Fatalf("the eight pattern verbs of design 2.1, got %d", len(legs))
	}

	prev := patternSaveBudget
	patternSaveBudget = 200 * time.Millisecond
	t.Cleanup(func() { patternSaveBudget = prev })

	for _, leg := range legs {
		leg := leg
		t.Run(leg.name, func(t *testing.T) {
			beforePattern, beforeDefect := budgetSnapshot(t, e, p.ID, target.ID)
			// the write pool's one connection, held by the test
			held, err := e.d.Write.BeginTx(context.Background(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = held.Rollback() }()
			ch := make(chan error, 1)
			go func() { ch <- leg.run(context.Background()) }()
			var verr error
			select {
			case verr = <-ch:
			case <-time.After(10 * time.Second):
				t.Fatalf("watchdog: %s never answered while the writer was held — the budget is not applied", leg.name)
			}
			var apiErr *ingest.APIError
			if !errors.As(verr, &apiErr) || apiErr.Status != 503 || apiErr.Code != "pattern-save-timeout" {
				t.Fatalf("%s must answer 503 pattern-save-timeout past the budget, got %s: %v", leg.name, apiCode(verr), verr)
			}
			if apiErr.Guidance == "" || apiErr.RetryAfterSeconds <= 0 {
				t.Fatalf("the 503 carries its retry guidance and Retry-After hint: %+v", apiErr)
			}
			if err := held.Rollback(); err != nil {
				t.Fatal(err)
			}
			afterPattern, afterDefect := budgetSnapshot(t, e, p.ID, target.ID)
			if beforePattern != afterPattern || beforeDefect != afterDefect {
				t.Fatalf("nothing changes:\n  pattern before %s\n  pattern after  %s\n  defect before %s\n  defect after  %s",
					beforePattern, afterPattern, beforeDefect, afterDefect)
			}
		})
	}

	// THE CONTROL: a cancel of the CALLER's own context keeps today's
	// answer — the context's error, never the budget's 503 — and at once.
	t.Run("caller-cancelled control", func(t *testing.T) {
		held, err := e.d.Write.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = held.Rollback() }()
		cctx, cancel := context.WithCancel(context.Background())
		cancel()
		ch := make(chan error, 1)
		go func() {
			_, verr := e.svc.SavePatternOverride(cctx, "human", "p1", target.ID, "budget rule", `narrow\.rule`, "")
			ch <- verr
		}()
		select {
		case verr := <-ch:
			if code := apiCode(verr); strings.Contains(code, "pattern-save-timeout") {
				t.Fatalf("a caller's cancel is not the budget's 503: %v", verr)
			}
			if !errors.Is(verr, context.Canceled) {
				t.Fatalf("a caller's cancel keeps today's answer (the context error), got: %v", verr)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("watchdog: the cancelled save never answered")
		}
	})
}

// TestPatternVerbBudgetEndsAtTheCommit is T1's ninth leg (the code review
// of record, F1): the budget ends AT THE COMMIT. Every verb calls done()
// the moment its commit returns; the accept's commit sits in
// acceptPluginRuleTx, and without its own done() the budget's timer ran on
// through the post-commit reload — a reload failing raw under a LIVE caller
// after the expiry was dressed by the verb's defer as 503
// pattern-save-timeout ("was rolled back; nothing changed") for an accept
// that IS committed.
//
// The scene (SQLite): seven of the read pool's eight connections are held
// for good. The save's ONE read before its commit (the breadth preview, on
// the read pool inside the write transaction) takes the eighth and gives it
// back; the audit hook — the first code after the commit — takes it again
// and holds it, so the post-commit reload (GetCustomPattern) starves. The
// accept commits inside the budget; the budget then expires under the live
// caller; the pool closes and the starved reload fails.
//
// GREEN: the answer is the reload's own error, never the 503, and the row
// reads committed. The mutant (the accept's done() removed): the 503
// pattern-save-timeout on a committed row.
func TestPatternVerbBudgetEndsAtTheCommit(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.ensureP1(t)
	e.book(t, "acme", prop("k1", `late\s+reload`, "")) // opt-in off: a waiting proposal
	rule := e.ruleID(t, "acme", "k1")

	const budget = 700 * time.Millisecond
	prev := patternSaveBudget
	patternSaveBudget = budget
	t.Cleanup(func() { patternSaveBudget = prev })

	// seven of the read pool's eight connections, held for good
	held := make([]*sql.Tx, 0, 7)
	for i := 0; i < 7; i++ {
		tx, err := e.d.Read.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("hold read connection %d: %v", i, err)
		}
		held = append(held, tx)
	}
	t.Cleanup(func() {
		for _, tx := range held {
			_ = tx.Rollback()
		}
	})

	// THE EIGHTH: the audit hook takes it and holds it. The hook is the
	// first code after the commit; the preview's connection is back in
	// the pool by then.
	eighth := make(chan *sql.Conn, 1)
	e.svc.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
		conn, cerr := e.d.Read.Conn(ctx)
		if cerr != nil {
			return
		}
		eighth <- conn
	}
	committed := func() bool {
		var acceptedBy string
		return e.d.Write.QueryRowContext(ctx, e.d.Rebind(
			`SELECT COALESCE(accepted_by,'') FROM custom_patterns WHERE id = ?`), rule).Scan(&acceptedBy) == nil && acceptedBy == "developer"
	}

	start := time.Now()
	ch := make(chan error, 1)
	go func() {
		_, verr := e.svc.AcceptPluginRule(ctx, "developer", "p1", rule, CustomPatternInput{})
		ch <- verr
	}()

	// the accept commits INSIDE the budget (the scene's premise)
	deadline := start.Add(5 * time.Second)
	for !committed() {
		select {
		case verr := <-ch:
			t.Fatalf("the verb answered before its reload could starve: %v", verr)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatal("the accept never committed: the preview never got its read")
		}
		time.Sleep(2 * time.Millisecond)
	}
	if took := time.Since(start); took >= budget {
		t.Fatalf("the accept committed at %v, past the %v budget: not the scene under test", took, budget)
	}
	select {
	case <-eighth:
	case <-time.After(5 * time.Second):
		t.Fatal("the audit hook never took the eighth read connection")
	}
	// the reload starves while the budget expires under the live caller
	select {
	case verr := <-ch:
		t.Fatalf("the reload got a connection and the verb answered %v: the scene did not reproduce", verr)
	case <-time.After(time.Until(start.Add(budget + 250*time.Millisecond))):
	}
	// the pool closes: the starved reload fails
	_ = e.d.Read.Close()
	var verr error
	select {
	case verr = <-ch:
	case <-time.After(10 * time.Second):
		t.Fatal("watchdog: the verb never answered after the pool closed")
	}
	if !committed() {
		t.Fatal("the accept must stand committed (the reload is after the commit)")
	}
	var apiErr *ingest.APIError
	if errors.As(verr, &apiErr) && apiErr.Code == "pattern-save-timeout" {
		t.Fatalf("a COMMITTED accept answered %s %q — the budget outlived its commit (the reload failed raw under a live caller)", apiErr.Code, apiErr.Message)
	}
	if verr == nil || !strings.Contains(verr.Error(), "load custom pattern") {
		t.Fatalf("the answer is the reload's own error, never the budget's, got %v", verr)
	}
}
