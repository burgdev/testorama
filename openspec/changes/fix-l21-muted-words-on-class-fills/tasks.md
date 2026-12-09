# Tasks: fix-l21-muted-words-on-class-fills

Lane law (AGENTS.md): every command through the devtool (`dev check`,
the lane gate; `dev lint` ONCE, at the end). The web unit slice runs by
hand, the lane-worker law's form (`cd web && pnpm run test <spec files>
--maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is
Go's and runs no vitest). The implementer never commits; the master
lands by strict pathspec and re-checks the committed tree. Code by
symbol; test mechanics are the implementer's (A4). Nine zones (design
6). THE PRECONDITION: none (this change lands FIRST; hard rule 9
forbids a list and the closeout a waiver: a site that outgrows its
brief, or a thirteenth site found on the way, RETURNS to the master
with its shape, never listed, never waived, never fixed beside).

## 0. The baseline

- [ ] 0.1 The tree: the eight files read as design 0 and design 1 name
  them (each fill rule, each plain rule, each placement); the scanner
  change's probe, copied uncommitted and excluded through
  `.git/info/exclude`, reads 12 widened hits and 9 step-up-exempt (the
  hand-off records the two numbers; the probe is never committed).
- [ ] 0.2 The landed L21 reads 0 at HEAD (the ratchet's two L21 tests
  green): the baseline.
- [ ] 0.3 THE BEFORE PAIR (design 9), read once before the first edit:
  number 4's computed colour on the page in the dark theme (the muted
  `rgb(162, 175, 174)`, 3.67:1 on the cursor row's fill), the evidence
  pair's "before".
- [ ] 0.4 THE PRE-READ of the scanner change's day: the same probe run
  again after the last edit (4.9) SHALL read 0 widened hits and 20
  step-up-exempt (the hand-fixes' nine and this change's eleven;
  number 3 exempt by its selector, counted in neither). A residue is
  a step-up outside design 2's shape: fixed in the file, never listed.

## 1. The step-ups (design 2's shape; one rule per fill per file)

- [ ] 1.1 Z1 `web/src/components/analytics/MilestoneSourcesCard.vue`:
  after `.auto-hint`, the rule `.auto-row.on .auto-hint` reading
  `color: var(--color-text-secondary)`, with its comment.
- [ ] 1.2 Z2 `web/src/components/dashboards/DashboardTabs.vue`: after
  `.more-count`, the rule `.more-row.active .more-count` likewise (one
  rule for the popover's and the sheet's rows).
- [ ] 1.3 Z3 `web/src/components/defects/ResultDefectLinks.vue`: the
  `.rdl-linked` rule respelled `.rdl-cand[aria-disabled='true']
  .rdl-linked` (design 3), its declaration unchanged (the muted
  token), its comment naming the exemption; no step-up.
- [ ] 1.4 Z4 `web/src/components/milestones/MilestoneCombobox.vue`:
  after `.mst-opt-meta`, the rule `.mst-opt.hi .mst-opt-meta`
  likewise.
- [ ] 1.5 Z5 `web/src/components/report/ResultDefectsTab.vue`: after
  the `.rdt-fact` step rule, the rule `.rdt-row.sel .rdt-line2`
  likewise (design 3: the container steps with its words).
- [ ] 1.6 Z6 `web/src/components/report/compare/ParamVariantTable.vue`:
  after `.pvt-label`, the rule `.pvt-row.target .pvt-label` likewise.
- [ ] 1.7 Z7 `web/src/views/CompareModeView.vue`: after
  `.cmv-baseopt-meta`, the rule `.cmv-baseopt.on .cmv-baseopt-meta`;
  after `.cmv-dimchip.label`, ONE rule of four lines, each selector
  leading its own: `.cmv-hist-row.target .cmv-basemark`,
  `.cmv-hist-row.target .cmv-hist-current`, `.cmv-hist-row.target
  .cmv-hist-meta`, `.cmv-hist-row.target .cmv-dimchip`.
- [ ] 1.8 Z8 `web/src/views/TestRunReportView.vue`: after `.rp-dim`,
  ONE rule of three lines, each selector leading its own:
  `.rp-pop-item.active .rp-dim`, `.rp-global-row.sel .rp-dim`,
  `.rp-dt-row.sel .rp-dim` (as `.rp-defect-row.sel .rp-dim` stands).
