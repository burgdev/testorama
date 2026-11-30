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

- Production DOES call `Server.Close`: `cmd/testorama-srv/serve.go:248`
  runs `srv.Close()` after `httpSrv.Shutdown` (its comment names the
  live tailer, the SSE bridge, the triage consumer and the tus pool),
  and `serve.go:169` closes the database by `defer` AFTER it. So the
  plugin plane's "production never cancels" is not a fact about the
  process's end: at a graceful stop the plane's drainers and its host
  are simply never told to settle, and the teardown audit rows and
  the buffered detector-describe bookings race the database close the
  same way the test envs' did. The plane's own comments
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
  database and not the server. By a file-level grep at the tree head:
  71 `httptest.NewServer(` sites in `internal/server/*_test.go`, 46 of
  them serving a server's `Handler()`; 40 constructions of a server
  (`server.New`, `server.NewWithOptions`, `NewWithOptions`), 28 of them
  with no `Close` of that variable seen in their file. Task 1 makes
  the count exact.

## What changes

1. `Server.Close` settles every plane it started. The plugin plane's
   lifecycle context becomes a child the plane owns: derived from
   `Options.JobsCtx` (nil = Background, as before), cancelled by the
   caller's cancel exactly as before AND by `Server.Close`. `Close`
   then waits, bounded, for `WaitPluginTeardown`'s channel (the
   drainers settled, the generation torn down, the teardown rows
   written) BEFORE it returns, the same bounded-wait shape as the tus
   pool's `tusCloseWait`: log and proceed when the bound passes.
   Production, which calls `Close` at its graceful stop, gains the
   settle it never had; a process that never calls `Close` keeps its
   process-exit semantics.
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
- `server-ops`: ADDED, "Server.Close settles every plane it started".
- `test-harness`: ADDED, "Every test env closes its server before its
  database".

## Impact

- `internal/server/routes_plugin.go` and `internal/server/server.go`
  (the plane's context and `Close`'s wait), the server's lifecycle
  zone; the test files named by task 1's inventory
  (`internal/server/*_test.go`, the inline sites) and one new helper
  and one new law test in the same package.
- No schema, no wire, no web change. No product behavior changes
  while a server runs; at a graceful stop the plugin host and its
  processes are reaped before `Close` returns, and the teardown audit
  rows land before the database closes.
- `docs-site/docs/developers/test-strategy.md`: one sentence in the
  environments paragraph, if task 3's inventory shows the page names
  the env helpers (task 3 decides, read first).
