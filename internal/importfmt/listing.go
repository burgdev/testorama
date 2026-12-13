package importfmt

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// listingFetcher walks an HTTP-indexed tree (Apache / nginx autoindex,
// GH-Pages/Jekyll index pages). Listing HTML is best-effort by design
// (openspec risk list): every parse failure names itself, and the archive
// / manifest / --format paths bound the blast radius.
type listingFetcher struct {
	loc *Location
}

func (l *listingFetcher) List(ctx context.Context, dir string) ([]FileInfo, error) {
	dir, derr := safeRel(dir)
	if derr != nil {
		return nil, derr
	}
	target := joinURL(l.loc.URL, dir)
	// Directory listings need the trailing slash: without it, relative
	// hrefs resolve as SIBLINGS of the dir (and servers answer with a
	// redirect or the wrong page).
	if !strings.HasSuffix(target, "/") {
		target += "/"
	}
	body, status, ctype := l.loc.fetchPrefixCap(ctx, target, l.loc.opts.SniffBytes*16)
	if status == -1 {
		return nil, fmt.Errorf("GET %s: request failed", target)
	}
	if status >= 400 {
		return nil, fmt.Errorf("GET %s: %s", target, httpText(status))
	}
	base, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	entries, ok := parseListing(body, base)
	if !ok {
		return nil, fmt.Errorf("GET %s: not a parseable directory listing (content-type %q); provide manifest.json or import an archive",
			target, ctype)
	}
	// parseListing returns names relative to the listed dir; Fetcher.List
	// promises location-relative full paths.
	for i := range entries {
		entries[i].Path = childPath(dir, entries[i].Path)
	}
	return entries, nil
}

func (l *listingFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	return l.loc.httpOpen(ctx, p)
}

// httpOpen GETs one location-relative path and returns its body as a
// stream plus the Content-Length when known (-1 otherwise). This is the
// HTTP fetch boundary: the path must pass safeRel AND the resolved URL
// must stay under the location root (same origin, path under the root
// directory) — a hostile path can never steer a request outside the root.
func (l *Location) httpOpen(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	p, err := safeRel(p)
	if err != nil {
		return nil, 0, err
	}
	target := joinURL(l.URL, p)
	if uerr := underRoot(l.URL, target); uerr != nil {
		return nil, 0, uerr
	}
	return l.httpOpenURL(ctx, target, p)
}

// httpOpenURL GETs one absolute same-origin URL (the single-file
// transport's root fetch); p names the file for error reporting only.
// Transient failures (connection refused/reset, EOF, 429/502/503/504)
// retry a bounded number of times with exponential backoff, honoring
// Retry-After when the origin declares it (retry.go — the mid-walk
// throttle fix); non-transient failures (404, 403, DNS) fail fast.
func (l *Location) httpOpenURL(ctx context.Context, target, p string) (io.ReadCloser, int64, error) {
	var rc io.ReadCloser
	var size int64
	err := retryFetchGet(ctx, fetchAttempts(l.opts.FetchRetries), func() error {
		r, n, oerr := l.httpOpenOnce(ctx, target, p)
		rc, size = r, n
		return oerr
	})
	if err != nil {
		return nil, 0, err
	}
	return rc, size, nil
}

// httpOpenOnce is one un-retried GET attempt (the body of the retry
// loop above): every attempt gets its own request timeout and its own
// body/cancel pairing — a 429's body is drained by the status branch,
// a success hands the still-open body to the caller.
func (l *Location) httpOpenOnce(ctx context.Context, target, p string) (io.ReadCloser, int64, error) {
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, target, nil)
	if err != nil {
		cancel()
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	resp, err := l.client.Do(req)
	if err != nil {
		cancel()
		return nil, 0, &FetchError{Path: p, Err: err}
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		fe := &FetchError{Path: p, Status: resp.StatusCode, NotFound: resp.StatusCode == http.StatusNotFound}
		// Retry-After rides the throttling statuses (429/502/503/504) so
		// the retry loop can honor the origin's own pacing word; unparsable
		// or absent values stay zero (the exponential backoff applies).
		if transientFetchErr(fe) {
			if secs, perr := strconv.Atoi(resp.Header.Get("Retry-After")); perr == nil && secs > 0 {
				fe.RetryAfter = time.Duration(secs) * time.Second
			}
		}
		cancel()
		return nil, 0, fe
	}
	size := resp.ContentLength // -1 when unknown
	return &ctxBody{rc: resp.Body, cancel: cancel}, size, nil
}

