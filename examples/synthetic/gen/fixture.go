// fixture.go — the emitter core, built around SERIES CONTINUITY: a
// series (-series name, -run index) fixes a stable test universe —
// identities, hierarchy, a persistent CORE failing set with stable
// fingerprints (same defect recurring run over run), a stable FLAKY
// population whose luck varies per run, and a small CHURN of new
// failures and healings. Percent flags are AROUND-targets, not pins.
//
// Without -series the same machinery produces a standalone run: the
// universe is drawn from -seed alone and resolved once.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"hash/fnv"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// gamma is the fixed second word of every PCG stream in this package
// (any odd constant works; sharing it keeps seed arithmetic simple).
const gamma uint64 = 0x9E3779B97F4A7C15

// Attachment size bands (bytes). The heavy classes are budget-governed;
// logs and metrics are tiny and always emitted.
const (
	imageMin, imageMax = 100 << 10, 5 << 20 // 100KB .. 5MB
	videoMin, videoMax = 10 << 20, 80 << 20 // 10MB .. 80MB
	logMin, logMax     = 2 << 10, 10 << 10  // 2KB .. 10KB
	defaultBudget      = 1 << 30            // ~1GB: 4000 results land near it
)

// Log-uniform draw means (expected value of the distribution) for the
// budget tuner's estimate.
const (
	estImage = 1_306_146  // mean of log-uniform [100KB, 5MB], bytes
	estVideo = 35_298_241 // mean of log-uniform [10MB, 80MB], bytes
	estLog   = 6 << 10
)

// Population shares within a series: the CORE is the always-failing set
// (sized to most of the fail band — the recurring defects), the FLAKY
// population retries until pass with per-run luck, churn flips a small
// number of the remaining tests per run (new defects, healed ones).
const (
	coreShare   = 0.80 // of the fail band
	flakyShare  = 0.03 // of all results
	flakyHealed = 0.20 // per run: flaky passes attempt 1 outright
	flakyDoors  = 0.60 // per run: flaky retries until pass
	// remainder: flaky fails the run (exhausts or fails once)
)

// summary is the generator's self-report (printed unless -quiet).
type summary struct {
	wall                                     time.Duration
	passed, failed, broken, skipped          int // counts over ALL result files
	attempts                                 int // retry attempt files beyond each chain's first
	chains, chainsPassed, chainsExhausted    int
	logs, metrics, images, imageDups, videos int
	attFiles, attDistinct                    int
	bytes                                    int64
	healed                                   int // series runs: previously-failing cases now passing
}

func (s *summary) dupActual() float64 {
	if s.attFiles == 0 {
		return 0
	}
	return float64(s.attFiles-s.attDistinct) / float64(s.attFiles)
}

// --- wire shapes (field order = document order in the emitted JSON) ---

type jsonAttachment struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

type jsonLabel struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type jsonParam struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Excluded bool   `json:"excluded,omitempty"`
}

type jsonLink struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Type string `json:"type,omitempty"`
}

type jsonStatusDetails struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
	// Realism-only allure2 flags (the ingest drops them for allure2 —
	// rendered, never asserted).
	Flaky *bool `json:"flaky,omitempty"`
	Known *bool `json:"known,omitempty"`
	Muted *bool `json:"muted,omitempty"`
}

type jsonStep struct {
	Name          string             `json:"name"`
	Status        string             `json:"status"`
	Stage         string             `json:"stage"`
	StartMs       int64              `json:"start"`
	StopMs        int64              `json:"stop"`
	StatusDetails *jsonStatusDetails `json:"statusDetails,omitempty"`
	Attachments   []jsonAttachment   `json:"attachments,omitempty"`
	Steps         []jsonStep         `json:"steps,omitempty"`
}

// jsonStagedSteps is the folded carrier: setup/teardown as first-class
// stages alongside the test steps (the shape the ingest walk and the
// testorama report style render natively).
type jsonStagedSteps struct {
	BeforeStages []jsonStep `json:"beforeStages"`
	TestStage    []jsonStep `json:"testStage"`
	AfterStages  []jsonStep `json:"afterStages"`
}

type jsonResult struct {
	UUID            string            `json:"uuid"`
	HistoryID       string            `json:"historyId"`
	TestCaseID      string            `json:"testCaseId"`
	Name            string            `json:"name"`
	FullName        string            `json:"fullName"`
	Retry           bool              `json:"retry,omitempty"`
	Status          string            `json:"status"`
	Stage           string            `json:"stage"`
	StatusDetails   jsonStatusDetails `json:"statusDetails"`
	Description     string            `json:"description,omitempty"`
	DescriptionHTML string            `json:"descriptionHtml,omitempty"`
	StartMs         int64             `json:"start"`
	StopMs          int64             `json:"stop"`
	Parameters      []jsonParam       `json:"parameters,omitempty"`
	Labels          []jsonLabel       `json:"labels"`
	Links           []jsonLink        `json:"links,omitempty"`
	Steps           *jsonStagedSteps  `json:"steps"`
	Attachments     []jsonAttachment  `json:"attachments,omitempty"`
}

// --- vocabulary pools ---

