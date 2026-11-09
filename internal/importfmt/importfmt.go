// Package importfmt implements pluggable remote-import formats
// (openspec add-remote-import D1/D2): a Location abstraction over the
// source transports (single archive, single XML file, HTTP directory
// listing + manifest fallback), a registry of ImportFormat
// implementations, and the in-the-box formats allure-results,
// allure2-report, allure3-report and junit.
//
// Contract: Import produces a batch of ingest.FileInput — the exact shapes
// a local allure-results upload would produce — plus run-level facts from
// report widgets. That keeps the guarantee from the ingest spec: remote
// imports pass through the same parse, dedupe and testRun-resolution path
// as batch results, and re-imports dedupe through the existing idempotent
// upserts (no new identity scheme).
//
// Fidelity rule: missing fields stay missing. Nothing is synthesized —
// values absent from the source (executor, timing, labels, retries) remain
// absent downstream.
package importfmt

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// Format IDs registered by core. IDJUnit stays as the SHARED
// vocabulary token (the --format value and report format name) even
// though the implementation now lives in plugins/junit — the format id
// namespace is the registry's, whichever side implements it.
const (
	IDAllureResults = "allure-results"
	IDAllure2Report = "allure2-report"
	IDAllure3Report = "allure3-report"
	IDJUnit         = "junit"
)

// Options carries fetch-level limits plus the attachment gate. Zero values
// get defaults; a nil HTTPClient gets a default client with the request
// timeout (server lanes inject a netguard-wired client).
type Options struct {
	// HTTPClient fetches every URL; nil = default client.
	HTTPClient *http.Client
	// RequestTimeout bounds each HTTP request (default 30s).
	RequestTimeout time.Duration
	// SniffBytes caps the classification read (default 64 KiB).
	SniffBytes int64
	// MaxFileBytes caps any single fetched file or archive (default
	// 64 MiB); larger files are an error, never a silent truncation.
	MaxFileBytes int64
	// MaxAttachmentBytes gates attachments: oversized attachments are
	// skipped and recorded in the ImportReport, never fatal. 0 = no gate.
	MaxAttachmentBytes int64
	// MaxWalkDepth bounds directory recursion depth (default 64) — a
	// self-nesting listing (a directory whose listing includes itself)
	// must not recurse forever. Overflows fail with ErrWalkTooDeep.
	MaxWalkDepth int
	// MaxFiles caps how many files one Import may emit (default
	// 200_000): a hostile or enormous location must not size the batch.
	// Overflows fail with ErrTooManyFiles.
	MaxFiles int
	// Progress, when set, is called after every fetched file with the
	// running count, byte total, and current path — the upload command
	// renders it (TTY single-line / plain interval); never blocks the
	// fetch loop.
	Progress func(files int, bytes int64, current string)
	// MaxTotalBytes caps the summed emitted bytes. The cap is SOFT for
	// attachments (openspec add-remote-import, the total-cap semantics
	// change): once the remaining budget cannot fit an attachment, that
	// attachment and every later attachment are skipped and recorded in
	// the ImportReport — never fatal. It stays HARD for every other
	// stream (results, perf, context/widget/manifest bytes): those
	// crossing the cap fail with ErrTooManyBytes — a hostile or
	// misconfigured source refusal (results always land, so a refusal
	// means the results alone were over). Default 8 GiB.
	MaxTotalBytes int64
	// FetchRetries bounds the per-fetch retry ATTEMPTS for TRANSIENT
	// transport failures (openspec add-remote-import, the mid-walk
	// throttle fix): connection refused/reset, EOF, and 429/502/503/504
	// — honoring Retry-After when the origin declares it. Non-transient
	// failures (404, 403, DNS) stay fatal immediately. 0 = default 3
	// attempts; -1 disables retries.
	FetchRetries int
	// Concurrency is the walk-fetch worker pool width (openspec
	// add-import-parallel): fetched files ride a bounded reorder window
	// and are emitted strictly in walk order. 0 = the default (6),
	// overridable through TESTORAMA_IMPORT_CONCURRENCY (bounds 1-16;
	// the server lane validates the env at boot — internal/config). 1
	// restores the serial fetch path exactly.
	Concurrency int
}

