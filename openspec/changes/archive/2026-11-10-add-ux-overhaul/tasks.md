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
- [x] E1. TorIcon registry re-pointed to allureIcons (Lucide fallback)
      — 36 concepts now render the package's own icons via PreactIsland+
      SvgIcon (sizes via inline style for our density scale); 33 stay
      Lucide (counts corrected by the E-review fix round — the lane
      report and the original tick here said 39/27) with the absence
      verified against 3.22.1 (no plain download, no chevron-left, no
      kebab, no trash/pencil/star/tag/filter/users/pin/lock/activity/
      text-wrap; paired concepts keep one language; the full Lucide
      roster is pinned exactly by the spec). Pinned by
      web/tests/torIconRegistry.spec.ts.
- [x] E2. One icon per concept — the registry is the single source;
      unicode glyphs REPLACED in editable files: SpacesSection ×,
      ReportDefaultsForm ↑↓/✕×3, FilterGroupsEditor ×, DashboardView ×,
      CaseDetailView ↗, TracebackView's direct Lucide TextWrap import
      routed through the registry ('text-wrap'). TestRunTable's × are
      string math (not icons); TagLabelPopup's ↑↓ are comment docs.
      ZONE CONFLICTS left to owning lanes: StateStepper hand-drawn
      regressed SVG + DefectsView/DefectCompareView/RegistryRow glyphs
      (defects v2 lane runs there NOW), TestRunReportView ×/✓/▾/↑↓
      glyph bodies + DashboardsManage ⋯ (read-only landed lanes).
- [x] E3. The 4 undefined CSS vars: --color-danger, --color-border,
      --color-border-focus defined as dynamic aliases at the brand
      seam (brand.css) so the read-only report view resolves correctly;
      editable use-sites migrated to canonical names
      (SpacesSection --color-intent-danger-text, TestRunTable
      --color-border-default); the 4th (--color-intent-danger in
      PatternEditor) was already fixed by the defects lane.
      status-hue-as-intent → --color-intent-*: 57 declarations migrated
      in 40 editable files (error/danger/bad states, confirm strips,
      toast error+success, aria-invalid, warnings→intent-warning,
      storage soft-quota→warning, milestones .statusword.released→
      success). Gate: web/tests/intentTokenMigration.spec.ts. ZONE
      CONFLICTS ledgered (left to owning lanes): components/dashboards
      ×6 files, views/DashboardsManage+DashboardsLanding+
      DashboardBoardView, TestRunReportView ×6, CasesView .badge.stale,
      DefectCompareView, defects IssuesTab/CaseRunGroups, analytics
      LastRunsStrip/MilestoneSourcesCard (~28 decls).
- [x] E4. AttachmentChip: #fff frame → var(--color-bg-primary) with the
      srcdoc light body matched to it; srcdoc font fix — var() literals
      replaced by tokens RESOLVED from the chip element at build time
      (13px body/12px code inside .tor-type-v1, 14/13 on app-scale
      surfaces); ECharts palette now reads the reactive useTheme signal
      (no staleness after a theme toggle).
- [x] E5. THE RULING, restated verbatim: "For some text 11px might be
      okay, e.g. small subtitle with id or so. All relevant text should
      be min 12." Delivered via --tor-text-min (12px floor, kept at 12
      inside .tor-type-v1; = --tor-text-2xs app-wide so shared report
      components render unchanged on app-scale surfaces). All 59
      report-root uses classified; 25 CONTENT uses rose to the floor,
      34 AUXILIARY stayed at 11px. Per-use classification:
      CONTENT (→ min): TestRunReportView rp-inline-retry (action),
      rp-defect-state (state word), rp-pop-hint + its code (guidance),
      rp-badge (count values); CompareSection sec-changed,
      stage-changed, step-inside (diff counts), step-params-mark
      (action), step-params-row (param values), stage-flag (one-sided
      flag); ComposedResultDetail err-message-hint (guidance), dimchip
      (dimension values); AttachmentPairView pair-flag (diff verdict),
      pair-teaser-line (diff reading text), pair-openhint (action);
      RunGlobalsFold rgf-trunc (guidance), rgf-pending-flag (state);
      TreeNodeRow retry-count; TextCompare tc-changed; StepRows
      step-param + params-inline (values); AttachmentsSection
      attsec-changed; AttachmentChip att-flag (state); CollapsibleSection
      csec-count (value).
      AUXILIARY (kept 2xs/11px): side/column captions (cv-side-label,
      prop-header, tc/dr-col-label, pair-thumb figcaption), attribution
      + tertiary meta (rp-fail-since, rp-att-from, trow-sub, rgf-env,
      clist-sub, ph-sub, tag-chip/hdr-chip, row-compare 'vs', tree-cap-
      max), muted "identical/same" annotations (sec-same, stage-same,
      step-samecount, tc-same, attsec-same, att-cmp-same-hint),
      uppercase micro-captions (donut-label, count dt, cmp-meta dt),
      glyphs/carets (rp-caret, step/stage/tree carets, tree-menu-check,
      step-none, tlp-check, ord index numerals).
      Gate: web/tests/reportTypeFloor.spec.ts (exact per-file ledger).
      Parity pairs captured ours-vs-awesome for the FIVE covered views
      only — tree, detail, flat, history, pane-tabs (40 PNGs, both
      themes, 3 viewports; NO pairs for overview, compare, nav or
      settings icons — scoping corrected by the E-review fix round;
      "all canonical views" in the lane report was overbroad). The
      critic verdict + the six P2 anatomy notes are the durable record:
      PARITY-E.md in this change (allure-parity skill law 3 — pairs are
      transient/gitignored, the verdict is filed with the change).
