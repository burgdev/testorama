# Evidence: fix-registry-row-name-mismatch

The spec author's dry run on the tip `14bd724e` (the clone
`$HOME/.tmp-ci/rrn-spec`, branch `rrn-spec`). The logs live under
`$HOME/.tmp-ci/rrn-spec-logs/` and are never committed; this file
carries their result lines. Nothing under `web/` was left edited: the
three files this change names or measured read their tip checksums
again at the end (section 7). The tree moved to `dd248d44` during the run
(ten commits: the quick rail's landing `d4cb512a` and archive, the L21
sites' landing `83fbf1b1`, ledger beats); `git diff --stat 14bd724e
dd248d44` over the nine files this change names or measured
(`RegistryRow.vue`, `RegistryLane.vue`, `TorListRow.vue`,
`defectsPolish.spec.ts`, `a11y-known.json`, `a11y.vis.ts`,
`styleguide/TorListRow.md`, the `web-ui-defects` and `web-ui-shell`
specs) reads empty: the same blobs at both.

The build: `_web-build-steps` by hand (`gen-web-buildinfo.sh`,
`pnpm run build`, `gen-embed.sh`, the Go build at four workers, each
under the compile slot; vue-tsc and vite green). The serve: a fresh
SQLite file, a fresh storage dir, an EMPTY config dir, the recipe's
own env on `127.0.0.1:8954`; the demo seed and the journey extras
(`demo-seed.sh`, `seed-journey.sh`); every server stopped by its
recorded pid through `scripts/stop-recorded-pid.sh` (the exe read,
argv `serve`). Engines: Chromium 156.0.8078.4 (Playwright 1.64.1),
axe-core 4.14.1 (the vendored `axe.min.js`, injected by the
debugger's evaluation as `@axe-core/playwright` does), vitest 4.1.12.

## 1. The name on the tip (Chromium's accessibility tree, over CDP)

The clean seed (10 suggestions, 1 defect in state new, 0 mutes) and
an enriched registry (the same server after the public API: 2 manual
mites, 4 defects in four states, 5 live and 2 dismissed suggestions).
`probe/rows-probe.mjs`; per cell a JSON and a PNG under `probe/`.

| Row | Words | The name |
|---|---|---|
| suggestion, "AssertionError: attempt one fails" | 25 | "Select AssertionError: attempt one fails Suggested SUG-CW4TR42 fingerprint suggestion Suggested ·1× ·seen 14m ago AssertionError: attempt one fails SUG-CW4TR42, Suggested, 1×, AssertionError: attempt one fails" |
| defect, new | 35 | "Select journey-new-defect: the second group for the treeitem-name pin New DFC-5TTJSGR New ·0× ·updated 14m ago journey-new-defect: the second group for the treeitem-name pin DFC-5TTJSGR, New, 0×, journey-new-defect: the second group for the treeitem-name pin" |
| defect, closed | 21 | "Select AssertionError: <script>…</script> Closed: fixed DFC-FN4XXZ1 Closed: fixed ·1× ·last seen 20m ago AssertionError: <script>…</script> DFC-FN4XXZ1, Closed: fixed, 1×, AssertionError: <script>…</script>" |
| suggestion, dismissed | 45 | "Select AssertionError: expected 4 items in the cart, got 3 Dismissed SUG-6VVM992 fingerprint suggestion Dismissed ·1× ·dismissed · until Jan 1 ·seen 20m ago AssertionError: expected 4 items in the cart, got 3 SUG-6VVM992, Dismissed, 1×, AssertionError: expected 4 items in the cart, got 3" |
| mute with a case name | 10 | "Muted CASE-02D5771 Muted ·manual ·flaky locator com.journey.xss.… CASE-02D5771, Muted, com.journey.xss.…" |
| mute, nameless | 15 | "Muted Muted ·manual ·waiting for the device farm fix ·until just now CASE-887F608 Muted, CASE-887F608" |
| a group head | 3 | "Suggested 5 defects" (clean; for the rule's reader "Suggested5 defects") |

The row's `aria-label` ("SUG-CW4TR42, Suggested, 1×, <title>") sits
on the root beside the primitive's `aria-labelledby` and loses.

## 2. The rule on the tip (`label-content-name-mismatch`, serious)

### 2.1 The clean seed, both themes (the counts identical)

| Cell | Violations | Read as |
|---|---|---|
| 1440×900 flat | 9 | every row in the lane's box (8 suggestions, the defect); the 2 rows below the fold NOT READ |
| 1440, a 2600px viewport (and the 560px lane at 900) | 11 | 11 of 11 |
| 1440×900 grouped by status | 9 + 1 "pass" | 8 rows and the head `#reg-g-suggested`; the "pass" is the ninth row with its chips alone inside the box (its facts box and title clipped below it: measured by rect) |
| 390×844 flat / grouped / select mode | 9 / 8 / 6 | the box's count (the bulk bar and the Select bar take room) |
| 390, a 4200px viewport | 11 | 11 of 11 |
| 1440 with a row's detail open; with a row checked | 9; 7 | the box's count again |

### 2.2 The enriched registry (13 rows), every row in view

| Cell | Violations |
|---|---|
| 1440 light flat; 1440 dark grouped; 390 light flat; 390 dark grouped | 13 / 13 / 13 / 13 |
| under grouping | every head fires too (7 of 7: suggested, dismissed, new, open, verifying, closed, muted) |
| 390×900 (the box) | 9; the tenth row's top in view, its text clipped: not read |

### 2.3 The rule's reader (axe 4.14.1, read from the source, confirmed in the page)

- It matches an element whose role is a widget's and named from
  content, that carries an `aria-label` or an `aria-labelledby`, and
  whose visible text is not empty. A row named by content alone is NOT
  read (measured: the labelledby and the label removed: 0 violations,
  0 passes, the name unchanged).
- Its visible text (`visibleVirtual`) concatenates the descendant
  text nodes whose parent is visible: no separator between elements,
  a `::before` dot is not text, a 1×1 clipped `.glabel` is hidden.
- `isVisible` recurses to the ancestors: an element clipped by an
  `overflow` ancestor's box (rect overlap), or scrolled out of the
  window, is not visible; so a row below the lane's fold is not read
  and a partly clipped row is read partly.
- Both strings are tokenized (`e2`: parenthesised groups removed,
  NFKD, emoji out, EVERY punctuation or symbol run to a space,
  sanitized, `Intl.Segmenter` words) and the rule fires unless the
  visible tokens are a CONTIGUOUS run of the name's (the replica of
  the tokenizer in the probe agrees with the rule on every row).
