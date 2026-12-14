package ingest

// analytics.go — the ingest-side analytics hooks (openspec
// add-analytics-foundations, section 1): everything that rides a testRun
// PROPERTY WRITE, inside the caller's transaction.
//
//   1. Milestone derivation — db.DeriveTestRunMilestone. The engine is
//      law (manual assignment always wins; idempotent; auto-materialize
//      under the per-project cap, never a batch failure); ingest only
//      ever CALLS it, on every property write — properties arrive late
//      (env file, executor, finish body), so the derivation re-runs per
//      write by design.
//   2. property_keys first-seen — the typed-dimension registry grows a
//      row at first sight (insert-only, never rewritten). The type scan
//      (query.InferPropertyTypes) stays the reconcile surface; this hook
//      is the cheaper incremental, mirroring discoverLabelKinds.
//   3. testrun_derived maintenance — the named groups of CONFIRMED
//      regex keys materialize for the written run; the bounded
//      incremental of query's ProjectDerivedProps reconcile pass.

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// afterPropertyWritesTx runs the trio after testRun property writes,
// INSIDE the caller's transaction (batch commit, run create). written is
// the union of property rows this call wrote (executor + file lanes);
// empty means no write happened and nothing runs. A real DB failure
// fails the caller's transaction like any other write would. The
// milestone derivation OUTCOME rides back to the caller: a capped
// auto-materialize (Action=MilestoneDeriveCapped) carries the warning
// text the batch response surfaces — an outcome, never a failure.
func (s *Service) afterPropertyWritesTx(ctx context.Context, ex db.MilestoneExecer,
	org, projectID, runID string, written []model.Property, now int64) (db.MilestoneDeriveOutcome, error) {
	if len(written) == 0 {
		return db.MilestoneDeriveOutcome{}, nil
	}
	der, err := s.db.DeriveTestRunMilestone(ctx, ex, org, projectID, runID, now)
	if err != nil {
		return db.MilestoneDeriveOutcome{}, fmt.Errorf("milestone derivation: %w", err)
	}
	if err := s.discoverPropertyKeys(ctx, ex, projectID, written, now); err != nil {
		return der, err
	}
	return der, s.maintainDerivedPropsTx(ctx, ex, org, projectID, runID)
}

// afterPropertyWritesStandalone is the best-effort twin for the
// standalone executor-context writes (explicit finish body, idempotent
// re-create): same trio on the write pool, outside any transaction.
// Failures log and never fail the API call — the engine is idempotent
// and the scan + project pass reconcile any drift.
// B5-04 (fix-b5-quick): the pass runs under the bounded busy-retry — the
// "analytics: run lookup … database is locked" failure in the Block 5
// burst was this lane losing the write pool to ingest; a restart
// converges (the engine is idempotent), the residual logs once.
func (s *Service) afterPropertyWritesStandalone(ctx context.Context, runID string, written []model.Property) {
	if len(written) == 0 {
		return
	}
	_, err := retryOnBusy(ctx, busyRetryAttempts, busyRetryPause, func() (struct{}, error) {
		return struct{}{}, s.afterPropertyWritesStandaloneOnce(ctx, runID, written)
	})
	if err != nil {
		s.log.Error("analytics after property write", "testrun", runID, "err", err.Error())
	}
}

// afterPropertyWritesStandaloneOnce is the retried body: the run lookup
// plus the milestone/property trio, returning errors for the busy-retry
// seam instead of logging them per attempt.
func (s *Service) afterPropertyWritesStandaloneOnce(ctx context.Context, runID string, written []model.Property) error {
	var org, projectID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT org_id, project_id FROM testruns WHERE id = ?`), runID).Scan(&org, &projectID); err != nil {
		return fmt.Errorf("analytics run lookup: %w", err)
	}
	der, err := s.afterPropertyWritesTx(ctx, s.db.Write, org, projectID, runID, written, nowMillis())
	if err != nil {
		return err
	}
	// The capped outcome has no batch response to ride here (the finish
	// body's standalone write) — the guard-rail text logs; the run detail
	// surface (query lane) reads the assignment itself.
	if der.Action == db.MilestoneDeriveCapped {
		s.log.Warn("milestone auto-create cap held the run unassigned",
			"testrun", runID, "milestone", der.Name, "warning", der.Warning)
	}
	return nil
}

// --- property precedence (the shared winner law) --------------------------------
//
// propSourceRank mirrors the precedence law of model/milestones.go
// (api > ci > executor > transform:<id> > file). Kept local because the
// model half is engine-internal.
func propSourceRank(source string) int {
	switch {
	case source == "api":
		return 0
	case source == "ci":
		return 1
	case source == "executor":
		return 2
	case strings.HasPrefix(source, "transform:"):
		return 3
	default:
		return 4
	}
}

// winningPropValues reduces property rows to ONE value per key by the
// precedence law. At EQUAL rank the later row wins — the file lane's
// upsert semantics (a re-uploaded environment.properties carries the
// run's current state), unlike the engine's read-side reducer whose
// input holds at most one row per (key, source).
func winningPropValues(props []model.Property) map[string]string {
	best := map[string]int{}
	out := map[string]string{}
	for _, p := range props {
		v := strings.TrimSpace(p.Value)
		if v == "" {
			continue
		}
		rank := propSourceRank(p.Source)
		if prev, ok := best[p.Key]; !ok || rank <= prev {
			best[p.Key] = rank
			out[p.Key] = v
		}
	}
	return out
}

// --- property_keys first-seen ----------------------------------------------------

// propKeyRegistryMax bounds one write's distinct-key fan (a rail: batch
// content already bounds it; the registry stays sane under hostile env
// files).
const propKeyRegistryMax = 256

// registryKeyOk guards registry keys: non-empty, ≤128 chars, no control
// characters (label kinds shape-check; property keys from env files get
// the same sanity rail).
func registryKeyOk(k string) bool {
	if k == "" || len(k) > 128 {
		return false
	}
	for _, c := range k {
		if c < 0x20 || c == 0x7f {
			return false
		}
	}
	return true
}

// discoverPropertyKeys registers first-seen property keys as 'inferred'
// property_keys rows: insert-only (ON CONFLICT DO NOTHING — a confirmed
// row is operator truth and never touched), seeded with the type the
// user law asks for — auto-inferred ON FIRST SEEN from the winning
// value's shape. The scan refreshes the confidence counters later.
func (s *Service) discoverPropertyKeys(ctx context.Context, ex db.MilestoneExecer,
	projectID string, written []model.Property, now int64) error {
	winners := winningPropValues(written)
	keys := make([]string, 0, len(winners))
	for k, v := range winners {
		if v == "" || !registryKeyOk(k) {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Strings(keys) // deterministic write order
	if len(keys) > propKeyRegistryMax {
		keys = keys[:propKeyRegistryMax]
	}
	for _, k := range keys {
		t := model.InferPropType(winners[k])
		matching := 0
		if t != model.PropTypeText {
			matching = 1
		}
		if _, err := ex.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
				values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
			VALUES ((SELECT org_id FROM projects WHERE id = ?), ?, ?, '', ?, '', 'inferred', 1, ?, 1, ?, ?, 'system')
			ON CONFLICT(project_id, key) DO NOTHING`),
			projectID, projectID, k, string(t), matching, now, now); err != nil {
			return fmt.Errorf("property key discovery %s: %w", k, err)
		}
	}
	return nil
}

