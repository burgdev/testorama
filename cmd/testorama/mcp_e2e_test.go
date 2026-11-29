// mcp_e2e_test.go — integration tests for the `testo mcp` server (openspec
// add-mcp-server): spawn the REAL server binary, seed through the public
// API (the run lane), then run the REAL MCP server as a subprocess and
// speak JSON-RPC over its stdio — initialize → tools/list → tools/call →
// drill-downs → side effects verified through REST, plus the scope matrix
// (viewer key queries but cannot mute; a triager key can). No unit-spray:
// every assertion goes through the real protocol against a real server.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- MCP subprocess harness ---------------------------------------------------

// mcpProc is one running `testo mcp` subprocess plus its JSON-RPC plumbing.
// The process itself is the e2e helper's (startMCP): its one Wait is the
// helper's goroutine's, never this type's.
type mcpProc struct {
	t        *testing.T
	stdin    io.WriteCloser
	stdout   *bufio.Reader
	stderr   syncBufDrip
	nextID   int
	protocol string
}

// syncBufDrip is a buffer a goroutine drains a pipe into (stderr must never
// fill up — a blocked child deadlocks the test).
type syncBufDrip struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (d *syncBufDrip) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.buf.Write(p)
}

func (d *syncBufDrip) String() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.buf.String()
}

// startMCP spawns `testo mcp` against base (project/key optional — "" uses
// the subprocess env defaults, which we leave unset so the flags decide).
func startMCP(t *testing.T, bin, base, project, apiKey string) *mcpProc {
	t.Helper()
	args := []string{"mcp", "--api-url", base}
	if project != "" {
		args = append(args, "--project", project)
	}
	if apiKey != "" {
		args = append(args, "--api-key", apiKey)
	}
	proc := newE2EProc(bin, args...)
	proc.cmd.Env = append(os.Environ(), "TESTORAMA_LOG_FORMAT=json")
	stdin, err := proc.cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := proc.cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	stderrPipe, err := proc.cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	// THE PIPES CHANGE WHAT THE HELPER'S WAIT DELAY DOES HERE (task 4.1b,
	// design 6.1): a pipe held as an *os.File runs no copying goroutine, so
	// the delay has nothing to bound; the one Wait closes the parent's ends
	// itself when it returns after the exit, and the body's reads finish while
	// the process is alive. The cost, named: if the process exits on its own,
	// the drain of its error output may lose its tail (the Wait closes the
	// pipe under the copier).
	proc.start(t) // the helper's cleanup is registered here, so it runs AFTER the stdin close below (last in, first out)
	p := &mcpProc{t: t, stdin: stdin, stdout: bufio.NewReaderSize(stdout, 1<<20)}
	go func() { _, _ = io.Copy(&p.stderr, stderrPipe) }() // drain
	// EOF on stdin first (registered after start, so it runs before the
	// helper's cleanup), then the helper's: the group is ended and the one
	// Wait observed.
	t.Cleanup(func() { _ = stdin.Close() })
	p.initialize()
	return p
}

// rpcMessage is one JSON-RPC frame (either direction).
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data,omitempty"`
	} `json:"error,omitempty"`
}

// send writes one newline-delimited frame.
func (p *mcpProc) send(m rpcMessage) {
	p.t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		p.t.Fatalf("marshal rpc: %v", err)
	}
	if _, err := p.stdin.Write(append(b, '\n')); err != nil {
		p.t.Fatalf("write rpc: %v (stderr:\n%s)", err, p.stderr.String())
	}
}

// recv reads one frame (fails loudly on protocol garbage).
func (p *mcpProc) recv() rpcMessage {
	p.t.Helper()
	line, err := p.stdout.ReadString('\n')
	if err != nil {
		p.t.Fatalf("read rpc line: %v (stderr:\n%s)", err, p.stderr.String())
	}
	var m rpcMessage
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		p.t.Fatalf("bad rpc frame %q: %v", line, err)
	}
	return m
}

// call sends a request and returns its matching response.
func (p *mcpProc) call(method string, params any) rpcMessage {
	p.t.Helper()
	p.nextID++
	id, _ := json.Marshal(p.nextID)
	raw, _ := json.Marshal(params)
	p.send(rpcMessage{JSONRPC: "2.0", ID: id, Method: method, Params: raw})
	for {
		resp := p.recv()
		if len(resp.ID) > 0 && string(resp.ID) == string(id) {
			return resp
		}
		// stray notification between frames: tolerate (log for debugging)
		p.t.Logf("interleaved frame: %+v", resp)
	}
}