var (
	suiteNames = []string{
		"Checkout", "Authentication", "Search", "Payments", "Profile",
		"Inventory", "Notifications", "Billing", "Shipping", "Access control",
		"Data export", "Integrations", "Reporting", "Sessions", "Onboarding",
		"Preferences", "Audit", "Webhooks", "API gateway", "Rate limiting",
		"File storage", "Email delivery", "Mobile sync", "Localization",
	}
	parentSuites  = []string{"Commerce", "Identity", "Content", "Platform", "Growth", "Foundations"}
	subSuiteNames = []string{"regression pack", "smoke pack", "extended pack", "canary pack"}

	pkgSegments = []string{"api", "ui", "sync", "jobs", "legacy", "edge"}
	// churn tag words: a NEW defect differs in WORDS from the core
	// defects — numeric-only differences merge via NormalizeLine.
	churnTagWords = []string{
		"settlement-batch", "regional-gateway", "retry-queue", "cold-cache",
		"nightly-shard", "euro-corridor", "legacy-reader", "mobile-bridge",
		"webhook-fanout", "quota-meter", "audit-tail", "sso-handoff",
	}
	nameVerbs      = []string{"can pay for", "can cancel", "can retry", "can export", "can filter", "can reassign", "can archive", "can merge"}
	nameNouns      = []string{"an order", "a subscription", "the invoice", "a refund", "the shipment", "a coupon", "the receipt", "a saved search"}
	disambiguators = []string{"variant", "path", "flow", "mode"}
	nameActors     = []string{"guest", "registered user", "admin", "support agent", "billing owner"}
	owners         = []string{"anna", "bobrik", "chen", "dana", "elias", "fatima", "gita", "hiro"}
	severities     = []string{"blocker", "critical", "normal", "normal", "normal", "minor", "minor", "trivial"}
	hosts          = []string{"ci-node-01", "ci-node-02", "ci-node-03", "ci-node-04"}
	threads        = []string{"worker-1", "worker-2", "worker-3", "worker-4", "worker-5", "worker-6", "worker-7", "worker-8"}
	tags           = []string{"regression", "smoke", "nightly", "integration", "e2e", "slow"}
	browsers       = []string{"chromium-133", "firefox-135", "webkit-18.4"}
	viewports      = []string{"1280x720", "1920x1080", "390x844"}
	locales        = []string{"en-US", "de-DE", "ja-JP", "fr-FR"}
	stepActions    = []string{
		"open the target page", "seed the fixture rows", "fill the form",
		"submit and await the result", "poll until the queue drains",
		"validate the response payload", "compare against the golden file",
		"capture the trace artifact", "clean the shard state",
	}
	assertionMsgs = []string{
		"expected receipt status %q, got %q",
		"element %q not visible after %dms",
		"expected %d rows, got %d",
		"golden mismatch: %d pixels differ (threshold %d)",
		"expected total %s, got %s",
	}
	panicMsgs = []string{
		"runtime error: invalid memory address or nil pointer dereference",
		"index out of range [%d] with length %d",
		"interface conversion: interface {} is string, not int",
		"send on closed channel",
	}
	setupMsgs = []string{
		"boot %s harness: fixture shard-%d unavailable: dial tcp 127.0.0.1:%d: connect: connection refused",
		"download %s fixtures: context deadline exceeded (30s)",
		"lease %s shard: etcd server unavailable",
	}
	descriptions = []string{
		"Verifies the full user path against the seeded fixture store, including the confirmation step and the audit trail.",
		"Covers the regression reported in the last release: the state must survive a session refresh untouched.",
		"End-to-end scenario on the staging topology; expects the golden payload attached on failure.",
		"Repeated-flake guard — asserts idempotency when the same request is submitted twice.",
	}
)

// caseIdentity is a test's stable identity: everything that must NOT
// change between runs of one series. The failure identity (kind,
// message, trace seed) rides here so the same failing test carries the
// same fingerprint every run — the recurring-defect behavior.
type caseIdentity struct {
	index     int
	hier      hierarchy
	name      string
	fullName  string
	testName  string
	historyID string
	caseID    string
	params    []jsonParam
	owner     string
	severity  string
	failKind  traceKind
	failMsg   string
	traceSeed uint64
	fail      bool // series resolution: this run fails
	flaky     bool // series resolution: flaky population
	skip      bool // series resolution: structurally skipped
	churnOn   bool // series resolution: an OPEN churn defect this run
}

// hierarchy is one case's grouping labels: parentSuite > suite >
// subSuite for the tree, epic > feature > story for behaviors, and a
// dotted PACKAGE path carrying the deep levels — depth 3..6 = suite
// path + package segments + case (subStory is not an Allure label and
// is deliberately absent).
type hierarchy struct {
	parentSuite, suite, subSuite, story string
	pkg                                 string // dotted, 1..3 segments
	depth                               int    // suite-path labels + package segments
	suiteIdx                            int
}

// runModel is one generated run: the identities plus this run's draws.
type runModel struct {
	cfg        *config
	identities []*caseIdentity
	serial     string // per-run constant label
	platform   string // per-run constant label
	serialPool []string
	runStart   int64
	churn      *churnModel  // onset+duration churn intervals (series)
	prevFailed map[int]bool // previous run's failing cases (heal report)
}

// newRng mints a PCG stream from two words.
func newRng(a, b uint64) *rand.Rand {
	return rand.New(rand.NewPCG(a, b)) //nolint:gosec // deterministic seeded PRNG by design — reproducibility is the contract
}

// mix64 hashes a string into one PCG word.
func mix64(s string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(s))
	return h.Sum64()
}

// generate is the run: context files, then cases streamed one attempt
// file at a time.
func generate(cfg *config, dir string) (*summary, error) {
	model, err := buildRunModel(cfg)
	if err != nil {
		return nil, err
	}
	idRng := newRng(mix64("patterns|"+strconv.FormatInt(cfg.seed, 10)+"|"+cfg.series), gamma)
	pool := newPatternPool(idRng)
	sum := &summary{}
	w := newFixtureWriter(dir, cfg.budget)
	runRng := newRng(mix64(fmt.Sprintf("run|%s|%d|%d", cfg.series, cfg.seed, cfg.run)), gamma)

	if err := writeContextFiles(w, cfg, model); err != nil {
		return nil, err
	}

	imageEvery, videoEvery := tuneFrequencies(cfg.results, cfg.budget, cfg.imageEvery, cfg.videoEvery)
	heavyIdx := int64(0)
	caseClock := model.runStart
	for i := range model.identities {
		caseClock += 137 + int64(runRng.IntN(900))
		if err := emitCase(cfg, w, runRng, pool, model, i, caseClock, imageEvery, videoEvery, &heavyIdx, sum); err != nil {
			return nil, err
		}
	}
	// The writer owns the byte/dedup accounting; fold it into the
	// summary the caller prints.
	sum.attFiles = w.attFiles
	sum.attDistinct = w.attDistinct
	sum.bytes = w.bytes
	return sum, nil
}