// --- derived-group maintenance ---------------------------------------------------

// derivedKeysMax bounds the regex-key set considered per write (the
// confirmed regex keys are operator-curated; the bound is a rail, not a
// spec) — with MaxDerivedGroups groups per key the derived fan is
// bounded by construction.
const derivedKeysMax = 64

// maintainDerivedPropsTx materializes named-group derived rows
// (testrun_derived) for the run's CONFIRMED regex keys — the bounded
// incremental of query's ProjectDerivedProps pass (that pass stays the
// reconcile surface: first-seen for existing data, after regex changes).
// Values reduce over the run's CURRENT properties by the precedence law
// — the same winner the engine and RSQL see.
func (s *Service) maintainDerivedPropsTx(ctx context.Context, ex db.MilestoneExecer,
	org, projectID, runID string) error {
	krows, err := ex.QueryContext(ctx, s.db.Rebind(
		`SELECT key, regex FROM property_keys WHERE project_id = ? AND parent_key = '' AND regex <> '' LIMIT ?`),
		projectID, derivedKeysMax)
	if err != nil {
		return fmt.Errorf("derived keys load: %w", err)
	}
	defer func() { _ = krows.Close() }()
	type keyedRule struct {
		key string
		re  *regexp.Regexp
	}
	var rules []keyedRule
	for krows.Next() {
		var key, pattern string
		if err := krows.Scan(&key, &pattern); err != nil {
			return fmt.Errorf("derived keys scan: %w", err)
		}
		re, _, rerr := model.DerivedFieldRegex(pattern)
		if rerr != nil || re == nil {
			continue // a stored pattern that stopped shaping degrades to skip
		}
		rules = append(rules, keyedRule{key: key, re: re})
	}
	if err := krows.Err(); err != nil {
		return fmt.Errorf("derived keys load: %w", err)
	}
	if len(rules) == 0 {
		return nil
	}
	prows, err := ex.QueryContext(ctx, s.db.Rebind(
		`SELECT key, value, source FROM testrun_properties WHERE testrun_id = ? LIMIT 1000`), runID)
	if err != nil {
		return fmt.Errorf("derived props load: %w", err)
	}
	defer func() { _ = prows.Close() }()
	props := []model.Property{}
	for prows.Next() {
		var p model.Property
		if err := prows.Scan(&p.Key, &p.Value, &p.Source); err != nil {
			return fmt.Errorf("derived props scan: %w", err)
		}
		props = append(props, p)
	}
	if err := prows.Err(); err != nil {
		return fmt.Errorf("derived props load: %w", err)
	}
	winners := winningPropValues(props)
	for _, r := range rules { // registry order — deterministic writes
		v, ok := winners[r.key]
		if !ok {
			continue
		}
		for _, dv := range model.ExtractDerivedGroups(r.re, r.key, v) {
			var num any
			if dv.NumOK {
				num = dv.Num
			}
			if _, err := ex.ExecContext(ctx, s.db.Rebind(`
				INSERT INTO testrun_derived (org_id, testrun_id, key, value, num_value)
				VALUES (?, ?, ?, ?, ?)
				ON CONFLICT(testrun_id, key) DO UPDATE SET value = excluded.value,
					num_value = excluded.num_value`),
				org, runID, dv.Key, dv.Value, num); err != nil {
				return fmt.Errorf("derived prop %s: %w", dv.Key, err)
			}
		}
	}
	return nil
}

// --- the AI-verdict column bound --------------------------------------------------

// boundAIVerdict enforces the AI-verdict contract at the column write —
// the single choke point for every source (allure2 parse, transform
// hooks): BOTH wire forms (the OBJECT the format doc documents and the
// string-encoded canonical form) normalize to canonical; a contract
// violation (shape, the 4KiB bound) stores ” — an optional column
// never fails a batch.
func boundAIVerdict(raw json.RawMessage) string {
	return model.ParseAIVerdictWire(raw)
}
