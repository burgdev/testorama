package main

// engine_test.go — the mapping law and the delivery contract, unit
// level: the verdict→outcome→(GitHub check run | GitLab status) matrix
// (incl. pending/success/failure/neutral), gate violations →
// annotations (multi-rule, truncation, the 50-annotation API cap),
// the postTarget flow (settles, transport holds, the honest give-up,
// terminal refusals, probe no-ops), and the processEvent guards.

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
)

// --- fakes -----------------------------------------------------------------------

type fakeAPI struct {
	detail *runDetail
	err    error
}

func (f *fakeAPI) GetRunDetail(ctx context.Context, project, run string) (*runDetail, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.detail, nil
}

type fakePoster struct {
	ghProbeHit  bool // probe answers exists even without a local create (crash-window fakes)
	ghExistsErr error
	ghCreateErr error
	glProbeHit  map[string]bool // extra pre-seeded names the probe answers exists for
	glExistsErr error
	glCreateErr error

	ghCheckRuns  []githubCheckRun
	glStatuses   []gitlabCommitStatus
	probes       int
	ghProbedIDs  []string // every external id probed (order preserved)
	glProbedName []string // every status name probed (order preserved)
}

// GitHubCheckRunExists behaves like the listing endpoint: it matches
// the external id against the check runs this fake already created
// (plus the static ghProbeHit override).
func (p *fakePoster) GitHubCheckRunExists(ctx context.Context, repo, sha, checkName, externalID string) (bool, error) {
	p.probes++
	p.ghProbedIDs = append(p.ghProbedIDs, externalID)
	if p.ghExistsErr != nil {
		return false, p.ghExistsErr
	}
	for _, cr := range p.ghCheckRuns {
		if cr.ExternalID == externalID {
			return true, nil
		}
	}
	return p.ghProbeHit, nil
}

func (p *fakePoster) CreateGitHubCheckRun(ctx context.Context, repo string, cr githubCheckRun) error {
	if p.ghCreateErr != nil {
		return p.ghCreateErr
	}
	p.ghCheckRuns = append(p.ghCheckRuns, cr)
	return nil
}

// GitLabStatusExists behaves like the listing endpoint: it matches
// the name against the statuses this fake already created (plus any
// pre-seeded glProbeHit names).
func (p *fakePoster) GitLabStatusExists(ctx context.Context, project, sha, name string) (bool, error) {
	p.probes++
	p.glProbedName = append(p.glProbedName, name)
	if p.glExistsErr != nil {
		return false, p.glExistsErr
	}
	for _, st := range p.glStatuses {
		if st.Name == name {
			return true, nil
		}
	}
	return p.glProbeHit[name], nil
}

func (p *fakePoster) CreateGitLabStatus(ctx context.Context, project, sha string, st gitlabCommitStatus) error {
	if p.glCreateErr != nil {
		return p.glCreateErr
	}
	p.glStatuses = append(p.glStatuses, st)
	return nil
}

// newTestPlugin wires a feedback with the fake seams.
func newTestPlugin(cfg *settings, api apiClient, post poster, store stateStore) *feedback {
	if store == nil {
		store = &memStateStore{}
	}
	f := newFeedback(bufio.NewWriter(io.Discard), store)
	f.cfg = cfg
	f.st, _ = store.Load()
	if f.st == nil {
		f.st = newState()
	}
	f.api = api
	f.post = post
	return f
}

func testConfig() *settings {
	return &settings{
		APIURL: "http://testorama.test", APIKey: "tor_x",
		GitHubToken: "ghs_x", GitHubCheckName: "testorama",
		GitLabToken: "glpat_x", GitLabStatusName: "testorama",
		Unstable: unstableNeutral, MaxTransportAttempts: defaultMaxTransportAttempts,
		Enabled: true, Projects: map[string]*projectOverrides{},
	}
}

func validSHA() string {
	return strings.Repeat("abc123def0", 4) // 40-hex
}

func finishedEvent(verdict string) eventMessage {
	return eventMessage{
		ID: "ev-1", Type: "testrun.finished", Project: "demo", TestRun: "run-1",
		OccurredAt: 1730000000000,
		Payload: map[string]any{
			"reason":  "explicit",
			"verdict": verdict,
			"counters": map[string]any{
				"passed": 41.0, "failed": 2.0, "broken": 0.0, "skipped": 1.0,
				"unknown": 0.0, "total": 44.0, "flaky": 1.0, "knownFails": 1.0, "newFails": 1.0,
			},
		},
	}
}

// --- the mapping matrix -----------------------------------------------------------

