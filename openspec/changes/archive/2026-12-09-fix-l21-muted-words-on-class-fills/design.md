# Design: fix-l21-muted-words-on-class-fills

Read with the proposal. THE LAW IS THE SPEC (design-system's L21, as
landed): this change APPLIES it; it adds no grammar, no token, no
waiver. Code is cited by symbol; the measures are the contrast gate's
math (`web/tests/statusContrast.spec.ts`: `parseCssColor`,
`luminance`, `contrast`, the sRGB composite of a fill's `color-mix` hue
at its percentage over an opaque surface), run on the tip `fc337c23`.

## 0. The measure (the tip `fc337c23`; the probe and the report under `~/.tmp-ci/l21s-spec-logs/`)

THE SCAN, re-run from the scanner change's own probe
(`zz-l21-probe.spec.ts`, uncommitted, excluded through
`.git/info/exclude`): the landed L21 reads 0 over the corpus (447 files;
its two ratchet tests green), the widened scan reads 12, the step-up
line exempts 9 (the three hand-fixes). The twelve are design 0's table
of `fix-l21-scanner-class-fills`, every line number confirmed on this
tip (`probe/probe-report.json`).

THE CONTRAST (`measure/report.txt`): each site's fill composited over
the surface the site paints on, both themes, the muted tier and the
secondary tier. The composite is exact for these fills: a
`color-mix(in oklab, C p%, transparent)` is C at alpha p (transparent
black carries nothing in premultiplied space), and the browser paints
it source-over in sRGB. The cross-check holds within two hundredths
against the landed records: the hover fill over the overlay `#465050` dark and
`#dfe3e3` light (the run switcher's 3.67 / 4.74 muted, 4.56 / 6.37
secondary); the accent fill over the overlay `#223f37` and `#e2eff0`
(the picker's picked row: 5.06 / 5.20, 6.28 / 6.99).

| # | The word on its fill | The surface | Dark: muted / secondary | Light: muted / secondary |
|---|---|---|---|---|
| 1 | `.auto-hint` on `.auto-row.on` (accent) | the card: bg-primary | 6.24 / 7.75 | 4.98 / 6.69 |
| 2 | `.more-count` on `.more-row.active` (nav-active), the popover | `.tor-pop`: bg-overlay | 4.86 / 6.04 | 4.88 / 6.56 |
| 2 | the same, the compact sheet | `.tor-sheet-frame`: bg-primary | 5.98 / 7.43 | 4.67 / 6.27 |
| 3 | `.rdl-linked` on `.rdl-cand.active` (control hover), at the row's 0.7 opacity | `.tor-pop`: bg-overlay | 2.61 / 3.09 | 2.73 / 3.28 |
| 3 | the same, unfaded (a number no reader sees) | the same | 3.67 / 4.56 | 4.74 / 6.37 |
| 4 | `.mst-opt-meta` on `.mst-opt.hi` (control hover) | `.tor-pop`: bg-overlay | **3.67** / 4.56 | 4.74 / 6.37 |
| 5 | `.rdt-line2` on `.rdt-row.sel` (accent); its words are `.rdt-fact`, stepped | the detail pane: bg-primary | 6.24 / 7.75 | 4.98 / 6.69 |
| 6 | `.pvt-label` on `.pvt-row.target` (accent), the matrix rail | `.csh-rail`: bg-raised | 5.60 / 6.96 | 5.20 / 6.98 |
| 6 | the same, the base menu | `.tor-pop`: bg-overlay | 5.07 / 6.29 | 5.22 / 7.02 |
| 7 | `.cmv-baseopt-meta` on `.cmv-baseopt.on` (accent) | `.tor-pop`: bg-overlay | 5.07 / 6.29 | 5.22 / 7.02 |
| 8 to 11 | `.cmv-basemark`, `.cmv-hist-current`, `.cmv-hist-meta`, `.cmv-dimchip` on `.cmv-hist-row.target` (accent) | `.csh-rail`: bg-raised | 5.60 / 6.96 | 5.20 / 6.98 |
| 12 | `.rp-dim` on `.rp-pop-item.active` (accent) | `.tor-pop`: bg-overlay | 5.07 / 6.29 | 5.22 / 7.02 |
| 12 | `.rp-dim` on `.rp-global-row.sel` (accent) | the attachments pane: bg-raised | 5.60 / 6.96 | 5.20 / 6.98 |
| 12 | `.rp-dim` on `.rp-dt-row.sel` (accent) | the detail pane: bg-primary | 6.24 / 7.75 | 4.98 / 6.69 |

THE READING. (a) L21 IS A LICENCE LAW, not a per-composite contrast
test: the muted token is licensed on the surface ramp alone, and a word
on a fill steps whatever that composite measures. The landed precedents
stepped where muted cleared AA (the picker's picked row at 5.06 and
5.20; the audit's thirteen). So the eleven true sites are violations
by the law, and the step is right whether the number fails or passes. (b)
ONE site fails AA at the tip: number 4, in the dark theme, the run
switcher's own pair (3.67; a cursor row that stays lit after the
pointer left it, and the keyboard's parked row). (c) Number 3 fails
under EITHER tier at the row's opacity: it is the disabled grammar's,
and no step reaches AA inside a row faded to 0.7; the exemption is the
truthful spelling, the step a fix for a state that does not exist (an
enabled row carrying the mark). (d) Number 5's page is LAWFUL at the
tip: every word of the line is an `.rdt-fact`, stepped by
`.rdt-row.sel .rdt-fact`; the line's own muted colour reaches
whitespace alone. Its RULE is what the scan reads. (e) Number 8's
state is UNREACHABLE: the page never renders the base mark on the
target row (design 3); its rule is what the scan reads.

## 1. The twelve rulings

| # | Site | The ruling | The fix |
|---|---|---|---|
| 1 | `MilestoneSourcesCard.vue`, `.auto-hint` | TRUE: the chosen row's fill is at rest (`on` while the setting holds) | the step-up `.auto-row.on .auto-hint` |
| 2 | `DashboardTabs.vue`, `.more-count` | TRUE: the active board's row in the More browser, two placements (the popover and the compact sheet) | the step-up `.more-row.active .more-count`, one rule for both |
| 3 | `ResultDefectLinks.vue`, `.rdl-linked` | EXEMPT by the landed ruling (L21's disabled grammar, WCAG 1.4.3's exception; the main spec's `.crc-segbtn.na:disabled`): the mark renders iff its row is `aria-disabled='true'` (one expression, `linkedIds.has(d.id)`), and the keyboard's cursor walks the disabled rows too, so the fill does reach it | respelled `.rdl-cand[aria-disabled='true'] .rdl-linked`: the same declaration, no pixel moves |
| 4 | `MilestoneCombobox.vue`, `.mst-opt-meta` | TRUE, and the one that fails AA (dark 3.67): `.hi` is the pointer's row and stays after it leaves (`@mouseenter` sets the cursor, nothing clears it) | the step-up `.mst-opt.hi .mst-opt-meta` |
| 5 | `ResultDefectsTab.vue`, `.rdt-line2` | TRUE by the grammar (a muted rule under a fill, two placements: the defect rows and the suggestion rows), LAWFUL on the page (its words step through `.rdt-fact`) | the step-up `.rdt-row.sel .rdt-line2`: the container steps with its words, no pixel moves |
| 6 | `ParamVariantTable.vue`, `.pvt-label` | TRUE: the target row, two placements (the grouped and the flat tbody), two surfaces (the matrix rail, the base menu) | the step-up `.pvt-row.target .pvt-label`, one rule for all |
| 7 | `CompareModeView.vue`, `.cmv-baseopt-meta` | TRUE: the base menu's chosen row; TWO plain placements (the default row, a run's row) read muted by their own rule; the THIRD is a `TorMetaLine` host (the history rows) whose root `.tor-meta` reads secondary at equal specificity and LOSES to the parent's rule (injected later: the child's module evaluates first), so it reads muted too | the step-up `.cmv-baseopt.on .cmv-baseopt-meta`: at (0,3,0) it beats both the plain rule and `.tor-meta`; the host's placement is fixed by the same selector (the class sits on the host's root) |
| 8 | `.cmv-basemark` | TRUE by the grammar, UNREACHABLE on the page: `targetRid` never equals `baseRid` (the computed refuses the base's rid, and the hash's too), so the row that wears the base mark is never the target row; the scan cannot read a script's mutual exclusion | the step-up `.cmv-hist-row.target .cmv-basemark`: the scan's shape, no pixel to move at rest (its hover part moves the base row's: design 4); its evidence is the source pin and this reasoning |
| 9 | `.cmv-hist-current` | TRUE, and ORDINARY: with a base pinned (`?base=`) the attempt the reader came from is the target and wears "this attempt" | the step-up `.cmv-hist-row.target .cmv-hist-current` |
| 10 | `.cmv-hist-meta` | TRUE: the duration reads the line's muted; `.cmv-hist-date` already reads secondary | the step-up `.cmv-hist-row.target .cmv-hist-meta` |
| 11 | `.cmv-dimchip` | TRUE: the run-property chips (`.cmv-dimchip.label` already reads secondary) | the step-up `.cmv-hist-row.target .cmv-dimchip` |
| 12 | `TestRunReportView.vue`, `.rp-dim` | TRUE, FIVE placements under THREE fills: the tags menu's and the messages menu's counts on the active item (the item paints its own accent text; the child stays muted), the attachment and capture rows' sizes on the selected row, the defect tests list's times on the open test's row | three step-ups, one rule: `.rp-pop-item.active .rp-dim`, `.rp-global-row.sel .rp-dim`, `.rp-dt-row.sel .rp-dim` |

ELEVEN muted rules stepped (thirteen at-rest selector parts in eight rules, twenty-five with design 4's hover parts:
numbers 8 to 11 share one, number 12's three fills share one) and one
respelling. NOT ONE waiver, list, token or literal.

## 2. The step-up's shape (the hand-fixes', and the scanner's line)

Each step-up is written so the scanner change's G5 exempts it on the
day that change lands (design 3 of `fix-l21-scanner-class-fills`):
1. ONE RULE PER FILL per file, declared after the words' plain rules;
   a word under one fill by several placements (numbers 2, 5, 6, 7, 12)
   needs ONE part: the placements share the class.
2. EVERY COMMA PART is exactly two class-only compounds: the fill
   rule's whole last compound (`.auto-row.on`, `.cmv-hist-row.target`),
   then the word's class. The hover parts of the ruling (design 4, task
   6.1) JOIN that rule, each on its own line BEFORE the at-rest parts
   (the pickers' order, and a load-bearing one: task 6.1). No type, id,
   attribute or pseudo-class; no
   intermediate compound; more classes than the muted part (the
   specificity that wins over the plain rule and its order).
3. AT REST: the part carries no `:hover`, `:focus` or `:active` (the hover and focus parts, Q1, ruled in: design 4). A colour of the word's own: the secondary token
   by name, never a literal, never `inherit`.
4. EACH SELECTOR LEADS ITS OWN LINE (the grouped rules of numbers 8
   to 11 and 12): the tip's `ruleDecl` reads a selector that stands
   alone or leads a comma group on its line; the scanner change's U5
   lifts that limit later, and nothing here depends on its staying.
5. NO CONTENDER: no other muted rule of the file may carry the fill's
   whole compound and the word's class (a later or equally specific
   muted rule would win); no muted rule of these files carries an id
   (read: none does).
6. THE PLAIN RULES KEEP THE MUTED TOKEN: on the surface it is licensed
   (every plain pair clears AA, `measure/plain.log`: the muted tier's
   lowest is 5.19 on the light canvas and 6.35 on the dark overlay).
7. THE COMMENT names the law, this change and the site's measures, in
   the RunSwitcher's form; it names `--color-*` tokens only (the token
   lint reads a `--tor-*` name followed by a colon, in a comment too,
   as a definition outside `styles/`).

