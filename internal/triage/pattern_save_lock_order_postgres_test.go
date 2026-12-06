package triage

// openspec fix-triage-followups, design 1.3: L1 — THE LOCK ORDER of the
// pattern save family on Postgres (the package's testcontainers
// precedent, TestPluginRuleOffWaitsForABookingOnPostgres; it skips loudly
// without docker). SQLite's one writer cannot interleave two writers, so
// the cycle is Postgres-only.
//
// THE LAW (design 1.2): a save holds the row lock of every defects row
// it will write BEFORE it writes an existing custom_patterns row — the
// live attach's own order (attachTx locks the defect, bumpPatternMatchTx
// bumps the pattern last). One leg per writer; each leg, four steps:
//
//  1. the test's transaction L takes the live attach's defect-row lock
//     the way attachTx takes it (attachTx's UPDATE defects, no-op form)
//     — on a defect the save writes after its pattern row: the narrowing
//     legs carry the occurrence the save splits off (its recount), the
//     merge a source occurrence the void pins to the target, the release
//     legs the gate the clear restores, the revoke its suggestion row;
//  2. the verb starts and WAITS: one waiter shows in pg_locks;
//  3. ORDER: a third transaction, under SET LOCAL lock_timeout, runs a
//     no-op UPDATE on the pattern row P — it SUCCEEDS: the verb has not
//     locked P;
//  4. L runs the real bumpPatternMatchTx on P and commits — NO DEADLOCK:
//     L's bump and commit succeed, the verb succeeds, nothing carries 40P01.
//
// M1 (the helper's call removed from one writer): step 3 reds — the
// probe times out on the locked P (55P03) — and step 4 reds where the
// row routes live attaches: 40P01 from L's bump or from the verb. Both
// steps run and both report, so one mutant run shows both reds.

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/plugin"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// pgSaveEnv is a migrated Postgres with the triage service on it and its
// one seeded project's org: the fixture of the two Postgres pins (L1
// here, D1 in pattern_save_unique_postgres_test.go). Skips loudly when
// docker is unavailable.
type pgSaveEnv struct {
	d   *db.DB
	svc *Service
	org string
}

func startSavePostgres(t *testing.T, pin string) *pgSaveEnv {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — %s skipped (SQLite's single writer cannot interleave two writers): %v", pin, err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	var org string
	if err := d.Read.QueryRowContext(ctx, `SELECT org_id FROM projects WHERE id = 'p1'`).Scan(&org); err != nil {
		t.Fatal(err)
	}
	return &pgSaveEnv{d: d, svc: NewService(d, DefaultSettings()), org: org}
}

// seedProject gives one leg its own project (the legs share the container).
func (e *pgSaveEnv) seedProject(t *testing.T, id string) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`), id, id); err != nil {
		t.Fatalf("seed project %s: %v", id, err)
	}
}

// seedDefect creates one defect through the product's own writer and
// answers its id (the fingerprint is the leg's own: unique per project).
func (e *pgSaveEnv) seedDefect(t *testing.T, project, title string) string {
	t.Helper()
	d, err := e.svc.CreateDefect(context.Background(), "seed", project, title, "", "fp-"+project+"-"+title, nil, nil, "")
	if err != nil {
		t.Fatalf("seed defect %q: %v", title, err)
	}
	return d.ID
}

// seedRefdReplace creates one ref'd replace custom targeting the defect
// (the no-resurrection gate sets with it) and answers the pattern's id.
func (e *pgSaveEnv) seedRefdReplace(t *testing.T, project, defectID, messageRe, traceRe string) string {
	t.Helper()
	in := CustomPatternInput{MessageRe: strPtr(messageRe), TargetDefectID: strPtr(defectID), Mode: strPtr(ModeReplace)}
	if traceRe != "" {
		in.TraceRe = strPtr(traceRe)
	}
	p, err := e.svc.CreateCustomPattern(context.Background(), "human", project, in)
	if err != nil {
		t.Fatalf("seed the ref'd replace %q on %s: %v", messageRe, defectID, err)
	}
	return p.ID
}

// seedOccurrence attaches one failed result to a defect as a match-kind
// occurrence: a finished testrun, its case, a result carrying the message
// and trace the narrowing reads, and the occurrence row.
func (e *pgSaveEnv) seedOccurrence(t *testing.T, project, defectID, message, trace string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	suffix := defectID[len(defectID)-6:]
	run, tc, res := "l-"+project, "c-"+suffix+project, "r-"+suffix+project
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(q), args...); err != nil {
			t.Fatalf("seed the occurrence on %s [%s]: %v", defectID, q[:40], err)
		}
	}
	exec(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_failed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'failed', ?, ?, 1, 1)`, run, project, "ref-"+run, now, now)
	exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'history-id', ?, ?, ?, ?)`, tc, project, "sk-"+tc, "Case "+tc, tc, run, now)
	// the rid is the Go-side deterministic hash (model.InternalRid): a
	// SQL random() is a fraction on Postgres and abs() of it rounds to 0
	exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, stable_key, message, trace, created_at)
		VALUES (?, ?, ?, ?, ?, 'r.json', 1, 'failed', ?, ?, ?, ?)`, model.InternalRid(res), res, run, project, tc, "sk-"+tc, message, trace, now)
	// link_kind is spelled out: the column DEFAULTS to 'manual', and the
	// narrowing and the release walk the MATCH-kind rows alone
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		VALUES (?, ?, ?, ?, ?, ?, 'match')`, defectID, res, project, tc, run, now)
}

// patternBornOf answers the pattern-born defect of a pair.
func (e *pgSaveEnv) patternBornOf(t *testing.T, project, messageRe, traceRe string) string {
	t.Helper()
	var id string
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT id FROM defects WHERE project_id = ? AND fingerprint = ? AND fp_type = ?`),
		project, patternFingerprintOf(messageRe, traceRe), patternFPType(messageRe, traceRe)).Scan(&id); err != nil {
		t.Fatalf("the pattern-born defect of %q: %v", messageRe, err)
	}
	return id
}

