# UX audit: the ux-overhaul wave (evidence base for add-ux-overhaul)

## Context
This is a read-only audit of the current HEAD web UI (`web/src`), with report-redesign already landed. It checks the UI against DESIGN.md, PRODUCT.md and the allure-parity skill, plus a look at the live demo at :8670 (dark theme). Nothing in the tree was changed. Every path below is relative to `web/src/`.

**How it was checked:** three parallel code sweeps (tokens/icons, nav/workflows, states/a11y). Every item ranked blocker or top-10 was then re-checked by reading the code. Items marked *(verified)* were confirmed directly; *(demo)* items were seen in the running app. *(verify)* items are inferred from code and need a runtime check.

---

## 1. Inconsistencies across the whole UI

**Colors and tokens**

- 42 raw colors or fallback literals in 11 files.
- Four CSS variables are used but never defined, so their fallback always renders:
  - `--color-danger` at `components/settings/SpacesSection.vue:354` *(verified: not in styles/ or the Allure package)*, which gives the same light red in both themes
  - `--color-border` at `components/TestRunTable.vue:489`
  - `--color-border-focus` at `views/TestRunReportView.vue:2831`
  - `--color-intent-danger` at `components/defects/PatternEditor.vue:673`

- `components/report/AttachmentChip.vue:1373`: the HTML attachment frame has `background:#fff` in dark mode.
- `AttachmentChip.vue:482-489`: the iframe `srcdoc` uses `var(--tor-text-*)`, which can't resolve inside an iframe, so the text falls back to the browser's 16px. This is a real bug.
- `AttachmentChip.vue:258-263`: a private ECharts palette uses status reds and brand spring as ordinary series colors. It reads `data-theme` once, so it goes stale after a theme toggle.
- `lib/metricCharts.ts:394`: `LANE_COLORS` isn't theme-aware and includes a "passed" green.
- `lib/dashboardCharts.ts:76`: hardcodes `#999`.
- About 58 declarations in about 28 files use **status hues for UI intent**: form errors, danger buttons, success toasts. Examples: `components/ToastStack.vue:83-89`, `components/ErrorState.vue:55`, `views/DashboardsManage.vue:547-567`, `views/LoginView.vue:402`. This breaks the rule that status colors only ever mean status. The fix is `--color-intent-*`, which only 3 files use today.
- *(demo)* The default "Overview" board's Counts bar draws the `failed` series in pale violet. Either a status series isn't using its status hue, or the categorical ramp is being applied to status data (`lib/dashboardCharts.ts`, *verify*).

**Type scale**

- Component CSS has no raw px font sizes.
- But `styles/tokens.css:137-138` pins `.tor-type-v1 { --tor-text-2xs: 11px }`. That breaks the 12px floor in all 4 report roots (57 uses, including 13 in `components/report/CompareSection.vue`). It needs an explicit parity call: raise it to 12, or document the exception.

**Spacing rhythm**

- 386 off-scale padding/gap/margin values in 95 files: 6px ×200, 10px ×77, 5px ×71, 7px ×38.
- Worst files: `views/TestRunReportView.vue` (29), `components/FilterBuilder.vue` (17), `components/report/ComposedResultDetail.vue` (15), `components/report/RunSwitcher.vue` (12).
- The shell itself is off-scale: `App.vue:728-729,769`.

**Radius**

- 19 chips or badges use the pill radius (999), which DESIGN.md bans for chips. Examples:
  - `App.vue:896` `.user-chip`
  - `components/report/RunOverviewView.vue:360` `.ov-verdict`
  - `views/TestRunReportView.vue:3498` `.rp-badge`
  - `components/dashboards/BoardBareHeader.vue:250`
  - `components/FilterBuilder.vue:2031,2132`
  - *(demo)* the board "Filter" pill

- 19 more radii are off the scale (2, 3 or 4px), e.g. `AttachmentChip.vue:1206…`, `views/CompareResultsView.vue:650`, `components/ToastStack.vue:124`.

**Dark vs light**

- No component forks the theme (good).
- 7 spots are light-only or theme-blind (listed above).

**Motion**

- 15 transitions animate layout properties:
  - `App.vue:672,704` (`grid-template-columns`, the nav rail)
  - `components/report/SplitDivider.vue:156` and `views/StorageView.vue:365` (`width`)
  - the `grid-template-rows` collapse in `CollapsibleSection`, `CompareSection`, and the compare `Attachment*` components

