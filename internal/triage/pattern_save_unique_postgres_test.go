package triage

// openspec fix-triage-followups, design 5.3: D0 and D1 — THE HONEST 409
// for a pattern row's unique violation on every engine.
//
// D0 (SQLite, every run): isUniqueViolation answers true for SQLite's
// text, for pgx's text and for the SQLSTATE alone, false for a plain
// error. M5a (R1 reverted) reds it in milliseconds.
//
// D1 (Postgres, the testcontainers precedent; skips loudly without
// docker): the test's T0 holds the winning pair X UNCOMMITTED; the verb
// under test passes its probe (READ COMMITTED does not see T0) and
// blocks on the active-pair index; the test sees the waiter and commits
// T0. GREEN per leg — Create, Update, the verb and Accept answer the
// dedup 409 naming T0's row; the merge succeeds with reason
// pattern-conflict and its source voided. M5a (R1 reverted): every leg
// answers 500. M5b (R2's savepoint removed): four legs answer 500
// ("current transaction is aborted") and the merge leg fails.

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
)

func TestUniqueViolationRecognisedOnBothEngines(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  string
		want bool
	}{
		{"SQLite's text", "constraint failed: UNIQUE constraint failed: custom_patterns.project_id, custom_patterns.message_re, custom_patterns.trace_re (2067)", true},
		{"pgx's text", `ERROR: duplicate key value violates unique constraint "uq_custom_patterns_pair" (SQLSTATE 23505)`, true},
		{"the SQLSTATE alone", "ERROR: duplicate key value violates unique constraint (SQLSTATE 23505)", true},
		{"an aborted transaction (25P02)", "ERROR: current transaction is aborted, commands ignored until end of transaction block (SQLSTATE 25P02)", false},
		{"a deadlock (40P01)", "ERROR: deadlock detected (SQLSTATE 40P01)", false},
	} {
		var err error
		if tc.err != "" {
			err = errors.New(tc.err)
		}
		if got := isUniqueViolation(err); got != tc.want {
			t.Errorf("%s: isUniqueViolation = %v, want %v (%q)", tc.name, got, tc.want, tc.err)
		}
	}
	if isUniqueViolation(nil) {
		t.Error("a nil error is no violation")
	}
}

// uniqueWorld is one D1 leg's seeded rows.
type uniqueWorld struct {
	patternID, defectID, sourceID string
}

// uniqueLeg is one verb that writes a pattern row: the winning pair X
// (T0's uncommitted row), the fixture on a fresh project, the verb, and
// whether it answers the dedup 409 (the merge answers success with its
// reason instead).
type uniqueLeg struct {
	name    string
	pair    [2]string
	seed    func(t *testing.T, e *pgSaveEnv, project string) uniqueWorld
	run     func(ctx context.Context, e *pgSaveEnv, project string, w uniqueWorld) error
	want409 bool
}

func uniqueLegs() []uniqueLeg {
	racing := [2]string{"boom racing pair", `racing\.pair`}
	return []uniqueLeg{
		{name: "CreateCustomPattern", pair: racing, want409: true,
			run: func(ctx context.Context, e *pgSaveEnv, project string, _ uniqueWorld) error {
				_, err := e.svc.CreateCustomPattern(ctx, "human", project, CustomPatternInput{
					MessageRe: strPtr(racing[0]), TraceRe: strPtr(racing[1])})
				return err
			}},
		{name: "UpdateCustomPattern (the pair moves onto X)", pair: racing, want409: true,
			seed: func(t *testing.T, e *pgSaveEnv, project string) uniqueWorld {
				t.Helper()
				p, err := e.svc.CreateCustomPattern(context.Background(), "human", project, CustomPatternInput{MessageRe: strPtr("boom edit me")})
				if err != nil {
					t.Fatal(err)
				}
				return uniqueWorld{patternID: p.ID}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w uniqueWorld) error {
				_, err := e.svc.UpdateCustomPattern(ctx, "human", project, w.patternID, CustomPatternInput{
					MessageRe: strPtr(racing[0]), TraceRe: strPtr(racing[1])})
				return err
			}},
		// the verb's CREATE branch: a defect with no custom yet (its INSERT
		// meets the winner); the edit branch rides the merge leg below.
		{name: "SavePatternOverride (the verb's create branch)", pair: racing, want409: true,
			seed: func(t *testing.T, e *pgSaveEnv, project string) uniqueWorld {
				t.Helper()
				return uniqueWorld{defectID: e.seedDefect(t, project, "verb target")}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w uniqueWorld) error {
				_, err := e.svc.SavePatternOverride(ctx, "human", project, w.defectID, racing[0], racing[1], "")
				return err
			}},
		{name: "AcceptPluginRule (the compare-and-set lands on X)", pair: racing, want409: true,
			seed: func(t *testing.T, e *pgSaveEnv, project string) uniqueWorld {
				t.Helper()
				if _, err := e.svc.ProposePluginRules(context.Background(), project, e.org, "acme",
					[]plugin.RuleProposal{prop("k1", "boom proposal", "")}); err != nil {
					t.Fatal(err)
				}
				return uniqueWorld{patternID: e.ruleOf(t, project, "acme", "k1")}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w uniqueWorld) error {
				_, err := e.svc.AcceptPluginRule(ctx, "developer", project, w.patternID, CustomPatternInput{
					MessageRe: strPtr(racing[0]), TraceRe: strPtr(racing[1])})
				return err
			}},
		// the merge broadens through the verb's EDIT branch: the union of
		// the two ref'd pairs IS X; the broaden loses the pair and the
		// merge skips with reason pattern-conflict, holding.
		{name: "MergeDefects (the broaden loses the pair)", pair: [2]string{"boom merged pair", `(?:code\.a|code\.b)`},
			seed: func(t *testing.T, e *pgSaveEnv, project string) uniqueWorld {
				t.Helper()
				d := e.seedDefect(t, project, "merge target")
				p := e.seedRefdReplace(t, project, d, "boom merged pair", `code\.a`)
				s := e.seedDefect(t, project, "merge source")
				e.seedRefdReplace(t, project, s, "boom merged pair", `code\.b`)
				return uniqueWorld{patternID: p, defectID: d, sourceID: s}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w uniqueWorld) error {
				res, err := e.svc.MergeDefects(ctx, "human", project, w.sourceID, w.defectID, "", false)
				if err != nil {
					return err
				}
				if res.Reason != "pattern-conflict" || res.Broadened {
					return errors.New("the merge must skip the broaden with reason pattern-conflict, got reason " + res.Reason)
				}
				if res.Source == nil || res.Source.MatchSource != MatchOverride {
					return errors.New("the merge must still void its source (match_source override)")
				}
				return nil
			}},
	}
}

