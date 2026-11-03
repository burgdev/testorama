# MCP server: testo mcp stdio with typed tools for LLM agents

## Why

LLM agents (Claude, GPT, Copilot, local models) are becoming the primary debugging tool for
test failures — but they can only interact with test systems through raw HTTP or CLI text.
An MCP (Model Context Protocol) server makes Testorama the first test platform where agents
get typed, structured tool calls: query test runs, drill into failures, check defect
correlation, mute flaky tests. Nobody in the space has this.

## What Changes

`testo mcp` subcommand: runs a stdio MCP server (mark3labs/mcp-go, MIT) wrapping the
existing query/triage/report service layer. Tools: list_testruns, get_testrun_results,
get_case_history, search_failures, get_defects, mute_case, link_issue, get_report_data.
Resources: test run summaries, case details. Prompts: failure-analysis starter (context:
test run + failing results + correlated defects). Auth: same API key system (env var for
stdio; the server validates against the auth middleware's scope model).

## Capabilities

### New Capabilities
- `mcp-server`: MCP tool server for LLM agent debugging
