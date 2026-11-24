# DESIGN.md — design system for Testorama

Audience: contributors to the web UI, docs site, embedded report shell, and plugin UIs.
System design lives in `docs/explanation/architecture.md`; this file is the **visual/UX
source of truth**. Register: **product** (design serves the tool). Color strategy:
**Restrained** — tinted neutrals + teal accent ≤10% of surface; the full-status palette is
reserved for data.

## Token architecture (3 layers)

We share the **Allure web-components variable vocabulary** (`@allurereport/web-components`,
`--palette-*` → `--color-*`, switched by `[data-theme="dark"]`) so our SPA, the embedded
Allure viewer, and plugin UI mounts speak one variable language. Our brand palette
replaces their violet; **status hues stay Allure-true** (statuses are the shared language
of reports, not brand territory).

```text
Layer 1  palette primitives   --palette-*   brand ramp + tinted neutrals + status hues
Layer 2  semantic vars        --color-*     surfaces/text/border/control/intent/status/chart
Layer 3  component aliases    tags, dashboard, density tokens (our additions)
```

Theme switching: `data-theme="dark"` on `<html>` drives Allure vars, Naive UI's dark
theme, and our aliases from one switch (three-way toggle: system → light → dark).

## Components

This file is the token and visual truth. The **component truth** — the tier
model, which `ui/` primitive to reach for, one chapter per primitive, the
patterns and the enforced laws (ids, popovers, copy, motion, breakpoints,
focus, layers) — lives in **`web/STYLEGUIDE.md`** (normative, next to the
code it governs) with the living `/_styleguide` route. The laws are gated by
`web/tests/designSystemLaw.spec.ts` (L1–L23): the ratchet lists are EMPTY
and stay empty (S7); a new violation fails with no list to land on.

<!-- tokens -->
## Palette & semantic foundation (consumed, not copied)

The **entire layer-1 palette and layer-2 semantic system comes from the published
`@allurereport/web-components` package (Apache-2.0, npm), imported via its `index.css`**
— gray-neutral ramps, day/night alpha steps, status ramps (red/amber/green/slate/violet),
chart categorical + heatmap, syntax/ANSI, decorative colors, fonts (PTRootUI +
JetBrainsMono), icons (`allureIcons`), and the Preact web components themselves. We never
copy or re-derive those ramps; updates ride the package (pinned per release).

**Our brand is a thin override at the semantic seam** (`web/src/styles/brand.css`, also
injected into the embedded viewer shell): the v2 brand ramp plus the full surface/border/text
rebinding. `--palette-*` stays untouched — which is why charts and syntax remain
Allure-true 1:1 while intent/link/focus/nav and the neutral surfaces read as Testorama.
**The one decided status override: `broken` → reddish salmon** (`#a23b38` light / `#e68a80`
dark), lightness-distinct from `failed` and never hue-only (label always present):

```css
:root {
  /* brand ramp v2 — teal (from the logo gradient) + spring (live/brand
     moments only, never a status hue) */
  --tor-teal-50: #e9f6f6;  /* … */ --tor-teal-800: #063a3e;
  --tor-spring-400: #43d99d; --tor-spring-500: #27ca85; --tor-spring-600: #1fa96c;

  /* ONE radius scale (tokens.css): control 6 · card 10 · pane 12 ·
     popover 8 · pill 999 (dots + toggles only, never chips) */
  /* shadows (per theme): sm · md · overlay */
  /* diff/changed marks (compare surfaces): golden amber — one step
     yellower than the unstable/flaky amber, and never a status hue
     (broken is salmon; "changed" is a data mark, not a verdict).
     Both themes bound in brand.css: --tor-diff-text / -bg-subtle /
     -border */
}
:root:not([data-theme="dark"]) {
  /* elevation ramp: recessed gutter → pane → raised card → overlay */
  --color-bg-canvas: #e8edee;  --color-bg-primary: #f6f8f8;
  --color-bg-raised: #fcfdfd;  --color-bg-overlay: #ffffff;
  --color-intent-primary-bg: var(--tor-teal-600);
  --color-link-text: var(--tor-teal-600);
  --color-focus-ring: var(--tor-teal-600);
  --color-nav-item-text-active: var(--tor-teal-700);
}
:root[data-theme="dark"] {
  --color-bg-canvas: #0e1414;  --color-bg-primary: #141b1b;
  --color-bg-raised: #1b2424;  --color-bg-overlay: #212c2c;
  --color-intent-primary-bg: var(--tor-spring-600);
  --color-link-text: var(--tor-spring-500);
  --color-focus-ring: var(--tor-spring-500);
  --color-nav-item-text-active: var(--tor-spring-500);
}
```

