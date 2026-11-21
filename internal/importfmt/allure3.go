package importfmt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Allure3ReportFormat imports a published Allure 3 report (openspec
// add-import-formats) — the `allure@3` CLI's output tree, which is also
// the exact shape our own synthesizer emits for the vendored Awesome
// viewer (internal/reports/synthesize.go; verified against genuine
// allure@3.16.0 CLI output, see testdata/allure3-report/PROVENANCE.md).
//
// THE CONTRACT is the report's OWN data layout:
//
//	data/test-results/<id>.json — one flat record per ATTEMPT: retries
//	  ship as their own files AND inside the latest record's retries[]
//	  (full records — a static host without the retry file still yields
//	  the attempt from the retries block). steps[] is a MIXED array:
//	  type:"step" entries (flat per-step message/trace, start/stop) and
//	  type:"attachment" entries ({link:{id (content hash), name,
//	  contentType, missed, …}}) interleaved in execution order.
//	  setup[]/teardown[] are before/after fixtures (same step entries).
//	data/attachments/<sha1> — attachment bytes, hash-named; a link with
//	  missed:true was already absent when the report was generated
//	  (warning, never fetched, never fatal).
//	widgets/allure_environment.json — [{name, values[]}] from the source
//	  results dir's environment.properties → environment.properties.
//	index.html — the shell; its window.allureReportOptions JSON carries
//	  executor (the results dir's executor.json, verbatim) and
//	  runSummary{start,stop} + reportName → executor.json / RunSummary.
//	test-results.json — the byId index (latest attempts): the
//	  enumeration fallback on static hosts.
//
// Run STATISTICS (summary.json stats, widget counters) are deliberately
// not imported — counters are derived at the model layer, never trusted
// from the source.
//
// Fidelity: missing fields stay missing. flaky/muted/known flags,
// groupedLabels and the hidden/masked parameter flags have no allure2
// result-file equivalent and are dropped (documented limits);
// description/descriptionHtml now CARRY (openspec
// add-case-descriptions-versions — serialized to the result-file
// shape, sanitized/converted at the ingest parse);
// setup/teardown steps fold to result-level attachment refs — the model
// layer has no before/after-stage concept (same policy as allure2-report).
// Per-record facts (status, error, timing, labels, parameters, links,
// step trees with per-step message/trace/timing/parameters) serialize to
// "<id>-result.json" and enter ingest through ParseAllure2Result — the
// same parse, dedupe and testRun-resolution path as any other upload.
type Allure3ReportFormat struct{}

// ID implements Format.
func (Allure3ReportFormat) ID() string { return IDAllure3Report }

// allure3 report-tree locations this format reads.
const (
	a3ResultsDir = "data/test-results"
	a3AttachDir  = "data/attachments"
)

// Sniff reports whether the location is an allure3 report: a non-empty
// data/test-results/ (via listing), or — on static hosts — the report's
// own test-results.json index naming results.
func (Allure3ReportFormat) Sniff(ctx context.Context, loc *Location) (bool, error) {
	entries, err := loc.List(ctx, a3ResultsDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir && strings.HasSuffix(e.Path, ".json") {
				return true, nil
			}
		}
		return false, nil
	}
	if ids, ok := a3IndexIDs(ctx, loc); ok {
		return len(ids) > 0, nil
	}
	return false, nil
}

// a3Result is the report's test-result record — only the fields
// consumed; unknown fields tolerated (groupedLabels, breadcrumbs, …).
type a3Result struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	FullName    string        `json:"fullName"`
	HistoryID   string        `json:"historyId"`
	Start       int64         `json:"start"`
	Stop        int64         `json:"stop"`
	Status      string        `json:"status"`
	Description string        `json:"description"`     // markdown (add-case-descriptions-versions)
	DescHTML    string        `json:"descriptionHtml"` // html — sanitized + converted at the ingest parse
	Labels      []model.Label `json:"labels"`
	Parameters  []a3Param     `json:"parameters"`
	Links       []model.Link  `json:"links"`
	Steps       []a3StepEntry `json:"steps"`
	Setup       []a3Fixture   `json:"setup"`
	Teardown    []a3Fixture   `json:"teardown"`
	Error       *a3Error      `json:"error"`
	Attachments []a3AttEntry  `json:"attachments"` // aggregated body links
	Retries     []a3Result    `json:"retries"`     // full records (own files on listing hosts)
	AIVerdict   string        `json:"aiVerdict"`   // AI-verdict contract pass-through
	TestCase    struct {
		ID string `json:"id"`
	} `json:"testCase"`
}

