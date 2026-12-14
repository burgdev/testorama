// examples.go — THE NATIVE examples command (the first core promotion
// per the design): the series/runs loops, per-run generate + upload,
// per-run report links, and the summary table. Runs N is a loop of
// independent uploads — a failed run N keeps runs 1..N-1's links (each
// completed run is persisted to .demo/dev-examples.jsonl the moment it
// finishes; rerun the same command to continue the series).
//
// Shapes gallery/python/js/c/clean stay recipe delegates (no loop
// semantics); large/huge are native. The upload always targets the demo
// server (just demo serve's base URL — DEMO_BASE/DEMO_PORT env, the
// same resolution as the justfile) and always uploads through the
// watcher binary at .demo/testorama, exactly like the recipes.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// examplesShape describes one native shape.
type examplesShape struct {
	name       string // large | huge
	resultsArg bool   // the positional is a results count (huge); false = a seed (large)
	defNum     int64  // default positional number (huge: 4000 results; large: seed 42)
	defSeed    int64  // default --seed (huge: 1 = gen default; large: 42)
	outDir     string // results dir (repo-root relative)
	project    string // upload project
}

var nativeShapes = map[string]examplesShape{
	"large": {name: "large", resultsArg: false, defNum: 42, defSeed: 42,
		outDir: "examples/demo/tests/large/.allure-results", project: "examples-large"},
	"huge": {name: "huge", resultsArg: true, defNum: 4000, defSeed: 1,
		outDir: "examples/synthetic/.allure-results", project: "examples-huge"},
}

// delegateShapes are the recipe-delegated gallery shapes (no loop
// semantics).
var delegateShapes = map[string]bool{"gallery": true, "python": true, "js": true, "c": true, "clean": true}

// runDeps abstracts the effects the examples/report runners touch (all
// injectable for tests).
type runDeps struct {
	stream      func(ctx context.Context, argv []string, opts execOpts) execResult
	now         func() time.Time
	base        func() string                                                 // the demo base URL (DEMO_BASE/DEMO_PORT resolution)
	ensure      func(ctx context.Context, base string, opts commonOpts) error // demo server up?
	statWatcher func() error                                                  // .demo/testorama present?
}

// prodDeps is the real effect set.
func prodDeps() runDeps {
	return runDeps{
		stream:      runStream,
		now:         time.Now,
		base:        demoBase,
		ensure:      ensureDemoServer,
		statWatcher: statWatcherBinary,
	}
}

// statWatcherBinary checks the watcher binary the upload step uses.
func statWatcherBinary() error {
	if _, err := os.Stat(".demo/testorama"); err != nil {
		return fmt.Errorf("examples: .demo/testorama missing while the server is up — run `go build -o .demo/testorama ./cmd/testorama` once (the recipe builds it when it STARTS a server)")
	}
	return nil
}

// demoBase mirrors the justfile exactly:
// demo_base := env DEMO_BASE (default http://127.0.0.1) + ":" + env
// DEMO_PORT (default 8670).
func demoBase() string {
	host := os.Getenv("DEMO_BASE")
	if host == "" {
		host = "http://127.0.0.1"
	}
	port := os.Getenv("DEMO_PORT")
	if port == "" {
		port = "8670"
	}
	return host + ":" + port
}

// reportURL builds the report viewer link for a testrun id.
func reportURL(base, id string) string { return base + "/testruns/" + id + "/report/" }

// testrunURL builds the testrun page link.
func testrunURL(base, id string) string { return base + "/testruns/" + id }

// displayID renders a testrun id for humans: the entity prefix + the
// LAST 7 chars (the ULID display law); the full id rides the URLs.
func displayID(id string) string {
	if len(id) <= 7 {
		return "RUN-" + id
	}
	return "RUN-" + id[len(id)-7:]
}

// stateFile is the per-run persistence (append-only JSONL).
const stateFile = ".demo/dev-examples.jsonl"

