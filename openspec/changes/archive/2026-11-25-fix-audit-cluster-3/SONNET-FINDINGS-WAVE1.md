# The sonnet screenshot review — wave 1 findings (base-1 + open-1, read-only)

THE PROVENANCE CAVEAT: the composites were shot at HEAD 9255f74c
(the sweep landing) — clusters 1+2 landed AFTER. Every finding needs
re-verification against the current build before its fix specs
(the re-shoot lane owns this).

## open-1 (the overlays — the P0 class)
1. **P0** filter-dialog + filter-help + keyboard-help · 820/1440 ·
   both themes: the TorDialog body COLLAPSES (~70px tall — header +
   footer only; the input/body hidden). Fine at 390. (L16/L11)
2. **P0** hide-confirm-dialog · 820/1440: same collapse — a
   destructive confirm with the consequence clipped. (P1 by table,
   P0 by risk.)
3. **P0** bottombar-more-sheet + dashboard-more-sheet · 390 both
   themes: the sheet opens EMPTY (grab handle + title + ✕ only,
   ~56px). Unusable.
4. **P1** the sheet scrim dims in light but NOT in dark (the
   theme inconsistency).
5. **P1** dashboard-switcher · 390: the panel is trigger-sized
   (~148px, ratio 0.379) while 240px is free and 820/1440 show the
   full name.
6. **P1** cases-grouping popover · 820/1440: NOT under its trigger
   (~100px left, ~30px low) + a stray ghost box between.
7. **P1** history-key-picker · 1440: opens ~80px left, overlapping
   the sidebar labels (aligned at 820 — the expanded-rail case).
8. **P1** filter-help · 390: the examples column hard-clips (no
   ellipsis/wrap); the middle column wraps to 4 lines.

## base-1 (the surfaces)
9. **P1** the board's Verdicts-over-time tile: the chart collapses
   at tile size (rotated labels eat the height; the plot ~4px; the
   legend collides at 820/1440) — fine on the widget route.
10. **P1** board-edit · 820: x labels clipped at the tile's left
    edge; · 1440: the drag-handle title truncates to "P." while the
    icons stay full (mixed overflow).
11. **P1** base-cases: the fn: subtitles at 11px — the 12px floor
    (L13, manifest-corroborated); one row's leading-ellipsis while
    others don't truncate (mixed).
12. **P1** the pass-rate widget's 0.0% contrast in light (axe-flagged).
13. **P2s**: the orphaned Save at 820; the settings panel's unruly
    width; the triple-ellipsis title losing the page's identity; the
    widget header doubled; the rotated-and-clipped labels at 820.

## The next steps
- The RE-SHOOT at the current HEAD (the sweep + composite re-run) —
  re-verify each finding (some may be fixed by the clusters).
- Wave 2 (base-2, styleguide, open-2, misc) on the fresh run.
- The confirmed findings spec as cluster-3 through the pipeline.