- [ ] 1.9 Nothing else: every plain rule keeps `--color-text-muted`;
  no template, script, markup or copy edit; no token, literal,
  `inherit`, pseudo-class or attribute in a step-up (number 3's
  attribute is the exemption's own spelling); every comment names
  `--color-*` tokens only (the token lint). Q1's hover parts are TAKEN (the master's ruling; section 6.1).

## 2. The pins (design 5)

- [ ] 2.1 Z1, in `web/tests/milestoneSources.spec.ts`: the source law
  (the step-up names the secondary token; `.auto-hint` keeps muted).
- [ ] 2.2 Z2, in `web/tests/dashboardTabs.spec.ts`: likewise for
  `.more-row.active .more-count` and `.more-count`.
- [ ] 2.3 Z3, in `web/tests/defectsCustomPatterns.spec.ts` (its
  ResultDefectLinks block): the respelled rule names the muted token;
  no rule of the selector `.rdl-linked` alone remains; the row's
  `aria-disabled` binding and the mark's `v-if` name the one
  expression (`linkedIds.has(d.id)`), pinned by a mount: the mark
  exists exactly on the rows that carry `aria-disabled="true"`.
- [ ] 2.4 Z4, in `web/tests/milestoneCombobox.spec.ts`: likewise for
  `inherit`, pseudo-class or attribute in a step-up's AT-REST part (number 3's
  attribute is the exemption's own spelling; section 6's hover parts carry `:hover` alone); every comment names
  `.rdt-row.sel .rdt-line2`, `.rdt-line2`, and `.rdt-row.sel
  .rdt-fact` (still secondary).
- [ ] 2.6 Z6, in `web/tests/auditFixCluster2.spec.ts`: one row in
  R0-a's `STEPS_TO_SECONDARY` (`.pvt-row.target .pvt-label` reads
  secondary); the standing rows unmoved.
- [ ] 2.7 Z7, in `web/tests/compareAnatomy.spec.ts`: the five
  selectors each name secondary; the five plain rules keep muted.
- [ ] 2.8 Z8, in `web/tests/testRunReport.spec.ts`: the three selectors
  each name secondary; `.rp-dim` keeps muted.
