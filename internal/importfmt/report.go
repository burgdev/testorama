package importfmt

import (
	"context"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

// Allure2ReportFormat imports a published Allure 2 report (openspec D1).
//
// THE CONTRACT is the ENTITY shape `allure generate` writes (verified
// against upstream TestResult.java / StageResult.java / Step.java /
// RetryItem.java and against genuine 2.34 CLI output; fixtures under
// testdata/report are trimmed genuine CLI output):
//
//	data/test-cases/<uid>.json — one TestResult entity per attempt:
//	  flat statusMessage/statusTrace (NOT a statusDetails object),
//	  testStage{status, statusMessage, statusTrace, steps, attachments,
//	  parameters} plus beforeStages/afterStages (same StageResult shape;
//	  steps recurse with their own flat statusMessage/statusTrace and
//	  per-step attachment refs {uid,name,source,type,size}).
//	  Retries live in extra.retries as RetryItem
//	  {uid, status, statusDetails: "<message string>", time}.
//	  Every earlier attempt ALSO ships as its own entity file
//	  (hidden:true, retry:true); extra.retries on the latest attempt
//	  duplicates them — imports dedupe by uid.
//	data/attachments/<hash>.<ext> — attachment bytes (the source refs
//	  point here, including refs nested inside steps).
//	widgets/executor.json | executors.json → executor.json in the batch
//	  (same ParseExecutor semantics as a results dir; for the array form
//	  the latest buildOrder wins).
//	widgets/environment.json → environment.properties (k=v; multi-values
//	  comma-joined).
//	widgets/summary.json → RunSummary (reportName + run timing) — run
//	  STATISTICS are deliberately not imported: counters are derived at
//	  the model layer, never trusted from the source.
//
// Fidelity: missing fields stay missing. flaky/newFailed report flags,
// parameterValues and history depth beyond the report's aggregates
// have no result-file equivalent and are dropped (documented limits,
// no invention); description/descriptionHtml now CARRY (openspec
// add-case-descriptions-versions — the entity fields pass through to
// the result-file shape and the ingest parse sanitizes/converts them);
// per-attempt flakiness is recomputed by the pipeline from chained
// attempt statuses.
//
// Tolerance: result-file-shaped case input (nested statusDetails{},
// top-level steps/attachments/retries — the pre-2.x handcrafted shape) is
// still parsed where cheap; the entity shape is what real reports emit.
//
// Each imported record is serialized to the allure2 RESULT-file shape
// ("<uid>-result.json") so the batch enters ingest through
// ParseAllure2Result — the same parse, dedupe and testRun-resolution path
// as any other upload (ingest spec).
type Allure2ReportFormat struct{}

// ID implements Format.
func (Allure2ReportFormat) ID() string { return IDAllure2Report }

// reportDirs are the report-tree locations this format reads.
const (
	reportCasesDir  = "data/test-cases"
	reportAttachDir = "data/attachments"
	widgetsDir      = "widgets"
)

// Sniff reports whether the location is a published report: a non-empty
// data/test-cases/ (via listing, or the report's own suites/timeline
// index on static hosts).
func (Allure2ReportFormat) Sniff(ctx context.Context, loc *Location) (bool, error) {
	entries, err := loc.List(ctx, reportCasesDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir && strings.HasSuffix(e.Path, ".json") {
				return true, nil
			}
		}
		return false, nil
	}
	// Static hosts: enumerate via the report's own index files.
	if uids, ok := reportCaseIndex(ctx, loc); ok {
		return len(uids) > 0, nil
	}
	return false, nil
}

