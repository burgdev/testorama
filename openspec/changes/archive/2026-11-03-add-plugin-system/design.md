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

**Slice 2a decisions (plugin-host internals + ingest activation — recorded where the
change's material defers).** In-package only: `internal/plugin` grew the dispatcher,
heartbeat plumbing and registration-token primitives; `internal/ingest` grew the
activation seam. NO server wiring (registration API, routes, 202 worker, audit sink,
reload) — that stays slice 2b.

**D-S2a.1 — Transform dispatcher: bounded admission at the SEAM, drop-not-block.**
Spec 07's "inline under a shared per-batch budget; exceeding it moves the batch to the
async worker" needs the 202 path (server wiring). Slice 2a ships the half that keeps
slow plugins from ever wedging ingest: `plugin.TransformDispatcher` wraps the host's
transform hooks in per-plugin lanes — ONE worker each (the subprocess wire serializes
anyway), bounded waiting queue (default 8), and a global in-flight budget (default 32,
memory guard: a job pins a full batch). Admission (global slot + queue slot) is bounded
by EnqueueTimeout (250 ms default); a failed admission is a typed `ErrDropped` the
EXISTING ingest fail policy decides — fail-open logs + transform_skipped, fail-closed
409s the batch — the dispatcher itself stays policy-free. Once admitted, Apply waits
for the job unconditionally: the worker mutates `results` in place, so returning on ctx
cancellation would race the pipeline reading the same slice; the wait is bounded by the
per-call budget the hook applies itself. Dead-letter accounting is counters per plugin
(Pending/Dropped on PluginStatus) — drops are logged per occurrence but stay OUT of the
audit trail (a stuck plugin drops continuously; the lifecycle trail must not flood).
Stop closes admission, drains admitted jobs (bounded by DrainTimeout), then reaps
workers. The persistent event DLQ (task 1.2) is unrelated and still open.

Amendment (2a review): admission waits (up to 2× EnqueueTimeout) hold NO lock — queue
sends are fenced against the lane-close by a dedicated RWMutex (read side per admit,
write side at close), so one hot full lane never serializes other lanes' admits or the
TransformHooks snapshot behind its waits (d.mu → h.mu order preserved). A Stop whose
drain times out returns the deadline error and leaves a deferred reaper: jobs settle
on their own per-call budgets, then the reaper closes the lanes, reaps the workers and
marks teardown done — repeated Stops converge on that point instead of leaking blocked
workers (the `for range` loops only exit on channel close). Also recorded: lanes PIN
their worker hook at first sight — freshness comes from the hook's *pluginState
indirection, and a 2b reload that recreates plugin states must rebuild lanes or it
serves stale hooks.

**D-S2a.2 — Ingest activation: live hook source per batch, zero overhead when off.**
`ingest.PluginHooks` is a one-method interface (`TransformHooks()`, satisfied by both
`*plugin.Host` and `*plugin.TransformDispatcher`); `Service.AttachPluginTransforms`
gates activation, and `batchChain()` resolves the declared chain + adapted plugin hooks
ONCE per batch — so the recorded transform_chain (testruns row) is exactly the chain
that ran, and a plugin that came up late joins on the next batch. A disabled plugin
exposes no hooks (spec 07), so post-breaker batches simply carry a shorter chain — no
skip flag, no hang. Config gating is by construction: the (2b) server attaches a source
only when plugins.enabled, and the source itself returns only running transform
capability plugins; nil source = one nil-check of overhead. Plugin fail-policy strings
are the same vocabulary as ingest.Policy (fail-open/fail-closed) — the adapter is a
plain type conversion, applyChain stays the single policy decision point. Metric
extraction already rides its own post-store lane (5b) and is untouched.

**D-S2a.3 — Registration tokens: `torp_` prefix, peppered digests, rotation = re-mint.**
In-package primitives for 2b's API: `torp_<43 base62>` (≈256 bits, unbiased sampling —
same entropy class as user keys, distinct prefix so the namespaces never mix at a
verification boundary), stored as sha256(pepper||token) only, shown once. `Mint` for an
existing id ROTATES (old token stops verifying — "tokens rotated on re-register"); at
most one live token per id; `Verify` binds token→(id, scopes, issued-at) with
shape-checked constant-shape lookups; `Revoke` per id. Scope grammar validated at
mint: `resource:action`, `read:*`, `*` (mirrors the suite grammar; manifest `scopes:`
stays shape-only per D-S1.5 — the registration binds, the manifest declares). The
registry is storage-free (2b maps it onto the DB-backed store).

Amendment (2a review): the plugin scope grammar is deliberately NARROWER than the
user-key grammar — wildcards are mint-rejected god-scopes. `*` is valid only as a
whole scope (the admin wildcard), and an action `*` only in the documented `read:*`
form: `*:*`, `*:write` and `results:*` never mint. Rationale: `internal/auth`'s
grammar admits wildcard parts because a user key is a per-project principal a human
audits; a minted plugin token is an autonomous actor, so the cheap gate (mint, not
verify) refuses anything wider than the three documented forms. ValidPluginTokenFormat
also indexes bytes, not runes (no multibyte low-byte truncation).

