package main

// convert.go — the claim-check convert: walk the source path, parse
// every Cucumber-shaped JSON file, write the NATIVE allure-results
// layout into the host-created scratch dir, and answer the small wire
// summary (counts, warnings, checksums).
//
// The mapping is the allure3 cucumberjson reader's, pinned by its
// reader tests (fixture pairs vendored under testdata/oracle/):
//
//   - one element with type != "background" → one result (backgrounds
//     are IGNORED — the oracle's pinned TODO)
//   - fullName: (uri || featureName || featureId) + "#" + (scenarioName
//     || scenarioId); empty strings count as missing; both scenario
//     parts missing → a deterministic digest (the oracle randomUUIDs —
//     we must not: re-imports dedupe by identity)
//   - labels: feature (featureName) + featureTags + scenarioTags (tag)
//   - steps: keyword+name join with placeholders; status map
//     passed/failed/skipped(+pending)/broken(undefined+ambiguous)/unknown
//   - fixed per-status step messages; error_message rides as the trace
//     (kept even on passed steps — the oracle's "passed step trace" pin)
//   - test status from the worst step by priority failed < broken <
//     unknown < skipped < passed (FIRST wins ties); no steps → unknown
//     + "Step results are missing"
//   - duration: sum of step durations (ns→ms rounded AFTER summing);
//     steps with missing/ill-formed durations contribute nothing; the
//     format has no wall clock, so start/stop are omitted entirely
//   - attachments per step (doc string "Description", data table "Data"
//     text/csv RFC4180, Cucumber-JS arguments, embeddings base64 →
//     "Embedding"/"Embedding N", octet-stream fallback, empty payload
//     still attaches)
//
// SPEC EXTENSION over the oracle (this change's proposal): before/after
// hook steps ride the case (leading/trailing steps, embeddings and all)
// and join the status/duration aggregation exactly like scenario steps.

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// --- tolerant raw-JSON accessors (the oracle's ensure* semantics) ---------------

func asObject(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	if len(raw) == 0 || raw[0] != '{' {
		return nil, false
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, false
	}
	return m, true
}

func asArray(raw json.RawMessage) ([]json.RawMessage, bool) {
	if len(raw) == 0 || raw[0] != '[' {
		return nil, false
	}
	var a []json.RawMessage
	if err := json.Unmarshal(raw, &a); err != nil {
		return nil, false
	}
	return a, true
}

// asString is the oracle's ensureString: a JSON string or nothing.
func asString(raw json.RawMessage) (string, bool) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	return s, true
}

func objGet(m map[string]json.RawMessage, key string) json.RawMessage {
	return m[key]
}

// --- the result/step shapes written to scratch ----------------------------------

type stepResult struct {
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	StatusDet   *statusDetails `json:"statusDetails,omitempty"`
	Attachments []attachment   `json:"attachments,omitempty"`
}

type statusDetails struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type attachment struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

type allureResult struct {
	UUID        string       `json:"uuid"`
	HistoryID   string       `json:"historyId"`
	Name        string       `json:"name"`
	FullName    string       `json:"fullName"`
	Description string       `json:"description,omitempty"`
	Status      string       `json:"status"`
	StatusDet   *statusDet2  `json:"statusDetails,omitempty"`
	Stage       string       `json:"stage"`
	Labels      []label      `json:"labels,omitempty"`
	Steps       []stepResult `json:"steps,omitempty"`
}

type statusDet2 struct {
	Message string `json:"message,omitempty"`
	Trace   string `json:"trace,omitempty"`
}

type label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// convertResult is the small wire summary.
type convertResult struct {
	Results   int               `json:"results"`
	Files     int               `json:"files"`
	Warnings  []string          `json:"warnings,omitempty"`
	Checksums map[string]string `json:"checksums"`
}

// scratchWriter accumulates scratch output + checksums.
type scratchWriter struct {
	dir   string
	sums  map[string]string
	files int
}

func (w *scratchWriter) write(name string, data []byte) error {
	if err := os.WriteFile(filepath.Join(w.dir, name), data, 0o600); err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	w.sums[name] = hex.EncodeToString(sum[:])
	w.files++
	return nil
}

// --- detection -------------------------------------------------------------------

