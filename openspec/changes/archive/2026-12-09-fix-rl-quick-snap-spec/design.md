# Design: fix-rl-quick-snap-spec

Basis: the master's brief (the proposal's Why), the main specs named
below, and a dry run on the tip `27c2f7e7` in a clone
(`$HOME/.tmp-ci/rlq-spec`, branch `rlq-spec`; `web/node_modules` a
symlink to the worktree's). A private build by the recipe's own steps
(`_web-build-steps` and `_journey-serve` by hand, the install left
out), the scratch port 8952, a clean seed, stopped by the recorded
pid; Chromium 156.0.8078.4, Playwright 1.64.1, vitest 4.1.12. The
re-cut cell was PROTOTYPED in the working tree, measured under its
mutants and RESTORED: `RegistryLane.vue`'s checksum `fbc3dfac…` and
the spec file's `cbc76680…` read before and after, equal. The tree
moved to `d62a66cd` during the run: the five commits since touch
none of the files this change names or measured (their blob ids
equal at both). The raw
tables are `evidence.md`; the logs live under
`$HOME/.tmp-ci/rlq-spec-logs/`, never committed.

## 1. The cell, by symbol

`mobileReportCompact.spec.ts`, `describe('ask 9: …')`, its first
`it`: `css = styleOf(LANE)`; for each of `.rl-quick` and `.chiprow`,
`block = css.slice(css.indexOf(`${row} {`))`, then
`expect(block.slice(0, 600)).toContain('overflow-x: auto')` and
`expect(block.slice(0, 900)).toContain('scroll-snap-type: x
proximity')`. The second assertion reads THE DISTANCE from the
strip's base rule to the first snap declaration in the following
text. At `9ad30033` that was the base rule's own next line (148).
When `87b7833f` moved the snap under a media query the pin kept
passing on the comment's length alone (238, then 859 at `4b03b24d^`:
12 characters of slack: the declaration ended at 888). `4b03b24d`
wrote D2's comment of seven lines
before the rule (1316), and the pin broke on a comment. It never read
the media: green for a snap at every tier (M4: 212), green through the
wheel trap, red at the fix. `.chiprow`'s comment grew by one line
(730 to 784): it never redded.

## 2. The ruling, and its basis

A RE-PIN; the product stands. The law is `web-ui-defects` "The
registry's filter bar is three one-line rows": "the snap stays a
touch-tier property"; "on a fine pointer the strip SHALL scroll free
at every width (no snap: a wheel step moves it by its own pixels)";
the scenarios "a fine pointer at 640px or less" (each step its own
pixels) and "a touch tier with a wheel" ("in a step its snap rounds
back": the snap IS at the touch tier). RULED by
fix-grouping-control-and-defect-head's D2 (the record's alternative
taken, the master's ruling in the fix round; its design section 2),
landed by `4b03b24d`. The rail on the tip computes that law at every
tier measured (evidence 1), and the two pins that state it are green:
the journey's computed read (`ds-defects-look.e2e.ts` P6 and F2: 9
passed on the clean seed) and the rule parse (`defectsLook.spec.ts`
P6). The stale pin is the third, the weakest, and its verdict ran
AGAINST the law. `test-strategy` "No red stays without a disposition"
names the disposition, fix; `journey-battery` "A stale journey is
brought to the product's truth" states the method: rewritten to the
current truth, shown green, the source line cited.

## 3. The re-cut (Z1): D1 the reader, D2 the assertions

- **D1, the reader.** One function beside the file's `styleOf`,
  `cssRules(css)`: comments stripped; a balanced-brace walk reading
  every rule as its selector WITH the prelude it stands under
  (`@media (pointer: coarse) .rl-quick`), the walk
  `defectsLook.spec.ts` keeps as its `rules` and
  `mobileDefectsLayout.spec.ts` as its `ruleBlock` (its must-fix 4:
  "the landed test sliced to EOF and grepped loose strings … the
  assertions now bind selector→block"). Local, as every unit spec's
  reader is: a shared module is a refactor of green pins (rejected).
- **D2, the assertions.** The loop body; the title, the fades and the
  fold unchanged around it (the measured shape; the mechanics are the
  implementer's, A4):

```ts
    const rs = cssRules(css)
    for (const row of ['.rl-quick', '.chiprow']) {
      const base = rs.filter((r) => r.selector === row)
      expect(base, `${row}: one base rule`).toHaveLength(1)
      expect(base[0]!.body).toContain('overflow-x: auto')
      expect(base[0]!.body, `${row}: the base rule carries no snap`).not.toContain('scroll-snap')
      const snap = rs.filter((r) => /scroll-snap-type/.test(r.body) && r.selector.endsWith(row))
      expect(snap.map((r) => r.selector).join(' | '), `${row}: the snap's rule and media`)
        .toBe(`@media (pointer: coarse) ${row}`)
      expect(snap[0]!.body).toContain('scroll-snap-type: x proximity')
      const align = rs.filter((r) => /scroll-snap-align/.test(r.body) && r.selector.endsWith(`${row} > *`))
      expect(align.map((r) => r.selector).join(' | '), `${row}: its items' align and media`)
        .toBe(`@media (pointer: coarse) ${row} > *`)
    }
```

  The exact media is pinned as ONE string, so the compact tier is
  excluded by the positive assertion itself (no restated negative). A
  comment of three to five lines carries the ruling's citation and the
  report's difference (ask 3: `.rp-quick-scroll` carries no snap at
  any tier, fix-mobile-report's task 1).
- **NOT pinned, by ruling:** `-webkit-overflow-scrolling: touch` (it
  rides with the snap rule and is not a computed property in Chromium
  156: M7 stays green); the file's six other window pins (F-3).
- **Rejected:** the window widened (a length pin still: the next
  comment is its next red); the snap assertions retired in favour of
  `defectsLook.spec.ts` P6 (one law, true, but the ask-9 record would
  fall silent exactly where the two views differ by ruling); the snap
  moved back toward the cell (the wheel trap again: F2 of the landed
  change).

## 4. The pins, and the mutants that red them

| # | The pin | Red (the mutant, what reds; RUN by this spec's author) |
|---|---|---|
| P1 | The re-cut cell on the tip: 34 passed | M2 the snap rule's media back to `(pointer: coarse), (max-width: 640px)`: "the snap's rule and media: expected '@media (pointer: coarse), (max-width:…' to be '@media (pointer: coarse) .rl-quick'"; `defectsLook` P6 reds; ON A REAL BUILD F2 (a) reds at 640 and 390 on a fine pointer ("carries no snap at a fine pointer": expected "none", received "x"; 2 failed, 7 passed) |
| | | M3 the snap declaration deleted: "expected '' to be '@media (pointer: coarse) .rl-quick'"; P6 reds (".rl-quick: one snap rule") |
| | | M4 the snap moved into the base rule: "the base rule carries no snap"; P6 reds ("scroll-snap-type outside touch"). THE OLD PIN UNDER M4: GREEN (212) |
| | | M5 `overflow-x: auto` deleted from the base rule: reds on the base rule (the old cell's own assertion, kept) |
| | | M6 `scroll-snap-align` deleted from the items: "its items' align and media: expected '' …" |
| P2 | THE LAW UNMOVED, the comment moved: the cell stays green | M1a D2's comment deleted: green (the old pin: green, 839). M1b one comment line of 58 characters added: green (the old pin: RED, 1381). The defect's own proof: the old pin flipped on a comment |
| P3 | NOT A PIN: `-webkit-overflow-scrolling` deleted (M7): green | by ruling (design 3) |
| P4 | The landed computed pin, named for the master's check: `ds-defects-look.e2e.ts` with `-g "P6\|F2"` on a clean seed | 9 passed on the tip; M2 on a real build: 2 failed, 7 passed (P1's row) |

A9: the review re-runs M2, M4 and M1b by hand, each one exact
replacement; the checksums are in `evidence.md`.

## 5. Hazards, each closed

| # | Hazard | Closed by |
|---|---|---|
| 1 | THE READER MISREADS: a `:deep()` or a `calc()` brace, an SCSS nest, a second `<style>` block | the reader is `defectsLook.spec.ts`'s walk (in the tree since unify-defects-runs-look; its P6 is green on the same file); `RegistryLane.vue` has one scoped block of plain CSS; "one base rule" pins the walk's own reading |
| 2 | A RED ON THE READER, NOT THE LAW (a parse bug reds every strip at once) | M1a and M1b stay green (the law unmoved); M2 to M6 red at messages that NAME the rule and the media |
| 3 | THE CELL DUPLICATES `defectsLook.spec.ts` P6's law in a second file | accepted and recorded: each file pins its own record (ask 9); the two agree by construction (D2's strings are P6's); a law that moves reds both, as it should |
| 4 | THE TITLE SAYS "touch-scroll"; THE SNAP IS TOUCH ALONE | true at every tier since D2: the strip is a sideways scroller everywhere and a snap container at touch; the title stays (the ledger and the lanes' logs name the cell by it) |
| 5 | THE DELTA TOUCHES A REQUIREMENT ANOTHER CHANGE MODIFIES | none in flight at `d62a66cd` modifies "The tiers and what each may depend on"; the spy leak, landed and awaiting its archive, ADDED a sibling requirement |

## 6. The zones

| Zone | Files | Notes |
|---|---|---|
| RLQ-Z1 | `web/tests/mobileReportCompact.spec.ts`: the ask-9 describe's first `it` (its loop), one `cssRules` reader beside `styleOf` | No open change names it (the two in flight at `d62a66cd`). `RegistryLane.vue`: READ, never edited |
| RLQ-Z2 | `docs-site/docs/developers/test-strategy.md`: the tiers table's Web unit row (its Shape cell), one paragraph after it | The spy leak's L8 block is on the page since the fold `7a9ae57a` and its landing (`4b132744`) touched other pages: no shared line. Its "eight" counts are untouched: no law is added |

## 7. The delta and the docs (ruled for the review)

No `web-ui-*` ruling moves: the rail already computes the landed law.
`openspec validate --strict` refuses a delta-less change ("Change must
have at least one delta"), as the spy leak's round 1 ruled. The delta
owed is the law this red TEACHES, in the requirement that already
names a tier's SHAPE: `test-strategy` "The tiers and what each may
depend on", MODIFIED, cut from the main spec as it stands (one
sentence, one scenario; its three scenarios verbatim). The strategy
page mirrors the tiers section in prose: its Web unit row's Shape cell
and one paragraph follow (hard rule 5: docs ship with the change).
The strict docs build is the committed-tree check's leg (it runs an
install this lane may not); the layout and skill-links scripts run by
hand in the lane.

## 8. Review tiers

The spec's review at opus (round 1); re-checks on sonnet (A6). The
code review at GLM in a fresh context on the lane's commit, by
mutation (A9: M2, M4, M1b by hand). No UI review: no UI file, no
pixel moves (the evidence is measured, not seen). The implementer
never commits; the master lands by strict pathspec and re-checks the
committed tree (the file whole; `defectsLook.spec.ts`; the journey
cells of P4 on a clean seed; the vocabulary; the docs leg).

## 9. Found on the way, returned (not absorbed)

- **F-1** `intentTokenMigration.spec.ts` reds on the tip beside the
  cell, with another cause: `TorMetaLine.vue` 113 and 114 `.sg-pill`
  read a status hue (from C1's landing `7952ba49`): the queued
  `fix-tor-meta-line-intent-token`. The ledger's line reads as one
  finding; they are two.
- **F-2** the two quick strips differ by ruling: the report's
  `.rp-quick-scroll` computes `none` at a coarse 390 (fix-mobile-report,
  task 1: "a snap container that flips to overflowing during load lands
  on the strip's END"); the registry's strips compute `x` there. Both
  landed. Whether the registry's strips share the load-flip hazard is
  unmeasured (on the clean seed both read `data-scroll='start'` at
  load, at 390 and 360).
- **F-3** the idiom's footprint: eleven window pins in the unit specs
  (eight in this file: two in this cell, which the re-cut replaces,
  and six others; three in `mobileDefectsLayout.spec.ts`); their slack
  is unmeasured. The micro's class (A13) if the master rules a sweep.
- **F-4** `-webkit-overflow-scrolling` is not a computed property in
  Chromium 156 (inert there; its text pinned by one cell, this file's
  ask 3): untouched.

## 10. What the brief was silent on, ruled here (for the review)

- **The delta:** none by the brief's condition (no ruling moves); one
  owed by validity: design 7.
- **The brief's two names, read on the tip:** "a visual spec" is a
  vitest source-scan cell (jsdom; no Playwright cell under
  `web/tests/visual` names a scroll snap); "the run list's quick-snap
  rail" is the Defects registry's quick row.
- **The second red:** the brief names one cell; the ledger's line
  holds two files: F-1.
- **What stays unpinned:** `-webkit-overflow-scrolling`; the other
  window pins.
