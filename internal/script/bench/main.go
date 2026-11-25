package main

// main.go — the measurement harness (add-js-detector-runtime, task 1,
// the spike). The measurements the spec names, over the named corpus
// (the generator corpus derived from the frozen normalizer fixtures'
// shapes), with the reference detector script:
//
//   - results/s/core (one worker lane = one core's lane)
//   - p99 per 500-result batch
//   - the fresh-context-per-call cost
//   - THE PURITY-SETTLING COMPARISON: re-parsing 64KB of code per
//     result vs cached bytecode JS_ReadObject vs a frozen globalThis
//
// Arms (script = the reference script padded to 64KB, the code cap):
//   A fresh-ctx-source     one instance, fresh JSContext per result,
//                          source re-parsed per result
//   B fresh-ctx-bytecode   one instance, fresh JSContext per result,
//                          cached bytecode per context
//   C frozen-global        one instance, one JSContext, frozen
//                          globalThis, key() per result
//   D fresh-inst-bytecode  fresh module INSTANCE per result + bytecode
//   E fresh-inst-source    fresh module INSTANCE per result + re-parse
//   R ref-ctx-bytecode     arm B with the natural-size reference
//                          script (the realistic detector size)
//
// The interrupt budget is always on (env.should_interrupt is polled
// by the interpreter and the regex engine); with a generous budget it
// never trips in the bench — its cost is measured, not its kill.

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sort"
	"strings"
	"time"
)

const (
	corpusDefault  = 50000
	warmupDefault  = 2000
	batchSize      = 500
	paddedTarget   = 64 << 10 // the code cap: 64KB
	determinismN   = 1000
	reportFloorRps = 200.0 // provisional floor: results/s/core
	reportFloorP99 = 250.0 // the firm budget law: ms per 500-batch
)

type ArmResult struct {
	Name          string
	CorpusSize    int
	ResultsPerSec float64
	MeanUs        float64
	P50BatchMs    float64
	P99BatchMs    float64
	MaxBatchMs    float64
	Errors        int
	DistinctKeys  int
}

