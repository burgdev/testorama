# Design: fix-live-label-contrast

## 0. The rulings, and the words

THE MASTER'S TWO RULINGS (2026-12-08, verbatim):

- "the token STANDS: `--color-intent-primary-text`, on the two precedents you cite
  (the toolbar's live toggle; the runs table's lifecycle word), with your measured
  pairs in the design."
- "WIDEN the change by the two sibling live words, since they take the same one-token
  ruling: `RunSwitcher.vue`'s `.rs-live` and `TestRunCard.vue`'s `.livetag` (both
  `color: var(--tor-live-pulse)` at 12 px) ... the pulse DOT stays as it is
  everywhere (aria-hidden or beside the word)."

The first brief's words, still the law of the pin and the cell: "the label's colour
through the design tokens (never a literal): at least 4.5:1 for its text in both
themes ... the pin: a unit test of the computed pair per theme in the existing
contrast spec pattern ... red before, green after; a visual cell only if a live run
can be seeded cheaply, else a documented measure."

THE RULINGS THIS DESIGN CARRIES:

- **R1. Every live word reads `--color-intent-primary-text`; the dot keeps the
  pulse.** One declaration in each of the three rules: `.rp-live`
  (`web/src/views/TestRunReportView.vue`, zone S6), `.rs-live`
  (`web/src/components/report/RunSwitcher.vue`, zone S6) and `.livetag`
  (`web/src/components/TestRunCard.vue`, zone S5; the card sits at that path, not
  under the bucket's `components/runs/**`). The first brief named two candidates (a
  status text token, the secondary text token); the repo's own precedent for this
  exact word, ruled twice, named a third, and the master let it stand (section 2
  keeps every candidate with its measure).
- **R2. The pin reads the rules, not a list of colours.** The contrast gate walks the
  three sites: each rule's colour token on the surface token of the element the word
  sits on, per theme, fail-closed; a source law forbids the pulse token on any word,
  corpus-wide.
- **R3. The cell is the head's; the two siblings take the documented measure.** The
  demo seed carries live testruns, so the report of one is a key view (section 5).
  The switcher's word lives in a transient popover and the card's in a user
  preference (the card view); their regression net is R2, their evidence the
  computed-style read and the review pairs.
- **R4. The known list shrinks.** `a11y-known.json`'s "reported-not-gated" entry for
  the card's live pill names this defect as its reason; it is deleted with the cause.

