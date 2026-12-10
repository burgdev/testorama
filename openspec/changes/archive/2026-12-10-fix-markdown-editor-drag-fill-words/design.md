# Design: fix-markdown-editor-drag-fill-words

Read with the proposal. THE GRAMMARS ARE THE SCANNER CHANGE'S
(`fix-l21-scanner-class-fills`): this change steps ONE site's four words in the
step-up line's shape and records where drag-over joins the law. Code by symbol.

## 0. The measure (the tip `91ab8484`; `measure.mjs`, `evidence-tip/` under `~/.tmp-ci/tme-spec-logs/`, never committed)

Four cells (dark and light, 1440 and 390), a fresh context each, the four words
rendered together in the case comments composer (a file held through the real
file input, the body then cleared, Preview over the empty body, an over-cap pick
for the notice); the mouse presses a draggable helper and travels to the
composer: every DragEvent trusted, `dragging` on the root while read, no file dropped.

| The words | Where they sit | Dark | Light |
|---|---|---|---|
| the four, at rest (muted) | the root's `--color-bg-primary` | 7.72 | 5.75 |
| `.tme-bytes`, `.tme-hint`, `.tme-note`, dragging (muted) | the accent mix over the CANVAS, painted `rgb(17, 42, 33)` / `rgb(208, 223, 225)` | 6.74 | **4.47** |
| the same three, after the fix (secondary) | the same pixel | 8.37 | 6.01 |
| `.tme-preview-empty`, either state (muted) | `.tme-preview`'s opaque canvas | 8.22 | 5.19 |

