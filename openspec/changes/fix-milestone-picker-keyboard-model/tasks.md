# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, a component's keyboard model; by mutation, A9; the
landing's order read against `TorPopover`'s `openNow`: the
engine-adjacent read the record asks for) and the UI review (opus, the
keyboard model on a live server, A10) run in parallel on one commit; a
fix-first verdict gets one fix round to the same implementer (A7);
implementers never commit: the master lands by strict pathspec, then the
committed tree is re-checked. Commands go through the devtool (`just dev
...`), never raw `npm` or `pnpm`; the web unit slice runs by hand in the
lane-worker law's form; `dev lint` ONCE, at the end; never two
compile-heavy gates at once in the lane. Symbols, not line numbers (A4);
the test mechanics are the implementer's. ONE FINDING in the picker's
zone, four zones (design 9); THE ENGINE DOES NOT MOVE (design 3.1). THE
CUT: this change's one MODIFIED block is the main spec's block at
`d048ecb4` plus its additions (the model's paragraph and its laws before
the block's first scenario, eight scenarios after its last; cut by a
script from the main spec's own bytes: its 38 lines kept, none
dropped). THE WORLD every before and after reads: the lane's own server on
its private port, the demo seed, the journey's own testrun and milestones
made through the public API (eight open milestones by a stamp, so with the
seed's two the list overflows at both widths), as the spec lane measured
(design, THE MEASURE).

## 1. The before, on the tip

- [ ] 1.1 The journey's cells (design 5, pins 1 to 8), written first and
      run on the tip. ORACLE: RED: every open lands focus on the engine's
      panel (the field only by Tab from the trigger); Tab from the field
      stands on the first option instead of leaving; nothing names the
      cursor; an assigned run's first open rests the fill on the clear row
      and Enter on the field clears the assignment; an unassigned run's
      Enter on the field assigns the first milestone; a search drops the
      fill off the list; a press on the gap moves focus off the field.
      GREEN on the tip and staying green: Escape returns the trigger, Tab
      from the trigger enters the field, the arrow walk's wrap, the pick
      and the create by a row's press.
- [ ] 1.2 The unit cells (design 5, pins 1 to 8), written first and run on
      the tip. ORACLE: RED on the landing (the panel holds focus after the
      click), the Tab reach (a Tab keydown on the field is not
      intercepted: the options are tabbable), the combobox's set, home,
      settle, the held Enter and the press; GREEN on the tip and staying
      green (the guards, pin 9): the lazy fetch law, pick, create, clear,
      the 409 and the 404, the dialog over one named listbox and K5.
- [ ] 1.3 The BEFORE pair on the lane's own server: the open by keyboard
      at 1440 and at 390 in both themes, beside the spec lane's
      `shots/tip-pointer-open-*` (the panel ringless, the fill on the
      first row).

## 2. Z1: the picker (`web/src/components/milestones/MilestoneCombobox.vue`)

- [ ] 2.1 The landing (design 3.1): `onOpen` keeps the reset of the
      search and the lazy load; the focus call moves to a watcher on the
      open, so it is queued after the engine's own K2 call. ORACLE: pin 1
      green in both tiers; the focus call order reads the panel, then the
      field.
- [ ] 2.2 The rows (design 3.2): each option keeps its button, its
      `role="option"`, its testid and the inset ring, and carries
      `tabindex="-1"` and a row id; the list keeps its role, its name and
      no `tabindex`. ORACLE: the engine's reader finds one tabbable in the
      panel; a Tab keydown on the field is intercepted by the engine's K3.
- [ ] 2.3 The field (design 3.3): `role="combobox"`,
      `aria-autocomplete="list"`, `aria-controls` the listbox's id,
      `aria-expanded` true exactly while the listbox exists,
      `aria-activedescendant` the cursor's option's id exactly while the
      cursor rests on an option; the cursor's option is the one
      `aria-selected="true"` (every other option `false`). The accessible
      name stays "Filter milestones or create one".
- [ ] 2.4 The cursor (design 3.4): the state is the option under the
      cursor or nowhere, the index derived; home is the run's own row
      (nowhere for a run that shows no assignment or whose milestone is
      not listed), taken once the lazy list answers; the settle runs on
      every change of the options and when the listbox appears (an option
      is listed exactly while its row is rendered under the listbox: while
      the list loads and on its error the clear and the create option take
      no cursor and the cursor rests nowhere, hazard 11; its option while
      listed; else, under a search, the first milestone matched, else the
      create option; else, at rest, home or nowhere). ORACLE: pins 4, 5
      and 8 green; the `watch(open)` pre-select by index is gone.
- [ ] 2.5 The keys (design 3.4 and 3.5): ArrowDown and ArrowUp wrap over
      every listed option (rendered under the listbox: with no listbox,
      through a load and on its error, both are quiet) and from nowhere
      take the first and the last; the cursor's row is scrolled into view;
      Enter commits the cursor's option and closes, is quiet nowhere (after
      a failed load alike) and never commits an option no row renders, and
      an Enter keydown whose `repeat` is set commits nothing (the arrows
      keep their repeat, as on the tip); the hover moves the cursor as
      before. ORACLE: pins 6 and 8 green.