What binds and does not move: the sub row's anatomy (`design-system`, "The report
head carries the run id on its sub row at an unchanged height": the words, the
height), the dots and their carriers (`.tor-live-dot`; the switcher trigger's
`.rs-dot.live-run`; `--tor-live-pulse`, the ambient tier's pulse, off under reduced
motion), the 12 px floor and the weight ladder (500 is a label's), the copy ("live
now", "live", "uploading": sentence case, each dot `aria-hidden`), the popover's
surface (`TorPopover.vue` is read, never edited).

## 1. The measure

The gate's math (`statusContrast.spec.ts`: `parseCssColor`, `contrast`), run on the
bound hexes of `brand.css` and `tokens.css`, each ink on the surface its word sits
on. No install: a plain script outside the repo, the same formulas. The control mix
composites in sRGB, the gate's documented tolerance (`compositeControlHover`).

| The site | Its surface token | Light today | Light after | Dark today | Dark after |
|---|---|---|---|---|---|
| the head's `.rp-live` | `.rp-head`: `--color-bg-raised` | **2.09** | **8.28** | 7.45 | 7.45 |
| the switcher's `.rs-live` | `.tor-pop` (`TorPopover.vue`): `--color-bg-overlay` | **2.10** | **8.32** | 6.76 | 6.76 |
| the card's `.livetag` | `.card`: `--color-bg-primary` | **2.00** | **7.91** | 8.21 | 8.21 |

"Today" is `--tor-live-pulse` (`--tor-spring-500` in both themes); "after" is
`--color-intent-primary-text` (teal-700 `#03565c` in light, the same spring
`#27ca85` in dark). Opus measured the first site live at 2.08:1; the gate's math on
the hexes gives 2.09:1 (the page's composite is the hundredth).

Two reads of the table settle half the change before it begins. The light column is
the defect: three words under 4.5:1, two of them at about 2. The dark column does
not move: today's dark word and R1's dark word resolve to the SAME hex on every
site, so only the light theme's words step.

One transient pair is recorded, not pinned (section 7): the switcher's option row
under the pointer or the keyboard cursor (`.rs-opt.active`) composites
`--color-control-bg-hover` over the overlay; on it the word measures 1.64 light
today, 6.52 after; 3.91 dark, today and after alike.

## 2. The token: why the accent text pair, and not the brief's first candidates

DESIGN.md, "Color semantics (normative)": "Status colors only ever mean status, never
decorative; brand greens never mean status. `live` may use `spring` (brand moment, not
a status)." The design-system rulings, §5.1 rule 2: "Spring (the brand green) gets one
licensed meaning: live (running testruns, the live dot, the dark focus ring)." So the
hue is not in question; the QUESTION is which token carries a 12 or 13 px word on the light
surfaces, where no spring step clears 4.5:1.

- **A status text token: rejected.** `live` has no tone (`web/src/lib/stateTones.ts`:
  `TONE_TOKENS` covers the defect states and the verdicts, no live), by DESIGN.md's
  own sentence: live is not a status. A status hue on the live word would say a
  verdict ("passed-ish", the reason selection went neutral on dark).
- **The secondary text token: lawful, measured, not chosen.** `--color-text-secondary`
  clears AA on every surface in both themes (the R0-a pin already walks it: on the
  three surfaces here 8.08 / 8.12 / 7.72 light, 8.70 / 7.89 / 9.59 dark), and L21's
  grammar names it as the quiet-text step. But the runs table's live word beside these
  (`RunTriage.vue`, `.lifecycle.live`) rides the accent text pair by two rulings; a
  secondary live word would be a second grammar for one word. And it would turn the
  dark theme's spring words grey on all three sites for no AA need (dark measures
  7.45 / 6.76 / 8.21 today). It is the fallback if the owner prefers the word
  neutral: three declarations, the pins hold.
- **The muted text token: rejected.** L21 (the muted-on-fill law) does not forbid it
  at any site: the head's and the switcher's words sit on surface steps with no fill
  at rest, the card's fill is `--color-bg-primary`, a surface step and not one of the
  law's fills, so none of the law's three arms fires; it measures 6.01 / 6.04 / 5.75
  light. But muted is the resting step of the quiet words beside each live word (the
  head's `.rp-dim` "closed" and `.rp-meta`; the switcher's `.rs-when`; the card's
  `.time`): the one live cue on each surface would read as quiet as "closed". L21's
  own sentence gives the reason back: "quietness comes from weight and size", and
  the words are already at the smallest size.
- **A new spring step: rejected.** A step dark enough to clear AA in light would be a
  brand-ramp change and a literal by another name; the brief says never a literal.
  The ramp's darkest step today, spring-600, reads 2.97 on the head's surface.
- **The accent text pair: chosen, and it stands (the master's ruling).**
  `--color-intent-primary-text` is the token the two precedents bound for the live
  WORD (the toolbar's Auto pill, the runs table's `.lifecycle.live`), with the DOT
  left to the pulse. It measures 8.28 / 8.32 / 7.91 light and 7.45 / 6.76 / 8.21 dark
  on the three surfaces; every dark hex is today's; the report view already speaks
  the token (`.rp-iconbtn.on`). One grammar for "live" across the surfaces: the word
  in the accent pair, the dot in the pulse colour.

## 3. The grammar, by symbol: three sites, their zones and surfaces

**Site 1, the head's word (zone S6).** In `web/src/views/TestRunReportView.vue`:
`.rp-live` is `display: inline-flex; align-items: center; gap: 6px; color:
var(--tor-live-pulse); font-weight: 500; font-size: var(--tor-text-xs)`. After: `color:
var(--color-intent-primary-text)`; every other declaration verbatim. The surface is
`.rp-head`'s `background: var(--color-bg-raised)`, the same in both themes and at
both tiers (the rule has no media query and no state variant); the pin reads THIS
token, never a hard-coded surface. `.rp-sub` (the row) changes no box: no width, no
gap, no height; the head's height pins hold untouched (a finished testrun prints no
live word). The rule's comment says the ruling in one line so the next reader does
not put the pulse back.

**Site 2, the switcher's word (zone S6).** In
`web/src/components/report/RunSwitcher.vue`: `.rs-live` is `flex: none; display:
inline-flex; align-items: center; gap: 4px; color: var(--tor-live-pulse); font-size:
var(--tor-text-xs)`. After: `color: var(--color-intent-primary-text)`. The word
("live", after its `aria-hidden` dot) renders in one `.rs-row1` of an `.rs-opt`
option row (`role="option"`, whose `aria-label` also says the lifecycle), inside the
`TorPopover` panel: the surface is `.tor-pop`'s `background: var(--color-bg-overlay)`
(`web/src/components/ui/TorPopover.vue`, the primitive: read, never edited). `.rs-opt`
paints nothing at rest; `.rs-opt.active` paints `--color-control-bg-hover` (the
cursor row: transient, section 1's recorded pair); `.rs-opt.current` an inset ring.
The trigger's own dot, `.rs-dot.live-run` (`background: var(--tor-live-pulse,
var(--tor-spring-500))`, `aria-hidden`), is a dot and stays. The switcher mounts in
the report's crumb and in the compare view's: the same rule, both.

**Site 3, the card's word (zone S5).** In `web/src/components/TestRunCard.vue`:
`.livetag` is `display: inline-flex; align-items: center; gap: 5px; color:
var(--tor-live-pulse); font-size: var(--tor-text-xs); font-weight: 500`. After:
`color: var(--color-intent-primary-text)`. The word is "live", or "uploading" while
the testrun uploads (`uploadingState.spec.ts` pins the copy): one rule, both words.
The surface is `.card`'s `background: var(--color-bg-primary)`; the card's hover
changes `border-color` only, so the pair is the same at rest and under the pointer.
The card is `TestRunsView.vue`'s card view, a user preference (`useUserPref`'s
`testruns_view`, default `table`): the table's live word is `RunTriage.vue`'s, on
the token since lane A1.

**The dots.** `.tor-live-dot` (`web/src/styles/base.css`): `background:
var(--tor-live-pulse)` and the `tor-pulse` loop on the ambient tier, off under
reduced motion. Every dot beside the three words is `aria-hidden` and decorative:
the word carries the state, so the dot's own pair (spring on the surfaces, about 2
in light) is not a 1.4.11 pair; DESIGN.md licenses the spring for it.

**`--tor-live-pulse`** (`web/src/styles/tokens.css`, the root block and the dark
block, both `var(--tor-spring-500)`): unchanged. After this change no `color:`
declaration under `web/src` reads it; the backgrounds and shadows (the dot, the
pulse ring, the trigger's dot) keep it.

The laws, read against the three declarations:

- L21 (muted on fill): the token is not muted, and no rule paints a fill at rest;
  no arm fires at any site. L22 (opacity): none. L23 (`var()` hex fallback): none
  written (`.rs-dot.live-run`'s fallback is a token, not a hex, and the rule is not
  touched). L1 to L20: no id, no glyph, no breakpoint, no focus ring, no motion.
- `scripts/token-lint.sh`: the token is a `--color-*` name, outside the `--tor-*`
  definition law; nothing to resolve.
- The 12 px floor and the weight ladder: `--tor-text-xs`, 500 where it was 500;
  unchanged.

## 4. The pins, and the mutants that must red (A4)

Test mechanics are the implementer's; what follows is what each pin holds.

**P1, the measured walk (`web/tests/statusContrast.spec.ts`, one `describe`).** The
gate reads the three site files and `TorPopover.vue`, takes each word rule's `color`
token and the surface token of the element it sits on (`.rp-head`'s `background` in
the report view; `.tor-pop`'s in the primitive; `.card`'s in the card), resolves
each per theme through the gate's resolver (`resolve`, the brand and package
cascade), and measures the pair with `measurePair` (fail-closed: `null` fails,
never a silent pass). Asserted: six pairs measured (three sites by two themes), none
skipped, each at or above 4.5:1. The tip's token, `--tor-live-pulse`, is bound in
`tokens.css`, which the resolver does not walk: the implementer adds that sheet's
`:root` (and dark) block to the chain FOR THIS WALK, so that the tip's red is the
measured 2.09 / 2.10 / 2.00 and not an unresolved name (a measured red is the
evidence; the throw stays fail-closed for a name that resolves nowhere).

**P2, the source law (the same `describe`).** Two halves, the `ruleHas` reading of
`listsScrollTables.spec.ts`. (a) Each of the three rules carries
`color: var(--color-intent-primary-text)` (the token by name, as the runs table's
pin reads it). (b) Corpus-wide: no style block under `web/src` declares the pulse
token as its `color` property (the pulse is for backgrounds and shadows: the dot,
the pulse ring, the trigger's dot; on the tip the seven reads of the token split
three `color` and four `background`/`box-shadow`), so a fourth live word cannot
arrive on the pulse unnoticed.

- M1, per site: the tip's declaration restored in ONE of the three rules: P1 red by
  measurement on that site's light pair (2.09, 2.10 or 2.00), its dark pair still
  green (the same hex), the other two sites green; P2 (a) and (b) red. Three runs.
- M2: a literal in one rule (`color: #27ca85`): P1 red (the rule carries no token to
  resolve; the gate reads tokens, never a page's literal); P2 red.
- M3: a surface token moved under one word (the head's, say, to
  `--color-accent-bg-subtle`, a `color-mix`): P1 red as unmeasurable, so the pin
  follows each surface and never a hard-coded one.
- M4: a new rule painting a word with the pulse token anywhere under `web/src`:
  P2 (b) red.

**P3, the visual cell (section 5).** The two baselines document the LOOK of a live
report: the sub row's anatomy with its word in the frame, born on the fix's tree.
They are no measure of the ratio and NO net for the token swap: measured with M1 on
the head built into the binary, the light cell stays GREEN (83 px differ, 0.0064 per
cent of the frame, fifteen times under the suite's 0.1 per cent; the seed's own noise
on the fix's tree is 44 px, so no per-cell threshold can sit between them), and the
dark cell stays green (the same hex). The ink's nets are P1 (the measurement) and P2
(the source law), which both red on M1; the cell's law is the spec's scenario.

Red before, green after: on the tip P1 is red by measurement (three light pairs) and
P2 (a) red; after the declarations, all green. The implementer logs both runs.

## 5. The visual cell, the documented measure, and the pair evidence

- **The cell (`web/tests/visual/keyViews.vis.ts`).** A `liveRunId` twin of
  `nightlyRunId` (the API list, `externalRef === 'live-run-44'`, seeded LIVE by
  `web/scripts/demo-seed.sh`: created seconds before the seed ends, never finished
  by the seed; the server's finisher ends it 15 minutes after the seed's last
  activity, so `liveRunId` throws a named error on a stale seed instead of letting
  the cell diff for a reason that is not a render change: reseed, `just journey-clean`).
  One `view('report-live', ...)`: the report of that testrun, `testrun-report` as the
  content testid, the masks of the `report` cell (`.rp-meta`: the absolute seed stamps)
  plus `SHARED_MASKS` (the live dot is already among them: "the dot's presence/color
  follows SSE state, not the render under test"). The suite's own prep carries the
  rest: the frozen clock, reduced motion (the pulse is off), `animations: 'disabled'`,
  1440, both themes. The new-items pill (`rp-live-pill`) needs no mask: a static seed
  arrives nothing, `livePending` stays 0. Two baselines under
  `keyViews.vis.ts-snapshots/`, born on the fix's tree by `dev visual update`; the
  diff images ride the review (the design-system ruling: never in CI, never silent).
- **The documented measure (the two sibling words).** A computed-style read of each
  word's `color` per theme, on the lane's server: light `rgb(3, 86, 92)` (teal-700),
  dark `rgb(39, 202, 133)` (spring-500, the tip's value). The switcher's word: the
  popover of the report's crumb opened on a project with live testruns (the list
  shows them with the word). The card's word: the runs page in its card view (the
  `runs-view-cards` toggle). Both read before and after the declarations.
- **Why the two siblings take no baseline.** No committed baseline moves: the `runs`
  cell shows the table (the default view), whose live word already reads the token;
  no styleguide fixture renders either component; the switcher's popover is closed
  in the report cell. A popover is a transient surface with an entrance motion and a
  shadow, and the card view is a preference: their regression net is P1 and P2. The
  master's option, if a card cell is wanted: one `runs-cards` view that clicks the
  toggle before the shot (the cards grid carries the live cards of the seed).
- **The pair evidence (rule 8, not committed).** Before and after on the same live
  testrun, both themes at 1440 and 390, scratch captures on the lane's server: the
  head's word, the opened switcher, the card. Light words teal-700; dark pairs
  pixel-equal outside the dots' boxes; no head, card or row changes height.

## 6. The zone map, and the gates

| File | Zone | This lane | Note |
|---|---|---|---|
| `web/src/views/TestRunReportView.vue` | S6 | yes | the `.rp-live` declaration and comment |
| `web/src/components/report/RunSwitcher.vue` | S6 | yes | the `.rs-live` declaration and comment |
| `web/src/components/TestRunCard.vue` | S5 | yes | the `.livetag` declaration and comment |
| `web/tests/statusContrast.spec.ts` | the gate | yes | P1 and P2 |
| `web/tests/visual/keyViews.vis.ts` | the visual tier | yes | P3's cell |
| `web/tests/visual/__screenshots__/keyViews.vis.ts-snapshots/` | the visual tier | yes | two PNGs, born once |
| `web/tests/designLaw/a11y-known.json` | the a11y ratchet | yes | R4: one entry deleted |
| `web/src/components/ui/TorPopover.vue`, `web/src/styles/**`, `web/tests/designLaw/` (the rest) | | no | read only |

No open change names the three component files (checked against
`openspec/changes/` on the tip). The phase-E buckets S5 and S6 are the archived
design system's (`zones.md`): no lane runs on them; this change is their owner for
three declarations.

Gates, through the devtool, in the lane's order (build and typecheck, then the
focused specs, never two compile-heavy gates at once): the focused vitest slice
(`statusContrast.spec.ts`, `reportHeadSubRow.spec.ts`,
`reportV3RunSwitcher.spec.ts`, `uploadingState.spec.ts`, `tokensRootBlock.spec.ts`,
`visualSharedMasks.spec.ts`); `dev check`; `dev visual update` for the two
baselines; `dev lint` ONCE, at the end. At the landing (the master):
`bash scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`,
`designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`), the ratchet lists still
empty; the vocabulary gate (`bash scripts/check-vocabulary.sh`: the forbidden word
absent from the diff); `dev typos`; `openspec validate fix-live-label-contrast
--strict`.

