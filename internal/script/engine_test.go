package script

// engine_test.go — THE ORACLES, in process (the worker and the pool
// have their own files). Each test is one item of the spec's list and
// must fail when its ruling is violated.

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	"github.com/dop251/goja"
)

const okInput = `{"status":"failed","message":"expected 4 to be 5","trace":"Error: expected 4 to be 5\n    at foo (a.test:3:1)"}`

// --- the golden: the spike's goja keys over the first 1000 corpus results ---

func readGolden(t testing.TB) (inputs, keys []string) {
	t.Helper()
	inputs, keys, err := LoadGolden()
	if err != nil {
		t.Fatal(err)
	}
	return inputs, keys
}

func referenceJS(t testing.TB) string {
	t.Helper()
	src, err := os.ReadFile("bench/reference.js")
	if err != nil {
		t.Fatal(err)
	}
	return string(src)
}

// --- helpers ---

func mustEngine(t testing.TB, code string, l Limits) *Engine {
	t.Helper()
	e, err := NewEngine(code, l)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return e
}

func runAll(t testing.TB, e *Engine, inputs ...string) []Result {
	t.Helper()
	out := make([]Result, len(inputs))
	e.KeyBatch(context.Background(), inputs, func(i int, r Result) { out[i] = r })
	return out
}

// one runs `function key(r) { BODY }` over okInput.
func one(t testing.TB, body string, l Limits) Result {
	t.Helper()
	return runAll(t, mustEngine(t, "function key(r) {"+body+"}", l), okInput)[0]
}

func wantKind(t testing.TB, r Result, kind Kind, breach bool) {
	t.Helper()
	if r.Err == nil {
		t.Fatalf("want %s error, got key %q", kind, r.Key)
	}
	var se *ScriptError
	var b *Breach
	if breach {
		if !errors.As(r.Err, &b) {
			t.Fatalf("want a breach, got %T %v", r.Err, r.Err)
		}
		if b.Kind != kind {
			t.Fatalf("want breach %s, got %s (%s)", kind, b.Kind, b.Msg)
		}
		if !errors.Is(r.Err, ErrDetectorBudget) {
			t.Fatal("a breach must unwrap to ErrDetectorBudget")
		}
		return
	}
	if errors.As(r.Err, &b) {
		t.Fatalf("want a script error, got breach %s (%s)", b.Kind, b.Msg)
	}
	if !errors.As(r.Err, &se) {
		t.Fatalf("want a script error, got %T %v", r.Err, r.Err)
	}
	if se.Kind != kind {
		t.Fatalf("want script error %s, got %s (%s)", kind, se.Kind, se.Msg)
	}
}

func wantKey(t testing.TB, r Result, key string) {
	t.Helper()
	if r.Err != nil || r.Key != key {
		t.Fatalf("want key %q, got %q (err %v)", key, r.Key, r.Err)
	}
}

// eachWithin runs every case (name -> key() body) under a time bound
// and hands the result to check.
func eachWithin(t *testing.T, l Limits, cases map[string]string, check func(t *testing.T, r Result)) {
	t.Helper()
	for name, body := range cases {
		start := time.Now()
		r := one(t, body, l)
		if d := time.Since(start); d > 5*time.Second {
			t.Errorf("%s: took %v — the oracle did not stop it", name, d)
			continue
		}
		t.Run(name, func(t *testing.T) { check(t, r) })
	}
}

// --- THE CROSS-ENGINE ORACLE ---

// corpusLimits is the budget set of the two corpus oracles, the golden
// and the shuffled second pass: the 1,000-result sweep's job budget (a
// slot budget bounds one job, the pool's 500-result batch; the
// in-process sweep gets a wider one) with the two WALL clocks beside it,
// wide (law L3). The oracle of each is the keys: the golden's against
// the spike's goja arm, byte for byte; the sibling's the two passes'
// agreement. No clock is an oracle, and a clock that is not one must
// never be the thing that ends a result.
//
// THE READING BEFORE (the lane gate's race battery, 2026-11-29,
// $TMPDIR/ats-gates-check.log at 1974fc75): the wall and the match
// timeout at their defaults, 100 ms and 20 ms, and one result of the
// 1,000 (result 169) crossed the wall under the detector at the battery's
// load: an empty key with `result_wall`, then `1 of 1000 keys differ`;
// the whole test took 29.33 s there. The same shape reached the pool's
// soak once through the match timeout, a lawful pattern of the reference
// script refused mid-match (soakLimits' comment, worker_test.go). The
// sibling was NOT red in that log: it takes the two wide clocks by the
// law's own sentence (its exposure is the golden's doubled, the corpus
// twice), not by a red of its own.
//
// THE FIGURES are soakLimits(): the wall at 10 s, the match timeout at
// 2 s. MEASURED on this box (2026-11-29, the lane's quiet runs at a
// one-minute load under 8), the detector's build: the golden's whole
// sweep 9.4 to 11.6 s, the same in ms a result at the mean; the sibling's
// two passes 16.7 to 27.3 s; without the detector the golden's sweep
// 0.72 to 0.97 s. The battery's 29.33 s is 2.5 to 3.1x the quiet sweep,
// the same fold on a result's mean (29 ms there), and its one crossing
// of the 100 ms default is the only reading past it. The wall is 340x
// the battery's mean result and 860 to 1,060x the quiet one; the match
// timeout is 100x its default, which a lawful match clears in
// microseconds quiet and crossed once at 20 ms under the detector at
// load. What the two clocks prove: nothing.
// TestRegexTimeoutOracle pins the default match timeout with its own
// Limits; a key is the oracle here.
var corpusLimits = Limits{JobBudget: 2 * time.Minute, ResultWall: 10 * time.Second, MatchTimeout: 2 * time.Second}

// The production pipeline (instrumentation, purity layers, budgets)
// answers byte-for-byte the keys the spike's in-process goja arm
// recorded over the same 1000 results.
func TestEngineMatchesSpikeGojaGolden(t *testing.T) {
	inputs, keys := readGolden(t)
	if len(inputs) != 1000 {
		t.Fatalf("golden holds %d results, want 1000", len(inputs))
	}
	// the oracle is the keys; the clocks beside the job budget are wide
	// (corpusLimits' comment carries the reading and the multiple)
	e := mustEngine(t, referenceJS(t), corpusLimits)
	if in := e.Instrumentation(); in.Loops < 5 || in.Functions < 5 {
		t.Fatalf("the reference script's loops and functions were not instrumented: %+v", in)
	}
	start := time.Now()
	got := runAll(t, e, inputs...)
	t.Logf("the sweep took %v for %d results (%s a result at the mean)", time.Since(start).Round(time.Millisecond), len(inputs), (time.Since(start) / time.Duration(len(inputs))).Round(time.Microsecond))
	mismatch := 0
	for i := range inputs {
		if got[i].Err != nil || got[i].Key != keys[i] {
			mismatch++
			if mismatch <= 3 {
				t.Errorf("result %d: want key %q, got %q (err %v)", i, keys[i], got[i].Key, got[i].Err)
			}
		}
	}
	if mismatch != 0 {
		t.Fatalf("%d of %d keys differ from the spike's goja golden", mismatch, len(inputs))
	}
	set := map[string]bool{}
	for _, k := range keys {
		set[k] = true
	}
	if len(set) != 270 {
		t.Errorf("the golden's distinct keys changed: %d", len(set))
	}
}

// --- THE SHUFFLED-BATCH ORACLE ---

