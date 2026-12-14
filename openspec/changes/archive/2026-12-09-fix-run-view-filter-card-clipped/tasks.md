# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, a component's mount and its close paths through
the engine; by mutation, A9) and the UI review (opus, the card on the run
view's Tests tab at 1440 and 820 in both themes, A10) run in parallel on
one commit; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; the web unit slice
runs by hand in the lane-worker law's form; `dev lint` ONCE, at the end.
Symbols, not line numbers (A4); the test mechanics are the implementer's.
ONE FINDING (UI-1: the card clipped by the tab pane), five zones (design
7). THE CUT: two MODIFIED blocks, each the main spec's block byte for
byte plus this change's text (design, THE CUT).

## 1. The before, on the tip

- [x] 1.1 The journey's cells, written first and run on the tip (design
      5, pin 1: a file of the implementer's choosing under
      `web/tests/journey/`, never `ds-runs-narrow.e2e.ts`): the run
      view's Tests tab at 1440 by 900 (fine) and 820 by 1100 (touch),
      both themes by the H1 recipe, the field list holding at least one
      option (its count read: a stable fact). ORACLE: RED at 1440:
      the card reads 207 to 713, a descendant of the tab pane, the
      points right of 586 resolve to the page behind and the tap lands
      off the row; at 820 the routing red (a descendant of the pane, no
      layer), the geometry green (the pane spans the viewport), recorded.
- [x] 1.2 The unit cells, written first and run on the tip
      (`torFilter.spec.ts`, the document read). ORACLE: RED: the panel
      is the root's absolute child, no `[data-tor-layer]` container
      holds it and no layer is in the stack; the close unmounts the
      content at once; a token clicked with focus in the picker's
      search swaps the panel with no retake to observe.
- [x] 1.3 The BEFORE pairs on the demo seed (the lane's own server,
      localStorage cleared, the theme asserted before each shot): the
      card open on the run view's Tests tab at 1440 in both themes, the
      review's measure repeated. ORACLE: 207 to 713 against 220 to 586,
      the right-edge points on `.ov-card`, the shot cut mid-row.

## 2. Z1: the component (`web/src/components/filter/TorFilter.vue`)

- [x] 2.1 THE MOUNT: one `TorPopover` (`trigger="manual"`, `kind` the
      engine's `dialog`, `placement="bottom-start"`, the `label` by
      `popKind`, no `width`, no `shift-into-view`) around the four
      panels' markup, under a writable open state that replaces the
      manual `pushLayer`/`popLayer` pair; the inline variant mounts no
      engine and keeps its in-flow panels. ORACLE: the unit cell of 3.1
      green; the standing cell "the DIALOG picker is contained" green
      and unedited.
- [x] 2.2 THE ANCHOR: the trigger slot wraps the root
      (`[data-testid="tor-filter"]`) and binds the slot's `ref` alone
      (one function ref that also keeps `rootEl`); the root carries no
      `aria-haspopup`, `aria-expanded` or `aria-controls`; the openers'
      own attributes untouched; `v-bind="$attrs"` kept. ORACLE: the diff
      adds no attribute on the root but the ref; the cell of 3.1 reads
      the root as the engine's trigger.
