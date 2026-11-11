# Tasks

- [x] 1. M1 tokens: light `--color-status-failed-text` ->
      `--palette-red-day-darken-5`, `--color-status-passed-text` ->
      `--palette-green-day-darken-6` in brand.css (+ mirrored in
      statusPalette.ts); measure >= 4.5 on primary/raised/canvas and
      on the composited `-bg-subtle` tint
- [x] 2. M1 seam: the tinted-chip rebinds in brand.css for Allure's
      Counter, StatusLabel (`--status-label-bg/-fg`), TreeStatusBar
      item (+ the 12px counter lift); re-copy into the embedded
      viewer's brand.css (the sync law)
- [x] 3. M1 ours: `.rp-badge` (detail-chrome.css), `.chipbadge`
      (RegistryLane), the defect state pill (DefectStatusGlyph) read
      the tinted grammar
- [x] 4. M2: the compact CounterBar counts gain status glyph prefixes
      (aria-hidden; the role=img summary keeps the name)
- [x] 5. M11: global `.n-base-selection:focus-visible` ring
      (--color-focus-ring, 2px offset) in App.vue's unscoped block
- [x] 6. M12: 24x24 hit areas - dtab-menu, defect hit-dot links,
      ph-pager-btn, cfb-clear (padding/positioning only)
- [x] 7. Minors 1-3: live-pill.on -> intent-primary-text;
      owner-none -> text-muted; passed label covered by task 1
- [x] 8. Gates: `just check`, `just lint`, report-family +
      defects-family vitest + full suite; re-run the sweep harness
      (lowContrast: [] / NOFOCUS: 0 on the fixed surfaces); parity
      screenshot pairs (light+dark, 1440)