// TestVerdictMappingMatrix pins the proposal's law, every row: the
// normalized outcome, the GitHub (status, conclusion) pair, and the
// GitLab state — including pending (reserved: no start event rides
// this change) and the three unstable policies.
func TestVerdictMappingMatrix(t *testing.T) {
	cases := []struct {
		verdict      string
		unstable     string
		outcome      string
		ghStatus     string
		ghConclusion string
		glState      string
	}{
		{verdictPassed, unstableNeutral, outcomeSuccess, "completed", "success", "success"},
		{verdictFailed, unstableNeutral, outcomeFailure, "completed", "failure", "failed"},
		{verdictUnstable, unstableNeutral, outcomeNeutral, "completed", "neutral", "success"},
		{verdictUnstable, unstableSuccess, outcomeSuccess, "completed", "success", "success"},
		{verdictUnstable, unstableFailure, outcomeFailure, "completed", "failure", "failed"},
		{"", unstableNeutral, outcomePending, "queued", "", "pending"},
	}
	for _, c := range cases {
		t.Run(c.verdict+"/"+c.unstable, func(t *testing.T) {
			outcome, ok := normalizeVerdict(c.verdict, c.unstable)
			if !ok || outcome != c.outcome {
				t.Fatalf("normalizeVerdict(%q, %q) = %q ok=%v, want %q", c.verdict, c.unstable, outcome, ok, c.outcome)
			}
			st, con := githubConclusion(outcome)
			if st != c.ghStatus || con != c.ghConclusion {
				t.Fatalf("githubConclusion(%q) = (%q, %q), want (%q, %q)", outcome, st, con, c.ghStatus, c.ghConclusion)
			}
			if gl := gitlabState(outcome); gl != c.glState {
				t.Fatalf("gitlabState(%q) = %q, want %q", outcome, gl, c.glState)
			}
		})
	}
	// An unknown verdict never gets guessed at.
	if _, ok := normalizeVerdict("flabbergasted", unstableNeutral); ok {
		t.Fatal("unknown verdict mapped — must refuse")
	}
}

// TestGateAnnotationsMultiRule pins multi-rule violations → one
// annotation per rule (line = rule index + 1, the policy-as-file
// anchor), warning level for report-only, failure level when the
// check failed, and the actual value folded into the message.
func TestGateAnnotationsMultiRule(t *testing.T) {
	two := 7.0
	gate := &gateBlock{Outcome: "violated", Violated: []gateViolation{
		{Index: 0, Rule: gateRule{Kind: "newFails", Value: 0}, Actual: &two,
			Reason: "7 new failing results, gate allows 0"},
		{Index: 2, Rule: gateRule{Kind: "metricMax", Metric: "p95_ms", Op: "gte", Value: 250}, Actual: &two,
			Reason: "run mean for p95_ms is 7ms, gate demands >= 250"},
		{Index: 4, Rule: gateRule{Kind: "duration", Value: 60000},
			Reason: "run wall time 61000ms exceeds 60000ms"},
	}}
	warn := gateAnnotations(gate, outcomeSuccess)
	if len(warn) != 3 {
		t.Fatalf("annotations = %d, want 3", len(warn))
	}
	if warn[0].Level != "warning" || warn[0].Path != "testorama/gate-policy" {
		t.Fatalf("report-only annotation = %+v, want warning on the policy file", warn[0])
	}
	if warn[0].StartLine != 1 || warn[0].EndLine != 1 {
		t.Fatalf("rule #0 anchored at line %d, want 1 (index+1)", warn[0].StartLine)
	}
	if warn[1].StartLine != 3 || warn[2].StartLine != 5 {
		t.Fatalf("anchors = %d, %d, want 3, 5 (index+1)", warn[1].StartLine, warn[2].StartLine)
	}
	if warn[0].Title != "gate rule #0: newFails > 0" {
		t.Fatalf("title = %q", warn[0].Title)
	}
	if want := "gate rule #2: metricMax p95_ms >= 250"; warn[1].Title != want {
		t.Fatalf("title = %q, want %q", warn[1].Title, want)
	}
	if !strings.Contains(warn[0].Message, "(actual 7)") {
		t.Fatalf("message lacks the actual: %q", warn[0].Message)
	}
	fail := gateAnnotations(gate, outcomeFailure)
	if fail[0].Level != "failure" || fail[2].Level != "failure" {
		t.Fatalf("failed-check annotations must be failure level: %+v", fail)
	}
	// No gate / passed gate → no annotations.
	if a := gateAnnotations(nil, outcomeFailure); a != nil {
		t.Fatalf("nil gate annotated: %+v", a)
	}
	if a := gateAnnotations(&gateBlock{Outcome: "passed"}, outcomeFailure); a != nil {
		t.Fatalf("passed gate annotated: %+v", a)
	}
}

