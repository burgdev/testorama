package full

// urlsource.go — the remote-import fetch lane for `upload <URL>`
// (add-remote-import), split out of the light commands package with
// add-thin-client: importfmt's registry pulls the server-side
// ingest/plugin closure, so the implementation lives here and the fat
// binary's main injects it into commands.FetchURLSource. The thin
// testo-client builds without it — a URL positional there fails with a
// clear refusal, flags and exit codes otherwise identical.

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/units"
)

// --- URL source (add-remote-import) ---------------------------------------------

// headerTripper injects client-held request headers onto every fetch
// (client-side only — the server lane injects its own named credentials
// behind the SSRF guard).
type headerTripper struct {
	base    http.RoundTripper
	headers map[string]string
}

func (t headerTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if len(t.headers) > 0 {
		req = req.Clone(req.Context())
		for k, v := range t.headers {
			req.Header.Set(k, v)
		}
	}
	return t.base.RoundTrip(req)
}

// fetchURLSource is the client-side import lane: classify the published
// URL (archive / listing / Allure 2 report) through the SAME importfmt
// registry the server uses, transform to an allure-results-shaped batch
// and spool it to a temp dir — from there the normal batch/tus lanes
// upload it unchanged. Returns the still-open location when --include-
// report needs it (nil-able; the caller Closes it).
func FetchURLSource(ctx context.Context, rawURL, formatID string, gate int64, maxFiles int, maxTotal int64,
	headers map[string]string, keepOpen bool, meta func(string, ...any)) (commands.URLSnapshot, string, error) {
	if meta == nil {
		meta = func(string, ...any) {}
	}
	tr := http.RoundTripper(http.DefaultTransport)
	if len(headers) > 0 {
		tr = headerTripper{base: tr, headers: headers}
	}
	opts := importfmt.Options{
		HTTPClient:         &http.Client{Timeout: 60 * time.Second, Transport: tr},
		MaxAttachmentBytes: gate,
		MaxFiles:           maxFiles,
		MaxTotalBytes:      maxTotal,
		// Per-file fetch progress (importfmt's budget funnel), throttled:
		// every 100th file keeps an 11k-file import from spamming stderr;
		// the import's summary meta line below reports the final counts.
		Progress: func(files int, bytes int64, current string) {
			if files%100 == 0 {
				if current != "" {
					meta("fetched %d files (%s) — %s", files, units.Format(bytes), current)
				} else {
					meta("fetched %d files (%s)", files, units.Format(bytes))
				}
			}
		},
	}
	loc, err := importfmt.OpenLocation(ctx, rawURL, opts)
	if err != nil {
		return nil, "", err // includes the honest ClassifyError envelope
	}
	// The recorder remembers every path the import actually opened — the
	// snapshot zips exactly those (static report hosts are not walkable).
	rec := importfmt.NewRecorder()
	rec.Attach(loc)
	reg := importfmt.NewRegistry()
	var format importfmt.Format
	if formatID != "" {
		f, ok := reg.Get(formatID)
		if !ok {
			loc.Close()
			return nil, "", fmt.Errorf("unknown --import-format %q (registered: %s)",
				formatID, strings.Join(reg.IDs(), ", "))
		}
		format = f
	} else {
		f, cerr := reg.Classify(ctx, loc)
		if cerr != nil {
			loc.Close()
			return nil, "", cerr
		}
		format = f
	}
	meta("source %s classified as %s", rawURL, format.ID())
	out, ierr := format.Import(ctx, loc, opts)
	if ierr != nil {
		loc.Close()
		return nil, "", fmt.Errorf("import %s: %w", format.ID(), ierr)
	}
	out.SourceURL = rawURL
	out.Report.Format = format.ID()
	meta("imported %d results, %d attachments, %d skipped attachments, %d ignored files",
		out.Report.Results, out.Report.Attachments, len(out.Report.SkippedAttachments), out.Report.Ignored)
	for _, warn := range out.Report.Warnings {
		meta("warning: %s", warn)
	}

	// Spool the batch to disk so the EXISTING lanes (batch zip stream,
	// tus partitioning, offline journal) run unchanged.
	dir, derr := os.MkdirTemp("", "testorama-import-*")
	if derr != nil {
		loc.Close()
		return nil, "", derr
	}
	for _, f := range out.Files {
		if !filepath.IsLocal(f.Name) || strings.Contains(f.Name, "..") {
			continue // importfmt emits sanitized relative names; defense here too
		}
		p := filepath.Join(dir, filepath.FromSlash(f.Name))
		if merr := os.MkdirAll(filepath.Dir(p), 0o755); merr != nil {
			loc.Close()
			return nil, "", merr
		}
		if werr := os.WriteFile(p, f.Content, 0o644); werr != nil {
			loc.Close()
			return nil, "", werr
		}
	}
	if !keepOpen {
		loc.Close()
		return nil, dir, nil
	}
	return &urlSnapshot{loc: loc, rec: rec}, dir, nil
}

// urlSnapshot holds the still-open location plus the recorder of what
// the import fetched, and streams both into the server's snapshot lane.
type urlSnapshot struct {
	loc *importfmt.Location
	rec *importfmt.Recorder
}

func (s *urlSnapshot) Close() error { return s.loc.Close() }

// upload streams the fetched location as a zip — exactly the recorded
// paths plus the browsable root document — to the remote-import snapshot
// lane (run-level artifact; the run's report URL serves it once landed).
func (s *urlSnapshot) Upload(ctx context.Context, cl *client, project, ref, format string) error {
	paths := s.rec.Paths()
	if len(paths) == 0 {
		return errors.New("nothing was fetched to snapshot")
	}
	if rc, _, oerr := s.loc.OpenFile(ctx, "index.html"); oerr == nil {
		_ = rc.Close()
		paths = append([]string{"index.html"}, paths...)
	}
	pr, pw := io.Pipe()
	zw := zip.NewWriter(pw)
	go func() {
		var zipErr error
		for _, p := range paths {
			rc, _, oerr := s.loc.OpenFile(ctx, p)
			if oerr != nil {
				continue // vanished between import and snapshot: skip, not fail
			}
			w, cerr := zw.Create(p)
			if cerr != nil {
				_ = rc.Close()
				zipErr = cerr
				break
			}
			if _, cerr = io.Copy(w, rc); cerr != nil {
				_ = rc.Close()
				zipErr = cerr
				break
			}
			_ = rc.Close()
		}
		if zerr := zw.Close(); zipErr == nil && zerr != nil {
			zipErr = zerr
		}
		_ = pw.CloseWithError(zipErr)
	}()
	path := "/api/v1/projects/" + url.PathEscape(project) +
		"/testruns/" + url.PathEscape(ref) + "/remote-import/snapshot"
	var out struct {
		Data struct {
			TestRunID string `json:"testrunId"`
			Snapshot  string `json:"snapshot"`
			Size      int64  `json:"size"`
		} `json:"data"`
	}
	if err := cl.Call(ctx, "POST", path, "application/zip", pr, &out, nil); err != nil {
		return err
	}
	// Output parity: stdout stays EXACTLY the batchResult JSON object (the
	// one-line contract CI parses); snapshot info rides stderr.
	fmt.Fprintf(os.Stderr, "testorama upload: report snapshot %s (%d bytes)\n", out.Data.Snapshot, out.Data.Size)
	return nil
}