// appendState persists one completed run (best-effort: a state write
// failure never kills a finished upload).
func appendState(rec runState) error {
	f, err := os.OpenFile(stateFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := jsonMarshal(rec)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return err
}

// examplesConfig is the fully-resolved examples invocation.
type examplesConfig struct {
	shape  examplesShape
	num    int64 // results count (huge) or the base seed (large)
	seed   int64 // the --seed flag value (0 = default for the shape)
	series string
	runs   int
	pass   []string // passthrough gen flags (after --; huge only)
}

// planExamples resolves flags+positionals into the config (pure — no
// effects; pinned by tests).
func planExamples(args []string, opts *commonOpts) (examplesConfig, []string, error) {
	fs := newFlagSet("dev examples")
	series := fs.StringP("series", "s", "", "series name: a stable test universe across runs (huge's generator)")
	runs := fs.IntP("runs", "r", 1, "number of sequential runs (each its own testrun + report link)")
	seed := fs.Int64("seed", 0, "PRNG seed (default: large 42 / huge 1)")
	rest, err := parseCommon(fs, "examples", args, opts)
	if err != nil {
		return examplesConfig{}, nil, err
	}
	if len(rest) == 0 {
		return examplesConfig{}, nil, usageErrf("examples: a shape is required (gallery | python | js | c | large | huge | clean)")
	}
	shapeName := rest[0]
	if nativeShapes[shapeName].name == "" && !delegateShapes[shapeName] {
		return examplesConfig{}, nil, usageErrf("examples: unknown shape %q (gallery | python | js | c | large | huge | clean)", shapeName)
	}
	if delegateShapes[shapeName] {
		if *runs != 1 || *series != "" || *seed != 0 || len(rest) > 1 {
			return examplesConfig{}, nil, usageErrf("examples: --series/--runs/--seed/positional apply to large | huge only (the native shapes)")
		}
		return examplesConfig{}, append([]string{"examples"}, rest...), nil
	}
	shape := nativeShapes[shapeName]
	cfg := examplesConfig{shape: shape, series: *series, runs: *runs, seed: *seed}
	if cfg.runs < 1 {
		return examplesConfig{}, nil, usageErrf("examples: --runs must be ≥ 1 (got %d)", cfg.runs)
	}
	positional := rest[1:]
	if len(positional) > 0 {
		n, err := parseLong(positional[0])
		if err != nil || n <= 0 {
			return examplesConfig{}, nil, usageErrf("examples: %q is not a positive number (huge: results count; large: seed)", positional[0])
		}
		if cfg.seed != 0 {
			// For large both spell the seed — refuse the ambiguity.
			if !shape.resultsArg {
				return examplesConfig{}, nil, usageErrf("examples: for large the positional IS the seed — pass either %q or --seed, not both", positional[0])
			}
		}
		cfg.num = n
		if !shape.resultsArg {
			cfg.seed = n // large: the positional IS the seed
		}
	} else {
		cfg.num = shape.defNum
	}
	if cfg.seed == 0 {
		cfg.seed = shape.defSeed
	}
	if len(positional) > 1 {
		cfg.pass = positional[1:]
		if shapeName != "huge" {
			return examplesConfig{}, nil, usageErrf("examples: gen-flag passthrough applies to huge only")
		}
	}
	return cfg, nil, nil
}

// seedForRun computes the effective seed of run k (1-based):
//   - huge + series: the series seed stays; -run k drives the churn
//     (the generator's model — ignored without -series).
//   - otherwise: seed + k - 1 (each run its own deterministic universe).
func (c examplesConfig) seedForRun(k int) int64 {
	if c.shape.name == "huge" && c.series != "" {
		return c.seed
	}
	return c.seed + int64(k) - 1
}

// genArgv builds the generator argv for run k (the loop's step 1).
func (c examplesConfig) genArgv(k int) []string {
	if c.shape.name == "huge" {
		// Mirrors `just _example-huge`: -results N -out DIR -force
		// -quiet [user flags]; series adds -series S -run k.
		argv := []string{"go", "run", "./examples/synthetic/gen",
			"-results", fmt.Sprintf("%d", c.num),
			"-out", c.shape.outDir, "-force", "-quiet",
			"-seed", fmt.Sprintf("%d", c.seedForRun(k))}
		if c.series != "" {
			argv = append(argv, "-series", c.series, "-run", fmt.Sprintf("%d", k))
		}
		return append(argv, c.pass...)
	}
	// large: generate.mjs --seed (S+k-1) — mirrors `just _example-large`.
	return []string{"node", "generate.mjs", "--seed", fmt.Sprintf("%d", c.seedForRun(k))}
}

// uploadArgv builds the watcher upload argv for run k's ref.
func (c examplesConfig) uploadArgv(base, ref string, k int) []string {
	title := c.titleForRun(k)
	return []string{"./.demo/testorama", "watch", "--once",
		"--api-url", base,
		"--project", c.shape.project,
		"--testrun-ref", ref,
		"--title", title,
		"--results-dir", c.shape.outDir,
		"--format", "json"}
}

// titleForRun is the upload title (justfile parity + the run suffix
// for multi-run series).
func (c examplesConfig) titleForRun(k int) string {
	var t string
	if c.shape.name == "huge" {
		t = fmt.Sprintf("Synthetic scale fixture (%d results)", c.num)
	} else {
		t = fmt.Sprintf("Large example suite (seed %d)", c.seedForRun(k))
	}
	if c.runs > 1 {
		t += fmt.Sprintf(" — run %d/%d", k, c.runs)
	}
	if c.series != "" {
		t += fmt.Sprintf(" (series %s)", c.series)
	}
	return t
}

// refForRun builds run k's testrun ref (justfile convention: the
// timestamped shape-key ref; the run index disambiguates a series).
func (c examplesConfig) refForRun(k int, now time.Time) string {
	key := fmt.Sprintf("%d", c.num)
	if c.shape.name == "large" {
		key = fmt.Sprintf("%d", c.seedForRun(k))
	}
	ref := fmt.Sprintf("%s-%s-%s", c.shape.name, key, now.Format("20060102150405"))
	if c.runs > 1 {
		ref += fmt.Sprintf("-r%d", k)
	}
	return ref
}

// runExamples is the `dev examples` command.
func runExamples(ctx context.Context, args []string) error {
	var opts commonOpts
	cfg, delegate, err := planExamples(args, &opts)
	if err != nil {
		return err
	}
	if delegate != nil {
		// gallery/python/js/c/clean: the recipe, unchanged.
		return (runRecipePlan{JustArgs: delegate}).run(ctx, opts, "examples")
	}
	return execExamples(ctx, cfg, opts, prodDeps())
}

// execExamples runs the native loop.
func execExamples(ctx context.Context, cfg examplesConfig, opts commonOpts, deps runDeps) error {
	// The native runner touches repo-root-relative paths: refuse to
	// half-run from a subdir.
	if err := requireRepoRoot(); err != nil {
		return err
	}

	base := deps.base()

	// Dry run: print the whole loop, run nothing.
	if opts.DryRun {
		fmt.Println("dev: dry run — would execute:")
		for k := 1; k <= cfg.runs; k++ {
			ref := cfg.refForRun(k, deps.now())
			fmt.Printf("  run %d/%d:\n", k, cfg.runs)
			gen := cfg.genArgv(k)
			if cfg.shape.name == "large" {
				fmt.Println("    " + fmtCommand(gen) + "   # in examples/demo/tests/large/")
			} else {
				fmt.Println("    " + fmtCommand(gen))
			}
			fmt.Println("    " + fmtCommand(cfg.uploadArgv(base, ref, k)))
		}
		if opts.JSON {
			return emitJSON(Result{OK: true, Command: "examples " + cfg.shape.name + " (dry-run)", Tail: []string{"dry-run"}})
		}
		return nil
	}

	// Ensure the demo server is up (idempotent healthz probe; the
	// recipe starts it when missing — and builds the watcher binary).
	if err := deps.ensure(ctx, base, opts); err != nil {
		return err
	}
	if err := deps.statWatcher(); err != nil {
		return err
	}
	// The per-run JSONL + the state file live under .demo/ (the demo
	// server's dir; created here so a healthy-but-foreign server still
	// works).
	if err := os.MkdirAll(".demo", 0o750); err != nil {
		return fmt.Errorf("examples: .demo: %w", err)
	}

	if !opts.Quiet && !opts.JSON {
		fmt.Printf("dev: examples %s — %d run(s) against %s (series=%q seed=%d%s)\n",
			cfg.shape.name, cfg.runs, base, cfg.series, cfg.seed, passNote(cfg.pass))
	}

	var records []RunRecord
	var links []string
	start := deps.now()
	for k := 1; k <= cfg.runs; k++ {
		rec := RunRecord{Run: k, Seed: cfg.seedForRun(k), OK: false}
		rec.Ref = cfg.refForRun(k, deps.now())

		// Step 1: generate (stream unless quiet/json), under the compile
		// budget: huge's generator is a `go run`, a compile (cap.go).
		gen := cfg.genArgv(k)
		if !opts.Quiet && !opts.JSON && k > 1 {
			fmt.Println()
		}
		genOpts := execOpts{Quiet: opts.Quiet, JSON: opts.JSON}
		if cfg.shape.name == "large" {
			genOpts.Dir = "examples/demo/tests/large"
		}
		genOpts = opts.compileCap().apply(genOpts)
		gres := deps.stream(ctx, gen, genOpts)
		if gres.ExitCode != 0 {
			rec.Error = fmt.Sprintf("generate failed (exit %d)", gres.ExitCode)
			records = append(records, rec)
			return examplesFailure(cfg, opts, records, links, start, deps, gres, rec)
		}
		rec.Files = countFiles(cfg.shape.outDir)

		// Step 2: upload (stdout captured to the per-run JSONL).
		jsonl := fmt.Sprintf(".demo/dev-examples-%s-r%d.jsonl", cfg.shape.name, k)
		uargv := cfg.uploadArgv(base, rec.Ref, k)
		ures := deps.stream(ctx, uargv, execOpts{Quiet: true, JSON: true, StdoutFile: jsonl})
		if ures.ExitCode != 0 {
			rec.Error = fmt.Sprintf("upload failed (exit %d)", ures.ExitCode)
			records = append(records, rec)
			return examplesFailure(cfg, opts, records, links, start, deps, ures, rec)
		}

		// Step 3: collect the per-run link.
		rec.TestRunID = scanJSONLField(jsonl, "testrunId")
		if rec.TestRunID == "" {
			rec.Error = "upload finished but no testrunId in " + jsonl
			records = append(records, rec)
			return examplesFailure(cfg, opts, records, links, start, deps, ures, rec)
		}
		rec.ReportURL = reportURL(base, rec.TestRunID)
		rec.OK = true
		records = append(records, rec)
		links = append(links, rec.ReportURL)
		_ = appendState(runState{
			TS: deps.now().Format(time.RFC3339), Shape: cfg.shape.name, Project: cfg.shape.project, Series: cfg.series,
			Run: k, Ref: rec.Ref, TestRunID: rec.TestRunID, ReportURL: rec.ReportURL,
			Files: rec.Files, Seed: rec.Seed,
		})
		if !opts.Quiet && !opts.JSON {
			fmt.Printf("dev: run %d/%d uploaded — %s (%s, %d files) → %s\n",
				k, cfg.runs, displayID(rec.TestRunID), rec.Ref, rec.Files, rec.ReportURL)
		}
	}

	if opts.JSON {
		return emitJSON(Result{
			OK: true, Command: examplesCommand(cfg), ExitCode: 0,
			DurationMS: durationMS(deps.now().Sub(start)),
			Links:      links, Runs: records,
		})
	}
	writeExamplesSummary(cfg, records, links, deps.now().Sub(start))
	return nil
}

// examplesFailure finalizes a failed run N: prior links kept, state
// already persisted per-run; exit carries the failed step's code.
func examplesFailure(cfg examplesConfig, opts commonOpts, records []RunRecord, links []string,
	start time.Time, deps runDeps, res execResult, rec RunRecord) error {
	if opts.JSON {
		return emitJSON(Result{
			OK: false, Command: examplesCommand(cfg), ExitCode: res.ExitCode,
			DurationMS: durationMS(deps.now().Sub(start)), Tail: res.Tail,
			Links: links, Runs: records,
		})
	}
	if opts.Quiet {
		printTail(osStdout(), "run "+itoa(rec.Run)+" "+rec.Error, res.Tail)
	}
	writeExamplesSummary(cfg, records, links, deps.now().Sub(start))
	code := res.ExitCode
	if code == 0 {
		code = 1
	}
	return &exitError{code: code, err: fmt.Errorf("run %d/%d: %s — %d prior link(s) kept (state: %s)",
		rec.Run, cfg.runs, rec.Error, len(links), stateFile)}
}

// examplesCommand renders the command line for the JSON envelope.
func examplesCommand(cfg examplesConfig) string {
	parts := []string{"examples", cfg.shape.name, fmt.Sprintf("%d", cfg.num)}
	if cfg.series != "" {
		parts = append(parts, "--series", cfg.series)
	}
	if cfg.runs > 1 {
		parts = append(parts, "--runs", itoa(cfg.runs))
	}
	return "dev " + strings.Join(parts, " ")
}

// writeExamplesSummary prints the summary table (the human surface).
func writeExamplesSummary(cfg examplesConfig, records []RunRecord, links []string, d time.Duration) {
	ok := 0
	for _, r := range records {
		if r.OK {
			ok++
		}
	}
	fmt.Printf("\nexamples: %s — %d/%d run(s) ok in %s (series=%q seed=%d)\n",
		cfg.shape.name, ok, cfg.runs, d.Round(time.Millisecond), cfg.series, cfg.seed)
	fmt.Printf("  %-4s %-34s %-12s %6s  %s\n", "run", "ref", "testrun", "files", "report")
	for _, r := range records {
		id := r.TestRunID
		if id != "" {
			id = displayID(id)
		} else {
			id = "—"
		}
		status := ""
		if !r.OK {
			status = "  FAILED: " + r.Error
		}
		fmt.Printf("  %-4d %-34s %-12s %6s  %s%s\n", r.Run, r.Ref, id, itoaOrDash(r.Files), r.ReportURL, status)
	}
	if len(links) > 0 {
		fmt.Println("links:")
		for _, l := range links {
			fmt.Println("  " + l)
		}
	}
	if ok < cfg.runs {
		fmt.Printf("resumable: completed runs are in %s — rerun the same command to continue the series\n", stateFile)
	}
}

// ensureDemoServer starts the demo server when the base URL is not
// answering (native healthz probe = the reuse half of just demo serve;
// the recipe itself does the starting AND the binary build).
func ensureDemoServer(ctx context.Context, base string, opts commonOpts) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/healthz", nil)
	if err == nil {
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				if !opts.Quiet && !opts.JSON {
					fmt.Printf("dev: demo server already up at %s\n", base)
				}
				return nil
			}
		}
	}
	if !opts.Quiet && !opts.JSON {
		fmt.Println("dev: no server at " + base + " — starting it (just demo serve)")
	}
	return (runRecipePlan{JustArgs: []string{"demo", "serve"}}).run(ctx, opts, "demo serve")
}

