# Tasks: fix-lint-gate-fresh-cache

The zones: `scripts/lint-baseline.sh` (the script, its header comment)
and `scripts/lint-baseline.txt` (the master alone, at landing, R-C2's
form); `.golangci.yml` (task 1: R-C4's rule and the header's sentence);
`openspec/changes/fix-lint-context/tasks.md` (the residue's task
line, the master alone); `openspec/changes/fix-lint-gosec/tasks.md`
(the hand-review line, the master alone, task 4). Nothing else.

- [x] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context, against this
      change and the readings in the design's table, re-taken by the
      reviewer on fresh caches). It rules on R-C1 to R-C5, the
      MODIFIED requirement's carried text (byte-identical) and the new
      scenario, and the experiment's two outcomes. Fix-first verdicts
      DONE (2026-12-02): three opus rounds (the records
      `_work/briefs/spec-review-lint-gate-fresh-cache.round1.md` through
      `.round3.md`); round 3 APPROVED for implementation once its two
      small items were folded (c1ffe800).
      get a fix round, then a short re-read. ORACLE: the review record
      in `_work/briefs/`.
- [x] 1. THE SCRIPT AND THE RULE (zones: `scripts/lint-baseline.sh`;
      `.golangci.yml`: R-C4's rule, the exact text of design R-C4 (the
      round-2 review of record's; under `linters.exclusions.rules`,
      never v1's `issues.exclude-rules`, which v2 ignores in silence),
      its comment carrying the reason and the known cost, and the
      header's sentence (`.golangci.yml:11-14`) amended to name it as
      the fifth ruling (fix-lint-gate-fresh-cache R-C4), the sentence
      of design R-C4). R-C1: the
      empty directory `mktemp -d "$tmp/lint-baseline-cache.XXXXXX"` at
      step 2, passed to the one run as a command prefix
      (`GOLANGCI_LINT_CACHE="$cache" FAIL_ON_WARNINGS=1 golangci-lint run ...`,
      no export, no subshell; a child process cannot touch its caller's
      environment anyway), removed by the existing EXIT trap's
      `cleanup`; the variable declared BEFORE the trap: `cache=""`
      beside `json=""` and `files=""` (`lint-baseline.sh:86-87`), so a
      `fail` before step 2 (the void-directive guard, `parse_file`, the
      walked-files floor) meets no unbound variable under `set -u`;
      `cleanup` reads `rm -f "$json" "$files"; rm -rf "$cache"` (TERM,
      INT, HUP and every `fail` path covered, only SIGKILL leaves the
      named dir behind; a TERM during the run removes the dir through
      the EXIT trap, exit 143: the round-3 probe); the header's
      step 2 says the fresh private cache and
      the reason in one sentence. Red-first: the caller-cache probe
      (design 3) before the edit fills `$S/caller` (red); after it, the
      probe's dir stays empty, the script's own dir is removed, and the
      reading is 1624, red on exactly three keys (the two contextcheck
      keys above the file, `internal/ingest gosec` fell to 66 without
      DONE (2026-12-02; the lane d2b433f7 at d0b96d23 and 80909e15;
      the report `_work/briefs/impl-lint-gate-fresh-cache.report.md`):
      the probe RED (`caller after: 9573 entries`) and GREEN (`caller
      after: 0 entries`, the script's dir gone, the shared warm cache
      untouched); the rule byte-identical to design R-C4, `config
      verify` OK; the three keys red as spec'd; the mutant exit 2 on
      `Skipped 0 issues`, restored by md5; the guard refusal exit 1 with
      no unbound line and no temp leaked.
      the file being lowered); task 2, then green. ORACLE: the probe
      before and after, the reading and the mutant's (design 3) in the
      lane's logs; a fresh reading shows `internal/ingest gosec 66`,
      no G701 under `internal/ingest/`, 27 G701 in `internal/db`, no
      linter warning; THE RULE'S MUTANT: the path changed to
      `^internal/ingestx/`, `just lint` exits red on `Skipped 0 issues`
      (warn-unused), restored.
      (DONE, 2026-12-02, the worker lane in its clone, commit `d0b96d23`
      on `5bf61b23`; the master lands and reviews, task 5 owed. THE
      SCRIPT: the header's step 2 at `lint-baseline.sh:32-40` (the
      fresh private cache and its reason); `cache=""` at `:97`, beside
      `json=""` and `files=""` and before the trap at `:99`;
      `cleanup` at `:98` reads `rm -f "$json" "$files"; rm -rf "$cache"`;
      the `mktemp -d "$tmp/lint-baseline-cache.XXXXXX"` at `:203` and
      the run's command prefix `GOLANGCI_LINT_CACHE="$cache"` at
      `:205`, no export, no subshell. THE RULE: `.golangci.yml:61-72`,
      byte-identical to design R-C4's block (md5 `08d24c67`), the last
      entry of `linters.exclusions.rules`; the header's sentence at
      `:11-15`; `golangci-lint config verify` passes. THE PROBE
      (`just lint`, `GOLANGCI_LINT_CACHE=$S/caller` an empty dir):
      before the edit the dir took 9573 entries (7.7 MB; RED, 97 s);
      after it 0 entries, no `lint-baseline-cache.*` under `$TMPDIR`,
      49 s; the shared warm cache untouched by the check gate (24281
      files, 120705052 bytes, the newest mtime equal before and
      after). THE READING on `5bf61b23` with the rule, two fresh runs
      identical as sets: 1583 findings in 152 keys,
      `internal/ingest gosec 66`, G701 27 tree-wide all in
      `internal/db`, 0 under `internal/ingest/`, contextcheck 65, no
      linter warning. That is the design's 1624 minus 41: RED on the
      three keys named above AND on ELEVEN keys that fell without the
      file being lowered, every one from `3064a196` (mechanical wave 3,
      its baseline commit deferred to this landing by the ledger:
      `internal/importfmt` ineffassign 3, staticcheck 5, unused 5;
      `internal/triage` gosec 3, ineffassign 1, sqlclosecheck 1,
      staticcheck 15, unused 5; `plugins/examples/defect-automation`
      staticcheck 1, unused 1; `plugins/examples/email` staticcheck 1;
      nine keys to zero). So task 2's "exactly three lines" meets
      FOURTEEN differing key lines and nine dropped keys at HEAD: the
      master's to rule at the landing, outside this lane's zone. THE
      RULE'S MUTANT (`^internal/ingestx/`): exit 2 on
      `Skipped 0 issues by rules: [Text: "G701", Path: "^internal/ingestx/",
      Linters: "gosec"]`, nothing compared; restored byte-identical
      (md5 equal before the mutant and after). THE GUARD REFUSAL (a
      planted void directive): exit 1 naming the file and the line,
      no unbound-variable line, no temp file left under `$TMPDIR`. The
      logs: `~/.tmp-ci/flg-logs/`.)
