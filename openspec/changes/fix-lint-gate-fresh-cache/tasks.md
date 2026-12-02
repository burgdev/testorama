# Tasks: fix-lint-gate-fresh-cache

The zones: `scripts/lint-baseline.sh` (the script, its header comment)
and `scripts/lint-baseline.txt` (the master alone, at landing, R-C2's
form); `openspec/changes/fix-lint-context/tasks.md` (the residue's task
line, the master alone). Nothing else.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (fresh context, against this
      change and the readings in the design's table, re-taken by the
      reviewer on fresh caches). It rules on R-C1 to R-C5, the
      MODIFIED requirement's carried text (byte-identical) and the new
      scenario, and the experiment's two outcomes. Fix-first verdicts
      get a fix round, then a short re-read. ORACLE: the review record
      in `_work/briefs/`.
- [ ] 1. THE SCRIPT (zone: `scripts/lint-baseline.sh`). R-C1: the
      empty directory under the scratch, `GOLANGCI_LINT_CACHE` exported
      to it before the run and only for the run (a subshell, or the
      variable unset after; the script's caller's environment must not
      see it), removed with the scratch on every exit; the header's
      step 2 says the fresh private cache and the reason in one
      sentence. Red-first: with the day's warm cache present, `just
      lint` before the edit reads 1618 and green; after, 1626 and red
      on the two keys (the file not yet corrected); then task 2 and
      green. ORACLE: the two readings and the mutant's (design 3) in
      the lane's logs.
- [ ] 2. THE TWO KEYS (the master, at landing, R-C2's form): `write`
      with the committed file set aside, the diff exactly
      `internal/server contextcheck 1` to `7`, `internal/triage
      contextcheck 48` to `50` and the `# Regenerated` header; any other
      line and the landing stops. The consecutive baseline commit
      carries the proof (the 8 findings' lines) in its message.
      ORACLE: the diff, `just lint` green at 1626 on a warm box.
- [ ] 3. THE G701 EXPERIMENT (the master, at a recorded load, no lane
      beside): fresh caches, `GOMAXPROCS` 2 and default, three runs
      each, the `internal/ingest gosec` count, its `G701` number and the
      load per run; the same under a self-made load. Ruled per
      R-C4's (a) or (b) and ledgered; the ruling's follow-up opened
      under the gosec class's change. ORACLE: the table in the ledger
      and the ruling.
- [ ] 4. THE CONTEXT CLASS'S TASK LINE (zone:
      `openspec/changes/fix-lint-context/tasks.md`): the residue task,
      the 8 findings by file and line, Z1 revisit (six) and Z5 (two),
      naming this change. ORACLE: the line present, the vocabulary gate
      green.
- [ ] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 and 4 and this spec). It reads: the export's lifetime
      (the caller's environment untouched after the script), the
      removal on every exit (the `trap`), the header's sentence, the
      two readings; the ONE MUTANT (design 3): the export removed on a
      scratch copy, `just lint` reads 1618 and red on the two keys,
      restored. ORACLE: the review record.
- [ ] 6. THE MASTER LANDS (strict pathspec: the script, the header,
      the two baseline lines in the consecutive commit, the context
      class's task line, this change's directory). `just check` on the
      working tree; commit; the committed tree re-checked with a
      fresh cache; the lanes in flight told (the ledger); the change
      archived, its MODIFIED requirement folded into `ci-release`.
      ORACLE: the committed tree green at 1626, the DONE note with the
      two commit shas, `openspec archive` clean.
