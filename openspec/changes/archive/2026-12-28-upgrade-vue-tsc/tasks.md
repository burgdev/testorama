# Tasks

## 1. The bump

- [x] 1.1 `vue-tsc` `^3.4.5` in `web/package.json`; the lockfile written by
      pnpm.
- [x] 1.2 The floor pin in `web/tests/typeCheckCache.spec.ts`; its mutants
      (`^3.4.2`, `^3.4.4`, `latest`) red.

## 2. The proof

- [x] 2.1 The full forced check on the bumped tree, under 2.6 GB with no
      cache (`measurements.md`, which also names the one run over it).
- [x] 2.2 The wrapper's pins green on 3.4.5.

## 3. Owed at the landing

- [x] 3.1 MOVED to the ledger item of this landing (it follows the push):
      the shared install refreshed.
- [x] 3.2 MOVED to the ledger item of this landing (it follows the push):
      then `scripts/web-types-seed.sh make` on the landed tree, in a clone
      linked to that install (not yet run on 3.4.5).
