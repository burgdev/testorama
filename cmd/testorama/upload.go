// Command upload is the batch lane: zip a results directory, POST it once
// (auto-resolve by X-Testrun-Ref, auto-finish server-side — spec 02), print
// the counters, exit. Exit codes for CI: 0 ok, 1 upload/finish failure
// after retries, 2 usage/server-unreachable.
//
// The zip streams (io.Pipe → chunked body): a large results tree never
// buffers whole in memory. --report-url rides as executor context: it is
// merged into the batch's executor.json (or one is synthesized), which the
// server stores as the testrun's report.url property (link mode — Testorama
// never generates reports itself, spec 06).
package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/units"
)

func publishCmd(args []string) error {
	fs := pflag.NewFlagSet("upload", pflag.ContinueOnError)
	apiURL := fs.StringP("api-url", "a", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL, [cli] api_url)")
	project := fs.StringP("project", "p", os.Getenv("TESTORAMA_PROJECT"),
		"project id (env TESTORAMA_PROJECT, [cli] project) — required: upload refuses the git/cwd name guess")
	projectDash := fs.Bool("project-", false,
		"opt into project autodiscovery's git-repo/cwd name fallback (upload refuses the guess by default — an accidental project id is worse than a required flag)")
	testRunRef := fs.StringP("testrun-ref", "R", os.Getenv("TESTORAMA_TESTRUN_REF"),
		"test run external ref, e.g. ci-tests#42 (env TESTORAMA_TESTRUN_REF; {KEY} refs expand from [cli] env_file)")
	resultsDir := fs.StringP("results-dir", "d", "allure-results", "directory with result files")
	title := fs.StringP("title", "t", "", "test run title (default: the ref; {KEY} refs expand from [cli] env_file)")
	reportURL := fs.String("report-url", "", "external report URL (link mode; stored as report.url)")
	apiKey := fs.StringP("api-key", "k", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	format := fs.String("format", "text", "output: text | json")
	retries := fs.Int("retries", 4, "upload attempts (exponential backoff, 30s cap)")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-attempt HTTP timeout")
	tusThreshold := fs.String("tus-threshold", firstNonEmpty(os.Getenv("TESTORAMA_TUS_THRESHOLD"), tusDefaultThreshold),
		"files above this size upload via resumable tus instead of the batch POST (e.g. 10MB; 0 = never, env TESTORAMA_TUS_THRESHOLD)")
	// URL-source flags (add-remote-import): the positional URL form.
	// NOTE --format is already the OUTPUT format, so the import format is
	// --import-format (spec naming kept distinct on purpose).
	importFormat := fs.String("import-format", os.Getenv("TESTORAMA_IMPORT_FORMAT"),
		"with a URL source: force the import format (allure-results | allure2-report), bypassing sniffing (env TESTORAMA_IMPORT_FORMAT)")
	maxAttachment := fs.String("max-attachment", os.Getenv("TESTORAMA_IMPORT_MAX_ATTACHMENT"),
		"with a URL source: attachment size cap in human units (b/kb/mb/gb; a bare number = MB). Oversized attachments skip + record, never fatal (env TESTORAMA_IMPORT_MAX_ATTACHMENT)")
	headers := fs.StringArray("header", nil,
		"with a URL source: request header `NAME: VALUE` (repeatable; env TESTORAMA_IMPORT_HEADER_<NAME> adds more)")
	includeReport := fs.Bool("include-report", false,
		"with a URL source: also snapshot the fetched location as the testRun's report artifact")
	fs.Usage = subUsage(fs, "testo upload --api-url URL --project P --testrun-ref REF [--results-dir DIR | SOURCE-URL] [flags]",
		"testorama upload --api-url http://testorama:8080 --project acme --testrun-ref ci#42 --results-dir allure-results",
		"testo upload --api-url http://testorama:8080 --project acme --testrun-ref ci#42 https://ci.example.test/artifacts/42/allure-report --include-report")
	if wantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}
	if *testRunRef == "" {
		return errors.New("upload: --testrun-ref is required (--api-url/--project resolve from env or [cli] settings)")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("upload: unknown --format %q (text|json)", *format)
	}
	if *retries < 1 {
		return errors.New("upload: --retries must be ≥ 1")
	}
	tusLimit, terr := tusThresholdFromFlag(*tusThreshold)
	if terr != nil {
		return fmt.Errorf("upload: %w", terr)
	}
	// URL source: exactly one positional, and it must be http(s).
	srcURL := ""
	if fs.NArg() > 0 {
		if fs.NArg() > 1 {
			return usageError{fmt.Errorf("upload: one source at a time — a results dir via --results-dir or ONE source URL, got %d positional args", fs.NArg())}
		}
		if u, uerr := url.Parse(fs.Arg(0)); uerr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
			return usageError{fmt.Errorf("upload: positional source %q is not an http(s) URL (use --results-dir for a local directory)", fs.Arg(0))}
		}
		srcURL = fs.Arg(0)
	}
	var gate int64
	if *maxAttachment != "" {
		g, gerr := units.ParseBytes(*maxAttachment)
		if gerr != nil {
			return usageError{fmt.Errorf("upload: --max-attachment: %v", gerr)}
		}
		gate = g
	}
	reqHeaders, herr := importRequestHeaders(*headers)
	if herr != nil {
		return usageError{fmt.Errorf("upload: %v", herr)}
	}

	// Client settings + project/URL autodiscovery (add-run-autodiscovery).
	// upload REFUSES the git/cwd name fallback: it uploads an existing
	// dir — an accidental project id is worse than a required flag —
	// unless --project- explicitly opts in.
	cs, cerr := config.LoadClientSettings()
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	for _, w := range cs.Warnings {
		fmt.Fprintf(os.Stderr, "testorama: %s\n", w)
	}
	resolvedURL, cerr := resolveClientAPIURL(*apiURL, cs)
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	proj, projSource, cerr := resolveProjectID(*project, cs, *projectDash)
	if cerr != nil {
		return fmt.Errorf("upload: %w", cerr)
	}
	fmt.Fprintf(os.Stderr, "testorama upload: project %s (from %s)\n", proj, projSource)

	// [cli] env file: {KEY} refs in ref/title expand; the entries ride
	// the upload as (merged) environment.properties (volume-watcher parity).
	envProps, _ := loadClientEnvProps(cs, func(format string, a ...any) {
		fmt.Fprintf(os.Stderr, "testorama upload: "+format+"\n", a...)
	})
	expand := func(s string) string {
		if s == "" || envProps == nil {
			return s
		}
		out, missing := expandEnvTemplate(s, envProps)
		for _, k := range missing {
			fmt.Fprintf(os.Stderr, "testorama upload: env file %s has no value for {%s} — keeping the literal placeholder in %q\n", cs.EnvFile, k, s)
		}
		return out
	}
	ref, uploadTitle := expand(*testRunRef), expand(*title)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cl := newClient(resolvedURL, *apiKey, *timeout)

	var snap *urlSnapshot // held open for --include-report
	root := ""
	if srcURL != "" {
		var err error
		snap, root, err = fetchURLSource(ctx, srcURL, *importFormat, gate, reqHeaders, *includeReport,
			func(f string, a ...any) {
				fmt.Fprintf(os.Stderr, "testorama upload: "+f+"\n", a...)
			})
		if err != nil {
			return fmt.Errorf("upload: %w", err)
		}
		if snap != nil {
			defer snap.close()
		}
	} else {
		var err error
		root, err = filepath.Abs(*resultsDir)
		if err != nil {
			return err
		}
		if st, serr := os.Stat(root); serr != nil || !st.IsDir() {
			return fmt.Errorf("upload: results dir %s is not a directory", root)
		}
	}

	// tus routing (openspec add-tus-uploads): files above the threshold
	// leave the batch lane. With none above, the batch lane runs exactly
	// as before — zero behavior change below the threshold.
	big, small, perr := partitionByThreshold(root, tusLimit)
	if perr != nil {
		return perr
	}

	if len(big) > 0 {
		err := publishTUS(ctx, cl, root, proj, ref, uploadTitle,
			*reportURL, *format, *retries, big, small, envProps)
		if err == nil && snap != nil {
			if serr := snap.upload(ctx, cl, proj, ref, *format); serr != nil {
				return fmt.Errorf("upload: report snapshot: %w", serr)
			}
		}
		return err
	}
	if _, err := publishBatchLane(ctx, cl, root, proj, ref, uploadTitle,
		*reportURL, *format, *retries, envProps); err != nil {
		return err
	}
	if snap != nil {
		if serr := snap.upload(ctx, cl, proj, ref, *format); serr != nil {
			return fmt.Errorf("upload: report snapshot: %w", serr)
		}
	}
	return nil
}

