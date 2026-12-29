# The landing's type check reuses the implementer's cache

A change in the small class (A20): one lane writes the spec and the code, one
review follows. Zero `web/src`, zero product Go, zero migrations, no CI
workflow change. No pixel and no interaction moves, so no UI review is owed
(A18).

## Why

The type check runs on a commit twice: the implementer checks it, then the
lander checks the merged tree in a fresh clone that has no cache, so
everything is checked again (about 75 s and 2.5 GB). THE OWNER's word of
2026-12-28, verbatim:

> Yes do the incremental check

## What Changes

- `web/scripts/type-check.mjs` records beside the caches what made them (the
  checker's versions, its entries in the installed lockfile, the TypeScript
  configurations) and refuses caches made by anything else, naming the
  difference; a full check runs. Every check ends with one verdict line:
  reused or full, its time, its peak memory.
- `scripts/web-types-seed.sh apply <clone> <from>` takes the caches from the
  implementer's clone, at the epoch like a seed's, and falls back to the seed
  when that clone has none. The seed carries the record.
- The lander runs that and then the incremental check, not a full one. The
  seed's `make` (by hand, once per train) stays the train's forced check.

## Impact

- Once: a cache or seed made before this change carries no record and is
  refused, so one check per clone is full; the next `make` renews the seed.
- A lane that edits a TypeScript configuration gets one full check.
- The lander's step 8a text changes (the master applies it).
