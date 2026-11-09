package main

// engine.go — the rules. processEvent is the single entry point behind
// event.deliver; every path returns the delivery ack:
//
//	{accepted: true}  — processed, or deliberately nothing to do (the
//	                    router audits a send; duplicate deliveries land
//	                    here via the dedupe ring)
//	{accepted: false} — TERMINAL refusal (audited as failed): a state
//	                    this plugin will refuse again on retry (no
//	                    credential, credential rejected, an API refusal
//	                    that cannot heal)
//	error             — TRANSPORT (the router holds its cursor and
//	                    retries): the API is unreachable or throttled.
//
// Idempotency under at-least-once delivery is structural, not just the
// seen-ring: a defect's streak carries the run ids that back it, so a
// replayed testrun.finished never counts twice even when the dedupe
// entry was lost to a crash between acting and persisting. The state
// file is only written AFTER an event fully settles (transitions
// included) — a retried event re-derives everything from the API and
// re-acts safely (a defect it already resolved is closed, hence not in
// the open list, hence a no-op).

import (
	"context"
	"fmt"
	"strings"
)

// Status vocabulary the rules care about (the API's normalized set).
const (
	statusPassed  = "passed"
	statusFailed  = "failed"
	statusBroken  = "broken"
	statusSkipped = "skipped"
	statusUnknown = "unknown"

	// Defect states (the machine: new→known→fixed→verified, +invalid;
	// reopen: fixed/verified→known).
	stateNew      = "new"
	stateKnown    = "known"
	stateFixed    = "fixed"
	stateVerified = "verified"
	stateInvalid  = "invalid"
)

// ack is the event.deliver result shape.
type ack struct {
	Accepted bool   `json:"accepted"`
	Detail   string `json:"detail,omitempty"`
}

// processEvent applies one delivered event. It must be called with
// a.mu held (the host serializes deliveries; the lock is belt and
// braces against future dispatch shapes).
func (a *automation) processEvent(ctx context.Context, ev eventMessage) (any, error) {
	// No credential, or a rejected one: refuse terminally, loudly. The
	// refused audit rows are the operator signal.
	if a.cfg == nil {
		return ack{Accepted: false, Detail: "no credential delivered (plugins.yaml credential: <name>)"}, nil
	}
	if a.cfg.err != nil {
		return ack{Accepted: false, Detail: "credential rejected: " + a.cfg.err.Error()}, nil
	}
	if a.st == nil || a.api == nil {
		return ack{Accepted: false, Detail: "plugin state not initialized"}, nil
	}
	if !a.cfg.Enabled {
		return ack{Accepted: true, Detail: "plugin disabled (credential enabled: false)"}, nil
	}
	if a.st.hasSeen(ev.ID) {
		return ack{Accepted: true, Detail: "duplicate delivery"}, nil
	}

	var (
		res any
		err error
	)
	switch ev.Type {
	case "testrun.finished":
		res, err = a.onRunFinished(ctx, ev)
	case "defect.state_changed":
		res, err = a.onDefectStateChanged(ctx, ev)
	case "defect.updated":
		res, err = a.onDefectUpdated(ctx, ev)
	default:
		// defect.created / schedule.failed (and future types the
		// manifest subscribes for wildcard-subscription safety): not
		// this plugin's rules — acknowledge, do nothing.
		res = ack{Accepted: true, Detail: "ignored event type " + ev.Type}
	}
	if err != nil {
		return nil, err // transport: the router retries
	}
	// Settled (accepted or terminal refusal): remember the event id.
	// A terminal refusal replays as a duplicate — fine, the refusal
	// detail is the same.
	a.st.seen(ev.ID)
	if serr := a.store.Save(a.st); serr != nil {
		// The action happened but the evidence write failed. Retrying
		// re-derives from the API idempotently, so treat this as
		// transport: hold the cursor, let the router redeliver.
		return nil, fmt.Errorf("persist state: %w", serr)
	}
	return res, nil
}

// --- rule 1: N consecutive green runs -------------------------------------------

