# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check,
commit, review, check, commit". The spec exists and is reviewed (opus)
BEFORE implementation; a fresh-context code review follows the last
implementation task (sonnet: a focused Go fix, review-medium); fix-first
verdicts get a fix round; implementers never commit; the master lands by
strict pathspec and re-checks the committed tree. THIS SPEC WAS DRAFTED
ON SONNET AS A FALLBACK: the implementation model (GLM) is rate-limited
until 17:30, so task 0, an OPUS SPEC REVIEW OF RECORD, is owed and
MUST run before any implementation task starts. Every task names its
ZONE (design section 7) and its ORACLE (design section 6). Commands go
through `just` (`just check`, `just testf <Focus> <pkg>`); raw
`go test` is forbidden in lanes. A reading is RECORDED, never asserted:
its logs land under `$HOME/.tmp-ci/` with this change's prefix `fu-`,
and the first line of every evidence log carries the load. The heavy
race batteries take their slot (the slot rule). Vocabulary law:
testrun and testcase.

- [ ] 0. THE OPUS SPEC REVIEW OF RECORD (zone: none, a review). The
      review rules on design 2 (the two outcomes), design 3 (the
      candidates and the three reading steps), design 4 (the law, the
      rejected live aggregation, the owner's-question ruling) and the
      ADDED requirement in `specs/storage/spec.md`. ORACLE: the review
      record; `npx --no-install openspec validate
      fix-usage-view-instance-plane --strict` ends `Change
      'fix-usage-view-instance-plane' is valid`. The reviewer confirms
      the archived law as quoted (`openspec/specs/storage/spec.md:434`
      and the archive's task 1.4) and the line citations of design 1.
- [ ] 1. THE READING (zone Z1: clones and logs only, no file of the
      tree edited). Three steps, design 3: (1) the bisect from
      `3cc630dc` to the tip, `just testf TestOrgsUsageViewOrgBound
      ./internal/server` alone under race in a committed-tree clone,
      3 runs per probe, the box quiet and the load named; (2) the state
      at the failing read, by temporary instrumentation in a discarded
      clone: the bucket days, the `project_id` rows with `created_at`,
      the registry's started state and the boot-pass timestamps;
      (3) the forced recompute: the refresh verb after the seeds, its
      `blob_bytes` against the ledger. Whether the sweep env starts the
      registry is read, not assumed. ORACLE: the logs
      `$HOME/.tmp-ci/fu-bisect.log`, `fu-state.log`, `fu-recompute.log`;
      the task's note names the commit or the timing boundary, the
      outcome (X) or (Y) of design 2, and the candidate (C1 to C4, or a
      named fifth) the reading decided. NO CAUSE IS WRITTEN INTO ANY
      LATER TASK BEFORE THIS NOTE EXISTS.
- [ ] 2. THE FIX, in the zone the reading names (Z2 the server usage
      read, OR Z3 the rollup writer and the refresher, OR neither under
      (X): then this task is empty and its note says "(X): the product
      stands, the fix is task 3"; Z5 the docs only if a stated behavior
      changes). The fix restores the law of design 4, never a live
      aggregation at open. If the repair needs a change to the rollup's
      contract, the task comes back BLOCKED with the owner's question
      carried verbatim (design 10, item 2), never dropped. ORACLE:
      `just testf TestOrgsUsageViewOrgBound ./internal/server` green
      alone under race, 3 of 3, in a committed-tree clone
      (`fu-fix-green.log`), and the neighbors of design 6 O3 green.
- [ ] 3. THE TEST PIN, red first (zone Z4: the leg of
      `internal/server/it_orgs_tenancy_test.go` at `:899` to `:931`, and
      an `internal/ops` unit test file only under (Y)). The
      instance-plane leg forces the rollup state: the refresh verb after
      the seeds, then asserts `org_id` null, `as_of` advanced and
      `blob_bytes` equal to the ledger union read AFTER the refresh;
      the lag leg (the ledger moves after the refresh, the view does
      not) is optional and cheap. The RED is recorded against the
      pre-fix tree in a clone: under (X), the old leg beside a bucket
      the test forces BEFORE the seeds (the mutant: a recompute before
      the seeds), under (Y), the defect's own mutant. ORACLE: the
      mutant's red and the fixed tree's green, alone under race, 3 of
      3 each (`fu-pin-red.log`, `fu-pin-green.log`), the first line of
      each carrying the load; the three scenarios of the spec delta
      each map to an assertion.
- [ ] 4. THE CODE REVIEW (zone: none, a review): a fresh-context sonnet
      review (review-medium: a focused Go fix) of the diff of tasks 2
      and 3 against this spec. ORACLE: the review record; a fix-first
      verdict gets a fix round and a short re-review of the fold.
- [ ] 5. THE MASTER LANDS BY STRICT PATHSPEC (zone: the files of tasks 2
      and 3 and this change's directory, nothing else). `just check`
      green on the committed tree, the vocabulary gate (the word that
      means "to start" with l-a-u-n-c-h absent) at 0, `npx --no-install
      openspec validate fix-usage-view-instance-plane --strict` valid;
      the ledger's `TWO REAL REDS` paragraph gets one line naming the
      change landed and the reading's outcome. ORACLE: the commit's
      file list equals the zones' union; the committed tree re-checked.
