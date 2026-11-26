# Icon system audit: design rulings + fix-change spec draft

Lane: design audit (opus, read-only). Date: 2026-11-26.
Owner's question (verbatim): "How do the icon work? I think style is not always consistent? Do u have custom icons?"

## Evidence (this folder)

| file | what |
|---|---|
| `all-light.png` / `all-dark.png` | the full 115-glyph registry (43 Allure + 72 Lucide), each at 12 / 16 / 24 through the real `TorIcon` |
| `pairs-light.png` / `pairs-dark.png` | 23 same-surface juxtapositions (Lucide left, Allure right) at 12 / 16 / 24 |
| `bypass-light.png` / `bypass-dark.png` | the raw `SvgIcon` path the bypass sites use (identical island props `{id, size:'xs'/'s'}`) vs the patched `TorIcon`; plus `maximize` vs `fullscreen` |
| `measure.json` | per glyph, per size: viewBox, effective rendered stroke px, vector-effect, line caps, ink coverage |
| `bypass.json`, `uses.json` | bypass render boxes; all 396 `<TorIcon>` sites (file, line, name, size) |
| `scripts/` | the scratch page + capture scripts. To regenerate, copy them to `web/_icon-audit-scratch/` and serve them with the dev server. The scratch page was removed from `web/` after capture. |

## Answer to the owner, short

There are **no custom-drawn icons**. Every glyph comes from one of two published sets: Allure's icon set or Lucide. The 5 raw `<svg>` sites are charts or language marks. The inconsistency you see is real, but its main cause is **not** Allure vs Lucide character. When we tested side by side, the two sets' character is close: both use round caps, a 24-unit grid and similar ink coverage (0.5–0.88).

The real cause is **12 Allure glyphs that don't follow the stroke rule TorIcon assumes, 6 of them drawn semi-transparent**. On top of that, about 140 icon references skip the registry entirely, and three of those surfaces render cut off.

## Corrections to the brief (what the master's audit said vs what I found)