- [x] 2.3 THE CLOSE PATHS: every close (the component's own and the
      engine's: outside, Escape, focus out, Back, route) runs through
      the engine; `popKind`, `condWork` and `namedCard` clear on the
      engine's `update:open` false (after the fade), never at its
      start; the §3.4 focus return (the input when the close left focus
      on the body) runs from that handler. ORACLE: the cells of 3.2
      green.
- [x] 2.4 THE SWITCH PATH: a panel opened while another is open, or
      during its exit, re-asserts the open across a tick (the engine's
      retake; the pointer's focus move to the bar is no leave, so the
      false's own exit is the one retaken, an exit already started the
      same) and swaps the content under the one card. ORACLE: the
      cells of 3.3 green.
- [x] 2.5 THE LANDINGS: opening the picker lands focus on its search,
      the named card on its root, the save form on its name field, each
      after the engine's own K2, and a switch's landing after the
      retake's K2 too. ORACLE: the cells of 3.4 and 3.3 green.
- [x] 2.6 THE LISTENER AND THE MARKER: `onDocPointerdown`, its
      `onMounted` registration and removal, and the `design-law-ok L4`
      comment leave; the S6b block comment is rewritten to the routing
      (the stack's Esc/Back/route close through the engine; the engine's
      one outside listener). ORACLE: no `document.addEventListener` of a
      pointer or click kind remains in the file; `dev lint` green.
- [x] 2.7 THE CARD's SURFACE: the content wrapper keeps
      `filter-popover` and its own width, layout and gap rules; the
      panel's padding, border, radius, background and shadow are the
      engine's `.tor-pop` (the wrapper's absolute placement, its
      `z-index`, its `top`, its shadow and its enter animation go; the
      reduced-motion block keeps the wrapper's remaining rules). The
      comment names the ruled move (the overlay shadow) and the
      engine's gap (design 2). ORACLE: no raw value enters; the token
      lint green; the BEFORE/AFTER pairs of 6.6.
- [x] 2.8 THE BAR's GUARD (design 3, the round-1 ruling): a `focusout`
      whose destination lies inside the root is stopped before it reaches
      the engine's listeners (a capture-phase listener on the card's
      layer container on the card's side, the engine's panel itself
      included; the row holding the bar and its actions on the root's),
      and a Tab `keydown` on a bar control is stopped below the root
      only while a next bar control remains after the focused one (the
      bar's own tabbable order in the DOM, never a layout read), so the
      engine's K5 hears none but the last control's, whose Tab enters
      the card as today; the content wrapper binds `onBarKeydown` too,
      on a page surface (the inline panels already bubble to the root).
      ORACLE: the cells of 3.2 and 3.6 green; with the guard dropped
      3.2 reds, and with it stretched to the last control alike.

## 3. Z2: the unit cells (`web/tests/torFilter.spec.ts`, `web/tests/torFilterBlocks.spec.ts`)

- [x] 3.1 The card in its layer (design 5, pin 2), the panel read
      through the document: per panel the `dialog` role and its name,
      the `[data-tor-layer]` body child holding it, no descent from the
      root, one layer in the stack; the root the trigger element with
      no state attribute; no `shiftIntoView` on the rendered popover;
      the inline variant in flow under the root with no layer. The
      standing reads of the panel in both files move to the document
      query, their assertions unchanged in substance. ORACLE: green on
      the fix; the standing cells whole.
- [x] 3.2 The close paths (pin 3): outside pointerdown, Escape, a focus
      move out, a route change and the component's own request each
      read at once and after the fade: the layer in the stack through
      the fade, the content in place, gone after; focus on the input
      and the overlay open where the close left focus nowhere; and the
      bar's kept law in the same cell: a focus move from the card to the
      bar's input keeps the card open (from a content control and from
      the engine's panel itself), a Tab keydown on a bar control never
      moves focus into the card, and the last bar control's Tab keydown
      moves focus into the card, as today (the cell reads focus, never
      a walk).
- [x] 3.3 The switch (pin 4): the picker to the value step from a token
      with focus in the search (the move to the bar no leave; the
      re-assertion's exit retaken), alike a token clicked inside an
      Escape close's fade (an exit already started), the value step to
      the picker and to the save form: the card open with the new
      content at once, after the fade's span and after the enter motion,
      one layer throughout, the overlay open, and focus holding the new
      panel's landing (the picker's search, the save form's name field).
- [x] 3.4 The landings (pin 5): the search, the card's root, the name
      field each hold focus after its open.
- [x] 3.5 The mutants (A9), each applied, run, restored, the checksum
      logged: the routing dropped (3.1 red); the content dropped at the
      close's start (3.2 red); the bar's guard dropped or stretched to
      the last control (3.2 red); the card's guard bound on the content
      wrapper alone: the move from the engine's panel to the input
      closes the card (3.2 red); the reopening dropped (3.3 red); the
      landing left to the content's mount after a switch (3.3 red);
      a landing registered before K2
      (3.4 red); the wrapper's `onBarKeydown` binding dropped (3.6 red).
- [x] 3.6 The expand shortcut from inside the card (design 5, pin 8):
      Ctrl+Shift+F with focus in the card opens the expand dialog, the
      card closing with it, as today.

## 4. Z3: the journey (`web/tests/journey/`, a new file)

- [x] 4.1 The cells (design 5, pin 1; the cells of 1.1 on the fix): the
      card's box inside the viewport on every side, no descendant of
      the tab pane, inside a layer container, the sweeps at the four
      corners and the four edge midpoints resolving inside the card,
      the real tap at the first option row's right edge opening its
      value step, the pane's scroll unmoved; 1440 by 900 fine and 820
      by 1100 touch, both themes, `data-theme` asserted before each
      read. ORACLE: green on the fix; the log carries the boxes.
- [x] 4.2 The mutant (A9): the routing dropped (the panels in-root
      again) applied, run at 1440 and at 820, restored, the checksum logged.
      ORACLE: RED at 1440 as 1.1 reads (the mutant's own numbers:
      the wrapper in flow under the pane); 820 red on the routing, its geometry green.
- [x] 4.3 The standing legs green and unedited: `ds-runs-narrow.e2e.ts`
      whole (its P4 cells read the card through the page),
      `ds-runs-filter.e2e.ts` and `report.e2e.ts` untouched. The battery
      is the master's quiet-window job.

## 5. Z4 and Z5: the waiver's records and the docs

- [x] 5.1 `web/tests/designLaw/known/S6b.json`: the `L4` waiver entry
      leaves (the file stays, its lists empty). ORACLE: the closeout
      block's waiver cell reads `[]`.
- [x] 5.2 `web/tests/designSystemLaw.spec.ts`: the closeout cell's
      expected list empties, its title and the comment block above it
      lose "the one standing waiver" (design 5, pin 6). ORACLE: the
      cell green; with the component's listener put back the L4 ratchet
      fails naming `TorFilter.vue`; with the record put back the
      closeout cell fails (the two mutants applied, run, restored, the
      checksum logged).
- [x] 5.3 `web/STYLEGUIDE.md`: the sentence naming S6b's L4 as the one
      standing waiver reads the retirement (no waiver stands; the
      filter card rides the engine). `web/styleguide/TorPopover.md`: one
      Do line for a composite trigger that is no control (the slot's
      `ref` alone; the state attributes are the opener controls' own).
      ORACLE: no line names a standing waiver; the two lines carry no
      hex and no em dash (the token lint's lesson).

## 6. The lane's gates

- [x] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      <spec files> --maxWorkers=2`): `tests/torFilter.spec.ts`,
      `tests/torFilterBlocks.spec.ts`, `tests/torFilterHeights.spec.ts`,
      `tests/ui/torFilterBar.spec.ts`, `tests/runsFilterBar.spec.ts`,
      `tests/ui/TorPopover.spec.ts`, `tests/designSystemLaw.spec.ts`,
      `tests/torGroupByPicker.spec.ts` green whole.
- [x] 6.2 `dev build` and `dev check` (the lane gate) green.
- [x] 6.3 `openspec validate fix-run-view-filter-card-clipped --strict`
      green.
- [x] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [x] 6.5 `./devtool typos` green.
- [x] 6.6 The AFTER pairs (design 5, pin 7): the cells of 1.3 shot
      again. ORACLE: the card's box whole (207 to 713 inside the
      viewport), every edge point resolving to the card, the tap on the
      row, the card at the engine's 6 px gap under the root's box with
      the overlay shadow, in both themes.
- [x] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [x] 7.1 The reviews at design 8's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [x] 7.2 The TWO MODIFIED blocks re-verified byte-exact against the main
      spec as the landing finds it (a pure addition for
      web-ui-query-builder; the two spans for design-system; re-cut on
      the main spec only if another change lands on a block first).
- [x] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty, the
      waiver list now empty too.
- [x] 7.4 The ledger lines (A12): UI-1 closed by this change's commit;
      design 6's four findings before the master.
- [x] 7.5 Archive the change.