THE ALTERNATIVES, not taken: a WHOLESALE step (the audit's thirteen
shape) would mute nothing on the surface and flatten each word onto
its neighbours there (the picker's design 2 says why); primary on the
fill (L21's word is secondary); a dark-only override (the law is
theme-agnostic); a token change (the tokens serve every surface).

## 3. The four rulings that are not a plain step

NUMBER 3, THE DISABLED SPELLING. The row: `role="option"`,
`:aria-disabled="linkedIds.has(d.id) || undefined"`, and
`.rdl-cand[aria-disabled='true'] { cursor: default; opacity: 0.7 }`
(L22's own selector-level exemption). The mark: the
`v-if="linkedIds.has(d.id)"` span, the only placement of the class.
The scan's disabled test reads the MUTED RULE's selector; respelled, it
exempts before the template arm runs, on the landed scanner and on the
widened one alike. The respelling keeps the file's own spelling of the
state (`[aria-disabled='true']`, as the row's rule writes it) and its
specificity order over nothing (no other rule paints the mark). A step
was measured and refused: 3.09 and 3.28 at the row's opacity.

NUMBER 5, THE CONTAINER. `.rdt-line2` is a flex line of four
`.rdt-fact` spans; the scan reads the muted rule and the class under
`.rdt-row.sel`, and cannot read that each child overrides. The step-up
is the scan's own shape (design 0's table, "as `.rdt-row.sel .rdt-fact`
stands"); it moves no pixel and it is what makes the RULE lawful. A
new grammar line for "a muted container whose every word a child rule
steps" would be the scanner change's, for one site: refused.

NUMBER 7, THE HOST. `TorMetaLine`'s scoped `.tor-meta` (secondary) and
the view's scoped `.cmv-baseopt-meta` (muted) both match the host's
root at (0,2,0); the view's style is injected after the primitive's
(the import evaluates first), so the parent's wins: the history rows'
meta reads muted at rest, as the plain rows' does. The step-up's
selector reaches the host (the class falls through to the root) at
(0,3,0) plus the scope attribute. The page check (design 9) reads the
host's computed colour on the chosen row in both themes; the at-rest
muted reading is lawful (6.35 dark, 6.04 light on the overlay) and is
not this change's to move.

NUMBER 8, THE UNREACHABLE STATE. `targetRid` returns the hash's rid
only when it is not `baseRid`, else a default that is not the base;
`.cmv-basemark` renders only on the base row. The widened scan reads
the class under the `target` binding and is right by its grammar (a
binding's token is a class the element carries at times); the page
never carries both. The step-up costs one line and moves no pixel at rest (its hover part, the master's ruling, steps the base row's mark under the pointer: design 4); a
per-script reachability reading is no scanner's, and a waiver is
forbidden (hard rule 9). The review is asked to confirm the reasoning,
since no screenshot can.

## 4. Found on the way: the hover parts RULED IN; the rest flagged, NOT absorbed

Q1, THE HOVER PARTS. The same rows fill on `:hover` (`.auto-row`,
`.more-open`, `.pvt-row`, `.cmv-baseopt`, `.cmv-hist-row`,
`.rp-pop-item`, `.rp-global-row`, `.rp-dt-row`), and the same words
stay muted there: measured in the dark theme, 3.67 on the overlay
(numbers 2, 7, 12's menu items), 4.05 on the rail and the attachments
pane (numbers 6, 8 to 11, 12's rows), 4.52 on the card and the detail
pane (numbers 1, 2's sheet, 5, 12's list); the light theme reads 4.52 and up. The
law's grammar rules hover outside the measured class (a quarter-second
wash), and the brief's twelve are the bound fills. The picker's landed
fix stepped its hover parts with the same declaration list. RULED IN
(the master, 2026-12-09): one comma part per rule (`.auto-row:hover
.auto-hint`, `.more-open:hover .more-count`, `.rdt-row:hover
.rdt-line2`, `.pvt-row:hover .pvt-label`, `.cmv-baseopt:hover
.cmv-baseopt-meta`, four under `.cmv-hist-row:hover`, and under
`.rp-pop-item:hover`, `.rp-global-row:hover` and `.rp-dt-row:hover`
the `.rp-dim`), the same declaration, G5 unmoved (it reads the
at-rest part alone), the same pins and mutants, and the UI evidence
doubles (a hover cell per site).
THE RULING (the master, 2026-12-09): TAKEN, by the picker's precedent
and the dark measures; task 6.1 folds the parts, the pins and the
evidence. TWO CONSEQUENCES: number 8's hover part is REACHABLE (the
base row under the pointer wears the hover fill and its mark steps,
dark 4.05 to 5.03 on the rail: every "no pixel" claim reads of the
at-rest part); the parameter table's base row keeps its tint under
the pointer, so its label steps with no fill change (below).

THE BASE ROW'S TINT. `ParamVariantTable`'s `.pvt-row.base` paints
`--tor-row-selected` under the same `.pvt-label`: outside the law's
fill family ("the row-bg family is NOT in the ruling's fill list").
The token is teal-600 at 20 percent in the light theme, raised at 85
percent over text-primary in the dark. The gate's math reads the
muted label at 4.46:1 light (the rail; 4.48 in the base menu); the
dark mix, read in oklab as the browser paints it, 4.86 (4.54 by a
plain sRGB blend): UNDER AA in the light theme at the tip. The taken
hover part steps it to secondary under the pointer (5.99 light, 6.04
dark) and leaves 4.46:1 off it. A ruling on the family is the design
system's; this measure travels with it.

THE `:focus-visible` TWINS (found at the review's second reading;
RULED IN by the master, 2026-12-09). Three hover fills also paint on
`:focus-visible` by the same rule: `.rdt-row`, `.rp-global-row`,
`.rp-dt-row` (the keyboard's focused row: dark 4.52 on the detail
pane, 4.05 on the attachments pane, under AA). One more comma part per
rule, the fill rule's own second part (`.rdt-row:focus-visible
.rdt-line2`, `.rp-global-row:focus-visible .rp-dim`,
`.rp-dt-row:focus-visible .rp-dim`), after the hover parts and before
the at-rest parts, the same declaration, G5 unmoved, named by the
pins of 2.5, 2.8 and 2.9, logged as a dropped-part mutant, one
keyboard-focus cell per site in the evidence.

THE TORMETALINE SEPARATOR. The host's `·` (`.tor-meta-sep`, muted) sits
on the chosen row's fill too: a glyph between facts, at 5.07 dark and
5.22 light (over the non-text 3:1), a child component's own rule the
per-file arm never reads (on the hover fill 3.67 dark: a glyph, over the non-text 3:1). Lawful; named for the record.

## 5. The pins and their mutants (A4)

THE SOURCE LAW, in each component's existing spec (one `describe` per
file, the `ruleDecl`/`ruleHas` reading of the file's own style, as the
run switcher's `U1 (source law)` test stands):

| # | The spec | The pin | The mutant that reds |
|---|---|---|---|
| 1 | `milestoneSources.spec.ts` | `.auto-row.on .auto-hint` names `--color-text-secondary`; `.auto-hint` keeps `--color-text-muted` | the step-up dropped; its token swapped for a literal; the plain rule stepped wholesale |
| 2 | `dashboardTabs.spec.ts` | `.more-row.active .more-count` likewise; `.more-count` keeps muted | the same three |
| 3 | `defectsCustomPatterns.spec.ts` | `.rdl-cand[aria-disabled='true'] .rdl-linked` names the muted token; NO rule of the selector `.rdl-linked` alone remains | the selector respelled back to `.rdl-linked` (the plain muted rule returns) |
| 4 | `milestoneCombobox.spec.ts` | `.mst-opt.hi .mst-opt-meta` likewise; `.mst-opt-meta` keeps muted | the three |
| 5 | `reportDefectsUx.spec.ts` | `.rdt-row.sel .rdt-line2` likewise; `.rdt-line2` keeps muted; `.rdt-row.sel .rdt-fact` still names secondary (the words' own step stays) | the three, and the `.rdt-fact` part dropped |
| 6 | `auditFixCluster2.spec.ts` (R0-a's `STEPS_TO_SECONDARY`, one row) | `.pvt-row.target .pvt-label` names secondary | the step-up dropped |
| 7 to 11 | `compareAnatomy.spec.ts` | the five selectors each name secondary; the five plain rules keep muted | each step-up dropped (five mutants); a plain rule stepped wholesale |
| 12 | `testRunReport.spec.ts` | the three selectors each name secondary; `.rp-dim` keeps muted | each step-up dropped (three mutants); a literal |

THE MEASURED WALK, in `statusContrast.spec.ts`: a sibling list to
`ACTIVE_ROW_QUIET_WORDS` (the run switcher's), one site per stepped
word with its file, its plain rule, its winner (the step-up), the
surface rule and file (`.card`, `.tor-pop`, `.tor-sheet-frame`,
`.rp-right`, `.csh-rail`, `.rp-left`), and its fill kind. The site type
gains two fill kinds beside `control-hover`: `accent-subtle`
(`--color-accent-bg-subtle`) and `nav-active`
(`--color-nav-item-bg-active`), each composited by the gate's existing
shape (`controlMix` generalised to the slot: the `color-mix` literal's
hue token and percentage, resolved per theme, blended in sRGB over the
opaque surface). PINS: (a) every site measures at least 4.5:1 in both
themes, none skipped (the count: sites times two); (b) the source law
as above, read by the gate (the winner names the token, the plain rule
keeps muted); (c) the compositors' own block: the two literals resolve
(teal-600 at 10 percent and spring-500 at 12; teal-500 at 16 and
spring-500 at 14), and a changed percentage string fails the parse
(fail-closed, as `controlMix` does). MUTANTS: number 4's step-up
dropped: its dark pair measures 3.67 and reds BY MEASUREMENT; any other
site's step-up dropped: its source-law pin reds and its measured pair
reads the muted tier (4.67 and up: green by the number, as design 0
says: the source pin is the law's there); a winner's token swapped for
a literal: "carries no colour token" (skipped, counted, red).

THE SCAN, after the scanner change lands: each step-up dropped reds
the widened scan naming the file (its P8: twelve mutants, including
number 3's respelling reverted).

## 6. The zones

Eight style blocks, by `bucketOf` (`designSystemLaw.spec.ts`) and
zones.md's phase-E buckets; the tests beside them. No template, script
or copy file.

| Zone | Bucket | The component (style block) | The spec (source law) |
|---|---|---|---|
| Z1 | S5 | `web/src/components/analytics/MilestoneSourcesCard.vue` | `web/tests/milestoneSources.spec.ts` |
| Z2 | S6b | `web/src/components/dashboards/DashboardTabs.vue` | `web/tests/dashboardTabs.spec.ts` |
| Z3 | S4 | `web/src/components/defects/ResultDefectLinks.vue` | `web/tests/defectsCustomPatterns.spec.ts` |
| Z4 | S5 | `web/src/components/milestones/MilestoneCombobox.vue` | `web/tests/milestoneCombobox.spec.ts` |
| Z5 | S6 | `web/src/components/report/ResultDefectsTab.vue` | `web/tests/reportDefectsUx.spec.ts` |
| Z6 | S6 | `web/src/components/report/compare/ParamVariantTable.vue` | `web/tests/auditFixCluster2.spec.ts` (one row) |
| Z7 | S6 | `web/src/views/CompareModeView.vue` | `web/tests/compareAnatomy.spec.ts` |
| Z8 | S6 | `web/src/views/TestRunReportView.vue` | `web/tests/testRunReport.spec.ts` |
| Z9 | S1's file, DONE | (none) | `web/tests/statusContrast.spec.ts`: the sites list and the compositors; its readers (`ruleHas`, `ruleDecl`) are the scanner change's Z2 and are NOT touched here |

NOT TOUCHED: every `ui/` primitive (`TorMetaLine.vue`, `TorPopover.vue`,
`TorSheet.vue`), `CompareShell.vue` (the rail's surface, the compare
lane's), `brand.css`, `tokens.css`, the three global sheets,
`web/tests/designLaw/**`, every `known/*.json`, `web/STYLEGUIDE.md` and
`web/styleguide/**` (the law paragraph is the scanner change's Z3),
the four sibling `ruleHas` copies, every journey (no name, badge or
copy moves; the journeys that render these surfaces,
`dashboards.e2e.ts`, `ds-shell-zen.e2e.ts`, `report.e2e.ts`, assert no
colour of these words).
SHARED BY ORDER, never at once: `web/tests/statusContrast.spec.ts`
(the scanner change's Z2 lands after; this change appends, it re-cuts
the readers); `openspec/specs/design-system/spec.md` is the combobox
laws' Z4 alone (this change writes no delta there).

## 7. The spec deltas

Five ADDED requirements, cut against the main specs at `fc337c23` (no
requirement of any of the five names these words' colours: pure
additions; `openspec validate --strict`): `web-ui-reports` (numbers 4,
5, 12: the report view's three fills, the Defects tab's fact line, the
milestone picker's cursor row), `web-ui-compare` (numbers 6 to 11),
`web-ui-dashboards` (number 2), `web-ui-defects` (number 3, the
exemption stated as behaviour: the mark keeps the muted token because
its row is the disabled one), `web-ui-settings` (number 1).
`design-system`: NO delta (no ruling of the law moves). The scanner
change's MODIFIED block may name these twelve as landed (its design 0);
that is its cut.

## 8. The order and the landing

THIS CHANGE LANDS FIRST (the brief; hard rule 9). The scanner change
lands after it, on this tree: its committed-tree check runs the LAW
specs by file and reads zero. Between the two landings the landed scan
stays blind to a thirteenth `:class` fill; a site that appears routes
to its own fix. THE LANDING'S WEB GATES (rule: every landing that
touches `web/`): `bash scripts/token-lint.sh` and the LAW specs by file
(`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` with L21's and L22's
lists EMPTY, `reportTypeFloor.spec.ts`: no font-size declaration
moves). WEB SURFACES for the UI review: the eight components' filled
states (design 9). REVIEWS: the spec review opus (A6); the code review
sonnet (product code: colour rules on eight surfaces); the UI review
opus (rule 2), in parallel on one commit (A10).

## 9. The UI verification (rule 8; the testorama-design process)

THE BASIS: L21 (design-system's law), the RunSwitcher's landed
step-up, `brand.css`'s tokens; the reference oracles unchanged (no
Allure surface moves: the words keep their places, sizes and weights).
THE EVIDENCE, per site, both themes: the filled state at rest beside
the plain state and the row under the pointer (task 6.1), the word's computed colour read on the page (the
secondary token's `rgb` per theme: `rgb(184, 194, 193)` dark,
`rgb(70, 81, 79)` light) beside its plain row's muted one
(`rgb(162, 175, 174)` dark, `rgb(89, 100, 99)` light). THE STATES: the
chosen auto-create row; the More browser on the active board (the
popover at 1440, the sheet at 390); the milestone picker with the
cursor parked on an option; the Defects tab with a row expanded; the
matrix's target row (the rail and the base menu); the base menu's
chosen row in history mode (the TorMetaLine host) and in defect mode;
the history rail's target row carrying "this attempt" (a base pinned);
the tags and messages menus on an added tag, the Attachments tab with a
selected row, the Defects tab's tests list with an open test. NUMBER 8's
AT-REST STATE CANNOT BE RENDERED (design 1): its evidence is the source pin (its hover cell renders: the base row under the pointer). AT 390
where the placement differs: the sheet (number 2), the detail sheet
(numbers 5 and 12's list). AXE IS NOT THE GATE HERE: on the accent fills
the muted tier clears AA too (design 0), so axe stays green on a revert;
the computed-colour read and the source pins are. A glm-5.3-flash pass
for the did-it-render cells, sonnet for the states, opus for the
surface audit (both themes, 1440 and 390).

## 10. The risks, and what stays blind

- NO SCAN UNTIL THE SCANNER LANDS: a revert of any step-up is caught by
  the source pins alone (and on number 4 by the measured walk) until
  `fix-l21-scanner-class-fills` lands; the order is the brief's.
- THE MEASURED PIN IS A FLOOR, NOT THE LAW, on ten of the eleven words
  (every one but number 4): the muted tier clears 4.5:1 on the accent
  and nav-active composites, so the walk reds only a token drift that
  takes the secondary tier under AA on a fill. The source pin is the
  law's pin.
- A THIRTEENTH SITE between the landings: the landed scan cannot see
  it; the scanner change's gate reds on its day and the site routes to
  its own fix, never to a list.
- Q1 (the hover parts): RULED IN (design 4; task 6.1); their pairs are
  pinned by the source law alone (dark 4.56 on the overlay: the
  change's thinnest margin).
- THE `:focus-visible` TWINS: RULED IN (design 4; task 6.1).
- THE HOST (number 7): the claim that the parent's rule wins at equal
  specificity rests on module order (the child's style injected
  first); the step-up does not depend on it (its specificity wins
  either way), and the page check reads the host both ways.
- THE BASE ROW'S TINT (outside the law's family, UNDER AA in the light
  theme at the tip, 4.46:1) and THE HOST'S SEPARATOR (lawful): named
  with their measures (design 4); a ruling on either is the design system's.
- THE PIXELS: ten words change colour on their filled state, in both
  themes, and on the rows' hover fills; numbers 3 and 5 move none, number 8 none at rest. The visual baselines that
  render a filled row may need their refresh by pathspec
  (`web/tests/visual/__screenshots__/**`), which the lane names in its
  handoff if the visual tier reds.
