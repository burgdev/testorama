# Step the markdown editor's four muted words up on the drag-over fill, hover's sibling

## Why

THE FINDING (the L21 scanner change's implementation, returned to the
master; its handoff's 6.1 and 6.7):
`web/src/components/markdown/TorMarkdownEditor.vue`'s root carries a
bound `dragging` class (`:class="{ dragging }"`; `@dragover` sets it,
`dragleave` and `drop` clear it) whose rule fills the root with the
accent background (`.tme.dragging { background:
var(--color-accent-bg-subtle) }`), and four muted words sit on that
fill: `.tme-preview-empty` ("Nothing to preview yet."), `.tme-bytes`
("N KB held"), `.tme-hint` ("markdown · Ctrl+Enter posts") and
`.tme-note` (the over-cap notice). True by the letter of the
muted-on-fill law (design-system's L21): each is a muted rule on an
element nested inside a fill rule's element. The landed scan reads zero
there (its template arm reads static classes alone); the widened scan
reads FOUR on the tree, all four this file's.

THE RULING (the master, 2026-12-10): DRAG-OVER IS HOVER'S SIBLING, and
hover was ruled into the law (the hover parts and the keyboard-focus
twins RULED IN, 2026-12-09: `fix-l21-muted-words-on-class-fills`, its
design 4), so the words are stepped.

MEASURED FIRST, on the tip `91ab8484` (a clone; a private server with a
clean seed on port 8957; the probe, its reports and the screenshots
under `~/.tmp-ci/tme-spec-logs/`, never committed; design 0). A REAL
drag-over with the pointer (the mouse presses a draggable helper and
travels to the composer; the browser's DragEvents are trusted), both
themes at 1440 and 390, the four words rendered together in the case
comments composer.

- ON THE PAGE the drag fill is the accent mix over the CANVAS, not over
  the editor's primary surface: `.tme.dragging`'s `background`
  shorthand REPLACES that surface, and the section chain above the body
  is transparent. The painted pixel reads `rgb(17, 42, 33)` dark and
  `rgb(208, 223, 225)` light.
- THE MUTED TIER on that pixel: 6.74:1 dark and **4.47:1 light, UNDER
  AA by the pixel** (4.52 by the gate's sRGB blend, one rounding apart).
  The brief's 6.24 and 4.98 are the accent fill composited over
  `--color-bg-primary` (the contrast gate's walk convention; reproduced
  to the digit under that model). At rest the words read muted on the
  primary surface at 7.72:1 and 5.75:1.
- THE SECONDARY TIER on the same pixel: 8.37:1 dark and 6.01:1 light.
- ONE WORD NEVER TOUCHES THE FILL: `.tme-preview-empty` sits on
  `.tme-preview`'s own opaque canvas (8.22:1 dark, 5.19:1 light),
  licensed at rest. The scanner cannot read an intermediate opaque
  pane; by the letter the word is inside the filled element (design 3).

## What Changes

- **The four step-ups**, in `TorMarkdownEditor.vue`'s style block alone:
  one rule, four lines, each selector leading its own (the landed sites'
  spelling), `.tme.dragging .tme-preview-empty`, `.tme.dragging
  .tme-bytes`, `.tme.dragging .tme-hint`, `.tme.dragging .tme-note`,
  `color: var(--color-text-secondary)`. The step-up line's shape (the
  scanner change's G5: the fill's compound, then the word's, a colour
  of its own, more classes than the plain part), read on every part.
  The plain rules keep `--color-text-muted`; no template, script,
  markup or copy edit.
- **The source pins** in the editor's own spec
  (`web/tests/torMarkdownEditor.spec.ts`): the fill, the four step-ups
  naming the token, the plain rules keeping the muted token, the four
  being every muted word the file holds, and the state the step-up
  rides (`dragging` set on `dragover`, cleared on `dragleave` and on
  `drop`), each with its mutant (design 4).
- **The ruling in the spec**: `design-system`'s law requirement gains
  the law's transient list with drag-over joined (where: design 1) and
  the drag-over scenario.

## Capabilities

- `design-system`: MODIFIED "The ratchet's known lists are empty and the
  audit-cluster-2 debt is closed" (cut from the current main spec; a
  PURE ADDITION: every line kept, one paragraph and one scenario added,
  none dropped).

## Impact

- THE ZONES (design 5): `TorMarkdownEditor.vue`'s `<style scoped>` block
  alone; `web/tests/torMarkdownEditor.spec.ts`;
  `openspec/changes/fix-markdown-editor-drag-fill-words/**`. NO other
  file: not the scanner, not the contrast gate's measured walk, not the
  token sheets, not the law's two docs (the scanner change's Z3, in
  flight).
- THE ORDER: this change lands FIRST (hard rule 9: the lists are empty
  and stay empty; the widened scan cannot land on a tree where it reads
  anything but zero). The widened scan, read-only from the scanner
  change's clone over this clone's tree, reads 4 on the tip's file, 0
  on the fixed file (design 6).
- A SHARED BLOCK: the scanner change's MODIFIED delta edits the same
  requirement (G3 to G6 and their scenarios, a pure addition too); its
  task 7.2 re-cuts its block on the main spec as its landing finds it.
  This change's addition touches no sentence that block edits.
- Queued, never absorbed (design 8): the law's docs sentence
  (`web/styleguide/audit.md`, `web/STYLEGUIDE.md`: the scanner change's
  Z3), and the contrast gate's measured-walk sites for the four words
  (`web/tests/statusContrast.spec.ts`, the design system's zone).