- [x] 2. THE TWO KEYS (the master, at landing, R-C2's form): R-C2's
      procedure: born mode on a scratch route with task 1's script, the
      key lines' diff exactly the three keys (design R-C2), the file
      assembled from the
      committed header through `# Born`, the correction's
      `# Regenerated` line and the scratch's key lines; any other key
      line and the landing stops. The consecutive baseline commit
      carries the proof (the 8 findings' lines) in its message.
      DONE (2026-12-03, the master, R-C2's form): the born write through
      the NEW script on its fresh cache (`1460 findings in 117 keys`,
      20 s), the file assembled from the committed header through
      `# Born`, ONE correction line and the born key lines; THE GUARD
      PASSED: exactly 51 key lines changed, every one of the record's
      list (the three named, mechanical wave 3's 11, wave 4's 27,
      resources Z6's 8, gosec Z4's 2), only the two lawful upward;
      `just lint` GREEN through the new script at 1460 in 117 keys, no
      cache dir left under TMPDIR or /tmp.
      ORACLE: the key lines' diff, `just lint` green at 1624 on a warm
      box.
- [x] 3. THE G701 VARIANCE (the master, R-C4): PROVEN by fourteen
      fresh readings of one Go tree (eight read 68, six read 105; only
      `internal/ingest gosec` moves), recorded in the design's R-C4;
      RULED outcome (a): the path-scoped exclusion in task 1's zone
      (`.golangci.yml`), the 39 ledgered by file and line under the
      gosec class's R-LG-7 for hand review, by its reading and never
      its directive (design R-C4), the key 68 to 66 at the
      landing. The follow-up line is task 4's gosec half. ORACLE: the
      ledger entry, the exclusion rule, the follow-up line.
- [x] 4. THE TWO CLASSES' TASK LINES (the master; zones:
      `openspec/changes/fix-lint-context/tasks.md` and
      `openspec/changes/fix-lint-gosec/tasks.md`). The context class's
      residue task: the 8 findings by file and line, Z1 revisit (six)
      and Z5 (two), naming this change. The gosec class's hand-review
      task: the 39 `internal/ingest` G701 lines by file and line (the
      design's list in R-C4 and the 2 stable ones), under R-LG-7's
      reading, no directive (design R-C4), naming this change and the
      exclusion; the line states that fix-lint-gosec design 3.7's
      directive for `internal/ingest/owner_shape_seed_test.go:200` (and
      `:140`) does not apply while the rule stands. ORACLE: the lines
      present, the vocabulary gate green.
      (DONE, 2026-12-02, the worker lane, commit `d0b96d23`: the context
      class's task 8 (`fix-lint-context/tasks.md:777`, the 8 by file
      and line, the six of Z1 as wave 1's revisit and the two of Z5
      riding with task 3 while that wave is open; the recorded 1 named
      apart; `routes_plugin.go:1271` at HEAD where design R-C3 read
      `:1278`, the file moved seven lines up at `5bf61b23`, the
      recorded 1 now `:1285`; the other six files unchanged since
      `e7d94975`); the gosec class's task 9 (`fix-lint-gosec/tasks.md:707`,
      the 39 by file and line: the design's 37 identical to its list
      and the 2 stable ones, `internal/ingest` unchanged since
      `e7d94975`; R-LG-7's reading, no directive; design 3.7's
      directive at `owner_shape_seed_test.go:200` and `:140` named as
      not applying while the rule stands; the rule's exit and the
      other 27 stated). Both appended as the files' last tasks, their
      place before the archive said in their first lines (the gosec
      archive is `fix-lint-gosec/design.md:759`'s "task 8", so no
      number there moves). The vocabulary gate `OK` (3027 files
      walked); no em dash on an added line (0); `openspec validate
      fix-lint-gate-fresh-cache --strict`, `fix-lint-context --strict`
      and `fix-lint-gosec --strict` valid.)
- [x] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 and 4 and this spec). It reads: the cache variable's
      lifetime (the caller's environment untouched after the script),
      the removal on every exit (the `trap`; the variable declared before the trap; a guard refusal prints no unbound-variable line), the header's sentence,
      the two readings; the rule's text (design R-C4's, verbatim, under
      `linters.exclusions.rules`), the config header's sentence and the
      rule's mutant (task 1); the script's ONE MUTANT (design 3): the
      cache variable removed on a scratch copy, the caller-cache probe
      DONE (2026-12-02, sonnet; the record
      `_work/briefs/code-review-lint-gate-fresh-cache.round1.md`):
      APPROVED, no fix-first item; the caller-cache probe red then
      green, the guard refusal without an unbound line and with the
      declaration's removal red on `cache: unbound variable`, the three
      named keys red as spec'd, the rule byte-identical to design R-C4,
      its mutant red on `Skipped 0 issues`, the two classes' lines
      read; THE MASTER'S NOTE confirmed: 1460 findings in the keys at
      10534fcf, red on 51 keys (the three named, mechanical waves 3 and
      4, resources Z6, gosec Z4), every line of the ONE write listed by
      class in the record.
      fills `$S/caller`, restored, the probe empty. ORACLE: the review
      record.
