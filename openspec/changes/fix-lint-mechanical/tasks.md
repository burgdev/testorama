# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): the spec exists and is reviewed
BEFORE implementation; a fresh-context code review follows each wave's
implementation (sonnet: the advice's tier for L2, because the class
alters no behaviour by construction and each fix carries its own
oracle); fix-first verdicts get a fix round; UX work gets no UI review
here (no UI file is touched). Implementers never commit; the master
lands by strict pathspec and re-checks the committed tree. Commands go
through `just`. Every task names its ZONE (design 4) and its ORACLE
(design 7). A BEFORE red is recorded, never asserted: its log lands
under `$TMPDIR` with this change's prefix (`flm-`), never a bare `/tmp`
name. THE LANE'S ROUTE (design 6): the committed
`scripts/lint-baseline.txt` is copied to
`$TMPDIR/fix-lint-mechanical-baseline.txt` at the lane's start, the copy
is lowered with `LINT_BASELINE=$TMPDIR/fix-lint-mechanical-baseline.txt
bash scripts/lint-baseline.sh write` on the lane's tree, the lane's lint
leg is read with the same `LINT_BASELINE`, and the copy's diff against
the committed file is the task note's evidence; the lane never edits the
committed file. THE ORDER (design 5): wave 1 Z1 with Z2, wave 2 Z3 with
Z4, wave 3 Z5 with Z6, wave 4 Z7 alone; two lanes at a time in
different zones, each in its own worktree; the classes visit a zone in
the order L2, L3, L4, L5, so each of this change's lanes is the first in
its zone. THE START AGAINST THE WORK IN FLIGHT: the product-file findings
may start once task 0 is approved (no open lane holds a Go product
file); a test file `add-db-template-fixture` holds is never touched
while its lane is open (`internal/query/querycount_test.go`,
`internal/db/orgs_stamp_test.go`, `internal/ops/jobs_test.go`: 12
findings of this class, task 6); the
web changes hold web spec files, not Go files; `fix-load-class-reds`
`fix-race-battery-shape` (landed) and the anatomy hold files with no
finding of this class, EXCEPT `internal/triage/defects.go` (Z5, one
QF1001 at `:540`), which the anatomy's task 2.B holds (the Go
sub-zone, a lane of wave 2): the file waits for that task to land and
is wave 3's residue, named in task 3.
THE BOX (design 5): no lane starts, not even an inner loop, while a
reading of `add-db-template-fixture` (designs 8 and 10) or any
measurement holds the box (the race battery's `RACE_P` measurement
landed on 2026-11-30 at 5, its rule in the justfile, and holds the box
no longer); the master names the moment wave 1 starts in task 1's note; a lane's `just testf` and its linter run
are load without a slot and wait with its gate. Within a zone that
holds both (Z3 to Z7) the product files are fixed before the test files.
A finding a lane reads as a product fault is BLOCKED with the finding in
its task note and routed (the proposal's Open questions); no lane rules
it alone. THE LINT FORM WITH A DASH may be quoted only inside backticks,
and is better described.

- [x] 0. THE SPEC REVIEW (sonnet, the class's tier of record; the
      fallback reviewer took the brief while the Claude quota was out,
      the pipeline law's opus confirmation owed on the record once it
      returns, 23:00 Europe/Zurich; design 8 names the same tier). The
      review rules on design 3 (R-LM-1 to R-LM-5:
      the `unused` classification and the `plainBackend` family's move
      into `styled_none.go`, the class as the linter,
      the dead store and the restored assertion, the directives), design
      4 (the zone rulings, R-LM-6), design 5 and 6 (the order, the
      route), the delta's sentence in `ci-release` ("The lint gate is
      honest": the lint runs under the default build tags; a finding
      false under a built flavor is suppressed inline, proven by that
      flavor's build) and the owner's delegation carried verbatim in the
      proposal; its verdict is folded into design.md. Review tier of the
      code review: sonnet, per wave. ORACLE: the review record;
      `npx --no-install openspec validate fix-lint-mechanical --strict`
      ends `Change 'fix-lint-mechanical' is valid`.

      (DONE 2026-11-29, on the FALLBACK: the Claude weekly quota being out,
      a GLM reviewer took the brief and recomputed every count from the
      born JSON; FIX-FIRST, seven items, folded in one round: the box's
      two measurements named as the start condition; THE MASTER RULED
      THE MOVE for the plainBackend family (into styled_none.go, the file
      behind the tag that constructs it; no directive), the dead
      security helper sameOrigin named for deletion with its comment and
      never a restored call; four counts corrected; opus the owed
      confirmation with sonnet the tier of record; product before tests
      within a zone; task 7's archive order and zone. A fresh re-review
      approved six and left two: the delta's letter still said
      "suppressed inline" where the ruling was the move, and one more
      false comment outside the move's range (ui.go:41 to :44); both
      folded by the master as that re-review wrote them. THE OPUS
      REVIEW IS OWED on the record against _work/briefs/spec-review-lint-debt.md.)

      (THE SONNET REVIEW OF RECORD, 2026-11-30 09:00 (sonnet tier, after
      the quota): every count matched the JSON (the 319 class total, the
      per-zone totals and files, the 53 keys); the plainBackend move right
      with a scratch deletion failing just build thin as its proof; all of
      staticcheck in scope; the baseline route sound; the delta the main
      block plus one sentence and scenario. FIX-FIRST on three items,
      folded by the master at ced925e1: the SA9009 line at
      internal/plugin/protocol.go:29 REWORDED, never closed (closing the
      space would add a second go:generate directive running a command
      named renders); internal/triage/defects.go:540 named as the
      anatomy's task 2.B's, wave 3's residue; THE BOX restated, the race
      battery's measurement landed at RACE_P 5. A fresh sonnet re-review
      of the fold was taken (2026-11-30: both folds faithful, six small
      leftovers folded at this commit); the spec debt of this change is
      CLOSED on the sonnet tier.)
- [ ] 1. WAVE 1, Z1 WITH Z2 (`internal/server`: Z1 the product files,
      Z2 the test files; design 4.1 and 4.2; two lanes, file-disjoint,
      each in its own worktree). THE START (design 5, THE BOX): this
      wave starts when the master's note on this task names the moment
      it starts, no reading of the fixture and no measurement holding the
      box; until then no lane starts, not even an inner loop. (THE MASTER'S
      NOTE, 2026-12-01 17:30: WAVE 1's Z2 STARTS NOW, Z1 WAITS: the
      context class's wave 1 (L4) ran first on Z1 out of the classes'
      order, the lane gate's red key being its own (its preamble's note
      and FOLLOWUPS 2026-12-01), and mechanical's Z1 lane starts when
      that wave has LANDED, rebased on it (the four routes files and
      tus.go shared); Z2's test files share no file with it or with any
      open lane. THE BOX IS FREE: the race battery's measurement landed
      2026-11-30, the template fixture's readings have not begun, no
      lane holds a slot. ONE FACT FOR THE READING: the born JSON
      (`flg-R4.json`, 2026-11-29) predates the env planes' landing
      (`5139e546`, 2026-12-01), which adopted 33 server constructions
      across 24 test files of this package; the lane reads the born
      JSON, then its OWN JSON on the current tree, and reconciles the
      two by file and line in its record; `just lint` at HEAD names one
      key above the baseline only, `internal/server contextcheck`, the
      context class's residue, not this class's.) ZONE Z1 (11 findings, 9 files):
      `routes_snapshot.go` 2, `routes_reports.go` 2, `handlers.go`,
      `routes_remoteimport.go`, `tus.go`, `routes_oidc.go` (`sameOrigin`: the superseded
      origin check, deleted with its comment, a call never restored),
      `routes_query.go` (`writeListMeta`), `routes_settings.go`
      (`importBody`: the wire shape grepped in the web tree and the docs
      before it goes), `routes_ui.go` (`uiBaseCSPWith`: the pin its
      comment promises is restored or the helper and the two sentences
      go, recorded). ZONE Z2 (122 findings, 31 test files;
      `it_settings_test.go` 24, `it_milestones_api_test.go` 12,
      `it_requirements_sources_test.go` 9, `it_space_icons_test.go` 8,
      `it_templates_test.go` 8, and the twenty-six of design 4.2): the
      dead stores removed or their status asserted where the test's
      claim depends on it (M-M4), the quickfixes by hand with the
      reading kept, `routes_mux_drift_test.go:46` and `:68`
      `reflect.Pointer`, the seven unused test helpers deleted. READING
      BEFORE: the zone's findings on the born JSON (`flg-R4.json`).
      ORACLE: M-M2 (the lane's own JSON holds zero finding of the five
      linters in the zone's files; the package's keys
      `internal/server unused`, `ineffassign`, `staticcheck`, `govet`
      read zero on the copy once BOTH zones have landed, each lane's
      copy showing its own lowering); M-M1 (`just testf` for the touched
      tests' families green; the server battery at the landing); M-M4
      where an assertion was restored; M-M5 (the void-directive guard
      green on the lane's tree); M-M6 (the committed file untouched;
      the gate's verdict line names the copy); the evidence diff quoted
      per key with both numbers. REVIEW: sonnet, by mutation over
      M-M1, M-M2 and M-M4.

- [ ] 2. WAVE 2, Z3 WITH Z4 (design 4.3 and 4.4; two lanes). ZONE Z3
      (52 findings, 15 files; the product files first, design 5):
      `discovery.go:77` (the unused `gosec` directive; the lane's JSON
      read for a gosec finding on the line or its neighbour),
      `watch.go:926` (`(*agent).finish`), `full/aliases.go` (`newClient`),
      `full/mcp.go` (`firstNonEmptyStr`), `full/setcmd.go` (`env`),
      `tus.go`; then the test files: the 31 `nolintlint` directives of
      `cmd/testorama` (30 `noctx` ones deleted, `e2e_test.go:171`
      reduced to its `gosec` half with its G204 reason),
      `cmd/testorama/mcp_e2e_test.go` 14 (ten S1021 among them),
      `internal/commands/upload_stream_test.go` (three unused fields).
      ZONE Z4 (20 findings, 7 files; the product files first):
      `internal/query/service.go`
      7 (`pageInfo`, `pageLinks`, `envelope`, `listEnvelope`, `boolInt`),
      `compare.go`, `hiding.go`
      (`hiddenRunFragment`), `requirements.go` (`reqLinkSourceVocab`),
      `internal/snapshot/import.go` (`globalSections`), then
      `dashboards_test.go`; NOT
      `internal/query/querycount_test.go` (8, held: task 6). ORACLE:
      M-M2 (Z4 by file except the held file, whose 8 are named);
      M-M1 (`just testf '.' ./cmd/testorama` with the e2e fixture's own
      bound, `./internal/commands/...`, `./internal/query`, `./internal/snapshot`);
      M-M5; M-M6; the evidence diff per key. REVIEW: sonnet, by
      mutation (the reviewer re-plants M-M5 in `cmd/testorama`).

- [ ] 3. WAVE 3, Z5 WITH Z6 (design 4.5 and 4.6; two lanes). ZONE Z5
      (34 findings, 22 files; the product files first, design 5):
      `internal/triage/defect_issues.go` 7,
      `detector_config.go` 3 (the ST1005 error string: the old text
      grepped in the tests and the web tree, updated with it; M-M7),
      `internal/importfmt/pluginadapt.go` 2, `importfmt.go` (`reasonAttachmentGate`),
      `location.go` (`maxOf`), `parallel.go` (`skip`: a field of a
      result struct, read twice: a decoder's field would be a routed
      knob), `listing.go`, `ziprange.go`;
      `internal/triage/fingerprint_hook.go`, `defects.go`, `fingerprint.go`,
      `fpolicy_read.go`,
      `service.go`, `suggestions_runscope.go`, `breaker.go`
      (`breakerCooldown`),
      `suggestions_lifecycle.go` (`suggestionQuietCount`), `verify.go`
      (`scopesByDefect`); then the test files: `pluginadapt_test.go` 3,
      `ziprange_test.go` (`zeroAt`), `adversarial_test.go`,
      `jshash_boundary_test.go` (SA1019:
      `go/parser.ParseDir` replaced by the walk the deprecation names),
      `fingerprint_hook_test.go` (`release`). ZONE Z6 (3 findings, 3 files;
      the product files first):
      `plugins/examples/defect-automation/config.go`
      (`sortedProjectIDs`: the ci-feedback plugin's own is
      used, this one is not), `plugins/examples/email/render.go:36`
      (SA9003: the empty branch deleted, or given the body its comment
      promises; a promised behaviour missing is BLOCKED with the
      finding), then `plugins/examples/defect-automation/engine_test.go`
      (SA4005). ORACLE: M-M2, M-M1 (`just testf '.' ./internal/triage`,
      `./internal/importfmt/...`, `./plugins/examples/...`), M-M7 for
      the error text, M-M5, M-M6; the evidence diff per key. REVIEW:
      sonnet.

      (HELD BY ANOTHER CHANGE: `internal/triage/defects.go`, one QF1001
      at `:540`, is the anatomy's task 2.B's; the file waits for that
      task to land and is this wave's residue: the sonnet review of
      record, 2026-11-30.)
- [ ] 4. WAVE 4, Z7 ALONE (design 4.7; 77 findings, 48 files; the
      largest zone, one lane; the product files before the test files,
      design 5). THE PRODUCT FILES FIRST (60 findings), the `plainBackend`
      MOVE first (`internal/cli/ui.go:75` to `:104`: the family and its
      comment, 15 findings, into `internal/cli/styled_none.go`, the file
      behind the `nostyle` tag that constructs it; the comment corrected:
      the `nostyle` build alone, since `styled.go:58` to `:64` builds
      `lipglossBackend` for every writer under the default tags; no
      directive written, 3.1(a)); then M-M3: a scratch copy with
      `plainBackend` deleted fails `just build thin`, recorded; the
      lane's tree builds `just build`, `just build thin` and `just build
      srv`, and `just testf '.' ./internal/cli` is green. Then the rest
      of the product files: `internal/plugin/hooks.go` 3,
      `internal/reports/shell.go` 3, `synthesize.go` 3, `internal/live/manager.go`
      3, `internal/tui/render.go` 2, `internal/tui/model.go` 2, the
      directive without a reason in `internal/tui/wire.go:380`
      (`revive`: not enabled, the directive goes), the unused `gosec`
      directive of `internal/tui/termios_unix.go:20` (with
      `internal/commands/discovery.go:77` paid in wave 2), and the
      twenty-nine single-finding product files of design 4.7, among them
      the three product readings: `internal/config/cfgfile/file.go:631`
      (SA4004), `internal/plugin/protocol.go:29` (SA9009: `go generate`
      in a scratch copy, the diff read and recorded),
      `internal/plugin/dispatch.go:122` and `events.go:94` (the `log`
      stores), `internal/ops/gc.go`. THEN THE TEST FILES (13 findings;
      the two held files' 4 are task 6's): `internal/ids/sequencer_pentest_test.go`
      2, `internal/auth/ratelimit_test.go` 2 (QF1009: the two time
      comparisons re-read), `internal/config/cfgfile/file_test.go` 2,
      `cmd/gendocs-cli/main_test.go:65` (its `noctx` half dropped), and
      the seven single-finding test files of design 4.7; NOT
      `internal/db/orgs_stamp_test.go`
      nor `internal/ops/jobs_test.go` (held: task 6). ORACLE: M-M3; the interface doc at `ui.go:41` to `:44` corrected with the move (design 3.1(a))
      recorded (the mutant red, the three
      flavors green, the package's tests green); M-M2 (Z7 by file except
      the two held files; `internal/cli` holds no `unused` finding and
      no directive); M-M1
      (`just testf '.' ./<package>` for each touched package; the tui,
      cli and plugin packages named in the note); M-M5; M-M6; the
      evidence diff per key, its one `# Regenerated` header line named
      as the header, never a rise (design 6). REVIEW: sonnet, by
      mutation over M-M3 and
      M-M5 (the reviewer re-plants both).

- [ ] 5. THE MASTER LOWERS THE COMMITTED FILE at each landing (zone C,
      the master alone). The wave's code lands by strict pathspec; on
      the committed tree the master runs `bash scripts/lint-baseline.sh
      write` (which refuses any rise or new key), reads the file's diff
      against the lane's evidence (the same keys lowered or dropped,
      the same numbers, plus nothing but the `# Regenerated` header
      line, whose day and sha are the landing's; a line of another
      class lowered
      by a cross-class edit quoted with its class named), and lands the
      file as its own commit; then the committed-tree battery, whose
      lint leg reads green with the lowered file. ORACLE: the battery's
      log shows `lint-baseline: green` with the lowered total; `git log`
      shows the code commit and the file commit consecutive; the file's
      diff is lowered counts and dropped keys only; the vocabulary gate
      on the committed tree; no em-dash on an added line (a grep over
      the diff, zero).

- [ ] 6. THE HELD FILES (the residue; after `add-db-template-fixture`'s
      lanes have landed, its design 10's rule): `internal/query/querycount_test.go`
      (8 SA1019: the counting driver wrapper implements the `Context`
      variants beside the legacy ones, and a test that the counters
      move under both paths, M-M1 and a scratch mutant that disables one
      path), `internal/db/orgs_stamp_test.go` (1 `ineffassign`, 1
      `staticcheck`: the dead store read per R-LM-3) and
      `internal/ops/jobs_test.go` (2 `nolintlint`: the two `errcheck`
      directives at `:276` and `:278` get their reason or go; the
      errcheck finding each suppressed, if any, is L3's and is named in
      the note for that lane). The master
      schedules this task when the holder's lane on each file has
      landed; if a file was never held when its wave ran, its findings
      were paid there and this task records it. ORACLE: M-M2 for the
      three files; M-M1 (`just testf '.' ./internal/query`, the db and
      ops tests named in the note); the evidence diff; the master's
      lowering as in task 5. REVIEW: sonnet.

- [ ] 7. THE ARCHIVE (the master's, after task 6's landing and its
      battery, and after `fix-lint-gate`'s archive: the main specs carry
      the gate's blocks only then, so this change's MODIFIED stands on
      the gate's delta until that archive). ZONE:
      `openspec/changes/fix-lint-mechanical/` to `openspec/changes/archive/`.
      The change cannot archive while a key of this class
      (`unused`, `ineffassign`, `staticcheck`, `govet`, `nolintlint`)
      remains in `scripts/lint-baseline.txt`, or while a finding of the
      class is BLOCKED and unrouted. ORACLE: `grep -E '
      (unused|ineffassign|staticcheck|govet|nolintlint) [0-9]+$'
      scripts/lint-baseline.txt` prints nothing; the file's header
      still names the four owner changes (the last change rewrites
      it); `npx --no-install openspec validate fix-lint-mechanical
      --strict` passes; the archive commit carries the change under
      `openspec/changes/archive/` with the tasks' DONE notes whole.
