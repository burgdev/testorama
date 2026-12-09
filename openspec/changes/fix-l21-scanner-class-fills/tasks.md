# Tasks: fix-l21-scanner-class-fills

Lane law (AGENTS.md): every command through the devtool (`dev check`, the lane gate; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Three zones (design 8). THE PRECONDITION: the sites change has landed (design 6; hard rule 9 forbids a list and the closeout a waiver). An item that outgrows its brief RETURNS to the master (a false red on a site is reported with its shape, never listed, never waived, never fixed beside).

## 0. The precondition and the baseline

- [ ] 0.1 The tree: the sites change (design 0's twelve rules, eight files) is landed and archived, and `git log` names its commit; otherwise STOP and report.
- [ ] 0.2 The landed scan reads 0 over the corpus (the ratchet's L21 test green at HEAD): the baseline, recorded in the handoff.

## 1. Z1: the law (`web/tests/designLaw/scan.ts`)

- [ ] 1.1 U1, G3 (design 1): `templateClassesUnderFill`'s class reader takes `class`, `:class` and `v-bind:class` (either quote). A static value reads its tokens as today; a binding's value goes through a binding reader that states what design 1 lists (an object literal's keys, bare, quoted or shorthand; the plain string literals in value position; a computed key, a bare name, a member or call chain and an interpolating template literal nothing; a literal in an object's value never a class) and ALWAYS advances (a value it cannot parse states nothing and ends). The function's comment replaces ":class bindings are invisible (documented limit)" with what it reads and the limit that stays; L37's comment keeps L37's own limit and stops citing L21's arm. So do the two other comments of the file that cite the arm's blindness: L21's own law header ("Static class attributes only (:class bindings are dynamic … documented limit)") says what arm 3 reads, and L35's `isEmptyProse` header ("a `:class` binding is invisible, as in L21's template arm") keeps L35's limit in its own words and drops the reference.
- [ ] 1.2 U2, G4 (design 2): the CONDITIONAL test runs per comma part wherever a fill rule is collected (the file's own rules, the three global sheets, arm 2's fill compounds).
- [ ] 1.3 U3, G5 (design 3): arm 3's per-placement exemption gains the step-up line beside G1's, as design 3 states it: compounds of classes alone; a step-up per muted part (at rest in the part read, `OWN_COLOR`, exactly two class-only compounds: the fill's class set, then the muted part's last compound's, counting more classes than the muted part); no contender and no muted id; every placement.
- [ ] 1.4 U4, G6 (design 4): `cssBlocks` blanks a comment and dates a rule at its selector's first character (the anatomy's `cssRules` shape); L21 and L22 name true lines and read the waiver at the rule's.
- [ ] 1.5 Nothing else: the arms' order, `FILL_BG`, `MUTED_COLOR`, the disabled exemption, the words test, the icon-only exemption, L22's G2 and the anatomy laws untouched. `laws.ts` and `designSystemLaw.spec.ts` change only if a header word of theirs grew stale (none has at the tip).
- [ ] 1.6 The tree after each unit: the landed scan's count recorded before the first edit (0), and after U1 and U2 together, after U3 and after U4 (the handoff's four numbers; at the tip's tree WITHOUT the sites change they read 21, 12 and 12: the nine false reds gone with U3 is the line's own proof).

## 2. Z1: the fixtures (`web/tests/designSystemLaw.fixtures.spec.ts`)

- [ ] 2.1 P1 (design 7): the row shape, bound state, muted child with words, flags; the child on secondary passes.
- [ ] 2.2 P2: one pair per binding shape of design 1 (the readable each completing a fill and flagging; the opaque each passing over a fill named for what a wrong reader would state, as `.row.cls` over `row.cls`), the value's literal (`.row.table` passes, `.row.on` flags); the termination pin over the tree's own bindings (the gate's run, or a direct table the implementer chooses).
- [ ] 2.3 P3: `.row:hover, .row.on` with a static `row on` flags; `.row:hover` alone passes.
- [ ] 2.4 P4 and P5: the step-up shape passes, G1's same-element shape with its state class bound passes, and the clean side of the count (`.row .when` under `.row.active .when`); the near shapes of design 7's row each flag (another state, a contender, hover-only, an attribute-state step-up, `inherit`, an intermediate compound or an extra class in the step-up, a pseudo-class on the muted part, an equal count, a second filled state).
- [ ] 2.5 P6: L21's hit behind comments and a blank line names the rule's line and honours the marker on the line above; one L22 pair alike.
- [ ] 2.6 The four standing L21 tests keep their counts and verdicts.

## 3. Z2: the readers (`web/tests/statusContrast.spec.ts`)

- [ ] 3.1 U5 (design 5): `ruleHas` and `ruleDecl` read a selector in any position of its rule's list; the list is split on the commas outside every bracket and quote; a part matches whole; the last rule wins.
- [ ] 3.2 P7: a readers' block over synthetic sources (a one-line group; the later group wins; no over-read: `.a .y-x`, `.y` inside `.a:is(.y, .z)`, an absent selector; the comma inside `:is()` or an attribute's value no separator (`.a:is(.y, .z)` and `.y[data-x='a,b']`, each whole, read their value)) and the tree's own `RunSwitcher.vue` text.
- [ ] 3.3 No site list, no measured value, no threshold moves: the live words' and the quiet words' tests read what they read today.

## 4. Z3: the docs

- [ ] 4.1 `web/STYLEGUIDE.md`, the law paragraph: "the two grammar lines (L21's same-element state rule, L22's letterless glyph)" becomes the six, named.
- [ ] 4.2 `web/styleguide/audit.md`, the law section after the cluster-2 paragraph: the template arm's reading (the bound classes, the at-rest parts, the step-up line, the true lines) and the limit that stays. The "custom-surface licence" paragraph is NOT this change's (design 10).

## 5. The mutants, logged (A9: the reviewer re-runs them on the shared caches)

- [ ] 5.1 Design 7's mutants for P1 to P7, each restored (the fixture red), restored back (green); the tails in the handoff.
- [ ] 5.2 P8: the widened scan reads zero on the tree; each of the twelve sites reverted in turn (its step-up dropped), the scan reds naming its file; twelve runs, the tails in the handoff.

## 6. The gates

- [ ] 6.1 The unit slice by file, by hand: `tests/designSystemLaw.fixtures.spec.ts`, `tests/designSystemLaw.spec.ts`, `tests/statusContrast.spec.ts` green whole.
- [ ] 6.2 `dev check` green.
- [ ] 6.3 `openspec validate fix-l21-scanner-class-fills --strict` green.
- [ ] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 6.5 `./devtool typos` green.
- [ ] 6.6 No screenshot and no UI review: no pixel moves (the gate's verdict on the tree is zero before and after); the handoff says so, so the dispatch names no web surface.
- [ ] 6.7 THE WEB GATES AT EVERY LANDING: `bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts` with L21's and L22's lists EMPTY, `reportTypeFloor.spec.ts`) named in the handoff for the master's committed-tree check; web surfaces: none.
- [ ] 6.8 `dev lint`, once, at the end.

## 7. The landing (the master's)

- [ ] 7.1 The reviews: the spec review opus (round 1 and any round with a logic change; re-checks on sonnet, A6); the code review GLM-5.4, the routine tier (test code, no UI surface; the master's call at the dispatch); no UI review.
- [ ] 7.2 The MODIFIED block re-verified a pure addition against the main spec as the landing finds it (at `f17d5ae6`: 115 lines kept, 127 added, none dropped; the combobox laws' block of the same file lands before or after, never both at once).
- [ ] 7.3 The ledger line (A12); design 10's queued items carried verbatim to the next micro, never dropped.
- [ ] 7.4 Archive the change.
