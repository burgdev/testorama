# analytics Specification

## Purpose
TBD - created by archiving change add-pluggable-analytics. Update Purpose after archive.
## Requirements

### Requirement: Zero telemetry by default
A deployment with no analytics and no error DSN configured SHALL make
exactly zero outbound requests the operator did not configure: no
check-in, no version ping, no usage stats, no crash reports, no
beacon. The SPA shell SHALL serve byte-identical to the built bundle
(no injected tags, the base CSP unchanged), no analytics provider
adapter SHALL initialize, and the TUI proxy endpoints SHALL drop
every event without forwarding. A test SHALL boot a fresh server,
load the SPA surface and assert zero unexpected connections.

#### Scenario: Fresh boot phones home never
- **WHEN** a server boots with default configuration and a client loads the SPA and the read endpoints
- **THEN** no outbound connection is attempted anywhere, the served shell equals the embedded bundle document, and the CSP is the locked-down baseline


### Requirement: Global analytics config, native providers only
Analytics SHALL be deployment-global configuration (`[analytics]` in
testorama.toml or `TESTORAMA_ANALYTICS_*` env; boot-time only), with
exactly two NATIVE providers: `umami` and `plausible`: plus the
default `none`. Every other tool SHALL be a plugin build registering
through the provider registry, never a config token. Configuration
SHALL validate loudly at boot: unknown provider tokens, a provider
without both `script_url` and `site_id`, stray values next to
`provider = "none"`, and non-http(s) or non-absolute script URLs are
errors.

#### Scenario: Half-configured analytics refuses to boot
- **WHEN** the config sets a provider but not both script_url and site_id (or sets script_url without a provider)
- **THEN** configuration resolution fails at boot naming the offending knob

#### Scenario: Unknown provider is not a config token
- **WHEN** the config sets provider = "matomo"
- **THEN** boot fails listing the native set and pointing at the plugin system


### Requirement: The provider seam mirrors the plugin protocol
The provider seam SHALL match the plugin-platform protocol methods
1:1 (openspec add-plugin-platform: plugins speak public JSON-RPC,
never internal signals): `analytics.describe` (script tag, CSP
origins, config schema fragment for one resolved configuration; an
error is a boot-refusal) and `analytics.forwardEvent` (one server-side
event). Every type crossing the seam SHALL be plain JSON-shaped data,
and the provider package SHALL NOT import server/config internals -
so the compiled-in adapters lift into protocol-speaking processes
with zero reshaping.

#### Scenario: The seam is liftable
- **WHEN** the add-plugin-platform lane moves a provider behind stdio JSON-RPC
- **THEN** the describe/forwardEvent method shapes and payload types are unchanged: only the transport moves


### Requirement: Auto-pageview disabled, route names only (data-content ban)
Provider script tags injected into the SPA shell SHALL disable
auto-pageview tracking: Umami's tag SHALL carry
`data-auto-pageview="false"`; Plausible SHALL only accept the manual
script variant (`script.manual.js` or a manual combo: the
auto-tracking `script.js` is refused at boot). The SPA shim SHALL
track the ROUTE NAME (`to.name`; settings carries the section), never
the resolved path, and events SHALL carry feature variants only
(compare_mode, filter_applied, export_used, grouping_used with their
whitelisted property keys). No user identifiers, no test data
content, no project/run/test names.

#### Scenario: Plausible auto-tracking script refused
- **WHEN** a deployment configures plausible with the default auto-tracking script URL
- **THEN** the server boots with analytics OFF, loudly (log + event-stream alarm), naming the manual variant as the fix

#### Scenario: Route names, never paths
- **WHEN** the SPA navigates to /projects/acme/testruns/42/report
- **THEN** the tracked pageview is the route name "testrun-report", and nothing containing the project or run id is transmitted


### Requirement: Shell injection point + CSP extension in core
The server SHALL own the generic `<head>` injection point: when a
native provider is configured, its script tag is injected before
`</head>` in the SPA shell document; when an error DSN is configured,
a `<meta name="testorama-errors-dsn">` tag is injected (no inline
scripts: the CSP keeps no inline carve-outs). The CSP SHALL extend
exactly two directives: the script's origin joins `script-src`, the
provider's beacon origin and the error-DSN ingest origin join
`connect-src`; every other directive is unchanged.

#### Scenario: Unconfigured shell is untouched
- **WHEN** no analytics and no error DSN are configured
- **THEN** the shell document and CSP serve exactly as built


### Requirement: The TUI proxy lane (server forwards, closed grammar)
The TUI SHALL NOT integrate an analytics SDK. The server SHALL expose
`GET /api/v1/analytics/active` (the TUI's once-on-connect check;
`active:false` means the TUI never sends another analytics call) and
`POST /api/v1/analytics/event` (fire-and-forget, 204 always; the
server forwards to the configured provider's server-side API or
silently drops when analytics is unset). Both SHALL authenticate with
the session/PAT the TUI already holds at `results:read`: no new
scope. The proxy SHALL forward a CLOSED event grammar only
(tui_view, tui_connected, compare_mode, filter_applied, export_used,
grouping_used, with whitelisted property keys and short string
values); anything else drops. A TUI User-Agent on the active check
SHALL fire exactly one `tui_connected` event per server process, only
when analytics is configured.

#### Scenario: Offline TUI is naturally silent
- **WHEN** the TUI runs against a local file (no server)
- **THEN** no analytics endpoint exists, no call is made

#### Scenario: Smuggled payloads never forward
- **WHEN** a client posts a valid-grammar event with a non-whitelisted property key or an unknown event name
- **THEN** the endpoint answers 204 and forwards only the whitelisted grammar (nothing else)


### Requirement: Sentry-compatible error tracking hard-wired in core
Error tracking SHALL be core wiring (never part of the analytics
plugin): a `[errors]` DSN (Sentry SaaS or the API-compatible
self-hosted GlitchTip) initializes the Go SDK in `cmd` main() BEFORE
any command dispatch: config parse, DB open, migration failures and
boot panics are captured: hooking panic recovery (request
middleware) and error-return paths (the process logger's error-level
bridge). The SPA SDK init SHALL be the first thing its entry module
does (before the app mounts), gated on the injected meta tag. An
empty DSN SHALL leave both SDKs as compiled-in no-ops: nothing
initializes, zero outbound requests. Error events only: no tracing,
no sessions, no replays.

#### Scenario: Crash before the server boots is captured
- **WHEN** a migration or config error aborts a configured deployment's boot
- **THEN** the error is reported to the configured DSN before the process exits

#### Scenario: Empty DSN is a true no-op
- **WHEN** a deployment leaves errors.dsn empty
- **THEN** no SDK initializes, no outbound request is made, and the shell carries no error-DSN meta tag
