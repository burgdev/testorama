package main

// engine.go — the rules. processEvent is the single entry point behind
// event.deliver; every path returns the delivery ack:
//
//	{accepted: true}  — processed, or deliberately nothing to do (the
//	                    router audits a send; duplicate deliveries land
//	                    here via the dedupe ring)
//	{accepted: false} — TERMINAL refusal (audited as failed): a state
//	                    this plugin will refuse again on retry (no
//	                    credential, credential rejected, a terminal CI
//	                    or API refusal, the honest give-up after
//	                    max_transport_attempts)
//	error             — TRANSPORT (the router holds its cursor and
//	                    retries): the CI surface or the Testorama API
//	                    is unreachable, throttled, or the state write
//	                    failed — each redelivery is one more attempt.
//
// REPORT-ONLY, ALWAYS: nothing here writes to Testorama. A CI post
// never mutates the run — structurally, because the plugin's key
// carries only testruns:read.
//
// The mapping law (the proposal's, verbatim):
//
//	verdict  github conclusion   gitlab state
//	passed   success             success
//	unstable <unstable policy>    success (disclosed) unless the
//	                             policy is failure → failed
//	failed   failure             failed
//	""       queued (reserved)   pending (reserved)
//
// Violated gate rules become check-run annotations (failure level
// when the check failed, warning when the gate was report-only); the
// summary carries the counters + gate outcome + the deep link.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

// ack is the event.deliver result shape.
type ack struct {
	Accepted bool   `json:"accepted"`
	Detail   string `json:"detail,omitempty"`
}

// Normalized outcomes (the mapping's core; each poster renders its own
// wire vocabulary from these).
const (
	outcomePending = "pending" // reserved: no start event rides this change
	outcomeSuccess = "success"
	outcomeNeutral = "neutral" // GitHub neutral; GitLab success + disclosure
	outcomeFailure = "failure"
)

// Verdict vocabulary (the presented verdict — FinishEventPayload's).
const (
	verdictPassed   = "passed"
	verdictUnstable = "unstable"
	verdictFailed   = "failed"
)

// Poster target names (state keys + ack detail).
const (
	targetGitHub = "github"
	targetGitLab = "gitlab"
)

// Conventional run-property keys for the commit association, in
// lookup order (first hit wins; the proposal's "conventionally-read"
// fields — environment.properties in the uploaded results dir carries
// them today, first-class run fields are future core work).
var (
	shaKeys    = []string{"git_sha", "GIT_SHA", "GITHUB_SHA", "CI_COMMIT_SHA"}
	githubKeys = []string{"git_repo", "GIT_REPO", "GITHUB_REPOSITORY"} // owner/name form
	gitlabKeys = []string{"gitlab_project", "GITLAB_PROJECT", "CI_PROJECT_PATH"}
)

// gateBlock mirrors the finish payload's gate object (ingest.GateResult
// as marshaled into FinishEventPayload).
type gateBlock struct {
	Outcome           string          `json:"outcome"` // passed | violated
	Downgrade         bool            `json:"downgrade"`
	Rules             []gateRule      `json:"rules"`
	Violated          []gateViolation `json:"violated,omitempty"`
	Skipped           []gateSkip      `json:"skipped,omitempty"`
	ViolatedTruncated int             `json:"violatedTruncated,omitempty"`
	SkippedTruncated  int             `json:"skippedTruncated,omitempty"`
}

type gateRule struct {
	Kind   string  `json:"kind"`
	Metric string  `json:"metric,omitempty"`
	Op     string  `json:"op,omitempty"` // gt (default) | gte
	Value  float64 `json:"value"`
}

type gateViolation struct {
	Index  int      `json:"index"`
	Rule   gateRule `json:"rule"`
	Actual *float64 `json:"actual,omitempty"`
	Reason string   `json:"reason"`
}

type gateSkip struct {
	Index  int      `json:"index"`
	Rule   gateRule `json:"rule"`
	Reason string   `json:"reason"`
}