// The second pass runs the same results SHUFFLED and RE-CHUNKED; a
// pure script's two passes agree byte-for-byte. A stateful script (a
// closure counter) cannot leak its batch position either: nothing
// survives a result.
func TestShuffledSecondPassAgrees(t *testing.T) {
	inputs, _ := readGolden(t)
	// the oracle is the two passes' agreement: the corpus runs twice, so
	// the clocks take the golden's wide figures (corpusLimits' comment)
	e := mustEngine(t, referenceJS(t), corpusLimits)
	first := runAll(t, e, inputs...)

	order := make([]int, len(inputs))
	for i := range order {
		order[i] = i
	}
	rand.New(rand.NewPCG(7, 7)).Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] }) //nolint:gosec // a FIXED seed is the point: the shuffled pass must be reproducible
	second := make([]Result, len(inputs))
	for base := 0; base < len(order); base += 137 {
		end := min(base+137, len(order))
		chunk := make([]string, 0, end-base)
		for _, idx := range order[base:end] {
			chunk = append(chunk, inputs[idx])
		}
		res := runAll(t, e, chunk...)
		for k, idx := range order[base:end] {
			second[idx] = res[k]
		}
	}
	for i := range inputs {
		if first[i].Err != nil || second[i].Err != nil || first[i].Key != second[i].Key {
			t.Fatalf("result %d: the shuffled pass disagrees (%q vs %q)", i, first[i].Key, second[i].Key)
		}
	}

	// the batch-position leak is dead by construction: the counter is a
	// closure over a runtime that does not survive the result
	// the same wide clocks: the suffix is the oracle, and a wall breach on
	// one of the 1,000 reads would read as surviving state
	stateful := mustEngine(t, `var n = 0; function key(r) { n++; return r.length + '#' + n; }`, corpusLimits)
	for i, r := range runAll(t, stateful, inputs...) {
		if r.Err != nil || !strings.HasSuffix(r.Key, "#1") {
			t.Fatalf("result %d: %q (%v) — state survived a result", i, r.Key, r.Err)
		}
	}
}

// --- THE STEP ORACLE ---

// Every JS-level way to run forever is cut by the deterministic step
// budget (loop bodies and function bodies carry the step call).
func TestStepOracle(t *testing.T) {
	cases := map[string]string{
		"while":               `while (true) {}`,
		"for":                 `for (;;) {}`,
		"do-while":            `do {} while (true);`,
		"unbraced body":       `var x = 0; for (;;) x++;`,
		"for-of generator":    `function* g() { for (;;) yield 1; } for (const v of g()) {}`,
		"labelled continue":   `outer: for (;;) { continue outer; }`,
		"try-catch continue":  `for (;;) { try { throw 1; } catch (e) { continue; } }`,
		"switch in loop":      `for (;;) { switch (1) { default: break; } }`,
		"native fan-out":      `return Array.from({ length: 1e9 }, function (x, i) { return i; }).length;`,
		"replace callback":    `return 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'.replace(/a/g, function () { while (true) {} });`,
		"arrow block body":    `return (() => { for (;;) {} })();`,
		"class static block":  `class A { static { for (;;) {} } }`,
		"getter":              `var o = { get x() { for (;;) {} } }; return o.x;`,
		"loop in default arg": `return (function (a = (function () { for (;;) {} })()) { return a; })();`,
		"template literal":    "var s = `${(() => { for (;;) {} })()}`;",
		"computed class key":  `class A { [(() => { for (;;) {} })()]() {} }`,
		"array sort callback": `return [3, 1, 2].sort(function (a, b) { for (;;) {} });`,
	}
	eachWithin(t, stepOracleLimits, cases, func(t *testing.T, r Result) {
		wantKind(t, r, KindStep, true)
		if r.Steps < 20000 {
			t.Errorf("steps = %d: the budget was not what stopped it", r.Steps)
		}
	})
}

// Every expression-bodied arrow counts each entry: a native loop that
// drives one is a loop (Array.from({length: 3e5}, x => 0) was ONE step).
func TestExpressionBodiedArrowsAreStepped(t *testing.T) {
	cases := map[string]string{
		"Array.from":         `return Array.from({ length: 3e5 }, x => 0).length;`,
		"Array.from, index":  `return Array.from({ length: 3e5 }, (x, i) => i).length;`,
		"map":                `return Array.from({ length: 1e5 }, function () { return 1; }).map(x => x * 2).length;`,
		"sort comparator":    `return Array.from({ length: 1e5 }, (_, i) => i).sort((a, b) => b - a).length;`,
		"replace callback":   `return 'a'.repeat(5e4).replace(/a/g, m => m.toUpperCase());`,
		"nested arrows":      `var add = a => b => a + b; var n = 0; for (var i = 0; i < 5e4; i++) { n += add(i)(1); } return n;`,
		"async arrow":        `var n = 0; for (var i = 0; i < 5e4; i++) { (async x => x)(i).then(function () {}); } return n;`,
		"curried fan-out":    `return [].concat.apply([], Array.from({ length: 2e5 }, x => [x])).length;`,
		"in for-of pipeline": `var s = 0; for (const v of [1, 2, 3].flatMap(x => Array.from({ length: 1e5 }, y => x))) { s += v; } return s;`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			r := one(t, body, stepOracleLimits)
			wantKind(t, r, KindStep, true)
			if r.Steps < 20000 {
				t.Fatalf("steps = %d: the arrow's entries were not counted", r.Steps)
			}
		})
	}
	// under the budget the arrows compute what they computed
	r := one(t, `return String(Array.from({ length: 1000 }, (x, i) => i * 2).reduce((a, b) => a + b, 0));`, Limits{})
	wantKey(t, r, fmt.Sprint(999*1000)) // 2 * (0+1+...+999)
}

// A step breach is ONE result's: 499 healthy results answer while the
// spinner fails once, and the batch never times out as a whole.
func TestOneSlowResultIsolation(t *testing.T) {
	inputs := make([]string, 500)
	for i := range inputs {
		inputs[i] = fmt.Sprintf(`{"status":"failed","message":"case %d","trace":"at t (a.test:1:1)"}`, i)
	}
	inputs[250] = `{"status":"failed","message":"SPIN"}`
	// THE WALL takes stepOracleLimits' figure, 30 s, beside the 50,000-step
	// budget that is the oracle (law L3). A step costs 50 to 100 ns quiet
	// and about 5 µs under the detector on a loaded host (stepOracleLimits'
	// comment): the spinner's 50,000 steps cost 2.5 to 5 ms quiet and
	// about 250 ms there, so at the DEFAULT 100 ms wall the detector at
	// the battery's load made the wall win the race: `want breach
	// step_budget, got result_wall` (the lane gate's race battery,
	// 2026-11-29, $TMPDIR/ats-gates-check.log at 1974fc75,
	// engine_test.go's former line 282; the whole test took 1.52 s there).
	// The wall is 120x the spinner's loaded cost. What the wall proves:
	// nothing; the step budget alone must end the spinner. The slot budget
	// is widened past any host's speed: under the race detector on a loaded
	// machine 500 fresh runtimes can outrun the default 250ms; it sits at
	// TWICE the wall so that a runaway reads the wall, never the slot: the
	// slot's deadline is taken at the batch's entry and the spinner's wall
	// is armed when its result starts, so at an equal 30 s the slot fell
	// first and the every-loop mutant read `slot_deadline` with 250
	// breaches (the lane's run, 2026-11-29) where the before red's own line
	// is `result_wall`. The oracle is the classification below, not either
	// clock.
	e := mustEngine(t, `function key(r) { if (r.indexOf('SPIN') >= 0) { for (;;) {} } return 'k:' + r.length; }`, Limits{Steps: 50000, ResultWall: 30 * time.Second, JobBudget: 60 * time.Second})
	// THE BATCH BOUND is the runaway guard, not the oracle (law L3): under
	// the every-loop mutant (instrument.go's loop case dropped: no step is
	// counted) the spinner runs to the wall and the batch takes its 30 s,
	// and this line is where the test fails first (`the batch took
	// 30.0xs: the spinner sank it`). MEASURED (2026-11-29, the lane's quiet
	// runs at a one-minute load under 8): the batch takes 553 to 729 ms
	// under the detector (68 to 103 ms without it); the whole test took
	// 1.52 s in the battery at the default wall, and at 2 s the bound left
	// 1.3x that reading, so it sits at 10 s: 6.6x the battery's reading
	// and 14 to 18x the quiet batch, under the wall so the mutant still
	// fails here first.
	start := time.Now()
	got := make([]Result, len(inputs))
	stats := e.KeyBatch(context.Background(), inputs, func(i int, r Result) { got[i] = r })
	d := time.Since(start)
	if d > 10*time.Second {
		t.Fatalf("the batch took %v: the spinner sank it", d)
	}
	t.Logf("the batch took %v for %d results, one of them the spinner", d.Round(time.Millisecond), len(inputs))
	if stats.OK != 499 || stats.Breaches != 1 || stats.ScriptErrors != 0 || stats.NoKey != 0 {
		t.Errorf("stats %+v: want 499 keys and exactly one breach", stats)
	}
	wantKind(t, got[250], KindStep, true)
	for i, r := range got {
		if i != 250 && r.Err != nil {
			t.Errorf("healthy result %d failed: %v", i, r.Err)
		}
	}
}