// a3Param carries the report's parameter flags; hidden/masked have no
// result-file equivalent and are dropped (the value round-trips).
type a3Param struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Excluded bool   `json:"excluded"`
}

// a3Error is the flat error block (message + trace).
type a3Error struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

// a3StepEntry is one entries of the mixed steps[] array: a step
// (type:"step") or an attachment link (type:"attachment").
type a3StepEntry struct {
	Type       string        `json:"type"`
	Name       string        `json:"name"`
	Status     string        `json:"status"`
	Message    string        `json:"message"`
	Trace      string        `json:"trace"`
	Start      int64         `json:"start"`
	Stop       int64         `json:"stop"`
	Steps      []a3StepEntry `json:"steps"`
	Parameters []a3Param     `json:"parameters"`
	Link       *a3AttLink    `json:"link"`
}

// a3AttEntry is the record-level attachments[] wrapper.
type a3AttEntry struct {
	Link *a3AttLink `json:"link"`
	Type string     `json:"type"`
}

// a3AttLink is the attachment link: id is the bare content hash and
// ext the ORIGINAL extension — the bytes live at
// data/attachments/<id+ext>; missed:true means the bytes were already
// absent upstream when the report was generated.
type a3AttLink struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Ext         string `json:"ext"`
	ContentType string `json:"contentType"`
	Missed      bool   `json:"missed"`
}

// a3Fixture is one setup/teardown entry (type: before|after).
type a3Fixture struct {
	Name   string        `json:"name"`
	Status string        `json:"status"`
	Steps  []a3StepEntry `json:"steps"`
}

