package triage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
)

// Consumer is the match-on-ingest engine (spec 12 matching order,
// tracker-free part): an event_outbox tailer shaped like live.Manager's
// loop. It reads result.ingested events for failed/broken results,
// computes fingerprints, and attaches the occurrence to an existing
// defect (suppressing re-triage) or creates triage suggestions — with
// ZERO ingest-code coupling: ingest only ever appends outbox rows.
//
// Offset scheme: a persisted cursor (triage_consumer row 1) holds the
// last processed outbox id. First boot seeds "" — the whole retained
// window is processed once, which bootstraps the morning queue from
// recent history; every write is idempotent (occurrences keyed by
// (defect_id, result_id), suggestions keyed by unique open-state
// indexes), so replay is safe. If the cursor points past pruned rows
// (the outbox keeps only the newest N events), the tailer resets to the
// oldest retained event and re-runs — dedup absorbs the overlap. Net
// semantics: at-least-once, effectively-once.
type Consumer struct {
	db  *db.DB
	svc *Service
	cfg Settings
	log *slog.Logger

	mu      sync.Mutex
	cursor  string // outbox high-water mark
	errRun  int
	stopped bool
}

// NewConsumer builds the matcher loop.
func NewConsumer(d *db.DB, svc *Service, cfg Settings) *Consumer {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = defaultPoll
	}
	if cfg.SweepInterval <= 0 {
		cfg.SweepInterval = defaultSweep
	}
	return &Consumer{db: d, svc: svc, cfg: cfg, log: slog.Default()}
}

// Start seeds the cursor and testRuns the tail + sweep loops. The cursor
// seeds BEFORE the first poll; a pruned cursor self-heals on the first
// tail (see pollOnce).
func (c *Consumer) Start(ctx context.Context) {
	c.initCursor(ctx)
	go c.loop(ctx, c.cfg.PollInterval, c.pollOnce)
	go c.loop(ctx, c.cfg.SweepInterval, c.sweepOnce)
}

// errPermanent marks an outbox event that can never be processed (a
// poison payload). Permanent failures are logged and skipped — the cursor
// advances past them; retrying can never help. Everything else (tx begin,
// DB errors, contention) is transient: the cursor holds short of the event
// and the loop retries with backoff, never advancing past it.
var errPermanent = errors.New("permanent event failure")

const consumerErrStreakStop = 10

func (c *Consumer) loop(ctx context.Context, every time.Duration, fn func(context.Context) error) {
	wait := every
	for {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return
		case <-t.C:
		}
		if err := fn(ctx); err != nil {
			c.noteErr(err)
			if c.isStopped() {
				return
			}
			// Transient failure: exponential backoff (2^n × interval, capped
			// at 30×) so a struggling DB is not hammered at poll speed.
			wait = backoff(every, c.errRunCount())
			continue
		}
		c.clearErrs()
		wait = every
	}
}

// backoff grows the retry wait with the consecutive-failure count.
func backoff(base time.Duration, tries int) time.Duration {
	if tries < 1 {
		tries = 1
	}
	d := base * time.Duration(1<<min(tries, 5))
	if d > 30*base {
		d = 30 * base
	}
	return d
}

func (c *Consumer) noteErr(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errRun++
	if c.errRun == consumerErrStreakStop {
		c.stopped = true
		c.log.Error("triage consumer stopping after repeated failures", "err", err.Error())
	}
}

func (c *Consumer) clearErrs() {
	c.mu.Lock()
	c.errRun = 0
	c.mu.Unlock()
}

func (c *Consumer) isStopped() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.stopped
}

// errRunCount exposes the consecutive-failure streak (backoff input).
func (c *Consumer) errRunCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errRun
}

// Cursor exposes the current high-water mark (tests / diagnostics).
func (c *Consumer) Cursor() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cursor
}

func (c *Consumer) initCursor(ctx context.Context) {
	var cur string
	if err := c.db.Read.QueryRowContext(ctx,
		`SELECT last_event_id FROM triage_consumer WHERE id = 1`).Scan(&cur); err != nil {
		c.log.Warn("triage consumer cursor init failed; tailing from the oldest retained event", "err", err.Error())
		cur = ""
	}
	c.mu.Lock()
	c.cursor = cur
	c.mu.Unlock()
}

