package importfmt

// estimate.go — transport-honest preflight sizing (openspec
// add-streaming-import): after the source shape is knowable and
// BEFORE any report body is fetched, say what the transport can know
// about the source's size, and refuse the import when the projection
// is over the caps (fail fast — an 11k-file/8GiB source must not be
// minutes of silent downloading just to die at the budget gate).
//
// Honesty rules (the spec's requirement):
//   - zip: one HEAD decides the bytes cap instantly; when the server
//     supports ranges, the central directory (Range-fetched, no body)
//     gives the EXACT file count and the exact uncompressed byte sum.
//   - Apache-style listings: exact count, size sum when every entry
//     carries a parseable size; bare/nginx-style listings: exact
//     count, sizes unknown.
//   - static report hosts: approximate count from the report's OWN
//     index (suites.json leaves / test-results.json), marked ~.
//   - manifest: exact count, sizes unknown.
//   - tar.gz: total from HEAD (compressed — a lower bound of the
//     emitted bytes); the file count only by streaming the archive
//     once WITHOUT materializing (bounded: the stream aborts at the
//     cap crossing, so a bomb stops at cap bytes, and an honest
//     archive validates before the import's own download starts).
//
// Every estimate carries exact flags; the mid-stream budget caps
// (Options.MaxFiles / MaxTotalBytes) remain the backstop — an estimate
// that says "unknown" never weakens them.

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

// Estimate is what the transport can know about a source before any
// report body is fetched. -1 = unknown; the Exact flags mark which
// numbers are measurements rather than approximations.
//
// Two dimensions (addendum — the progress-line result dimension):
// Files/Bytes are TRANSPORT truth (what will be fetched); Results is
// MEANING (how many test result records those files carry). A
// static-report index knows results but not files (attachments are
// unlistable) — projecting one as the other is the ~757-files-vs-3,398
// bug; each branch fills only the dimensions it can honestly know.
type Estimate struct {
	Transport  string `json:"transport"`
	Files      int64  `json:"files"`      // projected file count (-1 unknown)
	FilesExact bool   `json:"filesExact"` // count measured, not approximated
	Bytes      int64  `json:"bytes"`      // projected total bytes (-1 unknown)
	BytesExact bool   `json:"bytesExact"` // byte sum measured
	// Results projects the result records (-1 unknown) — the number of
	// tests the import will carry, as opposed to the file count.
	Results      int64 `json:"results"`      // projected result records (-1 unknown)
	ResultsExact bool  `json:"resultsExact"` // result count measured, not approximated
	// AttachmentBytes projects how much of Bytes is ATTACHMENT bytes
	// (-1 = split unknown): the SOFT total-cap lane (openspec
	// add-remote-import, the total-cap semantics change) — a projection
	// over the byte cap whose RESULT bytes stay in-cap proceeds with
	// attachment skipping instead of refusing.
	AttachmentBytes int64    `json:"attachmentBytes"` // -1 = split unknown
	Notes           []string `json:"notes,omitempty"`
	Probes          []Probe  `json:"probes,omitempty"`
}

func (e *Estimate) note(format string, args ...any) {
	e.Notes = append(e.Notes, fmt.Sprintf(format, args...))
}