// Import transforms the report into one whole-batch output — the
// same walk as StreamImport over a collector sink (stream.go).
func (Allure3ReportFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	rep := &ImportReport{Format: IDAllure3Report}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := a3ReportWalk(ctx, loc, opts, em)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// StreamImport implements StreamingFormat.
func (Allure3ReportFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return a3ReportWalk(ctx, loc, opts, em)
}

// a3ReportWalk emits the report's records, attachment bytes and
// shell/environment facts through the emitter.
func a3ReportWalk(ctx context.Context, loc *Location, opts Options, em *Emitter) (*Output, error) {
	opts = opts.withDefaults()
	rep := em.Report()
	out := &Output{Report: rep}

	records, err := collectA3Records(ctx, loc, opts, rep, em)
	if err != nil {
		return nil, err
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("importfmt: %s: no test results under %s at %s: %w",
			IDAllure3Report, a3ResultsDir, loc.URL, ErrNoResults)
	}

	// Result files: every attempt (its own file, or the retries block on
	// hosts where the file is not reachable).
	attLinks := map[string]bool{} // link id → missed-only (false = live ref)
	for _, rec := range records {
		if err := emitA3Result(em, rec.source, rec.rec, attLinks); err != nil {
			return nil, err
		}
		rep.Results++
	}

	// Attachment bytes for every referenced link (record-level union,
	// step-nested, setup/teardown), through the gate.
	if err := importA3Attachments(ctx, loc, em, opts, attLinks); err != nil {
		return nil, err
	}

	// Shell options (executor + run summary) and the environment widget.
	if err := importA3Shell(ctx, loc, out, em, opts); err != nil {
		return nil, err
	}
	if err := importA3Environment(ctx, loc, em, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// a3Record pairs one parsed record with the source path it came from
// (the emitter's journal key).
type a3Record struct {
	source string
	rec    a3Result
}

// collectA3Records enumerates and parses every result record: listing
// first, then the test-results.json index on static hosts. Retry ids
// named by a latest record but not enumerable as files are fetched
// directly (they ship as files on listing hosts); a 404 falls back to
// the retries block itself — it carries the full record. Journal-
// skipped records keep their ids in the seen set (a resumed run must
// not re-add them as orphans) but are not re-fetched.
func collectA3Records(ctx context.Context, loc *Location, opts Options, rep *ImportReport, em *Emitter) ([]a3Record, error) {
	paths := map[string]bool{} // data/test-results/<id>.json → seen
	if entries, err := loc.List(ctx, a3ResultsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir && strings.HasSuffix(e.Path, ".json") {
				paths[e.Path] = true
			}
		}
	} else if ids, ok := a3IndexIDs(ctx, loc); ok {
		for _, id := range ids {
			paths[childPath(a3ResultsDir, id+".json")] = true
		}
	}

	var records []a3Record
	seen := map[string]bool{}
	read := func(p string) (a3Result, bool, error) {
		data, err := loc.ReadFile(ctx, p, opts.MaxFileBytes)
		if err != nil {
			return a3Result{}, false, err
		}
		var rec a3Result
		if jerr := json.Unmarshal(data, &rec); jerr != nil {
			return a3Result{}, false, fmt.Errorf("importfmt: parse %s: %w", p, jerr)
		}
		if rec.ID == "" || !validUID(rec.ID) {
			// Untrusted id must never reach a batch file name.
			rep.addWarning("record %s carries an unsafe id %q — skipped", p, rec.ID)
			return a3Result{}, true, nil
		}
		return rec, false, nil
	}

	sorted := make([]string, 0, len(paths))
	for p := range paths {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	// The enumerated records fetch through the ordered pool: parallel
	// fetches, walk-order (sorted-path) emission, parse on the sink's
	// single goroutine. The retry-chained pass below stays serial — its
	// reads depend on records this pass produces.
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, _ int, res fetchResult) error {
		p := fi.Path
		if res.err != nil {
			if isMissing(res.err) {
				rep.addWarning("result file %s named by the report index is missing", p)
				return nil
			}
			return res.err
		}
		var rec a3Result
		if jerr := json.Unmarshal(res.data, &rec); jerr != nil {
			return fmt.Errorf("importfmt: parse %s: %w", p, jerr)
		}
		if rec.ID == "" || !validUID(rec.ID) {
			rep.addWarning("record %s carries an unsafe id %q — skipped", p, rec.ID)
			return nil
		}
		records = append(records, a3Record{source: p, rec: rec})
		seen[rec.ID] = true
		return nil
	})
	for _, p := range sorted {
		// The record's id is derivable from the file name — a resumed
		// run registers the id without re-fetching the bytes.
		if em.Skip(p) {
			seen[strings.TrimSuffix(path.Base(p), ".json")] = true
			continue
		}
		if err := pool.visit(FileInfo{Path: p}, 0, 0, loc.fetchFull(p)); err != nil {
			pool.abort()
			return nil, err
		}
	}
	if perr := pool.finish(); perr != nil {
		return nil, perr
	}

	// Retry-chained attempts without their own reachable file (static
	// hosts): fetch by id, else convert the retries entry verbatim.
	// CLONED RETRIES are skipped: some report generators copy the parent
	// attempt into retries[] verbatim under fresh ids — same historyId AND
	// same start/stop as the record carrying the block (a REAL retry
	// re-ran the test: its start differs). The start must be non-zero for
	// the clone read: two records with absent timing (0/0) share nothing
	// — dropping a possible real retry is worse than counting a dup.
	// Emitting the clones multiplied one test into ~6 results at the
	// owner's shape (758 tests → ~4,700 results, ~6.2×) — the attempt
	// those entries describe IS the parent record itself, already
	// emitted above.
	for i := 0; i < len(records); i++ {
		parent := records[i].rec
		for _, rt := range records[i].rec.Retries {
			if rt.ID == "" || seen[rt.ID] || !validUID(rt.ID) {
				continue
			}
			if rt.Start == parent.Start && rt.Stop == parent.Stop && rt.Start != 0 &&
				rt.HistoryID == parent.HistoryID {
				continue // cloned parent attempt — not a distinct result
			}
			seen[rt.ID] = true
			p := childPath(a3ResultsDir, rt.ID+".json")
			if em.Skip(p) {
				continue // resumed: the retry's batch already landed
			}
			if rec, skip, err := read(p); err == nil && !skip {
				records = append(records, a3Record{source: p, rec: rec})
				continue
			} else if err != nil && !isMissing(err) {
				return nil, err
			}
			// The retries block IS a full record; journal-keyed to the
			// parent file + retry id (it has no file of its own here).
			records = append(records, a3Record{source: records[i].source + "#" + rt.ID, rec: rt})
		}
	}
	return records, nil
}

// emitA3Result converts one record to the allure2 result-file shape
// and emits it. attLinks collects every attachment link id referenced
// anywhere in the record (body, steps, fixtures) — those bytes are
// fetched from data/attachments afterwards. A link id only ever
// referenced with missed:true stays flagged (warning, no fetch); any
// live reference clears the flag.
func emitA3Result(em *Emitter, key string, rec a3Result, attLinks map[string]bool) error {
	rep := em.Report()
	rf := resultFile{
		UUID:        rec.ID,
		HistoryID:   rec.HistoryID,
		TestCaseID:  rec.TestCase.ID,
		Name:        rec.Name,
		FullName:    rec.FullName,
		Status:      string(model.NormalizeStatus(rec.Status)),
		Start:       rec.Start,
		Stop:        rec.Stop,
		Description: rec.Description,
		DescHTML:    rec.DescHTML,
		Parameters:  a3Params(rec.Parameters),
		Labels:      rec.Labels,
		Links:       rec.Links,
		AIVerdict:   boundAIVerdictPass(rec.AIVerdict),
	}
	if rec.Error != nil {
		rf.StatusDetails = resultFileStatusDetails{Message: rec.Error.Message, Trace: rec.Error.Trace}
	}

	// Body steps: step entries convert recursively (flat message/trace +
	// start/stop); attachment entries become the OWNING step's refs.
	if len(rec.Steps) > 0 {
		steps := convertA3Steps(rec.Steps)
		if len(steps) > 0 {
			raw, err := json.Marshal(steps)
			if err != nil {
				return fmt.Errorf("importfmt: encode steps %s: %w", rec.ID, err)
			}
			rf.Steps = raw
		}
	}

	// Result-level refs: the record's aggregated attachments[] (body
	// links) plus setup/teardown links folded at result level (the model
	// layer has no before/after-stage concept — allure2-report policy).
	refs := make([]model.AttachmentInput, 0, len(rec.Attachments))
	seen := map[string]bool{}
	addLink := func(l *a3AttLink) {
		if l == nil || l.ID == "" {
			return
		}
		// The bytes live at data/attachments/<id+ext>: the CLI stores the
		// content hash plus the ORIGINAL extension (link.ext, ".png" etc).
		// The key is untrusted report JSON: charset-gate it before it can
		// reach a fetch path or a batch attachment source, matching the
		// allure2 policy (collectRefs validates + skips) — one hostile
		// link must never fail the whole import.
		key, ok := a3AttKey(l)
		if !ok {
			rep.addWarning("attachment link %q in %s has an unsafe id — skipped", l.ID+l.Ext, rec.ID)
			return
		}
		if !l.Missed {
			attLinks[key] = false // live reference: bytes are fetched
		} else if _, ok := attLinks[key]; !ok {
			attLinks[key] = true // missed-only until a live reference clears it
		}
		if seen[key] {
			return
		}
		seen[key] = true
		refs = append(refs, model.AttachmentInput{Name: l.Name, Source: key, Type: l.ContentType})
	}
	for _, a := range rec.Attachments {
		addLink(a.Link)
	}
	// Step-nested links (body + fixtures): the record-level aggregate
	// covers the FOUND ones, but missed links live only inside steps —
	// walk the trees so they warn instead of vanishing.
	collectA3StepLinks(rec.Steps, addLink)
	for _, fx := range append(append([]a3Fixture{}, rec.Setup...), rec.Teardown...) {
		collectA3StepLinks(fx.Steps, addLink)
	}
	if len(refs) > 0 {
		rf.Attachments = refs
	}

	name := rec.ID + "-result.json"
	data, err := json.Marshal(rf)
	if err != nil {
		return fmt.Errorf("importfmt: encode %s: %w", name, err)
	}
	if aerr := em.Add(key, ingest.FileInput{Name: name, Content: data}); aerr != nil {
		return aerr
	}
	return nil
}

// a3AttKey composes one attachment link's fetch key (data/attachments/
// <id+ext>) and charset-validates it — the same single-component gate
// validUID applies everywhere else an untrusted id can reach a path
// (record ids, index ids, manifest entries). An invalid key is the
// caller's signal to warn + skip (allure2 policy).
func a3AttKey(l *a3AttLink) (string, bool) {
	if l == nil || l.ID == "" {
		return "", false
	}
	key := l.ID + l.Ext
	if !validUID(key) {
		return "", false
	}
	return key, true
}

// collectA3StepLinks walks a step tree for attachment links (fixture
// bytes and step-nested missed links fold to result-level bookkeeping).
func collectA3StepLinks(entries []a3StepEntry, add func(*a3AttLink)) {
	for _, e := range entries {
		if e.Link != nil {
			add(e.Link)
		}
		collectA3StepLinks(e.Steps, add)
	}
}

// convertA3Steps maps the mixed steps[] array to the result-file step
// shape (recursively); attachment entries become step-level refs.
func convertA3Steps(entries []a3StepEntry) []resultStep {
	var out []resultStep
	for _, e := range entries {
		if e.Type == "attachment" || e.Link != nil {
			continue // attachment entries: handled with the owning step's refs
		}
		rs := resultStep{
			Name:          e.Name,
			Status:        string(model.NormalizeStatus(e.Status)),
			StatusDetails: resultFileStatusDetails{Message: e.Message, Trace: e.Trace},
			Start:         e.Start,
			Stop:          e.Stop,
			Parameters:    a3Params(e.Parameters),
		}
		for _, sub := range e.Steps {
			if sub.Type == "attachment" || sub.Link != nil {
				if key, ok := a3AttKey(sub.Link); ok {
					rs.Attachments = append(rs.Attachments, model.AttachmentInput{
						Name: sub.Link.Name, Source: key, Type: sub.Link.ContentType})
				}
				continue
			}
			rs.Steps = append(rs.Steps, convertA3Steps([]a3StepEntry{sub})...)
		}
		out = append(out, rs)
	}
	return out
}

// a3Params converts the report parameter shape to the result-file one.
func a3Params(ps []a3Param) []model.Param {
	if len(ps) == 0 {
		return nil
	}
	out := make([]model.Param, 0, len(ps))
	for _, p := range ps {
		if p.Name == "" {
			continue
		}
		out = append(out, model.Param{Name: p.Name, Value: p.Value, Excluded: p.Excluded})
	}
	return out
}

// importA3Attachments fetches every referenced attachment exactly
// once. Links only ever referenced with missed:true (absent upstream
// when the report was generated) warn and skip — never fatal, never
// fetched; a live link whose bytes are missing warns too.
// Journal-skipped attachments are never re-fetched.
func importA3Attachments(ctx context.Context, loc *Location, em *Emitter, opts Options, links map[string]bool) error {
	rep := em.Report()
	names := make([]string, 0, len(links))
	for n := range links {
		names = append(names, n)
	}
	sort.Strings(names)
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, _ int, res fetchResult) error {
		name := fi.Path
		p := childPath(a3AttachDir, name)
		if res.err != nil {
			if isMissing(res.err) {
				rep.addWarning("attachment %s referenced by the report is missing at %s", name, p)
				return nil
			}
			return fmt.Errorf("importfmt: attachment %s: %w", name, res.err)
		}
		if res.over {
			rep.addSkip(name, res.size, opts.MaxAttachmentBytes)
			return nil // skip + record, never fatal
		}
		// SOFT total-cap lane: an attachment that cannot fit the
		// remaining budget skips and records — never fatal (the results
		// for this report already landed through plain Add).
		admitted, aerr := em.AddAttachment(p, ingest.FileInput{Name: name, Content: res.data})
		if aerr != nil {
			return aerr
		}
		if !admitted {
			return nil
		}
		rep.Attachments++
		return nil
	})
	for _, name := range names {
		if links[name] {
			rep.addWarning("attachment %s is marked missed in the report (bytes were absent upstream)", name)
			continue
		}
		p := childPath(a3AttachDir, name)
		if em.Skip(p) {
			continue // resumed: the attachment's batch already landed
		}
		if err := pool.visit(FileInfo{Path: name}, 0, 0, loc.fetchGated(p)); err != nil {
			pool.abort()
			return err
		}
	}
	return pool.finish()
}

