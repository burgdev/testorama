package importfmt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// Transport kinds (Location.Kind).
const (
	KindArchive    = "archive"     // single zip / tar.gz fetched whole
	KindListing    = "listing"     // HTTP directory listing (apache/nginx/GH-Pages HTML)
	KindManifest   = "manifest"    // manifest.json escape hatch
	KindSingleFile = "single-file" // the root URL IS one file (single XML document)
)

// ErrFileTooLarge marks a fetch that exceeded MaxFileBytes (never a silent
// truncation).
var ErrFileTooLarge = errors.New("importfmt: file exceeds fetch cap")

// Output-size guards (client DoS today, server memory in the 2.3 job):
// typed errors, documented defaults, overridable via Options.
var (
	// ErrWalkTooDeep: the location tree descended past MaxWalkDepth
	// (self-nesting listings would otherwise recurse forever).
	ErrWalkTooDeep = errors.New("importfmt: location tree deeper than walk cap")
	// ErrTooManyFiles: the import produced more files than MaxFiles.
	ErrTooManyFiles = errors.New("importfmt: import exceeds file-count cap")
	// ErrTooManyBytes: the import produced more bytes than MaxTotalBytes.
	ErrTooManyBytes = errors.New("importfmt: import exceeds total-byte cap")
)

// FileInfo is one entry of a location directory.
type FileInfo struct {
	Path  string // slash-separated, relative to the location root, cleaned
	Size  int64  // -1 = unknown until opened
	IsDir bool
}

// Fetcher is the transport under a Location (D2): List one directory,
// Open one file. Implementations enforce the fetch caps.
type Fetcher interface {
	List(ctx context.Context, dir string) ([]FileInfo, error)
	Open(ctx context.Context, p string) (io.ReadCloser, int64, error)
}

// Location wraps a classified URL with its transport and the probes that
// classified it.
type Location struct {
	URL    *url.URL
	Kind   string
	Probes []Probe

	f      Fetcher
	opts   Options
	client *http.Client
}

// defaults fills zero-valued options.
func (o Options) withDefaults() Options {
	if o.RequestTimeout <= 0 {
		o.RequestTimeout = 30 * time.Second
	}
	if o.SniffBytes <= 0 {
		o.SniffBytes = 64 << 10
	}
	if o.MaxFileBytes <= 0 {
		o.MaxFileBytes = 64 << 20
	}
	if o.MaxWalkDepth <= 0 {
		o.MaxWalkDepth = 64
	}
	if o.MaxFiles <= 0 {
		// Real integration suites: 10k+ case files plus attachments (a
		// first real-world import died at 10,001). Generous headroom —
		// the BYTES caps remain the meaningful guard.
		o.MaxFiles = 200_000
	}
	if o.MaxTotalBytes <= 0 {
		// Large suites carry video/diff attachments; 512MiB was tight.
		// Typed errors name the limit; CLI flags override.
		o.MaxTotalBytes = 8 << 30
	}
	o.Concurrency = normalizeConcurrency(o.Concurrency)
	if o.HTTPClient == nil {
		o.HTTPClient = &http.Client{Timeout: o.RequestTimeout}
	}
	return o
}

