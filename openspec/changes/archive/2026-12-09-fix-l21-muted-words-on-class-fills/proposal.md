# Fix twelve muted words on fills that arrive through a `:class` binding: each steps to the secondary tier on its filled state, or spells the exemption it already has

## Why

THE MASTER'S BRIEF (verbatim, the dispatch of 2026-12-09):
"THE BRIEF: `openspec/changes/fix-l21-scanner-class-fills/design.md`,
section 0's table: TWELVE muted words on fills arriving through a
`:class` binding, in EIGHT components (MilestoneSourcesCard .auto-hint,
DashboardTabs .more-count, ResultDefectLinks .rdl-linked,
MilestoneCombobox .mst-opt-meta, ResultDefectsTab .rdt-line2,
ParamVariantTable .pvt-label, CompareModeView (five), the report view
.rp-dim (three fills)), each with its question or fix shape; the
scanner spec's evidence under `~/.tmp-ci/l21-spec-logs/`; the three
landed hand-fixes as the model (the muted-on-fill law L21: a muted word
on a filled row reads the secondary text tier). THE ORDER: this change
lands FIRST; the scanner's after it, reading zero (hard rule 9: no
list, no waiver)."

THE LAW. L21, the muted-on-fill law (`web/tests/designLaw/laws.ts`,
`scan.ts`; `brand.css`'s binding comment, "On FILLS muted was never
licensed"): `--color-text-muted` is licensed only on the four-step
surface ramp; a word on a fill (control-bg*, accent-bg-subtle,
nav-item-bg-active*, status -bg-subtle) steps to
`--color-text-secondary`; quietness comes from weight and size. The
landed scanner cannot see these twelve: its template arm reads a
static `class` attribute alone, and each of these fills arrives through
a `:class` binding (`{ on: … }`, `{ active: … }`, `{ sel: … }`,
`{ hi: … }`, `{ target: … }`). The widened scan (the scanner change's
design 0) reads them: 12 hits in 8 files, every one read in its
source; the landed scan reads 0.

THE THREE LANDED HAND-FIXES are the model: `RunSwitcher.vue`'s
`.rs-opt.active .rs-when` (with `.rs-mark-base` and `.rs-mark-hidden`),
`TorGroupByPicker.vue`'s and `TorFilterPicker.vue`'s step-ups. Each
keeps the plain rule muted (licensed on the surface) and adds a MORE
SPECIFIC rule stepping the word on the filled state; the widened scan
exempts exactly those nine through its step-up line.

MEASURED FIRST, on the tip `fc337c23` (a clone; the probe and its
report under `~/.tmp-ci/l21s-spec-logs/`, never committed; design 0).
The scanner's probe, re-run unchanged: the landed scan 0, the widened
scan 12 (the same twelve), 9 step-up-exempt (the three hand-fixes).
THE CONTRAST, with the gate's math on each site's own composite (the
sRGB blend of the fill's `color-mix` hue at its percentage over the
surface the site paints on), both themes, the muted tier and the
secondary tier side by side:

- ONE site FAILS AA at the tip: the milestone combobox's option meta
  on the cursor row (`.mst-opt-meta` on `.mst-opt.hi`, the control
  hover fill over the overlay) reads 3.67:1 in the dark theme under
  the muted tier (the run switcher's own pair) and 4.56:1 under the
  secondary one; the light theme reads 4.74 and 6.37.
- THE OTHER TEN true sites CLEAR AA under the muted tier (4.67 to
  6.24 in both themes: the accent and nav-active fills are lighter
  composites than the control hover). There the step is the LAW'S
  LICENCE, not a contrast rescue, exactly as the landed picker's fix
  stepped its picked row (muted 5.06 and 5.20 there) and the audit's
  thirteen their fills; the secondary tier reads 6.04 to 7.75.
- ONE site is EXEMPT by a landed ruling: the defect picker's "linked"
  mark (`.rdl-linked`) renders exactly on the row that is
  `aria-disabled='true'`, an inactive component (WCAG 1.4.3's
  exception, L21's own disabled grammar, as `CustomRuleControls.vue`
  spells `.na:disabled`); at the row's 0.7 opacity the word reads 2.61
  dark and 2.73 light under EITHER tier, so no step would reach AA
  there: the row's disabled grammar owns it.

## What Changes

- **Eleven step-ups, the hand-fixes' shape (design 2).** In each
  component's style the plain rule keeps `--color-text-muted`; one rule
  per filled state, declared after the words' plain rules, steps the
  word to `--color-text-secondary` through a selector of exactly two
  class-only compounds (the fill rule's whole last compound, then the
  word's class), each selector leading its own line, with a comment
  naming the law, this change and the measures: `.auto-row.on
  .auto-hint`; `.more-row.active .more-count`; `.mst-opt.hi
  .mst-opt-meta`; `.rdt-row.sel .rdt-line2`; `.pvt-row.target
  .pvt-label`; `.cmv-baseopt.on .cmv-baseopt-meta`; `.cmv-hist-row.target`
  over `.cmv-basemark`, `.cmv-hist-current`, `.cmv-hist-meta` and
  `.cmv-dimchip` (one rule, four lines); `.rp-pop-item.active .rp-dim`,
  `.rp-global-row.sel .rp-dim` and `.rp-dt-row.sel .rp-dim` (one rule,
  three lines, as `.rp-defect-row.sel .rp-dim` stands). The shape is
  the scanner change's step-up line (its G5), so that change reads zero
  on this tree with no list and no waiver.
  Each rule also carries its `:hover` part first, on its own line (the
  master's ruling on the hover parts: design 4, task 6.1).
- **One exemption spelled (design 3).** `ResultDefectLinks.vue`'s
  `.rdl-linked` rule is respelled `.rdl-cand[aria-disabled='true']
  .rdl-linked`: the same declaration, the same pixels, the grammar's
  own exemption named where the scan reads it.
- **One container steps with its words (design 3).** `ResultDefectsTab`'s
  `.rdt-line2` is the flex line holding four `.rdt-fact` words, each
  already stepped by `.rdt-row.sel .rdt-fact`; the line's own muted
  colour reaches no word (its direct text is whitespace). The container
  steps too: the rule and its words then agree, the widened scan reads
  it, and no pixel moves.
- **One unreachable state, stepped by the scan's shape (design 3).**
  `CompareModeView`'s base mark (`.cmv-basemark`) renders on the base
  row, and the compare page's own grammar never makes the base row the
  target row (`targetRid` refuses `baseRid`); the scan reads the class
  under the `target` binding and is right by its grammar. The step-up
  is one line and moves no pixel; its evidence is the source pin.
- **The pins (design 5).** Each component's existing spec gains the
  source law (the step-up names the secondary token, never a literal;
  the plain rule keeps the muted token; the linked mark's rule names
  the disabled row); the contrast gate (`statusContrast.spec.ts`) gains
  the measured walk for the eleven stepped words: two fill
  compositors beside the control ones (accent-bg-subtle,
  nav-item-bg-active), each word's secondary tier measured at least
  4.5:1 in both themes on its own surface, fail-closed.
- **The spec deltas (design 7).** Five ADDED requirements, one per
  owning capability: `web-ui-reports` (the report view's three fills,
  the Defects tab's fact line, the milestone picker's cursor row),
  `web-ui-compare` (the history rail's four words, the base menu's
  meta, the variant table's labels), `web-ui-dashboards` (the More
  browser's count), `web-ui-defects` (the linked mark's disabled
  spelling), `web-ui-settings` (the auto-create setting's hint). No
  ruling of the design system moves: `design-system` carries no delta.
- **No token, no grammar, no list, no waiver, no markup, no copy.**
  `brand.css`, `tokens.css`, `web/tests/designLaw/**`,
  `known/*.json`, the three global sheets and `TorMetaLine.vue` are
  untouched. Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-reports`: ADDED requirement "A quiet word on the report's
  filled rows reads the secondary text tier".
- `web-ui-compare`: ADDED requirement "A quiet word on the compare
  modes' filled rows reads the secondary text tier".
- `web-ui-dashboards`: ADDED requirement "The More browser's widget
  count reads the secondary tier on the active board's row".
- `web-ui-defects`: ADDED requirement "The picker's linked mark names
  its disabled row".
- `web-ui-settings`: ADDED requirement "The auto-create setting's
  chosen row reads its hint at the secondary tier".
- `design-system`: NO delta. The law (L21) stands as landed; this
  change applies it where the landed scanner cannot see. The grammar
  lines that let the scanner read these sites are the scanner change's
  (`fix-l21-scanner-class-fills`, its MODIFIED block), cut on the main
  spec as that landing finds it.

## Impact

- **Code (by symbol; eight style blocks, design 6):**
  `MilestoneSourcesCard.vue` (`.auto-hint`), `DashboardTabs.vue`
  (`.more-count`), `ResultDefectLinks.vue` (`.rdl-linked`),
  `MilestoneCombobox.vue` (`.mst-opt-meta`), `ResultDefectsTab.vue`
  (`.rdt-line2`), `ParamVariantTable.vue` (`.pvt-label`),
  `CompareModeView.vue` (`.cmv-baseopt-meta`, `.cmv-basemark`,
  `.cmv-hist-current`, `.cmv-hist-meta`, `.cmv-dimchip`),
  `TestRunReportView.vue` (`.rp-dim`). Style blocks alone: no template,
  script or copy edit.
- **Tests (design 5):** nine existing spec files (each component's
  own, the source law) and `web/tests/statusContrast.spec.ts` (the
  measured walk and the two compositors). No `known/*.json`, no law
  file, no fixture file.
- **THE ZONES (design 6):** S5 (`analytics/MilestoneSourcesCard.vue`,
  `milestones/MilestoneCombobox.vue`), S6b (`dashboards/DashboardTabs.vue`),
  S4 (`defects/ResultDefectLinks.vue`), S6 (`report/ResultDefectsTab.vue`,
  `report/compare/ParamVariantTable.vue`, `views/CompareModeView.vue`,
  `views/TestRunReportView.vue`), by `bucketOf` and zones.md's
  phase-E buckets. NO file is shared with the change in flight
  (`fix-grouping-picker-combobox-laws`: `TorGroupByPicker.vue` and
  `torGroupByPicker.spec.ts`); `openspec/specs/design-system/spec.md`
  is that change's block alone (this change writes none there).
- **THE ORDER (hard rule 9):** this change lands FIRST; the scanner
  change lands after it, on this tree, and reads zero. A thirteenth
  site appearing between the two landings reds the scanner change's
  gate and routes to its own fix, never to a list.
- **Ruled in on the way (design 4, task 6.1):** the `:hover` parts of
  the same rows (the law's grammar rules hover outside the measured
  class; four of the six hover-bearing components' hover fills read
  under AA in the dark theme under the muted tier (DashboardTabs,
  ParamVariantTable, CompareModeView, TestRunReportView; the card, the
  Defects tab and the report's detail-pane list read 4.52 and up)): one
  hover part per step-up rule, the same declaration.
- **Found on the way, flagged, NOT absorbed (design 4):** the base
  row's `--tor-row-selected` tint (outside the law's fill family; its
  muted label reads 4.46:1 in the light theme at the tip: the design
  system's); the TorMetaLine host's muted reading at rest (lawful on the
  overlay).

## Deferred

- **The scanner's grammar (U1 to U5).** `fix-l21-scanner-class-fills`
  lands after this change; until it does, the landed scan reads these
  sites by its step-up line alone and nothing gates a thirteenth
  `:class` fill: the source pins of design 5 and the UI review's
  computed-colour reads are this change's gate.
- **Nothing of the hover parts (Q1, design 4)**: RULED IN by the
  master (2026-12-09; task 6.1). The `:focus-visible` twins are RULED IN by the master (2026-12-09; design 4, task 6.1); the base row's tint stays the master's, queued as its own change (design 4).