// reportCase is the report's TestResult ENTITY — only the fields consumed;
// unknown fields tolerated (description, parameterValues, …). Legacy
// result-file fields (nested statusDetails, top-level steps/attachments/
// retries, stage) are tolerated as input.
type reportCase struct {
	UID           string                   `json:"uid"`
	Name          string                   `json:"name"`
	FullName      string                   `json:"fullName"`
	HistoryID     string                   `json:"historyId"`
	TestCaseID    string                   `json:"testCaseId"`
	Time          reportTime               `json:"time"`
	Status        string                   `json:"status"`
	StatusMessage string                   `json:"statusMessage"`
	StatusTrace   string                   `json:"statusTrace"`
	StatusDet     *reportSD                `json:"statusDetails"`   // legacy result shape
	Description   string                   `json:"description"`     // markdown (entity field; was dropped pre add-case-descriptions-versions)
	DescHTML      string                   `json:"descriptionHtml"` // html (entity field; sanitized + converted at the ingest parse)
	TestStage     *reportStage             `json:"testStage"`
	BeforeStages  []reportStage            `json:"beforeStages"`
	AfterStages   []reportStage            `json:"afterStages"`
	Stage         string                   `json:"stage"`       // legacy result shape
	Steps         json.RawMessage          `json:"steps"`       // legacy result shape
	Attachments   []reportAttachmentLegacy `json:"attachments"` // legacy refs
	Parameters    []model.Param            `json:"parameters"`
	Labels        []model.Label            `json:"labels"`
	Links         []model.Link             `json:"links"`
	AIVerdict     string                   `json:"aiVerdict"` // AI-verdict contract pass-through (missing stays missing)
	Extra         struct {
		Retries []reportRetry `json:"retries"`
	} `json:"extra"`
	Retries []reportRetry `json:"retries"` // legacy top-level shape
}

// reportTime is the entity's time object (epoch ms; fields may be absent).
type reportTime struct {
	Start int64 `json:"start"`
	Stop  int64 `json:"stop"`
}

// reportSD is the legacy nested statusDetails (result-file shape).
type reportSD struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

// reportStage is StageResult: the test stage and the before/after stages.
type reportStage struct {
	Name          string             `json:"name"`
	Time          reportTime         `json:"time"`
	Status        string             `json:"status"`
	StatusMessage string             `json:"statusMessage"`
	StatusTrace   string             `json:"statusTrace"`
	Steps         []reportStep       `json:"steps"`
	Attachments   []reportAttachment `json:"attachments"`
	Parameters    []model.Param      `json:"parameters"`
}

// reportStep is the entity's Step — recursive, flat status fields.
type reportStep struct {
	Name          string             `json:"name"`
	Time          reportTime         `json:"time"`
	Status        string             `json:"status"`
	StatusMessage string             `json:"statusMessage"`
	StatusTrace   string             `json:"statusTrace"`
	Steps         []reportStep       `json:"steps"`
	Attachments   []reportAttachment `json:"attachments"`
	Parameters    []model.Param      `json:"parameters"`
}

// reportAttachment is the entity's Attachment (uid/size are report-only).
type reportAttachment struct {
	UID    string `json:"uid"`
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
	Size   int64  `json:"size"`
}

// reportAttachmentLegacy is the result-file attachment ref shape.
type reportAttachmentLegacy struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

// reportRetry is RetryItem: uid, status, statusDetails (the MESSAGE as a
// plain string upstream) and time.
type reportRetry struct {
	UID           string     `json:"uid"`
	Status        string     `json:"status"`
	StatusDetails string     `json:"statusDetails"`
	Time          reportTime `json:"time"`
}

// resultFile is the allure2 result-file JSON shape (the input side of
// ingest.ParseAllure2Result) — imported report records serialize to this.
// aiVerdict is the AI-verdict ingest contract (add-analytics-foundations):
// pass-through only — fidelity rule, missing fields stay missing.
type resultFile struct {
	UUID          string                  `json:"uuid,omitempty"`
	HistoryID     string                  `json:"historyId,omitempty"`
	TestCaseID    string                  `json:"testCaseId,omitempty"`
	Name          string                  `json:"name,omitempty"`
	FullName      string                  `json:"fullName,omitempty"`
	Status        string                  `json:"status,omitempty"`
	StatusDetails resultFileStatusDetails `json:"statusDetails"`
	Stage         string                  `json:"stage,omitempty"`
	Start         int64                   `json:"start,omitempty"`
	Stop          int64                   `json:"stop,omitempty"`
	Description   string                  `json:"description,omitempty"`     // markdown source (add-case-descriptions-versions)
	DescHTML      string                  `json:"descriptionHtml,omitempty"` // html source — sanitized + converted at the ingest parse
	Parameters    []model.Param           `json:"parameters,omitempty"`
	Labels        []model.Label           `json:"labels,omitempty"`
	Links         []model.Link            `json:"links,omitempty"`
	Steps         json.RawMessage         `json:"steps,omitempty"`
	Attachments   []model.AttachmentInput `json:"attachments,omitempty"`
	AIVerdict     string                  `json:"aiVerdict,omitempty"`
}

