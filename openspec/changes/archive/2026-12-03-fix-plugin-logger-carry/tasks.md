# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed
(opus) BEFORE implementation; a fresh-context code review (sonnet,
`review-medium`: two one-line constructor edits and one four-cell pin;
product code, the ruling of 2026-12-03 item 1) follows the
implementation task; fix-first verdicts get a fix round. Implementers
never commit; the master lands by strict pathspec and re-checks the
committed tree. Commands go through `just` (`just testf <Focus> <pkg>`
for a focused run, `just check` for the lane gate); raw `go test` is
forbidden in a lane. Every task names its ZONE (design section 3) and
its ORACLE (design section 2, R-L3). THE OWNER'S WORDS ARE THE WHY,
carried verbatim in `proposal.md` (ruling 3 of 2026-12-03: "Yes" to
(a), the dispatchers carry the given logger): no further ruling is
needed, and a deferred item comes back BLOCKED with its wording. THE
ORDER: the pin first, RED on today's tree (task 1), then the two
constructors, then the pin green under them and red under the named
mutants. SECURITY-CRITICAL SURFACES: none; the change touches two
constructor lines and adds one test file. The one invariant to keep:
the GIVEN logger wins, the host's is the fallback, the field is never
nil (R-L1). Vocabulary law: `testrun`/`testcase` (the gate's grep stays
0); the word that means "to start" spelled l-a-u-n-c-h exists nowhere
in this change's text or code.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD. The review rules on design
      section 2 (R-L1: the fallback's order, given then host then the
      process default, the field never nil; R-L2: no caller edit,
      `routes_notify.go:196` keeps `nil` and rides the host fallback,
      or the reviewer rules `s.log` there for symmetry; R-L3: the pin's
      shape, three recorders over two hosts, the four cells, the
      in-flight fill as the deterministic dead letter, and its four
      mutants; R-L4: what the production binary sees, the same handler
      by coincidence before and by construction after) and section 5,
      and on the MODIFIED requirement of the `plugins` delta ("Bounded
      transform dispatch (per-plugin backpressure)": the canonical text
      of `openspec/specs/plugins/spec.md:33` to `:56` carried
      byte-identical, the new scenario naming both dispatchers and the
      three buffers' law). It re-reads the cited lines against the tree
      at `4278e2c7` and the lint wave's BLOCKED note (fix-lint-
      mechanical, wave 4, Q-M2). ZONE: none, a reading.
      ORACLE: the review record (`_work/briefs/spec-review-plugin-logger-carry.round1.md`);
      `npx --no-install openspec validate fix-plugin-logger-carry
      --strict` ends `Change 'fix-plugin-logger-carry' is valid`.