// TestGateAnnotationsCap pins the 50-annotation API cap.
func TestGateAnnotationsCap(t *testing.T) {
	gate := &gateBlock{Outcome: "violated"}
	for i := 0; i < 60; i++ {
		gate.Violated = append(gate.Violated, gateViolation{
			Index: i, Rule: gateRule{Kind: "failed", Value: 0}, Reason: "boom"})
	}
	a := gateAnnotations(gate, outcomeFailure)
	if len(a) != maxGitHubAnnotations {
		t.Fatalf("annotations = %d, want capped at %d", len(a), maxGitHubAnnotations)
	}
}

// TestSummaryText pins the proposal's "summary carries counters +
// deep link" plus every truncation disclosure.
func TestSummaryText(t *testing.T) {
	cnt := counters{Passed: 41, Failed: 2, Skipped: 1, Flaky: 1, NewFails: 1, KnownFails: 1}
	link := "http://t.test/projects/demo/testruns/run-1"

	s := summaryText(verdictPassed, cnt, nil, outcomeSuccess, link, "smoke#42")
	for _, want := range []string{
		"verdict: **passed**", "`smoke#42`",
		"41 passed · 2 failed", "new fails 1 / known fails 1",
		"Quality gate: none",
		"[Open the run in Testorama](http://t.test/projects/demo/testruns/run-1)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("summary missing %q:\n%s", want, s)
		}
	}

	// Violated, report-only, with a truncated detail list and more
	// rules than the annotation cap.
	gate := &gateBlock{Outcome: "violated", ViolatedTruncated: 3, Skipped: []gateSkip{{Index: 1, Rule: gateRule{Kind: "metricMaxDeltaPercent", Metric: "p95", Value: 20}}}}
	for i := 0; i < 55; i++ {
		gate.Violated = append(gate.Violated, gateViolation{
			Index: i, Rule: gateRule{Kind: "failed", Value: 0}, Reason: "boom"})
	}
	s = summaryText(verdictPassed, cnt, gate, outcomeSuccess, link, "")
	for _, want := range []string{
		"Quality gate: **violated** — 58 rule(s)",
		"(+3 dropped by the event's detail cap)",
		"first 50 rules annotated — the Checks API caps annotations at 50",
		"(report-only policy — the verdict was not downgraded)",
		"Skipped rules (no baseline): 1",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("summary missing %q:\n%s", want, s)
		}
	}

	// Downgrade disclosure replaces the report-only note.
	gate2 := &gateBlock{Outcome: "violated", Downgrade: true,
		Violated: []gateViolation{{Index: 0, Rule: gateRule{Kind: "newFails", Value: 0}, Reason: "r"}}}
	s = summaryText(verdictFailed, cnt, gate2, outcomeFailure, link, "")
	if !strings.Contains(s, "policy downgrades a passing verdict to failed") {
		t.Errorf("summary lacks the downgrade note:\n%s", s)
	}
	if strings.Contains(s, "report-only") {
		t.Errorf("downgraded summary still claims report-only:\n%s", s)
	}
}

// TestBuildCheckRun pins the wire shape: completed status, conclusion,
// completed_at from the run's finishedAt (event occurredAt fallback),
// the external id, and the queued shape for the reserved pending row.
func TestBuildCheckRun(t *testing.T) {
	detail := &runDetail{ExternalRef: "ci#7", FinishedAt: 1730000000000}
	cr := buildCheckRun("testorama", validSHA(), "testorama:run-1", outcomeFailure,
		verdictFailed, &gateBlock{Outcome: "violated", Violated: []gateViolation{
			{Index: 1, Rule: gateRule{Kind: "newFails", Value: 0}, Reason: "r"}}},
		counters{Failed: 2}, detail, finishedEvent(verdictFailed), "http://l")
	if cr.Name != "testorama" || cr.HeadSHA != validSHA() || cr.ExternalID != "testorama:run-1" {
		t.Fatalf("identity fields wrong: %+v", cr)
	}
	if cr.Status != "completed" || cr.Conclusion != "failure" {
		t.Fatalf("status/conclusion = %s/%s", cr.Status, cr.Conclusion)
	}
	if cr.CompletedAt != "2024-10-27T03:33:20Z" {
		t.Fatalf("completed_at = %q", cr.CompletedAt)
	}
	if cr.Output == nil || len(cr.Output.Annotations) != 1 {
		t.Fatalf("output annotations missing: %+v", cr.Output)
	}
	// Pending (reserved): queued, no conclusion, no completed_at.
	detailNoFin := &runDetail{}
	ev := finishedEvent("")
	cr = buildCheckRun("testorama", validSHA(), "testorama:run-1", outcomePending,
		"", nil, counters{}, detailNoFin, ev, "")
	if cr.Status != "queued" || cr.Conclusion != "" || cr.CompletedAt != "" {
		t.Fatalf("pending check run = %+v, want queued with no conclusion", cr)
	}
}

