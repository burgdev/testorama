// wire.go — the TUI's local wire views over the public v1 API. The TUI is
// a pure API client (NO direct DB access — it works against any reachable
// server), so like internal/commands/full it keeps its own decoders of
// the API documents. The counts type carries the verdict split
// (knownFails/newFails, add-run-verdict-known-fails) the list renders.
package tui

import (
	"encoding/json"
	"strings"
)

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
// RunRow is one row of the runs list (the wire shape of
// query.TestRunItem — the fields the TUI renders).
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
	// Upload lease (openspec add-upload-lease): the server-derived
	// in-flight flag + its raw stamp — a live run with a warm lease
	// renders `uploading`, not `live`.
	Uploading        bool  `json:"uploading,omitempty"`
	LeaseRefreshedAt int64 `json:"leaseRefreshedAt,omitempty"`
	// KnownFailsResolvedSince is the live badge: fails whose defects
	// closed after the finish snapshot (read-time, never stored).
	KnownFailsResolvedSince int64 `json:"knownFailsResolvedSince,omitempty"`
}

// LifeWord is the lifecycle word the TUI renders: `uploading` for a
// live run under a warm lease (the handshake's positive signal — the
// owner's "I am still uploading" made visible), the raw lifecycle
// otherwise.
func (r RunRow) LifeWord() string {
	if r.Uploading && r.Lifecycle == "live" {
		return "uploading"
	}
	return r.Lifecycle
}

// Name is the display name: title, else external ref, else id. Every
// branch is a SERVER string (uploader-controlled) sanitized at the
// boundary (run-5: terminal escape injection — titles/refs render into
// the runs table and pane headers; the raw value never reaches the
// output buffer).
func (r RunRow) Name() string {
	if r.Title != "" {
		return sanitizeText(r.Title)
	}
	if r.ExternalRef != "" {
		return sanitizeText(r.ExternalRef)
	}
	return sanitizeText(r.ID)
}

// shortRunID renders the run short-id display form (DESIGN.md law,
// add-run-identity-labels — the Go twin of the web's runIdentity.ts
// shortRunId): RUN- + the LAST 7 chars of the ULID body, uppercase
// (`run_01M6VZA2NM02VB4BP69STV7QT7` → `RUN-STV7QT7`). The leading body
// chars are a timestamp concurrent runs share, so a prefix cut is
// ambiguous exactly when many tests run at once — the entropy suffix
// is the distinguishing part, so the short form keeps it. Non-run ids
// and short bodies pass through unchanged. Display-only (same-titled
// runs stay distinguishable, audit T2); no lookup by short id ever
// happens — the full id stays the key everywhere. Sanitized like every
// rendered server string (run-5).
func shortRunID(id string) string {
	if id == "" {
		return ""
	}
	if len(id) <= 4 || !strings.EqualFold(id[:4], "run_") {
		return sanitizeText(id)
	}
	body := id[4:]
	if len(body) < 7 {
		return sanitizeText(id)
	}
	return sanitizeText("RUN-" + strings.ToUpper(body[len(body)-7:]))
}

// verdictWord maps a wire verdict to its display word. Only
// no-results differs today (fix-honest-verdicts, audit C1): the wire's
// hyphenated value reads "no results" on every surface — the same
// word the web's StatusLabel renders.
func verdictWord(v string) string {
	if v == "no-results" {
		return "no results"
	}
	return v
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
	// Globals is the run's run-level artifacts section (add-run-artifacts:
	// global errors + global attachments + stdout/stderr captures) — nil
	// when the run carries none.
	Globals *RunGlobalsSection `json:"-"`
}

// detailDoc is the detail envelope ({"data": {…}, "globals": {…}}).
type detailDoc struct {
	Data    RunDetail          `json:"data"`
	Globals *RunGlobalsSection `json:"globals"`
}

// RunArtifactView is one run-level global row (the server's shape).
type RunArtifactView struct {
	ID          string `json:"id"`
	Kind        string `json:"kind"`
	Name        string `json:"name"`
	Mime        string `json:"mime,omitempty"`
	Size        int64  `json:"size"`
	Hash        string `json:"hash,omitempty"`
	Pending     bool   `json:"pending,omitempty"`
	Missed      bool   `json:"missed,omitempty"`
	Body        string `json:"body,omitempty"`
	Truncated   bool   `json:"truncated,omitempty"`
	Environment string `json:"environment,omitempty"`
	Source      string `json:"source"`
	CreatedAt   int64  `json:"createdAt"`
}

// RunGlobalsSection is the globals fold's data: per-kind counts + rows.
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

// ResultRow is one result row of a testrun's results document.
type ResultRow struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	Status    string `json:"status"`
	Duration  int64  `json:"duration"`
	Flaky     bool   `json:"flaky"`
	Message   string `json:"message"`
	RetryOf   string `json:"retryOf,omitempty"`
	CreatedAt int64  `json:"createdAt"`
}

