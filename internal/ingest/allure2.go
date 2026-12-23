package ingest

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/burgdev/testorama/internal/model"
)

// Allure2Normalizer is recorded per result (spec 02: format@version).
const Allure2Normalizer = "allure2@1"

// allure2 file roles within a results directory.
const (
	allureSuffixResult    = "-result.json"
	allureSuffixContainer = "-container.json"
	allureExecutorFile    = "executor.json"
	allureEnvPropsFile    = "environment.properties"
	allureCategories      = "categories.json"
	allureAttachInfix     = "-attachment."
)

// IsAllure2Result reports whether name looks like an allure2 result file.
func IsAllure2Result(name string) bool {
	return strings.HasSuffix(name, allureSuffixResult)
}

// IsAllure2Context reports whether name is an allure2 context file
// (executor.json / environment.properties / categories.json) — stored raw,
// not parsed as results.
func IsAllure2Context(name string) bool {
	switch name {
	case allureExecutorFile, allureEnvPropsFile, allureCategories:
		return true
	}
	return false
}

// IsAllure2Attachment reports whether name looks like an attachment file.
func IsAllure2Attachment(name string) bool {
	return strings.Contains(name, allureAttachInfix)
}

// IsAllure2Container reports whether name looks like an allure2 container
// file: the fourth role beside the standing three (openspec
// add-allure2-container-ingest, design §2). A container carries a test's
// set-up and tear-down fixtures (`befores`/`afters`) and the `children`
// it belongs to; it is parsed, stored raw with its registry row as a
// result file's bytes are, and writes no result, case, label, counter or
// verdict.
func IsAllure2Container(name string) bool {
	return strings.HasSuffix(name, allureSuffixContainer)
}

// allureResult is the on-disk allure2 result JSON shape (subset we consume;
// unknown fields tolerated).
type allureResult struct {
	UUID        string                  `json:"uuid"`
	HistoryID   string                  `json:"historyId"`
	TestCaseID  string                  `json:"testCaseId"`
	Name        string                  `json:"name"`
	FullName    string                  `json:"fullName"`
	Status      string                  `json:"status"`
	StatusMs    string                  `json:"statusMessage"`
	Stage       string                  `json:"stage"`
	StatusDet   statusDetails           `json:"statusDetails"`
	Start       int64                   `json:"start"`
	Stop        int64                   `json:"stop"`
	Description string                  `json:"description"`     // markdown (openspec add-case-descriptions-versions)
	DescHTML    string                  `json:"descriptionHtml"` // sanitized + converted at parse (model.EffectiveResultDescription)
	Parameters  []model.Param           `json:"parameters"`
	Labels      []allureLabel           `json:"labels"`
	Links       []model.Link            `json:"links"`
	Steps       json.RawMessage         `json:"steps"`
	Attachments []model.AttachmentInput `json:"attachments"`
	AIVerdict   json.RawMessage         `json:"aiVerdict"` // BOTH wire forms: the object the format doc documents + the string-encoded canonical form
}

type statusDetails struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type allureLabel struct {
	Name  string  `json:"name"`
	Value *string `json:"value"` // PoC hardening: value-less labels are common — skipped, not fatal
}

// allureExecutor is executor.json (CI context; drives external_ref default).
type allureExecutor struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	BuildName  string `json:"buildName"`
	BuildOrder int64  `json:"buildOrder"`
	ReportName string `json:"reportName"`
	ReportURL  string `json:"reportUrl"`
	BuildURL   string `json:"buildUrl"`
}

