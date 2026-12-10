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
