package main

// enginehost.go — the spike's wazero host: the runtime with the
// design's named settings, the STUB-WASI module (constant clock,
// fixed-seed random, fd_write discarded, the EBADF/ENOSYS extras,
// zero path_*/sock_*/poll_oneoff), the env.should_interrupt budget
// import, and the (ptr,len) ABI client over the vendored engine.
//
// This file is the spike's working copy of what task 2 lands as
// internal/script/{engine,wasi}.go — kept in the bench module so the
// main go.mod stays wazero-free until the decision rides the
// master's landing.

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

const (
	// wazero's hard memory ceiling: 1024 pages = 64MB (the design's
	// named WithMemoryLimitPages setting).
	wasmMemoryLimitPages = 1024
	// QuickJS's own limits (the design's named settings).
	jsMemoryLimit = 48 << 20
	jsStackLimit  = 768 << 10
	// The interrupt budget: polls (quickjs-ng polls every 10_000 ops).
	// Generous for the bench — the budget's COST stays on, the trip
	// never happens; task 3 wires the real op-count + wall deadline.
	interruptPollBudget = 1 << 20
)

// errno values the stubs answer with (WASI preview1).
const (
	errnoSuccess = 0
	errnoEBADF   = 8
	errnoENOSYS  = 52
)

// Engine is one wazero runtime + the compiled vendored module. One
// Engine per worker lane: the interrupt budget and the fixed-seed
// random state are per-Engine, so lanes never share host state.
type Engine struct {
	rt       wazero.Runtime
	compiled wazero.CompiledModule
	mode     string

	nextID  atomic.Int64
	budget  atomic.Int64 // interrupt polls remaining
	rngSeed uint64       // fixed-seed random_get state
}

func NewEngine(ctx context.Context, interpreter bool, wasm []byte) (*Engine, error) {
	cfg := wazero.NewRuntimeConfig().WithCloseOnContextDone(true).
		WithMemoryLimitPages(wasmMemoryLimitPages)
	e := &Engine{rngSeed: 0x9E3779B97F4A7C15}
	e.mode = "compiler"
	if interpreter {
		cfg = wazero.NewRuntimeConfigInterpreter().WithCloseOnContextDone(true).
			WithMemoryLimitPages(wasmMemoryLimitPages)
		e.mode = "interpreter"
	}
	e.rt = wazero.NewRuntimeWithConfig(ctx, cfg)

	if err := e.instantiateStubWASI(ctx); err != nil {
		e.rt.Close(ctx)
		return nil, err
	}
	if err := e.instantiateEnv(ctx); err != nil {
		e.rt.Close(ctx)
		return nil, err
	}
	c, err := e.rt.CompileModule(ctx, wasm)
	if err != nil {
		e.rt.Close(ctx)
		return nil, fmt.Errorf("compile vendored engine: %w", err)
	}
	e.compiled = c
	return e, nil
}

func (e *Engine) Close(ctx context.Context) { e.rt.Close(ctx) }

// resetBudget arms the interrupt poll budget before a host-driven
// operation (eval, compile, call — everything that runs JS).
func (e *Engine) resetBudget() { e.budget.Store(interruptPollBudget) }

