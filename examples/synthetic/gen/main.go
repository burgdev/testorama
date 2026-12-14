// Command gen is the synthetic scale fixture: it emits an Allure2-results
// directory shaped like a real large CI run — thousands of results, deep
// hierarchy, setup/teardown stages, metrics and descriptions, mixed
// small/medium/large attachments with a controlled duplicate fraction, and
// retry chains — fast enough that the default ~1 GB run generates in well
// under a minute on a laptop.
//
// Design laws (openspec/changes/add-synthetic-generator):
//
//   - SEEDED: one PRNG drives every draw, so the same seed + flags
//     reproduce the run byte-for-byte (reruns verify dedup behavior
//     without noise).
//   - STREAMING: files are written as they are minted; memory stays
//     bounded by a few shared pattern buffers no matter the run size.
//   - PATTERN BYTES: binary attachments come from seeded pattern
//     buffers tiled with per-image rotations — no crypto, no per-pixel
//     work; the whole 1 GB is memcpy-speed.
//   - CLONE-SKIP: retry attempts share historyId but never
//     (start, stop) — identical historyId+start+stop is the storage
//     clone identity, and a fixture must never emit clones.
//
// Stdlib only. Vocabulary: testrun / testcase / result.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// version is stamped into executor.json context (fixture provenance).
const version = "1.0.0"

// config is the resolved flag set plus the derived run identity. Every
// field is deterministic given (seed, series, run, flags) — no
// wall-clock reads.
type config struct {
	out        string
	force      bool
	quiet      bool
	seed       int64
	series     string
	run        int
	churn      float64
	results    int
	failrate   float64
	skiprate   float64
	serials    int
	platforms  []string
	dupfrac    float64
	retries    int
	budget     int64
	imageEvery int
	videoEvery int
	start      int64 // unix ms; 0 = derived from the seed (deterministic)
}

func main() {
	cfg := &config{}
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	fs.StringVar(&cfg.out, "out", "synthetic-results", "output directory (created; must be empty unless -force)")
	fs.BoolVar(&cfg.force, "force", false, "remove an existing -out directory before generating")
	fs.BoolVar(&cfg.quiet, "quiet", false, "suppress the summary (exit code still reports success)")
	fs.Int64Var(&cfg.seed, "seed", 1, "PRNG seed: same seed + flags reproduce the run byte-for-byte")
	fs.StringVar(&cfg.series, "series", "", "series name: fixes a stable test universe (same tests, recurring defects, stable flaky population) across -run indices; empty = a standalone run")
	fs.IntVar(&cfg.run, "run", 1, "run index within the series (drives churn, flaky luck, the run clock; ignored without -series)")
	fs.Float64Var(&cfg.churn, "churn", 0.015, "per-run churn: fraction of the remaining pool flipping to failing (new defects) — most heal next run")
	fs.IntVar(&cfg.results, "results", 4000, "logical test cases (retry attempts add result files); any N — the budget holds the bytes")
	fs.Float64Var(&cfg.failrate, "failrate", 0.12, "AROUND-target for the failed+broken fraction, band 0..0.20 (a stable core set fails most runs; churn adds and heals a few)")
	fs.Float64Var(&cfg.skiprate, "skiprate", 0.03, "AROUND-target for the skipped fraction, band 0..0.05 (a stable structural skip set)")
	fs.IntVar(&cfg.serials, "serials", 8, "size of the serial-number pool (the run draws one, constant per run)")
	platforms := fs.String("platforms", "linux,darwin,windows", "comma-separated platform pool (the run draws one, constant per run)")
	fs.Float64Var(&cfg.dupfrac, "dupfrac", 0.10, "fraction of image attachments reusing a base image (byte-identical files, distinct names)")
	fs.IntVar(&cfg.retries, "retries", 0, "max retry chain length in attempts, 0..3 (flaky tests retry UNTIL PASS or exhaust K)")
	fs.Int64Var(&cfg.budget, "budget", defaultBudget, "attachment byte budget (heavy media thins out as -results grows; 0 = uncapped)")
	fs.IntVar(&cfg.imageEvery, "image-every", 7, "one medium image (100KB..5MB) per Nth case; 0 = off")
	fs.IntVar(&cfg.videoEvery, "video-every", 500, "one large video (10..80MB) per Nth case; 0 = off")
	fs.Int64Var(&cfg.start, "start", 0, "run start, unix milliseconds (default: derived from the seed — deterministic; series runs sit 6h apart)")
	fs.Usage = func() {
		_, _ = fmt.Fprintf(fs.Output(), "usage: gen [flags]\n\n"+
			"gen writes an Allure2-results fixture. Examples:\n"+
			"  go run ./examples/synthetic/gen                       # 4000 results, ~1GB, seed 1\n"+
			"  go run ./examples/synthetic/gen -results 200 -retries 3 -seed 7 -out small\n"+
			"  go run ./examples/synthetic/gen -image-every 0 -video-every 0 -results 4000  # JSON-only\n\n"+
			"flags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	cfg.platforms = splitList(*platforms)
	if err := validate(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "gen: %v\n", err)
		os.Exit(2)
	}
	if err := run(cfg, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "gen: %v\n", err)
		os.Exit(1)
	}
}

