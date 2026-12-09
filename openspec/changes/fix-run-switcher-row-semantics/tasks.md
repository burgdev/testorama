# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(GLM: routine, one rule, one attribute and one attribute removed, plus
pins; by mutation, A9) and the UI review (opus, the active row in both
themes at 1440 and 390 on a live testrun, A10) run in parallel on one
commit; a fix-first verdict gets one fix round to the same implementer
(A7); implementers never commit: the master lands by strict pathspec,
then the committed tree is re-checked. Commands go through the devtool
(`just dev ...`), never raw `npm` or `pnpm`; the web unit slice runs by
hand in the lane-worker law's form; `dev lint` ONCE, at the end. Symbols,
not line numbers (A4); the test mechanics are the implementer's. Three
findings on one component (U1 the time text, U2 the panel's kind, U3 the
option's name), four zones (design 6). THE CUT: this change's one
MODIFIED block is the archived main spec's block plus its additions
(design, THE CUT).

## 1. The before, on the tip

- [x] 1.1 U1's gate pair, written first and run on the tip
      (`statusContrast.spec.ts`, the live-word measurer with the active
      row's three quiet words as sites: the rule that reaches it, the
      hover fill over the panel's overlay, per theme). ORACLE: RED BY
      MEASUREMENT: dark 3.67:1 on each, light green at 4.74:1 on the
      gate's unrounded composite; never a skip.
- [x] 1.2 U2's and U3's unit cells, written first and run on the tip
      (`reportV3RunSwitcher.spec.ts`, the real engine under
      `mountSwitcher`). ORACLE: RED: the panel reads `role="listbox"`,
      the trigger's `aria-haspopup` reads `listbox`, two listboxes sit
      under the panel, a Tab on the trigger is not intercepted, and
      every option carries an `aria-label`.
- [x] 1.3 The journey's scan and name read, written first and run on the
      tip (design 4, pins 4 and 6: the cells of 5.1). ORACLE: RED:
      `aria-required-children` (critical) on `.tor-pop` and
      `label-content-name-mismatch` (serious) on an option, in both
      themes; each option's name reads as the tip computes it (the title
      and the status), recorded.
- [x] 1.4 The BEFORE pairs on a live testrun (`live-run-44`, the demo
      seed on the lane's own server, `TESTORAMA_HEARTBEAT_TIMEOUT` held
      long, the re-confirmation lane's recipe): the active row's time
      text's computed colour per theme; axe over the open panel. ORACLE:
      `rgb(162, 175, 174)` in dark and `rgb(89, 100, 99)` in light;
      `color-contrast` names `.rs-when` on the dark open panel at 3.67:1.

## 2. Z1: the component (`web/src/components/report/RunSwitcher.vue`)

- [x] 2.1 U1: one declaration `{ color: var(--color-text-secondary); }`
      on `.rs-opt.active .rs-when`, `.rs-opt.active .rs-mark-base` and
      `.rs-opt.active .rs-mark-hidden`, each selector leading its own
      line, after `.rs-mark-hidden`, with a comment stating the ruling
      (the muted-on-fill law at a site L21's template arm cannot see, the
      row's fill arriving through a `:class` binding; the measures in
      hundredths). The comment carries no hex and no em dash (the token
      lint's lesson). ORACLE: the diff is one rule (three selectors) and
      comment lines; the gate of 1.1 green.
- [x] 2.2 U2: `kind="dialog"` on the component's `TorPopover`; the
      `label`, the inner list's role and name and the filter's
      `aria-controls` untouched; one clause of the header comment names
      the kind's reason. ORACLE: the diff is one attribute and comment
      lines; the unit cell of 1.2 green.
- [x] 2.3 U3: the option's `:aria-label` removed and nothing else on the
      `li` (its id, its role, `aria-selected`, its testid and its
      handlers untouched). ORACLE: the diff is one attribute.

## 3. Z2: the unit cells (`web/tests/reportV3RunSwitcher.spec.ts`)

- [x] 3.1 U2's cell (design 4, pin 3) in a describe of its own, the
      popover body queried globally: the panel's role and name, the
      trigger's `aria-haspopup`, the ONE listbox under the panel (its
      name, its id the filter's `aria-controls`); focus put on the
      trigger while open, a Tab on it intercepted and landed on the quick
      filter. ORACLE: green on the fix.
- [x] 3.2 The standing assertion on the trigger's `aria-haspopup` moved
      from `listbox` to `dialog`. ORACLE: green; no other assertion
      edited.
- [x] 3.3 U3's cell (design 4, pin 5): no option carries `aria-label` or
      `aria-labelledby`; the row's parts read in the row's order (the
      picker's `parts` law). ORACLE: green.
- [x] 3.4 The mutants (A9), each applied, run, restored, the checksum
      logged: `kind="listbox"` back (3.1 red); the `aria-label` restored
      (3.3 red).

## 4. Z3: the gate (`web/tests/statusContrast.spec.ts`)

- [x] 4.1 The site (design 4, pin 1): the active row's three quiet words
      through `measureLiveWord`, each word's `.rs-opt.active` selector as
      its winner, its ink on `compositeControlHover` over the panel's
      OVERLAY token, per theme; joined as a sibling list through the same
      measurer, or with the two live-word laws learning to read the live
      words alone (design 4's hazard 1). ORACLE: dark 4.56 and light 6.37
      on the gate's unrounded composite, both at or above 4.5; the live
      words' own count and laws untouched.
- [x] 4.2 The source law (design 4, pin 2): each of the three active-row
      selectors names `--color-text-secondary`; `.rs-when`,
      `.rs-mark-base` and `.rs-mark-hidden` still name the muted token.
      ORACLE: green.
- [x] 4.3 The mutants (A9), each applied, run, restored, the checksum
      logged: the rule dropped (dark 3.67); the muted token in the active
      rule (dark 3.67); one selector dropped from the list (its own word
      dark 3.67); a literal in it (no token to resolve: red).
- [x] 4.4 The four live pairs unmoved: 8.28 and 7.45, 8.32 and 6.76, 4.61
      and 6.53, 7.91 and 8.21; the pulse law green.

## 5. Z4: the journey (`web/tests/journey/`)

- [x] 5.1 The cells (design 4, pins 4 and 6), in a file of the
      implementer's choosing, never `ds-runs-narrow.e2e.ts` (design 4's
      hazards 5 to 7 and 10): phone contexts at 390 with touch, both themes by the H1
      recipe; the trail's switcher on a journey-created testrun (live at
      its creation: the active row carries the live word) and on a run
      carrying a label chip (the cell's stated precondition, read by a
      stable fact); a sibling scan over `.tor-pop` at every impact level,
      gated on `aria-required-children`, `label-content-name-mismatch`,
      `aria-allowed-role`, `nested-interactive` and `color-contrast`, at
      open, with a quick filter that matches nothing, and with the scope
      toggled; the name read by the role query, exact, the expected name
      built from the row's own parts, for every option, the active one's
      included. ORACLE: green on the fix; the log names the rules that
      ran and their impacts.
- [x] 5.2 The mutants (A9): `kind="listbox"` back (the scan critical on
      `.tor-pop`); the `aria-label` restored (the scan serious; no option
      found by its row's words); each restored, the checksum logged.
- [x] 5.3 The standing legs green and unedited:
      `run-switcher-popover-390.e2e.ts` whole (its scroll step unedited:
      design 8) and `ds-runs-narrow.e2e.ts` untouched by this change. The
      battery is the master's quiet-window job.

## 6. The lane's gates

- [x] 6.1 The unit slice by file, by hand (`cd web && pnpm run test <spec
      files> --maxWorkers=2`): `tests/reportV3RunSwitcher.spec.ts`,
      `tests/statusContrast.spec.ts`, `tests/ui/TorPopover.spec.ts`,
      `tests/oneShell.spec.ts`, `tests/reportV3ComparePage.spec.ts` green
      whole.
- [x] 6.2 `dev build` and `dev check` (the lane gate) green.
- [x] 6.3 `openspec validate fix-run-switcher-row-semantics --strict`
      green.
- [x] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [x] 6.5 `./devtool typos` green.
- [x] 6.6 The AFTER pairs (design 4, pin 7): the cells of 1.4 shot again.
      ORACLE: the active row's time text `rgb(184, 194, 193)` in dark
      and `rgb(70, 81, 79)` in light; axe over the open panel reads
      `color-contrast`, `aria-required-children` and
      `label-content-name-mismatch` zero in both themes; the panel
      `role="dialog"` and the inner list `role="listbox"` in the record.
- [x] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [x] 7.1 The reviews at design 7's tiers on one commit; one fix round (on the fallback while Claude was closed: GLM-5.4 APPROVED-WITH-FOLDS, its two folds applied; flash APPROVED; sonnet and opus re-confirm at the 07:20 reset)
      answers both; the verdict text filed under the change.
- [x] 7.2 The ONE MODIFIED block re-verified byte-exact against the main
      spec as the landing finds it (the predecessor archived at `c81573a6`;
      re-cut on the main spec only if another change lands on the
      block first).
- [x] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty.
- [x] 7.4 The ledger lines (A12): U1, U2 and U3 closed by this change's (the ledger entry of the landing: U1, U2 and U3 closed by this commit)
      commit; design 5's four findings and the queued scroll step before
      the master.
- [ ] 7.5 Archive the change.
