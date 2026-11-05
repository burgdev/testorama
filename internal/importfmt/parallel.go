package importfmt

// parallel.go — bounded concurrent fetching for the walk-based import
// paths (openspec add-import-parallel). The 23-minute LAN import
// (16,897 files at ~12 files/s) root cause: internal/importfmt had
// ZERO concurrency — the directory walk fetched one file per HTTP
// round-trip. The ordered pool below runs up to Options.Concurrency
// fetches in flight (default 6, env-tunable) while keeping every
// serial-path contract intact:
//
//   - ORDER: fetches complete out of order into a bounded reorder
//     window; results reach the caller's sink strictly in walk order —
//     the journal/resume keys, the batch composition and the report
//     counters see exactly the sequence a serial import produced.
//   - SINGLE-THREADED SINK: the sink (parse + emit) always runs on the
//     producer's goroutine; only the byte fetch itself is concurrent,
//     so report counters, emitter state and the attRefs/uid maps the
//     report formats keep during a pass stay single-threaded.
//   - SAME GUARDS: every worker fetch goes through Location.ReadFile /
//     ReadFileGated — the per-request timeout, the safeRel/underRoot
//     path checks and the server lane's SSRF netguard client apply to
//     every request exactly as before.
//   - BOUNDED WINDOW: at most `workers` futures are in flight, and a
//     byte-claim damper keeps the CLAIMED in-flight bytes inside the
//     streaming batch budget (a listing of 60 MiB videos degrades
//     toward serial instead of multiplying into workers × max_file_mb
//     of resident bodies); the per-file MaxFileBytes cap is unchanged
//     and absolute.
//   - CANCEL-SAFE: the pool's context rides every fetch (a cancelled
//     import aborts in-flight requests through their own request
//     contexts); an aborted walk drains the window without emitting.

import (
	"context"
	"os"
	"strconv"
	"strings"
)

// Concurrency bounds and the env knob. The server lane validates the
// env loudly at boot (internal/config applyEnv — the house knob
// discipline); importfmt itself resolves the default and clamps
// out-of-range values defensively for callers that build Options by
// hand (the CLI lane has no config boot).
const (
	// DefaultImportConcurrency is the walk-pool width when nothing
	// overrides it (TESTORAMA_IMPORT_CONCURRENCY or
	// Options.Concurrency). 6 parallel fetches turned the 23-minute
	// 16,897-file LAN import into a ~4-minute one without stressing
	// the artifact host.
	DefaultImportConcurrency = 6
	// MinImportConcurrency / MaxImportConcurrency bound the knob (and
	// the Options field): below 1 is the serial path (explicitly
	// selectable), above 16 hammers the source host for no gain —
	// imports are polite by default.
	MinImportConcurrency = 1
	MaxImportConcurrency = 16
	// EnvImportConcurrency names the worker-count override.
	EnvImportConcurrency = "TESTORAMA_IMPORT_CONCURRENCY"

	// unknownFileClaim is the window claim a listing entry without a
	// parseable size makes (2 MiB covers result/record JSON with
	// room); the MaxFileBytes / gate caps remain the real bounds.
	unknownFileClaim = 2 << 20
)

// normalizeConcurrency resolves the effective worker count: an
// explicit Options.Concurrency wins (clamped into bounds), zero reads
// the env knob, and anything the env cannot honestly provide keeps
// the default.
func normalizeConcurrency(n int) int {
	if n == 0 {
		n = importConcurrencyFromEnv(DefaultImportConcurrency)
	}
	switch {
	case n < MinImportConcurrency:
		return MinImportConcurrency
	case n > MaxImportConcurrency:
		return MaxImportConcurrency
	}
	return n
}

// importConcurrencyFromEnv reads TESTORAMA_IMPORT_CONCURRENCY. Unset,
// unparsable or out-of-bounds values keep def — the boot-time
// validation in internal/config is the loud gate for the server lane;
// this fallback keeps the CLI lane and library callers honest without
// a config dependency.
func importConcurrencyFromEnv(def int) int {
	v := strings.TrimSpace(os.Getenv(EnvImportConcurrency))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < MinImportConcurrency || n > MaxImportConcurrency {
		return def
	}
	return n
}

// fetchResult is one completed (or failed) worker fetch. skip marks a
// worker-side "nothing to carry" outcome (the junit prefix probe
// rejecting a non-JUnit XML sibling) — the sink counts it, it never
// emits.
type fetchResult struct {
	data []byte
	size int64 // measured size (the gated path)
	over bool  // attachment-gate skip: record, never fatal
	skip bool  // worker decided the file carries nothing
	err  error
}

// fetchFunc runs one file's fetch on a worker goroutine (ReadFile,
// ReadFileGated, or a format's probe-then-read). It must return with
// no open bodies and honour ctx cancellation promptly.
type fetchFunc func(ctx context.Context) fetchResult

// fetchFuture is one queued/in-flight fetch riding the reorder window.
type fetchFuture struct {
	fi    FileInfo
	tag   int // caller-defined class id, opaque to the pool
	claim int64
	res   fetchResult
	done  chan struct{}
}

