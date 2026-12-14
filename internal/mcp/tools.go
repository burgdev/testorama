// Package mcp is the `testo mcp` server (openspec add-mcp-server): a stdio
// MCP tool server that exposes Testorama's query, triage, report and
// metrics surfaces to LLM agents as typed tools. It is a THIN WRAPPER over
// the public v1 REST API via internal/apiclient — the same client the CLI
// uses — so there is zero duplicated business logic: every tool call is one
// or two HTTP requests whose JSON answers pass through verbatim (the
// OpenAPI doc doubles as the tool documentation, per the change's design).
//
// AUTH (design decision): the MCP server runs with one API key
// (TESTORAMA_API_KEY, the same key the CLI uses) and forwards it as a
// Bearer token. The SERVER's auth middleware is the enforcement point —
// its resource:action scope model (viewer = read:*, triager adds
// defects/triage/mutes:write, …) decides per call, so a viewer key can
// query but cannot mute: the upstream 403 flows back as an MCP tool error
// carrying the API's own message and guidance. The MCP layer never
// re-implements scope logic.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/apiclient"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

var _ = apiclient.New // stdio env binds *apiclient.Client (satisfies apiClient)

// env carries one tool family's connection state — the MCP-side mirror of
// cmd/testorama's testoEnv (connection flags → client), with the default
// project resolved once and overridable per call. The API client binding
// is transport-shaped (add-mcp-remote): stdio pins ONE client at process
// start; the hosted /mcp endpoint resolves it PER CALL from the request
// context so the /mcp caller's credential rides every request.
type env struct {
	cl          apiClient                           // stdio: the fixed connection surface
	perCall     func(ctx context.Context) apiClient // hosted: the /mcp caller per request (nil = stdio)
	project     string                              // default project (flag/env); "" = every call must pass one
	scanTimeout time.Duration
}

// client resolves the API client for one tool/prompt call. Scope
// enforcement stays in the server's auth middleware either way — this
// only decides WHOSE credential the call carries.
func (e *env) client(ctx context.Context) apiClient {
	if e.perCall != nil {
		return e.perCall(ctx)
	}
	return e.cl
}

// pathOf builds /api/v1/projects/{project}/<suffix> with query params.
func (e *env) pathOf(project, suffix string, q url.Values) string {
	path := "/api/v1/projects/" + url.PathEscape(project) + suffix
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	return path
}

// get fetches path and returns the API's JSON document verbatim.
func (e *env) get(ctx context.Context, path string) ([]byte, error) {
	return e.client(ctx).CallRaw(ctx, "GET", path, "", nil, nil)
}

// projectOf resolves the per-call project argument against the default,
// with the actionable error when neither exists.
func (e *env) projectOf(callProject string) (string, error) {
	if callProject != "" {
		return callProject, nil
	}
	if e.project != "" {
		return e.project, nil
	}
	return "", fmt.Errorf("no project: pass the project argument or set TESTORAMA_PROJECT / --project when starting the MCP server")
}

// result turns an API JSON document into an MCP tool result: the text
// content IS the API's own schema (agents parse what the OpenAPI doc
// documents) and structuredContent carries the same object for clients
// that prefer typed output.
func result(data []byte) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content:           []mcp.Content{mcp.NewTextContent(string(data))},
		StructuredContent: json.RawMessage(data),
	}
}

// apiErrResult renders an upstream/API failure as an MCP tool error the
// agent can read and act on (status, code, guidance included).
func apiErrResult(what string, err error) *mcp.CallToolResult {
	var ae *apiclient.APIError
	if ok := asAPIError(err, &ae); ok {
		return mcp.NewToolResultErrorf("%s failed: %s", what, ae.Error())
	}
	return mcp.NewToolResultErrorf("%s failed: %v", what, err)
}

// asAPIError is errors.As with the apiclient type (kept local so the tool
// bodies stay one-liners).
func asAPIError(err error, target **apiclient.APIError) bool {
	return errors.As(err, target)
}

// --- wire views (typed mirrors for the COMPOSITE tools only; single-
// endpoint tools pass the API's bytes through verbatim) ---------------------

