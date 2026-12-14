# Fix the lint debt's context class: the context threaded, the detach that keeps the values, the shutdown path named

## Why

THE OWNER'S DELEGATION, verbatim: "Keep finishing all open tasks, use
opus advisor if u have questions." The advice it bought
(`openspec/advice/2026-11-29-open-questions.md`, the LINT section) rules
this change as its L4, verbatim: "L4 `fix-lint-context` (contextcheck,
noctx): opus spec review and opus code review for product files
(`auth/middleware.go`, `sessions.go` touchLastUsed, `commands/watch.go`
shutdown, `routes_oidc.go`, `tus.go`, `live/bridge.go`). A deliberate
detach becomes `context.WithoutCancel(r.Context())` with a comment. A
shutdown-path new context stays, with a scoped nolint and its reason.
Sonnet for the test files." And its (c): "`noctx` and `contextcheck` in
`_test.go` files ... They are hygiene linters, not security linters. A
test request without a ctx is harmless", the lint gate's R-L3.

THE MEASURED DEBT, this class. The born reading
(`$HOME/.tmp-ci/flg-R4.json`: 2487 findings in 193 keys, identical to
the committed `scripts/lint-baseline.txt`, born 2026-11-29 at
`91c6928c`) holds 102 findings of this class in 18 keys, 4.1 percent of
the debt: `contextcheck` 75, `noctx` 27. EVERY ONE IS IN A PRODUCT FILE:
R-L3 took the two linters out of `_test.go` files before the baseline
was born, so two zones read zero (Z2 and Z4) and the class is the
smallest and the most delicate: each fix touches a request path, a
goroutine's lifetime or a child process's. By zone (design 2 has the
table with every file):

| Zone | Directories | Findings | Files | `contextcheck` | `noctx` | Keys |
| --- | --- | --- | --- | --- | --- | --- |
| Z1 | `internal/server` product files | 16 | 9 | 16 | 0 | 1 |
| Z2 | `internal/server` test files | 0 | 0 | 0 | 0 | 0 (R-L3) |
| Z3 | `cmd/testorama`, `internal/commands`, `internal/commands/full` | 13 | 5 | 3 | 10 | 3 |
| Z4 | `internal/query`, `internal/snapshot` | 0 | 0 | 0 | 0 | 0 (R-L3) |
| Z5 | `internal/triage`, `internal/importfmt` | 48 | 13 | 48 | 0 | 1 |
| Z6 | `examples/**`, `plugins/**` | 7 | 3 | 0 | 7 | 2 |
| Z7 | the rest | 18 | 11 | 8 | 10 | 11 |