// openLocation classifies rawURL into a Location: fetch the URL (bounded),
// recognize archive magic / HTML listing / manifest.json fallback / static
// report marker, and record every probe for the classification envelope.
func openLocation(ctx context.Context, rawURL string, opts Options) (*Location, error) {
	opts = opts.withDefaults()
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("importfmt: bad URL %q: %w", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("importfmt: unsupported scheme %q (want http or https)", u.Scheme)
	}
	loc := &Location{URL: u, opts: opts, client: opts.HTTPClient}
	probe := func(method, target, outcome, detail string) Probe {
		p := Probe{URL: target, Method: method, Outcome: outcome, Detail: detail}
		loc.Probes = append(loc.Probes, p)
		return p
	}

	// --- 1. fetch the URL head, bounded.
	body, status, ctype := loc.fetchPrefix(ctx, u.String())
	switch {
	case status > 0 && status >= 400:
		probe("GET", u.String(), strconv.Itoa(status), http.StatusText(status))
	case looksLikeZip(body):
		probe("GET", u.String(), "archive", "zip magic")
		return loc.openArchive(ctx, u.String(), true)
	case looksLikeGzip(body):
		probe("GET", u.String(), "archive", "gzip magic")
		return loc.openArchive(ctx, u.String(), false)
	case status == 200 && (strings.Contains(ctype, "json") || looksLikeJSON(body)):
		// The URL may BE a manifest; the location root is its directory.
		if mf, ok := parseManifest(body); ok {
			probe("GET", u.String(), "manifest", "root JSON manifest")
			return loc.openManifest(u, mf, "GET "+u.String()+" → manifest")
		}
		probe("GET", u.String(), "json", "not a manifest")
	case status == 200 && (strings.Contains(ctype, "html") || looksLikeHTML(body)):
		if entries, ok := parseListing(body, u); ok && len(entries) > 0 {
			probe("GET", u.String(), "listing", fmt.Sprintf("%d entries", len(entries)))
			loc.Kind = KindListing
			loc.f = &listingFetcher{loc: loc}
			return loc, nil
		}
		// A lone XML document (a JUnit report published as one file): the
		// body's first element is testsuites/testsuite. Checked only after
		// the listing parse fails — a real autoindex page is the directory
		// case and wins.
		if root, ok := xmlRootElement(body); ok && isJUnitRootElement(root) {
			probe("GET", u.String(), "junit-xml", "root element "+root)
			return loc.openSingleFile(u)
		}
		probe("GET", u.String(), "html", "no directory entries under this path")
	default:
		if status > 0 {
			probe("GET", u.String(), strconv.Itoa(status), ctype)
		}
	}

	// --- 2. manifest.json fallback (listings off / static hosts).
	manifestURL := joinURL(u, "manifest.json")
	if body, status, _ := loc.fetchPrefix(ctx, manifestURL); status == 200 {
		if mf, ok := parseManifest(body); ok {
			probe("GET", manifestURL, "manifest", fmt.Sprintf("%d files", len(mf)))
			return loc.openManifest(u, mf, "GET "+manifestURL+" → manifest")
		}
		probe("GET", manifestURL, "json", "not a manifest")
	} else if status > 0 {
		probe("GET", manifestURL, strconv.Itoa(status), "")
	}

	// --- 3. static-report marker (GH-Pages-style hosts with no listing and
	// no manifest): a widgets/summary.json at the root means the root is a
	// published Allure 2 report tree.
	summaryURL := joinURL(u, "widgets/summary.json")
	if _, status, _ := loc.fetchPrefix(ctx, summaryURL); status == 200 {
		probe("GET", summaryURL, "report-marker", "widgets/summary.json present")
		loc.Kind = KindListing // static tree: paths are known, listing off
		loc.f = &staticFetcher{loc: loc}
		return loc, nil
	} else if status > 0 {
		probe("GET", summaryURL, strconv.Itoa(status), "")
	}

	// --- 3a. root summary.json marker: the allure3 CLI writes the
	// report's summary at the ROOT (both a3 fixtures pin it; some
	// allure2 deploys expose one too). It COMPLEMENTS, never replaces,
	// the widgets/summary.json probe above — that one stays the
	// stronger, first-checked allure2 marker; this one classifies
	// static reports whose widget layout differs (owner report: an
	// allure3 CLI version whose test-results.json index shape
	// parseA3IndexBody did not know and whose widgets/ dir carries no
	// summary.json at all).
	rootSummaryURL := joinURL(u, "summary.json")
	if _, status, _ := loc.fetchPrefix(ctx, rootSummaryURL); status == 200 {
		probe("GET", rootSummaryURL, "report-marker", "summary.json present at the report root")
		loc.Kind = KindListing // static tree: paths are known, listing off
		loc.f = &staticFetcher{loc: loc}
		return loc, nil
	} else if status > 0 {
		probe("GET", rootSummaryURL, strconv.Itoa(status), "")
	}

	// --- 3b. static allure3-report marker: the Awesome shell answers the
	// root and test-results.json (the report's own result index) enumerates
	// the data files a static host cannot list.
	idxURL := joinURL(u, "test-results.json")
	if body, status, _ := loc.fetchPrefix(ctx, idxURL); status == 200 {
		if ids, ok := parseA3IndexBody(body); ok && len(ids) > 0 {
			probe("GET", idxURL, "report-marker", fmt.Sprintf("test-results.json: %d results", len(ids)))
			loc.Kind = KindListing // static tree: paths are known, listing off
			loc.f = &staticFetcher{loc: loc}
			return loc, nil
		}
		probe("GET", idxURL, "json", "not a test-results index")
	} else if status > 0 {
		probe("GET", idxURL, strconv.Itoa(status), "")
	}

	return nil, &ClassifyError{URL: u.String(), Probes: loc.Probes}
}

