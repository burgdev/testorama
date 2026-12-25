// api.go — the TUI's read layer: thin typed fetches over the shared
// apiclient transport (one client, zero duplicated wire logic — the same
// client every CLI lane uses). Every fetch goes through the public v1
// API; the TUI never touches the database.
package tui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
)

// fetcher reads one project's dashboard documents.
type fetcher struct {
	cl      *apiclient.Client
	project string
	limit   int
}

// StorageUsage is the admin usage API's project-scope document
// (add-storage-analytics-retention A7/A8) — the TUI card's read model.
// Per-project DB bytes are row-proportional ESTIMATES (the API labels
// them; so does the card).
type StorageUsage struct {
	Scope           string `json:"scope"`
	BlobBytes       int64  `json:"blob_bytes"`
	PinnedBlobBytes int64  `json:"pinned_blob_bytes"`
	DBBytes         int64  `json:"db_bytes"`
	DBBytesEstimate bool   `json:"db_bytes_estimate"`
	DBBytesMethod   string `json:"db_bytes_method"`
	ResultRows      int64  `json:"result_rows"`
	AttachmentCount int64  `json:"attachment_count"`
	Quota           *struct {
		Bytes       int64    `json:"bytes"`
		Used        int64    `json:"used"`
		Pct         *float64 `json:"pct"`
		OverSoft    bool     `json:"over_soft"`
		Unreachable bool     `json:"quota_unreachable"`
	} `json:"quota"`
	Retention struct {
		AttachmentsLargeDays int  `json:"attachments_large_days"`
		AttachmentsDays      int  `json:"attachments_days"`
		RawPassedDays        int  `json:"raw_passed_days"`
		RawFailedDays        int  `json:"raw_failed_days"`
		ResultGraceDays      int  `json:"result_grace_days"`
		TestRunDays          int  `json:"testrun_days"`
		AccessGraceDays      int  `json:"access_grace_days"` // the delete grace's rung (0 = off)
		Override             bool `json:"override"`
	} `json:"retention"`
	NextSweep *struct {
		At       string `json:"at"`
		Anchor   string `json:"anchor"`
		Estimate bool   `json:"estimate"`
	} `json:"next_sweep"`
}

// storageUsage fetches the current project's storage card from the
// admin usage API (scope=project). The TUI key may lack usage:read —
// the error rides the card as guidance, not a crash.
func (f *fetcher) storageUsage(ctx context.Context) (*StorageUsage, error) {
	q := url.Values{}
	q.Set("scope", "project")
	q.Set("project", f.project)
	var doc struct {
		Data StorageUsage `json:"data"`
	}
	if err := f.cl.Call(ctx, "GET", "/api/v1/admin/usage?"+q.Encode(), "", nil, &doc, nil); err != nil {
		return nil, err
	}
	return &doc.Data, nil
}

func newFetcher(cl *apiclient.Client, project string, limit int) *fetcher {
	if limit < 1 {
		limit = 50
	}
	return &fetcher{cl: cl, project: project, limit: limit}
}

// path builds /api/v1/projects/{project}/<suffix> with query params.
func (f *fetcher) path(suffix string, q url.Values) string {
	p := "/api/v1/projects/" + url.PathEscape(f.project) + suffix
	if enc := q.Encode(); enc != "" {
		p += "?" + enc
	}
	return p
}

// listRuns fetches the most recent testruns (newest first).
func (f *fetcher) listRuns(ctx context.Context) ([]RunRow, int64, error) {
	q := url.Values{}
	q.Set("limit", fmt.Sprintf("%d", f.limit))
	q.Set("order", "created:desc")
	var doc runListDoc
	if err := f.cl.Call(ctx, "GET", f.path("/testruns", q), "", nil, &doc, nil); err != nil {
		return nil, 0, err
	}
	return doc.Data, doc.Page.Total, nil
}