// counters mirrors the finish payload's counters object.
type counters struct {
	Passed     int64 `json:"passed"`
	Failed     int64 `json:"failed"`
	Broken     int64 `json:"broken"`
	Skipped    int64 `json:"skipped"`
	Unknown    int64 `json:"unknown"`
	Total      int64 `json:"total"`
	Flaky      int64 `json:"flaky"`
	KnownFails int64 `json:"knownFails"`
	NewFails   int64 `json:"newFails"`
}

// processEvent applies one delivered event. It must be called with
// f.mu held (the host serializes deliveries; the lock is belt and
// braces against future dispatch shapes).
func (f *feedback) processEvent(ctx context.Context, ev eventMessage) (any, error) {
	// No credential, or a rejected one: refuse terminally, loudly. The
	// refused audit rows are the operator signal.
	if f.cfg == nil {
		return ack{Accepted: false, Detail: "no credential delivered (plugins.yaml credential: <name>)"}, nil
	}
	if f.cfg.err != nil {
		return ack{Accepted: false, Detail: "credential rejected: " + f.cfg.err.Error()}, nil
	}
	if f.st == nil || f.api == nil || f.post == nil {
		return ack{Accepted: false, Detail: "plugin state not initialized"}, nil
	}
	if !f.cfg.Enabled {
		return ack{Accepted: true, Detail: "plugin disabled (credential enabled: false)"}, nil
	}
	if f.st.hasSeen(ev.ID) {
		return ack{Accepted: true, Detail: "duplicate delivery"}, nil
	}

	var (
		res any
		err error
	)
	switch ev.Type {
	case "testrun.finished":
		res, err = f.onRunFinished(ctx, ev)
	default:
		// gate.outcome / defect.created / defect.updated /
		// defect.state_changed / schedule.failed (and future types the
		// manifest subscribes for wildcard-subscription safety): the
		// poster is verdict-driven — testrun.finished carries the gate
		// block, the counters and the final verdict in one payload;
		// posting on gate.outcome TOO would double-post every gated
		// run. Acknowledge, do nothing.
		res = ack{Accepted: true, Detail: "ignored event type " + ev.Type}
	}
	if err != nil {
		return nil, err // transport: the router retries
	}
	// Settled (accepted or terminal refusal): remember the event id.
	// A terminal refusal replays as a duplicate — fine, the refusal
	// detail is the same.
	f.st.seen(ev.ID)
	if serr := f.store.Save(f.st); serr != nil {
		// The settle happened but the evidence write failed. Retrying
		// re-derives from the CI API idempotently (the probe), so
		// treat this as transport: hold the cursor, let the router
		// redeliver.
		return nil, fmt.Errorf("persist state: %w", serr)
	}
	return res, nil
}