// TestBuildStatus pins the GitLab wire shape incl. the 255-char
// description cap (never mid-rune).
func TestBuildStatus(t *testing.T) {
	st := buildStatus("testorama", outcomeFailure, verdictFailed,
		&gateBlock{Outcome: "violated", Violated: []gateViolation{
			{Index: 0, Rule: gateRule{Kind: "newFails", Value: 0}, Reason: "r"}}},
		counters{Passed: 41, Failed: 2}, "http://l")
	if st.State != "failed" || st.Name != "testorama" || st.TargetURL != "http://l" {
		t.Fatalf("status = %+v", st)
	}
	for _, want := range []string{"Testorama failed", "gate violated (1 rule(s))", "41 passed, 2 failed"} {
		if !strings.Contains(st.Description, want) {
			t.Errorf("description missing %q: %s", want, st.Description)
		}
	}
	// Unstable neutral: success state, known-fails disclosure.
	st = buildStatus("testorama", outcomeNeutral, verdictUnstable, nil, counters{KnownFails: 4}, "http://l")
	if st.State != "success" || !strings.Contains(st.Description, "(4 known fails)") {
		t.Fatalf("unstable gitlab status = %+v", st)
	}
	// Truncation on rune boundaries.
	long := buildStatus("testorama", outcomeSuccess, verdictPassed, nil, counters{}, strings.Repeat("ü", 300))
	if len([]rune(long.Description)) > maxGitLabDescription+1 {
		t.Fatalf("description not truncated on runes: %d runes", len([]rune(long.Description)))
	}
}

// TestGitLabStatusNameComposition pins the run-unique wire name: base
// + "/" + run id, and the 255-char cap trims the BASE on a rune
// boundary while the run id — the uniqueness — stays intact.
func TestGitLabStatusNameComposition(t *testing.T) {
	if got := gitlabStatusName("testorama", "run-1"); got != "testorama/run-1" {
		t.Fatalf("composed name = %q", got)
	}
	long := strings.Repeat("ü", 200) // 400 bytes — forces the trim
	got := gitlabStatusName(long, "run-1")
	if len(got) > maxGitLabStatusName {
		t.Fatalf("composed name exceeds the cap: %d bytes", len(got))
	}
	if !strings.HasSuffix(got, "/run-1") {
		t.Fatalf("run id must survive the trim intact: %q", got[len(got)-20:])
	}
	// A pathological run id longer than the cap: still returns a name
	// (the CI API's own length refusal is then terminal + audited).
	if got := gitlabStatusName("t", strings.Repeat("r", 300)); got == "" {
		t.Fatal("composition must never return empty")
	}
}

// --- commit association ------------------------------------------------------------

func TestCommitSHAConventions(t *testing.T) {
	sha64 := strings.Repeat("ab", 32) // 64 hex chars
	cases := []struct {
		name  string
		props map[string]string
		want  string
	}{
		{"git_sha", map[string]string{"git_sha": strings.Repeat("0f", 20)}, strings.Repeat("0f", 20)},
		{"GITHUB_SHA alias", map[string]string{"GITHUB_SHA": strings.Repeat("0f", 20)}, strings.Repeat("0f", 20)},
		{"CI_COMMIT_SHA alias", map[string]string{"CI_COMMIT_SHA": sha64}, sha64},
		{"case-insensitive fallback", map[string]string{"Git_Sha": strings.Repeat("0f", 20)}, strings.Repeat("0f", 20)},
		{"uppercase value normalized", map[string]string{"git_sha": strings.ToUpper(strings.Repeat("0f", 20))}, strings.Repeat("0f", 20)},
		{"short sha rejected", map[string]string{"git_sha": "0f0f0f0"}, ""},
		{"non-hex rejected", map[string]string{"git_sha": strings.Repeat("zz", 20)}, ""},
		{"absent", map[string]string{}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := commitSHA(c.props); got != c.want {
				t.Fatalf("commitSHA = %q, want %q", got, c.want)
			}
		})
	}
}

func TestLookupPropOrder(t *testing.T) {
	props := map[string]string{"git_repo": "acme/one", "GITHUB_REPOSITORY": "acme/two"}
	if got := lookupProp(props, githubKeys); got != "acme/one" {
		t.Fatalf("first key must win: %q", got)
	}
	if got := lookupProp(map[string]string{"GITHUB_REPOSITORY": "acme/two"}, githubKeys); got != "acme/two" {
		t.Fatalf("alias lookup failed: %q", got)
	}
}

