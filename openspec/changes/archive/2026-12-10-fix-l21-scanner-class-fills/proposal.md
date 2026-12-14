# Fix the L21 scanner: it reads the classes a binding adds, a fill's at-rest parts, the step-up rule and the file's own lines; the contrast gate's readers read a selector wherever they stand

## Why

THE FINDING (the master's brief, verbatim): "the design-system's L21
scanner (the muted-on-fill law's gate: `web/tests/designSystemLaw.spec.ts`
and its CSS readers) misses fills that arrive through a `:class` binding,
and its readers (`ruleDecl`, `ruleHas`) find a selector only at the start
of a line. Recorded by the spec review of
`fix-run-switcher-row-semantics`
(`_work/briefs/spec-review-fix-run-switcher-row-semantics.round1-opus.md`,
its L21 note) and the body-inset reviews." A SCANNER change, not a micro
(the review's ruling: widening the template arm is logic that may find
sites). Read first, as the brief orders: the design-system spec's closeout
requirement (the landed law's grammar lines G1 and G2), the
add-design-system design's §4.3 (the law gate, "the grammars are the
spec"), and the scanner as built (`web/tests/designLaw/scan.ts`).

WHERE THE TWO NAMED PARTS LIVE. The template arm is
`templateClassesUnderFill` in `scan.ts`: it reads a STATIC `class`
attribute alone (its own comment: ":class bindings are invisible
(documented limit)"). `ruleDecl` and `ruleHas` are not the design-law
gate's: they are the CONTRAST gate's readers (`statusContrast.spec.ts`,
the live words' and the switcher's quiet words' measured walk), and the
review named them as the fold's mechanical hazard ("each selector on its
own line"). Both are this change's (U1 to U4, U5).

MEASURED FIRST, on the tip `f17d5ae6` (a clone; the probe and its four
reports under `~/.tmp-ci/l21-spec-logs/`, never committed; design 0).

- THE BLIND SPOT BY EXAMPLE. `RunSwitcher.vue`'s option row is
  `<li class="rs-opt" :class="{ active: i === active, current: … }">`,
  `.rs-opt.active` paints `control-bg-hover`, and `.rs-when`,
  `.rs-mark-base` and `.rs-mark-hidden` read muted inside it. The landed
  scan reads ZERO there: the row's classes are `rs-opt` alone. The tree
  holds three such hand-fixes (that row, the group-by picker's and the
  filter picker's quiet text), each written against the law by eye
  because the gate could not see the fill.
- THE POPULATION. 435 `:class` bindings in 273 `.vue` files: 358 object
  literals, 32 bare names or member expressions, 16 other expressions
  (interpolating template literals, an index), 14 conditionals, 13
  arrays, 2 calls. 106 elements carry a binding whose tokens complete a
  state fill rule.
- THE READERS BY EXAMPLE. The three-selector rule
  (`.rs-opt.active .rs-when`, `.rs-opt.active .rs-mark-base`,
  `.rs-opt.active .rs-mark-hidden`), each selector leading its own line,
  is the only reason its pins read; collapsed onto one line, `ruleDecl`
  reads `null` and `ruleHas` `false` for the second and third (a
  format-only change reds the gate: a false red). Worse, a later one-line
  comma group that re-paints a winner (`.rs-opt.active .rs-when,
  .rs-opt.active .rs-live { color: var(--tor-live-pulse) }`) is invisible
  to `ruleDecl`: it returns the earlier value and the gate stays green
  while the page paints the pulse (a false green). At the tip no selector
  the gate asks for is unreadable; two real rules stand in the shape
  (`.primary, .ghost { … }` in `GlobalRequirementsSources.vue` and
  `RequirementsSourcesSection.vue`: their `.ghost` half is unreadable).
- A THIRD BLIND SPOT, found by the measure (beyond the brief's two; U4).
  `cssBlocks`, the L21 and L22 reader, CUTS comments before it counts
  lines and dates a rule where its buffer begins: of 5,694 style rules
  4,532 (80 percent, 274 files; 593 muted rules; the largest drift 299
  lines) are named on a wrong line on the style blocks, and more as the
  law runs it (the whole `.vue` is fed: `RunSwitcher.vue`'s `.rs-when`
  is named at 676, its line is 771). The waiver is looked up at that
  wrong line: a marker on the rule's own line is missed.
- WHAT THE WIDENED SCANNER FLAGS: the landed scan reads 0; the widened
  scan reads 12 muted rules in 8 files, EVERY ONE A TRUE FINDING (design
  0's table, each read in its source), and exempts 9 rules in 4 files:
  exactly the three hand-fixes' words, through the step-up rule each
  carries (U3; without that line the widened scan reds on compliant
  sites). The two widenings separate: the bound classes alone 12 hits (7
  exempt), a conditional comma part alone 0, both 12 (9 exempt).

## What Changes

- **U1, the arm reads bound classes (G3).** An element's classes become
  its static tokens UNION the tokens its `:class` or `v-bind:class`
  binding states literally: an object literal's keys (bare, quoted,
  shorthand) and the plain string literals standing as an array's
  elements, a conditional's branches or a concatenation's operands. A
  computed key, a bare name, a member or call expression and an
  interpolating template literal state nothing (the limit, narrowed from
  every binding to 54 of 435). A literal in an object's VALUE is never a
  class.
- **U2, a conditional part excludes its part alone (G4).** `.tgp-row:hover,
  .tgp-row.active { background: … }` keeps its `.active` part as a fill
  at rest; the landed test drops the whole rule. No verdict moves at the
  tip; the step-up line needs it (the pickers' active rows ride such a
  list).
- **U3, the step-up line (G5).** A muted rule of classes alone, under an
  ANCESTOR's fill, is exempt when the file steps it up on that fill: a
  rule at rest, a colour of its own (never muted, never `inherit`), on a
  part of exactly two class-only compounds (the fill's class set, then
  the muted rule's last compound's) counting more classes than the muted
  part; withdrawn by a contender (another muted rule of that shape) and
  by any placement without its step-up.
- **U4, the reader's lines are true (G6).** `cssBlocks` blanks comments
  and dates a rule at its selector's first character (the anatomy's
  `cssRules` already does both): a violation names the file's line, L21
  and L22 alike, and the waiver is read at the rule's line.
- **U5, the contrast gate's readers.** `ruleHas` and `ruleDecl` read a
  selector in ANY position of its rule's selector list, split on the
  commas outside every bracket; `ruleDecl` keeps "the last rule wins".
  The three-line spelling stops being a pin's precondition; no component
  changes.
- **U6, the docs.** `web/STYLEGUIDE.md`'s law paragraph and
  `web/styleguide/audit.md`'s law section name the four grammar lines;
  the scanner's own comments (L21's limit, in the arm's docstring and the law's header; L37's and L35's references to it) say
  what the arm now reads.

## Capabilities

- `design-system`: MODIFIED "The ratchet's known lists are empty and the
  audit-cluster-2 debt is closed" (cut from the current main spec; a PURE
  ADDITION: the four grammar lines and their seven scenarios after G2's);
  ADDED "The contrast gate's rule readers read a selector wherever it
  stands in its rule".

## Impact

- THE ZONES (design 8): the law (`web/tests/designLaw/scan.ts`,
  `laws.ts` and `designSystemLaw.spec.ts` header comments,
  `designSystemLaw.fixtures.spec.ts`), the contrast gate's readers
  (`web/tests/statusContrast.spec.ts`: the two readers and their fixture
  block; no site list), the two docs. NO component, NO `known/*.json`
  file, NO waiver.
- THE ORDER (hard rule 9: the lists are empty and stay empty; the
  closeout pins no waiver). The widened scan cannot land on a tree where
  it reads anything but zero, and the twelve true findings are never a
  side-fix: they are fixed FIRST by their own change (design 6 carries
  its brief: the table, the fix shape, the zones S4, S5, S6 and S6b),
  and this change lands after it, on that tree, its committed-tree check
  the proof. Work in progress: two changes, not one.
- Queued to the next daily micro (`fix-micro-2026-12-09` has landed
  its code), never absorbed (design 10): the stale
  "at sites its scanner cannot see" in `web-ui-reports`' "Run context in
  nav" and in `RunSwitcher.vue`'s rule comment; `audit.md`'s stale
  "custom-surface licence" paragraph, found while reading.
