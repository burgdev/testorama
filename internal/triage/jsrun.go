package triage

// jsrun.go — THE JS FAMILY'S EXECUTION (openspec add-js-detector-runtime,
// Zone B): how detector code actually runs. The registry adapter is
// metadata (jsdetector.go); THIS is the one place a script reaches the
// CPU pool, and every caller arrives with a RESOLVED, PINNED identity —
// (row, code, codeGen) fixed before the job is submitted:
//
//   - THE CONSUMER'S (PROJECT, GENERATION) BATCH SPLIT (runJSForProject):
//     the typed pre-pass groups the batch's failing results per project
//     and, inside a project, per DETECTORS ROW AND GENERATION. Each group
//     is its own sandbox job under its own breaker scope (org, row id):
//     one org's failing detector counts against that circuit only, and a
//     mid-batch activation never mixes generations in one VM batch — the
//     job ran the code it pinned, and its facts store under THAT tag.
//     The plugin-hook batch keeps its existing shape (consumer.go).
//
//   - THE SEED CHUNK (seedJSChunk): the bounded seed job pins one
//     generation per chunk at the chunk's start and re-pins on the next.
//
//   - THE PREVIEW (jsdetector_service.go's jsPreviewPass): the authoring
//     lane's seam — ClassPreview, the org's rate limit, and THE DRAFT
//     BREAKER KEY (org, `draft:<row id>`): Create mints the row before
//     any activation, so the row id exists for every preview — two
//     detectors sharing a slug (js:p.flaky in two projects, js:s.flaky)
//     break under their own circuits. The preview path alone uses it; the
//     consumer only ever sees activated rows.
//
// THE OUTCOME (jsBatchOutcome): a job's result folds into the producer's
// health record and the breaker exactly like a plugin hook's batch —
// ok, error, or a CPU-pool BUDGET breach (the 250ms-from-the-slot law).
// A breach is ONE result's: the healthy results still answered and still
// store (the one-slow-result isolation), and the breach still counts. A
// script error is per result (no fact for it) — but a batch where
// NOTHING answered lawfully (no key, no lawful no-key: the script threw
// for every result) is a producer failure: broken code is a deterministic
// unavailability and must open the breaker, never park results for an
// hour. A caller's withdraw records nothing.
//
// DID NOT RUN (errJSDidNotRun — the opus review's MEDIUM): the SEED's
// refusal. A seeding pass marks the window as seeded under the tag it
// completed under, and the next discovery skips a marker whose tag is
// current — so a pass whose chunk ran NOTHING (the circuit open, the
// CPU pool down, the job failing whole, or answering nothing lawfully)
// must NOT reach the marker: the registered-detector path's Detect error
// never writes one either. jsRunPinned answers the error for that class
// and the seed unit propagates it (the marker stays stale, the unit
// stays pending, the next sweep retries it — the breaker's cooldown
// bounds the retry). A per-result breach or script error in an otherwise
// healthy chunk still completes the pass.

import (
	"context"
	"errors"
	"fmt"

	"github.com/burgdev/testorama/internal/script"
)

// JSRunner is the seam every JS job runs through — the CPU pool in
// production (script.Pool satisfies it), built lazily behind the kill
// switch. It is exported for ONE reason: Settings.JSRunner carries an
// embedding application's own runner into the service (the integration
// suites' seam — see the field's comment); the unexported jsRunner is the
// package's own name for the same contract.
type JSRunner = jsRunner

// jsDraftBreakerKey renders THE DRAFT BREAKER KEY's producer half:
// `draft:<row id>`. Create mints the row before any activation, so every
// preview has a row id — and two detectors sharing a slug (js:p.flaky in
// two projects, js:s.flaky beside them) break under their own circuits.
// The prefix keeps it apart from the consumer's (org, row id) circuit of
// the same row: a breaching preview never opens the activated row's.
func jsDraftBreakerKey(rowID string) string { return "draft:" + rowID }

// errJSDidNotRun is the seed's refusal (the file header's DID NOT RUN):
// the chunk's job did not run or answered nothing lawfully.
var errJSDidNotRun = errors.New("the JS detector did not run")