// --- processEvent guards ------------------------------------------------------------

func TestProcessEventGuards(t *testing.T) {
	cfg := testConfig()
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}

	// No credential: terminal refusal.
	f := newFeedback(bufio.NewWriter(io.Discard), &memStateStore{})
	if r, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil ||
		r.(ack).Accepted {
		t.Fatalf("no credential must refuse: %v %v", r, err)
	}
	// Rejected credential: terminal refusal naming the reason.
	f = newTestPlugin(&settings{err: fmt.Errorf("boom")}, api, post, nil)
	if r, _ := f.processEvent(context.Background(), finishedEvent(verdictFailed)); r.(ack).Accepted {
		t.Fatal("rejected credential must refuse")
	}
	// Disabled: accepted no-op.
	dis := testConfig()
	dis.Enabled = false
	f = newTestPlugin(dis, api, post, nil)
	if r, _ := f.processEvent(context.Background(), finishedEvent(verdictFailed)); !r.(ack).Accepted {
		t.Fatal("disabled plugin must accept-and-ignore")
	}
	// Unknown/ignored event types: accepted, no poster traffic.
	f = newTestPlugin(cfg, api, post, nil)
	for i, typ := range []string{"gate.outcome", "defect.created", "schedule.failed"} {
		ev := finishedEvent(verdictFailed)
		ev.Type = typ
		ev.ID = fmt.Sprintf("ev-ignored-%d", i)
		if r, err := f.processEvent(context.Background(), ev); err != nil || !r.(ack).Accepted {
			t.Fatalf("%s must be acknowledged-and-ignored: %v %v", typ, r, err)
		}
	}
	if len(post.ghCheckRuns) != 0 || len(post.glStatuses) != 0 {
		t.Fatal("ignored event types must not post")
	}
	// Payload without a verdict: refused, never guessed at.
	ev := finishedEvent("")
	ev.ID = "ev-no-verdict"
	delete(ev.Payload, "verdict")
	if r, _ := f.processEvent(context.Background(), ev); r.(ack).Accepted {
		t.Fatal("verdict-less payload must refuse")
	}
}

// --- the posting flow ---------------------------------------------------------------

func runFlow(t *testing.T, cfg *settings, api apiClient, post poster) (ack, error) {
	t.Helper()
	f := newTestPlugin(cfg, api, post, nil)
	r, err := f.processEvent(context.Background(), finishedEvent(verdictFailed))
	a, _ := r.(ack)
	return a, err
}

func TestPostFlowHappyPathBothTargets(t *testing.T) {
	cfg := testConfig()
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo"), GitLabProj: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()},
		FinishedAt: 1730000000000, ExternalRef: "ci#7"}}
	post := &fakePoster{}
	a, err := runFlow(t, cfg, api, post)
	if err != nil || !a.Accepted {
		t.Fatalf("happy path = %+v %v", a, err)
	}
	if len(post.ghCheckRuns) != 1 || len(post.glStatuses) != 1 {
		t.Fatalf("posts = %d gh / %d gl", len(post.ghCheckRuns), len(post.glStatuses))
	}
	if post.ghCheckRuns[0].Conclusion != "failure" || post.glStatuses[0].State != "failed" {
		t.Fatalf("verdict mapping wrong: %+v %+v", post.ghCheckRuns[0], post.glStatuses[0])
	}
	if !strings.Contains(a.Detail, "github+gitlab") {
		t.Fatalf("ack detail = %q", a.Detail)
	}
}

func TestPostFlowRepoFromProperties(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = "" // github only
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{
		"git_sha": validSHA(), "GITHUB_REPOSITORY": "acme/from-props"}}}
	post := &fakePoster{}
	if a, err := runFlow(t, cfg, api, post); err != nil || !a.Accepted {
		t.Fatalf("props repo flow = %+v %v", a, err)
	}
	if len(post.ghCheckRuns) != 1 {
		t.Fatalf("check runs = %d", len(post.ghCheckRuns))
	}
}

func TestPostFlowNoRepoAndNoSHASettles(t *testing.T) {
	cfg := testConfig() // no overrides
	cfg.GitLabToken = ""
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{}}} // no repo, no sha
	post := &fakePoster{}
	a, err := runFlow(t, cfg, api, post)
	if err != nil {
		t.Fatalf("no-repo is a settle, never a hold: %v", err)
	}
	if a.Accepted {
		t.Fatalf("no-repo settle must be a refusal detail (operator signal): %+v", a)
	}
	if !strings.Contains(a.Detail, "no GitHub repo") {
		t.Fatalf("detail = %q", a.Detail)
	}
	// With a repo but no sha: the no-commit settle.
	api.detail.Properties = map[string]string{"GITHUB_REPOSITORY": "acme/x"}
	a, err = runFlow(t, cfg, api, post)
	if err != nil || a.Accepted || !strings.Contains(a.Detail, "no commit sha") {
		t.Fatalf("no-sha settle = %+v %v", a, err)
	}
	if post.probes != 0 || len(post.ghCheckRuns) != 0 {
		t.Fatal("nothing may be probed or posted without a sha")
	}
}

