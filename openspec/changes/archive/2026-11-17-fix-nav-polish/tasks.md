# Tasks

- [x] Capture the live demo (playwright, DPR1 + DPR2, both themes,
      both rail states, the top nav, the transition frames) and
      review the captures with vision before touching code
- [x] Diagnose the cut-offs: live-DOM viewBox audit of every icon in
      the shell (the `viewBox: undefined` override + the 16-grid
      patch mismatches)
- [x] Diagnose the mini rail: measured centerlines (logo 16, mark
      22.5, rows 27.5, expanded 28) and the mid-transition anchor
      flip
- [x] TorIcon: viewBox rides islandProps only when patched; patch
      map corrected to true grids (alert-circle, eye → 16)
- [x] App.vue: the one-line law — sidenav padding constant across
      states, mini rows anchor (never center-justify), narrow-tier
      block aligned to the same law
- [x] SpaceGlyph: the monogram tile (intent fill, control radius,
      600, optically centered — measured); mini chevron on a
      positioned wrapper with a lift-off ring
- [x] The selector's suffix chevron contrast (readable affordance)
- [x] Specs: the geometry grid rewritten against the real contracts
      (vnode-level viewBox assertions, patch-grid truths, source
      probes that assert the anchor law)
- [x] Gates: vitest run + eslint on touched files; BEFORE/AFTER
      captures (both states, both themes) with the cut-offs gone and
      the centerline pinned, reviewed with vision