- [x] 6. THE MASTER LANDS (strict pathspec: the script, the header,
      `.golangci.yml`, the three baseline lines in the consecutive
      commit, the context class's task line, the gosec class's task
      line (`openspec/changes/fix-lint-gosec/tasks.md`), this change's
      directory). `just check` on the
      working tree; commit; the committed tree re-checked with a
      fresh cache; the lanes in flight told (the ledger), the gosec
      lanes included (no R-LG-7 directive on an `internal/ingest` G701
      line while R-C4's rule stands); the BLOCKED
      item below ledgered for the owner; the change archived, its
      MODIFIED requirement folded into `ci-release`.
      DONE (2026-12-03, the master): the lane's five files applied by
      pathspec from `$HOME/.tmp-ci/flg-clone` (f0cf01dc), the baseline
      rewritten in the consecutive commit (5bc1fd21: 51 lines, the
      guard passed against the review of record's list), `just lint`
      GREEN at 1460 findings in 117 keys through the new script; the
      change archived in the next commit, its MODIFIED requirement
      folded into `ci-release`; the lanes told through the ledger (every
      `just lint` reads fresh from f0cf01dc on; a reused cache is never
      evidence).

      ORACLE: the committed tree green at 1624, the DONE note with the
      two commit shas, `openspec archive` clean.
- BLOCKED (out of scope here, for the owner; design 4; the spec
      review's item 6): CI's lint step, the action's raw
      `golangci-lint run` with no baseline, its golangci-lint v2.1.0
      pin (`.github/workflows/ci.yaml:23`) against the box's 2.15.0,
      its cache restored between runs; the job has never run
      (ci.yaml:36). Not this change's zone; the master ledgers it in
      `openspec/FOLLOWUPS.md`.