func TestPostFlowInvalidRepoRefused(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{
		"git_sha": validSHA(), "git_repo": "https://github.com/acme/x"}}} // URL, not owner/name
	post := &fakePoster{}
	a, err := runFlow(t, cfg, api, post)
	if err != nil || a.Accepted {
		t.Fatalf("invalid repo = %+v %v", a, err)
	}
	if !strings.Contains(a.Detail, "invalid GitHub repo") {
		t.Fatalf("detail = %q", a.Detail)
	}
}

func TestPostFlowProbeFoundIsNoOp(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{ghProbeHit: true} // the crash-window replay case
	a, err := runFlow(t, cfg, api, post)
	if err != nil || !a.Accepted {
		t.Fatalf("probe-found = %+v %v", a, err)
	}
	if len(post.ghCheckRuns) != 0 {
		t.Fatalf("existing check run re-created: %d", len(post.ghCheckRuns))
	}
}

func TestPostFlowReplaySettledTargetSkips(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}
	store := &memStateStore{}
	f := newTestPlugin(cfg, api, post, store)
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil {
		t.Fatal(err)
	}
	if len(post.ghCheckRuns) != 1 {
		t.Fatalf("first delivery posts once: %d", len(post.ghCheckRuns))
	}
	// A redelivery of the SAME event id: dedupe ring.
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil {
		t.Fatal(err)
	}
	// A NEW event id for the same run (e.g. a duplicate outbox write):
	// per-target evidence skips the post, no probe, no create.
	ev2 := finishedEvent(verdictFailed)
	ev2.ID = "ev-2"
	if r, err := f.processEvent(context.Background(), ev2); err != nil || !r.(ack).Accepted {
		t.Fatalf("replay = %v %v", r, err)
	}
	if len(post.ghCheckRuns) != 1 || post.probes != 1 {
		t.Fatalf("replay re-posted or re-probed: posts=%d probes=%d", len(post.ghCheckRuns), post.probes)
	}
}

// TestPostFlowGitLabRerunOnSameCommitPostsOwnStatus pins THE defect
// fix: the GitLab status name is composed with the run id, so a CI
// re-run (a NEW run id on the SAME commit) probes its OWN name,
// finds nothing, and posts — the earlier run's status must never
// satisfy the probe for a later run, or a failed re-run would leave
// the commit green.
func TestPostFlowGitLabRerunOnSameCommitPostsOwnStatus(t *testing.T) {
	cfg := testConfig()
	cfg.GitHubToken = "" // isolate GitLab
	cfg.Projects["demo"] = &projectOverrides{GitLabProj: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}
	store := &memStateStore{}
	f := newTestPlugin(cfg, api, post, store)

	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil {
		t.Fatal(err)
	}
	// The canonical re-run: same commit, same repo, NEW run id + event id.
	ev2 := finishedEvent(verdictFailed)
	ev2.ID, ev2.TestRun = "ev-2", "run-2"
	if r, err := f.processEvent(context.Background(), ev2); err != nil || !r.(ack).Accepted {
		t.Fatalf("re-run delivery = %v %v", r, err)
	}
	if len(post.glStatuses) != 2 {
		t.Fatalf("the re-run must post its own status: %d statuses", len(post.glStatuses))
	}
	want := []string{"testorama/run-1", "testorama/run-2"}
	for i, st := range post.glStatuses {
		if st.Name != want[i] {
			t.Errorf("status %d name = %q, want %q", i, st.Name, want[i])
		}
		if st.State != "failed" {
			t.Errorf("status %d state = %q, want failed", i, st.State)
		}
	}
	// The probe used the composed names too — crash-recovery exactness.
	if strings.Join(post.glProbedName, ",") != strings.Join(want, ",") {
		t.Fatalf("probed names = %v, want %v", post.glProbedName, want)
	}
}