- [x] E6. Review (fresh-context), fix round, commit — review verdict:
      FIX-FIRST, one MUST (the package SvgIcon's display:block broke
      every text-flow parent — fixed + Chromium-verified in cb2872c,
      pinned by the registry spec) + nine ruling-2 content-miss floors
      (also cb2872c); the five remaining minors ledgered below.
- [x] E7. REVIEW FIX ROUND (the five ledgered minors, dispatched
      2026-11-09; the review's wording carried verbatim):
      1. "The intent spec's selector-wordlist gate is weak
         (mutation-proven)" → REDESIGNED: no INTENT_SELECTOR heuristic;
         ANY --color-status-* reader must be explicitly ledgered
         (STATUS_TRUE per selector / PENDING_MIGRATION per selector /
         ZONE_CONFLICT per file with pinned hit counts); the five
         stragglers are deliberately absent — reverting any fails.
      2. The 5 intent-as-status stragglers CONVERTED per the intent
         law: CaseCommentsPanel .catt-miss + .cfile-x:hover and
         CaseMembersPanel .mremove:hover/:focus-visible →
         intent-danger; ImportPreviewDialog .op.add/.op.update →
         intent-success/intent-warning data marks (no dedicated
         diff-mark token exists — styles are landed, so the intent set
         is reused per the dispatch ruling); CompareResultsView
         .cmp-banner (a caution note, not a result status) →
         intent-warning. The review's verified status-TRUE list
         untouched (.stag.new-fails, td.num.ok, .mst-verdict, .run-dot,
         .ov-verdict, .rp-badge/.rp-btn.danger).
      3. Registry guard: every `<TorIcon name=…>` static attr, every
         ternary-result literal in :name=… expressions, and every
         icon: '…' literal in src/ must resolve in the registry
         (ECharts legend shapes in lib/dashboardCharts.ts exempt);
         registry counts pinned exactly (36+33).
      4. Ledger counts corrected: 36 allure / 33 Lucide (was 39/27).
      5. Parity record filed durably: PARITY-E.md (critic verdict +
         the six P2 anatomy notes); the E5 parity claim scoped to the
         five actually-captured views.

## F. Error copy + a11y overlays (majors #6 + overlay half of #10)
- [x] F1. One errorText(err) helper (message + guidance) used in
      toast.error and ErrorState — lib/errorText.ts (errorText +
      failText; guidance capitalized into its own sentence, never a
      doubled period). Migrated in the editable zone: every settings
      section (17 files), cases (CasesView/CaseDetailView + comments/
      members panels), milestones (milestones.ts re-exports; table,
      view, combobox, unassigned lane), storage, login (guidance line
      under the error), SavedFiltersMenu. ErrorState gains its guidance
      prop at CasesView/CaseDetailView; load errors stop dropping it.
      Pinned by tests/errorText.spec.ts. NOT migrated (owner lanes,
      ledger): report components, TestRunsView (B), dashboards,
      defects.
- [x] F2. Outages never read as empty — in this lane's zone: CaseDetailView
      drops the mutes .catch(()=>[]) (a mutes outage now surfaces as the
      load error, not "no mutes"); FilterGroupsEditor + SpacesSection
      render real error states instead of catch-to-empty; PropertyTypeRegistry
      keeps guidance on its error lines. DefectDetail/DefectsView/QueueLane:
      defects zone, left to that lane (ledgered).
- [x] F3. Focus-trap composable: composables/useFocusTrap.ts (the
      RunGlobalsFold contract: focus-inside-on-open, Tab wrap, guarded
      window Esc, focus return). RunGlobalsFold refactored onto it
      (behavior identical). Applied to FilterHelpDialog (Esc + trap +
      focus return) and SavedFiltersMenu (Esc + click-outside + trap +
      focus return + named save button + labeled name input). NModal
      surfaces (MyTokens/ImportPreviewDialog) already trap via
      naive-ui. AttachmentChip fullscreen: report zone, left to lane B
      (ledgered). Pinned by tests/useFocusTrap.spec.ts.
- [x] F4. Named icon buttons (SavedFiltersMenu save button); tree roving
      tabindex + role=tree + aria-level (ResultsTreeSidebar/TreeNodeRow,
      one tab stop: focus-tracked, selection fallback, collapse/reload
      reset; the flat list keeps its own cadence) — pinned by
      tests/treeRoving.spec.ts; token reveal non-dismissable (MyTokens:
      mask + Esc cannot lose the one-time secret); window.confirm ×14
      in this zone → ConsequenceStrip inline confirms (10 settings
      sections, CaseDetailView purge delete, MilestonesTable transition/
      merge/delete). DashboardView/DashboardsManage confirms +
      MilestoneSourcesCard + analytics: owner lanes (ledgered).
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

## H. Owner round 2026-11-09 (post-demo): the nav rail + the project overview (THIS LANE)

Owner wording verbatim in proposal.md §"Owner round 2026-11-09"; spec
delta: specs/ui-refactor/spec.md (ADDED requirements).
- [x] H1. "the logo needs to be centered, move everything to the
      right" — DELIVERED (expanded rail): the brand row centers in the
      220px rail (measured center delta 0.5px), nav rows right-anchored
      [label][chip][icon] with a crisp 18px icon column at the divider
      (web/src/App.vue; NavBadge drops its auto margin — the row owns
      the anchor). Mini keeps lane G's ratified centered grammar.
- [x] H2. "increase icons (and text size in normal mode) as well" —
      DELIVERED: expanded icons 16→18px, labels 15→16 (--tor-text-md),
      rows 7→8px block padding; mini stays 16px (ratified).
- [x] H3. "The server info 'tooltip' is vertical" — ROOT CAUSE found
      and fixed: `left: calc(100% + 10px)` puts the abspos tip beyond
      its containing block → negative available width → shrink-to-fit
      resolves to MIN-CONTENT, which `overflow-wrap: anywhere` makes
      ONE CHARACTER (vertical text). Fix: `width: max-content` (capped
      by the existing max-width); measured 279px single-line at 1440px
      (web/src/components/nav/NavInfoItem.vue).
- [x] H4. "Do not use question mark icon, but (i) info" — DELIVERED:
      the build stamp's concept is `info` (allureIcons
      lineGeneralInfoCircle) in BOTH forms; `help` no longer referenced.