// outboxEvt is one tailed row.
type outboxEvt struct {
	id, typ, project, testRun, actor, payload string
}

// pollOnce tails new result.ingested events, processes the failed/broken
// ones, persists the cursor per batch, and self-heals a pruned cursor.
func (c *Consumer) pollOnce(ctx context.Context) error {
	c.mu.Lock()
	cursor := c.cursor
	c.mu.Unlock()

	if cursor != "" {
		// Prune self-heal: if our cursor fell off the retention window,
		// restart from the oldest retained event (idempotent replay).
		var one int
		err := c.db.Read.QueryRowContext(ctx, c.db.Rebind(
			`SELECT 1 FROM event_outbox WHERE id = ?`), cursor).Scan(&one)
		if err == sql.ErrNoRows {
			c.log.Info("triage consumer cursor pruned; re-tailing from the oldest retained event",
				"cursor", cursor)
			cursor = ""
			c.mu.Lock()
			c.cursor = ""
			c.mu.Unlock()
		} else if err != nil {
			return err
		}
	}

	rows, err := c.db.Read.QueryContext(ctx, c.db.Rebind(
		`SELECT id, event_type, project_id, testrun_id, actor, payload
		 FROM event_outbox WHERE id > ? AND event_type = 'result.ingested'
		 ORDER BY id LIMIT 500`), cursor)
	if err != nil {
		return err
	}
	defer rows.Close()
	var batch []outboxEvt
	for rows.Next() {
		var e outboxEvt
		if err := rows.Scan(&e.id, &e.typ, &e.project, &e.testRun, &e.actor, &e.payload); err != nil {
			return err
		}
		batch = append(batch, e)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	// lastOK: the last event processed (successfully or skipped-as-poison).
	// Transient failures hold the cursor here; permanent ones advance it.
	// The batch cache (fix-suggestion-lifecycle S1): one override
	// snapshot per BATCH (up to 500 events), born here and dropped when
	// the batch ends - the reload-and-recompile-per-failure hot spot the
	// design's cost table flags as the consumer's dominant fixed cost.
	//
	// THE TYPED PRE-PASS (add-fingerprint-types, before any event of the
	// batch processes): seed missing builtin facts, then ONE batched
	// plugin-hook call per batch — never in any event's ingest-shaped
	// transaction. Matching that follows (same batch) sees both, and a
	// hung hook costs at most its timeout per batch.
	c.typedPrePass(ctx, batch)
	lastOK := cursor
	ovc := &overrideBatchCache{}
	for _, e := range batch {
		if err := c.processResult(ctx, e, ovc); err != nil {
			if errors.Is(err, errPermanent) {
				// Poison event (bad payload): it can never process — log
				// loudly, skip, advance past. The data-plane rows it
				// described remain queryable.
				c.log.Error("triage: skipping poison result event (payload can never process)",
					"eventId", e.id, "err", err.Error())
				lastOK = e.id
				continue
			}
			// Transient: persist what did process (best effort — the same
			// outage may block this write), hold the cursor short of the
			// event, and let the loop retry with backoff. Never advance
			// past an event that may not have been applied.
			if lerr := c.persistCursor(ctx, lastOK); lerr != nil {
				return fmt.Errorf("hold cursor after transient failure (%w): %w", err, lerr)
			}
			return fmt.Errorf("triage: process result event %s: %w", e.id, err)
		}
		lastOK = e.id
	}
	if lastOK != cursor {
		if err := c.persistCursor(ctx, lastOK); err != nil {
			return err
		}
	}
	return nil
}

// persistCursor advances the stored high-water mark (monotonic).
func (c *Consumer) persistCursor(ctx context.Context, last string) error {
	if _, err := c.db.Write.ExecContext(ctx, c.db.Rebind(
		`UPDATE triage_consumer SET last_event_id = ?, updated_at = ? WHERE id = 1`),
		last, nowMillis()); err != nil {
		return err
	}
	c.mu.Lock()
	if last > c.cursor {
		c.cursor = last
	}
	c.mu.Unlock()
	return nil
}

// resultPayload is the result.ingested payload shape (spec 01/02).
type resultPayload struct {
	ResultID   string `json:"resultId"`
	CaseID     string `json:"caseId"`
	Status     string `json:"status"`
	Name       string `json:"name"`
	Normalizer string `json:"normalizer"`
}

// processResult runs the matching order for one failed/broken result
// (see matchResultTx for the order). ovc is THIS poll batch's override
// cache (created by pollOnce): one load per project per batch.
func (c *Consumer) processResult(ctx context.Context, e outboxEvt, ovc *overrideBatchCache) error {
	var p resultPayload
	if err := json.Unmarshal([]byte(e.payload), &p); err != nil {
		// Poison payload: permanent — no retry can fix the stored bytes.
		return fmt.Errorf("%w: unmarshal result.ingested payload: %w", errPermanent, err)
	}
	if p.Status != "failed" && p.Status != "broken" {
		return nil
	}
	// The event carries ids only — the signature fields come from the
	// data plane (read-only; this package never writes core tables).
	var message, trace, stableKey, fullName string
	var createdAt int64
	// Signature fields read the data plane (read-only; this package never
	// writes core tables). A HIDDEN result never mints suggestions
	// (openspec add-deletion-hiding) — it reads as pruned here: the
	// permanent skip, same shape as a purged row.
	err := c.db.Read.QueryRowContext(ctx, c.db.Rebind(
		`SELECT r.message, r.trace, COALESCE(r.stable_key,''), COALESCE(c.full_name,''), r.created_at
		 FROM test_results r JOIN test_cases c ON c.id = r.case_id
		 WHERE r.id = ? AND r.hidden = 0`), p.ResultID).Scan(&message, &trace, &stableKey, &fullName, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil // result pruned/replaced/hidden — nothing to match (permanent skip)
	}
	if err != nil {
		return err
	}

	tx, err := c.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Registered BEFORE the rollback defer, so it runs AFTER it, on every
	// return path: the connection is back in the pool when the apply's
	// row is written (the matching only observes a manual breaker reset).
	defer c.svc.breakerApplyResets(ctx)
	defer func() { _ = tx.Rollback() }()
	seq := ids.NewEventSequencer()
	// The knob planes resolve ONCE per event (fix round M-g) and thread
	// through every tier of the matching order — the old shape re-read
	// the planes per tier (four uncached point reads per failure).
	// asyncTypes=true: the consumer is the async home of async-typed
	// matching (the placement law; the ingest stamp stamps builtin-only).
	cfg := c.svc.fpCfgFor(ctx, tx, e.project)
	if err := c.svc.matchResultTx(ctx, tx, seq, matchInput{
		project: e.project, testRunID: e.testRun, resultID: p.ResultID, caseID: p.CaseID,
		status: p.Status, message: message, trace: trace, stableKey: stableKey,
		resultCreatedAt: createdAt,
		asyncTypes:      true,
	}, cfg, ovc); err != nil {
		return err
	}
	return tx.Commit()
}

// typedPrePass is the consumer's per-batch typed-fingerprints step
// (add-fingerprint-types): for the batch's failing results — (1) seed
// the builtin facts of any result missing them (the heal net: results
// ingested before the change or with the stamp briefly unwired), (2)
// ONE batched plugin-hook call whose plugin-typed facts store through
// the settings gate. Errors are LOGGED and never fail the batch — a
// broken pre-pass degrades to the typed world's builtin floor, and
// the per-event processing (idempotent, claims-on-attach) heals on
// the next poll.
func (c *Consumer) typedPrePass(ctx context.Context, batch []outboxEvt) {
	type failing struct{ resultID, project, caseID string }
	var want []failing
	for _, e := range batch {
		var p resultPayload
		if err := json.Unmarshal([]byte(e.payload), &p); err != nil {
			continue // poison: processResult reports it
		}
		if p.Status != "failed" && p.Status != "broken" {
			continue
		}
		want = append(want, failing{resultID: p.ResultID, project: e.project, caseID: p.CaseID})
	}
	// THE RETRY SET (add-detector-plugin-protocol, design 4.2): results
	// whose plugin group a prior batch skipped re-join this batch — the
	// texts load by result id and the grouping resolves their project
	// afresh; a hidden or pruned result reads as absent and drops out.
	// So does a result WAITING on a restart (fix-plugin-restart-retry): one
	// whose owner was loaded and self-healing but undescribed when it was
	// ingested, seated in the same set with a bounded, paced wait — the
	// read answers it only when its rung is due.
	// DEDUP BY RESULT ID: a retry id that also arrives fresh in this
	// batch is one result, sent once (two members would send it twice).
	seenWant := make(map[string]bool, len(want))
	for i := range want {
		seenWant[want[i].resultID] = true
	}
	// rejoined: the ids this batch takes from the retry set alone — the
	// landing below is theirs (a fresh event's own processResult follows)
	var rejoined []string
	for _, id := range c.svc.pluginRetryMembers() {
		if !seenWant[id] {
			seenWant[id] = true
			want = append(want, failing{resultID: id})
			rejoined = append(rejoined, id)
		}
	}
	if len(want) == 0 {
		return
	}
	// One batched text load for all failing results (hidden results read
	// as pruned — the same skip processResult carries).
	texts := map[string]FingerprintRequest{}
	for i := 0; i < len(want); i += 100 {
		hi := min(i+100, len(want))
		ids := make([]string, 0, hi-i)
		for _, w := range want[i:hi] {
			ids = append(ids, w.resultID)
		}
		rows, err := c.db.Read.QueryContext(ctx, c.db.Rebind(
			`SELECT id, project_id, COALESCE(case_id,''), status, message, trace, COALESCE(stable_key,'')
			 FROM test_results WHERE id IN (`+strings.Join(expandPlaceholders(len(ids)), ",")+`) AND hidden = 0`), anySlice(ids)...)
		if err != nil {
			c.log.Warn("triage: typed pre-pass text load failed (builtin-only this batch)", "err", err.Error())
			return
		}
		for rows.Next() {
			var r FingerprintRequest
			if err := rows.Scan(&r.ResultID, &r.ProjectID, &r.CaseID, &r.Status, &r.Message, &r.Trace, &r.StableKey); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				c.log.Warn("triage: typed pre-pass scan failed", "err", err.Error())
				return
			}
			texts[r.ResultID] = r
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			c.log.Warn("triage: typed pre-pass rows failed", "err", err.Error())
			return
		}
		_ = rows.Close()
	}
	// (1) builtin heal + (2) the hook requests: only projects with a
	// gated plugin type pay the hook call. (3) THE JS FAMILY (add-js-
	// detector-runtime): projects gating a js: type collect their
	// results for the (project, detector row, generation) split below —
	// each group its own sandbox job under its own breaker scope.
	// (2b) THE PLUGIN FAMILY (add-detector-plugin-protocol, design 4.1):
	// the bridge's hooks are never fed the whole batch — a result joins
	// only the (org, detector, generation, config) groups of the DESCRIBED
	// plugin types its own project enables, so org A's failure text never
	// reaches a plugin only org B enabled.
	var hookBatch []FingerprintRequest
	gated := map[string]bool{}
	cfgs := map[string]FingerprintConfig{}
	jsNames := map[string][]string{}
	var jsProjects []string
	groups := newPluginGroupBuilder(c.svc)
	for _, w := range want {
		r, ok := texts[w.resultID]
		if !ok {
			continue // pruned/hidden: processResult's permanent skip
		}
		if err := c.svc.SeedFingerprintsIfMissing(ctx, FactSeedInput{
			ProjectID: r.ProjectID, ResultID: r.ResultID, Status: r.Status,
			Message: r.Message, Trace: r.Trace, StableKey: r.StableKey,
		}); err != nil {
			c.log.Warn("triage: typed facts heal failed for one result", "result", r.ResultID, "err", err.Error())
		}
		cfg, seen := cfgs[r.ProjectID]
		if !seen {
			cfg = c.svc.fpCfgFor(ctx, c.db.Read, r.ProjectID)
			cfgs[r.ProjectID] = cfg
			gated[r.ProjectID] = len(cfg.PluginTypes) > 0
			if names := jsEnabledTypes(cfg.PluginTypes); len(names) > 0 {
				jsNames[r.ProjectID] = names
				jsProjects = append(jsProjects, r.ProjectID) // first-seen order
			}
		}
		if gated[r.ProjectID] {
			hookBatch = append(hookBatch, r)
			groups.add(ctx, r, cfg)
		}
	}
	if len(hookBatch) > 0 {
		answers := c.svc.runFingerprintHooks(ctx, hookBatch)
		// store per project (the gate resolves per project inside)
		byProject := map[string][]ResultTypedFingerprints{}
		for _, a := range answers {
			if r, ok := texts[a.ResultID]; ok {
				byProject[r.ProjectID] = append(byProject[r.ProjectID], a)
			}
		}
		for project, facts := range byProject {
			if n, err := c.svc.StorePluginFacts(ctx, project, facts); err != nil {
				c.log.Warn("triage: plugin fingerprint facts store failed (plugin types absent this batch)",
					"project", project, "err", err.Error())
			} else if n > 0 {
				c.log.Info("triage: plugin fingerprint facts stored", "project", project, "rows", n)
			}
		}
	}
	// THE RETRY SET'S LIVENESS TEST: an id that joined no group under its
	// OWN (producer, org) key this batch (hidden or pruned, its project no
	// longer enabling the type, or an owner that moved so it joins only
	// the new owner's group) leaves the set for good, before any call is
	// made — unless the batch found its owner waitable but undescribed
	// (a restart), when it waits on, bounded and paced
	// (fix-plugin-restart-retry). examined is what the batch loaded: a
	// waiting id among them that joined nothing and is held by nothing
	// has an owner that is gone, and leaves.
	joined := map[pluginRetryKey]map[string]bool{}
	for _, g := range groups.list {
		key := pluginRetryKey{producer: g.producer, org: g.org}
		for _, m := range g.members {
			if joined[key] == nil {
				joined[key] = map[string]bool{}
			}
			joined[key][m.req.ResultID] = true
		}
	}
	c.svc.pluginRetryPrune(joined, groups.held, seenWant)
	// (2b) the plugin bridge's groups: concurrent across plugins, serial
	// within one, every skipped group recording nothing (plugindetector.go).
	// THE PINNED IDENTITY (the final seam review, finding 2): each type
	// stores under the identity its call ran under — the producer
	// called, the generation the plugin echoed, the project's marker —
	// never the one the snapshot reads at store time; a group whose
	// identity moved inside the join's window already dropped there and
	// returned its members to the retry set.
	if answers := c.svc.pluginDetectGroups(ctx, groups.list); len(answers) > 0 {
		for project, a := range answers {
			if n, err := c.svc.storeAsyncFacts(ctx, project, a.facts, a.pinned); err != nil {
				c.log.Warn("triage: plugin detector facts store failed (plugin types absent this batch)",
					"project", project, "err", err.Error())
			} else if n > 0 {
				c.log.Info("triage: plugin detector facts stored", "project", project, "rows", n)
			}
		}
	}
	// THE LANDING (fix-plugin-restart-retry): a park whose fact this batch
	// stored for a member it RE-JOINED resolves now, by the sweep's own
	// engine — no fresh event follows a re-joined member, so without this
	// the fact landed next batch while the attach waited a park interval.
	// Only a park whose fact IS stored resolves; the sweep keeps the rest.
	c.svc.pluginRetryLand(ctx, rejoined)
	// (3) THE JS FAMILY'S BATCH SPLIT: per project, then per DETECTORS
	// ROW AND GENERATION (runJSForProject) — each group its own sandbox
	// batch under its own (org, row id) breaker scope, so one org's
	// failing detector never trips another org's circuit and a mid-batch
	// activation never mixes generations in one VM batch. The plugin-hook
	// batch above keeps its shape.
	if len(jsProjects) > 0 && c.svc.jsRuntimeEnabled() {
		byProject := map[string][]FingerprintRequest{}
		for _, w := range want {
			if r, ok := texts[w.resultID]; ok {
				byProject[r.ProjectID] = append(byProject[r.ProjectID], r)
			}
		}
		for _, project := range jsProjects {
			c.svc.runJSForProject(ctx, project, FingerprintConfig{PluginTypes: jsNames[project]}, byProject[project])
		}
	}
}

