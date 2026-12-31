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
`web/tests/designSystemLaw.spec.ts` (L1–L25, L37, the filled primary's ring, L38, the one popover engine, and L39, no rule outside a style block: the remedy is the move): the ratchet lists are EMPTY
and stay empty (S7); a new violation fails with no list to land on. The
page anatomy's laws, L26 to L36 (the "Page anatomy" section below), are
gated by the same spec over the migrated views alone, each landing with
its view: one header per page, no hand page-title rule, a filter inside
`TorFilterBar` and one per bar, rows as `TorListRow`, a detail header's
entity id, sections as `TorSection`, one `TorToolbarMore` per header, the
count from the header, one empty state per pane, the status word in its
anatomy's case.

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
  --color-bg-raised: #fcfdfd;  --color-bg-overlay: #fbfefe;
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
  --color-nav-item-text-active: var(--tor-spring-400);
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
| `--color-bg-overlay` (menus, dialogs) | `#fbfefe` | `#212c2c` |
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

**The chart-status fills are scheme-keyed** (improve-dashboards-2
design 4; the owner's word of 2026-12-07 re-opened the 2026-11-22
ruling that chart marks paint the dark entries in both schemes):
`CHART_STATUS_PALETTE` is a `Record<Scheme, StatusPalette>`, each map
tuned as marks and pinned in `web/tests/statusPaletteContrast.spec.ts`
by four laws — L-A, failed against broken at least 2.5:1 and 25 L*
apart in each scheme (lightness is the channel every colour-vision
deficiency keeps; the salmon hue is the second); L-B, failed's contrast
on its card is the highest of the five (the eye lands on failures
first); L-C, every dark fill at least 3:1 on the dark card; L-D, the
owner's 2026-11-22 light values kept by hex for broken, passed,
skipped and unknown — only failed deepens, from the night pink to the
dialect's own deep red. Light: failed `#b50f21`, broken `#e68a80`,
passed `#8ef2a0`, skipped `#c3cbd4`, unknown `#efbcff`. Dark: failed
`#ffaca5`, broken `#ad5b55`, passed `#31bd58`, skipped `#677281`,
unknown `#b367d2`; `unstable` stays `#f59e0b` in both. The per-scheme
`STATUS_PALETTE` (the AA text steps) stays the seam for TEXT consumers;
the report's donut reads the CSS `-chart-fill` tokens (a later wave's
seam).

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
  `--tor-filter-picker-w` 480 (nav `--tor-filter-picker-nav-w` 152 + list; the
  picker fills its card and never reads the viewport, and at 640 and below the nav
  is as wide as its content, capped by its token), picker
  rows `--tor-filter-picker-row-h` 32, picker list `--tor-filter-picker-max-h` 420,
  expand dialog `--tor-filter-dialog-w` 640. Standalone quick-favorite chips are
  `--tor-filter-quick-h` 28 (a 28px target inside a 32px row). A component test
  gates every token type at 24 / the bar at 32 in both themes and inside
  `.tor-type-v1` (the height cannot drift back quietly).
  **Focus costs no height** (simplify-filter-field): an empty field is 32 at rest
  and focused; while the bar wraps, the conditions share the last line with `+`
  and the input, and only conditions make it grow. The focused frame carries the
  one ring (`.tor-ring-framed` on the input). Save and Expand stand only with an
  applied filter; the syntax help is the picker's foot verb "Filter syntax",
  whose height comes out of the list's cap. Under a refused filter the inline
  line stands in the flow, and the edited field with it.
  **Under a coarse pointer** (openspec fix-touch-floors-rest, R7) a field with conditions stands
  7 px above the resting field and 7 below, its lines 20 px apart: 46 at one line, 134 at three,
  without scrolling in the bar layout (the 88 cap and the 28 a line are the fine pointer's); an
  empty field keeps 32, at rest and focused.
  A field holding a group may stand 298 (two fields' height, 14 and five lines of 44) before it scrolls.
* **Milestone geometry** (fix-web-followups design §2): `--tor-milestone-badge-w` 52 is
  the source badge's fixed inline size, border-box — the wider of the words "manual"
  and "source" on both type scales the control renders at (the report's parity
  scale at 11px and the app scale at 12px), plus the badge's former 5px side
  paddings kept as centring slack (the badge is border-box and centred).
  `--tor-milestone-compact-frame` is the compact combobox's FRAME, the control's
  own boxes around the name and never a value measured in the component: two
  1px borders, two `--tor-space-2` paddings, two `--tor-icon-xs` glyphs (the tag
  and the caret), three `--tor-space-1-5` gaps and the badge. The name's floor
  stays the component's own (the report head row's remainder); a spec resolves
  the frame from this registry and holds chip + gaps + id + frame + floor at or
  under the row's 342.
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

## Page anatomy

The page anatomy is the written answer to "the same": four
archetypes, each a fixed set of `ui/` primitives in a fixed order, so
that parity is a checklist on screenshots. The tokens are DESIGN.md's;
the primitives are T2 under `web/src/components/ui/`; which surface is
which archetype is the table at the end.

**List (full page).** `TorPageHeader` (h1 `--tor-text-xl`/600/
`--tor-tracking-tight`; the count "n noun" in `--tor-text-sm`
secondary; the primary action in the accent at the right, then
`TorToolbarMore`; the actions wrap under the title below 1024, except
on Test runs, whose header takes `one-row`: there the title and the
actions share one row and the count stands under both) →
`TorFilterBar` (the search row at `--tor-control-h`,
`--tor-filter-gap`; search →
quick → status; below 1024 the quick row is ONE line on Test runs,
Test cases and Defects: Sort, Group by, then the quick filters,
scrolling sideways, its edges faded only while there is more, a mouse
wheel scrolling it too; Sort leaves under a grouping, and Test cases
has no Sort, its Clear pinned outside the scroller) → the body (a table at 1024 and up, `TorListRow`
two-line rows below 1024; never a sideways-scrolled table; a
virtualized table keeps its window below 1024: the same `useVirtualList`
drives a `<ul>` of two-line rows with the tier's height as its
`estimate`, design 2) → `TorNewItemsPill` (top) and `TorLoadMore`
(bottom). States: `TorSkeleton` in the shape of what comes, under the
head, which stands from the first frame with its count line held
(`counting`; `unread`, empty, after a failed read) and no number before the read; `TorEmptyState` (one per
page; the count line stays and reads "0 noun"), `TorErrorState` where
the rows would stand. Master:
Test runs. Members: Milestones, Projects, Dashboards-manage, the
dashboards landing when a project has no board and no test run (the
zero-row List whose empty state is the create flow, design 9), Storage,
Space. With test runs and no board that landing is not a list: it is the
read-only default board (the "Last test runs" template under
`TorPageHeader` with the fact "default view, not saved", "Save as my
dashboard" the one primary, "New dashboard" the plain verb beside it).
A virtual project (its listing carries no count) keeps the zero-row
List.
Storage's and Space's BODIES are List bodies too (the spec
review's ruling, item 5): Storage's per-project table (`<tr v-for>`
in a card, `StorageView.vue:312`, today with a sticky first column
and a scroll fade) renders as `TorListRow as="tr"` at 1024 and up and
as the two-line form below 1024, its sticky column and fade retired
as for any List table (R-U6 forbids the sideways-scrolled table on
every List); Space's member list (`<li v-for class="member">`,
`SpaceView.vue:228`) renders as `TorListRow`. So L30 and R-U6 hold
for both with no exemption, and lane F migrates them (the files are
already F's). Chosen over "Storage and Space leave the List
membership for the body laws" because an exemption per view is one
more list to keep honest, and the sticky table at 390 is the very
drift R-U6 retires.

**Workspace (split).** Left pane: `TorPaneHeader` level 1 in TWO
rows from 1024 up (the top row: the back link or the Overview verb, the
live dot, ⤢ and ⋮ in `actions`; the title row beneath: the page h1 at
`--tor-text-md`/600 with its count) and ONE wrapping row below it (the
compact rule under this paragraph) → `TorFilterBar` (the Group by
control rides `quick`, Cases' and Defects' alike, and Cases' "Show
hidden" toggle the top row: design 2, unify-defects-runs-anatomy) →
the `TorListRow` tree or list (two-line at every tier, the host's line
form: design 2). `TorSplitDivider`.
Right pane: `TorPaneHeader` level 2 (an h2 at the same rule, never
larger than level 1, never repeating the left pane's title or count)
→ the detail. Below 1024 the right pane is a `TorSheet`; it never
stacks into the list's scroll. In the compare modes the level-1 header
leads the split (the back slot, the title "Compare", the mode switch
as tabs; the base trigger, Swap and the presentation switch in the
actions slot) and the left pane is the mode's rail. Master: the
report's left pane (the parity oracle). Members: Cases, Defects, the
compare modes (history, matrix, defect; the run-pair compare).

**The Workspace's compact head** (openspec unify-defects-runs-anatomy,
Q3): below 1024 a level-1 `TorPaneHeader` is ONE wrapping row, the
List's `TorPageHeader` compact form: the h1 first, then the top row's
parts at its right in their order (the back link or the Overview verb,
the live dot, the actions); a cluster that does not fit beside the
title wraps under it, right-aligned, as the List's actions do, and the
count line renders under that row. No separate icon-only row sits above
the title on a phone. The rule is the primitive's (CSS over one DOM), so
the report, Cases, Defects and the three compare views move together
and no view carries a rule of its own for it; level 2 is unchanged. A
member whose head must read BESIDE the List's may take the List's h1
size through the primitive's `size="xl"` (unify-defects-runs-look,
Q1 (a)) — Defects' pane does; the report's and Cases' heads do not.

**Defects, the member's rulings, THE BOUNDARY** (unify-defects-runs-look,
the owner's ask "defect view and test run look similiar"): every defect
row and every group row wears the List's hairline (`TorListRow`'s
`separated`: 1px `--color-border-subtle`, none on a list's first row nor
on an open group's first row, the reference's rule) and the chapter's air
between rows (a `--tor-space-1` block inset above and below the lines,
one host rule on each row, so a title sits nearer its own id than the next
row's), at every tier and in the report's Defects tab, which mounts the
same rows. The row keeps the owner's line order (the id line first, the
title second), which is the List master's own narrow recipe.

**Defects, the member's rulings** (unify-defects-runs-anatomy; the
Test runs List is the reference wherever both are lawful): the
registry's facts and chips never render under `--tor-text-min`. THE
HEAD (unify-defects-runs-look, Q1 (a), RULED 2026-12-07): the pane's
title reads the LIST's h1 through `TorPaneHeader`'s `size="xl"` —
24px/600 at every tier, one row beside the verbs at 390 — the member
reading its master's size beside it (the report's and Cases' level-1
heads keep the pane's md; the report's Defects tab passes no title at
all). THE BAR (Q8, the fades RULED): three one-line rows at every tier
and pointer — search, quick, chips — each a touch strip (nowrap,
overflow-x, the hidden scrollbar) whose edge fades only WHILE it can
scroll (the owner's law, at every tier: a strip that fits paints none);
the quick row reads Select-all (from 1024 on a fine pointer), Sort,
Group by, Category, Override, no spacer; below 1024 and on a coarse
pointer the select-all lives in the Select mode's bar ("All shown");
a vertical wheel scrolls an overflowing strip sideways and forwards to
the lane's scroller at its end (`useWheelSideways`, the page never
traps). THE GROUP BY CONTROL (Q2): one `TorGroupLevels` on the
registry's OWN dimensions — Status, Category, Test case, nested to
three levels (the URL's `?group_by=` carries the comma-joined grammar;
the report's Defects tab, which passes none, keeps the pick in memory
for its mount; Cases maps its own grammar onto `?view=tree`), a tree
of `TorListRow` treeitems with `aria-level`, rows without a key
attached to their nearest ancestor, never an "Unknown" group. THE
DETAIL'S HISTORY STRIP (design 6): the hit/miss dots carry a visible
lead-in fact off the same timeline — "Last N runs, H with this defect"
("none" at H = 0) — before them, and the header's facts line is
`TorMetaLine` (the separator never leads a wrapped line). The sort trigger is the List's `sortctl` grammar at every tier
and a manual refresh joins the live dot. The Overview is a verb in the
head's `nav`, never a stack: from 1024 it clears the selection and shows
the Overview pane in the list anatomy; below 1024 it opens the Overview
in a `TorSheet` (a number tapped sets its chip and closes the sheet).
The table is offered from 1024 up only: the two-line `TorListRow` list
is the body at every tier, its group rows `TorListRow` treeitems. The
registry walks its pages, sorts once at the landing and says so
("loading N of M"); the empty state reads "No defects match this
filter" with "Clear the filters". The words are one noun, "Defects":
"registry" and "rows" leave every user-facing string (code
identifiers, test ids and storage keys keep `registry`). On a phone a
visible Select verb enters selection mode (never a long press); every
registry control reads `--tor-control-h` and wears `.tor-hit`; the
facts never truncate: they keep their first two, drop whole the
trailing ones they have no room for, and move whole to their own line
when the chips leave no room for that minimum. The detail's sheet
carries no title (its h2 is the one title; the bar is the back and the
pager) and its tabs' tail rides one More menu below 1024; the detail's
Test runs tab wears the List's row.

