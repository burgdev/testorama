# Tasks (fix-status-styles: badge parity with the awesome oracle)

## Phase 1: the token seam (shared surfaces first — the hot report zone waits)
- [x] 1. brand.css: bind the filled status grammar at the layer-2 seam —
      `--color-status-{failed,broken,passed,skipped,unknown}-bg` to the nearest
      AA-with-white step of Allure's own ramps (light: red-day-darken-4 /
      salmon #a23b38 / green-day-darken-5 / slate-day-darken-4 [critic round
      deepened from darken-3] / violet-day-darken-4; dark: red-night-darken-6 /
      #8f4a44 / green-night-darken-7 / gray-neutral-550 /
      purple-night-darken-7), every `-on-bg` to the tinted near-white
      `--tor-status-on-fill` (#f8fbfa); RETIRED the fix-status-contrast M1
      tinted-chip rebinds (superseded on these surfaces by the owner round);
      kept the 12px numeral floor
- [x] 2. StatusChip (the badge): filled capsule + white label, no-results
      stays neutral; base.css grammar swap
- [x] 3. CounterBar: severity-ordered clusters (failed, broken, passed,
      skipped, unknown — the package's own TreeStatusBar order) + the count
      runs as filled capsules with white numerals (compact: the status glyph
      inside the capsule; total never a pill)
- [x] 4. statusPalette.ts: documented the fill steps (the AA picks and their
      measured ratios); no behavior change
- [x] 5. specs: primitives.spec.ts order pin + intentTokenMigration ledger
      entries for the new pill selectors (`.cglyph.*` → `.pill.*`)

## Phase 2: the report tree (after a git-status re-check of the hot zone)
- [x] 6. TreeNodeRow active row: subtle lighter fill (8% white overlay) +
      thin 2px status-colored left accent (`--tor-row-accent`, homed in
      brand.css; the row's own status, worst-first for groups), text
      unchanged (the old ring + 600 weight retired with the M1 era)
- [x] 7. RunOverviewView verdict pill: the same filled grammar (both themes)
- [x] 8. leading status icons: the TreeItemIcon discs pick up the AA fill +
      white stroke through the seam (no fork) — verified by the vision critic
      ("same anatomy row-for-row", both themes)
- [x] 8b. detail-chrome.css `.rp-badge` (the summary-strip count badges —
      the shared chrome): filled grammar; TOTAL stays NEUTRAL with our
      surface-ramp recipe (the package's dark control-bg read green-teal —
      critic P1, folded)

## Phase 3: evidence + gates
- [x] 9. the contrast/a11y sweep harness (evidence/sweep/audit.mjs) against
      the scratch journey server (8891, never the 8670 demo): report tree +
      runs list + dashboards, light1440/dark1440/light375 — lowContrast: []
      on every route/variant (final run: capsule min 4.64 light / 4.88 dark,
      total 12.5/12.1); the probe parses rgb()/rgba()/hex, color(srgb) and
      oklab() computed colors; the sub-12px census is informational per
      RECORDED USER RULING 2 (carets/order numerals are auxiliary)
- [x] 10. screenshot pairs ours-vs-the-vendored-awesome (same run
      ci-nightly#1, both themes, 1440 + the 375 summary strip), before +
      after (.parity/pairs-before-fss, .parity/pairs-after-fss, composites
      in .parity/fss-critic — transient evidence per the parity law); vision
      critic rounds run on light/dark/selected pairs; P1 (Total neutral) and
      P2 (light skipped depth) folded and re-verified
- [x] 11. gates: pnpm vue-tsc -b green · full vitest run 1823/1827 with the
      4 stragglers classified (load timeouts that pass in isolation +
      reportBackgroundLoading polling-cadence proven PRE-EXISTING at HEAD
      via a pristine git-archive run) · token-lint green (72 refs + the new
      --tor-status-on-fill/--tor-row-accent homed) · vocabulary gate green ·
      spec delta (web-brand MODIFIED) + DESIGN.md status-dialect + radius
      notes
