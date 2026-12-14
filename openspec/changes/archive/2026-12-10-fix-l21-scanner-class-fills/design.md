# Design: fix-l21-scanner-class-fills

Read with the proposal. THE GRAMMARS ARE THE SPEC (add-design-system
§4.3): each line below is a change to a law's grammar, pinned by its
fixture pair; the mechanics that realise it are the implementer's (A4).
Code is cited by symbol.

## 0. The measure (the tip `f17d5ae6`, re-run unchanged at `dfbbca03`: none of the measured files moved; the probe under `~/.tmp-ci/l21-spec-logs/`)

THE LANDED SCAN reads 0 over the corpus (447 files), as the closeout
pins. THE WIDENED SCAN (G3, G4 and G5 together) reads 12, every one read
in its source and judged; G5 exempts 9, the three hand-fixes' words. The
two widenings separate: the bound classes alone 12 hits and 7 exempt, a
conditional comma part alone 0, both 12 and 9.

| # | File | The muted rule | The fill (its rule, token) | The binding | The step-up it needs |
|---|---|---|---|---|---|
| 1 | `analytics/MilestoneSourcesCard.vue` | `.auto-hint` | `.auto-row.on`, accent-bg-subtle | `{ on: autoValue === o.value }` | `.auto-row.on .auto-hint` |
| 2 | `dashboards/DashboardTabs.vue` | `.more-count` | `.more-row.active`, nav-item-bg-active | `{ active: r.id === activeId }` (two placements) | `.more-row.active .more-count` |
| 3 | `defects/ResultDefectLinks.vue` | `.rdl-linked` | `.rdl-cand.active`, control-bg-hover | `{ active: i === active }` | `.rdl-cand.active .rdl-linked`, or the disabled spelling (below) |
| 4 | `milestones/MilestoneCombobox.vue` | `.mst-opt-meta` | `.mst-opt.hi`, control-bg-hover | `{ cur: …, hi: i === cursor }` | `.mst-opt.hi .mst-opt-meta` |
| 5 | `report/ResultDefectsTab.vue` | `.rdt-line2` | `.rdt-row.sel`, accent-bg-subtle | `{ sel: expandedId === d.id }` (two) | `.rdt-row.sel .rdt-line2` (as `.rdt-row.sel .rdt-fact` stands) |
| 6 | `report/compare/ParamVariantTable.vue` | `.pvt-label` | `.pvt-row.target`, accent-bg-subtle | `{ target: …, base: … }` (two) | `.pvt-row.target .pvt-label` |
| 7 | `views/CompareModeView.vue` | `.cmv-baseopt-meta` | `.cmv-baseopt.on`, accent-bg-subtle | `{ on: h.id === baseRid }` | `.cmv-baseopt.on .cmv-baseopt-meta` |
| 8 | `views/CompareModeView.vue` | `.cmv-basemark` | `.cmv-hist-row.target`, accent-bg-subtle | `{ base: …, target: … }` | `.cmv-hist-row.target .cmv-basemark` |
| 9 | `views/CompareModeView.vue` | `.cmv-hist-current` | the same | the same | `.cmv-hist-row.target .cmv-hist-current` |
| 10 | `views/CompareModeView.vue` | `.cmv-hist-meta` | the same | the same | `.cmv-hist-row.target .cmv-hist-meta` |
| 11 | `views/CompareModeView.vue` | `.cmv-dimchip` | the same | the same | `.cmv-hist-row.target .cmv-dimchip` |
| 12 | `views/TestRunReportView.vue` | `.rp-dim` | `.rp-pop-item.active` (the item paints its own colour, the child muted), `.rp-global-row.sel`, `.rp-dt-row.sel`: accent-bg-subtle | `{ active: tagActive(…) }`, `{ sel: … }` (five sites) | `.rp-pop-item.active .rp-dim`, `.rp-global-row.sel .rp-dim`, `.rp-dt-row.sel .rp-dim` (as `.rp-defect-row.sel .rp-dim` stands) |

VERDICTS: twelve TRUE (muted words on an at-rest fill, each the audit's
`.split-sub` family). Row 3 carries a question for its own change: the
row is `aria-disabled` exactly when the mark shows, so it steps up or
spells the exemption as `CustomRuleControls.vue` does (`.na:disabled`);
the ruling is that change's, by its measure. Row 7's muted rule sits on
a `TorMetaLine` HOST whose root (`.tor-meta`) reads secondary at equal
specificity: the parent's rule is injected later and wins, as the plain
rows' muted reading shows; the sites change confirms on the page.

