# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". THE BATCH LAW (A16 to A19, the owner's ruling of
2026-12-10): ONE lane implements the seven items as ONE batch over one zone
map (design 9), each item keeping its own pins and its own named mutants;
the spec is reviewed before any implementation (round 1 on GLM-5.4 by
A19); the code review and the UI review run in parallel on ONE commit
(A10); a fix-first verdict gets one fix round to the same implementer
(A7); implementers never commit: the master lands by strict pathspec and
re-checks the committed tree (A17). An item that outgrows its brief STOPS
at the point of noticing and returns to the master with its count; never
widen a zone on your own call. Commands go through the devtool, never raw
`npm` or `pnpm`; never an install through the symlinked `web/node_modules`;
build the web by the recipe's own steps by hand when a server of your own
is needed; `dev lint` ONCE, at the end. Symbols, not line numbers (A4); the
test mechanics are the implementer's. THE ORDER: item 1 (a P2 live on the
phone), then 7 (the scan's before-red is taken FIRST, on the unfixed
tree), then 2 to 6. The pins are written FIRST and run RED on the tip
(the RED oracle of each, design 8).

## 0. The spec lane (done before this spec's review)

- [x] 0.1 Measured by the lane on the tip `57c0528d` (binary sha256
      `442f39b910d08a9c`, port 8978, a clean seed) and RE-MEASURED by its
      continuation on its own server (a clean seed with the journey seed,
      the same recorded binary of the same `web/src`), at 390 touch, 820,
      1024 and 1440 in both themes: the record
      `~/.tmp-ci/phn-spec-logs/cont/` (its `README.md` names every file,
      every number of design 1 to 7).
- [x] 0.2 Item 2 RULED the host's (the engine's opt-in shift, its doc
      "Hosts pass the prop"; the A/B on the same report; the after
      emulated with the engine's own arithmetic); nothing returns to the
      popover-engine batch.
- [x] 0.3 Item 4's two spans found on the way (Shift+F; the sheet's step
      popping its layer) measured and absorbed; the focus landing on the
      layer root measured and RETURNED (the registry's sheet shares it).
- [x] 0.4 Item 5's sweep taken to 124 engine panels; the description
      popover's cap ruled (the shift alone pushes it past the other edge:
      measured); the sub-44 reads returned with their numbers.
- [x] 0.5 Item 7 measured (the source, the built chunk, the live row at
      1440 and 390); the scan over the tree prototyped: TWO files carry
      rules after their last `</style>` (the second reported to the
      master); the second file's surface measured before and with its
      rules emulated; the membership defect found and returned.
- [x] 0.6 The five MODIFIED blocks cut by `cont/build-deltas.py` (each
      old span asserted once in the main spec; the lost words printed and
      classified: the kind's spans alone; the two design-system blocks
      additions only).

## 1. Item 1: the Attachments preview below wide (Z2, Z1, Z8)

- [ ] 1.1 The journey cell `web/tests/journey/report-attachments-sheet.e2e.ts`
      written FIRST, on a journey-owned run with globals (the public API;
      never a seeded run), both themes by the H1 recipe, 390 with touch;
      the fetch guard (`clean`) at each step. ORACLE on the tip: RED: the
      tap bands the row, no `detail-sheet`, the hash stays
      `#tab=attachments`.
- [ ] 1.2 The unit file `web/tests/reportAttachmentsSheet.spec.ts`
      written FIRST (the stubbed-MediaQueryList pattern of
      `reportDetailSheet.spec.ts`). ORACLE on the tip: RED: no sheet at
      compact or narrow; `parseReportHash` and the kind reader name no
      Attachments kind.