// --- THE ORACLE'S OWN IMMUNITY ---

// stepOracleLimits is the budget set of every step oracle: a 20,000-step
// budget with the wall cap and the slot budget widened far past it. Under
// the race detector on a loaded host a step costs ~5µs (one that throws
// and catches, or rides a regex, more) — with the DEFAULT 100ms wall and
// 250ms slot the clocks won the race and the oracles read the wrong
// budget. The oracle is WHICH budget ends the loop; an uncounted loop is
// one that runs to a clock with (almost) no steps, and eachWithin's
// five-second bound is the runaway guard.
var stepOracleLimits = Limits{Steps: 20000, ResultWall: 30 * time.Second, JobBudget: 30 * time.Second}

// A loop that runs ~5M iterations: nothing but the step budget ends it.
const countedLoop = `var i = 0; while (i < 5e6) { i++; } return 'k:' + i;`

// The step oracle's name can be reached by string but not replaced or
// removed: it is a non-writable, non-configurable global. Every
// tampering leaves the loop counted — a step_budget breach with the
// budget's worth of steps. The forms that throw on a locked property
// (a strict assignment, Object.assign) are caught by their case; what
// matters is that the tamper did not take and the loop after it counts.
func TestStepOracleCannotBeOverwrittenOrDeleted(t *testing.T) {
	cases := map[string]string{
		"plain loop (the reference)":  ``,
		"overwrite":                   `try { globalThis[" testorama:step"] = Math.abs; } catch (e) {}`,
		"overwrite, strict":           `"use strict"; try { globalThis[" testorama:step"] = Math.abs; } catch (e) {}`,
		"Reflect.set":                 `Reflect.set(globalThis, " testorama:step", Math.abs);`,
		"defineProperty":              `try { Object.defineProperty(globalThis, " testorama:step", { value: Math.abs }); } catch (e) {}`,
		"defineProperty, accessor":    `try { Object.defineProperty(globalThis, " testorama:step", { get: function () { return Math.abs; } }); } catch (e) {}`,
		"defineProperties":            `try { Object.defineProperties(globalThis, { " testorama:step": { value: Math.abs } }); } catch (e) {}`,
		"Object.assign":               `try { Object.assign(globalThis, { " testorama:step": Math.abs }); } catch (e) {}`,
		"delete":                      `delete globalThis[" testorama:step"];`,
		"delete, strict":              `"use strict"; try { delete globalThis[" testorama:step"]; } catch (e) {}`,
		"Reflect.deleteProperty":      `Reflect.deleteProperty(globalThis, " testorama:step");`,
		"delete, then re-add":         `delete globalThis[" testorama:step"]; globalThis[" testorama:step"] = Math.abs;`,
		"setPrototypeOf":              `Object.setPrototypeOf(globalThis, { " testorama:step": Math.abs });`,
		"__defineGetter__":            `try { globalThis.__defineGetter__(" testorama:step", function () { return Math.abs; }); } catch (e) {}`,
		"overwritten from a function": `function kill() { globalThis[" testorama:step"] = Math.abs; } kill();`,
		"captured, then overwritten":  `var s = globalThis[" testorama:step"]; globalThis[" testorama:step"] = Math.abs;`,
	}
	for name, prelude := range cases {
		t.Run(name, func(t *testing.T) {
			r := one(t, prelude+countedLoop, stepOracleLimits)
			wantKind(t, r, KindStep, true)
			if r.Steps < 20000 {
				t.Fatalf("steps = %d: the loop ran uncounted", r.Steps)
			}
		})
	}
}

// The attributes are what the oracle rests on.
func TestStepOracleIsLockedOnTheGlobalObject(t *testing.T) {
	for _, name := range []string{"step", "redact"} {
		r := one(t, fmt.Sprintf(`var d = Object.getOwnPropertyDescriptor(globalThis, %q); return [d.writable, d.enumerable, d.configurable, typeof d.value].join();`, oracleNames[name]), Limits{})
		wantKey(t, r, "false,false,false,function")
	}
	// a script may hold and CALL the oracle — that only counts faster:
	// key's entry (1) + the loop's five iterations (5) + five direct calls
	r := one(t, `var s = globalThis[" testorama:step"]; for (var i = 0; i < 5; i++) { s(); } return 'k';`, Limits{})
	wantKey(t, r, "k")
	if r.Steps != 11 {
		t.Errorf("steps = %d, want 11 (entry + 5 iterations + 5 direct calls)", r.Steps)
	}
}

var oracleNames = map[string]string{
	"step":   " testorama:step",
	"redact": " testorama:redact",
}

// The stack redaction's name is under the same lock.
func TestStackRedactionCannotBeOverwrittenOrDeleted(t *testing.T) {
	read := `try { null.x; } catch (e) { return e.stack; }`
	cases := map[string]string{
		"overwrite":      `globalThis[" testorama:redact"] = function (e) { return e; };` + read,
		"delete":         `delete globalThis[" testorama:redact"];` + read,
		"delete + alias": `delete globalThis[" testorama:redact"]; var e0; try { null.x; } catch (e) { e0 = e; } return e0.stack;`,
		"created":        `globalThis[" testorama:redact"] = function (e) { return e; }; var e = new TypeError('x'); return e.stack;`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantKind(t, one(t, body, Limits{}), KindDeterminism, false)
		})
	}
}

// THE RULING: the with statement is refused at compile time. It is the
// one construct that puts a scope object in front of the global object:
// `with ({" testorama:step": Math.abs}) { while (i < 5e6) i++ }` ran
// with ONE step. No with, no shadow (engine_test.go's
// TestInstrumentationPreservesSemantics pinned `with` as supported
// before the ruling — the pin is this test now).
func TestWithStatementIsRefused(t *testing.T) {
	cases := map[string]string{
		"the shadow":       `function key(r) { var i = 0; with ({ " testorama:step": Math.abs }) { while (i < 5e6) { i++; } } return 'k:' + i; }`,
		"harmless":         `function key(r) { with (Math) { return PI; } }`,
		"in a callback":    `function key(r) { return [1].map(function (x) { with (Math) { return x; } })[0]; }`,
		"in a getter":      `function key(r) { var o = { get x() { with ({}) { return 1; } } }; return o.x; }`,
		"after use strict": "function key(r) { \"use strict\"; with (Math) {} return 'k'; }",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			var ce *CompileError
			if _, err := NewEngine(src, Limits{}); !errors.As(err, &ce) || !strings.Contains(ce.Msg, "with statement is refused") {
				t.Fatalf("want the with refusal, got %v", err)
			}
		})
	}
	// the refusal names the with, not the function
	var ce *CompileError
	if _, err := NewEngine("function key(r) {\n  var o = {};\n  with (o) { return 1; }\n}", Limits{}); !errors.As(err, &ce) || ce.Line != 3 || ce.Col != 3 {
		t.Errorf("the refusal must point at the with: %v", err)
	}
}

