# fix-report-overview: the designer's ruling (items 1 + 2: the badge, the number row, the donut)

Lane: UX design (opus, impeccable + lane-designer + testorama-design).
Base: HEAD 49239b10. Scope: `proposal.md` items 1 and 2 (the owner's words
carried there verbatim). Items 3 to 6 (fades, order menu, skeleton, cache)
are not ruled here. This document is the ruling for the zai round: it
audits, rules once per item, names files and values, and lists the pins.

Design basis (cited, per testorama-design §1):
- root `DESIGN.md` §Color semantics: the filled status grammar (capsule
  fills + the ink law), "total never takes a status fill", worst-first
  order, status never color-alone; §Typography (12px floor, the type
  tokens); §Iconography (allureIcons first, Lucide fallback, one icon per
  concept); §Accessibility.
- `openspec/changes/fix-defect-icon-system/DESIGN.md` §2a: the circle
  family is reserved for states (result statuses, defect lifecycle);
  non-circle glyphs are modifiers or other concepts.
- `web/src/components/CounterBar.vue` (the capsule + fixed 14px icon box
  law, fix-run-totals-design) and `web/src/styles/detail-chrome.css`
  (`.rp-sbtn` / `.rp-badge`, the compact-tier word swap).
- The oracle: the vendored AWESOME report,
  `internal/reports/vendor/awesome/app-4b6bc06b227d316516c2.js` + its
  `styles-0b22d3b4fe8da5c41082.css` (Allure 3.16.0, the build we serve),
  and the summary widget screenshots in `evidence/04-05`.
- AGENTS.md rule 6 (parity is the default; deviations are recorded here
  as rulings, with the why).

