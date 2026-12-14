package importfmt

// stream.go — batched iteration for imports (openspec
// add-streaming-import): the format walks the location ONCE and emits
// files through an Emitter that flushes bounded batches (N files /
// M MiB) to a caller sink; the caller uploads each batch as it lands
// (the CLI through the batch/tus lanes, the server through the
// idempotent ingest) and the emitter then journal-marks the batch's
// keys, so an interrupted import resumes without re-fetching what
// already landed. Memory is bounded at TWO batches transiently (the
// current batch plus the held-back one — see Emitter, ~2× BatchBytes
// worst case; review finding 7); disk, when the caller stages batches
// through a Spooler, stays bounded at ONE batch directory at a time.
//
// Run-level lifecycle remains the completeness contract: the run
// finishes when the LAST batch commits (existing implicit-batch
// semantics) — there is no per-result uploaded flag.

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// ErrNoResults is the sentinel for "the location yielded no importable
// files" (each format's no-results error wraps it). The streaming
// runner converts it to a completed no-op when a resume journal
// explains the emptiness (everything already landed).
var ErrNoResults = errors.New("importfmt: no importable files at the location")

// DefaultStreamBatchFiles / DefaultStreamBatchBytes bound one batch.
const (
	DefaultStreamBatchFiles = 256
	DefaultStreamBatchBytes = 64 << 20 // 64 MiB
)

// StreamConfig bounds one streaming batch. Zero values take the
// defaults; a BatchFiles of -1 or BatchBytes of -1 disables that bound
// (the collector path: one batch for the whole import).
type StreamConfig struct {
	BatchFiles int
	BatchBytes int64
}

func (c StreamConfig) withDefaults() StreamConfig {
	if c.BatchFiles == 0 {
		c.BatchFiles = DefaultStreamBatchFiles
	}
	if c.BatchBytes == 0 {
		c.BatchBytes = DefaultStreamBatchBytes
	}
	return c
}

// unbounded reports whether flushing is entirely deferred to Close
// (the plain-Import collector path).
func (c StreamConfig) unbounded() bool {
	return c.BatchFiles < 0 || c.BatchBytes < 0
}

// StreamBatch is one flushed batch of an import. Files is the batch's
// slice of the import output (name + content); Keys are the journal
// keys of the source paths those files came from; Report is the
// cumulative report through this batch; Last marks the final batch.
type StreamBatch struct {
	Index  int
	Files  []ingest.FileInput
	Keys   []string
	Report *ImportReport
	Last   bool
}

// BatchSink receives flushed batches in order. Returning an error
// aborts the import (the batch is NOT journal-marked — a re-run
// re-fetches and re-uploads it; server idempotency makes that safe).
type BatchSink func(ctx context.Context, b *StreamBatch) error

// StreamingFormat is a format that can emit through an Emitter instead
// of materializing one whole-batch Output (bounded memory for
// multi-GB sources). Core formats implement it; plugin formats fall
// back to the collector slice (correct, not memory-bounded).
type StreamingFormat interface {
	Format
	// StreamImport walks the location once, emitting through em. The
	// returned Output carries Report and Run only — Files stays nil
	// (files flowed through the batches). The caller owns em.Close().
	StreamImport(ctx context.Context, loc *Location, opts Options, cfg StreamConfig, em *Emitter) (*Output, error)
}

// Emitter accumulates emitted files into bounded batches and flushes
// them to the sink. It owns the budget (caps enforced per emitted
// file, mid-stream, exactly like the whole-batch path) and the resume
// skips (Skip consults the journal so a re-run never re-fetches what
// landed).
//
// Flush timing: a full batch flushes WITHOUT Last; em.Close() flushes
// the remainder as the final batch. When the final remainder is empty
// but batches flushed earlier, the LAST full batch is held back until
// Close — so the sink's final call always carries files and
// Last=true, and an import that emitted nothing never calls the sink.
type Emitter struct {
	ctx  context.Context
	cfg  StreamConfig
	sink BatchSink
	bud  *budget
	rep  *ImportReport
	j    *Journal

	cur      []ingest.FileInput
	keys     []string
	curBytes int64
	held     *StreamBatch // held-back full batch (flushed on the next boundary or Close)
	index    int
}

// NewEmitter builds an emitter over sink (rep is the report the walk
// and batches share; j may be nil — no resume). opts are defaulted
// here: the budget must carry the EFFECTIVE caps even when the caller
// passed zero-valued Options (the walk defaults its own copy too).
func NewEmitter(ctx context.Context, opts Options, cfg StreamConfig, sink BatchSink, rep *ImportReport, j *Journal) *Emitter {
	return &Emitter{ctx: ctx, cfg: cfg.withDefaults(), sink: sink, bud: newBudget(opts.withDefaults()), rep: rep, j: j}
}

// Skip reports whether key already landed in a previous batch (the
// walk consults it BEFORE fetching, so resumed files are never
// re-fetched).
func (e *Emitter) Skip(key string) bool {
	return e.j.Skip(key)
}

