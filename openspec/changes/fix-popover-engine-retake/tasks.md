# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". THE BATCH LAW (A16 to A19): ONE lane implements the
five items as ONE batch over one zone map (design 7), each item keeping its
own pins and its own named mutants; the spec is reviewed before any
implementation (round 1 on GLM-5.4 by A19); the code review and the UI
review run in parallel on ONE commit (A10); a fix-first verdict gets one
fix round to the same implementer (A7); implementers never commit: the
master lands by strict pathspec and re-checks the committed tree (A17). An
item that outgrows its brief STOPS at the point of noticing and returns to
the master with its count; never widen a zone on your own call. Commands go
through the devtool, never raw `npm` or `pnpm`; never an install through
the symlinked `web/node_modules`; build the web by the recipe's own steps
by hand when a server of your own is needed; `dev lint` ONCE, at the end.
Symbols, not line numbers (A4); the test mechanics are the implementer's.
THE ORDER: item 5 first (the file every other unit cell lands in), then
item 1 (a P1 live on the phone), then 2, 3 and 4 (the sections'
numbering). Every pin is written
FIRST and read RED on the tip where design 5 says red.

## 0. The spec lane (done before this spec's review)

- [x] 0.1 Measured on the tip `22754d2c` (binary sha256 `af831a1936a62921`,
      port 8985, a clean seed): every number of design 1 to 5 under
      `~/.tmp-ci/ppr-spec-logs/` (`README.md` names every file).
- [x] 0.2 Item 1's cause read at the call (the unplaced panel, the plain
      focus, the microtask order against vueuc's own `nextTick`); the
      option ruled over a deferred focus.
- [x] 0.3 Item 2 measured on both roads (jsdom and live, five trials); the
      report ruled CONDITIONAL (a host-begun close alone).