// ctxBody ties the response body to its request context cancel func.
type ctxBody struct {
	rc     io.ReadCloser
	cancel context.CancelFunc
}

func (b *ctxBody) Read(p []byte) (int, error) { return b.rc.Read(p) }
func (b *ctxBody) Close() error {
	err := b.rc.Close()
	b.cancel()
	return err
}

// fetchPrefixCap is fetchPrefix with an explicit read cap.
func (l *Location) fetchPrefixCap(ctx context.Context, target string, cap int64) (body []byte, status int, ctype string) {
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, -1, ""
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, -1, ""
	}
	defer resp.Body.Close()
	body, _ = io.ReadAll(io.LimitReader(resp.Body, cap))
	return body, resp.StatusCode, resp.Header.Get("Content-Type")
}

func httpText(status int) string { return fmt.Sprintf("HTTP %d %s", status, http.StatusText(status)) }

// staticFetcher serves static-host locations (any index-serving host —
// GH-Pages, apache/nginx with DirectoryIndex: the report's own index.html
// answers at the root, so no directory listing is ever seen). Classified
// via the widgets/summary.json marker (allure2), the root summary.json
// marker (allure3), or the test-results.json marker (allure3). Report
// data dirs are enumerated by trying a real listing first, then the
// report's OWN index files; the KNOWN PATH SET below covers the
// root-level and widget files the report formats read — the files a
// static host cannot list but every published report carries at fixed
// names (existence-checked per List: a static List must never name a
// file the host does not have).
type staticFetcher struct{ loc *Location }

// staticWidgetPaths are the widget files the report formats read on a
// static host: allure2's executor/environment/summary widgets (the
// executors.json array variant included — report.go's widget reader
// converts whichever exists) and allure3's allure_environment widget.
var staticWidgetPaths = []string{
	widgetsDir + "/executor.json",
	widgetsDir + "/executors.json",
	widgetsDir + "/environment.json",
	widgetsDir + "/allure_environment.json",
	widgetsDir + "/summary.json",
}

// staticRootPaths are the root-level files of a published report the
// static path set can enumerate: the shell, the allure3 root summary
// and the allure3 result index. data/ is deliberately NOT enumerable
// from the root here — data/attachments is hash-named (unlistable by
// construction); the case dirs keep their own index-driven enumeration
// above, so a Walk from the root stays coherent over exactly what the
// set knows.
var staticRootPaths = []string{"index.html", "summary.json", "test-results.json"}

// listKnownPaths existence-checks each known path (one bounded GET per
// candidate) and returns the ones the host actually serves.
func (s *staticFetcher) listKnownPaths(ctx context.Context, paths []string) ([]FileInfo, error) {
	var out []FileInfo
	for _, p := range paths {
		if _, status, _ := s.loc.fetchPrefix(ctx, joinURL(s.loc.URL, p)); status == 200 {
			out = append(out, FileInfo{Path: p, Size: -1})
		}
	}
	return out, nil
}