// Add emits one file (key = the journal key of its source). Caps are
// enforced per file through the budget (typed mid-stream errors);
// Progress fires per file; a full batch flushes when the NEXT file
// would overflow it — the held-back discipline keeps the final sink
// call the only Last one.
func (e *Emitter) Add(key string, f ingest.FileInput) error {
	if berr := e.bud.add(f.Name, int64(len(f.Content))); berr != nil {
		return berr
	}
	if e.rep != nil {
		e.rep.Files++
	}
	if !e.cfg.unbounded() {
		if len(e.cur) > 0 &&
			(len(e.cur) >= e.cfg.BatchFiles || e.curBytes+int64(len(f.Content)) > e.cfg.BatchBytes) {
			if err := e.rotate(); err != nil {
				return err
			}
		}
	}
	e.cur = append(e.cur, f)
	e.keys = append(e.keys, key)
	e.curBytes += int64(len(f.Content))
	return nil
}

// AddAttachment emits one attachment through the SOFT total-cap lane
// (openspec add-remote-import, the total-cap semantics change): when
// the remaining budget cannot fit it, the attachment is SKIPPED and
// recorded in the report's skipped_attachments — never fatal — and
// admitted=false tells the caller not to count it as landed. Once one
// attachment misses, the lane is closed: every later attachment skips
// the same way. Results and perf files (plain Add) always land.
func (e *Emitter) AddAttachment(key string, f ingest.FileInput) (bool, error) {
	admitted, remaining, aerr := e.bud.addAttachment(f.Name, int64(len(f.Content)))
	if aerr != nil {
		return false, aerr
	}
	if !admitted {
		if e.rep != nil {
			e.rep.addSkipTotal(f.Name, int64(len(f.Content)), remaining, e.bud.maxBytes)
		}
		return false, nil
	}
	if e.rep != nil {
		e.rep.Files++
	}
	if !e.cfg.unbounded() {
		if len(e.cur) > 0 &&
			(len(e.cur) >= e.cfg.BatchFiles || e.curBytes+int64(len(f.Content)) > e.cfg.BatchBytes) {
			if rerr := e.rotate(); rerr != nil {
				return false, rerr
			}
		}
	}
	e.cur = append(e.cur, f)
	e.keys = append(e.keys, key)
	e.curBytes += int64(len(f.Content))
	return true, nil
}

// rotate moves the current batch to held (flushing any previously held
// batch without Last) — the held batch is only flushed at the next
// boundary or Close, which is what keeps the final sink call the only
// Last one.
func (e *Emitter) rotate() error {
	if e.held != nil {
		if err := e.flush(e.held, false); err != nil {
			return err
		}
	}
	e.held = &StreamBatch{Files: e.cur, Keys: e.keys, Report: e.rep}
	e.cur, e.keys, e.curBytes = nil, nil, 0
	return nil
}

// flush hands one batch to the sink and journal-marks its keys after
// the sink succeeds.
func (e *Emitter) flush(b *StreamBatch, last bool) error {
	e.index++
	b.Index = e.index
	b.Last = last
	if err := e.sink(e.ctx, b); err != nil {
		return err
	}
	return e.j.MarkUploaded(b.Keys...)
}

// Close flushes the pending remainder (or the held batch) as the
// final batch. An emitter that emitted nothing calls the sink never;
// the final call always carries files and Last=true — including the
// boundary-aligned case (the held batch IS the last one).
//
// ZERO-BATCH CONTRACT (finding 5): a Close that flushes nothing with
// nil error is a legitimate SUCCESS — every emission was journal-
// skipped (a full resume; StreamFormat also converts an all-skipped
// ErrNoResults walk into this shape). A caller driving the upload
// lane with live=1 on every batch but the last must then close the
// lifecycle itself: the run that landed those files finished with its
// own final batch, so the zero-batch caller resolves its ref and
// finishes explicitly (the CLI wiring does exactly that — see
// commands.StreamURLSource's zero-batch path). Nothing is left live.
func (e *Emitter) Close() error {
	if len(e.cur) > 0 {
		if e.held != nil {
			if err := e.flush(e.held, false); err != nil {
				return err
			}
			e.held = nil
		}
		return e.flush(&StreamBatch{Files: e.cur, Keys: e.keys, Report: e.rep}, true)
	}
	if e.held != nil {
		return e.flush(e.held, true)
	}
	return nil
}

// Report is the shared cumulative report.
func (e *Emitter) Report() *ImportReport { return e.rep }

// --- collector (the plain Import path) ---------------------------------------

// Collector is the BatchSink that accumulates every batch into one
// slice — plain Format.Import runs through the SAME walk as streaming
// with a collector sink and an unbounded config.
type Collector struct {
	files []ingest.FileInput
}

// NewCollector builds an empty collector.
func NewCollector() *Collector { return &Collector{} }

// Sink implements BatchSink.
func (c *Collector) Sink(_ context.Context, b *StreamBatch) error {
	c.files = append(c.files, b.Files...)
	return nil
}

// Files returns everything collected, in emission order.
func (c *Collector) Files() []ingest.FileInput { return c.files }

// CollectorOptions is the unbounded stream config for whole-batch
// imports.
func CollectorOptions() StreamConfig {
	return StreamConfig{BatchFiles: -1, BatchBytes: -1}
}

