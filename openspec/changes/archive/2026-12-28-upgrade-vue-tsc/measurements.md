# Measurements: vue-tsc 3.4.5 (2026-12-28)

GB is `/usr/bin/time -v`'s kbytes over a million. All checks below are green
unless a planted error says otherwise. Loads are the one-minute load before
the run.

## The four measurements, with 3.4.4 and 3.4.2 beside them

| Measurement | 3.4.5 | 3.4.4 (the build-time record) | 3.4.2 |
|---|---|---|---|
| clean full check, peak | 2.53 to 2.56 GB (one run 2.85, below) | 2.60 to 2.62 GB | 3.51 to 3.53 GB today |
| five planted errors, old mtime kept | 5 of 5 found, 1.95 to 2.18 GB | 2.59 to 2.76 GB | 2.47 to 3.30 GB (record) |
| the wrapper's pins | 27 of 27; 28 of 28 with the floor pin | | |
| seeded clone: first, second, one planted error | 23.72 s at load 4.4, 0.73 s, red | no seeded first check recorded | 18.61 s at load 4.8, 0.44 s, red (record) |

The planted errors and the seeded clone were measured on `main` `2e99926e`
and not repeated on `b90c7bfe`. The seed for them was packed by hand (`make`
refuses a changed `web/`).

## Every forced full check of 3.4.5

All through `node scripts/type-check.mjs --force`, except the first two
(`vue-tsc -b --force`).

| Tree | Cache in the clone before the run | Load | Wall | Peak kbytes |
|---|---|---|---|---|
| `2e99926e` | not recorded | 6.5 | 1:56.71 | 2,530,796 |
| `2e99926e` | not recorded | 6.7 | 1:48.83 | 2,550,876 |
| `2e99926e` | not recorded | 6.1 | 1:57.91 | 2,528,124 |
| `2e99926e` | not recorded | 4.5 | 1:15.25 | 2,531,124 |
| `b90c7bfe` | left by the morning's 3.4.2 control (by its handoff) | 1.6 | 1:16.78 | **2,847,636** |
| `b90c7bfe` | 3.4.5's | 2.7 | 1:15.25 | 2,561,516 |
| `b90c7bfe` | 3.4.5's | 2.7 | 1:13.96 | 2,538,932 |
| `b90c7bfe` | none | 2.4 | 1:14.40 | 2,556,668 |
| `b90c7bfe` | none | 3.2 | 1:14.64 | 2,530,148 |
| `b90c7bfe` | 3.4.2's, of `b90c7bfe` | 2.5 | 1:14.16 | 2,558,788 |
| `b90c7bfe` | 3.4.2's, of `2e99926e` | 3.6 | 1:13.79 | 2,539,468 |

**The run over the bar is not explained.** The last row rebuilds its likely
starting state (an older tree's 3.4.2 cache) and read 2.54 GB, but did not
reproduce its file traffic: the run over the bar read 93,760 blocks and wrote
2,864, the rebuilt one read 8 and wrote 5,528.

## 3.4.2 on the same day

| Tree | Cache before | Wall | Peak kbytes |
|---|---|---|---|
| `2e99926e` | not recorded | 1:54.57 | 3,520,416 |
| `b90c7bfe` | none | 1:17.25 | 3,510,196 |
| `2e99926e` | none | 1:21.71 | 3,525,568 |