// runDetail fetches one testrun's detail document (row + properties +
// executor provenance + reportRef).
func (f *fetcher) runDetail(ctx context.Context, id string) (RunDetail, error) {
	var doc detailDoc
	if err := f.cl.Call(ctx, "GET", f.path("/testruns/"+url.PathEscape(id), nil), "", nil, &doc, nil); err != nil {
		return RunDetail{}, err
	}
	doc.Data.Globals = doc.Globals // the envelope's globals key (add-run-artifacts)
	return doc.Data, nil
}

// downloadRunArtifact fetches one run-level global's full body (inline
// text for stdout/stderr/error, the blob for attachments — add-run-
// artifacts; the endpoint applies the attachment serving policy).
func (f *fetcher) downloadRunArtifact(ctx context.Context, runID, artifactID string) ([]byte, error) {
	return f.cl.CallBytesRaw(ctx, "GET",
		f.path("/testruns/"+url.PathEscape(runID)+"/artifacts/"+url.PathEscape(artifactID), nil),
		"", nil, nil, true, nil)
}

// runFailures fetches a run's failing results (failed or broken — the
// verdict's fail set) newest-first by insertion; a pass-rate dashboard's
// drill-down starts at what broke.
func (f *fetcher) runFailures(ctx context.Context, id string) ([]ResultRow, int64, error) {
	return f.listResults(ctx, id, "status==failed,status==broken", 200)
}

// listResults fetches a run's results, optionally filtered server-side
// (RSQL), newest-first by insertion; offset pages past the first 500
// (the TUI's cursor-near-end continuation).
func (f *fetcher) listResults(ctx context.Context, id, filter string, limit int) ([]ResultRow, int64, error) {
	return f.listResultsOffset(ctx, id, filter, limit, 0)
}

// listResultsOffset is listResults at an explicit page offset.
func (f *fetcher) listResultsOffset(ctx context.Context, id, filter string, limit, offset int) ([]ResultRow, int64, error) {
	q := url.Values{}
	if filter != "" {
		q.Set("filter", filter)
	}
	q.Set("limit", fmt.Sprintf("%d", limit))
	if offset > 0 {
		q.Set("offset", fmt.Sprintf("%d", offset))
	}
	var doc resultListDoc
	if err := f.cl.Call(ctx, "GET", f.path("/testruns/"+url.PathEscape(id)+"/results", q), "", nil, &doc, nil); err != nil {
		return nil, 0, err
	}
	return doc.Data, doc.Page.Total, nil
}

// listProjects fetches every project (the picker's rows).
func (f *fetcher) listProjects(ctx context.Context) ([]ProjectRow, error) {
	var doc projectListDoc
	if err := f.cl.Call(ctx, "GET", "/api/v1/projects", "", nil, &doc, nil); err != nil {
		return nil, err
	}
	return doc.Data, nil
}

// listCases fetches the project's stable testcases.
func (f *fetcher) listCases(ctx context.Context) ([]CaseRow, int64, error) {
	q := url.Values{}
	q.Set("limit", fmt.Sprintf("%d", f.limit))
	var doc caseListDoc
	if err := f.cl.Call(ctx, "GET", f.path("/testcases", q), "", nil, &doc, nil); err != nil {
		return nil, 0, err
	}
	return doc.Data, doc.Page.Total, nil
}

// caseHistory fetches one case's cross-run history (newest first).
func (f *fetcher) caseHistory(ctx context.Context, caseID string) ([]HistoryRow, int64, error) {
	q := url.Values{}
	q.Set("limit", fmt.Sprintf("%d", f.limit))
	var doc historyListDoc
	if err := f.cl.Call(ctx, "GET", f.path("/testcases/"+url.PathEscape(caseID)+"/results", q), "", nil, &doc, nil); err != nil {
		return nil, 0, err
	}
	return doc.Data, doc.Page.Total, nil
}