- 7 transitions use raw durations or easings, e.g. `views/SpaceView.vue:343` (`120ms ease`) and `views/TestRunsView.vue:858`.
- `views/StorageView.vue` has no reduced-motion block.

**Side stripes (banned)**

- `components/report/CompareSection.vue:1237` (inset 2px rail) and `:1388` (`border-left: 2px`), both in the diff color.
- Glassmorphism-style backdrop blur on `components/report/RunGlobalsFold.vue:537` and `AttachmentChip.vue:1230`.

**Icons**

- `components/TorIcon.vue` maps all 62 of its names to Lucide. Its comment says allureIcons can't be imported, but 20 report files already import `allureIcons`/`SvgIcon`. So the "allureIcons first" rule is inverted across the app shell.
- 9 concepts have two or three icons, sometimes on the same surface:
  - **close:** TorIcon `x`, `×`, `✕` and `lineGeneralXClose` all appear inside `TestRunReportView`/`FilterBuilder`
  - **chevron:** TorIcon vs `▾` vs the Allure chevron
  - **check:** `✓` vs `lineGeneralCheck` vs TorIcon
  - **fullscreen**, **search**, **kebab menu** (`⋯` at `views/DashboardsManage.vue:256`, `components/defects/DefectHeader.vue:129`), **external link** (`↗` at `views/CaseDetailView.vue:447`), **refresh/retry**, **download**

- `components/defects/StateStepper.vue:92-105` hand-draws a "regressed" SVG; `lineAlertsRegressed` exists.
- About 30 unicode glyphs are used as icons (`●` `★` `⚠` `↑↓`).
- `components/report/TracebackView.vue:34` imports Lucide directly, bypassing TorIcon.

## 2. Navigation and information architecture

- **[blocker] Settings opens on the wrong project.**
  - The nav link and the user menu push `{name:'settings'}` with no `?project=` (`App.vue:331,605,625`; `navTarget` global branch at `:156`).
  - `views/SettingsView.vue:181-185` then falls back to `projects.items[0]`.
  - A user working in project B who clicks Settings edits project A without noticing. *(verified)*

- **[blocker] The project switcher fails on `/spaces/:spaceId`.**
  - `App.vue:142` only treats `settings`, `dashboard` and `storage` as global routes.
  - `lib/nav.ts:52` `sectionRouteOf('space')` returns `'space'`, and `router.push({name:'space', params:{project}})` is missing the required `spaceId`, so resolution fails. *(verified)*
  - Switching from `compare-results` lands on an empty compare page, because that route isn't in `DETAIL_SECTIONS`.

- **[major] The nav highlight drops on detail routes.** `App.vue:177-191` `isActive` doesn't cover `defect-detail`, `defect-compare`, `case-metrics` or `compare-results`. Opening a defect turns off the "Defects" highlight and empties the crumb section (`sectionLabel` at `:193`). *(verified)* The fix is to derive it from `lib/nav.ts` `DETAIL_SECTIONS`, the same list `switchProject` already uses.
- **[major] Two breadcrumbs stacked.**
  - The report has the shell crumb (`App.vue:462`) plus its own `.rp-crumbs` (`views/TestRunReportView.vue:1551-1588`). `hideCrumbs` (`App.vue:59`) only covers `testrun-compare`.
  - Case detail and case metrics do the same (`views/CaseDetailView.vue:230-247` "← Cases", `views/CaseMetricsView.vue:48-71` "Case ›", the latter on a `<p>`, not a `<nav>`).
  - In total there are four separate crumb implementations.
  - The report and compare crumbs show the raw project **id** (`TestRunReportView.vue:1571`, `TestRunCompareView.vue:802`), while the shell shows the project name.

- **[major] Naming.**
  - The route named `dashboard` (and `DashboardView.vue`) is actually the Projects overview (`router/routes.ts:59`).
  - Labels mix "Cases", "Case" and "Test cases".
  - Copy mixes "testruns" (`TestRunsView.vue:559,670`) with "test run", and "run" with "test run" (`TestRunReportView.vue:1018,1072,2555`).
  - The Defects page's first tab is also called "Defects" (`DefectsView.vue:87`).
  - Four different "external/report" meanings appear in the report menu (`TestRunReportView.vue:1069-1071,1626`).