- [x] H5. "It also moves (the three icons on the bottom) … measure both
      positions, it is not allowed to move up or down" — MEASURED with
      Playwright against the seeded journey server (1440x900): tail
      rows and the info button have IDENTICAL bounding boxes before /
      after opening the popover (mini.tailMOVED=false,
      mini.infoBtnMOVED=false); the popover overlays (abspos, pinned by
      tests/navRailOwnerRound.spec.ts: the open state may only toggle
      the tip's class, never insert/move a node).
- [x] H6. "In the project overview I just wanna see the project cards,
      not recent run cards. The project name is the most important,
      mabe add a small tren graph or dots (I prefer graph with pas
      courve ..) And the circle with the latest number" — DELIVERED
      (web/src/views/DashboardView.vue): the recent-runs rail is GONE;
      cards carry the NAME hero (19px/600), a teal pass-rate polyline
      (the MetricSparkline geometry, unboxed — no nested card; lone dot
      at one run; nothing before the first), and the CIRCLE: an SVG
      ring whose arc = latest pass rate and hue = latest verdict
      (status-TRUE, ledgered in tests/intentTokenMigration.spec.ts),
      number centered; trend derives from the per-project runs probe
      (limit 12, newest first — /projects/{p}/trend does not exist; the
      dashboards verdict-trend surface lacks the run verdict); the list
      view keeps its columns. Vision-critic rounds on light+dark
      screenshots passed (rails + popover + overview).

### OWNER RULING 2026-11-10: the change closes

- D1-D4 are SUPERSEDED by add-defect-view-refactoring (the V3 waves the
  owner drove: undo-nav, deferred handling, bulk confirm, and the defect
  keymap which landed as its own lane at 2f64205) - recorded, never
  double-worked ("yes archive").
- A5/B5/C6/F5 (the per-slice review rituals): satisfied by the wave
  reviews that shipped those slices (the E-round reviews, the F-review
  with its contested-cases fix lane, the shell/nav reviews at
  5ddb8cd/fd07ce0/18cd767) - the Opus full-UI audit ran as the v2.1
  sweep with its four fix waves landed.
