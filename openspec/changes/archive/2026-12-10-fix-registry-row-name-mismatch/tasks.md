# Tasks: fix-registry-row-name-mismatch

Lane law (AGENTS.md): every command through the devtool (`just dev ...`, or `./devtool` after `just dev-build`); the unit files run by hand in the lane-worker law's form (`cd web && pnpm run test tests/registryRowName.spec.ts tests/defectsPolish.spec.ts --maxWorkers=2`), never two compile-heavy gates at once; `dev lint` ONCE, at the end. The lane works in its own clone (`web/node_modules` a symlink to the worktree's: never an install through it). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; the test mechanics are the implementer's (A4). SEVEN zones (design 6). The prototype the spec author measured (`$HOME/.tmp-ci/rrn-spec-logs/proto-fix/`, never committed) is a reading aid: the product is written by the spec.

## 1. The before, on the tip (the lane's clone; read, never edited)

IMPLEMENTER'S NOTE (rrn-impl, GLM-5.4, PRE-REVIEW): the ticks below are
the implementer's, each with its evidence under
`$HOME/.tmp-ci/rrn-impl-logs/`; the master re-ticks at the landing. WHAT
THE SPEC WAS SILENT ON, RULED BY THE IMPLEMENTER (for the review): (1) an
EIGHTH file, flagged: `web/tests/defectsLook.spec.ts`'s F-R2 cell hand-built
the group head's name from the parts' raw DOM text and read "Suggested  2
defects" under R4 (red alone on the fix, green alone on the tip's product);
its parts are now read as the accessibility tree reads them, their edges
trimmed, one token; `ds-defects-look.e2e.ts`'s P8/F-R2 (Chromium's own
name) needed nothing: 32 passed on the final build. (2) The nameless mute
and the fallback chip ride inside the named mute's and the override cell's
pins (thirteen cells, the spec's counts kept). (3) A fact with no box is
never marked (a category the lane's container query dropped, a row not
laid out): the delta's "a fact that was never in the box is never marked".
(4) The grouped cells wait on every expected head before opening any: each
source's head renders once its own fetch has landed.

- [x] 1.1 `defectsPolish.spec.ts` whole: ORACLE: green (20 cells; its M10 cell asserts the treeitem's `aria-label`, the attribute a labelledby outranks: the dead pin this change re-cuts).
- [x] 1.2 The registry under axe by hand (`registry-row-name.e2e.ts` as task 6 writes it, on the tip): ORACLE: 8 cells red at "label-content-name-mismatch over the registry" (12 violations flat, 16 grouped, both themes at 1440 and 390).

## 2. Z1: `web/src/components/defects/RegistryRow.vue` (design 3: R1, R2, R3, R5)

- [x] 2.1 THE SOURCE (R1, R5): `rowLabelledby` (the id chip, the kind chip, the facts, the title, the override or fallback chip: each that renders, in DOM order), `partId` over `useId()`, the ids on the five elements; the list anatomy's root binds `:aria-labelledby="rowLabelledby"` and carries NO `aria-label`; `rowAria` stays on the open verb. The docblock names the law (web-ui-defects "The registry row's name is its visible text") and the tip's defect. ORACLE: U1 ×4, U3, U4, U7 green.
- [x] 2.2 THE SEPARATORS (R2): a whitespace text node after the id chip, the kind chip, the facts box and the title (`{{ ' ' }}` beside each closing tag; whitespace inside a flex container renders nothing). ORACLE: U2 ×4 green; M3a, M3b, M3c, M9 red by hand.
- [x] 2.3 THE CLIPPED FACTS (R3): `factsEl` on the facts box; `measureClipped` marks every `.fact` whose box lies below the one-line box (`aria-hidden`), a ResizeObserver on the box and its children, a post-flush watcher on the facts' texts, `onBeforeUnmount` disconnecting; with no ResizeObserver nothing is hidden. ORACLE: U5 ×2, U6 green; M5, M6 red by hand.
- [x] 2.4 The style block byte-identical (`git diff` reads the script and the template alone).

## 3. Z2: `web/src/components/defects/RegistryLane.vue` (design 3: R4)

- [x] 3.1 The group row's title slot: one whitespace text node after the toggle (`</button>{{ ' ' }}`). ORACLE: U8 green; M7 red by hand; the style block's checksum read before and after, equal.

## 4. Z3: `web/tests/registryRowName.spec.ts` (design 4: U1 to U6)

- [x] 4.1 The file: `RegistryRow` mounted alone (the api module mocked), one fixture of every kind (a suggestion with its kind chip, a defect, a defect with the override chip, a named mute); the tokenizer axe's own in the file's words; the capturing ResizeObserver stub; the geometry written per element. ORACLE: 13 cells (U1 ×4, U2 ×4, U3, U4, U5 ×2, U6).

## 5. Z4: `web/tests/defectsPolish.spec.ts` (design 4: U7, U8)

- [x] 5.1 The M10 cell re-pinned: the treeitem carries no `aria-label`; its `aria-labelledby` resolves, in order, to the id chip, the kind chip, the facts and the title (the relative times matched by shape); the defect twin without a kind chip; the verb keeps the comma form. ORACLE: the cell green; M1, M2, M4, M8 red by hand.
- [x] 5.2 The group cell: the route mock's query made per-cell (`ref`); with `?group_by=status` the Suggested head's label and count do not glue.

## 6. Z5: `web/tests/journey/registry-row-name.e2e.ts` (design 4: the computed pins)

- [x] 6.1 The world: `beforeAll` dismisses one live suggestion (`POST …/triage/queue/{id}/dismiss`, mode future) and creates one manual mute (`POST …/mutes`; the answer is a LIST); `afterAll` reopens and deletes. ORACLE after a run: 0 mutes, 0 dismissed on the server.
- [x] 6.2 The cells: both themes × 1440 / 390 with touch × flat / grouped (every collapsed head opened); the surface PRESENT before the scan (a suggestion, a defect, the mute, the dismissed row; under grouping the heads); `everyRowInView` by a taller viewport, polled to a scroll gap of 0.
- [x] 6.3 P-A: `AxeBuilder.include('[data-testid="registry-list"]').withRules(['label-content-name-mismatch'])`: zero violations and at least one pass per treeitem.
- [x] 6.4 P-B: every treeitem's name over CDP (`DOM.enable`, `DOM.getDocument`, `DOM.querySelector`, `Accessibility.getPartialAXTree` with `fetchRelatives: false`), token for token the row's visible parts read off the page (`display` not none, not `aria-hidden`, not hidden); no name starts with "Select "; none contains its verb's name.
- [x] 6.5 P-C: the verb's name matches the compact form (the count optional: a mute has none).
- [x] 6.6 The file alone on a private port: ORACLE: 8 passed (19.0 s at the spec's); cM1, cM5, cM7 red and cM2 green on their builds by hand.

## 7. Z6: `web/tests/designLaw/a11y-known.json`

- [x] 7.1 The `key-defects-dark` entry deleted (`"key-defects-dark": []`); the two vendored-viewer entries stand. ORACLE: the JSON parses; the visual a11y gate's shrink-only cell green at the master's committed-tree check (the entry no longer fires).

## 8. Z7: `web/styleguide/TorListRow.md`

- [x] 8.1 The sentence under "The accessible name separates its parts" replaced by design 7's. ORACLE: no other line moves.

## 9. The pins and the mutants (design 4; each applied by exact single replacement, run, restored; the checksum read before and after, equal)

- [x] 9.1 The unit tier: M1, M2, M3a, M3b, M3c, M4, M5, M6, M7, M8, M9, each red at its cell (design 4's table), both files whole again after each (34 passed).
- [x] 9.2 The computed tier: cM1, cM5, cM7 and cM2 each on its own build by the recipe's steps, a clean seed on the lane's private port, stopped by the recorded pid; each as design 4's table reads.
- [x] 9.3 The tree after each: `git status --short` reads the zone files alone.

## 10. The lane's gates

- [x] 10.1 `vue-tsc -p tsconfig.vitest.json` over the two unit files and the journey: 0 (the app's `vue-tsc -b` reads them too: a red there leaves a stale dist for the embed).
- [x] 10.2 The two unit files whole (`--maxWorkers=2`): 34 passed; the journey file alone: 8 passed.
- [x] 10.3 `openspec validate fix-registry-row-name-mismatch --strict`: GREEN.
- [x] 10.4 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included; `bash scripts/token-lint.sh` green (no token moves).
- [x] 10.5 The typos count at or under the maximum; `bash scripts/check-layout.sh` and `bash scripts/check-skill-links.sh` green.
- [x] 10.6 `dev lint`, once, at the end.

## 11. Reviews and landing (the master)

- [x] 11.1 The spec's review (opus, round 1; re-checks on sonnet, A6) before any implementation; then the code review (sonnet, a fresh context) on the lane's commit, by mutation (A9: M1, M4, cM1 by hand); the UI pairs at the flash tier (design 5, H2: before and after pixel-equal, both themes at 1440 and 390, flat and grouped), the opus UI review if a pair differs; one fix round to the same implementer (A7).
- [x] 11.2 Lands by strict pathspec: the seven zones, the change's directory, and the flagged eighth file `web/tests/defectsLook.spec.ts` (the implementer's note, item 1: one `.trim()`; the pin that names the changed head moves with the change).
- [x] 11.3 The committed-tree check: the two unit files whole and `defectsLook.spec.ts` (34 cells); `registry-row-name.e2e.ts` on a clean seed; the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); the token lint; the vocabulary; the visual a11y gate's `key-defects-dark` with the entry gone; the docs leg.
- [x] 11.4 The ledger line (A12): X-a and O3 closed as this change; F-1 (the primitive's contract) and F-2 (the content-named rows that hold a control) queued with design 9's wording; F-3, F-4, F-5 recorded.
- [x] 11.5 Archive the change: the delta lands in `openspec/specs/web-ui-defects/spec.md` (one requirement added, one modified).