- [ ] 1.3 Z2 (`reportHash.ts`): the kind reader (the id's own grammar);
      the pick writer carries the pick's own tab; the fold's and the
      drop writer's shapes; the module's doc gains the second kind.
      ORACLE: the grammar cells green; `reportHashRid` and the two
      standing readers (`attachmentBack.spec.ts`, `reportDetailSheet.spec.ts`)
      green, unedited.
- [ ] 1.4 Z1, the write and the read: `selectAttachment` writes the pick
      (a push with no test open, a replace under one; the toggle
      replaces it away); the route watcher applies the Attachments-kind
      pick to `selectedAttachmentId` once the run's detail envelope has
      landed and its rows name it, and clears a pick no row names by a
      replace; the fold reads the kind. ORACLE: the writers' cells green,
      row by row (history lengths read).
- [ ] 1.5 Z1, THE KIND RULE over every reader: the default tab, the two
      tab-local "shown" flags, the sheet's title, label and back name,
      `settlePick` (the Defects hand-off and auto-pick read the Defects
      kind alone; the Attachments clear is its own), `dismissPick` (the
      URL's pick whatever its kind), `onDefectOpenDefect`'s rewrite, the
      header back's ladder and label, the Overview verb, the tab click
      (leaving the Attachments tab keeps the pick). ORACLE: the kind
      rule's cells green (each named mutant of 1.9 reds its cell).
- [ ] 1.6 Z1, the sheet's payload: below wide the one `TorSheet` carries
      `run-attachment-preview` (the `AttachmentChip` expanded) for the
      Attachments-kind pick, `back-name="Attachments"`,
      `label="Attachment preview"`, no title, no pager cluster; the wide
      plane as before. ORACLE: the journey cell green at 390 (the sheet
      over the mounted list, Back and Forward, Enter and Escape with the
      focus return, the entry unbanded, the share link at every tier, the
      kept pick, the toggle's replace).
- [ ] 1.7 The mutants (A9), each applied, run, restored, the checksum
      logged: design 1's nine (the payload unmounted below wide; the ref
      alone; a push for a dismissal; the kind read from the tab; the
      auto-pick suppressed; the auto-pick's dismissal dropping the pick;
      the clear dropped; the fold dropped; the tab click dropping the
      pick).
- [ ] 1.8 The standing pins: `testRunReport.spec.ts`'s toggle cell green
      (its second click now a replace); `reportDefectsSheet.spec.ts`,
      `reportBackNavigation.spec.ts`, `reportDetailSheet.spec.ts`,
      `mobileReportCompact.spec.ts` green, re-pinned ONLY where an
      assertion names the old view-state law or carries a fixture id the
      kind reader classes otherwise (`reportBackNavigation.spec.ts`'s
      `pick=dfx1`: a bare id reads as an attachments pick; `dfc_…` keeps
      it the Defects pick; each re-pin listed in the
      handoff with its before and after).

## 2. Item 2: the attach picker's panel (Z3)

- [ ] 2.1 The journey cell (the battery's `run-switcher-popover-390.e2e.ts`
      family or a sibling; never `entityIdPrefixOnFill.e2e.ts`, the
      contrast batch's Z7), 390 touch, both themes, both mounts (the
      report detail's Defects tab; the case view's Test runs tab): the
      panel wholly inside at the gutter, the page no wider, at open and
      with a search answered. ORACLE on the tip: RED: [-25, 349] and
      [-9, 365].
- [ ] 2.2 Z3: `shift-into-view` on the host's `TorPopover`. The unit
      cell: the popover reads `shiftIntoView` true. ORACLE: green; the
      panel at the gutter.
- [ ] 2.3 The mutants: the prop dropped (the journey reds with both
      numbers); the shift on the card instead of the wrapper (the page
      widens: the engine's L38 cell reds).

## 3. Item 3: the filter bar's plus verb (Z4)

- [ ] 3.1 The unit cells in the filter's family (`torFilter.spec.ts` and
      its picker spec), written FIRST: a pointer click dispatched so the
      bar would flip (the focus move modelled) lands on the verb; Enter
      opens; the typed-then-plus road opens. ORACLE on the tip: RED on
      the pointer cell.
- [ ] 3.2 Z4: `@pointerdown.prevent` on the `filter-add` verb (the +N
      counter's guard), its comment naming the class. ORACLE: the cells
      green; the journey cell at 390 touch and 1440, both themes: a real
      tap and a click mount the picker with its search focused (RED on
      the tip by the lane's own measure; the cell is written first).
- [ ] 3.3 The mutants: the guard dropped (the pointer cells red); the
      guard MOVED to the click (`@click.stop.prevent`, the pointerdown
      guard dropped: the press flips the bar as on the tip, the verb dead);
      a `.prevent` ADDED beside the guard is NO mutant (preventDefault on a
      click cancels no handler; measured: every cell green); the +N verb's
      own guard dropped reds NO cell (measured on a mutant build twice: the
      +N step passes, the bar's own click re-focusing the input; the guard's
      pin, a unit cell in the filter family, is queued).

## 4. Item 4: the pane's titled keys and the sheet's step (Z1, Z8)

- [ ] 4.1 The unit cells (a new `reportPaneKeys.spec.ts` or the lane's
      own file) written FIRST: the keydown's dispatch per state (the
      defect detail owning the pane: ← → Escape Shift+F act; a test
      selected: the test pager's law unedited; the guard: a field or a
      tab strip keeps its arrows); the open gate true across a step.
      ORACLE on the tip: RED.
- [ ] 4.2 Z1: the pane's keydown branches on the defect-detail state
      before the `selected` guard; Escape runs `onDefectDetailClose`'s
      ladder and never a consumed press; Shift+F toggles
      `defectDetailFull`. ORACLE: 4.1 green; the journey cell at 1440,
      both themes, focus on the pane's bar: → 2 / 2, ← back, Shift+F,
      Escape's ladder.
- [ ] 4.3 Z1, the step keeps the sheet open: the image and the URL agree
      at every render across a step (the write leads and the watcher
      applies the image, or a pending pick holds the gate). ORACLE: the
      gate cell green; the journey cell at 390 touch: after a tap into
      the body → ← → each step with ONE layer root (the frame sampler)
      and the focus kept; the pager's Next likewise. RED on the tip (two
      roots).
- [ ] 4.4 The mutants: the `selected` guard restored over the whole
      handler; the Escape ladder collapsed to the dismissal; the arrows'
      guard dropped; Shift+F dropped; the eager image restored before
      the write.

## 5. Item 5: the sweep's findings and its standing pin (Z5, Z6, Z8)

- [ ] 5.1 The journey sweep `web/tests/journey/audit-phone-panels.e2e.ts`
      written FIRST: every visible `aria-haspopup` trigger on the key
      surfaces (design 5's list) opened at 390 with touch in both themes;
      the filter's verb opened by keyboard or by pointer once 3.2 lands;
      the cell seeds its own board, group and saved filters through the
      public API (idempotent) and hides nothing; each panel inside at the
      gutter, the page no wider, none clipped. ORACLE on the tip: RED
      naming `milestone-trigger` ([72, 422]) and
      `tor-page-header-desc-more` ([-12, 378]).
- [ ] 5.2 Z5: `shift-into-view` on the milestone combobox's popover. Z6:
      the description popover's content capped at the phone tier
      (`min(60ch, calc(92vw - 26px))`, ungated on the content's rule since
      fix round 1 — it binds below 550 — the card's chrome named in a
      comment) and `shift-into-view` on its popover.
      ORACLE: the sweep green; the unit cells: both popovers read
      `shiftIntoView` true; the description panel spans at least 90vw
      (92vw landed) at 390.
- [ ] 5.3 The mutants: the shift dropped from each host (the sweep reds
      with its number); the cap dropped (the description panel shifts
      past the RIGHT edge: the sweep reds naming it); the cap re-gated
      under a 640 line (the primitive's standing pin reds: the house's one
      line); the sweep's reader narrowed to the card's paint alone (the
      wrapper's overhang missed).

## 6. Item 6: the stuck hover (Z7)

- [ ] 6.1 The journey cell (the battery's `ds-runs-narrow.e2e.ts` family),
      390 touch, both themes: a real tap on a group head's toggle expands
      the group and the toggle's computed background reads transparent at
      rest; the 1440 mouse pair: hover paints the fill, leaving clears
      it. ORACLE on the tip: RED (23 of 24 fresh contexts; a miss is the
      node's re-key: re-run, never loosen).
- [ ] 6.2 The unit cell reading the SOURCE through the house's rule
      reader: `.ghead-toggle:hover` and `.gnarrow:hover` stand inside a
      `(hover: hover)` media block; `.grow:hover` and the two base rules
      `.ghead-toggle` and `.gnarrow` outside it. ORACLE on the tip: RED.
- [ ] 6.3 Z7: the `@media (hover: hover)` guard around the two rules.
      ORACLE: both cells green; the desktop baselines unchanged.
- [ ] 6.4 The mutants: the guard dropped (the journey reds); the guard
      wrapped around the whole control block (the two base rules lost at
      the phone tier: the unit cell reds naming them).

## 7. Item 7: the dead rules and the scan (Z9, Z10, Z11, Z12, Z13)

- [ ] 7.1 THE SCAN FIRST, on the unfixed tree: the new law in
      `web/tests/designLaw/laws.ts` (the next free id in `LAW_IDS`, its
      doc comment: NO RULE OUTSIDE A STYLE BLOCK) and its reader in
      `scan.ts` (design 7's grammar: top-level blocks, comments not text,
      any other text a violation naming file and first line; a stray
      closer, a nested or an unclosed style block). Its fixtures in
      `designSystemLaw.fixtures.spec.ts`: the pair and the near shapes.
      ORACLE on the tip: the corpus cell REDS naming
      `web/src/components/report/ComposedResultDetail.vue:3927` and
      `web/src/components/settings/FilterGroupsEditor.vue:582`; the
      fixture pairs green.
- [ ] 7.2 The registry cells re-pinned (`designSystemLaw.spec.ts`'s "the
      registries" cell, its ratchet describe's title, the fixtures spec's
      registry cell): `LAW_IDS` names the new law; the corpus cell for it
      modelled on L38's (the corpus reads ZERO, its known lists and
      waivers empty), with its SELF-CHECK leg: the scan over the
      offending fixture reds in the same test.
- [ ] 7.3 THE COMPUTED-STYLE CELL (a new unit file beside the detail's
      specs), written before the move: the component's style BLOCKS
      injected into the document (never a slice from `<style` to the end
      of the file), a `.tags-below` element computing `display: flex`,
      `flex-wrap: wrap`, `gap: 8px`, `padding: 0 24px`, `min-height: 22px`.
      ORACLE on the tip: RED (`block`, `normal`, no padding).
- [ ] 7.4 Z9: the `.tags-below` base rule moved inside the last style
      block, as written; Z12: `composedResultDetail.spec.ts`'s item 8
      cell re-cut in the same change (the first batch made it read the
      base rule from the tail after the last `</style>`; the read moves
      to the style block's non-media region; `gap: 8px` and the media
      read kept). ORACLE: 7.1's corpus cell green for the file; the move
      ALONE reds that cell (`walkFlat(tail)` reads no rule: the
      tripwire) and the re-cut greens it; 7.3 green; the journey
      tags-row cell (a journey-owned run with
      tags, 1440 and 390, both themes): the row flex, the chips 8 px
      apart, the padding 24 and 12.
- [ ] 7.5 Z10: `FilterGroupsEditor.vue`'s nine rules moved inside its
      style block, as written. ORACLE: the corpus cell green; the
      Settings' Filters pair taken for the UI review (design 7's before
      and after at 1440 and 390, both themes).
- [ ] 7.6 Z13: `DESIGN.md`'s law list and `web/STYLEGUIDE.md`'s law
      paragraph name the new law (one sentence each, the remedy named:
      the move).
- [ ] 7.7 The mutants: the rule left outside `</style>` (the corpus cell
      reds naming file and line; the computed-style cell reds; the
      re-cut item 8 cell reds; the journey reds); the scan's arm dropped (the fixture pairs and the
      self-check leg red); the gap changed to 4px in the move (the
      computed-style cell reds: the owner's pass); the second file left
      as it is (the corpus cell reds naming it).

## 8. The journeys' grammar sweep (the lane-worker law)

- [ ] 8.1 Grep `web/tests/journey/` for the old grammar before the
      handoff: every cell that names the Attachments tab's view-state
      pick, a `#tab=attachments` hash beside a picked row, the plus verb
      opened by a dispatched click, or the sheet's step is re-pinned.
- [ ] 8.2 The standing journeys green and unedited where they name none
      of it: `report.e2e.ts` (the honest-back ladder),
      `report-defects-sheet.e2e.ts`, `attachmentBack.e2e.ts`,
      `attachments.e2e.ts`, `run-switcher-popover-390.e2e.ts`,
      `milestone-picker-keyboard-model.e2e.ts`, `ds-milestones-list.e2e.ts`.
      The whole battery is the master's quiet window.

## 9. The lane's gates

- [ ] 9.1 The unit slice by file, by hand (`node_modules/.bin/vitest run
      <spec> --maxWorkers=2` from `web/`): every new and re-pinned spec
      green whole; `designSystemLaw.spec.ts` and
      `designSystemLaw.fixtures.spec.ts` green with the new law.
- [ ] 9.2 `dev build` green (vue-tsc included); `dev check` per the box.
- [ ] 9.3 `openspec validate fix-phone-tier-report-and-picker-defects --strict`
      green; the five blocks re-derived by `cont/build-deltas.py --check`
      against the main specs as the landing finds them (a drifted span
      fails the script loudly).
- [ ] 9.4 `bash scripts/check-vocabulary.sh` and `./devtool typos` (the
      recorded count 2) green over the tree, the change's own files
      included.
- [ ] 9.5 `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`): the landing's web gates; the ratchet
      lists stay empty.
- [ ] 9.6 `dev lint`, once, at the end.

## 10. The evidence (design 8; rule 8)

- [ ] 10.1 The pairs on the lane's own server, both themes, 1440, 820 and
      390: the Attachments sheet (the entry, a picked file, a picked
      capture, the keyboard, Back and Forward, the share link at wide);
      the attach picker on both mounts; the plus verb's picker open by
      pointer; the pane's keys (a filmstrip or the sampler's numbers for
      the step); the two panels of the sweep at the gutter; the group
      head's toggle after a tap; the tags row and the Settings' Filters
      section before and after. Every hit measured with
      `elementFromPoint` where a floor is named.
- [ ] 10.2 The before shots of record: `~/.tmp-ci/phn-spec-logs/cont/`
      (the tip's numbers and shots of design 1 to 7).

## 11. Reviews and landing (the master)

- [ ] 11.1 The spec's rounds (A5, A6, A19); the code review and the UI
      review at A19's tiers on one commit; one fix round answers both.
- [ ] 11.2 The landing by strict pathspec over design 9's zones; the web
      gates on the committed tree (9.5); the battery in the quiet window
      (8.2); the train's one check (A17).
- [ ] 11.3 The returns before the master: the layer-root focus landing
      (an engine question); the filter groups membership defect (server
      and settings); the sub-44 controls outside the floor's table.
- [ ] 11.4 Archive the change.