- **[major] Dead ends and leaked internals.**
  - Run-vs-run compare is reachable only through a redirect that goes via `compare-results` (`ComposedResultDetail.vue:1679` → `CompareEntryView`).
  - The `CompareResultsView.vue:135-136` guidance describes a two-row pick that doesn't exist, plus `?left=&right=` URL syntax. Its only exit is `router.back()` (`:280`).
  - Copy asks users to edit URLs: `TestRunsView.vue:774` (`?top=`), `TestRunReportView.vue:2563` (`?show=hidden`), `CompareEntryView.vue:111-115`, `ReportRedirectView.vue:74-78`.
  - The dev harness `report-compare` ships in production routes (`router/routes.ts:227-234`) and reuses `?nav=0` with a different meaning.
  - `NotFoundView.vue:16` says "Go to projects" but pushes `/`.

- **[minor]**
  - Global routes render "Projects / [Select project]" with no section (`App.vue:483-497,518`).
  - `SpaceView.vue:131` adds its own Projects back button under a crumb that already says Projects.
  - "Open project" lands on dashboards in one place (`DashboardView.vue:184`) and on test runs in another (`SpaceView.vue:96`).
  - `ReportExternalView.vue:70` uses a raw `<a>`, which reloads the whole SPA.

## 3. Workflows

**Dashboards**

- **[blocker] The leave-bar Save saves twice.** `views/DashboardBoardView.vue:166` `saveAndLeave` calls `builder.save()`, which emits `save` (`components/dashboards/DashboardBuilder.vue:176-180`), and that is wired to `saveDoc(doc)` (`DashboardBoardView.vue:459`). `saveAndLeave` then calls `saveDoc(doc, to)` again. Result: two PUTs, two toasts, and two navigations racing. *(verified)* The fix is to call `normalized()`, not `save()`.
- **[major] Two primary "Edit" buttons.** One is in the tab strip (`DashboardTabs.vue:720-729`), one in the board header (`DashboardBoardView.vue:409-418`), and they share the same `data-testid`. *(demo: both visible)* The board name also appears three times: crumb select, tab, and h1.
- **[major] The filter bar sits under the widget grid** (`DashboardBoardView.vue:440` vs `:468`). DESIGN.md §4.1 puts it directly under the tabs. *(demo: Filter renders below the chart)*
- **[major] An empty board is just blank.** `DashboardRuntime.vue:89,227` shows no EmptyState and no Edit verb. The footer also reads "1 widgets" (`DashboardBoardView.vue:474-479`) *(demo)*.
- **[major] No keyboard exit from bare or TV mode.** Esc only clears widget focus (`DashboardBoardView.vue:292-306`). In TV mode the Exit button auto-hides (`BoardBareHeader.vue:102-118`).
- **[major] No `beforeunload` guard** for a dirty edit draft. The leave bar (`role=alertdialog`, `:318-345`) never takes focus and ignores Esc.
- **[major — needs your ruling] Last-board restore.** The code restores the last-viewed board across sessions through localStorage (`DashboardsShell.vue:54`, `stores/dashboards.ts:249`). DESIGN.md says "never across sessions". Either the code or the doc is wrong.
- **[minor]**
  - "Duplicate" and "Make a personal copy" do the same thing (`DashboardTabs.vue:344,346,380`).
  - The builder hint says "Shift+Z redo"; the actual binding is Ctrl+Shift+Z (`DashboardBuilder.vue:252` vs `:203`).
  - Unpin and Publish happen silently.

**Triage and defects**

- **[major] Undo disappears on navigation.** `composables/useDeferredAction.ts:208-221` flushes pending actions on every `router.beforeEach`. Since the defects URL changes when you open a defect, search, change tab or sort, "acknowledge, then open the next defect" commits right away and the Undo toast vanishes.
- **[major] Single-row actions bypass undo.** `confirmSuggestion`, `dismissSuggestion` and `liftMute` (`DefectsView.vue:368,417,466`; `MutesLane.vue:59`) send immediately, while their bulk versions get undo. Lifting a mute changes CI gating with no confirm and no undo.
- **[major] Bulk Invalidate/Verify skips the t2 confirmation** that the single-defect action requires (`RegistryLane.vue:108-114` vs `workflow.ts:65-70`).
- **[major] Focus is lost after actions.**
  - Removed rows drop focus to `<body>`.
  - `ConsequenceStrip.vue:52-58` takes focus but never gives it back.
  - KeyboardHelp has no visible trigger and doesn't take focus when it opens (`KeyboardHelp.vue:57-63`).