Evidence (`evidence/`, live app on :8670 at HEAD + a probe built from the
live app's real token CSS, both themes, the real TreeItemIcon geometry and
Allure's own d3 arc math; builder `evidence/probe-build.mjs`):

| File | What it shows |
|---|---|
| `01/02-overview-today-1440-{light,dark}.png` | today: 180px ECharts ring, no gaps, pastel passed in both themes, "86%" rounded; the capsule row under it, no names |
| `03-overview-today-390-light.png` | today at 390 |
| `04/05-allure-summary-widget-{light,dark}.png` | the oracle: 88px ring with gaps + rounded ends, "60%"; the stats row (name above, 4×12 swatch + bold count; Total, a divider, Retried) |
| `10/11-probe-{light,dark}.png` | §1 donut: today vs ruled at 88/144, the fixed-palette alternative, the 1-in-1000 floor case. §2 the number row: A Allure-exact, B ruled (icon as swatch), C rejected (swatch + icon); the ruled stacked card at 460/358/288 incl. 12,480-result counts. §3 the chip: show / hide / big counts, and `auto` at 1024 / 390 / 320 |

---

## 1. The audit

### 1a. Allure's donut, read from the source (two premises of the brief are corrected)

The vendored bundle builds the ring with d3-shape (same code ships in
`@allurereport/web-commons` 3.22.1 `dist/charts/d3pie.js`):

```js
arc().innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(0.03)   // viewBox 0 0 100 100
pie().value(d => d.count).padAngle(0.03).sortValues((a, b) => a - b)  // smallest slice first, from 12 o'clock, clockwise
percentage = Math.floor(passed / total * 10000) / 100                 // 3.16 (the build we vendor)
label = percentage === 0 ? "0" : `${percentage}%`                      // bold, Text size "s"
fill = var(--color-status-<status>-chart-fill); empty ring = var(--color-control-bg), no pad, no corners
container: .n4rYharX { width: 88px }
```

- **The separation is Allure's own.** `padAngle .03` rad (1.72°) and
  `cornerRadius 2` (2% of the diameter) are in the oracle; the owner's
  "small separation, radius" describes the Allure ring exactly. It is
  parity, not a deviation (the brief assumed Allure had none).
- **The ring is 20% of the radius, not a third.** Inner 40 / outer 50.
  Ours today is ECharts 70%/90%, a band of 20/90 = 22% of the outer
  radius: the thickness is already close. What actually differs: no gaps,
  square ends, data order (ours: passed first; Allure: ascending, so the
  small failure slices sit together at 12 o'clock where the eye starts),
  size (180 vs 88), the center rounding, and the color (1c).
- Newer Allure (`core-api` 3.22.1 `getSuccessRate`) divides by
  passed+failed+broken only (skipped/unknown excluded). The vendored
  3.16 oracle divides by total, and so does our shared `passRatePct`.
  We stay with the oracle we serve (passed / total). Noted, not adopted.

### 1b. The center figure rounds up

`web/src/lib/format.ts:65 passRatePct` is `Math.round`: 996 of 1000 passed
shows **100%** while four tests failed. Allure floors to two decimals, so
100% only ever means every test passed. The probe's 1-in-1000 case shows
"99.9%".

### 1c. The ring's color still is not Allure's

The ring paints `CHART_STATUS_PALETTE` (= `STATUS_PALETTE.dark`, the
2026-11-22 chart-status ruling) in both themes: passed `#8ef2a0`. Allure
paints the theme tokens `--color-status-*-chart-fill`: passed
`#3bc95d` light / `#49cb68` dark (our `brand.css` binds them, with the
salmon broken override already applied). Measured against
`--color-bg-primary`: today's pastel passed is **1.28:1** on light;
Allure's chart-fill green is **2.03:1** on light and **8.34:1** on dark.
The proposal says the color fix covered the owner's "the color is
different"; the evidence says the donut still differs from the oracle
(`10-probe-light.png`, cards 3 vs 4).

### 1d. Status counts today: four presentations, no total glyph

| Site | Anatomy today |
|---|---|
| `CounterBar.vue` (8 consumers: RunOverviewView, CaseOverview, TestRunCard, TestRunTable, TestRunGroupedList, RunSwitcher, DashboardView, SpaceView) | filled capsule: bare TreeItemIcon stroke + count; Total = neutral capsule with a bare number; no names |
| `TestRunReportView.vue:3656-3709` + `CasesView.vue:966-990` (`.rp-sbtn` + `.rp-badge`, detail-chrome.css) | word + filled count badge; ≤640 the word goes sr-only and a TreeItemIcon appears BESIDE the badge; Total keeps its word ("no status shape exists for total: the word is its glyph", detail-chrome.css:160-170) |
| `StatusLetter.vue` | the tree rows' ≤640 letters (T/P/B/F/S) |
| Allure stats row | name above, 4×12 radius-2 swatch, bold count |

The owner's ask is literally the merge of the first two rows: the same
capsule everywhere, the name optional. The missing total glyph is why
Total behaves differently at every tier.

### 1e. Allure's stats-row anatomy (from `styles-0b22d3b4fe8da5c41082.css`)

`.styles_metadata__4u-BW { display:flex; gap:16px }` ·
`-item-title { color: text-secondary; margin-bottom: 6px }` ·
`-item-value { font-weight: 700 }` ·
`-color-badge { width:4px; height:12px; border-radius:2px; margin-right:8px; background: status-*-bg }`.
Total carries no swatch; Total and Retried are split from the statuses by
a 1px vertical divider.

---

## 2. The ruling

### 2a. ONE component: `TorStatusCount` (+ the group `TorStatusCounts`)

Files (new): `web/src/components/status/TorStatusCount.vue`,
`web/src/components/status/TorStatusCounts.vue`,
`web/src/composables/useNameFit.ts`.

```ts
// TorStatusCount: one count
props: {
  status: 'total' | 'failed' | 'broken' | 'passed' | 'skipped' | 'unknown'
  count: number
  variant?: 'chip' | 'stat'          // default 'chip'
  name?: 'show' | 'auto' | 'hide'    // default 'auto'; inside a group the GROUP decides
}
// TorStatusCounts: the row (owns the auto measurement, provides the rung to its children)
props: {
  counts: Counts                      // the existing api type
  variant?: 'chip' | 'stat'
  name?: 'show' | 'auto' | 'hide'     // default 'auto'
  statuses?: StatusKey[]              // default worst-first: failed, broken, passed, skipped, unknown
  total?: boolean                     // default true: Total leads
  zero?: 'omit' | 'show'              // default 'omit' (CounterBar law); filter rows pass 'show'
  overflow?: 'wrap' | 'scroll'        // default 'wrap'; the report filter row keeps 'scroll' (fix-mobile-report)
}
slot: default (for interactive hosts: the filter row wraps each count in its button; the component never owns click behavior)
```

**The two anatomies** (the one component, two variants; both always show
the icon, the owner's "both should show the icon"):

- `chip`: `[Name]  (icon count)`. The name is quiet text
  (`--tor-text-xs`, `--color-text-secondary`), 6px gap, then CounterBar's
  capsule verbatim: pill radius, min-height 20, padding 0 7, `--tor-text-min`
  600, tabular figures, the per-status `-bg` / `-on-bg` pair (the ink law,
  gated by `statusContrast.spec.ts`), the fixed 14×14 icon box with the
  bare TreeItemIcon stroke in `currentColor` and CounterBar's measured
  optical nudges (broken +0.8px, unknown +0.5px). Total = the neutral
  capsule (`color-mix(text-primary 10%, bg-primary)`) with the total glyph.
  With `name=hide` this IS today's CounterBar pill, pixel for pixel.
- `stat`: Allure's stats-row anatomy (1e) with our icons. Name above
  (`--tor-text-min` 12, text-secondary, line-height 1.2, 6px below), then
  icon 16 + 6px gap + count (`--tor-text-md` 16, weight 700, tabular).
  Items 16px apart; a 1px `--color-border-default` divider after Total.

**The total glyph: Lucide `Sigma` (Σ), registered as TorIcon `total`.**
- Reads "sum of everything" in every spreadsheet the users know; it is
  not a status, so it never borrows a status shape or hue.
- It is not a circle: the circle family is reserved for states
  (fix-defect-icon-system §2a), and every status mark here is a disc.
  The absence of the disc is itself the "not a status" signal.
- No collision: allureIcons has no sum glyph (all ~85 checked);
  `list` / `lineGeneralChecklist3` already means the Tests tab,
  `layers` means test cases, `hash` means ids.
- Ink: `--color-text-secondary` in `stat`, the capsule's text-primary in
  `chip`. Never a fill. Stroke 2, drawn in the same 14/16 box as the
  status icons so the row shares one optical baseline.
- "Everywhere": it replaces the word-as-glyph for Total in the ≤640 filter
  row (detail-chrome.css:160-170), rides CounterBar's Total capsule
  (today a bare number), and is the glyph for any future "all" count.

**`auto`: the mechanism is measured, at the group, as a three-rung ladder.**

1. Names on. If the row fits, stop.
2. Names off (all of them: a row with some names shown and others hidden
   reads broken). If it fits, stop.
3. Compact numerals: counts of 5+ digits render as a truncated
   3-significant-digit figure (`12,480` → `12.4k`, `11,980` → `11.9k`),
   lowercase k. TRUNCATE, never round: rounding made `12,480` and
   `11,980` both read "12k" in the probe, so passed looked equal to total.
   This is the same honesty rule as the donut's floor (2c). If it fits,
   stop.
4. Wrap (`overflow='wrap'`): `stat` becomes a 3-column grid
   (`repeat(3, max-content)`, column-gap 20, row-gap 12) and the divider
   hides; `chip` wraps with row-gap 6. `overflow='scroll'` hosts skip
   this rung and keep their scroller.

Why measured and not a container query or the breakpoint law: the point
where names stop fitting depends on the content (digit count, which
statuses are non-zero, the font) and on the host width, not the viewport.
The 640/1023 media law is viewport-only, and a container query cannot
see its own content's width, so any threshold would be a guess that
breaks at 12,480 results (see the 390 frames in the probe).

How (`useNameFit(rowEl)`): a `ResizeObserver` on the group. In its
callback (runs after layout, before paint, so there is no flash), set
`data-rung="0"`, read `scrollWidth` against `clientWidth`, and step the
rung down until it fits; write the final rung once. Recompute when the
counts change (watch) as well as on resize. Cache the measured natural
widths per rung keyed by the counts string so repeated resizes do no
extra work. No rAF loops, no timers.

**Accessibility of the hidden name and the compact figure.** A hidden
name becomes visually hidden (the repo's sr-only recipe), never
`display:none`. Each count gets `title="4 failed"` / `"12,480 total"`;
a compact figure keeps the full number in its sr text and title. Inside
an interactive host (the filter buttons) the button's accessible name is
"Failed, 4" at every rung. A non-interactive group keeps CounterBar's
`role="img"` + the counts sentence, the icons stay `aria-hidden`.

Order and content: Total leads, then worst-first (failed, broken,
passed, skipped, unknown); unknown shows only when > 0. Flaky is not a
status: it stays the quiet amber chip outside the group (CounterBar's
`.flaky`, the overview's triage chips are untouched).

### 2b. The overview number row: `stat`, the icon IS the swatch

Rule: **variant B in the probe.** Allure's anatomy (name above, mark,
bold count) with the 4×12 swatch REPLACED by the TreeItemIcon disc at
16px (the tree row's own status mark: the colored disc with its on-bg
mark).

Why icon as swatch, not swatch and icon (C) or swatch only (A):
- A drops the icon, which the owner asked to keep, and would make the
  overview the only surface where status is hue plus a word.
- C shows the hue twice side by side (bar + disc) for no new
  information; the probe shows it as visual noise at 16px.
- B keeps Allure's rhythm exactly (the disc sits where the swatch sat,
  8px vs our 6px gap is the only metric change, because a 16px disc
  carries more mass than a 4px bar) and the disc carries hue AND shape,
  so the never-color-alone law holds with the name hidden.

**The card layout: stacked.** `Run totals` heading, the donut centered,
the number row beneath at full card width. Side by side (donut left,
row right) was probed and loses the names already at a 460px card;
stacked keeps all names at 460 and at a 390 phone (358 card), steps to
icons at 320, and only wraps with five-digit counts on a phone
(`10-probe-light.png`, §2 cards). The capsule CounterBar under the donut
is retired from the overview (the row replaces it); its other seven
consumers adopt `TorStatusCounts variant="chip" name="hide"` (identical
pixels).

### 2c. The donut: Allure's geometry, generic, in SVG

Rule: `StatusDonut.vue` keeps its file and props (CaseOverview and the
run overview keep working; dashboards can mount it later) and changes
its internals:

- **Geometry: exactly the oracle's** (1a): inner 40 / outer 50 in a
  `0 0 100 100` viewBox, `cornerRadius 2`, `padAngle 0.03` on pie and
  arc, slices sorted ascending, start at 12 o'clock clockwise; zero
  counts produce no slice; total 0 → one full ring in
  `--color-control-bg` (no pad, no corners) and the center reads
  `EMPTY_VALUE` (our empty law, Allure prints "0").
- **Implementation: SVG + d3-shape, not ECharts.** Add `d3-shape`
  (pinned `3.2.0`, already in the tree via web-components) as a direct
  dependency and port the 10-line `d3pie.js` with a citation comment.
  Do NOT import `@allurereport/web-commons`: its index re-exports the
  theme store, whose module-load side effect writes `data-theme`
  (`useTheme.ts:75` documents that fight). Do NOT wrap the package's
  `SuccessRatePieChart`: its center label is a fixed-size `Text` with
  hashed class names, which cannot scale with the ring or carry our
  caption (the "different behavior" the parity law allows).
- **Size: prop `size` (px), default 88** (the oracle's). The run
  overview and CaseOverview pass 144.
- **Center:** `pct = Math.floor(passed / total * 10000) / 100`, printed
  without trailing zeros (`60%`, `85.71%`, `99.9%`), weight 650,
  tabular. Type steps by size: ≥144 `--tor-text-xl` (24), 104-143
  `--tor-text-lg` (19), <104 `--tor-text-sm`. The caption ("passed",
  `--tor-text-min`, muted) shows from 104px up. The caption is a
  deliberate addition: Allure relies on an aria-label ("Success rate"),
  and a bare percentage beside counts that include skipped is
  ambiguous. Add `formatPassShare(counts)` to `lib/format.ts` for this;
  `passRatePct` keeps its callers this round (see §6).
- **Color: `var(--color-status-<s>-chart-fill)`**, Allure's binding,
  theme-aware, our salmon broken override included. **OWNER CONFIRM:**
  this narrows the 2026-11-22 chart-status ruling (fixed dark palette
  for every chart mark) for the donut. Reasons: the owner's ask is "make
  it look like Allure", the oracle paints these tokens, and today's
  pastel passed is 1.28:1 on the light pane against 2.03:1. If the owner
  declines, the ring keeps `CHART_STATUS_PALETTE`; nothing else in this
  ruling depends on the color. The bar charts stay on the fixed palette
  either way (out of scope).
- **Motion:** Allure has none. Ours: the ring draws once on mount with a
  clockwise sweep (an SVG mask circle, `stroke-dashoffset`, 600ms
  `--tor-ease-out`, the same 600ms the chart motion law gives every
  chart draw today); count changes re-path without animation;
  `prefers-reduced-motion`: no sweep. The sweep reads the proportion in
  order, so it earns its place.
- **A11y:** unchanged contract: `role="img"` + the `summary` prop as
  `aria-label` on the wrapper, the SVG `aria-hidden`.

---

## 3. WCAG position

- Text: names (12px text-secondary) and counts (text-primary) pass AA in
  both themes (DESIGN.md measured pairs). Capsule numerals: the existing
  ink law, unchanged, gated by `statusContrast.spec.ts`. Disc marks: the
  same `-bg` / `-on-bg` pairs as the tree rows.
- Non-text (1.4.11): the ring's passed segment on the light pane
  measures 2.03:1 with the ruled tokens (below 3:1). That is consciously
  traded, as Allure does: the ring is not the only carrier. The number
  row beside it names every count with icon, name and figure, and the
  ring has a full-sentence `aria-label`. Today's pastel (1.28:1) is the
  worse of the two.
- Never color-alone: every count carries its status shape at every rung,
  including names hidden; Total carries Σ.
- Hidden names stay in the accessibility tree; compact figures keep the
  full number in sr text and the title.
- Reduced motion: the sweep is off.

## 4. What stays untouched

- `StatusLetter.vue` and the tree rows' ≤640 letter swap (row anatomy,
  its own law).
- `StatusChip` / `StatusLabel` (verdict pill, dot + label: not counts).
- The overview's triage chips (flaky / untriaged / known) and
  CounterBar's live-patch flash (it moves into `TorStatusCounts`
  unchanged).
- The bar charts' palette; the trend card.
- Items 3 to 6 of the proposal.

## 5. For the zai round

1. `TorIcon.vue`: add `total: Sigma` (Lucide side of the registry,
   comment: "no allure sum glyph; non-circle on purpose,
   fix-defect-icon-system §2a").
2. Build `TorStatusCount` / `TorStatusCounts` / `useNameFit` per 2a.
   Lift CounterBar's capsule CSS into the chip variant verbatim
   (including the icon box and the optical nudges).
3. Adoption, in this order:
   - `RunOverviewView.vue`: the Run totals card becomes stacked donut +
     `<TorStatusCounts variant="stat" name="auto">`; drop the CounterBar
     there.
   - `CounterBar.vue` becomes a thin wrapper over
     `<TorStatusCounts variant="chip" name="hide">` + the flaky chip
     (keeps its 7 other consumers and its prop API; zero visual change
     except Total gains Σ).
   - The report status filter row (`TestRunReportView.vue:3656-3709`)
     and `CasesView.vue:966-990`: each `.rp-sbtn` hosts a
     `TorStatusCount variant="chip"`; the group runs `name="auto"`,
     `zero="show"`, `overflow="scroll"`. This replaces the ≤640
     word/icon swap in `detail-chrome.css:160-205` (delete it) and gives
     Total its Σ at the compact tier. Keep the `.on` / disabled states
     on the button, not the count.
   - Nav badges: later (NavBadge counts defects, not statuses; out of
     scope, named so the API leaves room: a non-status count would be a
     new variant, not a status).
4. `StatusDonut.vue` per 2c (+ `d3-shape` 3.2.0 direct dep;
   `formatPassShare` in `lib/format.ts`). CaseOverview passes `size=144`.
5. Pins (component tests unless noted):
   - donut conformance: read the vendored bundle and assert
     `innerRadius(40).outerRadius(50).cornerRadius(2).padAngle(.03)` and
     the ascending `sortValues` are present, and that our port uses the
     same four numbers (the attachments-conformance pattern).
   - `formatPassShare`: 996/1000 → `99.6%`, 999/1000 → `99.9%`,
     6/10 → `60%`, 36/42 → `85.71%`, 0 total → `EMPTY_VALUE`.
   - compact numerals truncate: 11,980 → `11.9k`, 12,480 → `12.4k`,
     99,999 → `99.9k`, never equal for passed < total.
   - `useNameFit`: rung order 0→1→2→3 under shrinking width; all names
     hidden together; hidden names present in the a11y tree.
   - the total glyph: `TorIcon name="total"` renders Sigma; no status
     surface renders a circle glyph for Total.
   - `statusContrast.spec.ts` unchanged and green.
6. Visual verification (testorama-design §4, opus tier: a surface
   change): the overview at 1440 / 390 / 320, both themes, small and
   five-digit counts; the filter row at 390; a pair vs
   `evidence/04-05` for the donut.

## 6. Observed, out of scope (for the master's backlog)

- `passRatePct` rounds up everywhere it is used (TestRunCard, tables,
  dashboards): 99.6% prints "100%". Recommend switching it to the floor
  rule in its own change (it moves numbers on many surfaces).
- Allure 3.22 changed its success rate to exclude skipped/unknown (1a);
  if we ever re-vendor, the overview percentage would drift from the
  oracle. Decide then.