G5 EXEMPTS NINE, all compliant: `RunSwitcher.vue`'s `.rs-when`,
`.rs-mark-base`, `.rs-mark-hidden` (`.rs-opt.active …`, the row-semantics
fix); `TorGroupByPicker.vue`'s `.tgp-navcount`, `.tgp-prefix`, `.tgp-type`
and `.tgp-tag` (fix-group-by-picker-a11y); `TorFilterPicker.vue`'s the
same three (fix-group-by-picker-body-inset). WITHOUT G5 the widened scan
reads 21: twelve true and nine false reds on hand-fixed sites.

THE LINES: `cssBlocks` cuts comments and dates a rule at its buffer's
start. On the style blocks 4,532 of 5,694 rules (80 percent, 274 files;
593 muted; the largest drift 299 lines) are named on a wrong line;
blanking alone leaves 1,451 wrong (the blank lines a previous rule closed
on). Fed a whole `.vue`, as L21 and L22 feed it, the drift grows
(`RunSwitcher.vue`'s `.rs-when`: named at 676, its line 771).

## 1. G3: the classes a binding states

THE RULE. In `templateClassesUnderFill` an element's class set is its
static `class` tokens UNION the tokens its `:class` or `v-bind:class`
binding states literally. A bound token is a class the element carries
at times; the arm reads it as present, exactly as it reads a static
token (it never knew whether a state class was set). Everything
downstream is unchanged: the words test, the per-placement map, the
ancestor chain, G1.

WHAT A BINDING STATES (the shapes at the tip, by count):
- an object literal's KEYS: bare (`{ active: … }`), quoted
  (`{ 'is-on': … }`), shorthand (`{ embed }`); a computed key
  (`{ [k]: v }`) states nothing;
- the plain string literals in VALUE position: an array's elements
  (`['tor-btn', …]`), a conditional's branches (`c ? 'on' : 'off'`),
  a concatenation's operands (`(x || 'k') + (y ? ' live' : '')`);
- never a literal inside an object's VALUE: `{ on: view === 'table' }`
  states `on`, not `table`.

WHAT STATES NOTHING (the limit, narrowed to 54 of the tip's 435): a bare
name, a member expression or a call (`row.cls`, `tone(x)`), a computed
key, a template literal that interpolates (`t-${x}`). The reader ALWAYS
ADVANCES: a value it cannot parse states nothing and ends (the first
prototype spun on `===` inside an array; the pin is termination over
every binding of the tree, by the gate's own run time).

WHY THE LIMIT IS SOUND. The arm reasons "can this text sit on a fill at
rest": a token the binding may add is such a can. Hover, focus and the
active press stay outside (the audit's line); a state CLASS a binding
toggles is a state at rest: the shape of every site the law has ruled
or found (`.active`, `.on`, `.picked`, `.sel`, `.hi`, `.target`).

## 2. G4: a conditional part excludes its part alone

THE RULE. The CONDITIONAL test (`:hover`, `:focus`, `:focus-within`,
`:active`, `:visited`) runs per comma part of a fill rule's selector, in
all three places a fill rule is collected (the file's own rules, the
three global sheets, arm 2's fill compounds). `.tgp-row:hover,
.tgp-row.active { background: … }` keeps `.tgp-row.active`.

AT THE TIP: no verdict moves (0 alone). It is here because G5 needs it:
the pickers' active rows ride such a list, and their step-up rules mix
hover parts with at-rest parts (G5 reads a step-up per part, too).

## 3. G5: the step-up line

THE SHAPE IT EXEMPTS. A muted word under a state fill is fixed either
wholesale (the audit's thirteen: the rule steps to secondary wherever it
stands) or by a STEP-UP: the plain rule stays muted (licensed on the
surface), and a more specific rule steps the word on the filled state.
The three hand-fixes chose the step-up; the landed arm reads the plain
rule and would flag every one of them the moment it sees the fill.

THE RULE. A placement of a muted rule `b` (its primary class) through an
ANCESTOR's fill rule `r` is exempt when ALL of these hold:
1. `b` is classes alone: every comma part of its selector is one or more
   compounds of class tokens (no type, id, attribute or pseudo-class);
2. for EVERY part, the file holds a STEP-UP rule `o`: at rest in the part
   read, declaring a colour of its own (never the muted token, never
   `inherit`: G1's `OWN_COLOR`), with a comma part of EXACTLY two
   class-only compounds: the first the class set of `r`'s last compound,
   the second the class set of the muted part's last compound; and that
   part counts MORE classes than the muted part;
3. no CONTENDER: no other muted rule of the file with a comma part whose
   non-last compounds carry every class of `r`'s last compound and whose
   last compound carries every class of the muted part's last compound
   (it would out-rank or follow the step-up on the filled site), and no
   muted rule of the file carrying an id.
The exemption needs EVERY placement (G1's own rule): a second filled
state or another filled ancestor without its step-up keeps the hit. A
same-element placement stays G1's, unchanged.

WHY IT IS SOUND. The step-up reaches EVERY word the plain rule reaches
under the fill (the same last compound, under the fill's compound) and
out-ranks it (more classes, no id, no pseudo-class on the plain side),
so the filled site reads the step-up's colour whatever the order; a
contender is at least as specific, and the scan cannot read order, so
it withdraws. Everything it cannot read FAILS CLOSED (the hit stays): a
muted part with a pseudo-class, a `:deep()` wrapper, a step-up with an
intermediate compound, an extra class or an attribute, a step-up on
another state, a hover-only step-up, `color: inherit`.

## 4. G6: the reader's lines are true

THE RULE. `cssBlocks` blanks a style comment (every character but the
newline becomes a space) and dates a rule at the line of its selector's
first character: the anatomy's `cssRules` already does both. L21 and L22
read it so; a violation names the file's line, and `lineIsWaived` reads
the rule's own line and the one above it. No list, waiver or verdict
moves at the tip (no waiver stands); what moves is the line a hit names
and a waiver's reach.

## 5. U5: the contrast gate's readers

THE RULE. In `statusContrast.spec.ts`, `ruleHas(source, selector, decl)`
is true when a rule's selector list holds `selector` and the rule's body
holds `decl`; `ruleDecl(source, selector, prop)` returns the last `prop`
declaration in document order over every rule whose list holds
`selector`, null when none. A rule's list is split on the commas OUTSIDE
every bracket and quote (`:is(.a, .b)`, `[data-x='a,b']` are one part);
a part matches whole (`.a .y` is not `.a .y-x`). The same selector text
has the same specificity wherever it stands, so "the last rule wins"
stays the cascade.

WHAT IT ENDS: the fold's mechanical hazard ("each selector on its own
line"). The three-selector rule may stay as written or collapse; no
component is touched. What it closes: the false green of a later
one-line comma group re-painting a winner.

## 6. The order and the tree

Hard rule 9: the ratchet lists are empty and stay empty; the closeout
pins no waiver. So the widened scan cannot land on a tree where it
reads anything but zero, and the twelve are never a side-fix (the
master's brief). THE SITES CHANGE LANDS FIRST: its brief is design 0's
table (twelve rules, eight files, the buckets S4, S5, S6 and S6b; each
word stepped up on its filled state, measured per theme with the gate's
math on the composite, verified on the page). THIS CHANGE LANDS AFTER
IT, on that tree: its committed-tree check runs the LAW specs by file
(`designSystemLaw.spec.ts` among them) and reads zero. A site that
appears between the two landings reds this change's gate and routes to
its own fix, never to a list.

## 7. The pins and their mutants (A4)

| # | Unit | The pin (a fixture pair in `designSystemLaw.fixtures.spec.ts`, a block in `statusContrast.spec.ts`, or the tree) | The mutant that reds |
|---|---|---|---|
| P1 | U1 | the row shape (`class="row" :class="{ active: … }"`, `.row.active` a fill, a muted `.when` child with words) flags `.when`; the same with `.when` secondary passes | the static-only reader restored: the violating fixture passes |
| P2 | U1 | every readable shape's token completes a fill and flags (bare, quoted and shorthand keys; an array's strings; a conditional's branches; a concatenation's literals); every opaque shape passes over a fill named for what a wrong reader would state (`.row.cls` over `row.cls`, `.row.t-` over `` `t-${x}` ``: a name, a member, a call, a computed key, an interpolating template literal); `{ on: view === 'table' }` with a `.row.table` fill passes and with a `.row.on` fill flags; the reader ends on every binding of the tree | a value's literal read as a class: the `.row.table` fixture flags; a name or a template head read as a class: its opaque fixture flags |
| P3 | U2 | `.row:hover, .row.on { background: … }` with a static `row on` and a muted child flags; `.row:hover` alone passes | the per-list test restored: the violating fixture passes |
| P4 | U3 | the step-up shape passes (`.when` muted, `.row.active` the fill, `.row.active .when` secondary, the row bound); G1's same-element shape with its state class BOUND passes (`.dstate` with `{ pinned: … }`, `.dstate.pinned` filling and painting its own colour); the TREE's nine exempt rules pass with the scan green | the line removed: the fixture flags and the tree reads 9 |
| P5 | U3 | near shapes each flag: the step-up on another state (`.row.picked .when`); a contender (`.row.active .when.is-x` muted); a hover-only step-up; an attribute-state step-up (`.row[aria-selected='true'] .when`); `color: inherit`; an intermediate compound or an extra class in the step-up (`.row.active .mid .when`); a muted part with a pseudo-class (`.when:first-child`); an equal count (`.list .row .when` under `.row.active .when`); a second filled state with no step-up. The clean side of the count: `.row .when` muted under `.row.active .when` passes | the exactly-two rule relaxed to "begins and ends": the intermediate-compound fixture passes; the count's `more` relaxed to `at least`: the equal-count fixture passes; the contender check removed: the contender fixture passes; the at-rest test on the step-up part removed: the hover-only fixture passes; `OWN_COLOR` widened to any colour: the inherit fixture passes; the class-only test on the step-up's compounds widened to admit an attribute: the attribute-state fixture passes |
| P6 | U4 | a rule behind three comment lines and a blank one: the hit's line is the rule's; a `design-law-ok L21:` marker on the line above waives it (not listed, the waived count 1); one L22 pair alike | the cut restored: the line reads lower and the waiver is missed |
| P7 | U5 | a one-line comma group's second selector reads (the value, true); a later one-line group wins (the later value); no over-read (`.a .y-x` is not `.a .y`; a comma inside `:is()` or an attribute's value is no separator (`.a:is(.y, .z)` and `.y[data-x='a,b']`, each whole, read their value)); the three standing sites read as before | the leading-only matchers restored: null and false; the stale value; a split on every comma: the two whole selectors read null |
| P8 | the tree | the widened scan reads zero on the landing tree (the ratchet's L21 test: no unlisted violator) | each of the twelve sites reverted (its step-up dropped): the scan reds naming its file, twelve mutants run and recorded in the handoff |

## 8. The zones

- Z1 THE LAW: `web/tests/designLaw/scan.ts` and
  `web/tests/designSystemLaw.fixtures.spec.ts`; `laws.ts` and
  `designSystemLaw.spec.ts` sit in the zone for a header word that grows
  stale at the landing (today none does: both name no limit).
- Z2 THE READERS: `web/tests/statusContrast.spec.ts` (`ruleHas`,
  `ruleDecl`, their fixture block; no site list, no measured pin moved).
- Z3 THE DOCS: `web/STYLEGUIDE.md` (the law paragraph), the audit
  chapter `web/styleguide/audit.md` (the law section).
- NOT TOUCHED: every component, every `known/*.json`, the three global
  sheets, the four sibling `ruleHas` copies (`listsScrollTables.spec.ts`, `milestones.spec.ts`, `dashboardNarrowMode.spec.ts`, `scrollLaw.spec.ts`: leading-only, their pins green).
- SHARED FILES: `web/STYLEGUIDE.md`'s micro hunk ("The grouping levels",
  `fix-micro-2026-12-09`) landed with that change's code (`dfbbca03`,
  the change open until its archive); this change's hunk is the law
  paragraph, cut on the file as the landing finds it.
  `openspec/specs/design-system/spec.md` is the combobox laws' Z4 at
  their landing (another block): the MODIFIED block is re-cut on the
  main spec as this landing finds it.

## 9. The risks, and what stays blind

- A FALSE RED with no list to land on: a future bound-class site whose
  step-up the G5 shape cannot read (an attribute-state step-up such as
  `.row[aria-selected='true'] .when`, a `:deep()` wrapper). The remedy is
  in the file (respell) or a new grammar line (a spec change): never a
  list, never a waiver.
- THE OPAQUE 54: a fill keyed on a class computed in script
  (`row.matchState`, `status`) with muted words inside is invisible
  still. A child component's own muted text under a parent's fill is
  invisible (the arm is per file). A true finding inside the blind set opens its grammar line the same way — a spec change, never a list, never a waiver.
- EVERY REPORTED L21/L22 LINE MOVES (G6): a line quoted from an old gate
  output names another rule now.
- THE ORDER: two changes in flight (A14); the sites change needs its own
  spec, review and UI verification before this one lands.
- U2 widens arm 2 with arm 3 (one test, three reads).

## 10. Queued, with the wording (never absorbed)

- The next daily micro (A13; `fix-micro-2026-12-09` has landed its
  code): comment, doc and citation items. In `web-ui-reports`' "Run
  context in nav", "at sites its scanner cannot see, the row's fill
  arriving through a `:class` binding" goes stale when this lands;
  `RunSwitcher.vue`'s rule comment says the same ("at a site L21's
  scanner cannot see"); `audit.md`'s "The L21 waiver is the custom-surface
  licence" paragraph describes a law that never landed and contradicts
  "no waiver stands".
- The four sibling `ruleHas` copies keep the leading-only limit.
- THE BRIEF named the readers beside the design-law gate's; they are the
  contrast gate's (`statusContrast.spec.ts`). Homed here as Z2 and U5;
  the master cuts that unit if another reader was meant.
