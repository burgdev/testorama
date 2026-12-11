# Design — fix-contrast-gate-mechanics

The batch law (A16): one class (the two gates' own reading of the
tree's tokens, literals and rules), one proposal, one design with a
section per item, one lane, one code review, no pixel (A18). Each
section: the finding, the measure, the ruling. Code is cited by symbol;
the mechanics that realise a letter are the implementer's (A4). ROUND 1
of the spec's review folded: the reader's semicolon (section 1), G7's
words, own surface, contender and guard (section 4), the key read per
part (section 4), 7a CUT by the master's ruling (section 8).

## 0. The measure's rig (the tip `d7777e3b`; `~/.tmp-ci/cgm-spec-logs/`)

The clone reset onto the landed tip (the round-0 spec at `1c0dbd14`,
the narrow-tier batch at `376f0bda`). No server, no build, no install
(`web/node_modules` the worktree's, symlinked). THE BASELINE: the
three files by hand at `--maxWorkers=2`, 340 passed and 1 skipped
(`r1-baseline-gate.log`): the gate's 181 cells (the narrow-tier
batch's `P7.1` block at its end), the ratchet's 103, the fixtures' 56.
THE PROBES: (a) the gate copied with its two resolvers wrapped and
its declaration reader MENDED (`make-probe-r1.py`,
`resolver-r1/asked.json`): every step recorded with its answer, the
landed chain and the one chain compared step by step and over the
whole population; (b) the three `color-mix` literal regexes copied verbatim
beside the browser's verdict in a headless Chromium 156.0.8078.4
(`probe-seam.mjs`, `seam/seam.json`); (c) the third batch's
twenty-four lines (`walk-r1/walk3-lines.txt`); (d) a PROTOTYPE of
items 6 and 7 patched into the clone's `scan.ts` and run in SHADOW
(the landed verdict untouched), reverted after each run
(`patch-scan-r1.py`, `scan-r1/prototype.json`, the mutants
`scan-r1/m7*.log`).

## 1. The resolver: one chain in the cascade's order, the top-level roots (items 1 to 3)

**Finding.** Three carried residuals of the contrast gate: a root is
read before a theme block (brand's `:root` before the package's theme
block in `resolve`; tokens' root before it through the walk's
resolver); `tokensRoot` swallows the root blocks nested in tokens.css's
media walls; one transition token resolves nowhere. FOUND IN ROUND 1:
`declarations()` demands a semicolon, so the last property of every
minified block is dropped: the package's three root blocks lose
`--font-size-xs`, `--palette-slate-night-darken-5-28` and
`--color-change-transition-duration` today.

**Measure.** THE STEPS: 139 in one run (97 through `resolve`, 42
through `resolveWithTokens`), 73 names, 76 naming a token the one
chain's blocks declare more than once (30 names; 87 under the landed
maps, whose merged package map repeats its theme blocks'), the two
throws the fail-closed pins' own. THE
ORDER MOVES NOTHING: 0 steps under the one chain; over the whole
population 24 name-and-theme pairs resolve differently: item 2's nine
names in two themes (18), the transition token's two, and the two names
the landed reader drops (four: they resolve nowhere today). The roots
of brand (26 names) and tokens (97 top-level) share ONE name with the
package's blocks, `--color-change-transition-duration`, declared in the
package's root (460 names): two roots, brand's the later sheet, which
the landed chain reads first too; with the package's theme blocks (154
names each, the same 154, none in its root) they share none. THE
SWALLOW: the root reader matches `:root` at any depth: the
reduced-motion wall's eight declarations (`--tor-motion-fast`, `-base`,
`-slow` to `var(--tor-motion-instant)`, `--tor-motion-draw: 0ms`,
`--tor-motion-ambient: 0s`, `--tor-shift: 0px`, `--tor-shift-pane: 0px`,
`--tor-scale-pop: 1`) and the 640 wall's two (`--tor-tree-indent: 14px`,
`--tor-step-guide-x: 18px`): eight differ from the top level's value, one is equal, and `--tor-scale-pop` has no top-level root value (the browser sets it on `.tor-tree-reveal` alone; nine move between the chains); no walk asks any of the nine. THE TRANSITION
TOKEN: brand's `:root` binds it to `var(--tor-motion-fast)`, a name
tokens.css declares; it throws "unresolved var in light:
--tor-motion-fast" through both resolvers (the walk's chain holds the
token; the reference falls to the base resolver); no walk asks it.