// Probe records one classification attempt (the "what was tried" of the
// classification error envelope).
type Probe struct {
	URL     string `json:"url"`
	Method  string `json:"method"`
	Outcome string `json:"outcome"`
	Detail  string `json:"detail,omitempty"`
}

// SkippedAttachment records one gate skip (name, size, limit — spec).
// For per-file gate skips (MaxAttachmentBytes) Limit is that gate; for
// total-cap lane skips Limit is the budget that REMAINED when the lane
// closed (the attachment did not fit in what was left of MaxTotalBytes).
type SkippedAttachment struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Limit int64  `json:"limit"`
}

// Skip-lane reasons, carried in the report's warnings (the records
// themselves stay the spec's {name, size, limit} shape).
const (
	// reasonAttachmentGate: skipped by Options.MaxAttachmentBytes.
	reasonAttachmentGate = "attachment size gate"
	// reasonTotalBudget: skipped because the total-cap budget left no
	// room (the soft MaxTotalBytes lane).
	reasonTotalBudget = "total-byte budget"
)

// ImportReport summarizes one import: counts plus the gate skips and
// classification probes (surfaced in batch responses and job progress).
type ImportReport struct {
	Format             string              `json:"format"`
	Files              int                 `json:"files"`
	Results            int                 `json:"results"`
	Attachments        int                 `json:"attachments"`
	Perf               int                 `json:"perf,omitempty"` // Allure 3 perf files (*-perf.json / performance.json), emitted verbatim for run-anchored metric extraction
	SkippedAttachments []SkippedAttachment `json:"skipped_attachments,omitempty"`
	Ignored            int                 `json:"ignored"` // present-but-unused files (history/, containers.json, …)
	// Resumed counts files a resume journal skipped because their batch
	// had already landed in a previous run (streaming imports).
	Resumed int     `json:"resumed,omitempty"`
	Probes  []Probe `json:"probes,omitempty"`
	// Warnings names source-level oddities that degraded — but did not
	// abort — the import: widgets that were unavailable (transient fetch
	// error, as opposed to legitimately missing), index entries whose
	// files never materialized, the total-cap attachment lane closing,
	// and similar. Empty on a clean import.
	Warnings []string `json:"warnings,omitempty"`

	// totalLaneWarned guards the one-time lane-closure warning (the
	// first total-cap attachment skip narrates it; the records carry the
	// rest). Never serialized.
	totalLaneWarned bool
}

// addSkip appends a gate record, keeping the slice nil when empty.
func (r *ImportReport) addSkip(name string, size, limit int64) {
	r.SkippedAttachments = append(r.SkippedAttachments,
		SkippedAttachment{Name: name, Size: size, Limit: limit})
}

// addSkipTotal records one SOFT total-cap skip (the attachment did not
// fit the remaining MaxTotalBytes budget) and — once per import — the
// warning that narrates the lane closure (the skip records carry the
// per-file facts; the warning carries the why and the knob-agnostic
// cap figure, so batch responses and SSE frames stay honest without
// naming caller-side config).
func (r *ImportReport) addSkipTotal(name string, size, remaining, cap int64) {
	r.SkippedAttachments = append(r.SkippedAttachments,
		SkippedAttachment{Name: name, Size: size, Limit: remaining})
	if !r.totalLaneWarned {
		r.totalLaneWarned = true
		r.addWarning("total-byte cap %s reached: %s did not fit the remaining %s — it and later attachments are skipped and recorded (%s never fatal; results and perf files always import)",
			unitsFormat(cap), name, unitsFormat(remaining), reasonTotalBudget)
	}
}

