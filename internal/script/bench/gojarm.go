package main

// gojarm.go — the goja fallback's numbers (the spike's miss path:
// when wazero misses the floor, the owner's call needs the goja
// child's cost on the SAME corpus and the SAME reference script).
//
// In-process goja — the child's re-exec/rlimit wrapper adds a
// per-batch process cost (~ms amortized over 500 results), measured
// separately where it matters; the interpreter cost is what this
// arm measures. No interrupt is wired here: the fallback's kill is
// rlimits + SIGKILL (task 2's wiring), not vm.Interrupt.

import (
	"fmt"
	"sort"
	"time"

	"github.com/dop251/goja"
)

// runGojaArm mirrors runArm's protocol (warmup, 500-result batches,
// the first-1000 keys) over the goja engine.
func runGojaArm(script string, corpus []string, warmup int, fresh bool) (ArmResult, []string, error) {
	prog, err := goja.Compile("<detector>", script, false)
	if err != nil {
		return ArmResult{}, nil, fmt.Errorf("goja compile: %w", err)
	}

	var shared *goja.Runtime
	var sharedFn goja.Callable
	if !fresh {
		shared = goja.New()
		if _, err = shared.RunProgram(prog); err != nil {
			return ArmResult{}, nil, fmt.Errorf("goja run: %w", err)
		}
		fn, ok := goja.AssertFunction(shared.Get("key"))
		if !ok {
			return ArmResult{}, nil, fmt.Errorf("goja: key is not callable")
		}
		sharedFn = fn
	}

	call := func(i int) (string, error) {
		rt := shared
		fn := sharedFn
		if fresh {
			rt = goja.New()
			if _, err := rt.RunProgram(prog); err != nil {
				return "", err
			}
			f, ok := goja.AssertFunction(rt.Get("key"))
			if !ok {
				return "", fmt.Errorf("goja: key is not callable")
			}
			fn = f
		}
		v, err := fn(goja.Undefined(), rt.ToValue(corpus[i]))
		if err != nil {
			return "", err
		}
		s, ok := v.(goja.String) // the strings-out contract
		if !ok {
			if goja.IsUndefined(v) || goja.IsNull(v) {
				return "", fmt.Errorf("key() returned %v", v)
			}
			sv := v.String()
			return sv, nil
		}
		return s.String(), nil
	}

	// The determinism keys: the FIRST determinismN results (across
	// warmup and the timed section — identical corpus positions to the
	// quickjs arms, so the cross-engine check compares like with like).
	keys := make([]string, 0, determinismN)
	for i := 0; i < warmup && i < len(corpus); i++ {
		k, err := call(i)
		if err != nil {
			return ArmResult{}, nil, fmt.Errorf("goja warmup[%d]: %w", i, err)
		}
		if i < determinismN {
			keys = append(keys, k)
		}
	}

	var r ArmResult
	keySet := map[string]bool{}
	var batchMs []float64
	start := time.Now()
	nTimed := len(corpus) - min(warmup, len(corpus))
	for base := warmup; base < len(corpus); base += batchSize {
		end := min(base+batchSize, len(corpus))
		bStart := time.Now()
		for i := base; i < end; i++ {
			k, err := call(i)
			if err != nil {
				r.Errors++
				if r.Errors <= 3 {
					fmt.Printf("  goja error[%d]: %v\n", i, err)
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
	return r, keys, nil
}
