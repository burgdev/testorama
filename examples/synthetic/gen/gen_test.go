// gen_test.go — the emitter's focused gate: counts, labels, statuses,
// determinism, the clone-skip law on retry chains, the dup fraction,
// series continuity (stable identities, recurring traces, healings)
// and the budget cap. Small sizes, no server needed (the scratch-server
// proof is the task-5 IT, not this file).
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// genTo runs the generator into a fresh temp dir and returns it.
func genTo(t *testing.T, mutate func(*config)) string {
	t.Helper()
	dir := t.TempDir()
	cfg := &config{
		out: filepath.Join(dir, "results"), seed: 7, results: 200,
		failrate: 0.12, skiprate: 0.03, serials: 8,
		platforms: []string{"linux", "darwin", "windows"},
		dupfrac:   0.10, retries: 0, budget: 64 << 20,
		imageEvery: 16, videoEvery: 0,
	}
	if mutate != nil {
		mutate(cfg)
	}
	if err := run(cfg, io.Discard); err != nil {
		t.Fatalf("run: %v", err)
	}
	return cfg.out
}

// parseResults loads every *-result.json in dir.
func parseResults(t *testing.T, dir string) []map[string]any {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	var out []map[string]any
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), "-result.json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // fixture paths from the generator's own temp dir
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("parse %s: %v", e.Name(), err)
		}
		m["__file"] = e.Name()
		out = append(out, m)
	}
	return out
}

func labelValues(r map[string]any, kind string) []string {
	var out []string
	for _, l := range r["labels"].([]any) {
		lm := l.(map[string]any)
		if lm["name"] == kind {
			out = append(out, lm["value"].(string))
		}
	}
	return out
}

