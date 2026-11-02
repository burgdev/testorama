// Package model defines the canonical, format-independent data model
// (spec 01) and its normative vocabulary:
//
//   - lifecycle — testRun phase: live | finished | closed
//   - verdict   — derived testRun outcome (never a bare "status" on testRuns)
//   - status    — a result's own outcome, including unknown
//   - state     — defect phase (spec 12; type reserved here)
package model

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
)

// Status is a single result's outcome.
type Status string

// Result statuses (normative set; unknown arrives from allure2 adapters,
// the JUnit parser never emits it — spec 02).
const (
	StatusPassed  Status = "passed"
	StatusFailed  Status = "failed"
	StatusBroken  Status = "broken"
	StatusSkipped Status = "skipped"
	StatusUnknown Status = "unknown"
)

// ValidStatus reports whether s is in the normative set.
func ValidStatus(s string) bool {
	switch Status(s) {
	case StatusPassed, StatusFailed, StatusBroken, StatusSkipped, StatusUnknown:
		return true
	}
	return false
}

// NormalizeStatus maps an arbitrary adapter status to the canonical set,
// defaulting to unknown (PoC hardening: never fatal).
func NormalizeStatus(s string) Status {
	s = strings.ToLower(strings.TrimSpace(s))
	if ValidStatus(s) {
		return Status(s)
	}
	return StatusUnknown
}

// Lifecycle is a testRun phase.
type Lifecycle string

// TestRun lifecycles (normative).
const (
	LifecycleLive     Lifecycle = "live"
	LifecycleFinished Lifecycle = "finished"
	LifecycleClosed   Lifecycle = "closed"
)

// Verdict is the derived outcome of a testRun.
type Verdict string

// TestRun verdicts, in derivation-priority order (spec 01).
const (
	VerdictFailed  Verdict = "failed"
	VerdictBroken  Verdict = "broken"
	VerdictUnknown Verdict = "unknown"
	VerdictPassed  Verdict = "passed"
	VerdictSkipped Verdict = "skipped"
)

// Counts is the de-duplicated counter set for one testRun: each case counts
// once, latest result wins; unknown is a first-class counter.
type Counts struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Broken  int64 `json:"broken"`
	Skipped int64 `json:"skipped"`
	Unknown int64 `json:"unknown"`
	Total   int64 `json:"total"`
	Flaky   int64 `json:"flaky"` // cases whose retries disagreed within the testRun
}

// Verdict derives the testRun verdict: failed > broken > unknown > passed,
// else skipped (spec 01, normative order).
func (c Counts) Verdict() Verdict {
	switch {
	case c.Failed > 0:
		return VerdictFailed
	case c.Broken > 0:
		return VerdictBroken
	case c.Unknown > 0:
		return VerdictUnknown
	case c.Passed > 0:
		return VerdictPassed
	default:
		return VerdictSkipped
	}
}

// Label is a name/value pair on a result.
type Label struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Param is a parameterized-test input on a result.
type Param struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Excluded bool   `json:"excluded,omitempty"`
}

// Link is an external link on a result (issue, tms, custom).
type Link struct {
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Type string `json:"type,omitempty"` // issue | tms | custom
}

// AttachmentInput references an attachment file within an upload batch.
type AttachmentInput struct {
	Name   string `json:"name"`
	Source string `json:"source"` // filename within the batch (allure2: uuid-attachment.ext)
	Type   string `json:"type"`   // declared mime
}

// Result is one occurrence of one test in one testRun, normalized.
type Result struct {
	UUID        string            `json:"uuid"`
	HistoryID   string            `json:"historyId"`
	TestCaseID  string            `json:"testCaseId"`
	Name        string            `json:"name"`
	FullName    string            `json:"fullName"`
	Status      Status            `json:"status"`
	Stage       string            `json:"stage"`
	Message     string            `json:"message"`
	Trace       string            `json:"trace"`
	StartMs     int64             `json:"startMs"`
	StopMs      int64             `json:"stopMs"`
	DurationMs  int64             `json:"durationMs"` // stop-start, or JUnit time attr
	Parameters  []Param           `json:"parameters,omitempty"`
	Labels      []Label           `json:"labels,omitempty"`
	Links       []Link            `json:"links,omitempty"`
	Steps       json.RawMessage   `json:"steps,omitempty"`
	Attachments []AttachmentInput `json:"attachments,omitempty"`
	// FlakyHint marks parser-level flakiness (e.g. surefire <flakyFailure>).
	FlakyHint bool   `json:"flakyHint,omitempty"`
	Source    string `json:"-"` // filename the result was parsed from
	// Normalizer records format@version (e.g. "allure2@1"), recorded per result.
	Normalizer string `json:"normalizer"`
}

// Stable-key kinds, in resolution-chain order (spec 01: first hit wins).
const (
	KeyTestCaseID   = "testcase-id"    // ALLURE_ID / testCaseId label (adapters)
	KeyHistoryID    = "history-id"     // historyId field
	KeyFullNameHash = "full-name-hash" // hash(fullName) fallback
)

// StableKey resolves the case identity chain: ALLURE_ID or testCaseId label,
// then testCaseId field, then historyId, then hash(fullName).
func (r *Result) StableKey() (key, kind string) {
	for _, l := range r.Labels {
		if l.Value == "" {
			continue
		}
		if l.Name == "ALLURE_ID" || l.Name == "testCaseId" {
			return "tc:" + l.Value, KeyTestCaseID
		}
	}
	if r.TestCaseID != "" {
		return "tc:" + r.TestCaseID, KeyTestCaseID
	}
	if r.HistoryID != "" {
		return "hi:" + r.HistoryID, KeyHistoryID
	}
	name := r.FullName
	if name == "" {
		name = r.Name
	}
	sum := sha256.Sum256([]byte(name))
	return "fn:" + hex.EncodeToString(sum[:16]), KeyFullNameHash
}

// Property is a key/value on a testRun with its provenance.
type Property struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"` // file | executor | ci | api | transform:<id>
}

// SortProperties orders properties deterministically (key, then source).
func SortProperties(ps []Property) {
	sort.Slice(ps, func(i, j int) bool {
		if ps[i].Key != ps[j].Key {
			return ps[i].Key < ps[j].Key
		}
		return ps[i].Source < ps[j].Source
	})
}