// SkippedAttachmentBytes sums the skip records' sizes — the honest
// bytes figure for job summaries and CLI output (the count rides
// len(SkippedAttachments)).
func (r *ImportReport) SkippedAttachmentBytes() int64 {
	if r == nil {
		return 0
	}
	var sum int64
	for _, s := range r.SkippedAttachments {
		sum += s.Size
	}
	return sum
}

// addWarning records one non-fatal degradation.
func (r *ImportReport) addWarning(format string, args ...any) {
	r.Warnings = append(r.Warnings, fmt.Sprintf(format, args...))
}

// budget caps an Import's output as it accumulates (Options.MaxFiles /
// MaxTotalBytes): one file too many or one non-attachment byte too many
// fails the import with the typed error instead of letting a hostile
// location size the batch (client DoS today, server memory in the jobs
// slice).
//
// Total-cap lanes (openspec add-remote-import, the total-cap semantics
// change): `bytes` counts EVERY emitted byte (the progress figure and
// the envelope attachments must fit inside); `core` counts the
// non-attachment streams (results, perf, context/widget/manifest).
// Core adds are always admitted and hard-fail past the cap — results
// ALWAYS land, so a core refusal means the results alone were over.
// Attachments are admitted only while they fit the REMAINING budget
// (maxBytes - bytes); the first one that does not fit closes the lane —
// it and every later attachment skip (recorded in the report, never
// fatal). Attachment bytes never trip the hard error.
type budget struct {
	maxFiles   int
	maxBytes   int64
	files      int
	bytes      int64 // all emitted bytes (admitted attachments included)
	core       int64 // non-attachment emitted bytes (the hard-cap lane)
	laneClosed bool  // once one attachment misses the remaining budget, later attachments skip unconditionally
	progress   func(files int, bytes int64, current string)
}

func newBudget(o Options) *budget {
	return &budget{maxFiles: o.MaxFiles, maxBytes: o.MaxTotalBytes, progress: o.Progress}
}

// add accounts for one emitted non-attachment file of n bytes (result,
// perf, context, widget, manifest, executor — everything the import
// MUST land). Hard-fails past the caps.
func (b *budget) add(name string, n int64) error {
	b.files++
	b.bytes += n
	b.core += n
	if b.progress != nil {
		b.progress(b.files, b.bytes, name)
	}
	if b.files > b.maxFiles {
		return fmt.Errorf("%w (%d > %d, at %s)", ErrTooManyFiles, b.files, b.maxFiles, name)
	}
	if b.maxBytes > 0 && b.core > b.maxBytes {
		return fmt.Errorf("%w (%d > %d non-attachment bytes, at %s)", ErrTooManyBytes, b.core, b.maxBytes, name)
	}
	return nil
}

// addAttachment decides the SOFT lane for one attachment of n bytes:
// admitted=true when it fits the remaining budget (accounted like any
// emitted file — files, bytes, progress, the MaxFiles hard cap);
// admitted=false when it does not — the lane closes, the caller skips
// and records, and every later attachment skips without a further
// check. remaining is the budget left at the decision (the skip
// record's Limit). Attachment bytes never fail the import.
func (b *budget) addAttachment(name string, n int64) (admitted bool, remaining int64, err error) {
	if b.maxBytes > 0 {
		if remaining = b.maxBytes - b.bytes; remaining < 0 {
			remaining = 0
		}
		if b.laneClosed || b.bytes+n > b.maxBytes {
			b.laneClosed = true
			return false, remaining, nil
		}
	}
	b.files++
	b.bytes += n
	if b.progress != nil {
		b.progress(b.files, b.bytes, name)
	}
	if b.files > b.maxFiles {
		return false, remaining, fmt.Errorf("%w (%d > %d, at %s)", ErrTooManyFiles, b.files, b.maxFiles, name)
	}
	// Admitted: report the budget left AFTER the emission (the next
	// attachment's decision bound).
	return true, b.maxBytes - b.bytes, nil
}

