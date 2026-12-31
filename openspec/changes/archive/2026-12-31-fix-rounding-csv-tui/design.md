# Design

## Rulings

**R1. One helper, `units.RateTenth(ratio)`.** It returns the percent of a ratio
(0 to 1) to one decimal, rounded down, without the "%" sign. The CSV passes
`Passed / Cases` from the counts; the tile passes the ratio the server served.
Neither formats a rate for itself. It lives in `internal/units`, which both
`internal/query` and `internal/tui` can import without pulling either into the
other.

**R2. No epsilon, unlike the web's `ratioPctTenth`.** The web adds 1e-9 before
rounding down. At the one-decimal scale no ratio of counts needs it: each exact
tenth `m / 1000` times 1000 is exactly `m` in float64, for every `m` from 0 to
1000 (pinned by a cell). So both rules print the same for every ratio of counts,
and the Go side carries no term that no test could red.

## Acceptance

| Cell | Pins | The mutant that reds it |
|---|---|---|
| Helper (`TestRateTenth`) | 1999/2000 and 9999/10000 "99.9", 1 "100.0", 0 "0.0", 0.57 "57.0" | the floor removed (nearest rounding) |
| Exact tenths (`TestRateTenthExactTenths`) | every `m / 1000` prints `m / 10` | a term subtracted before the floor |
| Matrix CSV (`TestRequirementMatrixCSVCoverageRoundsDown`) | 1,999 of 2,000 cases: the line reads `2000,1999,99.9`; 1,999 of 1,999: `100.0`; no cases: empty | `FormatFloat(pct, 'f', 1, 64)` back |
| Terminal tile (`TestDashKpiPassRateRoundsDown`) | 1999/2000 reads "99.9%", 1 reads "100.0%" | `Sprintf("%.1f%%", value*100)` back |

One existing cell pinned the nearest rounding and is re-pinned:
`TestDashboardsListAndBoard` serves 0.9375 and now reads "93.7%", not "93.8%".

No web file moves, so no UI review is owed by A18 for the browser. The terminal
tile is a screen a reader sees: its cell reads the rendered line.
