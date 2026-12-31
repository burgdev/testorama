# Design: fix-ci-journey-shards-and-cases-budget

## D1: one file outgrew a shard (R1)

Playwright deals whole files here (`fullyParallel: false`), by cell count.
`touch-floors.e2e.ts` holds 1251 cells (328 at `b6e62380`, 31.1 min); the
red run did 574 in 58.9 min of cells, 6.15 s each: about 128 min whole. No
shard COUNT splits a file, so 90 minutes alone would stay red. The deal at
seven: 489, 533, 525, 586, 1251, 0, 47 cells.

RULED: `mode: 'parallel'` on that one file. Under `--shard`, Playwright 1.66
cuts it into chunks of ceil(1251 / shards); unsharded, one worker still runs
it whole and in order. Not `fullyParallel` in the config: that would cut
every file, and other journeys build on earlier cells.

Estimated cell minutes of the slowest shard (CI's per-file times):

| shards | 7 | 8 | 9 |
|---|---|---|---|
| slowest | 55.1 | 48.3 | 42.8 |

RULED: eight (7 min off the wall clock for one more runner's setup, about 4
min), and the step bounded at 90 (R1): the slowest estimate is 54 percent of
it. Nine is the port's last digit, kept spare.

MEASURED: CI's eight shards, four at a time on one box, each on a fresh
server: all green, none failed. Shards 1 to 4: 30.9 min at most; 5 to 8
(all 1251 cells): 34.1, 43.5, 53.3, 50.1 min.

Runner minutes, the `journeys` jobs: 143.5 at `b6e62380`; 165.6 at
`c6014314` with 5/7 cut off and 6/7 empty; after, about 250 (216 of cells,
8 setups of about 4.3), 246 at seven. The rise is the train's cells.

## D2: 105 bytes over (R2)

The budget stays 450 KB (460,800 bytes). `b6e62380`: 460,693. `c6014314`:
460,905, of which `TorFilter` is +172 (the card's Remove, the hit bands):
features, with no import the train made eager.

RULED: the view stops asking for a script it does not need on a first visit.
`FilterHelpDialog` (1.44 KB gzipped) was imported by `TorFilter` and opens
on demand: it is a `latePart` now, mounted from the first open. After:
459,987 bytes (813 under), the eight budgets green.

- The held frame draws nothing: a dialog has no box in the page.
- A failed fetch draws `latePart`'s error and Retry in the filter's place
  (`web-performance`'s help cell); from the expanded dialog's Help it stands
  behind that dialog. After a Retry, closing the help leaves focus on the
  page: its opener, the Retry button, is gone.

Not taken: lazy `CaseDetailView` (25 KB), a product change older than the train.

## D3: a stale cell, not a flake

The shard that timed out is another runner, and P7's neighbours kept their
green times (the same cell: 5.5 s at `b6e62380`). `fix-touch-floors-rest`
R6 hides `.tok.named .tok-x` under `(pointer: coarse)`; the cell taps it on a
phone. Red again locally (30.2 s). The product follows the ruling; the cell
moves to the card's Remove, its assertions unchanged.