// publishBatchLane is the plain batch POST lane (zips root, one request,
// auto-resolve by ref, auto-finish server-side): the tail of the dir
// upload path, shared with the URL source (which spools first).
func publishBatchLane(ctx context.Context, cl *client, root, proj, ref, title, reportURL,
	format string, retries int, envProps map[string]string) (batchResult, error) {
	q := url.Values{}
	if title != "" {
		q.Set("title", title)
	}
	path := "/api/v1/projects/" + url.PathEscape(proj) + "/uploads"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}

	ui := cli.New(os.Stdout)
	var spin *cli.Spinner
	if format != "json" {
		// The long-op spinner the design promised (task 2.1): zipping +
		// uploading the whole dir animates on a TTY; piped/CI output stays
		// clean (the plain Spinner is a silent no-op until Stop's final line).
		spin = ui.Spinner("uploading " + root)
	}

	var res batchResult
	err := retry(ctx, retries, time.Second, func() error {
		body, errBody := zipDirStream(ctx, root, reportURL, envProps)
		if errBody != nil {
			return errBody
		}
		return cl.Call(ctx, "POST", path, "application/zip", body, &res,
			map[string]string{"X-Testrun-Ref": ref})
	})
	if format != "json" {
		if err != nil {
			spin.Stop("upload failed: " + err.Error())
		} else {
			spin.Stop("uploaded batch " + res.BatchID)
		}
	}
	if err != nil {
		var ae *apiError
		if errors.As(err, &ae) {
			return res, fmt.Errorf("upload: request failed: %w", err)
		}
		fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
		os.Exit(2)
	}

	if format == "json" {
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(res)
	} else {
		// Charm polish (task 1.x): verdict + counters colored on a TTY,
		// the identical plain lines when piped (CI greps stay stable).
		if ui.Styled() {
			fmt.Printf("testrun %s (%s) %s/%s — %s\n", ui.Dim(res.TestRunID), res.ExternalRef,
				ui.Status(res.Lifecycle), ui.Status(res.Verdict), ui.CountsLine(cliCounts(res.Counts)))
			fmt.Printf("batch %s: %s\n", ui.Dim(res.BatchID), ui.CountsLine(cliCounts(res.Counts)))
		} else {
			fmt.Printf("testrun %s (%s) %s/%s — %s\n", res.TestRunID, res.ExternalRef,
				res.Lifecycle, res.Verdict, res.Counts)
			fmt.Printf("batch %s: %s\n", res.BatchID, res.Counts)
		}
	}
	return res, nil
}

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

