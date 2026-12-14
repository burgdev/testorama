package script

// purity.go — THE DETERMINISM LAYER. Two layers, each with its own
// oracle (engine_test.go):
//
//   - THE JS LAYER refuses: Date, Math.random, performance, Intl,
//     WeakRef, FinalizationRegistry and dynamic code (eval, the Function
//     family) are replaced BEFORE the script's top level runs, by
//     functions whose use halts the result — uncatchably, through any
//     try/catch — as a determinism violation (or a dynamic-code
//     refusal). Error-stack capture refuses three ways: a caught error is
//     blinded before its handler runs and a directly created one before
//     it escapes its constructor (instrument.go), and every reason the
//     engine hands a promise handler is blinded before the handler runs
//     (THE PROMISE BLIND below) — an engine-made error never reaches a
//     key with its stack. THE BOUNDARY, a ruling (engine_test.go,
//     TestErrorStackRefusalBoundary): an error the script creates WITHOUT
//     the direct spelling — an aliased or subclassed constructor — and
//     never catches keeps the stack of its own creation site: the
//     script's own frames and a bare "native", a pure function of its
//     source.
//   - THE ENGINE LAYER underneath carries a constant clock and a
//     fixed-seed random source, so a path that bypassed the JS layer
//     would still answer constants — the second pass still matches.
//
// Everything here is per result (a fresh runtime is the purity law), so
// it is built from as FEW JS objects as possible: a Go function object
// costs ~5µs to create in goja, a property write ~0.3µs. Three
// function objects per result: step+redact (one object, dispatched on
// the argument count — no source can name them), the refusing function
// (shared by every banned name), and the console sink.

import (
	"math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
	"github.com/dop251/goja/parser"
)

type layers uint8

const (
	layerJS     layers = 1 << iota // the refusing functions + redaction + console
	layerEngine                    // the constant clock + fixed-seed random
	layerBoth   = layerJS | layerEngine
)

// codegenMark is what the dynamic-code wrapper hands the refusing
// function to tell a codegen refusal from a nondeterminism one.
const codegenMark = " testorama:codegen"

// epoch is the engine layer's constant clock.
var epoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// runState is one result's accounting, bound to its runtime.
type runState struct {
	rt     *goja.Runtime
	limits Limits
	steps  int64
	spent  bool
	rng    *rand.Rand

	console consoleSink
	blind   goja.Value // the stack-refusing accessor, created on first redaction
}

func newRunState(lim Limits) *runState {
	// a fixed-seed PCG: the sequence is guaranteed stable across Go versions
	rng := rand.New(rand.NewPCG(0x74657374, 0x6f72616d61)) //nolint:gosec // the determinism law: a FIXED-SEED source is the requirement, not a weakness
	return &runState{limits: lim, rng: rng,
		console: consoleSink{cap: lim.ConsoleBytes}}
}

// setupRuntime installs the step oracle and the layers on a fresh
// runtime. st.rt is set.
func (e *Engine) setupRuntime(rt *goja.Runtime, st *runState) {
	st.rt = rt
	rt.SetMaxCallStackSize(e.limits.MaxCallStack)
	rt.SetParserOptions(parser.WithDisableSourceMaps)
	s := snippets()

	// step + redact: no argument = a step, one argument = a redaction.
	// Neither name can appear in source (a leading space) — and neither
	// can be replaced or removed: a global the runtime merely SET is
	// writable and configurable, and source reaches it by string:
	// globalThis[" testorama:step"] = Math.abs silently retired the
	// oracle (a loop then ran uncounted). Defined NON-WRITABLE and
	// NON-CONFIGURABLE, an overwrite is refused and a delete returns
	// false (or, in strict code, throws) — the oracle is a fact of the
	// runtime, not a variable in it. The step oracle is not a purity
	// layer: it is installed in every mode.
	stepRedact, _ := rt.ToValue(func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) == 0 {
			st.step()
			return goja.Undefined()
		}
		return st.redact(call.Argument(0))
	}).(*goja.Object)
	global := rt.GlobalObject()
	_ = global.DefineDataProperty(stepName, stepRedact, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_FALSE)
	_ = global.DefineDataProperty(redactName, stepRedact, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_FALSE)

	// THE ENGINE LAYER: a constant clock and a fixed-seed random source.
	if e.layers&layerEngine != 0 {
		rt.SetRandSource(st.rand)
		rt.SetTimeSource(constantNow)
	}
	if e.layers&layerJS == 0 {
		return
	}

	// THE JS LAYER.

	// The refusing function: every banned API is this one object. Its
	// Go signature is goja's native-constructor form, so `new Date()`
	// and `Date()` refuse alike.
	ban, _ := rt.ToValue(func(call goja.ConstructorCall) *goja.Object {
		kind := KindDeterminism
		if str, ok := call.Argument(0).(goja.String); ok && str.String() == codegenMark {
			kind = KindCodegen
		}
		st.refuse(kind)
		return nil
	}).(*goja.Object)
	// Date's statics: `Date.now()` is the canonical clock read.
	_ = ban.Set("now", ban)
	_ = ban.Set("parse", ban)
	_ = ban.Set("UTC", ban)
	for _, name := range []string{"Date", "WeakRef", "FinalizationRegistry"} {
		_ = rt.Set(name, ban)
	}
	// namespaces: EVERY property is the refusing function, so
	// `new Intl.NumberFormat()` and `performance.now()` refuse alike
	ns := &refusingNamespace{fn: ban}
	_ = rt.Set("Intl", rt.NewDynamicObject(ns))
	_ = rt.Set("performance", rt.NewDynamicObject(ns))
	if m, ok := rt.Get("Math").(*goja.Object); ok {
		_ = m.Set("random", ban)
	}
	banCodegen(rt, ban)

	// the harness: a console over one native sink (JS stringification
	// stays JS's) and the promise blind over the step/redact function.
	sink, _ := rt.ToValue(func(call goja.FunctionCall) goja.Value {
		if str, ok := call.Argument(0).(goja.String); ok {
			st.console.write(str.String())
		}
		return goja.Undefined()
	}).(*goja.Object)
	harness, err := rt.RunProgram(s.harness)
	if mk, ok := goja.AssertFunction(harness); ok && err == nil {
		if obj, err := mk(nil, sink, stepRedact); err == nil {
			_ = rt.Set("console", obj)
		}
	}
}

