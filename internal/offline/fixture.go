// fixture.go — the deterministic fixture generator (openspec
// add-offline-report task 5): a seeded allure-results tree with N
// results, nested steps, attachments, retries and flaky outcomes. The
// offline RSS measurement and the virtualized-rendering test both need
// a 16k-results tree that is byte-identical on every run and every
// machine (a seed is a test fixture; wall-clock randomness is not).
//
// Non-test code references nothing here, so the generator never links
// into shipped binaries; tests (and the smoke helper) reach it through
// the package.
package offline

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
)

// FixtureOptions tunes the generated tree.
type FixtureOptions struct {
	// Results is the number of result files (attempts included — the
	// retry pairs the generator emits count toward it).
	Results int
	// Seed drives every choice: ids, statuses, names, step trees,
	// attachment bytes.
	Seed int64
	// BaseMs anchors the run window (deterministic timestamps); 0 =
	// a fixed epoch (2026-01-05T09:00:00Z).
	BaseMs int64
	// Suites bounds the suite/module fan-out (more suites = a wider
	// tree for the same result count); 0 = 12.
	Suites int
}

// Generate writes the deterministic allure-results tree into dir (an
// existing empty-or-created directory): result files, attachment
// files, executor.json and environment.properties.
func Generate(dir string, opts FixtureOptions) error {
	if opts.Results < 1 {
		return fmt.Errorf("fixture: Results must be >= 1")
	}
	if opts.Suites <= 0 {
		opts.Suites = 12
	}
	if opts.BaseMs == 0 {
		opts.BaseMs = 1767613200000 // 2026-01-05T09:00:00Z
	}
	rng := rand.New(rand.NewSource(opts.Seed))      //nolint:gosec // G404: a seeded generator is the point: the fixture must be byte-identical on every run and every machine (math/rand is deterministic by seed; unpredictability is never wanted here) (fix-lint-gosec, R-LG-8)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: the generated fixture tree is an INPUT the operator's own tools read (the offline report export, a tmux smoke run, a diff of two trees): 0755 is the user's mkdir default for a tree handed to other tools, not the service's own directory; G703: dir is the caller's own directory, a t.TempDir() of the fixture, rss and smoke tests or the smoke operator's TESTORAMA_OFFLINE_FIXTURE_OUT (smoke_test.go), never a network input (fix-lint-gosec, R-LG-3, R-LG-4)
		return err
	}

	suiteNames := make([]string, opts.Suites)
	for i := range suiteNames {
		suiteNames[i] = fmt.Sprintf("module-%02d", i)
	}
	steps := []string{"open page", "seed data", "run action", "assert state",
		"poll for settle", "snapshot metrics", "clean up"}

	// The statuses cycle deterministically with realistic weights — a
	// fixed shuffle seeded once, indexed by attempt (stable across
	// machines; no wall-clock, no map iteration order).
	statuses := make([]string, 0, opts.Results)
	weights := []struct {
		s string
		n int
	}{
		{"passed", 78}, {"failed", 9}, {"broken", 4},
		{"skipped", 6}, {"unknown", 3},
	}
	for _, w := range weights {
		for k := 0; k < w.n; k++ {
			statuses = append(statuses, w.s)
		}
	}
	rng.Shuffle(len(statuses), func(i, j int) { statuses[i], statuses[j] = statuses[j], statuses[i] })

	writeAtt := func(name string, body string) error {
		return os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644) //nolint:gosec // G306: the fixture's attachment, a file the operator's report export and diff read: 0644 is the user's default for a tree handed to other tools; G703: the same caller's own directory joined with a name the generator itself derived from the seed (id[:8] and a constant suffix) (fix-lint-gosec, R-LG-3, R-LG-4)
	}

	files := 0
	for i := 0; i < opts.Results; i++ {
		id := fixtureUUID(opts.Seed, i)
		suite := suiteNames[rng.Intn(len(suiteNames))]
		name := fmt.Sprintf("%s case %04d", suite, i)
		status := statuses[i%len(statuses)]
		// Every 50th attempt is the RETRY of the previous result: the
		// first try failed, the retry passes (a flaky pair) — the report
		// tree exercises is_latest, retries and flaky counters.
		retryOf := ""
		if i%50 == 49 && i > 0 {
			status = "passed"
			retryOf = fmt.Sprintf("%08d", i-1)
		}
		firstTryFail := false
		if i%50 == 48 && i+1 < opts.Results {
			firstTryFail = true // the pair's failing first try
		}
		start := opts.BaseMs + int64(i)*250
		stop := start + int64(120+rng.Intn(3800))

		// Steps: a two-level tree; failures carry a failing leaf with a
		// message + trace (the steps-tree rendering path gets real work).
		var stepTree []map[string]any
		nSteps := 3 + rng.Intn(5)
		for s := 0; s < nSteps; s++ {
			st := map[string]any{"name": steps[s%len(steps)], "status": "passed"}
			if s == nSteps-1 && (status == "failed" || status == "broken" || firstTryFail) {
				st["status"] = status
				st["statusDetails"] = map[string]any{
					"message": fmt.Sprintf("%s: expected OK got ERR_%04d", status, i),
					"trace":   fmt.Sprintf("AssertionError: expected OK got ERR_%04d\n    at %s.case%04d (spec.ts:%d)", i, suite, i, 40+i),
				}
			}
			// every third top-level step gets one nested child
			if s%3 == 1 {
				st["steps"] = []map[string]any{{
					"name": "await settle", "status": "passed",
					"parameters": []map[string]any{{"name": "timeoutMs", "value": "1500"}},
				}}
			}
			stepTree = append(stepTree, st)
		}

		// Attachments: one text log always, one JSON summary on fails —
		// content-addressed bodies derived from the seed (deterministic,
		// compressible, small enough that 16k of them stay cheap).
		attName := fmt.Sprintf("%s-attachment.txt", id[:8])
		if err := writeAtt(attName, fmt.Sprintf("log for %s case %d\n", suite, i)+strings.Repeat("line ok\n", 12)); err != nil {
			return err
		}
		atts := []map[string]any{{
			"name": "log", "source": attName, "type": "text/plain",
		}}
		if status == "failed" || status == "broken" || firstTryFail {
			jsName := fmt.Sprintf("%s-attachment.json", id[:8])
			if err := writeAtt(jsName, fmt.Sprintf(`{"case":%d,"status":%q,"errors":[%d]}`, i, status, 1+i%7)); err != nil {
				return err
			}
			atts = append(atts, map[string]any{
				"name": "failure-summary", "source": jsName, "type": "application/json",
			})
		}

		res := map[string]any{
			"uuid":          id,
			"historyId":     fixtureHex(opts.Seed, i, "h", 16),
			"testCaseId":    fixtureHex(opts.Seed, i/2, "tc", 16),
			"name":          name,
			"fullName":      "Gen." + name,
			"status":        status,
			"stage":         "finished",
			"statusDetails": map[string]any{},
			"start":         start,
			"stop":          stop,
			"labels": []map[string]any{
				{"name": "suite", "value": suite},
				{"name": "parentSuite", "value": "Gen tests"},
				{"name": "package", "value": "gen." + suite},
				{"name": "severity", "value": []string{"blocker", "critical", "normal", "minor"}[i%4]},
				{"name": "thread", "value": fmt.Sprintf("pool-1-thread-%d", 1+i%8)},
				{"name": "host", "value": "gen-runner"},
				{"name": "branch", "value": "main"},
			},
			"parameters":  []map[string]any{{"name": "browser", "value": []string{"chromium", "firefox", "webkit"}[i%3]}},
			"steps":       stepTree,
			"attachments": atts,
		}
		if status == "failed" || status == "broken" || firstTryFail {
			res["statusDetails"] = map[string]any{
				"message": fmt.Sprintf("%s: expected OK got ERR_%04d", status, i),
				"trace":   fmt.Sprintf("AssertionError at spec.ts:%d", 40+i),
			}
		}
		if retryOf != "" {
			res["retryOf"] = retryOf
		}
		blob, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-result.json", id)), blob, 0o644); err != nil { //nolint:gosec // G306: the fixture's result file, read by the operator's report export: 0644 is the user's default for a tree handed to other tools; G703: the same caller's own directory joined with a name the generator derived from the seed (the fixture uuid) (fix-lint-gosec, R-LG-3, R-LG-4)
			return err
		}
		files++
	}
	// Run context: executor.json (drives the external ref) +
	// environment.properties.
	ex := map[string]any{
		"name": "testorama-fixture", "type": "testorama-fixture",
		"buildName": "gen", "buildOrder": opts.Seed % 100000,
		"reportName": fmt.Sprintf("gen#%d", opts.Seed%100000),
	}
	xb, err := json.MarshalIndent(ex, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "executor.json"), xb, 0o644); err != nil { //nolint:gosec // G306: the fixture's executor.json, read by the operator's report export: 0644 is the user's default for a tree handed to other tools; G703: the same caller's own directory joined with the constant name executor.json (fix-lint-gosec, R-LG-3, R-LG-4)
		return err
	}
	env := "GENERATOR=offline-fixture\nSUITE_COUNT=" +
		fmt.Sprintf("%d", opts.Suites) + "\nRESULTS=" + fmt.Sprintf("%d", files) + "\n"
	return os.WriteFile(filepath.Join(dir, "environment.properties"), []byte(env), 0o644) //nolint:gosec // G306: the fixture's environment.properties, read by the operator's report export: 0644 is the user's default for a tree handed to other tools; G703: the same caller's own directory joined with the constant name environment.properties (fix-lint-gosec, R-LG-3, R-LG-4)
}

