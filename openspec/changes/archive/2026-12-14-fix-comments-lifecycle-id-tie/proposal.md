# Proposal: fix-comments-lifecycle-id-tie

<change type="fix-product" scope="query, comments, ordering, tests">Order same-millisecond case comments deterministically in creation order</change>

## Why

THE OWNER'S DIRECTIVE, verbatim:

> Fix the open issues first.

During the release train, `TestCaseCommentsLifecycleIT`
(`internal/server/it_case_collab_test.go`) failed intermittently on the
chronological-order assertion (passing 1 of 3 alone on a quiet box in
`tmb5-logs/gate-go-server-comments-alone.log` and failing in the server
battery), when two consecutive `POST .../comments` calls landed inside
the same unix millisecond and the chronological list returned the second
comment before the first.

**Measure first (tip `e2a88c8d`, clone `~/.tmp-ci/ccl-spec`, logs
`~/.tmp-ci/ccl-spec-logs/`)**:

- **Repro (`TestCaseCommentsLifecycleIT` alone, plain `go test` under
  `scripts/compile-slot.sh`, `GOFLAGS=-p=4 GOMAXPROCS=4`)**:
  - Under heavy release-train box load (`6.35`–`7.72`), two sequential
    HTTP `POST`s spanned `1`–`4 ms` and passed `100/100`
    (`probe-lifecycle-100.log`) and `200/200` (`probe-lifecycle-200.log`)
    with `0` same-millisecond ties.
  - At moderate load (`3.62`, `50` runs, `probe-lifecycle-50-b.log`),
    `TestCaseCommentsLifecycleIT` **failed `6/50` (`12.0%`)** with `11`
    same-millisecond pairs (`dt=0ms`, `22.0%`): **6/6** where
    `c2.id < c1.id` inverted and failed (`100%`), while **5/5** where
    `c1.id < c2.id` passed by luck (`100%`), and `39/39` with
    `dt >= 1ms` passed. Sample failed pair:
    `c1=(id=e685e0114c0e9aef0db602a00b755052, ts=1797201559190)` then
    `c2=(id=8fd0f39f793aef1b845b98008b9dd49d, ts=1797201559190)` -> API
    returned `[second note (8fd0f39f...), first **note** (e685e011...)]`.
  - Direct `(*Service).CreateComment` + `(*Service).ListComments`
    100-comment sequential burst (`probe-tie.log`): **42/99** adjacent
    pairs shared `created_at` and **19/42 (`45.2%`)** inverted — every
    inversion matching `c2.id < c1.id` (`100%`).
  - `TestCaseCommentThreadsIT` (`30` runs, `probe-threads-30.log`)
    passed `30/30` only because three error-path probes sit between its
    two root inserts; it queries the exact same `ORDER BY`.
- **ID generator & ordering readers audited**:
  - `(*Service).CreateComment` (`internal/query/collab.go`) stamps
    `created_at` via `nowMsCollab` (`time.Now().UnixMilli()`) and mints
    `id` via `ids.New` (`internal/ids/ids.go` — 16 pure `crypto/rand`
    bytes as 32 lowercase hex chars, carrying neither a timestamp nor a
    sequence; NOT the test-only `ts%1000` + formatted-time helper shed
    from `TestPruneAudit` in `fix-runner-exposed-tests`).
  - `(*Service).ListComments` (`internal/query/collab.go`) is the SOLE
    comment-ordering reader across the repository: both its root query
    (`parent_id IS NULL`) and its reply query (`parent_id IN (...)`)
    order by `ORDER BY created_at <ASC|DESC>, id <ASC|DESC>` over index
    `ix_case_comments_case(case_id, created_at, id)`. All other
    `case_comments` readers (`getCommentRow`, `CreateComment` parent
    check, `CommentAttachmentRef`, `internal/query/fields.go` `comment`
    filter, `internal/blobledger/blobledger.go`) do point or set reads
    without ordering; `web/src/components/cases/CaseCommentsPanel.vue`
    preserves the server's order (`page.reverse()` on `order=desc`).