// --- THE STACK ORACLE ---

// Deep recursion is the call-stack limit's business — an uncatchable
// StackOverflowError returned as an error, never a lost process —
// whether the recursion is direct or mediated by a native builtin.
func TestStackOracle(t *testing.T) {
	cases := map[string]string{
		"direct":      `function f() { return f(); } return f();`,
		"via map":     `function f() { return [1].map(function (x) { return f(); })[0]; } return f();`,
		"via arrow":   `function f() { return [1].map(x => f())[0]; } return f();`,
		"via sort":    `function f() { return [2, 1].sort(function (a, b) { return f(); }); } return f();`,
		"via getter":  `var o = { get x() { return o.x; } }; return o.x;`,
		"via class":   `class A { m() { return this.m(); } } return new A().m();`,
		"via new":     `class A { constructor() { new A(); } } new A(); return 1;`,
		"via JSON":    `return JSON.parse('[[1]]', function (k, v) { return JSON.parse('[[1]]', arguments.callee); });`,
		"mutual":      `function a() { return b(); } function b() { return a(); } return a();`,
		"via proxy":   `var h = { get(t, k) { return new Proxy(t, h).x; } }; return new Proxy({}, h).x;`,
		"default arg": `return (function f(a = f()) { return a; })(undefined);`,
	}
	// no step budget and a wide wall cap: the call-stack limit is the
	// only thing that may end a case (a recursion through a nested
	// JSON.parse per frame can cross the default 100ms cap on a slow,
	// race-instrumented run — and would then rightly answer a wall breach)
	//
	// THE JOB BUDGET is widened beside the wall cap (law L3; the shape
	// stepOracleLimits above already has): the slot budget is the THIRD
	// clock a recursion can meet, and the job budget used to stay at its
	// default 250 ms. What this budget proves is the breach KIND, that the
	// call-stack limit ended each case; the clock is never the oracle.
	// quiet box: 2026-11-28, the shared box at a one-minute load of 1.8,
	// the slowest cases took 65 to 72 ms (via JSON) and 38 to 47 ms (via
	// arrow), the other nine under 40 ms. rig (scripts/stress-run.sh, one
	// hog per core, 2026-11-28): via JSON 115 to 140 ms, via arrow 65 to
	// 77 ms. The saturated tier's sweep ($TMPDIR/ats-saturated-before.log,
	// 2026-11-28) read the default budget end three cases at 250 ms
	// (via JSON, via map, via proxy) with `slot_deadline` where this test
	// meant to see the stack limit. Declared beside the wall cap at 30 s,
	// stepOracleLimits' figure: 214x the rig's worst reading and 120x the
	// sweep's cut. The mutant (the budget back at its default) reads the
	// clock breach again under the rig (task 3.1's record).
	eachWithin(t, Limits{Steps: 1 << 40, ResultWall: 30 * time.Second, JobBudget: 30 * time.Second}, cases, func(t *testing.T, r Result) {
		wantKind(t, r, KindStack, true)
	})
}

// --- THE REGEX ORACLE ---

// A catastrophic pattern stops at regexp2's MatchTimeout — the oracle
// reaches literals and new RegExp alike.
func TestRegexTimeoutOracle(t *testing.T) {
	bomb := strings.Repeat("a", 40) + "b"
	cases := map[string]string{
		"literal test": `return /(a+)+$/.test(r);`,
		"literal exec": `return /(a+)+$/.exec(r);`,
		// a pattern that MATCHES the bomb never backtracks: these do not match
		"replace":    `return r.replace(/(a+)+c/, 'x');`,
		"new RegExp": `return new RegExp('(a+)+$').test(r);`,
		"match":      `return r.match(/(a|aa)+$/).length;`,
		"split":      `return r.split(/(a+)+c/).length;`,
	}
	lim := Limits{MatchTimeout: 20 * time.Millisecond}
	for name, body := range cases {
		start := time.Now()
		r := runAll(t, mustEngine(t, "function key(r) {"+body+"}", lim), bomb)[0]
		if d := time.Since(start); d > 2*time.Second {
			t.Errorf("%s: took %v — MatchTimeout did not stop it", name, d)
			continue
		}
		t.Run(name, func(t *testing.T) { wantKind(t, r, KindRegexTimeout, true) })
	}
	// a lawful match over the input cap is microseconds (the reference
	// script's 28 patterns ran under this timeout in the golden test until
	// its clocks were set wide for the race battery, corpusLimits' comment;
	// this test is the one that pins the default)
	r := one(t, `return /node_modules|site-packages/.test(r) ? 'vendor' : 'own';`, lim)
	if r.Err != nil {
		t.Fatalf("a lawful pattern timed out: %v", r.Err)
	}
}

// --- THE OUTPUT CAP ---

func TestOutputCapAndReturnTypes(t *testing.T) {
	wantKind(t, one(t, `return 'x'.repeat(100000);`, Limits{}), KindKeyTooLong, false)
	wantKey(t, one(t, `return 'x'.repeat(512);`, Limits{}), strings.Repeat("x", 512))
	wantKind(t, one(t, `return 'x'.repeat(513);`, Limits{}), KindKeyTooLong, false)
	for _, body := range []string{`return '';`, `return null;`, `return undefined;`, `return;`} {
		if r := one(t, body, Limits{}); r.Err != nil || r.Key != "" {
			t.Errorf("%s: want no key, got %q (%v)", body, r.Key, r.Err)
		}
	}
	for _, body := range []string{`return 42;`, `return {};`, `return [];`, `return true;`, `return Symbol('s');`} {
		wantKind(t, one(t, body, Limits{}), KindReturnType, false)
	}
	// multibyte: the cap counts bytes
	wantKey(t, one(t, `return 'é'.repeat(256);`, Limits{}), strings.Repeat("é", 256))
	wantKind(t, one(t, `return 'é'.repeat(257);`, Limits{}), KindKeyTooLong, false)
}

// --- THE CLOCK/RANDOM THROWS (the JS layer) ---

func TestClockAndRandomThrow(t *testing.T) {
	refused := map[string]string{
		"Date.now":             `return Date.now();`,
		"new Date":             `return new Date().getTime();`,
		"Date()":               `return Date(0);`,
		"Date.parse":           `return Date.parse('2020-01-01');`,
		"Date.UTC":             `return Date.UTC(2020, 0);`,
		"Math.random":          `return Math.random();`,
		"performance.now":      `return performance.now();`,
		"Intl.NumberFormat":    `return new Intl.NumberFormat('en').format(1234.5);`,
		"Intl.Collator":        `return new Intl.Collator('en').compare('a', 'b');`,
		"WeakRef":              `return typeof new WeakRef({});`,
		"FinalizationRegistry": `return typeof new FinalizationRegistry(function () {});`,
		"swallowed in try":     `try { Math.random(); Date.now(); } catch (e) { return 'swallowed'; }`,
		"used for a key":       `var n = Math.floor(Math.random() * 1e9); return 'r' + n;`,
		"read in a loop":       `for (var i = 0; i < 10; i++) { if (Math.random() < 0.5) break; } return 'loop';`,
		"called through a var": `var f = Math.random; return 'x' + f();`,
	}
	for name := range refused {
		wantKind(t, one(t, refused[name], Limits{}), KindDeterminism, false)
	}
	// a mere typeof is not a use
	wantKey(t, one(t, `return typeof Date + typeof Math.random + typeof performance.now + typeof Intl.NumberFormat + typeof WeakRef;`, Limits{}),
		"functionfunctionfunctionfunctionfunction")
	// the message names where
	var se *ScriptError
	if !errors.As(one(t, "return Date.now();", Limits{}).Err, &se) {
		t.Fatal("Date.now() must be refused with a script error")
	}
	if !strings.Contains(se.Msg, "at key (detector:1") {
		t.Errorf("the refusal must name where: %q", se.Msg)
	}
}

