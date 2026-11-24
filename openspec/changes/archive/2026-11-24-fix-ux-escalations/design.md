# Design — the owner-greenlit E1-E3 (dispatch brief + the designer's shapes)

The binding inputs: the dispatch brief (the owner's explicit instructions,
carried verbatim into proposal.md), add-frontend-audit/RULINGS.md I4/I5
and S-C7's escalation note, DESIGN.md's tabs law + §2.4 compact grammar,
viewport.ts's tier law.

## E1 — Group + Sort fold into the ⋯ menu at ≤640

- The grouping row (the tree-head: group-by dropdown, level rail,
  head-tools sort trigger) and the flat list's sort row leave the
  toolbar at the compact tier: `fold-head-compact` on
  ResultsTreeSidebar (prop + tier gated, never a blanket CSS death —
  embeds like the compare view keep their head at every tier, pinned
  by the sweep's open-tree-group-by 390 cell landing on the compare
  route). Measured: the first tree row starts 9px under the status
  counts at 390 (was a 47px grouping row at 820, which is unchanged).
- The ⋯ menu carries them as NAMED DRILLS — `Group <current> ›` and
  `Sort <current> ›` — whose click swaps the panel to the option list
  (a Back row returns; a pick closes). One roving handler covers every
  page (it re-reads the live DOM). The sidebar stays the ONE owner of
  grouping state: the menu drives its exposed seam
  (groupingOptions/groupingLabel/pickGroup), never a lifted copy.
- RULING (the spec was silent on the ad-hoc custom-label editor): the
  compact Group page carries the fixed groupings + Flat and an honest
  note "Custom label needs a wider screen" (the D4 precedent — the
  editor stays the wide tier's dropdown affordance). Settings-defined
  label.* groupings remain pickable at every tier.
- Above 640 nothing renders differently (pinned: tree-group-by and
  report-order present, no drills in the menu).

## E2 — the board name once at 390

- The crumb: at compact the board tail (the dashboard selector) does
  not render and `crumbHasTail`'s board clause goes compact-aware, so
  no ellipsis folds either — the trail ends at the Dashboards section
  LINK (now the last segment at every tier on board routes). Wide is
  unchanged (four segments).
- RULING (the designer's I5 note said "the quick-access row keeps its
  role as the switcher"; the owner's spec wording says "the crumbs and
  the tab strip yield"): at compact ON A BOARD ROUTE the chip strip
  yields entirely — the row keeps only the More trigger, right-aligned
  where it always sat. The switcher role survives THROUGH More: its
  sheet carries every board, searchable (the overflow law's own limit
  — at 390 the measured strip fits ~1 chip; DESIGN.md's tabs law
  collapses overflow into More). Other children (manage) keep their
  chips — no h1 duplicates a board name there.

## E3 — the bars plot is ONE Tab stop

- The roving tabindex (the report's established pattern — TreeNodeRow's
  rovingKey, PaneTabStrip, the dashboard tab strip; chosen over
  aria-activedescendant per the brief's "the report's established
  pattern wins"): exactly one bar carries tabindex=0, every other -1;
  ←/→ wrap, Home/End jump, Enter/Space open (kept), a click moves the
  stop with the activation. Focus stays on the BARS, never the svg
  (S-C7's "never both"). Zero bars render nothing and take no rank.
- Evidence: unit (4-point plot, wrap/Home/End/picks) + a live 390
  keyboard probe (Tab lands on the one bar with its aria-label; the
  svg itself never tabbable).

## Evidence index (before/after, .review/screens/)

- BEFORE: smoke-9255f74c (full matrix base-{report,board,defects} ×
  {390,820,1440} × both themes, pre-change) + audit-2026112421090 (the
  designer's cited cells).
- AFTER: e1-report-after (base/open incl. open-report-menu at 390 with
  the drills), e2-board-after2 (post alignment fix), e3-defects-after
  (+ kb-e3-* keyboard shots).
- Known non-mine deltas in the pairs: the verdicts-chart axis clipping
  and the KPI sizing at 390 are the cluster-2 lane's in-flight
  dashboardCharts work (their zone); the report header's Back/meta/badge
  changes are landed cluster-1/2 ride-alongs.
