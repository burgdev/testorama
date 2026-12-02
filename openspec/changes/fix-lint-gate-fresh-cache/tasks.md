# Tasks: fix-lint-gate-fresh-cache

The zones: `scripts/lint-baseline.sh` (the script, its header comment)
and `scripts/lint-baseline.txt` (the master alone, at landing, R-C2's
form); `.golangci.yml` (task 1: R-C4's rule and the header's sentence);
`openspec/changes/fix-lint-context/tasks.md` (the residue's task
line, the master alone); `openspec/changes/fix-lint-gosec/tasks.md`
(the hand-review line, the master alone, task 4). Nothing else.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context, against this
      change and the readings in the design's table, re-taken by the
      reviewer on fresh caches). It rules on R-C1 to R-C5, the
      MODIFIED requirement's carried text (byte-identical) and the new
      scenario, and the experiment's two outcomes. Fix-first verdicts
      get a fix round, then a short re-read. ORACLE: the review record
      in `_work/briefs/`.
- [ ] 1. THE SCRIPT AND THE RULE (zones: `scripts/lint-baseline.sh`;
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
      the file being lowered); task 2, then green. ORACLE: the probe
      before and after, the reading and the mutant's (design 3) in the
      lane's logs; a fresh reading shows `internal/ingest gosec 66`,
      no G701 under `internal/ingest/`, 27 G701 in `internal/db`, no
      linter warning; THE RULE'S MUTANT: the path changed to
      `^internal/ingestx/`, `just lint` exits red on `Skipped 0 issues`
      (warn-unused), restored.
- [ ] 2. THE TWO KEYS (the master, at landing, R-C2's form): R-C2's
      procedure: born mode on a scratch route with task 1's script, the
      key lines' diff exactly the three keys (design R-C2), the file
      assembled from the
      committed header through `# Born`, the correction's
      `# Regenerated` line and the scratch's key lines; any other key
      line and the landing stops. The consecutive baseline commit
      carries the proof (the 8 findings' lines) in its message.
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
- [ ] 4. THE TWO CLASSES' TASK LINES (the master; zones:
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
- [ ] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 and 4 and this spec). It reads: the cache variable's
      lifetime (the caller's environment untouched after the script),
      the removal on every exit (the `trap`; the variable declared before the trap; a guard refusal prints no unbound-variable line), the header's sentence,
      the two readings; the rule's text (design R-C4's, verbatim, under
      `linters.exclusions.rules`), the config header's sentence and the
      rule's mutant (task 1); the script's ONE MUTANT (design 3): the
      cache variable removed on a scratch copy, the caller-cache probe
      fills `$S/caller`, restored, the probe empty. ORACLE: the review
      record.
- [ ] 6. THE MASTER LANDS (strict pathspec: the script, the header,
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
      ORACLE: the committed tree green at 1624, the DONE note with the
      two commit shas, `openspec archive` clean.
- BLOCKED (out of scope here, for the owner; design 4; the spec
      review's item 6): CI's lint step, the action's raw
      `golangci-lint run` with no baseline, its golangci-lint v2.1.0
      pin (`.github/workflows/ci.yaml:23`) against the box's 2.15.0,
      its cache restored between runs; the job has never run
      (ci.yaml:36). Not this change's zone; the master ledgers it in
      `openspec/FOLLOWUPS.md`.