type resultFileStatusDetails struct {
	Message string `json:"message,omitempty"`
	Trace   string `json:"trace,omitempty"`
}

// resultStep is the result-file Step shape (nested statusDetails, flat
// start/stop) — entity steps convert to this recursively.
type resultStep struct {
	Name          string                  `json:"name"`
	Status        string                  `json:"status,omitempty"`
	StatusDetails resultFileStatusDetails `json:"statusDetails,omitempty"`
	Start         int64                   `json:"start,omitempty"`
	Stop          int64                   `json:"stop,omitempty"`
	Steps         []resultStep            `json:"steps,omitempty"`
	Attachments   []model.AttachmentInput `json:"attachments,omitempty"`
	Parameters    []model.Param           `json:"parameters,omitempty"`
}

// Import transforms the report into one whole-batch output — the
// same walk as StreamImport over a collector sink (stream.go).
func (Allure2ReportFormat) Import(ctx context.Context, loc *Location, opts Options) (*Output, error) {
	rep := &ImportReport{Format: IDAllure2Report}
	col := NewCollector()
	em := NewEmitter(ctx, opts, CollectorOptions(), col.Sink, rep, nil)
	out, err := a2ReportWalk(ctx, loc, opts, em)
	if err != nil {
		return nil, err
	}
	if cerr := em.Close(); cerr != nil {
		return nil, cerr
	}
	out.Files = col.Files()
	return out, nil
}

// StreamImport implements StreamingFormat: case files, retry orphans,
// attachments and widgets emit through the emitter in bounded
// batches; journal-skipped keys ("<case-file>" and
// "<case-file>#<retry-uid>") are never re-fetched.
func (Allure2ReportFormat) StreamImport(ctx context.Context, loc *Location, opts Options, _ StreamConfig, em *Emitter) (*Output, error) {
	return a2ReportWalk(ctx, loc, opts, em)
}

