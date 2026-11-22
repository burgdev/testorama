package commands

// upload_progress.go — the seam between the CI family's upload lanes
// and internal/cli's ProgressBar (openspec add-upload-progress): the
// gate resolution, the counting reader that meters a streaming zip
// body, and the sizing helper that pins the bar's denominators. The
// bar itself is zero-dep plain-core material (internal/cli) so the
// thin client renders it identically.

import (
	"io"
	"net/url"
	"os"
	"path/filepath"

	"github.com/burgdev/testorama/internal/cli"
)

// newUploadBar resolves the progress gate for one CI-family
// invocation: --progress mode (auto|on|off, already canonicalized by
// the command), the lane's --format, and the global verbosity ladder
// all speak here. The bar renders on stderr (the narration lane —
// stdout stays the data lane, the examples jsonl redirect stays
// byte-identical). A nil return keeps the caller on today's output
// path untouched (every ProgressBar method is nil-safe).
func newUploadBar(mode, format string) *cli.ProgressBar {
	if !cli.ProgressGate(mode, ResolveVerbosity(), format, cli.ProgressAutoWanted(os.Stdout, os.Stderr)) {
		return nil
	}
	return cli.NewProgressBar(os.Stderr)
}

// reportLink builds the run's report-view URL for the bar's finish
// line (the same path shape the examples recipes print).
func reportLink(base, runID string) string {
	if base == "" || runID == "" {
		return ""
	}
	return trimSlash(base) + "/testruns/" + url.PathEscape(runID) + "/report/"
}

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}

// meterReader meters one zip-stream body through an onRead hook: every
// file byte read into the (deflated) archive advances the bar's
// in-flight counter. The pipe body blocks on the HTTP consumer, so the
// count advances in lockstep with the actual transfer. A nil hook is a
// passthrough — the non-TTY lanes never pay for the metering.
func meterReader(r io.Reader, onRead func(int64)) io.Reader {
	if onRead == nil {
		return r
	}
	return &meterReaderWrap{r: r, onRead: onRead}
}

type meterReaderWrap struct {
	r      io.Reader
	onRead func(int64)
}

func (c *meterReaderWrap) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		c.onRead(int64(n))
	}
	return n, err
}

// sumFileSizes totals the UNCOMPRESSED byte size of the given files
// (the bar's denominator — the same bytes the zip stream meters on
// its way in, so X and Y are the same currency).
func sumFileSizes(root string, rels []string) int64 {
	var total int64
	for _, rel := range rels {
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
			total += info.Size()
		}
	}
	return total
}

// barFeed adapts the bar's per-body metering to the zip stream
// constructors' onRead hook: nil bar → nil hook (zero cost), a bar →
// the counting closure. The zip goroutine calls it per read.
func barFeed(bar *cli.ProgressBar) func(int64) {
	if bar == nil {
		return nil
	}
	return func(n int64) { bar.InflightAdd(n) }
}
