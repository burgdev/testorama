# Developers

What you can build on Testorama, plus the recipes for working on
Testorama itself. The first three surfaces below are public and
versioned; the audit recipe is for contributors to the web UI.

| You want to | Use | Start |
| --- | --- | --- |
| Script, integrate, or build a client | the REST API (`/api/v1`), OpenAPI-spec'd, token auth | [Use the API](api.md) |
| Teach Testorama a format, transform results, extend ingest | a plugin: any language, a process, stdio JSON-RPC | [Write a plugin](write-a-plugin.md) |
| Give an LLM agent your test results | the MCP endpoint (hosted or stdio), 12 tools + a failure-analysis prompt | [Connect LLM agents](mcp.md) |
| Hunt look-and-feel regressions across the whole UI matrix | the frontend audit sweep (on demand, never a gate) | [Run the frontend audit](frontend-audit.md) |
| Run the gates, read their lines, or fix a flaky test | the test strategy: the tiers, the seven laws, the rig, the slots, the batteries | [Read the test strategy](test-strategy.md) |

## The surfaces

- **The API** is the same API the web UI and the CLI use; every
  screen you see is a documented endpoint. Browse it in the
  [HTTP API reference](/api/testorama-api) (or the standalone
  [full-screen explorer](pathname:///api-reference/)).
- **Plugins** are separate processes Testorama spawns and talks to
  over newline-delimited JSON-RPC 2.0 on stdin/stdout. No linking, no
  shared memory, closed-source-friendly, any language that can read
  lines and print JSON. Operating them (config, tokens, the admin
  API) is the [operator page](../self-hosting/plugins.md).
- **The MCP endpoint** mounts at `/mcp` on your server or runs as
  `testo mcp` locally, thin wrappers over the same REST API, so the
  OpenAPI spec doubles as the tool documentation.

## Conventions worth knowing first

- **Auth is one model**: a login session, a personal access token, or
  an API key, sent as `Authorization: Bearer …`. The server's scope
  model (`resource:action`) decides per call; there is no separate
  plugin or MCP permission model.
- **The vocabulary** is testrun / testcase / result / defect; see
  [Concepts](../concepts.md); the [glossary](../reference/glossary.md)
  defines every term.
- **Errors are envelopes**: a stable `error` code, a human
  `message`, and often a `guidance` field naming the fix.
- **The SQLite write pool is one connection**: nothing inside a write
  transaction touches that pool again (an audit writer included), so
  audit rows follow the commit, never precede it; a failed audit row
  is logged and never undoes the save it records.
- **Audit writes are bounded**: the audit writer gives a row write 30 s
  on the caller's context; a write the pool cannot serve in that budget
  is given up and logged (`audit: write failed`, the action named), so
  a starved pool never pins the request. The audited operation stands.
