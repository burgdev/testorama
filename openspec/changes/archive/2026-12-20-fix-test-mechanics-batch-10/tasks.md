# Tasks: fix-test-mechanics-batch-10

THE LAWS: this spec pass's clone `/home/tobias/.tmp-ci/test-mech-b10-spec`
on branch `fix-test-mechanics-batch-10` from `83f04a99` (that commit is
`main`); the shared worktree READ-ONLY (any git read against it carries
`GIT_OPTIONAL_LOCKS=0`); the spec pass's readings under
`~/.tmp-ci/test-mech-b10-logs/` (`01-`..`04-`, `probes/`), the
implementation pass's logs under a directory of its own;
`TMPDIR=~/.tmp-ci`; the devtool built (go-1.27 first on PATH — the
system `go` is 1.18.1 and cannot parse the module's directive; the
focused runs carried `PATH=/usr/lib/go-1.27/bin:$PATH` through the
compile slot); Go tests only `./devtool test '<Focus>' '<pkg>'` under
`scripts/compile-slot.sh`; the clone has NO `web/node_modules` and
`pnpm install` is never run here — the web unit cell and the docs
demonstrations run in a clone whose `web/node_modules` is lawful (the
master's dispatch decides; the lane-worker skill's install law); never
two compile-heavy gates at once; every mutant in a scratch copy or by a
byte-restored edit, every red recorded in the handoff (A9); `dev lint`
ONCE, at the end. A4: the specs state what each test pins and which
mutant reds; the mechanics are the implementer's. The brief's words are
spec content, carried verbatim in the proposal. The design is
`design.md` (seven sections).

THE ZONE (design §6): `internal/mcp/session_store_test.go` (or a new
`session_detached_pin_test.go`); `web/tests/storageView.spec.ts`;
`scripts/docs-hit-check.mjs`;
`openspec/changes/fix-test-mechanics-batch-10/**`. No product file.
Item 5 lands NOTHING: it is returned to the queue (the proposal's item
5; the master queues it as its own change).

## 1. Item 1 — `internal/mcp`: the detached writes' request context

- [x] 1.1 THE BEHAVIOURAL PIN P1-a (design §1.1): the held-writer pole
  on BOTH detached writes — the touch (a row past a sixth of the TTL:
  hold the single writer, `Validate` on a `WithCaller` request context,
  cancel the request's context, release, `flush`, the row's last-seen
  advanced) and the expiry delete (an expired row: the same pole, the
  row removed). The helper is the existing pin's shape
  (`TestMCPSessionStoreExpiryDeleteIsDetached`'s hold), one helper, both
  writes.
  (DONE: `internal/mcp/session_detached_pin_test.go` —
  `TestMCPSessionStoreDetachedTouchSurvivesRequestCancel` +
  `TestMCPSessionStoreDetachedDeleteSurvivesRequestCancel`, one
  `heldWriterPole` helper; green under `-race`:
  `~/.tmp-ci/test-mech-b10-logs/impl/10-item1-pins-green.log`)
- [x] 1.2 THE SOURCE READ P1-b (design §1.3): no function literal handed
  to `s.detach` inside `Validate` names the request's context variable;
  refusals by name; the re-anchor note in the read's failure line (the
  construction updates the read in the same change).
  (DONE: `TestMCPSessionStoreValidateDetachLiteralsNameNoRequestContext`
  — go/parser, mode 0, the method and its request-context parameter found
  by position; green in `10-item1-pins-green.log`; the refusal names the
  literal and carries the re-anchor note — see the mutant logs)