func manifest(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		raw, rerr := os.ReadFile(path) //nolint:gosec // walked from the generator's own temp dir
		if rerr != nil {
			return rerr
		}
		sum := sha256.Sum256(raw)
		rel, _ := filepath.Rel(dir, path)
		out[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return out
}

func TestDeterministicRerun(t *testing.T) {
	a := manifest(t, genTo(t, nil))
	b := manifest(t, genTo(t, nil))
	if len(a) < 210 {
		t.Fatalf("suspiciously few files: %d", len(a))
	}
	if len(a) != len(b) {
		t.Fatalf("file counts differ: %d vs %d", len(a), len(b))
	}
	for name, sum := range a {
		if b[name] != sum {
			t.Fatalf("%s differs between identical runs (seed law broken)", name)
		}
	}
	// A different seed must produce a different universe.
	c := manifest(t, genTo(t, func(c *config) { c.seed = 8 }))
	diff := 0
	for name := range c {
		if _, ok := a[name]; !ok || a[name] != c[name] {
			diff++
		}
	}
	if diff == 0 {
		t.Fatal("seed 8 produced a byte-identical run to seed 7")
	}
}

func TestCountsAndUniqueness(t *testing.T) {
	dir := genTo(t, nil)
	rs := parseResults(t, dir)
	if len(rs) != 200 {
		t.Fatalf("result files = %d, want exactly -results (200)", len(rs))
	}
	cases := map[string]bool{}
	for _, r := range rs {
		cases[r["testCaseId"].(string)] = true
	}
	if len(cases) != 200 {
		t.Fatalf("distinct testCaseIds = %d, want 200 (the uniqueness law: no phantom retries)", len(cases))
	}
	// Statuses near the bands (AROUND-targets, wide tolerance).
	n := float64(len(rs))
	fails := 0
	skips := 0
	for _, r := range rs {
		switch r["status"] {
		case "failed", "broken":
			fails++
		case "skipped":
			skips++
		}
	}
	if f := float64(fails) / n; f < 0.04 || f > 0.20 {
		t.Errorf("fail fraction %.3f outside the around-band", f)
	}
	if s := float64(skips) / n; s > 0.075 {
		t.Errorf("skip fraction %.3f above the around-band", s)
	}
}

func TestLabelsRunConstantsAndVariance(t *testing.T) {
	rs := parseResults(t, genTo(t, nil))
	serials, platforms, owners, hosts, threads := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range rs {
		for _, s := range labelValues(r, "serial") {
			serials[s] = true
		}
		for _, s := range labelValues(r, "platform") {
			platforms[s] = true
		}
		for _, s := range labelValues(r, "owner") {
			owners[s] = true
		}
		for _, s := range labelValues(r, "host") {
			hosts[s] = true
		}
		for _, s := range labelValues(r, "thread") {
			threads[s] = true
		}
		if len(labelValues(r, "suite")) != 1 {
			t.Fatalf("%s: every result needs a suite label", r["__file"])
		}
		if len(labelValues(r, "package")) != 1 {
			t.Fatalf("%s: every result needs a package label", r["__file"])
		}
	}
	if len(serials) != 1 || len(platforms) != 1 {
		t.Fatalf("serial/platform must be per-run constants: %d/%d distinct", len(serials), len(platforms))
	}
	if len(owners) < 3 || len(hosts) < 2 || len(threads) < 3 {
		t.Errorf("per-result labels lack variety: owners=%d hosts=%d threads=%d", len(owners), len(hosts), len(threads))
	}
	// Hierarchy variety: some results carry parentSuite/subSuite, some
	// do not; package depth varies.
	withParent, withSub := 0, 0
	pkgDepths := map[int]bool{}
	for _, r := range rs {
		if len(labelValues(r, "parentSuite")) > 0 {
			withParent++
		}
		if len(labelValues(r, "subSuite")) > 0 {
			withSub++
		}
		d := strings.Count(labelValues(r, "package")[0], ".") + 1
		pkgDepths[d] = true
	}
	if withParent == 0 || withParent == len(rs) {
		t.Errorf("parentSuite variety broken: %d/%d", withParent, len(rs))
	}
	if withSub == 0 || withSub == len(rs) {
		t.Errorf("subSuite variety broken: %d/%d", withSub, len(rs))
	}
	if len(pkgDepths) < 2 {
		t.Errorf("package depth never varies: %v", pkgDepths)
	}
}

func TestStagesStepsDescriptionsMetrics(t *testing.T) {
	rs := parseResults(t, genTo(t, nil))
	var withBefore, withAfter, withDesc, withHTML, withMetrics, withSteps int
	for _, r := range rs {
		steps, ok := r["steps"].(map[string]any)
		if !ok {
			t.Fatalf("%s: steps must be the folded staged carrier", r["__file"])
		}
		if bs, ok := steps["beforeStages"].([]any); ok && len(bs) >= 2 {
			withBefore++
		}
		if as, ok := steps["afterStages"].([]any); ok && len(as) >= 2 {
			withAfter++
		}
		if ts, ok := steps["testStage"].([]any); ok && len(ts) > 0 {
			withSteps++
		}
		if _, ok := r["description"]; ok {
			withDesc++
		}
		if _, ok := r["descriptionHtml"]; ok {
			withHTML++
		}
		for _, a := range r["attachments"].([]any) {
			am := a.(map[string]any)
			if am["name"] == "metrics" {
				withMetrics++
				break
			}
		}
	}
	n := len(rs)
	if withBefore != n || withAfter != n {
		t.Errorf("every case needs setup+teardown stages: before=%d after=%d of %d", withBefore, withAfter, n)
	}
	if withSteps < n*9/10 {
		t.Errorf("almost every case needs test steps: %d of %d", withSteps, n)
	}
	if withDesc == 0 || withHTML == 0 {
		t.Errorf("descriptions must mix raw and html: raw=%d html=%d", withDesc, withHTML)
	}
	if withMetrics < n*9/10 {
		t.Errorf("almost every case needs a metrics attachment: %d of %d", withMetrics, n)
	}
}

func TestRetryChainsCloneSkipLaw(t *testing.T) {
	dir := genTo(t, func(c *config) {
		c.retries = 3
		c.results = 300
		c.failrate = 0.20 // max band: more flaky chains to inspect
	})
	rs := parseResults(t, dir)
	byHistory := map[string][]map[string]any{}
	for _, r := range rs {
		h := r["historyId"].(string)
		byHistory[h] = append(byHistory[h], r)
	}
	chains, passed, exhausted := 0, 0, 0
	for h, attempts := range byHistory {
		if len(attempts) < 2 {
			continue
		}
		if len(attempts) > 4 {
			t.Fatalf("historyId %s: %d attempts exceeds K+1 (K=3)", h, len(attempts))
		}
		chains++
		seenStart := map[float64]bool{}
		finalStatus := ""
		for _, a := range attempts {
			start := a["start"].(float64)
			if seenStart[start] {
				t.Fatalf("historyId %s: duplicate start %v — the clone-skip law", h, start)
			}
			seenStart[start] = true
		}
		// The LAST attempt by start is the final outcome; it must be
		// passed (retried until pass) or still failing (exhausted), and
		// earlier attempts must be failing.
		last := attempts[0]
		for _, a := range attempts[1:] {
			if a["start"].(float64) > last["start"].(float64) {
				last = a
			}
		}
		finalStatus, _ = last["status"].(string)
		if finalStatus == "passed" {
			passed++
		} else {
			exhausted++
		}
		for _, a := range attempts {
			if a["uuid"] == last["uuid"] {
				continue
			}
			if s := a["status"].(string); s != "failed" && s != "broken" {
				t.Fatalf("historyId %s: non-final attempt status %q", h, s)
			}
		}
		// Distinct uuids across the chain (distinct files, distinct bytes).
		uuids := map[string]bool{}
		for _, a := range attempts {
			uuids[a["uuid"].(string)] = true
		}
		if len(uuids) != len(attempts) {
			t.Fatalf("historyId %s: uuids not distinct", h)
		}
	}
	if chains == 0 {
		t.Fatal("no retry chains with -retries 3 -failrate 0.20")
	}
	t.Logf("chains=%d passed-within-K=%d exhausted=%d", chains, passed, exhausted)
}

func TestAttachmentDupFraction(t *testing.T) {
	hashes := func(dir string) (int, int) {
		entries, _ := os.ReadDir(dir)
		files, set := 0, map[string]bool{}
		for _, e := range entries {
			if !strings.Contains(e.Name(), "-attachment.") {
				continue
			}
			raw, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // fixture paths from the generator's own temp dir //nolint:gosec // fixture paths from the generator's own temp dir
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(raw)
			files++
			set[hex.EncodeToString(sum[:])] = true
		}
		return files, len(set)
	}
	// dupfrac 0 → all attachment contents distinct.
	files, distinct := hashes(genTo(t, func(c *config) { c.dupfrac = 0 }))
	if files == 0 || files != distinct {
		t.Errorf("dupfrac 0: %d files, %d distinct — want all distinct", files, distinct)
	}
	// dupfrac 0.9 concentrated on 3 base images → SOME twins (not all).
	files, distinct = hashes(genTo(t, func(c *config) { c.dupfrac = 0.9; c.imageEvery = 4 }))
	if dups := files - distinct; dups == 0 {
		t.Errorf("dupfrac 0.9: no duplicate attachment bytes found (%d files)", files)
	} else if dups == files {
		t.Errorf("dupfrac 0.9: EVERY attachment duped — 'most images unique' broken")
	}
	// Size bands: images 100KB..5MB, logs KB-range text.
	dir := genTo(t, func(c *config) { c.imageEvery = 8 })
	entries, _ := os.ReadDir(dir)
	imgs, logs := 0, 0
	for _, e := range entries {
		switch {
		case strings.HasSuffix(e.Name(), "-attachment.png"):
			imgs++
			info, _ := e.Info()
			if info.Size() < 100<<10 || info.Size() > 5<<20 {
				t.Errorf("image %s: %d bytes outside 100KB..5MB", e.Name(), info.Size())
			}
		case strings.HasSuffix(e.Name(), "-attachment.log"):
			logs++
			info, _ := e.Info()
			if info.Size() < 1<<10 || info.Size() > 64<<10 {
				t.Errorf("log %s: %d bytes outside the KB band", e.Name(), info.Size())
			}
		}
	}
	if imgs == 0 || logs < 100 {
		t.Errorf("attachment classes missing: images=%d logs=%d", imgs, logs)
	}
}

func TestSeriesContinuity(t *testing.T) {
	base := func(run int, mutate func(*config)) []map[string]any {
		return parseResults(t, genTo(t, func(c *config) {
			c.series = "t-nightly"
			c.run = run
			c.results = 300
			c.retries = 3
			if mutate != nil {
				mutate(c)
			}
		}))
	}
	r1 := base(1, nil)
	r2 := base(2, nil)

	names := func(rs []map[string]any) map[string]string {
		out := map[string]string{}
		for _, r := range rs {
			out[r["fullName"].(string)] = r["historyId"].(string)
		}
		return out
	}
	n1, n2 := names(r1), names(r2)
	if len(n1) != 300 || len(n2) != 300 {
		t.Fatalf("identity counts: %d / %d", len(n1), len(n2))
	}
	for name, h := range n1 {
		if n2[name] != h {
			t.Fatalf("identity drifted across runs: %s", name)
		}
	}
	// Same failing test ⇒ same message (the recurring-defect law), and
	// mostly byte-equal traces (jitter is rare and numeric/structural
	// only). FAILING cases only — skips carry their own stable reason.
	failingMsg := func(rs []map[string]any) (map[string]string, map[string]string) {
		msgs, traces := map[string]string{}, map[string]string{}
		for _, r := range rs {
			if s := r["status"].(string); s != "failed" && s != "broken" {
				continue
			}
			sd, _ := r["statusDetails"].(map[string]any)
			if sd == nil {
				continue
			}
			key := r["fullName"].(string)
			if m, ok := sd["message"].(string); ok && m != "" {
				msgs[key] = m
				if tr, ok := sd["trace"].(string); ok {
					traces[key] = tr
				}
			}
		}
		return msgs, traces
	}
	msg1, trace1 := failingMsg(r1)
	commonFails, sameTrace := 0, 0
	for _, r := range r2 {
		key := r["fullName"].(string)
		if s := r["status"].(string); s != "failed" && s != "broken" {
			continue
		}
		sd, _ := r["statusDetails"].(map[string]any)
		if sd == nil {
			continue
		}
		m2, _ := sd["message"].(string)
		if m2 == "" || msg1[key] == "" {
			continue
		}
		commonFails++
		if m2 == msg1[key] {
			if tr2, _ := sd["trace"].(string); tr2 == trace1[key] {
				sameTrace++
			}
		} else {
			t.Errorf("%s: message drifted across runs (%q → %q)", key, msg1[key], m2)
		}
	}
	if commonFails > 10 && sameTrace*4 < commonFails {
		t.Errorf("traces unstable across runs: %d/%d byte-equal (jitter should be rare)", sameTrace, commonFails)
	}
	t.Logf("common failing cases across runs 1-2: %d, byte-equal traces: %d", commonFails, sameTrace)

	// The 5-run lifecycle: at least one healing (failing → passing) and
	// at least one churn opening (passing → failing) somewhere.
	failing := func(rs []map[string]any) map[string]bool {
		out := map[string]bool{}
		for _, r := range rs {
			if s := r["status"].(string); s == "failed" || s == "broken" {
				out[r["fullName"].(string)] = true
			}
		}
		return out
	}
	prev := failing(r1)
	healed, opened := 0, 0
	for run := 2; run <= 5; run++ {
		cur := failing(base(run, nil))
		for name := range prev {
			if !cur[name] {
				healed++
			}
		}
		for name := range cur {
			if !prev[name] {
				opened++
			}
		}
		prev = cur
	}
	if healed == 0 {
		t.Error("no healing across the 5-run series (churn must open AND heal)")
	}
	if opened == 0 {
		t.Error("no churn opening across the 5-run series")
	}
	t.Logf("series lifecycle: %d healings, %d openings across runs 2-5", healed, opened)
}

func TestBudgetHoldsBytes(t *testing.T) {
	const budget = 48 << 20
	dir := genTo(t, func(c *config) {
		c.results = 2000
		c.imageEvery = 4
		c.videoEvery = 100
		c.budget = budget
	})
	var total int64
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !strings.Contains(e.Name(), "-attachment.") {
			continue // the budget caps ATTACHMENT bytes, not result JSONs
		}
		info, ierr := e.Info()
		if ierr != nil {
			t.Fatal(ierr)
		}
		total += info.Size()
	}
	if total > budget+(budget>>5) {
		t.Errorf("budget blown: %s > %s", humanBytes(total), humanBytes(budget))
	}
	t.Logf("2000 results, budget %s → on disk %s (heavy classes thinned)", humanBytes(budget), humanBytes(total))
}