// requireRepoRoot refuses to run the native paths from a subdir (the
// recipes all assume the repo root; just would find the justfile but
// our relative paths would silently target the wrong place).
func requireRepoRoot() error {
	for _, f := range []string{"justfile", "go.mod", "examples"} {
		if _, err := os.Stat(f); err != nil {
			return fmt.Errorf("dev: run from the repo root (%s not found in %s)", f, mustWd())
		}
	}
	return nil
}

func mustWd() string {
	wd, err := os.Getwd()
	if err != nil {
		return "?"
	}
	return wd
}

// countFiles counts the files in a results dir (the justfile's
// `find | wc -l` parity).
func countFiles(dir string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return n
}

func itoaOrDash(n int) string {
	if n == 0 {
		return "—"
	}
	return itoa(n)
}

func passNote(pass []string) string {
	if len(pass) == 0 {
		return ""
	}
	return ", passthrough: " + strings.Join(pass, " ")
}

// parseLong parses a positive base-10 int64.
func parseLong(s string) (int64, error) {
	var n int64
	if s == "" {
		return 0, fmt.Errorf("empty")
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, fmt.Errorf("not a number: %q", s)
		}
		n = n*10 + int64(c-'0')
		if n > 1<<40 {
			return 0, fmt.Errorf("too large: %q", s)
		}
	}
	return n, nil
}

// jsonMarshal is json.Marshal (named to keep this file's import
// surface explicit).
func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }
