# Tasks: fix-markdown-editor-drag-fill-words

Lane law (AGENTS.md): every command through the devtool (`dev check`, the lane gate; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; the devtool's `dev test` is Go's and runs no vitest). The spec lane put the spec, the fix and the pins on one branch as the prototype (`tme-spec`, a clone); the implementation lane delivered the fix and the pins, byte-identical to the prototype's, on `tme-impl` (a clone over `bbb56c21`), the branch the master lands by strict pathspec; the committed tree is re-checked there. Code by symbol; test mechanics are the implementer's (A4). Three zones (design 5). THE ORDER: this change lands BEFORE the scanner change (`fix-l21-scanner-class-fills`), whose widened scan must read zero on the tree. An item that outgrows its brief RETURNS to the master (a fifth muted word elsewhere, a false red on another site: reported with its shape, never listed, never waived, never fixed beside).

## 0. The baseline

- [x] 0.1 The tree at the tip `91ab8484` read as the scanner change's handoff names it: the fill rule (`.tme.dragging`), the bound class (`:class="{ dragging }"`), the four muted rules inside the filled element, the two icon-only controls.
- [x] 0.2 The landed L21 reads 0 at HEAD; the WIDENED L21 (the scanner change's own `scan.ts`, imported read-only) reads 4 on this tree, all four `TorMarkdownEditor.vue`'s (its rules at lines 607, 687, 692, 708): the baseline.
- [x] 0.3 THE BEFORE PAIR (design 0), read once before the first edit: the four words' computed colour on the dragging composite, both themes at 1440 and 390, a real drag-over with the pointer (`measure.mjs`, `evidence-tip/`).

## 1. Z1: the step-ups (design 2)

- [x] 1.1 `TorMarkdownEditor.vue`: after `.tme-note`, ONE rule of four lines, each selector leading its own, `.tme.dragging .tme-preview-empty`, `.tme.dragging .tme-bytes`, `.tme.dragging .tme-hint`, `.tme.dragging .tme-note`, reading `color: var(--color-text-secondary)`, with its comment.
- [x] 1.2 Nothing else: every plain rule keeps `--color-text-muted`; no template, script, markup or copy edit; the step-up names the token, never a literal, an `inherit`, a pseudo-class or an attribute (the step-up line's shape on every part).

## 2. Z2: the pins (design 4)

- [x] 2.1 P1: the fill (`.tme.dragging` paints `--color-accent-bg-subtle`).
- [x] 2.2 P2: the source law (each step-up names the secondary token; each plain rule keeps the muted one), read by a local list-aware reader.
- [x] 2.3 P3: the four are every muted word the file holds (its muted rules are exactly the four and the two icon-only controls; each word's step-up is read).
- [x] 2.4 P4: the state the step-up rides (`dragging` set by `dragover`, cleared by `dragleave` and by `drop`).

## 3. The evidence

- [x] 3.1 THE AFTER PAIR: the same probe on the fix's frozen binary over the same clean seed (`evidence-fix/`, its `painted.txt`): the four read secondary in every cell, the three on the fill at 8.37:1 dark and 6.01:1 light by the painted pixel, muted again at rest and after the release.
- [x] 3.2 The mutants M1 to M10, each applied, run, logged and reverted (`mutants/`); the tree byte-identical to the fix after each.
- [x] 3.3 The widened L21 over the tree, the editor swapped per variant (`widened-scan-main.json`): the tip 4, the fix 0, M5 1, M8 1, M1 4.
- [x] 3.4 The pairs read by eye: the before and the after crops, both themes and widths.

## 4. The gates (the lane's, by hand, each logged)

- [x] 4.1 The editor's spec green whole (15 of 15).
- [x] 4.2 The LAW specs by file: `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`, green whole (123 passed, 1 skipped: the seed-mode test, by design); the comments layout spec beside them (15 of 15).
- [x] 4.3 `bash scripts/token-lint.sh` green.
- [x] 4.4 `vue-tsc -b` green; eslint green on the zone.
- [x] 4.5 `openspec validate fix-markdown-editor-drag-fill-words --strict` green.
- [x] 4.6 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included (read over the STAGED files: the gate lists the tracked tree).
- [x] 4.7 `./devtool typos` green (2 findings, both pre-existing elsewhere, at the recorded count).
- [x] 4.8 `dev lint`, once, at the very end (the void-directive guard over 1,237 Go files, golangci-lint 0 issues).
- [x] 4.9 THE WEB GATES AT EVERY LANDING, named for the master's committed-tree check: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`). WEB SURFACES: the case view's comments composer (`/projects/demo/testcases/<id>?tab=comments`) and the editor's other four placements (the description editor, the edit and the two reply composers), all five the same component.
- [x] 4.10 The UI review's cells: a real drag-over on the composer with the four words together (design 0's state), both themes at 1440 and 390; the pairs under the lane's logs.

## 5. The landing (the master's)

- [x] 5.1 The reviews: the spec review opus; the code review sonnet (product code: a component's style) in parallel with the opus UI review (A10); one fix round answering both.
- [x] 5.2 THE ORDER: this lands first; the scanner change's MODIFIED block of the same requirement is re-cut on the main spec as its landing finds it (its task 7.2), this change's paragraph and scenario kept.
- [x] 5.3 The ledger line (A12); design 8's two queued items carried verbatim to their owners (the scanner change's Z3; the design system's zone), never dropped.
- [x] 5.4 Archive the change.