// ParseAllure2Result normalizes one allure2 result file. Malformed JSON is an
// error (caller quarantines); malformed labels are skipped (PoC hardening);
// unknown status strings map to unknown; invalid UTF-8 in strings is replaced
// by encoding/json with U+FFFD after raw storage (spec 02).
func ParseAllure2Result(filename string, data []byte) (model.Result, error) {
	var ar allureResult
	if err := json.Unmarshal(data, &ar); err != nil {
		return model.Result{}, fmt.Errorf("allure2: parse %s: %w", filename, err)
	}
	// Attachments: the result-level refs first, then every step-scoped
	// ref walked out of the steps tree (allure-pytest attaches inside
	// `with allure.step(...)` blocks — those refs ride the STEP's own
	// attachments array and used to be silently dropped at parse).
	// Deterministic order (top-level first, steps in document order),
	// dedup by name+source.
	atts := ar.Attachments
	seen := make(map[string]bool, len(atts))
	for _, a := range atts {
		seen[a.Name+"\x00"+a.Source] = true
	}
	atts = collectStepAttachments(ar.Steps, 0, seen, atts)
	// The description source (openspec add-case-descriptions-versions):
	// both wire fields parse; the html form is sanitized + converted to
	// markdown SERVER-SIDE (the stored extraction never trusts raw
	// html), the html wins when present — the report convention.
	desc, descHTML := model.BoundResultDescription(ar.Description, ar.DescHTML)
	r := model.Result{
		UUID:        ar.UUID,
		HistoryID:   ar.HistoryID,
		TestCaseID:  ar.TestCaseID,
		Name:        ar.Name,
		FullName:    ar.FullName,
		Status:      model.NormalizeStatus(ar.Status),
		Stage:       ar.Stage,
		Message:     firstNonEmpty(ar.StatusDet.Message, ar.StatusMs),
		Trace:       ar.StatusDet.Trace,
		StartMs:     ar.Start,
		StopMs:      ar.Stop,
		Parameters:  ar.Parameters,
		Links:       ar.Links,
		Steps:       ar.Steps,
		Attachments: atts,
		Source:      filename,
		Normalizer:  Allure2Normalizer,
		Description: model.EffectiveResultDescription(desc, descHTML),
	}
	// THE SOURCE UUID (openspec add-allure2-container-ingest, design §4):
	// the file's own `uuid` field as written — the key a container's
	// `children` name. It is persisted on the result row and is NEVER the
	// fallback id below (file:<name> names a file, not an attempt).
	r.SourceUUID = ar.UUID
	if r.UUID == "" {
		r.UUID = stableFileID(filename)
	}
	// AI-verdict contract (add-analytics-foundations): an optional
	// {verdict,nextAction} payload supplied by runner-side AI or a
	// plugin (examples/plugins/ai-verdict is the format doc). The wire
	// field is RAW JSON: the format doc's OBJECT form and the
	// string-encoded canonical form BOTH parse (a string-typed field
	// quarantined whole result files over the object form — 'json:
	// cannot unmarshal object into Go struct field'). Normalization
	// (model.ParseAIVerdictWire: 4KiB bound + shape) stores the
	// canonical form; a violation stores nothing — an optional column
	// never quarantines a result file over a bad verdict.
	if v := model.ParseAIVerdictWire(ar.AIVerdict); v != "" {
		r.AIVerdict = json.RawMessage(v)
	}
	labels := make([]model.Label, 0, len(ar.Labels))
	for _, l := range ar.Labels {
		if l.Name == "" || l.Value == nil || *l.Value == "" {
			continue // malformed label: skipped, never fatal (PoC lesson)
		}
		labels = append(labels, model.Label{Name: l.Name, Value: *l.Value})
	}
	r.Labels = labels
	return r, nil
}