// banCodegen replaces eval and every string-compiling constructor with
// a JS closure over the refusing function (the closure hands it the
// codegen mark). goja's direct-eval opcode only compiles when the
// callee IS the intrinsic eval, so the replaced binding is called as
// an ordinary function. The real Function.prototype stays reachable and
// complete: the wrapper carries it as its `prototype`, and every
// function prototype's `constructor` points at the wrapper.
func banCodegen(rt *goja.Runtime, ban goja.Value) {
	s := snippets()
	orig, ok := rt.Get("Function").(*goja.Object)
	if !ok {
		return
	}
	proto, _ := orig.Get("prototype").(*goja.Object)
	wrapper := goja.Undefined()
	wrapFn, err := rt.RunProgram(s.codegenWrap)
	if mk, ok := goja.AssertFunction(wrapFn); ok && err == nil {
		wrapper, _ = mk(nil, ban)
	}
	_ = rt.Set("Function", wrapper)
	_ = rt.Set("eval", wrapper)
	if w, ok := wrapper.(*goja.Object); ok {
		// a plain function's `prototype` is non-configurable but writable
		_ = w.DefineDataProperty("prototype", proto, goja.FLAG_TRUE, goja.FLAG_FALSE, goja.FLAG_FALSE)
	}
	if proto != nil {
		_ = proto.DefineDataProperty("constructor", wrapper, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_FALSE)
	}
	// (async function(){}).constructor and (function*(){}).constructor
	// are string-compiling constructors too.
	for _, p := range []*goja.Program{s.asyncFn, s.generatorFn} {
		v, err := rt.RunProgram(p)
		if err != nil {
			continue
		}
		if o, ok := v.(*goja.Object); ok {
			if fp := o.Prototype(); fp != nil {
				_ = fp.DefineDataProperty("constructor", wrapper, goja.FLAG_FALSE, goja.FLAG_FALSE, goja.FLAG_FALSE)
			}
		}
	}
}

// refusingNamespace is a dynamic object whose every property is the
// refusing function (a Proxy without a Proxy: one Go-backed object).
type refusingNamespace struct{ fn goja.Value }

func (n *refusingNamespace) Get(string) goja.Value       { return n.fn }
func (n *refusingNamespace) Has(string) bool             { return true }
func (n *refusingNamespace) Set(string, goja.Value) bool { return false }
func (n *refusingNamespace) Delete(string) bool          { return false }
func (n *refusingNamespace) Keys() []string              { return nil }

// step counts one loop iteration or function entry; past the budget it
// interrupts the VM (the halt lands on the next instruction).
func (st *runState) step() {
	st.steps++
	if st.steps > st.limits.Steps && !st.spent {
		st.spent = true
		st.rt.Interrupt(&interruptReason{kind: KindStep, breach: true,
			msg: "the step budget is spent (a loop or a recursion that does not converge)", steps: st.steps})
	}
}

