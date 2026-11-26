package main

// sandbox_worker_adversarial_test.go — THE ORACLE SWEEP's adversarial
// list (openspec add-js-detector-runtime, oracle-sweep.md §3) on the
// REAL shipped binary: the list's items run through the arm the release
// ships — the static (CGO_ENABLED=0) testo-server re-exec'd as the
// sandbox-worker child, under its kernel limits — not through the
// in-process engine (internal/script/engine_test.go) or the fixture
// worker (worker_test.go). The rulings are the same; the binary is the
// one an operator runs, and the link flavor is the one the limits were
// sized for (limits.go). Each item names the budget that must end it
// (a clock ending a step loop is the wrong budget answering).
//
// NOT ON THIS BINARY — each stays in process (internal/script), with
// its pin: the call storm, a native builtin's callback fan-out, and
// the loop's other shapes (TestStepOracle); the `with` refusal
// (TestWithStatementIsRefused); the step counter's name locked against
// a shadow (TestStepOracleCannotBeOverwrittenOrDeleted,
// TestStepOracleIsLockedOnTheGlobalObject); the function constructors
// beyond the three below — the async and generator ones, the indirect
// and the globalThis eval (TestDynamicCodeRefused); one slow result
// isolated in a batch (TestOneSlowResultIsolation); the memory
// live-hold, a lawful 150MB string on a warm child
// (TestPoolMemoryLimitEndsTheAllocatingChild); the kernel's CPU limit
// ending a native spin (TestPoolCPULimitEndsASpinningChild).
//
// N/A ON THIS ENGINE (recorded, not skipped silently): the WASI
// constants (the spec's stub-WASI layer). The runtime is goja in a
// re-exec'd child (design.md's THE SPIKE RECORD: wazero missed the
// floor); no wasm module boots in production, so there is no WASI
// surface to read a constant through. The defence-in-depth layer the
// scenario stands for — a constant clock and a seeded random UNDER the
// JS throws — is pinned in process by TestDeterminismLayersStandAlone
// (internal/script/engine_test.go).

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/script"
)

// hex64 matches a sha256-hex run: the shape of a host-side hash. The
// child answers READABLE keys; a hash on this wire would mean the host
// had hashed before the sandbox (the boundary the sweep pins).
var hex64Re = regexp.MustCompile(`^[0-9a-f]{64}$`)