// TestPostFlowGitLabTwoProjectsOneRepoBothPost pins the cross-project
// form of the same law: two Testorama projects posting to the SAME
// GitLab repo both get their verdict on the commit — run ids differ,
// so the composed names never collide and neither settles on the
// other's entry.
func TestPostFlowGitLabTwoProjectsOneRepoBothPost(t *testing.T) {
	cfg := testConfig()
	cfg.GitHubToken = ""
	cfg.Projects["demo"] = &projectOverrides{GitLabProj: strPtr("acme/shared")}
	cfg.Projects["demo2"] = &projectOverrides{GitLabProj: strPtr("acme/shared")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}
	store := &memStateStore{}
	f := newTestPlugin(cfg, api, post, store)

	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil {
		t.Fatal(err) // project demo, run-1
	}
	ev2 := finishedEvent(verdictFailed)
	ev2.ID, ev2.Project, ev2.TestRun = "ev-2", "demo2", "run-9"
	if r, err := f.processEvent(context.Background(), ev2); err != nil || !r.(ack).Accepted {
		t.Fatalf("second project's delivery = %v %v", r, err)
	}
	if len(post.glStatuses) != 2 {
		t.Fatalf("both projects must post: %d statuses", len(post.glStatuses))
	}
	if post.glStatuses[0].Name != "testorama/run-1" || post.glStatuses[1].Name != "testorama/run-9" {
		t.Fatalf("names = %q, %q — each run must own its name",
			post.glStatuses[0].Name, post.glStatuses[1].Name)
	}
}

// TestPostFlowGitLabCrashRecoveryProbeMatchesComposedName pins the
// crash window the probe exists for: state lost after a post (a
// fresh store — the evidence file never landed), the redelivery
// probes the composed name, finds the earlier post and settles
// WITHOUT double-posting.
func TestPostFlowGitLabCrashRecoveryProbeMatchesComposedName(t *testing.T) {
	cfg := testConfig()
	cfg.GitHubToken = ""
	cfg.Projects["demo"] = &projectOverrides{GitLabProj: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}
	f := newTestPlugin(cfg, api, post, &memStateStore{})
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err != nil {
		t.Fatal(err)
	}
	// The crash: post landed on the CI API, the state save did not.
	f2 := newTestPlugin(cfg, api, post, &memStateStore{}) // same poster = same CI API
	ev := finishedEvent(verdictFailed)
	ev.ID = "ev-redeliver-after-crash"
	if r, err := f2.processEvent(context.Background(), ev); err != nil || !r.(ack).Accepted {
		t.Fatalf("crash-window redelivery = %v %v", r, err)
	}
	if len(post.glStatuses) != 1 {
		t.Fatalf("crash-window redelivery double-posted: %d statuses", len(post.glStatuses))
	}
	if len(post.glProbedName) != 2 || post.glProbedName[1] != "testorama/run-1" {
		t.Fatalf("redelivery must probe the composed name: %v", post.glProbedName)
	}
}

func TestPostFlowTerminalRefusalIsRefusedAtOnce(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{ghCreateErr: &apiError{Status: 401, Code: "github", Message: "Bad credentials"}}
	a, err := runFlow(t, cfg, api, post)
	if err != nil {
		t.Fatalf("terminal refusal must not hold: %v", err)
	}
	if a.Accepted || !strings.Contains(a.Detail, "Bad credentials") {
		t.Fatalf("refusal = %+v", a)
	}
}

// TestPostFlowTransportHoldsThenHonestGiveUp pins the adversarial
// law: a 500-ing CI surface holds the router cursor (protocol error,
// one attempt per redelivery); after max_transport_attempts the
// plugin gives up honestly — a terminal refusal naming the last
// error, recorded so further replays are no-ops.
func TestPostFlowTransportHoldsThenHonestGiveUp(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	cfg.MaxTransportAttempts = 2
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{ghCreateErr: &apiError{Status: 500, Code: "github", Message: "boom"}}
	store := &memStateStore{}
	f := newTestPlugin(cfg, api, post, store)

	// Attempt 1: transport hold (cursor holds, no run mutation — the
	// plugin structurally has no write path, and the delivery errors).
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err == nil {
		t.Fatal("500 must surface as a transport hold")
	}
	// Attempt 2: still holding.
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictFailed)); err == nil {
		t.Fatal("second 500 must hold again")
	}
	// Attempt 3: the budget is spent — honest give-up, refused (audited),
	// never a hang and never a run mutation.
	r, err := f.processEvent(context.Background(), finishedEvent(verdictFailed))
	if err != nil {
		t.Fatalf("give-up must settle, not hold: %v", err)
	}
	a := r.(ack)
	if a.Accepted || !strings.Contains(a.Detail, "gave up after 2 transport attempts") ||
		!strings.Contains(a.Detail, "boom") {
		t.Fatalf("give-up = %+v", a)
	}
	// Further replays stay no-ops: the same-id redelivery answers
	// as the duplicate it is (the refusal was already audited), and a
	// NEW event id for the run hits the recorded give-up settle —
	// accepted with nothing re-attempted, no post ever.
	r, err = f.processEvent(context.Background(), finishedEvent(verdictFailed))
	if err != nil || !r.(ack).Accepted || !strings.Contains(r.(ack).Detail, "duplicate") {
		t.Fatalf("same-id replay after give-up = %v %v", r, err)
	}
	ev2 := finishedEvent(verdictFailed)
	ev2.ID = "ev-after-giveup"
	r, err = f.processEvent(context.Background(), ev2)
	if err != nil || !r.(ack).Accepted {
		t.Fatalf("new-id replay after give-up must accept without re-attempting: %v %v", r, err)
	}
	if len(post.ghCheckRuns) != 0 {
		t.Fatalf("a 500-ing API must never yield a created check run: %d", len(post.ghCheckRuns))
	}
}

