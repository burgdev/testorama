# Block 2 evidence digest — The design system: tokens, themes, primitives, motion, focus

Orchestrator lane (the GATHERER; advisor protocol), read-only over
web/src + DESIGN.md + the live demo (port 8670). Fable judges THIS
document; every claim cites file:line (HEAD-of-lane accurate). Live
numbers come from the probe scripts (`.review/probe-block2.mjs`,
`probe-block2b.mjs` + two inline runs; results also in
`.review/probe-block2-results.txt`); four new captures under
`.review/screens/probe-block2-*`. NO product code was changed.

Block 0's law in force (round 2): compact ≤640 / narrow 641–1023 /
wide ≥1024, D6 softened ("mobile can show less"). Block 2's zone per
the plan: `web/src/styles`, tokens, shared components, DESIGN.md —
"token discipline, contrast both themes, keyboard paths, focus rings,
motion + reduced-motion, copy laws."

---

## 0. THE EVIDENCE INDEX (what this digest stands on)

- **The capture set**: `.review/screens/manifest.json` = **165
  entries — 164 captures (31 routes × light/dark × 1440/390 + 10
  states), 0 scrollGate failures**, + 1 explicit skip (`nav-drawer`;
  its reason text is STALE — cites "Block 0 R2 the drawer" while D1
  ruled bottom bar and the BottomBar landed; the bar appears in every
  mobile capture but has no dedicated state entry. Evidence-hygiene
  note, not a finding).
- **New Block 2 captures** (this lane): `probe-block2-focus-testruns-
  {light,dark}-desktop.png` (the Tab-walk focus state), 
  `probe-block2-focus-filter-light-desktop.png` (the filter bar with
  input focus), `probe-block2-naive-placeholder-light-desktop.png`
  (the Naive placeholder leak, §3).
- **The lint gates, run clean this lane**:
  `bash scripts/token-lint.sh` → "OK — 87 var() refs + 11 quoted
  refs, all defined in tokens.css/brand.css; 25 @media width rule(s)
  on the tier lines (640/1023)". Raw `font-size: Npx` in web/src:
  **0** (the `tor/no-raw-font-size` eslint rule on .vue
  [web/eslint.config.js:117-152] + `web/tests/fontSizeLint.spec.ts`
  on .css share one allowlist: tokens.css only).
- **Live probes P1–P6** (§5): WCAG contrast walk with alpha
  compositing over 6 routes × both themes; geometry measurement; an
  18-stop Tab walk per theme; targeted follow-ups.

---

## 1. THE TOKEN CENSUS (DESIGN.md declares vs web/src implements)

The three-layer architecture is REAL and disciplined: layer 1
(`--palette-*`) arrives verbatim from
`@allurereport/web-components/dist/index.css` (never copied); layer 2
is rebound in exactly two files (`web/src/styles/brand.css` — the only
file allowed to define `--tor-*` outside tokens.css, enforced by
token-lint §1); layer 3 in `web/src/styles/tokens.css`. The token-lint
gate (missing-token + ad-hoc-breakpoint checks) is genuinely in
`just check` and passes. The census found these drift points:

### 1.1 DRIFT — the passed status fill contradicts every written source (the block's #1 finding; live-measured)

brand.css binds (light):

```css
--color-status-passed-bg: var(--palette-green-day-darken-2);   /* brand.css:149 */
```
dark:
```css
--color-status-passed-bg: var(--palette-green-night-darken-3);  /* brand.css:269 */
```

But THREE sources say the fill should be two-to-four steps deeper:
- **brand.css's own comment, 19 lines above the light binding**
  (brand.css:130-133): "passed green-day-darken-5 [4.82]" — and the
  dark block's comment (brand.css:263-268): "green-night-darken-7
  [4.88]".
- **DESIGN.md** (Semantic vars §): "light: … green-day-darken-5 …;
  dark: … green-night-darken-7".
- **statusPalette.ts's doc block** (:44-50) repeats the same measured
  values.

