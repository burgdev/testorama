package main

// convert.go — the claim-check convert: walk the source path, parse
// every JUnit-shaped XML file, write the NATIVE allure-results layout
// into the host-created scratch dir, and answer the small wire summary
// (counts, warnings, checksums).
//
// The dialect mapping is the normative one (migrated verbatim in
// spirit from the core parser): <failure>→failed, <error>→broken,
// <skipped>→skipped, Surefire <flakyFailure>/<rerunFailure>→passed +
// flaky (carried as a "flaky" label — the allure2 result schema has no
// flaky field). Suite-level <properties> map to environment.properties
// entries (the native allure-results equivalent of run properties).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// probeJUnitFile reports whether one file holds a JUnit-shaped XML
// document, reading at most cap bytes (the detect bound).
func probeJUnitFile(path string, capBytes int64) (bool, error) {
	f, err := os.Open(path) //nolint:gosec // G304: path is the host-handed source: format.detect or format.convert's path, importfmt's staged source (a local import location's root, or the service's own MkdirTemp staging dir), or an entry WalkDir listed under it; the plugin is the host's own subprocess (fix-lint-gosec, R-LG-4)
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	if capBytes <= 0 {
		capBytes = 64 << 10
	}
	prefix, err := io.ReadAll(io.LimitReader(f, capBytes))
	if err != nil {
		return false, err
	}
	root, ok := xmlRootElement(prefix)
	if !ok {
		return false, nil
	}
	return root == "testsuites" || root == "testsuite", nil
}

// xmlRootElement returns the local name of the first XML start element
// in a bounded prefix (prolog, BOM, comments and DOCTYPE tolerated).
func xmlRootElement(prefix []byte) (string, bool) {
	dec := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(prefix, []byte("\xef\xbb\xbf"))))
	for {
		tok, err := dec.Token()
		if err != nil {
			return "", false
		}
		if se, ok := tok.(xml.StartElement); ok {
			return se.Name.Local, true
		}
	}
}

// --- JUnit XML shapes (decoder tolerates unknown attrs/nesting) -------------------

type junitSuites struct {
	XMLName    xml.Name     `xml:"testsuites"`
	Name       string       `xml:"name,attr"`
	TestSuites []junitSuite `xml:"testsuite"`
	Timestamp  string       `xml:"timestamp,attr"`
}

type junitSuite struct {
	XMLName    xml.Name        `xml:"testsuite"` // validates the bare-root flavor too
	Name       string          `xml:"name,attr"`
	Timestamp  string          `xml:"timestamp,attr"`
	Time       string          `xml:"time,attr"`
	Properties []junitProperty `xml:"properties>property"`
	Suites     []junitSuite    `xml:"testsuite"` // nested suites
	TestCases  []junitCase     `xml:"testcase"`
}

type junitProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

type junitCase struct {
	Name       string          `xml:"name,attr"`
	Classname  string          `xml:"classname,attr"`
	Time       string          `xml:"time,attr"`
	Properties []junitProperty `xml:"properties>property"`
	Failure    *junitBody      `xml:"failure"`
	Error      *junitBody      `xml:"error"`
	Skipped    *junitBody      `xml:"skipped"`
	Flaky      *junitBody      `xml:"flakyFailure"` // Surefire rerun dialect
	Rerun      *junitBody      `xml:"rerunFailure"` // Surefire rerun dialect
	SystemOut  string          `xml:"system-out"`
	SystemErr  string          `xml:"system-err"`
}

type junitBody struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Text    string `xml:",chardata"`
}

// allureResult is the native allure2 result JSON the plugin writes
// (the subset the host ingests; unknown fields tolerated downstream).
type allureResult struct {
	UUID        string         `json:"uuid"`
	HistoryID   string         `json:"historyId"`
	Name        string         `json:"name"`
	FullName    string         `json:"fullName"`
	Status      string         `json:"status"`
	StatusDet   statusDetails  `json:"statusDetails"`
	Stage       string         `json:"stage"`
	Start       int64          `json:"start"`
	Stop        int64          `json:"stop"`
	Parameters  []allureParam  `json:"parameters,omitempty"`
	Labels      []allureLabel  `json:"labels,omitempty"`
	Attachments []allureAttach `json:"attachments,omitempty"`
}

