package importfmt

import (
	"context"
	"errors"
	"fmt"
	"path"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/metrics"
)

// AllureResultsFormat imports a raw allure-results directory — from a
// listing, a manifest, or an archive (path-rewritten so the usual
// "allure-results/…" wrapper strips). Files pass through BYTE-IDENTICAL:
// result files reach ingest.ParseAllure2Result exactly as a local upload
// would (openspec D1: raw dir or archive → existing parser).
type AllureResultsFormat struct{}

// ID implements Format.
func (AllureResultsFormat) ID() string { return IDAllureResults }

// Sniff reports whether the location root holds allure2 result files.
func (AllureResultsFormat) Sniff(ctx context.Context, loc *Location) (bool, error) {
	found := false
	err := loc.Walk(ctx, "", func(fi FileInfo) error {
		if ingest.IsAllure2Result(path.Base(fi.Path)) {
			found = true
			return errStopWalk
		}
		return nil
	})
	if err != nil && !errors.Is(err, errStopWalk) {
		return false, err
	}
	return found, nil
}

// errStopWalk aborts a walk early (a match was found).
var errStopWalk = fmt.Errorf("importfmt: stop walk")

// Import walks the location and assembles one whole-batch output —
// the same walk as StreamImport over a collector sink (stream.go).
func (AllureResultsFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	rep := &ImportReport{Format: IDAllureResults}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := allureResultsWalk(ctx, loc, opts, em)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// StreamImport implements StreamingFormat: the walk emits each file
// through the emitter (journal-skipped source files are never
// re-fetched).
func (AllureResultsFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return allureResultsWalk(ctx, loc, opts, em)
}

// allureResultsWalk walks the location and emits the batch: result
// files, context files and `*-container.json` files verbatim; attachment
// files through the size gate; everything else ignored (counted). The gate is never fatal;
// the output caps (Options.MaxFiles / MaxTotalBytes) fail with typed
// errors mid-stream through the emitter's budget.
//
// Fetches ride the ordered pool (openspec add-import-parallel): up to
// Options.Concurrency files fetch in parallel, but classification,
// journal skips and the Ignored counter stay on the producer's
// goroutine and every em.Add lands on the sink in WALK ORDER — the
// journal/resume keys and batch composition see the exact sequence a
// serial import produced. Every worker fetch passes through the same
// ReadFile/ReadFileGated boundary (request timeout, path checks,
// netguard client).
func allureResultsWalk(ctx context.Context, loc *Location, opts Options, em *Emitter) (*Output, error) {
	opts = opts.withDefaults()
	rep := em.Report()
	out := &Output{Report: rep}
	resumed := 0 // journal-skipped result files: the location DID yield
	// results — a full resume must not refuse as empty (the re-published
	// source with only new attachments left is the canonical case).
	const (
		tagResult = iota
		tagContext
		tagPerf
		tagAttachment
	)
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, tag int, res fetchResult) error {
		if res.err != nil {
			return res.err
		}
		base := path.Base(fi.Path)
		if tag == tagAttachment {
			if res.over {
				rep.addSkip(base, res.size, opts.MaxAttachmentBytes)
				return nil // skip + record, never fatal
			}
			// The SOFT total-cap lane (the total-cap semantics change): an
			// attachment that cannot fit the remaining budget skips and
			// records — never fatal; once one misses, later ones skip too.
			// Results (plain Add) always land.
			admitted, aerr := em.AddAttachment(fi.Path, ingest.FileInput{Name: base, Content: res.data})
			if aerr != nil {
				return aerr
			}
			if !admitted {
				return nil
			}
			rep.Attachments++
			return nil
		}
		if aerr := em.Add(fi.Path, ingest.FileInput{Name: base, Content: res.data}); aerr != nil {
			return aerr
		}
		switch tag {
		case tagResult:
			rep.Results++
		case tagPerf:
			rep.Perf++
		}
		return nil
	})
	err := loc.Walk(ctx, "", func(fi FileInfo) error {
		base := path.Base(fi.Path)
		switch {
		case ingest.IsAllure2Result(base):
			if em.Skip(fi.Path) {
				resumed++
				return nil // resumed: this file's batch already landed
			}
			return pool.visit(fi, tagResult, pool.claimSize(fi.Size), loc.fetchFull(fi.Path))
		case ingest.IsAllure2Context(base), ingest.IsAllure2Globals(base), ingest.IsAllure2Container(base):
			// Context files verbatim; the globals case (add-run-artifacts)
			// extends the Emitter's shell-file pass to allure3's
			// *-globals.json — emitted VERBATIM so the batch's parse lands
			// as run_artifacts rows server-side, counted separately from
			// Ignored (the reader treats it as a first-class file kind).
			// A `*-container.json` takes the same arm (openspec
			// add-allure2-container-ingest, design §10): verbatim through
			// the plain em.Add under the resume journal — never the
			// attachment gate, never Ignored — so a URL import of a
			// results directory keeps a test's set-up and tear-down.
			if em.Skip(fi.Path) {
				return nil
			}
			return pool.visit(fi, tagContext, pool.claimSize(fi.Size), loc.fetchFull(fi.Path))
		case metrics.IsPerfFileName(base):
			// Allure 3 performance-metric files (add-perf-metrics): run-level
			// measurements, emitted VERBATIM (name + bytes) so they land in
			// the testRun's raw store — the metrics extractor parses them
			// post-commit (strict per the doc, never fatal there). A perf
			// file never gates the format: it rides whatever batch it lands
			// in, counted separately from Ignored.
			if em.Skip(fi.Path) {
				return nil
			}
			return pool.visit(fi, tagPerf, pool.claimSize(fi.Size), loc.fetchFull(fi.Path))
		case ingest.IsAllure2Attachment(base):
			if em.Skip(fi.Path) {
				return nil
			}
			return pool.visit(fi, tagAttachment, pool.claimSize(fi.Size), loc.fetchGated(fi.Path))
		default:
			rep.Ignored++ // history/, containers.json (allure3's), stray files: present but unused
		}
		return nil
	})
	if err != nil {
		pool.abort()
		return nil, err
	}
	if ferr := pool.finish(); ferr != nil {
		return nil, ferr
	}
	if rep.Results == 0 && resumed == 0 {
		return nil, fmt.Errorf("importfmt: %s: no allure2 result files found at %s: %w", IDAllureResults, loc.URL, ErrNoResults)
	}
	return out, nil
}