**Defects, the list simplified** (openspec simplify-defects-list; the
owner's order: "Try to simplify if possible, more modern"). The owner's
rulings stand: the id line first, the coloured Defects badge, the large
title, the three one-line strips. THE CHIP says only what "Suggested"
does not: a plain fingerprint suggestion and an imported Allure category
carry none, so both are two lines; "merge candidate", "verify" and
"scope" stay, because a triager must know when confirming does NOT
create a defect. This gives way M10's chip on every suggestion, made
when a suggestion had no id on its row; the `SUG-` chip, the ring and
the word do that job now, the row's tooltip keeps the full kind and the
detail's first sentence says it. A MIXED SELECTION works by kind: the
total with Clear, a line of suggestions with their count, Confirm and
Dismiss (both named with the number), a line of defects with "Keep only
defects"; no sentence that ends the road. A SELECTION holds only what a
bulk verb can act on, so mutes and dismissed suggestions offer no box.
A REFUSED FILTER has no list: "No list for this filter. It returns when
the filter can be read.", no old rows, no verb but the filter line's
own, and the whole-set counts stay true (a number that was not read is
never 0). CUSTOM PATTERNS stands in the list only when there is one, a
proposal or a switch, or its read failed; at zero the lane's menu opens
it. A DEFECT WITHOUT FAILURES says so once, in one "Failures" section,
and only after every read has answered with none.

**Detail.** `TorDetailHeader` (the back link "‹ <Parent page name>"
(the plural for an entity list: "‹ Test runs", "‹ Test cases"; the
page's own name otherwise: "‹ Run report"); h1 xl, or h2 md when it
sits in a pane; `TorEntityId` with the full id in `title`
(AGENTS.md rule 7); `TorStatusChip` compact inline after the title;
`TorMetaLine`; actions = one primary and `TorToolbarMore`) → tabs
(the count badge after the label) → `TorSection` blocks (sentence-case
heading, count, aside action; a card only where the section is a
unit). Master: case detail, once D6 and D7 are paid. Members: defect
detail (in the registry's right pane), case metrics.

**Board.** The tab strip (`DashboardTabs`) stays mounted above
everything, as any navigation sits above content: a per-board h1
above a persistent strip would duplicate the active tab's label.
Then `TorPageHeader` (the board's name; "Shared with project" as the
meta; "n widgets · updated …" as the count/meta; NOTHING ELSE: the
header carries the title, the meta and the count only, with no
`actions` slot, because the ONE primary Edit stays the strip's (the
delta's scenario "One Edit button, in the strip", the consultant's
"Keep "More" and Edit where it is", task 3.C; the opus review of
record, item 2); NO `TorToolbarMore` of its own: the strip's
active-tab menu covers every verb the title-row menu had) →
`TorFilterBar` (the
`DashboardFilterBar`, which carries the view's `TorFilter`, inside it
as the search row; Group by in the `quick` slot) → the widget grid
(one card frame at `--tor-radius-card`). Master: the board (the
only one). The order of the work is design 6's lane C.

**Settings.** `TorPageHeader` carries the PAGE name ("Settings",
"Preferences"); the scope switch (Settings only: Project, then Global)
sits under it; then the sub-nav and the topic column. Settings' list
holds the sections its scope can change and no other, with no caption
and no group headings: the switch above says which scope
(`simplify-settings-sections`, R2, R8). Preferences' rail keeps its
group labels in the muted caps form, by size and tracking, through its
own `.rail-eyebrow` rule, which F moves onto the licensed
`.tor-eyebrow` (item 3 of the re-review; `.tor-eyebrow` is worn today
by `App.vue` and the styleguide). The TOPIC's heading is a `TorPaneHeader` level 2 (an h2
at `--tor-text-md`/600, the contract design 2 already has): today it
is an h1 xl (`.topic-header h1`, `PreferencesView.vue:130`) or an h2
(`GlobalSettingsSection.vue:120`), visibly above the row-group labels
on settings-1 and settings-2, and a `TorSection` h3 at sm/600 would
flatten it to their size (the spec review, item 5). The ladder on both
pages is then page h1 xl, topic h2 md, section h3 sm. The
SUB-sections inside a topic are `TorSection`: Settings' h3s as they
are, and Preferences' row-group headings (today `h2` at md/600,
`preferences/{Appearance,ConnectionData,Defaults}Section.vue:119`) by
a heading swap only (the element and its rule; the rows keep their
grammar and spacing). The row grammar (label + hint on the left,
control on the right, a rule between rows) is Preferences' and is NOT
re-skinned onto Settings in this change. The save model is ruled, not
deferred: Settings autosaves as Preferences does (the owner's
"Autosave", 2026-12-02), every change persisting at once, with no
pending state and no Save button over a section's standing settings,
while a form opened by an explicit act (Add, Edit, Rename, an upload)
that commits one entity whole keeps its labelled commit.
Master: Preferences for the row grammar, Settings for the header
placement.

