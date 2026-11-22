# Tasks

- [x] 1. The shell: SplitDivider reuse + pane behavior identical
- [x] 2. The overview empty-selection state (run-view language)
- [x] 3. The left list: occurrences in run-row anatomy
- [x] 4. The filter bar: report patterns, case fields
- [ ] 5. The opus UX review (screenshots vs the run view) + fixes
      (the review LANDED: P0-1..P0-4 + P1-1..P1-8 + the P2s fixed in
      the fix round — task stays OPEN until the fixed pairs pass the
      reviewer's demanded return round)
- [x] 6. Gates: vitest + parity screenshots desktop/mobile
      (the sonnet review's A2 finding: this was ticked with NO vitest
      over the new work — the fix round added the gate suite
      web/tests/caseShellParity.spec.ts (split bounds/keys/Home-End/
      release-persist, reset-forgets, overview-when-nothing-selected,
      'first N of M' + Total-badge/stepper agreement, failing rows
      selecting into the split, status-pill composition, the A1
      parens regression, P0-1/P1-4/P1-5) — 13 green)

## Fix round (both reviews, one pass)

- [x] A1. The RSQL bug: `current_status=in=…` multi-status wears its
      own parens (a bare list parses as top-level OR → 400 on 2+
      statuses); regression-pinned in caseShellParity.spec.ts
- [x] A2. The missing gate: the caseShellParity suite (above)
- [x] A3. The splitter drift: the split reads the pane-TRUE width
      (clientWidth at mount + ResizeObserver) via the shared
      useSplitWidth — never window.innerWidth forever
- [x] A4. The overview copy: the failing list sorts lastSeen desc
      itself, so "newest failures first" is true under any user order
- [x] A5. The filtered health ring: the `filtered` prop carries the
      "matching cases only" qualifier into ov-meta + the donut aria
- [x] P0-1. Half-width names: both .flex-spacer instances deleted —
      .crow-main owns the free space
- [x] P0-2. The inside-out donut: the SHARED StatusDonut (the run's
      ECharts pie 70/90% + center figure) extracted from
      RunOverviewView, worn by both overviews
- [x] P0-3. The split model is a copy: useSplitWidth(key) extracted,
      worn by the report, the cases view AND the defects registry
      (compare keeps its ratio model); localStorage-cleared re-shots
      of all four pairs under _work/case-parity/
- [x] P0-4. Unstyled buttons: the case actions (mute/unmute,
      hide/unhide, delete) live in the run's ⋮ header menu
      (ToolbarMore); .case-hide-btn is gone
- [x] P1-1. The status counts row wears the shared rp-sbtn/rp-badge
      family (detail-chrome.css) with nowrap at the phone tier
- [x] P1-2. The counts honesty: Total reads "N of M" while pages
      remain; the stepper's denominator is the same N
- [x] P1-3. The heavy header: the title at the run's rp-title token
      (tor-type-v1 scale), the counts on the meta line
- [x] P1-4. Filter controls: the pills wear the run's icon vocabulary
      (alert/bomb — never ×); grouping is the run's 'Flat ▾' select
      (Flat / By package)
- [x] P1-5. The right toolbar: ⤢ maximise + ⧉ in BOTH states
      (disabled over the overview, never an empty strip); the full-size
      dialog is the report's rp-fullsize anatomy
- [x] P1-6. The detail header/tabs: the status chip rides inline after
      the title; the SHARED PaneTabStrip (icon + sentence-case label +
      Counter badge — 'Test runs 1, Comments n') extracted from the
      report and worn by both
- [x] P1-7. The tree splits on the package path (the structured
      fullName beyond the label), never the label's own dots; leaves
      keep flat mode's label source (caseLabel)
- [x] P1-8. (the 390 sheet) the sheet-tier gutter; the sheet titled
      'Overview'
- [x] P2. Row tokens (the tor-type-v1 parity scale: 36px rows, 13px
      names, 11px mono subtitles), the .tor-row-on selection tint
      verified against base.css's shared law, '1 run' grammar already
      pluralized, the floating hint dropped, the Needs-attention card
      kept

## Fix round 2 (the UX re-check: 3 items + 1 P2; the 390 front-cut
demand was WITHDRAWN — the report's own phone tier cuts the same way)

- [x] R2-1. The 390 overview sheet gutter: the sheet-tier padding now
      wears the run's sheet payload tokens (ReportDetailBody
      .rp-overview: 16/20/24) AND the grid blowout is dead — the
      Needs-attention rows' long unwrappable names rode the buttons'
      intrinsic min-content through ul→li into the shared 1fr track
      (both cards blew to 412px at 390); .ov-card now carries the
      grid-item min-width:0 law, names ellipsize in place
- [x] R2-2. The desktop status row's tinted pills: the badges carry
      their status class (:class="s.key", the run's own markup) —
      detail-chrome.css's .rp-badge status variants reach, same counts
      same pills (verified computed-style-identical to the run's)
- [x] R2-3. The 390 evidence re-shot properly: BOTH 390 pairs now
      ours@390 vs run@390 (the old PAIR-390-nothing-selected compared
      cases@390 against run@desktop — not a pair; the run@390 shots
      predated the fix round), localStorage cleared, post-fix
      timestamps, in _work/case-parity/ (also fixed the shot script's
      outDir that silently wrote ~/.paseo/worktrees/_work/)
- [x] R2-P2. The desktop case rows' name↔mono-identity gap: one more
      step (.crow-main gap 1px→2px), verified uniform and un-collided
      on the re-shot desktop pair