// a3ShellOptions is the window.allureReportOptions block of index.html.
type a3ShellOptions struct {
	ReportName string          `json:"reportName"`
	Executor   json.RawMessage `json:"executor"`
	RunSummary struct {
		Start int64 `json:"start"`
		Stop  int64 `json:"stop"`
	} `json:"runSummary"`
}

// importA3Shell recovers run-level facts from the report shell:
// executor (verbatim → executor.json, the external-ref source) and the
// run summary (reportName + timing). A missing index.html was never
// written (or was trimmed away) — absent, not an error; an UNAVAILABLE
// one warns (never reads as absent). The executor emission carries a
// stable journal key so a resumed run does not re-ship it.
func importA3Shell(ctx context.Context, loc *Location, out *Output, em *Emitter, opts Options) error {
	rep := em.Report()
	if em.Skip("index.html#executor") {
		return nil
	}
	data, err := loc.ReadFile(ctx, "index.html", opts.MaxFileBytes)
	if err != nil {
		if !isMissing(err) {
			rep.addWarning("index.html unavailable: %v", err)
		}
		return nil
	}
	opts2, ok := parseA3ShellOptions(data)
	if !ok {
		rep.addWarning("index.html carries no parsable allureReportOptions block")
		return nil
	}
	// Executor: non-empty object → executor.json, byte-verbatim (a `null`
	// or `{}` block carries nothing).
	exec := strings.TrimSpace(string(opts2.Executor))
	if len(exec) > 2 && exec != "null" {
		if aerr := em.Add("index.html#executor", ingest.FileInput{Name: "executor.json", Content: opts2.Executor}); aerr != nil {
			return aerr
		}
	}
	if name := opts2.ReportName; name != "" || opts2.RunSummary.Start > 0 || opts2.RunSummary.Stop > 0 {
		out.Run = &RunSummary{ReportName: name, StartMs: opts2.RunSummary.Start, StopMs: opts2.RunSummary.Stop}
	}
	return nil
}

