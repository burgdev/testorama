# Evidence: fix-rl-quick-snap-spec

The spec author's dry run on the tip `27c2f7e7` (the clone
`$HOME/.tmp-ci/rlq-spec`, branch `rlq-spec`). The logs live under
`$HOME/.tmp-ci/rlq-spec-logs/` and are never committed; this file
carries their result lines. Nothing under `web/` was left edited: the
two files' SHA-256 read before and after every mutant, equal
(section 6). The shared tree moved to `d62a66cd` during the run
(five commits: ledger beats, the L21 sites' folds, the spy leak's
landing `4b132744`); `RegistryLane.vue`, `mobileReportCompact.spec.ts`,
`defectsLook.spec.ts`, `ds-defects-look.e2e.ts`, the strategy page and
the `test-strategy` and `web-ui-defects` specs read the same blob at
both revisions, and the branch was rebased onto it.

## 1. The rail's computed snap on the tip

A real Chromium (156.0.8078.4, Playwright 1.64.1) against a private
build of the tip by the recipe's own steps (`_web-build-steps` by
hand: `gen-web-buildinfo.sh`, `pnpm run build`, `gen-embed.sh`, the Go
build; vue-tsc and vite green, 7736 modules), served on
`127.0.0.1:8952` from a clean seed (`_journey-serve` by hand: a fresh
SQLite file, a fresh storage dir, an EMPTY config dir, the recipe's
own env; the demo seed and the journey extras). Each tier opens
`/projects/demo/defects` and reads the two strips.

| Tier | `pointer: coarse` | `.rl-quick` `scroll-snap-type` | its items' `scroll-snap-align` | `.chiprow` `scroll-snap-type` | a direct 4px write to `.rl-quick` | a direct 60px write |
|---|---|---|---|---|---|---|
| fine 1440 (the 350px pane; max 156) | false | `none` | `none` | `none` | stays 4 | stays 60 |
| fine 820 (both strips fit) | false | `none` | `none` | `none` | (no travel) | |
| fine 640 (max 2) | false | `none` | `none` | `none` | 2 (the strip's end) | 2 |
| fine 390 (max 115) | false | `none` | `none` | `none` | stays 4 | stays 60 |
| coarse 1440 (max 153) | true | `x` | `start` | `x` | rounds to 0 | rounds to 0 |
| coarse 390 (max 129) | true | `x` | `start` | `x` | rounds to 0 | rounds to 0 |
| coarse 360 (max 159) | true | `x` | `start` | `x` | rounds to 0 | rounds to 0 |

`.chiprow`'s 60px write rounds to 75 at the coarse tiers (the next
chip's start). `overflow-x` reads `auto`, `overscroll-behavior-x`
`contain`, `flex-wrap` `nowrap` and the height 44 on every tier.
`-webkit-overflow-scrolling` is not a computed property in this
engine. The engine reports `x` for the declared `x proximity`.

The report's own quick strip (`.rp-quick-scroll`, the run
`journey-xss#1`), for the asymmetry record (F-2): `none` at fine 1440
(`overflow-x: visible`, wrapped), `none` at fine 390 and `none` at
coarse 390 (`overflow-x: auto`, one line).

Probe: `probe/snap-probe.mjs`; its output `probe/snap-probe.txt`.

## 2. The pins on the tip, by hand

| Run | Command (in `web/`) | Result |
|---|---|---|
| the cell and its ledger sibling | `pnpm run test --maxWorkers=2 tests/mobileReportCompact.spec.ts tests/intentTokenMigration.spec.ts` | 2 failed, 37 passed (39): the ask-9 cell (line 403) and `intentTokenMigration`'s gate (`TorMetaLine.vue:113,114 [.sg-pill]`) |
| the cell's file alone | `pnpm run test --maxWorkers=1 tests/mobileReportCompact.spec.ts` | 1 failed, 33 passed (34) |
| the rule-parse and sibling pins | `pnpm run test --maxWorkers=2 tests/defectsLook.spec.ts tests/mobileDefectsLayout.spec.ts` | 45 passed |
| the computed pin, P6 and F2 | `TOR_JOURNEY_BASE=http://127.0.0.1:8952 pnpm exec playwright test -c tests/journey/playwright.config.ts ds-defects-look.e2e.ts -g "P6\|F2"` | 9 passed (17.6 s) |
| the prototype of the re-cut cell | the file alone | 34 passed |

Logs: `cell-on-tip.log`, `siblings-on-tip.log`, `journey-p6-f2-on-tip.log`,
`probe/proto-on-tip.log`.

## 3. The window through the revisions (the cell's own slicing)