**Ruling.** THE RESOLVER IS ONE CHAIN IN THE CASCADE'S OWN ORDER,
highest first: tokens.css's theme block for the theme, brand.css's, the
package's; then tokens.css's top-level `:root` blocks, brand.css's, the
package's `:root` blocks alone (today merged with its theme blocks). A
name resolves to the first block declaring it, a value that is one
`var(--name)` through the same chain, a name no block declares THROWS.
THE ORDER's WHYS: a theme block (`:root[data-theme='dark']`,
`:root:not([data-theme='dark'])`) is (0,2,0) and outranks every `:root`
(0,1,0) whatever its file; among equal specificities the later sheet
wins, and main.ts loads the package, fonts, brand, tokens, base. THE
ROOT READER takes a sheet's TOP-LEVEL `:root` blocks alone (a `:root`
block inside an at-rule is not read: its declarations hold under a
condition the gate does not evaluate). THE DECLARATION READER ends a
declaration on its semicolon OR on its block's close (the minified
blocks' last property reads). The resolver takes its block maps as a
parameter (a factory): the gate's own is built from the three sheets
and the package, the pin's from synthetic maps. `resolve` and
`resolveWithTokens` are that one function (one name kept, or the second
an alias: the implementer's). WHY FIX THE ORDER AND NOT RETIRE IT: the
chain items 2 and 3 need is this one; retiring would pin a one-name
intersection and red the day a second token is declared in two blocks.

## 2. The hex-hued wash's whitespace seam (item 4)

**Finding** (the contrast batch's code review, O2): `WS` is
zero-or-more in the three `color-mix` literal regexes.

**Measure.** THE RED: the landed reader parses
`color-mix(in oklab, #8a5a0610%, transparent)` as `#8a5a06` at 10
percent and `#facc1512%` as `#facc15` at 12. THE BROWSER: Chromium
DROPS both declarations (a hash token of eight digits, then a stray
percent: nothing painted); the spaced, the tabbed and the newline forms
are accepted and paint the same wash (`oklab(0.508 0.032 0.101 / 0.1)`);
`var(--hue)10%` IS accepted and paints what `var(--hue) 10%` paints, and
`var(--a)85%,var(--b)15%` what its spaced form paints: after a `var()`
substitution the tokens are separate. THE LANDED LITERALS:
`--tor-diff-bg-subtle` is `#8a5a06 10%` light and `#facc15 12%` dark,
the space in both; the closed reader reads both unchanged.

**Ruling.** `HEX_HUE_WASH_LITERAL` requires ONE WHITESPACE OR MORE
(space, tab, CR, LF, FF: CSS's own, the `WS` set) between the hash
token and the percentage; nothing else moves: the function's inner
sides and the comma's keep the zero-or-more reading, the two `var()`
shapes (`WASH_LITERAL`, `TWO_TOKEN_LITERAL`) keep theirs, and the
fourth ruled shape, the eight-digit hex (`alphaHexLiteral`), reads no
whitespace at all. A glued literal is not the ruled shape: the pair
skips, is counted, and the walk reds, where the page paints no wash.

## 3. The walk's line (item 5)

**Finding** (the same record, O1): the walk prints "on the
accent-subtle FILLS over" for a stack of one layer; C4 asserts on it.

**Measure.** Of the third batch's twenty-four lines, EIGHT name one
layer in the plural (S1, S2, T1, T2 in both themes); sixteen name two
or three layers and are right. `P7.1` prints no walk line.

**Ruling.** The note names the stack in the singular for one layer ("on
the accent-subtle fill over") and in the plural for more ("on the
accent-subtle then control then nav-active fills over"), the layers in
their order; the skipped lines' nouns are already singular and do not
move; the ratios and composites do not move. C4's pin on the walk's
lines reads the count of layers.

## 4. The scanner: G7, the cross-file arm (item 6); the muted rule's key (item 7)

**Finding.** The template arm is per file: a child component's own
muted root under a parent's fill is invisible (the entity id's prefix
was the first true finding; three hosts stepped it by hand). And the
arm keys a muted rule by the FIRST class of its LAST comma part, over
every element carrying it, and checks one placement's exemption against
every part at once.

**Measure (the prototype).** SIX components carry a muted root rule the
arm reads: `TorEntityId` (`.tor-eid`; its five root branches, a
popover's trigger among them, share `tor-eid`, `tor-mono`, `tor-nums`),
`Breadcrumbs`, `IssueComposer`, `AppLanding` and the two redirect views.
Four more carry one it does NOT read: `LangIcon` and `CompareButton`
(icon-only roots: no words), `TorCopyButton` and `ScopeEmptyState`
(the rule declares its own `background`); four muted rules sit on a
branch class alone (`.cmp-base`, `.cmp-off`, `.tor-eid-plain`,
DashboardsLanding's `.notice`, whose branches share no class). 45
mounts are read by each parent's own import (the id's 41); FOUR sit
under a fill at rest (`ResultDefectLinks.vue`'s option row
`.rdl-cand.active` and match row `.rdl-primary`; `ResultDefectsTab.vue`'s
two `.rdt-row.sel` rows), each withdrawn by the step-up
fix-entity-id-prefix-on-fill landed; TWO sit under a hover-only fill
(`.dp-row:hover`, the styleguide's `.row-link:hover`): no placement;
G7 READS ZERO. THE KEY: 27 muted rules hold placements; the coarse key
reads 38 placement pairs, the per-part key 43 (the first parts'
elements were never read: `.tfp-type, .tfp-tag` one to two, `.tgp-type,
.tgp-tag` two to six); no verdict moves: zero before, zero after.

**Ruling, G7 (L21, the cross-file arm).**
- A component mounted in a `.vue`'s template carries, on the root its
  template renders, that component's own muted root rule. A mount's tag
  resolves to a component's file by the PARENT's OWN IMPORT of that
  name (a default or a named import; PascalCase and kebab-case are one
  comparison key); a tag the parent does not import states nothing.
- A component's ROOT BRANCHES: its template's first top-level element
  and every top-level element continuing its conditional chain
  (`v-else-if`, `v-else`). A branch's root is the branch's element when
  it carries a static class, else the first element along its
  first-child chain that does, THE CHAIN RUNNING ONLY THROUGH a built-in
  wrapper (`template`, `Transition`, `TransitionGroup`, `Teleport`,
  `Suspense`, `KeepAlive`, `component`, `slot`) or another component's
  mount (a popover's trigger), never through a plain element: a
  classless plain root has none, and a class on a descendant is no root
  class. ROOT CLASSES: the static classes every root branch carries.
- A MUTED ROOT RULE: a rule of the component's style declaring
  `--color-text-muted` whose every comma part is one class-only
  compound of its root classes, not waived, not disabled, declaring no
  `background` of its own (the arm's own-background letter, unchanged:
  7a is cut, section 8), and carried by a root branch that BEARS WORDS
  (the per-file words test on the CHILD's template: text or a mustache
  inside the branch; an icon-only root states nothing). The mount
  itself needs no words in the parent's template.
- The arm reads the rule under the mount's placements as the per-file
  arm reads them (the parent's fill rules and the three global sheets;
  the mount's own element and its ancestors in the parent's template,
  a nested mount's root classes counted among its element's). A
  placement on the mount's own element is withdrawn by G1 as it stands
  (a fill rule carrying the root's class plus one more, painting its
  own colour); one under an ancestor's fill by G5's line read, per
  comma part of the rule, in the PARENT's file: a step-up at rest,
  painting a colour of its own, on exactly two class-only compounds,
  the fill rule's last compound then THAT part's last compound, counting
  more classes than that part; no contender among the parent's muted
  rules, no muted rule of the parent an id, and NO OTHER muted rule of
  the child that can sit on that root (every comma part a class-only
  compound of its root or branch classes) carrying AT LEAST AS MANY
  classes as the step-up's two compounds (it would tie or out-rank it).
- A violation names the PARENT's file and the mount's line:
  `.tor-eid (ui/TorEntityId.vue's muted root inside a fill element)`.
  The remedy is the step-up in the fill's own file, or the child's root
  carrying its ink: never a list, never a waiver.
- THE HOVER PARTS ARE RULED NOT TAKEN: the arm reads fills at rest
  alone (the transient list); a hover-only fill yields no placement
  and needs no step-up; the step-up reader's fail-closed letter is
  unchanged.
- NOT READ, each a limit pinned as a choice: a muted rule on a class
  only some root branches carry; the child's muted rules on descendants
  and icon-only roots; a rule declaring its own background; a component
  whose root branches share no class; a fill of a grandparent (one hop).

**Ruling, 7b (the muted rule's key, PER PART).** A MUTED RULE READS THE
PLACEMENTS OF THE ELEMENTS ITS OWN PARTS MATCH, and each placement is
withdrawn only by the line read against THE PART THAT FOUND IT. For a
muted rule whose every comma part is class-only compounds joined by the
descendant combinator (the shape G5 already needs): a part's elements
are the words-bearing elements carrying every class of its LAST
compound, their ancestors carrying in order the classes of its earlier
compounds; EVERY part is read. A same-element placement found through a
part is withdrawn by G1 AS IT STANDS, read against that part (the fill
rule's last compound carries the part's last compound's FIRST class
plus at least one more, and paints its own colour: a two-class muted
part such as `.navrow.dim` keeps today's reading); a placement under an
ancestor's fill by G5's line against that part alone (its last
compound the step-up's second; its contender; the id), never against
the rule's last part alone nor against every part at once. A rule with
a part that is not class-only (a type, an id, an attribute, a
pseudo-class, another combinator) keeps the landed reading: the first
class token of the rule's last part's last compound, over every element
carrying it.

## 5. The pins and their mutants (A4)

| # | Unit | The pin | The mutant that reds |
|---|---|---|---|
| R1 | the gate, the resolver over synthetic maps | `--x` in brand's root and the package's dark theme block: dark the package's, light brand's; `--w` in tokens' root and the package's dark theme block: dark the package's; `--t` in all three theme blocks: tokens', in tokens' and brand's: tokens', in brand's and the package's: brand's; `--y` in the three roots: tokens', in brand's and the package's: brand's; `--z` only in the package's light block: light reads it, dark THROWS; a `var()` reference resolves through the chain; a circular one throws | each order restored in turn (a root before a theme block, brand's theme before tokens', brand's root before tokens', the package's theme blocks merged into its root map): its line reds |
| R2 | the gate, the readers over synthetic sheets | `:root { --a: 1 } :root:not([data-theme='dark']) { --c: 4 } @media (x) { :root { --a: 2; --b: 3 } }`: the root map holds `--a: 1`, no `--b` and no `--c` (a theme block is no `:root` block); a declaration ending on its block's close reads (the same sheet without its semicolons; the package's root regains its three names) | the reader at any depth: `--a: 2` and `--b: 3`; the semicolon demanded again: the sheet reads no `--a`, the package's root loses three |
| R3 | the gate, the tree | the ten swallowed declarations: eight move to their at-rest values (fast 120ms, base 200ms, slow 320ms, draw 600ms, ambient 1600ms, `--tor-shift` 4px, `--tor-shift-pane` 8px, `--tor-tree-indent` 24px), `--tor-step-guide-x` equal at 18px, `--tor-scale-pop` resolves NOWHERE at rest; `--color-change-transition-duration` 120ms in both themes | the walls read again: fast, base and slow 80ms, draw 0ms, ambient 0s, the shifts 0px, tree-indent 14px, the transition token 80ms; tokens.css dropped from the chain: the transition token throws naming `--tor-motion-fast` |
| R4 | the gate, the control | every standing cell, pinned ratio, composite and walk line reads the same before and after (the walks' four line sets identical, save W1's eight nouns) | none: the control the handoff records (139 steps, 0 moved) |
| S1 | the gate, the hex-hued reader | `#8a5a0610%` and `#facc1512%` read null (D1 and D2 skip, counted, the walk reds under `driftSlot`); `#8a5a06 10%`, a tab, a newline, `#8A5A06 10%`, `100%`, `0%` read; `var(--hue)10%` and `var(--a)85%,var(--b)15%` still read by their shapes | the `+` back to `*`: the glued string reads 10 percent; the `+` set in the two `var()` shapes: the glued legal literals are refused |
| S2 | the record | Chromium's verdict on each string of design 2 (`seam.log`): a record, no standing cell | none |
| W1 | the gate, the walk's lines, C4 | the eight one-layer lines read "on the <kind> fill over"; the sixteen others "on the <a> then <b> fills over" (three layers for P1 and P1b) | the plural restored: C4 reds on S1, S2, T1, T2; the singular everywhere: C4 reds on the other eight sites |
| G1 | the fixtures, G7 | a child whose single root `<span class="toy-id">` bears a mustache with `.toy-id` muted, mounted by import under `.row.active` (a law fill at rest, bound or static): flags the PARENT at the mount's line naming `.toy-id`; with `.row.active .toy-id` on `--color-text-secondary`: passes | the arm removed: the violating fixture passes; the violation moved to the child's file or the rule's line: the line pin reds |
| G2 | the fixtures, G7's near shapes | each flags: a hover-only step-up; an intermediate compound or an extra class in the step-up; a contender in the parent (`.row.active .toy-id.x` muted); an id in a parent's muted rule; a second filled ancestor without its step-up; a step-up standing in the CHILD's file; THE CHILD-SIDE CONTENDER (the child's `.toy-id.toy-on.is-x` muted, three classes against the step-up's three); a fill on the mount's own element painting no colour. Each passes: the contender with two classes; a fill on the mount's own element painting its own colour (G1); and, pinned as limits, a muted rule on a branch class alone, a muted descendant rule, an icon-only root, a root rule declaring its own `background`, a mount under a hover-only fill, a mount under no fill, a tag the parent does not import, root branches sharing no class | the at-rest test dropped: the hover-only fixture passes; the parent's file not required: the child's-file step-up passes; the contender's `at least` spelled `more` or the check removed: the contender fixture passes; G1's own-colour test dropped: the no-colour own-element fill passes |
| G3 | the fixtures, G7's root branches | a five-branch root (two spans, a link, a mount of a popover whose trigger carries the class, a button) reads its shared classes (the violating shape flags, the stepped passes); a classless plain root (`<div><span class="toy-id">`) reads no root class and passes even under a fill (the limit) | the chain cut at the mount: the popover branch contributes nothing, the root classes are empty, the arm reads nothing of the child and the VIOLATING fixture passes; the chain run through a plain element: the classless fixture flags |
| G4 | the tree, a pure helper exposing the arm's placements | the scan reads zero; the at-rest placements on the tree are FOUR, by parent and fill rule, each withdrawn through a step-up naming `.tor-eid` (`ResultDefectLinks.vue` under `.rdl-cand.active` and under `.rdl-primary`; `ResultDefectsTab.vue` twice under `.rdt-row.sel`) | `m7a` and `m7b` (one at-rest step-up part dropped in `ResultDefectLinks.vue`): one red each, naming the file, the mount's line and `.tor-eid`; `m7c` (the tab's): two; `m7d` (the id's root back to secondary): L21's violation check stays at zero, BLIND, and only the helper's count reds (the four gone) beside G1 |
| K1 | the fixtures, 7b: the ancestor compound | `.chiprow .kind` muted, no background; a `.kind` under `.primary` elsewhere, the evidence rows' `.kind` under no fill: passes | the first-class key restored: it flags, reading the match row's badge |
| K2 | the fixtures, 7b: every part | `.row .x, .row2 .y`: `.x` under `.row.on` unstepped, `.y` under `.row2.on` stepped by `.row2.on .y`: flags (the unstepped `.row .x`) | the last part alone read: passes |
| K3 | the fixtures, 7b: per part, not across | `.row .x` stepped by `.row.on .x`, `.row2 .y` by `.row2.on .y`: passes | the landed `every` across the parts restored: the `.row.on` placement demands `.row.on .y` and the clean fixture flags |
| K4 | the fixtures, 7b: G1 as it stands | `.navrow.dim` muted beside `.navrow.active`, which paints its own colour: passes (the tree's `.tfp-navrow.dim` and `.tgp-navrow.dim`) | G1 read against the part's whole last compound: flags |
| K5 | the fixtures, 7b: a part not class-only | `.y:first-child` muted under a fill, unstepped: flags, as today | that part read as nothing: passes |
| K6 | the tree, 7b | zero before and after; the handoff's counts (27 rules, 38 pairs coarse, 43 per part) | none on the tree: K1 to K5 are its kills |

## 6. The hazards, the gate's own known lists first

- THE KNOWN LISTS: L21's twelve slice files stay EMPTY and the closeout
  block keeps pinning it; G7 is a line of L21, no law id, no slice
  file, no waiver; `known/` gains no file. The widened scan reads zero
  on the landing tree (G4, K6): nothing waits on another change.
- A FALSE RED with no list to land on: a future host fill under which a
  muted-root component sits; the red names the parent's file and the
  mount's line, the remedy the step-up in the fill's file or the root
  carrying its ink. G7's limits (section 4) stay blind by choice and
  pinned: a true finding inside them opens its grammar line.
- THE RESOLVER FAILS CLOSED WHERE IT USED TO GUESS: a name only in the
  package's light block asked in the dark theme now throws (zero
  today); a motion token asked by a future walk reads its at-rest value.
  The mended declaration reader hands the walks three names more of the
  package's root: none asked.
- THE SEAM: a future hex-hued literal spelled with no whitespace skips
  its pair and reds the walk, the intended red (the page paints no
  wash).
- THE WALK's TEXT MOVES at eight lines: any log quoting "fills" for a
  one-layer site reads the singular after this change.
- The growth check and the anatomy laws read no file this change
  touches.

## 7. The zones (disjoint; no file under `web/src`)

- Z1 `web/tests/statusContrast.spec.ts`: the declaration reader, the
  block readers, the resolver (its factory, the one chain),
  `HEX_HUE_WASH_LITERAL`, the walk's note and C4's line pin, the cells
  R1 to R4, S1, W1. No site list, no measured pin moves.
- Z2 `web/tests/designLaw/scan.ts`: the L21 arm (G7, 7b) and its
  comments. `laws.ts` and `designSystemLaw.fixtures.spec.ts`: the stale
  "queued" words and the fixture pairs G1 to G3, K1 to K5.
  `designSystemLaw.spec.ts`: a header word if one grows stale; the
  tree's cells G4 and K6.
- Z3 the docs: `web/STYLEGUIDE.md` (the law paragraph: the lines named;
  the cross-file sentence), `web/styleguide/audit.md` (the law section).
- NO SHARED FILE IN FLIGHT: `fix-narrow-tier-overflow` landed
  (`376f0bda`) with its `P7.1` block at the gate file's end, apart from
  this change's regions; `fix-test-mechanics-batch-2` (its spec landed)
  reads `statusContrast.spec.ts` and never edits it.
- NOT touched: every component, every `known/*.json`, the three global
  sheets, `scripts/check-design-zones.sh` (no zone moves). The audit
  specs' gate cells (`auditFixCluster*.spec.ts`) edit nothing: they pin
  product rules, no file of which moves.

## 8. Returned, cut, never absorbed (each with its owner)

1. **7a, THE OWN-BACKGROUND EXEMPTION: CUT by the master's ruling,
   behind `fix-compare-shell-contrast` (queued).** Its letter, its pin
   (O1), its tree cell (O3) and its delta sentence leave this change
   for that change's or a later batch's: the scan reads one on a tree
   without that change's step-up, and hard rule 9 forbids the landing.
   The landed letter stands: any own `background` withdraws the arms.
2. **`.cmv-setbase`** (`views/CompareModeView.vue`): OWNER
   `fix-compare-shell-contrast`. The history rail's "Set as base" verb,
   `background: none` and muted, shown on the row's hover and focus,
   sits in `CompareShell`'s rail (`--color-bg-raised`), not on the
   canvas: on the TARGET row's accent fill muted reads **5.20:1 light
   and 5.60:1 dark** (`#e3efef`, `#1c3830`; the secondary tier 6.98 and
   6.96), and on a PLAIN row's hover wash, where it shows too, **4.72:1
   light and 4.05:1 dark** (`#e0e2e2`, `#414a49`: UNDER AA in dark;
   secondary 6.34 and 5.03). By the gate's blend; the page's own paint
   is that change's first measure. The shape: the two rules `.pvt-setbase`
   took, and the hover wash's.
3. **G1's corner for a two-class muted part**: `.navrow.dim` under
   `.navrow.active` is withdrawn though, both classes present, the
   later muted rule would win; sound at the tip by the bindings' mutual
   exclusion (`.tfp-navrow`, `.tgp-navrow`), unread by the scan.
   DISPOSITION: a limit, pinned (K4); its own line, measured, if ever
   wanted: the design system's.
4. **G7's one hop and its rootless branches**: a grandparent's fill, and
   a component whose root branches share no class (DashboardsLanding's
   `.notice` at the tip), stay unread. DISPOSITION: limits, pinned (G2,
   G3); a true finding inside them opens its grammar line: the
   scanner's next change.
5. **`audit.md`'s "custom-surface licence" paragraph**: stale since the
   closeout. OWNER: the daily micro (A13); not touched here.
6. **The `.tok.conn` connectors** (`TorFilter.vue`, `TorFilterLane.vue`):
   compliant, no action; named because the first-class key read ten and
   nine placements of other elements for them. OWNER: none (closed by
   7b).

## 9. The deltas' basis (two MODIFIED, one ADDED, by the lane's script)

`design-system` MODIFIED twice, each a PURE ADDITION after an anchor of
the block as the main spec stands (the lost words ZERO by construction
and proven by the count; `build-deltas.py`, `build-deltas.log`,
`deltas-check.log`): "The ratchet's known lists are empty and the
audit-cluster-2 debt is closed" (+1097 words, 0 lost, +3 scenarios: G7
and the muted rule's key, two grammar lines after G8's, and theirs) and
"An entity id's prefix steps on every fill that reaches it" (+164, 0,
+1: the cross-file line, landed); ADDED once (692 words, 4 scenarios):
"The contrast gate's resolver, literal readers and walk read the
cascade's own shapes" (items 1 to 5), which round 1 moved out of the
rule readers' block, whose title is one reader's selector position.
