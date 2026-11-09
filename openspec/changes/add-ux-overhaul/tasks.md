# Tasks (lane split per AUDIT.md §6; zones disjoint)

## A. Shell, nav and crumbs (blockers #1, #4 + major #7)
- [x] A1. Settings opens the CURRENT project: query:{project} from every
      entry point; fallback testorama.lastProject before items[0]
- [x] A2. Project switch works on /spaces/:spaceId (global set + params)
      and /compare (map compare-results → testruns; unknown → FIRST_SECTION)
- [x] A3. Nav highlight + crumb section derive from DETAIL_SECTIONS
      (defect-detail, defect-compare, case-metrics, compare-results)
- [x] A4. One crumb component: hideCrumbs covers report/case views or
      their view-crumbs are dropped; crumbs show the project NAME, not id
- [ ] A5. Review (sonnet-5-5), fix round, commit

## B. Report states (blocker #2)
- [x] B1. Failed fetchRun/live/background refresh KEEPS the loaded report;
      full-page error only when !run; inline "refresh failed, retrying"
- [x] B2. Failed results refresh never empties the tree
      (loading && !rows.length guard)
- [x] B3. Live-settle never blanks defects/attachments tabs to Loading
- [x] B4. Same pattern swept: TestRunsView (poll fallback preserves
      groupRows; error keeps the table), CasesView, DashboardRuntime
      (DashboardRuntime is lane C's dashboards zone — left to that lane,
      flagged in the lane B report)
- [ ] B5. Review (sonnet-5-5), fix round, commit

## C. Dashboards (blocker #3 + major #8)
- [x] C1. saveAndLeave uses builder.normalized() — ONE PUT, one toast,
      one navigation
- [x] C2. One primary Edit button (tab strip wins); dedupe data-testid;
      the strip's right cluster is replaced while editing (design §3.4)
- [x] C3. Filter bar directly under the tabs (DESIGN.md §4.1)
- [x] C4. Empty board EmptyState with the Edit verb; "1 widgets" fixed
- [x] C5. Esc exits bare/TV mode; beforeunload while draft dirty;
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

## G. Nav rail polish + badges (USER PRIORITY — starts NOW, not gated on the rulings; user 2026-11-08 with screenshots)

User wording, verbatim requirements:
- [x] G1. "In mini version, the open button should be ON the line (with
      a nice border around) between logo and Project. Now the mini menu
      width is too wide." (straddle the rail/content divider, bordered
      affordance; narrow the mini rail; center icons — ~50% dead width
      today)
- [x] G2. "Settings and info needs to be on the bottom" (pin the
      storage/settings/help group to the rail bottom)
- [x] G3. "When open show the info text, not the button" (expanded rail
      shows the version/commit text inline, no tooltip-button round trip)
- [x] G4. "Info tooltip is cut off (see image 2). Does info work on tap
      on mobile?" (fix the right-edge clip; verify touch: tap toggles,
      tap-away closes)
- [x] G5. "With full width (normal menu), there is still a scrollbar on
      the bottom, but there is plenty of space for the nav text,
      actually you can even reduce width a bit." (kill the horizontal
      scrollbar — matches audit finding; slim the expanded rail)
- [x] G6. "Add badges for new content (e.g. testruns, test cases,
      defects, storage too high). Some should go away as soon the user
      visited it (e.g. new testruns), other stay until 'fixed' (e.g.
      defects). Might have warning and error level (e.g. storage)"
      — levels: new (count, clears on visit), sticky (stays until
      fixed, e.g. open defects), warning + error (storage thresholds);
      intent tokens not status hues; mini rail = dot/count on icon,
      expanded = count beside label. USER REFINEMENT (2026-11-08,
      mid-flight): in mini view the badge is a DOT ONLY on the icon
      (no count text, no number) for every level; the count text
      appears only in the expanded rail beside the label; warning/
      error dots carry the level via intent color, a plain "new" dot
      uses the standard accent; aria-label carries the full meaning
      (e.g. "3 new testruns") since the dot alone carries no magnitude
- [x] G7. "Use impeccable and ux designer (opus) to verify it when
      finished." (implementation lane runs the impeccable workflow;
      Opus plan-mode verification pass before commit)

## OWNER ADDITIONS (2026-11-08)
- "Probably even more then just the 10 should be implemented" — the
  just-below-top-10 tail joins the wave scope (pill chips, em-dash sweep,
  spacing rhythm, naming cleanup, skeleton variant, dead ends, toast
  a11y): fold into lanes E/F where zones fit, ledger the rest.
- "Also let opus review the left navigation menu (mini and normal,
  toggle button)" — an Opus review of the nav rail AFTER lane G's fix
  round lands.

## User decisions (ALL RULED 2026-11-09 — recorded verbatim in proposal.md)
- [x] Ruling 1: last-board restore vs DESIGN.md "never across sessions"
      — RULED "Go to default view": localStorage restore REMOVED
      (DELIVERED by lane C: DashboardsShell no longer writes it, the
      store never reads it, stale keys are cleaned up; specs updated)
- [x] Ruling 2: .tor-type-v1 11px → raise to 12 or parity exception —
      RULED (auxiliary metadata may stay 11px; content text min 12);
      delivery owned by lane E
- [x] Ruling 3: grid-template-rows collapse animation — RULED "Keep"
      (sanctioned exception); lane E