func TestPatternRowUniqueViolationIs409OnPostgres(t *testing.T) {
	e := startSavePostgres(t, "the unique-violation pin D1")
	for i, leg := range uniqueLegs() {
		leg := leg
		t.Run(leg.name, func(t *testing.T) {
			ctx := context.Background()
			project := "p-dup-" + strconv.Itoa(i)
			e.seedProject(t, project)
			w := uniqueWorld{}
			if leg.seed != nil {
				w = leg.seed(t, e, project)
			}
			// T0 holds the winning pair X, uncommitted: the verb's probe
			// (READ COMMITTED) does not see it.
			winner := model.NewID(model.PrefixPattern)
			t0, err := e.d.Write.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = t0.Rollback() }()
			if _, err := t0.ExecContext(ctx, e.d.Rebind(
				`INSERT INTO custom_patterns (id, project_id, message_re, trace_re, target_defect_id,
				     priority, mode, auto_merge, created_by, created_at, updated_at, active)
				 VALUES (?, ?, ?, ?, NULL, 0, 'replace', 1, 'human', 1, 1, 1)`),
				winner, project, leg.pair[0], leg.pair[1]); err != nil {
				t.Fatalf("T0 holds the winning pair: %v", err)
			}

			// the verb passes its probe and blocks on the unique index.
			verbCh := make(chan error, 1)
			go func() { verbCh <- leg.run(ctx, e, project, w) }()
			e.awaitWaiters(t, 1, verbCh, leg.name)

			// the winner commits: the blocked write meets its committed row.
			if err := t0.Commit(); err != nil {
				t.Fatalf("T0 commits: %v", err)
			}
			var verr error
			select {
			case verr = <-verbCh:
			case <-time.After(30 * time.Second):
				t.Fatalf("the verb never finished after T0's commit; the backends: %s", pgBackends(t, ctx, e.d))
			}
			if !leg.want409 {
				if verr != nil {
					t.Fatalf("the merge must hold with its reason, got: %v", verr)
				}
				// the broaden wrote nothing: the target's custom keeps its pair
				var msg, trace string
				if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
					`SELECT message_re, trace_re FROM custom_patterns WHERE id = ?`), w.patternID).Scan(&msg, &trace); err != nil {
					t.Fatal(err)
				}
				if msg != "boom merged pair" || trace != `code\.a` {
					t.Fatalf("the skipped broaden must write nothing: the custom reads (%q, %q)", msg, trace)
				}
				return
			}
			var apiErr *ingest.APIError
			if !errors.As(verr, &apiErr) || apiErr.Status != 409 {
				t.Fatalf("the unique violation must answer the dedup 409 on Postgres (asAPIErr would answer %s): %v", httpClassOf(verr), verr)
			}
			if !strings.Contains(apiErr.Message, winner) {
				t.Fatalf("the 409 must name the winner %s: %s", winner, apiErr.Message)
			}
		})
	}
}

// httpClassOf renders an error's HTTP class the server's mapper would
// answer (the failure trace of a leg: a raw 500 reads "500 internal").
func httpClassOf(err error) string {
	var apiErr *ingest.APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code
	}
	return "500 internal"
}