// jsDidNotRun wraps the sentinel with the reason.
func jsDidNotRun(reason string) error { return fmt.Errorf("%w: %s", errJSDidNotRun, reason) }

// identity answers the pinned identity a resolved row's facts speak for
// one project: (row id, composite tag).
func (r jsResolved) identity(s *Service, ctx context.Context, q fpQuerier, rebind func(string) string, project string) asyncIdentity {
	return asyncIdentity{producer: r.row.id, gen: jsFactGen(r.codeHash, r.marker(s, ctx, q, rebind, project))}
}

// jsBatchOutcome maps one job's answer to the producer outcome the
// breaker and the health record fold (record=false: the caller withdrew —
// nobody's outcome).
func jsBatchOutcome(b *script.Batch, err error) (fpOutcome, bool) {
	switch {
	case err == nil:
		if b != nil && b.Stats.OK+b.Stats.NoKey == 0 && b.Stats.ScriptErrors > 0 {
			// nothing answered lawfully: the script failed every result
			return fpOutcomeError, true
		}
		return fpOutcomeOK, true
	case errors.Is(err, script.ErrDetectorBudget):
		return fpOutcomeBudget, true // a breach is one result's; the healthy answers still store
	case errors.Is(err, script.ErrCancelled):
		return 0, false
	default:
		return fpOutcomeError, true // the sandbox could not run, the wire broke, the job was malformed
	}
}

// jsRunPinned runs ONE resolved detector over a batch under its pinned
// identity and class, folding the outcome and storing the healthy
// answers. Answers how many facts landed; the error is non-nil ONLY for
// the did-not-run class (errJSDidNotRun — the file header) and a failed
// facts store: the SEED propagates it so its marker stays stale, the
// consumer ignores it (a failing run degrades to "no facts this batch"
// — the park sweep and the seed job are the healers — and the breaker
// counts).
func (s *Service) jsRunPinned(ctx context.Context, class script.Class, project string, pin jsResolved, reqs []FingerprintRequest) (int, error) {
	if len(reqs) == 0 {
		return 0, nil
	}
	name := pin.typeName()
	org := pin.row.org
	id := pin.identity(s, ctx, s.db.Read, s.db.Rebind, project)
	// (1) results that already carry THIS identity's fact skip the run —
	// facts are frozen at first write, a replayed batch re-derives nothing
	reqs = s.jsWithoutFact(ctx, s.db.Read, s.db.Rebind, name, id, reqs)
	if len(reqs) == 0 {
		return 0, nil
	}
	// (2) THE BREAKER: while the circuit is open the producer is NOT
	// CALLED — no outcome, no counting (the circuit already spoke)
	if s.breakerBlocks(ctx, s.db.Read, org, pin.row.id) {
		return 0, jsDidNotRun("its breaker is open")
	}
	// (3) the run
	run := s.jsRunnerGet() //nolint:contextcheck // the CPU pool is the service's own lifetime, built once here and ended by Service.Close (closeJS, Pool.Close's stop), never by a request; a job's context is Run's own argument, the request's (fix-lint-context, R-LC-4)
	if run == nil {
		s.hookFallbackWarn(name+"@"+project, "the JS runtime is enabled but its CPU pool is not running — the detector's breaker counts an error")
		s.setHookHealth(pin.row.id, fpOutcomeError)
		s.breakerRecord(ctx, []string{org}, pin.row.id, fpOutcomeError)
		return 0, jsDidNotRun("the CPU pool is not running")
	}
	inputs := make([]string, len(reqs))
	for i := range reqs {
		inputs[i] = JSResultInput(reqs[i])
	}
	batch, err := run.Run(ctx, script.Job{Code: pin.code, Inputs: inputs, Class: class, Org: org})
	o, record := jsBatchOutcome(batch, err)
	if !record {
		return 0, err // the caller withdrew: nobody's outcome (and the seed's chunk did not complete)
	}
	// (4) fold the outcome under the ROW's key
	if s.setHookHealth(pin.row.id, o) && o != fpOutcomeOK {
		s.log.Warn("JS detector failed: its facts store nothing for the failing results this batch and the breaker counts",
			"type", name, "detector", pin.row.id, "org", org, "outcome", fpOutcomeName(o))
	}
	s.breakerRecord(ctx, []string{org}, pin.row.id, o)
	// (5) the healthy answers store under the PINNED identity — the tag
	// the job ran under, whatever an activation did meanwhile
	facts, scriptErrs := jsAnswers(name, reqs, batch)
	if scriptErrs > 0 {
		s.hookFallbackWarn(name+"@"+project, fmt.Sprintf("%d result(s) of this batch had script errors and contribute no fact (the first: %s)", scriptErrs, jsFirstScriptError(batch)))
	}
	if batch == nil || batch.Stats.OK+batch.Stats.NoKey == 0 {
		// NOTHING answered lawfully: the sandbox could not run, or the script
		// threw for / spun on every result — the outcome folded above (the
		// breaker counts); the seed must not mark the window as seeded
		return 0, jsDidNotRun("the job answered nothing lawfully (" + jsJobFailure(batch, err) + ")")
	}
	if len(facts) == 0 {
		return 0, nil // every answer a lawful decline: the job ran, the script had nothing to say
	}
	n, serr := s.storeAsyncFacts(ctx, project, facts, map[string]asyncIdentity{name: id})
	if serr != nil {
		s.hookFallbackWarn(name+"@"+project, "the JS facts store failed (plugin types absent this batch): "+serr.Error())
		return 0, serr // did not store: the seed re-derives the chunk
	}
	return n, nil
}