// buildRunModel draws the stable universe and resolves this run.
func buildRunModel(cfg *config) (*runModel, error) {
	seriesMix := mix64(fmt.Sprintf("series|%s|%d", cfg.series, cfg.seed))
	idRng := newRng(seriesMix, gamma)

	m := &runModel{cfg: cfg, prevFailed: map[int]bool{}}
	pools := newCasePools(idRng, cfg)
	m.serialPool = pools.serialPool

	// Identities: stable names, hierarchy, params, owner/severity and
	// the failure identity (kind + message + trace seed). Names are
	// UNIQUE per series (an assertion guards it): the verb/noun pools
	// collide at scale, so a disambiguating suffix is appended on
	// collision — the case count must equal -results exactly.
	m.identities = make([]*caseIdentity, cfg.results)
	seen := make(map[string]bool, cfg.results)
	for i := range m.identities {
		hier := drawHierarchy(idRng, pools)
		base := fmt.Sprintf("%s %s %s",
			nameActors[idRng.IntN(len(nameActors))], nameVerbs[idRng.IntN(len(nameVerbs))], nameNouns[idRng.IntN(len(nameNouns))])
		name := base
		for variant := 1; ; variant++ {
			if variant > 1 {
				name = fmt.Sprintf("%s (%s %d)", base, disambiguators[i%len(disambiguators)], variant)
			}
			testName := "Test" + camel(name)
			fullName := fmt.Sprintf("github.com/burgdev/testorama/internal/%s.%s", snake(hier.suite), testName)
			if seen[fullName] {
				continue
			}
			seen[fullName] = true
			c := &caseIdentity{
				index: i, hier: hier, name: name, testName: testName, fullName: fullName,
				historyID: hashID("hist|" + fullName),
				caseID:    hashID("tc|" + fullName),
				owner:     owners[idRng.IntN(len(owners))],
				severity:  severities[idRng.IntN(len(severities))],
				traceSeed: idRng.Uint64(),
			}
			if idRng.Float64() < 0.40 {
				c.params = []jsonParam{
					{Name: "browser", Value: browsers[idRng.IntN(len(browsers))]},
					{Name: "viewport", Value: viewports[idRng.IntN(len(viewports))], Excluded: idRng.IntN(4) == 0},
				}
				if idRng.IntN(2) == 0 {
					c.params = append(c.params, jsonParam{Name: "locale", Value: locales[idRng.IntN(len(locales))]})
				}
				c.historyID = hashID("hist|" + fullName + "|" + paramKey(c.params))
			}
			c.failKind, c.failMsg = drawFailureIdentity(newRng(c.traceSeed, gamma), hier.suite)
			m.identities[i] = c
			break
		}
	}
	if len(seen) != cfg.results {
		return nil, fmt.Errorf("internal: %d unique case identities for -results=%d (the uniqueness assertion)", len(seen), cfg.results)
	}

	// Series sets: core failing, flaky, skipped — all stable per series.
	coreN := int(float64(cfg.results) * cfg.failrate * coreShare)
	flakyN := int(float64(cfg.results) * flakyShare)
	skipN := int(float64(cfg.results) * cfg.skiprate)
	core, flaky, skip := drawSets(idRng, cfg.results, coreN, flakyN, skipN)

	// This run's resolution: runRng drives flaky luck; churn rides
	// ONSET+DURATION intervals — a defect that opens persists for a
	// geometric duration then heals, never a per-run flicker.
	runRng := newRng(mix64(fmt.Sprintf("resolve|%s|%d|%d", cfg.series, cfg.seed, cfg.run)), gamma)
	churnN := int(float64(cfg.results) * cfg.churn)
	m.churn = buildChurnModel(idRng, cfg, core, flaky, skip, churnN)

	for i, c := range m.identities {
		switch {
		case core[i]:
			c.fail = true
		case flaky[i]:
			c.flaky = true // luck resolved per-run in emitCase
		case skip[i]:
			c.skip = true
		case m.churn.activeAt(i, cfg.run):
			c.fail = true
			c.churnOn = true
		}
	}

	// Previous run's failing set (heal reporting for series runs).
	if cfg.series != "" && cfg.run > 1 {
		for i := range m.identities {
			if core[i] || m.churn.activeAt(i, cfg.run-1) {
				m.prevFailed[i] = true
			}
		}
	}

	// Per-run constants: one serial of the pool, one platform.
	m.serial = m.serialPool[runRng.IntN(len(m.serialPool))]
	m.platform = cfg.platforms[runRng.IntN(len(cfg.platforms))]

	// The run clock: a FIXED PAST anchor (2026-11-01T00:00:00Z), seed
	// jitter within the 30 days before it, series runs 6h apart (capped
	// so long series never drift into the future — retention/GC must
	// never see future runs).
	m.runStart = cfg.start
	if m.runStart == 0 {
		const pastAnchor int64 = 1_793_491_200_000 // 2026-11-01T00:00:00Z
		jitter := int64(mix64(fmt.Sprintf("clock|%s|%d", cfg.series, cfg.seed)) % (86_400_000 * 30))
		runOffset := int64(cfg.run-1) * 21_600_000
		if maxOff := int64(86_400_000 * 18); runOffset > maxOff {
			runOffset = maxOff
		}
		m.runStart = pastAnchor - 86_400_000*30 + jitter + runOffset
	}
	return m, nil
}

// drawSets draws disjoint index sets by shuffling an index deck.
func drawSets(rng *rand.Rand, n, coreN, flakyN, skipN int) (map[int]bool, map[int]bool, map[int]bool) {
	deck := make([]int, n)
	for i := range deck {
		deck[i] = i
	}
	rng.Shuffle(len(deck), func(a, b int) { deck[a], deck[b] = deck[b], deck[a] })
	core, flaky, skip := map[int]bool{}, map[int]bool{}, map[int]bool{}
	k := 0
	for i := 0; i < coreN && k < n; i, k = i+1, k+1 {
		core[deck[k]] = true
	}
	for i := 0; i < flakyN && k < n; i, k = i+1, k+1 {
		flaky[deck[k]] = true
	}
	for i := 0; i < skipN && k < n; i, k = i+1, k+1 {
		skip[deck[k]] = true
	}
	return core, flaky, skip
}

// churnModel is the churn universe: a pool of slots outside the
// stable sets, each a deterministic sequence of [onset, onset+duration)
// run intervals. A defect OPENS at onset, persists its geometric
// duration, heals, and the slot re-arms later — persisting-then-healing
// defects, never a per-run flicker. The interval sequence is a PURE
// FUNCTION of the case index (replayed whole on extension), so
// activeAt is stable regardless of call order.
type churnModel struct {
	slots     []churnSlot
	perRunCap int // calibration target (reporting only)
}

type churnSlot struct {
	caseIdx int
	onsets  [][2]int // [start, end) run-index intervals
}

// buildChurnModel draws the slot pool: roughly 4x the per-run churn
// count, so overlap smooths the active count around the target.
func buildChurnModel(rng *rand.Rand, cfg *config, core, flaky, skip map[int]bool, churnN int) *churnModel {
	m := &churnModel{perRunCap: churnN}
	if churnN <= 0 {
		return m
	}
	pool := make([]int, 0, cfg.results)
	for i := 0; i < cfg.results; i++ {
		if !core[i] && !flaky[i] && !skip[i] {
			pool = append(pool, i)
		}
	}
	rng.Shuffle(len(pool), func(a, b int) { pool[a], pool[b] = pool[b], pool[a] })
	n := churnN * 4
	if n > len(pool) {
		n = len(pool)
	}
	for i := 0; i < n; i++ {
		m.slots = append(m.slots, churnSlot{caseIdx: pool[i]})
	}
	return m
}