// notify sends a notification (no response expected).
func (p *mcpProc) notify(method string) {
	p.t.Helper()
	p.send(rpcMessage{JSONRPC: "2.0", Method: method})
}

// initialize performs the MCP handshake and pins the negotiated protocol.
func (p *mcpProc) initialize() {
	p.t.Helper()
	resp := p.call("initialize", map[string]any{
		"protocolVersion": "2026-07-28",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "e2e-test", "version": "0"},
	})
	if resp.Error != nil {
		p.t.Fatalf("initialize: %v", resp.Error)
	}
	var init struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"serverInfo"`
	}
	if err := json.Unmarshal(resp.Result, &init); err != nil {
		p.t.Fatalf("initialize result: %v: %s", err, resp.Result)
	}
	if init.ServerInfo.Name != "testorama" {
		p.t.Fatalf("serverInfo.name = %q, want testorama", init.ServerInfo.Name)
	}
	p.protocol = init.ProtocolVersion
	p.notify("notifications/initialized")
}

// toolResult decodes one tools/call answer into text + isError.
type toolResult struct {
	IsError bool
	Text    string
}

func (p *mcpProc) callTool(name string, args map[string]any) toolResult {
	p.t.Helper()
	resp := p.call("tools/call", map[string]any{"name": name, "arguments": args})
	if resp.Error != nil {
		p.t.Fatalf("tools/call %s: rpc error %v", name, resp.Error)
	}
	var r struct {
		IsError bool `json:"isError"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(resp.Result, &r); err != nil {
		p.t.Fatalf("tools/call %s result: %v: %s", name, err, resp.Result)
	}
	if len(r.Content) == 0 || r.Content[0].Type != "text" {
		p.t.Fatalf("tools/call %s: no text content: %s", name, resp.Result)
	}
	return toolResult{IsError: r.IsError, Text: r.Content[0].Text}
}

// callToolJSON calls a tool and decodes its text as JSON (the API's own
// schema — the passthrough contract).
func callToolJSON[T any](p *mcpProc, name string, args map[string]any) T {
	p.t.Helper()
	res := p.callTool(name, args)
	if res.IsError {
		p.t.Fatalf("tools/call %s errored: %s", name, res.Text)
	}
	var out T
	if err := json.Unmarshal([]byte(res.Text), &out); err != nil {
		p.t.Fatalf("tools/call %s: not JSON: %v: %s", name, err, res.Text)
	}
	return out
}

// --- the tests ---------------------------------------------------------------

