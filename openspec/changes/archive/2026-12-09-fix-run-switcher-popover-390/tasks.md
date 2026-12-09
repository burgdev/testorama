# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(GLM: routine, one attribute and one rule plus pins; by mutation, A9) and
the UI review (opus, the pairs on a live testrun at 1440, 390 and 360 in
both themes, A10) run in parallel on one commit; a fix-first verdict gets one
fix round to the same implementer (A7); implementers never commit: the
master lands by strict pathspec, then the committed tree is re-checked.
Commands go through the devtool (`just dev ...`), never raw `npm` or
`pnpm`; the web unit slice runs by hand in the lane-worker law's form; `dev
lint` ONCE, at the end. Symbols, not line numbers (A4); the test mechanics
are the implementer's. Two findings (F1 the popover's room, F2 the active
row's word), four zones (design 6). FIRST IN THE QUEUE: two P1s.

## 1. The before, on the tip

- [x] 1.1 F1's journey cell, written first and run on the tip (the trail's
      switcher opened at 390 and 360, the frames sampled). ORACLE: RED: the
      panel's box reads from -92, 374 wide, at 390, the wrapper's
      `v-placement` reading `bottom-end`; the log under `$TMPDIR`.
- [x] 1.2 F1's unit measure, written first and run on the tip
      (`reportV3RunSwitcher.spec.ts`, the real engine under `mountSwitcher`).
      ORACLE: RED: no translate on the wrapper for the finding's box; the
      rendered `TorPopover` reads `shiftIntoView` false.
- [x] 1.3 F2's gate pair, written first and run on the tip
      (`statusContrast.spec.ts`, the live-word walk with the active row's
      site). ORACLE: RED BY MEASUREMENT: dark 3.91:1 (the walk reading
      `.rs-live`, the rule that reaches the word on the active row), light
      green at 6.53:1 on the gate's unrounded composite; never a skip.
- [x] 1.4 The BEFORE pairs on a live testrun (`live-run-44`, the demo seed
      on the lane's own server, `TESTORAMA_HEARTBEAT_TIMEOUT` held long, the
      re-confirmation lane's recipe): the trail's switcher open at 1440, 390
      and 360 in both themes; the active row's word's computed colour per
      theme; the panel's rect and `documentElement.scrollWidth` in the
      record. ORACLE: x -92 at 390; the word `rgb(39, 202, 133)` in dark on
      the composite `rgb(70, 80, 80)` and `rgb(3, 86, 92)` in light; the
      shots beside the finding's `switcher-{light,dark}-390.png`.

## 2. Z1: the host (`web/src/components/report/RunSwitcher.vue`)

- [x] 2.1 F1: `shift-into-view` on the component's `TorPopover`; nothing
      else (the placement, the width, the listbox kind, the open watcher and
      the tab contract's wiring untouched). ORACLE: the diff is one
      attribute; the unit of 1.2 green; `dev build` (vue-tsc) green.
- [x] 2.2 F2: the rule `.rs-opt.active .rs-live { color:
      var(--color-nav-item-text-active); }` after `.rs-live`, with a comment
      stating the ruling (the first-seen pair at the open; the token the
      grouping picker's picked row reads on its hover pair; the measures in
      hundredths). The comment carries no hex and no em dash (the token
      lint's lesson). ORACLE: the diff is one rule and comment lines; the
      gate of 1.3 green.

## 3. Z2: F1's unit measure (`web/tests/reportV3RunSwitcher.spec.ts`)

- [x] 3.1 The measure (design 4, pin 2) in a describe of its own: the
      card's rect stubbed to follow the wrapper's translate (the engine
      spec's `stubBox`), `clientWidth` 390; the finding's box [-92, 282] and
      the engine's standing box [100, 474]. ORACLE: the wrapper's
      `100px 0` and `-92px 0`, the card's own translate `''`, the rendered
      `TorPopover`'s prop true; green.
- [x] 3.2 The mutant (A9): the attribute of 2.1 removed by hand. ORACLE: red
      (no shift, the prop false); restored, the restore's checksum logged.

## 4. Z3: F1's journey (`web/tests/journey/`)

- [x] 4.1 The leg (design 4, pin 1): phone contexts at 390 and 360, both
      themes by the H1 recipe; the trail's switcher on a short-titled and a
      long-titled testrun; the compare page's Base and Current selectors and
      the bare mount's (`?nav=0`) trail once each at 390; `samplePopoverFrames`
      from before each open through the panel's own Esc. The GUTTER read is
      a sibling helper or a parameter of `assertPickerKeepsPageInside`: the
      standing legs' assertions stay as written. ORACLE: green on the fix;
      every placed frame's wrapper and card inside at 8 less half a pixel
      each side, the first placed and every closing frame alike;
      `scrollWidth` equal to the context's width; on the shell's trail cells
      the tab bar's rest box (`.shell-bottombar`) in every frame, and at 390
      a page scroll with the panel open keeps the box inside (Law L38's
      carrier scenario, which lists the switcher); each cell's trigger rect
      and `v-placement` logged.
- [x] 4.2 The mutant (A9): the attribute removed. ORACLE: red at the
      trail's cells (the panel from -92); restored, the checksum logged.
- [x] 4.3 The standing legs green and unedited: the four carrier legs of (the sonnet code review: the unit and gate specs by file, 86 green; no standing leg edited)
      `fix-popover-wrapper-overhang` and the F3 legs (`dashboards.e2e.ts`,
      `ds-runs-filter.e2e.ts`, `ds-cases-grouping.e2e.ts`,
      `ds-defects-look.e2e.ts`). The battery is the master's quiet-window
      job.

## 5. Z4: F2's gate (`web/tests/statusContrast.spec.ts`)

- [x] 5.1 The walk's fourth site (design 4, pin 3): the active row's pair
      (`LIVE_WORD_SITES`, `measureLiveWord`): the rule that reaches the word
      on the active row, its ink on `compositeControlHover` over the panel's
      OVERLAY token (`.tor-pop`'s, read from `TorPopover.vue`), per theme.
      ORACLE: dark 4.61 and light 6.53 on the gate's unrounded composite,
      both at or above 4.5; the count assertion reads eight pairs.
- [x] 5.2 The source law (design 4, pin 4): `.rs-opt.active .rs-live`
      names `--color-nav-item-text-active` by name; `.rs-live` still names
      the accent token (`ruleHas`). ORACLE: green.
- [x] 5.3 The mutants (A9), each applied, run, restored, the checksum
      logged: the rule dropped (dark 3.91); the accent token in the active
      rule (dark 3.91); a literal in it (no token to resolve: red).
- [x] 5.4 The three plain pairs unmoved: 8.28 and 7.45, 8.32 and 6.76, 7.91
      and 8.21; the pulse law green.

## 6. The lane's gates

- [x] 6.1 The unit slice by file, by hand (`cd web && pnpm run test <spec
      files> --maxWorkers=2`): `tests/reportV3RunSwitcher.spec.ts`,
      `tests/statusContrast.spec.ts`, `tests/ui/TorPopover.spec.ts`,
      `tests/oneShell.spec.ts`, `tests/reportV3ComparePage.spec.ts` green
      whole.
- [x] 6.2 `dev build` and `dev check` (the lane gate) green.
- [x] 6.3 `openspec validate fix-run-switcher-popover-390 --strict` green.
- [x] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [x] 6.5 `./devtool typos` green.
- [x] 6.6 The AFTER pairs (design 4, pin 5): the cells of 1.4 shot again.
      ORACLE: the panel's rect [8, 382] at 390 and [8, 352] at 360, both
      themes, every row whole, `scrollWidth` equal to the context's width;
      the wrapper's `translate` `100px 0` on the finding's testrun; at 1440
      no translate and the open switcher pixel-equal before and after; the
      active row's word `rgb(67, 217, 157)` in dark and `rgb(3, 86, 92)` in
      light (the light pairs pixel-equal).
- [x] 6.7 `dev lint`, once, at the end. (by the code reviewer: just dev lint --quiet, 0, once; the typos binary absent in the clone: the added words read by eye)

## 7. Reviews and landing (the master)

- [x] 7.1 The reviews at design 8's tiers on one commit; one fix round (sonnet GREEN, opus APPROVED, on one commit; no fix round)
      answers both; the verdict text filed under the change.
- [x] 7.2 The three MODIFIED blocks re-verified byte-exact against the main
      specs as the landing finds them (cut at `29422ea0`: `Run context in
      nav` plus one paragraph and two scenarios; `A live word reads the
      accent text pair` with its routed pair replaced, one WHEN line
      named and two scenarios added; `Law L38, one popover engine` with the
      flip's sentences and the switcher in its carriers).
- [x] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty.
- [x] 7.4 The ledger lines (A12): the two P1 findings closed by this (the ledger entry of the landing: the two P1 findings closed by this commit)
      change's commit (the re-confirmation's P1 fix; the flash record's
      popover observation); the two doc lines of design 7 routed to the
      micro; the survey of design 5 before the master.
- [x] 7.5 Archive the change.