func main() {
	n := flag.Int("n", corpusDefault, "corpus size (results)")
	warmup := flag.Int("warmup", warmupDefault, "warmup results before timing")
	mode := flag.String("mode", "compiler", "wazero engine: compiler | interpreter | both")
	skipParallel := flag.Bool("skip-parallel", false, "skip the 4-worker pool check")
	probeCycles := flag.Int("probe", 0, "eval-cycle probe: N cycles of CtxNew→CtxEval→CtxFree, no calls")
	armFilter := flag.String("arm", "", "run only arms whose name contains this substring")
	slowN := flag.Int("slowN", 1000, "corpus slice for the slow comparison arms (A/E re-parse, interpreter)")
	slowWarmup := flag.Int("slowWarmup", 100, "warmup for the slow comparison arms")
	// -record writes the cross-engine GOLDEN for the production runtime's
	// oracle (add-js-detector-runtime task 2/3): the first N corpus results
	// and the goja fresh-runtime arm's keys over them, byte-for-byte as the
	// spike's in-process engine computed them (no purity layer, no step
	// instrumentation). The runtime's test replays the same inputs and
	// asserts the same keys — the pipeline must not perturb an answer.
	record := flag.String("record", "", "write the goja golden (first N corpus results + keys) to this file and exit")
	recordN := flag.Int("recordN", 1000, "results to record")
	flag.Parse()

	ctx := context.Background()

	wasmPath, err := findWasm()
	if err != nil {
		fatal(err)
	}
	wasm, err := os.ReadFile(wasmPath)
	if err != nil {
		fatal(fmt.Errorf("read %s: %w", wasmPath, err))
	}
	refSrc, err := os.ReadFile("reference.js")
	if err != nil {
		// allow repo-root invocations too
		refSrc, err = os.ReadFile("internal/script/bench/reference.js")
		if err != nil {
			fatal(fmt.Errorf("read reference.js: %w", err))
		}
	}
	padded := padScript(string(refSrc), paddedTarget)

	// The eval-cycle probe: no CallKey, no arg — isolates the
	// context cycle (CtxNew → CtxEval → CtxFree).
	if *probeCycles > 0 {
		probeEvalCycle(ctx, wasm, padded, *probeCycles)
		return
	}

	corpus, groups, err := generateCorpus(*n)
	if err != nil {
		fatal(err)
	}
	totalBytes := 0
	for _, c := range corpus {
		totalBytes += len(c)
	}
	fmt.Printf("bench-js: corpus %d results (%d bytes, avg %d, %d fixture groups, seed %d)\n",
		len(corpus), totalBytes, totalBytes/len(corpus), len(groups), corpusSeed)
	fmt.Printf("bench-js: script reference %d bytes, padded %d bytes (the code cap)\n\n", len(refSrc), len(padded))

	modes := []string{*mode}
	if *mode == "both" {
		modes = []string{"compiler", "interpreter"}
	}
	var all []ArmResult
	var detAll = map[string][]string{}
	for _, m := range modes {
		fmt.Printf("=== wazero %s mode ===\n", m)
		interpreter := m == "interpreter"
		res, det, err := runArms(ctx, wasm, string(refSrc), padded, corpus, *warmup, interpreter, *armFilter, *slowN, *slowWarmup)
		if err != nil {
			fatal(err)
		}
		for k, v := range det {
			detAll[k+"/"+m] = v
		}
		all = append(all, res...)
		printArms(res, det)
	}

	// The goja fallback's numbers (the miss path's evidence): the
	// same corpus, the same reference script — fresh-runtime (the
	// fallback's per-result isolation shape) and one-runtime (the
	// in-process bound).
	if *armFilter == "" || strings.Contains("goja", *armFilter) {
		fmt.Println("=== goja (the fallback engine, in-process) ===")
		for _, g := range []struct {
			name  string
			fresh bool
		}{
			{"G goja-fresh-ref", true},
			{"H goja-frozen-ref", false},
		} {
			fmt.Printf("-- arm %s (script %d bytes)\n", g.name, len(refSrc))
			r, keys, err := runGojaArm(string(refSrc), corpus, *warmup, g.fresh)
			if err != nil {
				fatal(fmt.Errorf("arm %s: %w", g.name, err))
			}
			r.CorpusSize = len(corpus)
			r.Name = g.name + " (goja)"
			detAll[g.name] = keys
			all = append(all, r)
			printArms([]ArmResult{r}, nil)
		}
		// The golden export (the production runtime's cross-engine
		// oracle reads it back: same inputs, same keys).
		if *record != "" {
			if err := writeGojaGolden(*record, corpus, detAll["G goja-fresh-ref"], *recordN); err != nil {
				fatal(err)
			}
			fmt.Printf("recorded goja golden: %d results -> %s\n", *recordN, *record)
		}
		// Cross-ENGINE determinism: goja's keys must equal quickjs's
		// on the first 1000 (same script, same corpus).
		q := detAll["R ref-ctx-bytecode/compiler"]
		gk := detAll["H goja-frozen-ref"]
		if q != nil && gk != nil {
			bad := 0
			for i := 0; i < determinismN && i < len(q) && i < len(gk); i++ {
				if q[i] != gk[i] {
					bad++
				}
			}
			if bad > 0 {
				fmt.Printf("CROSS-ENGINE MISMATCH: %d of %d\n", bad, min(len(q), len(gk)))
				fatal(fmt.Errorf("goja and quickjs disagree on %d keys", bad))
			}
			fmt.Println("cross-engine determinism: goja == quickjs on the first 1000 results: PASS")
		}
	}

	// The pool shape check (task 3's default min(4, GOMAXPROCS)):
	// the chosen arm under 4 concurrent worker lanes.
	if !*skipParallel {
		fmt.Printf("\n=== 4-worker pool check (fresh-ctx-bytecode, %s) ===\n", modes[0])
		rps, err := runPool(ctx, wasm, padded, corpus, 4, modes[0] == "interpreter")
		if err != nil {
			fatal(err)
		}
		fmt.Printf("pool: 4 lanes total %.0f results/s → %.0f results/s/core (parallel efficiency %.0f%%)\n",
			rps, rps/4, 100*rps/4/lookupRps(all, "fresh-ctx-bytecode", modes[0]))
	}

	fmt.Println()
	printMachine(wasm)
	printFloor(all)
}