- **[major] Keymap collisions.**
  - `g m` triggers both the Mutes tab and merge, because there are two window listeners (`DefectsView.vue:584,711` and `DefectDetail.vue:426,440`).
  - `a`/`f`/`v`/`i` still fire while a strip, the help sheet or a popover is open, and `v` has no `transitionAllowed` guard (`DefectDetail.vue:407-424`).
  - KeyboardHelp's Esc doesn't stop propagation, so one Esc closes both the sheet and the detail panel.

- **[minor]**
  - `mutesTotal` and `queueTotal` go stale after single actions (`DefectsView.vue:466-480`).
  - Pressing `z` to undo gives no "Undone" feedback (`useDeferredAction.ts:173-178`).

**Compare**

- Three views, three different headers.
  - `CompareResultsView` has no pickers, no swap, no crumb, and its only exit is `back()`.
  - The "vs" link takes a fetch round-trip through the "Moving to the run compare…" interstitial on every click.
  - The fix is a direct link to `{name:'testrun-compare', query:{base}, hash}` plus a shared header.

**Test runs and the report**

- **[major]** Clicking a hidden run's row omits `?show=hidden` (`TestRunsView.vue:787`), but its ref link includes it (`TestRunTable.vue:288`).
- **[minor]**
  - The report's "back" and "Overview" buttons do the same thing (`TestRunReportView.vue:1589-1613`).
  - Hiding a run goes through an NModal and then gives no Undo (`:2543`, `:1018-1034`). Defects use inline strips with undo.
  - In case detail, Hide has no confirmation but Delete uses `window.confirm` (`CaseDetailView.vue:98,303`).

- **[major]** `window.confirm` is used in 11 places, which DESIGN.md bans: `CaseDetailView.vue:98` and the settings components `RequirementsSourcesSection:130`, `MySessions:47`, `FilterGroupsEditor:122`, `LabelKindRegistry:109`, `GlobalRequirementsSources:121`, `GlobalSettingsSection:70`, `NotificationsSection:99`, `SpacesSection:86`, `MyTokens:127`, `TemplateVarsEditor:98`.

## 4. Empty, loading and error states

**Loading policy**

- There are no spinners (good).
- The shared `LoadingSkeleton` is used by only 9 views. About 40 surfaces show ad-hoc `<p class="state">Loading…</p>`, with inconsistent casing ("loading…" vs "Loading…").
- `LoadingSkeleton.vue` always renders a 6-column table shape, even where it stands in for cards (`DashboardView.vue:271`), a form (`ResolutionPolicyForm.vue:231`) or a chart (`MetricHistoryPanel.vue:330`).
- It is `aria-hidden` and offers screen readers no alternative.

**Background-refresh failures and flicker** (the biggest state problem)

- **[blocker] `TestRunReportView.vue:142-159,1492`.** Any failed `fetchRun`, including the live and background refreshes, sets `runError`, and `v-if="runError"` replaces the **whole loaded report** with "Cannot load this report: …". There is no retry. *(verified)*
- **[major]** `TestRunReportView.vue:357-359`: a failed results refresh sets `results = []`, which empties the tree.
- **[major]** On live runs, the defects and attachments tabs (`TestRunReportView.vue:918,970` → `:1918,1961`) blank out to "Loading…" on every settle, about every 1.2s.
- **[major]** In `TestRunsView.vue:158-166,477`, polling fallback calls `groupRows = {}` every 3s, so every expanded group flashes. A refresh error replaces the full table (`:135,174,662`); `CasesView.vue:53,68,205` does the same.
- **[major]** In `DefectDetail.vue:113-114,535`, a failed fetch renders "Nothing selected / Pick a defect on the left": the error is disguised as an empty state.
- **[major]** Outages read as empty data:
  - `DefectsView.vue:162-173` and `QueueLane.vue:203` turn errors into `.catch(()=>({data:[]}))`, which reads as "No open defects".
  - `TestRunReportView.vue:924,976` does the same.

