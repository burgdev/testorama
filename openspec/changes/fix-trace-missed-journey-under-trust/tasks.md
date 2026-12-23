# Tasks: fix-trace-missed-journey-under-trust

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants; the mechanics are yours). Work in your clone on
the lane's branch; logs under the lane's logs dir; never commit (the
master lands by pathspec); `dev lint` ONCE, at the end; never a raw `go
test`; never a full suite (the whole battery is the master's
committed-tree check and quiet-window job). The zone is ONE file,
`web/tests/journey/awesome-trace-opener.e2e.ts`, and this change's
folder: no Go file, no `web/src`, no justfile, no script. An item that
needs one of those RETURNS to the master by name (the proposal's zone).

## 1. Read before the first edit

- [x] 1.1 The proposal and the delta of this change; the landed
  change's letters, cited by name in the proposal: `storage` "A
  registered-but-absent blob is flagged, never probed for",
  `web-ui-reports` "Missing attachments follow the registry", `ingest`
  "Lone re-send of linked attachment bytes is a blob-plane noop".
  Evidence: the three letters read in the root specs; the change read
  whole before the first edit.
- [x] 1.2 The code by symbol (read, never edit): `blobstore.Reader.Get`
  and its `flag`; `reports.Synthesizer.SnapshotFor`, `Build` and
  `AttachmentLive`; `reports.store.results` and `attStamp`;
  `reports.AttachmentsFor` (the listing's `url`); the server's
  `handleResultAttachments`, `serveAttachment`, `serveAttachmentRow`,
  `serveAttachmentMissing`, `serveSynthesized` (the finished run's
  `max-age=300`); `ops.RunGC`, `sweepBlobs`, `verifyBlobs`;
  `ops.Registry.RunOnce` (the `skipped` outcome); `commands.full.jobRunExec`
  (the CLI's stdout JSON and its environment).
  Evidence: read; probed live once by hand on the lane's world (the CLI
  door with the recipe's three variables alone: `probe/gc-hand-probe.*`,
  outcome ok, blobs_missing_flagged 1; the lone re-send on the finished
  run: `probe/lone-resend.json`, trace.zip noop).
- [x] 1.3 The whole journey file: its header (the `journey-trace#2`
  fixture note, the mutants list), `resultAttachments`, `storedBlobPaths`,
  `ensureTraceFixture`, `ensureMissedTraceFixture`, the cell
  `trace-blocked-notice-missed`, `noticeWorld` (a second context's
  shape) and the helpers the notice legs use.
  Evidence: the file read whole (1467 lines at the tip).

## 2. The world from this tree (the clone's own; never the shared worktree's)

- [x] 2.1 Build the web by the recipe's own steps WITHOUT the install
  (the symlinked `web/node_modules` law: `scripts/gen-web-buildinfo.sh`,
  `pnpm run build`, `scripts/gen-embed.sh`; the lane-worker skill's
  list), under the compile slot; then `just _journey-serve` with the
  clone's own `JOURNEY_PORT` (check the port is free first: `ss -tlnp`);
  the recipe builds `.journey/testorama` from this tree, starts it with
  its pid in `.journey/serve.pid`, and seeds. Log the recipe's "server
  ready" line with the port. The binary is the sweep cell's CLI too.
  Evidence: `gates/01-web-build-by-hand.log` (the recipe's steps without
  the install, under the compile slot; 220 files embedded),
  `gates/02-devtool-build.log` (`./devtool build` green),
  `gates/03-journey-serve.fresh.log` (server ready on port 8961), and
  the final round's `gates/08-journey-serve.fresh.log`.
- [x] 2.2 Record the world's facts for the handoff: the port, the pid,
  the log (`.journey/serve.log`), whether `.journey/` was fresh or kept.
  A kept world exercises the repair leg (3.2) on the first run.
  Evidence: `gates/03b-world-facts.txt`, `gates/08b-world-facts-fresh.txt`,
  `gates/31b-world-facts-final.txt` (the port, the pid, the cwd, the exe,
  the binary's sha256, fresh or kept; the first world fresh, re-made fresh
  for the final run 1 after the mutants).

## 3. The fixture's staging (the delta's precondition scenario)

- [x] 3.1 `resultAttachments` reads `hash` and `url` from the listing
  beside `name` and `missed` (the API's `AttachmentInfo`), and its
  comment states the landed law: the flag is the ledger's, read at the
  snapshot's build, never a probe's. The hash comes from the API (a
  public door), never from a remembered file or the make's response
  alone: on a kept world the make does not run.
  Evidence: `ListedAttachment` and the re-cut `resultAttachments`; the
  listing's url asserted equal to the mount's data/attachments door in
  both cells (`29-final-green-run1-fresh.log`).
- [x] 3.2 Rework `ensureMissedTraceFixture` into the staging the delta
  states, one helper both cells call (its name is yours): make the
  fixture once by ref (as today: the run, ONE failed result with the
  trace-typed zip of `MISSED_TRACE_ZIP`, the explicit finish; every
  file `stored`); then reach THE STAGED STATE "the blob's file absent
  from the store, the ledger's row unflagged" through the public doors,
  each step READ BACK:
  - if the API lists the attachment missed (a kept world: an earlier
    run's read or sweep flagged the row), REPAIR: re-send the
    attachment alone to the fixture's run (`POST .../results`, the
    multipart with the `trace` part alone, the same bytes), assert the
    response lists `trace.zip: noop`, then assert the store holds the
    file again (`storedBlobPaths(hash)` has one path) AND the API
    lists the attachment not missed;
  - if the store holds the file, PRUNE: move it away under
    `.journey/moved-blobs/` (as today; the rename replaces an earlier
    copy), then assert the store holds none;
  - assert the API STILL lists the attachment not missed (the lazy
    truth: the ledger's row is unflagged).
  Every assertion message names `MISSED_REF` and the state it reads.
  The helper returns the run id; the cell reads the hash and the URL
  from the listing.
  Evidence: `pruneTraceBlob`, `missedTrace`, `readStagedState` and
  `stageRemovedTraceFixture` (the helper's name). On a FRESH world the
  prune runs right after the finish and BEFORE the listing's first read
  (the make's response names the hash for that prune; the listing is the
  authority and must agree): the snapshot is built and memoized at its
  first read, so a prune after that build would hide an eager probe from
  phase (a) (the handoff's decision 1). Logs: `21-green-run1-fresh.log`
  (made, pruned), `22-green-run2-kept.log` (repaired, pruned, both
  cells).
- [x] 3.3 (done after 4.5, so no intermediate tree's header names a leg
  its cell lacks yet) Rewrite the header's `journey-trace#2` entry to the landed
  law (the state is an object removed behind the ledger's back; the
  lazy truth; the read's flag; the repair by the lone re-send on a kept
  world), and the mutants list: M12b's leg now follows the read's flag;
  add the file's new mutants (MJ1, MJ2, MG1 to MG5 of the proposal's
  table, each by its pin).
  Evidence: the header's `journey-trace#2` entry, M12b's leg and the new
  mutants block (written after the cells).

## 4. The re-cut cell `trace-blocked-notice-missed` (the delta's first scenario)

- [x] 4.1 The title: "a trace attachment whose blob was removed behind
  the ledger (listed present until the first read flags it) reaches the
  notice with its no-download copy: ..." (the standing tail kept). The
  doc comment states the three phases and the law they pin (the delta's
  letter, the landed change named, and the code that holds the truth
  cited by symbol, never by line: `blobstore.Reader`'s not-found flag,
  `reports.store.attStamp`'s flagged set, `ops.verifyBlobs`).
  Evidence: the title and the doc comment as written.
- [x] 4.2 The witness and the counter as today; the staging (3.2); then
  (a) THE LAZY TRUTH: assert `storedBlobPaths(hash)` is empty and the
  listing's `missed` is false.
  Evidence: `readStagedState` asserted `{ stored: [], missed: false }`
  (`29-final-green-run1-fresh.log`); red under MG5 on a fresh world
  (`25-mutant-MG5-fresh-world.log`: the API lists it missed at once).
- [x] 4.3 (b) THE FIRST LAWFUL FLAG: ONE `page.request.get(url)` on the
  listing's `url`; assert the status is 404 and the body's `error` is
  `report-attachment-unavailable`. Never through the page (the fetch
  guard counts the designed 404; the vendored download would save the
  body as a file: the queued item Q1). A comment says why.
  Evidence: `29-final-green-run1-fresh.log` (404,
  report-attachment-unavailable); under MG1 the read still answers 404
  and (c) reds (`25-mutant-MG1.log`).
- [x] 4.4 (c) The listing's `missed` is true (the memo's stamp moved);
  then the mount walk and EVERY notice assertion of the standing cell,
  unchanged in their order and wording (the vendored row's missed marker
  and disabled download, the notice's missed title, text, hidden command
  and primary, Close alone focused, the description, the CDP read,
  Escape and Close returning the focus, no download, `clean`).
  Evidence: every standing assertion kept in its order and wording (the
  diff adds the clips alone after the mount walk);
  `29-final-green-run1-fresh.log`, `29-final-green-run2-kept.log`.
- [x] 4.5 Phase (b)'s read leaves no trace in the guard: the cell's
  `clean` stays at the end (the request context is outside the page).
  Evidence: `clean` green at the end of both final runs.

## 5. The second cell `trace-blocked-notice-sweep` (the delta's second scenario)

- [x] 5.1 The witness and the counter as today; the same staging (3.2):
  the cell runs alone, on a fresh and on a kept world.
  Evidence: `21-green-run1-fresh.log`, `22-green-run2-kept.log`.
- [x] 5.2 The sweep through the job's own door: run
  `<ROOT>/.journey/testorama admin job run gc` with the journey
  recipe's three variables (`TESTORAMA_DB=sqlite://.journey/testorama.db`,
  `TESTORAMA_STORAGE=fs://.journey/data`,
  `TESTORAMA_CONFIG_DIR=<ROOT>/.journey/conf`), `ROOT` the repository
  root as the working directory; wait on the process's EXIT (a
  synchronous or awaited child; never a fixed sleep); parse stdout as
  JSON (stderr carries the job's log lines). Give the cell the sweep's
  duration (`test.slow()` or a wider timeout; the battery's default is
  30 s and the sweep lists the world's blobs).
  Evidence: `runGcThroughItsOwnDoor` (an awaited `execFile`, the three
  variables alone as the child's environment, the repository root its
  cwd); `test.setTimeout(120_000)` and the child's own 60 s bound.
- [x] 5.3 Assert `outcome` is `ok` (a `skipped` claim, an `error` or a
  `busy` is a red: the message quotes the summary and names the
  remedy, `just journey-clean` for a kept world the guard or the
  ladder refused), and `blobs_missing_flagged` is at least one.
  Evidence: outcome ok, the count 1 (`29-final-green-run1-fresh.log`);
  under MG2 the count is 0 with outcome ok (`25-mutant-MG2.log`) and
  the API still lists the attachment present
  (`mutants/MG2-api-present-leg.txt`).
- [x] 5.4 Assert the API lists the fixture's attachment `missed: true`,
  then open the mount (as today) and assert the vendored row's missed
  marker is visible and its download is disabled. The notice's copy is
  not re-walked (one behaviour, one pin). `clean` at the end.
  Evidence: the vendored row missed and disabled in both final runs;
  its clips byte-identical to the first cell's after-flag clips.

## 6. The gates (the lane's; logs under the lane's logs dir)

- [x] 6.1 The focused journey run: the file alone, through the
  config the recipe owns (`TOR_JOURNEY_BASE=http://127.0.0.1:<port>
  pnpm exec playwright test -c tests/journey/playwright.config.ts
  tests/journey/awesome-trace-opener.e2e.ts` from `web/`; the config
  keeps one worker), TWICE on ONE world: the first run makes the
  fixture; the second finds the row flagged (the first run's read and
  sweep) and walks the repair (3.2) and both flags again. Log both.
  Evidence: `21-green-run1-fresh.log` (7 passed; the first cell made and
  pruned, the second repaired), `22-green-run2-kept.log` (7 passed; both
  cells repaired, pruned and flagged again). The standing red at the tip
  before any edit: `attempt1/10-red-at-tip-standing-cell.log` (1 failed:
  the CI's own assertion). The final runs on the clean binary LAST:
  `29-final-green-run1-fresh.log`, `29-final-green-run2-kept.log`.
- [x] 6.2 The TS mutants, each a byte-recorded edit, run, logged red,
  restored byte for byte: MJ1 (the move not executed: phase (a)'s store
  read reds), MJ2 (the re-send not sent on a flagged world: the
  staging's read-back reds; needs the twice-run world). Re-run the
  file green after the restores.
  Evidence: `mutate.py` (each edit once, its diff, the three sha256s in
  `mutants/SUMMARY.txt`); `25-mutant-MJ1.log` (the store read reds, the
  file still there; the phase (b) leg by hand: 200, the bytes,
  `mutants/MJ1-phase-b-200-leg.txt`), `25-mutant-MJ2.log` (the API still
  lists the attachment missed); green after each restore:
  `26-green-after-MJ1.log`, `27-green-after-MJ2.log`.
- [x] 6.3 The Go mutants MG1 and MG2 against the journey, each a
  byte-recorded scratch edit in the clone: MG1 (`blobstore.Reader`: the
  `ErrNotFound` flag leg dropped: phase (c) reds, the API still lists
  the attachment present), MG2 (`ops.verifyBlobs`: the `FlagMissing`
  call dropped: the sweep cell reds, the count none and the API
  present). Per mutant: the scratch edit, then `just _journey-stop`
  and `just _journey-serve` on the same `JOURNEY_PORT` (the recipe
  rebuilds `.journey/testorama` from the tree it finds and re-seeds
  idempotently; the kept `.journey/` stays; the recipe takes NO compile
  slot and is never wrapped in one: its backgrounded server would
  inherit the slot for its life. Export `GOFLAGS=-p=4 GOMAXPROCS=4`
  first, the skill's rule for what the devtool does not wrap),
  run the file, log the red, restore the source byte for byte. THEN
  `just _journey-stop` and `just _journey-serve` once more for the
  clean binary, restart the world, and run the final green LAST. MG3 to MG5 are the reviewers'
  (A9) and their unit pins are green on the landed tree.
  Evidence: `go-mutant-turn.sh` (the recipe's own stop and serve, no
  compile slot); `25-mutant-MG1.log` (phase (b) still 404, phase (c)
  reds), `25-mutant-MG2.log` (the count 0, the API present), and the
  master's Q2: `25-mutant-MG5-fresh-world.log` (phase (a) reds under the
  eager probe on a fresh world: the pre-landing red literally) and
  `25-mutant-MG5-kept-world.log`; the clean binary rebuilt with the same
  sha256 as before the mutants (`gates/31b-world-facts-final.txt`); the
  final green LAST (`29-final-green-*.log`).
- [x] 6.4 `bash scripts/token-lint.sh` (the change touches `web/`; the
  master's landing check runs it too) and the LAW specs by file are
  the master's; `dev lint` ONCE at the end; `openspec validate
  fix-trace-missed-journey-under-trust --strict` if a record line
  moved; `./devtool typos` if a word was added to the record.
  Evidence: `gates/60-token-lint.log` (OK), `gates/70-dev-lint.log`
  (`dev lint` once, at the end; the TypeScript read by
  `gates/75-web-lint.log` and `gates/05-vue-tsc-b.log`),
  `gates/71-openspec-validate.log`,
  `gates/72-assembler-check.log`, `gates/74-typos.log`; the LAW specs by
  file are the master's (they read no journey file).
- [x] 6.5 Stop the world you started: `just _journey-stop` (its pid,
  cwd and exe checked by the recipe's own script); confirm no process
  of yours remains under the clone (the exe-checked stop covers the
  server; the CLI children exit on their own).
  Evidence: `gates/50-journey-stop.log` (the recipe's own exe-checked
  stop; port 8961 free; no process of the lane under the clone).

## 7. The handoff (the lane-worker skill's report)

- [x] 7.1 The files touched, COMPLETE (the one journey file and the
  change's folder; nothing else), with the gates' logs: the two
  focused runs (the fresh and the kept world's), the mutants' red runs
  (MJ1, MJ2, MG1, MG2) and the final green, `dev lint`'s line.
  Evidence: `70-handoff.md`.
- [x] 7.2 What the spec was silent on and your decision (the helper's
  name, the JSON parse's shape, the time allowance), recorded for the
  review; any pre-existing failing attributed with proof (an A/B at
  HEAD, never vibes).
  Evidence: the handoff's section 8.
- [x] 7.3 The web surfaces named for the master's landing check: the
  journey battery (the file's two cells; the committed-tree check runs
  the battery in the quiet window), `bash scripts/token-lint.sh` and
  the LAW specs by file (`web/tests/designSystemLaw.spec.ts`,
  `glyphLaw.spec.ts`, `reportTypeFloor.spec.ts`); the UI review is the
  code review alone (no `web/src` diff: A18).
  Evidence: the handoff's section 7; the evidence clips under
  `_work/shots/fix-trace-missed-journey-under-trust/` (untracked).
