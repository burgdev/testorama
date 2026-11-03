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
	allureSuffixResult = "-result.json"
	allureExecutorFile = "executor.json"
	allureEnvPropsFile = "environment.properties"
	allureCategories   = "categories.json"
	allureAttachInfix  = "-attachment."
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
	Parameters  []model.Param           `json:"parameters"`
	Labels      []allureLabel           `json:"labels"`
	Links       []model.Link            `json:"links"`
	Steps       json.RawMessage         `json:"steps"`
	Attachments []model.AttachmentInput `json:"attachments"`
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
		Attachments: ar.Attachments,
		Source:      filename,
		Normalizer:  Allure2Normalizer,
	}
	if r.UUID == "" {
		r.UUID = stableFileID(filename)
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

// stableFileID derives a fallback uuid from the filename (deterministic).
func stableFileID(filename string) string {
	return "file:" + filename
}
