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
   button is scrolled into the strip's view, and so is a keyboard-focused
   button (the fix round, UI review P1-1). The desktop rail is unchanged.
2. **The section gets a phone page's content width.** At ≤640, `.sg-main`
   drops its own inline padding, so a section is exactly as wide as a routed
   page's content (`.content`'s compact gutter is the page gutter): 366 px at
   a 390 viewport.
3. **The capture sees the whole section, at 390 and at desktop** (the SG-2
   fix, design D2). In `styleguide.vis.ts` each run fits the viewport
   height to the section before each shot, so the pane holds the section
   and the bar sits below it. No bottom padding is added (the shell
   already has it).
4. **Four preconditions pin the frame** in the 390 run before each shot
   (design D4): the section's width, the strip's one row, the active
   button's visibility, the whole section in the pane. The last also runs
   before each desktop shot.
5. **All 26 `styleguide-*-390-*` baselines and the 8 clipped desktop ones
   are re-taken once by the lane** on the fitted frame, and each image is
   read by eye against its section (design D5). The other 18 desktop
   baselines do not change.
6. **Docs:** the view's and the suite's header comments; one STYLEGUIDE.md
   line, folded verbatim by the master (A8; text in tasks 4.2).
7. **The styleguide's own head fits the compact tier** (the fix round, UI
   review P1-2, folded in by the master; design D7): its rows wrap, the
   note takes its own line, no toggle's label breaks inside its pill.

**Ruled by the master (2026-12-07): folded into this change.** The same
pane clip cuts DESKTOP shots. Playwright scrolls the section's top to the
pane's top before the shot, so every image taller than the pane is cut at
exactly its height: 852 px at desktop (900 − the 48 px topbar), about
744 px at 390. Read off the fixtures and the pixels: TorSection (911)
loses History's second row, TorListRow (899) its passed link row,
TorDetailHeader (878) the end of its wrapping title, TorPaneHeader (856)
the Compare card's bottom edge. That is 8 desktop images; every other
desktop image is at most 705 px tall and whole. The fit (design D2) is
width-free and applies at both tiers; the zone grows by those 8 and the
re-take is 34.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `design-system`: ADDED one requirement: the styleguide's 390 frame
  measures the section at a phone page's width, whole at both tiers. **No
  design-system
  law (L1–L37) changes;** `designSystemLaw.spec.ts` is untouched.

## Impact

- Zones (the lane): `web/src/views/StyleguideView.vue`,
  `web/tests/visual/styleguide.vis.ts` (its capture recipe changes),
  `web/tests/visual/__screenshots__/styleguide.vis.ts-snapshots/*-390-*`
  (26 images) and the eight
  `styleguide-{TorSection,TorDetailHeader,TorListRow,TorPaneHeader}-{light,dark}-desktop-linux.png`.
- The master's fold at landing: one line in `web/STYLEGUIDE.md` (A8).
- Untouched: `App.vue` and the shell, every primitive, the section files,
  the other 18 desktop baselines, `ds-nav-flags.e2e.ts` (it runs at desktop and its
  `sg-nav-*` testids stay).
- Tiers: spec as a list (opus review, short); code GLM (routine); UI sonnet.