// onRunFinished maps one finished run onto every armed CI surface.
func (f *feedback) onRunFinished(ctx context.Context, ev eventMessage) (ack, error) {
	eff := f.cfg.resolve(ev.Project)
	if !eff.Enabled {
		return ack{Accepted: true, Detail: "plugin disabled for project " + ev.Project}, nil
	}
	if ev.TestRun == "" {
		return ack{Accepted: true, Detail: "run-less testrun.finished: nothing to post"}, nil
	}
	verdict, ok := ev.Payload["verdict"].(string)
	if !ok || verdict == "" {
		return ack{Accepted: false, Detail: "testrun.finished payload without a verdict — refusing rather than guessing"}, nil
	}
	cnt := parseCounters(ev.Payload["counters"])
	gate := parseGate(ev.Payload["gate"])
	if gate != nil && gate.Outcome != "passed" && gate.Outcome != "violated" {
		return ack{Accepted: false, Detail: fmt.Sprintf("unsupported gate outcome %q — plugin too old for this event", gate.Outcome)}, nil
	}

	// The run's public shape: properties (the conventional commit
	// fields), finishedAt, externalRef, title.
	detail, err := f.api.GetRunDetail(ctx, ev.Project, ev.TestRun)
	if err != nil {
		if terminalErr(err) {
			logf(f.out, "error", "read run %s: terminal API refusal: %v", ev.TestRun, err)
			return ack{Accepted: false, Detail: "read run " + ev.TestRun + ": " + err.Error()}, nil
		}
		return ack{}, fmt.Errorf("read run %s: %w", ev.TestRun, err)
	}

	rec := f.st.run(ev.Project, ev.TestRun)
	sha := commitSHA(detail.Properties)
	link := deepLink(f.cfg.APIURL, ev.Project, ev.TestRun)

	var (
		refusals   []string
		holdReason error
	)

	if f.cfg.GitHubToken != "" {
		out, err := f.postTarget(ctx, postInput{
			target: targetGitHub, eff: eff, ev: ev, verdict: verdict,
			cnt: cnt, gate: gate, detail: detail, rec: rec, sha: sha, link: link,
		})
		if err != nil {
			holdReason = err
		} else if out != "" {
			refusals = append(refusals, targetGitHub+": "+out)
		}
	}
	if f.cfg.GitLabToken != "" {
		out, err := f.postTarget(ctx, postInput{
			target: targetGitLab, eff: eff, ev: ev, verdict: verdict,
			cnt: cnt, gate: gate, detail: detail, rec: rec, sha: sha, link: link,
		})
		if err != nil {
			if holdReason == nil {
				holdReason = err
			}
		} else if out != "" {
			refusals = append(refusals, targetGitLab+": "+out)
		}
	}

	// Persist whatever settled/attempt bookkeeping this delivery
	// produced BEFORE answering (the attempts must survive a crash or
	// the give-up count restarts). A failure here is a transport
	// hold: the next delivery re-derives safely.
	if serr := f.store.Save(f.st); serr != nil {
		return ack{}, fmt.Errorf("persist state: %w", serr)
	}

	if holdReason != nil {
		// A surface is transport-sick: hold the cursor. Settled
		// surfaces are recorded; the redelivery skips them.
		return ack{}, holdReason
	}
	if len(refusals) > 0 {
		logf(f.out, "error", "run %s: %s", ev.TestRun, strings.Join(refusals, "; "))
		return ack{Accepted: false, Detail: strings.Join(refusals, "; ")}, nil
	}
	posted := make([]string, 0, 2)
	for _, t := range []string{targetGitHub, targetGitLab} {
		if o, ok := rec.settled(t); ok && o == targetPosted {
			posted = append(posted, t)
		}
	}
	return ack{Accepted: true,
		Detail: fmt.Sprintf("run %s → %s (verdict %s)", ev.TestRun, strings.Join(posted, "+"), verdict)}, nil
}

// postInput bundles one target's posting inputs.
type postInput struct {
	target  string // github | gitlab
	eff     effective
	ev      eventMessage
	verdict string
	cnt     counters
	gate    *gateBlock
	detail  *runDetail
	rec     *runRecord
	sha     string
	link    string
}