func TestPostFlowPerProjectDisabledAndUnstablePolicy(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	cfg.Projects["demo"] = &projectOverrides{Enabled: boolPtr(false)}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{}
	a, err := runFlow(t, cfg, api, post)
	if err != nil || !a.Accepted || !strings.Contains(a.Detail, "disabled for project") {
		t.Fatalf("per-project kill switch = %+v %v", a, err)
	}
	if len(post.ghCheckRuns) != 0 {
		t.Fatal("disabled project must not post")
	}

	// The per-project unstable policy rides the mapping.
	cfg2 := testConfig()
	cfg2.GitLabToken = ""
	cfg2.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo"), Unstable: strPtr(unstableFailure)}
	api2 := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post2 := &fakePoster{}
	f := newTestPlugin(cfg2, api2, post2, nil)
	if _, err := f.processEvent(context.Background(), finishedEvent(verdictUnstable)); err != nil {
		t.Fatal(err)
	}
	if len(post2.ghCheckRuns) != 1 || post2.ghCheckRuns[0].Conclusion != "failure" {
		t.Fatalf("unstable=failure policy must block: %+v", post2.ghCheckRuns)
	}
}

func TestPostFlowMixedTargetsOneRefusesOnePosts(t *testing.T) {
	cfg := testConfig()
	cfg.Projects["demo"] = &projectOverrides{GitHubRepo: strPtr("acme/demo"), GitLabProj: strPtr("acme/demo")}
	api := &fakeAPI{detail: &runDetail{Properties: map[string]string{"git_sha": validSHA()}}}
	post := &fakePoster{ghCreateErr: &apiError{Status: 404, Code: "github", Message: "Not Found"}}
	store := &memStateStore{}
	f := newTestPlugin(cfg, api, post, store)
	r, err := f.processEvent(context.Background(), finishedEvent(verdictFailed))
	if err != nil {
		t.Fatalf("terminal refusal must not hold the cursor: %v", err)
	}
	a := r.(ack)
	if a.Accepted || !strings.Contains(a.Detail, "github: Not Found") {
		t.Fatalf("mixed ack = %+v", a)
	}
	if len(post.glStatuses) != 1 {
		t.Fatal("the healthy target must still have posted")
	}
	// A replay (new event id, same run): github is settled (refused) —
	// only gitlab could re-run, and it is settled too: accepted, no
	// probe, no post (the refusal was already audited on the original
	// delivery).
	ev2 := finishedEvent(verdictFailed)
	ev2.ID = "ev-replay-mixed"
	r2, err2 := f.processEvent(context.Background(), ev2)
	a2, _ := r2.(ack)
	if err2 != nil || !a2.Accepted {
		t.Fatalf("replay after mixed settle = %+v %v", a2, err2)
	}
	if len(post.glStatuses) != 1 || len(post.ghCheckRuns) != 0 {
		t.Fatalf("replay re-posted: gh=%d gl=%d", len(post.ghCheckRuns), len(post.glStatuses))
	}
}

func TestPostFlowRunDetailTerminalAndTransport(t *testing.T) {
	cfg := testConfig()
	cfg.GitLabToken = ""
	// 404 from Testorama (deleted run): terminal refusal.
	api := &fakeAPI{err: &apiError{Status: 404, Message: "nope"}}
	if a, err := runFlow(t, cfg, api, &fakePoster{}); err != nil || a.Accepted {
		t.Fatalf("404 detail read = %+v %v", a, err)
	}
	// 503 from Testorama: transport hold.
	api = &fakeAPI{err: &apiError{Status: 503, Message: "down"}}
	if _, err := runFlow(t, cfg, api, &fakePoster{}); err == nil {
		t.Fatal("503 detail read must hold")
	}
}

// --- deep link ------------------------------------------------------------------------

func TestDeepLink(t *testing.T) {
	l := deepLink("http://t.test", "demo", "run-1")
	if l != "http://t.test/projects/demo/testruns/run-1" {
		t.Fatalf("deepLink = %q", l)
	}
}

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
