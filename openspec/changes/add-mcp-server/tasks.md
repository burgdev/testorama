## 1. MCP server

- [ ] 1.1 `testo mcp` subcommand: mark3labs/mcp-go stdio server, env-key auth against
      the scope model, tool registration from the service layer
- [ ] 1.2 Tools: list_testruns(filter,limit), get_testrun_results(id,status),
      get_case_history(name,window), search_failures(fingerprint_hint),
      get_defects(state,category), mute_case(case,reason,until),
      link_issue(defect_id,url), get_report_data(testrun_id)
- [ ] 1.3 Failure-analysis prompt template: injects recent failures + correlated
      defects + case history as structured context

## 2. Tests & commit

- [ ] 2.1 Integration: MCP tool round-trips against a real server (list → drill →
      action → verify side effect), scope enforcement (viewer can query but not mute)
- [ ] 2.2 Dual review, fix, commit