// a2ReportWalk transforms the report into emitted files: every case
// entity becomes one allure2 result-file shape; retry entries without
// their own file become synthetic results (deferred until the case
// pass has the full uid set — a report ships EVERY attempt as a file,
// extra.retries entries that also have a file must not import twice);
// referenced attachment bytes ride the size gate; widgets contribute
// executor/environment/run facts.
func a2ReportWalk(ctx context.Context, loc *Location, opts Options, em *Emitter) (*Output, error) {
	opts = opts.withDefaults()
	rep := em.Report()
	out := &Output{Report: rep}

	caseFiles, err := enumerateCaseFiles(ctx, loc)
	if err != nil {
		return nil, err
	}
	if len(caseFiles) == 0 {
		return nil, fmt.Errorf("importfmt: %s: no test cases under %s at %s: %w",
			IDAllure2Report, reportCasesDir, loc.URL, ErrNoResults)
	}

	// Pass 1: parse every case file (fetched even on resume — the
	// orphan scan needs the content); index uids. Emissions skip when
	// the journal says the file's batch landed. Fetches ride the
	// ordered pool (walk-order emission, bounded concurrency — the
	// same pass, faster); parse and emission stay on one goroutine.
	type parsed struct {
		rc   reportCase
		file string
	}
	cases := make([]parsed, 0, len(caseFiles))
	uids := map[string]bool{}
	attRefs := map[string]bool{}
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, _ int, res fetchResult) error {
		cf := fi.Path
		if res.err != nil {
			if isMissing(res.err) {
				// Index named a file the host does not have: degrade, do
				// not abort (the listing path cannot hit this — files were
				// listed; only index-driven static imports can).
				rep.addWarning("case file %s named by the report index is missing", cf)
				return nil
			}
			return res.err
		}
		var rc reportCase
		if jerr := json.Unmarshal(res.data, &rc); jerr != nil {
			return fmt.Errorf("importfmt: parse %s: %w", cf, jerr)
		}
		if rc.UID != "" && !validUID(rc.UID) {
			// Untrusted uid (hostile case file) must never reach a path
			// or a batch file name.
			rep.addWarning("case file %s carries an unsafe uid %q — skipped", cf, rc.UID)
			return nil
		}
		cases = append(cases, parsed{rc: rc, file: cf})
		if rc.UID != "" {
			uids[rc.UID] = true
		}
		if !em.Skip(cf) {
			name := resultFileName(cf, rc.UID)
			if err := emitResult(em, cf, name, rc, attRefs); err != nil {
				return err
			}
			rep.Results++
		}
		return nil
	})
	for _, cf := range caseFiles {
		if err := pool.visit(FileInfo{Path: cf}, 0, 0, loc.fetchFull(cf)); err != nil {
			pool.abort()
			return nil, err
		}
	}
	if perr := pool.finish(); perr != nil {
		return nil, perr
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("importfmt: %s: no usable test cases under %s at %s: %w",
			IDAllure2Report, reportCasesDir, loc.URL, ErrNoResults)
	}

	// Pass 2: orphaned retry entries (own-file retries were indexed in
	// pass 1; these keys are "<case-file>#<uid>" so a resumed run can
	// land them independently of the parent's own result).
	for _, c := range cases {
		for _, rt := range retriesOf(c.rc) {
			if rt.UID == "" || uids[rt.UID] {
				continue // has its own file — already imported in full
			}
			if !validUID(rt.UID) {
				continue // hostile retry uid: never reaches a path/name
			}
			uids[rt.UID] = true
			key := c.file + "#" + rt.UID
			if em.Skip(key) {
				continue
			}
			name := resultFileName(rt.UID+"-result.json", rt.UID)
			if err := emitResult(em, key, name, reportCase{
				UID: rt.UID, HistoryID: c.rc.HistoryID, TestCaseID: c.rc.TestCaseID,
				Status: rt.Status, Time: rt.Time,
				StatusMessage: rt.StatusDetails,
			}, attRefs); err != nil {
				return nil, err
			}
			rep.Results++
		}
	}

	// Attachments: fetch data/attachments/<source> for every referenced
	// attachment (including refs nested inside steps) through the gate.
	if err := importReportAttachments(ctx, loc, em, opts, attRefs); err != nil {
		return nil, err
	}

	// Widgets: executor / environment / summary.
	if err := importReportWidgets(ctx, loc, out, em, opts); err != nil {
		return nil, err
	}
	return out, nil
}

// retriesOf returns the case's retry block (extra.retries first — the
// genuine location — then a legacy top-level retries array).
func retriesOf(rc reportCase) []reportRetry {
	if len(rc.Extra.Retries) > 0 {
		return rc.Extra.Retries
	}
	return rc.Retries
}

// enumerateCaseFiles lists data/test-cases/*.json; static hosts fall back
// to the report's own index files (suites.json / timeline.json trees, then
// the legacy data/test-cases.json array).
func enumerateCaseFiles(ctx context.Context, loc *Location) ([]string, error) {
	entries, err := loc.List(ctx, reportCasesDir)
	if err == nil {
		var out []string
		for _, e := range entries {
			if !e.IsDir && strings.HasSuffix(e.Path, ".json") {
				out = append(out, e.Path)
			}
		}
		sort.Strings(out)
		return out, nil
	}
	// Static host: index files enumerate the cases (uid-named files).
	if uids, ok := reportCaseIndex(ctx, loc); ok {
		out := make([]string, 0, len(uids))
		for _, u := range uids {
			out = append(out, childPath(reportCasesDir, u+".json"))
		}
		return out, nil
	}
	return nil, err
}

