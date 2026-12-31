# The matrix CSV and the terminal UI round a pass rate down

## Why

The owner's ruling 13 (Opus's recommendation, taken), as the decisions brief of
2026-12-25 carries it, verbatim: "**Recommendation: the next UX change. Show
\"100%\" only when every test passed.** The report's own donut already rounds
down (99.6%), so two screens can disagree about the same run. A false green is
the worst error this product can make."

The web was cured (`fix-pass-rate-rounding`). Its proposal listed the terminal
UI as not in that change. Two readers outside the web still round to the
nearest and print "100.0" for 1,999 of 2,000:

- the requirements matrix CSV, column `coverage_pct`
  (`Service.WriteRequirementMatrixCSV`): the share of a requirement's cases
  that pass, the same share the case page's requirements tab rounds down;
- the terminal UI's "pass rate" KPI tile (`Model.dashWidgetLines`).

## The rule, as it stands

`web-ui-shell`, "A printed pass rate never reads greener than the truth":
"Every pass rate the web UI prints SHALL be rounded down, never to the nearest,
so that it reads 100 only when every test passed." For a one-decimal surface:
"keep one decimal and SHALL round that decimal down: 1999 of 2000 reads
\"99.9%\", never \"100.0%\"."

## What Changes

Both readers print through one helper, `units.RateTenth`: one decimal, rounded
down. The CSV keeps its column, its one decimal and its empty cell for a
requirement with no cases. The tile keeps its "%" form.

## Capabilities

Added to `api-query`: "A CSV's pass rate is rounded down". Added to `tui`: "The
terminal's pass rate is rounded down".

## Impact

`internal/units`, `internal/query`, `internal/tui`, one sentence each in the
requirements guide and the terminal UI guide. No migration, route, response
field, permission or storage format changes; the JSON `coveragePct` is served
unrounded, as before.

## Not in this change

- The testruns, results and cases CSVs print counts and no rate.
- The command line prints counts for a run; its one percentage is a flaky share.
- Shares that are not a pass rate (the flaky share, a pattern's match share) are
  outside the rule.
- Numbers served as JSON or stored as a metric (`coveragePct`, the MCP
  `passRate`, `requirement_coverage_pct`) are values, not printed rates.

## The small class's entry list (A20)

- At most ten files outside `openspec/`, tests counted: nine, the list is in
  `tasks.md`, "The files".
- No migration: none.
- No new or changed route, response field, permission or storage format: none;
  the matrix's JSON keeps its unrounded `coveragePct` and the CSV keeps its
  column; only the printed decimal changes.
- No security surface: none.
- No new screen or control: none; an existing tile and an existing column
  print a different number.
- The acceptance fits one page: `design.md`, "Acceptance".