// activeAt reports whether the case is churn-failing at run R.
func (m *churnModel) activeAt(caseIdx, run int) bool {
	for si := range m.slots {
		s := &m.slots[si]
		if s.caseIdx != caseIdx {
			continue
		}
		if len(s.onsets) == 0 || s.onsets[len(s.onsets)-1][1] <= run {
			s.onsets = drawChurnIntervals(caseIdx, run)
		}
		for _, iv := range s.onsets {
			if run >= iv[0] && run < iv[1] {
				return true
			}
		}
		return false
	}
	return false
}

// drawChurnIntervals replays the slot's interval sequence until it
// covers run: onsets geometric (rate churnOnsetP), durations geometric
// with mean ~2.5 runs, re-armed after each heal.
func drawChurnIntervals(caseIdx, run int) [][2]int {
	rng := newRng(mix64(fmt.Sprintf("churnseq|%d", caseIdx)), gamma)
	var out [][2]int
	t := 1
	for {
		onset := t + geometric(rng, churnOnsetP)
		dur := 1 + geometric(rng, churnDurP)
		out = append(out, [2]int{onset, onset + dur})
		t = onset + dur
		if t > run+1 {
			break
		}
		if len(out) > 4096 {
			break // rail: no slot draws forever
		}
	}
	return out
}

// geometric draws k >= 0 with P(k) = (1-p)^k p (failures before a
// success; mean (1-p)/p).
func geometric(rng *rand.Rand, p float64) int {
	k := 0
	for rng.Float64() > p {
		k++
		if k > 10_000 {
			break
		}
	}
	return k
}

// churn calibration: pool 4x target, onset rate 12%/run, duration mean
// ~2.5 runs → steady-state active ≈ 4 x 0.12 x 2.5 ≈ 1.2x the target.
const (
	churnOnsetP = 0.12
	churnDurP   = 0.4 // mean 1.5 failures + 1 ⇒ duration ≈ 2.5 runs
)

// drawFailureIdentity mints the stable failure shape for one case: the
// kind and the filled message. Called with the case's trace-seed rng so
// the same case fails the same way in every run of a series.
func drawFailureIdentity(rng *rand.Rand, suite string) (traceKind, string) {
	v := rng.Float64()
	switch {
	case v < 0.55:
		// ONE draw pairs template and fill (fix-mobile-parity-2's rider:
		// the index and the fill were drawn INDEPENDENTLY, so most pairs
		// mismatched verbs and printed Go's %!d(string=PAID)-style errors
		// instead of a plausible assertion message)
		tmpl := rng.IntN(len(assertionMsgs))
		return traceAssertion, fmt.Sprintf(assertionMsgs[tmpl], drawFill(rng, tmpl)...)
	case v < 0.80:
		return tracePanic, fillPanicMsg(rng)
	default:
		return traceSetup, fillSetupMsg(rng, suite)
	}
}

// casePools holds the suite vocabulary drawn once per universe.
type casePools struct {
	stories    map[string][]string
	serialPool []string
}

func newCasePools(rng *rand.Rand, cfg *config) *casePools {
	p := &casePools{
		stories:    map[string][]string{},
		serialPool: make([]string, cfg.serials),
	}
	for _, suite := range suiteNames {
		stories := make([]string, 0, 5+rng.IntN(5))
		for i := 0; i < 5+rng.IntN(5); i++ {
			stories = append(stories,
				fmt.Sprintf("%s %s %s", nameActors[rng.IntN(len(nameActors))],
					nameVerbs[rng.IntN(len(nameVerbs))], nameNouns[rng.IntN(len(nameNouns))]))
		}
		p.stories[suite] = stories
	}
	base := 100000 + rng.IntN(800000)
	for i := range p.serialPool {
		p.serialPool[i] = fmt.Sprintf("SN-%06d", base+i*13)
	}
	return p
}