// probeCucumberFile reports whether one file is a Cucumber JSON report:
// a JSON array with at least one feature-shaped element (the oracle's
// read() gate: .json + parsed array + isCucumberFeature).
func probeCucumberFile(path string, capBytes int64) bool {
	f, err := os.Open(path) //nolint:gosec // path is the detect protocol input (host-staged)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	if capBytes <= 0 {
		capBytes = 64 << 10
	}
	prefix, err := readAllBounded(f, capBytes)
	if err != nil {
		return false
	}
	return looksLikeCucumber(prefix)
}

func readAllBounded(f *os.File, capBytes int64) ([]byte, error) {
	buf := make([]byte, 0, 64<<10)
	chunk := make([]byte, 32<<10)
	for int64(len(buf)) < capBytes {
		n, err := f.Read(chunk)
		buf = append(buf, chunk[:n]...)
		if err != nil || n == 0 {
			break
		}
	}
	if int64(len(buf)) > capBytes {
		buf = buf[:capBytes]
	}
	return buf, nil
}

// looksLikeCucumber checks the bounded prefix: a JSON array holding at
// least one element with keyword "feature" (case-insensitive) and an
// elements array (the oracle's isCucumberFeature). A truncated prefix
// of a bigger document may fail to parse — convert re-reads fully, so
// a false negative costs one refused convert, never a wrong claim.
func looksLikeCucumber(prefix []byte) bool {
	items, ok := asArray(prefix)
	if !ok {
		return false
	}
	for _, it := range items {
		if m, ok := asObject(it); ok {
			if isCucumberFeature(m) {
				return true
			}
		}
	}
	return false
}

func isCucumberFeature(m map[string]json.RawMessage) bool {
	kw, ok := asString(objGet(m, "keyword"))
	if !ok || !strings.EqualFold(kw, "feature") {
		return false
	}
	elements, ok := asArray(objGet(m, "elements"))
	return ok && elements != nil
}

// detect implements format.detect over a file or directory path.
func detect(p detectParams) (map[string]any, error) {
	if p.Format != formatID {
		return nil, fmt.Errorf("format.detect: unknown format %q", p.Format)
	}
	if p.MaxReadBytes <= 0 {
		p.MaxReadBytes = 64 << 10
	}
	fi, err := os.Stat(p.Path)
	if err != nil {
		return map[string]any{"detected": false, "confidence": 0, "detail": "path unreadable"}, nil
	}
	if !fi.IsDir() {
		return verdict(strings.HasSuffix(filepath.Base(p.Path), ".json") && probeCucumberFile(p.Path, p.MaxReadBytes)), nil
	}
	found := false
	_ = filepath.WalkDir(p.Path, func(path string, d os.DirEntry, err error) error {
		if err != nil || found || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}
		if probeCucumberFile(path, p.MaxReadBytes) {
			found = true
		}
		return nil
	})
	return verdict(found), nil
}

// --- conversion ------------------------------------------------------------------

// convert walks src (dir or file) and writes allure-results into
// scratchDir. cancelled is polled between files; prog reports progress.
func convert(p convertParams, cancelled func() bool, prog func(done, total int)) (*convertResult, error) {
	out := &convertResult{Checksums: map[string]string{}}
	w := &scratchWriter{dir: p.ScratchDir, sums: out.Checksums}

	var files []string
	fi, err := os.Stat(p.Path)
	if err != nil {
		return nil, fmt.Errorf("cucumberjson: source unreadable: %w", err)
	}
	isDir := fi.IsDir()
	if !isDir {
		files = []string{filepath.Base(p.Path)}
	} else {
		err = filepath.WalkDir(p.Path, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			files = append(files, relTo(p.Path, path))
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("cucumberjson: walk: %w", err)
		}
		sort.Strings(files)
	}

	for i, rel := range files {
		if cancelled() {
			return nil, fmt.Errorf("cucumberjson: cancelled")
		}
		src := p.Path
		if isDir {
			src = filepath.Join(p.Path, rel)
		}
		if !strings.HasSuffix(filepath.Base(src), ".json") {
			continue
		}
		data, rerr := os.ReadFile(src) //nolint:gosec // host-staged source path (the convert contract input)
		if rerr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", rel, rerr))
			continue
		}
		n, cerr := convertFile(w, rel, data)
		if cerr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", rel, cerr))
			continue
		}
		out.Results += n
		if i%25 == 0 {
			prog(i, len(files))
		}
	}
	prog(len(files), len(files))
	if out.Results == 0 {
		return nil, fmt.Errorf("cucumberjson: no Cucumber JSON reports at %s", p.Path)
	}
	out.Files = w.files
	return out, nil
}