// --- DYNAMIC CODE REFUSED ---

func TestDynamicCodeRefused(t *testing.T) {
	cases := map[string]string{
		"eval":                    `return eval('1 + 1');`,
		"Function":                `return Function('return 1')();`,
		"new Function":            `return new Function('return 2')();`,
		"fn.constructor":          `return (function () {}).constructor('return 3')();`,
		"async constructor":       `return (async function () {}).constructor('return 4')();`,
		"generator constructor":   `return (function* () {}).constructor('yield 5')().next().value;`,
		"proto constructor":       `return Object.getPrototypeOf(async function () {}).constructor('return 6')();`,
		"indirect eval":           `return (0, eval)('7');`,
		"globalThis.eval":         `return globalThis.eval('8');`,
		"Function.prototype ctor": `return Function.prototype.constructor('return 9')();`,
		"eval of a spin":          `return eval('for (;;) {}');`,
		"Function of a spin":      `return new Function('for (;;) {}')();`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantKind(t, one(t, body, Limits{Steps: 100000, ResultWall: 2 * time.Second}), KindCodegen, false)
		})
	}
	// what a function still is: call/apply/bind and the prototype chain
	wantKey(t, one(t, `function f(a) { return this.x + a; } return f.call({ x: 'k' }, '1') + f.apply({ x: 'm' }, ['2']) + f.bind({ x: 'n' }, '3')() + typeof Function.prototype.bind + (Function.prototype === (function () {}).__proto__);`, Limits{}),
		"k1m2n3functiontrue")
	// subclassing the error constructors still works
	wantKey(t, one(t, `class X extends Error { constructor(m) { super(m); this.t = 1; } } var x = new X('a'); return x.message + x.t + (x instanceof X) + (x instanceof Error);`, Limits{}), "a1truetrue")
}

