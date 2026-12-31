# Tasks: fix-cold-read-503

The design states the behaviour; test mechanics are the implementer's (A4). Red
first: each server cell is run on the base and its log kept. Every mutant is an
edit that is run, logged red and restored to its sha256. Gates through the
devtool; `dev lint` once, at the end; never commit. The zones are in design,
section 6.

## 1. Lot 1: the answer

Lot 1 was implemented on the lane's tree over `7509d650` (2026-12-30;
the handoff `handoff-impl-fix-cold-read-503-lot1.md` under the master's
records): S1 to S7 red on the base and green at the tip, M1 to M13 and M19
red with restores, the pair shot on one recipe. The change stays open
through lot 2.

- [x] 1.1 S1 to S7 on the base, before the cure: S1, S3 and S4 red with the
  500, S2, S5 and S6 green; S7 red on its outage half, because the base has no
  cold storage line. The 500's bytes are recorded for the evidence pair.
- [x] 1.2 The writer's case, its order and its envelope (R1 to R4). S1, S2, S5,
  S6; M1, M2, M3, M8, M9, M10.
- [x] 1.3 The one line a minute (R5) and the caller who left (R2). S4, S7; M5,
  M6, M7, M19.
- [x] 1.4 The manual delete's two looks, the marker and the cold listing (R6).
  S3; M4, M4b.
- [x] 1.5 The API reference's sentence; `dev openapi`; the dated docs copy recut
  with it. A1; M11.
- [x] 1.6 The troubleshooting row: its symptom names
  `503 storage-cold-unavailable` in place of `500 internal`, and the server's
  log line while it runs beside the boot's. "Nothing is lost and nothing is
  flagged missing" stays.
- [x] 1.7 W1 and W2; M12, M13. Both are green on the base too, because no client
  code changes: their proof is the mutants.
- [x] 1.8 The evidence pair of lot 1 (design, section 5): both logs name their commit and each
  shot's sha256.

## 2. Lot 2: the two routes that fold (after lot 1 lands)

Lot 2 was implemented on the lane's tree over `feac5c43` (main with lot 1
landed; 2026-12-31; the handoff `handoff-impl-fix-cold-read-503-lot2.md` under
the master's records): L1, L2 and L4 red on the base with the two 404s and L3
green there, as designed; all four green at the tip; M14 to M18 (Go) and M12,
M13 and M20 (web) red with restores; the pair shot on one recipe (the W3 cell
on both builds) with the two API reference pages before and after.

- [x] 2.1 L1 and L2 on the base: red with the two 404s, their bytes recorded.
- [x] 2.2 The comment's file by cause (R9). L1 to L4; M14, M16, M17.
- [x] 2.3 The run file by cause (R9, R10). L1 to L4; M14 to M17.
- [x] 2.4 Both descriptions in the API reference; `dev openapi`; the dated docs
  copy. A2; M18.
- [x] 2.5 W3 (M12, M13, M20) and the evidence pair of lot 2. W3 is green on the
  base; its proof is the mutants.

## 3. The gates, each lot

- [ ] 3.1 The focused Go cells: `TestCold`, `TestAttachmentReadCause`,
  `TestTheErrorWriterClassifiesTheStorageVerdicts`, `OpenAPI`; for lot 2 also
  the run file, comment and `TestPin` families it touches.
- [ ] 3.2 `dev build`; `dev web types`; the touched spec file; the journey cell.
- [ ] 3.3 `openspec validate fix-cold-read-503 --strict`;
  `bash scripts/check-vocabulary.sh`; `dev typos`;
  `bash scripts/token-lint.sh` and the law specs by file (`web/` is touched).
- [ ] 3.4 `git diff --stat -- web/src` is empty, quoted in the handoff.
- [ ] 3.5 `dev lint`, once.
