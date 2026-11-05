# Parallel remote-import fetching (the 23-minute import)

## Why

The user's LAN import crawled: 16,897 files in 23m17s (~12 files/s).
Root cause: internal/importfmt has ZERO concurrency — the server-side
directory walk fetches one file per HTTP round-trip. The preflight
estimate also undercounts (~757 vs 16.9k) so the progress denominator
lies. "The initial upload was much faster" because that one rode the
client lane (batched streams).

## What Changes

1. **Bounded concurrent fetch** in the directory-walk path: a worker
   pool (default 6 workers, env-tunable TESTORAMA_IMPORT_CONCURRENCY,
   capped 1-16), per-host polite (one origin at a time per import),
   ordered emission preserved (results stream in walk order — the
   journal/resume contract must not see interleaving), context-cancel
   drains cleanly. The zip/Range path is already fine.
2. **The estimate fix**: recursive count when the listing paginates
   (or sample-then-extrapolate with an honest ~ prefix); never a
   single-page undercount.
3. **Tests**: concurrency-correctness (emission order, cancel-mid-
   walk), the concurrency knob bounds, the estimate pagination case;
   a perf smoke proving >=5x on a local fixture of ~2k files.

## Tasks

- [ ] 1.1 The worker pool (order-preserving, cancel-safe, knob)
- [ ] 1.2 The estimate pagination/count fix
- [ ] 1.3 Tests + the perf smoke
- [ ] 1.4 Review (sonnet-5.5), fix round, commit, demo rebuild, archive