// runArms executes the measurement arms. The interpreter mode runs
// only the decision arms (B/C — the purity comparison — plus D for
// the instantiation cost); the compiler mode runs all.
func runArms(ctx context.Context, wasm []byte, refSrc, padded string, corpus []string, warmup int, interpreter bool, armFilter string, slowN, slowWarmup int) ([]ArmResult, map[string][]string, error) {
	type arm struct {
		name     string
		script   string
		instance bool // fresh module instance per result
		source   bool // re-parse source per result (else cached bytecode)
		frozen   bool // frozen globalThis, one context
		slow     bool // the bounded comparison slice, not the full corpus
	}
	arms := []arm{
		{name: "A fresh-ctx-source", script: padded, source: true, slow: true},
		{name: "B fresh-ctx-bytecode", script: padded},
		{name: "C frozen-global", script: padded, frozen: true},
		{name: "D fresh-inst-bytecode", script: padded, instance: true},
		{name: "E fresh-inst-source", script: padded, instance: true, source: true, slow: true},
		{name: "R ref-ctx-bytecode", script: refSrc},
	}
	if interpreter {
		// The interpreter runs only the decision arms (B/C/D) — the
		// 64KB re-parse arms (A/E) under the interpreter add no decision
		// data (the parse cost is a compiler-mode number).
		arms = []arm{arms[1], arms[2], arms[3]}
	}

	det := map[string][]string{}
	var out []ArmResult
	for _, a := range arms {
		if armFilter != "" && !strings.Contains(a.name, armFilter) {
			continue
		}
		// The bounded slice: slow arms (64KB re-parse) and every
		// interpreter run measure the per-call cost on a corpus PREFIX;
		// the floor-decision arms run the full corpus. The determinism
		// keys always come from the first determinismN results, so the
		// cross-arm comparison stays valid.
		armCorpus := corpus
		armWarmup := warmup
		if a.slow || interpreter {
			armCorpus = corpus[:min(slowN, len(corpus))]
			armWarmup = min(slowWarmup, slowN)
		}
		fmt.Printf("-- arm %s (script %d bytes, corpus %d)\n", a.name, len(a.script), len(armCorpus))
		r, keys, err := runArm(ctx, wasm, a.script, armCorpus, armWarmup, interpreter, a.instance, a.source, a.frozen)
		if err != nil {
			return nil, nil, fmt.Errorf("arm %s: %w", a.name, err)
		}
		r.CorpusSize = len(armCorpus)
		tag := "compiler"
		if interpreter {
			tag = "interp"
		}
		r.Name = fmt.Sprintf("%s (%s)", a.name, tag)
		det[a.name] = keys
		out = append(out, r)
	}

	// The determinism cross-check: source, bytecode and frozen arms
	// must agree byte-for-byte on the first N results (skipped when a
	// filter ran a single arm).
	if det["A fresh-ctx-source"] != nil && det["B fresh-ctx-bytecode"] != nil && det["C frozen-global"] != nil {
		if d := crossCheck(det); len(d) > 0 {
			fmt.Printf("DETERMINISM MISMATCH: %v\n", d)
			return nil, nil, fmt.Errorf("purity arms disagree: %d mismatches", len(d))
		}
	}
	return out, det, nil
}