// parseA3ShellOptions extracts the allureReportOptions JSON from the
// shell HTML: the CLI template writes
// `window.allureReportOptions = {…};` — locate the marker, decode one
// JSON value from the following `{` (template whitespace irrelevant).
func parseA3ShellOptions(html []byte) (a3ShellOptions, bool) {
	idx := bytes.Index(html, []byte("allureReportOptions"))
	if idx < 0 {
		return a3ShellOptions{}, false
	}
	rest := html[idx:]
	brace := bytes.IndexByte(rest, '{')
	if brace < 0 {
		return a3ShellOptions{}, false
	}
	var opts a3ShellOptions
	if err := json.NewDecoder(bytes.NewReader(rest[brace:])).Decode(&opts); err != nil {
		return a3ShellOptions{}, false
	}
	return opts, true
}

// ParseA3ShellExecutor extracts the executor member of the shell's
// allureReportOptions block for the remote-import identity probe
// (internal/server): it MUST parse exactly like the stream's own
// importA3Shell — a real shell carries template HTML after the options
// object (`= {…};\n</script>…`), so whole-tail json.Unmarshal fails and
// only the decoder-style one-value parse is correct. A drifted copy of
// this parse in the probe is exactly the bug this export exists to
// prevent; `ok` false means no parsable options block (executor
// genuinely absent is a later caller decision — nil/empty executor).
func ParseA3ShellExecutor(html []byte) (json.RawMessage, bool) {
	opts, ok := parseA3ShellOptions(html)
	if !ok {
		return nil, false
	}
	return opts.Executor, true
}

