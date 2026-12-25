# Design: a pass rate never reads greener than the truth

## 1. Rulings

**R1. Rounded down, never to the nearest.** The whole-number rate is
`floor(passed × 100 / total)`: the largest whole number not above the truth.
"100%" therefore means every test passed. "0%" means fewer than one in a
hundred passed: 0 of 1,000 and 4 of 1,000 both read "0%". WHY: "1%" for 0.4%
would be greener than the truth, and "<1%" is a new form that no surface has a
width or a sort rule for. The division is made after the multiplication, on
integers: `floor(passed / total × 100)` reads 28% for 29 of 100.

**R2. The report's donut keeps its decimals** (`formatPassShare`, Allure's own
rule, two decimals rounded down: "99.6%"); **the whole-number surfaces floor.**
The two now agree in direction: a ring reads "99" where the donut reads
"99.6%".

**R3. One helper per form, all in `lib/format`.** `passRatePct(counters)` is the
pass rate from counts. `ratioPct(ratio)` is the same rule for a ratio the server
computed (the test runs table's group rows, `successRatio`).
`ratioPctTenth(ratio)` keeps one decimal for the dashboards. A ratio is a binary
fraction (0.29 × 100 is 28.999999999999996), so both ratio forms add 1e-9 before
rounding down, as the Go synthesizer's donut math does at its own scale (1e-7 on
ten-thousandths, `reports/synthesize.go`);
a ratio short of 1 by one test in ten million still reads below 100.

**R4. The dashboards' pass rate keeps one decimal and rounds down**: the "pass
rate" tile and the "Pass rate" column of a widget's table form. WHY they are in:
the ruling names "100%", and "100.0%" over a failed test is the same false green.
The master ruled them in on 2026-12-25. WHY one decimal stays: the KPI
requirement rules it. The "New fail rate" and
"Share" columns and the chart tooltips are not pass rates and do not move.

## 2. Surface by surface

| Surface | Reads | 996 of 1,000 |
|---|---|---|
| Sentence: project card foot, phone row, space member row, space's own line | `rateSentence` → `passRatePct` | "Latest run 99% (1,000 tests)" |
| Ring: number, arc, accessible name | `passRatePct` | "99" |
| Curve: points and accessible name | `passRatePct` | "latest 99%" |
| Projects table, "Latest pass rate" | `passRatePct` | "99%" |
| Test runs: table column, phone row, grouped rows and group headers | `passRatePct`, `groupRatePct` | "99%" |
| Test runs table's server-ratio group rows | `ratioPct` | "99%" |
| Cases overview, the donut's accessible sentence | `passRatePct` | "99%" |
| Case page, requirements tab: "… passing under this requirement" | `passRatePct` | "99%" |
| Dashboards: "pass rate" tile, "Pass rate" column | `ratioPctTenth` | "99.6%" |
| Report donut | `formatPassShare` | "99.6%", unchanged |

Compare's pane prints no pass rate.

## 3. Acceptance

| Cell | Pins | The mutant that reds it |
|---|---|---|
| Helper | 996/1,000 "99"; 1,000/1,000 "100"; 1,999/2,000 "99"; 0/1,000 "0"; 4/1,000 "0"; 29/100 "29"; 0 tests, no rate | nearest rounding back ("100" for a failed run); the ratio floored before the multiplication ("0" for a run that passed) |
| Ratio forms | 0.29 "29", 0.996 "99", 1 "100"; one decimal: 0.9999 "99.9", 1999/2000 "99.9", 1 "100.0", 0.57 "57.0" | the floor removed; the 1e-9 removed |
| Projects page | ring "99", its name, the curve's name, the card's foot, the table's cell | a surface computing its own rounding |
| Space page | the member row and the header's line read "99%" | the same |
| Test runs table | the flat cell and a server-ratio group row | the group row's `Math.round` back |
| Case page, requirements tab | 199 of 200 cases read "99%", 200 of 200 "100%", no cases no rate | `Math.round(r.coveragePct)` back |
| Dashboards | the tile and the table's cell read "99.9%" for 1999/2000 | `toFixed(1)` of the raw ratio back |
| Journey, 1440 and 390 | a real run of 996 passed and 4 failed: card, phone row, space | the floor removed |

## 4. Evidence (A18, the cheap form)

The project card (the phone row at 390) and the space's page, at 1440 and 390,
shot by the journey cells of `web/tests/journey/false-facts.e2e.ts` before (the
base, `33df2864`) and after.

## 5. The declared span

The delta of "A pass rate names the run it comes from" is derived from the main
spec by `build-deltas.py` (in the lane's logs); it is carried whole, with one
span: ONE scenario appended, "A run with a few failures in a thousand". No word
of the requirement or of its scenarios is replaced.
