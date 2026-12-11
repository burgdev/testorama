# design-system Specification (delta)

## MODIFIED Requirements

### Requirement: The ratchet's known lists are empty and the audit-cluster-2 debt is closed

Every known list of every slice SHALL be empty
(`web/tests/designLaw/known/*.json`), and the design-law gate's
closeout block SHALL pin that emptiness with NO recorded-debt
allowance: the audit-cluster-2 record (`AUDIT_CLUSTER2_DEBT`, the 17
L21/L22 entries of S4, S5, S6 and S6b) SHALL be deleted with its
comment and its exactness test. No new waiver SHALL be added for any
of the 17 entries, and no waiver SHALL stand: S6b's L4 waiver (the
filter bar's anchored overlays keeping a local outside-pointerdown
listener while their panels stayed in-root) SHALL be retired, its
record gone from the slice file and the closeout block pinning an empty
waiver list on every slice (it retired with `fix-run-view-filter-card-clipped`,
whose routing of the filter card through `ui/TorPopover` gave the panels
the engine's one outside listener).

The 17 entries' dispositions SHALL be these. THIRTEEN are real
findings (muted text on a fill) and are fixed at their sites by
stepping the text to `--color-text-secondary`:
`ResultDefectLinks.vue` (`.rdl-meta`, on the active candidate's
fill), `SignatureTab.vue` (`.split-sub`), `CaseDescriptionCard.vue`
(`.lkind` inside `.lchip`), `TestRunsView.vue` (`.live-pill.paused`),
`ComposedResultDetail.vue` (`.tag-chip.more-chip`), `RunSwitcher.vue`
(`.rs-search`), `StepRows.vue` (`.shared-note`),
`BoardBareHeader.vue` (`.bchip.pinned`), `DashboardFilterBar.vue`
(`.chip.pinned`), `DashboardTabs.vue` (`.dsheet-note` and
`.more-trigger .tor-nums`), `TorFilter.vue` and `TorFilterLane.vue`
(`.tok.value.emptyword` and `.tok-op` in each), and
`TorFilterPicker.vue` (`.tfp-navchip.dim`). FOUR are misreads of the
scanner, each resolved without a waiver: `CustomRuleControls.vue`'s
`.crc-segbtn.na` is a disabled state (every `.na` button is disabled)
whose selector SHALL spell `:disabled`, the grammar's own exemption;
`CaseDescriptionCard.vue`'s `.dstate` is a misread SITE inside a real
entry (the pinned state's rule sets its own colour and wins on the
filled element); `torMarkdown.css`'s `.tor-md-imagelink::before` draws
a decorative glyph, not text; and the two `.tok-xbtn` rules' `font:
inherit` is a dead reset on an icon-only button and SHALL drop.

The law's grammar SHALL carry two narrow lines, each with its fixture
pair in `designSystemLaw.fixtures.spec.ts` (the exempt shape clean,
the near shape flagged):

- G1 (L21, the template arm): a muted rule's element is not "inside
  a fill" through a fill rule that sits ON that same element, carries
  the muted rule's primary class plus at least one more class in its
  last compound, and declares its own non-muted `color`; the exemption
  SHALL NOT apply when any other rule of the file declares muted text
  on that same compound (a later or more specific rule would win), nor
  through a fill rule with no colour of its own, nor through a fill
  rule on an ancestor; it SHALL hold only when EVERY placement of the
  muted class under a fill comes through such a same-element rule (one
  placement under an ancestor's fill, or under a same-element rule with
  no colour, keeps the hit).
- G2 (L22): a `::before` or `::after` block whose `content` is a
  quoted string carrying no letter and no digit (any script's letters
  and numbers count) draws a glyph, not text, and is outside the text
  law; a pseudo-element whose content carries a letter or a digit
  still flags.

The law's grammar SHALL ALSO carry the four narrow lines of the template
arm's reading (fix-l21-scanner-class-fills), each with its fixture pair
in `designSystemLaw.fixtures.spec.ts` (the exempt shape clean, the near
shape flagged):

- G3 (L21, the template arm reads bound classes): an element's classes
  are its static `class` tokens UNION the tokens its `:class` or
  `v-bind:class` binding states literally: an object literal's keys
  (bare, quoted or shorthand) and the plain string literals standing as
  an array's elements, a conditional's branches or a concatenation's
  operands. A computed key, a bare name, a member or call expression and
  a template literal that interpolates SHALL each state nothing, and a
  literal inside an object literal's value SHALL never be a class. A
  bound token is a class the element carries at times, and the arm SHALL
  read it as present.
- G4 (L21, the fill rules): a conditional pseudo-class (`:hover`,
  `:focus`, `:focus-within`, `:active`, `:visited`) SHALL exclude the
  comma part it sits in alone; the other parts of the same rule stay fill
  rules at rest.
- G5 (L21, the template arm's step-up line): a muted rule whose every
  comma part is compounds of classes alone SHALL NOT be "inside a fill"
  through an ancestor's fill rule when, for every part, the file
  declares a step-up rule (at rest in the part read, declaring a colour
  of its own that is neither the muted token nor `inherit`, on a comma
  part of exactly two class-only compounds: the first the class set of
  the fill rule's last compound, the second the class set of the muted
  part's last compound, counting more classes than the muted part); and
  no other muted rule of the file SHALL hold a contender's part (a comma
  part whose non-last compounds carry every class of the fill rule's
  last compound and whose last compound carries every class of the
  muted part's last compound) and no muted rule of the file an id. The
  exemption SHALL need every placement (a second filled state or another
  filled ancestor without its step-up keeps the hit), and anything the
  line cannot read SHALL keep the hit.
- G6 (the reader): a style comment SHALL be blanked, never cut, and a
  rule's line SHALL be its selector's first character, for L21 and L22
  alike: a violation names the file's own line, and a waiver is read at
  the rule's line or the one above it.

The law's transient list is the grammar's conditional pseudo-classes
(`:hover`, `:focus`, `:focus-within`, `:active`, `:visited`): a fill they
toggle is not a fill at rest, and the arm does not read it. The hover and
the keyboard-focus parts of the stepped sites were RULED IN beside the
arm (the master, 2026-12-09), each step-up rule carrying its own comma
parts for them. DRAG-OVER JOINS THAT LIST as hover's sibling (a pointer
state a reader passes through; the master's ruling, 2026-12-10,
fix-markdown-editor-drag-fill-words), and its words are stepped the same
way. Where a CLASS toggles it (`TorMarkdownEditor.vue`'s `.dragging` on
the markdown editor's root, set on `dragover`, cleared on `dragleave`
and `drop`), the arm reads the fill as one at rest (a bound token is a
class the element carries at times), and the arm's own list SHALL stay
the pseudo-classes' (no class joins it); the four muted words on that
fill (`.tme-preview-empty`,
`.tme-bytes`, `.tme-hint`, `.tme-note`) SHALL read
`--color-text-secondary` through the step-up's shape (the fill's
compound, then the word's: `.tme.dragging .tme-note` and its three
fellows) and `--color-text-muted` at rest. THE ACTIVE MODE PILL's LABEL
on that same fill (`.tme-mode-btn.on`: the nav active ink over its
band, over the segment control's wash, over the drag wash) SHALL read
`--color-text-primary` through the same step-up shape
(`.tme.dragging .tme-mode-btn.on`; fix-contrast-sites-3: the nav
active ink read 4.49:1 light and 4.47:1 dark on the painted drag
stack, under AA; the primary tier reads 8.91:1 light and 6.87:1 dark)
and the nav active ink at rest (5.55:1 light, 5.14:1 dark).

THE LAW's GRAMMAR SHALL ALSO CARRY ONE LINE OF THE FILE's OWN SHAPE (G7
being the queued cross-file arm's letter):
- G8 (the style blocks; a law of its own in the ratchet loop, the next
  free id, its known lists empty by construction): every rule of a `.vue`
  file under `web/src` SHALL stand inside a `<style>` block. The scan SHALL
  read each file's top level: a block opens at a top-level `<template`,
  `<script`, `<style` or custom block and closes at its matching closing
  tag; a comment is not text (HTML `<!-- -->` or block `/* */`: three
  files under `web/src` open with a block comment before their first
  block); any other non-whitespace text outside
  every block is a violation (a selector, a declaration or a stray brace),
  named by the file and the text's first line; a `</style>` with no style
  block open, a `<style` opened inside an open style block and a style block left
  open at the end of the file are violations each. The remedy is the move
  (the rule inside a style block, its values unchanged): the SFC compiler
  drops top-level text in silence, so a rule outside a block never reaches
  the built CSS and no style reader that reads the blocks sees it.

THE LAW's GRAMMAR SHALL ALSO CARRY THREE LINES OF THE TEMPLATE ARM'S OWN
READING (fix-contrast-gate-mechanics; G7, the letter once queued behind
G8's, lands here):
- G7 (L21, the cross-file arm): a component mounted in a `.vue`'s
  template SHALL carry, on the root its template renders, that
  component's own muted root rule. A mount's tag SHALL resolve to a
  component's file by the parent's own import of that name (a default
  or a named import; PascalCase and kebab-case are one comparison key);
  a tag the parent does not import states nothing. A component's ROOT
  BRANCHES are its template's first top-level element and every
  top-level element continuing its conditional chain (`v-else-if`,
  `v-else`), a branch's root being the branch's element when it carries
  a static class and else the first element along its first-child chain
  that does; its ROOT CLASSES are the static classes every root branch
  carries. A MUTED ROOT RULE is a rule of the component's style
  declaring `--color-text-muted` whose every comma part is one
  class-only compound of its root classes. The arm SHALL read the
  rule's class under the mount's placements as the per-file arm reads
  them; a placement on the mount's own element is withdrawn by G1, one
  under an ancestor's fill by G5's line read in the PARENT's file (the
  child's root class the muted part), and no other muted rule of the
  child on that root carries as many classes as the step-up's two
  compounds. A violation SHALL name the parent's file and the mount's
  line, its remedy the step-up in the fill's own file or the child's
  root carrying its ink: never a list and never a waiver. The arm reads
  fills at rest alone (the transient list): a hover-only fill yields no
  placement and needs no step-up. NOT READ, each a limit: a muted rule
  on a class only some root branches carry; the child's muted rules on
  descendants; a component whose root branches share no class; a fill
  of a grandparent.
- THE OWN BACKGROUND (L21): a muted block's own `background` SHALL
  withdraw a placement under a fill ancestor only when the declared
  value is a surface: one `var(--color-bg-…)` token, or an opaque
  colour literal (a 3- or 6-digit hex, a named colour that is no
  keyword). `none`, `transparent`, the keywords, an alpha literal, a
  function and any other token SHALL keep the placement (the ancestor's
  fill is the ground, whatever the wash); a placement on the muted
  element's own element through its own fill rule is withdrawn as
  before.
- THE MUTED RULE's KEY (L21): a muted rule whose every comma part is
  class-only compounds joined by the descendant combinator SHALL read
  the placements of the words-bearing elements carrying every class of
  a part's last compound, their ancestors carrying in order the classes
  of that part's earlier compounds, every part read; any other part (a
  type, an id, an attribute, a pseudo-class, another combinator) keeps
  the landed reading: the first class token of the rule's last part's
  last compound.

#### Scenario: Every known list is empty

- **WHEN** the closeout block runs over the twelve slice files
- **THEN** each known list is empty, no waiver stands on any slice
  (S6b's L4 retired with the filter card's routing), and no allowance
  names a recorded debt

#### Scenario: The filter bar's outside listener stays retired

- **WHEN** the L4 scan reads `TorFilter.vue` after the filter card rides
  the popover engine, and the closeout block reads the S6b slice file

- **THEN** the file adds no document or window `click`, `pointerdown`,
  `mousedown` or `touchstart` listener and the S6b slice carries no
  waiver; with the component's own outside listener put back the L4
  ratchet fails naming the file, and with its waiver record put back
  the closeout block fails on the waiver list

#### Scenario: A real site put back to muted reds the gate

- **WHEN** any of the sixteen real rules declares `--color-text-muted`
  again
- **THEN** the L21 scan fails naming that file, with no list to land
  on

#### Scenario: The disabled segment button passes

- **WHEN** `CustomRuleControls.vue` spells its not-applicable segment
  button `.crc-segbtn.na:disabled`
- **THEN** L21 passes the file, and the same elements render the same
  pixels

#### Scenario: A state chip with its own colour passes, a child under it still flags

- **WHEN** a file declares a muted base rule and, on the same element,
  a state rule that paints a fill and sets its own colour (the
  `.dstate` and `.dstate.pinned` pair)
- **THEN** L21 passes the base rule; the fixture's near shape, a muted
  child rule under the same filled element, still flags, and so does
  a second muted rule on the state rule's own compound, and so does
  the muted class itself when the same template also renders it bare
  under another filled element (the third near shape)

#### Scenario: A decorative pseudo-element glyph passes, a word still flags

- **WHEN** a stylesheet's `::before` block sets `content` to a
  letterless, digitless quoted string with a font size and an opacity
- **THEN** L22 passes it, and a pseudo-element whose content carries a
  word still flags

#### Scenario: An icon-only button passes once its dead font reset drops

- **WHEN** the `.tok-xbtn` rules of `TorFilter.vue` and
  `TorFilterLane.vue` no longer declare `font: inherit`
- **THEN** L22 passes both files, and a `font: inherit` put back on
  either reds the gate naming it

#### Scenario: The drag-over fill steps its four words

- **WHEN** a file is dragged over the markdown editor's root with the
  pointer, in either theme, and the root carries the `dragging` class
- **THEN** the preview's empty word, the held-bytes line, the markdown
  hint and the over-cap notice read `--color-text-secondary`
  (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)` light), and
  `--color-text-muted` again on `dragleave` and on `drop` (at rest
  7.72:1 dark and 5.75:1 light on the editor's primary surface); the
  three on the fill measure at least 4.5:1 in both themes on the painted
  drag composite (8.37:1 dark and 6.01:1 light, where the muted tier
  read 6.74:1 and 4.47:1), and the preview's empty word on its pane's
  own surface (10.21:1 and 6.97:1)
- **AND** the editor's spec reads each step-up naming the token and
  each plain rule keeping the muted one; with a step-up part dropped,
  its token swapped for a literal, a plain rule stepped wholesale or a
  step-up respelled with an intermediate compound, its pin fails naming
  the word, and with the step-up rule removed the widened L21 scan reads
  the file's four again

#### Scenario: The active mode pill on the drag fill

- **WHEN** a file is dragged over the markdown editor's root, in either
  theme, and the root carries the `dragging` class
- **THEN** the active mode pill's label reads `--color-text-primary`
  and measures at least 4.5:1 on the painted drag stack (8.91:1 light
  and 6.87:1 dark, where the nav active ink read 4.49:1 and 4.47:1),
  its band, its weight and `aria-pressed` carrying the active state;
  at rest it reads the nav active ink, unchanged
- **AND** the contrast gate's two sites measure the primary tier on the
  three stacked washes (the drag wash, the segment control's, the
  pill's band) over each surface the editor stands on in the drag
  state — the drag wash REPLACES the editor's rest ground, so the
  stack stands on the host's: the comments composer's canvas (the
  primary tier 8.91:1 light and 6.87:1 dark) and the description
  card's card surface (9.69:1 light and 6.42:1 dark) — and read the
  source law; with the step-up dropped the canvas site reads about
  4.49:1 light and 4.47:1 dark as the page paints (4.5047:1 light by
  the gate's blend: a hair over AA there, where its pinned number and
  the source law fail it) and the card site about 4.90:1 light and
  4.18:1 dark (under AA in dark), and the journey's axe cell on the
  real paint stands beside them

#### Scenario: A fill arriving through a class binding is read

- **WHEN** a `.vue` element carries a static class and a `:class` binding
  whose stated token completes a fill rule at rest (`.row` with
  `{ active: … }` under `.row.active`), and a muted rule's class sits on
  that element's child, which bears words
- **THEN** L21 fails naming the file, the muted rule and its line; the
  same template with the child's rule on `--color-text-secondary` passes,
  and with the static-only reading restored the violating shape passes
  (the blind spot this change closes, by example: `RunSwitcher.vue`'s
  option row, which the landed scan reads as unfilled; its three words
  sat muted on the active row's fill until
  `fix-run-switcher-row-semantics` stepped them up by eye)

#### Scenario: The binding reader reads what is written and nothing else

- **WHEN** the arm reads each binding shape the tree holds: a bare, a
  quoted and a shorthand object key; an array's string elements; a
  conditional's string branches; a concatenation's string operands; a
  bare name, a member expression, a call, a computed key and an
  interpolating template literal; and an object whose value compares to a
  string (`{ on: view === 'table' }`)
- **THEN** every stated token completes a fill rule and flags a muted
  child, every opaque shape states nothing and passes, the value's
  literal never completes a fill (`.row.table` passes, `.row.on` flags),
  and the reader ends on every binding of the tree (the gate's own run
  over the corpus); with a value's literal read as a class the
  `.row.table` fixture flags

#### Scenario: A conditional part excludes its part alone

- **WHEN** a fill rule's selector lists a hover part and a state part
  (`.row:hover, .row.on`) and an element carries the state class
- **THEN** the state part is a fill at rest and a muted child under it
  flags, while a muted child under a hover-only fill rule passes as
  before; with the whole-list test restored the violating shape passes

#### Scenario: The three landed step-ups pass

- **WHEN** the widened scan reads `RunSwitcher.vue` (`.rs-when`,
  `.rs-mark-base`, `.rs-mark-hidden` under `.rs-opt.active`),
  `TorGroupByPicker.vue` and `TorFilterPicker.vue` (each its `-navcount`,
  `-prefix`, `-type` and `-tag` under its active rows and, in the
  group-by picker, the picked row), each stepped up by hand under
  `fix-run-switcher-row-semantics`, `fix-group-by-picker-a11y` and
  `fix-group-by-picker-body-inset`
- **THEN** L21 passes all nine rules (each placement carries its
  step-up: the fill's compound, then the muted compound, more classes, a
  colour of its own); with the step-up line removed the scan reads nine
  false reds on these files

#### Scenario: A step-up on another state, a contender, a hover-only step-up and an inherit keep the hit

- **WHEN** a muted class under a bound fill carries a step-up on another
  state alone (`.row.picked .when` under `.row.active`); or a contender
  (`.row.active .when.is-x` muted); or a hover-only step-up
  (`.row.active:hover .when`); or a step-up whose first compound wears the state
  attribute (`.row[aria-selected='true'] .when`); or a step-up reading `color: inherit`; or
  a step-up with an intermediate compound or an extra class
  (`.row.active .mid .when`); or the muted rule itself wears a
  pseudo-class (`.when:first-child`) or as many classes as the step-up
  (`.list .row .when`); or a second filled state of the same row with no
  step-up
- **THEN** each shape fails naming the muted rule: the exemption needs
  its step-up on every placement, and what the line cannot read keeps
  the hit; while `.row .when` under the step-up `.row.active .when`
  passes (the step-up reaches every word the plain rule reaches under
  the fill, and out-ranks it)

#### Scenario: A violation names the file's line and its waiver is honoured

- **WHEN** L21 or L22 reads a violating rule that stands behind style
  comments and blank lines
- **THEN** the violation's line is the rule's own in the file, and a
  reasoned `design-law-ok` marker for that law on the rule's line or the
  one above it waives it (not listed, the waived count one); with the
  comments cut again the line reads lower and the waiver is missed (the
  measure at the tip: 4,532 of 5,694 style rules named on a wrong line)

#### Scenario: The widened scan reads zero on the landing tree

- **WHEN** this change's committed-tree check runs `designSystemLaw.spec.ts`
  after the twelve sites it found (design 0's table: `MilestoneSourcesCard`,
  `DashboardTabs`, `ResultDefectLinks`, `MilestoneCombobox`,
  `ResultDefectsTab`, `ParamVariantTable`, `CompareModeView`,
  `TestRunReportView`) are stepped up by their own change
- **THEN** L21's ratchet reads no unlisted violator and the known lists
  stay empty; each of the twelve reverted (its step-up dropped) reds the
  scan naming its file

#### Scenario: A rule outside a style block reds the gate naming its file and line

- **WHEN** a `.vue` file under `web/src` carries a rule after its last
  `</style>` (the measure at the tip of
  fix-phone-tier-report-and-picker-defects: `ComposedResultDetail.vue`'s
  `.tags-below` base rule, dead since 2026-11-04, and
  `FilterGroupsEditor.vue`'s nine rules), or any non-whitespace text
  outside every block, a stray `</style>`, a nested `<style` or an
  unclosed style block
- **THEN** the law fails naming the file and the text's first line, with
  no list to land on; the same rules inside a style block pass, a custom
  block, a comment (HTML, or a block comment opening the file) or a
  `<script>` after the last `</style>` passes, and
  with the line removed from the scan the violating fixture passes

#### Scenario: The tags row's base rule reaches the built page

- **WHEN** a testrun's result detail with two or more tags renders at 1440
  and at 390 in either theme, and the component's style blocks are read
  into a document
- **THEN** the tags row computes `display: flex`, `flex-wrap: wrap`, an
  8px gap and `min-height: 22px`, its side padding 24px at 1440 and 12px
  at 390, and neighbouring chips stand 8px apart (the measure at the tip:
  `display: block`, the gap `normal`, no padding at 1440, the chips edge
  to edge); with the rule left outside the last `</style>` the cell reads
  the tip's values and the law reds naming the file

#### Scenario: A mounted component's muted root under a parent's fill is read

- **WHEN** a component whose root carries a class with a muted rule on it is mounted, by the parent's own import, inside an element carrying a law fill at rest, and the parent's file declares no step-up
- **THEN** L21 fails naming the parent's file and the mount's line; with a step-up of the fill's compound then the child's root class, declaring a colour of its own, declared in the parent's file, it passes; with the arm removed the violating shape passes, and a step-up declared in the child's file, a hover-only step-up, one carrying an intermediate compound or a contender in the parent keeps the hit
- **AND** a muted rule on a class only some root branches carry, a muted descendant rule of the child, a mount under a hover-only fill, a mount under no fill and a tag the parent does not import pass (the limits, pinned as choices)

#### Scenario: The cross-file arm reads zero on the landing tree

- **WHEN** the widened scan reads the tree after fix-contrast-gate-mechanics
- **THEN** L21 reads no unlisted violator over the ten components that carry a muted root rule and their 87 mounts; four mounts sit under a fill at rest (`ResultDefectLinks.vue`'s option row under `.rdl-cand.active` and match row under `.rdl-primary`, `ResultDefectsTab.vue`'s two selected rows under `.rdt-row.sel`), each withdrawn through the step-ups fix-entity-id-prefix-on-fill landed
- **AND** with the match row's or the option row's at-rest part dropped the scan reads one naming the file and the mount's line, with the Defects tab's at-rest part dropped two, and with the id's root back to the secondary tier the four vanish

#### Scenario: An own background withdraws an ancestor's placement only when it paints a surface

- **WHEN** a muted rule declares its own `background` and sits under a fill ancestor
- **THEN** `none` and `transparent` keep the hit (the shape that passed at the tip: the compare table's and the compare mode view's "Set as base" verbs were hidden by it) and one `--color-bg-*` token or an opaque colour literal withdraws it; a function, an alpha literal, the keywords and a non-law wash keep it; a placement on the muted element's own element through its own fill rule is withdrawn as before
- **AND** with the exemption restored the `none` fixture passes, and with the surface letter widened to any value but `none` and `transparent` the gradient and the wash fixtures pass

#### Scenario: A muted rule reads the placements of the elements its own parts match

- **WHEN** a muted rule's comma part names classes that other elements carry in part (a connector `.tok.conn` beside filled `.tok.sel` chips; the evidence rows' `.chiprow .kind` beside the match row's `.kind`), or its first part names a word its second does not (`.row .x, .row2 .y`)
- **THEN** the arm reads the connector no placement and the evidence rows' badge none under the match row's fill, and reads BOTH parts' words (a step-up missing on the first flags it); with the first-class key restored the connector flags, with the last part alone read the unstepped first part passes

### Requirement: The contrast gate's rule readers read a selector wherever it stands in its rule

The contrast gate's rule readers SHALL read a selector in ANY position
of its rule's selector list (`web/tests/statusContrast.spec.ts`:
`ruleHas` and `ruleDecl`, the live words' and the switcher's quiet
words' measured walk). A rule's selector list SHALL be split on the
commas outside every bracket and quote, and a part SHALL match whole
(`.a .y` is not `.a .y-x`; a comma inside `:is()` or an attribute's
value is no separator). `ruleHas` SHALL be true when a rule's list holds
the selector and the rule's body holds the declaration; `ruleDecl` SHALL
return the property's last declaration in document order over every rule
whose list holds the selector, and null when none does. The
three-selector rule of the switcher's quiet words SHALL read collapsed
onto one line as it reads with each selector leading its own line, and a
later one-line comma group that re-paints a winner SHALL be read (the
last rule wins), where the leading-only readers returned the stale
earlier value and the gate stayed green while the page painted the
pulse.

THE GATE's OTHER READERS READ THE CASCADE's OWN SHAPES
(fix-contrast-gate-mechanics). The resolver SHALL be one chain over
block maps in the cascade's order: the theme blocks of tokens.css,
brand.css and the package for the theme, then the three sheets'
top-level `:root` blocks in the same order; a name resolves to the
first block declaring it, a `var()` reference through the same chain,
and a name no block declares throws. The root reader SHALL take a
sheet's top-level `:root` blocks alone: a `:root` block nested in an
at-rule is not read. The hex-hued wash's reader SHALL require one
whitespace or more between the hash token and the percentage (a hash
token glued to its percentage is no wash: the browser drops the
declaration); the three `var()` shapes keep their zero-width reading,
which the browser accepts. The walk SHALL name a one-layer stack in
the singular and a multi-layer stack in the plural.

#### Scenario: A selector behind another on one line is read

- **WHEN** a rule's selector list stands on one line (`.a .x, .a .y {
  color: var(--t); }`) and the readers are asked for `.a .y`
- **THEN** `ruleDecl` returns `var(--t)` and `ruleHas` is true for its
  declaration; with the leading-only matchers restored the readers return
  null and false

#### Scenario: A later comma group wins

- **WHEN** a rule of `.a .y` declares `var(--one)` and a later rule whose
  list holds `.a .y` behind another selector on one line declares
  `var(--two)`
- **THEN** `ruleDecl` returns `var(--two)`; with the leading-only
  matchers restored it returns `var(--one)` (the false green)

#### Scenario: Nothing over-reads

- **WHEN** the readers are asked for `.a .y` over a source holding
  `.a .y-x` alone, for `.y` over `.a:is(.y, .z)`, and for a rule with no
  such selector; then for `.a:is(.y, .z)` and `.y[data-x='a,b']`, each
  whole, over a source holding it
- **THEN** the first three read null and false; the two whole selectors
  read their rule's value — a comma inside `:is()` or an attribute's
  value is no separator, and a reader split on every comma finds no
  such selector

#### Scenario: The standing sites read as before

- **WHEN** the gate runs its live-word and quiet-word sites over the
  tree's own files
- **THEN** every measured pair and every source law that stands today
  reads the same value, none skipped

#### Scenario: The resolver reads the cascade's order over the three sheets

- **WHEN** a name is declared in a root block of one sheet and a theme block of another, or in the root blocks of two sheets, or in one theme block alone
- **THEN** over synthetic maps the theme block's value wins in its theme and the later sheet's among roots; a name only in the package's light block throws in the dark theme; on the tree `--color-change-transition-duration` resolves to 120ms in both themes (at the tip it threw naming `--tor-motion-fast` through both resolvers)
- **AND** with the landed order restored (a root before the package's theme block) the first read reds

#### Scenario: The root reader takes the top-level blocks alone

- **WHEN** tokens.css declares the five motion tokens, `--tor-shift`, `--tor-shift-pane` and `--tor-scale-pop` in the reduced-motion wall's root block and `--tor-tree-indent` in the 640 wall's
- **THEN** the reader holds their top-level values (120ms, 200ms, 320ms, 600ms, 1600ms, 4px, 8px and 24px) and no `--tor-scale-pop`; with the nested blocks read again the motion tokens read 80ms and the transition token 80ms

#### Scenario: A hash token glued to its percentage is refused

- **WHEN** the hex-hued slot's literal is spelled `#8a5a0610%` or `#facc1512%` (a hash token of eight digits and a stray percent, which the browser drops: nothing painted)
- **THEN** the reader returns null and both sites skip, counted, and the walk reds; the landed literals (`#8a5a06 10%` light, `#facc15 12%` dark), a tab or a newline between, and the zero-width `var(--hue)10%` still read
- **AND** with the whitespace optional again the glued string measures a 10 percent wash

#### Scenario: The walk names a one-layer stack in the singular

- **WHEN** the third batch's walk prints its twenty-four lines
- **THEN** the eight one-layer lines (S1, S2, T1, T2 in both themes) read "on the <kind> fill over" and the sixteen others "on the <a> then <b> fills over", every ratio and composite as before
- **AND** with the plural restored the eight red the walk's line pin; with the singular everywhere the other eight sites red

### Requirement: An entity id's prefix steps on every fill that reaches it

`TorEntityId`'s root (`.tor-eid`) SHALL carry the prefix's ink:
`--color-text-muted` at rest, and the prefix span (`.tor-eid-pfx`) SHALL
declare no colour of its own (it inherits the root's; the tail keeps
`--color-text-primary`). A fill that reaches an id SHALL step the prefix
to `--color-text-secondary`, at least 4.5:1 in each theme (the
muted-on-fill law, L21), and the step-up SHALL stand IN THE FILL'S OWN
FILE as the law's step-up shape (G5) with the id's root as the muted
part: each comma part exactly two compounds, the fill rule's whole comma
part (at rest, or carrying `:hover` or `:focus-visible` alone, as the
stepped sites' hover parts do) then `.tor-eid`, counting more classes
than `.tor-eid`, declaring a colour of its own, each selector leading
its own line, the hover and the keyboard-focus parts first and the
at-rest part last, declared after the fill rule, its comment naming the
law, the change and the measures.
The primitive's own fills (the interactive chip's `:hover` and
`:active`) SHALL pair their ink in the same rule as the fill and keep
the chip's own opaque ground under it (the rest rule's
`--color-bg-primary`, the tint a layer above it), so the pair is the
same on every surface, a banded row included.
`ui/TorEntityId.vue` SHALL name no host's class (DESIGN.md §2.1, one
direction of dependency; L5's principle), and a host's scoped rule
reaches the id's root alone (it carries the host's scope). Outside the
primitive's own file, no host SHALL declare a `color` on a rule whose
every comma part is one class-only compound equal to a class a
`TorEntityId` mount carries (its static `class` tokens): the root's
tier is the primitive's alone. The chip variant's own opaque background
(`--color-bg-primary`) is not a fill under this law. An `aria-disabled`
row's id SHALL keep the disabled grammar's exemption (as the picker's
linked mark does): under the row's 0.7 opacity neither of the
prefix's two tiers reaches 4.5:1 (muted off the cursor, secondary on
it), and no pin measures it.

