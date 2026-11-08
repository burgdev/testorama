# Tasks (lane split per AUDIT.md §6; zones disjoint)

## A. Shell, nav and crumbs (blockers #1, #4 + major #7)
- [ ] A1. Settings opens the CURRENT project: query:{project} from every
      entry point; fallback testorama.lastProject before items[0]
- [ ] A2. Project switch works on /spaces/:spaceId (global set + params)
      and /compare (map compare-results → testruns; unknown → FIRST_SECTION)
- [ ] A3. Nav highlight + crumb section derive from DETAIL_SECTIONS
      (defect-detail, defect-compare, case-metrics, compare-results)
- [ ] A4. One crumb component: hideCrumbs covers report/case views or
      their view-crumbs are dropped; crumbs show the project NAME, not id
- [ ] A5. Review (sonnet-5-5), fix round, commit

## B. Report states (blocker #2)
- [ ] B1. Failed fetchRun/live/background refresh KEEPS the loaded report;
      full-page error only when !run; inline "refresh failed, retrying"
- [ ] B2. Failed results refresh never empties the tree
      (loading && !rows.length guard)
- [ ] B3. Live-settle never blanks defects/attachments tabs to Loading
- [ ] B4. Same pattern swept: TestRunsView (poll fallback preserves
      groupRows; error keeps the table), CasesView, DashboardRuntime
- [ ] B5. Review (sonnet-5-5), fix round, commit

## C. Dashboards (blocker #3 + major #8)
- [ ] C1. saveAndLeave uses builder.normalized() — ONE PUT, one toast,
      one navigation
- [ ] C2. One primary Edit button (tab strip wins); dedupe data-testid
- [ ] C3. Filter bar directly under the tabs (DESIGN.md §4.1)
- [ ] C4. Empty board EmptyState with the Edit verb; "1 widgets" fixed
- [ ] C5. Esc exits bare/TV mode; beforeunload while draft dirty;
      leave-bar takes focus (Keep editing)
- [ ] C6. Review (sonnet-5-5), fix round, commit

## D. Defects / triage (major #5 + keymap half of #10)
- [ ] D1. Undo survives in-section navigation (no flush on defects
      route changes)
- [ ] D2. Single-row confirm/dismiss/lift go through deferred.defer
- [ ] D3. Bulk Invalidate/Verify honors the t2 confirmation
- [ ] D4. One keymap owner with overlay guards (g m collision fixed;
      a/f/v/i inert while strip/help/popover open; v transitionAllowed;
      KeyboardHelp Esc stops propagation)
- [ ] D5. Review (sonnet-5-5), fix round, commit

## E. Tokens + icons (major #9 — parity pairs REQUIRED)
- [ ] E1. TorIcon registry re-pointed to allureIcons (Lucide fallback)
- [ ] E2. One icon per concept (close/chevron/check/fullscreen/search/
      kebab/external/retry/download); unicode glyphs replaced; regressed
      uses lineAlertsRegressed
- [ ] E3. The 4 undefined CSS vars defined or replaced; status-hue-as-
      intent migrated to --color-intent-* (the ~58 sites)
- [ ] E4. AttachmentChip: #fff frame in dark mode; srcdoc var() font
      fix (pixel values); ECharts palette theme-staleness
- [ ] E5. Parity screenshot pairs (ours vs awesome) for every visual change
- [ ] E6. Review (sonnet-5-5), fix round, commit

## F. Error copy + a11y overlays (majors #6 + overlay half of #10)
- [ ] F1. One errorText(err) helper (message + guidance) used in
      toast.error and ErrorState (~35 files, mechanical)
- [ ] F2. Outages never read as empty: remove .catch(() => []); DefectDetail
      gets an error state (not "Nothing selected")
- [ ] F3. Focus-trap composable extracted from RunGlobalsFold; applied to
      AttachmentChip fullscreen, FilterHelpDialog, SavedFiltersMenu
- [ ] F4. Named icon buttons (island props); tree roving tabindex +
      role=tree; token reveal non-dismissable; window.confirm ×11 →
      inline confirm strips
- [ ] F5. Review (sonnet-5-5), fix round, commit

## User decisions (BLOCKED — wave does not start until ruled)
- [ ] Ruling 1: last-board restore vs DESIGN.md "never across sessions"
- [ ] Ruling 2: .tor-type-v1 11px → raise to 12 or parity exception
- [ ] Ruling 3: grid-template-rows collapse animation — exception or replace
