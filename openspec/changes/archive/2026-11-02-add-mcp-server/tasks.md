## 1. MCP server

- [x] 1.1 `testo mcp` subcommand: mark3labs/mcp-go stdio server, env-key auth against
      the scope model, tool registration from the service layer
- [x] 1.2 Tools: list_testruns(filter,limit), get_testrun_results(id,status),
      get_case_history(name,window), search_failures(fingerprint_hint),
      get_defects(state,category), mute_case(case,reason,until),
      link_issue(defect_id,url), get_report_data(testrun_id)
      [final inventory per tasking: list_testruns, get_testrun(include_results,
      failed_only), get_test_results, get_case_history, search_failures,
      get_defects, mute_case/unmute_case, confirm_suggestion/dismiss_suggestion,
      get_report_data(dataset: overview|tree|timeline|result), get_metric_series;
      link_issue dropped — defect links land via confirm_suggestion's defect flow]
- [x] 1.3 Failure-analysis prompt template: injects recent failures + correlated
      defects + case history as structured context

## 2. Tests & commit

- [x] 2.1 Integration: MCP tool round-trips against a real server (list → drill →
      action → verify side effect), scope enforcement (viewer can query but not mute)
      [cmd/testorama/mcp_e2e_test.go: TestE2EMCPToolsAndDrillDown,
      TestE2EMCPMetricSeries, TestE2EMCPScopeEnforcement — real server, MCP
      subprocess, JSON-RPC over stdio]
- [x] 2.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->

## Follow-ups (review, recorded)

- [ ] offset exposure on list tools (server MaxLimit=1000 makes >1000-row  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      paging unreachable via tools today)
- [ ] e2e: assert clean-exit-on-stdin-EOF (subprocess kill in cleanup only)  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
- [ ] viewer key calling get_report_data (report mount guard via MCP)  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
- [ ] concurrent tool calls on one server  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
