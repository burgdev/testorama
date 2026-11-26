// Package script is the JS detector runtime (openspec
// add-js-detector-runtime): the engine that runs tenant-authored
// detector code over one result at a time and answers a readable key.
//
// # The engine ruling
//
// The vendored QuickJS-WASM module (engine/, pinned by checksum, its
// import-section parse test in imports_test.go) is the spike's artifact:
// wazero MISSED the floor (design.md, THE SPIKE RECORD) and the goja
// child is the engine that ships. The wasm path is not built; the
// artifact stays pinned for the day the engine question reopens.
//
// goja runs IN A RE-EXEC'D CHILD of the server binary (the
// `sandbox-worker` subcommand — cmd/testorama-srv), a WARM child per
// pool slot — job over job, the spike's long-lived-child assumption —
// under kernel rlimits the child itself puts in force before anything
// else (go1.27 has no fork-time handoff: a child started without the
// address-space ceiling lowers it and replaces its image at once; a
// child started under it applies every OTHER limit just the same). The
// child speaks a length-prefixed JSON protocol on stdin/stdout with its
// parent and reports its limits in its greeting, which the parent
// checks — fail closed. The parent SIGKILLs a child that misses the
// slot budget and its grace, and a slot replaces its child only after a
// death, a kill, a broken wire, or a retirement: RLIMIT_CPU counts a
// process's whole life, so a child reports its CPU time with every tally
// and retires at half its allowance, before the limit can end a healthy
// job. The wazero path is not built.
//
// # The layers, each with its own oracle (engine_test.go, worker_test.go)
//
//   - DETERMINISM (purity.go): a fresh goja.Runtime per key(result) —
//     the strictest purity shape the spike measured (+47µs over the
//     frozen shape, 29x inside the floor). Date, Math.random,
//     performance, Intl, WeakRef, FinalizationRegistry and dynamic code
//     (eval, the Function family) are REPLACED by one refusing function
//     whose use halts the result as a determinism violation. Error-stack
//     capture refuses three ways: a caught error is blinded before its
//     handler runs, a directly created one at its constructor (the AST
//     pass), and every reason the engine hands a promise handler before
//     the handler runs (the then wrapper) — an engine-made error never
//     reaches a key with its stack. THE BOUNDARY, a ruling: an error the
//     script creates without the direct spelling (an aliased or
//     subclassed constructor) and never catches keeps the stack of its
//     own creation site — the script's own frames and a bare "native", a
//     pure function of its source (engine_test.go pins it). The engine
//     layer beneath carries a constant clock and a fixed-seed random
//     source as defence in depth — either layer's oracle stands alone.
//   - THE STEP ORACLE (instrument.go): goja has no instruction counter,
//     so the deterministic op-count budget is an AST pass that plants an
//     unforgeable step call at every loop body and every function body —
//     AFTER a body's directive prologue, so "use strict" stays one — and
//     braces an expression-bodied arrow (`x => expr` is
//     `{ step(); return expr; }`: a native loop driving it is a loop).
//     The step call counts and, past the budget, interrupts the VM. The
//     oracle cannot be tampered with: its two names are non-writable,
//     non-configurable globals (purity.go), and the with statement — the
//     one construct that shadows a global — is REFUSED at compile time
//     (a ruling: no `with` in a detector).
//   - THE INTERRUPT (interrupt.go): the slot deadline, the per-result
//     wall cap and the caller's cancel reach the running VM through
//     goja's vm.Interrupt — checked by the interpreter on every
//     instruction. A native call that never returns is blind to it.
//   - THE HARD LIMITS (worker.go, limits_*.go, rlimit_*.go): RLIMIT_AS,
//     RLIMIT_CPU, RLIMIT_NOFILE, RLIMIT_FSIZE and RLIMIT_CORE — all five
//     applied unconditionally; the address-space ceiling (THE memory
//     limit: a Go heap honours it because the runtime reserves before
//     it commits — limits.go), the CPU limit and the two file limits
//     are reported in the greeting and checked by the parent (CORE is
//     applied, not reported) — and the parent's
//     SIGKILL end what the interrupt cannot: a single native call
//     allocating or spinning (the measured case:
//     [].reduce.call({length: 1e9}, fn) runs 78s of native code without
//     ever calling fn).
//   - THE REGEX ORACLE: this goja revision builds every RegExp on
//     regexp2, so regexp2's MatchTimeout (a process-wide default set
//     before any compile) reaches every pattern the script compiles,
//     literals included.
//   - THE STACK LIMIT: goja's max call-stack depth throws an
//     uncatchable StackOverflowError — deep recursion is a script
//     failure, never a lost process.
//
// # The pool (pool.go)
//
// The CPU pool bounds concurrency (default min(4, GOMAXPROCS)), orders
// consumer work above the seed job above previews, admits one preview
// per org at a time (the overflow is the 429 detector_preview_rate_limited)
// and starts the slot budget when a slot's worker has greeted — neither a
// queue wait nor the spawn of a cold worker counts against a script. The
// parent's slot deadline and the child's own budget are two clocks;
// whichever fires first, an overrun is the breaker's breach (the cancel
// frame names the slot deadline, and the parent settles a cancel under
// its own deadline as one) — never the caller's withdraw.
//
// This package imports no other internal package: triage (and its
// consumer) may import it freely. The budget sentinel lives here as a
// leaf (ErrDetectorBudget) for triage to re-export.
package script

// EngineVersion names the execution semantics a key was computed under
// (the generation tag's engineVer — an engine bump IS a deliberate
// regrouping): the goja pin, the regexp2 pin and the runtime pipeline
// revision (the instrumentation + purity layers above). pinned_test.go
// asserts the first two against the module graph.
const EngineVersion = "goja-20261124180248.regexp2-2.11.0.rt1"
