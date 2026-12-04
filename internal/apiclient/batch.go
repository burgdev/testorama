package apiclient

// batch.go — the streaming-import upload lane's client side (openspec
// add-streaming-import): a caller that lands importfmt batches spools
// each batch to disk (importfmt.Spooler) and POSTs it through the
// EXISTING batch upload lane, one request per batch, always the same
// testrun ref — server-side idempotency dedupes re-uploads, and the
// run only finishes when the LAST batch posts without ?live=1.

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
)

// ZipStream is a deterministic zip of a spool directory's files as a
// single-consumption request body (io.Pipe → chunked transfer). A
// FAILED request unwinds the writer through Finish — call it after
// every attempt (success or failure); a retry builds a fresh stream.
type ZipStream struct {
	pr   *io.PipeReader
	pw   *io.PipeWriter
	done chan struct{}
}

// ZipFiles starts a streaming zip of the named files (slash-separated,
// relative to dir; entries sorted). The write goroutine honors ctx
// cancellation; a read failure (HTTP request aborted before consuming
// the body) unwinds it through Finish's CloseWithError — the goroutine
// can never leak blocked on a pipe nobody reads.
func ZipFiles(ctx context.Context, dir string, names []string) *ZipStream {
	sorted := make([]string, len(names))
	copy(sorted, names)
	sort.Strings(sorted)
	zs := &ZipStream{done: make(chan struct{})}
	zs.pr, zs.pw = io.Pipe()
	go func() {
		defer close(zs.done)
		zw := zip.NewWriter(zs.pw)
		writeErr := func(err error) {
			_ = zw.Close()
			_ = zs.pw.CloseWithError(err)
		}
		for _, rel := range sorted {
			if ctx.Err() != nil {
				writeErr(ctx.Err())
				return
			}
			p := filepath.Join(dir, filepath.FromSlash(rel))
			f, err := os.Open(p) //nolint:gosec // G304: the uploader's own results: dir is the spool's staged batch directory (the URL lane's batch, the user's own scratch) and rel a relative name of the batch's walked file list under it; the CLI is the user's own tool (fix-lint-gosec, R-LG-4)
			if err != nil {
				writeErr(err)
				return
			}
			w, err := zw.Create(rel)
			if err != nil {
				_ = f.Close()
				writeErr(err)
				return
			}
			if _, err = io.Copy(w, f); err != nil {
				_ = f.Close()
				writeErr(err)
				return
			}
			_ = f.Close()
		}
		if err := zw.Close(); err != nil {
			_ = zs.pw.CloseWithError(err)
			return
		}
		_ = zs.pw.Close()
	}()
	return zs
}

// Read streams the zip body.
func (z *ZipStream) Read(p []byte) (int, error) { return z.pr.Read(p) }

// Finish unwinds the writer when the request failed before consuming
// the body (safe on success too — the writer is already done) and waits
// for the goroutine to exit, so a retry never races the previous
// attempt's pipe.
func (z *ZipStream) Finish(reqErr error) {
	if reqErr != nil {
		_ = z.pw.CloseWithError(reqErr)
	}
	<-z.done
}

// PostUploadBatch POSTs one batch zip to the project's upload lane
// (auto-resolving the testRun by external ref). live=true adds
// ?live=1, suppressing the server's auto-finish — the streaming lane
// keeps the run open until the FINAL batch posts with live=false
// (existing implicit-batch finish semantics). executor is the wrapper's
// JSON executor context ("" = none): it rides X-Testrun-Executor on EVERY
// batch — the first batch may be the run-create (X-Testrun-Ref
// auto-resolution), and any batch can be the first one that lands — and
// attaches idempotently server-side.
func (c *Client) PostUploadBatch(ctx context.Context, project, ref, title string, live bool, executor string, body io.Reader) (BatchResult, error) {
	return c.PostUploadBatchWithHeaders(ctx, project, ref, title, live, executor, body, nil)
}

// PostUploadBatchWithHeaders is PostUploadBatch plus extra request
// headers — the upload-lease handshake's per-batch refresh rides it
// (X-Testrun-Lease: 1, openspec add-upload-lease): a carrying batch
// opens-or-refreshes the resolved run's lease in its own transaction.
func (c *Client) PostUploadBatchWithHeaders(ctx context.Context, project, ref, title string, live bool, executor string, body io.Reader, extra map[string]string) (BatchResult, error) {
	var res BatchResult
	q := url.Values{}
	if title != "" {
		q.Set("title", title)
	}
	if live {
		q.Set("live", "1")
	}
	path := "/api/v1/projects/" + url.PathEscape(project) + "/uploads"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	hdrs := map[string]string{"X-Testrun-Ref": ref}
	if executor != "" {
		hdrs["X-Testrun-Executor"] = executor
	}
	for k, v := range extra {
		hdrs[k] = v
	}
	if err := c.Call(ctx, http.MethodPost, path, "application/zip", body, &res, hdrs); err != nil {
		return res, fmt.Errorf("upload batch: %w", err)
	}
	return res, nil
}