| Surface | Archetype |
|---|---|
| Test runs (`testruns`), Milestones, Projects (`dashboard`, `DashboardView.vue`), Dashboards-manage, the dashboards landing with no boards (`dashboards`, `DashboardsLanding.vue`), Storage, Space | List |
| The report (`testrun-report`), Cases (`cases`), Defects (`defects`, `defect-detail`), compare (`testrun-compare`, `compare-mode`, `compare-results`, `compare-entry`) | Workspace |
| Case detail (`case-detail`, full page), defect detail (the registry's right pane), case metrics (`case-metrics`) | Detail |
| The board (`board`), board edit (`board-edit`) | Board |
| Settings (`settings`), Preferences (`preferences`) | Settings |

The report is a Workspace member for its pane head and filter bar
only; its internals keep Allure parity (section 9).

**The rail names its project on a page without one.** The shell acts
on ONE project: the address's, else Settings' `?project=`, else the
last one visited in this browser while the listing still holds
it, else the first listed
(`web/src/lib/shellProject.ts`); the entries, their badges, the `g`
keys and Settings read that answer, and a badge counts that project
only. On a page with no project in its address (Projects, a space,
Storage, Settings, Preferences) the expanded rail shows its name in
one line above the five entries: `--tor-text-min`, muted, 16px high,
cut with an ellipsis, the whole name in its title; text, no control
and no heading, and never a raw id. A project's own page adds no line
(the breadcrumb names it). The collapsed rail and the bottom bar show
none and move nothing: there the list (the rail's) and each entry's
title name the project.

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
  count + pin toggle per row; footer = + New dashboard + Manage). THE
  MORE COUNT IS THE HIDDEN COUNT (improve-dashboards-2 R2.1, the
  owner's word of 2026-12-07): wide it counts the boards behind the
  measured prefix, the active tab counted as shown; narrow counts none
  (every tab scrolls); at compact it counts the chips behind the
  measured chip row. Zero hidden reads "More" with no count, the
  accessible name following the visible text. ONE ENTRY PER BOARD
  (R2.2): a pinned board files under Pinned alone; the Project and
  Personal sections list the UNPINNED boards of each scope. AT 390 ON A
  BOARD (R2.3, amends E2's strip half) the chip strip renders the
  ACTIVE board's chip first (aria-selected, the roving stop, the
  default board's home glyph kept), then the other tabs in strip order
  as far as the row fits beside the More trigger; the rest are the
  count; the h1 stays.
* Context menu vocabulary (right-click or the ⋯ on the active tab):
  Set as my default · Set as project default (maintainers, project
  boards) · Unpin · Duplicate · Publish to project · Make a personal
  copy · Open fullscreen (disabled until slice D) · Copy link.

**Zen and TV** (improve-dashboards-2 design 1; the owner's word Q6,
2026-12-07): in zen (`?zen=1`, the shell's "Exit zen" pill the one
exit — §7.6) the strip renders the TABLIST and nothing else: no cadence,
no fullscreen, no Edit, no active-tab ⋯; the More trigger renders ONLY
while tabs are hidden — it is the tablist's overflow, not a toolbar.
The cadence's effect stays stated by the bar's live dot; changing it is
one Esc away (a wall's URL carries its `refresh=`). The compact sheet
in zen lists boards alone. ON A TV WALL (`zen=1&tv=1`) the shell
renders no strip at all. The zen bar (`BoardBareHeader`) renders no
Exit; where the strip names the active board (zen, not TV, at every
tier) the bar's name yields; on a wall the bar names it. Each of the
two rows reserves the pill's corner above 640: a trailing spacer whose
min-width is the pill's box plus its right inset, read from the pill's
root (`.tor-zen-pill`, the hook TorZenPill's chapter names) by
`components/dashboards/zenPillReserve.ts` — a runtime `:style` binding,
never a token; 0 at 640 and below and with no pill.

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

**Chart forms, grouping levels and the label law** (improve-dashboards,
2026-12-06; the change's design 1, 3 and 4):

* **Forms per family and axis.** A chart widget offers the forms its
  axis makes true (`lib/chartForms.ts`, the one table): a run trend on
  the time axis (verdict trend, quality stack) Stacked bars (default) ·
  Lines · Stacked area · Steps · 100% stacked · Horizontal bars · Table;
  the same widgets under a board grouping Stacked bars · Horizontal
  bars · 100% stacked · Table — never Lines, Steps or Area (categories
  sorted by size draw no trend); a counts bar Bars · Horizontal bars ·
  Donut · Table; a verdict pie Donut · Horizontal bar · Table; a metric
  line Lines · Steps · Bars · Area · Table; a KPI tile none.
* **The switch.** A 24px icon trigger beside the `...` menu (the
  registered `chart-form` glyph — Lucide's combined chart, a package
  glyph owned by no entity and no widget type, one glyph for every form
  — and a chevron, label "Chart form: <form>", its `title` equal to its
  label),
  wherever that menu shows — never the TV board, the single-widget
  surface or the builder. THE FORM TRIGGER IS VISIBLE AT REST AT EVERY
  TIER (improve-dashboards-2 R3.1, Q3): it shares no reveal; the `...`
  menu keeps its own hover and focus-within reveal from 1024 and stays
  always visible below it. The menu is a
  `TorPopover` (`kind="menu"`, roving focus, the current form checked);
  no icon per form. A widget whose form differs from its document's
  wears a muted "your view: <form>" mark.
* **The marks take their own row by tile width** (improve-dashboards-2
  R3.2, deferred 11 closed): a tile is a named container
  (`container-name: widget-tile`); under 480 px of INLINE tile size the
  title row's marks wrapper takes its own row under the title, its
  marks whole; at 480 and up it is `display: contents` and the inline
  shrink budget holds. A container query is not a media breakpoint (L8
  is untouched).
* **What persists where.** The AUTHOR's default is `widget.display.form`
  (Edit, the config panel's Form select). The VIEWER's switch is the
  account preference `chart_forms` (`projectMap`, keyed
  `<boardId>/<widgetId>`, LRU-trimmed under the server's 4 KiB value
  cap, the coldest project's coldest board first), autosaving at once; Reset
  clears one board's forms and SHOWS while any widget of the board
  wears the "your view" mark (not only on a filter deviation).
  Resolution: the preference, else the document, else the family
  default; a form the family does not offer on the current axis falls
  to the default. The preference is READ ONLY WHERE THE FORM TRIGGER
  RENDERS — view mode on a board: the TV board, the single-widget
  surface and the builder show the author's form, else the family
  default, whatever the viewer stored. The URL carries no form.
* **Motion and status.** Bars, lines, area, steps, 100% and the donut
  morph (`UniversalTransition`, stable series ids) at the chart update
  duration (200ms; 0 under reduced motion); under reduced motion the
  chart's hover states (the engine's `stateAnimation`) are instant too
  and the form switch's morph does not run; Table crossfades at
  `--tor-motion-fast`. The line forms give every series a distinct
  symbol (`triangle, diamond, circle, rect, pin`), always shown; status
  hues stay the scheme's chart status palette and non-status series the
  categorical palette; the table prints the status word, never color
  alone. A pie's legend, and a grouped counts bar's, is one bounded row
  (a two-ring donut lists its bands; the tooltip names each leaf under
  its band, and each segment of a grouped bar its series), shown unless
  the tile budget or the author's Display setting hides it, the tooltip
  naming every series.
* **Grouping in levels.** The Group by control is `TorGroupLevels`: up
  to three level chips joined by a muted `›` (`--tor-filter-token-h` 24,
  radius 6), each chip a token with two SIBLING buttons (the pick in
  mono, an `x` "Remove level"), each re-picking its level through the
  picker (a chip's picker offers dimensions only; the `+` alone carries
  the gallery and the star, and is always rendered — at three levels it
  is "Grouping gallery", the gallery's door); Alt+Left/Right moves a
  focused chip; no drag. Starred groupings are quick chips after the
  levels (`--tor-filter-quick-h` 28, at most three by position then
  name, the active one pressed) from 1024 up; below 1024 the gallery
  only. The gallery's Recent section lists the last five distinct
  groupings applied in the project (the account preference
  `grouping_recent`). The pick, remove and add buttons wear `.tor-hit`
  (the 44px coarse floor); on a coarse pointer the add trigger stands 44
  wide. The control sits in its `TorFilterBar` quick
  slot on both surfaces (the board's filter bar and the Test runs list:
  the filters stay one row, the grouping is the quick row's tenant). The
  URL stays `?group_by=a,b,c`. Level 1 is the category axis; level 2
  splits a counts bar into stacked series and a grouped pie into an
  outer ring — categorical hues, save that a `verdict` level's values
  are statuses and wear the scheme's chart-status law through
  `groupValueStatus`, `no-results` the unknown hue (the improve-dashboards-2
  ruling of 2026-12-08). THE LABEL LAW (improve-stacked-bars-axis-mark,
  2026-12-08): a `verdict` level's LABEL wears its status mark in every
  form that labels it — the house's 8px status dot before the word on
  the counts bar's axis labels (flat and under levels), the nested
  axis's band words and leaf labels (beside the verdict's own part in a
  joined leaf, leading the label where the neighbour law stripped that
  part) and the compact table's second line. The dot is the status
  TEXT token of the scheme (`--color-status-<word>-text`, unstable
  `--tor-status-unstable-text`), never a chart fill (the fills are
  tuned as areas: on the light card passed's fill measures 1.28:1);
  `no-results` wears the house's hollow muted ring. The pieces keep
  their colors (the stacked bars' series under a verdict level 1 stay
  the categorical ramp; a pie's legend swatch stays its slice's fill and
  carries no second mark), the no value group's label wears no mark,
  and the text stays the bare word: the dot is a drawn shape, never a
  glyph, riding inside its label's slot. The status-stacked widgets take a
  TWO-TIER category axis — a second category axis names each level-1
  band at its centre, the level-2 (and joined level-3) labels inside
  their band, the bands in level 1's order, a 1px
  `--color-border-subtle` rule between bands. The bucket limit counts
  bands, each carried whole. A board may declare its own `groupBy` (the
  author's default, set in the builder's settings through the same
  chips; the URL wins; removing the last level of a board that declares
  one is an explicit clear, an empty `group_by`; Reset returns to it).
  The section landing keeps every query key and the hash. THE NO VALUE
  GROUP: a run without a value at a property or label level (a missing
  and a stored empty value alike) is never dropped; it joins ONE group on
  the reserved key, the empty string, that reads "no value" in
  `--color-text-muted`, sorts LAST under its parent (a parent still ranks
  by its largest leaf), and whose own mark (a flat bar's point, a pie
  slice, a ring band) is the muted neutral, never a scheme-keyed fill; a
  stacked-status form keeps its status hues and carries the group
  through the muted label; the label is always present, so
  membership is never colour alone. A value that LITERALLY reads
  "no value" is not that group: every widget keys its buckets, series,
  slices and legend entries by the RAW key, never by the printed label,
  so the genuine one keeps its own column, series or slice (unmuted, in
  its hue, with its own count) beside the reserved group's muted one
  (fix-counts-bar-raw-key). Builtin column levels never gain it
  (an empty `external_ref` only takes the same last-and-muted look).
  Allure's tree has no such group (it is per-test), so the muted last
  group is a recorded ruling of this product, not drift.
* **The Test runs list nests and tells whole truths.** Under two or
  three levels the list renders one collapsible header per level (each
  deeper one indented one `--tor-space-4` step) with the reconciled
  counts and rate of the runs beneath; a leaf's rows are fetched with
  every ancestor predicate beside the active filter. An expanded group
  renders its first 10 rows, then "Show n more" (n the group's count
  minus the rows shown: a press reveals loaded rows first and walks on
  when they run out); a collapsed group's header prefetches its rows
  after a 120ms pointer dwell and at once on focus, one request in
  flight at a time. The list asks for whole groups: `top` is sent only
  when the URL carries it, so a header's count and the count line equal
  the rows a complete walk reaches. A header's total pills stay on one
  line from 1024 up (the RUN TOTALS column sizes to them); below 1024
  the two-line row carries them on their own line. Long labels (a
  header's value, a row's secondary title) are cut after a whole word,
  the full text in the `title`.
* **The compact law reaches the board.** The renderer reads the viewport
  tier once at setup and hands it to every builder through the context:
  at 640px and below a board chart's category labels never rotate,
  whatever the display mode, sampled and truncated at the measured slot.
* **Labels tell neighbours apart.** When the run titles of a trend's
  axis share a longest common prefix longer than 12 characters, the
  Auto label is the text after it, a common suffix dropped too, both
  cuts at word boundaries ("Synthetic scale fixture (4000 results), run
  1/10 (series daily)" reads "run 1/10"); a one-token prefix (run
  references, no space) cuts at its last `-`, `_`, `/` or `:` instead;
  a cut that would empty a label keeps the titles. THE OUTLIER GUARD
  (improve-dashboards-2 R5, Q7): when the whole set's common prefix is
  12 characters or less, ONE unlike title may be set aside — the one
  whose removal leaves the longest prefix on the rest, when that
  exceeds 12 and the rest are two or more; it keeps its whole
  title (truncated at the slot, whole in the tooltip) while the rest strip as today;
  two outliers keep every title. A grouped axis runs it within each
  level-1 band. The full title rides the axis tooltip and
  the run-link strip; an explicit author mode still wins.
* **The KPI's as-of line** reads the relative time in the house
  grammar and names its scope — "Latest run · 10h ago" (every KPI
  metric is the latest run's), the absolute time (`absTime`, "Dec 03,
  2026, 09:10 PM") in its `title`; the count prints through
  `toLocaleString()` ("4,000"). With no run behind the value the line
  is empty and carries no title. (improve-dashboards-2 R7.1 reverses
  improve-dashboards' R4.3 — five identical absolute stamps on one
  board are noise, and the house grammar is the relative one.)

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
  dot+label (TorStatusLabel) reads its -text role on the page, with no
  fill. Status capsules join dots/toggles at pill radius (999). The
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
One exception: the unknown-address page may show two ways out, the projects and the
last project.

**The nav-badge defect exception (fix-defect-icon-system §2c, owner ruling
2026-11-22 "with the same color as in the defect view")**: the Defects rail
badge carries the defect view's OWN lane colors — an open lane chip/dot in
the failed pair, a suggested lane in the unknown pair — the one written
exception to the nav's intent-only badge law. Status is never color-alone
there: the chips hold the lane glyph beside the count, the link's aria-label
carries both meanings, and the mini dots split corners (open top-right,
suggested bottom-right).

## Control looks (normative)

A reader tells a live control from a dead one by its fill and its edge (openspec
refine-control-look). The shared rules stand in `web/src/styles/brand.css`; a
component sheet gets the looks by painting `--color-control-bg` or `--tor-chip-bg`,
and needs no off rule of its own: the shared ones outrank a sheet's `:disabled`.

| Look | Who | Fill and edge | Ink |
|---|---|---|---|
| Live | a neutral control that paints a box | `--color-bg-raised`, `--color-border-default` (or the quieter or dashed border its class sets) | as its class sets |
| Off, solid | a disabled control with a box, a disabled primary button included | `--color-control-bg`, border transparent | `--color-text-secondary`, no opacity |
| Off, dimmed | a disabled tab, menu item, icon button, count chip or bare Cancel or Edit verb | no box added | `--color-text-secondary` at opacity 0.75, its parts too |
| Off, chosen | a disabled control that is pressed or checked | its chosen fill and border stay | `--color-text-secondary`, no opacity |

- Floors: live and solid ink at 4.5:1 or more on every surface, both themes; dimmed
  ink at 3:1 or more; a select's chevron at 3:1 or more.
- Grey (`--color-control-bg`) is never the resting fill of a live control. It keeps
  four other meanings: pressed or selected (the accent fills), the trough of a
  segmented control, a static chip (`Group by: None`), and the pointer's hover wash.
- A count or badge inside a live control keeps the grey capsule.
- A new disabled control with no box joins the dimmed list in `brand.css`; left off
  it, it reads as a grey box, louder than needed and never mistaken for live.
- Native `button`, `input`, `select` and `textarea` inherit font and ink
  (`base.css`). Naive's select follows through `App.vue`'s overrides.
- Outside these looks: native checkboxes and radios, the read-only text form of
  `TorInput` and the detector editor, `aria-disabled` elements, and a field, chip or
  card whose own sheet paints a page surface.

## Iconography

**Primary: `allureIcons`** (the ~85-icon set shipped by `@allurereport/web-components`:
line-style UI icons plus tracker/service brand marks). **Fallback: Lucide** for concepts
allureIcons lacks. Rationale: one visual language between app chrome and the embedded
reports — notably the triage-state glyphs (`line-alerts-regressed / -fixed /
-malfunctioned / -new`) map 1:1 to our defect/status-change kinds, and the bundled brand
marks (github, gitlab, bitbucket, jenkins, circleci, azure, drone, playwright) serve the
tracker-adapter UI directly.

Rules: one icon per concept (Allure wins when it exists there); never two different
icons for the same concept within a surface; docs site keeps Zensical's theme icons
(theme surface). Vue consumption: every glyph renders through the `TorIcon` component —
the registry that maps a concept name to one of the two sources; `ui/TorIcon.vue` is the
only importer of either package. The icon laws and the per-concept source table follow.

### The icon laws (fix-icon-consistency, normative)

> One path (TorIcon), one stroke (1.5px non-scaling, full opacity; muted is a color
> token), one ladder (12/14/16/20/24), one glyph per concept; Allure wins where it has
> the concept and the surface is report-shaped or the concept is Allure's; Lucide
> carries the rest; a pair is one source unless measured equal (chevron-left, recorded).

The owner's question that produced them (2026-11-26, verbatim): "How do the icon
work? I think style is not always consistent? Do u have custom icons?" The opus icon
audit's answer (`openspec/changes/fix-icon-consistency/AUDIT.md`): there are no
custom-drawn icons — every glyph is Allure's or Lucide's (the five raw `<svg>` sites
are charts or language marks). The inconsistency was real, and its cause was not the
two-source seam: twelve Allure glyphs ignored the stroke rule (six of them
part-transparent) and read greyed-out beside their neighbours; about 128 direct
`allureIcons.*` references bypassed the registry (three surfaces drew cut off); one
concept wore two glyphs in six places; nine sizes had no scale.

* **One path.** Every glyph renders through `TorIcon`. The icon packages are imported
  in `ui/TorIcon.vue` alone — no `allureIcons.*`, no `lucide-vue-next`, no raw icon
  id, no `SvgIcon` anywhere else. Allure's own *components* that take an icon id
  (`IconButton`, `ArrowButton`) stay where they are (allure-parity rule 2) and receive
  the registry's export `torAllureId(name)`. Law **L24**.
* **One stroke.** Every line glyph draws a 1.5px non-scaling stroke at full opacity.
  The Lucide branch passes `absolute-stroke-width`; the Allure branch carries one
  scoped rule (`.tor-icon-allure-line`) forcing `vector-effect: non-scaling-stroke;
  stroke-width: 1.5; stroke-opacity: 1` on the drawn shapes — the vendored set is not
  uniform (the file, the folder, the bar-chart square and maximize/minimize ship no
  non-scaling stroke; four bake `.7` opacity and the alert ring `.56`; help, info,
  minus and x-circle ship no stroke-width at all). Five FILLED marks are exempt by
  name (`ALLURE_FILL`: `grip`, `defect-closed`, `defect-invalid`, `github`, `gitlab`).
  A muted look is a color decision (`--color-icon-muted`), never an SVG property.
  Rendered pin: every Allure glyph, `torIconRegistry.spec.ts`.
* **One ladder.** The `size` prop is typed to the union 12 | 14 | 16 | 20 | 24 — an
  off-ladder size is a compile error at the call site; the glyph is sized THROUGH the
  token, so one rung moves every glyph on it. Law **L25** names the site at the gate
  as well.

  | Rung | Token | Size | For |
  |---|---|---|---|
  | xs | `--tor-icon-xs` | 12px | inline beside 12px text · chips · tab strips · tree markers · expand carets |
  | s | `--tor-icon-s` | 14px | table rows · sort headers · toolbar buttons · menu items |
  | m | `--tor-icon-m` | 16px | controls · section headers — the default |
  | l | `--tor-icon-l` | 20px | the rail · prominent actions |
  | xl | `--tor-icon-xl` | 24px | empty states only |

* **One glyph per concept.** The audit's rulings: `download` is Allure's cloud (the
  chrome's Lucide tray arrow was the double); the eye pair `eye` / `eye-off` is Lucide
  as a unit, with `report-eye` keeping Allure's eye on report surfaces; `maximize` →
  `fullscreen` (it had no registry entry and drew the missing-glyph dot in two
  compare headers); an info toast wears `info`, never `help`; the skipped match state
  wears `minus-bare` (the circled minus is the lifecycle's circle family); a case
  revision wears `history` (`refresh` stays the reload action and the retry marker);
  the run report's transition filter wears Allure's status-change marks under the
  named `status-*` aliases — the explicit exception in glyphLaw 8's allowlist. The one
  cross-source family is the chevrons: Allure ships no left chevron, and
  `chevron-left` measures equal to its right/down/up (1.5px, round caps) — recorded,
  not drift.
* **Pinned by** `web/tests/designSystemLaw.spec.ts` (L24 one icon path, L25 names
  resolve and sizes sit on the ladder — both empty from day one),
  `web/tests/torIconRegistry.spec.ts` (the registry's two sides, the ladder type, the
  stroke law rendered for every glyph), `web/tests/glyphLaw.spec.ts` (the
  raw-`allureIcons.*` ratchet closed at 0; the lifecycle-source allowlist).

### The icon source table

Concept → registry name → source (**A** Allure's set · **L** Lucide · **A · fill** a
filled mark, outside the stroke rule) → why. Four reasons: **parity** — Allure has the
concept, or the surface is report-shaped (the parity oracle); **absent** — no Allure
glyph (verified against the pinned 3.22.1 set); **pair** — a pair that flips on click
is one source; **measured** — the one cross-source family, measured equal. The
always-current, rendered sheet is `/_styleguide` → TorIcon (it reads the registry
itself); a name added to `TorIcon.vue` joins this table in the same change.

| Concept | Name | Source | Why |
|---|---|---|---|
| list | `list` | A | parity — list-shaped tabs and sections (Tests, Summary, Activity) |
| check | `check` | A | parity — the concept is Allure’s |
| minus | `minus` | A | parity — the concept is Allure’s |
| file | `file` | A | parity — the result entity, the text attachment kind, the run-globals file rows |
| settings | `settings` | A | parity — the concept is Allure’s |
| sun | `sun` | A | parity — the concept is Allure’s |
| moon | `moon` | A | parity — the concept is Allure’s |
| monitor | `monitor` | A | parity — the concept is Allure’s |
| search | `search` | A | parity — the concept is Allure’s |
| x | `x` | A | parity — the concept is Allure’s |
| chevron down | `chevron-down` | A | parity — folds, pagers, the severity "minor" mark |
| chevron right | `chevron-right` | A | parity — the concept is Allure’s |
| chevron up | `chevron-up` | A | parity — pagers, folds, the severity "critical" mark |
| external | `external` | A | parity — the concept is Allure’s |
| back | `back` | A | parity — the concept is Allure’s |
| refresh | `refresh` | A | parity — the reload action; the retry marker |
| alert | `alert` | A | parity — toasts, the Failures quick filter, error notes |
| regressed | `regressed` | A | parity — the DEFECT header's own regression marker (a triangle: an alarm, not a state) |
| help | `help` | A | parity — the help affordance (never an info toast: that is `info`) |
| report eye | `report-eye` | A | parity — Allure's eye on REPORT surfaces (the settings toggle wears Lucide's pair) |
| image | `image` | A | parity — the concept is Allure’s |
| projects | `projects` | A | parity — the Projects entity (the folder) |
| charts | `charts` | A | parity — the Dashboards entity (the bar-chart square) |
| sort | `sort` | A | parity — the sort affordance; the compare swap (rotated) |
| sort up | `sort-up` | A | parity — the ascending sort caret |
| sort down | `sort-down` | A | parity — the descending sort caret |
| fullscreen | `fullscreen` | A | parity — the concept is Allure’s |
| exit fullscreen | `exit-fullscreen` | A | parity — the concept is Allure’s |
| grip | `grip` | A · fill | parity — drag handles (a filled mark: outside the stroke rule) |
| copy | `copy` | A | parity — the concept is Allure’s |
| home | `home` | A | parity — the concept is Allure’s |
| clock | `clock` | A | parity — TIME only (history, set-up, duration, slow) — never an entity, never a state |
| key | `key` | A | parity — the concept is Allure’s |
| info | `info` | A | parity — info toasts, the Meta tab |
| link | `link` | A | parity — the concept is Allure’s |
| download | `download` | A | parity — Allure's download cloud is the report's (the Lucide tray arrow was the double) |
| github | `github` | A · fill | parity — the tracker brand mark (a filled mark: outside the stroke rule) |
| gitlab | `gitlab` | A · fill | parity — the tracker brand mark (a filled mark: outside the stroke rule) |
| defect new | `defect-new` | A | parity — the lifecycle circle grammar is Allure’s own triage set |
| defect open | `defect-open` | A | parity — the lifecycle circle grammar is Allure’s own triage set |
| defect fixed | `defect-fixed` | A | parity — the lifecycle circle grammar is Allure’s own triage set |
| defect closed | `defect-closed` | A · fill | parity — the lifecycle circle grammar is Allure’s own triage set (a filled disc) |
| defect invalid | `defect-invalid` | A · fill | parity — the lifecycle circle grammar is Allure’s own triage set (a filled disc) |
| bug | `bug` | A | parity — the owner's 2026-11-22 ruling: the Defects entity is Allure's own bug |
| flaky | `flaky` | A | parity — Allure's flaky mark (the tree marker, the runs list, the counters) |
| attachment | `attachment` | A | parity — the report’s attachment surfaces |
| code square | `code-square` | A | parity — the source/rendered toggle on attachment chips; the no-steps empty state |
| play circle | `play-circle` | A | parity — the Test body stage mark; the video attachment kind |
| x circle | `x-circle` | A | parity — the missed/pruned attachment kind |
| equal | `equal` | A | parity — the severity "normal" mark (TrSeverity) |
| timeline | `timeline` | A | parity — the Activity tab (the case, the defect) |
| flag | `flag` | A | parity — the Tear down stage mark |
| corner down right | `corner-down-right` | A | parity — the nested-steps count on a step row |
| columns | `columns` | A | parity — the history columns picker; the parity view’s column toggle |
| layout top | `layout-top` | A | parity — the parity view’s navigation-on layout |
| chevron up double | `chevron-up-double` | A | parity — the severity "blocker" mark (the double brackets the single) |
| chevron down double | `chevron-down-double` | A | parity — the severity "trivial" mark (the double brackets the single) |
| status new | `status-new` | A | parity — the run report’s transition filter; shares lineAlertsNew with `defect-new` (glyphLaw 8 allowlist) |
| status fixed | `status-fixed` | A | parity — the run report’s transition filter; shares lineAlertsFixed with `defect-fixed` (glyphLaw 8 allowlist) |
| status regressed | `status-regressed` | A | parity — the run report’s transition filter (Allure’s status-change mark) |
| status malfunctioned | `status-malfunctioned` | A | parity — the run report’s transition filter (Allure’s status-change mark) |
| radio | `radio` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| shield | `shield` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| save | `save` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| star | `star` | L | pair — a pair that flips on click is one source |
| star off | `star-off` | L | pair — a pair that flips on click is one source |
| trash | `trash` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| pencil | `pencil` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| pause | `pause` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| play | `play` | L | absent — the Test runs entity |
| layers | `layers` | L | absent — the Test cases entity |
| plus | `plus` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| more | `more` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| chevron left | `chevron-left` | L | measured — Allure ships no left chevron; one family with the Allure right/down/up |
| tag | `tag` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| plug | `plug` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| grid | `grid` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| rows | `rows` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| ungroup | `ungroup` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| database | `database` | L | absent — the Storage entity |
| users | `users` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| user | `user` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| pin | `pin` | L | pair — a pair that flips on click is one source |
| pin off | `pin-off` | L | pair — a pair that flips on click is one source |
| lock | `lock` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| bookmark | `bookmark` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| filter | `filter` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| pie | `pie` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| activity | `activity` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| chevrons left | `chevrons-left` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| chevrons right | `chevrons-right` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| bell off | `bell-off` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| eye | `eye` | L | pair — Lucide's eye beside its own `eye-off`; the settings toggle flips on click |
| eye off | `eye-off` | L | pair — a pair that flips on click is one source |
| gauge | `gauge` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| terminal | `terminal` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| text wrap | `text-wrap` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| milestone | `milestone` | L | absent — no milestone/signpost concept (only the flag, which is the marker) |
| compare | `compare` | L | absent — no compare concept (switch-vertical is the SORT concept) |
| matrix grid | `matrix-grid` | L | absent — the Matrix tab needs its own glyph (switch-vertical is the SORT concept) |
| boxes | `boxes` | L | absent — the Spaces entity (the folder is the PROJECTS concept) |
| clipboard check | `clipboard-check` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| git branch | `git-branch` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| git pr | `git-pr` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| file text | `file-text` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| code | `code` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| message square | `message-square` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| package | `package` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| rocket | `rocket` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| book open | `book-open` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| list checks | `list-checks` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| flask | `flask` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| compass | `compass` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| hash | `hash` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| paperclip | `paperclip` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| wrench | `wrench` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| zap | `zap` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| sitemap | `sitemap` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| target | `target` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| circle dot | `circle-dot` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| video | `video` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| camera | `camera` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| ruler | `ruler` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| beaker | `beaker` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| bold | `bold` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| italic | `italic` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| strikethrough | `strikethrough` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| quote | `quote` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| reply | `reply` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| split | `split` | L | absent — no Allure glyph (checked against the 3.22.1 set) |
| suggestion | `suggestion` | L | absent — no dashed ring in the Allure set (the candidate ring) |
| suggestion dismissed | `suggestion-dismissed` | L | absent — no broken ring in the Allure set (the dismissed candidate) |
| total | `total` | L | absent — no sum glyph; deliberately not a circle (the circle family is for states) |
| history | `history` | L | absent — a case REVISION is not a retry (`refresh` is the reload action and the retry marker) |
| minus bare | `minus-bare` | L | absent — the bare "skipped" match-state mark; the circled minus is the lifecycle circle family |
| chart form | `chart-form` | L | absent — no chart-form glyph in Allure's set (checked against the pinned 3.22.1 set); the dashboards' form switch, one glyph for every form (fix-dashboards-band-row, ruling G) |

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
reserved names, the lifecycle-source pin with its explicit report-alias
allowlist, the stopwatch law, state-table completeness, and the
raw-`allureIcons.*` ratchet — closed at 0 since fix-icon-consistency:
design-system law L24 fails the first new reference with the site named).

## Split separator (one treatment, every resizable split)

`--tor-split-track 6` · `--tor-split-line-w 2` (hover 3) · `--tor-split-line`
`border-strong` (hover `focus-ring`) · `--tor-split-handle` a 12×30 grip chip revealed
on hover/drag/focus. Bounds law: min 240px list / 280px content pane, list pane capped
560px. Source: the `--tor-split-*` block in `web/src/styles/brand.css`. Also (report
UX law): the report's default pane is the OVERVIEW (awesome parity); the bare
run-detail route is retired (redirects to the report). RECORDED DIFFERENCE FROM
ALLURE (openspec improve-run-view): a failed run names its failed and broken tests
first ("Needs attention"; in the Tests tab below 1024), because "what failed" is the
question a failed run is opened with; the default sort stays run order.

## Performance budgets

The budgets are requirements, not tokens: the script a view's first
visit asks for, the answer to an input, a scroll's dropped frames and
the largest paint are stated in the `web-ui-shell` capability
("A measured view's first load has a script budget" and the
requirements beside it). Where each is counted or timed:
`docs-site/docs/developers/test-strategy.md`. A change that needs more
says so as a ruling with its measured number; a budget is never raised
to make a red cell pass.

**The live dot's ring** (`.tor-live-dot::after`) is a disc behind the dot
that grows from 8 to 18 px and fades, by `transform` and `opacity` alone:
the shadow it replaces repainted the page every frame while a test run was
live. Reduced motion draws no ring.

## Accessibility

WCAG AA on text/status pairs in both schemes · full keyboard flow (arrow-key tables,
enter/edit filters) · visible focus rings (`--color-focus-ring`) · status never conveyed
by color alone (icon or label paired) · reduced-motion respected.

**Test runs, Test cases and Defects are each one Tab stop**, flat, grouped or as a tree,
a test run report's Defects tab included. Tab enters at the row last focused, else at the
first, and the next Tab leaves the list; up and down walk the rows and group heads, Home
and End reach the ends; on a group's head right opens it and left closes it. A row's other
controls are stops on the current row alone; on the Defects page `x` selects from the row,
so its checkbox is no stop there.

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
