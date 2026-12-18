import Tabs from '@theme/Tabs'
import TabItem from '@theme/TabItem'

# Connect LLM agents (MCP)

Testorama speaks the [Model Context Protocol](https://modelcontextprotocol.io)
in two shapes, same tools behind both:

- **Hosted, `https://your-host/mcp`** (Streamable HTTP): a URL plus
  a token header; nothing to install.
- **Local stdio, `testo mcp`**: JSON-RPC over stdin/stdout as an MCP
  client's subprocess.

Thin wrappers over the v1 REST API returning its JSON verbatim, so the
[API reference](/api/testorama-api) doubles as the tool docs (full-screen: [explorer](pathname:///api-reference/)).
Whichever credential the client sends, **the server's scope model
decides per call**; there is no separate MCP permission model.

## The tools

| Tool | What it does |
| --- | --- |
| `list_testruns(filter, limit)` | newest-first testrun pages; RSQL filters |
| `get_testrun(id, include_results, failed_only)` | one run, optionally with (failed-only) results |
| `get_test_results(testrun_id, status, limit)` | a run's results with failure messages |
| `get_case_history(name, window)` | a testcase's results + pass-rate stats |
| `search_failures(hint, state)` / `get_defects(…)` | the defect register |
| `mute_case` / `unmute_case` / `confirm_suggestion` / `dismiss_suggestion` | mutes and triage actions (`mutes:write`, `triage:write`) |
| `get_report_data(testrun_id, dataset, result_id)` | the synthesized report: overview, tree, timeline, step trees |
| `get_metric_series(metric, case, window)` | per-case metric history |

Every tool takes an optional `project` argument (no hosted default:
a server-wide default would be the wrong tenant's). One **prompt
template** ships: `failure-analysis(testrun_id?)` injects the
failed run, its failures with step trees, the defect register, and
case history as structured context, so the agent starts from data.

A viewer-scoped key reads everything but cannot act (a mute attempt
surfaces the API's own 403 with its guidance); a triager-scoped key
covers the triage loop end to end (scope grammar:
[Use the API](api.md)).

## Configure a client

<Tabs>
<TabItem value="pi" label="pi">


```console
$ pi mcp add testorama --url https://testorama.example.com/mcp \
    --bearer-token-env-var TESTORAMA_API_KEY
```

</TabItem>
<TabItem value="claude-code" label="Claude Code">


```console
$ claude mcp add --transport http testorama \
    https://testorama.example.com/mcp \
    --header "Authorization: Bearer tor_…"
```

</TabItem>
<TabItem value="cursor-any-url-client" label="Cursor / any URL client">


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

</TabItem>
<TabItem value="stdio-any-client" label="stdio (any client)">


```console
$ testo mcp --api-url http://127.0.0.1:8080 --project demo
```
Flags mirror the CLI family, with `TESTORAMA_*` env fallbacks.

</TabItem>
</Tabs>

## Sessions and limits

- Sessions idle for **30 minutes** are swept; terminate cleanly via
  `DELETE /mcp` plus the session id header.
- Rate limits stack: each `/mcp` request crosses the API's auth
  middleware once, each `tools/call` a second time; the practical
  cap is the API's pre-auth per-IP bucket (600 req/min, about 300
  sustained tool calls). Whichever trips first answers `429` +
  `Retry-After`.
- Behind a proxy on localhost, keep the `Host` header loopback (the
  transport's DNS-rebinding protection refuses otherwise).

## Example: debugging a red run

> **User:** CI is red on demo, figure out what broke.
>
> **Agent** (`list_testruns filter=verdict==failed`): one failed
> run. (`get_testrun … failed_only=true`): `guest can check out`
> failed with "expected 'OK' got 'CARD_DECLINED'".
> (`search_failures`): a **known** defect, 14 occurrences, payment
> provider incident. (`get_case_history`): failed today, passed
> yesterday, correlated, not flaky.
> **Agent:** *"Known defect, 14 occurrences. Want me to mute the case
> for 7 days so CI noise clears?"*

Actions are proposals, never silent side effects; when the user says
yes, the agent has the tool for it.

## Single sign-on and issuer tokens

- **Browser sessions**: with OIDC single sign-on configured (walkthrough:
  [Authentication](../self-hosting/auth.md#single-sign-on-oidc)), the
  SSO session cookie is accepted on `/mcp` alongside the Bearer
  header. Agents and CLIs keep using PATs; the two paths never interfere.
- **Bearer access tokens from your OIDC issuer** (resource-server
  mode): agents already holding an IdP access token present it
  directly; Testorama validates it against the issuer (JWT via JWKS,
  or opaque tokens via RFC 7662 introspection when a client id is
  configured) and never issues tokens itself. Off by default; the
  three `mcp_oidc_*` knobs ([configuration](../self-hosting/configuration.md))
  turn it on. Identity maps onto existing users through the same
  permanent (issuer, subject) binding the SSO flow maintains; this
  lane never creates or re-roles an account itself (accounts are
  created at the login plane, under `TESTORAMA_OIDC_AUTO_CREATE_USERS`).
  Queued follow-up: a full MCP-client OAuth
  flow; Bearer tokens work alongside it, never replacing it.