- **[minor]** In five settings sections, saving runs `load()`, which swaps the form for "Loading…" and loses scroll and focus: `TemplateVarsEditor:31`, `GlobalSettingsSection:30`, `GlobalRequirementsSources:42`, `RequirementsSourcesSection:46`, `ResolutionPolicyForm:87`. The guard pattern already used in `SpacesSection:179` fixes this.

**Error copy**

- `api/client.ts:111-116` carries the server's `guidance` field, but only 6 files show it.
- About 100 toasts read `` `X failed: ${err.message}` `` with no next step. Main areas: DefectsView, SavedFiltersMenu, DashboardsManage, DashboardTabs, and every settings section.
- Raw server text is dumped with no retry in, for example, `AttachmentChip.vue:691…966`, `DashboardRuntime.vue:164` ("Widget data refused: …"), `RunOverviewView.vue:171` and `ComposedResultDetail.vue:1608`.
- `apiBlob` (`client.ts:129`) surfaces the browser's raw "Failed to fetch".
- **Good models to copy:** `RunSwitcher.vue:454`, `ComposedResultDetail.vue:826`, `TestRunCompareView.vue:954`.

**Em dashes in UI copy** (banned)

- 7 in prose:
  - `views/SpaceView.vue:172`
  - `views/DashboardBoardView.vue:285` (a toast)
  - `views/TestRunReportView.vue:1985`
  - `components/FilterBuilder.vue:1138,1400`
  - `components/report/HistoryKeyPicker.vue:138`
  - `components/settings/MyTokens.vue:201`

- About 38 more are "—" used as an empty-value placeholder, e.g. `TestRunsView.vue:715,747-751`, `TestRunTable.vue:115,258,265`, `CompareSection.vue:624-887`, `DashboardView.vue:178,429-450`, `SpaceView.vue:82-93`.
- `CasesView.vue:308` uses an en dash in that role.
- One shared muted empty-value marker would fix these.

**Empty states**

- `DashboardView.vue:278` "No projects yet" shows a curl line instead of the "New project" verb that the same view already has (`openCreateDialog`, `:58`).
- These offer no action even though one exists: `SpaceView.vue:169`, `MetricHistoryPanel.vue:336,435`, `CaseCommentsPanel.vue:341`, `ComposedResultDetail.vue:1696`.
- `NotFoundView.vue` explains server internals and uses a neutral button rather than the teal verb.

## 5. Accessibility

**Overlays**

- **[major]** `AttachmentChip.vue:904-960` (fullscreen) has `aria-modal` but no initial focus and no focus trap.
- **[major]** `components/FilterHelpDialog.vue:21-40` has no Esc, no focus handling and no focus return.
- **[major]** `components/SavedFiltersMenu.vue:140` (`role=dialog`) has no Esc, no click-outside and no focus handling. Its input is labeled only by a placeholder, and its save icon button (`:155`) has no name.
- **[major]** `components/settings/MyTokens.vue:385-388`: the one-time token reveal closes on Esc or a mask click, losing the secret.
- **[minor]** No focus return on close:
  - `DashboardView.vue:64` (the create dialog, which also has no focus trap)
  - `HistoryKeyPicker.vue:155`
  - `FilterBuilder.vue:419`

- **The model to copy:** `RunGlobalsFold.vue:92-154`.

**Clickable elements that aren't buttons**

- 7 rows or cards have `tabindex=0` and Enter handling but no role, no Space key, and no real link, so middle-click doesn't work: `TestRunCard.vue:13`, `CasesView.vue:258`, `DashboardView.vue:300,334,406`, `SpaceView.vue:212`, `TestRunTable.vue:270`.
- **[major]** `TreeNodeRow.vue:170` is `role=treeitem` with no `role=tree` parent, and every row is a tab stop. A large run means hundreds of Tab presses.

**Icon-only buttons without names**

- **[major]** The 8 Allure IconButton islands in `AttachmentChip.vue:631-954` put `title` only on the wrapping span. Copy the island-prop pattern from `RunGlobalsFold.vue:350`.
- **[minor]** These have a `title` but no `aria-label`: `CaseCommentsPanel:368/380/521`, `CaseMembersPanel:240`, `LabelKindRegistry:211`, `TestRunReportView:2052`.