**D-S2a.4 — Heartbeat: opt-in fan-out, ≥1 s cadence, rides the normal call path.**
`Host.StartHeartbeats(ctx, interval)` (default 30 s, clamped ≥1 s) probes every RUNNING
plugin per tick (once at start too), records LastHealth/LastHealthAt on PluginStatus
(same surface explicit `Health` calls feed now) and writes one `plugin.heartbeat` audit
row per probe — bounded frequency by construction. OFF BY DEFAULT: nothing starts it;
2b's server owns the config key. Probe failures ride callHook (their timeouts feed the
hang streak — a plugin that only hangs on health checks still reaches the breaker) and
audit as `health.check failed: …`. The loop joins the host WaitGroup and exits on ctx
cancel or host Stop; a second StartHeartbeats is refused with a warning. The loop's
WaitGroup entry is added under the same mutex section that observes !stopped (a
concurrent Stop's Wait can never race a late Add, so no heartbeat goroutine outlives
the host to audit into it), and a plugin that goes non-running between a tick's
snapshot and its probe is re-checked before the failure row is audited (no spurious
"not running" rows). `noteHealth` records the view only — no separate health-streak
gate: probe failures already feed the hang streak through callHook, a second softer
streak would duplicate the breaker with weaker signal (2a review: the dead bool param
was removed).

**D-S2a.5 — Breaker disable now detaches the process.** `pluginState.disable()` clears
the attached proc: the kill is already in flight when the breaker opens, and a caller in
that window must see the state-based `ErrCircuitOpen` refusal, not a proc-based
`ErrPluginDead` race. (Found by the dispatcher tests; semantically "disabled" has
always meant "no further calls on this process".)


**Slice 2b decisions (server wiring).** Shipped in `internal/server/routes_plugin.go`
(the plugin plane + registration API), `internal/plugin/tokenstore.go` (DB-backed
token store, migration 00012), `internal/plugin/host_admin.go` (runtime
enable/disable), `internal/plugin/registration.go` (registration dir gate), auth
route specs, the OpenAPI table + golden, and `docs/how-to/plugins.md`.

**D-S2b.1 — Pepper: env > settings > generated-and-PERSISTED; never per-boot
random.** `TESTORAMA_PLUGIN_PEPPER` (locked env, spec 09 precedence) wins; else the
secret-shaped settings row `plugins.token_pepper`; else 32 random bytes are minted
ONCE, persisted through the settings service (audited as a secret), and logged as
existing — the VALUE is never printed (a pepper is a hashing key, not a credential
anyone presents; printing it would only mint secret material into logs — this
deliberately narrows the admin-token bootstrap's print-once convention to a
say-it-exists-once line). If the pepper cannot be persisted (read-only DB), the
subsystem stays OFF with a loud line + `plugins.off` alarm — minting under an
unpersistable pepper guarantees restart invalidation, the exact footgun the 2a
review flagged (this deviates from the older `auth.KeyPepper` ephemeral fallback,
which warns precisely because keys die that way). Changing the pepper invalidates
every token by design; apply changes by env/restart, never at runtime.

**D-S2b.2 — Registration binds identity, never starts processes.** POST
/api/v1/plugins mints (or rotates — one live token per id) a token binding
id+scopes; the optional `dir` is VALIDATED (absolute, INSIDE the configured plugin
root, manifest loads, api range contains the host API, entrypoint passes the
symlink/digest gate — `plugin.ValidateRegistrationDir`) but the API never spawns:
boot/reload remain the only process-starting paths, keeping the operator-owned
directory posture of D-S1.6 (an API that aimed the host at arbitrary executables
would be an authed-RCE-by-config surface). A registered-but-unloaded plugin
reports state `unloaded`. Rotate-without-scopes (`POST …/{id}/token` with no
scopes) keeps the current grant — rotation never silently widens or narrows it,
and the existence check runs BEFORE any mint so a 404 can never orphan a live
token nobody has seen. Scope posture: plugins is an ADMIN resource in the auth
role table (`adminResources`) — `plugins:write` writes, an explicit
`plugins:read` key reads, and `read:*` does NOT unlock it (the dispatch brief's
"read surface on read:*" lost to the committed suite-wide grammar; changing it
would have meant editing `internal/auth/scope.go` outside the slice zone —
recorded for the orchestrator rather than silently widened).

