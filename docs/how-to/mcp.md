# Connect LLM agents (MCP)

Testorama speaks the [Model Context Protocol](https://modelcontextprotocol.io)
in two shapes, with the **same 12 tools + prompt** behind both:

- **Hosted — `https://your-host/mcp`** (Streamable HTTP): agents configure
  a URL and a token header. Nothing to install — the server itself is the
  MCP endpoint, tools run in-process with the caller's credential.
- **Local stdio — `testo mcp`**: the binary speaks JSON-RPC over
  stdin/stdout as an MCP client's subprocess and talks HTTP to the server.

Both are thin wrappers over the public v1 REST API and return the API's
own JSON verbatim, so the [OpenAPI spec](../reference/index.md) doubles as
the tool documentation. There is no second service to deploy: one binary,
one key, one auth model — whichever credential the client sends (login
session, PAT or API key), **the server's scope model decides per call**.

## What agents get

| Tool | What it does | Scope needed |
| --- | --- | --- |
| `list_testruns(filter, limit)` | newest-first test run pages; RSQL filters (`verdict==failed`) | `testruns:read` |
| `get_testrun(id, include_results, failed_only)` | one run, optionally with (failed-only) results | `testruns:read` |
| `get_test_results(testrun_id, status, limit)` | a run's results with failure messages | `testruns:read` |
| `get_case_history(name, window)` | a case's results + window stats (retries, pass rate) | `testruns:read` |
| `search_failures(fingerprint_hint, state)` | defect register search (title = first failure line) | `read` |
| `get_defects(state, category)` | the defect register | `read` |
| `mute_case(case, reason, until)` | mute a case (side effect) | `mutes:write` |
| `unmute_case(case)` | lift a case's mutes (side effect) | `mutes:write` |
| `confirm_suggestion(id, note)` | confirm a triage suggestion → defect + policy mute | `triage:write` |
| `dismiss_suggestion(id, note)` | dismiss a triage suggestion | `triage:write` |
| `get_report_data(testrun_id, dataset, result_id)` | the **synthesized** report data — overview widgets, the test tree, timeline, or one result's full step tree with messages | `testruns:read` |
| `get_metric_series(metric, case, window, group_by)` | per-case metric history (the plot data) | `read` |

Plus one **prompt template**:

- `failure-analysis(testrun_id?, case_name?)` — injects the failed run, its
  failed results with full step trees and messages, the defect register and
  the failing cases' history as a structured JSON context, with
  root-causing instructions. The agent starts from data, not from
  "list the runs and guess".

Every tool also takes an optional `project` argument (see
[Multi-project keys](#multi-project-keys) below).

### The scope matrix

The MCP server never re-implements authorization: it forwards your key as a
Bearer token and **the server's scope model decides per call**
(`resource:action` grammar — see the auth chapter of the operations guide).
The practical matrix:

| Key role | Scopes | Query tools | Mute / confirm | Metric series |
| --- | --- | --- | --- | --- |
| `viewer` | `read:*` | ✅ | ❌ 403 (the tool call fails with the API's message + guidance) | ✅ |
| `triager` | `read:* defects:write triage:write mutes:write` | ✅ | ✅ | ✅ |
| `editor` | triager + `testruns:write filters:write reruns:write` | ✅ | ✅ | ✅ |
| `admin` | `*` | ✅ | ✅ | ✅ |

A viewer key that tries to mute sees the upstream 403 as a tool error —
the agent can read the guidance ("ask an admin to extend the key's scopes")
and tell the user, instead of half-acting.

## The hosted endpoint: `https://your-host/mcp`

`testorama serve` mounts the MCP endpoint at **`/mcp`** (Streamable HTTP:
POST carries JSON-RPC, responses stream as SSE, the handshake issues a
`Mcp-Session-Id` header, `GET` opens the listening stream, `DELETE`
terminates the session). Configure any MCP client with the URL plus a
token header — **no binary, no subprocess, no local install** on the agent
machine.

Authentication is a plain `Authorization: Bearer …` header carrying the
same credential you would use against the REST API — a login session
token, a PAT (`tor_…` from *Profile → Personal access tokens*) or a
project API key. The server's auth middleware resolves it **before the MCP
handshake** (unauthenticated requests get the API's own `401` +
`WWW-Authenticate` challenge), and every `tools/call` re-checks it
in-process — so the [scope matrix](#the-scope-matrix) above applies per
call, and revoking a token kills the next `/mcp` request, mid-session. No
OAuth flow is involved; a plain PAT is enough.

### pi

```console
$ pi mcp add testorama --url https://testorama.example.com/mcp \
    --bearer-token-env-var TESTORAMA_API_KEY
```

or in `~/.pi/agent/mcp.json`:

```json
{
  "mcpServers": {
    "testorama": {
      "url": "https://testorama.example.com/mcp",
      "headers": { "Authorization": "Bearer ${TESTORAMA_API_KEY}" }
    }
  }
}
```

### Claude Code

```console
$ claude mcp add --transport http testorama https://testorama.example.com/mcp \
    --header "Authorization: Bearer tor_…"
```

### Cursor

`.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "testorama": {
      "url": "https://testorama.example.com/mcp",
      "headers": { "Authorization": "Bearer tor_…" }
    }
  }
}
```

### Session behavior and limits

- **No default project on the hosted surface** — agents pass the `project`
  argument per call (the stdio server's `--project` default has no
  hosted equivalent; a server-wide default would be the wrong tenant's).
- Sessions idle for **30 minutes** are swept; a client can terminate
  cleanly with `DELETE /mcp` + the session id header. An open listening
  `GET` stream whose session was swept lingers until the client closes
  it — the session id is dead, so the next `POST` answers `404` honestly.
- Rate limits stack: every `/mcp` request crosses the API's auth
  middleware once (the mount's auth probe), and every `tools/call` a
  second time (its in-process API round-trip). In default config the
  binding cap is therefore the API's **pre-auth per-IP bucket —
  120 requests/min per client IP** (≈60 of them sustained tool calls,
  since each consumes two tokens); tool calls additionally land in the
  API's own per-key buckets. The `/mcp` plane's own **240 requests/min
  per session** bucket (keyed per client IP before the handshake) is the
  backstop for deployments that raise or disable the pre-auth allowance,
  not the limit you hit by default. Whichever bucket trips first answers
  `429` + `Retry-After`.
- **No cap on concurrent authenticated `GET` streams yet** (one listening
  stream per held-open connection; recorded as a slice-2 note).
- Behind a reverse proxy on **localhost**: keep the `Host` header loopback
  (`localhost:port`) or serve over a non-loopback bind — the transport's
  DNS-rebinding protection refuses loopback connections with non-loopback
  `Host` headers (`403`). Forwarded `Authorization` headers work as-is;
  front-auth/proxy-header setups behave exactly like the REST API's.

> **Coming next (slice 2):** a delegated OAuth/OIDC login for MCP clients
> — built-in authorize endpoint plus external issuers, Zitadel-compatible
> by configuration — composing with the plain Bearer auth above, never
> replacing it.

## Running the stdio server locally

```console
$ testorama mcp --api-url http://127.0.0.1:8080 --project demo
```

Flags mirror the CLI family, with `TESTORAMA_*` env fallbacks (an env-only
setup works for every MCP client — no flags needed):

| Flag | Env | Default | Meaning |
| --- | --- | --- | --- |
| `--api-url` / `-a` | `TESTORAMA_API_URL` | `http://127.0.0.1:8080` | server origin |
| `--api-key` / `-k` | `TESTORAMA_API_KEY` | *(empty)* | the same key the CLI uses; empty for auth mode `none` |
| `--project` / `-p` | `TESTORAMA_PROJECT` | *(empty)* | default project; tools accept a per-call `project` |
| `--timeout` | — | `30s` | per-request HTTP timeout |

> **Which URL?** `testorama serve` without `--addr` binds a loopback port
> picked at random and prints the real URL in its boot banner — copy that
> into `TESTORAMA_API_URL`, or pin the port with `serve --addr 127.0.0.1:8080`.

Protocol discipline: stdout carries JSON-RPC only (the MCP client owns it);
log lines go to stderr as structured slog. Never pipe other output into
`testo mcp`.

## Configuring MCP clients

### Claude Desktop

`Settings → Developer → Edit Config` (`claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "testorama": {
      "command": "/usr/local/bin/testorama",
      "args": ["mcp"],
      "env": {
        "TESTORAMA_API_URL": "http://127.0.0.1:8080",
        "TESTORAMA_API_KEY": "tor_ci_…",
        "TESTORAMA_PROJECT": "demo"
      }
    }
  }
}
```

Find the binary path with `command -v testorama` (or point at your build:
`/path/to/repo/bin/testorama`). Restart Claude Desktop after editing.

### Any stdio MCP client

The server speaks newline-delimited JSON-RPC 2.0 over stdio:
`initialize` → `notifications/initialized` → `tools/list` /
`tools/call` / `prompts/get`. Smoke-test it by hand:

```console
$ printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2026-07-28","capabilities":{},"clientInfo":{"name":"smoke","version":"0"}}}' \
  '{"jsonrpc":"2.0","method":"notifications/initialized"}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' \
  | testorama mcp --project demo | python3 -m json.tool --json-lines
```

## Multi-project keys

A key scoped to several projects (or a wildcard project) sees them all —
agents pass the `project` argument per call. With no per-call argument the
server default (`--project` / `TESTORAMA_PROJECT`) applies; with neither,
tool calls fail with an actionable error rather than guessing.

## Example: agent debugging a red run

> **User:** CI is red on demo — figure out what broke.
>
> **Agent** (`list_testruns filter=verdict==failed`): one failed run
> `l7f3…`, counters failed=2.
> **Agent** (`get_testrun id=l7f3… include_results=true failed_only=true`):
> two failures; `guest can check out` failed with
> "expected 'OK' got 'CARD_DECLINED'".
> **Agent** (`get_report_data testrun_id=l7f3… dataset=result result_id=r42…`):
> the step tree — step "pay" failed after "add item to cart" passed.
> **Agent** (`search_failures fingerprint_hint=CARD_DECLINED`): a **known**
> defect with 14 occurrences — payment provider incident.
> **Agent** (`get_case_history name="guest can check out"`): failed today,
> passed yesterday — correlated, not flaky (0 retries in window).
> **Agent:** *"The failure matches known defect
> `expected 'OK' got 'CARD_DECLINED'` (payment provider incident, 14
> occurrences). It's tracked; I'd mute the case for 7 days so CI noise
> clears — want me to call `mute_case`?"*

Actions are the agent's *proposal*, not silent side effects — but when the
user says yes, the agent has the tool for it. Start the same investigation
with the `failure-analysis` prompt to hand the agent the full packet in one
step.