func TestClockStaysPast(t *testing.T) {
	rs := parseResults(t, genTo(t, nil))
	// 2026-10-01T00:00:00Z — the earliest legal fixture time (past
	// anchor minus the 30-day jitter window).
	const pastFloor int64 = 1_793_491_200_000 - 86_400_000*30
	now := time.Now().UnixMilli()
	for _, r := range rs {
		start := int64(r["start"].(float64))
		if start >= now {
			t.Fatalf("%s: start %d is in the future (retention/GC law)", r["__file"], start)
		}
		if start < pastFloor {
			t.Fatalf("%s: start %d before the past floor", r["__file"], start)
		}
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config)
	}{
		{"failrate above band", func(c *config) { c.failrate = 0.25 }},
		{"skiprate above band", func(c *config) { c.skiprate = 0.06 }},
		{"retries above 3", func(c *config) { c.retries = 4 }},
		{"churn above cap", func(c *config) { c.churn = 0.5 }},
		{"negative budget", func(c *config) { c.budget = -1 }},
		{"run below 1", func(c *config) { c.run = 0 }},
		{"empty platforms", func(c *config) { c.platforms = nil }},
	}
	for _, tc := range cases {
		cfg := &config{results: 10, failrate: 0.1, skiprate: 0.02, serials: 8,
			platforms: []string{"linux"}, dupfrac: 0.1, retries: 0, budget: 1 << 20,
			imageEvery: 0, videoEvery: 0, churn: 0.015, run: 1}
		tc.mutate(cfg)
		if err := validate(cfg); err == nil {
			t.Errorf("%s: validate passed, want error", tc.name)
		}
	}
}