// resultDetailPath is the canonical per-result document endpoint
// under the public v1 API (add-offline-report task 1):
// /api/v1/projects/{p}/testruns/{run}/results/{rid}/document, with
// …/attachments/{hash} its sibling (attachmentPath below). The
// document is byte-identical to the
// report mount's data/test-results/{rid}.json (the parser does NOT
// reshape), but the API plane is OUR surface — the TUI stops borrowing
// the viewer mount (the user's law: no awesome dependency), rides the
// middleware's scope/project checks, and gains the shared ETag →
// If-None-Match 304. The attachments route is RESULT-scoped: the
// server enforces the (result, hash) pairing, so every path needs the
// result id, not just the run. Both are fetcher methods because they
// prefix the project (f.path).
func (f *fetcher) resultDetailPath(runID, resultID string) string {
	return f.path("/testruns/"+url.PathEscape(runID)+"/results/"+
		url.PathEscape(resultID)+"/document", nil)
}

// attachmentPath is the result-scoped attachment stream path — the
// API sibling of the mount's data/attachments/{hash} (same bytes, same
// content-type allowlist; the pairing check lives server-side).
func (f *fetcher) attachmentPath(runID, resultID, hash string) string {
	return f.path("/testruns/"+url.PathEscape(runID)+"/results/"+
		url.PathEscape(resultID)+"/attachments/"+url.PathEscape(hash), nil)
}

// resultDetail fetches the synthesized per-result document (byte-
// identical to what the embedded viewer renders: steps tree, stage
// groups, parameters, error block, history strip).
func (f *fetcher) resultDetail(ctx context.Context, runID, resultID string) (resultDetailDoc, error) {
	var doc resultDetailDoc
	if err := f.cl.Call(ctx, "GET", f.resultDetailPath(runID, resultID), "", nil, &doc, nil); err != nil {
		return resultDetailDoc{}, err
	}
	return doc, nil
}

// downloadAttachment fetches one attachment's bytes (the result-scoped
// API route: hash must be linked to resultID).
func (f *fetcher) downloadAttachment(ctx context.Context, runID, resultID, hash string) ([]byte, error) {
	return f.cl.CallBytesRaw(ctx, "GET", f.attachmentPath(runID, resultID, hash), "", nil, nil, true, nil)
}

// --- small human formatting helpers (local twins of the CLI's
// unexported helpers in internal/commands/full) -------------------------

// fmtAgo renders epoch-ms timestamps as short relative ages.
func fmtAgo(ms int64) string {
	if ms <= 0 {
		return "—"
	}
	d := time.Since(time.UnixMilli(ms))
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	}
}

// fmtDur renders milliseconds for humans (1.2s, 3m05s).
func fmtDur(ms int64) string {
	if ms <= 0 {
		return "—"
	}
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	d := time.Duration(ms) * time.Millisecond
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%dm%02ds", int(d.Minutes()), int(d.Seconds())%60)
}

// runDuration derives one run's wall duration: ended−started when the
// run recorded both, falling back through finished, and a live tick for
// in-progress runs (the dashboard's live runs age visibly).
func runDuration(r RunRow, now time.Time) int64 {
	end := r.EndedAt
	if end <= 0 {
		end = r.FinishedAt
	}
	start := r.StartedAt
	if start <= 0 {
		start = r.CreatedAt
	}
	if end > 0 && start > 0 {
		return end - start
	}
	if start > 0 && r.Lifecycle == "live" {
		return now.UnixMilli() - start
	}
	return 0
}