- [x] 1. THE CODE (design 3's precondition MET: zone C opened after
      `fix-lint-resources` landed at `5fbabdcc`; zone C, the
      constructors: `internal/plugin/dispatch.go` and
      `internal/plugin/events.go`, the `log:` field and the final
      fallback of each constructor, nothing else; zone P, the pin:
      `internal/plugin/dispatch_logger_test.go`, new; the callers are
      READ, never edited: `routes_plugin.go:410`, `routes_notify.go:196`
      and the fourteen `nil` sites of design 1.2). THE RE-READ first:
      every line of design 1 against the tree at the lane's head; a
      drift is recorded in the DONE note with the new line, a drift
      that changes a RULING comes back as a question, never an edit of
      the spec. THE PIN, RED FIRST (R-L3):
      `TestDispatchersCarryTheGivenLogger`, SERIAL, swaps the process
      default for the `dflt` recorder and restores it in `t.Cleanup`
      (registered first, so it runs last; each dispatcher's `Stop`
      registered after its host's); the three recorders are
      `*syncBuffer` (`host_test.go:726`);
      two healthy started hosts over the `host` recorder (a transform
      plugin, an events plugin); the table {transform, event} x {given,
      none given}, one dispatcher per cell built with `EnqueueTimeout`
      20 ms, `d.inflight` filled to capacity, one submission per cell
      (`hooks[0].Apply` / `Deliver`) dead-lettered at the global budget;
      per cell, over the suffix each recorder gained during the
      submission (lengths taken before it, design R-L3): `ErrDropped`,
      the warning with `plugin=<id>` and
      `reason="global in-flight budget (` in the `want` suffix alone, the
      other two suffixes free of "dead-lettered"; and `dflt` holding no
      "dead-lettered" at the end.
      RED on today's tree: every cell's `want` empty, the
      four warnings in `dflt`, the failure lines naming the cell and
      the buffer the warning reached; the log kept. THEN THE CARRY
      (R-L1): `log: log` in both literals, `if log == nil { log =
      slog.Default() }` after the host fallback; the doc sentences stay
      ("log may be nil (host logger)" is now true); the two SA4006
      stores become reads. GREEN: the pin at `-count=3`; the two files'
      suites and the host suite (`just testf '^Test(Dispatch|PluginEvent)'
      ./internal/plugin`, `just testf '^TestPlugin' ./internal/ingest`
      for the three `nil` sites); THE NAMED MUTANTS, each red where
      R-L3 says and restored byte-identical after (the file's sha256 in
      the note): M1 today's tree (all four cells red), M2 the precedence
      inverted (the given cells red), M3 the host fallback dropped (the
      none-given cells red), M4 the event constructor
      (`NewEventDispatcher`) left as it stands (the event cells red).
      The docs re-read: `grep -rl
      'dead-letter\|dispatcher' docs-site/docs/` finds no page (design
      4) or names it. ORACLE: `just testf
      '^TestDispatchersCarryTheGivenLogger' ./internal/plugin` red with
      the four readings in the log (`$HOME/.tmp-ci/plc-logs/red.log`),
      then green (`green.log`, `green-count3.log`); the mutant logs
      `M1.log` to `M4.log`; gofmt and `go vet` clean on the three files;
      the constructors' diff is the two edits and nothing else.

      (THE TASK 1 DONE NOTE, 2026-12-03, on the clone `plc-clone` over
      `5afe0bc5`, the worktree untouched, one commit as the bot.
      THE RE-READ: every cited line of design 1 at `5afe0bc5`. TRUE and
      unmoved: `dispatch.go` `:107`, `:108`, `:121` to `:123`, `:122`,
      `:125`, `:128`, `:207` to `:215`, `:211`, `:212`, `:232` to
      `:236`, `:326` to `:329`, `:328`; `events.go` `:79`, `:80`, `:93`
      to `:95`, `:94`, `:97`, `:100`, `:147` to `:150`, `:148`, `:149`,
      `:179` to `:183`, `:260` to `:263`, `:262`; `host.go:172` to
      `:175`; `host_test.go:726` to `:741`; `heartbeat_test.go:134`;
      `events_test.go` `:21`, `:38`, `:53` to `:66`, `:154`, `:186`,
      `:207`, `:255` to `:296`, `:270`, `:303`; `newHungDispatcher`
      `:20` to `:46` (as drafted at both trees; the comment's first
      line is `:19` at both); `plugin_activation_test.go` `:130`,
      `:207`, `:287`; `routes_plugin.go` `:394`, `:410`, `:412`;
      `routes_notify.go` `:123`, `:196`; `routes_schedules.go:129`;
      `server.go:259`; `logging.go:65`; `main.go` `:39`, `:74`, `:265`;
      `server_close_internal_test.go:92`; `routes_plugin_gen_test.go:129`;
      the fix-lint-resources design `:453`; the delta `:5` to `:28`
      byte-identical to `openspec/specs/plugins/spec.md:33` to `:56`.
      DRIFTED, four, corrected in place in this directory (none moves a
      ruling): `host.go` `dispatchDropped` `:1477` to `:1483` is `:1483`
      to `:1489` (the `5fbabdcc` hunk at `:670` added six lines);
      `dispatch_test.go`'s nil sites `:180`, `:262`, `:354`, `:436` are
      `:186`, `:268`, `:360`, `:442` (`:38` unmoved; the same landing's
      hunk at `:160`); `TestDispatchHealthyRoundTrip` `:170` to `:197`
      is `:176` to `:203` (the same hunk; round 2 had not named it);
      `scripts/lint-baseline.txt:83` is `:52` (regenerated at
      `217b8f28`, the file 78 lines). `design.md` `:7` to `:9` now pins
      the lane's head. THE PIN (`internal/plugin/dispatch_logger_test.go`,
      new, 202 lines): RED on today's tree, `red.log` and `M1.log`, the
      four cells at `dispatch_logger_test.go:151`, `transform/given: the
      warning reached the default logger, want the given one` and the
      none-given, event/given, event/none given lines in the same words,
      `:157` the default recorder flagged in each cell, `:164` the
      default holding the four warnings at the end; GREEN after the
      carry (`green.log`; `-count=3` `green-count3.log`). THE CARRY:
      `dispatch.go:124` to `:126` the final fallback and `:128`
      `log: log`; `events.go:96` to `:98` and `:100`; the diff is those
      two hunks and nothing else. THE MUTANTS, each red where R-L3
      says (`M1-M4.diff`, `M2.diff`, `M3.diff` the plantings; `M1.log`
      to `M4.log` the runs): M1 all four cells red, the default; M2
      (`if h != nil { log = h.log }`, both constructors) the given
      cells red (`the warning reached the host logger, want the given
      one`), the none-given cells green; M3 (the host fallback dropped,
      both) the none-given cells red (the default), the given green;
      M4 (`events.go` at `5afe0bc5`) the event cells red (the default),
      the transform green; each restored byte-identical to the fixed
      files, sha256 `dispatch.go` `c951182143879e34`, `events.go`
      `7b92de2160d1c07a` (`fixed.sha256`). THE SUITES: `just testf
      '^Test(Dispatch|PluginEvent)' ./internal/plugin` ok 11.4 s
      (`suite-plugin.log`); `just testf '^TestPlugin' ./internal/ingest`
      ok 115.2 s (`suite-ingest.log`); the whole package `just testf
      '.' ./internal/plugin 20m` ok 442.7 s under `-race` with the
      other lanes on the machine (`testf-plugin.log`). THE GATES:
      `just build` exit 0 (`build.log`); `just vet` exit 0 (`vet.log`);
      `gofmt -l` on the three files 0 names (`gofmt.log`); `just lint`
      on the COMMITTED baseline RED on one key alone, `internal/plugin
      staticcheck: counted 0, recorded 2 (fell without the file being
      lowered)`, 599 issues (601 less the two SA4006), no finding in
      the three files (`lint-committed-baseline.log`): the two findings
      are gone and nothing else moved; the lane's scratch route
      (`LINT_BASELINE=$HOME/.tmp-ci/plc-baseline.txt`, a copy of the
      committed file): `scripts/lint-baseline.sh write` lowered it
      from 601 in 69 keys to 599 in 68 (`lint-scratch-write.log`;
      `lint-scratch-baseline.diff` is the one line `internal/plugin
      staticcheck 2` dropped and the header), `just lint` against it
      GREEN, 599 findings in 68 keys, none above the baseline
      (`lint.log`); the committed `scripts/lint-baseline.txt` untouched,
      the master's at the landing (task 3). The vocabulary gate OK
      (`vocab.log`); `npx --no-install openspec validate
      fix-plugin-logger-carry --strict` valid (`openspec.log`). The
      docs re-read: `grep -rl 'dead-letter\|dispatcher' docs-site/docs/`
      finds no page (`docs-reread.log`). The logs under
      `$HOME/.tmp-ci/plc-logs/`. THE CALLERS: none edited; `git diff
      --cached -- internal/server/` empty before the commit. STOPPED
      BEFORE TASK 2 (the sonnet review is the master's).
- [x] 2. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
      against the diff of task 1 and this spec; product code, the
      ruling of 2026-12-03 item 1). It reads: the fallback's order in
      both constructors and that the field is never nil; that the two
      warnings' message and attributes did not move; that no caller
      changed (`routes_plugin.go:410` passes `s.log`, `routes_notify.go:196`
      passes `nil`, the thirteen test sites `nil`) and that the
      production event seam reaches `s.log` through the host built at
      `routes_plugin.go:394`; the pin's three recorders and the
      `SetDefault` swap restored under `t.Cleanup`, its SERIAL claim
      against the package (no `t.Parallel()`), the in-flight fill's
      determinism (nothing drains the channel while no job is admitted,
      the worker blocks on an empty lane), the per-cell reading (the
      `want` buffer alone, `dflt` empty at the end), the four mutants'
      reds with their logs, the red on today's tree, and the zones (no
      file outside C and P). Fix-first verdicts get a fix round, then a

      DONE (2026-12-03; the record
      `_work/briefs/code-review-plugin-logger-carry.round1.md`): APPROVED;
      the pin green three times under race, RED on the pre-fix tree, the
      four mutants each red on its own cells and restored by sha256; the
      citation drift at HEAD true (`lint-baseline.txt:51`, not `:52`).
      short re-read. ORACLE: the review record
      (`_work/briefs/code-review-plugin-logger-carry.round1.md`) and,
      if fixes, the re-read's note.