// onRunFinished evaluates one finished run against every open defect of
// the run's project. Project scoping is structural: only the event's
// project is ever read — a green run in project B cannot touch a defect
// in project A even when the two share case names.
func (a *automation) onRunFinished(ctx context.Context, ev eventMessage) (ack, error) {
	eff := a.cfg.resolve(ev.Project)
	if !eff.Enabled || eff.AutoResolveAfterRuns <= 0 {
		return ack{Accepted: true, Detail: "auto-resolve off for project " + ev.Project}, nil
	}
	if ev.TestRun == "" {
		return ack{Accepted: true, Detail: "run-less testrun.finished: nothing to evaluate"}, nil
	}

	results, err := a.api.ListRunResults(ctx, ev.Project, ev.TestRun)
	if err != nil {
		return a.apiAck("read run results", err)
	}
	byCase := reduceByCase(results)

	defects, err := a.api.ListOpenDefects(ctx, ev.Project)
	if err != nil {
		return a.apiAck("list open defects", err)
	}
	if len(defects) == 0 {
		return ack{Accepted: true, Detail: "no open defects"}, nil
	}

	open := map[string]string{} // id → state (new|known)
	for _, d := range defects {
		open[d.ID] = d.State
	}

	var resolved []string
	for _, d := range defects {
		detail, err := a.api.GetDefect(ctx, ev.Project, d.ID)
		if err != nil {
			// A defect deleted mid-flight is a skip, not a failure.
			if terminalErr(err) {
				continue
			}
			return a.apiAck("read defect "+d.ID, err)
		}
		if !isOpenState(detail.State) || len(detail.CaseIDs) == 0 {
			continue // closed meanwhile, or nothing to pin evidence on
		}
		// Evidence gate: a run that finished before this defect existed
		// can never be evidence it got fixed — at-least-once delivery can
		// hand old runs to a young defect (a defect filed between a run's
		// finish and the router's pass), and counting those would let a
		// brand-new defect resolve on history it never observed.
		//
		// The boundary is <=, deliberately (the owner's decision, pinned
		// by tests both sides of it): both timestamps are millisecond
		// precision, so a run finishing in the SAME millisecond the
		// defect was created is genuinely ambiguous — before ⇒ it never
		// observed the failure, after ⇒ it did, and nothing can order the
		// two within the ms. The plugin fires on completed runs and never
		// fights the truth: counting an ambiguous run risks a FALSE
		// resolve (defect closed while broken — silent, unbounded cost),
		// skipping it risks only a DELAYED resolve (the next distinct-ms
		// run counts) — so ambiguous evidence is under-counted. Same-ms
		// failing runs are skipped the same way: at creation the streak
		// is necessarily zero (nothing to reset), and one arriving late
		// mid-streak sits temporally AT the defect's origin — before the
		// greens that warmed the streak — so no legitimate reset is lost.
		if ev.OccurredAt > 0 && detail.CreatedAt > 0 && ev.OccurredAt <= detail.CreatedAt {
			continue
		}
		t := a.st.tracker(ev.Project, d.ID)
		switch verdictForLinkedSet(detail.CaseIDs, byCase, eff.FlakyCountsAsPass) {
		case linkedFailed:
			t.reset() // THE LAW: any fail resets — consecutive, never cumulative
		case linkedAllGreen:
			t.countRun(ev.TestRun, evidenceCap(eff.AutoResolveAfterRuns))
		default: // linkedIncomplete: partial evidence — no increment, no reset
		}
		if t.Streak >= eff.AutoResolveAfterRuns && !t.Exempt && isOpenState(detail.State) {
			acted, err := a.resolveDefect(ctx, ev.Project, d.ID, detail.State, a.runEvidenceNote(t, eff))
			if err != nil {
				return a.apiAck("resolve defect "+d.ID, err)
			}
			if acted {
				resolved = append(resolved, d.ID)
			}
		}
	}

	// Prune trackers for defects that left the open set (closed by
	// anyone — human, tracker, this plugin): their lifetime ended.
	for k := range a.st.Defects {
		project, id := splitDefectKey(k)
		if project == ev.Project {
			if _, still := open[id]; !still {
				a.st.drop(project, id)
			}
		}
	}

	if len(resolved) == 0 {
		return ack{Accepted: true, Detail: fmt.Sprintf("run %s evaluated over %d open defects", ev.TestRun, len(defects))}, nil
	}
	return ack{Accepted: true, Detail: "resolved " + strings.Join(resolved, ", ")}, nil
}

// linkedVerdict is what one run says about one defect's linked set.
type linkedVerdict int

const (
	linkedIncomplete linkedVerdict = iota // some linked case not exercised (or flaky when flaky doesn't count)
	linkedAllGreen                        // every linked case green in this run
	linkedFailed                          // some linked case failed/broken/unknown
)

// verdictForLinkedSet reduces one run's per-case outcomes over a
// defect's linked cases. Empty set → incomplete (no evidence).
func verdictForLinkedSet(linked []string, byCase map[string]caseOutcome, flakyCountsAsPass bool) linkedVerdict {
	if len(linked) == 0 {
		return linkedIncomplete
	}
	green := 0
	for _, c := range linked {
		o, ok := byCase[c]
		if !ok {
			return linkedIncomplete // not exercised in this run
		}
		switch {
		case o.status == statusFailed || o.status == statusBroken || o.status == statusUnknown:
			return linkedFailed
		case o.status == statusSkipped:
			return linkedIncomplete
		case o.status == statusPassed && (!o.flaky || flakyCountsAsPass):
			green++
		default: // flaky pass the config doesn't count: ambiguous
			return linkedIncomplete
		}
	}
	if green == len(linked) {
		return linkedAllGreen
	}
	return linkedIncomplete
}