// importRequestHeaders merges --header `NAME: VALUE` flags with
// TESTORAMA_IMPORT_HEADER_<NAME> env entries (the env suffix IS the header
// name verbatim — e.g. TESTORAMA_IMPORT_HEADER_Authorization='Bearer x').
// Flags win per name over env.
func importRequestHeaders(flagHeaders []string) (map[string]string, error) {
	out := map[string]string{}
	const envPrefix = "TESTORAMA_IMPORT_HEADER_"
	for _, kv := range os.Environ() {
		k, v, found := strings.Cut(kv, "=")
		if found && strings.HasPrefix(k, envPrefix) {
			name := strings.TrimPrefix(k, envPrefix)
			if name != "" && v != "" {
				out[name] = v
			}
		}
	}
	for _, h := range flagHeaders {
		name, value, found := strings.Cut(h, ":")
		if !found {
			return nil, fmt.Errorf("--header %q must be NAME: VALUE", h)
		}
		name, value = strings.TrimSpace(name), strings.TrimSpace(value)
		if name == "" || value == "" {
			return nil, fmt.Errorf("--header %q must be NAME: VALUE", h)
		}
		out[name] = value
	}
	return out, nil
}

// fetchURLSource is the client-side import lane: classify the published
// URL (archive / listing / Allure 2 report) through the SAME importfmt
// registry the server uses, transform to an allure-results-shaped batch
// and spool it to a temp dir — from there the normal batch/tus lanes
// upload it unchanged. Returns the still-open location when --include-
// report needs it (nil-able; the caller Closes it).
func fetchURLSource(ctx context.Context, rawURL, formatID string, gate int64, headers map[string]string,
	keepOpen bool, meta func(string, ...any)) (*urlSnapshot, string, error) {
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

func (s *urlSnapshot) close() { _ = s.loc.Close() }

// upload streams the fetched location as a zip — exactly the recorded
// paths plus the browsable root document — to the remote-import snapshot
// lane (run-level artifact; the run's report URL serves it once landed).
func (s *urlSnapshot) upload(ctx context.Context, cl *client, project, ref, format string) error {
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

// zipDirStream zips root (recursively, entries sorted for determinism) into
// a pipe reader consumed by the HTTP request. When reportURL is set, an
// executor.json entry is synthesized or merged so the server stores it as
// the testrun's report.url property. When envProps carries [cli] env-file
// entries, environment.properties is merged (env-file keys win per-key,
// matching the runner's mergeEnvProperties) or synthesized — the entries
// ride the testrun as properties.
func zipDirStream(ctx context.Context, root, reportURL string, envProps map[string]string) (io.Reader, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("results dir %s is empty", root)
	}
	sort.Strings(files)

	sawExecutor := false
	sawEnvProps := false
	pr, pw := io.Pipe()
	go func() {
		zw := zip.NewWriter(pw)
		writeErr := func(err error) {
			_ = zw.Close()
			_ = pw.CloseWithError(err)
		}
		for _, rel := range files {
			if ctx.Err() != nil {
				writeErr(ctx.Err())
				return
			}
			if filepath.Base(rel) == "executor.json" && reportURL != "" {
				sawExecutor = true
				exec := map[string]any{}
				if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); err == nil {
					_ = json.Unmarshal(data, &exec)
				}
				exec["reportUrl"] = reportURL
				if _, ok := exec["type"]; !ok {
					exec["type"] = "testorama-publish"
				}
				if data, err := json.Marshal(exec); err == nil {
					if w, err := zw.Create(rel); err == nil {
						_, _ = w.Write(data)
					}
				}
				continue
			}
			if filepath.Base(rel) == "environment.properties" && len(envProps) > 0 {
				sawEnvProps = true
				body, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
				if w, cerr := zw.Create(rel); cerr == nil {
					_, _ = w.Write(envPropsContent(body, envProps))
				}
				continue
			}
			f, err := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				continue
			}
			info, err := f.Stat()
			if err != nil {
				_ = f.Close()
				continue
			}
			hdr, err := zip.FileInfoHeader(info)
			if err != nil {
				_ = f.Close()
				continue
			}
			hdr.Name = rel
			hdr.Method = zip.Deflate
			w, err := zw.CreateHeader(hdr)
			if err != nil {
				_ = f.Close()
				continue
			}
			_, copyErr := io.Copy(w, f)
			_ = f.Close()
			if copyErr != nil {
				writeErr(copyErr)
				return
			}
		}
		// Synthesize executor.json when --report-url is set but the results
		// dir carries none: the server stores reportUrl as the testrun's
		// report.url property (link mode, spec 06).
		if reportURL != "" && !sawExecutor {
			exec, _ := json.Marshal(map[string]any{
				"type":      "testorama-publish",
				"reportUrl": reportURL,
			})
			if w, err := zw.Create("executor.json"); err == nil {
				_, _ = w.Write(exec)
			}
		}
		// Synthesize environment.properties when [cli] env_file is set but
		// the results dir carries none (the merge case was handled above).
		if len(envProps) > 0 && !sawEnvProps {
			if w, cerr := zw.Create("environment.properties"); cerr == nil {
				_, _ = w.Write(envPropsContent(nil, envProps))
			}
		}
		if err := zw.Close(); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()
	return pr, nil
}

