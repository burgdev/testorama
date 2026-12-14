// Run-level artifacts (openspec add-run-artifacts): the RUN plane's
// globals — global errors and global attachments (stdout/stderr captures,
// process errors), the surface every AWESOME report renders as the
// globalErrors / globalAttachments tabs. New model section; the storage
// is the run_artifacts table (migration 00033).

package model

import "encoding/json"

// RunArtifactKind is one run-artifact row's plane.
type RunArtifactKind string

// The normative kinds (run_artifacts.kind CHECK set). stdout/stderr/error
// carry inline capped TEXT bodies; attachment rows point at the blob
// plane (the same content-addressed store the result attachments use).
const (
	RunArtifactStdout     RunArtifactKind = "stdout"
	RunArtifactStderr     RunArtifactKind = "stderr"
	RunArtifactError      RunArtifactKind = "error"
	RunArtifactAttachment RunArtifactKind = "attachment"
)

// ValidRunArtifactKind reports whether k is in the normative set.
func ValidRunArtifactKind(k string) bool {
	switch RunArtifactKind(k) {
	case RunArtifactStdout, RunArtifactStderr, RunArtifactError, RunArtifactAttachment:
		return true
	}
	return false
}

// RunArtifactSource is a row's provenance lane.
type RunArtifactSource string

// The provenance set (run_artifacts.source CHECK): a *-globals.json file
// in an uploaded results batch, the API route, or the testo CLI.
const (
	RunArtifactSourceIngested RunArtifactSource = "ingested"
	RunArtifactSourceAPI      RunArtifactSource = "api"
	RunArtifactSourceCLI      RunArtifactSource = "cli"
)

// RunArtifactMeta carries the structured fidelity fields the allure3
// globals reader defines (environment-level failures, expected/actual
// diffs) — kept whole instead of flattening them into the body.
type RunArtifactMeta struct {
	Environment string `json:"environment,omitempty"`
	Expected    string `json:"expected,omitempty"`
	Actual      string `json:"actual,omitempty"`
}

// RunArtifactInput is one artifact write (the API route's body, the CLI
// flags, and the globals-file entries all normalize to this).
type RunArtifactInput struct {
	Kind        RunArtifactKind `json:"kind"`
	Name        string          `json:"name,omitempty"`
	Mime        string          `json:"mime,omitempty"`
	Content     string          `json:"content,omitempty"`     // inline body (stdout/stderr/error)
	Bytes       []byte          `json:"-"`                     // attachment bytes (multipart/ingest lane)
	Message     string          `json:"message,omitempty"`     // error kind: the headline (Name defaults to it)
	Trace       string          `json:"trace,omitempty"`       // error kind
	Expected    string          `json:"expected,omitempty"`    // error kind (diff fidelity)
	Actual      string          `json:"actual,omitempty"`      // error kind
	Environment string          `json:"environment,omitempty"` // the allure3 globals environment tag
	SourceFile  string          `json:"sourceFile,omitempty"`  // ingested attachments: the results-dir filename
}

// RunArtifactView is one row on every read surface (listing previews and
// the detail envelope's globals section). Body is the CAPPED preview —
// the full body serves from the artifact endpoint.
type RunArtifactView struct {
	ID          string          `json:"id"`
	Kind        RunArtifactKind `json:"kind"`
	Name        string          `json:"name"`
	Mime        string          `json:"mime,omitempty"`
	Size        int64           `json:"size"`
	Hash        string          `json:"hash,omitempty"`
	Pending     bool            `json:"pending,omitempty"` // attachment whose bytes have not landed yet
	Missed      bool            `json:"missed,omitempty"`  // attachment whose blob is gone from storage
	Body        string          `json:"body,omitempty"`    // capped preview (text kinds; empty for attachments)
	Truncated   bool            `json:"truncated,omitempty"`
	Environment string          `json:"environment,omitempty"`
	Source      string          `json:"source"`
	CreatedAt   int64           `json:"createdAt"`
}

// RunGlobalsSection is the run detail/summary envelopes' globals block:
// per-kind counts plus capped previews of every row.
type RunGlobalsSection struct {
	Counts struct {
		Errors      int64 `json:"errors"`
		Attachments int64 `json:"attachments"`
		Stdout      int64 `json:"stdout"`
		Stderr      int64 `json:"stderr"`
		Total       int64 `json:"total"`
	} `json:"counts"`
	Artifacts []RunArtifactView `json:"artifacts"`
}

// MetaJSON decodes a row's meta_json column (tolerant: bad JSON reads as
// zero-value — the meta is fidelity, never load-bearing).
func MetaJSON(raw string) RunArtifactMeta {
	var m RunArtifactMeta
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &m)
	}
	return m
}

// MarshalMeta encodes the meta fields for the meta_json column.
func MarshalMeta(m RunArtifactMeta) string {
	if m == (RunArtifactMeta{}) {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}