// openSingleFile wraps a single-file location: the URL names one XML
// document; the location surface is that file alone (List at the root
// returns it, any other path is not found). The name is the URL's base
// segment — validated at the boundary like every fetchable path.
func (l *Location) openSingleFile(u *url.URL) (*Location, error) {
	name := path.Base(u.Path)
	if name == "" || name == "/" || name == "." {
		return nil, fmt.Errorf("importfmt: single-file location needs a file-named URL: %s", u)
	}
	if _, err := safeRel(name); err != nil {
		return nil, fmt.Errorf("importfmt: single-file location name %q: %w", name, err)
	}
	l.Kind = KindSingleFile
	l.f = &singleFileFetcher{loc: l, name: name}
	return l, nil
}

// singleFileFetcher is the one-file transport: the root URL IS the file.
type singleFileFetcher struct {
	loc  *Location
	name string
}

// List returns the single file at the root; every other directory is
// not found (there is nothing else at this location).
func (s *singleFileFetcher) List(_ context.Context, dir string) ([]FileInfo, error) {
	if cleanRel(dir) != "" {
		return nil, &FetchError{Path: dir, NotFound: true}
	}
	return []FileInfo{{Path: s.name, Size: -1}}, nil
}

// Open fetches the root URL for the one file it serves.
func (s *singleFileFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	if p != s.name {
		return nil, 0, &FetchError{Path: p, NotFound: true}
	}
	return s.loc.httpOpenURL(ctx, s.loc.URL.String(), p)
}

// Close releases transport resources (archive temp files).
func (l *Location) Close() error {
	if c, ok := l.f.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}

// KindName returns the transport kind.
func (l *Location) KindName() string { return l.Kind }

// List returns one directory's entries (non-recursive, sorted).
func (l *Location) List(ctx context.Context, dir string) ([]FileInfo, error) {
	dir, err := safeRel(dir)
	if err != nil {
		return nil, err
	}
	entries, err := l.f.List(ctx, dir)
	if err != nil {
		return nil, fmt.Errorf("importfmt: list %q: %w", dir, err)
	}
	for i := range entries { // fetcher-returned paths re-verified at the boundary
		if p, serr := safeRel(entries[i].Path); serr != nil {
			return nil, fmt.Errorf("importfmt: list %q: %w", dir, serr)
		} else if p != entries[i].Path {
			entries[i].Path = p
		}
	}
	return entries, nil
}

// Walk visits every FILE under dir, depth-first, sorted. Recursion is
// bounded by Options.MaxWalkDepth (default 64): a self-nesting listing
// (a directory whose listing includes itself) fails with ErrWalkTooDeep
// instead of recursing forever.
func (l *Location) Walk(ctx context.Context, dir string, fn func(FileInfo) error) error {
	return l.walk(ctx, dir, fn, 0)
}

func (l *Location) walk(ctx context.Context, dir string, fn func(FileInfo) error, depth int) error {
	if depth > l.opts.MaxWalkDepth {
		return fmt.Errorf("%w (max %d, at %q)", ErrWalkTooDeep, l.opts.MaxWalkDepth, dir)
	}
	entries, err := l.List(ctx, dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir {
			if err := l.walk(ctx, e.Path, fn, depth+1); err != nil {
				return err
			}
			continue
		}
		if err := fn(e); err != nil {
			return err
		}
	}
	return nil
}

// OpenFile opens one file by location-relative path; size is the
// Content-Length when known (-1 otherwise).
func (l *Location) OpenFile(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	p, err := safeRel(p)
	if err != nil {
		return nil, 0, err
	}
	rc, size, err := l.f.Open(ctx, p)
	if err != nil {
		return nil, 0, fmt.Errorf("importfmt: open %q: %w", p, err)
	}
	return rc, size, nil
}

// ReadFile reads one file fully, bounded by cap (0 = MaxFileBytes).
func (l *Location) ReadFile(ctx context.Context, p string, cap int64) ([]byte, error) {
	if cap <= 0 {
		cap = l.opts.MaxFileBytes
	}
	rc, _, err := l.OpenFile(ctx, p)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, cap+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > cap {
		return nil, fmt.Errorf("%w (%s: %d > %d bytes)", ErrFileTooLarge, p, len(data), cap)
	}
	return data, nil
}