// envPropsContent merges an existing environment.properties body with the
// [cli] env-file entries and renders the file body: existing KEY=VALUE
// lines survive unless the env file carries the key (env-file wins
// per-key — the same contract the runner's mergeEnvProperties applies
// on disk), env-file keys append sorted, comments/blank lines drop only
// when they collide with nothing (kept verbatim otherwise).
func envPropsContent(existing []byte, props map[string]string) []byte {
	keep := map[string]bool{}
	var lines []string
	for _, l := range strings.Split(string(existing), "\n") {
		l = strings.TrimSpace(l)
		if l == "" {
			continue
		}
		key := l
		if i := strings.Index(l, "="); i > 0 {
			key = l[:i]
		}
		if _, ours := props[key]; ours {
			continue // env-file key wins
		}
		if keep[key] {
			continue // duplicate: first occurrence wins
		}
		keep[key] = true
		lines = append(lines, l)
	}
	lines = append(lines, clientEnvPropsLine(props)...)
	if len(lines) == 0 {
		return nil
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

// partitionByThreshold splits a results dir's regular files by the tus
// routing threshold (openspec add-tus-uploads): files strictly above it
// upload resumably; the rest stay on the batch lane. Sorted for
// determinism.
func partitionByThreshold(root string, threshold int64) (big, small []string, err error) {
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, werr error) error {
		if werr != nil || !d.Type().IsRegular() {
			return nil
		}
		rel, rerr := filepath.Rel(root, p)
		if rerr != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if threshold > 0 {
			if info, ierr := d.Info(); ierr == nil && info.Size() > threshold {
				big = append(big, rel)
				return nil
			}
		}
		small = append(small, rel)
		return nil
	})
	sort.Strings(big)
	sort.Strings(small)
	return big, small, err
}