- [x] 1.3 THE MUTANTS, each red at its pin, recorded: M1-a the touch's
  closure threaded (`s.touchRow(ctx, h)`) — P1-a reds deterministically
  (the spec pass's probe reds the same way: `03-item1-mutant-m11c.log`)
  and P1-b reds naming the literal; M1-b the delete's closure threaded
  (`s.deleteRow(ctx, …)`) — P1-a reds at the delete's pole (the row
  survives the release) and P1-b reds. The standing pins green under
  both mutants is the recorded reason the pin exists (the train's
  four-pin table; `03-`, `04-`). Every file byte-restored (`cmp`).
  (DONE: M1-a red at the touch pole (last_seen_at = 1699999399999, want
  1700000000000, `err="context canceled"`) and at P1-b naming the
  literal at session_store.go:298 —
  `~/.tmp-ci/test-mech-b10-logs/impl/11-item1-mutant-m1a.log`; the
  hosted pair green under it: `12-item1-mutant-m1a-hosted.log`. M1-b red
  at the delete pole (the row survives) and at P1-B naming the literal
  at session_store.go:292 — `13-item1-mutant-m1b.log`; the hosted pair
  green under it: `14-item1-mutant-m1b-hosted.log`; the three standing
  unit pins green under BOTH mutants (the reason). Restores verified:
  `cmp` identical, sha256 60bef3dd… before and after
  (`00-sha256-before.txt`, `session_store.go.orig` kept)
- [x] 1.4 THE CELLS: `./devtool test
  'TestMCPSessionStore(ExpiryDeleteIsDetached|DetachedWritesCarryNoRequestValues|TouchThrottle)|TestMCP.*Detached'
  './internal/mcp'` (the new pin and the standing detached-write pins)
  green under `-race`, plus the hosted family
  (`'./internal/server'`) at the lane's focused cut.
  (DONE: the six cells green under `-race`, `ok … 6.898s` —
  `10-item1-pins-green.log`; the hosted focused cut green under both
  mutants (`12-`, `14-item1-mutant-m1*-hosted.log`, `ok … 14.2s`); the
  WHOLE `./internal/mcp` package on the cured tree, 26 PASS, `ok …
  13.7s`, the Postgres leg `TestMCPSessionStorePostgres` PASS on Docker
  (3.04s) — `15-item1-whole-package-sqlite-pg.log`)

## 2. Item 2 — `web/tests/storageView.spec.ts`: the midnight time bomb

- [x] 2.1 THE CELL FIXED ON THE SIMULATED CLOCK (design §2): the cell
  pins the fresh stamp at a simulated 23:59 (time-only, the standing
  expectation) and, the clock advanced to a simulated 00:01, the fresh
  fixture rebuilt from the simulated now pins the date form with the
  view's own comparison and formatter (the sibling cell's precedent).
  The cell reads the real clock never; the fake is unfaked in `finally`
  (the sibling cells' shape).
  (DONE: `web/tests/storageView.spec.ts`, the cell
  "renders the as-of stamp and states the rollup delta policy (the
  simulated clock: both sides of midnight)" — `vi.useFakeTimers({
  shouldAdvanceTime: true })` (the prefsStore.spec shape) +
  `setSystemTime` 23:59 → 00:01; green:
  `~/.tmp-ci/test-mech-b10-logs/impl/20-item2-cell-green.log`, 16/16)
- [x] 2.2 THE MUTANTS, each red at its pin, recorded: M2-a the
  comparison removed — reds at the 00:01 leg; M2-b the comparison
  inverted — reds at the 23:59 leg; M2-c the clock control removed —
  the standing defect back, its rate the five-minute window (the
  recorded real-world red:
  `~/.tmp-ci/error-copy-logs/fixround/cont-flake-storageView.run2.log`),
  evidence, never the oracle. Every scratch edit byte-restored.
  (DONE: M2-a red at the 00:01 leg — `expected 'as of 11:56 PM' to be
  'as of Dec 19, 11:56 PM'` —
  `~/.tmp-ci/test-mech-b10-logs/impl/21-item2-mutant-m2a.log`; M2-b red
  at the 23:59 leg — `expected 'as of Dec 19, 11:54 PM' to match
  /^as of \d{1,2}:\d{2}/` — `22-item2-mutant-m2b.log`; M2-c stands as
  ruled: the recorded real-world red is its evidence, no run owed;
  restores `cmp` identical, sha256 9876f44e… before and after
  (`00-sha256-before.txt`, `StorageView.vue.orig` kept)
- [x] 2.3 THE CELL by the recipe's own line (`pnpm exec vitest run
  tests/storageView.spec.ts --maxWorkers=2` in a clone whose
  `web/node_modules` is lawful): green, twice in one run — the two
  legs.
  (DONE: `20-item2-cell-green.log` — Test Files 1 passed, Tests 16
  passed (16), rc 0; the cell's two legs ran in the one test — the
  23:59 mount and the 00:01 mount)

## 3. Item 3 — `scripts/docs-hit-check.mjs`: the default-root gate

- [x] 3.1 THE GATE (design §3): the context gate compares against the
  root the leg asks for — `load.root || 16` — in `judgeCoarse` and
  `judgeFine`; a context whose computed root is not the leg's root is
  the existing harness fault (exit 2, naming the leg, every load
  judged, before any button is judged).
  (DONE: `DEFAULT_ROOT = 16` named in the script (the manifest records
  it beside `smallRoot`), the comparison `load.root || DEFAULT_ROOT` in
  both judges, the harness fault before `settle`)
- [x] 3.2 THE MUTANT M3-a's demonstration, recorded: a default-root leg
  in a context whose root is not 16 (the small-root pass's own
  `--blink-settings=defaultFontSize=<n>` at a value that is not 16, or
  a stubbed context) — before the cure the leg judges under a false
  label, after it faults; both runs' tails in the handoff.
  (DONE: a browser started at `--blink-settings=defaultFontSize=15`
  (the scratch copies `rigs/zz-m3a-*.mjs`), the landing + the
  quick-start page at 390: BEFORE (the standing small-root-only
  comparison) `OK — 38 buttons judged`, exit 0, the measures true, the
  label wrong —
  `~/.tmp-ci/test-mech-b10-logs/impl/44-item3-mutant-m3a-before-false-label.log`;
  AFTER the cure exit 2, 4 harness faults naming the leg — `the root
  font size reads 15px, not the 16px root the leg asks for — the
  context's default root is not the browser default` —
  `45-item3-cure-root-gate.log`)

