package importfmt

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"

	"github.com/burgdev/testorama/internal/ingest"
)

// JUnitFormat imports a location of JUnit XML reports — a directory, an
// HTTP listing, an archive, or one lone XML document (the single-file
// transport; openspec add-import-formats).
//
// NO PARSING HERE, by contract: XML files pass through BYTE-IDENTICAL
// with their location-relative names, and the batch lane's EXISTING
// parser (internal/ingest ParseJUnit, dispatched on the .xml suffix by
// parseFile) normalizes them — the same parse, dedupe and
// testRun-resolution path as a file-based JUnit upload (ingest spec).
// The only shape knowledge duplicated is the classification probe: the
// XML root element must be testsuites/testsuite (Ant/JUnit4/5,
// Surefire/Failsafe, pytest, Jest, Cypress dialects all qualify; sibling
// .xml files with other roots — coverage.xml, checkstyle — stay ignored,
// never quarantined downstream).
type JUnitFormat struct{}

// ID implements Format.
func (JUnitFormat) ID() string { return IDJUnit }

// Sniff reports whether any *.xml file under the location root carries
// the testsuites/testsuite root shape (bounded prefix read per file,
// first match wins).
func (JUnitFormat) Sniff(ctx context.Context, loc *Location) (bool, error) {
	found := false
	err := loc.Walk(ctx, "", func(fi FileInfo) error {
		if fi.IsDir || !ingest.IsJUnit(fi.Path) {
			return nil
		}
		ok, perr := junitFileAt(ctx, loc, fi.Path)
		if perr != nil {
			return perr
		}
		if ok {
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

// Import walks the location and assembles one whole-batch output —
// the same walk as StreamImport over a collector sink (stream.go).
func (JUnitFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	rep := &ImportReport{Format: IDJUnit}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := junitWalk(ctx, loc, opts, em)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// StreamImport implements StreamingFormat.
func (JUnitFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return junitWalk(ctx, loc, opts, em)
}

// junitWalk walks the location and emits the batch: every
// testsuites/testsuite-rooted *.xml file byte-identical (via the fetch
// caps — an over-cap XML is a typed error, never a truncation); every
// other file ignored (counted). Nested paths keep their location-relative
// names — multi-module trees (module-a/TEST-x.xml) must not collide, and
// the names match what a zip upload of the same tree would carry.
func junitWalk(ctx context.Context, loc *Location, opts Options, em *Emitter) (*Output, error) {
	opts = opts.withDefaults()
	rep := em.Report()
	out := &Output{Report: rep}
	resumed := 0 // journal-skipped reports: the location DID yield JUnit
	// XML — a full resume must not refuse as empty.
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, _ int, res fetchResult) error {
		if res.err != nil {
			return res.err
		}
		if res.skip {
			rep.Ignored++ // *.xml sibling whose root is not testsuites/testsuite
			return nil
		}
		if aerr := em.Add(fi.Path, ingest.FileInput{Name: fi.Path, Content: res.data}); aerr != nil {
			return aerr
		}
		rep.Results++
		return nil
	})
	err := loc.Walk(ctx, "", func(fi FileInfo) error {
		if fi.IsDir {
			return nil
		}
		if !ingest.IsJUnit(fi.Path) {
			rep.Ignored++ // sibling artifacts of a CI-publishing dir
			return nil
		}
		if em.Skip(fi.Path) {
			resumed++
			return nil // resumed: this file's batch already landed
		}
		// Root probe on a BOUNDED prefix (the same probe Sniff uses):
		// only JUnit-shaped files enter the batch (the batch parser would
		// quarantine the rest). A forced-format import over a hostile or
		// junk-heavy directory must not full-read every *.xml sibling just
		// to ignore it — the sniff bound (64 KiB) has always been enough to
		// see the root, so Import decides on exactly the same evidence
		// classification did (a root past the bound was never
		// classifiable either). Files that pass are then fetched whole,
		// byte-identical, through the fetch caps (over-cap = typed error,
		// never a truncation).
		p := fi.Path
		return pool.visit(fi, 0, pool.claimSize(fi.Size), func(fctx context.Context) fetchResult {
			ok, perr := junitFileAt(fctx, loc, p)
			if perr != nil {
				return fetchResult{err: perr}
			}
			if !ok {
				return fetchResult{skip: true}
			}
			data, rerr := loc.ReadFile(fctx, p, opts.MaxFileBytes)
			return fetchResult{data: data, err: rerr}
		})
	})
	if err != nil {
		pool.abort()
		return nil, err
	}
	if ferr := pool.finish(); ferr != nil {
		return nil, ferr
	}
	if rep.Results == 0 && resumed == 0 {
		return nil, fmt.Errorf("importfmt: %s: no JUnit XML reports at %s: %w", IDJUnit, loc.URL, ErrNoResults)
	}
	return out, nil
}

// junitFileAt reports whether one location path holds a JUnit-shaped XML
// document, reading only a bounded prefix (sniff path).
func junitFileAt(ctx context.Context, loc *Location, p string) (bool, error) {
	prefix, err := readPrefix(ctx, loc, p, loc.opts.SniffBytes)
	if err != nil {
		return false, err
	}
	root, ok := xmlRootElement(prefix)
	if !ok {
		return false, nil
	}
	return isJUnitRootElement(root), nil
}

// readPrefix opens one file and reads at most cap bytes — a prefix probe;
// a longer file is not an error.
func readPrefix(ctx context.Context, loc *Location, p string, cap int64) ([]byte, error) {
	rc, _, err := loc.OpenFile(ctx, p)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	if cap <= 0 {
		cap = 64 << 10
	}
	return io.ReadAll(io.LimitReader(rc, cap))
}

// xmlRootElement returns the local name of the first XML start element
// in a bounded prefix. Prolog (`<?xml …?>`), BOM, comments, and DOCTYPE
// directives are tolerated; a prefix that truncates before the root
// start tag completes reports ok=false.
func xmlRootElement(prefix []byte) (string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(prefix, []byte("\xef\xbb\xbf"))))
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local, true
		}
	}
}

// isJUnitRootElement matches the two JUnit dialect roots (the ingest
// parser accepts the same pair; namespace prefixes are ignored — some
// dialects declare xmlns).
func isJUnitRootElement(name string) bool {
	return name == "testsuites" || name == "testsuite"
}