// orderedPool fetches walked files with bounded concurrency and hands
// completed results to sink STRICTLY in walk order, on the producer's
// goroutine. Construct one per pass, call visit from the walk loop for
// every to-fetch file, then finish() on success — or abort() when the
// walk or a sink errored (drains in-flight fetches, emits nothing).
//
// CONCURRENCY INVARIANT: pend/claimed are touched ONLY by the
// producer's goroutine (visit / drainHead / finish / abort — all
// called from the walk loop); the only cross-goroutine state is one
// future's res/done pair, ordered by close(done) — the producer reads
// res strictly after <-done. Nothing else may call into the pool.
type orderedPool struct {
	ctx     context.Context
	loc     *Location
	opts    Options
	workers int
	byteWin int64
	claimed int64
	pend    []*fetchFuture
	sink    func(fi FileInfo, tag int, res fetchResult) error
}

// newOrderedPool builds the pool for one fetch pass. byteWin bounds
// the CLAIMED in-flight bytes: two streaming batches plus one
// max-file — small files (the common case) never notice it, a
// big-file listing degrades toward serial instead of holding
// workers × max-file bytes resident.
//
// STAGED ARCHIVES STAY SERIAL: a zip/tar.gz fetched whole and staged
// reads a LOCAL file — there is no network latency to overlap, and a
// tar re-streams the archive per Open (overlap would multiply work,
// and the shared staged file forbids it — tarFetcher serializes
// Open→Close for safety regardless). Network transports (listings,
// static trees, manifests, range-served zips) pool normally.
func newOrderedPool(ctx context.Context, loc *Location, opts Options,
	sink func(fi FileInfo, tag int, res fetchResult) error) *orderedPool {
	workers := normalizeConcurrency(opts.Concurrency)
	switch loc.f.(type) {
	case *tarFetcher, *zipFetcher:
		workers = 1
	}
	return &orderedPool{
		ctx:     ctx,
		loc:     loc,
		opts:    opts,
		workers: workers,
		byteWin: 2*DefaultStreamBatchBytes + opts.MaxFileBytes,
		sink:    sink,
	}
}

// visit enqueues one walked file (tag = the caller's class id). It
// blocks only for backpressure: the window holds at most `workers`
// futures and `byteWin` claimed bytes; the head is emitted (sink) in
// order before the window accepts more.
func (p *orderedPool) visit(fi FileInfo, tag int, claim int64, fetch fetchFunc) error {
	if err := p.ctx.Err(); err != nil {
		return err
	}
	if claim <= 0 {
		claim = unknownFileClaim
	}
	for len(p.pend) >= p.workers || (len(p.pend) > 0 && p.claimed+claim > p.byteWin) {
		if err := p.drainHead(); err != nil {
			return err
		}
	}
	fut := &fetchFuture{fi: fi, tag: tag, claim: claim, done: make(chan struct{})}
	p.pend = append(p.pend, fut)
	p.claimed += claim
	go func() {
		defer close(fut.done)
		fut.res = fetch(p.ctx)
	}()
	return nil
}

// claimSize maps a listing entry's declared size to a window claim
// (unknown/-1 → the modest unknown-file claim; the fetch caps remain
// the real bounds).
func (p *orderedPool) claimSize(declared int64) int64 {
	if declared > 0 {
		return declared
	}
	return unknownFileClaim
}

// finish drains the window in order (the walk completed cleanly). A
// sink error aborts the remainder without emitting.
func (p *orderedPool) finish() error {
	for len(p.pend) > 0 {
		if err := p.drainHead(); err != nil {
			p.abort()
			return err
		}
	}
	return nil
}

// abort drains in-flight fetches WITHOUT emitting: the walk (or a
// sink) failed, the import is failing anyway. Fetches carry the pool
// context, so a cancelled import returns promptly here.
func (p *orderedPool) abort() {
	for _, fut := range p.pend {
		<-fut.done
	}
	p.pend, p.claimed = nil, 0
}

// drainHead waits for the window's head fetch, releases its claim and
// hands the result to the sink — the one place emission happens, in
// walk order, on the producer's goroutine.
func (p *orderedPool) drainHead() error {
	fut := p.pend[0]
	p.pend = p.pend[1:]
	p.claimed -= fut.claim
	<-fut.done
	return p.sink(fut.fi, fut.tag, fut.res)
}

// fetchFull builds the plain whole-file fetch (result / context /
// perf / report-record files) through the fetch caps.
func (l *Location) fetchFull(p string) fetchFunc {
	return func(ctx context.Context) fetchResult {
		data, err := l.ReadFile(ctx, p, l.opts.MaxFileBytes)
		return fetchResult{data: data, err: err}
	}
}

// fetchGated builds the attachment fetch through the size gate
// (oversized → over=true, skipped and recorded, never fatal).
func (l *Location) fetchGated(p string) fetchFunc {
	return func(ctx context.Context) fetchResult {
		data, size, over, err := l.ReadFileGated(ctx, p, l.opts.MaxAttachmentBytes)
		return fetchResult{data: data, size: size, over: over, err: err}
	}
}