// instantiateStubWASI builds the stub-WASI host module. Nothing here
// touches a path, a socket or a poll — the allowlist names only.
func (e *Engine) instantiateStubWASI(ctx context.Context) error {
	b := e.rt.NewHostModuleBuilder("wasi_snapshot_preview1")

	// clock_time_get: the CONSTANT clock (determinism law — any
	// time-based interrupt inside the sandbox is impossible by
	// construction; the interrupt import is the host's call).
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, id uint32, precision uint64, timePtr uint32) uint32 {
		mod.Memory().WriteUint64Le(timePtr, 1_000_000_000) // fixed
		return errnoSuccess
	}).Export("clock_time_get")

	// random_get: the fixed-seed fill (deterministic per engine).
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, bufPtr uint32, bufLen uint32) uint32 {
		if !mod.Memory().Write(bufPtr, e.fixedSeedBytes(bufLen)) {
			return errnoENOSYS
		}
		return errnoSuccess
	}).Export("random_get")

	// fd_write: to nowhere — the bytes are discarded, the count honest.
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, fd, iovs, iovsLen, nwrittenPtr uint32) uint32 {
		var total uint32
		for i := uint32(0); i < iovsLen; i++ {
			buf, ok := mod.Memory().ReadUint32Le(iovs + i*8)
			if !ok {
				return errnoEBADF
			}
			l, ok := mod.Memory().ReadUint32Le(iovs + i*8 + 4)
			if !ok {
				return errnoEBADF
			}
			_ = buf
			total += l
		}
		mod.Memory().WriteUint32Le(nwrittenPtr, total)
		return errnoSuccess
	}).Export("fd_write")

	// proc_exit: a no-op for the spike. The only reachable caller is
	// the crt's exit(0) after _start's empty main returns; user JS has
	// no exit (no quickjs-libc). Task 2's wasi.go turns this into the
	// trap the design names, with _start treated as the benign exit.
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, code uint32) {
	}).Export("proc_exit")

	// args/environ: empty (no arguments, no environment).
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, argv, argvBuf uint32) uint32 {
		return errnoSuccess
	}).Export("args_get")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, argcPtr, argvLenPtr uint32) uint32 {
		mod.Memory().WriteUint32Le(argcPtr, 0)
		mod.Memory().WriteUint32Le(argvLenPtr, 0)
		return errnoSuccess
	}).Export("args_sizes_get")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, environ, environBuf uint32) uint32 {
		return errnoSuccess
	}).Export("environ_get")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, nEnvironPtr, environLenPtr uint32) uint32 {
		mod.Memory().WriteUint32Le(nEnvironPtr, 0)
		mod.Memory().WriteUint32Le(environLenPtr, 0)
		return errnoSuccess
	}).Export("environ_sizes_get")

	// The extras: EBADF (no fds, no preopens), ENOSYS (not seekable).
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, fd uint32) uint32 {
		return errnoEBADF
	}).Export("fd_close")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, fd, statPtr uint32) uint32 {
		return errnoEBADF
	}).Export("fd_fdstat_get")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, fd, prestatPtr uint32) uint32 {
		return errnoEBADF
	}).Export("fd_prestat_get")
	b.NewFunctionBuilder().WithFunc(func(ctx context.Context, mod api.Module, fd uint32, offset uint64, whence uint32, newOffsetPtr uint32) uint32 {
		return errnoENOSYS
	}).Export("fd_seek")

	_, err := b.Instantiate(ctx)
	return err
}

// instantiateEnv builds the env module with the ONE named import:
// should_interrupt — answered from the deterministic op-count budget
// (the wall deadline joins in task 3; the poll's cost is always on).
func (e *Engine) instantiateEnv(ctx context.Context) error {
	_, err := e.rt.NewHostModuleBuilder("env").
		NewFunctionBuilder().WithFunc(func(ctx context.Context) uint32 {
		if e.budget.Add(-1) < 0 {
			return 1 // interrupt: JS throws, the call fails closed
		}
		return 0
	}).Export("should_interrupt").
		Instantiate(ctx)
	return err
}

// fixedSeedBytes fills deterministically (splitmix64 over the seed).
func (e *Engine) fixedSeedBytes(n uint32) []byte {
	out := make([]byte, n)
	s := e.rngSeed
	for i := uint32(0); i < n; i++ {
		s += 0x9E3779B97F4A7C15
		z := s
		z ^= z >> 30
		z *= 0xBF58476D1CE4E5B9
		z ^= z >> 27
		z *= 0x94D049BB133111EB
		z ^= z >> 31
		out[i] = byte(z)
	}
	return out
}