// postTarget runs one (run, target) to a settle or a transport hold.
// Returns a refusal detail ("" = clean) or an error (transport).
func (f *feedback) postTarget(ctx context.Context, in postInput) (string, error) {
	t := in.target
	if _, ok := in.rec.settled(t); ok {
		return "", nil // settled on an earlier delivery: replay no-op
	}

	// Honest give-up gate FIRST: a target that burned its attempt
	// budget refuses the delivery (audited) instead of blocking the
	// lane forever.
	if in.rec.Attempts[t] >= f.cfg.MaxTransportAttempts {
		last := in.rec.Detail[t]
		if last == "" {
			last = "transport errors"
		}
		in.rec.settle(t, targetGaveUp, fmt.Sprintf("gave up after %d transport attempts (last: %s)",
			f.cfg.MaxTransportAttempts, last))
		return "gave up after " + itoa(f.cfg.MaxTransportAttempts) +
			" transport attempts (last: " + last + ")", nil
	}

	// Target + commit resolution (override > run properties; both
	// validated — report-only means an unpostable target is a settle,
	// never a run mutation).
	var repo string
	if t == targetGitHub {
		repo = in.eff.GitHubRepo
		if repo == "" {
			repo = lookupProp(in.detail.Properties, githubKeys)
		}
		if repo == "" {
			in.rec.settle(t, targetNoRepo, "")
			return "no GitHub repo (set project.<pid>.github_repo or a git_repo/GITHUB_REPOSITORY property on the run)", nil
		}
		if err := validGitHubRepo(repo); err != nil {
			in.rec.settle(t, targetNoRepo, err.Error())
			return "invalid GitHub repo " + repo + ": " + err.Error(), nil
		}
	} else {
		repo = in.eff.GitLabProj
		if repo == "" {
			repo = lookupProp(in.detail.Properties, gitlabKeys)
		}
		if repo == "" {
			in.rec.settle(t, targetNoRepo, "")
			return "no GitLab project (set project.<pid>.gitlab_project or a gitlab_project/CI_PROJECT_PATH property on the run)", nil
		}
		if err := validGitLabProject(repo); err != nil {
			in.rec.settle(t, targetNoRepo, err.Error())
			return "invalid GitLab project " + repo + ": " + err.Error(), nil
		}
	}
	if in.sha == "" {
		in.rec.settle(t, targetNoSHA, "")
		return "no commit sha on the run (upload environment.properties with git_sha/GITHUB_SHA/CI_COMMIT_SHA)", nil
	}

	outcome, ok := normalizeVerdict(in.verdict, in.eff.Unstable)
	if !ok {
		in.rec.settle(t, targetRefused, "unsupported verdict "+in.verdict)
		return fmt.Sprintf("unsupported verdict %q — plugin too old for this event", in.verdict), nil
	}

	// Existence probe: at-least-once idempotency that survives a
	// crash between post and state save. The GitLab status name is
	// composed WITH the run id (GitLab's analogue of GitHub's
	// external_id): the bare configured name is not run-unique, so a
	// re-run (new run id, same commit) — or a second project targeting
	// the same repo — would probe, find the EARLIER run's entry and
	// settle "existing entry matched" without posting, leaving a
	// failed re-run's commit green. Probe and create both use the
	// composed string, so the crash-recovery probe stays exact.
	var (
		exists     bool
		err        error
		externalID = externalIDPrefix + in.ev.TestRun
		glName     = gitlabStatusName(f.cfg.GitLabStatusName, in.ev.TestRun)
	)
	if t == targetGitHub {
		exists, err = f.post.GitHubCheckRunExists(ctx, repo, in.sha, f.cfg.GitHubCheckName, externalID)
	} else {
		exists, err = f.post.GitLabStatusExists(ctx, repo, in.sha, glName)
	}
	if err != nil {
		return f.transportOrRefuse(in, t, repo, err)
	}
	if exists {
		in.rec.settle(t, targetPosted, "existing entry matched")
		return "", nil
	}

	// Post.
	if t == targetGitHub {
		cr := buildCheckRun(f.cfg.GitHubCheckName, in.sha, externalID, outcome, in.verdict, in.gate, in.cnt, in.detail, in.ev, in.link)
		err = f.post.CreateGitHubCheckRun(ctx, repo, cr)
	} else {
		st := buildStatus(glName, outcome, in.verdict, in.gate, in.cnt, in.link)
		err = f.post.CreateGitLabStatus(ctx, repo, in.sha, st)
	}
	if err != nil {
		return f.transportOrRefuse(in, t, repo, err)
	}
	in.rec.settle(t, targetPosted, "")
	return "", nil
}