**Focus rings**

- `FilterBuilder.vue:1716,1860` removes the outline on the main filter input. The only replacement is a neutral border change (`:1678`), not `--color-focus-ring`.
- About 8 settings and login inputs show focus with a 1px border-only change.

**Keyboard**

- Defects keymap collisions (§3).
- The group-by menu in `ResultsTreeSidebar.vue:810` leaks ArrowDown into the tree.
- In the tree, ArrowRight/Left both expand and select the node (`TestRunReportView.vue:1461-1466`).
- The Tags, Transition and Sort menus (`TestRunReportView.vue:2069,2151,2218`) have no arrow roving.

**Tabs**

- `DefectsView.vue:738`, `CaseDetailView.vue:399` and `ComposedResultDetail.vue:1037` declare `role=tab` but have no roving tabindex, no arrow keys and no `aria-controls`. `RegistryLane.vue:145` should be pressed-state toggle buttons instead.
- `DashboardTabs.vue:516` has a `ul` without a role inside the tablist.
- **The model to copy:** `TestRunReportView.vue:1760`.

**Toasts**

- `ToastStack.vue:13` uses one polite region for errors too.
- The 6s error / 8s undo TTL (`stores/toast.ts:28`) doesn't pause on hover or focus, which fails WCAG 2.2.1 for the Undo action.

**Contrast**

- Readable (not disabled) text faded to opacity 0.5–0.55 comes out at about 2:1:
  - `NotificationsSection.vue:429`
  - `RequirementsSourcesSection.vue:399`
  - `GlobalRequirementsSources.vue:360`
  - `LabelKindRegistry.vue:485`

- Use `--color-text-muted` plus a label instead.

**Status by color only**

- `MetricHistoryPanel.vue:449-456` strip dots have no label.

**Shell**

- *(demo)* A horizontal scrollbar shows at the bottom of the nav rail at 1540px, against "each pane scrolls itself; thin". *(verify)*

---

## 6. Top 10 (ranked)