func (s *staticFetcher) List(ctx context.Context, dir string) ([]FileInfo, error) {
	switch cleanRel(dir) {
	case reportCasesDir:
		// Some static hosts still expose autoindex on subdirectories.
		lf := &listingFetcher{loc: s.loc}
		if entries, err := lf.List(ctx, dir); err == nil {
			return entries, nil
		}
		if uids, ok := reportCaseIndex(ctx, s.loc); ok {
			out := make([]FileInfo, 0, len(uids))
			for _, u := range uids {
				out = append(out, FileInfo{Path: childPath(reportCasesDir, u+".json")})
			}
			return out, nil
		}
	case a3ResultsDir:
		// Some static hosts still expose autoindex on subdirectories.
		lf := &listingFetcher{loc: s.loc}
		if entries, err := lf.List(ctx, dir); err == nil {
			return entries, nil
		}
		if ids, ok := a3IndexIDs(ctx, s.loc); ok {
			out := make([]FileInfo, 0, len(ids))
			for _, id := range ids {
				out = append(out, FileInfo{Path: childPath(a3ResultsDir, id+".json")})
			}
			return out, nil
		}
	case widgetsDir:
		// The known widget set, filtered to what this host serves —
		// executor/environment facts ride these files into every report
		// import (the static path set the widget reader reads through).
		return s.listKnownPaths(ctx, staticWidgetPaths)
	case "":
		// The root: the known root files plus the widgets directory
		// when it carries anything.
		out, err := s.listKnownPaths(ctx, staticRootPaths)
		if err != nil {
			return nil, err
		}
		if widgets, werr := s.listKnownPaths(ctx, staticWidgetPaths); werr == nil && len(widgets) > 0 {
			out = append(out, FileInfo{Path: widgetsDir, IsDir: true, Size: -1})
		}
		return out, nil
	}
	return nil, fmt.Errorf("static host: directory %q is not listable (no index, no manifest)", cleanRel(dir))
}

func (s *staticFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	return s.loc.httpOpen(ctx, p)
}

// manifestFetcher fetches exactly the paths a manifest.json names — the
// escape hatch when listings are off (openspec D2).
type manifestFetcher struct {
	loc   *Location
	root  *url.URL
	files []string
}