// relTo renders path relative to root, slash-separated.
func relTo(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.Base(path)
	}
	return filepath.ToSlash(rel)
}

// convertFile parses one Cucumber JSON document and writes its results.
func convertFile(w *scratchWriter, rel string, data []byte) (int, error) {
	items, ok := asArray(data)
	if !ok {
		return 0, fmt.Errorf("not a JSON array")
	}
	uuid := resultUUID(rel)
	count := 0
	for fi, item := range items {
		m, ok := asObject(item)
		if !ok || !isCucumberFeature(m) {
			continue // not feature-shaped — the oracle skips it silently
		}
		feat := preProcessFeature(m)
		elements, _ := asArray(objGet(m, "elements"))
		for ei, el := range elements {
			em, ok := asObject(el)
			if !ok {
				continue
			}
			sc := preProcessScenario(em)
			if sc.typ == "background" {
				continue // backgrounds are ignored (the oracle's pinned law)
			}
			if writeScenario(w, uuid, fi, ei, rel, feat, sc, em) {
				count++
			}
		}
	}
	return count, nil
}

// feature/scenario preprocessed views (the oracle's preProcess*).
type featureView struct {
	name    string
	hasName bool
	uri     string
	id      string
	tags    []string
}

type scenarioView struct {
	id          string
	name        string
	hasName     bool
	description string
	hasDesc     bool
	tags        []string
	typ         string
}

func preProcessFeature(m map[string]json.RawMessage) featureView {
	v := featureView{}
	if s, ok := asString(objGet(m, "name")); ok {
		v.name, v.hasName = s, true
	}
	if s, ok := asString(objGet(m, "uri")); ok {
		v.uri = s
	}
	if s, ok := asString(objGet(m, "id")); ok {
		v.id = s
	}
	v.tags = parseTags(objGet(m, "tags"))
	return v
}

func preProcessScenario(m map[string]json.RawMessage) scenarioView {
	v := scenarioView{}
	if s, ok := asString(objGet(m, "name")); ok {
		v.name, v.hasName = s, true
	}
	if s, ok := asString(objGet(m, "id")); ok {
		v.id = s
	}
	if s, ok := asString(objGet(m, "description")); ok {
		v.description, v.hasDesc = s, true
	}
	v.tags = parseTags(objGet(m, "tags"))
	if s, ok := asString(objGet(m, "type")); ok {
		v.typ = s
	}
	return v
}