func drawHierarchy(rng *rand.Rand, p *casePools) hierarchy {
	h := hierarchy{}
	idx := rng.IntN(len(suiteNames))
	suite := suiteNames[idx]
	h.suiteIdx = idx
	h.suite = suite
	h.story = p.stories[suite][rng.IntN(len(p.stories[suite]))]
	// parentSuite 45%, subSuite 55%, package 1..3 dotted segments —
	// the tree path (parentSuite>suite>subSuite) plus the dotted
	// package places the case at depth 3..6.
	if rng.Float64() < 0.45 {
		h.parentSuite = parentSuites[idx%len(parentSuites)]
	}
	if rng.Float64() < 0.55 {
		h.subSuite = subSuiteNames[rng.IntN(len(subSuiteNames))]
	}
	segs := 1 + rng.IntN(3)
	for i := 0; i < segs; i++ {
		if i > 0 {
			h.pkg += "."
		}
		h.pkg += pkgSegments[rng.IntN(len(pkgSegments))]
	}
	h.depth = 1 + boolInt(h.parentSuite != "") + boolInt(h.subSuite != "") + segs
	return h
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// tuneFrequencies grows the heavy-attachment spacing until the plan's
// estimate fits the budget (0 = uncapped): at -results 10000 the same
// budget holds the bytes while the count grows — images thin out, the
// byte total stays ~constant.
func tuneFrequencies(results int, budget int64, imageEvery, videoEvery int) (int, int) {
	if budget <= 0 {
		return imageEvery, videoEvery
	}
	for estimateBytes(results, imageEvery, videoEvery) > budget {
		imgBytes := everyCount(results, imageEvery) * estImage
		vidBytes := everyCount(results, videoEvery) * estVideo
		switch {
		case vidBytes >= imgBytes && videoEvery > 0:
			// Past the one-straggler point the class is OFF (a single
			// 10-80MB video is never "thin").
			if videoEvery >= results {
				videoEvery = 0
			} else {
				videoEvery *= 2
			}
		case imageEvery > 0:
			if imageEvery >= results {
				imageEvery = 0 // one straggler image still misses the budget
			} else {
				imageEvery *= 2
			}
		default:
			return imageEvery, videoEvery // both classes off; only logs remain
		}
	}
	// Fine pass: doubling is coarse (a 2x step can leave the plan far
	// under budget); walk each every back down while the estimate still
	// fits, so large -results lands NEAR the cap, not just under it.
	for videoEvery > 0 && estimateBytes(results, imageEvery, videoEvery-1) <= budget {
		videoEvery--
	}
	for imageEvery > 0 && estimateBytes(results, imageEvery-1, videoEvery) <= budget {
		imageEvery--
	}
	return imageEvery, videoEvery
}

func everyCount(results, every int) int64 {
	if every <= 0 || results <= 0 {
		return 0
	}
	// Hit count of index%every==0 over [0, results): index 0 ALWAYS
	// hits — floor(results/every) misses it when every >= results (the
	// straggler attachment that blew the budget).
	return int64((results-1)/every) + 1
}

// estimateBytes approximates the run's attachment bytes (draw means;
// retry attempts add logs/metrics, covered by the log term's slack).
func estimateBytes(results, imageEvery, videoEvery int) int64 {
	return everyCount(results, imageEvery)*estImage +
		everyCount(results, videoEvery)*estVideo +
		int64(results)*(estLog+512)
}

// fixtureWriter streams files into the results dir, tracking bytes,
// attachment distinct-content hashes and the remaining budget.
type fixtureWriter struct {
	dir         string
	hashes      map[string]int
	budgetLeft  int64
	bytes       int64
	attFiles    int
	attDistinct int
}

func newFixtureWriter(dir string, budget int64) *fixtureWriter {
	if budget <= 0 {
		budget = int64(1) << 62 // effectively uncapped
	}
	return &fixtureWriter{dir: dir, hashes: map[string]int{}, budgetLeft: budget}
}

func (w *fixtureWriter) path(name string) string { return filepath.Join(w.dir, name) }

// writeAttachment streams one attachment and records the content hash
// in the dedup ledger. Non-heavy emits (logs, metrics — KB) buffer
// ONCE: their builders consume the rng, so a hash pass plus a file
// pass would emit two DIFFERENT byte streams (a lying dedup ledger).
// Heavy emits are pure functions of their arguments — hash pass + file
// pass are identical. written=false means the budget guard skipped the
// bytes (the caller's class counters count WRITTEN files, not plans).
func (w *fixtureWriter) writeAttachment(name string, emit func(io.Writer) error, heavy bool) (written bool, err error) {
	if !heavy {
		var buf bytes.Buffer
		if err := emit(&buf); err != nil {
			return false, err
		}
		b := buf.Bytes()
		w.recordHash(cryptoSha256(b))
		if err := os.WriteFile(w.path(name), b, 0o600); err != nil {
			return false, fmt.Errorf("write %s: %w", name, err)
		}
		w.bytes += int64(len(b))
		w.budgetLeft -= int64(len(b))
		return true, nil
	}
	c := newShaCounter(io.Discard)
	if err := emit(c); err != nil {
		return false, err
	}
	if c.n > w.budgetLeft {
		return false, nil // budget spent: no bytes, no file
	}
	f, err := os.Create(w.path(name))
	if err != nil {
		return false, fmt.Errorf("create %s: %w", name, err)
	}
	cw := &countWriter{f: f, h: sha256.New()}
	if err := emit(cw); err != nil {
		_ = f.Close()
		return false, err
	}
	if err := f.Close(); err != nil {
		return false, err
	}
	w.recordHash(cw.h.Sum(nil))
	w.bytes += cw.n
	w.budgetLeft -= cw.n
	return true, nil
}

// recordHash folds one attachment's content hash into the dedup ledger.
func (w *fixtureWriter) recordHash(hashBytes []byte) {
	sum := fmt.Sprintf("%x", hashBytes)
	w.hashes[sum]++
	w.attFiles++
	if w.hashes[sum] == 1 {
		w.attDistinct++
	}
}

// cryptoSha256 is a one-liner alias keeping the non-heavy path terse.
func cryptoSha256(b []byte) []byte {
	s := sha256.Sum256(b)
	return s[:]
}

// writeFile streams a non-attachment file (result JSON, context files).
func (w *fixtureWriter) writeFile(name string, emit func(io.Writer) error) error {
	f, err := os.Create(w.path(name))
	if err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	cw := &countWriter{f: f}
	if err := emit(cw); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	w.bytes += cw.n
	return nil
}

// countWriter forwards to the file while hashing and counting.
type countWriter struct {
	f io.Writer
	h hash.Hash
	n int64
}

func (c *countWriter) Write(p []byte) (int, error) {
	n, err := c.f.Write(p)
	if n > 0 && c.h != nil {
		_, _ = c.h.Write(p[:n])
	}
	c.n += int64(n)
	return n, err
}

// retryPlan: attempts = total attempt files (1 = no retry chain).
// willPass → the chain retries UNTIL THE TEST PASSES at passAt; else it
// exhausts attempts and the final attempt stays failed.
type retryPlan struct {
	attempts int
	willPass bool
	passAt   int
}

// resolveAttempts decides this case's outcome + chain for THIS run.
func resolveAttempts(rng *rand.Rand, c *caseIdentity, maxK int) (status string, chain retryPlan) {
	chain.attempts = 1
	switch {
	case c.skip:
		return "skipped", chain
	case c.flaky:
		// Per-run luck: mostly retries until pass, sometimes passes
		// outright, sometimes fails the whole run. -retries K grants up
		// to K RETRIES: a chain carries at most K+1 attempts.
		v := rng.Float64()
		switch {
		case v < flakyHealed:
			return "passed", chain // attempt 1 green this run
		case v < flakyHealed+flakyDoors && maxK >= 1:
			chain.attempts = 2 + rng.IntN(maxK) // 2..K+1, pass on the last
			chain.willPass = true
			chain.passAt = chain.attempts
			return failingStatus(c), chain // final attempt passes
		default:
			if maxK >= 1 && rng.IntN(2) == 0 {
				chain.attempts = maxK + 1 // exhausted chain, still failing
			}
			return failingStatus(c), chain
		}
	case c.fail:
		return failingStatus(c), chain
	default:
		return "passed", chain
	}
}

// emitCase streams one logical case: its attachments, then one result
// JSON per attempt in the chain.
func emitCase(cfg *config, w *fixtureWriter, rng *rand.Rand, pool *patternPool,
	m *runModel, i int, caseStart int64, imageEvery, videoEvery int, heavyIdx *int64, sum *summary) error {

	c := m.identities[i]
	status, chain := resolveAttempts(rng, c, cfg.retries)
	if m.prevFailed[i] && status == "passed" {
		sum.healed++
	}

	// Trace: the STABLE identity trace (case-seeded replay) with rare
	// per-run jitter (fingerprint holds, bytes drift). THE JITTER RULE:
	// numeric anywhere (numbers normalize away); structural only between
	// the top-3/bottom-3 surviving frames.
	var jit *traceJitter
	if status == "failed" || status == "broken" {
		if rng.Float64() < 0.15 {
			jit = &traceJitter{frame: rng.IntN(8), delta: 1 + rng.IntN(2)}
			if rng.IntN(2) == 0 {
				jit.delta = -jit.delta
			}
			if rng.IntN(3) == 0 {
				jit.kind = jitterStructural
			}
		}
	}

	suitePkg := snake(c.hier.suite)
	duration := logUniform(rng, 120, 38_000)
	labels := buildLabels(m, c, rng)

	// Per-case heavy attachment plan (budget-guarded at write time).
	wantImage := imageEvery > 0 && c.index%imageEvery == 0
	wantVideo := videoEvery > 0 && c.index%videoEvery == 0

	start := caseStart
	for attempt := 1; attempt <= chain.attempts; attempt++ {
		final := attempt == chain.attempts
		attemptStatus := status
		if !final {
			attemptStatus = failingStatus(c)
		} else if chain.willPass {
			attemptStatus = "passed"
		}
		attStart := start
		atts, err := writeAttemptAttachments(cfg, w, rng, pool, m, c, attemptStatus,
			wantImage && attempt == 1, wantVideo && attempt == 1, heavyIdx, sum)
		if err != nil {
			return err
		}
		res := buildResult(rng, m, c, labels, attemptStatus, attStart, duration, atts, attempt, jit, suitePkg)
		name := res.UUID + "-result.json"
		if err := w.writeFile(name, func(out io.Writer) error {
			enc := json.NewEncoder(out)
			return enc.Encode(res)
		}); err != nil {
			return err
		}
		countStatus(sum, attemptStatus)
		if attempt > 1 {
			sum.attempts++
		}
		// Next attempt: fresh execution later in the run (clone-skip
		// law: identical historyId+start+stop never duplicates).
		start += duration + 4000 + int64(rng.IntN(8000))
		duration = logUniform(rng, 120, 38_000)
	}
	if chain.attempts > 1 {
		sum.chains++
		if chain.willPass {
			sum.chainsPassed++
		} else {
			sum.chainsExhausted++
		}
	}
	return nil
}

// failingStatus maps the case's failure kind to its wire status
// (assertion → failed; panic/setup → broken).
func failingStatus(c *caseIdentity) string {
	if c.failKind == traceAssertion {
		return "failed"
	}
	return "broken"
}

func countStatus(sum *summary, status string) {
	switch status {
	case "passed":
		sum.passed++
	case "failed":
		sum.failed++
	case "broken":
		sum.broken++
	case "skipped":
		sum.skipped++
	}
}

// buildLabels: identity labels (hierarchy, epic/feature, owner,
// severity) + per-run constants (serial, platform) + per-run scheduler
// labels (host, thread) + tags.
func buildLabels(m *runModel, c *caseIdentity, rng *rand.Rand) []jsonLabel {
	h := c.hier
	out := make([]jsonLabel, 0, 14)
	add := func(k, v string) { out = append(out, jsonLabel{Name: k, Value: v}) }
	if h.parentSuite != "" {
		add("parentSuite", h.parentSuite)
	}
	add("suite", h.suite)
	if h.subSuite != "" {
		add("subSuite", h.subSuite)
	}
	add("story", h.story)
	add("package", "internal."+snake(h.suite)+"."+h.pkg)
	if h.parentSuite != "" {
		add("epic", h.parentSuite)
	}
	add("feature", h.suite)
	add("severity", c.severity)
	add("owner", c.owner)
	add("serial", m.serial)
	add("platform", m.platform)
	add("host", hosts[rng.IntN(len(hosts))])
	add("thread", threads[rng.IntN(len(threads))])
	if n := rng.IntN(4); n > 0 {
		seen := map[string]bool{}
		for i := 0; i < n; i++ {
			t := tags[rng.IntN(len(tags))]
			if !seen[t] {
				seen[t] = true
				add("tag", t)
			}
		}
	}
	add("language", "go")
	add("framework", "synthetic")
	return out
}

// writeAttemptAttachments streams this attempt's attachment files and
// returns the refs. The log rides every attempt (fresh bytes each —
// re-executions produce new logs), metrics every attempt; heavy media
// on the first attempt only.
func writeAttemptAttachments(cfg *config, w *fixtureWriter, rng *rand.Rand, pool *patternPool,
	m *runModel, c *caseIdentity, status string, wantImage, wantVideo bool, heavyIdx *int64, sum *summary) ([]jsonAttachment, error) {

	var atts []jsonAttachment
	// Log: KB text, step-scoped at emit time (the ref rides a step).
	logTok := attToken(rng)
	logName := logTok + "-attachment.log"
	logCtx := &logContext{
		title: c.fullName, host: hosts[rng.IntN(len(hosts))], thread: threads[rng.IntN(len(threads))],
		suite: c.hier.suite, startMs: m.runStart, lines: 30 + rng.IntN(70), maxBytes: logUniform(rng, logMin, logMax),
		warnings: status != "passed", errors: status == "failed" || status == "broken",
		line: func(i int) string {
			return logVerbPhrases[i%len(logVerbPhrases)] + " [" + failureKindsWord(rng, i) + "]"
		},
	}
	if written, err := w.writeAttachment(logName, func(out io.Writer) error { return writeLog(out, rng, logCtx) }, false); err != nil {
		return nil, err
	} else if written {
		sum.logs++
		atts = append(atts, jsonAttachment{Name: "stdout", Source: logName, Type: "text/plain"})
	}

	// Metrics: the long-CSV carrier (metric,value,unit).
	mTok := attToken(rng)
	mName := mTok + "-attachment.csv"
	if written, err := w.writeAttachment(mName, func(out io.Writer) error { return writeMetrics(out, rng, c.name) }, false); err != nil {
		return nil, err
	} else if written {
		sum.metrics++
		atts = append(atts, jsonAttachment{Name: "metrics", Source: mName, Type: "text/csv"})
	}

	if wantImage {
		tok := attToken(rng)
		iname := tok + "-attachment.png"
		dup := rng.Float64() < cfg.dupfrac
		base, rot := int(*heavyIdx%poolBases), rotFor(*heavyIdx)
		var size int64
		if dup {
			// A base image: FIXED bytes (same buffer, rotation AND size
			// every time) so dup files are byte-identical under distinct
			// names — the dedup finding the storage plane must catch.
			// "One of a FEW base images": a 3-image base pool, so dup
			// refs concentrate and twins actually occur.
			pb := int(rng.Uint64() % dupBaseImages)
			base, rot = pb, int((uint64(pb)*9973+11)&poolMask)
			size = poolImageSize(pb)
		} else {
			size = logUniform(rng, imageMin, imageMax)
			*heavyIdx++
		}
		if written, err := w.writeAttachment(iname, func(out io.Writer) error {
			return writePattern(out, pool, base, rot, pngMagic, size)
		}, true); err != nil {
			return nil, err
		} else if written {
			sum.images++
			if dup {
				sum.imageDups++
			}
			atts = append(atts, jsonAttachment{Name: "screenshot", Source: iname, Type: "image/png"})
		}
	}
	if wantVideo {
		tok := attToken(rng)
		vname := tok + "-attachment.mp4"
		base, rot := int(*heavyIdx%poolBases), rotFor(*heavyIdx)
		*heavyIdx++
		size := logUniform(rng, videoMin, videoMax)
		if written, err := w.writeAttachment(vname, func(out io.Writer) error {
			return writePattern(out, pool, base, rot, mp4Magic, size)
		}, true); err != nil {
			return nil, err
		} else if written {
			sum.videos++
			atts = append(atts, jsonAttachment{Name: "video", Source: vname, Type: "video/mp4"})
		}
	}
	return atts, nil
}

// dupBaseImages is the size of the DUPLICATE base pool: dupfrac of
// the images reuse one of these few, so identical bytes recur under
// distinct names.
const dupBaseImages = 3

// poolImageSize is the stable size of base image pb (1..3MB band,
// deterministic — dup files must be byte-identical, size included).
func poolImageSize(pb int) int64 {
	return imageMin + int64(pb)*748_913 + 331_547
}

func failureKindsWord(rng *rand.Rand, i int) string {
	if i%7 == 3 {
		return failureKindsPool[rng.IntN(len(failureKindsPool))]
	}
	return "ok"
}

// buildResult assembles one attempt's result JSON.
func buildResult(rng *rand.Rand, m *runModel, c *caseIdentity, labels []jsonLabel,
	status string, start, duration int64, atts []jsonAttachment, attempt int, jit *traceJitter, suitePkg string) jsonResult {

	stop := start + duration
	r := jsonResult{
		UUID:       newUUID(rng),
		HistoryID:  c.historyID,
		TestCaseID: c.caseID,
		Name:       c.name,
		FullName:   c.fullName,
		Retry:      attempt > 1,
		Status:     status,
		Stage:      "finished",
		StartMs:    start,
		StopMs:     stop,
		Parameters: c.params,
		Labels:     labels,
		Steps:      buildStages(rng, c, status, start, stop, atts, jit, suitePkg),
	}
	// Result-level: the metrics carrier always; the golden screenshot
	// for non-failing image cases (failing ones carry it on the failing
	// step).
	attsOut := attsByType(atts, "text/csv")
	if status != "failed" && status != "broken" {
		attsOut = append(attsOut, attsByType(atts, "image/png")...)
	}
	if len(attsOut) > 0 {
		r.Attachments = attsOut
	}
	if status == "skipped" {
		r.Stage = "pending"
		// The skip reason is part of the case identity (a structurally
		// skipped test is skipped for the same reason every run).
		r.StatusDetails.Message = "skipped: " + skipReason(newRng(c.traceSeed, gamma))
	}
	if status == "failed" || status == "broken" {
		// A churn-open defect differs in WORDS from the core defects:
		// the stable message carries a churn tag (numeric-only variance
		// would merge into an existing defect through NormalizeLine).
		msg := c.failMsg
		if c.churnOn {
			msg = fmt.Sprintf("%s [%s]", c.failMsg, churnTagWords[c.index%len(churnTagWords)])
		}
		r.StatusDetails.Message = msg
		r.StatusDetails.Trace = buildTrace(newRng(c.traceSeed, gamma), c.failKind, msg, suitePkg, c.testName, jit)
		// Rendered-never-asserted realism flags (allure2 drops them).
		if c.flaky {
			fl := true
			r.StatusDetails.Flaky = &fl
		}
		if !c.churnOn && rng.Float64() < 0.70 {
			kn := true
			r.StatusDetails.Known = &kn
		}
		if rng.Float64() < 0.05 {
			mu := true
			r.StatusDetails.Muted = &mu
		}
		if rng.IntN(2) == 0 {
			issue := fmt.Sprintf("ISSUE-%d", 1000+rng.IntN(900))
			r.Links = append(r.Links, jsonLink{Name: issue,
				URL: "https://issues.example.test/" + issue, Type: "issue"})
		}
		if rng.IntN(4) == 0 {
			tms := fmt.Sprintf("TMS-%d", 5000+rng.IntN(900))
			r.Links = append(r.Links, jsonLink{Name: tms,
				URL: "https://tms.example.test/case/" + tms, Type: "tms"})
		}
	}
	// Descriptions: a mix of raw text and minimal valid html.
	switch d := rng.Float64(); {
	case d < 0.35: // none
	case d < 0.65:
		r.Description = descriptions[rng.IntN(len(descriptions))]
	default:
		r.DescriptionHTML = fmt.Sprintf("<p>%s</p><ul><li>%s</li><li>%s</li></ul>",
			descriptions[rng.IntN(len(descriptions))],
			"stable identity: "+c.historyID[:12], "attempts: "+strconv.Itoa(attempt))
	}
	return r
}

var skipReasons = []string{
	"feature flag disabled on this shard",
	"upstream dependency unavailable in this environment",
	"only runs on the nightly topology",
}

func skipReason(rng *rand.Rand) string { return skipReasons[rng.IntN(len(skipReasons))] }

// attsByType filters refs by declared mime (placement by ROLE, not
// list position — the list order varies with the case's plan).
func attsByType(atts []jsonAttachment, mime string) []jsonAttachment {
	var out []jsonAttachment
	for _, a := range atts {
		if a.Type == mime {
			out = append(out, a)
		}
	}
	return out
}

// buildStages: the folded carrier — setup/teardown as first-class
// stages (some failing setups cascade to broken results), the test
// steps in the middle, artifacts collected on teardown.
func buildStages(rng *rand.Rand, c *caseIdentity, status string, start, stop int64,
	atts []jsonAttachment, jit *traceJitter, suitePkg string) *jsonStagedSteps {

	setupBroken := status == "broken" && c.failKind == traceSetup
	before := []jsonStep{
		{Name: "beforeAll: boot " + c.hier.suite + " harness", Status: "passed", Stage: "finished",
			StartMs: start - 3200 - int64(rng.IntN(1400)), StopMs: start - 1800},
		{Name: "beforeEach: reset shard state", Status: "passed", Stage: "finished",
			StartMs: start - 1700, StopMs: start - 120},
	}
	if setupBroken {
		before[0].Status = "broken"
		before[0].StatusDetails = &jsonStatusDetails{Message: c.failMsg}
		// The setup log rides the failing stage (the cascade captured
		// boot output even though no test step ran).
		before[0].Attachments = attsByType(atts, "text/plain")
		before[1].Status = "skipped"
		before[1].Stage = "pending"
	}
	after := []jsonStep{
		{Name: "afterEach: collect artifacts", Status: "passed", Stage: "finished",
			StartMs: stop + 120, StopMs: stop + 900},
		{Name: "afterAll: drain workers", Status: "passed", Stage: "finished",
			StartMs: stop + 1000 + int64(rng.IntN(600)), StopMs: stop + 2600},
	}

	test := make([]jsonStep, 0, 6)
	if setupBroken {
		// The cascade: no test steps ran.
		return &jsonStagedSteps{BeforeStages: before, TestStage: test, AfterStages: after}
	}
	n := 3 + rng.IntN(4)
	failAt := -1
	if status == "failed" || status == "broken" {
		failAt = rng.IntN(n)
	}
	stepSpan := func(k int) (int64, int64) {
		seg := (stop - start) / int64(n)
		return start + seg*int64(k), start + seg*int64(k+1)
	}
	for k := 0; k < n; k++ {
		s, e := stepSpan(k)
		st := "passed"
		var det *jsonStatusDetails
		if k == failAt {
			st = failingStatus(c)
			det = &jsonStatusDetails{Message: c.failMsg}
		}
		step := jsonStep{
			Name: stepActions[(c.index+k)%len(stepActions)], Status: st, Stage: "finished",
			StartMs: s, StopMs: e, StatusDetails: det,
		}
		if k == 0 {
			// The log rides the first step (step-scoped attachment walk).
			step.Attachments = append(step.Attachments, attsByType(atts, "text/plain")...)
		}
		if k == failAt {
			// Screenshot on failure.
			step.Attachments = append(step.Attachments, attsByType(atts, "image/png")...)
		}
		if k == n-1 {
			step.Attachments = append(step.Attachments, attsByType(atts, "video/mp4")...)
		}
		if k == 1 && rng.IntN(3) == 0 {
			// A nested sub-step, one level deep.
			step.Steps = []jsonStep{{
				Name: "assert against the fixture store", Status: st, Stage: "finished",
				StartMs: s, StopMs: e,
			}}
		}
		test = append(test, step)
	}
	return &jsonStagedSteps{BeforeStages: before, TestStage: test, AfterStages: after}
}

// writeContextFiles emits executor.json + environment.properties (raw
// context files the ingest stores verbatim alongside the results).
func writeContextFiles(w *fixtureWriter, cfg *config, m *runModel) error {
	buildOrder := cfg.run
	if cfg.series == "" {
		buildOrder = 1
	}
	ex := map[string]any{
		"name": "synthetic-gen", "type": "synthetic",
		"buildName":  firstNonEmptyStr(cfg.series, "standalone") + "-fixture",
		"buildOrder": buildOrder,
		"reportName": "Synthetic scale fixture",
		"reportUrl":  "https://reports.example.test/synthetic/" + strconv.FormatInt(cfg.seed, 10),
		"buildUrl":   "https://ci.example.test/job/synthetic/" + strconv.Itoa(buildOrder),
	}
	if err := w.writeFile("executor.json", func(out io.Writer) error {
		return json.NewEncoder(out).Encode(ex)
	}); err != nil {
		return err
	}
	env := strings.Join([]string{
		"# synthetic-gen " + version,
		"FIXTURE=synthetic",
		"SEED=" + strconv.FormatInt(cfg.seed, 10),
		"RESULTS=" + strconv.Itoa(cfg.results),
		"SERIES=" + cfg.series,
		"RUN_INDEX=" + strconv.Itoa(cfg.run),
		"SERIAL=" + m.serial,
		"PLATFORM=" + m.platform,
		"TOPOLOGY=staging-3",
	}, "\n") + "\n"
	return w.writeFile("environment.properties", func(out io.Writer) error {
		_, err := io.WriteString(out, env)
		return err
	})
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// drawFill returns the fill for ONE assertion template — the draw that
// picked the template index decides the fill, so the fill's verb shape
// always matches the template's (see drawFailureIdentity's pairing note).
// The template's semantics pick the fill family:
//
//	0 "expected receipt status %q, got %q"  → a status word pair
//	1 "element %q not visible after %dms"   → a selector + milliseconds
//	2 "expected %d rows, got %d"            → row counts
//	3 "golden mismatch: %d pixels …"        → pixel counts
//	4 "expected total %s, got %s"           → a money pair
func drawFill(rng *rand.Rand, tmpl int) []any {
	switch tmpl {
	case 0:
		return []any{"PAID", pickStatusWord(rng)}
	case 1:
		return []any{"#checkout-submit", 5000 + rng.IntN(15000)}
	case 2:
		return []any{3 + rng.IntN(20), rng.IntN(3)}
	case 3:
		return []any{120 + rng.IntN(900), 40}
	default:
		return []any{"12.50 EUR", fmt.Sprintf("%.2f EUR", rng.Float64()*40)}
	}
}

func pickStatusWord(rng *rand.Rand) string {
	words := []string{"PENDING", "CANCELLED", "FAILED", "UNKNOWN"}
	return words[rng.IntN(len(words))]
}

func fillPanicMsg(rng *rand.Rand) string {
	m := panicMsgs[rng.IntN(len(panicMsgs))]
	if strings.Contains(m, "%d") {
		return fmt.Sprintf(m, rng.IntN(9), rng.IntN(4))
	}
	return m
}

func fillSetupMsg(rng *rand.Rand, suite string) string {
	m := setupMsgs[rng.IntN(len(setupMsgs))]
	switch strings.Count(m, "%") {
	case 0:
		return m
	case 1:
		return fmt.Sprintf(m, suite)
	default:
		return fmt.Sprintf(m, suite, 1+rng.IntN(8), 9300+rng.IntN(99))
	}
}

var failureKindsPool = []string{"timed out", "wrong currency", "stale cache", "rate limited upstream", "fixture drift"}

func paramKey(ps []jsonParam) string {
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "%s=%s;", p.Name, p.Value)
	}
	return b.String()
}

func hashID(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum)[:32]
}

func camel(s string) string {
	parts := strings.Fields(s)
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		r := []rune(p)
		if r[0] >= 'a' && r[0] <= 'z' {
			r[0] -= 32
		}
		b.WriteRune(r[0])
		b.WriteString(string(r[1:]))
	}
	return b.String()
}

// snake renders a package-ish snake case (Checkout → checkout).
func snake(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r + 32)
		} else {
			b.WriteRune(r)
		}
	}
	return strings.ReplaceAll(b.String(), " ", "_")
}

// newUUID mints a deterministic RFC 4122 v4 uuid from the rng.
func newUUID(rng *rand.Rand) string {
	var b [16]byte
	binary.LittleEndian.PutUint64(b[0:8], rng.Uint64())
	binary.LittleEndian.PutUint64(b[8:16], rng.Uint64())
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// attToken is the per-file unique name token (12 hex chars).
func attToken(rng *rand.Rand) string {
	return fmt.Sprintf("%09x%03x", rng.Uint32()&0x1fffffff, rng.IntN(0xfff))
}