// publishTUS is the tus-routed upload lane: resolve the testrun
// idempotently (the batch lane's X-Testrun-Ref auto-resolution replaced by
// an explicit create), batch the small files against the testrun-SCOPED
// upload path (never auto-finishes — the tus uploads and the explicit
// finish own the lifecycle), upload each big file resumably, then finish.
//
// Ordering matters: results land before big attachments (the tus
// completion consumer links an upload only to already-ingested results).
// Output parity with the batch lane: the last JSON line is a
// batchResult-shaped object carrying the POST-FINISH lifecycle/verdict;
// tus progress events precede it. Exit codes match the batch lane (1
// upload/finish failure, 2 server-unreachable).
func publishTUS(ctx context.Context, cl *client, root, project, ref, title, reportURL,
	format string, retries int, big, small []string, envProps map[string]string) error {
	ui := cli.New(os.Stdout)
	pg := &progress{format: format, w: os.Stdout, prefix: "testorama upload"}
	var spin *cli.Spinner
	if format != "json" {
		spin = ui.Spinner("uploading " + root + " (tus lane)")
	}
	fail := func(stage string, err error) error {
		if format != "json" {
			spin.Stop("upload failed: " + err.Error())
		}
		var ae *apiError
		if errors.As(err, &ae) {
			return fmt.Errorf("upload: %s: %w", stage, err)
		}
		fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
		os.Exit(2)
		return nil
	}

	// 1. Idempotent testrun create (201 fresh / 200 reuse — the wire call
	// the watch lane's prepare uses).
	lv, status, rerr := resolveTestRun(ctx, cl, project, ref, title)
	if rerr != nil {
		return fail("resolve testrun", rerr)
	}
	pg.event("testrun", "testrunId", lv.ID, "externalRef", ref, "lifecycle", lv.Lifecycle)

	// The offline journal doubles as the tus location store: a killed
	// re-run of the SAME command resumes from the server offset.
	jr, jerr := openJournal(ref)
	if jerr != nil {
		return jerr
	}
	lane := &tusLane{
		base: cl.Base(), apiKey: cl.APIKey(), project: project, testRunID: lv.ID,
		pg: pg, journal: jr, tty: format != "json" && cliTTY(os.Stdout),
		retries: retries, // --retries governs the tus attempt budget too (review fix)
	}

	// 2. Small files batch first (results land before big attachments),
	// with the executor/report-url merge the batch lane applies. The zip
	// STREAMS (io.Pipe → chunked body, like the batch lane's zipDirStream —
	// review fix: the in-memory zip buffered the whole batch, which can
	// still be hundreds of MB near the threshold); each retry attempt
	// re-zips from disk (a pipe is single-consumption).
	var res batchResult
	haveBatch := false
	if present := existingFiles(root, small); len(present) > 0 {
		upPath := "/api/v1/projects/" + url.PathEscape(project) +
			"/testruns/" + url.PathEscape(lv.ID) + "/uploads"
		var zipped []string
		perr := retry(ctx, retries, time.Second, func() error {
			zs := zipSelectedStream(ctx, root, present, reportURL, envProps)
			err := cl.Call(ctx, "POST", upPath, "application/zip", zs, &res, nil)
			zipped = zs.finish(err)
			return err
		})
		if len(zipped) > 0 {
			haveBatch = true
		}
		if perr != nil {
			jr.add(zipped) // offline queue: a re-run replays it
			return fail("batch upload", perr)
		}
	}
	if format != "json" {
		if haveBatch {
			spin.Stop("uploaded batch " + res.BatchID + "; large files via tus")
		} else {
			spin.Stop("large files via tus")
		}
	}

	// 3. Big files, one resumable upload each. Result JSONs first (see the
	// ORDERING note in tus.go — the residual big↔big promotion race is
	// accepted and documented there). One ref index for the whole round
	// (per-file scans re-walked the tree — review fix).
	sort.SliceStable(big, func(i, j int) bool {
		return strings.HasSuffix(big[i], ".json") && !strings.HasSuffix(big[j], ".json")
	})
	refIdx := scanAllResultRefs(root)

	// Liveness while the transfers run (review fix — the flagship case):
	// the small batch stamped activity once, but a single big transfer can
	// outlast the server's heartbeat timeout (default 15m); the staleness
	// finisher would finish the testrun underneath the upload and the
	// remaining attachments would land on a finished run (or 409 once
	// closed). The side heartbeater beats until the last transfer returns;
	// interval from tusHeartbeatInterval (env TESTORAMA_TUS_HEARTBEAT,
	// default 60s — watch/run reuse their --heartbeat flag instead).
	beat := func(bctx context.Context) {
		if err := cl.CallBytes(bctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+
				"/testruns/"+url.PathEscape(lv.ID)+"/heartbeat",
			"", nil, nil, nil); err != nil {
			pg.event("warn", "message", "heartbeat failed: "+err.Error())
			return
		}
		pg.event("heartbeat", "at", time.Now().UnixMilli())
	}
	var upErr error
	whileHeartbeat(ctx, tusHeartbeatInterval(), beat, func() {
		for _, rel := range big {
			resultFile := ""
			if refs := refIdx[path.Base(rel)]; len(refs) == 1 {
				resultFile = refs[0] // explicit linkage; multiple refs: the server's scan links all
			}
			if uerr := lane.uploadFile(ctx, root, rel, resultFile); uerr != nil {
				// The journal keeps the upload location — re-running the same
				// command resumes from the server offset, not from zero.
				upErr = fmt.Errorf("file %s failed after retries (re-run to resume): %w", rel, uerr)
				return
			}
		}
	})
	if upErr != nil {
		// Exit-code parity with the batch lane (review fix): tusFail wraps
		// a known HTTP status in *apiError → exit 1; a plain transport
		// failure after the retry budget → exit 2 (server unreachable).
		return fail("tus", upErr)
	}

	// 4. Explicit finish (executor context rides like the agent lanes).
	fbody, _ := json.Marshal(map[string]any{"executor": executorFromEnv()})
	var fin testRunView
	if ferr := retry(ctx, 5, time.Second, func() error {
		return cl.CallBytes(ctx, "POST",
			"/api/v1/projects/"+url.PathEscape(project)+
				"/testruns/"+url.PathEscape(lv.ID)+"/finish",
			"application/json", fbody, &fin, nil)
	}); ferr != nil {
		return fail("finish", ferr)
	}
	pg.event("finish", "testrunId", fin.ID, "lifecycle", fin.Lifecycle, "verdict", fin.Verdict)

	// 5. Output parity: batchResult shape carrying the post-finish view.
	out := batchResult{
		ProjectID: project, TestRunID: fin.ID, TestRunTitle: fin.Title,
		ExternalRef: fin.ExternalRef, Lifecycle: fin.Lifecycle, Verdict: fin.Verdict,
		Counts: fin.Counts, Created: status == http.StatusCreated,
	}
	if haveBatch {
		out.BatchID = res.BatchID
	}
	if format == "json" {
		_ = json.NewEncoder(os.Stdout).Encode(out)
		return nil
	}
	if ui.Styled() {
		fmt.Printf("testrun %s (%s) %s/%s — %s\n", ui.Dim(out.TestRunID), out.ExternalRef,
			ui.Status(out.Lifecycle), ui.Status(out.Verdict), ui.CountsLine(cliCounts(out.Counts)))
	} else {
		fmt.Printf("testrun %s (%s) %s/%s — %s\n", out.TestRunID, out.ExternalRef,
			out.Lifecycle, out.Verdict, out.Counts)
	}
	if haveBatch {
		if ui.Styled() {
			fmt.Printf("batch %s: %s\n", ui.Dim(out.BatchID), ui.CountsLine(cliCounts(out.Counts)))
		} else {
			fmt.Printf("batch %s: %s\n", out.BatchID, out.Counts)
		}
	}
	return nil
}