- **Ruling — PRODUCT**: `TestCaseCommentsLifecycleIT` never assumes an
  ID's text or shape; it asserts the product's chronological creation
  order. Because `CreateComment` pairs millisecond-granularity
  `created_at` with pure-random `ids.New()` while `ListComments`
  tie-breaks on `id`, the product's ordering of same-millisecond
  comments (roots and replies alike) is undefined (a ~50% coin flip).
  The product owes deterministic creation order — no sleep, no skip, no
  retry, and no widened deadline in tests.

## Owner Requirements Table

| # | Owner / dispatch ask (verbatim) | Absorption |
|---|---|---|
| 1 | `Fix the open issues first` | Fixes the live intermittent `TestCaseCommentsLifecycleIT` failure at its product root cause in `internal/query`. |
| 2 | Decide by measure: product ordering undefined vs test assuming ID shape; delta on comments requirement only if product law changes | Measured live (`6/50` HTTP fails, `19/42` direct burst inversions); ruled **PRODUCT**; adds `MODIFIED` delta on `openspec/specs/testruns/spec.md` (`### Requirement: Comments on test cases`) via rooted assembler (`0` lost words). |
| 3 | No skip, no widened deadline, no retry, no sleep | Enforced across all unit and integration tests; deterministic unit pins use a per-`Service` unexported clock hook (`commentNow`). |

## What Changes

- **Product (`internal/query/service.go`, `internal/query/collab.go`)**:
  - Replace `ids.New()` + bare `nowMsCollab()` in `CreateComment` with a
    mutex-serialized monotonic comment stamp (`(*Service).nextCommentStamp`)
    producing a 32-lowercase-hex ID (`48-bit ms || 48-bit per-service
    random nonce || 32-bit non-resetting sequence counter`, matching
    `ids.EventSequencer`'s 16-byte layout) paired with clamped
    non-decreasing `created_at` (no forward timestamp drift on
    single-service same-millisecond bursts).
  - Inside `CreateComment`'s write transaction, read the case's existing
    `(created_at, id)` tail via `ix_case_comments_case` (`WHERE case_id = ?
    AND project_id = ? AND org_id = ? ORDER BY created_at DESC, id DESC
    LIMIT 1`) and floor only that row past the tail when needed —
    preserving creation order across multiple service instances,
    restarts, or pre-existing random-hex rows without poisoning other
    cases or mutating schema/migrations.
- **Tests (`internal/query/collab_order_test.go`,
  `internal/server/it_case_collab_test.go`)**:
  - Add parallel-safe unit pins (P1–P4) covering same-millisecond roots
    and replies (per-level asc/desc ordering, truthful `created_at`, and
    `math.MaxUint32` sequence wrap), backward clock steps including a
    fresh empty-tail case, cross-instance / legacy-ID tail flooring,
    cross-case non-poisoning, and concurrent root-only creation under
    `-race` (enforced by Tier 2 `just check` as well as the focused lane
    run).
  - Retire the stale gap comment in `TestCaseCommentsLifecycleIT` and
    add an end-to-end HTTP rapid-burst root+reply per-level asc/desc
    wire pin (P5; `P1`/`M1a` is the load-independent deterministic
    killer of `ids.New`). Zero edits under `web/src/` (A18: code review
    alone, no UI review owed).
- **Spec delta (`openspec/changes/fix-comments-lifecycle-id-tie/specs/testruns/spec.md`)**:
  - Modifies `### Requirement: Comments on test cases` (`openspec/specs/testruns/spec.md`)
    with purely behavioural ordering law: deterministic creation order
    for same-millisecond comments, backward clock steps, cross-instance
    sequential writes, and pre-existing rows (roots and each root's
    replies oldest-first by default, each level reversed under
    `order=desc`), with truthful `created_at` on single-service bursts.

## Impact

- **Zone (4 files, disjoint; ZERO `web/src/` diff; ZERO schema migration)**:
  `internal/query/service.go`, `internal/query/collab.go`,
  `internal/query/collab_order_test.go` (new),
  `internal/server/it_case_collab_test.go`.
- **Compatibility**: Comment IDs remain opaque 32-lowercase-hex strings;
  existing `case_comments` rows, `ix_case_comments_case`, `ListComments`
  SQL, OpenAPI shapes, and UI code stay unchanged.