// sanitizeText strips terminal control sequences and non-printable
// control characters from an UNTRUSTED server string before it enters
// the render path (run-5 rider: terminal escape injection). Server
// strings — testrun titles, external refs, step names, failure messages,
// attachment names — are uploader-controlled; rendered verbatim they
// could emit CSI/OSC sequences into the bubbletea frame (cursor moves,
// clipboard writes via OSC 52, screen clears) that the standard renderer
// writes to stdout raw. Whole sequences are consumed (an OSC body's
// printable payload never reaches the output either — only its visible
// text does), C0 (except the frame's own \n separators, which this
// helper never sees), DEL and UTF-8 C1 bytes are dropped. This runs at
// the render boundary: truncateRunes/padRunes gate every table cell and
// pane line, so styling (lipgloss's own SGR) is applied AFTER, never
// before.
func sanitizeText(s string) string {
	// Fast path: no control byte of any class (C0, DEL, or a UTF-8 C1
	// lead pair) — the common case for well-formed server text.
	clean := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c == 0x7f || (c == 0xc2 && i+1 < len(s) && s[i+1] >= 0x80 && s[i+1] <= 0x9f) {
			clean = false
			break
		}
	}
	if clean {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == 0x1b: // ESC — consume the whole sequence
			i = skipEscape(s, i+1)
		case c < 0x20 || c == 0x7f: // other C0/DEL — strip
			i++
		case c == 0xc2 && i+1 < len(s) && s[i+1] >= 0x80 && s[i+1] <= 0x9f: // C1 (UTF-8)
			i += 2
		default:
			b.WriteByte(c)
			i++
		}
	}
	return b.String()
}

// skipEscape returns the index just past the escape sequence whose
// introducer ESC was at s[esc-1] (i.e. esc points at the byte after
// ESC). Malformed/dangling introducers consume what is there — never
// more than the sequence shape allows.
func skipEscape(s string, i int) int {
	if i >= len(s) {
		return i
	}
	switch c := s[i]; c {
	case '[': // CSI: params/intermediates then a final 0x40-0x7E
		i++
		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x3f {
			i++
		}
		if i < len(s) && s[i] >= 0x40 && s[i] <= 0x7e {
			i++
		}
		return i
	case ']': // OSC: BEL or ST (ESC \) terminated
		i++
		for i < len(s) {
			if s[i] == 0x07 {
				return i + 1
			}
			if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			i++
		}
		return i
	case 'P', 'X', '^', '_': // DCS/SOS/PM/APC: ST terminated
		i++
		for i < len(s) {
			if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '\\' {
				return i + 2
			}
			i++
		}
		return i
	default: // ESC + intermediates (0x20–0x2F, e.g. the charset "ESC ( ") + one final byte
		i++
		for i < len(s) && s[i] >= 0x20 && s[i] <= 0x2f {
			i++
		}
		if i < len(s) {
			i++
		}
		return i
	}
}

// truncateRunes shortens s to at most n cells (rune-safe), appending an
// ellipsis when it cut. Width n counts the ellipsis. Input is sanitized
// first (run-5): untrusted server strings may not carry escape
// sequences into the frame, whatever the caller forgot.
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	s = sanitizeText(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}

// padRunes pads s with spaces to exactly n cells (truncating longer
// strings) so table cells never shift their columns. Sanitized at entry
// (same law as truncateRunes — cells are the table's output buffer).
func padRunes(s string, n int) string {
	s = sanitizeText(s)
	r := []rune(s)
	if len(r) > n {
		r = []rune(truncateRunes(s, n))
	}
	for len(r) < n {
		r = append(r, ' ')
	}
	return string(r)
}

// countsCell renders counters as one compact cell (passed/failed/broken/
// skipped/total — the CLI's table shape).
func countsCell(c Counts) string {
	return fmt.Sprintf("%d/%d/%d/%d/%d", c.Passed, c.Failed, c.Broken, c.Skipped, c.Total)
}

// resultsTree fetches one level of the grouped results tree (group_by =
// suite | behaviors | package | file | any label key; ?node= expands one
// group lazily — the API's one-level contract).
func (f *fetcher) resultsTree(ctx context.Context, runID, groupBy, node string) (TreeResult, error) {
	q := url.Values{}
	q.Set("group_by", groupBy)
	if node != "" {
		q.Set("node", node)
	}
	var doc struct {
		Data TreeResult `json:"data"`
	}
	if err := f.cl.Call(ctx, "GET",
		f.path("/testruns/"+url.PathEscape(runID)+"/results/tree", q), "", nil, &doc, nil); err != nil {
		return TreeResult{}, err
	}
	return doc.Data, nil
}

