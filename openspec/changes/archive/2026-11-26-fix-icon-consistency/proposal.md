# fix-icon-consistency: one path, one stroke, one ladder, one glyph per concept

## Why (the owner, 2026-11-26, verbatim)

"How do the icon work? I think style is not always consistent? Do u
have custom icons?"

The opus icon audit (AUDIT.md — the full report, the measurements in
_work/icon-audit/measure.json, the contact sheets both themes) found the
inconsistency real with a root cause other than the two-source seam:
twelve Allure glyphs ignore the 1.5px stroke rule and six carry partial
opacity, so they read greyed out next to everything else (the main rail:
Dashboards looks greyed out beside Runs and Cases); about 140 direct
`allureIcons.*` bypasses in 37 files skip the viewBox patch (some draw
cut off), the pixel sizing and the glyph-law tests; one concept is drawn
with two different glyphs in six places; nine icon sizes with no scale
(68 uses at 10–11px, below Allure's smallest). No custom-drawn icons
exist — every glyph is Allure's or Lucide's; the five raw <svg> sites
are charts or language marks.

## The audit's corrections to the master's claims

- "0 dot fallbacks" was wrong: `maximize` is not in the registry — it
  renders the dot at TestRunCompareView.vue:859 and compare/CompareShell.vue:227.
- There are THREE icon paths, not two: the direct `allureIcons.*` calls.
- "Every glyph reads 1.5px" holds only for Lucide and 31 of the 43
  Allure glyphs.

## The verdict

KEEP TWO SOURCES (Allure where it has the concept and the surface is
report-shaped or the concept is Allure's — the parity oracle; Lucide
carries the rest). Once stroke and opacity are equalised the sets differ
very little in character (same round caps, the same 24-unit grid,
similar ink coverage). The fix is mechanical and law-pinned, not a
re-draw. The one-source alternative is the owner's call alone.

## The owner's asks → the audit's answers

| The owner's words | The answer |
|---|---|
| "How do the icon work?" | one registry (TorIcon.vue), two sources (43 Allure + 72 Lucide), the stroke law (Lucide 1.5px absolute; Allure hand-tuned per size — the hole) |
| "style is not always consistent?" | real: F1 the twelve off-stroke + six part-transparent Allure glyphs (the cause); F2 the 140 bypasses; F3 six double-glyph concepts; F4 no size scale |
| "Do u have custom icons?" | none — every glyph from Allure's set or Lucide's; the 5 raw SVGs are charts/language marks |

## The spec

The audit's spec draft follows verbatim (its section numbering is the
tasks' numbering). The change is web-only, the ui/ + call-site zone.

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