func TestSrvSandboxWorkerAdversarialList(t *testing.T) {
	p := srvPool(t, script.Limits{JobBudget: 10 * time.Second, ResultWall: 10 * time.Second, KillGrace: 10 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	run := func(t *testing.T, code string, inputs ...string) *script.Batch {
		t.Helper()
		b, err := p.Run(ctx, script.Job{Code: code, Inputs: inputs, Class: script.ClassConsumer})
		if b == nil {
			t.Fatalf("the job answered no batch: %v", err)
		}
		return b
	}

	t.Run("infinite loop: the step budget ends it", func(t *testing.T) {
		for _, body := range []string{`for (;;) {}`, `while (true) {}`, `do {} while (true);`} {
			b := run(t, "function key(r) { "+body+" }", "a")
			wantBreach(t, b.Results[0], script.KindStep)
			if b.Results[0].Steps < script.DefaultSteps {
				t.Errorf("%q: steps = %d, want the budget's %d spent", body, b.Results[0].Steps, script.DefaultSteps)
			}
		}
	})

	t.Run("deep recursion: the call-stack limit ends it", func(t *testing.T) {
		b := run(t, `function f() { return f(); } function key(r) { return f(); }`, "a")
		wantBreach(t, b.Results[0], script.KindStack)
	})

	t.Run("catastrophic regex: MatchTimeout ends it", func(t *testing.T) {
		bomb := strings.Repeat("a", 40) + "b"
		start := time.Now()
		b := run(t, `function key(r) { return /(a+)+$/.test(r); }`, bomb)
		if d := time.Since(start); d > 2*time.Second {
			t.Fatalf("the bomb took %v — MatchTimeout did not stop it", d)
		}
		wantBreach(t, b.Results[0], script.KindRegexTimeout)
		// a lawful pattern answers under the same timeout (the input names
		// node_modules, so the alternation matches: 'vendor')
		if b := run(t, `function key(r) { return /node_modules|site-packages/.test(r) ? 'vendor' : 'own'; }`, "at node_modules/x.js"); b.Results[0].Err != nil || b.Results[0].Key != "vendor" {
			t.Fatalf("a lawful pattern: %+v", b.Results[0])
		}
	})

	t.Run("oversized output: the key cap refuses it (a script error, never a breach)", func(t *testing.T) {
		b := run(t, `function key(r) { return 'x'.repeat(100000); }`, "a", "b")
		for i, r := range b.Results {
			var se *script.ScriptError
			if !errors.As(r.Err, &se) || se.Kind != script.KindKeyTooLong || script.IsBreach(r.Err) {
				t.Errorf("result %d: want the key-cap script error, got %+v", i, r)
			}
		}
		if b := run(t, `function key(r) { return 'x'.repeat(512); }`, "a"); b.Results[0].Err != nil || len(b.Results[0].Key) != 512 {
			t.Errorf("512 bytes is lawful: %+v", b.Results[0])
		}
		if b := run(t, `function key(r) { return 'x'.repeat(513); }`, "a"); b.Results[0].Err == nil {
			t.Error("513 bytes must be refused")
		}
	})

	t.Run("the clock and randomness throw (the JS determinism layer)", func(t *testing.T) {
		// each item with the kind it must be refused under. The codegen
		// items are three of the paths banCodegen replaces (purity.go):
		// the global Function, its alias eval, and a function's
		// `.constructor` (Function.prototype) — one refusing function
		for kind, items := range map[script.Kind]map[string]string{
			script.KindDeterminism: {
				"Date.now":        `return Date.now();`,
				"new Date":        `return new Date().getTime();`,
				"Math.random":     `return Math.random();`,
				"performance.now": `return performance.now();`,
				"Intl":            `return new Intl.NumberFormat('en').format(1);`,
				"WeakRef":         `return typeof new WeakRef({});`,
				"error stack":     `try { null.x; } catch (e) { return e.stack; }`,
			},
			script.KindCodegen: {
				"eval":         `return eval('1 + 1');`,
				"Function":     `return Function('return 1');`,
				".constructor": `return (function(){}).constructor('return 1');`,
			},
		} {
			for name, body := range items {
				b := run(t, "function key(r) { "+body+" }", "a")
				var se *script.ScriptError
				if !errors.As(b.Results[0].Err, &se) || script.IsBreach(b.Results[0].Err) {
					t.Errorf("%s: want a script error, got %+v", name, b.Results[0])
					continue
				}
				if se.Kind != kind {
					t.Errorf("%s: kind %s, want %s (%s)", name, se.Kind, kind, se.Msg)
				}
			}
		}
	})

	t.Run("the shuffled batch keys identically (the reference detector, 200 golden results)", func(t *testing.T) {
		inputs, keys := golden(t, 200)
		src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
		if err != nil {
			t.Fatal(err)
		}
		ordered := run(t, string(src), inputs...)
		for i, r := range ordered.Results {
			if r.Err != nil || r.Key != keys[i] {
				t.Fatalf("ordered result %d: want %q, got %q (%v)", i, keys[i], r.Key, r.Err)
			}
		}
		// SHUFFLED and RE-CHUNKED (37-sized batches — the chunk boundaries
		// move): every result still answers its own golden key
		order := make([]int, len(inputs))
		for i := range order {
			order[i] = i
		}
		rand.New(rand.NewPCG(11, 11)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] }) //nolint:gosec // a FIXED seed is the point: the shuffled pass is reproducible
		for base := 0; base < len(order); base += 37 {
			end := min(base+37, len(order))
			chunk := make([]string, 0, end-base)
			for _, idx := range order[base:end] {
				chunk = append(chunk, inputs[idx])
			}
			b := run(t, string(src), chunk...)
			if len(b.Results) != len(chunk) {
				t.Fatalf("chunk %d: %d answers for %d inputs", base, len(b.Results), len(chunk))
			}
			for k, idx := range order[base:end] {
				if r := b.Results[k]; r.Err != nil || r.Key != keys[idx] {
					t.Fatalf("shuffled result %d: want %q, got %q (%v)", idx, keys[idx], r.Key, r.Err)
				}
			}
		}
		// no key is itself a hash: the child answers READABLE keys, the host hashes
		for _, k := range keys {
			if hex64Re.MatchString(k) {
				t.Fatalf("a key on the answer wire reads as a host hash: %q", k)
			}
		}
	})

	t.Run("repeat(1e9): the address-space ceiling ends the child; a fresh one serves after", func(t *testing.T) {
		before := p.Stats()
		start := time.Now()
		b := run(t, `function key(r) { return 'x'.repeat(1e9); }`, "a", "b")
		if d := time.Since(start); d > 9*time.Second {
			t.Fatalf("the memory ceiling took %v to end the child", d)
		}
		t.Logf("repeat(1e9) on the shipped binary: the worker died in %v", time.Since(start).Round(time.Millisecond))
		wantBreach(t, b.Results[0], script.KindMemory)
		wantBreach(t, b.Results[1], script.KindNotRun)
		after := p.Stats()
		if after.Deaths != before.Deaths+1 || after.Kills != before.Kills {
			t.Errorf("the memory refusal is one death and no kill: before %+v after %+v", before, after)
		}
		if b := run(t, `function key(r) { return 'k:' + r; }`, "a"); b.Results[0].Err != nil || b.Results[0].Key != "k:a" {
			t.Fatalf("the job after the death must run on a fresh child: %+v", b.Results[0])
		}
		if s := p.Stats(); s.Kills != 0 {
			t.Errorf("no kill in this list (the native spin's kill is TestSrvSandboxWorkerEndsUnderItsLimits): %+v", s)
		}
	})
}