type statusDetails struct {
	Message string `json:"message"`
	Trace   string `json:"trace"`
}

type allureParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type allureLabel struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type allureAttach struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Type   string `json:"type"`
}

// convertResult is the small wire summary.
type convertResult struct {
	Results   int               `json:"results"`
	Files     int               `json:"files"`
	Warnings  []string          `json:"warnings,omitempty"`
	Checksums map[string]string `json:"checksums"`
}

// writer accumulates scratch output + checksums.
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

// convert walks src (dir or file) and writes allure-results into
// scratchDir. cancelled is polled between files; prog reports progress.
func convert(p convertParams, cancelled func() bool, prog func(done, total int)) (*convertResult, error) {
	out := &convertResult{Checksums: map[string]string{}}
	w := &scratchWriter{dir: p.ScratchDir, sums: out.Checksums}

	// Collect the source files first (bounded walk, deterministic order).
	var files []string
	fi, err := os.Stat(p.Path)
	if err != nil {
		return nil, fmt.Errorf("junit: source unreadable: %w", err)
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
			return nil, fmt.Errorf("junit: walk: %w", err)
		}
		sort.Strings(files)
	}

	envProps := map[string]string{}
	var startedMs int64
	for i, rel := range files {
		if cancelled() {
			return nil, fmt.Errorf("junit: cancelled")
		}
		src := p.Path
		if isDir {
			src = filepath.Join(p.Path, rel)
		}
		ok, perr := probeJUnitFile(src, 1<<20)
		if perr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", rel, perr))
			continue
		}
		if !ok {
			continue // sibling .xml that is not JUnit (coverage.xml etc.)
		}
		data, rerr := os.ReadFile(src) //nolint:gosec // G304: src is p.Path, the host-handed staged source (probeJUnitFile's directive names it), or that root joined with an entry WalkDir listed under it (fix-lint-gosec, R-LG-4)
		if rerr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", rel, rerr))
			continue
		}
		n, ts, cerr := convertFile(w, rel, data, envProps)
		if cerr != nil {
			out.Warnings = append(out.Warnings, fmt.Sprintf("skipped %s: %v", rel, cerr))
			continue
		}
		out.Results += n
		if ts > startedMs {
			startedMs = ts
		}
		if i%25 == 0 {
			prog(i, len(files))
		}
	}
	prog(len(files), len(files))
	if out.Results == 0 {
		return nil, fmt.Errorf("junit: no JUnit XML reports at %s", p.Path)
	}
	// Suite properties → environment.properties (sorted, stable).
	if len(envProps) > 0 {
		var b strings.Builder
		for _, k := range sortedKeys(envProps) {
			fmt.Fprintf(&b, "%s=%s\n", k, envProps[k])
		}
		if err := w.write("environment.properties", []byte(b.String())); err != nil {
			return nil, err
		}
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

// convertFile parses one JUnit XML document and writes its results.
// Returns the result count and the max suite timestamp (0 when none).
func convertFile(w *scratchWriter, rel string, data []byte, envProps map[string]string) (int, int64, error) {
	var root junitSuites
	if err := xml.Unmarshal(data, &root); err != nil {
		// Tolerate the bare <testsuite> root (maven-surefire flavor).
		var single junitSuite
		if serr := xml.Unmarshal(data, &single); serr != nil {
			return 0, 0, fmt.Errorf("parse: %w", err)
		}
		root.TestSuites = []junitSuite{single}
	}
	uuid := resultUUID(rel)
	count := 0
	started := parseJUnitTimestamp(root.Timestamp)
	suiteIdx := 0
	var writeErr error
	var walk func(suitePath string, s junitSuite)
	walk = func(suitePath string, s junitSuite) {
		if writeErr != nil {
			return
		}
		suiteIdx++
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("suite-%d", suiteIdx)
		}
		path := name
		if suitePath != "" {
			path = suitePath + " / " + name
		}
		for _, pr := range s.Properties {
			if pr.Name != "" {
				envProps[pr.Name] = pr.Value
			}
		}
		if ts := parseJUnitTimestamp(s.Timestamp); ts > started {
			started = ts
		}
		for _, sub := range s.Suites {
			walk(path, sub)
		}
		for i, tc := range s.TestCases {
			res := caseToResult(uuid, path, i, tc, started)
			// The result uuid and the FILE name share the per-file case
			// ordinal (count): nested suites restart `i` per suite, so the
			// in-suite index alone would collide two results of one file
			// (same uuid, "deduped" into each other at ingest).
			stem := fmt.Sprintf("%s-%03d", uuid, count)
			res.UUID = stem
			raw, _ := json.Marshal(res)
			if err := w.write(stem+"-result.json", raw); err != nil {
				writeErr = err
				return
			}
			count++
		}
	}
	for _, s := range root.TestSuites {
		walk("", s)
	}
	if writeErr != nil {
		return 0, started, writeErr
	}
	if count == 0 {
		return 0, started, nil
	}
	return count, started, nil
}

