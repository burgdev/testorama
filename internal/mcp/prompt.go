// prompt.go — the failure-analysis prompt template (design decision:
// context injection). Instead of the agent starting from "list the runs,
// guess filters", prompts/get failure-analysis assembles the investigation
// packet server-side — the failed test run, its failed results WITH the
// synthesized step trees and messages (the same documents get_report_data
// serves), the defect register for correlation, and the failing cases'
// history with flakiness math — and renders it as a structured prompt the
// agent can act on immediately. All data flows through the public API with
// the server's key: the same scopes apply.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// registerFailureAnalysisPrompt wires the failure-analysis template.
func registerFailureAnalysisPrompt(s *server.MCPServer, e *env) {
	s.AddPrompt(mcp.NewPrompt("failure-analysis",
		mcp.WithPromptDescription(
			"Failure-analysis starter: injects the test run, its failed results with full step "+
				"trees and messages, the defect register and the failing cases' history as JSON "+
				"context, plus the instructions for root-causing and proposing triage actions."),
		mcp.WithArgument("testrun_id",
			mcp.ArgumentDescription("the test run to analyze (default: the most recent failed run)")),
		mcp.WithArgument("case_name",
			mcp.ArgumentDescription("focus on one case (name, full name, stable key or id); default: all failed cases")),
		mcp.WithArgument("project", mcp.ArgumentDescription(
			"project id (defaults to the server's TESTORAMA_PROJECT)")),
	), func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		args := req.Params.Arguments // map[string]string (string args in this protocol)
		strArg := func(k string) string { return args[k] }
		project, err := e.projectOf(strArg("project"))
		if err != nil {
			return nil, err
		}
		focus := strArg("case_name")

		packet, err := e.analysisPacket(ctx, project, strArg("testrun_id"), focus)
		if err != nil {
			return nil, err
		}
		name := packet.TestRunLabel()
		return mcp.NewGetPromptResult(
			"Failure analysis context: "+name,
			[]mcp.PromptMessage{
				mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(analysisInstructions(name, focus))),
				mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(packet.JSON())),
			},
		), nil
	})
}

// analysisInstructions is the directive half of the prompt: what to do with
// the context. Written for an agent that has the tool list available for
// follow-ups (narrower windows, other runs, actions).
func analysisInstructions(runLabel, focus string) string {
	focusLine := ""
	if focus != "" {
		focusLine = "The user asked to focus on case " + focus + ".\n"
	}
	return "Analyze the Testorama test failures in the test run " + runLabel + ".\n" + focusLine +
		`A second message carries the investigation packet as JSON:
  - testrun: the run (verdict, counters, properties, finish reason)
  - failedResults: the failed/broken results (status, duration, message, ids)
  - resultDetails: up to 3 of those results' full synthesized documents —
    the step tree with per-step statuses and statusDetails messages,
    parameters and labels (the same data the report viewer renders)
  - defects: the project's defect register (fingerprints, states,
    occurrences) for correlation with the failures above
  - caseHistories: per-case result history with flakiness math

Work through it:
1. Root cause: read the failing steps bottom-up (the deepest failing step
   and its message usually carry the cause); use parameters to separate
   environments.
2. Correlate: does a known defect's fingerprint/message match? A match
   means known breakage — check its state before proposing anything new.
3. Flakiness: if caseHistories shows intermittent passing (case.flaky true,
   retries present, passRate between 0 and 100), suspect
   infrastructure/timing, not the product.
4. Propose the action, do not take it silently:
   - recurring product failure, no defect yet → confirm_suggestion (if a
     triage suggestion exists) or report the fingerprint for defect creation
   - flaky infra noise → mute_case with a reason and an until (e.g. 7d)
   - known defect → reference it; no new action
   State what you would call and why; the user executes.`
}

// analysisPacket is the assembled context. RawMessage fields keep the API's
// own documents verbatim (zero re-encoding), exactly like the tools.
type analysisPacket struct {
	TestRun       json.RawMessage   `json:"testrun"`
	FailedResults json.RawMessage   `json:"failedResults"`
	ResultDetails []json.RawMessage `json:"resultDetails"`
	Defects       json.RawMessage   `json:"defects"`
	CaseHistories []caseHistoryView `json:"caseHistories"`
}

type caseHistoryView struct {
	Case     caseSummary     `json:"case"`
	History  json.RawMessage `json:"history"`
	Retries  int             `json:"retries"`
	PassRate float64         `json:"passRate"`
}

type testRunBrief struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Verdict string `json:"verdict"`
}

// TestRunLabel names the run for the prompt description ("run <id>" or its
// title when set).
func (p *analysisPacket) TestRunLabel() string {
	var b testRunBrief
	_ = json.Unmarshal(p.TestRun, &b)
	if b.Title != "" {
		return b.Title + " (" + b.ID + ")"
	}
	if b.ID != "" {
		return b.ID
	}
	return "?"
}

// JSON renders the packet compactly (prompt messages are prose-safe one-liners).
func (p *analysisPacket) JSON() string {
	b, err := json.Marshal(p)
	if err != nil {
		return `{"error":"encode packet: ` + err.Error() + `"}`
	}
	return string(b)
}

