# Verification report — fix-a11y-floors-and-popovers

The report the wave-5 lane owed (it died at its provider limit before
reporting). Written by the verify lane at HEAD `eeacc5f8` (the clone
`~/.tmp-ci/a11y-clone`, branch `lane-fix-a11y-floors-and-popovers`,
clean), 2026-12-07. Every gate below ran on this tree; the visual tier
ran on a FRESH web build (dist + embed + binary, 12:31) against a fresh
journey seed on port 8893 (own scratch DB — the demo-DB copy; the
shared demo on 8670 untouched). Logs: `~/.tmp-ci/a11y-logs-verify/`
(this lane) beside the dead lane's `~/.tmp-ci/a11y-logs/`.

## 1. The eight commits against the tasks — all read, all match

| Commit | Wave / tasks | Diff read | Pins green on the tree | Mutant re-run (this lane) |
|---|---|---|---|---|
| 57f932fd | 1 — the Tab contract (tasks 1.1–1.5, 8.1) | K3–K6 handlers ride the panel/trigger elements via `addEventListener`, never slot props, never window/document; K1–K7 header comment in `TorPopover.vue`; `RunSwitcher.vue`'s own `@focusout` relay retired (task 1.3's named case); styleguide section added | P1–P5 ✓ (TorPopover.spec.ts) | **P1 drop-panel-Tab: RED** (7 failed / 36 passed) |
| 8e314dd4 | 1 — law L38 + the six migrations (tasks 2.1–2.5) | `scan.ts` L38 (outside `components/ui/`, one per tag, comments blanked), `laws.ts` LawId/LAW_IDS, registry expects L1–L25+L37+L38, fixture pair; More, values, ad hoc, time range, palette, New dashboard moved onto `TorPopover` | P7 ✓, P8 ✓, P9 ✓ (designSystemLaw(+fixtures), dashboardTabs, dashboardFilterBar, dashboards) | **P8 revert-More-to-NPopover: RED** (6 failed: L38 corpus + P8's keyboard legs) |
| 91796b4c | 2 — the tree clears (tasks 3.1–3.3) | `selectedResultId` prop + `projectSelection` (select through `applySelection` without emits; empty/unresolved clears the three refs; every landing re-projects; unbound = click-only), view passes the id; 126 new lines in treeRoving.spec.ts | P11 ✓ (treeRoving.spec.ts) | **P11b drop-the-select: RED** (2 failed / 9 passed, = the lane's ledger) |
| 9e5855e7 | 3 — the three axe failures (tasks 4.1–4.3) | `MilestoneRowMenu` trigger named "Actions for <milestone>"; `ExportImportCard` input named "Import <plane> settings file" + `tabindex="-1"`; builder items `role="group"` + `aria-roledescription="widget"` + `aria-current`, no gridcell/aria-selected; the old-contract specs moved and named | P10 ✓, P12 ✓, P13 ✓ | **P12 drop-the-name: RED** (1 failed / 8 passed, = the lane's ledger) |
| 65fc6845 | 4 — the 44px floors (tasks 5.1–5.8) | every design-5 site touched: Milestones, report head + MilestoneCombobox, RunSwitcher, `.rp-sbtn` chips (report + Cases), TreeNodeRow's own coarse box (R6), board More/Filter, App crumb, TracebackView + ResultErrorBlock (R7, extension on the button element); `coarseFloor.vis.ts` added | P16 ✓ (fresh build) | **drop the tree's coarse floor: RED** ("a row measures 30 tall, needs 44"), green again after restore |
| 37fd153e | 5 — the badge (tasks 6.1–6.2) | one two-number stadium (`defect-open` then `defect-suggested`, 1px ground gap, no glyph; order = the non-colour cue), chip paints `--color-bg-canvas` under the lane tints; statusContrast gate reads the chip rule and holds 4.5 both themes; the shell spec delta rides the commit | P14 ✓ (statusContrast, badgesAndNav) | **P14 ground-gone: RED** (1 failed / 51 passed, = the lane's ledger) |
| 996e55a8 | 1 fix — P3's listbox leg | the menu host unmounts before the listbox leg (no vacuous pass); one-trigger assertion added | P3 ✓ | (lane's mut2: P3b **RED** after this fix; was green before it — the fix is exactly what the pin needed) |
| eeacc5f8 | 4 fix — P16's cell | taps the report chip's UPPER band (the toolbar's Arrange button owns the lower overlap, later sibling wins by design); reads journey-v3#1's one failed result with the 40-line trace | P16 ✓ on this build | — |

The dead lane's full mutant ledger (`~/.tmp-ci/a11y-logs/mut/mutants.json`,
24 mutants + B1/B2 badge-form mutants): every design-8 mutant RED, one
exception — P3b-listbox-intercepted was green and is what 996e55a8
fixed (re-run RED in `mut2/`). This lane re-ran six (one per wave),
each restored and green after: P1 (Tab contract), P8 (engine swap),
P11b (projection), P12 (axe fix), the tree floor site, P14 (badge
ground).

## 2. The gates

- **Unit pins (two workers)**: 12 files, **400 passed / 1 skipped, 0
  failed** (`50-pins-unit.log`, rc 0). Every named pin P1–P14 present
  and green in the verbose log (`51-pins-verbose.log`).
- **Visual pins, fresh build, port 8893**: the suite's 29 cells: **28
  passed, 1 failed** — the one failure is `perf.vis.ts`'s 60fps probe
  (a frame over budget at 4× throttle; NOT this change's pin — ran red
  in the lane's own final run too, log `40-visual.log`; a quiet-window
  re-read owed, possibly environmental). **P15: all 10 axe cells green**
  (Milestones light/dark, Settings General project+global, builder edit
  1440/820 both themes + 390 signpost, side nav on Defects 1440 light,
  known-lists-only-shrink) — zero serious/critical, no new
  `a11y-known` entries. **P16: the coarse-floor cell green** (every
  design-5 hit ≥44 tall, icon-only ≥44 wide, real taps activate),
  re-verified green after the mutant restore.
- **vue-tsc**: `pnpm exec vue-tsc -b` — **clean** (rc 0).
- **Lint**: `dev lint` ONCE, at the end — **clean** (rc 0,
  `70-lint.log`).
- **Desktop/styleguide baselines the badge moved (task 6.3)**: **NOT
  re-taken** — no baseline PNG in any of the eight commits, no
  `just visual update` in the logs, and the lane's final visual run
  (10:45) PREDATES the P16 fix commit (10:58) and served a dist built
  at 10:23, BEFORE the badge commit (10:28) — that run's pass is void
  for the badge. Forensic on a fresh build: the committed
  `defects-light-linux.png`'s nav row differs from HEAD by 605 px (the
  chip region: 399 of 416 px) — yet the cell PASSES, because the chip
  is ~0.05–0.1% of the 1440×900 shot, under the suite's
  `maxDiffPixelRatio 0.001`. **The Defects light+dark keyView baselines
  are stale and the gate cannot see it; they must be re-taken once at
  landing and read by eye (design 6.3/9.3), with the chip's ground as
  the only allowed difference.**

## 3. The gaps (reported, not implemented)

1. **Task 6.3** — the badge's Defects baselines never re-taken (see
   §2; evidence crops `/tmp/row-base.png` vs `/tmp/row-fresh.png`
   method, AE numbers in §2). Landing-time fold for the master.
2. **Task 2.6** — the 23-host focus-leave audit has no artifact in the
   eight commits or the lane's logs; the one named case (RunSwitcher's
   relay) retired with 57f932fd. The audit walk itself is owed (or the
   task re-scoped) before landing.