This is the muted-on-fill law's first finding inside the per-file
scanner's blind set (a child component's own muted word under a
parent's fill, fix-l21-scanner-class-fills design 9) and the shape its
remedy takes; the cross-file grammar line that reads it mechanically is
its own change, never a list and never a waiver.

THE CROSS-FILE GRAMMAR LINE LANDED as the scanner's G7
(fix-contrast-gate-mechanics): the L21 scan reads the id's muted root
under each host's fill at rest, and the four stepped mounts pass (the
Defects picker's option row and the match row in `ResultDefectLinks.vue`,
the two selected rows in `ResultDefectsTab.vue`); with any of those
step-ups dropped the scan reds naming the host's file and the mount's
line.

#### Scenario: The Defects picker's cursor row in the dark theme

- **WHEN** the Defects picker's panel is open in the dark theme, at 1440
  or at 390, and the cursor stands on an ENABLED option (the
  keyboard's, or the pointer's: the option's `mousemove` sets the same
  state)
- **THEN** the id's prefix on that row reads `rgb(184, 194, 193)`
  (`--color-text-secondary` in the dark theme) on the cursor's fill over
  the panel's overlay (`#465050` by the contrast gate's math), at least
  4.5:1 (about 4.56:1; the muted tier read 3.67:1), the tail stays
  primary, and axe over `.tor-pop` reports no colour-contrast failure on
  the id; the hover row and the selected row (`aria-selected`) are that
  same row

