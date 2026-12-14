package ingest

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// JUnitNormalizer is recorded per result (spec 02: format@version).
const JUnitNormalizer = "junit@1"

// IsJUnit reports whether name looks like a JUnit XML report.
func IsJUnit(name string) bool {
	return strings.HasSuffix(strings.ToLower(name), ".xml")
}

// junitSuites matches <testsuites> and <testsuite> roots and nested suites
// (Ant/JUnit4/5, Surefire/Failsafe, pytest, Jest, Cypress dialects — the
// decoder tolerates unknown attributes and extra nesting).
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

// JUnitParseOutput is the normalized content of one JUnit XML file.
type JUnitParseOutput struct {
	Results      []model.Result
	TestRunProps []model.Property // suite-level <properties> → testRun properties
	StartedMs    int64            // max suite timestamp (UTC when offset-less)
	ExternalRef  string           // always empty: JUnit carries no CI metadata (spec 02)
}

// ParseJUnit normalizes one JUnit XML file. Dialect mapping (normative):
// <failure>→failed, <error>→broken, <skipped>→skipped, Surefire
// <flakyFailure>/<rerunFailure>→passed+flaky, else passed. The parser never
// emits unknown (spec 01).
func ParseJUnit(filename string, data []byte) (JUnitParseOutput, error) {
	var root junitSuites
	if err := xml.Unmarshal(data, &root); err != nil {
		// Tolerate a bare <testsuite> root (the maven-surefire flavor —
		// surefire writes no <testsuites> wrapper): decode into the same
		// shape. junitSuite's XMLName keeps the tolerance strict — any
		// OTHER root still reports the original error (quarantine).
		var single junitSuite
		if serr := xml.Unmarshal(data, &single); serr != nil {
			return JUnitParseOutput{}, fmt.Errorf("junit: parse %s: %w", filename, err)
		}
		root.TestSuites = []junitSuite{single}
	}
	out := JUnitParseOutput{}
	suiteIdx := 0
	var walk func(suitePath string, s junitSuite)
	walk = func(suitePath string, s junitSuite) {
		suiteIdx++
		name := s.Name
		if name == "" {
			name = fmt.Sprintf("suite-%d", suiteIdx)
		}
		path := name
		if suitePath != "" {
			path = suitePath + " / " + name
		}
		for _, p := range s.Properties {
			if p.Name != "" {
				out.TestRunProps = append(out.TestRunProps,
					model.Property{Key: p.Name, Value: p.Value, Source: "file"})
			}
		}
		if ts := parseJUnitTimestamp(s.Timestamp); ts > out.StartedMs {
			out.StartedMs = ts
		}
		for _, sub := range s.Suites {
			walk(path, sub)
		}
		for i, tc := range s.TestCases {
			out.Results = append(out.Results, junitCaseToResult(filename, path, i, tc))
		}
	}
	for _, s := range root.TestSuites {
		walk("", s)
	}
	if ts := parseJUnitTimestamp(root.Timestamp); ts > out.StartedMs {
		out.StartedMs = ts
	}
	model.SortProperties(out.TestRunProps)
	return out, nil
}

func junitCaseToResult(filename, suitePath string, idx int, tc junitCase) model.Result {
	status := model.StatusPassed
	flaky := false
	var body *junitBody
	switch {
	case tc.Failure != nil:
		status, body = model.StatusFailed, tc.Failure
	case tc.Error != nil:
		status, body = model.StatusBroken, tc.Error
	case tc.Skipped != nil:
		status, body = model.StatusSkipped, tc.Skipped
	case tc.Flaky != nil:
		// Surefire rerunFailure/flakyFailure: the rerun passed → passed+flaky.
		status, body, flaky = model.StatusPassed, tc.Flaky, true
	case tc.Rerun != nil:
		status, body, flaky = model.StatusPassed, tc.Rerun, true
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
	return model.Result{
		// No UUID/historyId in JUnit: stable key falls back to hash(fullName).
		Name:       name,
		FullName:   fullName,
		Status:     status,
		Message:    msg,
		Trace:      trace,
		DurationMs: parseJUnitSeconds(tc.Time),
		Labels: []model.Label{
			{Name: "suite", Value: suitePath},
		},
		Parameters: junitParams(tc.Properties),
		FlakyHint:  flaky,
		Source:     filename,
		Normalizer: JUnitNormalizer,
	}
}

func junitParams(props []junitProperty) []model.Param {
	if len(props) == 0 {
		return nil
	}
	ps := make([]model.Param, 0, len(props))
	for _, p := range props {
		if p.Name != "" {
			ps = append(ps, model.Param{Name: p.Name, Value: p.Value})
		}
	}
	return ps
}

// parseJUnitTimestamp accepts RFC3339 and offset-less "YYYY-MM-DDTHH:MM:SS"
// (treated as UTC — spec 02). Zero when absent or unparsable.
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