## 4. Item 4 — `scripts/docs-hit-check.mjs`: the settle's signal

- [x] 4.1 THE SIGNAL AS THE GATE (design §4): the settle's first act is
  the bounded `page.waitForSelector('html[data-has-hydrated="true"]')`;
  a page that never signals is the harness fault (exit 2), never a
  partially-judged list; the two-read stability loop stays as the belt,
  never the gate.
  (DONE: `settle(page, sel, load)` waits the signal under
  `HYDRATION_SIGNAL_TIMEOUT = 5000` (the bound stated with its measured
  fact), a never-signalling page faults naming the leg and returns
  before any read; the belt loop unchanged)
- [x] 4.2 THE STATIC PIN P4-b: the signal's wait precedes the first
  `BUTTONS` read (a read of the script); the wait deleted reds naming
  it.
  (DONE: the pin is a startup self-read in `main()` — the script reads
  its own `settle` body (parsed to the closing brace) and refuses with
  exit 2 unless the signal's wait precedes the first `BUTTONS` read;
  the wait deleted from a scratch copy reds it, exit 2, naming the
  fault: `~/.tmp-ci/test-mech-b10-logs/impl/40-item4-p4b-mutant-static.log`)
- [x] 4.3 THE MUTANT M4-a's demonstration, recorded: a page whose
  buttons mount in TWO commits (a static rig served the check's own
  way, or a stubbed page object) — without the signal the settle can
  return between the commits (the second commit's buttons unjudged),
  with it the read waits and sees both; both runs' tails in the
  handoff.
  (DONE: the rig `rigs/two-commit/` (3 buttons at ~300 ms, 5 more at
  ~1500 ms with the signal, served by the check's own server through
  the redirected-BUILD scratch copies): the CURE judges 24 buttons (8 ×
  the three loads — both commits), `41-item4-cure-two-commit.log`; the
  MUTANT (the standing settle) judges 9 (3 × the three loads — commit 1
  only, exit 0, the false pass),
  `42-item4-mutant-m4a-two-commit.log`; the never-signalling copy of
  the rig: exit 2, a fault per load naming the leg,
  `43-item4-never-signals-fault.log`)

## 5. Item 5 — RETURNED, nothing owed here

- [x] 5.1 NOTHING LANDS (the proposal's item 5, A16): the batch names
  the item returned; the mute in
  `web/tests/journey/error-copy-by-kind.e2e.ts` stands untouched; the
  handoff carries the return (the race real — a lost `?next`; the cure
  product code: a guard awaiting the router's readiness; the pin shape
  and the nearest capability `auth-tenancy` :: "The login door
  redirects to SSO when configured" recorded for the queue).
  (DONE: the mute's file untouched — `git diff` on it is empty; the
  return carried in the handoff)

## 6. The spec (this pass)

- [x] 6.1 `proposal.md`: the records' queue lines verbatim; a section
  per item (tree, reading, ruling, acceptance, zone, delta); the Owner
  Requirements Table carrying the brief's five asks verbatim; What does
  NOT change (the product bytes, the mute, the judges); the deltas; the
  gates.
- [x] 6.2 `design.md` (seven sections, 272 lines); the deltas by the
  rooted assembler `~/.tmp-ci/test-mech-b10-logs/build-deltas.py`.
- [x] 6.3 THE READINGS grounded before the writing: `01-item1-tip-pins.log`
  (the three standing unit pins green on today's tip, `ok … 6.063s`),
  `02-item1-probe-cure-pole.log` (the touch lands past a cancelled
  request, PASS), `03-item1-mutant-m11c.log` (the probe reds
  deterministically under the threading; the standing pins green under
  it), `04-item1-mutant-m11c-hosted.log` (the hosted pins green under
  it, `ok … 14.084s`); the router's boot mechanics read in the
  installed vue-router 4.6.5's bytes (the shared worktree's
  `web/node_modules/.pnpm`, read-only); `51-hydration-signal.log` (the
  docs-copy lane's, the bundle grep) for the signal.
- [x] 6.4 `openspec validate fix-test-mechanics-batch-10 --strict`.
- [x] 6.5 The vocabulary gate over the change's files (`vocab: OK — 3285
  files`; 0 L-word in the change, the banned word's grep = 0); `./devtool
  typos` at the dictionary's recorded count 2 (the tree's own, none in
  the change).
- [x] 6.6 THE FIX ROUND, if round 1 asks (round 1 asked none: APPROVED-WITH-FOLDS, two comment folds by the master): the same shape as batch 9's —
  the folds folded, the deltas re-derived by the assembler
  (`--check --root` rc 0), the strict validate re-run.

## 7. The gates (the implementation pass's, each once, at the end)

- [x] 7.1 The focused cells of 1.4, 2.3; the demonstrations of 3.2 and
  4.3 (the docs gates need a docs build — the recipe's own line).
  (DONE: the logs `10-`–`15-`, `20-`–`22-`, `40-`–`45-` under
  `~/.tmp-ci/test-mech-b10-logs/impl/`; the docs build itself green on
  this tree: `30-docs-build.log` (rc 0, go-1.27 first on PATH), the
  hit-check green over it: `31-docs-hit-check-green.log` — 14 loads, 71
  buttons judged, every hit area 44 by 44, exit 0)
- [x] 7.2 `./devtool lint` once, at the end: `0 issues`, exit 0.
  (DONE: `~/.tmp-ci/test-mech-b10-logs/impl/53-lint-once.log` —
  lint-directives green over 1,317 Go files, `0 issues.`, exit 0; ONE
  lint run in all)
- [x] 7.3 `./devtool typos`: the dictionary's recorded count, exit 0.
  (DONE: `~/.tmp-ci/test-mech-b10-logs/impl/51-typos.log` — `typos: OK
  — 2 at or under the dictionary's recorded count 2` (the tree's own;
  none in the change))
- [x] 7.4 `bash scripts/check-vocabulary.sh`: `vocab: OK`.
  (DONE: `~/.tmp-ci/test-mech-b10-logs/impl/52-vocabulary.log` —
  `vocab: OK — 3291 files walked`)
- [x] 7.5 No pixel moves: `git diff --stat -- web/src` is empty, and the
  product paths (`internal/mcp/session_store.go`,
  `web/tests/journey/error-copy-by-kind.e2e.ts`) untouched — the proof
  A18's code-review-alone stands on.
  (DONE: verified at the end of the lane: the diff under `web/src`,
  `internal`, `cmd`, `docs-site/src` is empty except the change's zone
  (the two modified files + the one new test file); the whole-suite run
  once on top: `50-web-whole-suite.log` — 330 files, 5523 passed | 2
  skipped, 0 failed, rc 0)

## 8. The record

- [x] 8.1 The commit by strict pathspec, as the bot; the tip and the
  ledger line by the master.