// jsJobFailure renders why a job answered nothing: the job-level error
// (the sandbox could not run, the wire broke) or the per-result tally.
func jsJobFailure(batch *script.Batch, err error) string {
	if err != nil && !script.IsBreach(err) {
		return "the job failed: " + err.Error()
	}
	if batch != nil {
		return fmt.Sprintf("%d script error(s), %d budget breach(es)", batch.Stats.ScriptErrors, batch.Stats.Breaches)
	}
	return "no batch returned"
}

// jsSeedReady is the seed chunk's pre-scan gate: a pinned generation whose
// circuit is open does not run — and must not pay the chunk's scan either.
// Answers the did-not-run error while blocked; nil when the pass may
// proceed (the belt in jsRunPinned checks again before the run).
func (s *Service) jsSeedReady(ctx context.Context, project string, pin jsResolved) error {
	if s.breakerBlocks(ctx, s.db.Read, pin.row.org, pin.row.id) {
		return jsDidNotRun("its breaker is open (" + pin.typeName() + "@" + project + ")")
	}
	return nil
}

// jsAnswers collects a batch's lawful keys as facts (one per answered
// result, in order) and counts the per-result script errors (a breach or
// a script error contributes nothing; a lawful no-key is a decline).
func jsAnswers(name string, reqs []FingerprintRequest, batch *script.Batch) ([]ResultTypedFingerprints, int) {
	if batch == nil {
		return nil, 0
	}
	var out []ResultTypedFingerprints
	scriptErrs := 0
	for i, r := range batch.Results {
		if i >= len(reqs) {
			break
		}
		switch {
		case r.Err == nil && r.Key != "":
			out = append(out, ResultTypedFingerprints{ResultID: reqs[i].ResultID,
				Facts: []TypedFingerprint{{Type: name, Hash: r.Key}}})
		case r.Err != nil && !script.IsBreach(r.Err):
			scriptErrs++
		}
	}
	return out, scriptErrs
}

// jsFirstScriptError renders the first per-result script error (the
// author's pointer: the kind and the message).
func jsFirstScriptError(batch *script.Batch) string {
	if batch == nil {
		return ""
	}
	for _, r := range batch.Results {
		if r.Err != nil && !script.IsBreach(r.Err) {
			return r.Err.Error()
		}
	}
	return ""
}