// Instance is one module instance of the vendored engine (the ABI
// client). Fresh-instance arms create/close these per result.
type Instance struct {
	eng *Engine
	mod api.Module
	mem api.Memory

	malloc, free                                             api.Function
	rtInit, rtDispose                                        api.Function
	ctxNew, ctxFree                                          api.Function
	ctxEval, ctxCompile, ctxEvalBytecode, ctxFreeze, ctxCall api.Function
	outPtr, outLen, errPtr, errLen                           api.Function
}

func (e *Engine) NewInstance(ctx context.Context) (*Instance, error) {
	name := fmt.Sprintf("tjs-%d", e.nextID.Add(1))
	m, err := e.rt.InstantiateModule(ctx, e.compiled, wazero.NewModuleConfig().WithName(name))
	if err != nil {
		return nil, fmt.Errorf("instantiate engine: %w", err)
	}
	i := &Instance{eng: e, mod: m, mem: m.Memory()}
	f := func(n string) api.Function {
		fn := m.ExportedFunction(n)
		if fn == nil {
			panic(fmt.Sprintf("engine export %s missing", n)) // vendored ABI is pinned by tests
		}
		return fn
	}
	i.malloc, i.free = f("malloc"), f("free")
	i.rtInit, i.rtDispose = f("tjs_rt_init"), f("tjs_rt_dispose")
	i.ctxNew, i.ctxFree = f("tjs_ctx_new"), f("tjs_ctx_free")
	i.ctxEval, i.ctxCompile, i.ctxEvalBytecode = f("tjs_ctx_eval"), f("tjs_ctx_compile"), f("tjs_ctx_eval_bytecode")
	i.ctxFreeze, i.ctxCall = f("tjs_ctx_freeze"), f("tjs_ctx_call")
	i.outPtr, i.outLen, i.errPtr, i.errLen = f("tjs_out_ptr"), f("tjs_out_len"), f("tjs_err_ptr"), f("tjs_err_len")

	if _, err = i.rtInit.Call(ctx, uint64(jsMemoryLimit), uint64(jsStackLimit)); err != nil {
		m.Close(ctx)
		return nil, fmt.Errorf("tjs_rt_init: %w", err)
	}
	return i, nil
}

func (i *Instance) Close(ctx context.Context) { i.mod.Close(ctx) }

// writeStr allocates in wasm memory and returns the pointer. The
// allocation is len+1 with a NUL at [len]: quickjs's parser contract
// (quickjs.c: "'input' must be zero terminated i.e. input[input_len]
// = '\0'") — the sentinel sits outside the reported length.
func (i *Instance) writeStr(ctx context.Context, s string) (uint64, error) {
	res, err := i.malloc.Call(ctx, uint64(len(s)+1))
	if err != nil {
		return 0, fmt.Errorf("malloc(%d): %w", len(s), err)
	}
	p := res[0]
	b := []byte(s)
	b = append(b, 0)
	if !i.mem.Write(uint32(p), b) {
		return 0, errors.New("wasm memory write out of range")
	}
	return p, nil
}

func (i *Instance) freePtr(ctx context.Context, p uint64) {
	if p != 0 {
		i.free.Call(ctx, p)
	}
}

// window reads the shim's out/err window after a call.
func (i *Instance) window(ctx context.Context, ptrFn, lenFn api.Function) (string, error) {
	p, err := ptrFn.Call(ctx)
	if err != nil {
		return "", err
	}
	l, err := lenFn.Call(ctx)
	if err != nil {
		return "", err
	}
	if p[0] == 0 || l[0] == 0 {
		return "", nil
	}
	b, ok := i.mem.Read(uint32(p[0]), uint32(l[0]))
	if !ok {
		return "", errors.New("wasm memory read out of range")
	}
	return string(b), nil
}

func (i *Instance) errWindow(ctx context.Context) string {
	s, err := i.window(ctx, i.errPtr, i.errLen)
	if err != nil || s == "" {
		return "engine error (no detail)"
	}
	return s
}