// ParseExecutor extracts the CI context. external_ref default is PoC-proven:
// CI job + build order ("job#order"); empty when buildOrder is absent so the
// caller can fall back to an explicit header (spec 02 testRun resolution).
//
// Doubling guard (the '#667#667' incident): some CI setups write the build
// NUMBER — with its # — into buildName itself ('#667', 'main #667'), so
// composing job#order would re-append the same order ('#667#667'). When the
// job name already ENDS with '#'+buildOrder, or IS the bare buildOrder, the
// name carries the order: external_ref is the name unchanged.
func ParseExecutor(data []byte) (ex allureExecutor, externalRef string, props []model.Property) {
	if err := json.Unmarshal(data, &ex); err != nil {
		return allureExecutor{}, "", nil
	}
	job := firstNonEmpty(ex.BuildName, ex.Name)
	if job != "" && ex.BuildOrder > 0 {
		order := strconv.FormatInt(ex.BuildOrder, 10)
		if job == order || strings.HasSuffix(job, "#"+order) {
			externalRef = job // already carries the order — never re-append
		} else {
			externalRef = fmt.Sprintf("%s#%d", job, ex.BuildOrder)
		}
	}
	add := func(k, v string) {
		if v != "" {
			props = append(props, model.Property{Key: k, Value: v, Source: "executor"})
		}
	}
	add("executor.name", ex.Name)
	add("executor.type", ex.Type)
	add("build.name", ex.BuildName)
	if ex.BuildOrder > 0 {
		props = append(props, model.Property{Key: "build.order", Value: fmt.Sprintf("%d", ex.BuildOrder), Source: "executor"})
	}
	add("report.url", ex.ReportURL)
	add("build.url", ex.BuildURL)
	model.SortProperties(props)
	return ex, externalRef, props
}

// ParseEnvironmentProperties parses environment.properties (k=v lines).
// Malformed lines (no '=') are skipped, not fatal; UTF-8 tolerated.
func ParseEnvironmentProperties(data []byte) []model.Property {
	var props []model.Property
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(k) == "" {
			continue
		}
		props = append(props, model.Property{Key: strings.TrimSpace(k), Value: v, Source: "file"})
	}
	model.SortProperties(props)
	return props
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// allure2MaxStepDepth bounds the recursive steps walk. Cycles cannot
// exist in decoded JSON, but the bound keeps hostile depth linear and
// the stack small — a rail, not a spec.
const allure2MaxStepDepth = 32

// allureStep is one node of the steps tree — only the fields the
// attachment walk consumes (unknown fields tolerated).
type allureStep struct {
	Attachments []model.AttachmentInput `json:"attachments"`
	Steps       json.RawMessage         `json:"steps"`
}

// allureStagedSteps is the folded steps carrier (docs/guides/testruns/):
// {"testStage": […], "beforeStages": […], "afterStages": […]} — entries
// are StageResult-shaped (own attachments + nested steps), so the same
// walk covers them.
type allureStagedSteps struct {
	BeforeStages json.RawMessage `json:"beforeStages"`
	TestStage    json.RawMessage `json:"testStage"`
	AfterStages  json.RawMessage `json:"afterStages"`
}

// collectStepAttachments walks the raw steps JSON collecting every
// step-scoped attachment ref in document order, appending refs new to
// `seen` (name+source — the parse-time form of the name+hash identity
// the attachments table enforces: same source file ⇒ same content
// hash). Both stored shapes walk: the classic allure2 step ARRAY and the
// folded staged carrier (stages in execution order: before → test →
// after, document order within each; an ARRAY never unmarshals into the
// staged struct and vice versa, so the two probes are exclusive).
// Refs already declared at the result level stay first (the caller
// seeds `seen` with them). Non-step JSON (null, scalar, malformed) has
// nothing to collect — the raw bytes still pass through to the viewer
// unstripped either way.
func collectStepAttachments(raw json.RawMessage, depth int, seen map[string]bool, out []model.AttachmentInput) []model.AttachmentInput {
	if depth > allure2MaxStepDepth || len(raw) == 0 {
		return out
	}
	var staged allureStagedSteps
	if json.Unmarshal(raw, &staged) == nil &&
		(staged.BeforeStages != nil || staged.TestStage != nil || staged.AfterStages != nil) {
		out = collectStepAttachments(staged.BeforeStages, depth+1, seen, out)
		out = collectStepAttachments(staged.TestStage, depth+1, seen, out)
		out = collectStepAttachments(staged.AfterStages, depth+1, seen, out)
		return out
	}
	var steps []allureStep
	if json.Unmarshal(raw, &steps) != nil {
		return out // not a step list (staged object, scalar, malformed): nothing to collect
	}
	for _, st := range steps {
		for _, a := range st.Attachments {
			key := a.Name + "\x00" + a.Source
			if !seen[key] {
				seen[key] = true
				out = append(out, a)
			}
		}
		out = collectStepAttachments(st.Steps, depth+1, seen, out)
	}
	return out
}

