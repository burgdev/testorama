# Tasks — fix-comments-lifecycle-id-tie

Section 0 records the spec lane's measures on tip `e2a88c8d` (clone
`~/.tmp-ci/ccl-spec`, logs `~/.tmp-ci/ccl-spec-logs/`). Sections 1 to 3
open ONLY after spec approval. Always export `TMPDIR="$HOME/.tmp-ci"`,
run heavy Go commands under `scripts/compile-slot.sh` with
`GOFLAGS=-p=4 GOMAXPROCS=4`, keep edits strictly inside the 4-file zone
map (zero edits under `web/src/`, zero migrations), and obey no skip,
no widened deadline, no retry, no sleep.

## 0. Measure & Spec (done on tip `e2a88c8d`)

- [x] 0.1 Reproduce `TestCaseCommentsLifecycleIT` alone and log IDs/order
      (`probe-lifecycle-100.log`: `100/100` PASS at load `6.35`, `dt`
      `1`–`4 ms`; `probe-lifecycle-200.log`: `200/200` PASS at load
      `7.72`, `dt` `1`–`3 ms`; `probe-lifecycle-50-b.log`: **`6/50` FAIL
      (`12.0%`) at load `3.62`** on `11` `dt=0ms` ties — `6/6` with
      `c2.id < c1.id` failed, `5/5` with `c1.id < c2.id` passed by luck;
      `probe-threads-30.log`: `30/30` PASS; `probe-tie.log` direct
      100-comment burst: `42/99` same-ms pairs, **`19/42` (`45.2%`)**
      inverted, `100%` matching `c2.id < c1.id`).
- [x] 0.2 Audit comment ID generator (`ids.New` in `internal/ids/ids.go`,
      called by `(*Service).CreateComment` in `internal/query/collab.go`)
      and every comment reader (`(*Service).ListComments` is the sole
      ordering reader; `ORDER BY created_at <dir>, id <dir>` on
      `ix_case_comments_case(case_id, created_at, id)`). Rule: **PRODUCT**.
- [x] 0.3 Assemble `specs/testruns/spec.md` delta via rooted
      `~/.tmp-ci/ccl-spec-logs/build-deltas.py` (`0` lost words,
      `--check --root` verified on fail and pass), validate strict,
      vocabulary, `./devtool typos`, and A4 (`design.md <= 60` lines,
      symbols not line numbers).

## 1. Product fix (`internal/query/service.go`, `internal/query/collab.go`)

- [x] 1.1 Add unexported comment-stamp fields (`commentMu`, `commentNonce`,
      `commentNonceReady`, `commentLastMs`, `commentSeq`, `commentNow`)
      to `query.Service` in `internal/query/service.go`.
- [x] 1.2 Implement `(*Service).nextCommentStamp` and `encodeCommentID`
      in `internal/query/collab.go` (`s.commentNow()` sampled inside
      `s.commentMu`; 48-bit clamped ms + 48-bit lazy `crypto/rand` nonce
      + non-resetting 32-bit sequence counter; wrap advances
      `commentLastMs`; per-case tail floor bumps only the row without
      mutating `commentLastMs`).
- [x] 1.3 Wire `(*Service).CreateComment` in `internal/query/collab.go`
      to read the case's existing `(created_at, id)` tail inside `tx`
      (`WHERE case_id = ? AND project_id = ? AND org_id = ? ORDER BY
      created_at DESC, id DESC LIMIT 1`), mint `(id, now)` via
      `nextCommentStamp`, and pass `now` to both `INSERT INTO
      case_comments` and `blobledger.Ref`.

## 2. Unit & integration pins (`internal/query/collab_order_test.go`, `internal/server/it_case_collab_test.go`)

- [x] 2.1 Add `internal/query/collab_order_test.go` implementing
      parallel-safe pins P1 (frozen-clock 20 roots + 10 replies, truthful
      `CreatedAt`, roots in creation order and each root's replies in
      creation order in `asc` with each level reversed in `desc` — not
      flat `reverse(asc)` — plus `commentSeq = math.MaxUint32` wrap
      check advancing `CreatedAt` to `T+1` with `seq == 1` and zero PK
      collision), P2 (backward clock steps on Case A plus a fresh Case B
      with empty DB tail at `T-50` keeping `CreatedAt == T`, isolating
      single-site `M2`), P3 (two `Service` instances with forced
      `s2.nonce < s1.nonce`, legacy `"ffff..."` row, far-future Case A
      isolation from Case C, and Case A + Case B both floored at
      `T_future` across a `T -> T+1` tick without PK collision), and P4
      (concurrent `K` root-only goroutines under `-race`, executed in
      both focused `-race` runs and Tier 2 `just check`).
- [x] 2.2 Update `TestCaseCommentsLifecycleIT` in
      `internal/server/it_case_collab_test.go` to retire the stale
      clock-gap comment and add P5 (rapid HTTP root + reply burst
      asserting per-level asc/desc wire order — roots reversed and each
      root's replies reversed under `order=desc`; zero sleep/retry/skip;
      `P1`/`M1a` is the load-independent deterministic killer of
      `ids.New`).

## 3. Mutation verification & lane gates

- [x] 3.1 Verify every named mutant (`M1a`, `M1b`, `M1c`, single-site
      `M2`, `M3a`, `M3b`, `M3c`, `M4` under `-race`) deterministically
      reds its pin in scratch edits and restore; note `M5` (reverted
      `ids.New` against real-clock HTTP P5) reds statistically on a
      quiet box and is load-dependent under load (`P1`/`M1a` is the
      deterministic killer).
- [x] 3.2 Run focused tests under `scripts/compile-slot.sh`:
      `go test -race -count=1 -run 'TestCaseComment|TestCollabComment' ./internal/query`
      (verifying P4/`M4` under `-race`, matching Tier 2 `just check`'s
      `-race` battery),
      `go test -count=50 -run '^TestCaseCommentsLifecycleIT$' ./internal/server`,
      `go test -race -count=1 -run '^TestCaseComment' ./internal/server`,
      `bash scripts/check-org-scope.sh`, `bash scripts/check-vocabulary.sh`,
      `./devtool typos`, and `dev lint` once at the end; confirm empty
      diff under `web/src/` and `internal/db/migrations/`.