- [x] 0.4 Item 3 RULED (the two-step landing; the owner's finding); the
      root's ring measured and dismissed; TorSheet's landing measured
      red in jsdom (the root holds focus, a keydown on it unheard) and
      emulated live (the frame; the arrows step; the scroll unmoved;
      no ring pixel) and TAKEN AS THIS BATCH's ITEM by the master's
      grant of 2026-12-11.
- [x] 0.5 Item 4's audit taken on all five hosts with the font held; no
      host's fix returned; the growth's red taken at four tiers.
- [x] 0.6 Item 5 measured: not already fixed, live and order-dependent
      (three shuffled seeds: 13, 15 and 2 reds).
- [x] 0.7 The deltas cut through the assembler from the current main spec
      (`build-deltas.py`): three MODIFIED blocks, 0 words lost.

## 1. Item 5: the spec file's hygiene (test-strategy's standing law)

- [ ] 1.1 In `web/tests/ui/TorPopover.spec.ts`: the five `clientWidth`
      stubs of the shiftIntoView cells restored in their own cells (the
      stub held, restored in a `finally`), and the file's `afterEach`
      asserting the viewport stub is gone after every cell (the law's
      hook clause: a leaked stub reds at its own cell in every order).
- [ ] 1.2 Run: the file whole green; three shuffled seeds green (the
      lane's own check, logged); the probe cells of the measure (a
      scratch copy, never committed) green.

## 2. Item 1: the open's focus never scrolls the document

- [ ] 2.1 Write P1 (the dispatch at the three sites) and P2 (K5's plain
      focus); read P1 RED on the tip (the calls carry no argument).
- [ ] 2.2 The engine: `{ preventScroll: true }` on the three focus calls
      of the open (`openNow`'s fresh open, `pinOpen`, the retake); the
      header's K2 clause and `web/styleguide/TorPopover.md`'s K2 row
      carry the sentence.
- [ ] 2.3 Write J1 (`/settings` General at 390 touch, 820 and 1024, both
      themes); read RED on the tip (467, 296, 322; the panel off-screen).
- [ ] 2.4 Green after; the mutants run and red: the option dropped at
      the open (P1 and J1), at a pin (P1), at a retake (P1); `preventScroll`
      added to K5 (P2).

## 3. Item 2: the retake after a host-begun close reports to the host

- [ ] 3.1 Write P3, P4, P5, P5b and P5c; read P3 and P4 RED on the tip,
      P5, P5b and P5c green.
- [ ] 3.2 The engine: in the retake branch, `if (!props.open) emit
      ('update:open', true)` once; the header's comment (the two roads).
- [ ] 3.3 Write J2 (the grouping picker's retake at 1440 and 390 touch,
      the exit's timer held by the page clock or a bounded retry that
      fails only when every attempt lost the race); read RED on the tip.
- [ ] 3.4 Green after; the mutants run and red: the report dropped (P3,
      P4, J2), the condition dropped (P5, P5b: a second true), a flag for
      who began the close (P5c: a second true over an `open` already true).

## 4. Item 3: the landing's law pinned, and the sheet lands its frame

- [ ] 4.1 Write L1 in `web/tests/ui/layers.spec.ts` (a law's pin): green
      on the tip; its mutants red (the container focus dropped from the
      push; the pop's return dropped).
- [ ] 4.2 `layers.ts`'s header gains the second step (comments only; a
      reviewer who finds logic there finds a zone breach).
- [ ] 4.3 Write S1, S2 and S3 in `web/tests/ui/torSheet.spec.ts`; read S1
      and S2 RED on the tip (the layer root holds focus; a keydown on
      it unheard), S3's payload cell green by construction.
- [ ] 4.4 `TorSheet.vue`: in the open branch, after the push and the
      teleport target, the frame focused one tick later
      (`frameEl.value?.focus({ preventScroll: true })`), only while the
      focus still rests on the layer's container; the frame's
      `outline: none` (the house's landing elements); the header's
      sentence.
- [ ] 4.5 Write J4 (the report's Defects sheet by a tap and by Enter at
      390 touch, the registry's sheet at 820 and 390, the nav's More
      menu at 390); read RED on the tip (the root; the arrows dead 4 of
      4; the pager still).
- [ ] 4.6 Green after; the mutants run and red: the landing dropped (S1,
      S2, J4), the guard dropped (S3: the frame overrides the payload's
      field).
- [ ] 4.7 The handoff carries section 8's returns verbatim (the phone
      batch's taps into the body; the Settings General and Labels
      sections' overflow, queued by the master; the four fixed-width hosts
      sound; the two host specs' stale comments as VERBATIM-TRIVIAL folds
      for the master, A8, their exact patch text in the handoff).

## 5. Item 4: the shift is read again while the panel is open

- [ ] 5.1 Write P6 (the card's growth), P7 (the follower's re-placement)
      and P8 (the own-write guard); read P6 and P7 RED on the tip.
- [ ] 5.2 The engine: the re-read on the card's size and on the wrapper's
      placement; the engine's own writes filtered (no read answers them:
      unfiltered, a chain in microtasks that never yields a frame);
      none while closing; the observers dropped at the unmount; the
      header's comment and the styleguide's `shiftIntoView` row.
- [ ] 5.3 Write J3 (the description popover's growth at 1440, a 700px
      block, and at 390 touch a block growing the card 14px, both themes);
      read RED on the tip ([824, 1550], the document 1550 wide; at 390 the
      card grown to [5.2, 378], the left edge 2.8px past the gutter:
      measured on the tip's build, both themes, `item4-grow14.log`).
- [ ] 5.4 Green after; the mutants run and red: the size observer dropped
      (P6, J3), the placement observer dropped (P7), the own-write
      filter dropped (P8; its cell bounds the read count, for unbounded the
      chain hangs before a frame).

## 6. The deltas, the gates, the handoff

- [ ] 6.1 Re-derive the deltas through the assembler at the lane's end
      (`build-deltas.py --check`: both files equal their derivation, 0
      words lost); the archive simulation is the master's.
- [ ] 6.2 The gates: the two unit files and the three law specs by file
      (`designSystemLaw`, `glyphLaw`, `reportTypeFloor`), vue-tsc, the
      token lint (`scripts/token-lint.sh`), the vocabulary, the zone's
      eslint, `openspec validate fix-popover-engine-retake --strict`;
      `dev lint` ONCE, at the end.
- [ ] 6.3 The handoff: the files-touched list complete; the web surfaces
      named for the UI review (the Settings General section, the runs
      list's grouping picker, the page header's description popover,
      the sheets: the report's, the registry's and the nav's More menu
      at 390); the before/after pair facts of items 1, 2 and 4, and
      item 3's no-pixel proof (the frame's outline clipped); item 5
      moves no pixel (an empty diff under every other `web/src` path).