| Revision | `.rl-quick`: `overflow-x: auto` at | the snap at | the media | the cell |
|---|---|---|---|---|
| `9ad30033` (2026-11-20) | 103 | 148 | (the base rule) | green |
| `87b7833f^` | 103 | 148 | (the base rule) | green |
| `87b7833f` (2026-11-22) | 189 | 238 | `(pointer: coarse), (max-width: 640px)` | green |
| `cc162e9e^`, `cc162e9e` (2026-12-07) | 189 | 238 | the same | green |
| `4b03b24d^` | 103 | 859 | the same | green (12 of slack: the declaration ended at 888) |
| `4b03b24d` (2026-12-08) | 103 | 1316 | `(pointer: coarse)` | RED |
| `27c2f7e7` (the tip) | 103 | 1316 | `(pointer: coarse)` | RED |

`.chiprow`: 147, 147, 236, 236, 236, 730, 784, 784: green throughout.
Probe: `probe/window.mjs`; `probe/window.txt`, `probe/window-history.txt`.

## 4. The mutants at the unit tier (the prototype cell; `RegistryLane.vue`)

Each mutant applied by exact single replacement, the file run by
vitest, the OLD window pin replayed on the same text, the file
restored from git, the checksum equal (`fbc3dfac…`).

| Mutant | The old window pin (replayed) | The re-cut cell | `defectsLook.spec.ts` P6 |
|---|---|---|---|
| M1a D2's comment deleted (the law unmoved) | green (839) | green, 34 passed | |
| M1b one comment line of 58 characters added (the law unmoved) | RED (1381) | green, 34 passed | |
| M2 the snap rule's media back to `(pointer: coarse), (max-width: 640px)` | RED (1336) | RED: ".rl-quick: the snap's rule and media: expected '@media (pointer: coarse), (max-width:…' to be '@media (pointer: coarse) .rl-quick'" | RED: "the snap's media is the coarse pointer alone: expected '…' not to match /max-width/" |
| M3 the snap declaration deleted | RED (11110) | RED: ".rl-quick: the snap's rule and media: expected '' to be '@media (pointer: coarse) .rl-quick'" | RED: ".rl-quick: one snap rule: expected [] to have a length of 1" |
| M4 the snap declaration moved into the base rule | GREEN (212) | RED: ".rl-quick: the base rule carries no snap: expected '…' not to contain 'scroll-snap'" | RED: "scroll-snap-type outside touch: expected '.rl-quick' to match /@media \(pointer: coarse\)/" |
| M5 `overflow-x: auto` deleted from the base rule | RED (1296) | RED: "expected '…' to contain 'overflow-x: auto'" | |
| M6 `scroll-snap-align` deleted from `.rl-quick > *` | RED (1316) | RED: ".rl-quick: its items' align and media: expected '' to be '@media (pointer: coarse) .rl-quick > *'" | |
| M7 `-webkit-overflow-scrolling` deleted | RED (1316) | green (not pinned, by ruling) | |

Probe: `probe/mutants.mjs`; `probe/mutants.txt`, `probe/mutants-m2-m4.txt`,
`probe/mutants-msgs.txt`. M2 and M4 were refused at their first anchors
(0 and 2 matches) and re-run with exact ones: the guard held.

## 5. M2 at the computed tier (a real build)

M2 applied to the working tree, built by hand (`build[m2]`: tree
`27c2f7e7`, tracked-dirty 2, the bundle `index-BKFGI2ce.js`; the tip's
is `index-CZCveWoD.js`), served from its own frozen binary on the same
clean seed, the journey cells re-run:

| Cell | Under M2 |
|---|---|
| P6 at 1440, 820 (fine) | green: above 640 the reverted media adds no snap |
| P6 at 390, 360 (coarse) | green |
| the two wheel cells (P6 at 1440 and 390) | green |
| F2 (a) at 640, fine | RED: "640: .rl-quick carries no snap at a fine pointer: expected "none", received "x"" |
| F2 (a) at 390, fine | RED: "390: .rl-quick carries no snap at a fine pointer: expected "none", received "x"" |
| F2 (b) at 390, coarse | green |

2 failed, 7 passed. Logs: `build-m2.log`, `serve-m2.out`,
`journey-p6-f2-under-m2.log`.

## 6. The prototype, the checksums, the servers

The prototype of the re-cut cell (the measured shape of design 3; the
working tree restored after the last run):