WHAT THE CLASS MEANS. `contextcheck` (75) reports a function on a
request path that does not pass the context it was given (43 sites in
`internal/triage`'s two transaction helpers `triageRow` and `emit`, and
32 others: a closure that captures `r` instead of taking `ctx`, a
stored context used in place of the request's, a goroutine that builds
its own background, a helper called without the ctx its caller holds),
and `noctx` (27) reports an `exec.Command`, a `net.Listen`, a `db.Query`
or a `client.Get` that takes no context (17, 6, 3 and 1). The fixes are
three moves, and which one a site takes is a judgment about LIFETIME,
which is why the advice puts an opus review on every product file: the
context is THREADED where the work belongs to the request; a DETACH
that must outlive the request takes `context.WithoutCancel(parent)` with
a comment (the values kept, the cancellation dropped: the tenant and the
request id survive, the client's disconnect does not kill the work); a
SHUTDOWN PATH's fresh context STAYS, with a scoped suppression naming
the reason (the context it was given is already dead).

WHY THIRD. After L2 and L3 the dead code, the dead stores and the bare
closes are gone, so a context fix lands on a line whose resources are
already in order (a threaded helper's `rows` is already deferred). Two
of L5's gosec findings (G118, the goroutine that builds a background
context while a request context is in scope: `routes_remoteimport.go:630`
and `routes_schedules.go:625`) sit on this class's rooted-run goroutines,
which this change suppresses for `contextcheck` and does not detach:
they stay L5's (design 1 and 3.2), and a gosec key a cross-class line
lowers shows on the lane's copy, quoted with its class (design 6). The
advice's (a) rules the
file: "Only the master regenerates the baseline, and only downward, at
landing. Lanes never edit it."

## What changes

1. THE CLASS'S FINDINGS ARE DRIVEN TO ZERO IN ITS ZONES, each finding
   FIXED by one of the three moves, or SUPPRESSED where lawful inline on
   the reported line in the parsed form `//nolint:<linter> // <reason>`
   naming the reason (the shutdown path's fresh context; a child whose
   lifetime its own owner ends by design). No path-wide exclude is
   added; R-L3 stays.
2. THE THREAD (RULING R-LC-1, design 3.1): a function on a request path
   that drops the context takes `ctx` as its first parameter and passes
   it down; the call sites pass theirs. The two triage helpers
   `triageRow` and `emit` take the context (43 call sites in ten
   files: `defects.go` 12, `custom_patterns.go` 9, `defect_merge.go` 4,
   `manual_links.go` 4, `mutes.go` 4, `overrides.go` 3, `retriage.go` 2,
   `fingerprint_aliases.go` 2, `service.go` 2, `policy.go` 1), and their
   statements run under it.
3. THE DETACH (RULING R-LC-2, design 3.2): a goroutine or a callee that
   must outlive its request (the session's last-used touch after the
   response, an export job that must see the requester's standing
   filter, a cleanup after a dying context) takes
   `context.WithoutCancel(parent)` with a comment naming what outlives
   what; the VALUES are kept and the cancellation dropped. Never a fresh
   `context.Background()` where the parent's values matter. A context a
   job registry STORES (a loop's lifetime, deduplicated to its first
   requester) is never request-derived: the handler passes the server's
   root and the line carries the scoped suppression naming the storage.
   A detach that must end at the service's shutdown takes the service's
   root where the service has one; where the service has none at HEAD no
   root is added by this change (ledgered) and the line is suppressed
   naming the lifetime and the shutdown gap.
4. THE SHUTDOWN PATH (RULING R-LC-3, design 3.3): a function that runs
   after its signal context died (the watch agent's flush-and-finish)
   keeps its fresh context, and each reported call line carries
   `//nolint:contextcheck // <the reason>`; the live bridge's UNLISTEN
   cleanup is ruled the detach instead,
   `context.WithTimeout(context.WithoutCancel(ctx), 2s)` with its
   comment kept (design 3.3).
5. THE CONTEXT-CARRYING APIS (RULINGS R-LC-4 and R-LC-5, design 3.4):
   `exec.CommandContext(ctx, ...)`, `(*net.ListenConfig).Listen(ctx,
   ...)`, `db.QueryContext(ctx, ...)`, `http.NewRequestWithContext(ctx,
   ...)` with the context the site has; an opener that must outlive the
   command takes `exec.CommandContext(context.WithoutCancel(ctx), ...)`;
   a child its owner ends by its own lifecycle (the plugin host's
   process, ended by the group kill) keeps `exec.Command` under a scoped
   suppression that names the lifecycle.
6. THE LANE'S ROUTE TO THE BASELINE (the lint gate's design 10): the
   copy under `$TMPDIR/fix-lint-context-baseline.txt`, lowered with
   `write` on the lane's tree, read as the lane's gate, its diff the
   evidence; the master lowers the committed file at landing.
7. THE LETTER (design 8): `security`'s "Hardened static analysis" is
   modified in its R-L3 clause: a product file's finding of these two
   linters is paid by the context discipline (threaded, detached with
   `WithoutCancel` and its comment, a shutdown path's fresh context kept
   under a scoped suppression). The delta's text stands on the letter
   `fix-lint-resources` (L3) leaves at its archive, carried whole, so
   this change archives after `fix-lint-resources` has (tasks, task 7).
   `ci-release` carries no delta.

THE ORDER (design 5): the classes walk L2, L3, L4, L5; within a class
the zones in the advice's order, two at a time, file-disjoint: wave 1
Z1 (Z2 reads zero at birth and is a recorded reading), wave 2 Z3 (Z4
reads zero), wave 3 Z5 with Z6, wave 4 Z7 alone. A zone holds one lane
at a time, of any class; this class's lane on a zone starts when L3's
lane has left it. A cross-zone edit (R-LC-8) waits for the file's
holder AND for the lint lane of any class on the file's zone: otherwise
the finding is the residue (task 6), the zone named.

## Capabilities

### Modified capabilities

- `security`: "Hardened static analysis" is modified in its R-L3 clause
  (a product file's `noctx` or `contextcheck` finding is paid by the
  context discipline: threaded; detached with `context.WithoutCancel`
  and its comment, the values kept and the cancellation dropped; a
  shutdown path's fresh context kept under a scoped suppression with
  its reason), with two scenarios; the letter also carries the child
  process its owner ends by its own lifecycle (its command kept under
  a scoped suppression naming that lifecycle).

### New capabilities

None.

`ci-release` carries no delta: neither of the lint gate's two
requirements changes its letter for this class. The validator under
`--strict` refuses a change without a delta; the one this change carries
is the letter its class truly changes.

## Impact

The files, by zone, read from the JSON (design 4 carries the lines):

- Z1 (16 findings, 9 product files): `internal/server/routes_plugin.go`
  3 (`detachRuntime`, `buildPluginViews` twice), `routes_reports.go` 3
  (`:420`, `:464`, `:614`: a non-inherited new context the lane traces
  on its own JSON before editing, R-LC-8), `routes_remoteimport.go` 2
  (`:615` the stored job context, `:630` the rooted run's goroutine:
  both suppressed, never detached, R-LC-2), `routes_schedules.go` 2
  (`:604`, `:625`: the same pair),
  `tus.go` 2 (the log adapter's `context.Background()`), and one each in
  `middleware_orgurl.go`, `routes_notify.go`, `routes_oidc.go` (the
  callback's `fail` closure), `routes_query.go`.
- Z2: none (R-L3; the zone's reading at birth is zero and the lane's
  copy confirms it).
- Z3 (13 findings, 5 product files): `internal/commands/watch.go` 3
  (the shutdown path's three call lines), `internal/commands/full/offline.go`
  3 and `full/query.go` 3 (the browser opener), `full/serve.go` 3 (the
  listeners), `internal/commands/run.go` 1 (the user's own command).
- Z4: none (R-L3).
- Z5 (48 findings, 13 product files): `internal/triage/defects.go` 12,
  `custom_patterns.go` 9, `defect_merge.go` 4, `manual_links.go` 4,
  `mutes.go` 4, `retriage.go` 4, `overrides.go` 3, `fingerprint_aliases.go`
  2, `service.go` 2, and one each in `breaker.go`, `custom_backfill.go`,
  `facts.go`, `policy.go`.
- Z6 (7 findings, 3 product files): `examples/synthetic/audit/harness.go`
  4, `explain.go` 2, `plugins/xcresult/db.go` 1.
- Z7 (18 findings, 11 product files): `internal/tui/exec.go` 5 (the
  opener and the editor), `internal/auth/sessions.go` 3 (the reap twice
  and the touch), `internal/offline/offline.go` 2, and one each in
  `internal/auth/middleware.go`, `internal/live/bridge.go`,
  `internal/ops/oneshot.go`, `internal/plugin/host.go`,
  `cmd/gendocs-cli/main.go`, `cmd/testorama-srv/serve.go`,
  `internal/plugin/process.go`, `internal/plugin/testplugin/main.go`.

- No migration, no API change outside the packages whose helpers take
  the context (the triage helpers' signatures; the key store's new
  `AuthenticateContext` method, `Authenticate(token)` staying as its
  wrapper: design 3.6, no test file and no Z1 file edited). An error
  path is not changed
  by design; a LIFETIME is (a goroutine that now survives the response,
  a child that now dies with its context), and each such change has a
  test (design 7).
- Zones: disjoint from every other open change's files (no test file is
  touched for the two linters; the tests this change ADDS are new files
  or additions to the package's existing test files, never the template
  fixture's named files (`internal/auth`: zone A is `store_test.go` plus
  the new `dbtemplate_main_test.go` exactly, while `middleware_test.go`,
  `oidc_rs_test.go` and `sessions_bearer_test.go` follow `testDB` and are
  not edited; `internal/triage`: `consumer_test.go`, `defects_test.go`,
  `ingest_stamp_test.go`, `fingerprint_backfill_test.go`,
  `plugindetector_main_test.go`); `add-retriage-hold-point`, when its
  lane opens on `internal/triage/retriage.go`, holds that file: design
  5). THE PACKAGES R-LC-8 ENTERS (a fix where the drop is, only where
  no open lane holds the file AND no lint lane of any class holds the
  zone, else the residue): `internal/reports` (the three
  `routes_reports.go` lines' drop, traced on the lane's JSON),
  `internal/plugin` (where the deliverer's goroutine of
  `routes_notify.go:228` is started) and the package the lane's JSON
  names for a non-inherited new context.
- The docs: no paragraph is owed.

## Open questions

None at spec time. THE LAW FOR A PRODUCT FAULT: a finding whose fix
would change a lifetime a user depends on is not fixed by a lane alone;
the lane stops at that finding, writes it BLOCKED with the finding, and
the master routes it. The reading names the candidates, and the opus
review rules each of the six files the advice names:

- `internal/commands/run.go:292` (`exec.Command` for the user's own
  test command): `CommandContext` with the run's context makes a
  cancelled run end its child, which is the wanted behaviour and the
  standard companion of the ledger's open bug, the command wrapper's
  missing `WaitDelay` (`commands/run.go:306`, the ledger's item 8): a
  child whose grandchildren hold the
  pipes would hang `Wait` without `WaitDelay`. RULED (the opus review
  of record, 2026-11-30): the child is already ended by the runner's
  own signal path (it forwards the first signal and kills on the
  second, `run.go:310-335`), so the line takes the comma list
  `//nolint:gosec,noctx // opaque by design: the user's own command line; the runner ends the child through its own signal path (R-LC-4)`
  (design 3.4 and 3.5); the context is not threaded here, and the
  `WaitDelay` bug stays with its own change, which threads it with its
  `WaitDelay`.
- `internal/auth/middleware.go:441` (`m.cfg.Store.Authenticate(token)`):
  the key store's `Authenticate` takes no context, and there is no
  `Store` interface: `Config.Store` is a concrete `*KeyStore`
  (`middleware.go:31`), so threading `Authenticate` would edit the auth
  test files that call it (`store_test.go` among them, the template
  fixture's zone A), `routes_reports.go:226` in Z1 and `store.go:377`.
  RULED (the opus review of record, 2026-11-30; R-LC-6, design 3.6):
  the lane adds `(*KeyStore) AuthenticateContext(ctx, token)`, the
  stdlib's `*Context` sibling; the middleware calls it, and
  `Authenticate(token)` stays as its wrapper over
  `context.Background()`; the new method threads `ctx` into
  `LookupAPIKeyByHash` and detaches `touchLastUsed`'s goroutine
  (`store.go:320`, `:336`, `:352`, `:403`; M-C2 and M-C3 for the key
  touch); no test file and no Z1 file is edited; the
  "PAT scope monotonicity" property test is re-run.
- `internal/auth/sessions.go:320` (`touchLastUsed`): the detach the
  advice names: the UPDATE after the response takes
  `context.WithoutCancel(ctx)`; a test that the touch lands after the
  request's context is cancelled (M-C3) and carries the request's
  values (M-C2).
- `internal/server/routes_remoteimport.go:615` and
  `routes_schedules.go:604` (`EnsureJob(s.imports.ctx, ...)`), with
  `:630` and `:625` (the goroutines' `RunOnce(s.imports.ctx, job)`):
  the job must outlive the request, and `Registry.EnsureJob`
  (`internal/ops/jobs.go:243`) writes nothing: it makes
  `jctx, cancel := context.WithCancel(ctx)`, stores the cancel for
  `RemoveJob`, and starts `go r.loop(jctx, j, 0)`, so the context it is
  given IS the job loop's stored lifetime, deduplicated to the FIRST
  requester's. A request-derived context there would park one
  requester's principal and org on a job for the server's life. All
  four lines keep `s.imports.ctx`, each under the scoped
  `//nolint:contextcheck // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob)`;
  G118 on `:630` and `:625` (the `context.Background()` fallback at
  `:633` and `:628` when no root is set) stays L5's, named in the note
  (design 3.2); read and recorded; the opus review of record ruled the
  stored-job ruling lawful.
- `internal/server/routes_query.go:934` (`exportOrStreamCSV`): the
  detached export job already re-attaches the principal onto a bare
  `context.Background()` by hand (`:950` to `:953`) so the standing
  filter bounds the export; `context.WithoutCancel(r.Context())` is
  that move done completely (every value kept, the cancellation
  dropped), and the lane writes it with the comment.
- `internal/triage/facts.go:219`
  (`syncDetectorFacts(context.Background(), ...)`): RULED (the opus
  review of record, 2026-11-30): thread `ctx` if `syncDetectorFacts`
  is compute-only; the lane confirms it writes nothing; if it writes,
  the site takes the detach (design 3.2).
- `internal/live/bridge.go:153` and `internal/ops/oneshot.go:152`: the
  cleanup after a dying context: RULED (the opus review of record,
  2026-11-30): both take `context.WithTimeout(context.WithoutCancel(ctx), 2s/5s)`
  (two seconds at the bridge, five at the release), the existing
  comments kept, no directive: a fix with the same semantics (design
  3.3 and 3.2).

## Follow-ups to ledger

- THE CONTEXT DISCIPLINE AS A LAW OF ITS OWN: this change carries the
  three moves as rulings and in the R-L3 clause of "Hardened static
  analysis"; a dedicated requirement (every request-scoped goroutine
  either ends with the request or is detached with its comment) would
  be a capability of its own, proposed after the debt is paid.
- THE TEST FILES' DIRECTIVES: none left (R-L3 took the linters out of
  tests and L2 deleted the void ones); recorded, nothing owed.
- THE RETRIAGE HOLD POINT: `add-retriage-hold-point`'s lane, when it
  opens, and this change's Z5 lane never hold `retriage.go` together
  (design 5).
- THE TRIAGE SERVICE'S ROOT: `triage.Service` has no root context at
  HEAD; giving it one is a lifecycle change in a file
  `add-retriage-hold-point` owns: that change is the owner that may
  give `triage.Service` its root. Not this change's: the kick sites
  (`retriage.go:172`, `:234`) and the manual backfill
  (`custom_backfill.go:101`) take the scoped suppression naming the
  lifetime and the shutdown gap (design 3.2); the root-derived form
  only where a root exists. THE RISK NAMED (design 10): until then the
  kicked pass is unreached by shutdown (a closed database at server
  stop, or a goroutine outliving a test's cleanup).