// caseToResult maps one JUnit testcase to the allure2 result shape
// (the normative dialect mapping; see file comment). idx is the case's
// in-suite ordinal (the display fallback only — the caller overrides
// UUID with the per-file ordinal).
func caseToResult(uuid, suitePath string, idx int, tc junitCase, suiteStart int64) allureResult {
	status := "passed"
	flaky := false
	var body *junitBody
	switch {
	case tc.Failure != nil:
		status, body = "failed", tc.Failure
	case tc.Error != nil:
		status, body = "broken", tc.Error
	case tc.Skipped != nil:
		status, body = "skipped", tc.Skipped
	case tc.Flaky != nil:
		status, body, flaky = "passed", tc.Flaky, true
	case tc.Rerun != nil:
		status, body, flaky = "passed", tc.Rerun, true
	}
	fullName := tc.Classname
	if fullName == "" {
		fullName = suitePath
	}
	name := tc.Name
	if name == "" {
		name = fmt.Sprintf("case-%d", idx)
	}
	if fullName != "" {
		fullName += "." + name
	} else {
		fullName = name
	}
	msg := ""
	if body != nil {
		msg = body.Message
		if msg == "" {
			msg = strings.TrimSpace(body.Text)
		}
	}
	trace := ""
	if body != nil && body.Message != "" {
		trace = strings.TrimSpace(body.Text)
	}
	if trace == "" && tc.SystemErr != "" {
		trace = strings.TrimSpace(tc.SystemErr)
	}
	duration := parseJUnitSeconds(tc.Time)
	res := allureResult{
		UUID:      fmt.Sprintf("%s-%03d", uuid, idx),
		HistoryID: historyID(fullName),
		Name:      name,
		FullName:  fullName,
		Status:    status,
		StatusDet: statusDetails{Message: msg, Trace: trace},
		Stage:     "finished",
		Start:     suiteStart,
		Stop:      suiteStart + duration,
		Labels:    []allureLabel{{Name: "suite", Value: suitePath}},
	}
	if flaky {
		res.Labels = append(res.Labels, allureLabel{Name: "flaky", Value: "true"})
	}
	for _, pr := range tc.Properties {
		if pr.Name != "" {
			res.Parameters = append(res.Parameters, allureParam(pr))
		}
	}
	return res
}

// parseJUnitTimestamp accepts RFC3339 and offset-less timestamps (UTC).
func parseJUnitTimestamp(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UnixMilli()
		}
	}
	return 0
}

// parseJUnitSeconds converts JUnit seconds ("0.123") to milliseconds.
func parseJUnitSeconds(s string) int64 {
	if s == "" {
		return 0
	}
	sec, err := time.ParseDuration(s + "s")
	if err != nil {
		return 0
	}
	return sec.Milliseconds()
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
