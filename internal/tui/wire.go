// wire.go — the TUI's local wire views over the public v1 API. The TUI is
// a pure API client (NO direct DB access — it works against any reachable
// server), so like internal/commands/full it keeps its own decoders of
// the API documents. The counts type carries the verdict split
// (knownFails/newFails, add-run-verdict-known-fails) the list renders.
package tui

// Counts mirrors the API counters object including the defect-aware
// verdict split (knownFails = fails linked to open defects at the finish
// snapshot; newFails = unknown fails).
type Counts struct {
	Passed     int64 `json:"passed"`
	Failed     int64 `json:"failed"`
	Broken     int64 `json:"broken"`
	Skipped    int64 `json:"skipped"`
	Unknown    int64 `json:"unknown"`
	Total      int64 `json:"total"`
	Flaky      int64 `json:"flaky"`
	KnownFails int64 `json:"knownFails"`
	NewFails   int64 `json:"newFails"`
}

// Fails returns failed+broken (the verdict's fail set; broken counts as
// a fail — the same law the server derives verdicts with).
func (c Counts) Fails() int64 { return c.Failed + c.Broken }

// RunRow is one row of the testrun list document.
type RunRow struct {
	ID           string `json:"id"`
	ProjectID    string `json:"projectId"`
	ExternalRef  string `json:"externalRef,omitempty"`
	Title        string `json:"title,omitempty"`
	Lifecycle    string `json:"lifecycle"`
	Verdict      string `json:"verdict"`
	FinishReason string `json:"finishReason,omitempty"`
	CreatedAt    int64  `json:"createdAt"`
	StartedAt    int64  `json:"startedAt,omitempty"`
	EndedAt      int64  `json:"endedAt,omitempty"`
	FinishedAt   int64  `json:"finishedAt,omitempty"`
	Counters     Counts `json:"counters"`
	// KnownFailsResolvedSince is the live badge: fails whose defects
	// closed after the finish snapshot (read-time, never stored).
	KnownFailsResolvedSince int64 `json:"knownFailsResolvedSince,omitempty"`
}

// Name is the display name: title, else external ref, else id.
func (r RunRow) Name() string {
	if r.Title != "" {
		return r.Title
	}
	if r.ExternalRef != "" {
		return r.ExternalRef
	}
	return r.ID
}

// runListDoc is the list envelope ({"data": […], "page": {…}}).
type runListDoc struct {
	Data []RunRow `json:"data"`
	Page struct {
		Total int64 `json:"total"`
	} `json:"page"`
}

// ReportRef is the stored executor report link.
type ReportRef struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// RunDetail is the testrun detail document (row + properties + executor
// provenance). The executor context (executor.type, executor.name,
// build.name, build.url, report.url) rides the properties map — the same
// keys executor.json and `testo run` store.
type RunDetail struct {
	RunRow
	Properties map[string]string `json:"properties"`
	ReportRef  *ReportRef        `json:"reportRef"`
}

// detailDoc is the detail envelope ({"data": {…}}).
type detailDoc struct {
	Data RunDetail `json:"data"`
}

// ResultRow is one result row of a testrun's results document.
type ResultRow struct {
	ID       string `json:"id"`
	CaseID   string `json:"caseId"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
	Status   string `json:"status"`
	Duration int64  `json:"duration"`
	Flaky    bool   `json:"flaky"`
	Message  string `json:"message"`
}

// resultListDoc is the results envelope.
type resultListDoc struct {
	Data []ResultRow `json:"data"`
	Page struct {
		Total int64 `json:"total"`
	} `json:"page"`
}