3. **Task 7.8** — `dev check` not run in this verification (the brief
   scoped the gates to pins/mutants/axe/vue-tsc/lint; lint ran once,
   at the end). The committed-tree `dev check` remains the master's
   quiet-window gate, per A9/A15.
4. **perf.vis.ts's 60fps probe** — red in the lane's final run and in
   this run (different builds, same cell). Not this change's pin; a
   pre-existing or environmental flake to attribute at the quiet
   window (HEAD-archive A/B before blaming any landing).
5. **Fixed in the fix round** — §3.5's original sentence ("every touched
   file sits in design 7's zone map") was FALSE for two files: the
   wave-5 badge mounts in `BottomBar.vue` (5 lines) sat in no zone row,
   and `App.vue`'s row read "the crumb's root link only" while the wave
   also re-mounted the badges there (16 lines). Design 7's nav row is
   amended (BottomBar.vue; App.vue "the crumb's root link and the badge
   mounts"), so the touched set now sits in the map.

## 4. Evidence paths

- This lane: `~/.tmp-ci/a11y-logs-verify/{50-pins-unit,51-pins-verbose,60-mut-P1-drop-panel-Tab,61-mut-P11b-drop-the-select,62-mut-P12-drop-the-name,63-mut-P14-ground-gone,64-mut-P8-revert-More-to-NPopover,65-mut-drop-treenode-coarse-floor,70-lint}.log`
- The dead lane: `~/.tmp-ci/a11y-logs/` (waves 1–5, `mut/` + `mut2/`
  mutant ledgers, `40-visual.log`)
- The review oracle: `~/.tmp-ci/fur/` (hit.mjs, flows, shots)
- Server: journey scratch on 127.0.0.1:8893 (own DB copy; 8670
  untouched; server left UP for the master's re-reads, pid in
  `.journey/serve.pid`)

## 5. The fix round (2026-12-07, the lane worker): R1, R2, R3, F2, 2.6, 6.3

The code review's three findings and the UI review's F2, plus the two
inherited open tasks. One round for both reviews (A10).

### 5.1 R1 — the Defects name carries the visible text; the cell gates every rule

axe 4.14.1's `label-content-name-mismatch` reads the row's VISIBLE text
(`visibleVirtual` joins child text nodes with NO separator) and requires
it inside the accessible name as a CONTIGUOUS word run after its
curation (non-letter/non-number characters become spaces;
parentheticals removed). Two consequences, both landed in `App.vue`:

- The row renders ONE plain space text node between `.nav-label` and the
  badge cluster (`{{ ' ' }}` — a whitespace-only flex item never
  renders; the same one-liner in `BottomBar.vue`'s More-sheet rows), so
  the visible text tokenizes "Defects 99 99" instead of the glued
  "Defects99+99+" no name could ever contain.
- `navAriaLabel` reads "Defects 99+ 99+: 150 open defects, 1211
  suggestions" — label, then the SHOWN (capped) forms via `badgeText`
  (one capping rule exported from `NavBadge.vue`, shared by chip and
  name), then the counts in words. THE MASTER'S LITERAL STRING
  ("Defects: 99+ open, 99+ suggested") FAILS the rule: its tokens
  (defects/99/open/99/suggested) never contain the visible run
  (defects/99/99). A replica of axe's tokenizer was run on the
  candidates BEFORE the edit; the landed form is the minimal one that
  passes. The words stay (the spec's "counts in words" meaning).
- The side-nav cell gates EVERY serious/critical rule now — `NAV_RULES`
  died; the F1 fold sentence (color-contrast-only gating) is obsolete
  before it ever folded.
- THE CELL NOW FORCES THE SCENARIO'S WHEN (both counts at 99+ — the
  shell delta's own wording) by intercepting `/api/v1/me/nav-badges*` to
  150/1211, with two text assertions so the intercept cannot fail
  vacuously. THE REASON: the raw seed (10 suggestions, one lane,
  uncapped) never caps — and an uncapped single lane's words BEGIN with
  the shown digits, so even the OLD words-only name contains its visible
  text and the rule cannot fire. The forced 99+/99+ is also the widest
  badge, which is what the truncation pin is about.
- Pins updated: `badgesAndNav.spec.ts` (10 strings),
  `bottomBar.spec.ts` (1); the shell delta's scenarios amended (the name
  example, the divider's device-pixel clause, the truncation pin's cell
  sentence).

### 5.2 R2 — the truncation scenario has its pin (the mutants, honestly)

The nav cell measures `scrollWidth <= clientWidth` for the "Defects" and
"Test runs" labels at forced 99+/99+ (both asserted VISIBLE first — no
vacuous pass). The mutants, each through a REBUILT bundle (a source-only
mutant never touches the served dist — the lane's first R1 attempt was
void exactly that way; `devtool web build` before every mutant run):

- THE MASTER'S NAMED MUTANT ("the label's min-width removed") IS A
  NO-OP, twice over: `.nav-label` keeps `overflow: hidden`, and a flex
  item whose overflow is not visible already has an automatic minimum of
  zero, so removing `min-width: 0` changes nothing; and nothing else
  named min-width drives the row (the stadium's own `min-width: 0`
  removal falls back to the base rule's 20px — still under its rendered
  68px).
- THE REVIEW'S LITERAL MUTANT ("the two-chip revert") as it reads today
  is also green: two glyph-less one-number chips measure 33+33px (+4px
  cluster gap) against the 68px stadium — the label keeps its 56px.
- THE RED-ING MUTANT is the shape the owner actually reported: the
  PRE-WAVE-5 GLYPH CHIP (a ring glyph beside each count). Run RED with
  teeth — "Defects label renders whole (scrollWidth 56 vs clientWidth
  35)" — restored GREEN. (The old `NavBadge.vue` file itself no longer
  compiles against the current store, so the mutant reproduces its
  width-driving delta inside the current component.)

