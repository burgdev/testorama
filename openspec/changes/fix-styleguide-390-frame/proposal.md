## Why

THE OWNER'S WORDS (2026-12-06, verbatim): "Do a full ui review afterwards.
I still see many issues."

The full UI review (`_work/briefs/full-ui-review-2026-12-07.md`, findings
SG-1 and SG-2, first wave C4) found that the styleguide's 390 visual gate
measures nothing real:

- **SG-1 (P1).** The 200 px `.sg-rail` never collapses. At a 390 viewport
  every section renders in a column 117 px wide; all 26 committed
  `styleguide-*-390-*` baselines are 117 px wide (measured). The clipped id
  tails in the `TorEntityIdCard` 390 baselines ("DFC- 9DFC39", the other
  four too) come from that column, not from `TorEntityId`.
- **SG-2 (P2).** The bottom bar paints over the lower part of each tall 390
  shot. The review read it as a fixed bar over a `.sg-main` scroller that
  lacks a bottom inset. **This spec corrects the mechanism** (design D2):
  the bar is the shell grid's own row, not a fixed overlay; `.content` is the
  one scroll pane and already carries the compact page padding. The element
  shot of a section taller than that pane extends past the pane's bottom, so
  it shows the bar row and then blank pixels where the pane clips the rest
  (read by eye in `styleguide-TorEntityIdCard-light-390-linux.png`: the bar
  at y≈745 of 1109, blank below). A bottom padding on `.sg-main` would not
  change that image.

## What Changes

1. **The rail becomes a top strip at the compact tier (≤640, L8).** At 640
   and below, the section buttons sit in one horizontally scrolling row
   above the section, and the main column takes the full width. The active
   button is scrolled into the strip's view. Desktop is unchanged.
2. **The section gets a phone page's content width.** At ≤640, `.sg-main`
   drops its own inline padding, so a section is exactly as wide as a routed
   page's content (`.content`'s compact gutter is the page gutter): 366 px at
   a 390 viewport.
3. **The 390 capture sees the whole section** (the SG-2 fix, design D2). In
   `styleguide.vis.ts` the 390 run fits the viewport height to the section
   before each shot, so the pane holds the section and the bar sits below
   it. No bottom padding is added (the shell already has it).
4. **Four preconditions pin the frame** in the 390 run before each shot
   (design D4): the section's width, the strip's one row, the active
   button's visibility, the whole section in the pane.
5. **All 26 `styleguide-*-390-*` baselines are re-taken once by the lane**
   on the fixed frame, and each image is read by eye against its section
   (design D5). No desktop baseline changes.
6. **Docs:** the view's and the suite's header comments; one STYLEGUIDE.md
   line, folded verbatim by the master (A8; text in tasks 4.2).

**Found, the master's to rule (not in this change's zone):** the same pane
clip cuts DESKTOP shots. By eye, `styleguide-TorSection-light-desktop`
loses its History card's lower part at about 850 px. By height, three more
are likely cut the same way: TorDetailHeader (878), TorListRow (899) and
TorPaneHeader (856), against a pane about 850 px tall. That is 8 desktop
images. The fit helper (D2) does not depend on the frame, so applying it to
desktop would re-take those 8. Fold into C4 (zone + 8 images) or route to a
later change.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `design-system`: ADDED one requirement: the styleguide's 390 frame
  measures the section at a phone page's width, whole. **No design-system
  law (L1–L37) changes;** `designSystemLaw.spec.ts` is untouched.

## Impact

- Zones (the lane): `web/src/views/StyleguideView.vue`,
  `web/tests/visual/styleguide.vis.ts` (its capture recipe changes),
  `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/*-390-*`
  (26 images).
- The master's fold at landing: one line in `web/STYLEGUIDE.md` (A8).
- Untouched: `App.vue` and the shell, every primitive, the section files,
  the desktop baselines, `ds-nav-flags.e2e.ts` (it runs at desktop and its
  `sg-nav-*` testids stay).
- Tiers: spec as a list (opus review, short); code GLM (routine); UI sonnet.