(Neutral surfaces are teal-tinted — hue ~195, chroma ~0.006 — never `#000`/`#fff`.
Hover/active/subtle steps follow the package's darken/lighten pattern; the full list lives
in `brand.css` — the authoritative file.)<!-- /tokens -->

## Semantic vars (layer 2) — light / dark

Same names as Allure's `semantic.scss`; v2 values (both themes bound in `brand.css`):

| Group | Light | Dark |
|---|---|---|
| `--color-bg-canvas` (recessed gutter, rail) | `#e8edee` | `#0e1414` |
| `--color-bg-primary` (panes, tables) | `#f6f8f8` | `#141b1b` |
| `--color-bg-raised` (headers, lifted cards) | `#fcfdfd` | `#1b2424` |
| `--color-bg-overlay` (menus, dialogs) | `#ffffff` | `#212c2c` |
| `--color-text-primary` / `-secondary` / `-muted` | `#15201f` / `#46514f` / `#596463` | `#e8eeed` / `#b8c2c1` / `#a2afae` |
| `--color-border-subtle` / `-default` / `-strong` | `#e3e8e8` / `#cdd5d5` / `#aab5b5` | `#2b3a3a` / `#3a4c4c` / `#475858` |
| `--color-link-text` (hover/active) | teal-600 (teal-700) | spring-500 (spring-400) |
| `--color-focus-ring` | teal-600 | spring-500 |
| `--color-intent-primary-bg` (hover/active) | teal-600 (darken steps) | spring-600 (darken) |
| `--color-accent-bg-subtle` / `--color-accent-border` | teal 10% / 32% | spring 12% / 34% |
| `--color-nav-item-bg-active` / `-text-active` | teal @16% / teal-700 | spring @14% / spring-400 |
| `--color-control-*` | our neutral: text-primary @8.3%/12.1% (luminance-matched rebind, audit I1) | text-primary @14%/18.6% |
| `--color-row-bg-*` | Allure values (composite over tinted bases) | same |
| `--tor-shadow-sm` / `-md` / `-overlay` | tinted low-alpha | black high-alpha |

**Intent set** (danger/success/warning/info) and **status set**
(failed/broken/passed/skipped/unknown, each with `-bg -bg-subtle -text -border -on-bg
-chart -chart-fill` roles): Allure's day/night values **except `broken`** — the decided v2
override rebinds the whole broken role set to reddish salmon (light `#a23b38` text on
`#fbeceb` subtle; dark `#e68a80` on `#33211f`), lightness-distinct from failed so a
broken/failed pair is never hue-only. `statusPalette.ts` (Naive/seemly hex feeds) carries
the same two values. **Charts:** categorical ramp 1–8 = `spring, teal, amber, violet,
rose, sky, slate, lime` (brand-led, then complementary); heatmap low/mid/high =
passed/amber/failed hues. **Syntax/ANSI + decorative 1–5:** inherit Allure values.

**Diff marks (`--tor-diff-*`, add-compare-structure):** "changed" is a DATA MARK, not a
status — the compare surfaces' changed chips, one-sided tints and +/− glyphs read one
golden-amber token set (light `#8a5a06` text / dark `#facc15`, with `-bg-subtle` and
`-border` mixes), deliberately one step yellower than the unstable/flaky amber so a
changed chip never reads as a flaky verdict, and never the salmon broken hue it used to
borrow (a "3 changed" chip next to real broken tests must not read as broken). Bound in
`brand.css` both themes; documented here first (the token is a DESIGN.md decision
before it is code).