// refuse halts the result: the interrupt is uncatchable from JS.
func (st *runState) refuse(kind Kind) {
	var msg string
	switch kind {
	case KindCodegen:
		msg = "dynamic code is refused (eval and the Function constructors): a detector is a pure function of its source"
	default:
		msg = "a non-deterministic API is refused (Date, Math.random, performance, Intl, WeakRef, FinalizationRegistry): a detector is a pure function of its input"
	}
	st.rt.Interrupt(&interruptReason{kind: kind, msg: msg, steps: st.steps})
}

// redact blinds an Error instance's `stack` before user code reads
// it: the lazily-added own property is replaced by an accessor whose
// get (and set) refuse.
func (st *runState) redact(v goja.Value) goja.Value {
	obj, ok := v.(*goja.Object)
	if !ok || obj.ClassName() != "Error" {
		return v
	}
	if st.blind == nil {
		st.blind = st.rt.ToValue(func(goja.FunctionCall) goja.Value {
			st.refuse(KindDeterminism)
			return goja.Undefined()
		})
	}
	_ = obj.DefineAccessorProperty("stack", st.blind, st.blind, goja.FLAG_TRUE, goja.FLAG_FALSE)
	return v
}

func constantNow() time.Time { return epoch }

func (st *runState) rand() float64 { return st.rng.Float64() }

// consoleSink keeps at most `cap` bytes of a script's console output.
type consoleSink struct {
	cap  int
	buf  strings.Builder
	full bool
}

func (c *consoleSink) write(s string) {
	if c.full {
		return
	}
	c.buf.WriteString(s)
	c.buf.WriteByte('\n')
	if c.buf.Len() > c.cap {
		c.truncate()
	}
}

func (c *consoleSink) truncate() {
	s := c.buf.String()
	if len(s) > c.cap {
		s = s[:c.cap]
	}
	c.buf.Reset()
	c.buf.WriteString(s)
	c.buf.WriteString("…[console output truncated]\n")
	c.full = true
}

func (c *consoleSink) String() string { return c.buf.String() }

// The precompiled snippets: fixed code (compiled once per process with
// plain goja.Compile — no step oracle needed: none of it loops) run
// once per runtime to create the JS-shaped pieces above.
type snippetSet struct {
	codegenWrap *goja.Program
	asyncFn     *goja.Program
	generatorFn *goja.Program
	harness     *goja.Program
}

var (
	snippetOnce sync.Once
	snippetVal  snippetSet
)

func snippets() snippetSet {
	snippetOnce.Do(func() {
		snippetVal = snippetSet{
			codegenWrap: goja.MustCompile("purity", `(function (refuse) { return function () { refuse(" testorama:codegen"); }; })`, false),
			asyncFn:     goja.MustCompile("purity", `(async function () {})`, false),
			generatorFn: goja.MustCompile("purity", `(function* () {})`, false),
			harness: goja.MustCompile("purity", `(function (sink, redact) {
	var show = function (x) { return x === undefined ? 'undefined' : x === null ? 'null' : String(x); };
	var write = function () { sink(Array.prototype.map.call(arguments, show).join(' ')); };

	// THE PROMISE BLIND. A rejection reason reaches script code only
	// through a handler registered with then — catch, finally and every
	// combinator go through that property — so that is where it is
	// blinded, before the handler runs. The blind sits on the error
	// instance: it holds wherever the handler stores it. The engine's own
	// containers are opened one level (allSettled's {status, reason},
	// Promise.any's AggregateError and its errors, an array of
	// settlements). Descriptors are read, never properties: no getter
	// of the script's runs here.
	var own = Object.getOwnPropertyDescriptor;
	var blind = function (v) {
		redact(v);
		if (v === null || typeof v !== 'object') { return; }
		var d = own(v, 'reason');
		if (d && 'value' in d) { redact(d.value); }
		d = own(v, 'errors');
		if (d && 'value' in d && Array.isArray(d.value)) { for (var i = 0; i < d.value.length && i < 1000; i++) { redact(d.value[i]); } }
		if (Array.isArray(v)) {
			for (var j = 0; j < v.length && j < 1000; j++) {
				var r, s = own(v, String(j));
				if (s && 'value' in s && s.value !== null && typeof s.value === 'object') { r = own(s.value, 'reason'); }
				if (r && 'value' in r) { redact(r.value); }
			}
		}
	};
	var guard = function (handler) { return function (v) { blind(v); return handler(v); }; };
	// (the original is named apart: a named function expression binds its
	// own name inside itself)
	var original = Promise.prototype.then;
	Promise.prototype.then = function then(onFulfilled, onRejected) {
		return original.call(this, typeof onFulfilled === 'function' ? guard(onFulfilled) : onFulfilled,
			typeof onRejected === 'function' ? guard(onRejected) : onRejected);
	};
	return { log: write, info: write, warn: write, error: write, debug: write, trace: write };
})`, false),
		}
	})
	return snippetVal
}
