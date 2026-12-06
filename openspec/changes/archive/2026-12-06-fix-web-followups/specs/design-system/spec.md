## ADDED Requirements

### Requirement: The compact milestone frame is a token

The milestone control's compact form SHALL take its flex basis from
design-system tokens, never from a measured pixel literal declared in
the component (`MilestoneCombobox.vue` under `compact`, the report
head's sub row). Two Layer-3 component tokens SHALL be declared in
`styles/tokens.css` beside the filter geometry and named in
DESIGN.md's layer-3 chapter: `--tor-milestone-badge-w`, the source
badge's fixed inline size (border-box; the wider of the words "manual"
and "source" measured in both themes and on both type scales the
control renders at, the report's parity scale and the app scale, rounded
UP to a whole pixel),
and `--tor-milestone-compact-frame`, the frame around the name,
composed with `calc()` from the ladders alone: two 1 px borders, two
`--tor-space-2` paddings, two `--tor-icon-xs` glyphs (the tag and the
caret) and three `--tor-space-1-5` gaps, plus the badge token. The
badge element SHALL be exactly the badge token's width (centred), the
trigger's gap and inline padding SHALL read those same tokens, and the
name floor (`--mst-compact-floor`) SHALL stay the component's own. The
row-fit law SHALL hold for every verdict word: at 1440 the widest
verdict chip (78 px), the sub row's gaps (16), the run id (80), the
frame and the floor SHALL fit the sub row's 342 px.

#### Scenario: The frame resolves from the tokens

- **WHEN** the compact frame's pin reads the component's CSS and
  `tokens.css`
- **THEN** it resolves the frame through the token's `calc()` terms
  from their own declarations, and the component declares no pixel
  literal for the frame

#### Scenario: The badge is the token's width

- **WHEN** the compact form, or the unassigned lane's control, renders
  a manual and a source badge in either theme
- **THEN** the badge's box is `--tor-milestone-badge-w` wide and its
  word is centred, and the component's badge rule reads that token

#### Scenario: The row fits for every verdict word

- **WHEN** the frame token and the floor are read together with the
  widest chip, the gaps and the id
- **THEN** their sum is at or under 342, and the run id stays on one
  line at 1440 and at 390 for every verdict word

#### Scenario: A wider badge token reds the fit

- **WHEN** the badge token is widened beyond its row's room
- **THEN** the row-fit pin fails

### Requirement: The ratchet's known lists are empty and the audit-cluster-2 debt is closed

Every known list of every slice SHALL be empty
(`web/tests/designLaw/known/*.json`), and the design-law gate's
closeout block SHALL pin that emptiness with NO recorded-debt
allowance: the audit-cluster-2 record (`AUDIT_CLUSTER2_DEBT`, the 17
L21/L22 entries of S4, S5, S6 and S6b) SHALL be deleted with its
comment and its exactness test. No new waiver SHALL be added for any
of the 17 entries (S6b's L4 stays the one standing waiver).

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

#### Scenario: Every known list is empty

- **WHEN** the closeout block runs over the twelve slice files
- **THEN** each known list is empty, the only standing waiver is S6b
  L4, and no allowance names a recorded debt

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

### Requirement: TorPopover warns in development on a merged trigger listener

`TorPopover` SHALL warn, in development builds only
(`import.meta.env.DEV`, read when the check runs, never at module
load), when the trigger slot's rendered trigger carries an event
handler the primitive binds (`onClick` in click mode;
`onPointerenter`, `onPointerleave` and `onClick` in hover-click mode)
merged with a host listener of the same event (an array, which
naive-ui calls as a function): it SHALL emit ONE `console.warn` per
instance naming the event, the cause (the merged handler is called as
a function and throws before either runs) and the fix (drop the host
listener; watch the open state). A trigger that binds the slot props
alone SHALL NOT warn; a disabled popover binds no handler and SHALL
NOT warn; a production build SHALL carry no check; the primitive
SHALL NOT repair the merge. The styleguide's TorPopover chapter SHALL
name the warning beside its "bind the trigger slot props verbatim"
line.

#### Scenario: A host listener beside the bound props warns once

- **WHEN** a host trigger carries `v-bind="props"` and its own
  `@click` on a click-mode popover
- **THEN** exactly one warning naming `click` is logged for that
  instance, and re-renders of the host add none

#### Scenario: The bound props alone stay silent

- **WHEN** a host trigger carries `v-bind="props"` and no listener of
  its own
- **THEN** no warning is logged

#### Scenario: Production stays silent

- **WHEN** the same doubled trigger renders with the development flag
  off
- **THEN** no warning is logged

#### Scenario: A hover-click trigger's second pointerenter warns

- **WHEN** a host trigger of a hover-click popover carries
  `v-bind="props"` and its own `@pointerenter`
- **THEN** exactly one warning naming `pointerenter` is logged

#### Scenario: A disabled popover stays silent

- **WHEN** a disabled popover's trigger carries the bound props and a
  listener of its own
- **THEN** no warning is logged