**D-S2b.3 — Host start is async; per-plugin failures never hold the boot.**
`initPlugins` builds host+dispatcher and attaches the dispatcher to the ingest
seam immediately; `host.Start` settles in a goroutine (its settle wait is bounded
by the host's own derived breaker-ladder budget). A broken plugin would otherwise
hold server construction hostage for ~30 s; with async start it surfaces as state
`disabled` in the status list, and a late plugin simply joins the chain on the
next batch (D-S2a.2). Load failure (broken manifest, load-fatal per D-S1.8) still
keeps the whole subsystem off + `plugins.off` alarm. Plane lifecycle rides
`Options.JobsCtx` (nil = Background) — the same test-lifecycle role TriageCtx
plays; at process exit plugin subprocesses die on stdin EOF (well-behaved) with
the process-group kill covering deaf ones. A dedicated server Close()/shutdown
hook for cmd/serve is recorded as cmd-lane follow-up.

**D-S2b.4 — Reload = generation rebuild, tokens/pepper reload-stable.** The
manager hook compares the EFFECTIVE plugins settings; on change the whole
generation is drained (ingest source detached → dispatcher drained → host
stopped) and a fresh host+dispatcher built — rebuilding both closes D-S2a.1's
stale-lane trap (lanes pin hooks, so lanes never outlive their host). Unchanged
reload = no-op; rejected reload = last-good keeps serving. The token store and
pepper are plane-stable across rebuilds (re-peppering on reload would invalidate
tokens for no operator-visible reason).

**D-S2b.5 — Lifecycle audit is an ASYNC bridge (SQLite write-tx constraint).**
Transform hooks run INSIDE the ingest write transaction (commitBatch begins the
tx, then applies the chain), and lifecycle rows (`plugin.timed_out`, …) fire from
those call paths — a synchronous audit write there deadlocks SQLite's single
writer (tx waits transform, transform's audit waits writer; found by the hung
fail-closed IT). The sink hands rows to a buffered channel (256) drained by one
goroutine; overflow drops are counted + rate-limited-logged (lifecycle audit is
observability, never correctness — a lagging audit writer is already a loud
incident). Admin-API rows (register/rotate/…) write synchronously from request
goroutines — never inside a write tx, so they block-not-deadlock.

**D-S2b.6 — Async 202 lane deferred (cross-zone).** The "inline under a shared
per-batch budget; exceeding it moves the batch to the async worker" remainder of
task 1.3 needs the upload handlers (202 shaping, batch-deferral) and the ingest
budget seam — `internal/server/handlers.go` + `internal/ingest`, both outside the
slice-2b zone. Nothing plugin-side is missing: the dispatcher's per-plugin lanes
and global in-flight budget are exactly the machinery the async lane reuses.
Recorded in tasks.md; the IT suite pins the synchronous semantics that ship
(fail-open/closed through the full server, including the hung-plugin 409).

**D-S2b.7 — Slice-2b review fixes (fail-closed totality, pepper convergence,
audit bridge lifecycle).** From the slice-2b dual review:

1. *The off state is total, never half-on.* A pepper failure at boot left
   `tokens == nil` with the `plugins.off` alarm — correct — but an accepted
   reload then called `startPluginRuntime` on `next.Enabled` alone: subprocesses
   spawned and transforms attached while every admin route 503'd with an EMPTY
   offReason (cleared on attach). Fix is layered: `rebuildPlugins` re-resolves
   the pepper via `ensurePluginTokens` whenever the plane is token-less (succeed
   → fully on, off alarm superseded by a `plugins.on` event; fail → fully off,
   alarm re-fired per failed attempt, the rejected-reload pattern);
   `startPluginRuntime` additionally REFUSES to run without a token store
   (defense in depth — the spawn path itself cannot produce the half state);
   and `pluginsActive` synthesizes a reason so a 503 can never be empty
   (`TestPluginsPepperFailClosedReloadCycle` pins all three, and was verified to
   fail against the pre-fix code). A rebuild swap that leaves a transient
   nil-runtime window now reports "restarting after a config reload", not a
   shutdown claim.
2. *Concurrent first boots converge on one pepper.* The generated row is
   written INSERT-if-absent (`ON CONFLICT DO NOTHING`) and re-read; the loser
   of the race adopts the winner's value (source: settings). Last-write-wins
   would have silently invalidated every token the loser minted — the same
   restart footgun the persist requirement exists to close. Raw hand SQL on the
   settings table follows the resolveUploadProject precedent (the settings
   service has no insert-if-absent API; adding one was outside the zone). The
   audit row mirrors `Settings.Set`'s shape (`settings.set`, `<secret>`).
   `TestPluginsPepperConcurrentFirstBoot` pins cross-process verification.
3. *Verify stamps `last_used_at` by digest, not id* (recorded choice): an
   id-keyed stamp could misland on the successor token when a rotate
   interleaves the digest lookup and the write; the UNIQUE digest makes the
   stamp precise at identical cost.
4. *The audit bridge settles on teardown, and drops are surfaced.* The drainer
   now stops on final teardown (last generation reaped, or the lifecycle
   context died on a never-ran plane) and performs a bounded drain (each write
   on its own deadline) before exiting — teardown rows never race the test DB
   close; `Server.WaitPluginTeardown()` makes the settle awaitable (production
   never cancels the context, so it is test-lifecycle only). The audit channel
   is NEVER closed — a late emitter at process death can at worst leave a row
   unwritten, never panic. The DROP behavior itself stays (a stuck audit
   writer must never stall plugin execution — recorded) but the counter is now
   surfaced as `audit.dropped` in `GET /api/v1/plugins`.
5. *Registration requires `id` up front* (recorded choice over adopting the
   manifest id): the id is the binding the token mints against; a dir-only
   body is rejected 400 before the dir gate validates anything, eliminating
   the validated-then-rejected flow.