// The full surface: handshake, tool inventory with schemas, the query
// drill-down, report data, mute side effects (REST-verified), the failure-
// analysis prompt.
func TestE2EMCPToolsAndDrillDown(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)

	// Seed: login passed + checkout failed + its passed retry (the flaky
	// palette from the query-family e2e, so history/flaky math has data).
	dir := t.TempDir()
	testoSeedRun(t, base, "e2e-mcp", "m#1", dir, fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/; cp %s/01-checkout-failed-result.json %s/; cp %s/02-checkout-passed-retry-result.json %s/`,
		fixtureDir, dir, fixtureDir, dir, fixtureDir, dir), 0)

	p := startMCP(t, bin, base, "e2e-mcp", "")

	// --- tools/list: the full inventory with typed schemas -----------------
	wantTools := []string{
		"list_testruns", "get_testrun", "get_test_results", "get_case_history",
		"search_failures", "get_defects", "mute_case", "unmute_case",
		"confirm_suggestion", "dismiss_suggestion", "get_report_data", "get_metric_series",
	}
	var listResp struct {
		Tools []struct {
			Name        string          `json:"name"`
			InputSchema json.RawMessage `json:"inputSchema"`
		} `json:"tools"`
	}
	resp := p.call("tools/list", map[string]any{})
	if resp.Error != nil {
		t.Fatalf("tools/list: %v", resp.Error)
	}
	if err := json.Unmarshal(resp.Result, &listResp); err != nil {
		t.Fatalf("tools/list result: %v", err)
	}
	got := map[string]json.RawMessage{}
	for _, tool := range listResp.Tools {
		got[tool.Name] = tool.InputSchema
	}
	for _, name := range wantTools {
		schema, ok := got[name]
		if !ok {
			t.Fatalf("tools/list: %s missing (have %v)", name, keysOf(got))
		}
		if len(schema) == 0 {
			t.Fatalf("tools/list: %s has no inputSchema", name)
		}
	}
	// spot-check the typed shape: mute_case requires case + reason
	var muteSchema struct {
		Type     string         `json:"type"`
		Required []string       `json:"required"`
		Props    map[string]any `json:"properties"`
	}
	if err := json.Unmarshal(got["mute_case"], &muteSchema); err != nil {
		t.Fatalf("mute_case schema: %v", err)
	}
	for _, req := range []string{"case", "reason"} {
		if !containsStr(muteSchema.Required, req) {
			t.Fatalf("mute_case schema must require %s: %s", req, got["mute_case"])
		}
	}
	if _, ok := muteSchema.Props["until"]; !ok {
		t.Fatalf("mute_case schema missing until: %s", got["mute_case"])
	}

	// --- the drill-down ------------------------------------------------------
	// list_testruns: the seeded run with counters
	var runs struct {
		Data []struct {
			ID      string `json:"id"`
			Verdict string `json:"verdict"`
			Counts  struct {
				Total int64 `json:"total"`
				Flaky int64 `json:"flaky"`
			} `json:"counters"`
		} `json:"data"`
	}
	runs = callToolJSON[struct {
		Data []struct {
			ID      string `json:"id"`
			Verdict string `json:"verdict"`
			Counts  struct {
				Total int64 `json:"total"`
				Flaky int64 `json:"flaky"`
			} `json:"counters"`
		} `json:"data"`
	}](p, "list_testruns", map[string]any{})
	if len(runs.Data) != 1 || runs.Data[0].Verdict != "passed" ||
		runs.Data[0].Counts.Total != 2 || runs.Data[0].Counts.Flaky != 1 {
		t.Fatalf("list_testruns: %+v", runs.Data)
	}
	runID := runs.Data[0].ID

	// list_testruns with an RSQL filter (param plumbing)
	var failedRuns struct {
		Data []json.RawMessage `json:"data"`
	}
	failedRuns = callToolJSON[struct {
		Data []json.RawMessage `json:"data"`
	}](p, "list_testruns", map[string]any{"filter": "verdict==failed"})
	if len(failedRuns.Data) != 0 {
		t.Fatalf("filter verdict==failed should match nothing: %s", failedRuns.Data)
	}

	// get_testrun composite: failed_only narrows to the checkout failure
	var comp struct {
		TestRun struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		} `json:"testrun"`
		Results struct {
			Data []struct {
				ID      string `json:"id"`
				Status  string `json:"status"`
				CaseID  string `json:"caseId"`
				Message string `json:"message"`
			} `json:"data"`
		} `json:"results"`
	}
	comp = callToolJSON[struct {
		TestRun struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		} `json:"testrun"`
		Results struct {
			Data []struct {
				ID      string `json:"id"`
				Status  string `json:"status"`
				CaseID  string `json:"caseId"`
				Message string `json:"message"`
			} `json:"data"`
		} `json:"results"`
	}](p, "get_testrun", map[string]any{"id": runID, "include_results": true, "failed_only": true})
	if comp.TestRun.Data.ID != runID || len(comp.Results.Data) != 1 ||
		comp.Results.Data[0].Status != "failed" ||
		!strings.Contains(comp.Results.Data[0].Message, "CARD_DECLINED") {
		t.Fatalf("get_testrun composite: %+v %+v", comp.TestRun, comp.Results.Data)
	}
	failed := comp.Results.Data[0]

	// get_test_results with the status filter: same row
	var only struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	only = callToolJSON[struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}](p, "get_test_results", map[string]any{"testrun_id": runID, "status": "failed"})
	if len(only.Data) != 1 || only.Data[0].ID != failed.ID {
		t.Fatalf("get_test_results status=failed: %+v", only.Data)
	}

	// get_report_data: overview widgets + the per-result step tree
	var overview struct {
		Statistic json.RawMessage `json:"statistic"`
	}
	overview = callToolJSON[struct {
		Statistic json.RawMessage `json:"statistic"`
	}](p, "get_report_data", map[string]any{"testrun_id": runID})
	if len(overview.Statistic) == 0 {
		t.Fatal("get_report_data overview: no statistic")
	}
	var resultDoc struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Steps  []struct {
			Name string `json:"name"`
		} `json:"steps"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	resultDoc = callToolJSON[struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Steps  []struct {
			Name string `json:"name"`
		} `json:"steps"`
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}](p, "get_report_data", map[string]any{
		"testrun_id": runID, "dataset": "result", "result_id": failed.ID})
	if resultDoc.Status != "failed" || len(resultDoc.Steps) == 0 ||
		!strings.Contains(resultDoc.Error.Message, "CARD_DECLINED") {
		t.Fatalf("get_report_data dataset=result: %+v", resultDoc)
	}

	// get_case_history by NAME (resolution ladder) with window stats
	var hist struct {
		Case struct {
			FullName string `json:"fullName"`
			Flaky    bool   `json:"flaky"`
		} `json:"case"`
		History struct {
			Data []struct {
				Status string `json:"status"`
			} `json:"data"`
		} `json:"history"`
		Stats struct {
			Results  int     `json:"results"`
			Retries  int     `json:"retries"`
			Failed   int     `json:"failed"`
			Passed   int     `json:"passed"`
			PassRate float64 `json:"passRate"`
		} `json:"stats"`
	}
	hist = callToolJSON[struct {
		Case struct {
			FullName string `json:"fullName"`
			Flaky    bool   `json:"flaky"`
		} `json:"case"`
		History struct {
			Data []struct {
				Status string `json:"status"`
			} `json:"data"`
		} `json:"history"`
		Stats struct {
			Results  int     `json:"results"`
			Retries  int     `json:"retries"`
			Failed   int     `json:"failed"`
			Passed   int     `json:"passed"`
			PassRate float64 `json:"passRate"`
		} `json:"stats"`
	}](p, "get_case_history", map[string]any{"name": "guest can check out", "window": "1d"})
	if !strings.Contains(hist.Case.FullName, "check out") || len(hist.History.Data) != 2 {
		t.Fatalf("get_case_history: %+v rows=%d", hist.Case, len(hist.History.Data))
	}
	if !hist.Case.Flaky { // the retry that passed back flips the case flaky
		t.Fatalf("case.flaky = false, want true (retry disagreed)")
	}
	if hist.Stats.Retries != 1 || hist.Stats.Failed != 1 || hist.Stats.Passed != 1 || hist.Stats.PassRate != 50 {
		t.Fatalf("stats = %+v, want retries=1 failed=1 passed=1 passRate=50", hist.Stats)
	}

	// defects surface: empty register, stable schema
	var defects struct {
		Data []json.RawMessage `json:"data"`
	}
	defects = callToolJSON[struct {
		Data []json.RawMessage `json:"data"`
	}](p, "get_defects", map[string]any{})
	if len(defects.Data) != 0 {
		t.Fatalf("defects should be empty: %s", defects.Data)
	}

	// --- mute → REST verify → unmute → REST verify --------------------------
	res := p.callTool("mute_case", map[string]any{
		"case": "guest can check out", "reason": "mcp e2e flake", "until": "7d"})
	if res.IsError {
		t.Fatalf("mute_case errored: %s", res.Text)
	}
	var active struct {
		Data []struct {
			Reason string `json:"reason"`
			Until  int64  `json:"until"`
		} `json:"data"`
	}
	apiGetJSON(t, base, "/api/v1/projects/e2e-mcp/mutes?case="+failed.CaseID, &active)
	if len(active.Data) != 1 || active.Data[0].Reason != "mcp e2e flake" {
		t.Fatalf("mute side effect: %+v", active.Data)
	}
	if until := active.Data[0].Until; until < time.Now().Add(6*24*time.Hour).UnixMilli() {
		t.Fatalf("until 7d not honored: %d", until)
	}
	res = p.callTool("unmute_case", map[string]any{"case": "guest can check out"})
	if res.IsError {
		t.Fatalf("unmute_case errored: %s", res.Text)
	}
	apiGetJSON(t, base, "/api/v1/projects/e2e-mcp/mutes?case="+failed.CaseID, &active)
	if len(active.Data) != 0 {
		t.Fatalf("unmute left mutes: %+v", active.Data)
	}

	// --- prompts: inventory + the failure-analysis template -----------------
	var prompts struct {
		Prompts []struct {
			Name string `json:"name"`
		} `json:"prompts"`
	}
	resp = p.call("prompts/list", map[string]any{})
	if resp.Error != nil {
		t.Fatalf("prompts/list: %v", resp.Error)
	}
	if err := json.Unmarshal(resp.Result, &prompts); err != nil {
		t.Fatalf("prompts/list result: %v", err)
	}
	if len(prompts.Prompts) != 1 || prompts.Prompts[0].Name != "failure-analysis" {
		t.Fatalf("prompts/list: %+v", prompts.Prompts)
	}
	resp = p.call("prompts/get", map[string]any{
		"name":      "failure-analysis",
		"arguments": map[string]string{"testrun_id": runID, "case_name": "guest can check out"},
	})
	if resp.Error != nil {
		t.Fatalf("prompts/get failure-analysis: %v", resp.Error)
	}
	var pr struct {
		Description string `json:"description"`
		Messages    []struct {
			Role    string `json:"role"`
			Content struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(resp.Result, &pr); err != nil {
		t.Fatalf("prompts/get result: %v: %s", err, resp.Result)
	}
	if len(pr.Messages) != 2 || pr.Messages[0].Role != "user" {
		t.Fatalf("prompt messages: %+v", pr.Messages)
	}
	// message 0: instructions; message 1: the JSON packet with the failure
	if !strings.Contains(pr.Messages[0].Content.Text, "Root cause") {
		t.Fatalf("instructions missing: %s", pr.Messages[0].Content.Text)
	}
	packet := pr.Messages[1].Content.Text
	for _, want := range []string{"\"failedResults\"", "CARD_DECLINED", "\"caseHistories\"", "check out"} {
		if !strings.Contains(packet, want) {
			t.Fatalf("context packet missing %q:\n%s", want, packet)
		}
	}
}

// get_metric_series end-to-end: enable extraction, seed a metric attachment
// through the run lane, read the series back through the tool.
func TestE2EMCPMetricSeries(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)

	// The project must exist before the settings PUT (auto-create happens
	// at ingest; the toggle is per project) — one fixture run first.
	warm := t.TempDir()
	testoSeedRun(t, base, "e2e-met", "warm#1", warm, fmt.Sprintf(
		`cp %s/00-login-passed-result.json %s/`, fixtureDir, warm), 0)

	// Metric extraction is off by default — flip it for the project.
	req, _ := http.NewRequest(http.MethodPut,
		base+"/api/v1/projects/e2e-met/metrics/settings", //nolint:noctx // e2e seed
		strings.NewReader(`{"mode":"auto","dims":[{"key":"device","class":"identity"}]}`))
	req.Header.Set("Content-Type", "application/json")
	respH, err := http.DefaultClient.Do(req)
	if err != nil || respH.StatusCode != 200 {
		body := ""
		if respH != nil {
			b, _ := io.ReadAll(respH.Body)
			body = string(b)
		}
		t.Fatalf("metrics settings: %v %s", err, body)
	}
	respH.Body.Close()

	// A run carrying a CSV metric attachment (the carrier shapes live in
	// docs/guides/dashboards/ and internal/server/it_metrics_test.go).
	dir := t.TempDir()
	result := map[string]any{
		"uuid":       "mcp-metrics-1",
		"historyId":  "hist-mcp-metrics-1",
		"testCaseId": "tc-mcp-metrics-1",
		"name":       "boot is fast",
		"status":     "passed",
		"stage":      "finished",
		"start":      time.Now().Add(-2 * time.Second).UnixMilli(),
		"stop":       time.Now().UnixMilli(),
		"labels":     []map[string]string{{"name": "tag", "value": "mcp"}},
		"attachments": []map[string]string{
			// Long CSV carrier: declared text/csv, auto-detected by the exact
			// `metric,value` header pair (the +metrics marker would demand the
			// wide t-first shape — docs/guides/dashboards/ carrier table).
			{"name": "boot-metrics", "source": "boot.csv", "type": "text/csv"},
		},
	}
	rb, _ := json.Marshal(result)
	if err := os.WriteFile(filepath.Join(dir, "00-boot-result.json"), rb, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "boot.csv"),
		[]byte("metric,value,unit,device\nboot_ms,1234,ms,SN-MCP-1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// The fixtures pre-exist in the results dir (no self-copy): the
	// watcher's first scan flushes them after the settle window.
	testoSeedRun(t, base, "e2e-met", "met#1", dir, "true", 0)

	p := startMCP(t, bin, base, "e2e-met", "")

	// Extraction lands at ingest; poll the tool until points exist.
	deadline := time.Now().Add(15 * time.Second)
	for {
		res := p.callTool("get_metric_series", map[string]any{"metric": "boot_ms"})
		if res.IsError {
			t.Fatalf("get_metric_series errored: %s", res.Text)
		}
		var series struct {
			Data struct {
				Metric struct {
					Name string `json:"name"`
				} `json:"metric"`
				Series []struct {
					Points []struct {
						Value float64           `json:"value"`
						Unit  string            `json:"unit"`
						Dims  map[string]string `json:"dims"`
					} `json:"points"`
				} `json:"series"`
				Total int64 `json:"total"`
			} `json:"data"`
		}
		if err := json.Unmarshal([]byte(res.Text), &series); err != nil {
			t.Fatalf("series JSON: %v: %s", err, res.Text)
		}
		d := series.Data
		if d.Total > 0 && len(d.Series) > 0 && len(d.Series[0].Points) > 0 {
			pt := d.Series[0].Points[0]
			if pt.Value != 1234 || pt.Unit != "ms" || pt.Dims["device"] != "SN-MCP-1" {
				t.Fatalf("point = %+v, want 1234 ms device=SN-MCP-1", pt)
			}
			return // green
		}
		if time.Now().After(deadline) {
			t.Fatalf("no metric points after deadline: %s", res.Text)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// The scope matrix (auth mode keys): a viewer key's query tools answer,
// its mute is refused upstream (403 through the tool result); a triager
// key's mute and confirm land with REST-visible side effects.
func TestE2EMCPScopeEnforcement(t *testing.T) {
	base := startE2EServerAuthKeys(t)
	bin := testoramaBin(t)
	admin := "tor_admin_mcp_e2e"

	// Seed one failed run as admin (the checkout failure again).
	seedWithKey := func(project, key string) {
		dir := t.TempDir()
		out := &syncBuf{}
		cmd := exec.Command(bin, "run", //nolint:gosec // test-controlled fixture script
			"--api-url", base, "--api-key", key, "--project", project, "--testrun-ref", "s#1",
			"--results-dir", dir, "--format", "json",
			"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--batch-wait", "800ms",
			"--", "bash", bashScriptFile(t, fmt.Sprintf(
				`cp %s/01-checkout-failed-result.json %s/`, fixtureDir, dir)))
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Run(); err != nil {
			t.Fatalf("seed run (%s): %v\n%s", project, err, out.String())
		}
	}
	seedWithKey("e2e-scope", admin)

	// Mint the two principals whose matrix the test pins.
	mintKey := func(name, role string) string {
		body := fmt.Sprintf(`{"name":%q,"projects":["e2e-scope"],"role":%q}`, name, role)
		req, _ := http.NewRequest(http.MethodPost, //nolint:noctx // e2e mint
			base+"/api/v1/admin/keys", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+admin)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("mint %s: %v", name, err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != 201 {
			t.Fatalf("mint %s: %d: %s", name, resp.StatusCode, raw)
		}
		var created struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal(raw, &created); err != nil || created.Token == "" {
			t.Fatalf("mint %s: token missing: %s", name, raw)
		}
		return created.Token
	}
	viewerKey := mintKey("mcp-viewer", "viewer")
	triagerKey := mintKey("mcp-triager", "triager")

	// --- viewer: reads yes, writes no ----------------------------------------
	vp := startMCP(t, bin, base, "e2e-scope", viewerKey)
	var runs struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	runs = callToolJSON[struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}](vp, "list_testruns", map[string]any{})
	if len(runs.Data) != 1 {
		t.Fatalf("viewer list_testruns: %+v (a viewer key MUST read)", runs.Data)
	}
	denied := vp.callTool("mute_case", map[string]any{
		"case": "guest can check out", "reason": "should be forbidden"})
	if !denied.IsError {
		t.Fatalf("viewer mute_case must fail, got: %s", denied.Text)
	}
	if !strings.Contains(denied.Text, "403") && !strings.Contains(denied.Text, "forbidden") {
		t.Fatalf("viewer mute_case error must carry the upstream 403: %s", denied.Text)
	}

	// --- triager: mute + confirm land, side effects REST-visible -------------
	tp := startMCP(t, bin, base, "e2e-scope", triagerKey)
	var hist struct {
		Case struct {
			ID string `json:"id"`
		} `json:"case"`
	}
	hist = callToolJSON[struct {
		Case struct {
			ID string `json:"id"`
		} `json:"case"`
	}](tp, "get_case_history", map[string]any{"name": "guest can check out"})
	caseID := hist.Case.ID
	if caseID == "" {
		t.Fatal("get_case_history returned no case id")
	}
	if res := tp.callTool("mute_case", map[string]any{
		"case": "guest can check out", "reason": "triager via mcp", "until": "2d"}); res.IsError {
		t.Fatalf("triager mute_case errored: %s", res.Text)
	}
	var active struct {
		Data []struct {
			Reason string `json:"reason"`
		} `json:"data"`
	}
	apiGetJSONAuth(t, base, "/api/v1/projects/e2e-scope/mutes?case="+caseID, admin, &active)
	if len(active.Data) != 1 || active.Data[0].Reason != "triager via mcp" {
		t.Fatalf("triager mute side effect: %+v (caseID=%s)", active.Data, caseID)
	}

	// confirm a triage suggestion (async queue — poll as admin for the id).
	var sug struct {
		ID string `json:"id"`
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		var queue struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		apiGetJSONAuth(t, base, "/api/v1/projects/e2e-scope/triage/queue?state=open", admin, &queue)
		if len(queue.Data) > 0 {
			sug.ID = queue.Data[0].ID
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("triage queue empty after failed seed (as admin)")
		}
		time.Sleep(250 * time.Millisecond)
	}
	if res := tp.callTool("confirm_suggestion", map[string]any{
		"id": sug.ID, "note": "confirmed via mcp"}); res.IsError {
		t.Fatalf("triager confirm_suggestion errored: %s", res.Text)
	}
	var defects struct {
		Data []struct {
			Occurrences int64 `json:"occurrences"`
		} `json:"data"`
	}
	apiGetJSONAuth(t, base, "/api/v1/projects/e2e-scope/defects?state=known", admin, &defects)
	if len(defects.Data) == 0 || defects.Data[0].Occurrences < 1 {
		t.Fatalf("confirm created no known defect: %+v", defects.Data)
	}

	// viewer also sees the defect (read surface) through search_failures —
	// q matches the defect title, which confirm derives from the failure's
	// first message line ("expected 'OK' got 'CARD_DECLINED'").
	found := callToolJSON[struct {
		Data []struct {
			Title string `json:"title"`
		} `json:"data"`
	}](vp, "search_failures", map[string]any{"fingerprint_hint": "CARD_DECLINED"})
	if len(found.Data) == 0 {
		t.Fatal("viewer search_failures found nothing for 'checkout'")
	}
}

// --- shared helpers ------------------------------------------------------------

func keysOf(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// apiGetJSON fetches path (auth-none server) and decodes into out.
func apiGetJSON(t *testing.T, base, path string, out any) {
	t.Helper()
	apiGetJSONAuth(t, base, path, "", out)
}

// apiGetJSONAuth is apiGetJSON with an optional bearer token.
func apiGetJSONAuth(t *testing.T, base, path, token string, out any) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+path, nil) //nolint:noctx // e2e probe
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s: %d: %s", path, resp.StatusCode, body)
	}
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("GET %s: %v: %s", path, err, body)
	}
}

// startE2EServerAuthKeys boots the real server in auth mode keys with a
// known admin token (the scope-matrix lane; startE2EServer is none-mode).
func startE2EServerAuthKeys(t *testing.T) string {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	port := freePort(t)
	base := "http://127.0.0.1:" + fmt.Sprintf("%d", port)
	p := newE2EProc(bin, "serve", "--addr", "127.0.0.1:"+fmt.Sprintf("%d", port))
	p.cmd.Env = append(os.Environ(),
		"TESTORAMA_AUTH=keys",
		"TESTORAMA_ADMIN_TOKEN=tor_admin_mcp_e2e",
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(tmp, "store"),
		"TESTORAMA_DISK_CAP=1",
	)
	var logs syncBuf
	p.cmd.Stdout, p.cmd.Stderr = &logs, &logs
	// The server's cleanup is the helper's (design 6.1; at HEAD: the terminate
	// signal and one unbounded Wait): the group is ended and the one Wait
	// observed.
	p.start(t)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		req, _ := http.NewRequest(http.MethodGet, base+"/api/v1/health", nil) //nolint:noctx // probe
		req.Header.Set("Authorization", "Bearer tor_admin_mcp_e2e")
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return base
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("auth-keys server never became healthy; logs:\n%s", logs.String())
	return ""
}