// existingFiles filters rels to files still present on disk (skipping
// vanished entries up front keeps the empty-batch skip semantics of the
// old buffered zip; the last-instant vanishing race is handled inside
// the stream writer, which skips per entry).
func existingFiles(root string, rels []string) []string {
	out := make([]string, 0, len(rels))
	for _, rel := range rels {
		if st, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err == nil && st.Mode().IsRegular() {
			out = append(out, rel)
		}
	}
	return out
}

// zipStream is a streaming zip of a selected file list (io.Pipe →
// chunked request body): memory use is O(1) in batch size, matching the
// batch lane's zipDirStream (review fix: the previous zipSelected
// buffered the whole batch in a bytes.Buffer). The writer goroutine
// applies the executor/report-url merge the batch lane applies: a
// pre-existing executor.json merged with --report-url, or a synthesized
// one when --report-url is set and none exists (the server stores
// reportUrl as the testrun's report.url property, link mode — spec 06).
// finish MUST be called after the request returns, success or failure.
type zipStream struct {
	pr     *io.PipeReader
	pw     *io.PipeWriter
	done   chan struct{}
	zipped []string // written only by the goroutine; safe after done closes
}

// zipSelectedStream starts the stream; the caller passes the *zipStream
// itself as the request body (it implements io.Reader).
func zipSelectedStream(ctx context.Context, root string, rels []string, reportURL string, envProps map[string]string) *zipStream {
	sorted := append([]string(nil), rels...)
	sort.Strings(sorted)
	zs := &zipStream{done: make(chan struct{})}
	zs.pr, zs.pw = io.Pipe()
	go func() {
		defer close(zs.done)
		zw := zip.NewWriter(zs.pw)
		writeErr := func(err error) {
			_ = zw.Close()
			_ = zs.pw.CloseWithError(err)
		}
		sawExecutor := false
		sawEnvProps := false
		for _, rel := range sorted {
			if ctx.Err() != nil {
				writeErr(ctx.Err())
				return
			}
			if filepath.Base(rel) == "executor.json" && reportURL != "" {
				sawExecutor = true
				exec := map[string]any{}
				if raw, rerr := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel))); rerr == nil {
					_ = json.Unmarshal(raw, &exec)
				}
				exec["reportUrl"] = reportURL
				if _, ok := exec["type"]; !ok {
					exec["type"] = "testorama-publish"
				}
				if raw, merr := json.Marshal(exec); merr == nil {
					if w, cerr := zw.Create(rel); cerr == nil {
						_, _ = w.Write(raw)
						zs.zipped = append(zs.zipped, rel)
					}
				}
				continue
			}
			if filepath.Base(rel) == "environment.properties" && len(envProps) > 0 {
				sawEnvProps = true
				body, _ := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
				if w, cerr := zw.Create(rel); cerr == nil {
					_, _ = w.Write(envPropsContent(body, envProps))
					zs.zipped = append(zs.zipped, rel)
				}
				continue
			}
			f, oerr := os.Open(filepath.Join(root, filepath.FromSlash(rel)))
			if oerr != nil {
				continue
			}
			info, serr := f.Stat()
			if serr != nil || !info.Mode().IsRegular() {
				_ = f.Close()
				continue
			}
			hdr, herr := zip.FileInfoHeader(info)
			if herr != nil {
				_ = f.Close()
				continue
			}
			hdr.Name = rel
			hdr.Method = zip.Deflate
			w, cerr := zw.CreateHeader(hdr)
			if cerr != nil {
				_ = f.Close()
				continue
			}
			_, copyErr := io.Copy(w, f)
			_ = f.Close()
			if copyErr != nil {
				// Unlike the buffered form, a mid-entry copy failure cannot
				// be skipped: the entry is already half-written into the body.
				writeErr(copyErr)
				return
			}
			zs.zipped = append(zs.zipped, rel)
		}
		// Synthesize executor.json when --report-url is set but the results
		// dir carries none (same merge as the batch lane's zipDirStream).
		if reportURL != "" && !sawExecutor {
			exec, _ := json.Marshal(map[string]any{"type": "testorama-publish", "reportUrl": reportURL})
			if w, cerr := zw.Create("executor.json"); cerr == nil {
				_, _ = w.Write(exec)
			}
		}
		// Synthesize environment.properties for [cli] env-file entries
		// (same merge as the batch lane).
		if len(envProps) > 0 && !sawEnvProps {
			if w, cerr := zw.Create("environment.properties"); cerr == nil {
				_, _ = w.Write(envPropsContent(nil, envProps))
			}
		}
		if err := zw.Close(); err != nil {
			_ = zs.pw.CloseWithError(err)
			return
		}
		_ = zs.pw.Close()
	}()
	return zs
}

func (z *zipStream) Read(p []byte) (int, error) { return z.pr.Read(p) }

// finish reports the entry list that actually went in (vanished files
// skipped; the journal replays exactly those) and is safe to call after
// the request returns, success or failure: a non-nil reqErr unblocks the
// writer when the body was never consumed (e.g. connect refused before
// the first byte — the pipe would otherwise block the goroutine forever).
// Idempotent on an already-closed pipe.
func (z *zipStream) finish(reqErr error) []string {
	if reqErr != nil {
		_ = z.pw.CloseWithError(reqErr)
	}
	<-z.done
	return z.zipped
}
