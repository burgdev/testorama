# The sonnet wave-2b findings (~20 sheets: every state/scale/hover + most focus + login/storage/run-switcher/filter-dialog)

## The cluster-4 candidates (clear findings)
- **W2b-1 P1**: the run-switcher popover renders OFF the left edge at
  390 (both themes; fine at 820/1440) — the breadcrumb-anchored
  popover never clamps to the viewport. Same anchor family as
  cluster-3's ghosts.
- **W2b-3 P1**: the case-detail tab strip collides at 390 (the "4"
  badge overprints "Test runs"; the labels overlap; Requirements
  clipped; no scroll cue).
- **W2b-5 P1**: the registry's status chips clip at 390 ("Muted" cut,
  glyphs overlapping) + the duplicated empty copy ("Nothing here
  yet…" then "One registry:…") + the illustration under the bottom bar.
- **W2b-6 P2**: the testruns-huge table clips columns (TRIAGE at 390,
  RUN TOT at 820) with no scroll cue — the W2-9 class extended.
- **W2b-10 P2**: theme-only break — the "Auto" pill's live dot is
  green in dark, BLANK in light (a gap left of the label); the same
  in the report/cases headers (a faint grey bullet).
- **W2b-9 P2**: the cases-huge count strip clips at the pane edge
  (1440); the wrap behavior.

## The harness findings (the sweep's own quality)
- **W2b-2**: the toast state captured NOTHING (no toast in either
  cell — the timing vs the toast lifetime).
- **W2b-4**: the cases-empty fixture CONTRADICTS the empty state
  (the count strip shows Σ 21 above "No cases yet") — the fixture or
  the strip is stale.
- **W2b-8**: the testruns-huge scale cell has exactly ONE run (no
  virtual-list behavior exercised; cases/defects do show 4k).
- **W2b-11**: every focus cell shows only the Skip-to-content link —
  the harness never tabs into the surfaces (no real focus evidence).
- **W2b-12**: the mid-load light capture (wave-2's class confirmed).

## The coverage note
The remaining base-*/open-* bulk (the report/testrun/defects
surfaces, the settings opens, the registry/sg opens) is NOT yet
reviewed — a future pass or the next audit cycle's waves.
