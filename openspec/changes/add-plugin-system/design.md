## Context

Split from the former omnibus (JS Actions + UI mounts → add-js-actions-ui). Specs: 07
(trust tiers, envelopes, backpressure, schedules), 01 (canonical registry), 10 (payload
versions), 09 (secret tokens).

## Goals / Non-Goals

**Goals:** one echo sidecar proves the full loop (register → events → transform → DLQ
redelivery); SDK types are the single payload source. **Non-Goals:** JS Actions, iframe
mounts, gRPC, WASM execution (interfaces only), marketplace.

## Decisions

Dispatcher = second consumer of event_outbox; budget/async-worker per spec 07; tokens
rotated on re-register; digests pinned in config.

## Slice 1 decisions (plugin core — recorded where spec 07 / the proposal defer)

Implemented in `internal/plugin` (+ typed `plugins.yaml` in `internal/config`, reference
plugin in `examples/plugins/hello`, operator/author docs in
`docs/explanation/plugins.md`). Where the change's material defers or spec 07 is
draft-level, these are the decisions now in force:

**D-S1.1 — Lane shape for v1: host-managed stdio subprocess, not self-registered HTTP.**
Spec 07's sidecar lane is "self-registered service, HTTP/JSON". Slice 1 implements the
same trust tier (own process, full I/O) as a *host-managed* subprocess speaking
newline-delimited JSON-RPC 2.0 over stdin/stdout (stderr = captured diagnostics, never
protocol; 64 MiB line cap). Rationale: config-dir discovery composes with the existing
layered config (no registration round-trip to secure before tokens exist — the HTTP
registration API + rotating tokens are task 1.1's slice-2 half), and the wire maps 1:1
onto the MCP-stdio framing family non-Go authors already know. The HTTP webhook
*delivery* lane (event outbox consumer → plugin URLs, DLQ) is unchanged slice-2 work;
a plugin may be both (process now, webhook endpoint later) — same manifest.

**D-S1.2 — Manifest: `api:` semver range replaces spec 07's `contract` + `api_versions`.**
One expression ("`>=1.0.0 <2.0.0`", caret/tilde/wildcards supported, grammar in
`internal/plugin/semver.go`) instead of a major int + dated-API list. Host plugin API =
`1.0.0`, supported range major-pinned. Two gates: manifest range must contain the host
API (load-time), and the initialize result must echo the host-proposed version exactly
(handshake-time). Both refusals are `IncompatibleError`s naming plugin id + its
range/version and host version + supported range. Spec 07's dated `api_versions`
re-enter when plugins call back into dated HTTP APIs (slice 2).

**D-S1.3 — Handshake identity + capability equality.** The initialize result must
report the manifest's id and EXACTLY its capabilities (sorted-set equality). A
manifest/process mismatch is a permanent refusal (`ProtocolError` carrying the plugin's
stderr tail). Strict equality beats "subset" for determinism; declaration order is not
semantic.

**D-S1.4 — Crash handling: backoff restart + two-streak circuit breaker.** Backoff
250 ms doubling to 2 s. Breaker threshold 3 (spec 07). Two streaks, because
"consecutive failures" alone is defeat-able by a plugin that answers then dies:
crash/handshake streak (reset only after 30 s stable uptime) and call-timeout streak
(reset by any healthy call). Either streak at threshold → `disabled`, no auto-re-enable
(reload/restart re-arms). Timeouts do NOT kill the process (a late answer is still
usable); the breaker kill does. Permanent errors (version refusal, digest mismatch)
never enter the retry loop.

Amendment (slice-1 review): restart volume is bounded per start cycle (the breaker caps
consecutive failures), but a plugin that crashes only after each 30 s stable-uptime
window resets its streak and restarts indefinitely — accepted by design in v1: the
crash is the plugin's bug, isolation and per-call budgets still hold, and the restart
storm is visible in the audit trail. A lifetime restart budget is a recorded follow-up,
not slice-1 code.

**D-S1.5 — Secrets: clean environment + secret-shaped-name refusal.** Subprocess env
is NOT inherited: only `TESTORAMA_PLUGIN_{ID,API,DIR}` + explicitly configured literal
`env:` entries, and `plugins.yaml` validation refuses secret-shaped env NAMES
(token/secret/password/pepper/credential — same shape heuristic as settings.go). Hook
payloads contain no host credentials. Scoped plugin tokens (manifest `scopes`) are
validated for shape now, minted in slice 2.

**D-S1.6 — Digest pinning at load AND at every spawn; symlinked entrypoints refused.**
`plugins.yaml` per-plugin `digest: sha256:<hex>` pins the entrypoint binary; verified
at load and before each (re)start. Mismatch = permanent refusal naming path +
want/got. Honesty note (slice-1 review): verification reads the file and the exec
happens after — a swap landing in that residual window is NOT caught (closing it by
exec'ing the verified inode through `/proc/self/fd` was considered and rejected: it
breaks script entrypoints and non-Linux builds). Symlinked entrypoints are refused at
both gates — a re-pointable symlink is the cheap TOCTOU vector. Pinned digests plus an
operator-owned plugin directory are the accepted residual mitigation.

**D-S1.7 — Hook contract Go-side: four interfaces, `internal/plugin` leaf-only.**
`Transform` (mirrors `ingest.Transform` — Kind() "plugin" — re-declared, not imported,
so the plugin core pulls no data-plane deps; slice 2 adapts), `ImportFormats`
(registration-time descriptors via one `importFormats.list` call at start — the
registry hook spec'd as D1 in add-remote-import), `IssueTemplate` (prefill), and
`RequestEvent` (general triage-mutation hook, advisory: `allow|deny|suggest` +
mutations applied by the caller through the recorded pipeline). Transform contract:
full batch back, same length; host restores transport-only fields (Source) and
enforces length.

**D-S1.8 — Config surface: typed `plugins.yaml` (replaces the opaque placeholder).**
`enabled`, `dir` (absolute, required when the file exists), `defaults.{timeout,fail}`,
`plugins: [{id, enabled, args, env, timeout, fail, digest}]`. Strict validation
(unknown keys loud, spec 09), load-fatal, last-good retention on reload, canonical
resolved form (empty args/env → nil) so file→typed→file round-trips. Unknown override
ids log, don't fail. `config.OptionsFromSettings` maps to `plugin.Options` (config →
plugin dependency direction; plugin stays importable by anything).

**D-S1.9 — Audit of lifecycle.** `AuditFunc(AuditEvent{time, actor: system, action,
plugin id, from/to state, detail})`; actions: discovered, loaded, rejected, started,
restarted, crashed, timed_out, circuit_open, stopped. Sink wiring to the server audit
writer is slice 2; tests assert the trail.

**D-S1.10 — Reference plugin.** `examples/plugins/hello`: manifest + stdlib-only Go
(no Testorama imports) implementing every hook — it is the executable form of the wire
docs and is exercised by the host test-suite to keep docs honest. Misbehaving test
doubles live in `internal/plugin/testplugin` (modes: ok/wrongapi/crash/hang/garbage/
exit/envdump). The old `internal/plugins` placeholder package (doc.go) is removed —
superseded by `internal/plugin`.
