# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, the engine; by mutation, A9) and the UI review
(opus, the keyboard walk on a live testrun, A10) run in parallel on one
commit; a fix-first verdict gets one fix round to the same implementer
(A7); implementers never commit: the master lands by strict pathspec,
then the committed tree is re-checked. Commands go through the devtool
(`just dev ...`), never raw `npm` or `pnpm`; the web unit slice runs by
hand in the lane-worker law's form; `dev lint` ONCE, at the end; never
two compile-heavy gates at once in the lane. Symbols, not line numbers
(A4); the test mechanics are the implementer's. One finding in the
engine, four zones (design 7). THE CUT: this change's one MODIFIED block
is the main spec's block at `193ccef6` plus its additions (design, THE
CUT). THE WORLD every before and after reads: the lane's own server on
its private port, the demo seed, the switcher in All runs with its list
overflowing (the overflow read before every walk: `scrollHeight` greater
than `clientHeight`), as the spec lane measured (design, THE MEASURE).

## 1. The before, on the tip

- [ ] 1.1 The journey's cells (design 4, pins 1 and 2), written first and
      run on the tip. ORACLE: RED: Tab from the quick filter rests on the
      list and the next Tab closes the panel on the control after the
      trigger (the scope toggle unreached); from the scope toggle the
      second Shift+Tab closes the panel.
- [ ] 1.2 The unit cells (design 4, pins 3 to 6), written first and run on
      the tip. ORACLE: RED on the step cell (a Tab dispatched on the
      planted scroller closes the popover with both buttons after it
      unreached), on the trailing cell's Shift+Tab read and on the leading
      cell's Tab read; GREEN on the tip and staying green: the
      `tabindex="-1"` scroller, the fitting one, the menu's item, the
      `tabindex="0"` one, the entry and the landing.
- [ ] 1.3 The BEFORE pair on a live testrun (the lane's own server, a
      list that overflows): the forward and backward walks recorded at
      1440 in both themes and at 390 with touch, the ring on the focused
      list shot (design 4, pin 8's cells).

## 2. Z1: the engine (`web/src/components/ui/TorPopover.vue`)

- [ ] 2.1 The step reader (design 3): one function beside `tabbablesIn`
      that answers whether an element carries no `tabindex` attribute and
      is a scroll container with scrollable overflow on a scrolling axis
      (computed `overflow` `auto` or `scroll`; `scrollHeight` greater than
      `clientHeight`, or the widths). Its comment cites the rule (the
      HTML Standard's scrollable regions among the focusable areas;
      Chromium since 132 and Firefox put one in the Tab order, Safari
      none) and names the measure: the platform put the focus there.
- [ ] 2.2 `onPanelKeydown`: a keydown whose target is that reader's
      element and not one of the panel's tabbable controls is a step;
      its place is by document position among the controls (the count of
      controls before it); Tab is not intercepted while a control follows
      it, Shift+Tab while one precedes it; where none does, K3 or K4 as
      from the last or first tabbable control. `focusPanelStart` and
      `tabbableAfterTrigger` read `tabbablesIn` as before. ORACLE: the
      diff is one reader, the handler's branch and comment lines; the
      cells of 1.1 and 1.2 green.
- [ ] 2.3 The header's K3 and K4 wording: the child that is no stop (a
      roving menu's item) against the scroller the platform focused (a
      step).

## 3. Z2: the unit cells (`web/tests/ui/TorPopover.spec.ts`)

- [ ] 3.1 Pins 3 and 4 in the TAB CONTRACT describe, on the contract's
      fixture with a planted scroller (an inline `overflow-y: auto`, the
      scroll geometry stubbed on the element, the keydown dispatched ON
      it: design 4's hazards 1 and 2): the step between two controls (Tab
      and Shift+Tab not intercepted, the first button's Tab not
      intercepted, the second's closing); the step trailing (Tab closes
      and lands after the trigger; Shift+Tab, with the input before, not
      intercepted); the step leading (Tab not intercepted; Shift+Tab
      closes on the trigger). ORACLE: green on the fix.
- [ ] 3.2 Pin 5: the `tabindex="-1"` scroller leaves; the fitting one
      leaves; a roving menu's item leaves (the standing cell, unedited);
      the `tabindex="0"` scroller is a control. ORACLE: green on the tip
      and on the fix.