diff --git a/web/tests/mobileReportCompact.spec.ts b/web/tests/mobileReportCompact.spec.ts
index 5cfe43f2..39a3d5b5 100644
--- a/web/tests/mobileReportCompact.spec.ts
+++ b/web/tests/mobileReportCompact.spec.ts
@@ -39,6 +39,40 @@ vi.mock('@/api/client', () => ({
 const read = (rel: string) => readFileSync(join(import.meta.dirname, '..', 'src', rel), 'utf8')
 const styleOf = (src: string) => src.slice(src.indexOf('<style'), src.lastIndexOf('</style>'))
 
+/** THE RULE READER (fix-rl-quick-snap-spec): comments stripped, every rule
+ *  read as its selector WITH the media prelude it stands under
+ *  (`@media (pointer: coarse) .rl-quick`), so a pin binds selector -> media ->
+ *  declaration. The ask-9 cell used to read a WINDOW of characters measured
+ *  from the strip's base rule: it pinned the length of the comment between
+ *  the two rules (41 chars of slack at fix-grouping-control-and-defect-head's
+ *  parent), was green through the wheel trap and red at its fix. Never a
+ *  window: the must-fix 4 law of mobileDefectsLayout.spec.ts */
+function cssRules(css: string): { selector: string; body: string }[] {
+  const out: { selector: string; body: string }[] = []
+  const text = css.replace(/\/\*[\s\S]*?\*\//g, '')
+  const walk = (t: string, prelude: string): void => {
+    let i = 0
+    while (i < t.length) {
+      const open = t.indexOf('{', i)
+      if (open === -1) break
+      const selector = t.slice(i, open).trim()
+      let depth = 1
+      let j = open + 1
+      while (j < t.length && depth > 0) {
+        if (t[j] === '{') depth++
+        else if (t[j] === '}') depth--
+        j++
+      }
+      const body = t.slice(open + 1, j - 1)
+      if (selector.startsWith('@')) walk(body, `${prelude}${selector} `)
+      else out.push({ selector: `${prelude}${selector}`, body })
+      i = j
+    }
+  }
+  walk(text, '')
+  return out
+}
+
 const TREE = read('components/report/TreeNodeRow.vue')
 const STEPS = read('components/report/StepRows.vue')
 const TOKENS = read('styles/tokens.css')
@@ -397,10 +431,26 @@ describe('ask 7: the history rows go three-line at the tier; the padding diet',
 describe('ask 9: the defect view gets the same treatment', () => {
   it('the lane quick row + chip row touch-scroll with fades; the count folds on scroll', () => {
     const css = styleOf(LANE)
+    const rs = cssRules(css)
     for (const row of ['.rl-quick', '.chiprow']) {
-      const block = css.slice(css.indexOf(`${row} {`))
-      expect(block.slice(0, 600)).toContain('overflow-x: auto')
-      expect(block.slice(0, 900)).toContain('scroll-snap-type: x proximity')
+      // the strip: a sideways scroller by its ONE base rule, which carries
+      // no snap at any width
+      const base = rs.filter((r) => r.selector === row)
+      expect(base, `${row}: one base rule`).toHaveLength(1)
+      expect(base[0]!.body).toContain('overflow-x: auto')
+      expect(base[0]!.body, `${row}: the base rule carries no snap`).not.toContain('scroll-snap')
+      // THE SNAP IS THE TOUCH TIER'S ALONE (openspec web-ui-defects, "The
+      // registry's filter bar is three one-line rows"; fix-grouping-control-
+      // and-defect-head D2, landed 4b03b24d): exactly one rule, under the
+      // coarse pointer's media and no other (the compact tier is not a touch
+      // tier: at 640 or less on a fine pointer the strip scrolls free), and
+      // its items align to their start there alone. NOT the report's strip
+      // (ask 3 above): that one carries no snap at any tier, its own ruling
+      const snap = rs.filter((r) => /scroll-snap-type/.test(r.body) && r.selector.endsWith(row))
+      expect(snap.map((r) => r.selector).join(' | '), `${row}: the snap's rule and media`).toBe(`@media (pointer: coarse) ${row}`)
+      expect(snap[0]!.body).toContain('scroll-snap-type: x proximity')
+      const align = rs.filter((r) => /scroll-snap-align/.test(r.body) && r.selector.endsWith(`${row} > *`))
+      expect(align.map((r) => r.selector).join(' | '), `${row}: its items' align and media`).toBe(`@media (pointer: coarse) ${row} > *`)
     }
     expect(LANE).toContain(':data-scroll="rlQuickFade"')
     expect(LANE).toContain(':data-scroll="chipRowFade"')

The checksums (`sha256sum`), before the first mutant and after the
last restore, equal:

```
cbc76680ae5763153270725d37d01257a8e57c9eb9670fd7ccde1b734c6edf7d  web/tests/mobileReportCompact.spec.ts
fbc3dfac34260dc4950ec4281f25d743fb7d192514528e1a954c588983c2df37  web/src/components/defects/RegistryLane.vue
```

The servers, each stopped by its recorded pid through
`scripts/stop-recorded-pid.sh` (the exe and the argv checked):

| Server | pid | exe | stopped |
|---|---|---|---|
| the tip | 449282 | `~/.tmp-ci/rlq-spec/.journey/testorama` (sha256 `c90bfe7274315758`) | TERM, ended 0.1 s later; port 8952 free |
| M2 | 498318 | the same path (sha256 `f309979113ced210`) | TERM, ended 0.1 s later; port 8952 free |