type pageInfo struct {
	Total  int64 `json:"total"`
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

type caseSummary struct {
	ID        string `json:"id"`
	StableKey string `json:"stableKey"`
	KeyKind   string `json:"keyKind"`
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	FirstSeen int64  `json:"firstSeen"`
	LastSeen  int64  `json:"lastSeen"`
	Status    string `json:"currentStatus"`
	Runs      int64  `json:"runs"`
	Flaky     bool   `json:"flaky"`
	Muted     bool   `json:"muted"`
	P50       int64  `json:"durationP50"`
	P95       int64  `json:"durationP95"`
}

type caseList struct {
	Data []caseSummary `json:"data"`
	Page pageInfo      `json:"page"`
}

type resultItem struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	Name      string `json:"name"`
	FullName  string `json:"fullName"`
	Status    string `json:"status"`
	Stage     string `json:"stage"`
	Duration  int64  `json:"duration"`
	StartMs   int64  `json:"startMs"`
	Flaky     bool   `json:"flaky"`
	RetryOf   string `json:"retryOf"`
	Latest    bool   `json:"isLatest"`
	Message   string `json:"message"`
	TestRunID string `json:"testrunId"`
}

type resultList struct {
	Data []resultItem `json:"data"`
	Page pageInfo     `json:"page"`
}

type muteView struct {
	ID        string `json:"id"`
	CaseID    string `json:"caseId"`
	CaseName  string `json:"caseName"`
	Reason    string `json:"reason"`
	Scope     string `json:"scope"`
	Until     int64  `json:"until"`
	CreatedAt int64  `json:"createdAt"`
	CreatedBy string `json:"createdBy"`
	DefectID  string `json:"defectId"`
}

type muteList struct {
	Data []muteView `json:"data"`
	Page pageInfo   `json:"page"`
}

// --- shared argument plumbing ----------------------------------------------

// rsqlValue quotes a value when the RSQL grammar requires it (whitespace or
// any operator/paren character) — same rules the CLI applies.
func rsqlValue(s string) string {
	if s == "" {
		return "''"
	}
	if strings.ContainsAny(s, `"'"(),;=!<>\t `) {
		return "'" + strings.ReplaceAll(s, "'", `\'`) + "'"
	}
	return s
}

// parseWindow accepts a plain Go duration or the N<d/h/w> shorthand people
// (and agents) actually type (e.g. 30d, 7d, 90m, 2w).
func parseWindow(s string) (time.Duration, error) {
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}
	if d, err := time.ParseDuration(s); err == nil {
		return d, nil
	}
	unit := s[len(s)-1]
	n, err := strconv.ParseInt(strings.TrimSpace(s[:len(s)-1]), 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("not a duration: %q (try 30d, 12h, 45m)", s)
	}
	switch unit {
	case 'd':
		return time.Duration(n) * 24 * time.Hour, nil
	case 'w':
		return time.Duration(n) * 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unknown unit %q in %q (d, w, h, m, s)", unit, s)
	}
}

// resolveCase turns a user/agent-supplied name (name, full name, stable key
// or raw id) into the API case via successive RSQL lookups — the same
// resolution ladder the CLI's `triage mute <case>` uses.
func (e *env) resolveCase(ctx context.Context, project, name string) (caseSummary, error) {
	for _, field := range []string{"name", "full_name", "stable_key", "id"} {
		var list caseList
		q := url.Values{}
		q.Set("filter", field+"=="+rsqlValue(name))
		q.Set("limit", "5")
		if err := e.client(ctx).Call(ctx, "GET", e.pathOf(project, "/testcases", q), "", nil, &list, nil); err != nil {
			return caseSummary{}, err
		}
		if len(list.Data) == 1 {
			return list.Data[0], nil
		}
		if len(list.Data) > 1 {
			names := make([]string, 0, len(list.Data))
			for _, c := range list.Data {
				names = append(names, c.FullName)
			}
			return caseSummary{}, fmt.Errorf("%q matches %d cases (%s); use the full name or stable key",
				name, len(list.Data), strings.Join(names, ", "))
		}
	}
	return caseSummary{}, fmt.Errorf("case %q not found in project %q", name, project)
}

// --- tool registration -------------------------------------------------------

// registerTools wires every tool (typed schema + handler) onto s. The tool
// inventory is the change's task list: query family, triage actions,
// report data, metric series.
func registerTools(s *server.MCPServer, e *env) {
	registerQueryTools(s, e)
	registerTriageTools(s, e)
	registerReportTools(s, e)
}