- [ ] 3.3 Pin 6: a planted scroller before the first control is not the
      entry (K5 lands on the control); a planted scroller after the
      trigger, outside the panel, is not the landing. ORACLE: green on
      the tip and on the fix.
- [ ] 3.4 The mutants (A9), each applied, run, restored, the checksum
      logged: the step rule dropped (3.1's step cell red); the step made
      to continue always (the trailing and leading cells red); the
      `tabindex` clause dropped (3.2's `-1` cell red); the overflow clause
      dropped (the fitting cell red); any focused child made a step (the
      menu's item red); the step rule applied to the entry and to the
      landing (3.3 red).

## 4. Z3: the journey (`web/tests/journey/`)

- [ ] 4.1 Pins 1 and 2, in a NEW file under `web/tests/journey/` (the master's
      ruling: never `ds-runs-narrow.e2e.ts`, the empty listbox change's
      alone until it lands), run by hand from `web/` against the lane's own seeded server on its
      private port (the recipe's own command line with the file as its
      filter, `TOR_JOURNEY_BASE` pointing at that server; the whole
      battery stays the master's quiet-window job): the report trail's
      switcher at 1440 in both themes, and at 390 with touch; the cell
      reads the list's overflow before it walks and states which branch
      it is in (at a width where the list fits, Tab from the filter rests
      on the scope toggle: the fitting branch); All runs; whether a next
      page exists read as a stable fact (the seed holds fewer than 50
      testruns: the toggle is the last control, and the cell says so).
      ORACLE: green on the fix.
- [ ] 4.2 Pin 7 (the guard): the grouping picker's walk on the Test runs
      list rests on its controls alone, never on a scroller; its cell sits in
      that new file. ORACLE: green on the tip and on the fix.
- [ ] 4.3 The mutants (A9): the step rule dropped (4.1 red at the scope
      toggle and at the second Shift+Tab); restored, the checksum logged.
- [ ] 4.4 The standing legs green and unedited:
      `run-switcher-popover-390.e2e.ts` whole,
      `run-switcher-row-semantics.e2e.ts`,
      `filter-card-clipped.e2e.ts` (the filter card's keyboard contract).

## 5. Z4: the chapter (`web/styleguide/TorPopover.md`)

- [ ] 5.1 The K3 and K4 rows of the keyboard contract table name the
      step; one paragraph states the platform's keyboard-focusable
      scroller and the author's `tabindex`. ORACLE: the diff is two rows
      and one paragraph; Z4 opens only after `fix-listbox-hosts-kind`
      lands (its Z6 owns this file until then); the rows are cut on the
      main tree as that landing leaves it.

## 6. The lane's gates

- [ ] 6.1 The unit slice by file, by hand (`cd web && pnpm run test <spec
      files> --maxWorkers=2`): `tests/ui/TorPopover.spec.ts`,
      `tests/reportV3RunSwitcher.spec.ts`, `tests/torGroupByPicker.spec.ts`
      green whole.
- [ ] 6.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 6.3 `openspec validate fix-switcher-overflow-tab-trap --strict`
      green.
- [ ] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [ ] 6.5 `./devtool typos` green.
- [ ] 6.6 The AFTER pairs (design 4, pin 8): the cells of 1.3 walked
      again. ORACLE: Tab from the filter rests on the list with the
      panel open, the next on the scope toggle (then Load more where a
      next page exists), the next on the control after the trigger; from
      the scope toggle, Shift+Tab rests on the list, the next on the
      filter, the next on the trigger; the house ring on the list
      (`outline: solid 1px`, light `rgb(4, 108, 115)`, dark
      `rgb(39, 202, 133)`, offset 2 px), whole inside the panel.
- [ ] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [ ] 7.1 The reviews at design 8's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.2 The ONE MODIFIED block re-verified byte-exact against the main
      spec as the landing finds it (cut at `193ccef6`, the same bytes at
      `279d27fc`); `fix-listbox-hosts-kind` lands first and adds its
      `kind` sentence to this requirement: re-cut this block on the main
      spec then (this change's paragraph and scenarios after that
      sentence, a pure addition), and Z4's two rows (K3, K4) cut on `TorPopover.md` as that landing
      leaves it.
- [ ] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty.
- [ ] 7.4 The ledger lines (A12): F1 closed by this change's commit;
      design 5's findings before the master (the named card's keyboard
      walk first).
- [ ] 7.5 Archive the change.