// RunSummary carries run-level facts extracted from report widgets. It is
// nil when the source carries none; individual zero fields mean "absent
// upstream", never "zero".
type RunSummary struct {
	ReportName string `json:"reportName,omitempty"`
	StartMs    int64  `json:"startMs,omitempty"`
	StopMs     int64  `json:"stopMs,omitempty"`
}

// Output is what an Import produces.
type Output struct {
	// Files is the normalized allure-results-shaped batch (result files,
	// attachment files, executor.json, environment.properties) — feed it
	// to ingest.IngestBatch unchanged.
	Files []ingest.FileInput
	// Report is the import report (always non-nil).
	Report *ImportReport
	// Run carries widget-derived run facts; nil when the source has none.
	Run *RunSummary
	// SourceURL names where the batch came from (provenance for callers).
	SourceURL string
}

// Format is one import format. Implementations must be safe for concurrent
// use. Sniff must be cheap (bounded probes); Import does the full walk.
type Format interface {
	// ID is the registry key and the --format value.
	ID() string
	// Sniff reports whether loc holds this format's shape.
	Sniff(ctx context.Context, loc *Location) (bool, error)
	// Import transforms the location into an ingest batch.
	Import(ctx context.Context, loc *Location, opts Options) (*Output, error)
}

// Registry holds formats keyed by ID (registration order = sniff order).
// Plugin formats (AttachPluginFormats) ride a SECOND phase: the core
// formats classify first (first-match, unchanged semantics); the plugin
// phase then runs its own rules (priority order, confidence wins,
// confidence ties error, down plugins abort with the distinct
// unavailable error — pluginadapt.go).
type Registry struct {
	byID  map[string]Format
	order []string
	// pluginClassify runs after the core formats did not match.
	pluginClassify func(ctx context.Context, loc *Location, opts Options) (Format, error)
}

// setPluginClassify installs the plugin detection phase (the adapter's
// seam; nil = no plugin formats attached).
func (r *Registry) setPluginClassify(fn func(ctx context.Context, loc *Location, opts Options) (Format, error)) {
	r.pluginClassify = fn
}

// NewRegistry returns a registry with the core formats registered
// (sniff order: the report formats first — a report root also lists
// widget and data files that could look like loose entries; report
// checks are more specific than the results walk). JUnit XML is NO
// LONGER core (openspec add-plugin-platform): the format moved to the
// first-party plugins/junit protocol plugin and registers through
// AttachPluginFormats when the plugin host is enabled.
func NewRegistry() *Registry {
	return &Registry{
		byID: map[string]Format{
			IDAllure2Report: &Allure2ReportFormat{},
			IDAllure3Report: &Allure3ReportFormat{},
			IDAllureResults: &AllureResultsFormat{},
		},
		order: []string{IDAllure2Report, IDAllure3Report, IDAllureResults},
	}
}

// Register adds a format; duplicate IDs are rejected (plugin formats and
// core formats share one namespace).
func (r *Registry) Register(f Format) error {
	id := f.ID()
	if id == "" {
		return fmt.Errorf("importfmt: format ID must not be empty")
	}
	if _, dup := r.byID[id]; dup {
		return fmt.Errorf("importfmt: format %q already registered", id)
	}
	r.byID[id] = f
	r.order = append(r.order, id)
	return nil
}

// Get resolves a format by ID (--format bypasses sniffing).
func (r *Registry) Get(id string) (Format, bool) {
	f, ok := r.byID[id]
	return f, ok
}

// registerPlugin adds a plugin format to the LOOKUP namespace WITHOUT
// joining the core sniff order — plugin formats classify as a phase
// (priority/confidence rules), never one-by-one in registration order.
func (r *Registry) registerPlugin(f Format) error {
	id := f.ID()
	if id == "" {
		return fmt.Errorf("importfmt: format ID must not be empty")
	}
	if _, dup := r.byID[id]; dup {
		return fmt.Errorf("importfmt: format %q already registered", id)
	}
	r.byID[id] = f
	return nil
}

