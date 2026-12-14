# design-system Specification

## MODIFIED Requirements

### Requirement: The mobile panel widths follow the two grammars

Every panel that opens from a trigger on a phone SHALL follow one of two
width grammars (the width-law ruling of add-frontend-audit, recorded at
its opus fix round, and the landed rulings of fix-audit-cluster-1; both
lived in those changes' archived deltas alone until now, and are carried
into the main spec by this change):

- A panel WITHOUT a content-sized grammar (a form, a card: the class
  S-C4 measured) SHALL span at least 90vw at the <=640 tier; 92vw is the
  landed width.
- A CONTENT-SIZED panel (the crumb switcher family: the project
  switcher's and the dashboard switcher's menus) SHALL keep a 240px
  floor and a 90vw ceiling clamped through `max-width`, and its rows
  SHALL be 44px tall; the project switcher's menu, anchored at the
  trail's second crumb, SHALL tighten its ceiling to the anchor-safe
  `min(300px, calc(100vw - 90px))` at the <=640 tier because vueuc's
  select follower takes no horizontal shift (fix-audit-cluster-1's
  ruling 2: the project switcher's alone). The New-dashboard popover's start-from menu
  (`DashboardNewPopover.vue`, `.tor-ndstart-menu`) is of this grammar too
  (S-C4's own pin). For the project switcher's menu this grammar is the
  later ruling over ui-shell "Mobile parity for the switcher, the status
  numbers, the defect counts, and the scroll hide" and its
  `min(90vw, max-content)` (fix-mobile-parity-2's formula): the floor and
  the 90vw ceiling are add-frontend-audit's recorded ruling, the
  anchor-safe cap fix-audit-cluster-1's.

The panel of record SHALL be the panel's whole box: an engine panel
(`ui/TorPopover`) is its card, the host's content plus the card's own
padding and border. The two grammars agree and never collide: the
regression of the first is dropping under 90vw, the regression of the
second is dropping under its floor or overflowing its ceiling. A width
rule SHALL be read by what it computes at the tier: a `min()` of the
desktop width and the tier's width is the desktop width wherever the
tier's is the wider one.

THE EDGES. Every panel SHALL ALSO lie wholly inside the viewport, at the
house's 8 px gutter on both sides, at every tier, and SHALL widen no page
(Law L38's clause: the document as wide as its viewport). A host whose
anchor can sit near a side edge SHALL pass the popover engine's
`shiftIntoView` (the prop is the host's to pass); a panel whose content is
as wide as the viewport SHALL first be capped by its host to a width
grammar, for the shift alone moves the overhang to the other edge (measured
before this change on the page header's description popover at 390: [-12,
378] shifted to [8, 398], the document widened to 398). A panel past an
edge, clipped by the viewport's bottom or widening the page is a finding of
the surface that owns it, never of a list.

#### Scenario: The new-dashboard popover spans the mobile panel law

- **WHEN** the New-dashboard popover opens at 390px with touch on
- **THEN** its card spans at least 90vw of the viewport (92vw landed),
  lies inside the viewport and widens no page, and at 1440 the same card
  keeps the 300px density (the form plus the card's padding and border)

#### Scenario: The crumb switcher's menu keeps its content-sized grammar

- **WHEN** the project switcher opens at 390px
- **THEN** its menu stands on its 240px floor with 44px rows, wider than
  its trigger and never past the viewport

#### Scenario: The engine migration keeps the law

- **WHEN** a panel moves onto another engine or primitive
- **THEN** its panel box keeps the width grammar it had, and the tier's
  rule is written as the tier's own rule: the inverted
  `min(300px, calc(92vw - 26px))` restored on the New-dashboard form, or
  the tier's media dropped so the tier's width applies at every width,
  reds the journey cell and the unit pin

#### Scenario: The phone sweep holds

- **WHEN** every popover host's visible trigger on the product's key
  surfaces (the runs list, the Defects registry and a defect's detail, the
  dashboards landing and a created board, the Milestones, Settings, the
  report's Tests, Defects and Attachments tabs, the report detail and its
  own tabs, the compare page, the Test cases and a case's detail) is opened
  at 390 with touch in each theme, and each open engine panel's box, its
  bottom and the document's width are read
- **THEN** every panel lies wholly inside the viewport at the gutter with
  the page no wider than the viewport and no panel clipped by the bottom,
  the attach picker's two mounts, the report head's milestone combobox and
  the page header's description popover among them; a host added later
  joins the cell by existing (the triggers are read from the page), a
  trigger under an open layer is no trigger of the surface (the report
  detail's head under its sheet), a live trigger that opens no panel
  within the cell's wait fails the cell naming it (never a skip), and a
  panel past an edge fails the cell naming its trigger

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