// transportOrRefuse classifies one CI error into the delivery verdict:
// terminal → settle + refusal detail; transport → attempt++ (persist
// happens in the caller) + hold. When the attempt budget is exhausted
// the give-up happens on the NEXT delivery (the pre-gate above), so
// the last in-budget attempt always holds — the router gets one more
// chance before the plugin writes the failure off.
func (f *feedback) transportOrRefuse(in postInput, t, repo string, err error) (string, error) {
	if terminalErr(err) {
		in.rec.settle(t, targetRefused, err.Error())
		logf(f.out, "error", "%s: terminal CI refusal on %s: %v", in.ev.TestRun, t, err)
		return err.Error(), nil
	}
	in.rec.Attempts[t]++
	in.rec.Detail[t] = err.Error()
	logf(f.out, "warn", "%s: %s transport attempt %d/%d: %v",
		in.ev.TestRun, t, in.rec.Attempts[t], f.cfg.MaxTransportAttempts, err)
	return "", fmt.Errorf("%s post (%s): %w", t, repo, err)
}

// --- the mapping (pure; unit-pinned) -------------------------------------------------

// normalizeVerdict maps the presented verdict (+ the per-project
// unstable policy) onto the normalized outcome. ok=false for verdicts
// this plugin does not know (refused loudly, never guessed).
func normalizeVerdict(verdict, unstable string) (string, bool) {
	switch verdict {
	case verdictPassed:
		return outcomeSuccess, true
	case verdictFailed:
		return outcomeFailure, true
	case verdictUnstable:
		switch unstable {
		case unstableFailure:
			return outcomeFailure, true
		case unstableSuccess:
			return outcomeSuccess, true
		default: // neutral (the default policy)
			return outcomeNeutral, true
		}
	case "": // defensive totality: no start event rides this change
		return outcomePending, true
	}
	return "", false
}

// githubConclusion renders the normalized outcome in the Checks API's
// conclusion vocabulary (pending renders status=queued instead).
func githubConclusion(outcome string) (status, conclusion string) {
	switch outcome {
	case outcomeSuccess:
		return githubStatusDone, "success"
	case outcomeFailure:
		return githubStatusDone, "failure"
	case outcomeNeutral:
		return githubStatusDone, "neutral"
	default: // pending
		return githubStatusQueue, ""
	}
}

// gitlabState renders the normalized outcome in GitLab's commit
// status vocabulary (no neutral: neutral maps to success — the
// description discloses the unstable verdict).
func gitlabState(outcome string) string {
	switch outcome {
	case outcomeSuccess, outcomeNeutral:
		return "success"
	case outcomeFailure:
		return "failed"
	default: // pending
		return "pending"
	}
}

// ruleLabel renders one gate rule compactly (annotation titles,
// summaries): "newFails > 0", "metricMax p95_ms > 250".
func ruleLabel(r gateRule) string {
	op := ">"
	if r.Op == "gte" {
		op = ">="
	}
	kind := r.Kind
	if r.Metric != "" {
		kind += " " + r.Metric
	}
	return fmt.Sprintf("%s %s %s", kind, op, trimFloat(r.Value))
}

// trimFloat renders a float without trailing zeros.
func trimFloat(v float64) string {
	s := fmt.Sprintf("%g", v)
	return s
}

// gateAnnotations maps violated rules to check-run annotations. The
// "file" is the gate policy itself: line i+1 is rule index i — the
// honest anchor when a violation has no source location. Level is
// failure when the check failed (the block-the-merge posture),
// warning when the gate was report-only. The list is capped at the
// API's 50-annotation limit.
func gateAnnotations(gate *gateBlock, outcome string) []githubAnnotation {
	if gate == nil || len(gate.Violated) == 0 {
		return nil
	}
	level := "warning"
	if outcome == outcomeFailure {
		level = "failure"
	}
	var out []githubAnnotation
	for _, v := range gate.Violated {
		if len(out) >= maxGitHubAnnotations {
			break
		}
		msg := v.Reason
		if v.Actual != nil {
			msg = fmt.Sprintf("%s (actual %s)", msg, trimFloat(*v.Actual))
		}
		out = append(out, githubAnnotation{
			Path:      "testorama/gate-policy",
			StartLine: v.Index + 1,
			EndLine:   v.Index + 1,
			Level:     level,
			Title:     fmt.Sprintf("gate rule #%d: %s", v.Index, ruleLabel(v.Rule)),
			Message:   msg,
		})
	}
	return out
}