// CtxNew creates a fresh JSContext (one purity boundary).
func (i *Instance) CtxNew(ctx context.Context) (int32, error) {
	r, err := i.ctxNew.Call(ctx)
	if err != nil {
		return 0, fmt.Errorf("tjs_ctx_new: %w (%s)", err, i.errWindow(ctx))
	}
	if int32(r[0]) < 0 {
		return 0, fmt.Errorf("tjs_ctx_new failed: %s", i.errWindow(ctx))
	}
	return int32(r[0]), nil
}

func (i *Instance) CtxFree(ctx context.Context, slot int32) {
	i.ctxFree.Call(ctx, uint64(slot))
}

// CtxEval evaluates source in the context.
func (i *Instance) CtxEval(ctx context.Context, slot int32, src string) error {
	i.eng.resetBudget()
	p, err := i.writeStr(ctx, src)
	if err != nil {
		return err
	}
	defer i.freePtr(ctx, p)
	r, err := i.ctxEval.Call(ctx, uint64(slot), p, uint64(len(src)), 0)
	if err != nil {
		return fmt.Errorf("tjs_ctx_eval: %w (%s)", err, i.errWindow(ctx))
	}
	if int32(r[0]) != 0 {
		return fmt.Errorf("script eval: %s", i.errWindow(ctx))
	}
	return nil
}

// CtxCompile compiles source to bytecode (the out window holds it).
func (i *Instance) CtxCompile(ctx context.Context, slot int32, src string) ([]byte, error) {
	i.eng.resetBudget()
	p, err := i.writeStr(ctx, src)
	if err != nil {
		return nil, err
	}
	defer i.freePtr(ctx, p)
	r, err := i.ctxCompile.Call(ctx, uint64(slot), p, uint64(len(src)))
	if err != nil {
		return nil, fmt.Errorf("tjs_ctx_compile: %w (%s)", err, i.errWindow(ctx))
	}
	if int32(r[0]) != 0 {
		return nil, fmt.Errorf("script compile: %s", i.errWindow(ctx))
	}
	s, err := i.window(ctx, i.outPtr, i.outLen)
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// CtxEvalBytecode runs a cached bytecode blob (JS_ReadObject path).
func (i *Instance) CtxEvalBytecode(ctx context.Context, slot int32, bc []byte) error {
	i.eng.resetBudget()
	p, err := i.writeStr(ctx, string(bc))
	if err != nil {
		return err
	}
	defer i.freePtr(ctx, p)
	r, err := i.ctxEvalBytecode.Call(ctx, uint64(slot), p, uint64(len(bc)))
	if err != nil {
		return fmt.Errorf("tjs_ctx_eval_bytecode: %w (%s)", err, i.errWindow(ctx))
	}
	if int32(r[0]) != 0 {
		return fmt.Errorf("bytecode eval: %s", i.errWindow(ctx))
	}
	return nil
}

// CtxFreeze freezes globalThis (the frozen purity arm).
func (i *Instance) CtxFreeze(ctx context.Context, slot int32) error {
	r, err := i.ctxFreeze.Call(ctx, uint64(slot))
	if err != nil || int32(r[0]) != 0 {
		return fmt.Errorf("freeze: %w (%s)", err, i.errWindow(ctx))
	}
	return nil
}

// CallKey runs the interrupt-budgeted call of the named global
// function with one string argument; returns the string result.
func (i *Instance) CallKey(ctx context.Context, slot int32, fn, arg string) (string, error) {
	i.eng.resetBudget()
	fp, err := i.writeStr(ctx, fn)
	if err != nil {
		return "", err
	}
	defer i.freePtr(ctx, fp)
	ap, err := i.writeStr(ctx, arg)
	if err != nil {
		return "", err
	}
	defer i.freePtr(ctx, ap)
	r, err := i.ctxCall.Call(ctx, uint64(slot), fp, uint64(len(fn)), ap, uint64(len(arg)))
	if err != nil {
		return "", fmt.Errorf("tjs_ctx_call: %w (%s)", err, i.errWindow(ctx))
	}
	if int32(r[0]) != 0 {
		return "", fmt.Errorf("key(): %s", i.errWindow(ctx))
	}
	return i.window(ctx, i.outPtr, i.outLen)
}