// jsEnabledTypes filters an enabled list down to its WELL-FORMED js: type
// names, in order (the consumer's JS split walks exactly these).
func jsEnabledTypes(enabled []string) []string {
	var out []string
	for _, t := range enabled {
		if _, ok := parseJSType(t); ok {
			out = append(out, t)
		}
	}
	return out
}

// expandPlaceholders renders a (?,...,?) list of n marks (the IN-list
// helper for the batched pre-pass reads).
func expandPlaceholders(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "?"
	}
	return out
}

// anySlice widens []string to []any (Exec args).
func anySlice(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

type scopedDefect struct {
	defect *Defect
	scopes []*DefectScope
}

// scopedDefectsTx loads new/known defects that carry at least one scope
// (inside the matcher transaction — same connection, same snapshot).
func (s *Service) scopedDefectsTx(ctx context.Context, tx *sql.Tx, project string) ([]scopedDefect, error) {
	// defectCols is a compile-time constant column list; every VALUE
	// stays parameterized (?) — no injection surface (semgrep triage).
	// nosemgrep: go-sql-string-concat
	rows, err := tx.QueryContext(ctx, s.db.Rebind(`SELECT `+defectCols+` FROM defects
		 WHERE project_id = ? AND state IN ('new','known') AND fingerprint = ''
		 AND EXISTS (SELECT 1 FROM defect_scopes ds WHERE ds.defect_id = defects.id)`), project)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []scopedDefect
	for rows.Next() {
		d, err := scanDefect(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, scopedDefect{defect: d})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		scopes, err := s.listScopes(ctx, out[i].defect.ID)
		if err != nil {
			return nil, err
		}
		out[i].scopes = scopes
	}
	return out, nil
}

// scopeMatchesResult evaluates one defect's scopes against a failed
// result (label on the result, RSQL over the testRun props, project).
func (s *Service) scopeMatchesResult(ctx context.Context, tx *sql.Tx, scopes []*DefectScope, project, testRunID, resultID string) (bool, error) {
	propsLoaded := false
	var props map[string]string
	for _, sc := range scopes {
		switch sc.ScopeType {
		case ScopeProject:
			if sc.ScopeValue == project {
				return true, nil
			}
		case ScopeLabel:
			if labelMatchesResult(ctx, tx, s.db.Rebind, sc.ScopeValue, resultID) {
				return true, nil
			}
		case ScopeRSQL:
			if !propsLoaded {
				props = loadTestRunProps(ctx, tx, s.db.Rebind, testRunID)
				propsLoaded = true
			}
			ok, err := MatchProps(sc.ScopeValue, props)
			if err != nil {
				continue // invalid scope: skip, do not fail the batch
			}
			if ok {
				return true, nil
			}
		}
	}
	return false, nil
}

// sweepOnce lifts expired mutes (writing lift history), runs the
// verify sweep, drives the seed-facts job's ONE bounded work unit,
// and resolves ONE park unit of the missing-facts sweep
// (add-async-detector-substrate: parkSweepTick — the same
// below-consumer-priority construction; a failing unit logs and
// stays due for the next sweep).
func (c *Consumer) sweepOnce(ctx context.Context) error {
	if _, err := c.svc.ExpireMutes(ctx); err != nil {
		return err
	}
	if _, err := c.svc.SweepVerified(ctx); err != nil {
		return err
	}
	if err := c.svc.seedSweepTick(ctx); err != nil {
		c.log.Warn("triage: seed-facts job tick failed (the unit stays pending)", "err", err.Error())
	}
	if err := c.svc.parkSweepTick(ctx); err != nil {
		c.log.Warn("triage: park sweep tick failed (the unit stays due)", "err", err.Error())
	}
	return nil
}