func (m *manifestFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	want, werr := safeRel(dir)
	if werr != nil {
		return nil, werr
	}
	var out []FileInfo
	seen := map[string]bool{}
	for _, f := range m.files {
		p, perr := safeRel(f)
		if perr != nil || p == "" {
			continue // entries were validated at open; skip anything re-hostile
		}
		if want == "" {
			// root: direct children only
			if strings.Contains(p, "/") {
				name := p[:strings.IndexByte(p, '/')]
				if seen[name] {
					continue
				}
				seen[name] = true
				out = append(out, FileInfo{Path: name, IsDir: true})
				continue
			}
			if !seen[p] {
				seen[p] = true
				out = append(out, FileInfo{Path: p})
			}
			continue
		}
		if !strings.HasPrefix(p, want+"/") {
			continue
		}
		rel := strings.TrimPrefix(p, want+"/")
		name, isDir := cutFirst(rel)
		// the child's manifest-relative path, the same for a file and a
		// directory (a file's entry under `want` carries the prefix too)
		full := want + "/" + name
		if !seen[full] {
			seen[full] = true
			out = append(out, FileInfo{Path: full, IsDir: isDir})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, nil
}

func (m *manifestFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	return m.loc.httpOpen(ctx, p)
}

// --- HTML listing parser ----------------------------------------------------

// anchorRe extracts href attributes (double/single/unquoted) — deliberately
// regex-based: stdlib-only constraint, and listing pages are generated
// markup, not adversarial documents (paths are re-validated after resolve).
var anchorRe = regexp.MustCompile(`(?i)<a\s[^>]*href\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)

// parseListing extracts directory entries from a listing page. ok=false
// means "this body is not a listing" (no usable anchors under the base).
// Entry sizes are best-effort: Apache/nginx autoindex pages carry a
// size cell after each anchor ("1.2K" / "344"), and parseListingSize
// rejects date/time tokens ("2024-01-15", "12:34") — entries without
// a parseable size keep Size=-1 (unknown until opened).
func parseListing(body []byte, base *url.URL) ([]FileInfo, bool) {
	dirPath := base.Path
	if !strings.HasSuffix(dirPath, "/") {
		dirPath += "/"
	}
	s := string(body)
	matches := anchorRe.FindAllStringSubmatchIndex(s, -1)
	var out []FileInfo
	seen := map[string]bool{}
	for mi, m := range matches {
		href := firstNonEmptyStr(submatch(s, m, 1), submatch(s, m, 2), submatch(s, m, 3))
		href = strings.TrimSpace(href)
		if href == "" || strings.HasPrefix(href, "#") {
			continue
		}
		ref, err := url.Parse(href)
		if err != nil {
			continue
		}
		// Explicit http/https scheme allowlist (fix-codeql-first-sweep R2):
		// relative links carry ref.Scheme == ""; absolute links must be
		// http or https and match the listing base's scheme and host.
		if ref.Scheme != "" && !strings.EqualFold(ref.Scheme, "http") && !strings.EqualFold(ref.Scheme, "https") {
			continue
		}
		resolved := base.ResolveReference(ref)
		if (!strings.EqualFold(resolved.Scheme, "http") && !strings.EqualFold(resolved.Scheme, "https")) ||
			!strings.EqualFold(resolved.Scheme, base.Scheme) ||
			!strings.EqualFold(resolved.Host, base.Host) {
			continue // off-site or non-matching scheme
		}
		// Only direct children of the listed directory count: deeper links,
		// parent/self links and apache "?C=N;O=D" sort links all fail this.
		if !strings.HasPrefix(resolved.Path, dirPath) || len(resolved.Path) <= len(dirPath) {
			continue
		}
		name := strings.TrimPrefix(resolved.Path, dirPath)
		isDir := strings.HasSuffix(name, "/")
		name = strings.TrimSuffix(name, "/")
		if name == "" || strings.Contains(name, "/") || name == "." || name == ".." {
			continue // deeper or degenerate
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		entry := FileInfo{Path: name, IsDir: isDir, Size: -1}
		// Size cell: the text between this anchor and the next one holds
		// the entry's metadata row (tags stripped first — apache table
		// cells glue the size to markup); the first parseable size token
		// wins, and date/time tokens never parse.
		regionEnd := len(s)
		if mi+1 < len(matches) {
			regionEnd = matches[mi+1][0]
		}
		region := listingTagRe.ReplaceAllString(s[m[1]:regionEnd], " ")
		for _, f := range strings.Fields(region) {
			if n, ok := parseListingSize(f); ok {
				entry.Size = n
				break
			}
		}
		out = append(out, entry)
	}
	return out, len(out) > 0
}

// submatch extracts one submatch's text from an index-based match.
func submatch(s string, m []int, group int) string {
	if len(m) < 2*group+2 || m[2*group] < 0 {
		return ""
	}
	return s[m[2*group]:m[2*group+1]]
}

// listingTagRe strips markup from a listing metadata region so size
// tokens are reachable (apache cells glue sizes to tags).
var listingTagRe = regexp.MustCompile(`(?i)<[^>]*>`)

// parseListingSize parses one listing size cell ("344", "1.2K", "3M",
// "512B") to bytes. Date/time tokens ("2024-01-15", "12:34", "-") do
// not parse — a cell that is not an unambiguous size keeps the entry
// size unknown, never a guessed number.
func parseListingSize(tok string) (int64, bool) {
	tok = strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.TrimSuffix(tok, ","), "B"), "b"))
	if tok == "" || tok == "-" {
		return 0, false
	}
	mult := int64(1)
	switch tok[len(tok)-1] {
	case 'K', 'k':
		mult, tok = 1<<10, tok[:len(tok)-1]
	case 'M', 'm':
		mult, tok = 1<<20, tok[:len(tok)-1]
	case 'G', 'g':
		mult, tok = 1<<30, tok[:len(tok)-1]
	}
	if tok == "" {
		return 0, false
	}
	var n float64
	var err error
	if n, err = strconv.ParseFloat(tok, 64); err != nil || n < 0 {
		return 0, false
	}
	return int64(n * float64(mult)), true
}

func firstNonEmptyStr(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}
