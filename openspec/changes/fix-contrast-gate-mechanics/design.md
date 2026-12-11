# Design — fix-contrast-gate-mechanics

The batch law (A16): one class (the two gates' own reading of the
tree's tokens, literals and rules), one proposal, one design with a
section per item, one lane, one code review, no pixel (A18). Each
section: the finding, the measure, the ruling. Code is cited by symbol;
the mechanics that realise a letter are the implementer's (A4).

## 0. The measure's rig (the tip `5eb7e29d`; `~/.tmp-ci/cgm-spec-logs/`)

The clone at `ba0a287e` (the tip plus the ledger beat that opened this
lane: no file of this change's zones moved between the two). No server,
no build, no install (`web/node_modules` the worktree's, symlinked).
THE BASELINE: one run of the three files, 337 passed and 1 skipped
(`baseline-gate.log`): the gate's 178 cells, the ratchet's 103 and the
fixtures' 56; vitest by hand on the focused files at `--maxWorkers=2`.
THE PROBES: (a) a scratch copy of the gate with its two resolvers
wrapped, every step recorded with its answer and the
blocks that declare the name, the landed chain and the cascade's order
compared step by step and over the whole population
(`make-probe.py`, `resolver/asked.json`); (b) the gate's four literal
regexes copied verbatim and run beside the browser's own verdict on
each string, read in a headless Chromium 156.0.8078.4 through
`page.setContent` (`probe-seam.mjs`, `seam/seam.json`, `seam.log`);
(c) the walk's twenty-four lines as the gate prints them
(`walk/walk3-lines.txt`); (d) a PROTOTYPE of items 6 and 7 patched into
the clone's `scan.ts` and run in SHADOW (the landed verdict untouched;
every would-be finding recorded, none pushed), reverted after each run
(`patch-scan.py`, `scan/prototype.json`, `scan/run*.log`, the four
mutants `scan/m7*.log`).

## 1. The resolver: one chain in the cascade's order, the top-level roots alone (items 1 to 3)

**Finding.** Three carried residuals of the contrast gate: `resolve()`
reads brand's `:root` before the package's theme block (a root before a
theme block); `tokensRoot` swallows the root blocks nested in
tokens.css's media walls; one transition token resolves nowhere.

**Measure.** THE STEPS: 139 in one run (97 through `resolve`, 42
through `resolveWithTokens`), 73 names, 87 steps naming a token
declared in more than one block; the two throws are the fail-closed
pins' own (`--color-bg-nowhere`). THE ORDER MOVES NOTHING: 0 steps under
the cascade's order; over the whole population (748 names in the six
blocks) 18 name-and-theme pairs resolve differently, and every one is
item 2's nine names in two themes; the roots of brand (26 names) and
tokens (98) share no name with the package's three blocks (457, 154,
154), and the package's two theme blocks declare the same 154 names,
none of them in its root. THE SWALLOW: the root reader matches `:root`
at any depth: the reduced-motion wall's eight declarations
(`--tor-motion-fast`, `-base`, `-slow` to `var(--tor-motion-instant)`,
`--tor-motion-draw: 0ms`, `--tor-motion-ambient: 0s`, `--tor-shift:
0px`, `--tor-shift-pane: 0px`, `--tor-scale-pop: 1`) and the 640
wall's two (`--tor-tree-indent: 14px`, `--tor-step-guide-x: 18px`);
nine differ
from the top level's value, `--tor-scale-pop` has no top-level root
value (the browser sets it on `.tor-tree-reveal` alone); no walk asks
one of the nine (brand.css nests no root block; base.css's two nested
blocks declare no custom property). THE TRANSITION TOKEN:
`--color-change-transition-duration: var(--tor-motion-fast)` in brand's
`:root` throws "unresolved var in light: --tor-motion-fast" through
`resolve`, and through `resolveWithTokens` the same (its chain holds
the token; the reference falls to the base resolver); no walk asks it.