func TestGoTraceShapes(t *testing.T) {
	rs := parseResults(t, genTo(t, func(c *config) { c.failrate = 0.20 }))
	var asserts, panics, setups int
	for _, r := range rs {
		if s := r["status"].(string); s != "failed" && s != "broken" {
			continue
		}
		sd := r["statusDetails"].(map[string]any)
		trace, _ := sd["trace"].(string)
		switch s := r["status"].(string); {
		case s == "failed":
			asserts++
			// Frames FIRST (the fingerprint anchors on the raise chain,
			// not the message).
			if !strings.HasPrefix(trace, "Error Trace:") {
				t.Errorf("assertion trace not frames-first: %q", firstLine(trace))
			}
		case strings.Contains(trace, "/internal/harness/boot.go"):
			setups++
		default:
			panics++
			if !strings.HasPrefix(trace, "panic:") {
				t.Errorf("broken (panic) trace missing the panic header: %q", firstLine(trace))
			}
		}
		if strings.Contains(trace, "goroutine ") && !strings.Contains(trace, "[running]:") {
			t.Errorf("goroutine header without state line")
		}
	}
	if asserts == 0 || panics == 0 || setups == 0 {
		t.Errorf("failure families missing: asserts=%d panics=%d setups=%d", asserts, panics, setups)
	}
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func TestSeriesSerialsPerRun(t *testing.T) {
	// Serial/platform are per-RUN constants: constant within a run, and
	// across a series they redraw (not necessarily different every run,
	// but the run view groups on exactly one).
	for run := 1; run <= 3; run++ {
		rs := parseResults(t, genTo(t, func(c *config) {
			c.series = "t-serials"
			c.run = run
			c.imageEvery = 0
			c.videoEvery = 0
		}))
		serials, plats := map[string]bool{}, map[string]bool{}
		for _, r := range rs {
			for _, s := range labelValues(r, "serial") {
				serials[s] = true
			}
			for _, s := range labelValues(r, "platform") {
				plats[s] = true
			}
		}
		if len(serials) != 1 || len(plats) != 1 {
			t.Fatalf("run %d: serial=%v platform=%v — must be single-valued per run", run, serials, plats)
		}
	}
}

func TestExecutorContextPerRun(t *testing.T) {
	dir := genTo(t, func(c *config) { c.series = "t-exec"; c.run = 3; c.imageEvery = 0; c.videoEvery = 0 })
	raw, err := os.ReadFile(filepath.Join(dir, "executor.json")) //nolint:gosec // fixture path from the generator's own temp dir
	if err != nil {
		t.Fatalf("executor.json missing: %v", err)
	}
	var ex map[string]any
	if err := json.Unmarshal(raw, &ex); err != nil {
		t.Fatalf("executor.json parse: %v", err)
	}
	if fmt.Sprintf("%.0f", ex["buildOrder"].(float64)) != "3" {
		t.Errorf("buildOrder = %v, want the -run index (3)", ex["buildOrder"])
	}
	if _, err := os.Stat(filepath.Join(dir, "environment.properties")); err != nil {
		t.Error("environment.properties missing")
	}
}