// runArm drives one arm over the corpus (one worker lane, one core).
func runArm(ctx context.Context, wasm []byte, script string, corpus []string, warmup int, interpreter, freshInstance, source, frozen bool) (ArmResult, []string, error) {
	eng, err := NewEngine(ctx, interpreter, wasm)
	if err != nil {
		return ArmResult{}, nil, err
	}
	defer eng.Close(ctx)

	// Cached bytecode (compiled once — the parse-once arm input).
	var bytecode []byte
	if !source {
		inst, err := eng.NewInstance(ctx)
		if err != nil {
			return ArmResult{}, nil, err
		}
		slot, err := inst.CtxNew(ctx)
		if err != nil {
			inst.Close(ctx)
			return ArmResult{}, nil, err
		}
		bytecode, err = inst.CtxCompile(ctx, slot, script)
		if err != nil {
			inst.Close(ctx)
			return ArmResult{}, nil, err
		}
		inst.CtxFree(ctx, slot)
		inst.Close(ctx)
	}

	var inst *Instance
	var slot int32
	if !freshInstance {
		inst, err = eng.NewInstance(ctx)
		if err != nil {
			return ArmResult{}, nil, err
		}
		defer inst.Close(ctx)
		if frozen {
			slot, err = inst.CtxNew(ctx)
			if err != nil {
				return ArmResult{}, nil, err
			}
			if err = inst.CtxEval(ctx, slot, script); err != nil {
				return ArmResult{}, nil, err
			}
			if err = inst.CtxFreeze(ctx, slot); err != nil {
				return ArmResult{}, nil, err
			}
		}
	}

	call := func(i int) (string, error) {
		if freshInstance {
			in, err := eng.NewInstance(ctx)
			if err != nil {
				return "", err
			}
			s, err := in.CtxNew(ctx)
			if err != nil {
				in.Close(ctx)
				return "", err
			}
			var evalErr error
			if source {
				evalErr = in.CtxEval(ctx, s, script)
			} else {
				evalErr = in.CtxEvalBytecode(ctx, s, bytecode)
			}
			if evalErr != nil {
				in.Close(ctx)
				return "", evalErr
			}
			k, cerr := in.CallKey(ctx, s, "key", corpus[i])
			in.CtxFree(ctx, s)
			in.Close(ctx)
			return k, cerr
		}
		if !frozen {
			s, err := inst.CtxNew(ctx)
			if err != nil {
				return "", err
			}
			var evalErr error
			if source {
				evalErr = inst.CtxEval(ctx, s, script)
			} else {
				evalErr = inst.CtxEvalBytecode(ctx, s, bytecode)
			}
			if evalErr != nil {
				inst.CtxFree(ctx, s)
				return "", evalErr
			}
			k, cerr := inst.CallKey(ctx, s, "key", corpus[i])
			inst.CtxFree(ctx, s)
			return k, cerr
		}
		return inst.CallKey(ctx, slot, "key", corpus[i])
	}

	// The determinism keys: the FIRST determinismN results of the
	// corpus, collected across warmup AND the timed section (every
	// arm's keys then cover identical corpus positions regardless of
	// its warmup boundary).
	keys := make([]string, 0, determinismN)
	for i := 0; i < warmup && i < len(corpus); i++ {
		k, err := call(i)
		if err != nil {
			return ArmResult{}, nil, fmt.Errorf("warmup[%d]: %w", i, err)
		}
		if i < determinismN {
			keys = append(keys, k)
		}
	}

	var r ArmResult
	keySet := map[string]bool{}
	start := time.Now()
	var batchMs []float64
	nTimed := len(corpus) - min(warmup, len(corpus))
	for base := warmup; base < len(corpus); base += batchSize {
		end := min(base+batchSize, len(corpus))
		bStart := time.Now()
		for i := base; i < end; i++ {
			k, err := call(i)
			if err != nil {
				r.Errors++
				if r.Errors <= 3 {
					fmt.Printf("  error[%d]: %v\n", i, err)
				}
				continue
			}
			if len(keys) < determinismN {
				keys = append(keys, k)
			}
			keySet[k] = true
		}
		batchMs = append(batchMs, float64(time.Since(bStart).Microseconds())/1000.0)
	}
	elapsed := time.Since(start)
	r.ResultsPerSec = float64(nTimed) / elapsed.Seconds()
	r.MeanUs = float64(elapsed.Microseconds()) / float64(nTimed)
	r.DistinctKeys = len(keySet)
	sort.Float64s(batchMs)
	r.P50BatchMs = pick(batchMs, 0.50)
	r.P99BatchMs = pick(batchMs, 0.99)
	r.MaxBatchMs = batchMs[len(batchMs)-1]
	r.Errors += 0
	// warmup errors are fatal above; timed errors count
	return r, keys, nil
}

