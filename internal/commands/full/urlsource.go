package full

// urlsource.go — the remote-import STREAMING lane for `upload <URL>`
// (add-remote-import + add-streaming-import), split out of the light
// commands package with add-thin-client: importfmt's registry pulls the
// server-side ingest/plugin closure, so the implementation lives here
// and the fat binary's main injects it into commands.StreamURLSource.
// The thin testo-client builds without it — a URL positional there
// fails with a clear refusal, flags and exit codes otherwise identical.
//
// The lane: transport-honest preflight (EstimateSource — an over-cap
// source refuses BEFORE any report body is fetched), then classify and
// stream in bounded batches through the importfmt Emitter + Spooler —
// each batch staged under the CLI's per-source spool root, zipped and
// POSTed by the CLI (commands.publishURLStream), journal-marked after
// the POST lands. Disk stays bounded at one batch; a multi-GB zip on a
// range-serving host never stages at all (ziprange transport).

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
	"github.com/burgdev/testorama/internal/netguard"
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

// StreamURLSource is commands.StreamURLSource's implementation: the
// fat-binary seam for `testo upload <URL>`. spoolRoot is the CLI's
// PER-SOURCE directory (hash of the URL under the spool parent) — the
// journal and the batch staging dirs live there together, so concurrent
// imports never collide (Spooler.Root contract).
func StreamURLSource(ctx context.Context, rawURL string, o commands.URLStreamOptions, spoolRoot string,
	onEstimate func(commands.URLEstimate),
	onBatch func(commands.URLStreamBatch) error,
	onProgress func(files int, bytes int64, current string)) (*commands.URLStreamResult, error) {

	// The fetch client: plain default transport — or, when the
	// invocation opted in via --allow-private-hosts, the SSRF netguard
	// with private destinations permitted (the per-invocation equivalent
	// of the server's allow_private_hosts config; the same discipline the
	// server lane applies — dial-checked connections, same-host redirects,
	// no scheme downgrade, and proxy env IGNORED because a proxy would
	// bypass the guard). Un-flagged runs keep today's transport unchanged
	// — the client lane has always been able to fetch private networks
	// (the machine running testo fetches; docs table pins it).
	var fetch http.Client
	if o.AllowPrivateHosts {
		g := netguard.New(netguard.Options{AllowPrivate: true})
		fetch = http.Client{Timeout: 60 * time.Second, Transport: g.Transport(), CheckRedirect: g.CheckRedirect}
	} else {
		fetch = http.Client{Timeout: 60 * time.Second, Transport: http.DefaultTransport}
	}
	if len(o.Headers) > 0 {
		fetch.Transport = headerTripper{base: fetch.Transport, headers: o.Headers}
	}
	opts := importfmt.Options{
		HTTPClient:         &fetch,
		MaxAttachmentBytes: o.Gate,
		MaxFiles:           o.MaxFiles,
		MaxTotalBytes:      o.MaxTotal,
		FetchRetries:       o.FetchRetries,
		Progress:           onProgress, // per emitted file, cumulative counts
	}

	// Preflight (fail fast, transport-honest): what the transport can
	// know about the source, and the typed over-cap refusal — BEFORE any
	// report body is fetched (the 413-class fail-fast).
	est, eerr := importfmt.EstimateSource(ctx, rawURL, opts)
	if eerr != nil {
		return nil, eerr
	}
	if oerr := est.OverCap(opts.MaxFiles, opts.MaxTotalBytes); oerr != nil {
		return nil, oerr
	}
	if onEstimate != nil {
		onEstimate(commands.URLEstimate{
			Transport: est.Transport, Files: est.Files, FilesExact: est.FilesExact,
			Bytes: est.Bytes, BytesExact: est.BytesExact,
			Results: est.Results, ResultsExact: est.ResultsExact,
			Notes: est.Notes,
		})
	}

	loc, err := importfmt.OpenLocation(ctx, rawURL, opts)
	if err != nil {
		return nil, err // includes the honest ClassifyError envelope
	}
	// The recorder remembers every path the import actually opened — the
	// snapshot zips exactly those (static report hosts are not walkable).
	rec := importfmt.NewRecorder()
	rec.Attach(loc)
	reg := importfmt.NewRegistry()
	// The CLI spawns the same format plugins the server runs (no frozen
	// converter copy): discovery under <exe>/plugins or
	// TESTORAMA_PLUGIN_DIR, stop when the import finishes.
	pluginRoot := o.PluginDir
	if pluginRoot == "" {
		pluginRoot = os.Getenv("TESTORAMA_PLUGIN_DIR")
		if pluginRoot == "" {
			if exe, err := os.Executable(); err == nil {
				pluginRoot = filepath.Join(filepath.Dir(exe), "plugins")
			}
		}
	}
	phost, perr := importfmt.SpawnCLIPlugins(ctx, reg, pluginRoot, importfmt.PluginFormatOptions{})
	if perr != nil {
		_ = loc.Close() // an abort path: the spawn's own error is returned; the close only releases the fetcher (a staged archive, a read body)
		return nil, perr
	}
	if phost != nil {
		defer phost.Stop(ctx)
	}
	var format importfmt.Format
	if o.FormatID != "" {
		f, ok := reg.Get(o.FormatID)
		if !ok {
			_ = loc.Close() // an abort path: the usage error is returned; the close only releases the fetcher
			return nil, fmt.Errorf("unknown --import-format %q (registered: %s)",
				o.FormatID, strings.Join(reg.IDs(), ", "))
		}
		format = f
	} else {
		f, cerr := reg.Classify(ctx, loc)
		if cerr != nil {
			_ = loc.Close() // an abort path: the classify error is returned; the close only releases the fetcher
			return nil, cerr
		}
		format = f
	}

	// Resume journal, bound to the source URL + ref in the per-source
	// spool root (--resume=false skips it entirely).
	var j *importfmt.Journal
	if !o.NoResume {
		j, err = importfmt.OpenJournal(spoolRoot, rawURL, o.Ref)
		if err != nil {
			_ = loc.Close() // an abort path: the journal's own error is returned; the close only releases the fetcher
			return nil, err
		}
	}

	// Bounded batches: the emitter flushes each batch through the
	// spooler (one staging dir, removed after the CLI's callback
	// returns), the journal marks the batch's keys once its POST landed.
	sp := &importfmt.Spooler{Root: spoolRoot}
	sink := func(bctx context.Context, b *importfmt.StreamBatch) error {
		return sp.Land(b, func(dir string, files []string) error {
			results := 0
			if b.Report != nil {
				results = b.Report.Results // cumulative result records through this batch
			}
			return onBatch(commands.URLStreamBatch{Index: b.Index, Last: b.Last, Dir: dir, Files: files, Results: results})
		})
	}
	out, serr := importfmt.StreamFormat(ctx, format, loc, opts,
		importfmt.StreamConfig{BatchFiles: o.BatchFiles, BatchBytes: o.BatchBytes}, j, sink)
	if serr != nil {
		if !o.KeepOpen {
			_ = loc.Close() // an abort path: the stream's error is returned; the close only releases the fetcher
		}
		return nil, fmt.Errorf("import %s: %w", format.ID(), serr)
	}
	res := &commands.URLStreamResult{
		Format:       out.Report.Format,
		Files:        out.Report.Files,
		Results:      out.Report.Results,
		Attachments:  out.Report.Attachments,
		Skipped:      len(out.Report.SkippedAttachments),
		SkippedBytes: out.Report.SkippedAttachmentBytes(),
		Ignored:      out.Report.Ignored,
		Resumed:      out.Report.Resumed,
		Warnings:     out.Report.Warnings,
	}
	if o.KeepOpen {
		res.Snapshot = &urlSnapshot{loc: loc, rec: rec}
	} else {
		_ = loc.Close() // the success path's release: the stream is complete; a read-side close and the staged file's removal, no reader for its error
	}
	return res, nil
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