THE BRIEF'S NUMBERS (6.24 dark, 4.98 light) are the accent fill composited over
`--color-bg-primary` (the contrast gate's walk convention), reproduced to the
digit. ON THE PAGE `.tme.dragging`'s `background` shorthand REPLACES the primary
surface and the section chain to the body is transparent: the base is the canvas,
and the light theme's three words read UNDER AA by the painted pixel (4.47; the
gate's sRGB blend says 4.52). The ruling does not turn on it; the record does.

## 1. The ruling: drag-over joins the law's transient list

THE LIST is the grammar's conditional pseudo-classes (`:hover`, `:focus`,
`:focus-within`, `:active`, `:visited`; the scanner's `CONDITIONAL`, the scanner
change's G4): the arm does not read the fills they toggle. HOVER WAS RULED INTO
the law beside the arm (2026-12-09): each landed site's step-up rule carries
its hover part and its keyboard-focus twin. DRAG-OVER JOINS THAT LIST as
hover's sibling (a pointer state a reader passes through), its words stepped
the same way. TWO CONSEQUENCES, kept apart:

1. THE ARM'S LIST DOES NOT MOVE. Drag-over arrives through a CLASS
   (`{ dragging }`), a token the element carries at times: the widened arm
   reads the fill as one at rest and flags the four. No class joins `CONDITIONAL`
   (the scanner's change, and it would leave the words muted).
2. THE FIX IS THE STEP-UP, in the step-up line's shape (G5), so the scanner
   change lands reading zero.

WHERE IT IS SAID: `design-system`'s law requirement ("The ratchet's known lists
are empty and the audit-cluster-2 debt is closed"), the one carrying the grammar
lines: one paragraph after G2's line (the transient list, the hover ruling, drag-
over joined, the editor's four) and one scenario. A PURE ADDITION.

## 2. The fix (the style block alone)

One rule after `.tme-note`, four lines, each selector leading its own (the
landed sites' spelling, `fix-l21-muted-words-on-class-fills` task 1.7):

    .tme.dragging .tme-preview-empty,
    .tme.dragging .tme-bytes,
    .tme.dragging .tme-hint,
    .tme.dragging .tme-note {
      color: var(--color-text-secondary);
    }

Read on each part as G5 reads it: two class-only compounds (`.tme.dragging`,
the fill rule's class set; then the word's own class), three classes against the
plain part's one, a colour of its own (neither the muted token nor `inherit`),
at rest; no contender, no muted id; one placement, one step-up. The words step
ONLY under the class: at rest every plain rule keeps muted.

## 3. One word never touches the fill

`.tme-preview-empty` sits on `.tme-preview`, whose `background:
var(--color-bg-canvas)` is opaque and hides the root's fill: by the pixel it is
muted on canvas, licensed; by the letter a muted rule inside the filled element
(the arm cannot read an intermediate opaque pane). RULED WITH THE OTHER THREE.
Its step moves one pixel state: "Nothing to preview yet." reads secondary on its
canvas while a file is dragged over the composer (10.21 dark, 6.97 light). A
grammar line for "an opaque pane ends the fill" is the scanner's to make, if
ever; never a waiver here (hard rule 9).

## 4. The pins and their mutants (A4)

In `web/tests/torMarkdownEditor.spec.ts`, one `describe`: the file's own style
read by a local list-aware reader (a selector in ANY position of its rule's
comma list; the last rule wins; comments blanked).

| # | The pin | The mutant that reds |
|---|---|---|
| P1 | the fill: `.tme.dragging` paints `--color-accent-bg-subtle` (the pin stays honest about what the step-up answers) | M9 the fill rule's token swapped for a surface token |
| P2 | the source law: each of the four step-ups names `--color-text-secondary`; each plain rule keeps `--color-text-muted` | M1 the step-up rule dropped; M2 one part dropped (`.tme-note`); M3 its token swapped for a literal; M4 a plain rule stepped wholesale; M5 the step-up respelled with an intermediate compound (`.tme.dragging .tme-row .tme-hint`) |
| P3 | the four are every muted WORD the file holds: its muted `color` rules are exactly the four and the two icon-only controls (`.tme-tool`, `.tme-file-x`), and each word's step-up is read | M8 a fifth muted word added (`.tme-extra`: its rule and an element in the template) |
| P4 | the state the step-up rides: `dragging` absent, set by `dragover`, cleared by `dragleave`, set again, cleared by `drop` | M6 the `@dragleave` binding dropped; M7 `onDrop` no longer clearing it; M10 the `:class` binding dropped |

M5 and M8 keep the widened scan's hit too (section 6); every mutant is applied, run, logged and reverted in the clone.

## 5. The zones

- Z1 THE SITE: `web/src/components/markdown/TorMarkdownEditor.vue`, its `<style scoped>` block alone.
- Z2 THE PINS: `web/tests/torMarkdownEditor.spec.ts`.
- Z3 THE SPEC: `openspec/changes/fix-markdown-editor-drag-fill-words/**` and its design-system delta.
- NOT TOUCHED: `web/tests/designLaw/**`, `web/tests/statusContrast.spec.ts`
  (the measured walk), `web/tests/designSystemLaw*.spec.ts`, the token sheets,
  `web/STYLEGUIDE.md` and `web/styleguide/audit.md` (the scanner change's Z3),
  the editor's other placements (`CaseCommentsPanel.vue`,
  `CaseDescriptionCard.vue`: they mount the same component, the fix is theirs).
- SHARED BLOCK: `openspec/specs/design-system/spec.md`'s law requirement is
  the scanner change's MODIFIED block too; this change's is a pure addition
  the master merges first, and that block is re-cut on the main spec as its
  landing finds it (its task 7.2).

## 6. The verification

- THE PAIRS: the same probe on the tip's and the fix's frozen binaries (the
  recipe's steps by hand, the install left out) over one clean seed: the four
  words' computed colour on the dragging composite, both themes and widths.
- THE WIDENED SCAN, read-only from the scanner change's clone
  (`~/.tmp-ci/l21-impl`: its `scan.ts` imported by absolute path into a probe
  excluded from git, over this clone's tree): the tip 4, the fix 0, M5 1, M8 1.
- THE GATES by hand, each logged: the editor's spec; the LAW specs by file
  (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`);
  `bash scripts/token-lint.sh`; `vue-tsc -b`; eslint on the zone; `openspec validate
  --strict`; `bash scripts/check-vocabulary.sh`; `./devtool typos`; `dev lint`
  once at the end. No journey leg reads the composer's colours.

## 7. The risks, and what stays blind

- A PIXEL MOVES, twice: three words step on the drag fill (the light theme from
  under AA), and the preview's empty word steps on its canvas during a drag: both
  last a drag and move toward the reader.
- THE BASE IS THE CANVAS on this page; on another surface (an overlay, a raised
  card) the fill composites over THAT surface. The step-up names the token,
  never a measured colour, and holds wherever the editor is mounted.
- THE INTERMEDIATE PANE stays invisible to the arm: a future muted word inside
  `.tme-preview` is flagged by the letter and stepped, or freed by a grammar
  line (a scanner change).
- THE ORDER: a landing out of order leaves the widened scan reading four; a
  re-cut of the shared block that drops this change's paragraph loses the ruling's place.
- OUTSIDE THE TEXT LAW, named: the icon-only controls keep muted on the fill
  (`.tme-tool`, `.tme-file-x`: glyphs, over the non-text 3:1 at 6.74 and 4.47).

## 8. Queued, with the wording (never absorbed)

- The law's docs, the scanner change's Z3 (`web/styleguide/audit.md`, the law
  section; `web/STYLEGUIDE.md`, the law paragraph), one sentence: "Drag-over is
  hover's sibling (a pointer state a class toggles): the arm reads its fill as one
  at rest and its words step in the step-up line's shape (fix-markdown-editor-drag-fill-words)."
- The contrast gate's measured walk (`web/tests/statusContrast.spec.ts`), the
  design system's zone: four sites for the editor's words on `accent-subtle`
  over the canvas (`.tme-bytes`, `.tme-hint`, `.tme-note`; `.tme-preview-empty`
  with `.tme-preview` as its surface).
