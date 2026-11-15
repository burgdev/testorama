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