// resultListDoc is the results envelope.
type resultListDoc struct {
	Data []ResultRow `json:"data"`
	Page struct {
		Total int64 `json:"total"`
	} `json:"page"`
}

// ProjectRow is one row of GET /api/v1/projects (the wizard's picker
// and :projects re-root the session from this list).
type ProjectRow struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	TestRuns    int64  `json:"testruns"`
	LastTestRun int64  `json:"lastTestRunAt,omitempty"`
}

type projectListDoc struct {
	Data []ProjectRow `json:"data"`
}

// CaseRow is one row of the testcases list document (a stable case with
// cross-run aggregates).
type CaseRow struct {
	ID            string  `json:"id"`
	StableKey     string  `json:"stableKey"`
	Name          string  `json:"name"`
	FullName      string  `json:"fullName"`
	FirstSeen     int64   `json:"firstSeen"`
	CurrentStatus string  `json:"currentStatus"`
	LastSeen      int64   `json:"lastSeen"`
	Runs          int64   `json:"runs"`
	Flaky         bool    `json:"flaky"`
	FlakyPct      float64 `json:"flakyPct"`
	Muted         bool    `json:"muted"`
	P50           int64   `json:"durationP50"`
	P95           int64   `json:"durationP95"`
}

// Label returns the display name: full name, else name, else id
// (sanitized — run-5: server strings never render escape sequences).
func (c CaseRow) Label() string {
	if c.FullName != "" {
		return sanitizeText(c.FullName)
	}
	if c.Name != "" {
		return sanitizeText(c.Name)
	}
	return sanitizeText(c.ID)
}

type caseListDoc struct {
	Data []CaseRow `json:"data"`
	Page struct {
		Total int64 `json:"total"`
	} `json:"page"`
}

// HistoryRow is one row of a testcase's history (GET …/testcases/{id}/
// results): one result with its testrun context.
type HistoryRow struct {
	ResultRow
	TestRun struct {
		ID          string `json:"id"`
		ExternalRef string `json:"externalRef"`
		Title       string `json:"title"`
		Lifecycle   string `json:"lifecycle"`
		Verdict     string `json:"verdict"`
		CreatedAt   int64  `json:"createdAt"`
	} `json:"testrun"`
}

// RunLabel is the owning testrun's display name (sanitized — run-5:
// server strings never render escape sequences).
func (h HistoryRow) RunLabel() string {
	if h.TestRun.Title != "" {
		return sanitizeText(h.TestRun.Title)
	}
	if h.TestRun.ExternalRef != "" {
		return sanitizeText(h.TestRun.ExternalRef)
	}
	return sanitizeText(h.TestRun.ID)
}

type historyListDoc struct {
	Data []HistoryRow `json:"data"`
	Page struct {
		Total int64 `json:"total"`
	} `json:"page"`
}

// --- result detail (the canonical per-result document API — GET
// /api/v1/projects/{p}/testruns/{run}/results/{rid}/document; the same
// bytes the report mount serves at data/test-results/{rid}.json and the
// embedded viewer renders, fetched by the TUI through the API plane
// with its bearer key — add-offline-report task 2; the parser does NOT
// reshape) -------------------------------

type paramPair struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// attMeta is one attachment link: the blob hash (id), name, mime, size,
// and the honest missed flag (a pruned blob never fabricates bytes).
type attMeta struct {
	Missed        bool   `json:"missed"`
	ID            string `json:"id"` // blob hash — the download key
	OriginalName  string `json:"originalFileName"`
	Name          string `json:"name"`
	Ext           string `json:"ext"`
	ContentType   string `json:"contentType"`
	ContentLength int64  `json:"contentLength"`
}

// DisplayName resolves the attachment's file name (sanitized — run-5:
// the attachment tree renders this string into the frame).
func (a attMeta) DisplayName() string {
	if a.OriginalName != "" {
		return sanitizeText(a.OriginalName)
	}
	return sanitizeText(a.Name)
}

// attLink is the top-level attachments entry ({used, link: {…}}).
type attLink struct {
	Used bool    `json:"used"`
	Link attMeta `json:"link"`
}

// histEntry is one prior verdict of the case (history strip) or one
// retry attempt.
type histEntry struct {
	ID        string `json:"id"` // owning testrun id
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
	Duration  int64  `json:"duration"`
	Retry     bool   `json:"retry"`
}

// stepNode is one steps-tree node. Attachment children arrive as nodes
// whose link is set (the synthesizer folds them in as children); step
// timing keys ride the wire when the synthesizer carries them — the
// decoder accepts them and the tree renders whatever is present.
type stepNode struct {
	Name       string      `json:"name"`
	Status     string      `json:"status"`
	Duration   int64       `json:"duration"`
	StartMs    int64       `json:"start"`
	StopMs     int64       `json:"stop"`
	Steps      []stepNode  `json:"steps"`
	Link       *attMeta    `json:"link"` // set on attachment child nodes
	Parameters []paramPair `json:"parameters"`
}

// IsAttachment reports whether this node is a folded-in attachment.
func (s stepNode) IsAttachment() bool { return s.Link != nil }