// caseOutcome is one case's effective outcome in a run — the LATEST
// result by seq wins, and the case is flaky when its retries disagreed
// or the latest attempt carried a parser-level flaky hint (the exact
// rule the server's run recount applies; re-derived here so the plugin
// and the counters can never disagree).
type caseOutcome struct {
	status string
	flaky  bool
}

// reduceByCase folds a run's raw result rows into per-case outcomes.
func reduceByCase(results []resultItem) map[string]caseOutcome {
	type attempt struct {
		status string
		seq    int64
		flaky  bool
	}
	byCase := map[string][]attempt{}
	for _, r := range results {
		byCase[r.CaseID] = append(byCase[r.CaseID], attempt{status: r.Status, seq: r.Seq, flaky: r.FlakyHint})
	}
	out := map[string]caseOutcome{}
	for caseID, attempts := range byCase {
		latest := attempts[0]
		seen := map[string]bool{latest.status: true}
		for _, at := range attempts[1:] {
			seen[at.status] = true
			if at.seq >= latest.seq {
				latest = at
			}
		}
		out[caseID] = caseOutcome{
			status: latest.status,
			flaky:  len(seen) > 1 || latest.flaky,
		}
	}
	return out
}

// runEvidenceNote renders the resolution note: the rule, its N, and the
// runs that back it (evidence the triage history shows forever).
func (a *automation) runEvidenceNote(t *defectTracker, eff effective) string {
	runs := t.Runs
	if len(runs) > eff.AutoResolveAfterRuns {
		runs = runs[len(runs)-eff.AutoResolveAfterRuns:]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "auto-resolved by %s: linked cases green in %d consecutive finished runs (runs: %s)",
		id, eff.AutoResolveAfterRuns, strings.Join(runs, ", "))
	if eff.FlakyCountsAsPass {
		b.WriteString(" [flaky passes counted]")
	}
	return b.String()
}

// --- rule 2: tracker issue closed -----------------------------------------------

// onDefectUpdated reacts to defect.updated events whose payload marks a
// tracker-driven change (the tracker plane's inbound webhook writes a
// note + this event whenever an issue transitions — including states
// its state_map does NOT map, which is exactly where this plugin adds
// value: core leaves the defect alone, this rule resolves it).
func (a *automation) onDefectUpdated(ctx context.Context, ev eventMessage) (ack, error) {
	eff := a.cfg.resolve(ev.Project)
	if !eff.Enabled || !eff.ResolveOnIssueClosed {
		return ack{Accepted: true, Detail: "issue-closed rule off for project " + ev.Project}, nil
	}
	if change, _ := ev.Payload["change"].(string); change != "tracker" {
		return ack{Accepted: true, Detail: "defect.updated (non-tracker): ignored"}, nil
	}
	defectID, _ := ev.Payload["defectId"].(string)
	if defectID == "" {
		return ack{Accepted: true, Detail: "tracker note without defectId: ignored"}, nil
	}

	detail, err := a.api.GetDefect(ctx, ev.Project, defectID)
	if err != nil {
		return a.apiAck("read defect "+defectID, err)
	}
	if !isOpenState(detail.State) {
		return ack{Accepted: true, Detail: "defect " + defectID + " already closed"}, nil
	}
	t := a.st.tracker(ev.Project, defectID)
	if t.Exempt {
		return ack{Accepted: true, Detail: "defect " + defectID + " exempt (human re-opened)"}, nil
	}
	issues, err := a.api.ListIssues(ctx, ev.Project, defectID)
	if err != nil {
		return a.apiAck("list issues for "+defectID, err)
	}
	closedSet := map[string]bool{}
	for _, s := range a.cfg.IssueClosedStates {
		closedSet[s] = true
	}
	var closed *issueLink
	for i := range issues {
		if closedSet[normalizeIssueState(issues[i].State)] {
			closed = &issues[i]
			break
		}
	}
	if closed == nil {
		return ack{Accepted: true, Detail: "no linked issue in a closed state"}, nil
	}
	note := fmt.Sprintf("auto-resolved by %s: tracker issue %s on %s closed (actor %s)",
		id, closed.IssueKey, closed.Tracker, ev.Actor)
	if _, err := a.resolveDefect(ctx, ev.Project, defectID, detail.State, note); err != nil {
		return a.apiAck("resolve defect "+defectID, err)
	}
	a.st.drop(ev.Project, defectID) // lifetime ended
	return ack{Accepted: true, Detail: "resolved " + defectID + " (issue " + closed.IssueKey + " closed)"}, nil
}