// jsWithoutFact filters a batch's requests down to the results carrying
// NO fact under one exact identity (type, producer, gen) — one indexed
// IN-list probe per 500 ids.
func (s *Service) jsWithoutFact(ctx context.Context, q factsQuerier, rebind func(string) string, name string, id asyncIdentity, reqs []FingerprintRequest) []FingerprintRequest {
	have := map[string]bool{}
	for i := 0; i < len(reqs); i += 500 {
		hi := min(i+500, len(reqs))
		ids := make([]string, 0, hi-i)
		for _, r := range reqs[i:hi] {
			ids = append(ids, r.ResultID)
		}
		if err := func() error {
			rows, err := q.QueryContext(ctx, rebind(
				`SELECT result_id FROM result_fingerprints
				 WHERE fp_type = ? AND detector_id = ? AND fp_gen = ? AND result_id IN (`+
					joinPlaceholders(len(ids))+`)`), append([]any{name, id.producer, id.gen}, anySlice(ids)...)...)
			if err != nil {
				return err
			}
			defer func() { _ = rows.Close() }()
			for rows.Next() {
				var rid string
				if err := rows.Scan(&rid); err != nil {
					return err
				}
				have[rid] = true
			}
			return rows.Err()
		}(); err != nil {
			return reqs // a probe failure never drops results from the run: the store's DO NOTHING dedups
		}
	}
	if len(have) == 0 {
		return reqs
	}
	out := make([]FingerprintRequest, 0, len(reqs))
	for _, r := range reqs {
		if !have[r.ResultID] {
			out = append(out, r)
		}
	}
	return out
}

// joinPlaceholders renders "?,?,?" for an IN list.
func joinPlaceholders(n int) string {
	out := make([]byte, 0, 2*n)
	for i := 0; i < n; i++ {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, '?')
	}
	return string(out)
}

// runJSForProject is the consumer's JS step for one project: each ENABLED
// js type resolves on the project's chain and runs as its own job — the
// (project, row, generation) split. Types that do not resolve to an
// active generation run nothing (the classifier names the cause on the
// match path). Never errors: errors are logged, the batch continues.
func (s *Service) runJSForProject(ctx context.Context, project string, cfg FingerprintConfig, reqs []FingerprintRequest) {
	if !s.jsRuntimeEnabled() || len(reqs) == 0 {
		return
	}
	scope := scopeOf(ctx, s.db.Read, s.db.Rebind, project)
	for _, t := range cfg.PluginTypes {
		name, ok := parseJSType(t)
		if !ok {
			continue
		}
		pin, st, err := s.resolveJSTx(ctx, s.db.Read, s.db.Rebind, scope, project, name)
		if err != nil {
			s.fpPlaneWarn("js:"+t+"@"+project, "JS detector resolution failed in the consumer's pre-pass (no facts this batch)",
				"project", project, "err", err.Error())
			continue
		}
		if st != jsStatusResolved {
			continue // unregistered or nothing active: nothing runs
		}
		_, _ = s.jsRunPinned(ctx, script.ClassConsumer, project, pin, reqs) // the did-not-run error is the seed's; the consumer heals through the parks
	}
}

// seedJSChunk runs ONE seed chunk of a table-owned js: type through the
// CPU pool (ClassSeed — below the consumer's batches in the pool's
// queue) under the chunk's PINNED identity. The seed job hands the pin
// it resolved at the chunk's start (seed_job.go); a nil pin resolves
// here (nothing stores when no generation is active). Answers how many
// facts landed; the did-not-run error (jsRunPinned) propagates so the
// pass never marks the window as seeded over a chunk that ran nothing.
func (s *Service) seedJSChunk(ctx context.Context, project, fpType string, pin *jsResolved, reqs []FingerprintRequest) (int64, error) {
	if !s.jsRuntimeEnabled() || len(reqs) == 0 {
		return 0, nil
	}
	if pin == nil {
		name, _ := parseJSType(fpType)
		p, st, err := s.resolveJSTx(ctx, s.db.Read, s.db.Rebind, scopeOf(ctx, s.db.Read, s.db.Rebind, project), project, name)
		if err != nil {
			return 0, err
		}
		if st != jsStatusResolved {
			return 0, nil
		}
		pin = &p
	}
	n, err := s.jsRunPinned(ctx, script.ClassSeed, project, *pin, reqs)
	return int64(n), err
}
