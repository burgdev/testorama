# fix-meta-tab — the parity + critic record (2026-11-17)

Pairs under `.parity/meta-tab/` (gitignored, regenerable via
`web/tests/journey/meta-tab-capture.mjs`): ours vs the vendored awesome
on the SAME runs — the fresh-live probe run (14 properties, zero
results) and the 16-result demo run (properties + results), light +
dark, 1440px.

## Oracle facts (the decisions' evidence)

- **The empty run**: `/testruns/{id}/report/awesome/` answers 404 for a
  resultless run — the oracle ships NO results-oriented surface for the
  upload-start state. Our report renders (ours beyond parity), so the
  panel opens on the one thing the run already carries: metadata.
- **The metadata anatomy** (a result detail's Labels section): quiet
  header (bold title + Counter island + right-edge chevron) over a
  `name → values` grid, muted ~13px keys, values as quiet chips,
  32px row rhythm, show-more at 8 (the wide-body limit).

## Round 1 findings (vision critic, ours vs oracle) and their fates

- **P1 keys wrapped mid-word** (`ci.duratio/n_ms`) — the shared
  MetadataSection's 2-column grid assumed the WIDE detail body; inside
  the ~430px pane panel the key sub-columns collapsed. FIXED: this
  mount pins the 1-column anatomy (the component's own ≤640px law).
- **P1 long values hard-clipped, no ellipsis** (`build.url`) — root
  cause in the SHARED component: `text-overflow: ellipsis` sat on the
  button while the text lived in the inner span (text-overflow applies
  only to an element's own inline content); the button's overflow
  clipped the span flush. FIXED in MetadataSection (the per-result
  Labels/Parameters surfaces inherit the fix); verified by pixel probe:
  the chip now ends `…ci-tes…`, title carries the full value.
- **P2 show-more below the fold** — 8 rows at the old ~36px rhythm
  overflowed the panel's 320px cap, hiding the toggle. FIXED: the
  mount's collapsed limit is 6 (the wide-body 8 stays the component
  default) + the rhythm tightened (below), the toggle now sits inside
  the fold (panel 280px < 319px cap, probe-verified).
- **P3 row rhythm ~36px vs the oracle's 32px** — the body line-height
  (1.45) on keys. FIXED in MetadataSection: keys take 1.25 → 32px rows
  (the measured per-section sweep's law).
- **NOT changed (deliberate)**: the chip border + quiet fill are the
  user-checked chip treatment (user round 17, opus round 3); the
  counter pill is Allure's own Counter component (its color IS the
  oracle's); keys stay `--color-text-secondary` (our restrained-token
  law, validated in earlier per-result parity rounds).

## Round 2 (final gate, both themes actually dark — the first dark
capture rode the wrong localStorage key, `theme` vs our
`testorama.theme`; the capture script now sets BOTH)

- **Gate verdict: PASS.** Header anatomy, quiet keys, chips, in-chip
  ellipsis, show-more, ~32.6px rhythm vs the oracle's ~32.0px, single
  key rail + single chip rail — all matched (the critic's scorecard).
- P2 "chip typeface looks mono" — dissolved on verification: the
  computed font is `"IBM Plex Sans", ui-sans-serif…` on both keys and
  chips (a letterform artifact in the critic's read, probe-verified).
- P3s accepted as-is (counter tint = Allure's Counter, chip border =
  the user-checked treatment, show-more margin off by ~5px).

## Out-of-lane observations (reported, not fixed — other lanes' zones)

- The empty run's tree area shows the raw server line
  `node "" matches no results under group_by:=suite…` (the query/tree
  layer — a sibling lane's zone).
- The right-pane overview's zero-result donut keeps the "passed" label
  over a gray ring with "—" (RunOverviewView — a separate surface).
- The Executor card (right pane) lists the same props as plain text
  without chips — one-home-per-datum is the recorded law there; noted
  for any future overview design pass.