// reportCaseIndex enumerates case uids on static hosts from the report's
// OWN index files: data/suites.json and data/timeline.json are suite trees
// whose LEAF nodes (children absent/empty AND a status present — suite
// nodes carry no status) are case summaries with uid. The legacy
// data/test-cases.json array ({uid} entries) is the last resort. Uids are
// charset-validated before they can reach a path (review fix 1): a
// hostile "../admin/9" uid is dropped, never fetched.
func reportCaseIndex(ctx context.Context, loc *Location) ([]string, bool) {
	for _, idx := range []string{"data/suites.json", "data/timeline.json", "data/test-cases.json"} {
		body, err := loc.ReadFile(ctx, idx, 0)
		if err != nil {
			continue
		}
		if uids, ok := parseCaseIndex(body); ok && len(uids) > 0 {
			return uids, true
		}
	}
	return nil, false
}

// suiteTreeNode is one node of the suites/timeline trees.
type suiteTreeNode struct {
	UID      string          `json:"uid"`
	Name     string          `json:"name"`
	Status   string          `json:"status"`
	Children []suiteTreeNode `json:"children"`
}

// parseCaseIndex extracts case uids from one index file (tree or legacy
// flat array), validated against the uid charset and deduped.
func parseCaseIndex(body []byte) ([]string, bool) {
	// Genuine shape: a single tree root object.
	var root suiteTreeNode
	if json.Unmarshal(body, &root) == nil && root.UID != "" {
		var out []string
		seen := map[string]bool{}
		var walk func(n suiteTreeNode)
		walk = func(n suiteTreeNode) {
			if len(n.Children) == 0 && n.Status != "" && validUID(n.UID) && !seen[n.UID] {
				seen[n.UID] = true
				out = append(out, n.UID)
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(root)
		return out, true
	}
	// Legacy shape: flat array of {uid, …}.
	var arr []struct {
		UID string `json:"uid"`
	}
	if json.Unmarshal(body, &arr) == nil {
		var out []string
		seen := map[string]bool{}
		for _, e := range arr {
			if e.UID != "" && validUID(e.UID) && !seen[e.UID] {
				seen[e.UID] = true
				out = append(out, e.UID)
			}
		}
		return out, true
	}
	return nil, false
}

// resultFileName derives "<uid>-result.json" (deterministic — identical on
// every import, which is what makes re-imports dedupe).
func resultFileName(reportPath, uid string) string {
	base := path.Base(reportPath)
	if strings.HasSuffix(base, "-result.json") {
		return base
	}
	if uid != "" {
		return uid + "-result.json"
	}
	return strings.TrimSuffix(base, ".json") + "-result.json"
}

// boundAIVerdictPass bounds the aiVerdict pass-through at the contract's
// 4KiB (add-analytics-foundations review: the field rode through
// unbounded). An over-long payload passes as absent — ingest's parse
// rejects it anyway; valid payloads keep byte fidelity.
func boundAIVerdictPass(raw string) string {
	if len(raw) > model.AIVerdictMaxLen {
		return ""
	}
	return raw
}

// emitResult converts one entity to the result-file shape and emits
// it. attRefs collects every attachment source referenced anywhere
// in the record (stage-level, before/after stages, nested steps) —
// those bytes are fetched from data/attachments afterwards.
func emitResult(em *Emitter, key, name string, rc reportCase, attRefs map[string]bool) error {
	rf := resultFile{
		UUID:       rc.UID,
		HistoryID:  rc.HistoryID,
		TestCaseID: rc.TestCaseID,
		Name:       rc.Name,
		FullName:   rc.FullName,
		Status:     string(model.NormalizeStatus(rc.Status)),
		StatusDetails: resultFileStatusDetails{
			Message: firstNonEmptyStr(rc.StatusMessage, sdMessage(rc.StatusDet)),
			Trace:   firstNonEmptyStr(rc.StatusTrace, sdTrace(rc.StatusDet)),
		},
		Stage:       rc.Stage,
		Start:       rc.Time.Start,
		Stop:        rc.Time.Stop,
		Description: rc.Description,
		DescHTML:    rc.DescHTML,
		Parameters:  rc.Parameters,
		Labels:      rc.Labels,
		Links:       rc.Links,
		AIVerdict:   boundAIVerdictPass(rc.AIVerdict),
	}

	// Steps: the entity's testStage tree converts shape (flat status
	// fields + time objects → nested statusDetails + flat start/stop);
	// a legacy top-level raw steps array passes through untouched.
	if rc.TestStage != nil {
		steps := make([]resultStep, 0, len(rc.TestStage.Steps))
		for _, s := range rc.TestStage.Steps {
			steps = append(steps, convertStep(s, attRefs))
		}
		if len(steps) > 0 {
			raw, err := json.Marshal(steps)
			if err != nil {
				return fmt.Errorf("importfmt: encode steps %s: %w", name, err)
			}
			rf.Steps = raw
		}
		collectRefs(rc.TestStage.Attachments, attRefs)
	} else if len(rc.Steps) > 0 {
		rf.Steps = rc.Steps
	}

	// Attachment refs: test-stage + before/after stages (their bytes are
	// fetched and linked at result level — the model layer has no
	// before/after-stage concept) + legacy top-level refs.
	capRefs := len(rc.Attachments)
	if rc.TestStage != nil {
		capRefs += len(rc.TestStage.Attachments)
	}
	refs := make([]model.AttachmentInput, 0, capRefs)
	seen := map[string]bool{}
	addRefs := func(atts []reportAttachment) {
		for _, a := range atts {
			if a.Source == "" || seen[a.Source] {
				continue
			}
			seen[a.Source] = true
			refs = append(refs, model.AttachmentInput{Name: a.Name, Source: a.Source, Type: a.Type})
		}
	}
	if rc.TestStage != nil {
		addRefs(rc.TestStage.Attachments)
	}
	for _, st := range rc.BeforeStages {
		addRefs(st.Attachments)
		collectRefs(st.Attachments, attRefs)
	}
	for _, st := range rc.AfterStages {
		addRefs(st.Attachments)
		collectRefs(st.Attachments, attRefs)
	}
	for _, a := range rc.Attachments { // legacy shape
		if a.Source == "" || seen[a.Source] {
			continue
		}
		seen[a.Source] = true
		refs = append(refs, model.AttachmentInput{Name: a.Name, Source: a.Source, Type: a.Type})
	}
	if len(refs) > 0 {
		rf.Attachments = refs
	}

	data, err := json.Marshal(rf)
	if err != nil {
		return fmt.Errorf("importfmt: encode %s: %w", name, err)
	}
	if aerr := em.Add(key, ingest.FileInput{Name: name, Content: data}); aerr != nil {
		return aerr
	}
	return nil
}

// convertStep maps one entity Step (recursively) to the result-file step
// shape, collecting per-step attachment refs for the byte fetch.
func convertStep(s reportStep, attRefs map[string]bool) resultStep {
	rs := resultStep{
		Name:          s.Name,
		Status:        string(model.NormalizeStatus(s.Status)),
		StatusDetails: resultFileStatusDetails{Message: s.StatusMessage, Trace: s.StatusTrace},
		Start:         s.Time.Start,
		Stop:          s.Time.Stop,
		Parameters:    s.Parameters,
	}
	for _, sub := range s.Steps {
		rs.Steps = append(rs.Steps, convertStep(sub, attRefs))
	}
	for _, a := range s.Attachments {
		rs.Attachments = append(rs.Attachments,
			model.AttachmentInput{Name: a.Name, Source: a.Source, Type: a.Type})
	}
	collectRefs(s.Attachments, attRefs)
	return rs
}

// collectRefs records attachment sources (charset-validated) for fetching.
func collectRefs(atts []reportAttachment, refs map[string]bool) {
	for _, a := range atts {
		if a.Source != "" && validUID(a.Source) {
			refs[a.Source] = true
		}
	}
}

func sdMessage(sd *reportSD) string {
	if sd == nil {
		return ""
	}
	return sd.Message
}

func sdTrace(sd *reportSD) string {
	if sd == nil {
		return ""
	}
	return sd.Trace
}

// importReportAttachments fetches every referenced attachment exactly
// once. Refs come from emitResult's walk (stage-level AND per-step).
// Journal-skipped attachments are never re-fetched.
func importReportAttachments(ctx context.Context, loc *Location, em *Emitter,
	opts Options, refs map[string]bool) error {
	rep := em.Report()
	names := make([]string, 0, len(refs))
	for n := range refs {
		names = append(names, n)
	}
	sort.Strings(names)
	pool := newOrderedPool(ctx, loc, opts, func(fi FileInfo, _ int, res fetchResult) error {
		name := fi.Path
		p := reportAttachDir + "/" + name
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
		p := reportAttachDir + "/" + name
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

// environmentPropertiesFromWidget converts the environments-widget
// shape ([{name, values[]}]) to environment.properties bytes (multi-
// values comma-joined) — the conversion both report formats share
// (allure2 widgets/environment.json, allure3
// widgets/allure_environment.json; same [{name,values[]}] shape).
func environmentPropertiesFromWidget(data []byte) ([]byte, bool) {
	var env []struct {
		Name   string   `json:"name"`
		Values []string `json:"values"`
	}
	if jerr := json.Unmarshal(data, &env); jerr != nil || len(env) == 0 {
		return nil, false
	}
	var b strings.Builder
	for _, e := range env {
		if e.Name == "" {
			continue
		}
		b.WriteString(e.Name)
		b.WriteByte('=')
		b.WriteString(strings.Join(e.Values, ", "))
		b.WriteByte('\n')
	}
	if b.Len() == 0 {
		return nil, false
	}
	return []byte(b.String()), true
}

// importReportWidgets converts the run-level widgets. A widget that is
// MISSING (404 / absent archive entry) was never written upstream — fine.
// A widget that is UNAVAILABLE (transport error, 5xx) must not read as
// absent: it lands in Report.Warnings (review fix 7). Emitted widget
// files carry stable journal keys ("widgets/<name>") so a resumed run
// does not re-ship them.
func importReportWidgets(ctx context.Context, loc *Location, out *Output, em *Emitter, opts Options) error {
	rep := em.Report()
	readWidget := func(name string) ([]byte, error) {
		data, err := loc.ReadFile(ctx, widgetsDir+"/"+name, opts.MaxFileBytes)
		if err != nil && !isMissing(err) {
			rep.addWarning("widget %s unavailable: %v", name, err)
		}
		return data, err // missing → absent, unavailable → warned
	}
	// Executor: single-object executor.json (older reports) or the
	// executors.json array (current) — latest buildOrder wins.
	if !em.Skip(widgetsDir + "/executor.json") {
		if data, err := readWidget("executor.json"); err == nil {
			if aerr := em.Add(widgetsDir+"/executor.json", ingest.FileInput{Name: "executor.json", Content: data}); aerr != nil {
				return aerr
			}
		} else if data, err := readWidget("executors.json"); err == nil {
			var list []json.RawMessage
			if jerr := json.Unmarshal(data, &list); jerr == nil && len(list) > 0 {
				best, order := -1, int64(-1)
				for i, raw := range list {
					var ex struct {
						BuildOrder int64 `json:"buildOrder"`
					}
					if json.Unmarshal(raw, &ex) == nil && ex.BuildOrder > order {
						best, order = i, ex.BuildOrder
					}
				}
				if best < 0 {
					best = 0
				}
				content := list[best]
				if aerr := em.Add(widgetsDir+"/executor.json", ingest.FileInput{Name: "executor.json", Content: content}); aerr != nil {
					return aerr
				}
			}
		}
	}
	// Environment: array of {name, values[]} → environment.properties.
	if !em.Skip(widgetsDir + "/environment.json") {
		if data, err := readWidget("environment.json"); err == nil {
			if content, ok := environmentPropertiesFromWidget(data); ok {
				if aerr := em.Add(widgetsDir+"/environment.json", ingest.FileInput{Name: "environment.properties", Content: content}); aerr != nil {
					return aerr
				}
			}
		}
	}
	// Summary: report name + run timing (statistic deliberately ignored —
	// counters are derived at the model layer, never trusted from source).
	if data, err := readWidget("summary.json"); err == nil {
		var sum struct {
			ReportName string     `json:"reportName"`
			Time       reportTime `json:"time"`
		}
		if jerr := json.Unmarshal(data, &sum); jerr == nil {
			out.Run = &RunSummary{ReportName: sum.ReportName, StartMs: sum.Time.Start, StopMs: sum.Time.Stop}
		}
	}
	return nil
}
