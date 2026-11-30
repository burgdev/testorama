# Design: fix the lint debt's context class

Advice carried as content: the opus advisor's answer of 2026-11-29
(`openspec/advice/2026-11-29-open-questions.md`), its LINT sections (a),
(b) row L4, (c) and (d), written for the owner's delegation "Keep
finishing all open tasks, use opus advisor if u have questions."
(verbatim). This change is the advice's L4, the third of the four debt
changes the lint gate's design 10 (openspec fix-lint-gate) set the
contract for; it walks behind `fix-lint-mechanical` (L2) and
`fix-lint-resources` (L3).

## 1. Context: the reading this design is written from

THE SOURCE. `$HOME/.tmp-ci/flg-R4.json` is the born reading: the
linter's JSON (`Issues[]` with `FromLinter`, `Pos.Filename`, `Pos.Line`,
`Text`, `SourceLines`) on the tree the baseline was born from, 2487
findings in 193 keys, identical to `scripts/lint-baseline.txt` (born
2026-11-29 at `91c6928c`). Every count and every line here is read from
that JSON, and the cited product files were read at HEAD `f44d7160`. A
lane re-reads the lines on ITS OWN tree (`golangci-lint run ./...
--output.json.path $TMPDIR/flx-issues.json`). No linter, test or build
ran for this design.

THE CLASS. Two linters, 102 findings, 18 keys, every one in a product
file (R-L3 excludes `_test.go` files from both):

| Linter | Findings | What it reports | Kinds in the reading |
| --- | --- | --- | --- |
| `contextcheck` | 75 | a function on a request path that does not pass the context it was given | `triageRow` should pass (24), `emit` should pass (19), a non-inherited new context (14), another closure, goroutine or helper that should pass (18) |
| `noctx` | 27 | a call that takes no context: `exec.Command` (17), `net.Listen` (6), `db.Query` (3), `client.Get` (1) | |