- [x] 3. THE LANDING (zone: strict pathspec, the three files of task 1
      and this change's directory, nothing else; the master's). The
      staged-diff check before the commit stays as the guard (design 3's
      precondition): `git diff --cached -- internal/plugin/dispatch.go
      internal/plugin/events.go` shows this change's two hunks alone.
      `just check` on the working tree; commit; the committed tree
      re-checked (the pipeline's check, commit, review, check, commit);
      the change archived, its MODIFIED requirement folded into
      `plugins`; THE LINT LEDGER: the two SA4006 findings
      (`dispatch.go:122`, `events.go:94`) are gone, the key
      `internal/plugin staticcheck` reads 0 and `scripts/lint-baseline.txt:52`
      is lowered with this landing (the fix-lint-mechanical lane's
      task 5 law: the master lowers the committed file at each
      landing), the fresh-cache lint's set difference against the base
      empty but for that key; THE LEDGER (`openspec/FOLLOWUPS.md`): the
      lint wave's Q-M2 BLOCKED note closes with this commit (the
      owner's "Yes" and the landing's hash beside it). The DONE note
      carries: the pin's red on today's tree and green after, the four

      DONE (2026-12-03, the master: landed by strict pathspec at 14f3016c
      (6 files, +297/-11; build, vet and the dispatcher families green on
      the working tree); the baseline lowered in the consecutive commit;
      archived after).
      mutants' reds, the baseline's lowered key. ORACLE: the committed
      tree green, the DONE note, `npx --no-install openspec validate
      fix-plugin-logger-carry --strict` valid until the archive,
      `openspec archive` clean.
