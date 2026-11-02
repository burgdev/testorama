package importfmt

import (
	"context"
	"errors"
	"fmt"
	"path"

	"github.com/burgdev/testorama/internal/ingest"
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

// Import walks the location and assembles the batch: result files and
// context files verbatim; attachment files through the size gate;
// everything else ignored (counted). The gate is never fatal; the output
// caps (Options.MaxFiles / MaxTotalBytes) fail with typed errors.
func (AllureResultsFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	opts = opts.withDefaults()
	rep := &ImportReport{Format: IDAllureResults}
	out := &Output{Report: rep}
	bud := newBudget(opts)
	err := loc.Walk(ctx, "", func(fi FileInfo) error {
		base := path.Base(fi.Path)
		switch {
		case ingest.IsAllure2Result(base):
			data, err := loc.ReadFile(ctx, fi.Path, opts.MaxFileBytes)
			if err != nil {
				return err
			}
			if berr := bud.add(base, int64(len(data))); berr != nil {
				return berr
			}
			out.Files = append(out.Files, ingest.FileInput{Name: base, Content: data})
			rep.Results++
		case ingest.IsAllure2Context(base):
			data, err := loc.ReadFile(ctx, fi.Path, opts.MaxFileBytes)
			if err != nil {
				return err
			}
			if berr := bud.add(base, int64(len(data))); berr != nil {
				return berr
			}
			out.Files = append(out.Files, ingest.FileInput{Name: base, Content: data})
		case ingest.IsAllure2Attachment(base):
			data, size, over, err := loc.ReadFileGated(ctx, fi.Path, opts.MaxAttachmentBytes)
			if err != nil {
				return err
			}
			if over {
				rep.addSkip(base, size, opts.MaxAttachmentBytes)
				return nil // skip + record, never fatal
			}
			if berr := bud.add(base, int64(len(data))); berr != nil {
				return berr
			}
			out.Files = append(out.Files, ingest.FileInput{Name: base, Content: data})
			rep.Attachments++
		default:
			rep.Ignored++ // history/, containers.json, stray files: present but unused
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if rep.Results == 0 {
		return nil, fmt.Errorf("importfmt: %s: no allure2 result files found at %s", IDAllureResults, loc.URL)
	}
	rep.Files = len(out.Files)
	return out, nil
}