// resultDetailDoc is the synthesized per-result document.
type resultDetailDoc struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
	Status   string `json:"status"`
	StartMs  int64  `json:"start"`
	StopMs   int64  `json:"stop"`
	Duration int64  `json:"duration"`
	Flaky    bool   `json:"flaky"`
	IsRetry  bool   `json:"isRetry"`

	Parameters []paramPair `json:"parameters"`
	Steps      []stepNode  `json:"steps"`    // TEST BODY group
	Setup      []stepNode  `json:"setup"`    // SET UP group (before stages)
	Teardown   []stepNode  `json:"teardown"` // TEAR DOWN group (after stages)
	Error      struct {
		Message string `json:"message"`
		Trace   string `json:"trace"`
	} `json:"error"`
	Attachments []attLink   `json:"attachments"`
	History     []histEntry `json:"history"`
	Retries     []histEntry `json:"retries"`
	Labels      []struct {  //nolint:revive
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"labels"`
	TestCase struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		FullName string `json:"fullName"`
	} `json:"testCase"`
}

// --- results tree (GET /testruns/{id}/results/tree — the grouped mode)
// ---------------------------------------------------------------------------

// TreeNode is one child of a tree response: a group node (aggregated
// counters over its subtree, children fetchable lazily via ?node=<path>)
// or a result leaf.
type TreeNode struct {
	Type       string     `json:"type"` // "group" | "result"
	Key        string     `json:"key"`
	Name       string     `json:"name"`
	Path       string     `json:"path"`
	Counters   Counts     `json:"counters"`
	Expandable bool       `json:"expandable"`
	Result     *ResultRow `json:"result,omitempty"` // type=result only
}

// TreeResult is one node's children (one level, lazily expanded).
type TreeResult struct {
	GroupBy       string     `json:"groupBy"`
	Levels        []string   `json:"levels"`
	Node          string     `json:"node"`
	NodeName      string     `json:"nodeName,omitempty"`
	Children      []TreeNode `json:"children"`
	Truncated     bool       `json:"truncated"`
	TotalChildren int        `json:"totalChildren"`
	Results       int64      `json:"results"`
}

// GroupingTab is one settings-derived grouping the report/tree surfaces
// offer (GET /results/groupings: key = the tree API's group_by token,
// label = the display name — the SAME settings-derived list the web
// renders its hierarchy tabs from; never a client-side hardcoded array).
type GroupingTab struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// ReportSettings is the project's report view settings (GET
// /report/settings) — the TUI reads one field: DefaultGroupBy, the
// grouping the grouped mode opens with (the web's default tab).
type ReportSettings struct {
	ProjectID      string `json:"projectId"`
	DefaultGroupBy string `json:"defaultGroupBy"`
}

// --- dashboards (GET /dashboards + POST /dashboards/data — 4.4) ---------------

// GridPos is one widget's grid slot (the builder's layout; the TUI
// renders the list order).
type GridPos struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// DashWidget is one widget of a board document.
type DashWidget struct {
	ID    string         `json:"id"`
	Type  string         `json:"type"` // kpi | verdict-trend | counts-bar | verdict-pie | metric-line | quality-stack
	Title string         `json:"title"`
	Query map[string]any `json:"query"`
}

// DashBoard is one dashboard (personal or project).
type DashBoard struct {
	ID        string `json:"id"`
	ProjectID string `json:"projectId"`
	Name      string `json:"name"`
	Scope     string `json:"scope"`
	Position  int    `json:"position"`
	Doc       struct {
		Version int          `json:"version"`
		Name    string       `json:"name"`
		Widgets []DashWidget `json:"widgets"`
	} `json:"doc"`
}

// dashListDoc is the board list envelope.
type dashListDoc struct {
	Data []DashBoard `json:"data"`
}

// WidgetDataQuery is one batched widget-data query.
type WidgetDataQuery struct {
	Ref   string         `json:"ref"`
	Type  string         `json:"type"`
	Query map[string]any `json:"query"`
}

// widgetDataBody is the POST /dashboards/data body.
type widgetDataBody struct {
	Queries []WidgetDataQuery `json:"queries"`
}

// WidgetDataResult is one query's outcome (Data is type-shaped raw).
type WidgetDataResult struct {
	Ref   string          `json:"ref"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// TrendPoint is one run of a trend series.
type TrendPoint struct {
	TestRunID string `json:"testrunId"`
	Title     string `json:"title,omitempty"`
	CreatedAt int64  `json:"createdAt"`
	Counts    Counts `json:"counts"`
}

// KpiData is one kpi tile's answer — the server's KpiValue shape
// (dashboards.go): unit ratio | count. ratio renders as a percent,
// count as a rounded integer (the web's kpiDisplay law).
type KpiData struct {
	Kpi       string  `json:"kpi"`
	Value     float64 `json:"value"`
	Unit      string  `json:"unit"` // ratio | count
	TestRunID string  `json:"testrunId"`
	CreatedAt int64   `json:"createdAt"`
}