| # | Severity | Surface | Finding | Concrete fix | Blast radius |
|---|---|---|---|---|---|
| 1 | blocker | Shell → Settings | Settings opens on `projects.items[0]`, not the current project (`App.vue:156,331,605,625`; `SettingsView.vue:181-185`), so users edit the wrong project's config without noticing | Pass `query:{project}` from every Settings entry point; fall back to `testorama.lastProject` before `items[0]` | S: 2 files, ~15 lines |
| 2 | blocker | Report | A failed background or live refresh replaces the whole loaded report with an error, with no retry (`TestRunReportView.vue:142-159,1492`); failed results empty the tree (`:357`); the defects and attachments tabs flicker on every live settle (`:918,970`) | Full-page error only when `!run`; otherwise an inline "refresh failed, retrying" note; keep data on error; guard with `loading && !rows.length` | M: 1 large file, plus the same pattern in TestRunsView, CasesView and DashboardRuntime |
| 3 | blocker | Dashboard edit | Leave-bar "Save" saves twice: two PUTs, two toasts, two navigations racing (`DashboardBoardView.vue:166` + `DashboardBuilder.vue:176-180` + `:459`) | `saveAndLeave` uses `builder.normalized()`; only the toolbar uses the emitting `save()` | S: 2 files |
| 4 | blocker | Shell → project switch | Switching project on `/spaces/:spaceId` fails (missing required param); on `/compare` it lands on an empty page (`App.vue:142`, `lib/nav.ts:36-52`) | Add `space` to the global set; map `compare-results` to `testruns`; route any unknown name to `FIRST_SECTION` | S: 2 files |
| 5 | major | Defects / triage | The undo promise breaks: Undo is flushed on every in-section navigation (`useDeferredAction.ts:208-221`); single confirm/dismiss/lift skip undo (`DefectsView.vue:368,417,466`); bulk Invalidate skips the t2 confirm (`RegistryLane.vue:108-114`) | Don't flush on navigation within defects; send single actions through `deferred.defer`; apply the tier check in `onBulk` | M: 3–4 files in the defects zone |
| 6 | major | Errors everywhere | Server `guidance` is dropped: about 100 toasts read "X failed: {raw}"; outages render as "No open defects" (`DefectsView.vue:162-173`, `QueueLane.vue:203`); a defect error renders as "Nothing selected" (`DefectDetail.vue:113,535`) | One `errorText(err)` helper (message plus guidance) used in toast.error and ErrorState; remove the `.catch(()=>[])` that swallows errors; give DefectDetail an error ref | L: about 35 files, mechanical |
| 7 | major | Shell / IA | Nav highlight and crumb section disappear on defect-detail, case-metrics and compare-results (`App.vue:177-197`); the report and cases show two breadcrumbs (`App.vue:59` vs `TestRunReportView.vue:1551`, `CaseDetailView.vue:230`, `CaseMetricsView.vue:48`); there are 4 crumb implementations | Derive `isActive` from `DETAIL_SECTIONS`; add `testrun-report` / `case-*` to `hideCrumbs` (or drop the view crumbs); one crumb component that shows the project name | M: shell plus 4 views |
| 8 | major | Dashboards | Two primary Edit buttons (`DashboardTabs.vue:720` + `DashboardBoardView.vue:409`); filter bar below the grid (`:440` vs `:468`); empty board is blank with "1 widgets"; no Esc out of bare/TV mode; no `beforeunload` for a dirty draft; leave bar takes no focus | Keep the tab-strip Edit; move the filter bar up; add EmptyState with Edit; Esc calls `exitBare`; add `beforeunload` while dirty; focus "Keep editing" | M: 4 files, all in the dashboards zone |
| 9 | major | Icons / tokens (cross-cutting) | `TorIcon` maps everything to Lucide even though allureIcons is importable; 9 concepts have 2–3 icons (close: `x`/`×`/`✕`/XClose in one view); `StateStepper.vue:92` hand-draws a regressed icon; undefined `--color-danger`/`--color-border`/`--color-border-focus`/`--color-intent-danger`; ~58 status-hue-as-intent uses; `#fff` frame and broken srcdoc font in `AttachmentChip.vue:482-489,1373` | Re-point the TorIcon registry to `allureIcons` (Lucide fallback); replace glyphs with TorIcon names; fix the 4 undefined vars; move to `--color-intent-*`; give the srcdoc pixel values | L: ~60 files, but most edits are 1-line swaps; needs parity screenshot pairs |
| 10 | major | A11y: overlays and keyboard | `AttachmentChip` fullscreen, `FilterHelpDialog` and `SavedFiltersMenu` have no focus trap, Esc or focus return; 8 Allure IconButtons have no name; `g m` fires both Mutes and merge (`DefectsView.vue:711` / `DefectDetail.vue:440`); tree rows are hundreds of tab stops with no `role=tree` (`TreeNodeRow.vue:170`); token reveal is lost on Esc (`MyTokens.vue:385`); `window.confirm` ×11 | Extract RunGlobalsFold's focus-trap into a composable and apply it; pass `aria-label` island props; one keymap owner with overlay guards; roving tabindex plus `role=tree`; make the token reveal non-dismissable; replace `window.confirm` with an inline confirm strip | L: ~20 files |

**Just below the top 10:**

- the 11px floor breach in the report roots (a parity decision)
- 19 pill-shaped chips
- 386 off-scale spacing values
- 15 layout-property transitions
- the em-dash sweep (7 prose + ~38 placeholders)
- toast live-region / TTL problems
- naming cleanup (the `dashboard` route = Projects; testruns/run/test run; Cases/Case)
- the compare-view header split and its dead ends
- the hidden-run row-vs-link mismatch
- a skeleton `variant`
- the `report-compare` dev harness in production routes

**For the proposal author: decisions needed before tasks**
1. Last-board restore across sessions: the code says yes, DESIGN.md says never. Which one is right?
2. Report `.tor-type-v1` 11px: raise it to 12, or document an exception to the 12px floor?
3. The `grid-template-rows` collapse animation: approve it as an exception, or replace it?

**Suggested lane split (disjoint zones):**

- A: shell, nav and crumbs (#1, #4, #7)
- B: report states (#2)
- C: dashboards (#3, #8)
- D: defects (#5 + the keymap part of #10)
- E: cross-cutting tokens and icons (#9, needs parity pairs)
- F: error-copy helper and a11y overlays (#6 + the rest of #10)
