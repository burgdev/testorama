# Tasks: fix-micro-2026-12-25-blobledger-sql-param

Private clone on branch `fix-micro-2026-12-25-blobledger-sql-param` at
`49e7000e`; logs under `~/.tmp-ci/secglue-cure-logs/`; never commit (the
master lands by pathspec); the docs build is not run (the owner's word).

## 1. The red

- [x] 1.1 `just _sec-semgrep` on the base: RED, one blocking finding at
  `AnyCold`. EVIDENCE: `semgrep-base.log`.

## 2. The cure and its pins

- [x] 2.1 `anyColdScan`, a constant with `'cold'` written out.
- [x] 2.2 `TestAnyCold`, `TestAnyColdPostgres`,
  `TestAnyColdPlanPostgres`; the ledger package whole. EVIDENCE:
  `blobledger.log`.
- [x] 2.3 The `TestCold` cells of `internal/ops`. EVIDENCE:
  `ops-cold.log`.
- [x] 2.4 The mutants, each restored: the blobs arm `'hot'`, the pack arm
  `'hot'`, the bound form. EVIDENCE: `mutant-blobs-hot.log`,
  `mutant-packs-hot.log`, `mutant-bound.log`.
- [x] 2.5 `just _sec-semgrep` on the tip: zero findings. EVIDENCE:
  `semgrep-tip.log`.

## 3. The spec

- [x] 3.1 The `storage` delta: one added requirement.

## 4. The gates

- [x] 4.1 gofmt, `go vet`, the module-tidy pin, `openspec validate
  --strict`, the vocabulary check, the typos count, `dev lint`. EVIDENCE:
  `vet.log`, `tidy.log`, `validate.log`, `vocab.log`, `typos.log`,
  `lint.log`.
