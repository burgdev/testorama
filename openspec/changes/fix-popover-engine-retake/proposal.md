# Fix the popover engine: the open that scrolls the document off-screen, the retake that hides its panel, the layer-root landing ruled, the single shift read, the spec's leaked viewport stubs

## Why

A16's batch (the owner's speed-up ruling, AGENTS.md A16 to A19): the
queue's head after the phone batch closed, FIVE ITEMS of one engine,
one spec, one lane, one code review and one UI review where pixels
move (A18). Every item was MEASURED FIRST on a build of the tip
`22754d2c` (the worktree's `design-testorama-allure-architecture`
when this lane cloned it): the justfile's web steps by hand with the
install left out, binary sha256 `af831a1936a62921`, bundle
`index-4jqMpQ_Z.js`, a private server on 8985 over a clean seed (the
demo seed and the journey seed), the record under
`~/.tmp-ci/ppr-spec-logs/` (`README.md` names every file and every
number of the design).

THE ITEMS, each verified against `openspec/FOLLOWUPS.md`'s ledger beats
(the spy leak queued, 2026-12-09; the retake, the beat of 2026-12-10
05:33; the layer-root focus returned, the phone batch's spec round 1,
2026-12-10; the description popover, the beat of 2026-12-11 where the
phone batch closed) or the phone batch's UI review records
(`_work/briefs/ui-review-fix-phone-tier-report-and-picker-defects.*.md`):

1. **THE DESCRIPTION POPOVER ON `/settings` OPENS OFF-SCREEN AT EVERY
   WIDTH UP TO 1024** (P1; the phone batch's UI review, round 2, R1:
   "the one return I would not let wait"). Measured on the tip, both
   themes: at 390 with touch the document scrolls 0 to 467 and the
   panel sits at [19.2, -335, 378, -246]; at 550 (386), 615 and 616
   (298), 640 (287), 820 (296) and 1024 (322) alike; at 1440 the
   document still scrolls 65 with the panel on screen. THE CAUSE, read
   at the call: the engine's focus fires on the UNPLACED panel (the
   follower's `v-placement` absent; the panel's rect at the call
   [0, 844, 359, 89]: the end of the body), as a plain `focus()` (no
   options), and the document scrolls across that one call. The same
   open on a section whose document does not scroll (Filters, Labels'
   six neighbours: range 0) opens on screen: the defect is the plain
   focus times a document that can scroll; General and Labels are the
   two sections whose document has a range (644 and 2581 px at 390), the
   other seven have none.
2. **THE RETAKE AFTER A HOST-BEGUN CLOSE HIDES THE PANEL** (P2; the
   ledger's 2026-11-28 finding and the milestone picker's spec round 3,
   design 7 (h): "by reading, unmeasured"). Measured: jsdom (the host
   sets `open` false, the trigger is clicked 30 ms into the fade): the
   panel unmounted, ONE layer alive, the host's `open` false, focus on
   `body`, no `update:open` from the retake; the trigger's next click
   opens nothing; the host's own `open` true shows the panel on the
   stale layer with no landing. Live, the runs list's grouping picker
   (a pick, the trigger re-clicked 2 to 4 ms later): 5 of 5 the same,
   `aria-expanded` false, Escape clearing the ghost. The two roads the
   tip already serves (a close the engine began: Escape; the trigger's
   own second click) measured green beside them.
3. **THE FOCUS LANDS ON THE LAYER ROOT ON A SHEET's OPEN** (returned by
   the phone batch, its design 4: "an engine question, not this
   batch's"). Measured at 390 with touch on the report's Defects sheet:
   after a tap AND after Enter on the row's open verb the focus rests
   on `[data-tor-layer]` (tabindex -1), one level above the frame that
   carries the arrows; ArrowRight and ArrowLeft are dead from the open
   (4 of 4 presses); after a tap into the body (the focus on
   `.tor-sheet-frame`) they step; from the Back verb they step. The
   registry's sheet at 820 and at 390 rests on the root alike. RULED
   (design 3): the stack's landing is its documented contract and
   stands; the owner's landing is owed by the owner; TorSheet is the
   one modal primitive that never lands, and ITS LANDING IS THIS
   BATCH's ITEM (the master's grant of 2026-12-11): the frame focused
   one tick after the open, while the focus still rests on the
   container; the landing emulated on the tip's build lands the frame
   on the report's sheet, the registry's and the nav's More menu, the
   arrows stepping with no tap into the body and the scroll unmoved.