### 5.3 R3 — the zone map matches the touched set

Design 7's nav row amended (BottomBar.vue; App.vue "the crumb's root
link and the badge mounts"); report §3.5's false sentence corrected
(above).

### 5.4 F2 — the divider renders a full device pixel at 1x

The gap was ONE css pixel, which straddles two device pixels when the
row's fractional text widths land it off-grid — the UI review's 1x scan
found no pure ground pixel. `.nav-badge-chip.defect-badge` now sets
`gap: max(1px, calc(var(--tor-space-1) / 2))` — 2px at the current
scale; max() keeps the 1px floor. EVIDENCE (DPR 1, 99+/99+ via the
intercept, the chip screenshot pixel-scanned): the divider renders TWO
PURE ground columns (x=33 and x=34, exactly the canvas token
rgb(232,237,238)) — at least one whole device pixel of ground always.
The design basis is the shell delta's ruled requirement (the divider is
the badge's own ground showing through); no DESIGN.md section names the
badge divider. The shell delta's "1 px gap" wording amended accordingly.

### 5.5 Task 2.6 — the host focus-leave audit (K6 against host intent)

The walk over every `TorPopover` host outside the styleguide sections —
28 files today (design 10 said 23; the tree drifted as the six sites and
the report's menus migrated — named, not silently absorbed), 4 styleguide
sections beside them. K6 (TorPopover.vue `onFocusLeave`): a focus move
from the panel or trigger to a concrete element closes the popover
UNLESS the target is the trigger, inside the panel, inside this layer's
own root (Naive renders a nested select's menu INTO the popover body) or
inside a descendant layer's container (the `layerOf` parent walk); a
move to nothing closes nothing.

| Host | kind | How focus can leave | K6 vs intent |
|---|---|---|---|
| `dashboards/DashboardTabs.vue` (More) | dialog | Tab past the panel; a widget's ⋯ takes focus | closes + lands after the trigger / closes (K3, K6) — the popover semantics the migration chose |
| `dashboards/DashboardFilterBar.vue` ×3 (values, ad hoc, time range) | dialog | Tab out; a sibling trigger takes focus | closes — standard; values load on open (P9's watch), not on focus |
| `dashboards/DashboardNewPopover.vue` | dialog | the nested NSelect's menu | NOT a leave: Naive renders the menu into the popover body (`own.root.contains`) — P9 |
| `dashboards/WidgetPalette.vue` | dialog | Tab past the list | closes (K3); the inner list is roving (focus stays in panel) |
| `dashboards/WidgetRenderer.vue` (chart form menu) | menu | Tab; arrows are roving (in panel) | closes on Tab out only |
| `defects/DefectView.vue` (tabs More) | menu | a pick switches the tab (host closes; focus lands on the new tab after close) | closes by the pick's own update:open — no K6 conflict |
| `defects/RegistryLane.vue` ×3 (row/category menus) | menu | Tab out; arrows roving (in panel) | closes on Tab out only |
| `defects/ResultDefectLinks.vue` (attach picker) | listbox | Tab; picking detaches/attaches | closes on Tab/pick; the detach confirm focus lands INSIDE the panel |
| `defects/runs/RunsGroupHeader.vue` (properties) | dialog | Tab out | closes |
| `filter/TorFilterQuickChips.vue` (More quick filters) | dialog | Tab out; the search input is in the panel | closes on Tab out only |
| `filter/TorGroupByPicker.vue` | dialog | Tab out; Escape returns to trigger (host refocuses trigger after close) | closes; the host's own refocus runs AFTER close |
| `milestones/MilestoneCombobox.vue` | listbox | the field keeps focus while open (K5 exempts the trigger's Tab) | K6 closes when the field itself loses focus — the picker pattern |
| `milestones/MilestoneRowMenu.vue` | menu | Tab out (ARIA menu pattern); arrows roving | closes |
| `milestones/MilestonesTable.vue` (mounts the row menu) | menu | as MilestoneRowMenu | closes |
| `nav/NavInfoItem.vue` (build info) | dialog (hover-click) | preview takes no focus (the hover law); pinned: Tab out | closes on Tab out only |
| `report/compare/BaseTrigger.vue` (base picker) | dialog | Tab out | closes |
| `report/compare/FacetMenu.vue` | dialog | Tab out; the filter input is in the panel | closes on Tab out only |
| `report/ComposedResultDetail.vue` (tag actions) | menu | Tab out; copy keeps focus in panel | closes; host-managed open key cleared by update:open |
| `report/HistoryKeyPicker.vue` | dialog | Tab out; the filter input is in the panel | closes on Tab out only |
| `report/MetadataSection.vue` (value actions) | menu | Tab out | closes; host-managed open key cleared |
| `report/ResultsTreeSidebar.vue` (grouping menu) | menu | Tab out; the inline add input is in the panel | closes on Tab out only |
| `report/RunSwitcher.vue` | listbox | the field keeps focus; the filter input is in the panel; Tab from either closes | the picker pattern; the engine's own @focusout relay retired in 57f932fd |
| `report/TagLabelPopup.vue` | NOT A HOST | renders menu CONTENT inside a host's popover (comment names the engine) | out of scope, named here |
| `runs/TestRunTable.vue` (row ⋯) | menu | Tab out; arrows roving | closes |
| `TestRunReportView.vue` ×7 (head + row menus) | menu | Tab out; arrows roving | closes |
| `ui/TorEntityId.vue` (id card popover) | dialog (hover-click) | preview takes no focus; pinned: the copy button keeps focus in panel; Tab out closes | closes on Tab out only |
| `ui/TorPageHeader.vue` (full description) | dialog | Tab out | closes |
| `ui/TorToolbarMore.vue` (the toolbar's More) | menu | Tab out | closes |
| `views/CasesView.vue` (row ⋯) | menu | Tab out | closes |
| `filter/TorFilter.vue` | NOT A HOST | the bar's overlays cannot ride the engine (the L4 geometry law, named in the file) | out of scope, named here |

VERDICT: zero hosts where K6 closes against the host's intent. Every
programmatic focus move is (a) INTO the host's own panel on open,
(b) roving among the panel's own items, or (c) back to the trigger after
a close. Nested layers compose by the descendant walk; the two
non-hosts are named above.

### 5.6 Task 6.3 — the Defects baselines re-taken once, read by eye

The recipe on the private port (`JOURNEY_PORT=8894 dev visual update` —
never 8891, never the shared demo on 8670; the verify lane's stale 8893
server stopped first, its build predating every fix). THE UPDATE RUN
RE-TAKES ONLY FAILING SNAPSHOTS: the Defects cells pass under the
ratchet (the gate cannot see the stale chip), so the two cells were
re-taken EXPLICITLY (`--update-snapshots=all`, the two cells only,
against the recipe's own seeded server); every other changed image was
RESTORED. Read by eye, both themes:

- The badge on the active band: the pre-wave-5 glyph chip ("◯ 10") → the
  ruled stadium on its own ground ("10", no glyph, the band no longer
  bleeding through). THE SEEDED DB IS ONE-LANE (10 suggestions), so no
  divider shows in these baselines — the divider's device-pixel evidence
  lives in §5.4's probe (forced 99+/99+).
- THE NAMED CAVEAT: the defect rows' ULID id chips differ from the
  committed baselines (a fresh seed's ids; the committed ids are from a
  dead DB generation no seed can reproduce). Strict pixel counts: 3826
  (light) / 3760 (dark), of which the chip region is the verifier's own
  605; playwright's per-pixel YIQ threshold absorbs the small id text —
  which is why the cells passed before. THE ID CHIPS ARE SEED-ABSOLUTE,
  LIKE THE STAMPS THE RECIPE MASKS: the honest follow-up (NOT this
  lane's zone) is a mask for the id chips in `keyViews.vis.ts`'s
  defects view, then this re-take stops depending on the seed.
- THE RUNS BASELINES CHANGED TOO AND WERE RESTORED: the same pre-wave-5
  staleness (the glyph chip on the Defects ROW of the runs view) plus
  SEED DRIFT in the list itself (the seeded live runs have since timed
  out: "live" pill → "timeout" chip) — 3672 px. Restoring is the brief's
  letter AND the law (drift is never baked in); the cost: the quiet
  window's committed-tree run will RED on runs-light/dark until they are
  re-taken on a CLEAN, RE-SEEDED journey scratch (`just journey-clean`,
  then the runs cells), which also re-mints the defect ids — another
  reason the id-chip mask should ride the recipe's next touch.

### 5.7 The gates (logs in `~/.tmp-ci/a11y-logs-fix/`)

- Unit pins BY FILE at two workers: `badgesAndNav.spec.ts`,
  `bottomBar.spec.ts` first (22 passed), then with
  `statusContrast.spec.ts` (74 passed / 0 failed, `78-…log`).
- The nav cell on the recipe's own server (8894), clean at 99+/99+:
  GREEN (`57`, `75`). Mutants, each rebuilt + served + run: R1 the old
  name — RED, `serious: label-content-name-mismatch — 1 node(s)`
  (`60`); restored — GREEN (`63`). R2 the glyph chip — RED, "scrollWidth
  56 vs clientWidth 35" (`72`); restored — GREEN. Final bundle: nav cell
  + both Defects baselines GREEN (`81`).
- F2's probe: `f2-divider-probe.mjs` — two pure ground columns at DPR 1.
- `pnpm exec vue-tsc -b` clean (after every source restore; final
  re-run below). `dev lint` ONCE at the very end (below).

## 6. Fix round 2 (2026-12-07): R2-F1, R2-F2, N1, and the runs re-take (F1)

One round for both reviews (A10): the opus round-2 record's R2-F1 and
R2-F2 (R2-F3 queued to the micro, not this lane's) and the sonnet
record's F1 and N1.

- **R2-F1 (P1)** — the two numbers rendered GLUED in the visible text
  ("Defects 312" at 3/12): the mismatch survived every UNCAPPED
  two-lane pair, and only 99+/99+ — where the plus signs split the
  tokens — was gated. NavBadge.vue's defect stadium now renders ONE
  whitespace text node between the numbers (the record's `template
  v-for` shape; a whitespace-only flex item does not render — the
  review measured zero geometry change). The nav cell now scans the
  UNCAPPED pair too (3/12, second intercept + reload) beside the 99+
  pair, and `badgesAndNav.spec.ts` pins the space at unit level
  (`badges[0].text() === '99+ 99+'`). THE SHELL DELTA gains the
  uncapped scenario (the digits glue at 2/2, 12/3, 99/99 and the raw
  demo's own counts without it) — `openspec validate --strict` valid.
  MUTANT: the space deleted, rebuilt, served — **RED at the uncapped
  scan** (`serious: label-content-name-mismatch — 1 node(s)`; the 99+
  scan passes, the test reaches the uncapped leg); restored, rebuilt —
  **GREEN**.
- **R2-F2 (P2)** — the link's hover tooltip read the screen-reader
  string. A second helper, `navTitle` (the words-only
  `${label}, ${words}` form), now feeds `:title` on App.vue's two nav
  lists AND the bottom bar's tabs/More-sheet rows (`BottomTab.title`,
  the same tooltip defect one tier down); the accessible name is
  unchanged. Unit pins flipped: the link's `title` reads "Test runs, 3
  new test runs" while `aria-label` keeps "Test runs 3: 3 new test
  runs".
- **N1 (LOW, done)** — the cell forces `new_testruns: 150` too, and
  asserts the Test runs chip reads "99+" before the truncation leg: the
  "Test runs" leg now measures a real capped badge, per the scenario's
  own WHEN.
- **F1 (the landing condition)** — the runs baselines were NOT
  carriable (this change's chip + seed drift). RE-TAKEN on a CLEAN
  RE-SEED: `just journey-clean` (the stale scratch wiped), the recipe's
  seed from scratch on the private port 8894, the two runs cells only
  (`--update-snapshots=all`), everything else untouched (git shows
  exactly the two PNGs). READ BY EYE:
  - **runs-light**: 752 px strict diff — the chip band (597 px: the
    stale glyph chip "◯ 10" → the ruled stadium "10", no glyph, its own
    ground) plus THREE relative-stamp marks ("1m ago" → "2m ago" on two rows, "2m ago" → "3m ago" on the third; the
    frozen clock's minute boundary — seed timing, the class the recipe
    already masks elsewhere). NO live→timeout drift: the clean re-seed
    restored the live rows.
  - **runs-dark**: 503 px — ONLY the chip band.
  - Both totals sit under the 0.001 budget even on the strict count.
    Allowed deltas only; no other difference on any row.

### 6.1 The gates (logs in `~/.tmp-ci/a11y-logs-fix/`, 90–104)

Unit pins by file at two workers (badgesAndNav, bottomBar,
statusContrast): **74 passed / 0 failed** before and after. The nav
cell and the FOUR baselines on the final build: **5 passed** (the nav
cell's both scans; runs light/dark; defects light/dark — the round-1
Defects baselines pass on the fresh seed under the ratchet, as the
sonnet caveat measured). `pnpm exec vue-tsc -b` clean; the token lint
green (120 var() refs + 14 quoted refs); `dev lint` ONCE at the end,
clean; `openspec validate fix-a11y-floors-and-popovers --strict` valid.