- So, in every row, three glues ("…6M3Q8SAfingerprint
  suggestionsuggested1×seen…" against the name's "… fingerprint
  suggestion Suggested1×seen …"): the id chip against the kind chip,
  the chips against the facts, the facts against the title; in every
  head, the label against the count ("Suggested5 defects").
- The clipped facts: at 390 the seen lead of every suggestion row
  (the kind chip takes the room); at 1440 a mute's long reason. In
  the name (name from content reads clipped text), not in the rule's
  visible text, BETWEEN the visible facts and the title.

### 2.4 The journey prototype against the tip binary (the clean seed + the cell's world)

`registry-row-name.e2e.ts` (the prototype), 8 cells: 8 failed at
P-A; 12 violations flat (11 rows and the mute), 16 grouped (the 12
and 4 heads), in all four theme × tier cells.
`journey-proto-on-tip.log`.

## 3. The fallthrough (a scratch mount under vitest, never committed)

| The host passes | The root carries |
|---|---|
| `aria-label="host name"` alone | `aria-labelledby="tor-row-v-0-title tor-row-v-0-meta"` AND `aria-label="host name"`: the parts list wins, the label is dead |
| `aria-labelledby="host-a host-b"` | `aria-labelledby="host-a host-b"`: the fallthrough replaces the primitive's binding |

## 4. The prototype at the unit tier

| Run | Command (in `web/`) | Result |
|---|---|---|
| both files on the TIP | `pnpm run test --maxWorkers=2 tests/defectsPolish.spec.ts tests/registryRowName.spec.ts` | 13 failed, 21 passed (34): the new file 11 of 13 (the 2 greens are the unchanged law and the no-observer cell), the M10 cell and the group cell |
| both files on the PROTOTYPE | the same | 34 passed |
| the tip's `defectsPolish.spec.ts` alone | `pnpm run test tests/defectsPolish.spec.ts --maxWorkers=1` | 20 passed (the M10 cell green on the dead attribute) |

| Mutant (`mutants-unit.py`; each restored, the checksum equal) | Red cells (34) |
|---|---|
| M1 the labelledby binding dropped | 6: THE SOURCE ×4, NO CONTROL, the M10 cell |
| M2 the aria-label restored under it | 5: THE SOURCE ×4, the M10 cell |
| M3a / M3b / M3c a separator removed (the kind chip / the facts / the id chip) | 1 / 4 / 1: THE TOKENS (the suggestion) / ×4 / (the suggestion) |
| M4 the checkbox's label made a name part | 5: NO CONTROL, THE SOURCE ×3, the M10 cell |
| M5 the measure never hides | 2: CLIPPED FACTS ×2 |
| M6 the measure hides every fact | 3: CLIPPED FACTS ×2, NO OBSERVER |
| M7 the head's whitespace removed | 1: the group cell |
| M8 the refs reordered | 9: THE SOURCE ×4, THE TOKENS ×4, the M10 cell |
| M9 the separator after the title removed | 1: THE TOKENS (the override row) |

`unit-proto-on-tip.log`, `unit-proto-on-fix.log`,
`mutant-unit-*.log`, `mutants-unit.txt`.

## 5. The prototype at the computed tier (a build per row)

| Build | The journey (8 cells) |
|---|---|
| the PROTOTYPE | 8 passed (19.0 s); the cell's world removed by its `afterAll` (0 mutes, 0 dismissed after the run) |
| cM1 the labelledby binding dropped | 8 failed at P-B ("the name is the visible parts in DOM order"; the checkbox's label leads); P-A GREEN in every cell |
| cM5 the measure never hides | 8 failed at P-A: at 1440 2 flat (the mute, whose reason wraps, and the cell's dismissed suggestion, whose quiet-ledger facts wrap) and 3 grouped (those two and the seeded defect under its level-2 indent); at 390 9 (every suggestion row) |
| cM7 the head's whitespace removed | 4 failed: the grouped cells at P-A (the heads); the flat cells green |
| cM2 the aria-label restored | 8 passed (19.9 s): the dead attribute is the unit pin's alone |

`build-*.log`, `journey-proto-on-fix.log`, `journey-mutant-cM*.log`,
`mutants-computed.txt`. A build note for the record: the first
"fix" build embedded the TIP's dist, because a red `vue-tsc -b` (two
unused declarations in the prototype pins) stopped vite and the
script went on; `build.sh` now fails at the first red step, and the
fix was rebuilt (`build-fix2.log`; the dist's DefectsView chunk
carries the change: the name's id prefix greps in it).

The names after the prototype (the probe's live application of the
same three mechanisms, `probe/x6-*.json`, and the journey's P-B):
"SUG-ZZ28Z6Z fingerprint suggestion Suggested ·1× ·seen 20m ago Cart
rounds the total down at checkout" (15 words) at 1440; "SUG-ZZ28Z6Z
fingerprint suggestion Suggested ·1× Cart rounds the total down at
checkout" (12) at 390, the clipped fact out; "… ·seen 20m ago ·product
…" (16) in the 560px lane; "DFC-WT6280F Open ·1× ·last seen 20m ago
Checkout totals drift on rounded carts" (13); "Muted ·manual ·waiting
for the device farm fix CASE-887F608" (9); "Suggested 5 defects" (a
head). The rule: 0 violations, a pass per row, in every cell.

## 6. The footprint outside the registry (`probe/footprint.mjs`)

| Surface (light, 1440 and 390) | The rule |
|---|---|
| Test runs (`RunListRow`), Cases, Milestones | 0 violations at both tiers: their rows are named by content with no explicit name, which the rule does not read |
| Milestones at 390, its name | "Readiness census for Release 1.3 Release 1.3 no case data released 1 run 0 open defects manual": the census checkbox's label leads a content-named row (F-2, not this rule's) |

## 7. Checksums (SHA-256, read before and after every mutant and at the end)

| File | The tip | The prototype | After |
|---|---|---|---|
| `RegistryRow.vue` | `0498ca25…` | `15235be9…` | `0498ca25…` |
| `RegistryLane.vue` | `fbc3dfac…` | `8801680d…` | `fbc3dfac…` |
| `defectsPolish.spec.ts` | `7367cae8…` | (the re-pin) | `7367cae8…` |
| `ui/TorListRow.vue` | `59c302e1…` | untouched | `59c302e1…` |

## 8. The stops

Every server by its recorded pid: `tip`, `fix` (the stale-dist build),
`fix2`, `cM1`, `cM5`, `cM7`, `cM2`, `tipjourney`: each "TERM sent,
ended 0.1s later". At the end: port 8954 free; no process whose
executable lies under `~/.tmp-ci/rrn-spec-tmp/` or the clone.

## 9. The prototype (a reading aid, never committed)

`$HOME/.tmp-ci/rrn-spec-logs/proto-fix/`: `product-and-pins.patch`
(the two components and the two unit files; 298 lines), the pinned
copies of `RegistryRow.vue`, `RegistryLane.vue`,
`defectsPolish.spec.ts`, `registryRowName.spec.ts` and
`registry-row-name.e2e.ts` (the prototype travelled as
`zz-registry-row-name.e2e.ts`). The implementer writes the product by
the spec (A4); the patch shows one shape of it.