// OverCap checks the projection against the effective caps (the
// caller's Options already carry the operator's --max-* overrides).
// The returned error is the typed budget error carrying the projected
// numbers (the spec: refusal MUST carry them). nil = proceed.
//
// Total-cap lanes (openspec add-remote-import, the total-cap semantics
// change): attachments are SOFT. When the projection can SPLIT
// attachment bytes from result bytes (AttachmentBytes >= 0 — zip
// central directory, listing sizes, a fully streamed tar.gz), a source
// whose TOTAL projects over the cap but whose RESULT bytes stay in-cap
// PROCEEDS — the import skips attachments past the remaining budget
// and records them (never fatal); only the result-byte crossing
// refuses. When the split is unknown, the total projection decides as
// before — the mid-stream budget caps remain the backstop, and an
// unprovable overage never weakens them. OverCapNote() carries the
// soft-proceed notice for the caller's preflight event.
func (e *Estimate) OverCap(maxFiles int, maxBytes int64) error {
	if e == nil {
		return nil
	}
	if e.Files > 0 && maxFiles > 0 && e.Files > int64(maxFiles) {
		return fmt.Errorf("%w (preflight: source projects %s%d files > cap %d — %s)",
			ErrTooManyFiles, tilde(e.FilesExact), e.Files, maxFiles, strings.Join(e.Notes, "; "))
	}
	if e.Bytes > 0 && maxBytes > 0 && e.Bytes > maxBytes {
		if e.AttachmentBytes >= 0 {
			core := e.resultBytes()
			if core <= maxBytes {
				return nil // SOFT proceed: the overage is attachment-shaped; OverCapNote narrates
			}
			return fmt.Errorf("%w (preflight: source projects %s%s result bytes > cap %s, of %s%s total with %s%s attachments — %s)",
				ErrTooManyBytes, tilde(e.BytesExact), unitsFormat(core), unitsFormat(maxBytes),
				tilde(e.BytesExact), unitsFormat(e.Bytes), tilde(e.BytesExact), unitsFormat(e.AttachmentBytes),
				strings.Join(e.Notes, "; "))
		}
		return fmt.Errorf("%w (preflight: source projects %s%s > cap %s — %s)",
			ErrTooManyBytes, tilde(e.BytesExact), unitsFormat(e.Bytes), unitsFormat(maxBytes),
			strings.Join(e.Notes, "; "))
	}
	return nil
}

// OverCapNote returns the preflight warning for the SOFT byte-cap case:
// the total projects over the cap, the attachment split is known, and
// the result bytes stay in-cap — the import proceeds and skips
// attachments past the remaining budget (recorded, never fatal);
// results and perf files always import. Empty when the soft path does
// not apply (in-cap, split unknown, or result bytes over).
func (e *Estimate) OverCapNote(maxBytes int64) string {
	if e == nil || e.Bytes <= 0 || maxBytes <= 0 || e.Bytes <= maxBytes || e.AttachmentBytes < 0 {
		return ""
	}
	if core := e.resultBytes(); core > maxBytes {
		return ""
	}
	return fmt.Sprintf("source projects %s%s over the %s total-byte cap, but only %s%s of it is result bytes (%s%s attachments) — proceeding with the soft cap: attachments past the remaining budget are skipped and recorded (never fatal); results and perf files always import",
		tilde(e.BytesExact), unitsFormat(e.Bytes), unitsFormat(maxBytes),
		tilde(e.BytesExact), unitsFormat(e.resultBytes()), tilde(e.BytesExact), unitsFormat(e.AttachmentBytes))
}

// resultBytes is the projected non-attachment byte sum (the hard-cap
// lane); AttachmentBytes < 0 callers must not use it.
func (e *Estimate) resultBytes() int64 {
	core := e.Bytes - e.AttachmentBytes
	if core < 0 {
		return 0
	}
	return core
}

// estimateEntryAttachmentish classifies one projected entry name as an
// ATTACHMENT (the soft total-cap lane): the loose allure-results
// attachment vocabulary ("*-attachment.*") or a report tree's
// data/attachments directory. Only name-carrying transports use it
// (zip central directory, listing walk, streamed tar.gz).
func estimateEntryAttachmentish(p string) bool {
	if ingest.IsAllure2Attachment(lastSegment(p)) {
		return true
	}
	return hasDirPrefix(p, reportAttachDir) || hasDirPrefix(p, a3AttachDir)
}

// estimateEntryResultish classifies one projected entry name as a
// RESULT record (the result dimension): a loose allure-results
// *-result.json or a report tree's data/test-cases / data/test-results
// directory.
func estimateEntryResultish(p string) bool {
	if ingest.IsAllure2Result(lastSegment(p)) {
		return true
	}
	return hasDirPrefix(p, reportCasesDir) || hasDirPrefix(p, a3ResultsDir)
}

func lastSegment(p string) string {
	if i := strings.LastIndexByte(p, '/'); i >= 0 {
		return p[i+1:]
	}
	return p
}

