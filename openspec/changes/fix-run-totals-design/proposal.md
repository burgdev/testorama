# The run overview's totals: one line, real icons, the honest name

## Why (the owner, 2026-11-15, verbatim)

"The Counters design in the test run overview I dont like at all. It is
'wired' to have both lines, the icons are off .. How can this be better?
I also think the name counters is a bit wrong? Are there better names
for this?"

The diagnosis (the owner's screenshot): the panel renders a segmented
bar AND a pill row per group — two lines saying the same thing; the
pills carry raw unicode glyphs (a checkmark, an x, a bang, a dash) that
share no optical baseline, so the row looks ragged; and "Counters"
names the widget, not the information (the run's totals by outcome).

## What Changes

- ONE line per run: a single row of status chips (the app's SVG status
  glyphs, optically centered, + the count), the Allure-summary pattern;
  at most one slim shared proportion bar under the row if it earns its
  place in the design pass — never two lines per group
- The section name becomes "Run totals"
- The design pass runs under the impeccable skill + DESIGN.md +
  PRODUCT.md with the vendored awesome report as the parity oracle
  (screenshot pairs, ours vs awesome, same run)

## Capabilities

### ui-shell

- The run overview shows one line of status chips with real icons and
  the honest name.