// IDs lists registered format IDs in sniff order.
func (r *Registry) IDs() []string {
	out := make([]string, len(r.order))
	copy(out, r.order)
	return out
}

// Classify sniffs the location against every CORE format in order
// (first match wins), then — when plugin formats are attached — runs
// the plugin phase (all plugins asked, highest confidence wins, ties
// error, down plugins abort with the distinct unavailable error).
// No match is a *ClassifyError naming every probe.
func (r *Registry) Classify(ctx context.Context, loc *Location) (Format, error) {
	var tried []string
	for _, id := range r.order {
		f := r.byID[id]
		ok, err := f.Sniff(ctx, loc)
		if err != nil {
			tried = append(tried, fmt.Sprintf("%s: error: %v", id, err))
			continue
		}
		if ok {
			return f, nil
		}
		tried = append(tried, id+": no")
	}
	if r.pluginClassify != nil {
		// Plugin-phase refusals (down plugin, tie, detection failure)
		// surface VERBATIM — never wrapped in ClassifyError, never
		// swallowed (the 503 law).
		return r.pluginClassify(ctx, loc, loc.opts)
	}
	return nil, &ClassifyError{
		URL: loc.URL.String(), Probes: loc.Probes,
		FormatsTried: tried,
	}
}

// ClassifyError is the honest classification failure: it names the URL,
// every transport/format probe attempted, and their outcomes.
type ClassifyError struct {
	URL          string
	Probes       []Probe
	FormatsTried []string
}

func (e *ClassifyError) Error() string {
	var b strings.Builder
	b.WriteString("cannot classify location ")
	b.WriteString(e.URL)
	b.WriteString(": no registered format matched")
	for _, p := range e.Probes {
		b.WriteString("; probed ")
		b.WriteString(p.Method)
		b.WriteByte(' ')
		b.WriteString(p.URL)
		b.WriteString(" → ")
		b.WriteString(p.Outcome)
		if p.Detail != "" {
			b.WriteString(" (")
			b.WriteString(p.Detail)
			b.WriteByte(')')
		}
	}
	for _, f := range e.FormatsTried {
		b.WriteString("; format ")
		b.WriteString(f)
	}
	return b.String()
}

// OpenLocation classifies rawURL into a Location (transport + probes).
// Callers must Close the location when done (archive transport stages a
// temp file).
func OpenLocation(ctx context.Context, rawURL string, opts Options) (*Location, error) {
	return openLocation(ctx, rawURL, opts)
}

// ImportURL is the one-shot convenience: open, classify (or force a format
// ID when non-empty), import. errors.As(*ClassifyError) carries the probes.
func (r *Registry) ImportURL(ctx context.Context, rawURL string, formatID string, opts Options) (*Output, error) {
	loc, err := openLocation(ctx, rawURL, opts)
	if err != nil {
		return nil, err
	}
	defer loc.Close()
	var f Format
	if formatID != "" {
		gf, ok := r.Get(formatID)
		if !ok {
			return nil, fmt.Errorf("importfmt: unknown format %q (registered: %s)",
				formatID, strings.Join(r.IDs(), ", "))
		}
		f = gf
	} else {
		f, err = r.Classify(ctx, loc)
		if err != nil {
			return nil, err
		}
	}
	out, err := f.Import(ctx, loc, opts)
	if err != nil {
		return nil, err
	}
	out.SourceURL = loc.URL.String()
	out.Report.Format = f.ID()
	out.Report.Probes = append(out.Report.Probes, loc.Probes...)
	sortFiles(out.Files)
	return out, nil
}

// sortFiles orders the batch deterministically by name (stable import
// reports, stable raw-version comparisons).
func sortFiles(files []ingest.FileInput) {
	sort.SliceStable(files, func(i, j int) bool { return files[i].Name < files[j].Name })
}