func hasDirPrefix(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

// tilde marks approximate projections.
func tilde(exact bool) string {
	if exact {
		return ""
	}
	return "~"
}

// unitsFormat renders byte counts compactly (the estimate rides SSE
// frames and CLI output; raw ints are unreadable at GiB scale).
func unitsFormat(n int64) string {
	switch {
	case n >= 1<<30 && n%(1<<30) == 0:
		return fmt.Sprintf("%dGiB", n>>30)
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%dMiB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%dKiB", n>>10)
	default:
		return strconv.FormatInt(n, 10)
	}
}

// EstimateSource measures what the transport can know about rawURL's
// source without fetching report bodies. It never errors on "cannot
// know" — unknowns come back as -1 with a note; only transport
// failures (unreachable host, 4xx/5xx on the classification probe)
// error. The returned probes explain every request made.
func EstimateSource(ctx context.Context, rawURL string, opts Options) (*Estimate, error) {
	opts = opts.withDefaults()
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("importfmt: bad URL %q: %w", rawURL, err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("importfmt: unsupported scheme %q (want http or https)", u.Scheme)
	}
	loc := &Location{URL: u, opts: opts, client: opts.HTTPClient}
	// Static-report index reads need a working Open path (the report's
	// own index files over plain HTTP).
	loc.f = &staticFetcher{loc: loc}

	est := &Estimate{Files: -1, Bytes: -1, Results: -1, AttachmentBytes: -1} // unknown until a branch measures
	probe := func(method, target, outcome, detail string) {
		est.Probes = append(est.Probes, Probe{URL: target, Method: method, Outcome: outcome, Detail: detail})
	}

	// Classification-shape probe: the same bounded prefix read
	// openLocation does (no report body is fetched here).
	body, status, ctype := loc.fetchPrefix(ctx, loc.URL.String())
	if status == -1 {
		probe("GET", loc.URL.String(), "unreachable", "")
		return nil, fmt.Errorf("importfmt: preflight: GET %s: request failed", loc.URL)
	}
	if status >= 400 {
		probe("GET", loc.URL.String(), strconv.Itoa(status), http.StatusText(status))
		return nil, fmt.Errorf("importfmt: preflight: GET %s: %s", loc.URL, httpText(status))
	}

	switch {
	case looksLikeZip(body):
		probe("GET", loc.URL.String(), "archive", "zip magic")
		estimateZip(ctx, loc, est)
	case looksLikeGzip(body):
		probe("GET", loc.URL.String(), "archive", "gzip magic")
		estimateTarGZ(ctx, loc, est)
	case status == 200 && (strings.Contains(ctype, "json") || looksLikeJSON(body)):
		if mf, ok := parseManifest(body); ok {
			probe("GET", loc.URL.String(), "manifest", fmt.Sprintf("%d files", len(mf)))
			est.Transport = KindManifest
			est.Files, est.FilesExact = int64(len(mf)), true
			est.Bytes = -1
			// The manifest carries NAMES: the result dimension is countable
			// exactly even though sizes stay unknown (the byte split is not).
			var results int64
			for _, name := range mf {
				if estimateEntryResultish(name) {
					results++
				}
			}
			est.Results, est.ResultsExact = results, true
			est.note("manifest lists files, not sizes")
			return est, nil
		}
		probe("GET", loc.URL.String(), "json", "not a manifest")
		est.Transport = "unknown"
		est.note("unrecognized source shape; caps remain the mid-stream backstop")
	case status == 200 && (strings.Contains(ctype, "html") || looksLikeHTML(body)):
		if entries, ok := parseListing(body, u); ok && len(entries) > 0 {
			probe("GET", loc.URL.String(), "listing", fmt.Sprintf("%d entries", len(entries)))
			estimateListing(ctx, loc, est)
			return est, nil
		}
		if root, ok := xmlRootElement(body); ok && isJUnitRootElement(root) {
			probe("GET", loc.URL.String(), "junit-xml", "root element "+root)
			est.Transport = KindSingleFile
			est.Files, est.FilesExact, est.BytesExact = 1, true, false
			if n, ok := loc.headSize(ctx, loc.URL.String()); ok {
				est.Bytes, est.BytesExact = n, true
			}
			return est, nil
		}
		// Static report markers (allure2 widgets/summary.json, allure3
		// test-results.json) — approximated from the report's own index.
		if estimateStaticReport(ctx, loc, est) {
			return est, nil
		}
		probe("GET", loc.URL.String(), "html", "no directory entries under this path")
		est.Transport = "unknown"
		est.note("unrecognized source shape; caps remain the mid-stream backstop")
	default:
		probe("GET", loc.URL.String(), strconv.Itoa(status), ctype)
		est.Transport = "unknown"
		est.note("unrecognized source shape; caps remain the mid-stream backstop")
	}
	return est, nil
}

// estimateZip: HEAD decides the bytes cap instantly (compressed total —
// a lower bound of the emitted bytes); a Range-fetched central
// directory (when the server supports ranges) adds the exact file
// count and the exact uncompressed sum.
func estimateZip(ctx context.Context, loc *Location, est *Estimate) {
	est.Transport = KindArchive
	total, hasTotal := loc.headSize(ctx, loc.URL.String())
	if hasTotal {
		est.Bytes, est.BytesExact = total, false // compressed, not emitted
		est.note("HEAD total %s is the compressed archive — a lower bound of the emitted bytes", unitsFormat(total))
	} else {
		est.Bytes = -1
		est.note("HEAD carried no length; byte cap decided mid-stream")
	}
	idx, _, zerr := zipRangeIndex(ctx, loc, loc.URL.String())
	if zerr != nil {
		est.note("central directory over ranges unavailable (%v) — count decided mid-stream", zerr)
		return
	}
	var sum, attSum, results int64
	for _, e := range idx {
		sum += e.size
		if estimateEntryAttachmentish(e.path) {
			attSum += e.size
		}
		if estimateEntryResultish(e.path) {
			results++
		}
	}
	est.Files, est.FilesExact = int64(len(idx)), true
	est.Bytes, est.BytesExact = sum, true
	est.AttachmentBytes = attSum // exact: entry names and sizes are measured
	est.Results, est.ResultsExact = results, true
	est.note("central directory over Range requests: exact entries and uncompressed sizes")
}

// estimateTarGZ: total from HEAD (compressed); the count only by
// streaming the archive once without materializing. The stream aborts
// the moment the projection crosses a cap, so an oversized source
// refuses at the crossing instead of after a full download; an honest
// source validates fully before the import's own download starts.
// HONEST COST (finding 9): for an IN-CAP source this count pass IS a
// full transfer of the compressed bytes, and the import then downloads
// the archive again — a deliberate double transfer (the alternative,
// counting during the real pass, would commit batches before the caps
// are proven; over-cap sources stop at the crossing and never pay the
// second download). Documented, not hidden.
func estimateTarGZ(ctx context.Context, loc *Location, est *Estimate) {
	est.Transport = KindArchive
	total, hasTotal := loc.headSize(ctx, loc.URL.String())
	if hasTotal {
		est.Bytes, est.BytesExact = total, false
		est.note("HEAD total %s is the compressed archive — a lower bound of the emitted bytes", unitsFormat(total))
	} else {
		est.Bytes = -1
	}
	// Count by streaming (no staging). Bounded by BOTH caps: the count
	// crossing MaxFiles or the running uncompressed sum crossing
	// MaxTotalBytes stops the stream and keeps the projection (the
	// refusal carries it). Note the double-transfer cost above: an
	// in-cap archive streams once HERE and once again when imported.
	rc, _, oerr := loc.httpOpenURL(ctx, loc.URL.String(), "")
	if oerr != nil {
		est.note("stream-count unavailable (%v) — caps decided mid-stream", oerr)
		return
	}
	defer rc.Close()
	var limited io.Reader = rc
	if total > 0 {
		limited = io.LimitReader(rc, total+1)
	}
	gz, gerr := gzip.NewReader(limited)
	if gerr != nil {
		est.note("stream-count failed to gunzip — caps decided mid-stream")
		return
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	var files, sum, attSum, results int64
	for {
		hd, herr := tr.Next()
		if herr == io.EOF {
			break
		}
		if herr != nil {
			est.note("stream-count stopped at a tar error (%v)", herr)
			break
		}
		if hd.Typeflag != tar.TypeReg {
			continue
		}
		files++
		sum += hd.Size
		if estimateEntryAttachmentish(hd.Name) {
			attSum += hd.Size
		}
		if estimateEntryResultish(hd.Name) {
			results++
		}
		if loc.opts.MaxFiles > 0 && files > int64(loc.opts.MaxFiles) {
			est.Files, est.FilesExact = files, false
			est.note("stream-count aborted: over the file cap at %d entries", files)
			return
		}
		if loc.opts.MaxTotalBytes > 0 && sum > loc.opts.MaxTotalBytes {
			est.Files, est.FilesExact = files, false
			est.Bytes, est.BytesExact = sum, false
			est.note("stream-count aborted: over the byte cap at %s", unitsFormat(sum))
			return
		}
	}
	est.Files, est.FilesExact = files, true
	est.Bytes, est.BytesExact = sum, true
	// A COMPLETE stream measured every name and size: both the byte
	// split and the result count are exact. An ABORTED stream (the cap
	// crossings above) keeps the split UNKNOWN — what it did not see
	// could be result bytes, and a partial split must never green-light
	// the soft path (the partial-walk invariant).
	est.AttachmentBytes = attSum
	est.Results, est.ResultsExact = results, true
	est.note("streamed the archive (no staging) for the exact count")
}

// estimateListing walks the listing tree (pages are metadata, not
// report bodies): exact count; the size sum only when every file
// entry carries a parseable size (Apache-style tables; bare nginx
// pages leave it unknown).
//
// Partial-walk honesty (openspec add-import-parallel): a subdirectory
// whose page will not list does NOT abort the count — the walk skips
// that subtree, keeps counting every other page and marks the result
// approximate (~) with a note. The single-page undercount (one bad
// subtree freezing the projection at "root files so far, exact") is
// the bug this replaces: an estimate that skipped pages never claims
// exactness. The IMPORT walk itself still fails loudly on an
// unlistable directory (existing contract) — the estimate only
// refuses to lie about what it saw.
func estimateListing(ctx context.Context, loc *Location, est *Estimate) {
	est.Transport = KindListing
	lf := &listingFetcher{loc: loc}
	var files, sum, attSum, results int64
	sizesKnown := true
	over := false
	skippedDirs := 0
	var rec func(dir string, depth int) error
	rec = func(dir string, depth int) error {
		if depth > loc.opts.MaxWalkDepth {
			return fmt.Errorf("%w (max %d, at %q)", ErrWalkTooDeep, loc.opts.MaxWalkDepth, dir)
		}
		entries, err := lf.List(ctx, dir)
		if err != nil {
			if dir == "" {
				return err // the root page is the classification probe
			}
			skippedDirs++ // one unlistable subtree: keep counting the rest
			return nil
		}
		for _, e := range entries {
			if e.IsDir {
				if err := rec(e.Path, depth+1); err != nil {
					return err
				}
				continue
			}
			files++
			if e.Size >= 0 {
				sum += e.Size
				if estimateEntryAttachmentish(e.Path) {
					attSum += e.Size
				}
			} else {
				sizesKnown = false
			}
			if estimateEntryResultish(e.Path) {
				results++
			}
			if loc.opts.MaxFiles > 0 && files > int64(loc.opts.MaxFiles) {
				over = true
				return errStopWalk
			}
		}
		return nil
	}
	err := rec("", 0)
	if err != nil && !errors.Is(err, errStopWalk) {
		est.note("listing walk stopped: %v", err)
	}
	est.Files = files
	est.FilesExact = err == nil && skippedDirs == 0
	if skippedDirs > 0 {
		est.note("listing walk could not list %d subdirectories — counted the rest (~)", skippedDirs)
		sizesKnown = false // the skipped subtrees' bytes were never seen
	}
	if over {
		est.FilesExact = false
		est.note("listing walk aborted: over the file cap at %d entries", files)
		return
	}
	// PARTIAL-WALK INVARIANT: a walk that skipped subtrees or stopped
	// early never claims exactness — skippedDirs forces Bytes unknown,
	// and a stopped walk's partial sum rides BytesExact=FilesExact=false
	// (rendered ~) so no cap decision trusts a partial count as measured.
	// The same discipline gates the ATTACHMENT SPLIT (the soft-cap lane
	// feeds on it): only a complete, size-carrying walk sets it.
	if sizesKnown {
		est.Bytes, est.BytesExact = sum, est.FilesExact
		if est.FilesExact {
			est.AttachmentBytes = attSum
		}
	} else {
		est.Bytes = -1
		est.note("listing carries no sizes — byte cap decided mid-stream")
	}
	est.Results, est.ResultsExact = results, est.FilesExact
}

// estimateStaticReport approximates a static-host report (no listing,
// no manifest — GH-Pages shape) from the report's OWN index: allure2
// suites/timeline leaves, allure3 test-results.json entries. Counts
// are marked approximate (attachments and retry files add more).
//
// The attachment blind spot (openspec add-import-parallel): the index
// counts CASES, but the import fetches every referenced attachment
// too — a 757-case report with ~20 attachments per case imports ~16k
// files, and a case-only denominator lies about progress and caps.
// The projection therefore SAMPLES a few index-listed case files
// (bounded reads, each capped like a listing page — never a bulk
// fetch), measures their attachment density and extrapolates with the
// honest ~ prefix. Sampling that yields nothing keeps the case count.
func estimateStaticReport(ctx context.Context, loc *Location, est *Estimate) bool {
	// allure2 marker: widgets/summary.json present.
	if _, status, _ := loc.fetchPrefix(ctx, joinURL(loc.URL, "widgets/summary.json")); status == 200 {
		est.Transport = "static-report"
		if uids, ok := reportCaseIndex(ctx, loc); ok {
			est.Results, est.ResultsExact = int64(len(uids)), false
			if sampled, perCase := sampleA2AttachmentDensity(ctx, loc, uids); sampled > 0 {
				projectAttachmentDensity(est, sampled, perCase)
			} else {
				// No measurable density: the file total is UNKNOWABLE on a
				// static host (attachments are unlistable) — a results count
				// projected as files is the ~757-vs-3,398 lie; only the
				// result dimension is honest here.
				est.Files = -1
				est.note("allure2 report index: ~%d results; attachment density unmeasurable — file total decided mid-stream", len(uids))
			}
		} else {
			est.Files = -1
			est.note("allure2 report index unavailable — counts decided mid-stream")
		}
		est.Bytes = -1
		return true
	}
	// allure3 marker: test-results.json.
	if body, status, _ := loc.fetchPrefix(ctx, joinURL(loc.URL, "test-results.json")); status == 200 {
		if ids, ok := parseA3IndexBody(body); ok {
			est.Transport = "static-report"
			est.Results, est.ResultsExact = int64(len(ids)), false
			if sampled, perCase := sampleA3AttachmentDensity(ctx, loc, ids); sampled > 0 {
				projectAttachmentDensity(est, sampled, perCase)
			} else {
				// The owner-shaped case (addendum): the index names results
				// the samples cannot read — the projection carries RESULTS,
				// never a results count masquerading as a file total.
				est.Files = -1
				est.note("allure3 report index: ~%d results; attachment density unmeasurable — file total decided mid-stream", len(ids))
			}
			est.Bytes = -1
			return true
		}
	}
	// Root summary.json marker (the openLocation 3a twin): the allure3
	// CLI writes the report's summary at the root; its stats.total is
	// an honest ~ projection of the RESULT records (never of files —
	// this branch has no index to sample attachment density from, so
	// the file total stays unknown; the owner's ~757-files line came
	// from exactly this results-as-files conflation).
	if body, status, _ := loc.fetchPrefix(ctx, joinURL(loc.URL, "summary.json")); status == 200 {
		est.Transport = "static-report"
		var sum struct {
			Stats struct {
				Total int64 `json:"total"`
			} `json:"stats"`
		}
		if json.Unmarshal(body, &sum) == nil && sum.Stats.Total > 0 {
			est.Results, est.ResultsExact = sum.Stats.Total, false
			est.Files = -1
			est.note("root summary.json: ~%d results (attachments uncountable without the result index — file total decided mid-stream)", sum.Stats.Total)
		} else {
			est.Files = -1
			est.note("static report (root summary.json) — counts decided mid-stream")
		}
		est.Bytes = -1
		return true
	}
	return false
}

// estimateSampleCases bounds the preflight attachment sampling: how
// many index-listed case files the projection reads. Each read is
// capped at a listing page's budget (SniffBytes × 16) — a bounded
// metadata probe, never a report-body download.
const estimateSampleCases = 4

// projectAttachmentDensity folds a measured attachments-per-case
// density into the estimate: results × (1 + density) files, marked ~,
// with the sampling evidence in the notes. The RESULT dimension
// (est.Results) is the case count; the FILE projection is the folded
// total. An all-zero density (nothing sampled or no attachments
// anywhere) keeps the caller's figures (Files stays unknown — the
// honest static-host case).
func projectAttachmentDensity(est *Estimate, sampled int, perCase float64) {
	cases := est.Results
	if cases <= 0 || perCase <= 0 {
		return
	}
	projected := cases + int64(math.Ceil(float64(cases)*perCase))
	est.Files = projected
	est.FilesExact = false
	est.note("sampled %d cases (~%.1f distinct attachments each): ~%d files projected for ~%d results",
		sampled, perCase, projected, cases)
}

// sampleA2AttachmentDensity reads up to estimateSampleCases case files
// the allure2 index names and measures their distinct valid
// attachment refs (the same refs the import fetches — test-stage
// steps, before/after stages and legacy top-level refs included).
// Unreadable or unparseable samples are excluded; zero good samples
// reports no density (the caller keeps the case count).
func sampleA2AttachmentDensity(ctx context.Context, loc *Location, uids []string) (sampled int, perCase float64) {
	if len(uids) == 0 {
		return 0, 0
	}
	k := len(uids)
	if k > estimateSampleCases {
		k = estimateSampleCases
	}
	var total int
	for _, uid := range uids[:k] {
		data, err := loc.ReadFile(ctx, childPath(reportCasesDir, uid+".json"), loc.opts.SniffBytes*16)
		if err != nil {
			continue
		}
		var rc reportCase
		if json.Unmarshal(data, &rc) != nil {
			continue // truncated-at-cap or hostile sample: exclude, never guess
		}
		refs := map[string]bool{}
		countCaseRefs(&rc, refs)
		total += len(refs)
		sampled++
	}
	if sampled == 0 {
		return 0, 0
	}
	return sampled, float64(total) / float64(sampled)
}

// sampleA3AttachmentDensity is the allure3 twin: samples records the
// test-results.json index names, counts distinct live (non-missed)
// attachment keys across body links, step entries and fixtures.
func sampleA3AttachmentDensity(ctx context.Context, loc *Location, ids []string) (sampled int, perCase float64) {
	if len(ids) == 0 {
		return 0, 0
	}
	k := len(ids)
	if k > estimateSampleCases {
		k = estimateSampleCases
	}
	var total int
	for _, id := range ids[:k] {
		data, err := loc.ReadFile(ctx, childPath(a3ResultsDir, id+".json"), loc.opts.SniffBytes*16)
		if err != nil {
			continue
		}
		var rec a3Result
		if json.Unmarshal(data, &rec) != nil {
			continue
		}
		refs := map[string]bool{}
		countA3AttLinks(&rec, refs)
		total += len(refs)
		sampled++
	}
	if sampled == 0 {
		return 0, 0
	}
	return sampled, float64(total) / float64(sampled)
}

// countCaseRefs counts one allure2 case's distinct valid attachment
// sources — the same traversal emitResult collects refs through.
func countCaseRefs(rc *reportCase, refs map[string]bool) {
	var step func(s reportStep)
	step = func(s reportStep) {
		collectRefs(s.Attachments, refs)
		for _, sub := range s.Steps {
			step(sub)
		}
	}
	if rc.TestStage != nil {
		for _, s := range rc.TestStage.Steps {
			step(s)
		}
		collectRefs(rc.TestStage.Attachments, refs)
	}
	for _, st := range rc.BeforeStages {
		collectRefs(st.Attachments, refs)
	}
	for _, st := range rc.AfterStages {
		collectRefs(st.Attachments, refs)
	}
	for _, a := range rc.Attachments { // legacy top-level refs
		if a.Source != "" && validUID(a.Source) {
			refs[a.Source] = true
		}
	}
}

// countA3AttLinks counts one allure3 record's distinct live attachment
// keys (body links, step entries, setup/teardown fixtures) — missed
// links never fetch, so they never count.
func countA3AttLinks(rec *a3Result, refs map[string]bool) {
	var entry func(e a3StepEntry)
	entry = func(e a3StepEntry) {
		if key, ok := a3AttKey(e.Link); ok && !e.Link.Missed {
			refs[key] = true
		}
		for _, sub := range e.Steps {
			entry(sub)
		}
	}
	for _, e := range rec.Steps {
		entry(e)
	}
	for _, fx := range rec.Setup {
		for _, e := range fx.Steps {
			entry(e)
		}
	}
	for _, fx := range rec.Teardown {
		for _, e := range fx.Steps {
			entry(e)
		}
	}
	for _, a := range rec.Attachments {
		if key, ok := a3AttKey(a.Link); ok && !a.Link.Missed {
			refs[key] = true
		}
	}
}

// headSize resolves a resource's total length: HEAD first (Content-
// Length), then a one-byte Range probe (Content-Range carries the
// total). ok=false means the transport does not tell.
func (l *Location) headSize(ctx context.Context, target string) (int64, bool) {
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodHead, target, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	if resp, err := l.client.Do(req); err == nil {
		defer resp.Body.Close()
		if resp.StatusCode < 400 && resp.ContentLength >= 0 {
			return resp.ContentLength, true
		}
	}
	// Range probe: bytes=0-0 → 206 + "Content-Range: bytes 0-0/TOTAL".
	_, _, total, ranged := l.rangeGet(ctx, target, 0, 0)
	if ranged && total > 0 {
		return total, true
	}
	return 0, false
}

// rangeGet fetches bytes [start,end] (inclusive) with a Range request.
// ranged=false means the server ignored Range (200 full-body or an
// error): the caller must treat the server as range-incapable. total
// is the full size when the response's Content-Range carries it.
// A body is only returned for ranged responses (a 200 would stream the
// WHOLE resource — never buffered here).
func (l *Location) rangeGet(ctx context.Context, target string, start, end int64) (body []byte, status int, total int64, ranged bool) {
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, 0, false
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, 0, 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return nil, resp.StatusCode, 0, false
	}
	cr := resp.Header.Get("Content-Range") // bytes 0-0/1234 or bytes 5-9/1234
	if i := strings.LastIndexByte(cr, '/'); i >= 0 {
		if n, perr := strconv.ParseInt(strings.TrimSpace(cr[i+1:]), 10, 64); perr == nil {
			total = n
		}
	}
	body, _ = io.ReadAll(io.LimitReader(resp.Body, end-start+1))
	return body, resp.StatusCode, total, true
}

// rangeGetSuffix fetches the last n bytes ("bytes=-n"): the tail is
// where a zip's end-of-central-directory lives, and the total is
// unknowable before the tail answers (servers reveal it in the
// Content-Range of a suffix response).
func (l *Location) rangeGetSuffix(ctx context.Context, target string, n int64) (body []byte, total int64, ranged bool) {
	cctx, cancel := context.WithTimeout(ctx, l.opts.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, false
	}
	req.Header.Set("User-Agent", "testorama-import/1")
	req.Header.Set("Range", fmt.Sprintf("bytes=-%d", n))
	resp, err := l.client.Do(req)
	if err != nil {
		return nil, 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return nil, 0, false
	}
	if cr := resp.Header.Get("Content-Range"); cr != "" {
		// "bytes START-END/TOTAL"
		if i := strings.LastIndexByte(cr, '/'); i >= 0 {
			if t, perr := strconv.ParseInt(strings.TrimSpace(cr[i+1:]), 10, 64); perr == nil {
				total = t
			}
		}
	}
	body, _ = io.ReadAll(io.LimitReader(resp.Body, n))
	return body, total, true
}
