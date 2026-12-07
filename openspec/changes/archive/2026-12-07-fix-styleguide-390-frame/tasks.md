## 1. The frame (`web/src/views/StyleguideView.vue`)

- [x] 1.1 At `@media (max-width: 640px)`, stack `.sg-body` and make
      `.sg-rail` a one-row strip that scrolls sideways and never wraps, with
      a bottom border, block padding that hosts the `.tor-hit` inset and no
      inline padding (the first button aligns with the section's edge)
      (design D1).
- [x] 1.2 Give every rail button `.tor-hit` and `.tor-ring-inset` (all
      tiers), with no shrink and no label wrap at ≤640.
- [x] 1.3 Scroll the active button into the strip's view on mount, on each
      `openId` change and once the fonts are ready (`block: 'nearest',
      inline: 'nearest'`).
- [x] 1.4 At ≤640, set `.sg-main`'s padding to `--tor-space-3` block and 0
      inline, and drop `.sg-390 .sg-main`'s cap and rule there (design D3).
- [x] 1.5 Update the header comment: the compact tier's strip, and the
      width rule with its why.

## 2. The capture recipe and the pins (`web/tests/visual/styleguide.vis.ts`)

- [x] 2.1 In both passes, for each section: reset to the pass's viewport
      (390×844, 1440×900), `prepare`, read `.content`'s overflow, and fit
      the viewport height to it (design D2).
- [x] 2.2 Before each 390 shot, assert P1 width, P2 whole, P3 one row and
      P4 active seen; before each desktop shot, P2 (design D4).
- [x] 2.3 Update the header comment to record the fit and the four
      preconditions in both passes.
- [x] 2.4 Mutation proof in the report: each of the D4 mutants, one
      `dev visual` run each (the recipe takes no file filter), reds its pin
      (P1 with both of its mutants).

## 3. The re-take (the lane, once; design D5)

- [x] 3.1 Run `dev visual update` once. Keep the 34 images (the 26
      `styleguide-*-390-*` and the eight desktop ones design D4 names) and
      restore every other changed image, listing each by name as found
      drift. A changed desktop styleguide image other than those eight is
      a leak to fix.
- [x] 3.2 Run `dev visual` once and expect it green.
- [x] 3.3 The eye read: one line per image (the D5 format). All 26 390
      images are 366 px wide, whole, with no bar, and the card's ids are
      whole; the 8 desktop images are 924 px wide and whole. Any
      difference that is not the frame's stops that image and is named.
- [x] 3.4 `dev check` and the lane's single `dev lint` at the end.

## 4. Landing (the master)

- [x] 4.1 The code review (GLM) and the UI review (sonnet) in parallel
      (A10). The UI review repeats the eye read on the 34 images against
      the old ones.
- [x] 4.2 The A8 fold in `web/STYLEGUIDE.md`, after the sentence ending
      "(unlinked, noindex — owner call 11.2).", appended verbatim:
      " At the compact tier its section rail becomes a one-row top strip, so
      a 390 viewport shows each section at a phone page's content width;
      the visual suite fits the viewport height to each section before its
      shot, at 390 and at desktop, so its baselines show the whole section."