// normalizeIssueState lowercases and trims for the closed-set lookup
// (the tracker plane normalizes webhook states the same way).
func normalizeIssueState(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.ReplaceAll(s, " ", "_")))
}

// --- the reopen exemption + lifetime bookkeeping ----------------------------------

// onDefectStateChanged tracks reopen provenance (THE LAW: a defect a
// human re-opened is exempt from auto-resolve for its current lifetime)
// and ends lifetimes at every closed state.
func (a *automation) onDefectStateChanged(ctx context.Context, ev eventMessage) (ack, error) {
	from, _ := ev.Payload["from"].(string)
	to, _ := ev.Payload["to"].(string)
	defectID, _ := ev.Payload["defectId"].(string)
	if defectID == "" {
		return ack{Accepted: true, Detail: "state change without defectId: ignored"}, nil
	}
	t := a.st.tracker(ev.Project, defectID)
	switch {
	case isReopen(from, to):
		// A re-open restarts the evidence from zero whatever re-opened
		// it — the failure that caused it already reset the streak via
		// its run, and belt-and-braces here survives missed runs.
		t.reset()
		if humanActor(ev.Actor) {
			t.Exempt = true
		}
	case isClosedState(to):
		// Any closed state ends the current lifetime: the streak and a
		// previous exemption both die here. (invalid→new later starts a
		// fresh, non-exempt lifetime — the human said the defect is a
		// defect again, not that automation must stay hands-off.)
		a.st.drop(ev.Project, defectID)
	}
	return ack{Accepted: true, Detail: fmt.Sprintf("%s → %s (actor %s) recorded", from, to, ev.Actor)}, nil
}

// isReopen names the machine's re-open edge: fixed/verified → known.
func isReopen(from, to string) bool {
	return (from == stateFixed || from == stateVerified) && to == stateKnown
}

func isClosedState(s string) bool {
	return s == stateFixed || s == stateVerified || s == stateInvalid
}

func isOpenState(s string) bool {
	return s == stateNew || s == stateKnown
}

// humanActor answers whether an actor is a person (or something acting
// on one) rather than automation. `system` is the triage consumer's
// recurrence re-open; plugin:* is another automation; everything else —
// user:<id>, the bootstrap admin, a key, a tracker acting for the
// person who moved the issue — is human-in-origin, and the law exempts
// humans, generously: when in doubt, do not fight.
func humanActor(actor string) bool {
	return actor != "system" && !strings.HasPrefix(actor, "plugin:")
}

// --- the action -------------------------------------------------------------------

// resolveDefect moves an open defect to `fixed` through the public
// state machine — from `new` that needs the acknowledging hop first
// (new→known→fixed; the note on the first hop says why). A RACE (409
// conflict, 404 gone — someone else moved or deleted the defect first)
// loses quietly: that is the human-override law working, not an error.
// Any other refusal (a bad key, a refused hop) propagates so the
// delivery says so — an operator must see automation that cannot act.
func (a *automation) resolveDefect(ctx context.Context, project, defectID, state, note string) (acted bool, err error) {
	if state == stateNew {
		hop := fmt.Sprintf("acknowledged by %s en route to auto-resolve (%s)", id, note)
		if err := a.api.Transition(ctx, project, defectID, stateKnown, hop); err != nil {
			if quietRace(err) {
				return false, nil
			}
			return false, err
		}
		state = stateKnown
	}
	if state == stateKnown {
		if err := a.api.Transition(ctx, project, defectID, stateFixed, note); err != nil {
			if quietRace(err) {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
	return false, nil
}

// quietRace names the two API answers that mean "the world moved
// under us" — a defect another actor transitioned (or deleted) between
// the open-list read and this hop. Retry cannot improve on that.
func quietRace(err error) bool {
	var ae *apiError
	if !errorsAs(err, &ae) {
		return false
	}
	return ae.Status == 409 || ae.Status == 404
}

// apiAck turns an API error into the delivery verdict: terminal 4xx →
// refused (accepted=false — the router audits and advances); anything
// else → transport error (the router retries).
func (a *automation) apiAck(what string, err error) (ack, error) {
	if terminalErr(err) {
		logf(a.out, "error", "%s: terminal API refusal: %v", what, err)
		return ack{Accepted: false, Detail: what + ": " + err.Error()}, nil
	}
	return ack{}, fmt.Errorf("%s: %w", what, err)
}

// splitDefectKey inverts defectKey ("" when the key predates the
// separator — impossible today, cheap to guard).
func splitDefectKey(k string) (project, defectID string) {
	p, d, ok := strings.Cut(k, "\x00")
	if !ok {
		return "", k
	}
	return p, d
}
