# Tasks

- [x] 1. THE RAIL GEOMETRY (red: the icon column's centerline == the
      rail's true center; one glyph size+stroke grid; one gap token;
      the bottom item anchored; the chevron inset) — capture evidence
      before/after at both rail states
      DELIVERED: --tor-nav-rail-w/glyph/slot/slot-inset/gap tokens
      (tokens.css); the slot [16..40] in BOTH states (measured: glyph
      center 28 expanded / 27.5 mini, one size 18 both —
      .journey/nav-before vs nav-after measure.json; the sweep PASS).
- [x] 2. THE LETTER FALLBACK: spaces without an icon show the first
      letter in the same box/grid ([A]); with an icon, the icon
      DELIVERED: components/nav/SpaceGlyph.vue (letter 500/base,
      icon img degrading to the letter on any load miss) — the rail
      trigger, every NSelect option row, the bottom bar's More sheet.
- [x] 3. THE SPACE ICON PIPELINE: the upload (svg/png accepted), the
      client-side crop, the downscale before storing, stored as a BLOB
      in the DB (the server seam: the blob storage route/model — reuse
      the blob plane; the icon served with the space's API shape);
      size-capped, sanitized (svg sanitized)
      DELIVERED: lib/spaceIcon.ts (crop → 128px png) +
      settings/SpaceIconEditor.vue (inline crop stage) + the server
      seam (00046 migration, blobledger spaces referrer w/ HashCol,
      PUT/DELETE /admin/spaces/{id}/icon, GET /api/v1/spaces/{id}/icon
      with the svg CSP pin + ETag, sanitizeSpaceIconSVG, caps 2MiB/
      128KiB/64KiB/512px; adversarial IT it_space_icons_test.go).
- [x] 4. THE SIZE STABILITY: opening/closing the rail changes no icon's
      size or position (the same grid both states); the Testorama
      wordmark left-aligned in the expanded state
      DELIVERED: one NAV_GLYPH (18) both states (navRailGeometry +
      ownerRound pins); the wordmark left-aligned on the grid
      (2026-11-16 ruling supersedes the 2026-11-09 centering; mini
      keeps the mark centered).
- [x] 5. THE PROJECT ICON: redesigned (the current one 'does not look
      good' — the impeccable pass picks; DESIGN.md tokens)
      DELIVERED: root cause measured — four vendored icons (folder
      incl.) ship NO viewBox, rendering CLIPPED at our sizes; TorIcon
      injects the 24-grid patch (ALLURE_VIEWBOX_PATCH). Contact-sheet
      + vision review confirmed the repaired folder reads best
      (concept-exact, allureIcons primary law); crumb root 13→14.
- [x] 6. THE IMPERECABLE PASS over the space and project selectors
      (load .agents/skills/impeccable/SKILL.md + DESIGN.md + PRODUCT.md;
      both states; both themes)
      DELIVERED: preflight gates run (context loader, product
      register); the selector trigger/options share the SpaceGlyph
      mark grammar; the mini mark-button centers on the rail's true
      centerline with a corner switcher chevron; the letter weight
      tuned 600→500 (vision round); the build stamp drops " UTC" (the
      220px rail clipped it); both themes captured (.journey/nav-after).
- [x] 7. B0R2-01: the bottom bar's five-item rule at compact (Milestones
      into More; labels full, never truncated) + the 360 capture proof
      DELIVERED: bottomTabs = four sections, Milestones leads the More
      sheet; measured 390 + 360 both themes: five items, zero truncated
      labels, scrollWidth fits (the sweep; bottomBar + shellNavOverhaul
      + badgesAndNav specs re-pinned).
- [x] 8. Gates: the nav specs; the sweep both themes; the copy laws
      DELIVERED: vitest green (nav/selector/spec suites incl. new
      navRailGeometry, spaceMarkLetter, spaceIconPipeline); the sweep
      SWEEP PASS (both themes × both rail states × 390/360, scrollWidth
      fits everywhere); eslint clean on every touched file; Go: icon IT
      + blobledger + auth + query green, stamp-lane inventory +
      openapi golden regenerated; grep -ri launch clean (no uses added).