// stableFileID derives a fallback uuid from the filename (deterministic).
func stableFileID(filename string) string {
	return "file:" + filename
}

// Allure2Container is one `*-container.json` as the ingest consumes it
// (allure-pytest's model2.TestResultContainer; allure-java's and
// allure-go's carry the same keys; unknown fields tolerated). CONSUMED:
// the uuid (the container's identity for replacement), the children
// (the pairing keys: the results' SOURCE uuids) and the befores and
// afters (stored verbatim). NOT CONSUMED beyond the raw copy: the
// container's own name, its extra block, description, links, start, stop
// (openspec add-allure2-container-ingest, design §3).
type Allure2Container struct {
	UUID string
	// Children are the results' source uuids. An EMPTY string is no key
	// (a `null` entry decodes as the empty string: it lands no row and
	// pairs with nothing — a uuid-less result's source uuid is '' and an
	// empty child would otherwise pair with every one, design §4).
	Children []string
	// Befores and Afters are the entry arrays AS WRITTEN ([] when absent or
	// null): each entry a TestBeforeResult/TestAfterResult — an
	// ExecutableItem with name, status, statusDetails, steps, attachments,
	// parameters, start, stop — the stage shape the report's stage nodes
	// are converted from.
	Befores json.RawMessage
	Afters  json.RawMessage
}

// ParseAllure2Container reads one allure2 container file. Malformed JSON is
// an error (the caller quarantines the file whole, as a bad result file
// is); so is a `children` entry that is not a string or null, or a
// befores/afters value that is not an entry array. Child strings are
// untrusted: they reach SQL as bound parameters and no path.
func ParseAllure2Container(filename string, data []byte) (Allure2Container, error) {
	var wire struct {
		UUID     string          `json:"uuid"`
		Children []string        `json:"children"`
		Befores  json.RawMessage `json:"befores"`
		Afters   json.RawMessage `json:"afters"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return Allure2Container{}, fmt.Errorf("allure2 container: parse %s: %w", filename, err)
	}
	entries := func(raw json.RawMessage, field string) (json.RawMessage, error) {
		if len(raw) == 0 || string(raw) == "null" {
			return json.RawMessage("[]"), nil
		}
		var list []json.RawMessage
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, fmt.Errorf("allure2 container: parse %s: %s: %w", filename, field, err)
		}
		return raw, nil
	}
	befores, err := entries(wire.Befores, "befores")
	if err != nil {
		return Allure2Container{}, err
	}
	afters, err := entries(wire.Afters, "afters")
	if err != nil {
		return Allure2Container{}, err
	}
	children := wire.Children
	if children == nil {
		children = []string{}
	}
	return Allure2Container{UUID: wire.UUID, Children: children, Befores: befores, Afters: afters}, nil
}

// AttachmentRefs collects every attachment ref a fixture entry's tree
// declares (the fixture's own array, then its nested steps: the standing
// collector, the same bound, the same (name, source) dedupe), befores
// first then afters, in document order. `seen` carries the refs already
// declared (the caller seeds it with the result's own) and grows with
// every ref collected, so a result's own refs stay first and a ref two
// fixtures share is declared once.
func (c *Allure2Container) AttachmentRefs(seen map[string]bool, out []model.AttachmentInput) []model.AttachmentInput {
	if c == nil {
		return out
	}
	out = collectStepAttachments(c.Befores, 0, seen, out)
	out = collectStepAttachments(c.Afters, 0, seen, out)
	return out
}