// summaryText renders the check-run summary: counters + gate outcome +
// the deep link (the proposal's "summary carries counters + deep link
// to the run view"). Annotation-cap and detail-cap truncations are
// disclosed here.
func summaryText(verdict string, cnt counters, gate *gateBlock, outcome string, link string, ref string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Testorama verdict: **%s**", verdict)
	if ref != "" {
		fmt.Fprintf(&b, " (`%s`)", ref)
	}
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Counters: %d passed · %d failed · %d broken · %d skipped · %d unknown · %d flaky (new fails %d / known fails %d)\n",
		cnt.Passed, cnt.Failed, cnt.Broken, cnt.Skipped, cnt.Unknown, cnt.Flaky, cnt.NewFails, cnt.KnownFails)
	if gate == nil {
		b.WriteString("Quality gate: none (no policy on the project)\n")
	} else {
		switch gate.Outcome {
		case "violated":
			fmt.Fprintf(&b, "Quality gate: **violated** — %d rule(s):", len(gate.Violated)+gate.ViolatedTruncated)
			labels := make([]string, 0, len(gate.Violated))
			for _, v := range gate.Violated {
				labels = append(labels, ruleLabel(v.Rule))
			}
			if len(labels) > 0 {
				fmt.Fprintf(&b, " %s", strings.Join(labels, ", "))
			}
			if gate.ViolatedTruncated > 0 {
				fmt.Fprintf(&b, " (+%d dropped by the event's detail cap)", gate.ViolatedTruncated)
			}
			b.WriteString("\n")
			if n := len(gate.Violated); n > maxGitHubAnnotations {
				fmt.Fprintf(&b, "(first %d rules annotated — the Checks API caps annotations at %d)\n",
					maxGitHubAnnotations, maxGitHubAnnotations)
			}
			if gate.Downgrade {
				b.WriteString("(policy downgrades a passing verdict to failed)\n")
			} else if outcome != outcomeFailure {
				b.WriteString("(report-only policy — the verdict was not downgraded)\n")
			}
		default:
			fmt.Fprintf(&b, "Quality gate: passed (%d rule(s))\n", len(gate.Rules))
		}
		if n := len(gate.Skipped) + gate.SkippedTruncated; n > 0 {
			fmt.Fprintf(&b, "Skipped rules (no baseline): %d\n", n)
		}
	}
	if link != "" {
		fmt.Fprintf(&b, "\n[Open the run in Testorama](%s)", link)
	}
	return b.String()
}

// checkTitle renders the check-run output title.
func checkTitle(verdict string, gate *gateBlock) string {
	title := "Testorama: " + verdict
	if gate != nil && gate.Outcome == "violated" {
		title += " · gate violated"
	}
	return title
}

// buildCheckRun assembles the GitHub payload for one run.
func buildCheckRun(checkName, sha, externalID, outcome, verdict string, gate *gateBlock,
	cnt counters, detail *runDetail, ev eventMessage, link string) githubCheckRun {
	status, conclusion := githubConclusion(outcome)
	completed := isoTime(detail.FinishedAt)
	if completed == "" && ev.OccurredAt > 0 {
		completed = isoTime(ev.OccurredAt)
	}
	cr := githubCheckRun{
		Name:       checkName,
		HeadSHA:    sha,
		Status:     status,
		ExternalID: externalID,
	}
	if status == githubStatusDone {
		cr.Conclusion = conclusion
		cr.CompletedAt = completed
	}
	ref := detail.ExternalRef
	cr.Output = &githubOutput{
		Title:       checkTitle(verdict, gate),
		Summary:     summaryText(verdict, cnt, gate, outcome, link, ref),
		Annotations: gateAnnotations(gate, outcome),
	}
	return cr
}