4. **THE ENGINE's SINGLE `measureShift` READ** (the phone batch's code
   review, F3: "306 wide at 70 ms, 350 at 88 ms: read before the font
   lands") AND THE HOSTS' SHIFT AUDIT. The audit (the font held back
   1.5 s, five hosts, the box sampled per frame): the four fixed-width
   hosts (RunSwitcher 400, ResultDefectLinks 420, TorGroupByPicker
   480, MilestoneCombobox 350) read one width from the first placed
   frame through the font's landing (at 390: 374 with 68 px of shift,
   374 with 33, 374 with -97, 350 with -46; at 1440: 400, 420, 480,
   350, no shift); the one content-sized host
   (TorPageHeader's description popover) changes after the read (560.4
   wide and the trigger at 889 before the font, 506 and 824 after) and
   writes no shift at any tier (the follower's flip anchors it). NO
   LIVE HOST REDS TODAY: the hazard is the engine's. A card that grows
   after the read (a 700px block appended to the open description
   popover) ends at [824, 1550] with the document widened to 1550 at
   1440, [474, 1200] and 1200 at 1100, [-48, 678] at 820 and [-348,
   378] at 390 with the page unwidden: the read is single and the shift
   stays empty. A 14px growth at 390, within the room (measured on the
   tip's build, both themes): [19.2, 378] grown to [5.2, 378], the left
   edge 2.8px past the gutter.
   No host's own fix is returned: the audit returns none.
5. **THE TorPopover SPEC's SPY LEAK** (queued 2026-12-09 as
   `fix-tor-popover-spec-spy-leak`, P3). NOT already fixed: five bare
   `clientWidth` stubs (`vi.spyOn(document.documentElement, 'clientWidth',
   'get').mockReturnValue(390)`, the shiftIntoView cells) never
   restored. Measured: a cell appended after them reads 390; with the
   stub standing the engine's `isTabbable` finds NO tabbable in jsdom
   (the rect check turns on), so K5's "Tab from the trigger enters the
   panel" fails; the file under three shuffled seeds reds 13, 15 and 2
   cells (a fourth, the leak's cells last: 0); a file of its own reads
   0 (vitest isolates files). LIVE AND ORDER-DEPENDENT, and this
   batch's own cells land in that file: the law's fix rides first
   ("A cell restores what it stubs", test-strategy).

## What

- Item 1: the engine's own focus on its panel carries `preventScroll`
  at the open, at a pin and at a retake; K5's entry keeps the plain
  focus (a placed panel, the browser's own Tab semantics).
- Item 2: a retake after a close the HOST began reports `update:open`
  true once; after a close the ENGINE began it reports nothing (the
  host's `open` never left true).
- Item 3: the ruling (the two-step landing: the stack lands the
  container in the push, the owner lands its own on its tick), a law
  cell in `layers.spec.ts`, and TorSheet's landing: the frame focused
  one tick after the open (`preventScroll`, and only while the focus
  still rests on the container), the frame painting no ring like every
  landing element of the house; its unit cells, its journey cell.
- Item 4: the shift is read again whenever the card's box changes while
  the panel is open (its own size, or the follower's re-placement of
  the wrapper); the engine's own writes never re-trigger the read.
- Item 5: the five stubs restored in their own cells and the file's
  `afterEach` asserting the viewport stub gone.

## The zones

`web/src/components/ui/TorPopover.vue`, `web/src/components/ui/layers.ts`
(comments only: the ruling's sentence), `web/src/components/ui/TorSheet.vue`
(the landing; the master's grant), `web/styleguide/TorPopover.md`
(the engine's two rows), `web/tests/ui/TorPopover.spec.ts`,
`web/tests/ui/layers.spec.ts`, `web/tests/ui/torSheet.spec.ts`, one new
journey file `web/tests/journey/popover-engine.e2e.ts`. OUTSIDE:
TorDialog, TorPopover's hosts, every sheet's host (the report view,
DefectsView, CasesView, BottomBar, DashboardTabs), the picker files (the
picker batch's fix round owns them), FilterGroupsEditor, the Settings
view.

## The deltas owed

- `design-system` MODIFIED: "The popover keyboard contract" (K2's
  clause and one scenario), "Law L38, one popover engine" (the retake's
  report with its scenario; the shift's second read with its scenario).
- `web-ui-shell` MODIFIED: "Modal containment" (the two-step landing,
  its scenario, and the sheet's scenario): the layer stack's law lives
  there, not in design-system.
- `web-ui-settings`: no scenario of it names the description popover;
  none moves; no delta.
- `test-strategy`: the law item 5 cites stands; no delta.

## The returns (design 8)

The phone batch's journey pins that tap into the body before the
arrows (green and true after this change); the Settings General and
Labels sections' documents overflow (644 and 2581 px of range at 390;
queued by the master at the landing, no queue line existing today); the
four fixed-width hosts sound, recorded; the popover's root ring
measured and dismissed.