// importA3Environment converts widgets/allure_environment.json (the
// [{name, values[]}] widget — what the CLI wrote from the source results
// dir's environment.properties) back into environment.properties.
func importA3Environment(ctx context.Context, loc *Location, em *Emitter, opts Options) error {
	rep := em.Report()
	if em.Skip("widgets/allure_environment.json") {
		return nil
	}
	data, err := loc.ReadFile(ctx, "widgets/allure_environment.json", opts.MaxFileBytes)
	if err != nil {
		if !isMissing(err) {
			rep.addWarning("widget allure_environment.json unavailable: %v", err)
		}
		return nil
	}
	if content, ok := environmentPropertiesFromWidget(data); ok {
		if aerr := em.Add("widgets/allure_environment.json", ingest.FileInput{Name: "environment.properties", Content: content}); aerr != nil {
			return aerr
		}
	}
	return nil
}

// a3IndexIDs enumerates result ids from the report's own test-results.json
// index (the shape set parseA3IndexBody accepts — byId map, results/testResults
// wrappers, bare array) — the static-host fallback. Ids are
// charset-validated before they can reach a path; the read is bounded
// (4 MiB — larger trees classify via listings or forced format).
func a3IndexIDs(ctx context.Context, loc *Location) ([]string, bool) {
	body, err := loc.ReadFile(ctx, "test-results.json", 4<<20)
	if err != nil {
		return nil, false
	}
	return parseA3IndexBody(body)
}