**Ruling.** THE RESOLVER IS ONE CHAIN IN THE CASCADE'S OWN ORDER,
highest first: tokens.css's theme block for the theme, brand.css's, the
package's; then tokens.css's top-level `:root` blocks, brand.css's, the
package's `:root` blocks. A name resolves to the first block declaring
it, a value that is one `var(--name)` through the same chain, a name no
block declares THROWS (fail-closed, as today). THE ORDER's WHYS: a
theme block (`:root[data-theme='dark']`, `:root:not([data-theme='dark'])`)
is (0,2,0) and outranks every `:root` (0,1,0) whatever its file; among
equal specificities the later sheet wins, and main.ts loads the
package, fonts, brand, tokens, base. THE ROOT READER takes a sheet's
TOP-LEVEL `:root` blocks alone: a `:root` block inside an at-rule is
not read (its declarations hold under a condition the gate does not
evaluate). The resolver takes its block maps as a parameter (a factory
over them): the gate's own is built from the three sheets and the
package, the pin's from synthetic maps. `resolve` and
`resolveWithTokens` are that one function (one name kept, or the second
an alias of the first: the implementer's). The package's root map is
its `:root` blocks alone (today merged with its theme blocks, a third
inversion of the same class, of no reach: the theme blocks are read
first and declare the same names). WHY FIX THE ORDER AND NOT RETIRE
IT: the chain items 2 and 3 need is this one, and the reorder is one
array; retiring would pin an empty intersection, a non-defect that reds
the day a token is added to two blocks.

## 2. The hex-hued wash's whitespace seam (item 4)

**Finding** (the contrast batch's code review, O2): `WS` is
zero-or-more in all four literal readers.

**Measure.** THE RED: the landed reader parses
`color-mix(in oklab, #8a5a0610%, transparent)` as `#8a5a06` at 10
percent and `#facc1512%` as `#facc15` at 12. THE BROWSER: Chromium
156.0.8078.4 DROPS both declarations (the declared value reads empty;
nothing painted: a hash token of eight digits, then a stray percent);
the spaced, the tabbed and the newline forms are accepted and paint the
same wash (`oklab(0.508 0.032 0.101 / 0.1)`); `var(--hue)10%` IS
accepted and paints what `var(--hue) 10%` paints, and
`var(--a)85%,var(--b)15%` what its spaced form paints: after a `var()`
substitution the tokens are separate, so no whitespace is needed there.
THE LANDED LITERALS: `--tor-diff-bg-subtle` is `#8a5a06 10%` light and
`#facc15 12%` dark, the space in both; the closed reader reads both
unchanged (D1 and D2's composites stand).

**Ruling.** THE HEX-HUED WASH's READER requires ONE WHITESPACE OR MORE
(space, tab, CR, LF, FF: CSS's own, the `WS` set) between the hash
token and the percentage; nothing else moves (the function's inner
sides and the comma's keep the zero-or-more reading; the three `var()`
shapes keep theirs, their zero width being legal CSS). A glued literal
is not the ruled shape: the pair skips, is counted, and the walk reds,
where the page paints no wash at all. The token-hued reader is not
lent to it.

## 3. The walk's line (item 5)

**Finding** (the same record, O1): the walk prints "on the
accent-subtle FILLS over" for a stack of one layer; C4 asserts on it.

**Measure.** Of the third batch's twenty-four lines, EIGHT name one
layer in the plural (S1, S2, T1, T2 in both themes); sixteen name two
or three layers and are right.

**Ruling.** The note names the stack in the singular for one layer ("on
the accent-subtle fill over") and in the plural for more ("on the
accent-subtle then control then nav-active fills over"), the layers in
their order; the skipped lines' nouns are already singular and do not
move; the ratios and composites do not move. C4's pin on the walk's
lines reads the count of layers.

## 4. The scanner: G7, the own background, the muted rule's key (items 6 and 7)

**Finding.** The template arm is per file: a child component's own
muted root under a parent's fill is invisible (the entity id's prefix
was the first true finding; three hosts stepped it by hand, and the
line that reads it mechanically was queued as G7 with its wording).
And a muted block declaring ANY `background` is withdrawn from the
arms, `none` included.

**Measure (the prototype).** TEN components carry a muted root rule
(`TorEntityId` `.tor-eid`, whose five root branches share `tor-eid`,
`tor-mono`, `tor-nums`; `TorCopyButton`, `Breadcrumbs`, `LangIcon`,
`CompareButton`, `ScopeEmptyState`, `IssueComposer`, `AppLanding`, the
two redirect views); 87 mounts are read by each parent's own import
(the entity id's 41). FOUR sit under a fill at rest
(`ResultDefectLinks.vue`'s option row `.rdl-cand.active` and match row
`.rdl-primary`; `ResultDefectsTab.vue`'s two `.rdt-row.sel` rows), each
withdrawn by the step-up fix-entity-id-prefix-on-fill landed; TWO sit
under a hover-only fill (`DetectionPolicyActiveTypes.vue`'s
`.dp-row:hover`, the styleguide's `.row-link:hover`): no placement; no
child muted DESCENDANT rule has words under a mount at rest; G7 READS
ZERO. THE OWN BACKGROUND: 85 muted rules with one reach arms 2 and 3,
77 with no placement, eight with placements, every one `background:
none`; four muted rules on a branch class alone are not read
(CompareButton's `.cmp-base` and `.cmp-off`, the id's `.tor-eid-plain`,
DashboardsLanding's `.notice`, whose branches share no class); under 7a
alone with the landed key the scan reads TWO
(`.cmv-setbase` TRUE, `.rdl-chiprow .rdl-kind` FALSE by the key); 7b
alone reads ZERO and moves two rules' placements wider (`.tfp-type,
.tfp-tag` one to two; `.tgp-type, .tgp-tag` two to six: the last part
alone was read) and three narrower (`.tok.conn` twice, ten and nine to
none; `.rdl-chiprow .rdl-kind` three to one); 7a with 7b reads ONE
(`.cmv-setbase`: section 8).

**Ruling, G7 (L21, the cross-file arm).**
- A component mounted in a `.vue`'s template carries, on the root its
  template renders, that component's own muted root rule. A mount's tag
  resolves to a component's file by the PARENT's OWN IMPORT of that
  name (a default or a named import; PascalCase and kebab-case are one
  comparison key); a tag the parent does not import states nothing.
- A component's ROOT BRANCHES: its template's first top-level element
  and every top-level element continuing its conditional chain
  (`v-else-if`, `v-else`); a branch's root is the branch's element when
  it carries a static class, else the first element along its
  first-child chain that does (through a built-in wrapper or another
  component's mount: a popover's trigger). Its ROOT CLASSES: the static
  classes every root branch carries.
- A MUTED ROOT RULE: a rule of the component's style declaring
  `--color-text-muted` whose every comma part is ONE class-only
  compound of its root classes (not waived, not disabled).
- The arm reads the rule's class under the mount's placements as the
  per-file arm reads them (the parent's fill rules and the three global
  sheets; the mount's own element and its ancestors in the parent's
  template, a nested mount's root classes counted among its element's),
  the mount bearing words. A placement on the mount's own element is
  withdrawn by G1 as it stands; one under an ancestor's fill by G5's
  line read in the PARENT's file (the step-up's two compounds, the
  child's root class the muted part; the contender and the id read
  among the parent's muted rules), and no other muted rule of the
  child on that root carrying as many classes as the step-up's two
  compounds.
- A violation names the PARENT's file and the mount's line:
  `.tor-eid (ui/TorEntityId.vue's muted root inside a fill element)`.
  The remedy is the step-up in the fill's own file, or the child's root
  carrying its ink: never a list, never a waiver (a waiver would be
  read at the mount's line).
- THE HOVER PARTS ARE RULED NOT TAKEN: the arm reads fills at rest
  alone, as the per-file arm does (the law's transient list); a
  hover-only fill yields no placement and needs no step-up. The hosts'
  hover and keyboard-focus parts stand by the ruling of Dec 9 and are
  the contrast gate's shape cell's; the step-up reader's fail-closed
  letter (a conditional part is no step-up) is unchanged.
- NOT READ, each a limit pinned as a choice: a muted rule on a class
  only some root branches carry (`.tor-eid-plain`); the child's muted
  rules on descendants; a component whose root branches share no class
  (at the tip DashboardsLanding's three: its muted `.notice`, carried
  by two of them, is not read); a fill of a grandparent (one hop).

**Ruling, 7a (the own background).** A muted block's own `background`
withdraws a placement under a fill ANCESTOR (the compound-descendant
arm's hit alike) only when the declared value is a SURFACE: one
`var(--color-bg-…)` token, or an opaque colour literal (a 3- or
6-digit hex, a named colour that is no keyword). `none`,
`transparent`, the keywords (`inherit`, `unset`, `initial`,
`currentcolor`), an alpha literal (a 4- or 8-digit hex), a function (a
gradient, a mix, `rgb()`, `oklch()`) and any other token keep the
placement: the ancestor's fill is the ground, whatever the wash. A
placement on the muted element's own element through its own fill rule
is withdrawn by the own background as before (section 8 returns that
letter's unread order).

**Ruling, 7b (the muted rule's key).** A MUTED RULE READS THE
PLACEMENTS OF THE ELEMENTS ITS OWN PARTS MATCH. For a muted rule whose
every comma part is class-only compounds joined by the descendant
combinator (the shape G5 already needs), the placements read are those
of the words-bearing elements carrying every class of a part's LAST
compound, their ancestors carrying in order the classes of that part's
earlier compounds; EVERY part is read. Any other part (a type, an id,
an attribute, a pseudo-class, another combinator) keeps the landed
reading: the first class token of the rule's last part's last
compound, over every element carrying it. FOUND ON THE WAY AND
ABSORBED: without it 7a lands a false red (`.rdl-chiprow .rdl-kind`);
it is the same arm's placement reading, it moves no verdict alone, and
it closes a second coarseness (the first part's elements were never
read).

## 5. The pins and their mutants (A4)

| # | Unit | The pin | The mutant that reds |
|---|---|---|---|
| R1 | the gate, the resolver over synthetic maps | `--x` in a root of brand and the package's dark theme block: dark reads the package's, light brand's root's; `--y` in both roots reads tokens' (the later sheet); `--z` only in the package's light block: light reads it, dark THROWS; a `var()` reference resolves through the chain; a circular reference throws | the landed order restored (a root before the package's theme block, brand's root before tokens', the package's theme blocks merged into its root map): each of the first three reds |
| R2 | the gate, the root reader over a synthetic sheet | `:root { --a: 1 } @media (x) { :root { --a: 2; --b: 3 } }`: the map holds `--a: 1` and no `--b`; a sheet whose root blocks stand after a wall reads whole | the reader at any depth: `--a: 2` and `--b: 3` |
| R3 | the gate, the tree | the ten swallowed declarations resolve to their top-level values: fast 120ms, base 200ms, slow 320ms, draw 600ms, ambient 1600ms, `--tor-shift` 4px, `--tor-shift-pane` 8px, `--tor-tree-indent` 24px, `--tor-step-guide-x` 18px (nine moved, one equal); `--tor-scale-pop` resolves NOWHERE at rest; `--color-change-transition-duration` resolves to 120ms in both themes | the walls read again: 80ms, 0ms, 0s, 0px, 14px and the transition token 80ms; tokens.css dropped from the chain: the transition token throws naming `--tor-motion-fast` |
| R4 | the gate, the control | every standing cell, pinned ratio, composite and walk line reads the same before and after (the walks' four line sets identical, save W1's eight nouns) | none: the control the handoff records (139 steps, 0 moved) |
| S1 | the gate, the hex-hued reader | `#8a5a0610%` and `#facc1512%` read null (D1 and D2 skip, counted, the walk reds under `driftSlot`); `#8a5a06 10%`, a tab, a newline, `#8A5A06 10%`, `100%`, `0%` read; `var(--hue)10%` and `var(--a)85%,var(--b)15%` still read by their shapes | the `+` back to `*`: the glued string reads 10 percent; the `+` set in the three `var()` shapes: the glued legal literals are refused |
| S2 | the record | Chromium's verdict on each string of design 2 (`seam.log`): a record, no standing cell | none |
| W1 | the gate, the walk's lines, C4 | the eight one-layer lines read "on the <kind> fill over"; the sixteen others "on the <a> then <b> fills over" (three layers for P1 and P1b) | the plural restored: C4 reds on S1, S2, T1, T2; the singular everywhere: C4 reds on the other eight sites |
| G1 | the fixtures, G7 | a child whose single root carries `toy-id` with `.toy-id` muted, mounted by import under `.row.active` (a law fill at rest, bound or static): flags the PARENT at the mount's line naming `.toy-id`; with `.row.active .toy-id` on `--color-text-secondary`: passes | the arm removed: the violating fixture passes; the violation moved to the child's file or the rule's line: the line pin reds |
| G2 | the fixtures, G7's near shapes | each flags: a hover-only step-up; an intermediate compound or an extra class in the step-up; a contender (another muted rule of the parent on the filled site); an id in a parent's muted rule; a second filled ancestor without its step-up; a step-up standing in the CHILD's file. Each passes, pinned as a limit: a muted rule on a branch class alone; a muted descendant rule; a mount under a hover-only fill; a mount under no fill; a tag the parent does not import; root branches sharing no class | the at-rest test on the step-up dropped: the hover-only fixture passes; the parent's file not required: the child's-file step-up passes; the last-compound test widened to a branch class: the branch-class fixture flags |
| G3 | the fixtures, G7's root branches | a five-branch root (two spans, a link, a mount of a popover whose trigger carries the class, a button) reads its shared classes; a root whose first branch alone carries a class reads no root class | the first-child chain cut at the mount: the popover branch empties the set and the clean fixture flags |
| G4 | the tree | the scan reads zero; the arm's at-rest placements on the tree are FOUR, by parent and fill rule, each withdrawn through a step-up naming `.tor-eid` (`ResultDefectLinks.vue` under `.rdl-cand.active` and under `.rdl-primary`; `ResultDefectsTab.vue` twice under `.rdt-row.sel`); the arm's placements are readable for the pin by a pure helper of the scan | `m7a` and `m7b` (one at-rest step-up part dropped in `ResultDefectLinks.vue`): one red each, naming the file, the mount's line and `.tor-eid`; `m7c` (the tab's at-rest part dropped): two; `m7d` (the id's root back to secondary): the four vanish and the count reds |
| O1 | the fixtures, 7a | `.label { background: none; color: muted }` under `.row.on` flags (the shape that passed); `var(--color-bg-primary)`, `#fcfdfd` and `white` pass; `transparent`, `inherit`, `#0b305629`, `linear-gradient(…)`, `var(--tor-diff-bg-subtle)` flag; a same-element placement withdrawn as before (`.chip.dim` over `.chip`) | the exemption restored: the none-fixture passes; "any value but none and transparent": the gradient and the wash fixtures pass |
| O2 | the fixtures, 7b | `.tok.conn` muted, `background: none`, beside filled `.tok.sel` elements: passes; `.row .x, .row2 .y` with `.row2 .y` stepped and `.row .x` not: flags `.x`; `.chiprow .kind` muted, a `.kind` under `.primary` elsewhere: passes; `.x:first-child` reads as today | the first-class key restored: `.tok.conn` flags under 7a; the last part alone: the `.row .x` fixture passes |
| O3 | the tree, the order of 7a and 7b | on the landing tree (the `.cmv-setbase` step-up landed): zero; the handoff records the counts at each step (landed 0, 7b alone 0, 7a alone 2, 7a with 7b 1 on the tip's tree) | the cmv step-up dropped, or `.pvt-row.target .pvt-setbase` dropped: one red each, naming the verb's file and rule (the second was hidden by the exemption at the tip) |

## 6. The hazards, the gate's own known lists first

- THE KNOWN LISTS: L21's twelve slice files stay EMPTY and the closeout
  block keeps pinning it; G7 is a line of L21, no law id, no slice file,
  no waiver; `known/` gains no file. The widened scan cannot land on a
  tree where it reads anything but zero (hard rule 9): hence THE ORDER
  in section 8.
- A FALSE RED with no list to land on: a future host fill under which a
  muted-root component sits; the red names the parent's file and the
  mount's line, the remedy the step-up in the fill's file or the root
  carrying its ink. G7's limits (section 4) stay blind by choice and
  pinned: a true finding inside them opens its grammar line (a spec
  change).
- THE RESOLVER FAILS CLOSED WHERE IT USED TO GUESS: a name only in the
  package's light block asked in the dark theme now throws (zero
  today); a motion token asked by a future walk reads its at-rest value.
- THE SEAM: a future hex-hued literal spelled with no whitespace skips
  its pair and reds the walk, the intended red (the page paints no
  wash).
- THE WALK's TEXT MOVES at eight lines: any log quoting "fills" for a
  one-layer site reads the singular after this change.
- The growth check and the anatomy laws read no file this change
  touches.

## 7. The zones (disjoint; no file under `web/src`)

- Z1 `web/tests/statusContrast.spec.ts`: the block readers, the
  resolver (its factory, the one chain), `HEX_HUE_WASH_LITERAL`, the
  walk's note and C4's line pin, the cells R1 to R4, S1, W1. No site
  list, no measured pin moves.
- Z2 `web/tests/designLaw/scan.ts`: the L21 arm (G7, 7a, 7b) and its
  comments. `laws.ts` and `designSystemLaw.fixtures.spec.ts`: the stale
  "queued" words and the fixture pairs G1 to G3, O1, O2.
  `designSystemLaw.spec.ts`: a header word if one grows stale; the
  tree's counts G4 and O3.
- Z3 the docs: `web/STYLEGUIDE.md` (the law paragraph: the lines named;
  the cross-file sentence), `web/styleguide/audit.md` (the law section).
- SHARED, ONE OWNER AT A TIME: `statusContrast.spec.ts` is the
  narrow-tier batch's Z7 while that change is in code (a site beside
  V1): this change lands after it, on its landed tip; the regions are
  disjoint (a site in `SITES_3` against the readers and the resolver).
- NOT touched: every component, every `known/*.json`, the three global
  sheets, `scripts/check-design-zones.sh` (no zone moves). The audit
  specs' gate cells (`auditFixCluster*.spec.ts`) edit nothing: they pin
  product rules, no file of which moves.

## 8. Returned, never absorbed

1. **`.cmv-setbase`** (`views/CompareModeView.vue`): the history rail's
   "Set as base" verb, `background: none` and muted, shown on the row's
   hover and focus, on the TARGET row's accent fill at rest: the
   contrast batch's item 1 in its second file, hidden by the same
   exemption. By the gate's blend: muted **4.52:1 light** (`#596463` on
   `#d1e0e2`) and 6.75:1 dark (`#a2afae` on `#112a22`) over the canvas;
   the secondary tier 6.07 and 8.38. THE PAGE's OWN PAINT IS UNMEASURED
   HERE (three hundredths over the floor by the blend, where the pill
   read 4.49 by axe at 4.50 by the blend): its change measures first.
   The shape: two rules after `.cmv-setbase:hover`, as `.pvt-setbase`
   took them. A product file with a pixel: its own change or the next
   sites batch. THE ORDER: item 7a lands on the tree that carries that
   step-up (the scan reads one until then); if the master prefers, 7a
   is cut from this batch and queued behind it.
2. **The same-element withdrawal reads no order**: a muted rule less
   specific than its own element's fill rule is withdrawn by its own
   `background: none` though the fill wins; none at the tip (the four
   same-element own-background rules out-rank their fill or are stepped
   by G1). Its own line, measured, if ever wanted.
3. **G7's one hop and its rootless branches**: a grandparent's fill stays
   unread, and a component whose root branches share no class (at the
   tip DashboardsLanding, its muted `.notice` among them).
4. **`audit.md`'s "custom-surface licence" paragraph**: stale since the
   closeout, the daily micro's (A13), not touched here.
5. **The `.tok.conn` connectors** (`TorFilter.vue`, `TorFilterLane.vue`):
   compliant, no action; named because the first-class key read ten and
   nine placements of other elements for them.

## 9. The deltas' basis (three blocks, by the lane's script)

`design-system` MODIFIED three times, each a PURE ADDITION after an
anchor of the block as the main spec stands (the lost words ZERO by
construction and proven by the count; 1678 words gained, 9 scenarios;
`build-deltas.py`, `build-deltas.log`, `deltas-check.log`): "The
ratchet's known lists are empty and the audit-cluster-2 debt is
closed" (+1026 words, 0 lost, +4 scenarios: G7, the own background and
the muted rule's key after G8's, and theirs); "The contrast gate's rule
readers read a selector wherever it stands in its rule" (+504, 0, +4:
the resolver, the seam and the walk's line); "An entity id's prefix
steps on every fill that reaches it" (+148, 0, +1: the cross-file line,
landed).