// The shared optional project argument every tool carries (agents with
// multi-project keys target per call; single-project setups leave it to
// the server's default).
func withToolProjectDescription() mcp.PropertyOption {
	return mcp.Description("project id (defaults to the server's TESTORAMA_PROJECT)")
}

func registerQueryTools(s *server.MCPServer, e *env) {
	// list_testruns
	s.AddTool(mcp.NewTool("list_testruns",
		mcp.WithDescription("List test runs, newest first. Returns the API's page shape: "+
			"{data:[testrun], page:{total,limit,offset}} — each testrun carries lifecycle, verdict "+
			"and counters (passed/failed/broken/skipped/total/flaky). Scope: testruns:read."),
		mcp.WithString("filter", mcp.Description(
			"RSQL filter over testrun fields, e.g. verdict==failed, lifecycle==finished, "+
				"title~=%22smoke%22, created=ge=1730000000000 (epoch ms). OR uses commas: "+
				"verdict==failed,verdict==unstable (verdict is the presented vocabulary — "+
				"failed | unstable | passed | no-results, the last meaning a finished run "+
				"that uploaded nothing; known_fails/new_fails are numeric fields)")),
		mcp.WithNumber("limit", mcp.DefaultNumber(20), mcp.Description("page size (default 20)")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q := url.Values{}
		if f := req.GetString("filter", ""); f != "" {
			q.Set("filter", f)
		}
		q.Set("limit", strconv.Itoa(req.GetInt("limit", 20)))
		q.Set("order", "created:desc")
		data, err := e.get(ctx, e.pathOf(project, "/testruns", q))
		if err != nil {
			return apiErrResult("list_testruns", err), nil
		}
		return result(data), nil
	})

	// get_testrun
	s.AddTool(mcp.NewTool("get_testrun",
		mcp.WithDescription("One test run by id: detail (properties, finish reason, report link), "+
			"optionally with its results — failed_only narrows those to failed/broken rows. "+
			"With include_results the answer is a composite {testrun:{data:…}, results:{data:[…], page:…}}. "+
			"Scope: testruns:read."),
		mcp.WithString("id", mcp.Required(), mcp.Description("test run id (from list_testruns)")),
		mcp.WithBoolean("include_results", mcp.DefaultBool(false),
			mcp.Description("also include the run's results")),
		mcp.WithBoolean("failed_only", mcp.DefaultBool(false),
			mcp.Description("with include_results: only failed/broken rows")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		id, err := req.RequireString("id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		detail, err := e.get(ctx, e.pathOf(project, "/testruns/"+url.PathEscape(id), nil))
		if err != nil {
			return apiErrResult("get_testrun", err), nil
		}
		if !req.GetBool("include_results", false) {
			return result(detail), nil
		}
		q := url.Values{}
		if req.GetBool("failed_only", false) {
			q.Set("filter", "status==failed,status==broken")
		}
		q.Set("limit", "500")
		results, err := e.get(ctx, e.pathOf(project, "/testruns/"+url.PathEscape(id)+"/results", q))
		if err != nil {
			return apiErrResult("get_testrun (results)", err), nil
		}
		var rl resultList
		if err := json.Unmarshal(results, &rl); err != nil {
			return mcp.NewToolResultErrorf("get_testrun: decode results page: %v", err), nil
		}
		capped := len(rl.Data) == 500 || rl.Page.Total > int64(len(rl.Data))
		comp := map[string]any{"testrun": json.RawMessage(detail), "results": json.RawMessage(results)}
		if capped {
			comp["truncated"] = true
			comp["total"] = rl.Page.Total
		}
		data, err := json.Marshal(comp)
		if err != nil {
			return mcp.NewToolResultErrorf("get_testrun: encode composite: %v", err), nil
		}
		return result(data), nil
	})

	// get_test_results
	s.AddTool(mcp.NewTool("get_test_results",
		mcp.WithDescription("One test run's results with each row's status, duration, failure message "+
			"and case/testrun ids: {data:[result], page:{…}}. For the full step tree + status details of a "+
			"single result, follow up with get_report_data(dataset=\"result\", result_id=…). "+
			"Scope: testruns:read."),
		mcp.WithString("testrun_id", mcp.Required(), mcp.Description("test run id")),
		mcp.WithString("status", mcp.Enum("failed", "broken", "passed", "skipped", "unknown"),
			mcp.Description("only results with this status (omit for all)")),
		mcp.WithNumber("limit", mcp.DefaultNumber(100), mcp.Description("page size (default 100)")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		id, err := req.RequireString("testrun_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q := url.Values{}
		if st := req.GetString("status", ""); st != "" {
			q.Set("filter", "status=="+rsqlValue(st))
		}
		q.Set("limit", strconv.Itoa(req.GetInt("limit", 100)))
		data, err := e.get(ctx, e.pathOf(project, "/testruns/"+url.PathEscape(id)+"/results", q))
		if err != nil {
			return apiErrResult("get_test_results", err), nil
		}
		return result(data), nil
	})

	// get_case_history
	s.AddTool(mcp.NewTool("get_case_history",
		mcp.WithDescription("One test case's recent results (retry chains included) plus window stats: "+
			"{case:{…}, history:{data:[result], page:…}, window, stats:{results,failed,broken,passed,skipped,passRate,retries}}. "+
			"The case summary carries currentStatus, flaky (its retries disagreed at least once), muted "+
			"and duration percentiles; retries counts rerun attempts — the flakiness episodes. "+
			"Resolve by name, full name, stable key or id. Scope: testruns:read."),
		mcp.WithString("name", mcp.Required(),
			mcp.Description("case name, full name, stable key or id")),
		mcp.WithString("window", mcp.DefaultString("30d"),
			mcp.Description("history window, e.g. 30d, 12h, 2w (default 30d)")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := req.RequireString("name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		win, err := parseWindow(req.GetString("window", "30d"))
		if err != nil {
			return mcp.NewToolResultErrorf("get_case_history: %v", err), nil
		}
		c, err := e.resolveCase(ctx, project, name)
		if err != nil {
			return apiErrResult("get_case_history (resolve case)", err), nil
		}
		q := url.Values{}
		q.Set("filter", "created=ge="+strconv.FormatInt(time.Now().Add(-win).UnixMilli(), 10))
		q.Set("limit", "500")
		hist, err := e.get(ctx, e.pathOf(project, "/testcases/"+url.PathEscape(c.ID)+"/results", q))
		if err != nil {
			return apiErrResult("get_case_history", err), nil
		}
		var rl resultList
		if err := json.Unmarshal(hist, &rl); err != nil {
			return mcp.NewToolResultErrorf("get_case_history: decode history: %v", err), nil
		}
		// Window stats: row-level flaky is only a parser hint (surefire);
		// allure flakiness is the CASE-level flag, so the honest numbers are
		// the status mix, the retry count and the pass rate.
		type winStats struct {
			Results  int     `json:"results"`
			Failed   int     `json:"failed"`
			Broken   int     `json:"broken"`
			Passed   int     `json:"passed"`
			Skipped  int     `json:"skipped"`
			Retries  int     `json:"retries"`
			PassRate float64 `json:"passRate"`
		}
		st := winStats{}
		for _, r := range rl.Data {
			st.Results++
			if r.RetryOf != "" {
				st.Retries++
			}
			switch r.Status {
			case "failed":
				st.Failed++
			case "broken":
				st.Broken++
			case "passed":
				st.Passed++
			case "skipped":
				st.Skipped++
			}
		}
		if st.Results > 0 {
			st.PassRate = 100 * float64(st.Passed) / float64(st.Results)
		}
		comp := map[string]any{
			"case":    c,
			"history": json.RawMessage(hist),
			"window":  req.GetString("window", "30d"),
			"stats":   st,
		}
		// Review polish: stats describe the FETCHED page — when the window
		// holds more than the 500-row cap, say so (get_testrun pattern).
		if len(rl.Data) == 500 || rl.Page.Total > int64(len(rl.Data)) {
			comp["truncated"] = true
			comp["total"] = rl.Page.Total
			comp["stats_computed_on"] = len(rl.Data)
		}
		data, err := json.Marshal(comp)
		if err != nil {
			return mcp.NewToolResultErrorf("get_case_history: encode: %v", err), nil
		}
		return result(data), nil
	})
}

func registerTriageTools(s *server.MCPServer, e *env) {
	// search_failures
	s.AddTool(mcp.NewTool("search_failures",
		mcp.WithDescription("Search the defect register for failure clusters: defects with occurrence "+
			"counts, fingerprint, state and category. fingerprint_hint is a substring of the fingerprint, "+
			"title or failure message. To create/link defects, confirm a triage suggestion "+
			"(confirm_suggestion). Scope: read (defects surface)."),
		mcp.WithString("fingerprint_hint", mcp.Description(
			"substring matched against the defect title — the failure's first message line (omit to list)")),
		mcp.WithString("state", mcp.Enum("new", "known", "fixed", "verified", "invalid", "open", "all"),
			mcp.Description("defect state filter")),
		mcp.WithNumber("limit", mcp.DefaultNumber(20), mcp.Description("page size (default 20)")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q := url.Values{}
		if h := req.GetString("fingerprint_hint", ""); h != "" {
			q.Set("q", h)
		}
		if st := req.GetString("state", ""); st != "" {
			q.Set("state", st)
		}
		q.Set("limit", strconv.Itoa(req.GetInt("limit", 20)))
		data, err := e.get(ctx, e.pathOf(project, "/defects", q))
		if err != nil {
			return apiErrResult("search_failures", err), nil
		}
		return result(data), nil
	})

	// get_defects
	s.AddTool(mcp.NewTool("get_defects",
		mcp.WithDescription("List the defect register (grouped failure clusters): {data:[defect], page:…} "+
			"with state, category, caseCount, occurrences and lastOccurrenceAt. Fetch one defect's links, "+
			"scopes and occurrences via the REST detail endpoint or the CLI (`testorama defect <id>`). "+
			"Scope: read."),
		mcp.WithString("state", mcp.Enum("new", "known", "fixed", "verified", "invalid", "open", "all"),
			mcp.Description("defect state filter")),
		mcp.WithString("category", mcp.Enum("product", "test", "env", "known"),
			mcp.Description("defect category filter")),
		mcp.WithNumber("limit", mcp.DefaultNumber(20), mcp.Description("page size (default 20)")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q := url.Values{}
		if st := req.GetString("state", ""); st != "" {
			q.Set("state", st)
		}
		if cat := req.GetString("category", ""); cat != "" {
			q.Set("category", cat)
		}
		q.Set("limit", strconv.Itoa(req.GetInt("limit", 20)))
		data, err := e.get(ctx, e.pathOf(project, "/defects", q))
		if err != nil {
			return apiErrResult("get_defects", err), nil
		}
		return result(data), nil
	})

	// list_custom_patterns
	s.AddTool(mcp.NewTool("list_custom_patterns",
		mcp.WithDescription("List the project's tier-0 custom patterns (routing rules evaluated before "+
			"the fingerprint ladder): regex pair, optional target defect, mode (replace suppresses the "+
			"computed match, supplement adds a custom-kind link beside it), autoMerge, priority and the "+
			"matchCount/lastMatchedAt observability pair. A standalone pattern (no target) routes to its "+
			"own pattern-born defect. Scope: read."),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		data, err := e.get(ctx, e.pathOf(project, "/custom-patterns", nil))
		if err != nil {
			return apiErrResult("list_custom_patterns", err), nil
		}
		return result(data), nil
	})

	// create_custom_pattern
	s.AddTool(mcp.NewTool("create_custom_pattern",
		mcp.WithDescription("Author one tier-0 custom pattern (add-custom-patterns). The 2x2: "+
			"target_defect + auto_merge=true attaches matches directly; target_defect + auto_merge=false "+
			"lands them as suggestions on the target (the confirm gate); NO target creates a standalone "+
			"pattern whose pattern-born defect is minted in the same transaction (auto_merge must be "+
			"omitted/false there — the reference is required for auto-merge). Broad patterns (>10% of the "+
			"project's failures in preview) need confirm_breadth=true. An identical active pair refuses "+
			"409. Scope: defects:write (triager)."),
		mcp.WithString("message_re", mcp.Description("message-side regex (either side, not both empty)")),
		mcp.WithString("trace_re", mcp.Description("trace-side regex")),
		mcp.WithString("target_defect", mcp.Description("optional defect id the matches route to (the signature ref)")),
		mcp.WithString("mode", mcp.Enum("replace", "supplement"),
			mcp.Description("replace (default) suppresses the computed match; supplement keeps both — needs a target")),
		mcp.WithBoolean("auto_merge", mcp.DefaultBool(true),
			mcp.Description("attach directly (true) or suggest on the target (false) — needs a target")),
		mcp.WithNumber("priority", mcp.DefaultNumber(0), mcp.Description("tier-0 order: higher first, then created_at")),
		mcp.WithBoolean("confirm_breadth", mcp.DefaultBool(false),
			mcp.Description("confirm the >10% breadth guard")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		body := map[string]any{}
		if v := req.GetString("message_re", ""); v != "" {
			body["messageRe"] = v
		}
		if v := req.GetString("trace_re", ""); v != "" {
			body["traceRe"] = v
		}
		if v := req.GetString("target_defect", ""); v != "" {
			body["targetDefectId"] = v
		}
		if v := req.GetString("mode", ""); v != "" {
			body["mode"] = v
		}
		if v, ok := req.GetArguments()["auto_merge"]; ok {
			if b, ok2 := v.(bool); ok2 {
				body["autoMerge"] = b
			}
		}
		if v, ok := req.GetArguments()["priority"]; ok {
			if f, ok2 := v.(float64); ok2 {
				body["priority"] = int(f)
			}
		}
		if v, ok := req.GetArguments()["confirm_breadth"]; ok {
			if b, ok2 := v.(bool); ok2 && b {
				body["confirmBreadth"] = true
			}
		}
		raw, err := json.Marshal(body)
		if err != nil {
			return mcp.NewToolResultErrorf("create_custom_pattern: encode body: %v", err), nil
		}
		data, err := e.client(ctx).CallRaw(ctx, "POST", e.pathOf(project, "/custom-patterns", nil),
			"application/json", strings.NewReader(string(raw)), nil)
		if err != nil {
			return apiErrResult("create_custom_pattern", err), nil
		}
		return result(data), nil
	})

	// mute_case
	s.AddTool(mcp.NewTool("mute_case",
		mcp.WithDescription("Mute a test case (hides it from verdicts until expiry): the same action as "+
			"`testorama triage mute`. Requires a reason. Returns the created mute(s). "+
			"Scope: mutes:write — a viewer key gets 403."),
		mcp.WithString("case", mcp.Required(),
			mcp.Description("case name, full name, stable key or id")),
		mcp.WithString("reason", mcp.Required(), mcp.Description("why this case is muted")),
		mcp.WithString("until", mcp.Description("expiry as a duration, e.g. 7d, 12h (default: no expiry)")),
		mcp.WithString("scope", mcp.Description("mute scope label")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := req.RequireString("case")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		reason, err := req.RequireString("reason")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		c, err := e.resolveCase(ctx, project, name)
		if err != nil {
			return apiErrResult("mute_case (resolve case)", err), nil
		}
		body := map[string]any{"caseId": c.ID, "reason": reason}
		if sc := req.GetString("scope", ""); sc != "" {
			body["scope"] = sc
		}
		if until := req.GetString("until", ""); until != "" {
			d, err := parseWindow(until)
			if err != nil {
				return mcp.NewToolResultErrorf("mute_case: %v", err), nil
			}
			body["until"] = time.Now().Add(d).UnixMilli()
		}
		raw, err := json.Marshal(body)
		if err != nil {
			return mcp.NewToolResultErrorf("mute_case: encode body: %v", err), nil
		}
		data, err := e.client(ctx).CallRaw(ctx, "POST", e.pathOf(project, "/mutes", nil),
			"application/json", strings.NewReader(string(raw)), nil)
		if err != nil {
			return apiErrResult("mute_case", err), nil
		}
		return result(data), nil
	})

	// unmute_case
	s.AddTool(mcp.NewTool("unmute_case",
		mcp.WithDescription("Lift every active mute of a test case. Returns {unmuted:[muteId,…]}. "+
			"Scope: mutes:write — a viewer key gets 403."),
		mcp.WithString("case", mcp.Required(),
			mcp.Description("case name, full name, stable key or id")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := req.RequireString("case")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		c, err := e.resolveCase(ctx, project, name)
		if err != nil {
			return apiErrResult("unmute_case (resolve case)", err), nil
		}
		q := url.Values{}
		q.Set("case", c.ID)
		var active muteList
		if err := e.client(ctx).Call(ctx, "GET", e.pathOf(project, "/mutes", q), "", nil, &active, nil); err != nil {
			return apiErrResult("unmute_case", err), nil
		}
		ids := make([]string, 0, len(active.Data))
		for _, m := range active.Data {
			if err := e.client(ctx).Call(ctx, "DELETE", e.pathOf(project, "/mutes/"+url.PathEscape(m.ID), nil),
				"", nil, nil, nil); err != nil {
				return apiErrResult("unmute_case (lift "+m.ID+")", err), nil
			}
			ids = append(ids, m.ID)
		}
		comp, err := json.Marshal(map[string]any{"unmuted": ids})
		if err != nil {
			return mcp.NewToolResultErrorf("unmute_case: encode: %v", err), nil
		}
		return result(comp), nil
	})

	// confirm_suggestion / dismiss_suggestion
	confirmTool := func(name, verb, desc string) {
		s.AddTool(mcp.NewTool(name,
			mcp.WithDescription(desc),
			mcp.WithString("id", mcp.Required(), mcp.Description("suggestion id (from the triage queue — "+
				"`testorama triage queue` or GET /api/v1/projects/{p}/triage/queue)")),
			mcp.WithString("note", mcp.Description("triage-log note")),
			mcp.WithString("project", withToolProjectDescription()),
		), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			project, err := e.projectOf(req.GetString("project", ""))
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			id, err := req.RequireString("id")
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			body := map[string]any{}
			if note := req.GetString("note", ""); note != "" {
				body["note"] = note
			}
			raw, err := json.Marshal(body)
			if err != nil {
				return mcp.NewToolResultErrorf("%s: encode body: %v", name, err), nil
			}
			data, err := e.client(ctx).CallRaw(ctx, "POST",
				e.pathOf(project, "/triage/queue/"+url.PathEscape(id)+"/"+verb, nil),
				"application/json", strings.NewReader(string(raw)), nil)
			if err != nil {
				return apiErrResult(name, err), nil
			}
			return result(data), nil
		})
	}
	confirmTool("confirm_suggestion", "confirm",
		"Confirm a triage suggestion: creates/links the defect and applies the policy mute for the "+
			"affected cases. The same action as `testorama triage confirm <id>`. "+
			"Scope: triage:write — a viewer key gets 403.")
	confirmTool("dismiss_suggestion", "dismiss",
		"Dismiss a triage suggestion (not a defect / noise). The same action as "+
			"`testorama triage dismiss <id>`. Scope: triage:write — a viewer key gets 403.")
}

func registerReportTools(s *server.MCPServer, e *env) {
	// get_report_data
	s.AddTool(mcp.NewTool("get_report_data",
		mcp.WithDescription("The SYNTHESIZED report dataset — the same structured JSON the embedded "+
			"Allure viewer renders, not HTML. dataset overview merges the small widgets (globals, "+
			"statistic, categories, quality-gate); tree is the full test tree with statuses; timeline "+
			"the duration chart data; result returns ONE result's full document (step tree, status "+
			"details/messages, parameters, labels) — the drill-down for failure analysis. "+
			"Scope: testruns:read."),
		mcp.WithString("testrun_id", mcp.Required(), mcp.Description("test run id")),
		mcp.WithString("dataset", mcp.Enum("overview", "statistic", "categories", "quality_gate", "tree", "timeline", "result"),
			mcp.DefaultString("overview"), mcp.Description("which synthesized dataset (default overview)")),
		mcp.WithString("result_id", mcp.Description("result id — required when dataset=result")),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := req.RequireString("testrun_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		dataset := req.GetString("dataset", "overview")
		// The viewer mount (NOT the /api/v1 tree): same synthesized files the
		// report page fetches, guarded by the same testRuns:read scope. The
		// AWESOME style prefix (report-styles namespace, D0.4): the vendored
		// mount's data files, always available regardless of takeover.
		mount := "/testruns/" + url.PathEscape(id) + "/report/awesome/"
		fetch := func(p string) (json.RawMessage, error) {
			return e.get(ctx, mount+p)
		}
		switch dataset {
		case "overview":
			comp := map[string]json.RawMessage{}
			for name, p := range map[string]string{
				"globals":     "widgets/globals.json",
				"statistic":   "widgets/statistic.json",
				"categories":  "widgets/categories.json",
				"qualityGate": "widgets/quality-gate.json",
			} {
				raw, err := fetch(p)
				if err != nil {
					return apiErrResult("get_report_data ("+p+")", err), nil
				}
				comp[name] = raw
			}
			data, err := json.Marshal(comp)
			if err != nil {
				return mcp.NewToolResultErrorf("get_report_data: encode: %v", err), nil
			}
			return result(data), nil
		case "statistic":
			raw, err := fetch("widgets/statistic.json")
			if err != nil {
				return apiErrResult("get_report_data", err), nil
			}
			return result(raw), nil
		case "categories":
			raw, err := fetch("widgets/categories.json")
			if err != nil {
				return apiErrResult("get_report_data", err), nil
			}
			return result(raw), nil
		case "quality_gate":
			raw, err := fetch("widgets/quality-gate.json")
			if err != nil {
				return apiErrResult("get_report_data", err), nil
			}
			return result(raw), nil
		case "tree":
			raw, err := fetch("widgets/default/tree.json")
			if err != nil {
				return apiErrResult("get_report_data", err), nil
			}
			return result(raw), nil
		case "timeline":
			raw, err := fetch("widgets/timeline.json")
			if err != nil {
				return apiErrResult("get_report_data", err), nil
			}
			return result(raw), nil
		case "result":
			rid := req.GetString("result_id", "")
			if rid == "" {
				return mcp.NewToolResultError("get_report_data: dataset=result requires result_id"), nil
			}
			raw, err := fetch("data/test-results/" + url.PathEscape(rid) + ".json")
			if err != nil {
				return apiErrResult("get_report_data (result)", err), nil
			}
			return result(raw), nil
		default:
			return mcp.NewToolResultErrorf("get_report_data: unknown dataset %q", dataset), nil
		}
	})

	// get_metric_series
	s.AddTool(mcp.NewTool("get_metric_series",
		mcp.WithDescription("Per-case metric history (the plot data): {metric, series:[{group, points:[…]}], "+
			"runs:[summaries], total} with min/max/mean/p95 per run. Metrics come from metric attachments "+
			"(see docs/guides/dashboards/ — extraction is a per-project toggle, off by default). "+
			"Scope: read."),
		mcp.WithString("metric", mcp.Required(), mcp.Description("metric name, e.g. boot_ms")),
		mcp.WithString("case", mcp.Description("restrict to one case (name, full name, stable key or id)")),
		mcp.WithString("window", mcp.Description("lookback window, e.g. 7d (default: all history)")),
		mcp.WithString("group_by", mcp.Description("group points by a context key: dim.<k>, env.<k>, "+
			"label.<k>, param.<k>")),
		mcp.WithNumber("limit", mcp.Description("max points per series")),
		mcp.WithString("project", withToolProjectDescription()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		project, err := e.projectOf(req.GetString("project", ""))
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		metric, err := req.RequireString("metric")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		q := url.Values{}
		q.Set("name", metric)
		if caseName := req.GetString("case", ""); caseName != "" {
			// The series API keys by case ID; resolve the name like the
			// other case tools.
			c, err := e.resolveCase(ctx, project, caseName)
			if err != nil {
				return apiErrResult("get_metric_series (resolve case)", err), nil
			}
			q.Set("case", c.ID)
		}
		if win := req.GetString("window", ""); win != "" {
			d, err := parseWindow(win)
			if err != nil {
				return mcp.NewToolResultErrorf("get_metric_series: %v", err), nil
			}
			q.Set("from", strconv.FormatInt(time.Now().Add(-d).UnixMilli(), 10))
		}
		if gb := req.GetString("group_by", ""); gb != "" {
			q.Set("group_by", gb)
		}
		if n := req.GetInt("limit", 0); n > 0 {
			q.Set("limit", strconv.Itoa(n))
		}
		data, err := e.get(ctx, e.pathOf(project, "/metrics/series", q))
		if err != nil {
			return apiErrResult("get_metric_series", err), nil
		}
		return result(data), nil
	})
}