## Typography & spacing (layer 3)

* **Type scale (add-dashboard-refactoring §6.3)**: `12 · 13 · 14 · 15 · 16 · 19 · 24 · 34`
  px via `--tor-text-2xs/xs/sm/base/md/lg/xl/kpi` — UI base 15, table cells 14, dense
  meta 13, **12px floor (nothing renders smaller)**, page titles 24 (`-xl`), KPI tiles 34
  (`-kpi`). Major steps keep ≥1.25 between them (15→19→24). Line heights: body 1.45
  (`--tor-lh-body`), tables 1.35 (`--tor-lh-table`). Code/ids `ui-monospace`/JetBrainsMono
  14. Body line length 65–75ch. **Raw `font-size: Npx` is banned in components** (the
  `tor/no-raw-font-size` lint + the fontSizeLint spec) — new sizes land as tokens.
  **`--tor-text-min` (ux-overhaul lane E, recorded user ruling 2026-11-09: "For some
  text 11px might be okay, e.g. small subtitle with id or so. All relevant text should
  be min 12")**: the content floor — reading text, values and labels that matter never
  render below 12px on any surface. Identical to `--tor-text-2xs` app-wide; inside the
  report parity scale below, where 2xs dips to 11px, it stays 12 and carries every
  content-relevant use (the auxiliary/content classification ships with the change).
* **Run short-id form law (add-run-identity-labels)**: run ids are ULIDs whose
  leading body chars are a timestamp — concurrent runs share it, so a prefix cut
  (`run_01M6VZ…`) is ambiguous. Wherever a run id is shortened for display it reads
  `RUN-` + the last 7 chars of the ULID body, uppercase, mono
  (`run_01M6VZA2NM02VB4BP69STV7QT7` → `RUN-STV7QT7`); the full id rides the element's
  `title` attribute, and non-run ids are never re-cast into this form. One helper owns
  the format (`web/src/lib/entityId.ts` — `shortId('run', …)`); there is no lookup by
  short id (ids stay full ULIDs server-side). Chart x-axes compose it with the
  "short name" tail (`#N`) and the date (`#25 · Nov 8`, `RUN-… · 14:02`).
* **Allure parity pin**: the composed report surfaces match the AWESOME oracle's type
  sizes, so the report roots (`TestRunReportView`, `ReportExternalView`,
  `TestRunCompareView`, `CompareResultsView`) carry `.tor-type-v1`, pinning their subtree
  to the pre-bump scale (11/12/13/14/15, row 32). **The 11px step is licensed for
  AUXILIARY metadata only** (recorded user ruling 2026-11-09: small subtitles, id chips,
  tertiary labels may stay 11px); all content-relevant report text reads
  `--tor-text-min`, which stays 12px inside the parity scale — the floor holds
  everywhere, and whether the report follows the full bump remains a separate parity
  decision (ours-vs-awesome pair), never a drive-by.
* **Filter geometry** (fix-filter-unification design §1.1): `--tor-filter-token-h`
  24 — EVERY inline item in a filter bar, declared height (box border-box), never a
  line-box byproduct (the and/or height bug's root cause); the bar is
  `--tor-control-h` 32 (token + `--tor-filter-pad-y` 3+3 + 1+1 border). Gap
  `--tor-filter-gap` 4 both axes; one extra wrapped line costs `--tor-filter-line`
  28; the editing overlay caps at `--tor-filter-max-h` 88 (3 lines) then scrolls;
  `--tor-filter-lines-max` 3 is the cap itself. Widths: bar `--tor-filter-max-w` 560
  (host-overridable), chip text ellipsis at `--tor-filter-chip-max-w` 240, picker
  `--tor-filter-picker-w` 480 (nav `--tor-filter-picker-nav-w` 152 + list), picker
  rows `--tor-filter-picker-row-h` 32, picker list `--tor-filter-picker-max-h` 420,
  expand dialog `--tor-filter-dialog-w` 640. Standalone quick-favorite chips are
  `--tor-filter-quick-h` 28 (a 28px target inside a 32px row). A component test
  gates every token type at 24 / the bar at 32 in both themes and inside
  `.tor-type-v1` (the height cannot drift back quietly).
* Spacing: 4px base → `4 6 8 12 16 20 24 32 48` (6 = the `--tor-space-1-5` half-step, fix-b2-tokens B2-11; 20 = `--tor-space-5`, the card rhythm); table row height 34 (`--tor-row-height`, up
  from 32 — 14px cells need the air); controls stay 32 (`--tor-control-h`).
* **ONE radius scale**: `6` controls/chips/badges · `10` cards · `12` panes/report
  surfaces · `8` popovers/dialogs · pill (`999`) for status dots/toggles and the
  status capsules (count/badge pills — the filled grammar, owner round 2026-11-11).
  Elevation: 3 shadows (`sm/md/overlay`) + the 4-step surface ramp. Panes
  carry NO shadow (retired, add-design-system S1b): only what floats over
  the page — popovers, dialogs, drawers — takes an overlay shadow; panes
  and cards sit on the surface ramp with a 1px border. Motion: the §6
  token ladder (`--tor-motion-*` / `--tor-ease-*` — the motion chapter of
  `web/STYLEGUIDE.md`); never animate layout properties;
  `prefers-reduced-motion` honored. Page never scrolls: the shell is
  a grid of panes and each pane scrolls itself (thin 8px scrollbars).
* **The edit-grid lattice** (dashboard builder; `--tor-grid-*`): the snap lanes painted
  behind widgets in edit mode — `--tor-grid-lane` (text-primary 4% light / 6% dark),
  `--tor-grid-line` (`border-subtle`), `--tor-grid-target-bg` (`accent-bg-subtle`) and
  `--tor-grid-target-border` (`accent-border`) for the drag/resize drop target. Neutral
  or accent, never status hue; the lattice fades in over 200ms (opacity only).
* **The TV board scale** (dashboard fullscreen/kiosk; `--tor-dash-scale`, slice D):
  the multiplier on a board root for across-the-room reading — `1` everywhere;
  `1.25` under `?nav=0&tv=1`. Widget text and KPI values read it through `calc()` on
  the type tokens (never a per-component px); ECharts fontSize multiplies in code
  (canvas cannot resolve CSS vars). Declared at the board/runtime root, so every
  descendant inherits; a component-local default keeps unset roots at `1`.

## Dashboards: quick-access tabs, defaults, preferences

Source of truth: `openspec/changes/add-dashboard-refactoring` (design §2,
slices A–B delivered). The dashboards section is ONE shell
(`/projects/{p}/dashboards`) whose tab strip stays mounted across board
switches; the board area swaps in a nested router-view with a 120ms
opacity crossfade (edit is a ROUTE, `:id/edit`, with an inline
leave-confirm for unsaved drafts — never `window.confirm`).

**The tabs law** (the strip = quick access):

* A11y contract: `role=tablist`/`role=tab`, `aria-selected` on the active
  board only, a roving tabindex; arrows move focus, Enter opens (plain
  anchors with real hrefs, so middle-click and open-in-new-tab work);
  Alt+←/→ REORDERS the focused tab (drag reorder is the pointer twin).
* Active tab: `--color-nav-item-text-active` text, weight 600, and a 2px
  FULL underline in `--color-intent-primary-bg` — a full underline,
  never a side stripe (the ban). Inactive: `--color-text-secondary`,
  hover `--color-text-primary` over `--color-control-bg-hover`.
* Marks are glyphs, never hue: the DEFAULT board carries a muted home
glyph
  and always leads; personal boards carry a muted "me" person glyph.
* Overflow: tabs beyond the measured strip width collapse into a More
  popover (searchable; sections Pinned/Project/Personal; name + widget
  count + pin toggle per row; footer = + New dashboard + Manage). The
  More trigger always exists and its count shows the TOTAL boards.
* Context menu vocabulary (right-click or the ⋯ on the active tab):
  Set as my default · Set as project default (maintainers, project
  boards) · Unpin · Duplicate · Publish to project · Make a personal
  copy · Open fullscreen (disabled until slice D) · Copy link.

**Resolution rules** (`stores/dashboards.ts`, verbatim law):

* tabs = `user.tabs ?? project.dashboard_tabs ?? [project boards by
  position, then the caller's personal boards by position]`, filtered to
  visible ids; the default board always leads.
* defaultId = `user.default ?? project.default_dashboard ?? tabs[0]`.
* The LANDING (`''` child) is always defaultId on a fresh session; the
  session's last-viewed board (sessionStorage) restores only when
  returning to the section within the same tab session — never across
  sessions, so "default" means what it says.

**Preference shapes** (both planes ride the existing KV seams; the
server accepts them today as open-KV JSON ≤ 4 KiB, shape validation is
a noted server follow-up):

| Data | Plane | Key / location | Shape |
|---|---|---|---|
| Project default board | project settings | `default_dashboard` | dashboard id |
| Project tab order | project settings | `dashboard_tabs` | JSON `string[]` ≤ 20 ids (≤ 64 chars) |
| User default + tab order | user prefs | `dashboards` | `{ [projectId]: { default?: id, tabs?: id[] } }`, LRU-evicted under 4 KiB |
| Session restore | local | `sessionStorage testorama.dash.<p>.last` | board id |
| Offline/anonymous fallback | local | `localStorage testorama.dash.<p>.prefs` | the per-project entry |

Stale ids (deleted, invisible) are skipped at read and pruned on the
next write — nothing ever needs a DELETE to self-heal.

## Fonts

**One pairing everywhere — IBM Plex Sans (UI) + JetBrains Mono (code, ids, hashes) —
across the web app, the embedded/served Allure reports, and the docs site.** We control
all three surfaces, so a single type system is the strongest brand position; IBM Plex Sans
brings real dev-tool character and excellent tabular figures
(`font-variant-numeric: tabular-nums` on all tables). Self-hosted latin +
latin-ext subset woff2 ONLY — no external font fetches (air-gap friendly)
and no legacy .woff twins in the binary (openspec add-binary-diet):

* **Web app**: the 8 vendored woff2 in `web/src/assets/fonts/` (~145 KiB —
  Plex 400/500/600 + Mono 400), declared woff2-only with subset
  unicode-ranges by `web/src/styles/fonts.css` (no @fontsource dep).
  The Allure web-components variable fonts ship as their woff2 faces
  only (~206 KiB) — the vite font-diet plugin strips the dead `.woff`
  src entries from the vendored css and deletes unreferenced dist
  `.woff` binaries (a still-referenced one is kept + warned, never 404s).
* **Embedded/served reports**: `brand.css` (the same file that rebinds the brand palette
  slots) also overrides the shell's font stack — the report reads as Testorama; PTRootUI
  stays in the vendored bundle only as an unused fallback (its legacy .woff twins are
  stripped at vendor by the font-diet plugin — woff2-only).
  Covered by the golden fetch-contract test.
* **Docs site**: `docs/assets/fonts.css` (`extra_css`) with the same woff2s in
  `docs/assets/fonts/`.
* Plugin mounts inherit the host surface's font via the bridge.

## Web components & the embedded viewer

* `pnpm add @allurereport/web-components` in `web/` (pnpm workspace — see web/justfile); `import "…/index.css"` for the var
  system; register its custom elements for Vue (`compilerOptions.isCustomElement`).
  Prefer their status/chart components where they fit (visual continuity with reports).
* **Embedded viewer branding**: the vendored Awesome shell gets a serve-time injected
  `brand-overrides.css` that redefines `--palette-*` brand slots to our ramp (statuses
  untouched) — the report reads as Testorama while staying Allure-true. Task lives in
  `add-reports`; the golden fetch-contract test covers the injected file.
* Plugin UI mounts (iframes) receive the same var definitions via the bridge so plugin
  UIs match without depending on our component stack.

## Logo system

* **Mono mark (`assets/logo_mono.svg`, `fill="currentColor"`)** — default in adaptive
  chrome (headers, drawers); inherits text color, always correct contrast. 1.5rem in
  header contexts; clearspace ≥ 25% of mark height.
* **Color mark (`assets/logo.svg`)** — controlled surfaces only: favicon, social cards,
  login/about, **and the web app's sidebar brand header — the single brand moment of
  the app chrome, at 1.5rem, mono everywhere else in the shell**. **Favicon
  (`assets/favicon.svg`)** self-adapts via in-SVG `prefers-color-scheme` (deep-teal
  stop lifts to spring on dark).

## Color semantics (normative)

Status vocabulary per spec 01: result `status`, test run `verdict` (derived), `lifecycle`,
defect `state`. Status colors only ever mean status — never decorative; brand greens
never mean status. `live` may use `spring` (brand moment, not a status). Charts use the
categorical ramp for non-status series, status hues only for status series.

### Shared status dialect (deliberate) + the four measured deviations

The status palette is the **shared dialect of Allure reports** — we keep it Allure-true
1:1 so a result means the same color here, in the embedded viewer, and in any local
Allure report. Our own identity rides on teal (chrome/interaction) and type, never on
status hue. Measured exceptions, all lightness-only (hue never moves):

* `broken` → reddish salmon (lightness-distinct from failed — the decided v2 override).
* **The filled status grammar (owner round 2026-11-11, fix-status-styles;
  the ink law fix-b2-tokens B2-01, FABLE-DECIDED)**: every count/badge
  capsule is an opaque status fill, both themes — the awesome report's
  grammar ("use the pass color as bg"), total/neutral never takes a
  status fill, clusters read worst-first (failed, broken, passed,
  skipped, unknown). The ink law: the numeral takes whichever ink
  (near-white or dark) clears 4.5:1 on that fill — one mechanical rule,
  gated by `web/tests/statusContrast.spec.ts` (every pair, both themes).
  failed/broken/skipped/unknown bind the NEAREST AA-passing step of
  Allure's own ramps with the tinted near-white `--tor-status-on-fill`
  (measured ≥ 4.5:1; light: red-day-darken-4 [4.64], salmon #a23b38
  [6.27], slate-day-darken-4 [5.30], violet-day-darken-4 [5.03]; dark:
  red-night-darken-6 [5.30], #8f4a44 [6.24], gray-neutral-550 [5.44],
  purple-night-darken-7 [6.32]) — hue never moves. **Passed keeps
  Allure's ORIGINAL green** (the owner's a47085c/cdc1cdf parity call:
  light green-day-darken-2, dark green-night-darken-3) and its numeral
  reads the dark tinted ink `--tor-status-on-fill-dark` `#15201f`
  (7.71:1 light / 7.97:1 dark, where the near-white measured
  2.08/2.01) — Allure's own report prints dark ink (gray-950) on the
  same green, so parity and AA hold together; an AA waiver for white
  numerals on the raw green would have to be written HERE explicitly,
  never implicitly in the css. The quiet presentations stay quiet: the table/tree
  dot+label (TorStatusLabel) and tinted verdict pills read -bg-subtle +
  -text. Status capsules join dots/toggles at pill radius (999). The
  selected tree row = subtle lighter fill + a thin 2px status-colored
  left accent (the row's own status; worst-first for groups).
* Light `text-muted` `#5f6b6a` and light `skipped` text `#55647a`: AA 4.5 nudges (the
  package values measured 4.40/3.97 and 4.46/4.03 on primary/canvas).
* **Dark `text-secondary`/`text-muted` AA lift** (add-dashboard-refactoring §6.1):
  `#aab4b3 → #b8c2c1` and `#7c8887 → #94a09f` — the old muted measured 3.9:1 on overlay
  and 4.3:1 on raised (menus and cards FAILED AA); the lift keeps the teal hue and the
  step ordering (lightness-only change). The synced copy in `internal/reports/assets/brand.css`
  carries the same binding so the embedded viewer's dark text matches.
* **Selection is neutral on dark** (`--tor-row-selected`): a spring-tinted selected row
  on a failed result read "passed-ish" — selection is a UI state, not a verdict. Light
  keeps the teal subtle tint.
* **List activation is ONE style** (fix-defect-list-ux, the owner: "use the same css
  styles for activating something from a list, use same style as when a Test is
  selected"): every list-selected row wears the shared `.tor-row-on` class
  (base.css) — the test-selection law (the report tree's selected row): the package's
  `--color-row-bg-selected` band + a 2px inset left accent in `--tor-row-accent` (the
  row's own status when it has one; the neutral `--color-accent-border` default),
  text unchanged, hover alive through `--color-row-bg-selected-hover`. No surface
  ships a private band/ring variant; `--tor-row-selected` is retired for activations
  (it survives only for non-activation emphasis, e.g. a compare table's base row).
  Cascade law: the shared rules ship as `.tor-row-on.tor-row-on.tor-row-on` (band,
  0,3,0) and `…:hover` (0,4,0) — Vue's scoped `[data-v-…]` attribute adds +1 to
  every consumer rule, so the law must outrank scoped single classes (0,2,0) and
  scoped hovers (0,3,0); a 0,2,0 tie loses (component styles inject after base.css).
* **Dark chart-fills damp to ~75% alpha** (`--tor-seg-failed`/`-broken`): stacked red
  segments on failing rows otherwise form a chroma wall; data recedes, never alarms.

The teal-emphasis pass (add-ui-nav): nav active + empty-state verb links carry the
accent; empty states stay muted copy over the mono watermark with ONE teal action.

**The nav-badge defect exception (fix-defect-icon-system §2c, owner ruling
2026-11-22 "with the same color as in the defect view")**: the Defects rail
badge carries the defect view's OWN lane colors — an open lane chip/dot in
the failed pair, a suggested lane in the unknown pair — the one written
exception to the nav's intent-only badge law. Status is never color-alone
there: the chips hold the lane glyph beside the count, the link's aria-label
carries both meanings, and the mini dots split corners (open top-right,
suggested bottom-right).

## Iconography

**Primary: `allureIcons`** (the ~85-icon set shipped by `@allurereport/web-components`:
line-style UI icons plus tracker/service brand marks). **Fallback: Lucide** for concepts
allureIcons lacks. Rationale: one visual language between app chrome and the embedded
reports — notably the triage-state glyphs (`line-alerts-regressed / -fixed /
-malfunctioned / -new`) map 1:1 to our defect/status-change kinds, and the bundled brand
marks (github, gitlab, bitbucket, jenkins, circleci, azure, drone, playwright) serve the
tracker-adapter UI directly.

Rules: one icon per concept (allureIcons wins when it exists there); never two different
icons for the same concept within a surface; docs site keeps Zensical's theme icons
(theme surface). Vue consumption: import the raw SVGs from the package into a `TorIcon`
wrapper component (tree-shakeable, no Preact runtime needed) — decided in `add-ui-shell`.

### The defect lifecycle grammar (fix-defect-icon-system §2a, normative)

Every defect/suggestion state mark is a CIRCLE with three axes, one job each:

* **Ring = phase**: a *dashed ring* is a candidate (not yet a defect); an
  *outline ring* is active (on someone's plate: New, Open, Fixed and
  verifying); a *filled disc* is settled (closed and sealed). A *broken
  ring* (circle-off) is the candidate's closed form (Dismissed).
* **Inner mark = which state**: plus = newly found; dot = acknowledged,
  held; check = fixed; minus = withdrawn, not a defect.
* **Tone = lane** (the §Color semantics dialect): Suggested violet,
  Open/New red (one lane, one red — New and Open differ by the inner
  mark and the word, never a second red), Fixed-verifying amber,
  Closed: fixed green, Closed: not a defect grey, Dismissed and Muted
  neutral.

Outside the circle family: **triangles are alarms** (events, not states:
`regressed` is the "reopened by a new failure" mark, `malfunctioned`
reserved for the same role); **non-circular glyphs are modifiers** (Muted
rides bell-off on top of a state). No state may use a non-circle glyph;
no circle-family glyph is used outside the defect/suggestion lifecycle —
except Allure's own status-change kinds on REPORT surfaces (the
transitions quick-filters, the new-fails/untriaged chips), which wear
the triage shapes deliberately: report parity, ruled in
fix-defect-icon-system §2a/§2e.

The `defect-*`/`suggestion*` TorIcon names are reserved, as are the
entity names: **`web/src/lib/glyphs.ts` is the glyph vocabulary** —
`ENTITY_GLYPH` (the main menu is canonical; every surface that draws an
entity reads it) and `DEFECT_STATE_GLYPH` (state → icon + tone). No
other file decides an icon for an entity or a defect state; TorIcon.vue
stays the only place a name maps to an SVG source. The stopwatch
(`clock`/`lineTimeClockStopwatch`) means TIME only (history, set-up,
duration, slow) — never an entity, never a state. The five lifecycle
SVG sources are EXCLUSIVE to their lifecycle names — pinned by source,
not name (a stray registry alias may not borrow the Open glyph).
Pinned by
`web/tests/glyphLaw.spec.ts` (menu canonicity, entity-drift walk,
reserved names, the lifecycle-source pin, the stopwatch law,
state-table completeness, and the raw-`allureIcons.*` file-count
ratchet).

## Split separator (one treatment, every resizable split)

`--tor-split-track 6` · `--tor-split-line-w 2` (hover 3) · `--tor-split-line`
`border-strong` (hover `focus-ring`) · `--tor-split-handle` a 12×30 grip chip revealed
on hover/drag/focus. Bounds law: min 240px list / 280px content pane, list pane capped
560px. Source: the `--tor-split-*` block in `web/src/styles/brand.css`. Also (report
UX law): the report's default pane is the OVERVIEW (awesome parity); the bare
run-detail route is retired (redirects to the report).

## Accessibility

WCAG AA on text/status pairs in both schemes · full keyboard flow (arrow-key tables,
enter/edit filters) · visible focus rings (`--color-focus-ring`) · status never conveyed
by color alone (icon or label paired) · reduced-motion respected.

## Style laws (apply to every UI change)

* OKLCH thinking; no `#000`/`#fff`; neutrals tinted toward brand.
* Theme is a decision, not a default: write the scene sentence first (who, where, ambient
  light) — both schemes ship because CI-watching happens in offices and on-call happens
  at night.
* Hierarchy via scale + weight contrast; vary spacing for rhythm; cards only when they
  are the best affordance (never nested); most content needs no container.
* **Bans:** side-stripe accent borders (one licensed exception: the selected-row
  law's 2px status-colored left accent — owner-requested, Allure's own tree parity;
  worn only by the genuinely selected row, never as decoration) · gradient text ·
  glassmorphism-by-default ·
  hero-metric template · identical card grids · modal-as-first-thought.
* Copy: every word earns its place; errors say what happened + what to do next; **no em
  dashes** in UI copy.
* Category-reflex check: if the palette is guessable from "test tool" alone, rework.

## Naming convention

**Testorama** (capital T) when naming the product in prose, headings, titles, tables.
**testorama** (lowercase) in every URL, path, code identifier, command, env var, and file
name — rename tooling must never touch link targets or code spans.

## Voice & docs

Diátaxis structure; imperative, task-oriented headings; runnable snippets; no marketing
filler.

## Process

UI changes require a design pass (impeccable skill, gates followed) + visual verification
(screenshots reviewed by a vision-capable reviewer) before commit — see
`openspec/changes/README.md`.

## Canonical brand assets

`assets/brand/` is the single source of truth (favicon.svg, logo.svg,
logo_mono.svg — the mono/favicon variants self-adapt light/dark via in-SVG
media queries). Consumers (web/public, docs/assets, report brand layer) copy
from there; never edit the copies.