// ruleOf answers a plugin's rule row id by key (its live content).
func (e *pgSaveEnv) ruleOf(t *testing.T, project, pluginID, key string) string {
	t.Helper()
	var id string
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT id FROM custom_patterns WHERE project_id = ? AND proposed_by = ? AND rule_key = ? ORDER BY created_at DESC, id DESC LIMIT 1`),
		project, "plugin:"+pluginID, key).Scan(&id); err != nil {
		t.Fatalf("the rule %s/%s: %v", pluginID, key, err)
	}
	return id
}

// waiters counts the container's backends waiting for a row lock or a
// transaction (pg_locks waiters, the precedent's query).
func (e *pgSaveEnv) waiters(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM pg_locks WHERE locktype IN ('transactionid', 'tuple') AND NOT granted`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// awaitWaiters waits until at least want backends wait; a verb that
// finishes first (early) is the failure it names.
func (e *pgSaveEnv) awaitWaiters(t *testing.T, want int, early <-chan error, what string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for e.waiters(t) < want {
		select {
		case err := <-early:
			t.Fatalf("%s finished while the test held the row: it never waited (err: %v)", what, err)
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s never waited for the held row; the backends: %s", what, pgBackends(t, context.Background(), e.d))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// carriesDeadlock says whether an error is Postgres's deadlock abort.
func carriesDeadlock(err error) bool {
	return err != nil && strings.Contains(err.Error(), "40P01")
}

// lockWorld is one leg's seeded world: the defect whose row a live
// attach holds (the row the save must lock first), the pattern row the
// verb writes, the custom-proposed open suggestion the attach holds too
// ("" when the leg has none) and the merge's source defect.
type lockWorld struct {
	defectID, patternID, suggestionID, sourceID string
}

// lockLeg is one writer under the law: its fixture on a fresh project,
// and the verb.
type lockLeg struct {
	name string
	seed func(t *testing.T, e *pgSaveEnv, project string) lockWorld
	run  func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error
}

func lockLegs() []lockLeg {
	// a ref'd replace custom on a fresh defect: the shape Update, the
	// verb's edit, Delete, the clear and the merge lock through.
	// withOccurrence adds the match-kind occurrence the custom's pair
	// covers (the narrowing splits it off and recounts the defect — the
	// save's own write on the row a live attach holds).
	refd := func(t *testing.T, e *pgSaveEnv, project, msgRe, traceRe string, withOccurrence bool) lockWorld {
		t.Helper()
		d := e.seedDefect(t, project, "lock target "+msgRe)
		w := lockWorld{defectID: d, patternID: e.seedRefdReplace(t, project, d, msgRe, traceRe)}
		if withOccurrence {
			e.seedOccurrence(t, project, d, msgRe, "at "+strings.ReplaceAll(traceRe, `\`, "")+" (x.ts:1)")
		}
		return w
	}
	return []lockLeg{
		{name: "UpdateCustomPattern (a narrowing edit)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				return refd(t, e, project, "boom update", `code\.wide`, true)
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				_, err := e.svc.UpdateCustomPattern(ctx, "human", project, w.patternID, CustomPatternInput{
					TraceRe: strPtr(`code\.narrow`), ConfirmBreadth: true})
				return err
			}},
		{name: "SavePatternOverride (the verb's edit)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				return refd(t, e, project, "boom verb", `code\.wide`, true)
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				_, err := e.svc.SavePatternOverride(ctx, "human", project, w.defectID, "boom verb", `code\.narrow`, "")
				return err
			}},
		// ACCEPT pins the ORDER honestly (design 1.2): an auto_merged row
		// is inert for bumps until its commit, so no live attach can wait
		// for it; its lock is the uniform law. The edited standalone
		// rehashes the old pair's pattern-born defect AFTER the
		// compare-and-set — the row this leg's L holds.
		{name: "AcceptPluginRule (an auto_merged standalone, regex edited)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				t.Helper()
				ctx := context.Background()
				if _, err := e.svc.SetPluginRuleOptIn(ctx, "admin", project, "acme", true); err != nil {
					t.Fatal(err)
				}
				b, err := e.svc.ProposePluginRules(ctx, project, e.org, "acme", []plugin.RuleProposal{prop("k1", "boom accept", "")})
				if err != nil {
					t.Fatal(err)
				}
				if b.Merged != 1 {
					t.Fatalf("the rule must merge under the ON it read: %+v", b)
				}
				return lockWorld{defectID: e.patternBornOf(t, project, "boom accept", ""), patternID: e.ruleOf(t, project, "acme", "k1")}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				_, err := e.svc.AcceptPluginRule(ctx, "developer", project, w.patternID, CustomPatternInput{MessageRe: strPtr("boom accept edited")})
				return err
			}},
		{name: "DeleteCustomPattern",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				return refd(t, e, project, "boom delete", "", false)
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				return e.svc.DeleteCustomPattern(ctx, "human", project, w.patternID)
			}},
		{name: "ClearPatternOverride (the verb's clear)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				return refd(t, e, project, "boom clear", "", false)
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				_, err := e.svc.ClearPatternOverride(ctx, "human", project, w.defectID, "")
				return err
			}},
		// N1 (the spec review's round 2): the attach also holds the
		// suggestion row BEFORE its bump (attachTx's UPDATE
		// triage_suggestions), and the revoke of an active standalone
		// writes no defect first — without the lock its pattern-row write
		// preceded the suggestion release: the attach held (D, S) and
		// waited P, the revoke P and S. L holds S too.
		{name: "RevokePluginRule (an accepted standalone; a custom-proposed open suggestion)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				t.Helper()
				ctx := context.Background()
				if _, err := e.svc.ProposePluginRules(ctx, project, e.org, "acme", []plugin.RuleProposal{prop("k1", "boom revoke", "")}); err != nil {
					t.Fatal(err)
				}
				p := e.ruleOf(t, project, "acme", "k1")
				if _, err := e.svc.AcceptPluginRule(ctx, "developer", project, p, CustomPatternInput{}); err != nil {
					t.Fatal(err)
				}
				d := e.patternBornOf(t, project, "boom revoke", "")
				sg := model.NewID(model.PrefixSuggestion)
				if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
					`INSERT INTO triage_suggestions (id, project_id, kind, fingerprint, fp_type, defect_id, category, state,
					 sample_status, sample_message, sample_trace, occurrences, confidence, proposed_by, first_seen_at, last_seen_at, updated_at)
					 VALUES (?, ?, 'fingerprint', ?, ?, ?, 'product', 'open', 'failed', 'boom revoke', '', 1, 'high', 'custom', 1, 1, 1)`),
					sg, project, patternFingerprintOf("boom revoke", ""), patternFPType("boom revoke", ""), d); err != nil {
					t.Fatalf("seed the custom-proposed open suggestion: %v", err)
				}
				return lockWorld{defectID: d, patternID: p, suggestionID: sg}
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				return e.svc.RevokePluginRule(ctx, "developer", project, w.patternID, "")
			}},
		// the merge broadens through the verb's edit branch: the union of
		// the two ref'd pairs differs from the target's custom's pair.
		{name: "MergeDefects (the broaden, through the verb's edit branch)",
			seed: func(t *testing.T, e *pgSaveEnv, project string) lockWorld {
				t.Helper()
				w := refd(t, e, project, "boom merge", `code\.a`, false)
				w.sourceID = e.seedDefect(t, project, "lock source boom merge")
				e.seedRefdReplace(t, project, w.sourceID, "boom merge", `code\.b`)
				// the void pins the source's occurrence to the target: the
				// attach's UPDATE defects is the merge's write on it
				e.seedOccurrence(t, project, w.sourceID, "boom merge", "at code.b (y.ts:2)")
				return w
			},
			run: func(ctx context.Context, e *pgSaveEnv, project string, w lockWorld) error {
				_, err := e.svc.MergeDefects(ctx, "human", project, w.sourceID, w.defectID, "", false)
				return err
			}},
	}
}

func TestPatternSaveLockOrderOnPostgres(t *testing.T) {
	e := startSavePostgres(t, "the lock-order pin L1")
	for i, leg := range lockLegs() {
		leg := leg
		t.Run(leg.name, func(t *testing.T) {
			project := fmt.Sprintf("p-lock-%d", i)
			e.seedProject(t, project)
			w := leg.seed(t, e, project)
			ctx := context.Background()

			// 1. L takes the live attach's defect-row lock the way attachTx
			// takes it (its UPDATE defects statement on D, no-op form); the
			// suggestion row too when the leg has one (attachTx's UPDATE
			// triage_suggestions precedes its bump).
			live, err := e.d.Write.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = live.Rollback() }()
			if _, err := live.ExecContext(ctx, e.d.Rebind(
				`UPDATE defects SET updated_at = updated_at WHERE id = ?`), w.defectID); err != nil {
				t.Fatalf("L takes the defect row: %v", err)
			}
			if w.suggestionID != "" {
				if _, err := live.ExecContext(ctx, e.d.Rebind(
					`UPDATE triage_suggestions SET updated_at = updated_at WHERE id = ?`), w.suggestionID); err != nil {
					t.Fatalf("L takes the suggestion row: %v", err)
				}
			}

			// 2. the verb starts and waits for the held row.
			verbCh := make(chan error, 1)
			go func() { verbCh <- leg.run(ctx, e, project, w) }()
			e.awaitWaiters(t, 1, verbCh, leg.name)

			// 3. ORDER: a third transaction, under SET LOCAL lock_timeout,
			// no-ops the pattern row: it must SUCCEED.
			probe, err := e.d.Write.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := probe.ExecContext(ctx, `SET LOCAL lock_timeout = '3s'`); err != nil {
				t.Fatal(err)
			}
			if _, perr := probe.ExecContext(ctx, e.d.Rebind(
				`UPDATE custom_patterns SET updated_at = updated_at WHERE id = ?`), w.patternID); perr != nil {
				_ = probe.Rollback()
				t.Errorf("step 3 (ORDER): the probe on the pattern row did not succeed — the verb locked the pattern row before the defect row: %v", perr)
			} else if perr := probe.Commit(); perr != nil {
				_ = probe.Rollback()
				t.Errorf("step 3 (ORDER): the probe's commit: %v", perr)
			}

			// 4. L runs the real bump on the pattern row and commits: no
			// deadlock — the verb waited for the defect, never the pattern.
			berr := e.svc.bumpPatternMatchTx(ctx, live, w.patternID)
			var cerr error
			if berr == nil {
				cerr = live.Commit()
			} else {
				_ = live.Rollback()
			}
			var verr error
			select {
			case verr = <-verbCh:
			case <-time.After(30 * time.Second):
				t.Fatalf("step 4: the verb never finished after L's commit")
			}
			if berr != nil || cerr != nil {
				t.Errorf("step 4 (NO DEADLOCK): the live attach's bump or commit failed — bump: %v, commit: %v", berr, cerr)
			}
			if verr != nil {
				t.Errorf("step 4 (NO DEADLOCK): the verb failed: %v", verr)
			}
			for _, err := range []error{berr, cerr, verr} {
				if carriesDeadlock(err) {
					t.Errorf("step 4 (NO DEADLOCK): 40P01 — the save and the live attach closed a lock cycle: %v", err)
				}
			}
		})
	}
}
