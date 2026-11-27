# RULINGS — the audit's design rulings (task 7)

The UX designer's pass over `fix-candidates.md` (S-C1 … S-C8) and the
sweep's FINDINGS.md (`.review/screens/smoke-9255f74c/`), plus a live pass
on the demo (127.0.0.1:8670, 2026-11-24, both themes, 390 / 1440).
Skills loaded: lane-designer, testorama-design, impeccable.

Each record has the finding id, the verdict (**keep / change / defer**),
the why, and the DESIGN.md / PRODUCT.md section it relies on. Under the
proposal's §5 rule:

- **change** becomes a spec'd fix change (values and pins below are the
  spec content for the zai round),
- **defer** carries as BLOCKED with the wording,
- **ESCALATE** marks a ruling that moves product truth (behavior,
  information architecture, vocabulary). Those wait for the owner.

Evidence: `.review/screens/rulings-task7/` holds the live probes. The
contrast numbers below come from axe-core 4.x run on the live demo at
1440 in both themes (`/tmp/claude-probe/contrast.mjs`, scratch, not
committed), plus composites computed from the bound tokens.

---

## R0 — the root cause behind S-C3 (one diagnosis, one law, one token nudge)

**Diagnosis (measured).** Every one of our own contrast failures except
#7 has the same cause. `--color-text-muted` (light `#5f6b6a`, dark
`#94a09f`) is drawn on a **fill**: `--color-control-bg`, its `-hover`, or
`--color-nav-item-bg-active`, composited over a surface. These are the
measured composites:

| surface + fill | light: muted / secondary | dark: muted / secondary |
|---|---|---|
| canvas + control | 3.99 / 5.95 | 4.80 / 7.10 |
| canvas + control-hover | 3.69 / 5.50 | 4.12 / 6.10 |
| primary + control | 4.40 / 6.56 | 4.41 / 6.53 |
| raised + control | 4.60 / 6.84 | 3.95 / 5.85 |
| overlay + control-hover | 4.33 / 6.45 | **3.10** / 4.59 |
| overlay + nav-active | 4.46 / 6.65 | 4.08 / 6.04 |

`--color-text-secondary` passes AA on **every** fill composite in both
themes (lowest is 4.59). Muted does not.

**Rejected alternative: retuning muted until it passes on the worst
fill.** To clear 4.5:1 on the worst composites, muted would have to land
at a 1.01:1 (dark) to 1.28:1 (light) ratio against secondary. The three
text tiers would collapse into two. The hierarchy is the point of having
the tier, so that route is off the table.