// gitlabStatusName composes the wire status name with the run id.
// GitLab statuses are probed and matched BY NAME — a bare configured
// name is not run-unique, so without the run id a re-run on the same
// commit (or a second project posting to the same repo) would match
// the earlier run's entry and never post its own verdict. With the
// run id in the name, one commit shows one status per run — the
// honest per-run visibility. The configured base is trimmed (run id
// kept intact — it IS the uniqueness) at GitLab's 255-char name cap.
func gitlabStatusName(base, runID string) string {
	suffix := "/" + runID
	if len(base)+len(suffix) <= maxGitLabStatusName {
		return base + suffix
	}
	r := []rune(base)
	for len(string(r))+len(suffix) > maxGitLabStatusName && len(r) > 0 {
		r = r[:len(r)-1]
	}
	return string(r) + suffix
}

// buildStatus assembles the GitLab payload for one run.
func buildStatus(name, outcome, verdict string, gate *gateBlock, cnt counters, link string) gitlabCommitStatus {
	st := gitlabCommitStatus{State: gitlabState(outcome), Name: name, TargetURL: link}
	var b strings.Builder
	fmt.Fprintf(&b, "Testorama %s", verdict)
	if verdict == verdictUnstable {
		fmt.Fprintf(&b, " (%d known fails)", cnt.KnownFails)
	}
	if gate != nil && gate.Outcome == "violated" {
		fmt.Fprintf(&b, " — gate violated (%d rule(s))", len(gate.Violated)+gate.ViolatedTruncated)
	}
	fmt.Fprintf(&b, ": %d passed, %d failed, %d broken", cnt.Passed, cnt.Failed, cnt.Broken)
	if link != "" {
		fmt.Fprintf(&b, " · %s", link)
	}
	st.Description = truncateDescription(b.String())
	return st
}

// --- payload + property helpers ------------------------------------------------------

// parseCounters extracts the counters object (missing → zero).
func parseCounters(v any) counters {
	raw, err := json.Marshal(v)
	if err != nil {
		return counters{}
	}
	var c counters
	if err := json.Unmarshal(raw, &c); err != nil {
		return counters{}
	}
	return c
}

// parseGate extracts the finish payload's gate object (absent → nil:
// the run finished with no policy).
func parseGate(v any) *gateBlock {
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var g gateBlock
	if err := json.Unmarshal(raw, &g); err != nil {
		return nil
	}
	return &g
}

// lookupProp returns the first non-empty value among the keys
// (case-insensitive fallback: properties arrive in whatever case the
// CI wrote them).
func lookupProp(props map[string]string, keys []string) string {
	if len(props) == 0 {
		return ""
	}
	for _, k := range keys {
		if v := strings.TrimSpace(props[k]); v != "" {
			return v
		}
	}
	// Case-insensitive pass (GIT_SHA vs git_sha vs Git_Sha).
	lower := make(map[string]string, len(props))
	for k, v := range props {
		lower[strings.ToLower(k)] = v
	}
	for _, k := range keys {
		if v := strings.TrimSpace(lower[strings.ToLower(k)]); v != "" {
			return v
		}
	}
	return ""
}

// commitSHA reads + validates the conventional sha properties. Only
// FULL shas pass (40 or 64 hex): both CI APIs anchor on the full
// commit — a short sha would 404 and read as a broken integration.
func commitSHA(props map[string]string) string {
	v := strings.ToLower(strings.TrimSpace(lookupProp(props, shaKeys)))
	n := len(v)
	if n != 40 && n != 64 {
		return ""
	}
	for _, r := range v {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return ""
		}
	}
	return v
}

// deepLink builds the run-view link (the single-binary deployment
// serves the web UI at the API origin; a split deployment overrides
// api_url with the UI-reachable origin).
func deepLink(apiURL, project, run string) string {
	return apiURL + "/projects/" + url.PathEscape(project) + "/testruns/" + url.PathEscape(run)
}

// itoa keeps fmt out of hot one-liners.
func itoa(n int) string { return fmt.Sprintf("%d", n) }