func parseTags(raw json.RawMessage) []string {
	items, ok := asArray(raw)
	if !ok {
		return nil
	}
	var out []string
	for _, it := range items {
		if m, ok := asObject(it); ok {
			if s, ok := asString(objGet(m, "name")); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// writeScenario converts one scenario element to a result file.
func writeScenario(w *scratchWriter, fileUUID string, featIdx, elIdx int, rel string, feat featureView, sc scenarioView, em map[string]json.RawMessage) bool {
	stem := fmt.Sprintf("%s-%03d-%03d", fileUUID, featIdx, elIdx)

	// Steps: before hooks (spec extension), scenario steps, after hooks.
	pre := hookSteps(em, "before")
	stepsRaw, _ := asArray(objGet(em, "steps"))
	mid := make([]ppStep, 0, len(stepsRaw))
	for _, s := range stepsRaw {
		if sm, ok := asObject(s); ok {
			mid = append(mid, preProcessStep(sm))
		}
	}
	post := hookSteps(em, "after")
	all := append(append(pre, mid...), post...)

	// fullName per the oracle's calculateFullName.
	fullName := calculateFullName(feat, sc, rel+":"+fmt.Sprintf("%d/%d", featIdx, elIdx))
	name := sc.name
	if !sc.hasName {
		name = testNamePlaceholder
	}

	// Test status from the worst step.
	status, msg, trace := testStatusFromSteps(all)

	// Duration: the format's step durations are intentionally NOT
	// written — Cucumber JSON carries no wall clock to anchor a
	// timeline, and epoch-0 timestamps would poison ordering (README).

	res := allureResult{
		UUID:      stem,
		HistoryID: historyID(fullName),
		Name:      name,
		FullName:  fullName,
		Status:    status,
		Stage:     "finished",
	}
	if sc.hasDesc {
		res.Description = sc.description
	}
	if msg != "" || trace != "" {
		res.StatusDet = &statusDet2{Message: msg, Trace: trace}
	}
	if feat.hasName && feat.name != "" {
		res.Labels = append(res.Labels, label{Name: "feature", Value: feat.name})
	}
	for _, t := range feat.tags {
		res.Labels = append(res.Labels, label{Name: "tag", Value: t})
	}
	for _, t := range sc.tags {
		res.Labels = append(res.Labels, label{Name: "tag", Value: t})
	}

	for _, s := range all {
		step := stepResult{
			Name:   s.name,
			Status: s.status,
		}
		if s.message != "" || s.trace != "" {
			step.StatusDet = &statusDetails{Message: s.message, Trace: s.trace}
		}
		for _, a := range s.atts {
			fname := fmt.Sprintf("%s-att-%s-%03d", stem, sanitizeAttachmentName(a.name), len(step.Attachments))
			if err := w.write(fname, a.data); err != nil {
				return false
			}
			step.Attachments = append(step.Attachments, attachment{
				Name: a.name, Source: fname, Type: a.mime,
			})
		}
		res.Steps = append(res.Steps, step)
	}
	// The format carries no wall clock: start/stop are omitted and
	// durations are not synthesized (matches the Allure 2 cucumber
	// family; see README).
	raw, _ := json.Marshal(res)
	if err := w.write(stem+"-result.json", raw); err != nil {
		return false
	}
	return true
}

// hookSteps extracts before/after hook arrays as pre-processed steps
// (the spec extension: hooks ride the case as leading/trailing steps).
func hookSteps(em map[string]json.RawMessage, key string) []ppStep {
	items, ok := asArray(objGet(em, key))
	if !ok {
		return nil
	}
	var out []ppStep
	for _, it := range items {
		if m, ok := asObject(it); ok {
			out = append(out, preProcessStep(m))
		}
	}
	return out
}

// calculateFullName mirrors the oracle: feature part (uri || name ||
// id, empty strings falsy) + "#" + scenario part (name || id); no
// scenario identity at all → a deterministic digest (the oracle
// randomUUIDs — determinism is our dedupe law).
func calculateFullName(feat featureView, sc scenarioView, digestInput string) string {
	if !sc.hasName && sc.id == "" {
		return shaHex("cucumber-fullname:" + digestInput)
	}
	featurePart := firstNonEmpty3(feat.uri, feat.name, feat.id)
	if featurePart != "" {
		scenarioPart := sc.name
		if scenarioPart == "" {
			scenarioPart = sc.id
		}
		return featurePart + "#" + scenarioPart
	}
	if sc.id != "" {
		return sc.id
	}
	return sc.name
}

func firstNonEmpty3(a, b, c string) string {
	switch {
	case a != "":
		return a
	case b != "":
		return b
	default:
		return c
	}
}

// --- step preprocessing ----------------------------------------------------------

const (
	testNamePlaceholder = "The scenario's name is not defined"
	stepNamePlaceholder = "The step's name is not defined"
)

// cucumber→allure status map (the oracle's table).
func allureStepStatus(cucumberStatus string) string {
	switch cucumberStatus {
	case "passed":
		return "passed"
	case "skipped", "pending":
		return "skipped"
	case "undefined", "ambiguous":
		return "broken"
	case "failed":
		return "failed"
	default:
		return "unknown"
	}
}

// the oracle's fixed step messages, keyed by CUCUMBER status.
func stepMessage(cucumberStatus string) string {
	switch cucumberStatus {
	case "unknown":
		return "The result of the step is unknown"
	case "passed":
		return "The step passed"
	case "skipped":
		return "The step was skipped because the previous step hadn't passed"
	case "pending":
		return "The step signalled pending during execution"
	case "undefined":
		return "The step didn't match any definition"
	case "ambiguous":
		return "The step matched more than one definition"
	case "failed":
		return "The step failed"
	default:
		return "The result of the step is unknown"
	}
}

// testStatusPriority: lower number = worse; the reducer keeps the first
// on ties (failed < broken < unknown < skipped < passed).
func testStatusPriority(allureStatus string) int {
	switch allureStatus {
	case "failed":
		return 0
	case "broken":
		return 1
	case "unknown":
		return 2
	case "skipped":
		return 3
	default:
		return 4 // passed
	}
}

// ppStep is the oracle's PreProcessedStep.
type ppStep struct {
	keyword string
	name    string
	rawName string
	cuc     string // cucumber status (pre-mapping)
	status  string // allure status
	errMsg  string
	message string
	trace   string
	atts    []ppAttachment
}

type ppAttachment struct {
	name string
	mime string
	data []byte
}

func preProcessStep(m map[string]json.RawMessage) ppStep {
	s := ppStep{}
	if v, ok := asString(objGet(m, "keyword")); ok {
		s.keyword = strings.TrimSpace(v)
	}
	if v, ok := asString(objGet(m, "name")); ok {
		s.rawName = strings.TrimSpace(v)
	}
	// result: status / error_message (a missing or non-object result →
	// unknown — the oracle's missingResult pin). Step DURATIONS are read
	// by nobody here: the format has no wall clock, so they are dropped
	// rather than synthesized (README law).
	if rm, ok := asObject(objGet(m, "result")); ok {
		if v, ok := asString(objGet(rm, "status")); ok {
			s.cuc = v
		}
		if v, ok := asString(objGet(rm, "error_message")); ok {
			s.errMsg = v
		}
	}
	if s.cuc == "" {
		s.cuc = "unknown"
	}
	s.status = allureStepStatus(s.cuc)
	s.name = stepDisplayName(s.keyword, s.rawName)
	// message/trace when status != passed OR an error message exists
	// (the oracle keeps a passed step's trace — pinned).
	if s.status != "passed" || s.errMsg != "" {
		s.message = stepMessage(s.cuc)
		s.trace = s.errMsg
	}
	s.atts = stepAttachments(m)
	return s
}

// stepDisplayName mirrors getAllureStepName.
func stepDisplayName(keyword, name string) string {
	if name == "" {
		if keyword != "" {
			return keyword + " <" + strings.ToLower(stepNamePlaceholder) + ">"
		}
		return stepNamePlaceholder
	}
	if keyword != "" {
		return keyword + " " + name
	}
	return name
}

// stepAttachments collects a step's attachments in the oracle's order:
// doc string, data table, Cucumber-JS arguments, embeddings.
func stepAttachments(m map[string]json.RawMessage) []ppAttachment {
	var out []ppAttachment
	if a, ok := docStringAttachment(objGet(m, "doc_string")); ok {
		out = append(out, a)
	}
	if a, ok := dataTableAttachment(objGet(m, "rows")); ok {
		out = append(out, a)
	}
	if args, ok := asArray(objGet(m, "arguments")); ok {
		for _, arg := range args {
			if am, ok := asObject(arg); ok {
				if _, has := am["content"]; has {
					if a, ok := docStringAttachment(arg); ok {
						out = append(out, a)
					}
				} else if _, has := am["rows"]; has {
					if a, ok := dataTableAttachment(objGet(am, "rows")); ok {
						out = append(out, a)
					}
				}
			}
		}
	}
	out = append(out, embeddingAttachments(objGet(m, "embeddings"))...)
	return out
}

// docStringAttachment mirrors processStepDocStringAttachment: value ??
// content, non-blank; "Description"; contentType || text/markdown.
func docStringAttachment(raw json.RawMessage) (ppAttachment, bool) {
	m, ok := asObject(raw)
	if !ok {
		return ppAttachment{}, false
	}
	value, hasValue := asString(objGet(m, "value"))
	if !hasValue {
		value, hasValue = asString(objGet(m, "content"))
	}
	if !hasValue || strings.TrimSpace(value) == "" {
		return ppAttachment{}, false
	}
	ct, hasCT := asString(objGet(m, "content_type"))
	if !hasCT || ct == "" {
		ct = "text/markdown"
	}
	return ppAttachment{name: "Description", mime: ct, data: []byte(value)}, true
}

// dataTableAttachment mirrors processStepDataTableAttachment: RFC 4180
// CSV, quoted cells, CRLF rows.
func dataTableAttachment(raw json.RawMessage) (ppAttachment, bool) {
	rows, ok := asArray(raw)
	if !ok {
		return ppAttachment{}, false
	}
	var b strings.Builder
	for i, row := range rows {
		if i > 0 {
			b.WriteString("\r\n")
		}
		rm, ok := asObject(row)
		if !ok {
			continue // ill-formed row skipped (cells missing → row dropped)
		}
		cells, ok := asArray(objGet(rm, "cells"))
		if !ok {
			continue
		}
		for j, cell := range cells {
			if j > 0 {
				b.WriteByte(',')
			}
			v := ""
			if s, ok := asString(cell); ok {
				v = s
			}
			b.WriteByte('"')
			b.WriteString(strings.ReplaceAll(v, `"`, `""`))
			b.WriteByte('"')
		}
	}
	return ppAttachment{name: "Data", mime: "text/csv", data: []byte(b.String())}, true
}

// embeddingAttachments mirrors processStepEmbeddingAttachments:
// base64-decoded payloads (empty on bad data), "Embedding" or
// "Embedding N", mime_type || application/octet-stream.
func embeddingAttachments(raw json.RawMessage) []ppAttachment {
	items, ok := asArray(raw)
	if !ok {
		return nil
	}
	var out []ppAttachment
	for i, it := range items {
		m, ok := asObject(it)
		if !ok {
			continue
		}
		name := "Embedding"
		if len(items) > 1 {
			name = fmt.Sprintf("Embedding %d", i+1)
		}
		if s, ok := asString(objGet(m, "name")); ok && s != "" {
			name = s
		}
		mime := "application/octet-stream"
		if s, ok := asString(objGet(m, "mime_type")); ok && s != "" {
			mime = s
		}
		data := []byte{}
		if s, ok := asString(objGet(m, "data")); ok {
			if dec, err := base64.StdEncoding.DecodeString(s); err == nil {
				data = dec
			}
		}
		out = append(out, ppAttachment{name: name, mime: mime, data: data})
	}
	return out
}

// testStatusFromSteps resolves the test-level status, message and trace
// from the worst step (the oracle's resolveTestResultStatusProps).
func testStatusFromSteps(steps []ppStep) (string, string, string) {
	if len(steps) == 0 {
		return "unknown", "Step results are missing", ""
	}
	worst := steps[0]
	for _, s := range steps[1:] {
		if testStatusPriority(s.status) < testStatusPriority(worst.status) {
			worst = s
		}
	}
	if worst.status == "passed" {
		return "passed", "", ""
	}
	msg := testMessage(worst.cuc, worst.name)
	return worst.status, msg, worst.errMsg
}

// testMessage mirrors resolveTestMessage (keyed by CUCUMBER status).
func testMessage(cucumberStatus, stepName string) string {
	switch cucumberStatus {
	case "failed":
		return fmt.Sprintf("The step '%s' failed", stepName)
	case "skipped":
		return "One or more steps of the scenario were skipped"
	case "pending":
		return fmt.Sprintf("The step '%s' signalled pending during execution", stepName)
	case "undefined":
		return fmt.Sprintf("The step '%s' didn't match any definition", stepName)
	case "ambiguous":
		return fmt.Sprintf("The step '%s' matched more than one definition", stepName)
	default:
		return fmt.Sprintf("The result of the step '%s' is unknown", stepName)
	}
}

// resultUUID derives the deterministic uuid stem for one source file.
func resultUUID(relPath string) string { return shaHex("cucumberjson:" + relPath) }

// historyID derives the deterministic history id for a full name.
func historyID(fullName string) string { return shaHex("cucumber-history:" + fullName) }

// sanitizeAttachmentName makes a display name scratch-file-safe.
func sanitizeAttachmentName(name string) string {
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	if b.Len() == 0 {
		return "attachment"
	}
	return b.String()
}