// ReadFileGated reads one file honoring the attachment gate: over the
// limit → (nil, size, nil) and the caller records the skip. The limit is
// re-checked AFTER the read, on MEASURED bytes (review fix 3): a
// transport that under-reports the size (a zip whose central directory
// lies about an entry, a proxy-mangled Content-Length) must not sneak
// oversized bytes past the gate — when the body outgrows its claimed
// size the read continues, still bounded by the decision bound, so the
// gate never decides on truncated data. size is the measured length
// when the transport lied, else the exact declared one.
func (l *Location) ReadFileGated(ctx context.Context, p string, limit int64) (data []byte, size int64, over bool, err error) {
	rc, known, err := l.OpenFile(ctx, p)
	if err != nil {
		return nil, 0, false, err
	}
	defer rc.Close()
	// The decision bound: with a gate, limit+1 bytes decide everything;
	// without one, the generic fetch cap does.
	bound := l.opts.MaxFileBytes
	if limit > 0 {
		bound = limit
	}
	// Trust a small-enough claimed size only as the INITIAL read bound.
	first := bound
	if known >= 0 && known <= bound {
		first = known
	}
	d, rerr := io.ReadAll(io.LimitReader(rc, first+1))
	if rerr != nil {
		return nil, 0, false, rerr
	}
	effective := known
	if known < 0 {
		effective = int64(len(d)) // unknown: measured is all we have
	} else if int64(len(d)) > known {
		// The body outgrew its claimed size: the metadata lied. Read on
		// (bounded) to measure the truth before deciding the gate.
		more, merr := io.ReadAll(io.LimitReader(rc, bound+1-int64(len(d))))
		if merr != nil {
			return nil, 0, false, merr
		}
		d = append(d, more...)
		effective = int64(len(d))
	}
	if limit > 0 {
		if effective > limit {
			return nil, effective, true, nil // over the gate: skip, record
		}
		return d, effective, false, nil
	}
	if effective > l.opts.MaxFileBytes {
		return nil, effective, false, fmt.Errorf("%w (%s: %d > %d bytes)",
			ErrFileTooLarge, p, effective, l.opts.MaxFileBytes)
	}
	return d, effective, false, nil
}

func maxOf(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// fetchPrefix does a bounded GET, returning body (≤ SniffBytes), status
// (-1 on transport error) and Content-Type.
func (l *Location) fetchPrefix(ctx context.Context, target string) (body []byte, status int, ctype string) {
	return l.fetchPrefixCap(ctx, target, l.opts.SniffBytes)
}

// --- classification sniffing helpers ---------------------------------------

func looksLikeZip(b []byte) bool {
	return len(b) >= 4 && b[0] == 'P' && b[1] == 'K' &&
		(b[2] == 3 && b[3] == 4 || // local file header
			b[2] == 5 && b[3] == 6 || // empty archive EOCD
			b[2] == 7 && b[3] == 8) // spanned marker
}

func looksLikeGzip(b []byte) bool { return len(b) >= 2 && b[0] == 0x1f && b[1] == 0x8b }

func looksLikeJSON(b []byte) bool {
	t := strings.TrimLeft(string(b), " \t\r\n")
	return strings.HasPrefix(t, "{") || strings.HasPrefix(t, "[")
}

// utf8BOM: publishers emit BOM'd XML documents (editors, some CI
// toolchains); the markup sniff strips it so the root-URL classification
// still reaches the XML root branch — xmlRootElement tolerates the BOM
// itself, but the branch is only entered when the body first LOOKS like
// markup. A BOM'd lone JUnit document must classify as single-file, not
// fall through to a ClassifyError that --format forcing cannot rescue
// (classification precedes format).
var utf8BOM = []byte("\xef\xbb\xbf")

func looksLikeHTML(b []byte) bool {
	t := strings.TrimLeft(string(bytes.TrimPrefix(b, utf8BOM)), " \t\r\n")
	return strings.HasPrefix(t, "<")
}

// parseManifest accepts ["a.json", …] or {"files": ["a.json", …]}.
func parseManifest(body []byte) ([]string, bool) {
	var arr []string
	if json.Unmarshal(body, &arr) == nil && len(arr) > 0 {
		return arr, true
	}
	var obj struct {
		Files []string `json:"files"`
	}
	if json.Unmarshal(body, &obj) == nil && len(obj.Files) > 0 {
		return obj.Files, true
	}
	return nil, false
}

// cleanRel normalizes a location-relative path (rejects escapes).
func cleanRel(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	p = path.Clean(p)
	p = strings.TrimPrefix(p, "./")
	if p == "." {
		return ""
	}
	return p
}

// joinURL resolves a child path against a base URL.
func joinURL(base *url.URL, rel string) string {
	joined := *base
	if !strings.HasSuffix(joined.Path, "/") {
		joined.Path += "/"
	}
	ref, err := url.Parse(rel)
	if err != nil {
		return base.String()
	}
	return joined.ResolveReference(ref).String()
}

// childPath joins a directory and one entry name.
func childPath(dir, name string) string {
	if dir == "" {
		return cleanRel(name)
	}
	return cleanRel(dir + "/" + name)
}
