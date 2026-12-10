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
fellows) and `--color-text-muted` at rest.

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
## ADDED Requirements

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