// fixtureUUID derives a deterministic uuid-v4-shaped id for attempt i
// (seed-folded: two runs with the same seed emit identical trees).
func fixtureUUID(seed int64, i int) string {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d:%d:uuid", seed, i)
	sum := h.Sum64()
	b := make([]byte, 8)
	for k := 0; k < 8; k++ {
		b[k] = byte(sum >> (8 * k)) //nolint:gosec // G115: the shift selects the k-th byte of an FNV checksum; the truncation is the encoding (fix-lint-gosec, R-LG-1)
	}
	hexStr := hex.EncodeToString(append(b, byte(i), byte(i>>8), byte(seed), byte(seed>>8), 0x4a, 0x8e, 0x4b, 0x1f)) //nolint:gosec // G115: the fixture's own bytes: the low two bytes of the loop index i and of the seed, truncated on purpose so the id keeps its shape whatever the seed (fix-lint-gosec, R-LG-1)
	// uuid shape: 8-4-4-4-12, version nibble pinned to 4
	var sb strings.Builder
	sb.WriteString(hexStr[0:8])
	sb.WriteByte('-')
	sb.WriteString(hexStr[8:12])
	sb.WriteByte('-')
	sb.WriteString("4" + hexStr[13:16])
	sb.WriteByte('-')
	sb.WriteString("a" + hexStr[17:20])
	sb.WriteByte('-')
	sb.WriteString(hexStr[20:32])
	return sb.String()
}

// fixtureHex derives a deterministic hex string of n chars.
func fixtureHex(seed int64, i int, salt string, n int) string {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d:%d:%s", seed, i, salt)
	sum := h.Sum64()
	b := make([]byte, 8)
	for k := 0; k < 8; k++ {
		b[k] = byte(sum >> (8 * k)) //nolint:gosec // G115: the shift selects the k-th byte of an FNV checksum; the truncation is the encoding (fix-lint-gosec, R-LG-1)
	}
	s := hex.EncodeToString(b)
	for len(s) < n {
		s += s
	}
	return s[:n]
}
