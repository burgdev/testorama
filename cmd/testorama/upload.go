// Command upload is the batch lane: zip a results directory, POST it once
// (auto-resolve by X-Launch-Ref, auto-finish server-side — spec 02), print
// the counters, exit. Exit codes for CI: 0 ok, 1 upload/finish failure
// after retries, 2 usage/server-unreachable.
//
// The zip streams (io.Pipe → chunked body): a large results tree never
// buffers whole in memory. --report-url rides as executor context: it is
// merged into the batch's executor.json (or one is synthesized), which the
// server stores as the launch's report.url property (link mode — Testorama
// never generates reports itself, spec 06).
package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"syscall"
	"time"
)

func publishCmd(args []string) error {
	fs := flag.NewFlagSet("upload", flag.ContinueOnError)
	apiURL := fs.String("api-url", os.Getenv("TESTORAMA_API_URL"), "server base URL (env TESTORAMA_API_URL)")
	project := fs.String("project", os.Getenv("TESTORAMA_PROJECT"), "project id (env TESTORAMA_PROJECT)")
	launchRef := fs.String("launch-ref", os.Getenv("TESTORAMA_LAUNCH_REF"),
		"launch external ref, e.g. ci-tests#42 (env TESTORAMA_LAUNCH_REF)")
	resultsDir := fs.String("results-dir", "allure-results", "directory with result files")
	title := fs.String("title", "", "launch title (default: the ref)")
	reportURL := fs.String("report-url", "", "external report URL (link mode; stored as report.url)")
	apiKey := fs.String("api-key", os.Getenv("TESTORAMA_API_KEY"),
		"API key (env TESTORAMA_API_KEY); unset for auth mode none")
	format := fs.String("format", "text", "output: text | json")
	retries := fs.Int("retries", 4, "upload attempts (exponential backoff, 30s cap)")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-attempt HTTP timeout")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: testorama upload --api-url URL --project P --launch-ref REF [--results-dir DIR] [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *apiURL == "" || *project == "" || *launchRef == "" {
		return errors.New("upload: --api-url, --project and --launch-ref are required")
	}
	if *format != "text" && *format != "json" {
		return fmt.Errorf("upload: unknown --format %q (text|json)", *format)
	}
	if *retries < 1 {
		return errors.New("upload: --retries must be ≥ 1")
	}
	root, err := filepath.Abs(*resultsDir)
	if err != nil {
		return err
	}
	if st, err := os.Stat(root); err != nil || !st.IsDir() {
		return fmt.Errorf("upload: results dir %s is not a directory", root)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cl := newClient(*apiURL, *apiKey, *timeout)
	q := url.Values{}
	if *title != "" {
		q.Set("title", *title)
	}
	path := "/api/v1/projects/" + url.PathEscape(*project) + "/uploads"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}

	var res batchResult
	err = retry(ctx, *retries, time.Second, func() error {
		body, errBody := zipDirStream(ctx, root, *reportURL)
		if errBody != nil {
			return errBody
		}
		return cl.call(ctx, "POST", path, "application/zip", body, &res,
			map[string]string{"X-Launch-Ref": *launchRef})
	})
	if err != nil {
		var ae *apiError
		if errors.As(err, &ae) {
			return fmt.Errorf("upload: request failed: %w", err)
		}
		fmt.Fprintln(os.Stderr, "upload: server unreachable: "+err.Error())
		os.Exit(2)
	}

	if *format == "json" {
		enc := json.NewEncoder(os.Stdout)
		_ = enc.Encode(res)
	} else {
		fmt.Printf("launch %s (%s) %s/%s — %s\n", res.LaunchID, res.ExternalRef,
			res.Lifecycle, res.Verdict, res.Counts)
		fmt.Printf("batch %s: %s\n", res.BatchID, res.Counts)
	}
	return nil
}

// zipDirStream zips root (recursively, entries sorted for determinism) into
// a pipe reader consumed by the HTTP request. When reportURL is set, an
// executor.json entry is synthesized or merged so the server stores it as
// the launch's report.url property.
func zipDirStream(ctx context.Context, root, reportURL string) (io.Reader, error) {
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
		// dir carries none: the server stores reportUrl as the launch's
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
		if err := zw.Close(); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		_ = pw.Close()
	}()
	return pr, nil
}