// --- ERROR-STACK CAPTURE REFUSED ---
//
// THE CLAIM, CORRECTED (it was "nine forms"). What holds: every catch
// clause (an identifier, a pattern, or nothing bound — nothing to
// read); a rethrow through one; the directly spelled constructors (new
// X(...) and X(...) for the ten names); an assignment to a blinded
// stack; and every reason the engine hands a promise handler — then,
// catch, finally, all, any, allSettled, race, an async function's
// rejection, an awaited rejection — wherever the handler stores it. An
// engine-made error never reaches a key with its stack.
//
// THE PROMISE ROUTE is not a corner: goja drains promise jobs at the
// end of the TOP-LEVEL program — before the first key() runs — so a
// handler there used to read an engine-made error's stack into a
// global (the "9 forms" missed it). The then wrapper blinds it.
func TestErrorStackCaptureRefused(t *testing.T) {
	refused := map[string]string{
		"caught engine error": `try { null.x; } catch (e) { return e.stack; }`,
		"string-coerced":      `try { null.x; } catch (e) { return String(e.stack); }`,
		"template":            "try { null.x; } catch (e) { return `${e.stack}`; }",
		"property read":       `try { null.x; } catch (e) { return e.stack.split('\\n').length; }`,
		"rethrown":            `try { try { null.x; } catch (e) { throw e; } } catch (e2) { return e2.stack; }`,
		"created, uncaught":   `var e = new Error('boom'); return e.stack;`,
		"created TypeError":   `return new TypeError('boom').stack;`,
		"constructor call":    `return Error('x').stack;`,
		"in a key":            `try { JSON.parse('{'); } catch (e) { return 'k' + e.stack.length; }`,
	}
	for name := range refused {
		wantKind(t, one(t, refused[name], Limits{}), KindDeterminism, false)
	}
	// an assignment to a blinded stack refuses through the same accessor
	wantKind(t, one(t, `try { null.x; } catch (e) { e.stack = 'mine'; } return 'k';`, Limits{}), KindDeterminism, false)

	const rejects = `Promise.resolve().then(function () { null.x; })`
	promise := map[string]string{
		"then, rejection handler":  `var leaked = ''; P.then(null, function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"catch":                    `var leaked = ''; P.catch(function (e) { leaked = String(e.stack); }); function key(r) { return 'k:' + leaked; }`,
		"catch, expression arrow":  `var leaked = ''; P.catch(e => { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"finally, rethrown":        `var leaked = ''; P.finally(function () {}).catch(function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"Promise.all":              `var leaked = ''; Promise.all([1, P]).catch(function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"Promise.race":             `var leaked = ''; Promise.race([P, new Promise(function () {})]).catch(function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"Promise.allSettled":       `var leaked = ''; Promise.allSettled([P]).then(function (rs) { leaked = rs[0].reason.stack; }); function key(r) { return 'k:' + leaked; }`,
		"Promise.any":              `var leaked = ''; Promise.any([P]).catch(function (e) { leaked = e.errors[0].stack; }); function key(r) { return 'k:' + leaked; }`,
		"async function":           `var leaked = ''; (async function () { null.x; })().catch(function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`,
		"awaited rejection":        `var leaked = ''; (async function () { try { await P; } catch (e) { leaked = e.stack; } })(); function key(r) { return 'k:' + leaked; }`,
		"handler stores it":        `var box = {}; P.catch(function (e) { box.err = e; }); function key(r) { return 'k:' + (box.err ? box.err.stack : 'none'); }`,
		"handler stores the array": `var box = {}; Promise.allSettled([P]).then(function (rs) { box.list = rs; }); function key(r) { return 'k:' + box.list[0].reason.stack; }`,
		"keyed on the stack":       `var leaked = 'x'; P.catch(function (e) { leaked = 'L' + e.stack.length; }); function key(r) { return 'k:' + leaked; }`,
	}
	for name, src := range promise {
		t.Run(name, func(t *testing.T) {
			// every result refuses: a top-level refusal is re-reported, and a
			// handler's stored error is read again per result
			for _, r := range runAll(t, mustEngine(t, "var P = "+rejects+";\n"+src, Limits{}), "a", "b") {
				wantKind(t, r, KindDeterminism, false)
			}
		})
	}
	// what a promise still is — at the TOP LEVEL, where its jobs run. (A
	// job created inside key() cannot finish before key() answers, so it
	// can never reach a key; the drain there is the engine's own business.)
	type promiseCase struct{ src, want string }
	for name, c := range map[string]promiseCase{
		"chain":                        {`var out = ''; Promise.resolve(1).then(function (v) { out += 'a' + v; return v + 1; }).then(v => { out += 'b' + v; }).catch(function () { out += 'X'; }).finally(function () { out += 'f'; });`, "a1b2f"},
		"all":                          {`var out = ''; Promise.all([1, Promise.resolve(2)]).then(function (vs) { out = vs.join('+'); });`, "1+2"},
		"allSettled, message readable": {`var out = ''; Promise.allSettled([1, Promise.reject(new Error('mine'))]).then(function (rs) { out = rs[0].status + rs[0].value + rs[1].status + rs[1].reason.message; });`, "fulfilled1rejectedmine"},
		"a subclass of Promise":        {`class MyPromise extends Promise {} var out = ''; MyPromise.resolve(3).then(function (v) { out += v; return v * 2; }).then(function (v) { out += '/' + v; });`, "3/6"},
		"a thenable's own then":        {`var out = ''; var thenable = { then: function (res) { res(7); } }; Promise.resolve(thenable).then(function (v) { out = 't' + v; });`, "t7"},
	} {
		t.Run(name, func(t *testing.T) {
			wantKey(t, runAll(t, mustEngine(t, c.src+" function key(r) { return out; }", Limits{}), "a")[0], c.want)
		})
	}
	lawful := map[string]string{
		"message readable":    `try { null.x; } catch (e) { return e.message.length > 0 ? 'msg' : 'empty'; }`,
		"destructured catch":  `try { JSON.parse('{'); } catch ({ message }) { return message; }`,
		"optional binding":    `try { null.x; } catch { return 'none'; }`,
		"var redeclare":       `try { null.x; } catch (e) { var e = 1; return 'v' + e; }`,
		"instanceof":          `try { null.x; } catch (e) { return e instanceof TypeError ? 'TE' : 'no'; }`,
		"own stack property":  `var o = { stack: [1, 2] }; return '' + o.stack.length;`,
		"pattern in catch":    `try { null.x; } catch ({ name, message }) { return name.length > 0 && message.length > 0 ? 'both' : 'neither'; }`,
		"array pattern catch": `try { throw [1, 2]; } catch ([a, b]) { return '' + a + b; }`,
	}
	want := map[string]string{
		"message readable":    "msg",
		"destructured catch":  "Unexpected end of JSON input (EOF)",
		"optional binding":    "none",
		"var redeclare":       "v1",
		"instanceof":          "TE",
		"own stack property":  "2",
		"pattern in catch":    "both",
		"array pattern catch": "12",
	}
	for name := range lawful {
		wantKey(t, one(t, lawful[name], Limits{}), want[name])
	}
}

// THE BOUNDARY, A RULING: an error the script creates WITHOUT the direct
// spelling — an aliased or subclassed constructor, Reflect.construct —
// and never catches keeps the stack of its own creation site. That
// stack is the script's own frames and a bare "native": a pure
// function of the script's source, with nothing of the host in it —
// unlike an engine-made error, which never reaches a key with a stack.
// Pinned so that a change is a decision, not drift.
func TestErrorStackRefusalBoundary(t *testing.T) {
	for name, body := range map[string]string{
		"aliased constructor": `var E = Error; var e = E('self'); return e.stack;`,
		"subclass":            `class X extends Error {} var e = new X('sub'); return e.stack;`,
		"Reflect.construct":   `var e = Reflect.construct(Error, ['rc']); return e.stack;`,
	} {
		t.Run(name, func(t *testing.T) {
			r := one(t, body, Limits{})
			if r.Err != nil || !strings.HasPrefix(r.Key, "Error: ") {
				t.Fatalf("the boundary moved — a self-created, never-caught error keeps its stack: %q %v", r.Key, r.Err)
			}
			// every frame is the script's own (detector:line:col) or the
			// constructor's bare "native"; no path, nothing of the host
			if !strings.Contains(r.Key, "at key (detector:") || strings.Contains(r.Key, "/") {
				t.Errorf("what it holds is the script's own frame: %q", r.Key)
			}
			for _, line := range strings.Split(r.Key, "\n") {
				if strings.HasPrefix(line, "\tat ") && !strings.HasSuffix(line, "(native)") && !strings.Contains(line, "(detector:") {
					t.Errorf("a frame that is not the script's own: %q", line)
				}
			}
		})
	}
	// …and once the same errors are caught, they are blinded
	for name, body := range map[string]string{
		"aliased, caught":   `var E = Error; try { throw E('x'); } catch (e) { return e.stack; }`,
		"subclass, caught":  `class X extends Error {} try { throw new X('x'); } catch (e) { return e.stack; }`,
		"aliased, rethrown": `var E = TypeError; try { try { throw E('x'); } finally {} } catch (e) { return e.stack; }`,
	} {
		t.Run(name, func(t *testing.T) {
			wantKind(t, one(t, body, Limits{}), KindDeterminism, false)
		})
	}
	// …and handed over to a promise handler, blinded there too
	src := `var leaked = ''; Promise.resolve().then(function () { var E = Error; throw E('x'); }).catch(function (e) { leaked = e.stack; }); function key(r) { return 'k:' + leaked; }`
	for _, r := range runAll(t, mustEngine(t, src, Limits{}), "a") {
		wantKind(t, r, KindDeterminism, false)
	}
}

// --- EACH DETERMINISM LAYER'S ORACLE STANDS ALONE ---

func TestDeterminismLayersStandAlone(t *testing.T) {
	// The engine layer alone (the JS refusals NOT installed): the
	// clock is a constant and the random source a fixed seed — three
	// fresh runtimes answer identically.
	code := `function key(r) { return JSON.stringify([Math.random(), Math.random(), Math.random(), Date.now(), new Date(12345).getTime(), +new Date('2001-02-03T04:05:06Z'), new Date(2020, 0, 2).getUTCFullYear(), new Date().toISOString()]); }`
	e, err := newEngine(code, Limits{}, layerEngine)
	if err != nil {
		t.Fatal(err)
	}
	got := runAll(t, e, "a", "b", "c")
	if got[0].Err != nil || got[0].Key != got[1].Key || got[0].Key != got[2].Key {
		t.Fatalf("the engine layer is not constant: %q %q %q (%v)", got[0].Key, got[1].Key, got[2].Key, got[0].Err)
	}
	// Date.now() is the epoch; the constructor still parses real dates
	for _, want := range []string{"946684800000", "12345", "981173106000", "2020", "2000-01-01T00:00:00.000Z"} {
		if !strings.Contains(got[0].Key, want) {
			t.Errorf("engine layer: %s lacks %s", got[0].Key, want)
		}
	}
	// The JS layer alone (the REAL clock underneath): still refused.
	js, err := newEngine(`function key(r) { return String(Date.now()) + Math.random(); }`, Limits{}, layerJS)
	if err != nil {
		t.Fatal(err)
	}
	wantKind(t, runAll(t, js, "a")[0], KindDeterminism, false)
}

// --- THE SLOT DEADLINE AND THE CALLER'S CANCEL ---

// Past the slot budget the batch stops: what ran reports its breach,
// the rest answer not_run — never a batch-wide classification of the
// answers already given.
func TestSlotDeadlineStopsTheBatch(t *testing.T) {
	e := mustEngine(t, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 25 * time.Millisecond, JobBudget: 400 * time.Millisecond})
	inputs := make([]string, 20)
	for i := range inputs {
		inputs[i] = fmt.Sprintf("r%d", i)
	}
	start := time.Now()
	got := runAll(t, e, inputs...)
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("the batch took %v: the slot deadline did not stop it", d)
	}
	walls, notRun := 0, 0
	for i, r := range got {
		var b *Breach
		if !errors.As(r.Err, &b) {
			t.Errorf("result %d: want a breach, got %v", i, r.Err)
			continue
		}
		switch b.Kind {
		case KindWall:
			walls++
		case KindNotRun:
			notRun++
		case KindDeadline:
		default:
			t.Errorf("result %d: unexpected kind %s", i, b.Kind)
		}
	}
	if walls == 0 || notRun == 0 {
		t.Errorf("want wall-capped results AND not-run results, got %d and %d", walls, notRun)
	}
}

// A caller's cancel is nobody's breach.
func TestCallerCancelIsNotABreach(t *testing.T) {
	e := mustEngine(t, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Millisecond, JobBudget: 10 * time.Second})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(35 * time.Millisecond)
		cancel()
	}()
	defer cancel()
	inputs := make([]string, 40)
	for i := range inputs {
		inputs[i] = fmt.Sprintf("r%d", i)
	}
	var stats Stats
	var got []Result
	start := time.Now()
	stats = e.KeyBatch(ctx, inputs, func(_ int, r Result) { got = append(got, r) })
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("the batch took %v: the cancel did not stop it", d)
	}
	if stats.Cancelled < 10 {
		t.Errorf("only %d results were cancelled (%+v): the cancel was lost", stats.Cancelled, stats)
	}
	seenCancel := false
	for i, r := range got {
		if errors.Is(r.Err, ErrCancelled) {
			seenCancel = true
			if IsBreach(r.Err) {
				t.Errorf("result %d: a cancel reported as a breach", i)
			}
			continue
		}
		if seenCancel {
			t.Errorf("result %d: a result ran past the cancel: %v", i, r.Err)
		}
		// before the cancel a spinner can only meet the wall cap
		var b *Breach
		if !errors.As(r.Err, &b) || b.Kind != KindWall {
			t.Errorf("result %d: before the cancel only wall breaches are expected, got %v", i, r.Err)
		}
	}
}

// --- CONTRACT ERRORS ---

func TestCompileErrors(t *testing.T) {
	var ce *CompileError
	_, err := NewEngine("function key(r) { return 1 +; }", Limits{})
	if !errors.As(err, &ce) || ce.Line != 1 || ce.Col == 0 {
		t.Errorf("syntax error: want a CompileError with a position, got %v", err)
	}
	_, err = NewEngine("function key(r) {\n  return (\n}", Limits{})
	if !errors.As(err, &ce) || ce.Line != 3 {
		t.Errorf("multi-line syntax error: want line 3, got %v", err)
	}
	_, err = NewEngine("//"+strings.Repeat("x", 70<<10), Limits{})
	if !errors.As(err, &ce) || !strings.Contains(ce.Msg, "cap") {
		t.Errorf("oversized code: want the cap named, got %v", err)
	}
	_, err = NewEngine("function key(r) { return '\xff'; }", Limits{})
	if !errors.As(err, &ce) || !strings.Contains(ce.Msg, "UTF-8") {
		t.Errorf("invalid UTF-8: %v", err)
	}
	// a source-map comment is ignored: no file is ever read
	if _, err := NewEngine("//# sourceMappingURL=/etc/passwd\nfunction key(r) { return 'k'; }", Limits{}); err != nil {
		t.Errorf("a sourceMappingURL must be ignored, got %v", err)
	}
}

// A deterministic top-level failure is reported once and re-reported
// without re-running the script.
func TestTopLevelFailureReportedOnce(t *testing.T) {
	thrower := mustEngine(t, `throw new Error('init failed');`, Limits{})
	for i, r := range runAll(t, thrower, "a", "b", "c", "d", "e") {
		var se *ScriptError
		if !errors.As(r.Err, &se) || se.Kind != KindScript || !strings.Contains(se.Msg, "Error: init failed") {
			t.Fatalf("result %d: %v", i, r.Err)
		}
		if i == 0 && se.Repeat {
			t.Fatal("the first report is not a repeat")
		}
		if i > 0 && (!se.Repeat || r.Steps != 0) {
			t.Fatalf("result %d: the script was re-run (repeat=%v, steps=%d)", i, se.Repeat, r.Steps)
		}
	}
	noFn := mustEngine(t, "function notKey(r) { for (;;) {} }", Limits{})
	for i, r := range runAll(t, noFn, "a", "b") {
		wantKind(t, r, KindNoKeyFn, false)
		if i > 0 && r.Steps != 0 {
			t.Fatalf("result %d: the script was re-run", i)
		}
	}
	// a top-level determinism violation too
	for i, r := range runAll(t, mustEngine(t, `Math.random(); function key(r) { return 'k'; }`, Limits{}), "a", "b") {
		wantKind(t, r, KindDeterminism, false)
		if i > 0 && r.Steps != 0 {
			t.Fatalf("result %d: the script was re-run", i)
		}
	}
	// a top-level step breach is re-measured: it is the budget's business
	for _, r := range runAll(t, mustEngine(t, `for (;;) {} function key(r) { return 'k'; }`, Limits{Steps: 1000}), "a", "b") {
		wantKind(t, r, KindStep, true)
		if r.Steps < 1000 {
			t.Fatalf("the step breach was not measured: %d", r.Steps)
		}
	}
}

func TestInputCap(t *testing.T) {
	e := mustEngine(t, `function key(r) { return 'len:' + r.length; }`, Limits{MaxInputBytes: 1024})
	wantKey(t, runAll(t, e, strings.Repeat("a", 1024))[0], "len:1024")
	wantKind(t, runAll(t, e, strings.Repeat("a", 1025))[0], KindInputTooLarge, false)
}

// --- THE CONSOLE (an author's aid, capped) ---

func TestConsoleCapture(t *testing.T) {
	r := one(t, `console.log('a', 1, [1, 2], { x: 1 }, undefined, null); console.error('e'); console.warn(42); return 'k';`, Limits{})
	if r.Console != "a 1 1,2 [object Object] undefined null\ne\n42\n" {
		t.Errorf("console: %q", r.Console)
	}
	r = one(t, `for (var i = 0; i < 1000; i++) console.log('x'.repeat(100)); return 'k';`, Limits{})
	if !strings.HasSuffix(r.Console, "…[console output truncated]\n") || len(r.Console) > DefaultConsoleBytes+64 {
		t.Errorf("console cap: %d bytes, tail %q", len(r.Console), r.Console[len(r.Console)-40:])
	}
	if r = one(t, `return 'k';`, Limits{}); r.Console != "" {
		t.Errorf("no console output expected, got %q", r.Console)
	}
}

// --- THE PINS ---

// EngineVersion names the goja and regexp2 the module graph resolved:
// an engine bump is a deliberate regrouping, never a silent one.
func TestEngineVersionMatchesModuleGraph(t *testing.T) {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		t.Skip("no build info")
	}
	var gojaV, regexp2V string
	for _, d := range bi.Deps {
		switch d.Path {
		case "github.com/dop251/goja":
			gojaV = d.Version
		case "github.com/dlclark/regexp2/v2":
			regexp2V = d.Version
		}
	}
	if gojaV == "" || regexp2V == "" {
		t.Fatalf("the module graph lacks the engine pins: goja=%q regexp2=%q", gojaV, regexp2V)
	}
	// v0.0.0-20261124180248-00ef7861e082 -> the commit's time stamp
	if !strings.Contains(gojaV, "20261124180248") || !strings.Contains(EngineVersion, "goja-20261124180248") {
		t.Errorf("EngineVersion %q does not name the resolved goja %q", EngineVersion, gojaV)
	}
	if !strings.Contains(EngineVersion, "regexp2-"+strings.TrimPrefix(regexp2V, "v")+".") {
		t.Errorf("EngineVersion %q does not name the resolved regexp2 %q", EngineVersion, regexp2V)
	}
}

// --- EQUIVALENCE: the AST pass does not change what a program computes ---

func TestInstrumentationPreservesSemantics(t *testing.T) {
	programs := map[string]string{
		"labelled loops":      `function key(r) { var s = ''; outer: for (var i = 0; i < 3; i++) { for (var j = 0; j < 3; j++) { if (j == 1) continue outer; if (i == 2) break outer; s += '' + i + j; } } return s; }`,
		"do-while continue":   `function key(r) { var i = 0, s = ''; do { i++; if (i % 2) continue; s += i; } while (i < 6); return s; }`,
		"for-in / for-of":     `function key(r) { var o = { a: 1, b: 2 }, s = ''; for (var k in o) { s += k; } for (const [a, b] of [[1, 2], [3, 4]]) { s += '' + a + b; } for (const { x } of [{ x: 5 }]) { s += x; } return s; }`,
		"try/catch/finally":   `function key(r) { function f() { try { return 'try'; } finally { return 'fin'; } } function g() { var s = ''; try { throw 1; } catch (e) { s += 'c' + e; } finally { s += 'f'; } return s; } return f() + g(); }`,
		"catch var, labelled": `function key(r) { var s = ''; lbl: try { throw new Error('x'); } catch (e) { var e = 1; s += e; break lbl; } finally { s += 'f'; } return s; }`,
		"switch fallthrough":  `function key(r) { var s = ''; for (var i = 0; i < 4; i++) { switch (i) { case 0: case 1: s += 'a'; break; case 2: s += 'c'; default: s += 'd'; } } return s; }`,
		"generators":          `function key(r) { function* g() { for (let i = 0; i < 3; i++) yield i; } var s = ''; for (const v of g()) s += v; return s; }`,
		"classes":             `function key(r) { class A { static calls = 0; static { A.base = 'B'; } #v = 1; get v() { return this.#v; } ['m' + 'x'](a = 2) { return a * 2; } } class C extends A { constructor() { super(); } } const c = new C(); return A.base + c.v + c.mx() + c.mx(3); }`,
		"closures in loops":   `function key(r) { var fns = []; for (let i = 0; i < 3; i++) fns.push(() => i); return fns.map(f => f()).join(''); }`,
		"finally overrides":   `function key(r) { function f() { try { try { throw 'inner'; } finally { throw 'outer'; } } catch (e) { return e; } } return f(); }`,
		"exception text":      `function key(r) { try { null.x; } catch (e) { return e.constructor.name + ':' + e.message; } }`,
		// ("with statement" was pinned here as supported until the
		// ruling: it is refused at compile time — TestWithStatementIsRefused)
		"error objects":         `function key(r) { var e = new TypeError('t'); try { throw e; } catch (x) { return x === e ? x.name + '|' + x.message : 'not same'; } }`,
		"catch param reassign":  `function key(r) { try { throw 'a'; } catch (e) { e = 'b'; return e; } }`,
		"rest in catch":         `function key(r) { try { throw { code: 7, rest: 1 }; } catch ({ code, ...rest }) { return '' + code + rest.rest; } }`,
		"arrow defaults":        `function key(r) { return '' + (function (a = (() => 5)()) { return a; })() + ((b = (() => 6)()) => b)(); }`,
		"async returns promise": `function key(r) { return typeof (async function () { return 1; })().then; }`,
		"regex in loops":        `function key(r) { var s = ''; for (var i = 0; i < 3; i++) { s += 'a1b2'.replace(/\d/g, '#'); } return s; }`,

		// THE DIRECTIVE PROLOGUE: the step call goes after it, so a
		// function's "use strict" stays a directive (ahead of it the
		// function turned sloppy: `this` became the global object)
		"use strict, this":           `function key(r){"use strict"; return String(this===undefined)}`,
		"use strict, assignment":     `function key(r){ "use strict"; try { undeclaredA = 1; return 'sloppy'; } catch (e) { return 'strict'; } }`,
		"use strict, callee":         `function key(r) { function f() { "use strict"; try { return typeof arguments.callee; } catch (e) { return 'strict'; } } return f(); }`,
		"directives, several":        `function key(r) { function f() { "one"; "use strict"; try { undeclaredB = 1; return 'sloppy'; } catch (e) { return 'strict'; } } return f(); }`,
		"directive in a method":      `function key(r) { var o = { m: function () { "use strict"; return this === undefined; } }; return String(o.m()); }`,
		"directive in a getter":      `function key(r) { var o = { get x() { "use strict"; try { undeclaredC = 1; return 'sloppy'; } catch (e) { return 'strict'; } } }; return o.x; }`,
		"directive in a class":       `function key(r) { class A { m() { "use strict"; try { undeclaredD = 1; return 'sloppy'; } catch (e) { return 'strict'; } } } return new A().m(); }`,
		"directive in a generator":   `function key(r) { function* g() { "use strict"; yield this === undefined; } return String([...g()][0]); }`,
		"directive in a constructor": `function key(r) { function C() { "use strict"; try { undeclaredE = 1; return 'sloppy'; } catch (e) { return 'strict'; } } return new C() ? 'built' : 'no'; }`,
		"directive in arrow block":   `function key(r) { var f = () => { "use strict"; try { undeclaredF = 1; return 'sloppy'; } catch (e) { return 'strict'; } }; return f(); }`,
		"directive in static block":  `function key(r) { class A { static { "use strict"; try { undeclaredG = 1; this.s = 'sloppy'; } catch (e) { this.s = 'strict'; } } } return A.s; }`,
		"string after code":          `function key(r) { function f() { var x = 1; "use strict"; try { undeclaredH = 1; return 'sloppy'; } catch (e) { return 'strict'; } } return f(); }`,

		// THE EXPRESSION-BODIED ARROW is braced: `{ step(); return expr; }`
		// — it must still be the same function
		"expression arrows":        `function key(r) { var fns = [x => x * 2, (a, b) => a + b, () => 'c']; return fns[0](2) + fns[1](1, 2) + fns[2](); }`,
		"arrow this":               `function key(r) { var o = { v: 7, m: function () { return (() => this.v)(); } }; return String(o.m()); }`,
		"arrow arguments":          `function key(r) { function f() { return (() => arguments[0])(); } return String(f(9)); }`,
		"arrow new.target":         `function key(r) { function F() { return (() => new.target)(); } return String(new F() === F); }`,
		"arrow as then handler":    `function key(r) { var o = ''; (async function () { await 1; })().then(v => { o = 'ok'; }); return typeof Promise.resolve(1).then(x => x); }`,
		"nested expression arrows": `function key(r) { var add = a => b => a + b; var compose = f => g => x => f(g(x)); return String(add(1)(2) + compose(x => x * 2)(x => x + 1)(5)); }`,
		"async expression arrow":   `function key(r) { return typeof (async x => x + 1)(1).then; }`,
		"arrow throwing":           `function key(r) { try { return [1].map(x => null.y)[0]; } catch (e) { return 'caught:' + e.constructor.name; } }`,
	}
	for name, src := range programs {
		raw, rawErr := runRaw(t, src, okInput)
		got := runAll(t, mustEngine(t, src, Limits{}), okInput)[0]
		if rawErr != nil {
			var se *ScriptError
			if !errors.As(got.Err, &se) || !strings.HasPrefix(rawErr.Error(), se.Msg) {
				t.Errorf("%s: raw error %q, engine %v", name, rawErr.Error(), got.Err)
			}
			continue
		}
		if got.Err != nil || got.Key != raw {
			t.Errorf("%s: raw %q, engine %q (%v)", name, raw, got.Key, got.Err)
		}
	}
}

// runRaw runs a program on a bare goja runtime — no step oracle, no
// purity layers: the equivalence reference.
func runRaw(t *testing.T, src, input string) (string, error) {
	t.Helper()
	prog, err := goja.Compile("detector", src, false)
	if err != nil {
		t.Fatalf("%v", err)
	}
	rt := goja.New()
	if _, err := rt.RunProgram(prog); err != nil {
		return "", err
	}
	fn, ok := goja.AssertFunction(rt.Get("key"))
	if !ok {
		t.Fatal("key is not a function")
	}
	v, err := fn(nil, rt.ToValue(input))
	if err != nil {
		return "", err
	}
	if s, ok := v.(goja.String); ok {
		return s.String(), nil
	}
	return v.String(), nil
}

// --- the cost of the pipeline (on demand: go test -bench) ---

func BenchmarkKeyReference(b *testing.B) {
	inputs, _ := readGolden(b)
	e, err := NewEngine(referenceJS(b), Limits{})
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if r := e.Key(context.Background(), inputs[i%len(inputs)]); r.Err != nil {
			b.Fatal(r.Err)
		}
	}
}