THE SIX FILES THE ADVICE NAMES for the opus review, with their lines:
`internal/auth/middleware.go:441` (`m.cfg.Store.Authenticate(token)`, a
store method without a context), `internal/auth/sessions.go:305`, `:309`
(`s.reap(context.Background(), sessionID)`, twice) and `:320`
(`s.touchLastUsed(sessionID)`, whose goroutine builds
`context.WithTimeout(context.Background(), 5s)`),
`internal/commands/watch.go:464`, `:479`, `:498` (the three
`a.signalShutdown()` call lines; `shutdown` builds
`context.WithTimeout(context.Background(), 2m)` on purpose: "the signal
context is already canceled, so any upload attempted on it would fail",
its own comment), `internal/server/routes_oidc.go:288` (the callback's
`fail` closure, which captures `r` and reads `r.Context()` through it),
`internal/server/tus.go:1223`, `:1237` (the x/exp slog adapter's
`Enabled` and `Handle`, which ignore their context parameter and pass
`context.Background()` to the inner handler), `internal/live/bridge.go:153`
(the deferred UNLISTEN cleanup on
`context.WithTimeout(context.Background(), 2s)`: "the dying ctx must
not cancel the cleanup itself", its own comment).

THE LINES SHARED WITH GOSEC: 17 lines carry a `noctx` finding and a
gosec finding, 20 gosec findings in all (16 G204, a subprocess started
with a variable; 3 G702, a tainted argv; 1 G102, a listener on every
interface: `tui/exec.go:128`, `:158`, `:177` carry G204 and G702 each).
The noctx fix (the context-carrying API) does not remove gosec's, which
is about the argv or the address and not the API: they stay L5's. The
two G118 sites (a goroutine that builds a background context while a
request context is in scope: `routes_remoteimport.go:630`,
`routes_schedules.go:625`, the `context.Background()` fallback at `:633`
and `:628`) sit on this class's rooted-run goroutines, which 3.2
suppresses for `contextcheck` and does not detach: G118 STAYS L5's; a
gosec key lowered by a cross-class line shows on the lane's copy, and
the lane quotes it with its class (design 6).

## 2. The findings by zone (from the JSON)

| Zone | Directories | Findings | Files | `contextcheck` | `noctx` | Keys |
| --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 16 | 9 | 16 | 0 | 1 (`internal/server contextcheck`) |
| Z2 | `internal/server` test files | 0 | 0 | 0 | 0 | 0 (R-L3) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 13 | 5 | 3 | 10 | 3 (`internal/commands contextcheck` 3, `noctx` 1; `internal/commands/full noctx` 9) |
| Z4 | `internal/query`, `internal/snapshot` | 0 | 0 | 0 | 0 | 0 (R-L3) |
| Z5 | `internal/triage`, `internal/importfmt` | 48 | 13 | 48 | 0 | 1 (`internal/triage contextcheck`) |
| Z6 | `examples/**`, `plugins/**` | 7 | 3 | 0 | 7 | 2 (`examples/synthetic/audit noctx` 6; `plugins/xcresult noctx` 1) |
| Z7 | the rest | 18 | 11 | 8 | 10 | 11 (`internal/auth contextcheck` 4; `internal/tui noctx` 5; nine of one) |
| All | | 102 | 41 | 75 | 27 | 18 |

Z2 AND Z4 READ ZERO AT BIRTH (R-L3 took the linters out of test files;
neither `internal/query` nor `internal/snapshot` has a product finding):
their waves are a recorded reading, the lane's own JSON confirming the
zero and its copy confirming the key's absence, never a silent skip.

## 3. The three moves, and where each applies

WHICH MOVE A SITE TAKES is a judgment about LIFETIME, and the advice
puts an opus review on every product file for that reason. The design
gives the rule and the reading per site; the lane applies it and records
which move and why; the opus reviewer rules each of the six named files
and reads the rest.

### 3.1 THE THREAD (RULING R-LC-1): the work belongs to the request

A function on a request path that drops the context it was given takes
`ctx context.Context` as its first parameter and passes it to every
call that accepts one; the call sites pass theirs. THE TRIAGE HELPERS:
`triageRow(tx, rebind, projectID, defectID, resultID, actor, note)`
(`internal/triage/service.go:571`) and `emit(tx, rebind, seq, typ,
projectID, testRunID, actor, payload)` (`internal/triage/events.go:26`)
run their statements on a transaction; they take `ctx` first and run
`tx.ExecContext(ctx, ...)`: 43 call sites in ten files (`defects.go`
12, `custom_patterns.go` 9, `defect_merge.go` 4, `manual_links.go` 4,
`mutes.go` 4, `retriage.go` 2 (its other two are the kick sites, 3.2),
`overrides.go` 3, `fingerprint_aliases.go` 2, `service.go` 2,
`policy.go` 1). The transaction was begun under the request's context (its
`BeginTx`), so the statements run under the request either way; the
thread makes the linter see it, and a helper later given a
`QueryRowContext` gets the right context for free. THE OTHER THREADS,
read at HEAD: `internal/server/routes_plugin.go:398` (`detachRuntime(rt)`
to `stopRuntime`), `:1050` and `:1074` (`buildPluginViews(rt, tokens)`),
`internal/server/routes_oidc.go:288` (`fail := func(reason string)`:
the closure takes `ctx` and the call sites pass `r.Context()`),
`internal/server/tus.go:1223` and `:1237` (the log adapter forwards the
context it is given instead of `context.Background()`: the parameter
`_` becomes `ctx`), `internal/server/middleware_orgurl.go:379`
(`r2.WithContext(auth.WithOrg(r2.Context(), res.OrgID))`: the comment
says "one derivation, no re-parented second WithContext" and the code
makes two: the clone carries both derivations
(`r.Clone(auth.WithOrg(withURLOrg(r.Context(), res.OrgID), res.OrgID))`)
and the second line goes), `internal/triage/breaker.go:82`
(`breakerClose(org, producer, "manual")`), the three
`internal/server/routes_reports.go` lines `:420`, `:464`
(`ReportArtifact`) and `:614` (`ResultSnapshotFor`): their JSON text is
"Non-inherited new context, use function like `context.WithXXX` or
`r.Context` instead" (NOT "should pass the context parameter"), and no
product file of `internal/reports` creates a context at HEAD (no
`Background`, `TODO`, `WithCancel`), so the drop is DEEPER than that
package: the lane traces the new context on its own JSON before
editing, names the package it lands in, and R-LC-8 applies to that
package's zone; `internal/server/routes_notify.go:228`
(`dispatcherFor(rt)`) starts the deliverer's goroutine inside
`internal/plugin` (read: a long-lived deliverer's lifetime is the
server's, 3.2). RULING R-LC-8, THE FIX WHERE THE DROP IS: a finding is
paid where its fix is; a lane edits a file of another package only
when no open lane holds that file AND no lint lane of any class holds
the file's zone (the master confirms at the dispatch: the advice's (d)
is never crossed on a file-level condition alone), names the file in
its task note, and the zone that owns the package reads the lowered
number at its own wave; otherwise the finding is the residue (task 6),
the zone named. THE TEST OF A THREAD (M-C4): where threading reaches a query, a
test that a cancelled context stops the work (the handler or helper
returns the context's error instead of completing) is written where the
seam exists, or the stated reason stands (the statements run on a
transaction already begun under the context: a second cancellation
point changes nothing the test can observe).

### 3.2 THE DETACH (RULING R-LC-2): the work must outlive the request

A goroutine or a callee whose work must complete after the response is
written (a last-used touch, a cleanup after a dying context, an export
job that must see the requester's standing filter) takes
`context.WithoutCancel(parent)`, with a comment naming what outlives
what: the VALUES the parent carries are kept (a tenant, a principal,
an actor, where the parent has them; at the session touch, 3.6, the
parent carries none yet) and the CANCELLATION is dropped. THE PREMISE, read at HEAD: the request
context's values are few and named (`internal/auth/principal.go:203`
the principal; `:223` the org; `internal/server/middleware_orgurl.go:204`
the URL org; `internal/server/versioning.go:122` the API version through
`apiversion.WithVersion`; `internal/mcp/clientapi.go:47` the caller, on
`/mcp` mounts only), so a detached context keeps exactly those, and a
stored one would carry them for the server's life. Never a fresh
`context.Background()` where the parent's values matter: the export job
of `internal/server/routes_query.go:934` today re-attaches the
principal onto a bare background by hand (`:950` to `:953`, "the
runner's bare context.Background() drops the boundary and exports rows
the requester cannot see"): `context.WithoutCancel(r.Context())` is
that move done completely. THE SITES, read at HEAD:

- `internal/auth/sessions.go:320`: `touchLastUsed(ctx, id)`, its
  goroutine `context.WithTimeout(context.WithoutCancel(ctx), 5s)` with
  the comment ("best effort, off the request path; the request's
  cancellation must not drop the touch"). The touch runs inside
  `SessionStore.Authenticate`, which the middleware calls before any
  principal is attached (`middleware.go:405`, `:436`), and the
  goroutine logs only the id (`sessions.go:371-378`): so the detached
  context keeps the request's values as they are at that point, and
  never a principal. THE TESTS (M-C2, M-C3): a recording execer (or
  the row's `last_used_at`) shows the UPDATE ran under a context that
  carries a value the test planted on the request's context, and that
  survived the request's cancel; the mutant (the parent context
  passed instead of the detached one) turns the second leg red.
- `internal/auth/sessions.go:305`, `:309`: the reap of an expired or
  idle session is hygiene and should complete whatever the client does
  next: `s.reap(context.WithoutCancel(ctx), sessionID)` with the
  comment.
- `internal/server/routes_remoteimport.go:615`, `routes_schedules.go:604`
  (`EnsureJob(s.imports.ctx, ...)`) and the goroutines at `:630`,
  `:625`: THE STORED LIFETIME, read at HEAD. `Registry.EnsureJob`
  (`internal/ops/jobs.go:243`) writes nothing: it makes
  `jctx, cancel := context.WithCancel(ctx)`, stores the cancel under
  the job's name for `RemoveJob`, and starts `go r.loop(jctx, j, 0)`;
  a duplicate job is left untouched. So the context `EnsureJob` is
  given IS the job loop's stored lifetime, deduplicated to the FIRST
  requester's: a request-derived context there (a
  `WithoutCancel(r.Context())` "booking write") would park one
  requester's principal and org on a job for the server's life, the
  thing R-LC-2 forbids. All four lines keep `s.imports.ctx` (the
  server's root; the goroutines' `context.Background()` fallback at
  `:633` and `:628` when no root is set is L5's G118), each under the
  scoped
  `//nolint:contextcheck // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob)`;
  G118 on `:630` and `:625` stays L5's, named in the note, and L5
  extends that line's directive to the comma list (3.5). The opus
  review reads the four suppressions against `EnsureJob`.
- `internal/triage/retriage.go:172`, `:234` (`kickReTriageLane(...)`:
  the lane's goroutine runs a pass per project that outlives the
  request AND must end at the service's shutdown): this is the
  long-running shape, and `WithoutCancel` would make it immortal (its
  `Done()` is nil, so not even the shutdown reaches it). THE RULE: a
  detach that must END AT SHUTDOWN takes the service's ROOT context
  (cancellable at shutdown) where the service HAS one, with the values
  it needs passed as parameters or re-attached explicitly (`actor`
  already is a parameter). `triage.Service` has NO root context at
  HEAD, and giving it one is a lifecycle change in a file
  `add-retriage-hold-point` owns: a service with no root at HEAD is
  not given one by this change (ledgered; the proposal's Follow-ups
  name `add-retriage-hold-point` as the owner that may give it one);
  the lawful move at these two sites is the scoped suppression naming
  the lifetime and the shutdown gap, of the shape
  `//nolint:contextcheck // the retriage lane outlives the request and ends with its own pass, unreached by shutdown: the service has no root context at HEAD, so the shutdown gap is named, not closed (fix-lint-context, R-LC-2)`;
  the root-derived form only where a root exists. THE RISK (design 10):
  the kicked pass is unreached by shutdown. The lane reads
  `kickReTriageLane`'s goroutine and records the reading;
  `add-retriage-hold-point` (the ledger's item 10, after the template
  fixture) owns `retriage.go` when its lane is open: design 5.
- `internal/triage/custom_backfill.go:101` (`runCtx, cancel :=
  context.WithCancel(context.Background())` with `run.cancel = cancel`):
  a manual backfill the operator cancels through its own handle: the
  suppression naming the manual cancel (the service has no root at
  HEAD, and none is given by this change; the root-derived form,
  `context.WithCancel(s.rootCtx)`, only where a root exists); read.
- `internal/triage/facts.go:219`
  (`syncDetectorFacts(context.Background(), ...)` inside
  `shapesOfResultTx(ctx, ...)`: "a read failure must not fail the
  caller's release"): the seed is best effort; the thread (`ctx`) ends
  the seed with the request, the detach completes it. RULED (the opus
  review of record, 2026-11-30): thread `ctx` if `syncDetectorFacts`
  is compute-only; the lane confirms it writes nothing; if it writes,
  the site takes the detach.
- `internal/ops/oneshot.go:152` (the pass's release closure,
  `AcquireAdvisoryPass$2`): the release runs after the pass, which
  outlives the caller's context. RULED (the opus review of record,
  2026-11-30): `context.WithTimeout(context.WithoutCancel(ctx), 5s)`,
  the existing comment kept, no directive: a fix with the same
  semantics.
- `internal/plugin/host.go:453` (the supervisor goroutine of `Start`):
  the supervisor's lifetime is the HOST's, and the premise that
  `Start` was given the root context is false: `Start(ctx)` uses its
  ctx only as the settle-wait budget ("or the context to give up");
  `routes_plugin.go:389` passes `context.Background()`, and
  `importfmt/pluginadapt.go:67` passes its caller's ctx; the supervisor
  actually ends through `Host.Stop` closing `stopCh`. NO THREAD:
  threading the ctx would kill a supervisor when a caller's budget
  ends. RULED (the opus review of record, 2026-11-30): the scoped
  suppression `//nolint:contextcheck // the supervisor's lifetime is the host's, ended by Stop's stopCh; Start's ctx bounds only the settle wait (fix-lint-context, R-LC-4)`,
  of the same family as `process.go:120` (a lifecycle its owner ends,
  3.4).
- `internal/server/routes_notify.go:228`: the deliverer's goroutine
  (`dispatcherFor$1`) lives for the server's life: it takes the
  server's root explicitly (not a context built inside), and the
  suppression names the lifetime where the line is reported.

THE TEST OF A DETACH (M-C2, M-C3), per site: the detached work's
context carries the parent's VALUE (a value planted by the test,
observed where the work runs: the store's recording seam, the row, the
job's run) and survives the parent's CANCEL (the work completes after
`cancel()`); the mutant (the parent context used in place of the
detached one) turns the second leg red, recorded. WHERE NO SEAM EXISTS,
the detach is written through a small named helper of the package
(`detachedFrom(parent context.Context) context.Context`, returning
`context.WithoutCancel(parent)`) with a table test: a value kept, the
cancel not reaching, a deadline dropped; the mutant is the helper
returning its argument.

### 3.3 THE SHUTDOWN PATH (RULING R-LC-3): the fresh context stays

A function that runs AFTER the context it was given has died keeps its
fresh context, and each line the linter reports carries
`//nolint:contextcheck // <the reason>`. THE SITES:
`internal/commands/watch.go:464`, `:479`, `:498` (the three
`a.signalShutdown()` lines; `shutdown()` builds
`context.WithTimeout(context.Background(), 2m)` because "the signal
context is already canceled, so any upload attempted on it would fail
with context canceled instead of landing", its own comment; the three
directives name it: `//nolint:contextcheck // the shutdown path's
fresh context is deliberate: the signal context is already canceled
(watch.go shutdown)`). NOT THE SHUTDOWN PATH, RULED by the opus review
of record (2026-11-30): `internal/live/bridge.go:153` (the deferred
UNLISTEN on a fresh two-second context: "the dying ctx must not cancel
the cleanup itself") takes the DETACH's form,
`context.WithTimeout(context.WithoutCancel(ctx), 2s)`, the existing
comment kept, no directive: a fix with the same semantics (a cleanup
that keeps the values and drops the cancellation is what the comment
describes). THE TEST (M-C5): the watch agent's shutdown test
(the signal context cancelled, the drain and the finish still run) is
the existing one or one written: the mutant (the shutdown using the
signal's context) fails it with "context canceled", recorded.

### 3.4 THE CONTEXT-CARRYING APIS (RULINGS R-LC-4 AND R-LC-5): noctx

- R-LC-4 `exec.CommandContext(ctx, ...)` with the context the site has:
  `examples/synthetic/audit/harness.go:132`, `:147` (the audit harness's
  own), `cmd/gendocs-cli/main.go:142`, `internal/plugin/testplugin/main.go:390`
  (the plugin's main context), `internal/tui/exec.go:177` (the editor
  the TUI WAITS for: the TUI's context, so quitting the TUI ends the
  editor it started; it runs under bubbletea's `tea.ExecProcess`, which
  ignores SIGINT and SIGTERM while the child runs: design 10). AN OPENER THAT MUST OUTLIVE THE COMMAND:
  `internal/commands/full/offline.go:183`, `:185`, `:191` and
  `internal/commands/full/query.go:252`, `:254`, `:256` (the browser
  opener: `xdg-open`, `open`, `rundll32`), `internal/tui/exec.go:114`,
  `:119`, `:158` (the attachment opener): `exec.CommandContext(context.WithoutCancel(ctx),
  ...)` with the comment (the browser outlives the command that opened
  it; a cancel of the command must not kill it). A CHILD ITS OWNER ENDS
  BY ITS OWN LIFECYCLE: `internal/plugin/process.go:120` (the plugin
  host's subprocess, ended by the group kill of the start's cleanup,
  never by a context, which would end the child alone and leave its
  group): `//nolint:noctx // the plugin process is ended by its owner's
  group kill (start's cleanup), never by a context, which would end the
  child alone (fix-lint-context, R-LC-4)` (L5's G204 on the same line
  later extends it to the comma list, 3.5); the e2e suite's own
  directive of this shape is the precedent. A CHILD THE RUNNER ENDS BY
  ITS OWN SIGNAL PATH, RULED (the opus review of record, 2026-11-30):
  `internal/commands/run.go:292` (the user's own test command): the
  runner ends its child through its own signal path (it forwards the
  first signal and kills on the second, `run.go:310-335`), so the line
  takes the comma list `//nolint:gosec,noctx // opaque by design: the user's own command line; the runner ends the child through its own signal path (R-LC-4)`;
  no thread here, and the `WaitDelay` bug stays with its own change
  (the proposal's Open questions).
- R-LC-5 `(*net.ListenConfig).Listen(ctx, "tcp", addr)` with the
  server's context: `examples/synthetic/audit/harness.go:95`,
  `internal/commands/full/serve.go:259`, `:279`, `:371`,
  `internal/offline/offline.go:383`, `cmd/testorama-srv/serve.go:148`
  (the listener's lifetime is the serve's; a cancelled serve cannot
  leave a listener open); `db.QueryContext(ctx, ...)`:
  `examples/synthetic/audit/explain.go:82`, `:117`,
  `plugins/xcresult/db.go:265`; `http.NewRequestWithContext(ctx, ...)`
  for `examples/synthetic/audit/harness.go:168` (`h.client.Get`).
  THE TEST: a serve's shutdown test that the listener closes (the
  existing startup/shutdown tests re-run), and the linter's verdict.

### 3.5 The form of every suppression

Inline, on the REPORTED line (contextcheck reports the call site, so
the directive sits on the call line, not inside the callee), the parsed
form `//nolint:<linter> // <reason>` naming R-LC and the lifetime; the
guard's regex satisfied by construction; no em-dash. A REPORTED LINE
THAT ALREADY CARRIES A DIRECTIVE (`internal/commands/run.go:292` has
`//nolint:gosec // opaque by design: the user's own command line`;
`internal/plugin/process.go:120` takes L5's G204 on the `noctx` line
this change writes) takes the COMMA LIST
`//nolint:gosec,noctx // <both reasons>`, the standing reason kept and
this change's added after it (L5, which runs later, extends
`process.go:120` the same way to `//nolint:noctx,gosec // <both reasons>`):
one directive per line, every linter named, every reason kept.

### 3.6 The store method, read first

`internal/auth/middleware.go:441`: the key store's `Authenticate(token)`
takes no context. There is no `Store` interface: `Config.Store` is a
concrete `*KeyStore` (`middleware.go:31`). Threading `Authenticate(token)`
would edit the auth test files that call it (`store_test.go` among
them, the template fixture's zone A), `routes_reports.go:226` in Z1
and `store.go:377`: that contradicts "no test file is touched" and
the fixture exclusion. RULED (the opus review of record, 2026-11-30):
the lane adds `(*KeyStore) AuthenticateContext(ctx, token)`, the
stdlib's `*Context` sibling pattern; the middleware calls the new
method, and `Authenticate(token)` stays as its wrapper over
`context.Background()`, with no context in scope and so no finding. No
test file and no Z1 file is edited. THE COMPLETION (the opus re-review
of the fold, 2026-11-30): `AuthenticateContext` carries its `ctx`
inward: the lookup takes it (`LookupAPIKeyByHash(ctx, hash)`,
`store.go:336`), and the throttled touch takes it (`touchLastUsed(ctx,
rec, now)`, `:320`, `:352`), whose goroutine (`:403`) takes
`context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)` with
the session touch's comment (R-LC-2, 3.2). Without this the finding
moves into `store.go` and the key rises, and `write` refuses the rise.
THE TESTS (M-C2, M-C3): the key touch is tested like the session touch,
through a recording seam on `TouchAPIKeyLastUsed` or the `detachedFrom`
helper's table test, with the mutant recorded. THE COMPLETION (the opus re-review
of the fold, 2026-11-30): `AuthenticateContext` carries its `ctx`
inward: the lookup takes it (`LookupAPIKeyByHash(ctx, hash)`,
`store.go:336`), and the throttled touch takes it (`touchLastUsed(ctx,
rec, now)`, `:320`, `:352`), whose goroutine (`:403`) takes
`context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)` with
the session touch's comment (R-LC-2, 3.2). Without this the finding
moves into `store.go` and the key rises, and `write` refuses the rise.
THE TESTS (M-C2, M-C3): the key touch is tested like the session touch,
through a recording seam on `TouchAPIKeyLastUsed` or the `detachedFrom`
helper's table test, with the mutant recorded. The PAT scope monotonicity
property test walks this middleware: it and the auth suites are
re-run, and the opus review reads the diff.

## 4. The zones and their files (from the JSON)

THE ZONE RULINGS (RULING R-LC-7, the four changes' shared ruling): Z1
is every product file of `internal/server`, Z2 every test file of it,
Z3 includes `internal/commands/full`, Z6 is the top-level `plugins/**`
and `examples/**`, `internal/plugin/**` is Z7.

### 4.1 Z1, `internal/server` product files (16 findings, 9 files)

`routes_plugin.go` 3 (`:398`, `:1050`, `:1074`: threads),
`routes_reports.go` 3 (`:420`, `:464`, `:614`: a non-inherited new
context, traced on the lane's JSON before any edit, the package named,
R-LC-8 on that package's zone), `routes_remoteimport.go` 2 (`:615` the
stored job context, `:630` the rooted run: both suppressed, never
detached, R-LC-2), `routes_schedules.go` 2 (`:604`, `:625`: the same
pair), `tus.go` 2
(`:1223`, `:1237`: forwarded), `middleware_orgurl.go` 1 (`:379`: one
derivation), `routes_notify.go` 1 (`:228`: the deliverer's lifetime),
`routes_oidc.go` 1 (`:288`: the closure takes `ctx`), `routes_query.go`
1 (`:934`: the export job's detached context). Key: `internal/server
contextcheck` 16.

### 4.2 Z2, `internal/server` test files (0 findings)

R-L3. The wave records the zero on its own JSON and the key's absence
on its copy.

### 4.3 Z3, `cmd/testorama`, `internal/commands`, `internal/commands/full` (13 findings, 5 files)

`internal/commands/watch.go` 3 (`:464`, `:479`, `:498`: the shutdown
path, suppressed with its reason), `internal/commands/full/offline.go`
3 (`:183`, `:185`, `:191`) and `full/query.go` 3 (`:252`, `:254`,
`:256`): the opener, detached, `full/serve.go` 3 (`:259`, `:279`,
`:371`: the listeners), `internal/commands/run.go` 1 (`:292`: the comma
list, ruled, 3.4). Keys: `internal/commands contextcheck` 3, `noctx` 1;
`internal/commands/full noctx` 9.

### 4.4 Z4, `internal/query`, `internal/snapshot` (0 findings)

R-L3 and no product finding. The wave records the zero.

### 4.5 Z5, `internal/triage`, `internal/importfmt` (48 findings, 13 files)

`defects.go` 12, `custom_patterns.go` 9, `defect_merge.go` 4,
`manual_links.go` 4, `mutes.go` 4, `retriage.go` 4 (`:172`, `:234` the
lane's kick; `:472`, `:625` threads), `overrides.go` 3,
`fingerprint_aliases.go` 2, `service.go` 2, and one each in
`breaker.go` (`:82`), `custom_backfill.go` (`:101`),
`facts.go` (`:219`), `policy.go` (`:388`: a `triageRow` thread). Key:
`internal/triage contextcheck` 48.

### 4.6 Z6, `examples/**`, `plugins/**` (7 findings, 3 files)

`examples/synthetic/audit/harness.go` 4 (`:95`, `:132`, `:147`,
`:168`), `explain.go` 2 (`:82`, `:117`), `plugins/xcresult/db.go` 1
(`:265`). Keys: `examples/synthetic/audit noctx` 6, `plugins/xcresult
noctx` 1.

### 4.7 Z7, the rest (18 findings, 11 files)

`internal/tui/exec.go` 5 (`:114`, `:119`, `:128`, `:158`: the opener,
detached; `:177`: the editor, threaded), `internal/auth/sessions.go` 3
(`:305`, `:309`, `:320`: the detach), `internal/offline/offline.go` 2
(`:213` the heartbeat's lifetime, read; `:383` the listener), and one
each: `internal/auth/middleware.go` (`:441`: the store method, 3.6),
`internal/live/bridge.go` (`:153`: the cleanup, the detach's form,
ruled), `internal/ops/oneshot.go` (`:152`: the release, the detach's
form, ruled), `internal/plugin/host.go` (`:453`: the scoped
suppression, ruled), `cmd/gendocs-cli/main.go` (`:142`),
`cmd/testorama-srv/serve.go`
(`:148`), `internal/plugin/process.go` (`:120`: suppressed, the
lifecycle), `internal/plugin/testplugin/main.go` (`:390`). Keys: 11
(`internal/auth contextcheck` 4, `internal/tui noctx` 5, and nine of
one).

## 5. The order

THE WAVES: wave 1 Z1 alone (Z2 reads zero at birth: a recorded
reading); wave 2 Z3 alone (Z4 reads zero); wave 3 Z5 with Z6; wave 4
Z7 alone. A zone holds one lane at a time, of any class; this class's
lane on a zone starts when L3's lane has LEFT it (the classes visit a
zone in the order L2, L3, L4, L5). R-LC-8's cross-zone edits (a callee
in another package, a package the lane's JSON names) are taken only
where no open lane holds the file AND no lint lane of any class holds
the file's zone (the Z1 lane would enter `internal/plugin` at
`routes_notify.go:228` and `internal/reports` at the three
`routes_reports.go` lines while L3's Z7 lane may be open: the advice's
(d) is never crossed on a file-level condition alone, so the ZONE is
the second condition); otherwise the finding is the residue (task 6),
the zone named.

THE START, AGAINST THE WORK IN FLIGHT. THE BOX IS A STANDING CONDITION:
no lane runs lint or a test until the master records the box free (the
race battery's `RACE_P` measurement and the template fixture's
readings, `add-db-template-fixture` design 8, are what puts it
there); the box was lifted on 2026-11-30, and a later measurement puts
it back until the master records it free again. The anatomy's P lane
and the sweep's lanes hold web test files only, so no file here, but
the box until then. No test file is touched for the two linters
(R-L3), so the template fixture's lanes block no
finding here; the tests this change ADDS are new files or additions to
a package's own test files (`internal/auth`: a new `*_context_test.go`;
`internal/commands`: the watch agent's existing test file or a new
one; the server package: the export job's tests, new files), and the
added tests NEVER EDIT the fixture's named files (`internal/auth`:
zone A is `store_test.go` plus the new `dbtemplate_main_test.go`
exactly, while `middleware_test.go`, `oidc_rs_test.go` and
`sessions_bearer_test.go` follow `testDB` and are not edited;
`internal/triage`: `consumer_test.go`, `defects_test.go`,
`ingest_stamp_test.go`, `fingerprint_backfill_test.go`,
`plugindetector_main_test.go`). `add-retriage-hold-point` (the ledger's
item 10) owns `internal/triage/retriage.go` when its lane opens: the
Z5 lane takes that file only when no lane holds it, and otherwise
defers its four findings to the residue task (task 6) with the holder
named; the retriage reading (3.2) is written for that lane too. The
web changes hold web spec files; `fix-race-battery-shape` holds the
justfile and the manifest.

THE SLOT. The lanes' inner loops take no race slot; a lane's gate takes
one; at most two lint lanes, in the Go slot the template fixture is not
using.

## 6. The lane's route to the baseline (the lint gate's design 10, carried)

1. `cp scripts/lint-baseline.txt $TMPDIR/fix-lint-context-baseline.txt`
   at the lane's start.
2. The fixes, in the lane's worktree.
3. `LINT_BASELINE=$TMPDIR/fix-lint-context-baseline.txt bash
   scripts/lint-baseline.sh write` on the lane's tree: lowers what the
   lane shrank or emptied, REFUSES a rise or a new key (a threaded
   helper whose new `ExecContext` line attracts another linter's
   finding would show here: the lane answers for it).
4. The gate: `LINT_BASELINE=$TMPDIR/fix-lint-context-baseline.txt just check`.
5. THE EVIDENCE: the copy's diff against the committed file, every line
   lowered or dropped; the task note quotes it with both numbers per
   key, and names the gosec keys lowered by the cross-class lines with
   their class (none is expected here: the two G118 sites stay L5's,
   3.2; a key the copy shows lowered is quoted, never assumed).
6. THE MASTER LOWERS THE COMMITTED FILE at landing (the code by strict
   pathspec, `write` on the committed tree, the diff read against the
   lane's evidence, the file landed as its own commit, then the
   committed-tree battery).

## 7. The oracles (law L4: a gate is proven red under a named mutant)

- M-C1 THE ZONE READS ZERO: the lane's own JSON holds zero finding of
  `contextcheck` and `noctx` in the zone's files (Z2 and Z4: the
  recorded zero); the copy's keys lowered or dropped; `write` refused
  nothing.
- M-C2 THE DETACH KEEPS THE VALUES: a test that the detached work's
  context carries the parent's value, observed where the work runs.
- M-C3 THE DETACH DROPS CANCELLATION: a test that the parent's cancel
  does not reach the detached work (the work completes after
  `cancel()`); RED under the mutant (the parent context in place of the
  detached one), recorded.
- M-C4 THE THREAD REACHES: where a threaded context reaches a query, a
  test that a cancelled context stops the work, or the stated reason.
- M-C5 THE SHUTDOWN PATH: the watch agent's shutdown test (the signal
  context dead, the drain and the finish done); RED under the mutant
  (the shutdown on the signal's context), recorded.
- M-C6 THE CHILD AND THE LISTENER: for the editor (`tui/exec.go:177`):
  a test that cancelling the context ends the child (the run's own
  command at `run.go:292` is suppressed, not threaded, 3.4, so no test
  is owed there); for the listeners: the serve's shutdown test that
  the listener closes; for the opener: the stated
  reading (the browser outlives the command) and a test where the
  opener's start can be observed (a fake opener binary in a temp dir:
  the child is started and the command returns without waiting for
  it).
- M-C7 THE COMMITTED FILE IS UNCHANGED BY THE LANE; the gate's verdict
  line names the copy.
- M-C8 THE GUARD: a scratch void directive in a tracked file of the
  lane's tree fails the script before the linter runs; every directive
  the lane wrote parses (`Report.Warnings` empty).
- M-C9 THE PACKAGE IS GREEN: `just testf '.' ./<package>` for each
  touched package (the server package: the touched families, and the
  server battery at the landing); the property test of the PAT scope
  monotonicity re-run for the store method (3.6).

## 8. The review tiers (the advice's row L4)

- THE SPEC REVIEW: opus (the advice's tier; the fallback reviewer first
  while the Claude quota is out, the opus review of record on the
  record once it returns, against the same brief).
- THE CODE REVIEW, per wave: OPUS on every product file (the whole
  class is product files; the six the advice names are read line by
  line: `internal/auth/middleware.go`, `sessions.go`, `internal/commands/watch.go`,
  `routes_oidc.go`, `tus.go`, `internal/live/bridge.go`), by mutation
  over M-C2, M-C3 and M-C5 (the reviewer re-plants at least the
  detach's mutant and the shutdown's); SONNET on the test files this
  change adds. Fix-first verdicts get a fix round.
- A finding a lane reads as a product fault is routed and ruled by the
  owner (BLOCKED with the finding).

## 9. Rulings

- R-LC-1 The thread: the work that belongs to the request takes the
  request's context, parameter first.
- R-LC-2 The detach: work that must outlive the request takes
  `context.WithoutCancel(parent)` with its comment (values kept,
  cancellation dropped); work that must END AT SHUTDOWN takes the
  service's root context where the service has one, its values passed
  explicitly, and where the service has none at HEAD no root is added
  by this change (ledgered): the line is suppressed naming the
  lifetime and the shutdown gap; a context a registry STORES is never
  request-derived: suppressed naming the storage; never a bare
  background where the parent's values matter.
- R-LC-3 The shutdown path: the fresh context stays, the reported line
  suppressed with its reason.
- R-LC-4 The child: `CommandContext` with the site's context; an opener
  that outlives the command takes `WithoutCancel`; a child process or
  a goroutine its owner ends by its own lifecycle (the plugin process's
  group kill; the supervisor that `Host.Stop`'s `stopCh` ends) keeps
  its command or its go statement under a scoped suppression naming
  the lifecycle.
- R-LC-5 The listener, the query, the request: the context-carrying API
  with the context the site has.
- R-LC-6 The store method: `(*KeyStore) AuthenticateContext(ctx, token)`,
  the stdlib's `*Context` sibling, called by the middleware;
  `Authenticate(token)` stays as its wrapper over
  `context.Background()`; `AuthenticateContext` threads `ctx` into the
  lookup and detaches the throttled touch (`WithoutCancel`, R-LC-2);
  no test file and no Z1 file is edited.
- R-LC-7 The zones (the four changes' shared ruling).
- R-LC-8 The fix where the drop is: a cross-zone edit only where no
  open lane holds the file AND no lint lane of any class holds the
  file's zone (else the residue, task 6, the zone named), the file
  named in the note; a non-inherited new context is traced on the
  lane's own JSON before any edit, the package named.

## 10. Risks and trade-offs

- A DETACH THAT MAKES A GOROUTINE IMMORTAL (R-LC-2's long-running
  shape): the rule names it, the opus review reads every long-running
  site for it, and the shutdown test (M-C5's sibling where one exists)
  is the oracle.
- THE RETRIAGE KICK UNREACHED BY SHUTDOWN (the ruling on
  `retriage.go:172`, `:234`, 3.2, lawful as a NAMED gap): the kicked
  pass is unreachable by shutdown; at HEAD it can run into a closed
  database at server stop, or outlive a test's cleanup (a goroutine
  leak, "sql: database is closed"). The suppression's reason says it
  ("unreached by shutdown"); the gap closes when
  `add-retriage-hold-point` gives `triage.Service` its root (the
  proposal's Follow-ups).
- A THREADED CONTEXT THAT CANCELS WORK THAT USED TO COMPLETE (a helper
  that now stops when the client disconnects): for the transaction
  helpers the transaction already carried the request's context; for a
  new `QueryRowContext` the behaviour is the request's, which is the
  wanted one; M-C4 names it where the seam exists.
- A SUPPRESSION THAT HIDES A REAL DETACH FROM THE REVIEW: every
  suppression names the lifetime in its reason; the reviewer reads each
  against its code.
- A CROSS-ZONE EDIT THAT COLLIDES WITH ANOTHER LANE: R-LC-8's
  condition (no open lane holds the file) is the master's check at the
  dispatch, recorded.
- AN OPENER KILLED BY A CANCELLED COMMAND: bounded by
  `WithoutCancel` on the opener sites and M-C6's reading.
- AN EDITOR LEFT RUNNING AFTER THE TUI QUITS: the editor at
  `tui/exec.go:177` runs under bubbletea's `tea.ExecProcess`, which
  ignores SIGINT and SIGTERM while the child runs; the thread (R-LC-4)
  gives the command the TUI's context, so the cancel reaches the child
  through `CommandContext`, never through a signal: M-C6's test reads
  it, and the opus review reads the editor's exit path.
- A REQUEST-DERIVED CONTEXT STORED IN A REGISTRY: ruled against
  (R-LC-2's clause); the four registry lines of 3.2 are suppressed,
  never detached, and the opus review reads each suppression against
  `EnsureJob`.
- THE LEDGER'S `WaitDelay` BUG: `run.go:292` takes the comma list and
  is not threaded here (3.4); the bug stays with its own change, the
  one that threads the context with its `WaitDelay`, recorded.

## 11. Open questions

None blocking. The product-fault candidates are listed in the proposal
with their lines; each is BLOCKED with the finding when a lane meets
it, and the opus review rules the six named files. The rulings the
design left open are folded (`bridge.go:153`, `oneshot.go:152`,
`run.go:292`, `facts.go:219`: 3.2, 3.3 and 3.4).