func splitList(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func validate(cfg *config) error {
	switch {
	case cfg.results < 1:
		return fmt.Errorf("-results must be >= 1")
	case cfg.failrate < 0 || cfg.failrate > 0.20:
		return fmt.Errorf("-failrate %g outside the 0..0.20 band", cfg.failrate)
	case cfg.skiprate < 0 || cfg.skiprate > 0.05:
		return fmt.Errorf("-skiprate %g outside the 0..0.05 band", cfg.skiprate)
	case cfg.serials < 1:
		return fmt.Errorf("-serials must be >= 1")
	case len(cfg.platforms) < 1:
		return fmt.Errorf("-platforms needs at least one value")
	case cfg.dupfrac < 0 || cfg.dupfrac > 1:
		return fmt.Errorf("-dupfrac %g outside 0..1", cfg.dupfrac)
	case cfg.retries < 0 || cfg.retries > 3:
		return fmt.Errorf("-retries %d outside 0..3", cfg.retries)
	case cfg.churn < 0 || cfg.churn > 0.2:
		return fmt.Errorf("-churn %g outside 0..0.2", cfg.churn)
	case cfg.budget < 0:
		return fmt.Errorf("-budget must be >= 0 (0 = uncapped)")
	case cfg.run < 1:
		return fmt.Errorf("-run must be >= 1")
	case cfg.imageEvery < 0 || cfg.videoEvery < 0:
		return fmt.Errorf("-image-every / -video-every must be >= 0 (0 = off)")
	}
	return nil
}

// run generates the fixture into cfg.out and prints the summary unless
// quiet. It is the library seam the unit tests drive.
func run(cfg *config, stdout io.Writer) error {
	begin := time.Now()
	dir, err := prepDir(cfg)
	if err != nil {
		return err
	}
	sum, err := generate(cfg, dir)
	if err != nil {
		return err
	}
	sum.wall = time.Since(begin)
	if !cfg.quiet {
		printSummary(stdout, cfg, sum)
	}
	return nil
}

// prepDir creates the output dir. -force wipes a prior fixture ONLY:
// a target holding executor.json or a *-result.json (or an empty /
// absent one) may be removed — anything else (a random non-empty
// directory, the home dir, /) is refused.
func prepDir(cfg *config) (string, error) {
	if cfg.force {
		if err := checkForceTarget(cfg.out); err != nil {
			return "", err
		}
		if err := os.RemoveAll(cfg.out); err != nil {
			return "", fmt.Errorf("force-remove %s: %w", cfg.out, err)
		}
	}
	if err := os.MkdirAll(cfg.out, 0o750); err != nil {
		return "", fmt.Errorf("create %s: %w", cfg.out, err)
	}
	entries, err := os.ReadDir(cfg.out)
	if err != nil {
		return "", err
	}
	if len(entries) > 0 {
		return "", fmt.Errorf("%s is not empty (use -force or a fresh -out)", cfg.out)
	}
	return cfg.out, nil
}

// checkForceTarget refuses to wipe anything that does not look like a
// prior fixture run.
func checkForceTarget(dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("-force: resolve %s: %w", dir, err)
	}
	if abs == string(filepath.Separator) {
		return fmt.Errorf("-force refuses to wipe %s", abs)
	}
	if home, herr := os.UserHomeDir(); herr == nil {
		if hAbs, aerr := filepath.Abs(home); aerr == nil && hAbs == abs {
			return fmt.Errorf("-force refuses to wipe the home directory %s", abs)
		}
	}
	info, serr := os.Stat(dir)
	if serr != nil || !info.IsDir() {
		return nil // absent or a file: RemoveAll is a no-op or a plain unlink
	}
	entries, rerr := os.ReadDir(dir)
	if rerr != nil {
		return fmt.Errorf("-force: read %s: %w", dir, rerr)
	}
	if len(entries) == 0 {
		return nil // empty dir: safe
	}
	for _, e := range entries {
		if e.Name() == "executor.json" || strings.HasSuffix(e.Name(), "-result.json") {
			return nil // looks like a prior fixture
		}
	}
	return fmt.Errorf("-force refuses %s: not empty and not a prior fixture (no executor.json / *-result.json)", dir)
}

func printSummary(w io.Writer, cfg *config, s *summary) {
	for _, line := range summaryLines(cfg, s) {
		_, _ = fmt.Fprintln(w, line)
	}
}

// summaryLines renders the human summary (one line per entry).
func summaryLines(cfg *config, s *summary) []string {
	lines := []string{
		fmt.Sprintf("gen: seed %d, series %s run %d → %s", cfg.seed, seriesName(cfg), cfg.run, cfg.out),
		fmt.Sprintf("  results: %d files (%d logical cases, %d retry attempts)",
			s.passed+s.failed+s.broken+s.skipped, cfg.results, s.attempts),
		fmt.Sprintf("  statuses: %d passed, %d failed, %d broken, %d skipped (fail band %.0f%%, skip %.0f%%)",
			s.passed, s.failed, s.broken, s.skipped, 100*cfg.failrate, 100*cfg.skiprate),
		fmt.Sprintf("  retries: %d chains (%d passed within K, %d exhausted)", s.chains, s.chainsPassed, s.chainsExhausted),
	}
	if cfg.series != "" {
		lines = append(lines, fmt.Sprintf("  continuity: %d previously-failing tests healed this run", s.healed))
	}
	lines = append(lines,
		fmt.Sprintf("  attachments: %d files, %d distinct contents (dup fraction %.1f%%)",
			s.attFiles, s.attDistinct, 100*s.dupActual()),
		fmt.Sprintf("    logs %d · metrics %d · images %d (%d dup) · videos %d",
			s.logs, s.metrics, s.images, s.imageDups, s.videos),
		fmt.Sprintf("  total: %s in %s (%.0f MB/s)",
			humanBytes(s.bytes), s.wall.Round(time.Millisecond),
			float64(s.bytes)/(1<<20)/s.wall.Seconds()))
	return lines
}

// seriesName is the display series (standalone when unset).
func seriesName(cfg *config) string {
	if cfg.series == "" {
		return "standalone"
	}
	return cfg.series
}

// humanBytes renders a byte count in binary units.
func humanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.2f GiB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}