// runPool runs the fresh-ctx-bytecode shape under k concurrent lanes
// (each its own Engine — the pool's isolation shape).
func runPool(ctx context.Context, wasm []byte, script string, corpus []string, lanes int, interpreter bool) (float64, error) {
	type laneRes struct {
		n   int
		err error
	}
	ch := make(chan laneRes, lanes)
	per := (len(corpus) + lanes - 1) / lanes
	start := time.Now()
	for l := 0; l < lanes; l++ {
		go func(l int) {
			eng, err := NewEngine(ctx, interpreter, wasm)
			if err != nil {
				ch <- laneRes{err: err}
				return
			}
			defer eng.Close(ctx)
			inst, err := eng.NewInstance(ctx)
			if err != nil {
				ch <- laneRes{err: err}
				return
			}
			defer inst.Close(ctx)
			// bytecode compiled per lane
			slot, err := inst.CtxNew(ctx)
			if err != nil {
				ch <- laneRes{err: err}
				return
			}
			bc, err := inst.CtxCompile(ctx, slot, script)
			if err != nil {
				ch <- laneRes{err: err}
				return
			}
			inst.CtxFree(ctx, slot)
			lo, hi := l*per, min((l+1)*per, len(corpus))
			var errs int
			for i := lo; i < hi; i++ {
				s, err := inst.CtxNew(ctx)
				if err != nil {
					errs++
					continue
				}
				if err = inst.CtxEvalBytecode(ctx, s, bc); err != nil {
					errs++
					continue
				}
				if _, err = inst.CallKey(ctx, s, "key", corpus[i]); err != nil {
					errs++
				}
				inst.CtxFree(ctx, s)
			}
			ch <- laneRes{n: hi - lo - errs, err: nil}
		}(l)
	}
	total := 0
	for l := 0; l < lanes; l++ {
		res := <-ch
		if res.err != nil {
			return 0, res.err
		}
		total += res.n
	}
	return float64(total) / time.Since(start).Seconds(), nil
}

func crossCheck(det map[string][]string) []int {
	a := det["A fresh-ctx-source"]
	b := det["B fresh-ctx-bytecode"]
	c := det["C frozen-global"]
	n := min(min(len(a), len(b)), len(c))
	if n < 500 { // the slow-slice arms must still cover 500 results
		return []int{0}
	}
	var bad []int
	for i := 0; i < n; i++ {
		if a[i] != b[i] || b[i] != c[i] {
			bad = append(bad, i)
		}
	}
	return bad
}

func pick(sorted []float64, q float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)) * q)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func lookupRps(all []ArmResult, arm, mode string) float64 {
	// arm names carry their letter prefix ("B fresh-ctx-bytecode")
	want := fmt.Sprintf("%s (%s)", arm, mode)
	for _, r := range all {
		if strings.HasSuffix(r.Name, want) {
			return r.ResultsPerSec
		}
	}
	return 1
}

func printArms(res []ArmResult, det map[string][]string) {
	fmt.Printf("%-28s %5s %10s %9s %10s %10s %10s %6s\n", "arm", "N", "results/s", "µs/res", "p50/batch", "p99/batch", "max/batch", "keys")
	for _, r := range res {
		fmt.Printf("%-28s %5d %10.0f %9.1f %9.1fms %9.1fms %9.1fms %6d\n",
			r.Name, r.CorpusSize, r.ResultsPerSec, r.MeanUs, r.P50BatchMs, r.P99BatchMs, r.MaxBatchMs, r.DistinctKeys)
	}
	if len(det["A fresh-ctx-source"]) > 0 {
		fmt.Println("determinism: source == bytecode == frozen on the first 1000 results: PASS")
	}
	fmt.Println()
}