// analysisPacket assembles the investigation packet with bounded fan-out:
// up to 3 result detail documents (the deepest step trees matter most, and
// prompt messages must stay digestible), up to 5 case histories, the
// newest failed run unless the caller pinned one.
func (e *env) analysisPacket(ctx context.Context, project, testRunID, focus string) (*analysisPacket, error) {
	// 1. The run: pinned id, else the most recent failed verdict, else the
	// most recent run at all (the "why is CI red" case may be a passed
	// verdict with broken retries worth reading).
	var runRaw json.RawMessage
	if testRunID != "" {
		raw, err := e.get(ctx, e.pathOf(project, "/testruns/"+url.PathEscape(testRunID), nil))
		if err != nil {
			return nil, fmt.Errorf("failure-analysis: testrun %s: %w", testRunID, err)
		}
		runRaw = raw
	} else {
		for _, filter := range []string{"verdict==failed", ""} {
			q := url.Values{}
			if filter != "" {
				q.Set("filter", filter)
			}
			q.Set("limit", "1")
			q.Set("order", "created:desc")
			raw, err := e.get(ctx, e.pathOf(project, "/testruns", q))
			if err != nil {
				return nil, fmt.Errorf("failure-analysis: list testruns: %w", err)
			}
			var list struct {
				Data []json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(raw, &list); err != nil {
				return nil, fmt.Errorf("failure-analysis: decode testruns: %w", err)
			}
			if len(list.Data) > 0 {
				runRaw = list.Data[0]
				break
			}
		}
	}
	if runRaw == nil {
		return nil, fmt.Errorf("failure-analysis: project %q has no test runs to analyze", project)
	}
	// The detail endpoint wraps the run in {"data": …} — unwrap before
	// reading the id (a bare decode sees an empty id and every follow-up
	// path degrades to /testruns//…).
	var envelope struct {
		Data testRunBrief `json:"data"`
	}
	if err := json.Unmarshal(runRaw, &envelope); err != nil {
		return nil, fmt.Errorf("failure-analysis: decode testrun: %w", err)
	}
	brief := envelope.Data

	// 2. The failed/broken results.
	q := url.Values{}
	q.Set("filter", "status==failed,status==broken")
	q.Set("limit", "10")
	resultsRaw, err := e.get(ctx, e.pathOf(project, "/testruns/"+url.PathEscape(brief.ID)+"/results", q))
	if err != nil {
		return nil, fmt.Errorf("failure-analysis: failed results: %w", err)
	}
	var rl resultList
	if err := json.Unmarshal(resultsRaw, &rl); err != nil {
		return nil, fmt.Errorf("failure-analysis: decode results: %w", err)
	}
	// Focus filter: only the named case's results when the caller pinned one.
	if focus != "" {
		c, err := e.resolveCase(ctx, project, focus)
		if err != nil {
			return nil, fmt.Errorf("failure-analysis: %w", err)
		}
		var kept []resultItem
		for _, r := range rl.Data {
			if r.CaseID == c.ID {
				kept = append(kept, r)
			}
		}
		rl.Data = kept
		if raw, err := json.Marshal(resultList{Data: rl.Data, Page: rl.Page}); err == nil {
			resultsRaw = raw
		}
	}

	// 3. Step trees for the first few failures (the viewer's synthesized
	// documents — same as get_report_data dataset=result).
	packet := &analysisPacket{TestRun: runRaw, FailedResults: resultsRaw}
	for i, r := range rl.Data {
		if i >= 3 {
			break
		}
		raw, err := e.get(ctx, "/testruns/"+url.PathEscape(brief.ID)+
			"/report/awesome/data/test-results/"+url.PathEscape(r.ID)+".json")
		if err != nil {
			// A missing detail document must not sink the packet — the
			// list row still carries the message.
			packet.ResultDetails = append(packet.ResultDetails, json.RawMessage(
				fmt.Sprintf(`{"resultId":%q,"error":%q}`, r.ID, err.Error())))
			continue
		}
		packet.ResultDetails = append(packet.ResultDetails, raw)
	}

	// 4. The defect register for correlation. Review polish: bounded and
	// explicit — the default 50-row page silently hid older defects from
	// correlation; 200 newest + the page total in the envelope tell the
	// agent when the register is bigger than the packet.
	dq := url.Values{}
	dq.Set("limit", "200")
	defectsRaw, err := e.get(ctx, e.pathOf(project, "/defects", dq))
	if err != nil {
		return nil, fmt.Errorf("failure-analysis: defects: %w", err)
	}
	packet.Defects = defectsRaw

	// 5. Case histories (bounded, deduped by case).
	seen := map[string]bool{}
	hq := url.Values{}
	hq.Set("filter", "created=ge="+strconv.FormatInt(time.Now().Add(-30*24*time.Hour).UnixMilli(), 10))
	hq.Set("limit", "500")
	for _, r := range rl.Data {
		if len(packet.CaseHistories) >= 5 {
			break
		}
		if seen[r.CaseID] {
			continue
		}
		seen[r.CaseID] = true
		var cl caseList
		cq := url.Values{}
		cq.Set("filter", "id=="+rsqlValue(r.CaseID))
		cq.Set("limit", "5")
		if err := e.client(ctx).Call(ctx, "GET", e.pathOf(project, "/testcases", cq), "", nil, &cl, nil); err != nil || len(cl.Data) == 0 {
			continue // case summary is enrichment; history works without it
		}
		hist, err := e.get(ctx, e.pathOf(project, "/testcases/"+url.PathEscape(r.CaseID)+"/results", hq))
		if err != nil {
			continue
		}
		var h resultList
		if err := json.Unmarshal(hist, &h); err != nil {
			continue
		}
		retries, passed := 0, 0
		for _, item := range h.Data {
			if item.RetryOf != "" {
				retries++
			}
			if item.Status == "passed" {
				passed++
			}
		}
		pct := 0.0
		if len(h.Data) > 0 {
			pct = 100 * float64(passed) / float64(len(h.Data))
		}
		packet.CaseHistories = append(packet.CaseHistories, caseHistoryView{
			Case: cl.Data[0], History: hist, Retries: retries, PassRate: pct,
		})
	}
	return packet, nil
}