Git explains it: commit **a47085c "Use Allure's original passed
green; keep our broken salmon"** (2026-11-12) changed exactly these
two lines from darken-5/night-darken-7 to darken-2/night-darken-3 —
a deliberate Allure-parity call — without touching the comments,
DESIGN.md, or statusPalette.ts. Live consequence (probe P1/P4, §3):
the white numeral on every passed count capsule measures
**2.08:1 (light) / 2.01:1 (dark)** — the very pair the comment
already measured at ≈2.5 and rejected ("the raw awesome light fills
measure UNDER 4.5 with white … passed #3bc95d ≈ 2.5"). The embedded
viewer carries the same value through the synced copy
(internal/reports/assets/brand.css:141 — also darken-2), so BOTH
surfaces fail. Note the internal inconsistency: failed stayed at the
AA steps (red-day-darken-4 / red-night-darken-6, brand.css:148/:268),
so failed capsules pass (live: no fail flagged) while passed ones
fail — parity was applied to one status only. **This is an
unreconciled owner-grade decision: Allure parity (shipped) vs WCAG AA
+ DESIGN.md + the in-file comments (documented). Whichever wins, the
other two docs + the fill must sync.** (PROBE-FINDING P1a, §5.)

### 1.2 DRIFT — DESIGN.md's dark border table is stale

DESIGN.md:93 documents dark `--color-border-subtle/default/strong` =
`#253030 / #324040 / #475858`. brand.css ships `#2b3a3a / #3a4c4c /
#475858` (brand.css:120-122) — the opus round-5 A3 "hairlines that
vanish on dark" lift, with its comment intact, but DESIGN.md's table
was never re-measured. Doc-only drift (should: sync the table).

### 1.3 DRIFT — the declared chart categorical ramp exists only on paper

DESIGN.md (Semantic vars §): "**Charts:** categorical ramp 1–8 =
`spring, teal, amber, violet, rose, sky, slate, lime` (brand-led,
then complementary); heatmap low/mid/high = passed/amber/failed
hues." Reality:
- `--color-chart-categorical-1..14` exist in the package (its ramp is
  violet-led — Allure's brand, not ours); **the app never rebinds and
  never consumes them** (grep over web/src + internal/ for
  `chart-categorical` = 0 hits outside the package css).
- Status series correctly read STATUS_PALETTE (dashboardCharts.ts:76-
  77 — "status hues only for status series" holds).
- Non-status series are the wild west: `LANE_COLORS =
  ['#046c73', '#7e22ce', '#b45309', '#15803d', '#be185d']`
  (lib/metricCharts.ts:394 — theme-neutral hexes, teal+violet+amber+
  green+pink, neither the package ramp nor the declared one);
  counts-bar paints NON-status count bars in the UNKNOWN status
  violet (`itemStyle: { color: statusColor('unknown', ctx.scheme) }`,
  lib/dashboardCharts.ts:405 — a status hue on non-status data,
  against DESIGN.md's own color-semantics law); and **metric-line
  multi-series sets NO color at all** (metricLineOption,
  dashboardCharts.ts:416-442) while the registered ECharts theme
  carries chrome only, no `color` array (registerTorChartThemes,
  lib/echartsCore.ts:157-162) — so multi-series lines fall back to
  ECharts' built-in default palette (#5470c6 blue, #91cc75 green…),
  bypassing the design system entirely (canvas can't read vars — but
  the seam exists: chartVar() / STATUS_PALETTE both solve this for
  other charts). AttachmentChip ships yet another ad-hoc 8-color ramp
  (components/report/AttachmentChip.vue:285-286). (PROBE-FINDING P5.)

### 1.4 DRIFT — the density tokens and the real rows disagree

The law: table row 34 (`--tor-row-height`, tokens.css:66), controls
32 (:57), the report parity pin re-pins rows to 32 inside
`.tor-type-v1` (tokens.css:196-201: `--tor-row-height: 32px`).
Measured/verified: the token has exactly 3 consumers (CasesView.vue:
568, LoadingSkeleton.vue:51, TestRunTable.vue:518 — all 34); the
report's tree rows hardcode `min-height: 36px` (TreeNodeRow.vue:387,
RegistryRow.vue:441) — the `.tor-type-v1` row pin has NO consumer
inside the report subtree (dead override), and 36 ≠ 34 ≠ 32. Live
measured tree rows: h=36 (probe §5 P2). Three row heights coexist;
the parity pin's 32 is decorative.

### 1.5 Minor census notes (clean or one-line)

- Type scale: DESIGN.md `12·13·14·15·16·19·24·34` = tokens.css
  :29-36 exactly ✓; `--tor-text-min` 12px floor ✓ (live-verified,
  §5 P6); the 11px parity exception licensed and pinned
  (tokens.css:176-201).
- Spacing scale: DESIGN.md says "4px base → 4 8 12 16 24 32 48";
  tokens.css:44-52 adds `--tor-space-5: 20px` (documented there as
  the card rhythm). Doc omits 20 — harmless.
- Radius scale 6/10/12/8/999 ✓ declared (tokens.css:54-60); see §2
  for the raw-radius bypass numbers.
- Motion 120/200/320 ease-out-quart ✓ (tokens.css:69-71), zeroed
  under prefers-reduced-motion (:105-110) ✓ live-verified.
- Shadows sm/md/overlay per theme ✓ (tokens.css:74-102).
- Brand ramp + spring ✓ match DESIGN.md verbatim (brand.css:34-47).
- Broken→salmon override ✓ both themes incl. both chart slots
  (brand.css:152-159, :236-243) — consistent with statusPalette.ts
  (:52-53) and DESIGN.md.
- Dark AA lifts (secondary/muted), neutral dark selection, 75% seg
  damp, rail border ✓ all present as documented (brand.css:126-134,
  :246-260).
- Split tokens ✓ (brand.css:295-306). Filter geometry ✓ (tokens.css:
  110-125) + gated by web/tests/torFilterHeights.spec.ts:181-241
  ("every token at 24px, the bar at 32px" × themes × parity).
- Edit-grid lattice ✓ (tokens.css:73-77 + dark lift :115-117).
- `--tor-dash-scale` TV multiplier ✓ declared-once law (tokens.css:
  85-95). The Naive seam (App.vue:487-491: "the COLOR family goes
  through seemly's rgba parser, which cannot resolve var()") is the
  documented reason hexes exist in App.vue:491-492 — values verified
  in sync with the ramp.
- Fonts: one pairing, woff2-only, self-hosted (styles/fonts.css)
  ✓; no external font fetches.

---

## 2. THE HARDCODE SCAN (the bypass census, counted)

Method: rg over web/src (.vue/.css/.ts), values histogrammed,
then each class classified intent vs bypass. The two REAL gates
(font-size, missing tokens) pass at zero; everything below is what
no gate currently catches.

| Category | Count | Verdict |
| --- | --- | --- |
| hex colors in .vue | 33 hits | 18× `mask-image … #fff` (masks — white = visible, never rendered), 5× `var()` fallbacks (dead under token-lint), App.vue:491-492 (documented Naive seam), AttachmentChip ECharts/iframe (:283-286, :523-524), 1× comment. **True bypasses: the ad-hoc chart ramps (§1.3)** |
| raw `rgba(` in .vue | 1 (a comment) | clean |
| raw `font-size: Npx` | **0** (.vue and .css outside allowlist) | gated (eslint + vitest) |
| ECharts `fontSize:` in TS | 12/13 (+16 lineHeight) | canvas exemption by law (DESIGN.md TV scale §) — values on-scale |
| raw `border-radius: Npx` | **60 declarations** | histogram: 999×27, 4×8, 2×6, 8×5, 1×5, 3×4, 6×4, 12×1. tokens.css:38-39 says "The radius and shadow scales are the law — components never hard-code radii or shadows." **No lint exists for radius.** |
| — of which pill (999) | 27 | allowed: dots/toggles/status capsules; **~15 are generic CHIPS** against the written "pill … never chips" (App.vue:1492 .user-chip, StorageView:403 .stamp, MilestonesSourcesCard:938/:970 origin/hidden, RequirementsSourcesSection:458/:491, ParamVariantTable:463 .pvt-base, HistoryKeyPicker:356 .hkp-count, GlobalSettingsSection:329, SpacesSection:452, VirtualProjectsSection:645, TemplateVarsEditor:434, ImportPreviewDialog:246, DashboardFilterBar:538, DashboardBuilder:376, BoardBareHeader:250, RegistryLane:2083 .group-pill). Either the law narrows or ~15 sites migrate to `--tor-radius-control` |
| raw spacing px | **1170 declarations** (1135 pure-raw) vs 769 token-bearing | 142/166 .vue files carry raw spacing. On-grid raw (4/8/12/16/24) is the majority; off-grid: **6px×302** (a half-step the scale doesn't have), 5px×101, 10px×109, 7px×60, 14/9/11/18/22/26… The 4/8 grid is aspirational, not gated |
| box-shadow outside tokens | 20 | ALL are inset rings/accents or focus grammar (TreeNodeRow:416/:431, RegistryRow:454-464, BottomBar:282-285, NavBadge:67…), not the sm/md/overlay elevation scale — different domain; one-line note, not drift |
| z-index | 15 distinct values (1,2,3,5,6,7,10,20,25,30,40,41,60,90,1000) | **no elevation-stacking token exists and DESIGN.md declares none** — an absence in the law, ad hoc in code |
| transition durations off-token | 8 (all 120/200ms — value-compliant) | token-bypassing but on-scale (StorageView:416, SpaceView:359, CompareShell:435, RunSwitcher:633, PatternEditor:1050) |
| layout-property transitions | 2 `transition: width` | StorageView:534 + PatternEditor:1050 — progress-fill reveals inside fixed tracks; letter-violates "never animate layout properties" (DESIGN.md Motion), intent is data-reveal; PatternEditor's is reduced-motion-guarded |

**Worst offenders worth a lane**: the radius free-for-all (60 raw,
including 8px on a StorageView button :411 where the scale's
popover value decorates a control); the 6px half-step's 302 uses
(either add `--tor-space-1-5` or migrate); the ~15 pill chips.

---

## 3. THE THEME PAIR AUDIT (live WCAG on real surfaces)

Probe P1 walked every visible text node on 6 routes × both themes
(207 elements on testruns alone), alpha-compositing backgrounds up
the DOM. Results (worst first):

| Surface | Light | Dark | Root cause |
| --- | --- | --- | --- |
| **passed count capsules** (CounterBar pills on testruns rows; every `.pill.passed`, `.rp-badge.passed`, `.tor-status-chip.passed`) | **2.08:1** | **2.01:1** | §1.1 — the a47085c fill |
| **settings → defects "Save"** (.btn.primary, ResolutionPolicyForm) | **1.36:1** | **1.42:1** | ResolutionPolicyForm.vue:531-534: `color: var(--color-intent-primary-text)` on `background: var(--color-intent-primary-bg)` — teal-700 text on teal-600 fill; the ONLY `.primary` in the app that uses -text instead of -on-bg (30+ siblings all do `color: var(--color-intent-primary-on-bg)`). Near-invisible label |
| **Naive select placeholders** ("Please Select" on storage) | **1.51:1** | passes | Naive default `rgb(194,194,194)` (measured) — App.vue's themeOverrides (App.vue:494-535) cover text/bg/border/primary but never set `placeholderColor`; dark's rgba(255,255,255,.38) passes. Capture: probe-block2-naive-placeholder-light-desktop.png |
| nav badge chip "sticky 1" | 4.42:1 (marginal) | passes | NavBadge.vue:95-97 — info-text on info-bg-subtle; a hair under 4.5 on the composite |
| landing / report / defects body text | 0 fails | 0 fails | the dark AA lifts + surface ramp hold |

Everything else measured clean — including the filled failed/broken/
skipped/unknown capsules (the AA steps held for them), all
text-secondary/muted pairs both themes, and the diff/unstable ambers.
**The dark theme is in BETTER shape than light** (0 body-text fails
on 3 of 6 routes); the failures concentrate in light + the two
systemic spots above. The 164-capture sweep (both themes, both
viewports) shows no other visible dark-mode breakage — the prism
code-block dark fix (brand.css:337-352) and the overlay surfaces
hold.

---

## 4. THE CONSISTENCY MATRIX (same widget class across surfaces)

| Widget class | Surfaces | Shared primitive? | Verdict |
| --- | --- | --- | --- |
| Status vocabulary | everywhere | **YES — 3 components**: StatusChip (badge capsule), StatusLabel (dot+text quiet), CounterBar (3px bar + capsule runs), + base.css `.tor-status-*` classes + detail-chrome `.rp-badge` | One grammar, one fill source (brand.css), measured h=22/24/17, pill ✓. The one break is the passed fill (§1.1) |
| Primary button | ~30 surfaces | **NO TorButton** — 30+ per-surface `.primary` implementations | All read the same 3 tokens (intent-primary-bg + on-bg + 500) → visually convergent; the ONE divergent is ResolutionPolicyForm (§3). A shared primitive would have made that divergence impossible |
| Secondary/ghost button | everywhere | no shared class (`.btn`, `.ghost`, `.tor-verb`, `.tmore-*`) | token-convergent (control-bg/border-default); heights vary 24–33 (measured) vs the 32 control law |
| Chips | settings, analytics, storage, filter | no primitive; per-surface `.chip` | radius split: control-radius vs pill (§2) — the one visibly inconsistent family |
| Tabs | report/defects detail (detail-chrome.css `.tabs/.tab` — shared by SCOPED-src consumption law, detail-chrome.css:1-38) vs DashboardTabs (its own a[role=tab], 34px, radius 6 6 0 0 + ::after underline) | shared WITHIN each family | two grammars, both underline-based (2px full underline law held); different radius treatments (square-tab vs top-rounded) |
| Inputs | app inputs (`.in`, `.field input`, `.torf-*`) vs Naive (NSelect/NInput) | two systems | app: border swap to focus-ring on :focus; Naive: control-bg + the placeholder leak (§3). Naive radius measured 6px (matches control token) |
| Filter bar | testruns/cases/milestones/defects | **ONE component** (TorFilter) + the one-height law gated by test | the TorFilter precedent holds: token 24 / bar 32 verified live (P2) and by torFilterHeights.spec.ts |
| Empty state | everywhere (15 consumers) | **ONE component** (EmptyState.vue — mono watermark + title/hint + ONE teal verb slot; the teal-emphasis pass) | consistent; error/loading siblings (ErrorState/ResourceState/LoadingSkeleton) equally single-source |
| Dialogs/confirms | destructive surfaces | ConsequenceStrip + inline confirm rows + NModal/NDrawer (Naive) | house grammar (never window.confirm — 1b P3 verified); overlays themed via Naive overrides ✓ |
| Icons | everywhere | **ONE registry** (TorIcon.vue — 44 allureIcons + 38 Lucide, every entry annotated which side; "one icon per concept" enforced by the registry indirection, TorIcon.vue:10-22) | disciplined; the two sets render at different stroke weights (live-measured: allure 1.5 vs Lucide 1.75 — TorIcon pins :stroke-width="1.75", TorIcon.vue:152) — subtle weight mixing within surfaces |

---

## 5. THE PROBE LIST (6 probes — evidence, not fixes)

**P1 — the WCAG contrast walk. VERDICT: 3 real failures + 1 marginal
(§3's table). PROBE-FINDINGS P1a/P1b/P1c.**
- **P1a (must, owner-decision)**: passed fill 2.08/2.01 — §1.1.
  Parity-vs-AA collision left unreconciled across three docs.
- **P1b (must)**: ResolutionPolicyForm Save 1.36/1.42 — the lone
  `-text`-on-fill primary (ResolutionPolicyForm.vue:531-534).
- **P1c (should)**: Naive placeholder 1.51 light — add
  `placeholderColor` (and disabled/focus-ready siblings) to the
  App.vue overrides (App.vue:494-535).
- Marginal: nav-badge sticky chip 4.42 light (NavBadge.vue:95-97).

**P2 — widget geometry vs the law. VERDICT: the declared heights
hold where declared; undeclared families drift.** Live measured:
filter tokens 24 ✓ / bar 32 ✓ / rp-sbtn 24 ✓ / rp-badge 17 ✓ /
status-capsule 22; **tree rows 36** (vs token 34, parity pin 32 —
§1.4); settings `.btn` 28 (below the 32 control law);
board tabs 34. The one-height TorFilter law is the model; the .btn
and row families have no such gate.

**P3 — focus-visible Tab walk (18 stops × both themes). VERDICT:
coverage is REAL — 17/18 stops paint the token ring** (teal-600
light / spring-500 dark, 2px). Baseline: base.css:215-219 global
`:focus-visible` outline; 333 focus-visible rules across 112 files;
all 19 `outline: none` overrides paired (border swap, focus-within
container, or inset ring — TreeNodeRow:431-434, RegistryRow:454-464,
SplitDivider:165 "the accent line above IS the focus indicator").
**The one NONE: `.torf-input`** — the filter input itself paints
nothing; the bar's border is the indicator, but while editing the
bar reads `border-strong` (measured rgb(170,181,181) =
`.torf-bar.editing` keeps the plain border; the accent border is
`.torf-bar.active:not(.editing)`, TorFilter.vue:1713-1715) —
**identical to the hover state** (`.torf-bar:hover` = border-strong,
:1710). Keyboard focus on the app's most-used input is
indistinguishable from hover. Should-grade (WCAG 2.4.11 focus
appearance). Captures: probe-block2-focus-*.

**P4 — the ResolutionPolicyForm primary, isolated. VERDICT: folded
into P1b** (measured 1.36 light / 1.42 dark; the probe's dedicated
run confirmed the P1 walk).

**P5 — the chart categorical bypass. VERDICT: REAL, code-cited;
not visible in the demo's current board.** Pixel-scanned every
dashboard/report canvas for ECharts' default palette — zero hits
(the demo's charts are all status series, correctly status-colored).
But the mechanism is proven from code: metricLineOption sets no
series colors and the registered theme has no `color` array
(§1.3) → the first multi-group metric-line widget renders the
ECharts default blue/green ramp; counts-bar already paints non-status
data in unknown-violet (dashboardCharts.ts:405); LANE_COLORS and
AttachmentChip each ship private ramps. DESIGN.md's declared ramp
(the "brand-led" categorical) has no implementation to drift FROM —
it was never wired. (ECharts-instance introspection was blocked —
no global `echarts` handle; noted honestly, the pixel scan is the
live half of the evidence.)

**P6 — the 12px floor + reduced motion. VERDICT: HOLDS (clean).**
Smallest rendered text on report/testruns/settings: **12px** (the
nav badge chip); no 11px content text found on the sampled surfaces
(the parity scale's 11px step is licensed-for-auxiliary and didn't
appear in the sample). `prefers-reduced-motion: reduce` live:
`.tor-live-dot` computed `animation: none` ✓ (base.css:283-287);
motion tokens zero themselves at the root (tokens.css:105-110).

---

## 6. THE MOTION + FOCUS AUDIT (consistency, both themes)

- **Motion tokens**: 120/200/320 ease-out-quart declared once
  (tokens.css:69-71); theme-flip wash fixed by the seam override
  `--color-change-transition-duration: var(--tor-motion-fast)`
  (brand.css:27-31). 8 off-token duration declarations exist but all
  carry on-scale values (§2). Two `transition: width` progress fills
  (§2) are the only layout-property animations. Reduced-motion:
  honored at the token root + the live-dot keyframe (live-verified).
  The sweep's crossfade (DashboardsShell 120ms) and tab underline
  (DashboardTabs:1297 `var(--tor-motion-fast)`) read the tokens. ✅
  consistent within the declared system.
- **Focus**: the global ring + the Tab-walk result (§5 P3) — one
  token, both themes, near-total coverage; the filter-input
  weak-equivalence is the single gap; row-kebab/checkbox reveals use
  focus-within alongside hover (RegistryRow:470+). Keyboard paths
  into overlays (drawer Escape/focus-return) were verified by 1a/1b
  probes and hold.

---

## 7. CROSS-BLOCK LEDGER + OPEN QUESTIONS

- **To Block 1a/1b surfaces**: none of the §3 failures changes
  their verdicts — the passed capsule and Save button are system-
  level, not surface-level.
- **To a future token lane** (the natural fix lane for this block):
  1. the passed-fill decision (P1a) — owner/fable call, then sync
     brand.css + its comments + DESIGN.md + statusPalette.ts doc +
     the embedded copy; 2. ResolutionPolicyForm on-bg (P1b);
     3. placeholderColor in the Naive overrides (P1c); 4. the
     categorical ramp decision (P5): implement DESIGN.md's ramp as a
     TS feed (the STATUS_PALETTE pattern) or amend DESIGN.md to bless
     status-palette-adjacent usage; 5. radius/spacing lints (the
     font-size gate is the template); 6. the pill-chip ruling.
- **Open questions for fable's judgment**:
  1. P1a: which law wins — the awesome-true fill (shipped, parity)
     or the AA fill (documented)? And should failed follow whichever
     wins, for internal consistency?
  2. Is the ~15-strong pill-chip population an unrecorded
     convention to bless (amend DESIGN.md) or drift to fix?
  3. The 6px half-step (302 uses): add the token or migrate?
  4. Does the tree-row 36 + dead parity pin (§1.4) get reconciled in
     the report-parity spec or tokens.css?
  5. Z-index: worth a stacking token set, or leave ad hoc?

*Sources: web/src/styles/{tokens,brand,base,detail-chrome,fonts}.css
+ statusPalette.ts; web/src/lib/{echartsCore,dashboardCharts,
metricCharts}.ts; web/eslint.config.js:117-152; web/tests/{fontSizeLint,
torFilterHeights}.spec.ts; scripts/token-lint.sh; DESIGN.md (token
sections); App.vue:487-535; components/{TorIcon,EmptyState,StatusChip,
StatusLabel,CounterBar,nav/NavBadge,settings/ResolutionPolicyForm,
report/TreeNodeRow,defects/RegistryRow,filter/TorFilter}.vue;
internal/reports/assets/brand.css; git a47085c; the live demo
(127.0.0.1:8670) via .review/probe-block2{,b}.mjs + two inline runs;
.review/screens/manifest.json (165) + the four probe-block2-* captures.*

---

## Judgment

Advisor: opus (standing in for fable, which is limit-bound; the owner's
standing fallback). Read: review-plan.md, this digest, DESIGN.md.
Spot-checks (only where I didn't trust a claim): `git show a47085c`
(+ its follow-up `cdc1fdf` "Sync the external report to … Allure's
original passed green"), brand.css:125-155, the package's green ramp
hexes, and a contrast recompute of the candidate fills (below). The
digest's numbers held: 2.08 / 2.01 reproduced exactly. One citation
was wrong: WCAG 2.4.11 is *Focus Not Obscured*. Focus *appearance* is
2.4.13, which is AAA. B2-07 is graded under DESIGN.md's focus law and
2.4.7 instead.

The bar: would the owner ship this to a team tomorrow? The token
architecture is real and gated (three layers, token-lint, the
font-size gate, one filter geometry, one empty state, one icon
registry). Dark is in better shape than light. Two things stop a ship:
the most common glyph in the product (the green count capsule) is
illegible by the product's own law, and one Save button is invisible.

### Recomputed contrast (WCAG 2.x, on-fill `#f8fbfa`, ink `#15201f`)

| Fill | white numeral | dark ink numeral |
| --- | --- | --- |
| `#3bc95d` green-day-darken-2 (shipped, Allure-true) | **2.08** | **7.71** |
| `#23b74d` darken-3 | 2.54 | 6.32 |
| `#0ca241` darken-4 | 3.22 | 4.98 |
| `#15803d` darken-5 (documented) | 4.82 | 3.33 |
| `#49cb68` green-night-darken-3 (shipped dark) | **2.01** | **7.97** |
| `#008033` night-darken-7 (documented dark) | 4.88 | 3.29 |

### Findings

`B<n>-<id> | grade | surface/file | problem | fix | owner-decision?`

**B2-01 | must | brand.css:149/:269 (+ internal/reports/assets/brand.css:141), DESIGN.md "filled status grammar", statusPalette.ts:44-50 | the passed capsule numeral is 2.08:1 light / 2.01:1 dark (P1a) | see the decision below | y → FABLE-DECIDED**

The decision, stated precisely:
- *What Allure parity requires at the FILL level.* DESIGN.md says
  "status hues stay Allure-true" and the deviations are "lightness-only
  (hue never moves)". So parity strictly requires the hue. The
  lightness was already licensed to move in 2026-11-11 (the AA steps).
  Then a47085c and cdc1fdf moved passed, and only passed, back to the
  raw awesome lightness, twice, on both surfaces. The commit wording
  ("Use Allure's original passed green; keep our broken salmon") reads
  like an owner instruction carried out directly. It was never written
  into a spec (hard rule 7) and the comments, DESIGN.md and
  statusPalette.ts were never synced. So I treat "passed shows Allure's
  original green" as the owner's probable intent. It is not a drive-by
  to revert.
- *What AA requires.* The capsule numeral is content text at
  12–13px. It is not large text, and it carries the count alone (no
  other channel shows the number). So 1.4.3 applies at 4.5:1, and
  DESIGN.md's Accessibility law ("WCAG AA on text/status pairs in both
  schemes") is just as binding. Exempting it is not available: the
  numeral is the information, not decoration.
- *The option space.*
  (a) Darken the fill back to darken-5 / night-darken-7. AA passes
  (4.82 / 4.88), but it overrides the owner's apparent call, and the
  capsule reads olive next to the oracle.
  (b) Keep the fill and switch the numeral to dark ink. AA passes with
  margin (7.71 / 7.97). Allure's fill stays exactly as in the oracle.
  The cost is that passed's numeral ink differs from the other
  statuses (failed/broken/skipped/unknown keep the near-white).
  (c) Exempt capsules from AA. Rejected (see above).
  (d) Middle steps (darken-3/-4). These fail with white and are
  neither Allure-true nor a clean dark-ink pair. Rejected.
- **FABLE-DECIDED: option (b).** Keep `--color-status-passed-bg` at
  green-day-darken-2 / green-night-darken-3 (the owner's Allure-true
  green). Rebind `--color-status-passed-on-bg` to a dark tinted ink
  in BOTH themes (the dark-theme fill is a light green too). Use the
  light `--color-text-primary` value `#15201f`, or a dedicated
  `--tor-status-on-fill-dark`, so the dark theme doesn't inherit its
  light text. Failed does NOT follow. Its AA step already passes with
  white, and dragging it to the raw `#f43f3b` (3.59) would add a
  second failure for symmetry's sake. The grammar law becomes: "opaque
  status fill; the numeral takes whichever ink (near-white or dark)
  clears 4.5 on that fill". It's still one rule, and a mechanical one.
  - The fix lane must verify that every package component (Counter,
    StatusLabel capsules, TreeItemIcon discs, metadata badges) reads
    `-on-bg` and doesn't hard-code white. If any hard-codes white,
    that surface falls back to option (a) for that component only, and
    the lane reports it.
  - Sync in the same commit: the brand.css comments (both blocks),
    DESIGN.md's filled-grammar bullet (record the owner's Allure-green
    call and this ink rule), the statusPalette.ts doc + hex feed, and
    the embedded copy.
  - Add a contrast gate: a vitest that computes each
    `--color-status-*-bg` × `-on-bg` pair from the bound hexes, ≥4.5,
    both themes. This drift then can't come back quietly, which is the
    same move as the font-size gate.
  - Owner on return: if you'd rather have white numerals on the
    original green than AA, that's an explicit AA waiver for passed
    capsules and must be written into DESIGN.md as such. It can't
    stay implicit.

**B2-02 | must | ResolutionPolicyForm.vue:531-534 | settings → defects Save is 1.36 / 1.42 (P1b), a near-invisible label on a primary action | `color: var(--color-intent-primary-on-bg)`, one line, matching the 30+ siblings. Fold into the Block 1b button-class law (fix-b1b-musts / web/tests/buttonLaw.spec.ts, in flight): its spec should assert that every `.primary` pairs `-bg` with `-on-bg`, so the 31st implementation can't diverge | n**
It's trivial to fix, but must-grade: a primary action whose label
can't be read fails the ship bar on its own.

**B2-03 | should | App.vue:494-535 (Naive themeOverrides) | Naive placeholder "Please Select" 1.51:1 light (P1c) | set `placeholderColor` (+ `placeholderColorDisabled`) for the light theme to `--color-text-muted`'s hex (`#5f6b6a`) through the existing documented hex seam; check NInput/NSelect/NDatePicker | n**

**B2-04 | should | NavBadge.vue:95-97 | "sticky 1" badge 4.42:1 light, a hair under AA | one step deeper info text (or the -text token over a less-tinted bg); add it to the B2-01 contrast gate | n**

**B2-05 | should | lib/dashboardCharts.ts:405, :416-442; lib/echartsCore.ts:157-162; lib/metricCharts.ts:394; AttachmentChip.vue:285-286 | DESIGN.md's categorical ramp exists only on paper; multi-series metric-line silently falls back to ECharts' default palette; counts-bar paints non-status data in unknown-violet (breaks the color-semantics law) | FABLE-DECIDED: implement the declared ramp; don't amend the law. A `CATEGORICAL_PALETTE` TS feed per theme (the STATUS_PALETTE pattern: spring, teal, amber, violet, rose, sky, slate, lime from the package/brand ramps), set as the registered ECharts theme's `color` array (closes the default-palette leak for every chart at once), with LANE_COLORS, counts-bar and AttachmentChip reading it. Non-status count bars take a neutral or categorical-1 hue, never a status hue | n (decided)**
It isn't visible in the demo today (P5 pixel scan clean), so it's
should, not must. But it's a latent defect that shows on the first
grouped metric widget a team builds.

**B2-06 | should | the ~15 pill-radius chips (§2 list) | DESIGN.md says twice (the radius block, and "6 controls/chips/badges · pill for status dots/toggles and the status capsules") that chips are 6, never pill; the 2026-11-11 owner round widened pill to status capsules only | FABLE-DECIDED: drift, migrate. The ~15 non-status chips go to `--tor-radius-control`. The law was re-stated by the owner two days ago, and blessing the drift would erase the visual line between "a status count" (pill) and "a label" (chip), which is the line that makes status capsules read as status | n (decided)**

**B2-07 | should | TorFilter.vue:1710-1715 | the filter input's keyboard focus paints `border-strong`, identical to hover; the app's most-used input has no distinguishable focus (P3) | the editing bar takes `--color-focus-ring` (the border swap every other app input already uses); keep `.active:not(.editing)` as is. Ground: DESIGN.md "visible focus rings (`--color-focus-ring`)" + WCAG 2.4.7 (the digest's 2.4.11 cite is wrong). Extend the Tab-walk probe into a regression test while there | n**

**B2-08 | should | tokens.css:196-201 vs TreeNodeRow.vue:387, RegistryRow.vue:441 | three row heights (34 token / 32 dead parity pin / 36 shipped tree rows); the `.tor-type-v1` row pin has no consumer | settle it with an ours-vs-awesome screenshot pair (allure-parity skill): the tree rows read `--tor-row-height` and the pin carries whatever awesome measures, or the pin is deleted and DESIGN.md's "row 32" clause goes with it. A dead override that documents a number nothing renders is docs drift | n — route: the report-parity spec**

**B2-09 | should | DESIGN.md:93 (dark borders), :168 (spacing omits 20), the filled-grammar bullet (passed step) | docs drift as a finding class: DESIGN.md is law, and three tables disagree with the authoritative brand.css/tokens.css; the passed-green change shipped without a spec | sync the table (`#2b3a3a / #3a4c4c / #475858`) and add 20 to the spacing line. Process: a token change that contradicts a DESIGN.md table updates that table in the same commit, and the reviewer checklist names it. Optional cheap guard: a script that greps the hexes quoted in DESIGN.md's semantic table and checks them against brand.css | n**

**B2-10 | should | the radius lint question | 60 raw radii with no gate, against a written "components never hard-code radii" | FABLE-DECIDED: yes, a radius lint now. The scale is 5 values, the 60 sites are a bounded one-lane migration (27 are pills: about 12 legitimate dots, toggles and capsules that map to `--tor-radius-pill`, and about 15 are B2-06's chips), and the font-size rule (`tor/no-raw-font-size` + the vitest twin) is a copy-paste template. Allow `0`, `50%` and `var(--tor-radius-*)`; allowlist tokens.css. The 8px StorageView button (:411) migrates to control | n (decided)**

**B2-11 | nice | the spacing lint question | 1170 raw spacing declarations, 6px × 302 | FABLE-DECIDED: no spacing gate at this stage. That's noise: on-grid raw values are the majority, and a gate would cost a 140-file churn for no visible change. Instead (1) add `--tor-space-1-5: 6px` to tokens.css and DESIGN.md, since 302 uses means it's a real step the scale is missing, not drift; (2) new code uses tokens (reviewer-enforced); (3) revisit a gate when a redesign touches spacing anyway. Off-grid 5/7/9/11 values get cleaned only when their file is touched | n (decided)**

**B2-12 | nice | TorIcon.vue:152 | allureIcons render at 1.5 stroke, Lucide pinned to 1.75, so weights mix within a surface | pin Lucide to 1.5 (the primary set wins, per DESIGN.md's iconography rule); check the 38 Lucide glyphs at 16px for legibility in one contact-sheet pass | n**

**B2-13 | nice | z-index (15 ad-hoc values) | no stacking scale in law or code | a 5-step `--tor-z-*` set (base, sticky, rail/bar, overlay, toast) in tokens.css + DESIGN.md. Route: Block 0's refactor lanes, because the BottomBar vs drawer/sheet/NModal stacking on compact is where ad-hoc z-index actually bites | n**

**B2-14 | nice | StorageView:534, PatternEditor:1050 | `transition: width` on progress fills, against the "never animate layout properties" letter | `transform: scaleX()` on the fill (same look, compositor-only); guard StorageView's with reduced-motion like PatternEditor's. The 8 off-token durations: switch to the tokens when the files are touched | n**

**B2-15 | nice | button families | no shared primary/secondary primitive; `.btn` measures 28 vs the 32 control law; secondary heights 24–33 | already owned by Block 1b's button-class law (fix-b1b-musts). Make sure that spec carries the 32 control height and the -bg/-on-bg pairing (B2-02), and don't open a parallel lane | n — route: 1b**

### Routing

- **Block 0 (mobile)**: B2-13 (z-index, compact overlay stacking),
  plus the evidence-hygiene note: the manifest's stale `nav-drawer`
  skip reason should become a real `bottombar` state capture (390,
  both themes). Nothing else in this block is mobile-specific; the
  contrast and token fixes apply to every tier.
- **Block 1b**: B2-02 (as an assertion in the button law), B2-15.
- **The report-parity spec**: B2-08.
- **One Block 2 token lane** (single owner of brand.css, tokens.css,
  DESIGN.md, statusPalette.ts and the embedded brand.css): B2-01,
  B2-03, B2-04, B2-05, B2-06, B2-07, B2-09, B2-10, B2-11's token
  addition, B2-12, B2-14. B2-01 and B2-09 must land in one commit
  (fill/ink + every doc that quotes the value).

### FABLE-DECIDED log (for the owner's review on return)

1. B2-01: keep Allure's original passed green (read as your call in
   a47085c/cdc1fdf) and meet AA with a dark numeral ink on passed
   capsules. Failed stays at its AA step. Add a contrast gate. Reverse
   this by explicitly waiving AA for passed capsules in DESIGN.md.
2. B2-05: implement DESIGN.md's categorical ramp as a TS feed + the
   ECharts theme `color` array; don't amend the law.
3. B2-06: the pill-chips are drift; migrate them to the control
   radius.
4. B2-10: radius lint yes, now.
5. B2-11: spacing lint no; add the 6px half-step token instead.

VERDICT: NOT-HAPPY (round 1) — musts: B2-01 (passed capsule numeral 2.08/2.01 → dark ink on Allure's green + docs sync + contrast gate), B2-02 (ResolutionPolicyForm Save 1.36/1.42 → -on-bg)

---

## Round 2 (advisor — opus as the owner's standing fallback; fable limit-bound)

Read: the Judgment above and `git show --stat f15f658` (71 files).
Diffs I read: `web/tests/statusContrast.spec.ts` (whole),
`web/eslint.config.js`, `web/tests/buttonLaw.spec.ts` (+39),
`ResolutionPolicyForm.vue`, `echartsCore.ts` / `metricCharts.ts` /
`dashboardCharts.ts`, `App.vue`, and `internal/reports/assets/brand.css`.
Spot-checks: brand.css status bindings (web and embedded), the
package's default failed/skipped bindings, a node recompute of the
embedded failed pair, the gate's math on a non-hex input, every
`:theme=` VChart mount, longhand-radius and `borderRadius` greps, and
the fix-b2-tokens tasks.md ticks.

### Closure of the round-1 items

| ID | State | Evidence |
|---|---|---|
| B2-01 (must) | CLOSED on the web surface | `--color-status-passed-on-bg: var(--tor-status-on-fill-dark)` (#15201f) in both theme blocks; the fill stays green-day-darken-2 / green-night-darken-3. The gate resolves the real cascade (brand theme → brand root → package theme → package palette) and asserts ≥4.5 for all five statuses × both themes, plus "passed ink IS the dark token in both themes". It fails on hex drift by construction: it measures the resolved pair, so rebinding passed-on-bg to `--tor-status-on-fill` gives the round-1 2.08 / 2.01 and a named failure line. I read the code for this; no mutation run. The four-doc sync landed (brand.css comments, DESIGN.md, statusPalette.ts, embedded copy). The awesome shell's own gray-950 on the raw green supports the ruling: the oracle carries the same grammar. |
| B2-02 (must) | CLOSED | `ResolutionPolicyForm` Save reads `--color-intent-primary-on-bg`; buttonLaw.spec's family scan walks every `.vue`/`.css` in web/src for a primary fill paired with a non-on-bg `color`. |
| B2-03/04/07/11/12 | CLOSED | placeholderColor via the hex seam (muted `#5f6b6a` / `#94a09f`); nav badge in the gate (composited over the canvas); torFilter.spec +24 for focus; `--tor-space-1-5` in tokens.css and DESIGN.md:168; TorIcon at 1.5. |
| B2-05 | CLOSED at the theme level (see below) | |
| B2-06 / B2-10 | CLOSED (pills migrated; radius lint + vitest twin) | |

### Round-2 questions

**Does the contrast gate fail on drift? Yes, for hex drift. No, for a
value-shape change.**

**B2R2-01 | should | `web/tests/statusContrast.spec.ts` (`hexToRgb`/`contrast`) | the gate fails OPEN on any non-hex resolved value.**
`hexToRgb('rgb(…)')` / `'color-mix(…)'` / `'oklch(…)'` produce `NaN`
channels, so `ratio` is `NaN` and `NaN < 4.5` is `false`. The pair is
silently counted as passing (verified in node: `isNaN(L('rgb(1,2,3)'))`
is true and `NaN < 4.5` is false). An 8-digit alpha hex on a FILL is
also mis-measured, because `luminance` ignores the alpha. All bound
values are 6-digit hex today, so nothing is wrong now, but the next
token refactor (DESIGN.md already speaks OKLCH) would disarm the gate
without a sound. Fix: assert `/^#[0-9a-f]{6}$/i` on every resolved
fill and ink before measuring, and fail with "unmeasurable value"
otherwise. Composite an alpha fill over the canvas, as the B2-04 badge
check already does.

**The package blind spots the round-1 review noted: still open.**
- *No-color case:* in "the package components read the -on-bg slots",
  a rule that paints `--color-status-*-bg` and sets **no** `color`
  skips both branches and passes. The numeral then inherits whatever
  the parent sets.
- *Split-selector case:* the scan is per declaration block. A fill on
  `.counter--passed` with the ink on `.counter--passed .num` is never
  seen together. The fill rule has no color (pass, see above) and the
  ink rule has no fill (not scanned).
- Side note: the regex `/#\f{3,6}|#fff\b|white/` contains `\f`
  (form-feed), clearly a typo for `f`. It fails closed, because a
  `#ffffff` ink still trips the second branch ("ink not the -on-bg
  slot"), so it is cosmetic. Fix it while there.

**B2R2-02 | nice | same spec | close the two package blind spots without a CSS engine.**
Run one DOM-level check in the existing component-test harness: mount
`Counter` + `StatusLabel` (filled) + `TreeItemIcon` for each status
under each theme, read `getComputedStyle(el).color` /
`backgroundColor`, and measure. That is the only check that sees
inheritance and split selectors as they really render. Keep the text
scan as the fast first line.
FABLE-DECIDED: nice, not should. The B2-01 lane's stated duty ("verify
every package component reads -on-bg") was done by hand, and the
oracle prints dark ink on this green, so the residual risk is a future
package bump. Attach the check to the next `@allurereport/web-components`
upgrade if not sooner.

**B2R2-03 | should | `internal/reports/assets/brand.css` (the embedded/external report) | the embedded copy is synced but NOT gated, and its failed capsule fails AA.**
The gate reads only `web/src/styles/brand.css`. Its own comment says
the regex "reads both", but no test loads the embedded copy (grep of
`web/tests` and `internal/reports/*_test.go`: zero hits). Measured from
the bindings: the embedded copy does not override `failed-bg` /
`failed-on-bg`, so the package defaults apply. Light is `#f43f3b` with
white at **3.74:1**; dark is `#ff574f` with white at **3.12:1**
(recomputed). The web app took failed to its AA step; the external
report did not. Fix: (1) point the gate at both files (the resolver
already tolerates the quoted `[data-theme="dark"]`); (2) the external
report's failed takes the same `red-day-darken-4` /
`red-night-darken-6` the web uses.
FABLE-DECIDED: should, not must. This is the exported/shared report,
not the app's main surface, and it predates this lane. But the B2-01
ruling ("the numeral takes whichever ink clears 4.5") is one law, and
it has to hold in both places that ship it. If the owner wants the
external report kept fully Allure-raw, that is the same explicit
AA-waiver sentence in DESIGN.md that the round-1 log already named.

**Chart ramp at theme level: yes, every chart.**
`registerTorChartThemes()` sets `color: CATEGORICAL_PALETTE[active]` on
both registered theme names, and all six VChart mounts bind
`:theme="chartTheme"` through `useChartTheme()` (MetricPlot,
AttachmentChip ×2, RunOverviewView ×2, WidgetRenderer). The default
ECharts palette can no longer leak into any mounted chart. LANE_COLORS
and the counts-bar read the feed directly (categorical-1, no longer the
unknown violet). Seam checked: the ramp reads `data-theme` from the
DOM, the same dependency the chrome vars already had, re-registered on
the `resolved` watcher, so it adds no ordering risk.

**Radius lint: allowlist rot-check present; two blind spots.**
The vitest twin parses `RAW_RADIUS_ALLOWLIST` from eslint.config.js
source (one list), pins it to `['src/styles/tokens.css']`, and asserts
that each entry exists. That is a real rot check.

**B2R2-04 | nice | `web/eslint.config.js` (`RAW_RADIUS_RE`) + `web/src/App.vue:507-508` | the lint sees only the `border-radius:` shorthand in CSS text.**
(a) Longhands (`border-top-left-radius: 4px`, logical
`border-start-start-radius`) are unmatched. There are zero today
(grep), so this is preventive: widen the regex to
`border(?:-[a-z]+)*-radius:`. (b) JS-side radii are invisible: Naive's
`themeOverrides.common.borderRadius: '4px'` / `borderRadiusSmall: '3px'`
means every NInput/NSelect/NDatePicker renders 4px next to house
controls at 6. Fix: bind them through the documented hex seam to the
control token's value (6 / 4) and add the two keys to the token gate.
Off-scale, but quiet. Nice.

**B2R2-05 | nice | `web/tests/buttonLaw.spec.ts` (the B2-02 family scan) | it has the same per-block blind spots: it matches only `--color-intent-primary-bg` exactly (a `:hover` rule on `-bg-hover` with a `-text` color is not checked) and passes rules with no `color`.**
Extend the fill regex to `-primary-bg(?:-hover|-active)?`.

### New holes opened by the fixes
- B2R2-01: the contrast gate's fail-open is the new gate's own seam.
- B2R2-03: the embedded sync landed without its gate, so "four-doc
  sync" is true while the second shipping surface stays unmeasured.
- None found in the pill migration or the 6px token.

VERDICT: HAPPY (round 2). B2-01 and B2-02 are closed on the app
surface with working gates. Carried shoulds: B2R2-01 (make the
contrast gate fail closed on non-hex values) and B2R2-03 (gate the
embedded brand.css; its failed capsule is 3.74 / 3.12, so take the
web's AA step or write the waiver). Both are small and go on one
follow-up token lane. Nices B2R2-02/-04/-05 ride along.