**Ruling R0-a: THE MUTED-ON-FILL LAW (change; new STYLEGUIDE law, gated).**
`--color-text-muted` is licensed **only on the four-step surface ramp**
(canvas, primary, raised, overlay). Text on any fill steps up to
`--color-text-secondary`. That covers `--color-control-bg*`,
`--color-accent-bg-subtle`, `--color-nav-item-bg-active` and status
`-bg-subtle`. Quietness on a fill comes from weight (400 against the
label's 500) and size, never from muted.

- Basis: DESIGN.md §Accessibility ("WCAG AA on text/status pairs in both
  schemes"), §Semantic vars (the surface ramp is the elevation system;
  fills are control states, not surfaces), §Style laws ("Hierarchy via
  scale + weight contrast").
- Pin: a vitest law in `designSystemLaw.spec.ts`. A scoped rule whose
  `background` is a fill token and whose own `color` (or a child's color
  in the same rule block) is `--color-text-muted` fails. Seed the list
  empty, landing together with the fix.

**Ruling R0-b: THE TEXT-OPACITY BAN (change; same law file).** No
`opacity < 1` on text to make it quieter. The `.f em { opacity: 0.7 }`
in NotificationsSection.vue:446 and MilestoneSourcesCard.vue:884 is the
pattern: it silently multiplies a passing pair into a failing one.
Quieter text picks a lower **token** instead. Opacity stays legal for
disabled states (WCAG-exempt) and for motion.

- Basis: DESIGN.md §Accessibility; impeccable color law (tokens, never
  ad-hoc alpha on text).

**Ruling R0-c: THE MUTED NUDGE (change; brand.css + DESIGN.md table).**
`--color-text-muted` moves one small step: light `#5f6b6a` → **`#596463`**,
dark `#94a09f` → **`#a2afae`** (the same hue, RGB-scaled). This alone
clears the **vendored viewer's** tree row (S-C3 #1), because brand.css is
injected into the viewer. On the viewer's fill (primary + control) the
pair goes from 4.40 → 4.87 (light) and 4.41 → 5.24 (dark), and from 4.51
to 4.54 on the hover step. The hierarchy survives: muted against
secondary stays at 1.34 (light) and 1.24 (dark). Every muted-on-surface
pair gets slightly stronger and none gets weaker.

- Basis: DESIGN.md §Palette ("Our brand is a thin override at the
  semantic seam … also injected into the embedded viewer shell"), so the
  viewer fix rides our own seam and never touches vendored markup or
  hashed class names. The DESIGN.md semantic-vars table row updates in
  the same change.
- Pin: extend the unit contrast pins (the "dark-theme contrast pairs"
  the proposal names) with muted on all four surfaces plus muted on
  primary + control, in both themes, ≥ 4.5.

---

## S-C3 — the contrast debt, per item

All ratios were measured live at 1440 and need 4.5:1 (normal text).

| # | element | measured | verdict | fix (under R0) |
|---|---|---|---|---|
| 1 | vendored viewer `item-info-time` (report-compare, both themes) | 4.40 L / 4.41 D on the row fill | **change (ours, not upstream)** | R0-c's muted nudge through the injected brand.css. The probe proved the color is OUR `--color-text-muted` on Allure's control fill, so it is our seam and needs no upstream ask. The same viewer's 2× unnamed layout toggles (button-name) and the bare shell's unlabeled run-picker input are **defer → upstream** for the toggles (vendored markup; carry BLOCKED: "the vendored viewer's unnamed layout toggles — upstream allure3 issue, never patched in the vendor copy") and **change** for the run-picker (`aria-label` on our shell's input; ours). The proof needs the allure-parity pair (ours vs vendored) for the tree row. |
| 2 | `.pvt-c-dur` (compare matrix) | dark 4.07 on `#353e3e` | **change** | R0-a: secondary in the filled cells. Same zone: `.pvt-base` (dark, spring-500 on spring tint, 4.20) is fixed by R0-d below. |
| 3 | `.badge` "built in" (settings links) | 4.42 L / 4.38 D | **change** | R0-a: secondary. The badge is a chip on a fill. |
| 4 | `.bt-label` + `.bt-meta` (compare BaseTrigger, dark) | 3.95 | **change** | R0-a: label → secondary 500, meta → secondary 400 (the weight carries the step). |
| 5 | `.tgp-value.none` (group-by picker "nothing") | 4.00 L | **change** | R0-a: secondary. "Unset" already reads from the word plus the mono face. Zone: S6b. |
| 6 | `.addrow-lbl` (settings variables) | 4.00 L | **change** | R0-a: secondary. |
| 7 | `pref-reset`, `pref-reset-layout` | 3.93 L / **2.37 D** | **change, highest priority (a real bug, not a tuning)** | The style reads `var(--color-status-failed, #c0392b)`, but **`--color-status-failed` is not defined**, so the raw fallback hex renders in both themes. Bind `--color-intent-danger-text` (6.42 L / 7.18 D on the same fill). The same bug is in ConnectionDataSection.vue:285 and :323 and ProfilePasswordSection.vue:201. **New pin:** no `var(--token, #hex)` fallback outside `styles/` (a fallback hex hides an unbound token); it joins the L-law file and ratchets empty. |
| 8 | `.mode-hint` (settings project general) | 4.00–4.07 L | **change** | R0-a: secondary. The mode cards are control fills. |
| 9 | `data-mode="occurrence"`, `data-qual="off"` (active segmented options, dark) | 4.34 | **change** | **R0-d, a token nudge:** dark `--color-nav-item-text-active` spring-500 `#27ca85` → **spring-400 `#43d99d`**. That gives 5.13 on the segmented active composite and ≥ 4.96 on every nav-active composite measured; the sidebar's active item reads slightly brighter. Light (teal-700, 6.21) is unchanged. `--color-link-text` and `--color-focus-ring` stay spring-500. The DESIGN.md table row updates. Also fixes `.pvt-base` (#2). |
| 10 | `.quiet-toggle` (cases, dark) | 3.95 | **change** | R0-a: secondary. Zone: S5. Its visual-tier known entry dies with the fix. |
| 11 | form labels and `em` hints (milestone sources form, notification subscribe form; both themes) | label muted on `control-bg` well; em at opacity 0.7 | **change** | R0-a plus R0-b. The real fix is structural and is improvement **I3**: the inline form's well moves off `--color-control-bg` onto the surface ramp. The labels then stay muted-free (secondary 500), and the hints use secondary 400 with the opacity gone. |

**WCAG position.** After R0 and these items, every text pair the sweep
measured passes AA in both themes. Nothing is consciously traded.
Disabled controls stay WCAG-exempt (and the disabled "Subscribe" stays
legible at its exempt contrast). The vendored viewer's button-name items
are the only open a11y debt, and they belong upstream.

---

## S-C1 — the switcher's width (the width-law question)

**Live measurement (2026-11-24).** With the stuck long-named probe
project, `.tor-switcher-menu` renders **859px wide on 390 and on 1440**.
At 390 it bleeds about 470px off-screen and the long name is not
ellipsized (`rulings-task7/switcher-light-390.png`). Naive's follower
positions the panel by an inline `transform: translateX(<trigger-left>)`,
so **no width value alone can satisfy ≥ 90vw at 390**: a 374px panel
anchored at the trigger's x=56 ends at 430 (measured).

**Ruling: change, and the two grammars become one per band.** This
replaces the "content-sized 240 → 90vw at every width" text in the
spec's width-law ruling.

- **≤ 640 (compact): the owner's law, verbatim. Every selection panel is
  ≥ 90vw.** The switcher, a top-bar menu, **docks**: `left 8px`, top at
  the top bar's bottom edge plus the popover gap, and
  `width: calc(100vw - 16px)` (95.9vw at 390, the TorPopover ceiling
  grammar `100vw - 16px` that ui/ already uses). Rows keep 44px and
  ellipsis. Probed live (`SC1-switcher-{light,dark}-390-docked.png`):
  left 8, right 382, w 374, and the long name ellipsizes.
- **≥ 641: content-sized.** `width: max-content; min-width: 240px;
  max-width: min(var(--tor-menu-max-w), 100vw - 16px)`, with a NEW token
  `--tor-menu-max-w: 480px` (DESIGN.md §Typography & spacing, beside the
  filter widths). A 1296px "90vw" menu at 1440 was never a ceiling.
- **Implementation (binding).** An UNSCOPED rule beside the existing
  `.tor-switcher-menu` block in App.vue (the class already rides the
  panel). Delete the dead `style` key from `switcherMenuProps`
  (App.vue:435) and its comments at :428 and :2105. Docking at ≤ 640
  overrides the follower's transform through
  `.v-binder-follower-content:has(> .tor-switcher-menu)`. The y value
  comes from a top-bar height token, never a literal: if
  `--tor-topbar-h` doesn't exist, the change mints it (the shell never
  scrolls the bar, per DESIGN.md "Page never scrolls", so a docked y is
  stable). @media 640 only (L8).
- **Why this over "content-sized everywhere".** The owner's directive is
  "dropdown open at 390px asserts ≥ 90vw panel" (proposal §3,
  verbatim). On a phone a 240px menu is a small target island next to a
  thumb, and the owner's report-1 class (the 73px menu) is the same
  failure at a smaller size. One mobile grammar is the harmonization
  law ("as little custom as possible"). Content sizing earns its place
  only where there is room.
- Basis: DESIGN.md §Typography & spacing (the 640/1023 bands; "nothing
  requires pinch zoom"), STYLEGUIDE TorPopover (the `100vw - 16px`
  ceiling), proposal §3 (the owner's ≥ 90vw cell).
- **Pins.** The journey cell asserts at 390 that the panel is ≥ 0.9vw,
  left ≥ 8 and right ≤ vw − 8 with the long-name fixture. At 1440 it
  asserts 240 ≤ w ≤ 480. This **unblocks BLOCKED item 2 for the
  switcher**; the S-C4 panels follow with cluster 1.
- Also (ride-along, same zone): the "All projects" action row is inset
  8px deeper than the options (x 28 against 20 in the docked probe).
  Align it to the option padding.
- Unchanged: the demo-DB probe project stays **BLOCKED on the owner**
  (fix-candidates wording). It is visible in every demo switcher today
  as `audit-cell-switcher-1795520973334-…`.

---

## S-C7 — the nested interactive on the defects bars plot

**Diagnosis.** `role="img"` on the interactive `<svg>` makes its children
**presentational** under ARIA. The focusable `role="link"` bars are
hidden from assistive tech even though they take Tab stops. That is a
real defect (keyboard users land on things a screen reader can't name),
not only an axe rule.

**Ruling: change.** The interactive plot (`interactive=true`) renders
`role="group"` with the same `aria-label` (the description). The bars
keep `role="link"`, `tabindex=0`, their `aria-label` and Enter/Space.
The sparkline (`interactive=false`, registry rows) keeps `role="img"`;
it has no focusable children, so it is correct as it is. Focus lives on
the bars and never on the svg (the fix-candidates rule "never both").

- Basis: DESIGN.md §Accessibility ("full keyboard flow"); the component's
  own contract (DefectBars.vue:19, "focusable SVG links").
- Pin: the DefectBars unit spec asserts `role=group` when interactive
  and `role=img` otherwise, with no focusable descendant under
  `role=img`. The key-defects-dark known entry dies.
- **ESCALATE (optional, E3):** a roving tabindex (one Tab stop for the
  plot, arrows between bars, the arrow-key law DESIGN.md already applies
  to tables). It changes what a keyboard user does (N Tab stops become
  1 plus arrows), so it waits for the owner's yes. It is not needed for
  conformance.

---

## The cluster-1 candidates (confirmed; routed, not re-ruled)

| id | verdict | note |
|---|---|---|
| S-C2 (sideways scroll on the viewer routes) | **change (cluster 1)** | Mechanical. Containment matches the lists' contain:paint precedent. |
| S-C4 (panels < 90vw) | **change (cluster 1)** | The product panels follow S-C1's compact grammar (≥ 90vw at ≤ 640). **The styleguide demo popovers (76vw): keep.** They demonstrate TorPopover's *declared-width card* grammar (`min(W, 100vw - 16px)`), a content card and not a selection panel. The ≥ 90vw law governs **selection panels** (menus, listboxes, comboboxes). The sweep's width class should tag cards as `grammar: card` instead of counting them as findings. Basis: STYLEGUIDE TorPopover `width`. |
| S-C5 (touch targets) | **change (cluster 1)** | The styleguide chrome adopts the 44px floor. It is the living demo of the law, so it can't be the exception. |
| S-C6 (keying debt) | **change (cluster 1)** | Mechanical. |
| S-C8 (Defects tab aria, WCAG 2.5.3) | **change (cluster 1)** | Design constraint for that lane: the accessible name **begins with the visible text** and gives each number its noun. Prefer dropping `aria-label` and putting visually-hidden nouns in the badge, so visible and accessible never drift. Use an `aria-label` only if axe's containment check rejects the interleave, and then it must start with "Defects". |

---

## Improvement opportunities (the owner's "try also to improve design")

**I1 — Rehue the control fills to the brand neutral. Change, visual only,
so it proceeds.** `--color-control-bg` and `-hover` are Allure's
**blue** alphas (`#1a4c75` / `#aecaf4`, hue ~215) laid over our
**teal**-tinted neutral ramp (hue ~195). Every filled control (the
breadcrumb select, Group by, Show hidden, the segmented toggles, the
form selects) reads a cold blue-grey against warm teal-grey panes. It is
the most visible seam left in the shell (`base-testruns-light-1440.png`,
`open-notif-event-light-1440.png`). Rebind in brand.css as a
**luminance-matched** neutral alpha, so every contrast number in this
file holds:

- light: `control-bg` = `color-mix(in oklab, var(--color-text-primary) 8.3%, transparent)`, `-hover` 12.1%
- dark: `control-bg` = `color-mix(in oklab, var(--color-text-primary) 14%, transparent)`, `-hover` 18.6%
- computed composites: light canvas `#d3dde2` → `#d6dcdd` (relative luminance 0.708 → 0.708), dark raised `#344047` → `#384040` (0.048 → 0.049)

The Naive theme overrides (statusPalette / the seemly hex feeds) must
take the same values. A CSS-var-only probe did **not** reach the
NSelect fills, which Naive computes in JS. The injected viewer gets it
through brand.css. That is in bounds: neutrals are brand territory, and
only status hues stay Allure-true. Basis: DESIGN.md §Token architecture
("status hues stay Allure-true"; neutrals read as Testorama), §Style
laws ("neutrals tinted toward brand"). Evidence required: pairs at both
themes and three widths, plus the allure-parity pair for the viewer.

**I2 — The compact chart-axis law. Change, visual only, so it
proceeds.** At 390 the board's "Verdicts over time" spends about 70% of
its height on 90°-rotated x labels, leaving the plot a 2px sliver
(`base-board-light-390.png`). Ruling for every ECharts category axis at
≤ 640:

- labels never rotate,
- they sample (`interval: 'auto'`) with `width` and `overflow:
  'truncate'` at the widget's measured slot,
- the plot area keeps ≥ 60% of the widget body height,
- when even sampled labels don't fit, the axis shows first and last only
  and the tap tooltip carries the rest (touch has no hover, so the tap
  tooltip is the established path).

Same change: the single-value KPI widget's compact min-height drops to
its content, so "Pass rate 0.0%" doesn't sit in a 190px empty card.
Basis: DESIGN.md §Typography & spacing (the TV board scale shows that
chart text scales by law and is never an accident), §Style laws
(hierarchy).

**I3 — One inline-form primitive. Change: harmonization plus contrast,
so it proceeds (needs an L21-aware ui/ addition, owner-approved by the
proposal's §4).** NotificationsSection.vue and MilestoneSourcesCard.vue
carry **verbatim-duplicated** `.form/.f/.in/em` styles. In one form,
selects are blue-grey Naive fills while inputs are `bg-primary` white,
so the "same kind of field" shows in two looks. Merge into one
`ui/` inline-form block:

- the well sits on `--color-bg-raised` with the 1px dashed
  `--color-border-default` (it is a container, so it uses the surface
  ramp and never a control fill),
- labels are secondary 500, hints secondary 400 (R0-a and R0-b),
- every field uses one control grammar (Naive's input and select at the
  same fill, which I1 makes coherent).

This closes S-C3 #11 at the root. Basis: proposal §4 ("near-identical
components merge, one primitive"), DESIGN.md §Style laws ("cards only
when they are the best affordance; most content needs no container").

**I4 — The report's compact toolbar stack. ESCALATE (E1), because it
moves controls.** At 390 the run report spends y 48 → 400 of 844 on
chrome: header, meta, tabs, search, the quick filters, the status
counts, the Suites/grouping row and the sort row. The tree starts below
the fold's midpoint (`base-report-light-390.png`). Proposal: at ≤ 640
the grouping row and the sort row fold into the toolbar's ⋯
(TorToolbarMore), and the quick filters and status counts share one
horizontally-scrolling row. That moves where a user finds Group and
Sort, which is information architecture, so the owner rules. Basis:
DESIGN.md §Typography & spacing ("each pane scrolls itself"; the content
is the point), PRODUCT.md §Core value props #4 (the report is a
first-class surface).

**I5 — The board name said three times at compact. ESCALATE (E2),
because it is IA.** At 390 the board's name appears in the breadcrumb
leaf, the quick-access chip and the page title, each truncated
differently (`base-board-light-390.png`). Proposal: at ≤ 640 the crumb
drops its leaf when the page's title names the same entity (the title
is the "you are here"). The quick-access row keeps its role as the
switcher. That changes what the breadcrumb tells the user, so the owner
rules. Basis: impeccable copy law ("no restated headings"), DESIGN.md
§Style laws ("every word earns its place").

### Ride-alongs (mechanical; join the zone owner's next fix change)

- `TestRunReportView.vue:3356-3370`: the external ref span butts into
  the TorMetaLine with no separator, so it renders
  **"err-lane#1started Nov 24…"**. The ref becomes the meta line's first
  item, so it gets the ` · ` grammar.
- `TestRunReportView.vue:3169`: **"back"** becomes **"Back"** (the
  sentence-case copy law; the neighbour reads "Overview").
- The switcher's "All projects" row inset (see S-C1).

### The P2 ride-alongs from earlier UX rounds

None remain open. The ledgers were checked:
`openspec/FOLLOWUPS.md` (closed, owner-blocked items only),
add-custom-patterns round 3 ("the P2s ride along", landed), and
fix-case-view-parity P2 and R2-P2 (ticked).

---

## The owner's escalation list

| id | ruling | the question |
|---|---|---|
| E1 | I4 | At ≤ 640, may the report's Group and Sort rows fold into the ⋯ menu (and filters and counts share one scrolling row)? |
| E2 | I5 | At ≤ 640, may the breadcrumb drop its leaf when the page title names the same entity? |
| E3 | S-C7 (optional) | May the defects plot use a roving tabindex (1 Tab stop plus arrows) instead of one Tab stop per bar? |
| (carried) | S-C1 note | The stuck demo probe project: DB cleanup or a DEMO_FORCE re-seed? |

## The fix-change map (for the master)

| fix change | carries | zones |
|---|---|---|
| **fix-audit-contrast** (new) | R0-a, R0-b, R0-c, R0-d, S-C3 #1 (the run-picker label) and #2–#10, the `var(--x, #hex)` pin | brand.css, DESIGN.md semantic-vars table, designSystemLaw.spec.ts (the one audit law-file owner), compare/, settings/, preferences/, filter/TorGroupByPicker (S6b), CasesView (S5) |
| **fix-audit-switcher-width** (new) | S-C1 + the `--tor-menu-max-w` (and if needed `--tor-topbar-h`) tokens + the "All projects" inset | App.vue, tokens.css, DESIGN.md, the journey cell |
| **fix-audit-defect-plot-a11y** (new) | S-C7 (role=group) | defects/overview/DefectBars.vue + its spec |
| **fix-audit-control-hue** (new) | I1 | brand.css, statusPalette.ts / the Naive theme overrides, DESIGN.md |
| **fix-audit-compact-charts** (new) | I2 | the dashboard widget chart options + KPI widget |
| **fix-audit-inline-form** (new) | I3 (+ S-C3 #11) | ui/ (new primitive, L21 record), NotificationsSection, MilestoneSourcesCard |
| fix-audit-cluster-1 (archived 2026-11-26) | S-C2, S-C4 (with the card-grammar tag), S-C5, S-C6, S-C8 (with the constraint above) | as specced |

Ordering: **contrast first.** I1 and I3 change fills, so they rebase on
R0's law. I1's luminance matching keeps R0's numbers valid whichever
lands first, but the gate should re-measure.

BLOCKED (wording carried):
- "the vendored viewer's unnamed layout toggles — upstream allure3
  issue, never patched in the vendor copy" (S-C3 #1, button-name ×2).
- E1–E3: owner rulings pending.
- The demo probe project: owner call (unchanged from fix-candidates).
