# Fix finished test envs keeping their planes alive: Server.Close settles every plane, every env closes its server

## Why

THE SOURCE, carried VERBATIM (`openspec/FOLLOWUPS.md`, the section headed
"Finished test envs keep their planes alive for the shard's life: the
plugin plane by design, the tus pool where Close never ran
(2026-11-30)"; the owner's standing order for ledger items is that the
words that record a finding are spec content, not paraphrase):

> Read in the 40 m cut-dumps (`$HOME/.tmp-ci/dumpread.py` on
> `server-shard-1.log`) and confirmed against the single shard's stream:
> a test's env boots after its resume (0 of 119 parallel tests booted
> before the pause), so with seven tests running at the cut the 38 plugin
> drainers and 80 tus pool consumers belonged to FINISHED envs. TWO
> CAUSES, both in the server's lifecycle zone:
>
> - THE PLUGIN PLANE, by design: `initPlugins`' three goroutines and the
>   generation drainer (`routes_plugin.go:180`, `:183`, `:213` to `:215`,
>   `:232` to `:233`) end only when `Options.JobsCtx` is cancelled
>   (`WaitPluginTeardown`'s comment: "production (Background context)
>   never cancels"); `Server.Close` (`server.go:648`) never touches the
>   plane, and every test env passes Background. 38 envs' planes at the
>   cut, one per finished env.
> - THE TUS POOL, where Close never ran: the dispatcher selects on
>   `baseCtx` (`tus.go:597`), which `Close` cancels, and `Close` waits
>   `tusCloseWait` for the drain with a "did not drain" warning the
>   single shard never printed; so a live pool means its env's
>   `srv.Close()` was never called. 20 envs' pools at the cut. The class:
>   inline `httptest.NewServer(srv.Handler())` sites whose cleanup closes
>   the test server and the DB but not the server (71 sites across the
>   test files, 11 `srv.Close()` calls; by heuristic at least a dozen
>   files, `it_auth_test.go` with four sites among them).
>
> Cost: idle goroutines (a select or a channel receive), no CPU; but each
> holds its env (the server, its planes, the plugin plane's buffers) for
> the binary's life, and the single shard's RSS stayed flat at about
> 150 MB to the serial phase's end, so the memory is the parallel phase's
> to show. The fix is one owner's: the plane's teardown on `Close` (or a
> test-only `JobsCtx` the env helpers cancel), and one shared env helper
> for the inline sites. BLOCKED on GLM's return (17:30) for the lane,
> its spec first; the server's lifecycle zone.

THE READING OF THE TREE (this spec lane, at the head of the worktree):

- Production and `Server.Close` (opus review round 1, item 1; the
  source's "production never cancels" is a fact about the plane, not a
  gap this change closes in production): plugins only start when the
  server is given a config `Manager` (`routes_plugin.go:637` to
  `:640`). Only the full server (`internal/commands/full/serve.go:166`
  to `:169`) passes one, and its stop path (`serve.go:311` to `:317`)
  returns `httpSrv.Shutdown(...)` and NEVER calls `srv.Close()`.
  `cmd/testorama-srv/serve.go:248` does call `srv.Close()` after
  `httpSrv.Shutdown` (with `d.Close` deferred at `:169`), but it passes
  no `Manager`, so its plane never has a host, audit rows or describe
  bookings. So the "buffered rows race the database close in
  production" case exists in neither binary, and this change CLAIMS NO
  production gain: it is a test-lifecycle change (the planes of every
  finished env) plus one lawful teardown path on `Close`. Whether the
  full server's stop path should call `Close` (a production behaviour
  change) is the owner's question, carried BLOCKED (design 6, Q-E4).
  `internal/offline/offline.go:382` builds a server with `server.New`
  and never closes it (`Listener.Close`, `:394` to `:405`, shuts down
  only the HTTP server): a known site OUTSIDE this change's scope,
  listed so it is not lost. The plane's own comments
  (`routes_plugin.go:230` "Production (Background context) never
  cancels, so this path is test-lifecycle only", `:292` to `:300`
  `WaitPluginTeardown`, `:360` to `:363`) record the design intent of
  the archived `add-plugin-system` (`design.md:255` "`Options.JobsCtx`
  (nil = Background) - the same test-lifecycle role TriageCtx plays";
  `:324` "`Server.WaitPluginTeardown()` makes the settle awaitable
  (production ...)"): a lifecycle context only tests cancel, written
  when `Close` did not exist yet in its present form.
- The three siblings of the plane, the jobs registry (`server.go:414`
  to `:416`), the triage consumer (`:507` to `:511`) and the tracker
  plane (`:568` to `:572`), default their context to `s.baseCtx`,
  which `Close` cancels. The plugin plane (`routes_plugin.go:156` to
  `:159`) and the analytics worker (`routes_analytics.go:128`) default
  to `context.Background()`. That is the asymmetry the source names.
- The test side: `newEnv` (`it_test.go:58`, cleanup at `:98` to `:106`)
  and `bootSweepEnv` (`it_security_sweep_internal_test.go:100`, cleanup
  at `:109` to `:113`) close the server; `newAuthEnv`
  (`it_auth_test.go:75` to `:81`) closes the test server and the
  database and not the server. By the reviewer's `go/parser` probe at
  the tree head (round 1, item 5): 71 `httptest.NewServer(` sites in
  `internal/server/*_test.go`, 46 of them serving a server's
  `Handler()` and 25 a stub; 42 constructions of a server (`New`,
  `NewWithOptions`, `NewWithVersions`, qualified or not), 8 closing in
  their own function, 1 closing by `stopDetServer`, and 33 with no
  `Close` there. These counts are a SEED, not a bound: task 1 makes the
  count exact.

## What changes

1. `Server.Close` settles the planes it owns. The plugin plane's
   lifecycle context becomes a child the plane owns: derived from
   `Options.JobsCtx` (nil = Background, as before), cancelled by the
   caller's cancel exactly as before AND by `Server.Close`. `Close`
   then waits, bounded, for `WaitPluginTeardown`'s channel (the
   drainers settled, the generation torn down, the teardown rows
   written) and for the analytics forward loop BEFORE it returns, the
   same bounded-wait shape as the tus pool's `tusCloseWait`: log and
   proceed when the bound passes. The scope is NARROW (review item 2):
   `Close` cancels and waits for the tus pool, the plugin plane and the
   analytics forward loop; the jobs registry, the triage consumer and
   the tracker plane keep the caller-owned lifetime of `JobsCtx`,
   `TriageCtx` and `TrackerCtx` they have today (deriving them through
   one helper is a follow-up question, design 6, Q-E5). A config reload
   racing `Close` starts nothing: the rebuild checks the lifecycle
   under its mutex (review item 3). A process that never calls `Close`
   keeps its process-exit semantics, and this change CLAIMS NO
   PRODUCTION GAIN (see the reading above).
2. The test env law: every test env's cleanup calls the server's
   `Close` BEFORE the database closes. One shared helper owns the
   order at the inline `httptest.NewServer(srv.Handler())` sites, and
   a static test in the server package pins the law with an EMPTY
   ratchet list (the design system's precedent).
3. The oracle: a count of the planes' goroutines (the plugin plane's
   frames and the tus pool's) after a known number of envs booted and
   finished, by a serial pin in the server package, and the same count
   read in the shard's cut-dump after the change (zero from finished
   envs, at most the live envs' count).

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `server-ops`: ADDED, "Server.Close settles the planes it owns".
- `test-harness`: ADDED, "Every test env closes its server before its
  database".

## Impact

- `internal/server/routes_plugin.go`, `routes_analytics.go` and
  `internal/server/server.go`
  (the plane's context and `Close`'s wait), the server's lifecycle
  zone; the test files named by task 1's inventory
  (`internal/server/*_test.go`, the inline sites) and one new helper
  and one new law test in the same package.
- No schema, no wire, no web change. No product behavior changes
  while a server runs. One change at `cmd/testorama-srv`'s graceful
  stop: `Close` now also ends the analytics forward loop and the
  hostless plugin plane and waits for them (bounded, at most 10 s); an
  in-flight analytics event can hold it up to its 5 s client timeout
  (`routes_analytics.go:134`). The full server never calls `Close`
  (BLOCKED question Q-E4). Where `Close` runs (every
  test env), the plugin host and its processes are reaped before
  `Close` returns and the teardown audit rows land before the database
  closes.
- `docs-site/docs/developers/test-strategy.md`: one sentence in the
  environments paragraph, if task 3's inventory shows the page names
  the env helpers (task 3 decides, read first).