func printMachine(wasm []byte) {
	cpu := "unknown"
	if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "model name") {
				cpu = strings.TrimSpace(strings.SplitN(line, ":", 2)[1])
				break
			}
		}
	}
	sum := sha256Hex(wasm)
	fmt.Printf("machine: %s | %d cores | %s | wazero %s\n", cpu, runtime.NumCPU(), runtime.Version(), wazeroVersion())
	fmt.Printf("engine:  quickjs-ng.wasm sha256 %s (size %d)\n", sum[:16]+"…", len(wasm))
}

func printFloor(all []ArmResult) {
	fmt.Printf("floor:   p99 ≤ %.0fms per 500-batch AND ≥ %.0f results/s/core\n\n", reportFloorP99, reportFloorRps)
	for _, r := range all {
		verdict := "MISS"
		if r.P99BatchMs <= reportFloorP99 && r.ResultsPerSec >= reportFloorRps {
			verdict = "HOLD"
		}
		fmt.Printf("  %-28s p99 %7.1fms  %8.0f results/s/core  → %s\n", r.Name, r.P99BatchMs, r.ResultsPerSec, verdict)
	}
}

// gojaGoldenMagic prefixes the recorded golden ("Testorama JS Golden").
const gojaGoldenMagic = "TJSG0001"

// writeGojaGolden gzips a file holding the first n corpus results and
// the goja fresh-runtime arm's keys: magic, u32 count, then per record
// u32 len + input bytes, u32 len + key bytes (big-endian). The
// production runtime's oracle (internal/script/golden_test.go) reads
// it back: regenerate with
//
//	just bench-js -n 1000 -warmup 0 -arm goja -skip-parallel \
//	  -record ../testdata/goja_golden.bin.gz
func writeGojaGolden(path string, corpus, keys []string, n int) error {
	n = min(n, min(len(corpus), len(keys)))
	var b bytes.Buffer
	b.WriteString(gojaGoldenMagic)
	_ = binary.Write(&b, binary.BigEndian, uint32(n))
	for i := 0; i < n; i++ {
		for _, s := range []string{corpus[i], keys[i]} {
			_ = binary.Write(&b, binary.BigEndian, uint32(len(s)))
			b.WriteString(s)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("write golden %s: %w", path, err)
	}
	defer f.Close()
	zw, _ := gzip.NewWriterLevel(f, gzip.BestCompression)
	if _, err := zw.Write(b.Bytes()); err != nil {
		return fmt.Errorf("write golden %s: %w", path, err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("write golden %s: %w", path, err)
	}
	return nil
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "bench-js: %v\n", err)
	os.Exit(1)
}

// probeEvalCycle isolates the context cycle: N rounds of CtxNew ->
// CtxEval (the 64KB script) -> CtxFree on ONE instance, no calls.
func probeEvalCycle(ctx context.Context, wasm []byte, script string, cycles int) {
	eng, err := NewEngine(ctx, false, wasm)
	if err != nil {
		fatal(err)
	}
	defer eng.Close(ctx)
	inst, err := eng.NewInstance(ctx)
	if err != nil {
		fatal(err)
	}
	defer inst.Close(ctx)
	for i := 0; i < cycles; i++ {
		slot, err := inst.CtxNew(ctx)
		if err != nil {
			fmt.Printf("probe[%d]: ctx_new: %v\n", i, err)
			return
		}
		if err := inst.CtxEval(ctx, slot, script); err != nil {
			fmt.Printf("probe[%d]: eval: %v\n", i, err)
			return
		}
		inst.CtxFree(ctx, slot)
	}
	fmt.Printf("probe: %d eval-only cycles PASSED (no CallKey)\n", cycles)
}
