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
      empty directory `mktemp -d "$tmp/lint-baseline-cache.XXXXXX"` at
      step 2, passed to the one run as a command prefix
      (`GOLANGCI_LINT_CACHE="$cache" FAIL_ON_WARNINGS=1 golangci-lint run ...`,
      no export, no subshell; a child process cannot touch its caller's
      environment anyway), removed by the existing EXIT trap's
      `cleanup` (`rm -rf`; TERM, INT, HUP and every `fail` path
      covered, only SIGKILL leaves the named dir behind); `write`
      carries an upward-correction `# Regenerated` line over, above the
      `# Regenerated` line it writes (R-C2's note outlives the next
      landing); the header's step 2 says the fresh private cache and
      the reason in one sentence. Red-first: the caller-cache probe
      (design 3) before the edit fills `$S/caller` (red); after it, the
      probe's dir stays empty, the script's own dir is removed, and the
      reading is 1626, red on exactly the two keys (the file not yet
      corrected); task 2, then green. ORACLE: the probe before and
      after, the reading and the mutant's (design 3) in the lane's
      logs.
- [ ] 2. THE TWO KEYS (the master, at landing, R-C2's form): R-C2's
      procedure: born mode on a scratch route with task 1's script, the
      key lines' diff exactly the two keys, the file assembled from the
      committed header through `# Born`, the correction's
      `# Regenerated` line and the scratch's key lines; any other key
      line and the landing stops. The consecutive baseline commit
      carries the proof (the 8 findings' lines) in its message.
      ORACLE: the key lines' diff, `just lint` green at 1626 on a warm
      box.
- [ ] 3. THE G701 EXPERIMENT (the master, at a recorded load, no lane
      beside): R-C4's procedure: the outlier's provenance, gosec's
      taint source read for a budget, then at least 20 fresh runs
      across GOMAXPROCS, `--concurrency`, cold/warm `GOCACHE` and
      quiet/loaded, each run's sha, load, wall time, `internal/ingest
      gosec` count and G701 number. Ruled per
      R-C4's (a) or (b) and ledgered; the ruling's follow-up opened
      under the gosec class's change. ORACLE: the table in the ledger
      and the ruling.
- [ ] 4. THE CONTEXT CLASS'S TASK LINE (zone:
      `openspec/changes/fix-lint-context/tasks.md`): the residue task,
      the 8 findings by file and line, Z1 revisit (six) and Z5 (two),
      naming this change. ORACLE: the line present, the vocabulary gate
      green.
- [ ] 5. THE CODE REVIEW (sonnet, fresh context, against the diff of
      tasks 1 and 4 and this spec). It reads: the cache variable's
      lifetime (the caller's environment untouched after the script),
      the removal on every exit (the `trap`), `write` carrying the
      upward-correction line over, the header's sentence, the two
      readings; the ONE MUTANT (design 3): the cache variable removed
      on a scratch copy, the caller-cache probe fills `$S/caller`,
      restored, the probe empty. ORACLE: the review record.
- [ ] 6. THE MASTER LANDS (strict pathspec: the script, the header,
      the two baseline lines in the consecutive commit, the context
      class's task line, this change's directory). `just check` on the
      working tree; commit; the committed tree re-checked with a
      fresh cache; the lanes in flight told (the ledger); the BLOCKED
      item below ledgered for the owner; the change archived, its
      MODIFIED requirement folded into `ci-release`.
      ORACLE: the committed tree green at 1626, the DONE note with the
      two commit shas, `openspec archive` clean.
- BLOCKED (out of scope here, for the owner; design 4; the spec
      review's item 6): CI's lint step, the action's raw
      `golangci-lint run` with no baseline, its golangci-lint v2.1.0
      pin (`.github/workflows/ci.yaml:23`) against the box's 2.15.0,
      its cache restored between runs; the job has never run
      (ci.yaml:36). Not this change's zone; the master ledgers it in
      `openspec/FOLLOWUPS.md`.