1. **"Every used name resolves (0 dot fallbacks)" is false.** `maximize` has no registry entry. It renders the `•` fallback dot at `web/src/views/TestRunCompareView.vue:859` and `web/src/components/report/compare/CompareShell.vue:227` (see `bypass-light.png`, last row).
2. **"ONE registry, TWO sources" is false. There are three paths.** About 140 `allureIcons.*` references in 37 files render through raw `SvgIcon`, `IconButton` or `TreeItemIcon` and never touch `TorIcon`. The densest are `TestRunReportView`, `ComposedResultDetail`, `AttachmentChip`, `AttachmentPairView` and the compare views. These skip the viewBox patch, the pixel sizing (they use Allure's named xs=12 / s=16) and the glyph-law pins.
3. **"The stroke law: every glyph reads 1.5px" is only true for Lucide plus 31 of the 43 Allure glyphs.** The `TorIcon.vue` comment claims Allure line icons draw `vector-effect: non-scaling-stroke`. Measured, 12 do not.

## Findings + rulings

### F1: the stroke law is broken for 12 Allure glyphs (P1: this is the inconsistency the owner feels)

From `measure.json`: rendered stroke px at 12 / 16 / 24. The house standard is 1.5 / 1.5 / 1.5.

| name | viewBox | stroke at 12 / 16 / 24 | baked opacity | uses |
|---|---|---|---|---|
| file | 24 | 0.75 / 1.0 / 1.5 | **0.7** | result entity (TorEntityId) |
| projects | 24 | 0.75 / 1.0 / 1.5 | **0.7** | the rail's Projects entity |
| charts | 24 | 0.75 / 1.0 / 1.5 | **0.7** | the rail's **Dashboards** entity + top-nav crumb |
| fullscreen / exit-fullscreen | 24 | 0.75 / 1.0 / 1.5 | **0.7** | 8 uses + board header + DefectView |
| alert | 16 | 1.13 / 1.5 / 2.25 | **0.56** (ring) | 14 uses, toasts, stale note |
| eye | 16 | 1.13 / 1.5 / **2.25** | – | PropertyTypeRegistry toggle |
| help | 16 | 0.75 / 1.0 / 1.5 | – | 5 uses + **info toasts** |
| info, minus | 17×16 | 0.71 / 0.94 / 1.41 | – | RunsRow, DetectorPreview |
| monitor | 24 | 0.75 / 1.0 / 1.5 | – | ThemeToggle |
| grip | 12×8 fill | – | – | drag handles (a fill glyph, acceptable) |

The usage size distribution is 12px ×125, 13px ×98, 11px ×64, 14px ×65. **At the sizes the app actually uses, these glyphs draw at 0.7–1.1px and partly transparent. The rest of the set draws at a solid 1.5px.** In the screenshots they read as greyed out (the file, alert, projects, charts and fullscreen cells in both themes). The most visible case is the **main rail**: Dashboards (`charts`, 0.7 opacity, about 1.1px at 18px) sits right beside Runs (`play`) and Cases (`layers`), both solid 1.5px. Projects has the same problem.

Allure ships these glyphs semi-transparent on purpose, as its own "secondary" decoration. In our chrome they sit beside full-ink glyphs in the same slot, so the opacity becomes noise.

**RULING F1:** TorIcon normalizes every Allure line glyph to the house stroke. It adds `vector-effect: non-scaling-stroke; stroke-width: 1.5` and `stroke-opacity: 1` to the island's `svg :deep(path, circle, line, rect, polyline)`. This excludes the fill-drawn marks (`grip`, `defect-closed`, `defect-invalid`, `github`, `gitlab`), which go on an explicit `ALLURE_FILL` exempt list. Muted tone is a color decision (`--color-icon-muted`), never a property baked into the SVG.
*Why:* the stroke law is already a ruling (fix-defect-icon-system §2d.4). This makes it true instead of assumed.
*Parity:* no drift on report surfaces. Our report already wears our tokens (allure-parity "deliberately ours: tokens"), and the vendored iframe report is untouched.

### F2: the bypass path renders three surfaces cut off (P1, a bug)

The bypass passes `{ id, size }` without the viewBox patch. The four no-viewBox glyphs then clip to raw coordinate units (`bypass-light.png` rows 1–4: half a file, half a folder, a quarter of the alert ring):

- `web/src/views/TestRunReportView.vue:3688`: the **Failures** quick filter (`lineAlertsAlertCircle`, xs). Clipped.
- `web/src/views/CasesView.vue:456/1069`: the cases quick filter (`lineAlertsAlertCircle`, xs). Clipped.
- `web/src/views/TestRunReportView.vue:4524`: the run-globals attachment row (`lineFilesFile2`, s). Clipped.
- `web/src/components/report/compare/AttachmentPairView.vue:68-72,78`: csv/html/markdown/echarts/text attachment kinds (`lineFilesFile2`). Clipped.
- `web/src/components/report/AttachmentChip.vue:491`: the `text` kind (`lineFilesFile2`). Clipped if the island has no viewBox; that path wasn't traced, so check it at landing.
- `lineGeneralEye` at size `s` (16) draws whole because its grid is 16. It would clip at xs.

The evidence is a replication with identical island props, not a live-surface shot. The fix lane captures the live before/after.

**RULING F2:** a single path. Every glyph renders through `TorIcon`, which takes a name or an `allure:` id. `IconButton` and `TreeItemIcon` stay where Allure's *component* is reused (allure-parity rule 2), but their `icon` ids come from the registry export (`torAllureId(name)`), never a literal `allureIcons.*`. A new design-system law (L21): `allureIcons.` appears only in `ui/TorIcon.vue` (ratchet list EMPTY).
*Why:* the registry's own header says "every icon decision in this one file". 140 sites break that rule today, and the viewBox patch only helps glyphs that go through it.

### F3: semantic duplicates (concept → glyph matrix)

| concept | glyphs in use | surfaces | ruling |
|---|---|---|---|
| **retry / flaky family vs reload vs revision** | `refresh` = lineArrowsRefreshCcw1 for: reload (19 sites), stale "reconnecting", **caseRevision** (`TorEntityId` KIND_GLYPH), and Allure's **retry marker** (TreeNodeRow, CompareResultsView, ComposedResultDetail bypass) | runs list, ids, tree | Allure owns `refreshCcw1` = retries (parity oracle: tree marker). Reload keeps it as an action (a button, never a marker, so no confusion). **caseRevision → `history`** (new, Lucide `History`): a revision is not a retry. |
| download | Lucide `download` (tray arrow) vs `lineGeneralDownloadCloud` (bypass: AttachmentChip, TracebackView, ResultErrorBlock, RunGlobalsFold, AttachmentPairView) | report vs chrome | Allure wins (report parity, the attachment surface is the oracle). **Registry `download` → `allureIcons.lineGeneralDownloadCloud`**. One concept, one glyph. |
| fullscreen | `fullscreen` (TorIcon) and the same SVG via bypass (×4); `maximize` → dot | compare views | `maximize` → `fullscreen` (F0). |
| info toast | ToastStack info kind wears `help` (a question mark) | toasts | **`help` → `info`** at `ToastStack.vue:80`. An info toast is not a question. |
| match-state column | `target` (L) / `minus` (A minus-*circle*, 0.71px at 11px) / `check` (A bare) in one column | `defects/runs/RunsRow.vue:350` | three styles in one column. The ruling: `check` / `minus-bare` (new, Lucide `Minus`) / `target`. Bare marks only; a circled minus is the circle family, which the lifecycle grammar reserves. |
| eye toggle | `eye` (A, 16-grid, 1.13px at 12) ↔ `eye-off` (L, 1.5px) | PropertyTypeRegistry ×2 | after F1 the stroke matches. The shapes still differ (Allure's iris is filled-heavier). **Move `eye` to Lucide `Eye`** as a pair with `eye-off` (the registry's own rule: "pairs stay one visual language as a unit", like star and pin). On report surfaces the bypass eye in AttachmentChip / ComposedResultDetail keeps Allure through `allure:` (parity). |
| chevron family | `chevron-left` (L) beside `chevron-right/down/up` (A) | pagers, back | measured identical (1.5px, round caps, ink 0.25). **Keep**, recorded in the source table as the one deliberate cross-source family (Allure has no left chevron). |
| attachment | `lineFilesFileAttachment2` (bypass, report) vs Lucide `paperclip` (link palette only) | report vs links | no conflict in practice. Add registry name `attachment` → Allure. `paperclip` stays a link-type palette noun. |
| flaky | `lineIconBomb2` via bypass at 11 sites, no registry name | runs list, cases, tree, counters | add registry name `flaky` → Allure (parity: Allure's flaky mark). |
| status-change "new" | `lineAlertsNew` via bypass in TestRunTable / TestRunGroupedList / RunOverviewView / TestRunReportView, **the same source as `defect-new`** | runs list, report | DESIGN.md's report-surface exception covers the report and the new-fails chips. But glyphLaw 8 ("the five sources are exclusive") is pinned on the registry only, so the bypass escapes the pin. After F2: add `status-new` / `status-fixed` / `status-regressed` / `status-malfunctioned` as **named report-exception aliases** listed in glyphLaw 8's allowlist, so the exception is explicit and tested. |

### F4: sizing (P2)

- No icon size ladder exists in DESIGN.md or STYLEGUIDE. Nine sizes are in use: 10 (4), 11 (64), 12 (125), 13 (98), 14 (65), 15 (16), 16 (12), 18 (4), 20 (4). Allure's named sizes are 12 / 16 / 20 / 24.
- 11px (64 sites) and 10px (4, including tree chevrons and tracker marks) sit below Allure's smallest glyph size (xs=12). At 11px a 1.5px stroke is 14% of the box, so detailed Lucide glyphs (users, git-pr, compare, boxes) fill in. Visible in the 12px column of `all-light.png`.
- **RULING F4:** an icon ladder of **12 / 14 / 16 / 20** as design tokens (`--tor-icon-xs/s/m/l`), plus 24 reserved for empty states. Mapping: 10 / 11 → 12 (or 12 inline beside 12px text); 13 → 14 in rows, 12 in chips; 15 → 16; 18 → 20 (rail). The `size` prop gets a type union (12 | 14 | 16 | 20 | 24) so the law is enforced by the compiler.
  *Trade:* row heights may need a 1px check where 11 → 12 (chips). The tree chevron at 10 → 12 matches Allure's tree (the oracle). Verify with the parity pair.

### F5: Allure parity drift (P2)

- Tree: status icons (`TreeItemIcon`), the retry marker, flaky and new are already Allure, so no drift. The tree chevron is Allure `chevron-right` through TorIcon at **10px** (TreeNodeRow:251), which is off Allure's scale (see F4).
- `download` drifts to Lucide in the chrome while the report uses Allure's cloud (F3, fixed by the reassignment).
- Duration/clock: `clock` = Allure stopwatch in both paths. Consistent.
- Link and external: Allure in both paths. Consistent.
- No report or tree glyph is a silent Lucide pick apart from `download`. (`eye` moves to Lucide in the *settings* chrome only, as a recorded ruling; report surfaces keep Allure's eye.)

### F6: color and state (P3)

- The status/lifecycle glyphs take tone from `DEFECT_STATE_GLYPH` tokens. Consistent with DESIGN.md §2a.
- Allure's baked `stroke-opacity` is a hidden *tone* (F1): `alert` paints its ring at 56% even when a surface sets an error color, so the error toast's alert reads weaker than the success toast's check. F1 fixes it.
- `total` comment drift: `TorIcon.vue` says "stroke 2 like the status marks' optical weight", but it renders at 1.5. Correct the comment (or the code, if 2 was the ruling; the defect-closed/invalid discs draw at 1px with a fill, so 1.5 is right).

## Systematic verdict

**Keep the two-source model, with a pinned per-concept source table.** Measured, the character mismatch is small: round caps on both sides, same 24-unit grid, ink coverage overlapping (Allure 0.25–0.88, Lucide 0.08–0.83). The juxtaposition sheet reads as one family once F1 normalizes stroke and opacity. The perceived inconsistency comes from F1 (stroke and opacity), F2 (the bypass), and the missing size ladder, not from mixing two sets.

The trade, for the owner if they want one source:
- **All-Lucide:** one character everywhere, and Lucide covers every concept. But it breaks the allure-parity law on report and tree surfaces (status, retry, flaky, new, attachment marks), and the defect lifecycle grammar is built on Allure's triage set. That would mean re-ruling DESIGN.md §Iconography and fix-defect-icon-system. Not recommended.
- **All-Allure:** impossible. 72 concepts have no Allure glyph.
- **Recommended:** two sources, one path (TorIcon), one stroke (enforced, not assumed), one size ladder, and a written source table.

## Fix-change spec draft: `fix-icon-consistency`

**Owner's words (carry verbatim):** "How do the icon work? I think style is not always consistent? Do u have custom icons?" (2026-11-26)

**Zone:** `web/src/components/ui/TorIcon.vue` (owner), `web/src/lib/glyphs.ts`, the listed call sites, `web/tests/designSystemLaw.spec.ts`, `web/tests/glyphLaw.spec.ts`, `web/STYLEGUIDE.md`, `DESIGN.md` §Iconography, `web/src/views/styleguide/sections/TorIcon.vue`.

### 1. Registry (TorIcon.vue)
- 1.1 Normalize Allure strokes (F1): scoped `:deep` rule that forces `vector-effect: non-scaling-stroke; stroke-width: 1.5; stroke-opacity: 1` on stroked shapes, plus `ALLURE_FILL = {grip, defect-closed, defect-invalid, github, gitlab}` exempt. Fix the header comment's false claim.
- 1.2 Add names (no `maximize` alias; its call sites are reassigned in 2.1): `flaky` → lineIconBomb2, `attachment` → lineFilesFileAttachment2, `code-square` → lineDevCodeSquare, `play-circle` → lineHelpersPlayCircle, `x-circle` → lineGeneralXCircle, `equal` → lineGeneralEqual, `timeline` → lineChartsTimeline, `flag` → lineHelpersFlag, `corner-down-right` → lineArrowsCornerDownRight, `columns` → lineLayoutsColumns2, `layout-top` → lineLayoutsLayoutTop, `history` → Lucide History, `minus-bare` → Lucide Minus; report-exception aliases `status-new` / `status-fixed` / `status-regressed` / `status-malfunctioned` (listed in glyphLaw 8's allowlist).
- 1.3 Reassign: `download` → `allureIcons.lineGeneralDownloadCloud`; `eye` → Lucide `Eye`, with `report-eye` → lineGeneralEye for report surfaces.
- 1.4 Export `torAllureId(name)` for Allure *components* that take an icon id (`IconButton`, `ArrowButton`).
- 1.5 `size` prop typed `12 | 14 | 16 | 20 | 24`; tokens `--tor-icon-{xs,s,m,l,xl}`.

### 2. Glyph reassignments (mechanical)
- 2.1 `TestRunCompareView.vue:859`, `compare/CompareShell.vue:227`: `maximize` → `fullscreen`.
- 2.2 `ToastStack.vue:80`: info kind `help` → `info`.
- 2.3 `defects/runs/RunsRow.vue:350`: skipped `minus` → `minus-bare`.
- 2.4 `ui/TorEntityId.vue:52`: `caseRevision: 'refresh'` → `'history'`.
- 2.5 Every `allureIcons.X` bypass (37 files, about 140 refs; list in this folder, regenerate with `grep -rnoE "allureIcons\.[a-zA-Z0-9]+" web/src | grep -v ui/TorIcon.vue`) → `<TorIcon name=…>` (raw `SvgIcon` islands) or `torAllureId(name)` (component icon props). The names: lineArrowsChevronDown/Up → chevron-down/up; lineArrowsRefreshCcw1 → refresh; lineIconBomb2 → flaky; lineDevBug2 → bug; lineFilesFile2 → file; lineFilesFileAttachment2 → attachment; lineGeneralDownloadCloud → download; lineGeneralEye → report-eye; lineLayoutsMaximize2 → fullscreen; lineGeneralCopy3 → copy; lineTimeClockStopwatch → clock; lineAlertsAlertCircle → alert; lineAlertsNew/Fixed/Regressed/Malfunctioned → status-*; lineGeneralChecklist3 → list; lineGeneralHomeLine → home; lineGeneralLink1 → link; lineSecurityKey → key; lineGeneralSearchMd → search; lineGeneralCheck → check; lineGeneralInfoCircle → info; lineGeneralMinusCircle → minus; lineArrowsArrowLeft → back; lineArrowsSwitchVertical1 → sort; lineArrowsSortLineAsc/Desc → sort-up/down; plus the 1.2 additions. Sizes: xs → 12, s → 16.
- 2.6 The size ladder: 10 / 11 → 12; 13 → 14 (rows) or 12 (chips, the lane's call per surface, screenshot-verified); 15 → 16; 18 → 20 (App.vue `NAV_GLYPH`).

### 3. Laws (tests)
- 3.1 designSystemLaw **L21**: `allureIcons.` and `lucide-vue-next` appear only in `ui/TorIcon.vue` (ratchet EMPTY).
- 3.2 designSystemLaw **L22**: every literal `<TorIcon name>` resolves in the registry (catches `maximize`), and every `:size` is on the ladder.
- 3.3 glyphLaw 8: the five lifecycle sources are exclusive except the named `status-*` report aliases.
- 3.4 A render test: every Allure registry glyph not in `ALLURE_FILL` computes `vector-effect: non-scaling-stroke` and `stroke-opacity: 1`.

### 4. Docs: the pinned icon source table
- 4.1 DESIGN.md §Iconography gets **the icon source table**: concept → name → source (A/L) → why (parity oracle / no Allure glyph / pair-unit rule). Plus the law line: *"One path (TorIcon), one stroke (1.5px non-scaling, full opacity; muted is a color token), one ladder (12/14/16/20/24), one glyph per concept; Allure wins where it has the concept and the surface is report-shaped or the concept is Allure's; Lucide carries the rest; a pair (on/off, prev/next) is one source unless measured equal (chevron-left, recorded)."*
- 4.2 STYLEGUIDE + `/_styleguide` icon section: the full registry contact sheet (this audit's `Sheet.vue` is the template) at ladder sizes, source-tagged, both themes.

### 5. Verification
Before/after screenshots: the rail (desktop + 390), the run report's Failures quick filter, cases quick filters, run globals, compare attachments, the settings property toggle, toasts, RunsRow. Both themes, plus the ours-vs-awesome pair for the tree and attachments. Opus UI review (rule 2: UX work).

### BLOCKED / owner's call
- One source vs two (verdict above recommends two). Only the owner can rule otherwise.
