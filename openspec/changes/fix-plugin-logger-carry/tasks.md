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
- [ ] 1. THE CODE (design 3's precondition MET: zone C opened after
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
- [ ] 2. THE CODE REVIEW (sonnet, `review-medium`, fresh context,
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
      short re-read. ORACLE: the review record
      (`_work/briefs/code-review-plugin-logger-carry.round1.md`) and,
      if fixes, the re-read's note.
- [ ] 3. THE LANDING (zone: strict pathspec, the three files of task 1
      and this change's directory, nothing else; the master's). The
      staged-diff check before the commit stays as the guard (design 3's
      precondition): `git diff --cached -- internal/plugin/dispatch.go
      internal/plugin/events.go` shows this change's two hunks alone.
      `just check` on the working tree; commit; the committed tree
      re-checked (the pipeline's check, commit, review, check, commit);
      the change archived, its MODIFIED requirement folded into
      `plugins`; THE LINT LEDGER: the two SA4006 findings
      (`dispatch.go:122`, `events.go:94`) are gone, the key
      `internal/plugin staticcheck` reads 0 and `scripts/lint-baseline.txt:83`
      is lowered with this landing (the fix-lint-mechanical lane's
      task 5 law: the master lowers the committed file at each
      landing), the fresh-cache lint's set difference against the base
      empty but for that key; THE LEDGER (`openspec/FOLLOWUPS.md`): the
      lint wave's Q-M2 BLOCKED note closes with this commit (the
      owner's "Yes" and the landing's hash beside it). The DONE note
      carries: the pin's red on today's tree and green after, the four
      mutants' reds, the baseline's lowered key. ORACLE: the committed
      tree green, the DONE note, `npx --no-install openspec validate
      fix-plugin-logger-carry --strict` valid until the archive,
      `openspec archive` clean.