#### Scenario: The match row in the light theme

- **WHEN** a failure's match row (`ResultDefectLinks`'s `.rdl-primary`,
  a fill at rest) renders in the light theme, at rest and then under the
  pointer
- **THEN** the prefix reads `rgb(70, 81, 79)` (`--color-text-secondary`
  in the light theme) on the row's resting fill over the section's
  canvas (about 5.94:1; the muted tier read 4.42:1) and on its hover
  fill (about 5.50:1; it read 4.09:1)

#### Scenario: The primitive's own chip under the pointer

- **WHEN** an interactive chip (`variant="chip"` with an action) is
  under the pointer, then pressed, on any surface or banded row
- **THEN** its prefix reads `--color-text-secondary` on the chip's own
  fill over the chip's own ground: about 6.07:1 in the light theme and
  5.62:1 in the dark theme under the pointer (the muted tier read
  4.52:1 in each over that ground), about 5.70:1 and 4.86:1 pressed
  (4.24:1 and 3.92:1), the same pair on the History list's base row,
  declared in the same rules as the fill

#### Scenario: The chip's ground repainted reds the page

- **WHEN** a state rule of the interactive chip replaces the chip's
  ground with the translucent fill again (the tip's shape)
- **THEN** the journey's History cell reads under 4.5:1 in the dark
  theme on the base row (about 3.86:1 hovered, 3.46:1 pressed) and the
  primitive's source pin fails naming the ground

#### Scenario: At rest no pixel moves

- **WHEN** an id renders on any of the four surfaces with no fill
  reaching it, before and after this change
- **THEN** the prefix is `--color-text-muted` (light `rgb(89, 100, 99)`,
  dark `rgb(162, 175, 174)`) and the tail `--color-text-primary`,
  identical before and after: 6.04:1 light and 6.35:1 dark on the
  overlay, 5.75 and 7.72 on `--color-bg-primary`, 5.19 and 8.22 on the
  canvas

#### Scenario: A step-up dropped reds the gate and the page

- **WHEN** any host step-up is removed from its file
- **THEN** the contrast gate's site for it fails and its walk counts the
  pair as skipped (counted, never the muted ink measured as a pass),
  and the journey's cell for that row
  reads the muted tier again (the picker's cursor row 3.67:1 in the dark
  theme, axe naming `.tor-eid-pfx`)

#### Scenario: The prefix given its own colour again reds the page

- **WHEN** `.tor-eid-pfx` declares `color: var(--color-text-muted)`
  again (the hosts' step-ups then reach the root alone)
- **THEN** the primitive's source pin fails ("the prefix declares no
  colour") and the journey's cells read the muted tier on every filled
  row

#### Scenario: A host colour on the id's root reds the gate

- **WHEN** a host declares a `color` on a rule whose only compound is a
  class an id mount carries (`.rdl-cand-id { color: … }`)
- **THEN** the contrast gate's root-colour walk fails naming the file
  and the selector

#### Scenario: A step-up outside the shape reds the gate

- **WHEN** a host step-up carries an intermediate compound, an extra
  class, an attribute or a `:deep()` wrapper, or its fill rule is
  renamed or loses its fill token
- **THEN** the contrast gate's shape cell fails naming the step-up; and
  the primitive's style names no class but its own (a host's class
  there is a tier violation by DESIGN.md §2.1, L5's principle)

#### Scenario: The disabled row keeps its exemption

- **WHEN** the keyboard's cursor stands on an `aria-disabled` option
- **THEN** the prefix there reads the secondary token through the same
  step-up, under 4.5:1 by the row's 0.7 opacity (about 3.2:1 in both
  themes), an inactive component's text (WCAG 1.4.3's exception), and
  no pin measures it

#### Scenario: The scanner reads the id's muted root under its hosts' fills

- **WHEN** the L21 scan reads the tree after fix-contrast-gate-mechanics
- **THEN** the four mounts of the id under a fill at rest are each withdrawn through its host's step-up and the scan reads zero; with the match row's at-rest part (`.rdl-primary .tor-eid`) dropped the scan reads one naming `ResultDefectLinks.vue` and the mount's line, and with the id's root back to the secondary tier the arm reads nothing of the id