// parseA3IndexBody extracts charset-valid result ids from a
// test-results.json body (also the allure3 static-host classification
// marker in openLocation). Tolerant to the index shapes different
// allure3 CLI versions emit — the 3.16.0 byId map ({byId:{id:…}}) our
// fixtures pin, the {results:[{id}…]} wrapper, a bare array of {id}
// objects, and {testResults:…} variants carrying any of those payloads
// (an entry array or a byId map, directly or wrapped once). Ids are
// charset-validated before they can reach a path, whatever shape
// delivered them; a body whose shapes yield NO valid id is not an
// index (ok=false) — never a partial guess.
func parseA3IndexBody(body []byte) ([]string, bool) {
	var ids []string
	seen := map[string]bool{}
	add := func(id string) {
		if id != "" && !seen[id] && validUID(id) {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	// addIndexMapKeys treats one JSON value as a byId map: the ids are
	// the member names (values ignored). Only fires on an object.
	addIndexMapKeys := func(raw json.RawMessage) {
		var m map[string]json.RawMessage
		if json.Unmarshal(raw, &m) != nil || m == nil {
			return
		}
		for id := range m {
			add(id)
		}
	}
	// addIndexEntries treats one JSON value as an array of {id}
	// records. Only fires on an array of objects (scalars fail the
	// element unmarshal and yield nothing).
	addIndexEntries := func(raw json.RawMessage) {
		var arr []struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(raw, &arr) != nil {
			return
		}
		for _, e := range arr {
			add(e.ID)
		}
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(body, &obj) == nil && obj != nil {
		if raw, ok := obj["byId"]; ok {
			addIndexMapKeys(raw)
		}
		if raw, ok := obj["results"]; ok {
			addIndexEntries(raw)
		}
		if raw, ok := obj["testResults"]; ok {
			// The wrapper carries any of the payload shapes: an entry
			// array, a byId map (member names are ids), or an object
			// wrapping byId once (a byId member marks the wrapper shape —
			// "byId" is never treated as an id itself).
			addIndexEntries(raw)
			var inner map[string]json.RawMessage
			if json.Unmarshal(raw, &inner) == nil && inner != nil {
				if wrapped, ok := inner["byId"]; ok {
					addIndexMapKeys(wrapped)
				} else {
					addIndexMapKeys(raw)
				}
			}
		}
	} else {
		addIndexEntries(body) // bare array of {id} objects
	}
	sort.Strings(ids)
	return ids, len(ids) > 0
}