- [ ] 2.6 The press (design 3.6): a pointer press on the picker's content
      under the panel but the field does not move focus off the field (the
      content root's press has its default focus move prevented; the
      field's own press keeps it); a row's press commits as Enter does. The
      engine panel's own padding around the content is the engine's, not
      the host's: untouched. ORACLE: pin 7 green.
- [ ] 2.7 The comments cite the measure (design 1: the call order, the
      Tab walk over every row, Enter clearing an assigned run at its
      first open) and name the laws applied (the grouping picker's, the
      filter picker's, the run switcher's); nothing else moves: the
      trigger and its names, the compact frame and its tokens, the L21
      step-up rule, the notes, the styles. ORACLE: `git diff --stat`
      names this file alone under `web/src`; no style block changes.

## 3. Z2: the unit cells (`web/tests/milestoneCombobox.spec.ts`)

- [ ] 3.1 Pins 1 to 8 (design 5), beside the standing cells, in the
      jsdom form (hazard 1): the landing read as `document.activeElement`
      after the click; the Tab keydown dispatched ON the field and read
      as `defaultPrevented` with the panel gone after the fade; the
      combobox's set and the descendant against the selected option's id
      (hazard 4); home with the lazy answer DEFERRED until after the open
      (hazard 2); the settle letter by letter; the arrows from nowhere and
      the wrap; the held Enter dispatched with `repeat: true` (hazard 8);
      the press read as a cancelled `mousedown` on the list's box and on
      the content's own padding beside it; `aria-expanded` with no listbox
      under a pending, a failing and an empty list; in an assigned run's
      first load and after a failed one (the lazy answer DEFERRED and the
      fetch FAILED, hazard 2) ArrowDown and a typed letter leave the cursor
      nowhere, nothing named and the assignment untouched; the create row
      raised on the empty note by a typed name: named, the one selected,
      Enter creates and assigns.
- [ ] 3.2 The guards of pin 9 stay green, unedited where they hold.
- [ ] 3.3 The mutants of design 5 by hand, each restored and logged (A9):
      the landing moved back into `onOpen`; an option's `tabindex`
      dropped; the descendant dropped; the descendant naming an index past
      the list; `aria-selected` on the pick's row; the home dropped to the
      first row; the settle bound to the open alone; the settle dropped;
      the wrap, the scroll and the repeat guard dropped; the press's
      default restored; `aria-expanded` pinned true; the cursor bound to the
      options alone (the settle, the arrows and the descendant reading the
      options, not the rows rendered).

## 4. Z3: the journey (`web/tests/journey/milestone-picker-keyboard-model.e2e.ts`)

- [ ] 4.1 Its own world through the public API in a `beforeAll` and
      removed in an `afterAll` (hazard 5): a testrun and eight milestones
      by the stamp; every cell reads its facts before it acts (the
      options and their order, the run's assignment, the list's overflow:
      `scrollHeight` over `clientHeight`, hazard 10).
- [ ] 4.2 Pins 1, 2 and 3 at 1440 with a fine pointer and at 390 with
      touch, in both themes (hazard 6): the landing by a click (a tap at
      390), Enter and Space, the ring read after the keyboard's open; the
      Tab order (the landing after the trigger read as a fact while the
      panel is open); the named cursor under the arrows and the hover in
      an overflowing list (the scroll read).
- [ ] 4.3 Pin 1's lane cell at 1440: the unassigned runs lane's picker
      lands on the field; Tab closes onto the next row's link.
- [ ] 4.4 Pins 4 to 8 at 1440 in both themes: home on an assigned run's
      first open and on an unassigned run (the writes read back through
      the API and reset: hazard 9); the search letter by letter and the
      create option (the journey's own milestone, created and removed);
      from nowhere, the wrap, the held Enter (hazard 8); the press on the
      gap (hazard 7), on the content's own padding beside the list and on
      a row; the empty state on a fixture project of the journey's own, the
      create row raised on its empty note by a typed name; axe over the
      panel at every impact level in each state, gated at ZERO violations.
- [ ] 4.5 The mutants of design 5, pins 1 to 8, by hand, each restored
      and logged (one build per mutant, served on the lane's port; pin 8's
      journey cells among them: the empty state, the create row raised on
      its empty note).

## 5. Z4: the spec block

- [ ] 5.1 The ONE MODIFIED block lands as cut (the main block's 38 lines
      kept, none dropped): the master re-verifies it against
      the main spec as the landing finds it (cut at `d048ecb4`; RE-CUT
      after any change that edits the block or lands before this one:
      design 9).

## 6. The lane's gates

- [ ] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/milestoneCombobox.spec.ts tests/reportHeadSubRow.spec.ts
      tests/statusContrast.spec.ts --maxWorkers=2`) green whole.
- [ ] 6.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 6.3 `openspec validate fix-milestone-picker-keyboard-model --strict`
      green.
- [ ] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [ ] 6.5 `./devtool typos` at the dictionary's recorded count.
- [ ] 6.6 The AFTER pairs (design 10): the cells of 1.3 shot again.
      ORACLE: the house ring on the field after a keyboard open at 1440
      and at 390 in both themes (the spec lane's `shots/c1-open-*` show
      the emulated look); the picker closed unchanged.
- [ ] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [ ] 7.1 The reviews at design 10's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.2 The block re-verified byte-exact against the main spec as the
      landing finds it; landed in its order (design 9).
- [ ] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty; the
      journey battery whole (the standing `listbox-hosts-kind.e2e.ts`
      cells of the milestone picker read green under the model). The web
      surfaces: the run page's report head, the Milestones page's
      unassigned lane.
- [ ] 7.4 The ledger lines (A12): the finding of the listbox hosts' spec
      review (its risk 5) closed by this change's commit; design 7's
      findings before the master, each with its measure.
- [ ] 7.5 Archive the change.