## 7. Out of scope, routed to the master

- **The switcher's active row in dark (3.91:1, today and after).** On
  `.rs-opt.active` the word sits on `--color-control-bg-hover` composited over the
  overlay; the accent token's dark hex (spring-500) reads 3.91 there. It is the
  R0-d class (the audit's "the active-segmented pair measured 4.35 dark, under AA;
  spring-400 gives 5.14 there"), a brand.css question, not a view's: either a
  spring-400 step for an accent word on an active control row in dark (the
  `--color-nav-item-text-active` precedent), or the owner's recorded acceptance.
  Light needs no step (6.52 after). The candidate measures: spring-400 reads 4.61:1 on
  that composite by the gate's math (the spec pre-review's probe, the same sRGB composite).
  Not this change's: one token per word is the ruling, and a dark-only rule on a transient
  row is a second decision. RAISED PRIORITY (the code review's ruling, 2026-12-09): the
  panel's opening parks the cursor on the current run (the open watcher in `RunSwitcher.vue`
  sets `active` to the current run's row), so on a live report the switcher's only live row
  IS the active row: the routed pair (3.91:1 in dark) is the first one a reader sees there,
  and the 6.76 pair P1 measures shows only with the scope widened or the cursor moved off
  the row. It stays routed: the pair is pre-existing (the dark hex does not move) and its
  fix is a token decision outside this change's zone map (`web/src/styles/**` is read only
  here); the queue entry leads with the first-seen fact.
- **A card-view baseline** (section 5): the master's option, not ruled.
- **The runs table's live word on a hovered row** (`RunTriage.vue`, on the token
  since lane A1): not measured here; the row hover is the table's own surface law.
