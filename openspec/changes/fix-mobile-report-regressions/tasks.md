# Tasks

- [x] 1. The two filter toggles labeled (the discoverability hole)
- [x] 2. The status chips one height (the Σ inflation dead)
- [x] 3. Group/Sort as labeled dropdowns next to the filter (E1's ⋯-fold reverted per the owner)
- [x] 4. The filter input redesigned (the ring scoped; the icons aligned; the + shared edge)
- [x] 5. The chrome buttons ghost (the ⋯/Back/Overview/Flaky/Defect/Transition slabs die)
- [x] 6. Back/Overview smaller + the destination named + the animated collapse
- [x] 7. The steps' statuses as icons (the letters die)
- [x] 8. The scroll jitter root-caused (the fold animates; the dead zone dead)
- [~] 9. The gates + the evidence (before/after at 390 both themes + the video)

## Continuation lane (2026-11-25) — what landed, what is held

- Landed beyond the predecessor's WIP: the TorFilter unclosed `.torf-field`
  div (it broke every importer of the filter — 113 test files); the
  sidebar's `foldHeadCompact` prop gate restored (embeds keep their head);
  the fold's slide selectors (`.rp-fold-* .rp-pane-head`, never `>` —
  the head lives inside the aside; the slide never ran); task 7 (the
  TorStatusLetter swap retired in TreeNodeRow / CasesView /
  ComposedResultDetail — the status ICON is the glyph at every tier);
  TorSheet's Back/× ghost; W5-1 (TorCopyButton: the island roots are
  `display: contents`, the rules now bind the SVGs); W5-8 (the unstable
  chip capsule); W5-2/W7-2 (the dark watermark inverts); W6-1/W7-1 (the
  tokens.css root repair, pinned by tokensRootBlock.spec); AF-1
  (TorDialog `reading`: min(80dvh, 880px) + a scroll-shadow pair — the
  filter-help + keyboard-help dialogs); AF-2 (useTheme: an adopted store
  value is never echoed back as a pending write; themeBootFlipFlop.spec).
- HELD for the owner: W7-5 "broken = amber" contradicts DESIGN.md's
  decided v2 override (broken = reddish salmon, `#a23b38`/`#e68a80`) and
  needs the palette + contrast gates re-run — not flipped unilaterally.
- HELD: `TorStatusLetter` is now unreferenced by any host (kept: its
  styleguide section and ledger entries need the owner's approval to
  delete a primitive). AF-3 (the 820 rail) glanced only: the rail is the
  icon-only collapsed rail, the active highlight is icon-sized.
- Test debt that PREDATES this lane (HEAD 4c35d1a9: ~270 failing web
  tests in ~30 files — teleported popover/menu content that the specs
  still query inside the wrapper, e.g. groupingSettings, attachment*,
  reportDetailSheet) is untouched; this lane adds zero new failures.

## Follow-ups (BLOCKED, recorded above)
- P2-1: the 1440 report pane onto the compact Group/Sort pair
- P2-3: the first-row reclaim (header restructure)
- The quarter-arc donuts at 1440
- TorStatusLetter deletion (owner approval)
