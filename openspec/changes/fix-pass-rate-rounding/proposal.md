# A pass rate never reads greener than the truth

## Why

The owner's ruling 13 (Opus's recommendation, taken), verbatim: "The next UX
change. Show 100% only when every test passed. The report's own donut already
rounds down (99.6%), so two screens can disagree about the same run. A false
green is the worst wrong number."

The master's order for it, verbatim: "\"100%\" only when every test passed,
\"0%\" only when none did".

`passRatePct` rounds to the nearest whole number, so 996 passed tests of 1,000
read "100%" on the project card, its ring and curve, the space's page, the
projects table, the test runs lists and the cases overview, beside a report
donut that reads "99.6%". The case page's requirements tab rounds for itself:
199 passing cases of 200 read "100% passing under this requirement". The dashboards' "pass rate" tile and columns round to
one decimal the same way: 9,999 of 10,000 reads "100.0%".

## What Changes

1. A whole-number pass rate is the largest whole number not above the true rate:
   "99%" for 996 of 1,000, "100%" only when every test passed. One helper,
   every surface through it.
2. The dashboards' pass rate keeps its one decimal and rounds down too.
3. The report's donut is unchanged.

"0%" (design, R1): rounding down prints "0%" when fewer than one test in a
hundred passed, so "0%" does not promise that none did. The order's worked
example asks for exactly that ("4 of 1,000: \"0%\" is TRUE (floor)"), while its
headline says "\"0%\" only when none did". Both cannot hold in whole numbers.
The master ruled on 2026-12-25: the plain floor, for "0%" too.

## Capabilities

Modified: `web-ui-shell`, "A pass rate names the run it comes from" (derived,
one declared span). Added to `web-ui-shell`: "A printed pass rate never reads
greener than the truth".

## Impact

- `web/`: four source files (`lib/format.ts`, `lib/dashboardCharts.ts`,
  `components/TestRunTable.vue`, `components/cases/CaseRequirementsTab.vue`). One sentence in the dashboards guide and one
  in the test runs guide. No API, server, CLI or database change.

## The small class's entry list (A20)

- At most ten files outside `openspec/`, tests counted: the list is in
  `tasks.md`, "The files".
- No migration: none.
- No new or changed route, response field, permission or storage format: none;
  the change is arithmetic in the browser over fields already served.
- No security surface: none.
- No new screen or control: none.
- The acceptance fits one page: `design.md`, section 3.

## Not in this change

- The terminal UI's KPI tile prints the same ratio with `%.1f`
  (`internal/tui/render.go`), so 9,999 of 10,000 reads "100.0%" there.
- Shares that are not a pass rate (a chart's "Share" column, its tooltips, the
  "New fail rate") still round to the nearest.
- The donut's own floor has a floating-point edge: 57 of 100 reads "56.99%".