// listGroupings fetches the settings-derived grouping tabs (GET
// /results/groupings — the same list the web's hierarchy tabs come
// from). Older servers predate the route: the caller falls back to the
// canonical vocabulary, so a 404 here is an expected shape, not a
// failure worth an error pane.
func (f *fetcher) listGroupings(ctx context.Context) ([]GroupingTab, error) {
	var doc struct {
		Data []GroupingTab `json:"data"`
	}
	if err := f.cl.Call(ctx, "GET", f.path("/results/groupings", nil), "", nil, &doc, nil); err != nil {
		return nil, err
	}
	return doc.Data, nil
}

// reportSettings fetches the project's report view settings — the
// grouped mode's DEFAULT grouping (the web's default tab), never a
// client-side hardcoded 'suite'.
func (f *fetcher) reportSettings(ctx context.Context) (ReportSettings, error) {
	var doc struct {
		Data ReportSettings `json:"data"`
	}
	if err := f.cl.Call(ctx, "GET", f.path("/report/settings", nil), "", nil, &doc, nil); err != nil {
		return ReportSettings{}, err
	}
	return doc.Data, nil
}

// setReportSettings writes the project's default grouping (PUT
// /report/settings — the settings screen's one project-plane write;
// admin-gated servers refuse with 403, shown as the row's error).
func (f *fetcher) setReportSettings(ctx context.Context, defaultGroupBy string) (ReportSettings, error) {
	body := fmt.Sprintf(`{"defaultGroupBy":%q}`, defaultGroupBy)
	var doc struct {
		Data ReportSettings `json:"data"`
	}
	if err := f.cl.Call(ctx, "PUT", f.path("/report/settings", nil), "application/json",
		strings.NewReader(body), &doc, nil); err != nil {
		return ReportSettings{}, err
	}
	return doc.Data, nil
}

// healthCheck reads the server's liveness (GET /healthz — the Global
// Runtime row; not under /api/v1 but public).
func (f *fetcher) healthCheck(ctx context.Context) (string, error) {
	var out struct {
		Status string `json:"status"`
		DB     string `json:"db"`
	}
	if err := f.cl.Call(ctx, "GET", "/healthz", "", nil, &out, nil); err != nil {
		return "", err
	}
	if out.DB != "" && out.DB != "ok" {
		return out.Status + " (db " + out.DB + ")", nil
	}
	return out.Status, nil
}

// tusUpload streams one attachment's bytes through the tus
// creation-with-upload endpoint (the EDIT round-trip's write path,
// 4.1): the promoted blob lands as a NEW attachment on the run — the
// original never mutates (content-addressed store). The plane serves
// LIVE runs only (a finished testrun is immutable by law) — the 4xx
// answer surfaces verbatim.
func (f *fetcher) tusUpload(ctx context.Context, runID, filename, mime string, body []byte) error {
	sum := sha256.Sum256(body)
	meta := "filename " + base64.StdEncoding.EncodeToString([]byte(filename))
	if mime != "" {
		meta += ",mime " + base64.StdEncoding.EncodeToString([]byte(mime))
	}
	meta += ",sha256 " + base64.StdEncoding.EncodeToString(sum[:])
	hdr := map[string]string{
		"Tus-Resumable":   "1.0.0",
		"Upload-Length":   fmt.Sprintf("%d", len(body)),
		"Upload-Offset":   "0",
		"Upload-Metadata": meta,
	}
	_, _, err := f.cl.CallRawStatus(ctx, "POST",
		f.path("/testruns/"+url.PathEscape(runID)+"/attachments/upload", nil),
		"application/offset+octet-stream", bytes.NewReader(body), hdr)
	return err
}
