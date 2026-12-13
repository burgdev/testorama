# Design — fix-comments-lifecycle-id-tie

Measured on tip `e2a88c8d` (`~/.tmp-ci/ccl-spec-logs/`). Zero edits under
`web/src` (A18: code review alone) and zero migrations. Code cited by symbol
(A4); no skip, no widened deadline, no retry, no sleep.

## 1. Measure & Ruling

- `TestCaseCommentsLifecycleIT` (`internal/server/it_case_collab_test.go`):
  `0/100` (`load 6.35`, `dt` `1`–`4 ms`) and `0/200` (`load 7.72`, `dt`
  `1`–`3 ms`) fails under load; **`6/50` fails (`12.0%`, `load 3.62`)** on
  `11` `dt=0ms` ties (`6/6` `c2.id < c1.id` failed; `5/5` `c1.id < c2.id`
  passed by luck). Direct 100-post `CreateComment` + `ListComments` burst:
  `42/99` ties, **`19/42` (`45.2%`)** inverted (`100%` tracking `c2.id < c1.id`).
  Prior quiet `tmb5` run: `2/3` fails (`0.03 s`).
- Root cause & ruling (**PRODUCT**): `(*Service).CreateComment`
  (`internal/query/collab.go`) pairs `nowMsCollab` (`UnixMilli`) with random
  `ids.New` (`internal/ids/ids.go`, 16 `crypto/rand` bytes — NOT
  `TestPruneAudit`'s shed `ts%1000` helper). `(*Service).ListComments` is the
  sole ordering reader (roots and replies both `ORDER BY created_at <dir>, id
  <dir>` on `ix_case_comments_case(case_id, created_at, id)`). Same-ms order
  is therefore an undefined ~50% coin flip in the product.

## 2. Fix Shape (`internal/query/service.go`, `internal/query/collab.go`)

- Unexported `query.Service` fields: `commentMu sync.Mutex`, `commentNonce
  [6]byte`, `commentNonceReady bool`, `commentLastMs int64`, `commentSeq
  uint32`, `commentNow func() int64` (nil -> `nowMsCollab`).
- `(*Service).nextCommentStamp(hasPrev bool, prevCreatedAt int64, prevID string) (string, int64)`
  and `encodeCommentID(ms int64, nonce [6]byte, seq uint32) string` (clamps
  `ms < 0` to `0`; encodes `[48-bit ms][48-bit nonce][32-bit seq]` as 32
  lowercase hex via `binary.BigEndian.PutUint64`/`PutUint32` — `ids.EventSequencer`
  layout, zero narrowing shifts; scoped `//nolint:gosec` only if G115 flags `uint64(ms)`):
  1. Under `s.commentMu` (never held across DB I/O), lazily init `commentNonce`
     via `crypto/rand` (zero-value safe) and sample `s.commentNow()` **inside
     `s.commentMu`**. Clamp `now >= s.commentLastMs` (advancing `s.commentLastMs`
     when greater); increment `s.commentSeq++` **without resetting across ms
     ticks** (on wrap to `0`, bump `s.commentLastMs++`, `now = s.commentLastMs`,
     `s.commentSeq = 1`).
  2. Encode `id`. If `hasPrev`: clamp local `now >= prevCreatedAt` (re-encode);
     if `now == prevCreatedAt && id <= prevID`, set `now = prevCreatedAt + 1`
     (re-encode). Never mutate `s.commentLastMs` from `prevCreatedAt`.
- In `(*Service).CreateComment`, inside `tx` before `INSERT`, read the case
  tail via `ix_case_comments_case` (`SELECT created_at, id FROM case_comments
  WHERE case_id = ? AND project_id = ? AND org_id = ? ORDER BY created_at
  DESC, id DESC LIMIT 1`, `sql.ErrNoRows` -> `hasPrev=false`), call
  `nextCommentStamp`, and insert `(id, now)` (reusing `now` in `blobledger.Ref`).
  Single-service bursts keep truthful `created_at` (0 ms drift, unlike
  `AuditWriter.nextMs`); cross-instance sequential writes and legacy `"ffff..."`
  rows also sort strictly after the tail.

## 3. Acceptance — Pins & Named Mutants (Zone: 4 files)

| Pin | Behaviour verified (parallel-safe, zero sleeps) | Named mutant (must red the pin) |
|---|---|---|
| P1 | Frozen `commentNow = T`: 20 roots + 10 replies keep `CreatedAt == T`, strictly increasing 32-hex IDs, roots in creation order and each root's replies in creation order in `ListComments(asc)`, each level in exact reverse in `desc`; plus `commentSeq = math.MaxUint32` wrap check at `T` -> `CreatedAt == T+1`, `seq == 1`, strictly greater, zero PK collision | `M1a`: revert to `ids.New` + `nowMsCollab` (load-independent deterministic killer of `ids.New`); `M1b`: bump `created_at` by `+1` per same-ms call; `M1c`: drop wrap bump on `commentSeq == 0` |
| P2 | Backward `commentNow` (`T`, `T-50`, `T-100`) on Case A keeps `(CreatedAt, ID)` strictly increasing and asc/desc creation order; plus after Case A at `T` and stepping to `T-50`, fresh Case B (empty tail) keeps `CreatedAt == T` | `M2`: single-site drop of `now < s.commentLastMs` clamp (Case B reds at `T-50`, independent of `M3a`) |
| P3 | Two `Service`s at `T` (forced `s2.nonce < s1.nonce`) + legacy `(T, "ffff...")` row keep creation order; future Case A (`T_future`) does not poison Case C (`CreatedAt == T`); Case A & Case B both at `T_future` survive `T -> T+1` without PK collision | `M3a`: drop tail query/floor; `M3b`: set `s.commentLastMs` from `prevCreatedAt`; `M3c`: reset `s.commentSeq = 0` on ms tick |
| P4 | Concurrent `K` root goroutines on one `Service` at frozen `T` under `-race` (**runs under `-race` in Tier 2 `just check` and focused lane run**): zero errors, `K` distinct IDs, root-only asc/desc slices are exact mirrors | `M4`: remove `s.commentMu` locking (`-race` reds) |
| P5 | `TestCaseCommentsLifecycleIT` (`-count=50`, stale gap comment retired) + HTTP rapid-burst root/reply test pinning per-level asc/desc wire contract in `it_case_collab_test.go` | `P1`/`M1a` is the deterministic killer of `ids.New`; `M5` (revert to `ids.New`) reds P5 statistically on a quiet box (load-dependent under load, per `probe-tie.log`) |