// --- runner -------------------------------------------------------------------

// StreamFormat runs one format's walk as batches: StreamingFormat
// implementations emit incrementally; anything else runs its Import
// whole and slices the output into batches (plugin compatibility —
// correct, not memory-bounded). A resume journal converts an
// all-skipped walk into a completed no-op.
//
// The returned Output carries Report (+ Run facts when the format
// found them) — Files stays nil; the files flowed through the sink.
func StreamFormat(ctx context.Context, f Format, loc *Location, opts Options, cfg StreamConfig, j *Journal, sink BatchSink) (*Output, error) {
	opts = opts.withDefaults()
	cfg = cfg.withDefaults()
	rep := &ImportReport{Format: f.ID()}
	em := NewEmitter(ctx, opts, cfg, sink, rep, j)
	var out *Output
	var err error
	if sf, ok := f.(StreamingFormat); ok {
		out, err = sf.StreamImport(ctx, loc, opts, cfg, em)
	} else {
		out, err = importThenSlice(ctx, f, loc, opts, em)
	}
	if err != nil {
		if errors.Is(err, ErrNoResults) && j != nil && j.SkippedThisRun() > 0 && rep.Results == 0 && rep.Attachments == 0 {
			// Resume no-op: everything this source had already landed.
			rep.Resumed = j.SkippedThisRun()
			return &Output{Report: rep, SourceURL: loc.URL.String()}, nil
		}
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	if j != nil {
		rep.Resumed = j.SkippedThisRun()
	}
	out.Report = rep
	out.SourceURL = loc.URL.String()
	return out, nil
}

// importThenSlice is the non-streaming fallback: the format's Import
// output feeds the emitter (batching, sink and journaling apply
// uniformly; keys are the batch file names — source paths are unknown
// at this layer).
func importThenSlice(ctx context.Context, f Format, loc *Location, opts Options, em *Emitter) (*Output, error) {
	out, err := f.Import(ctx, loc, opts)
	if err != nil {
		return nil, err
	}
	for _, file := range out.Files {
		if aerr := em.Add(file.Name, file); aerr != nil {
			return nil, aerr
		}
	}
	return &Output{Report: em.rep, Run: out.Run, SourceURL: out.SourceURL}, nil
}

// StreamURL is the one-shot streaming convenience: open, classify (or
// force a format ID), stream in bounded batches to sink. Callers
// wanting transport-honest preflight run EstimateSource first and
// refuse on est.OverCap(opts.MaxFiles, opts.MaxTotalBytes).
func (r *Registry) StreamURL(ctx context.Context, rawURL, formatID string, opts Options, cfg StreamConfig, j *Journal, sink BatchSink) (*Output, error) {
	loc, err := openLocation(ctx, rawURL, opts)
	if err != nil {
		return nil, err
	}
	defer loc.Close()
	var f Format
	if formatID != "" {
		gf, ok := r.Get(formatID)
		if !ok {
			return nil, fmt.Errorf("importfmt: unknown format %q (registered: %s)",
				formatID, strings.Join(r.IDs(), ", "))
		}
		f = gf
	} else {
		f, err = r.Classify(ctx, loc)
		if err != nil {
			return nil, err
		}
	}
	return StreamFormat(ctx, f, loc, opts, cfg, j, sink)
}

// --- spooling -----------------------------------------------------------------

// Spooler stages each flushed batch to disk (one directory per batch
// under Root), hands it to the land callback (the caller uploads it —
// batch POST, tus, anything), and deletes the staging directory when
// land returns, success or failure. Disk stays bounded at one batch;
// a failed batch's bytes are worthless (the journal never marked it,
// so a re-run re-fetches and re-uploads).
//
// Root MUST be one directory per SOURCE (e.g. a hash-of-URL directory
// under a spool parent — the CLI's wiring), never a directory shared
// between imports: the batch-%06d staging names collide when two
// imports share one Root, and the resume journal (journal.json) lives
// in the same Root bound to exactly one source URL + ref (finding 6).
type Spooler struct {
	Root string
}

// Land stages b's files under Root/batch-<index>/ and calls land with
// the directory and the staged file names (slash-separated, relative
// to the batch dir). The staging directory is removed when land
// returns — land must not hold references into it afterwards.
func (s *Spooler) Land(b *StreamBatch, land func(dir string, files []string) error) error {
	dir := filepath.Join(s.Root, fmt.Sprintf("batch-%06d", b.Index))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("importfmt: spool batch: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	names := make([]string, 0, len(b.Files))
	for _, f := range b.Files {
		if !filepath.IsLocal(f.Name) || strings.Contains(f.Name, "..") {
			continue // emitters emit sanitized relative names; defense here too
		}
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(p, f.Content, 0o600); err != nil {
			return err
		}
		names = append(names, f.Name)
	}
	return land(dir, names)
}

// SpoolSink adapts a land callback into a BatchSink over the spooler.
func (s *Spooler) SpoolSink(land func(dir string, files []string) error) BatchSink {
	return func(_ context.Context, b *StreamBatch) error {
		return s.Land(b, land)
	}
}