- [ ] 2.9 Z9, in `web/tests/statusContrast.spec.ts`: the site type's
  two fill kinds (`accent-subtle`, `nav-active`) with their compositors
  (`controlMix` generalised to the slot: the `color-mix` literal's hue
  and percentage, fail-closed on a changed string); the compositors'
  block (the four literals per theme resolve); the sites list beside
  `ACTIVE_ROW_QUIET_WORDS` (design 0's surfaces and fills); the
  measured walk: every site at least 4.5:1 in both themes, none
  skipped, the count sites times two; the source law read by the gate.
  The readers `ruleHas` and `ruleDecl` are NOT touched (the scanner
  change's Z2); the live words' and the quiet words' tests keep their
  counts and values.

## 3. The mutants, logged (A9: the reviewer re-runs them on the shared caches)

- [ ] 3.1 Design 5's source mutants per site (the step-up dropped; a
  literal for the token; the plain rule stepped wholesale; number 3's
  selector respelled back; number 5's `.rdt-fact` part dropped), each
  restored (its pin red), restored back (green); the tails in the
  handoff, one line per mutant.
- [ ] 3.2 The measured mutants: number 4's step-up dropped reds BY
  MEASUREMENT (dark 3.67); one accent site's step-up dropped (number
  9's, say) reds by the SOURCE LAW alone while its number reads the
  muted tier green (4.67 and up): recorded as design 0 says, never
  reported as a contrast red.
- [ ] 3.3 After the scanner change lands (its own P8, not this lane's):
  each step-up dropped reds the widened scan naming the file.

## 4. The gates

- [ ] 4.1 The unit slice by file, by hand, each green WHOLE:
  `tests/milestoneSources.spec.ts`, `tests/dashboardTabs.spec.ts`,
  `tests/defectsCustomPatterns.spec.ts`,
  `tests/milestoneCombobox.spec.ts`, `tests/reportDefectsUx.spec.ts`,
  `tests/auditFixCluster2.spec.ts`, `tests/compareAnatomy.spec.ts`,
  `tests/testRunReport.spec.ts`, `tests/statusContrast.spec.ts`.
- [ ] 4.2 `dev check` green.
  colour on the chosen row); opus for the surface audit. Number 8's
  at-rest state is not renderable (its line in the report says so and cites design 3); its hover cell renders (the base row under the pointer).
- [ ] 4.4 `bash scripts/check-vocabulary.sh` green over the tree, the
  change's own files included.
- [ ] 4.5 `./devtool typos` green.
- [ ] 4.6 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh`
  and the LAW specs by file (`glyphLaw.spec.ts`,
  `designSystemLaw.spec.ts` with L21's and L22's lists EMPTY,
  `reportTypeFloor.spec.ts`) named in the handoff for the master's
  committed-tree check. WEB SURFACES: the eight components' filled
  states (design 9), the popover and the sheet, the rail and the base
  menu, the report's three lists and two menus.
- [ ] 4.7 No journey re-pins: no name, badge or copy moves (grep
  `web/tests/journey/` for the twelve words' grammar reads nothing of
  theirs); the journey battery runs at the landing as everywhere.
- [ ] 4.8 `dev lint`, once, at the end.
- [ ] 4.9 The probe's pre-read after the last edit (0.4): 0 widened
  hits, 20 step-up-exempt; the two numbers in the handoff.

## 5. The UI verification (rule 8; design 9)

- [ ] 5.1 The evidence, both themes: each renderable site's filled
  state beside its plain state, the word's computed colour read (the
  secondary `rgb` per theme on the filled row, the muted one on the
  plain row), at 1440 and, where the placement differs, at 390; the
  screenshots under the lane's log directory with fresh timestamps;
  localStorage cleared.
- [ ] 5.2 The tiers: glm-5.3-flash for the did-it-render cells; sonnet
  for the states (number 7's TorMetaLine host among them: its computed
  colour on the chosen row); opus for the surface audit. Number 8 is
  not renderable: its line in the report says so and cites design 3.
- [ ] 5.3 The before and after of number 4 in the dark theme, one pair
  (the one site that fails AA at the tip).
- [ ] 5.4 The visual tier is the landing's (no just recipe that
  installs runs in the lane): the handoff names the surfaces whose
  baselines a filled row may redden (the report, the dashboards, the
  compare page), and any refresh is by pathspec at the landing.
- [ ] 5.5 Every server the lane started is stopped by its recorded pid,
  its `/proc/<pid>/cwd` and exe read first; none left for the sweep.

## 6. Q1: the hover parts (the master's ruling; design 4)

- [ ] 6.1 TAKEN (THE MASTER's RULING of 2026-12-09, on the review's
  recommendation: both landed pickers step their hover parts; the dark
  hover pairs fail AA). ONE fold: each rule of 1.1, 1.2, 1.5, 1.6,
  1.7 and 1.8 gains its `:hover` part (design 4's list) on its own
  line, BEFORE the at-rest parts (the landed pickers' order, and a
  load-bearing one: the tip's readers read a selector that leads its
  line alone, and the at-rest part must close the list beside the
  brace, where the house's selector-then-brace rows read it); the pins
  of 2.1, 2.2, 2.5 to 2.9 name each hover selector; 3.1 logs one
  mutant more per rule, a hover part dropped (its pin reds); the
  evidence of 5.1 gains a hover cell per site. The requirement
  sentences of the settings, dashboards, compare and reports deltas
  ARE FOLDED (the spec review's round 2): no delta carries the
  at-rest parenthetical or the at-rest-only wording (grep the change
  for it: zero hits); the lane edits no delta. The at-rest pins and
  mutants are unchanged.
  THE `:focus-visible` TWINS (design 4): the rules of 1.5 and 1.8 also gain
  `.rdt-row:focus-visible .rdt-line2`, `.rp-global-row:focus-visible .rp-dim`
  and `.rp-dt-row:focus-visible .rp-dim`, after their hover parts; the pins of
  2.5, 2.8 and 2.9 name them; the evidence of 5.1 gains a keyboard-focus cell
  for numbers 5 and 12.

## 7. The landing (the master's)

- [ ] 7.1 THE ORDER: this change lands FIRST; the scanner change
  (`fix-l21-scanner-class-fills`) lands after it, on this tree, and
  reads zero (its design 6).
- [ ] 7.2 The reviews: the spec review opus (round 1 and any round with
  a logic change; re-checks on sonnet, A6); the code review sonnet (a
  fresh context: product code, colour rules on eight surfaces), by
  mutation (A9); the UI review opus (rule 2), in parallel with the code
  review on one commit (A10); one fix round answers both.
- [ ] 7.3 The five ADDED blocks verified pure additions against the
  main specs as the landing finds them; `openspec/specs/design-system`
  untouched by this change (the combobox laws' block lands before or
  after, never both at once).
- [ ] 7.4 The ledger line (A12); design 4's flagged items (the base row's
  tint, the host's separator)
  carried verbatim to the master, never dropped.
- [ ] 7.5 Archive the change.
