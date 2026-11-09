# add-dashboard-refactoring: tasks

Slice A (quick wins, design §7) — this lane. Slices B–E follow in later
lanes (tasks appended as they start).

## Slice A — theme/charts, type, nav, project dashboards, edit visibility

- [x] 1.1 brand.css dark text lift (`--color-text-secondary` #b8c2c1,
       `--color-text-muted` #94a09f) + the SYNCED copy in
       internal/reports/assets/brand.css (design 6.1)
- [x] 1.2 echartsCore `chartChrome` (resolved CSS vars via
       getComputedStyle) + registered `tor-light`/`tor-dark` themes +
       re-registration on scheme flips (`useChartTheme`) (design 6.2)
- [x] 1.3 `SERIES_EMPHASIS` (blur 0.55) spread into every bar/line
       series + pie emphasis/blur; MetricPlot injects the floor
       runtime-side (design 6.5)
- [x] 1.4 `categoryAxisLabel` auto rotation 0/45/90 by measured width +
       `runLabels` title/date/title+date rich text; reactive scheme
       passed into the builders (design 6.4)
- [x] 1.5 `:theme` on every VChart mount (WidgetRenderer, MetricPlot,
       RunOverviewView ×2, AttachmentChip ×2; MetricSparkline is pure
       SVG — no VChart, noted in the report)
- [x] 2.1 tokens.css type scale: 2xs 12 floor, xs 13, sm 14, base 15,
       md 16, lg 19, xl 24, kpi 34; row height 34; line-height tokens
       (design 6.3)
- [x] 2.2 `.tor-type-v1` parity pin on the 4 report roots
- [x] 2.3 Naive UI fontSize overrides (15/14/13)
- [x] 2.4 the hard-coded font-size sweep: 230 declarations across 56
       files → tokens (design 6.3; the design's 232 count included 2
       token-internal definitions)
- [x] 2.5 the lint: eslint `tor/no-raw-font-size` (vue style + inline
       styles) + the vitest fontSizeLint spec (css coverage, shared
       allowlist)
- [x] 3.1 nav.ts drops Projects; FIRST_SECTION = dashboards (design 1.1)
- [x] 3.2 routes.ts `/` → AppLanding resolver (pref → lastProject →
       projects[0] → overview) (design 1.3)
- [x] 3.3 App.vue: switcher footer "All projects" + placeholder when no
       project; switchProject lands on dashboards; lastProject write
- [x] 3.4 the nav contract test updated (primitives + badgesAndNav)
- [x] 4.1 the New-dashboard popover (name / start-from / visible-to,
       maintainer gate + hint, scope default per design 2.5)
- [x] 4.2 Publish to project + Make a personal copy (list row and board
       header menus) + Edit a copy on non-maintainer project boards
- [x] 5.1 `--tor-grid-*` tokens (lane/line/target) both themes,
       documented in DESIGN.md (design 3.2)
- [x] 5.2 the visible lattice: measured column geometry, fade-in, 6
       spare rows, dashed outline
- [x] 5.3 the always-on 32px edit bar (grip/title/Configure/Duplicate/
       Remove; drag-allow-from), selection outline + aria-selected
- [x] 5.4 SPIKE grid-layout-plus resizeOption: PASS — the prop spreads
       after the built-in edges (verified in dist source); visible
       corner grip + right/bottom edge strips shipped through it
- [x] 5.5 placeholder drop-target styling + the live size badge (8 × 5,
       grid units) + gesture lift/opacity + 200ms neighbor reflow
       (transform only)
- [x] 6. DESIGN.md: type scale, parity pin, row height, dark text lift
       (measured deviations), `--tor-grid-*`
- [x] 7. spec delta: specs/dashboards/spec.md (this change)

## Slice B — IA (store, shell + nested routes, tabs, prefs)

- [x] 8. stores/dashboards.ts (list/defaults/tabs/canShare + resolution
      rules per design 2.4) — the 2.x lane. Delivered: per-project
      list/templates/projectDefault/projectTabs + the `dashboards` user
      pref and the maintainer gate; the resolution getters EXACTLY per
      design (tabs = user ?? project ?? position-fallback, filtered to
      visible, default first; defaultId = user ?? project ?? tabs[0];
      landing = session-restored else defaultId); stale ids skipped at
      read + pruned on write; single-flight loads; LRU eviction under
      the server's 4 KiB KV value cap; localStorage mirror fallback
      when /me/prefs is refused. VERIFIED server state: both keys pass
      as open-KV JSON ≤ 4096 bytes today (internal/query/settings.go
      validateSettingValue — unknown keys pass); the value-shape
      validation is the NOTED orgs-slice-2 follow-up (internal/* is
      their zone)
- [x] 9. DashboardsShell + nested routes (board, board-edit,
      dashboards-manage) + DashboardTabs (design 2.1–2.3). Delivered:
      the shell with the always-mounted tab strip + 120ms opacity
      crossfade; '' = the landing resolver (session restore else
      defaultId, template-picker empty state when no boards); manage =
      the old list view (inline delete confirm, never window.confirm);
      edit IS a route with the onBeforeRouteLeave inline confirm bar;
      ProjectHomeRedirect collapsed to a plain replace (resolution
      moved into the shell); DashboardTabs with the full tablist a11y
      contract, home/me glyphs, More popover (Pinned/Project/Personal,
      pin toggles, + New + Manage footer), the context menu (Set as my
      default / Set as project default (maintainers) / Unpin /
      Duplicate / Publish to project / Make a personal copy / Copy
      link), drag + Alt+Arrow reorder persisting to user tabs, and the
      2px FULL underline active law. Open fullscreen renders DISABLED
      in the context menu (slice D ships the standalone view); the ⟳
      refresh and ⛶ controls are slice D
- [x] 10. prefs: user `dashboards` key + project `dashboard_tabs` +
      server shape validation (design 2.3). Client side DELIVERED (see
      8): both keys against the existing prefs/settings APIs, shapes
      enforced client-side (≤ 20 ids ≤ 64 chars; the user map LRU under
      4 KiB). SERVER shape validation NOT done — internal/query/
      settings.go is orgs-slice-2's zone (follow-up noted there: reject
      `dashboard_tabs` non-arrays > 20 and `dashboards` values over
      4 KiB or off-shape; the planes currently accept any JSON ≤ 4 KiB)
- [x] 10b. scope moves ride the new shell (design 2.5): Publish to
      project / Make a personal copy / Edit-a-copy wired through the
      tab context menu, the tab strip's Edit cluster, the board header
      menu, and the manage row menu (all through the store, the
      canMaintainProject gate). The full edit-mode settings panel
      (visibility field inside the builder) rides slice C's builder
      split
- [x] 10c. specs: dashboardsStore.spec (18→23: resolution + prefs +
      gates + the fix-round plane-policy/LRU-order/local-hydration
      suites), dashboardTabs.spec (18→19: the a11y contract + menus +
      reorder + the overflowed-tab index test), dashboardShellRoutes.spec
      (11→13: nesting, landing, session restore, the unsaved-draft
      guard, the /edit non-maintainer route gate + maintainer keep);
      dashboards.spec / boardRouteGuard.spec / journey nav+dashboards
      updated to the new IA (nav.e2e also fixed the stale slice-A
      Projects-first assertion)
- [x] 10d. FIX-FIRST review round (5 defects + smaller): plane switch
      ONLY on 401/403 (ApiError.status; a 500 keeps the server plane and
      surfaces false — callers toast); the local plane is reactive +
      hydrated (prefsFor reads the state map; loadPrefs folds every
      mirror in, so a reload never wipes saved tabs); TRUE LRU (the
      touched project re-inserts after the build loop — touch A,B,A,C
      now evicts B); reorder maps through FULL-list indexes (an
      overflowed/appended tab moves the right board, boundaries clamp);
      drag gains draggable=false + post-drag click suppression;
      NDropdown separators are type:divider; the roving tabindex keeps
      a tab stop when the active board is not in the strip; the /edit
      route itself gates non-maintainer project-board edits (redirects
      to the view; the Edit-a-copy button owns the fork); one prefs
      GET per pinia (single-flight promise) instead of one per racing
      project load

## Slice C — doc v2, filters, config panel, keyboard, undo

- [x] 11. 24×40 grid + migration (client + server + templates, design
      3.1). Delivered: lib/dashboardLayout.ts (constants, firstFit,
      migrateDoc) + the store migrating at load/upsert; the builder
      saves v2; DashboardRuntime renders repeat(24, minmax(0,1fr)) /
      40px rows / 12px gap. SERVER (internal/query/dashboards.go — the
      rbac lane verified NOT editing internal/query before the touch):
      version 2 accepted (x∈[0,24), w∈[1,24], x+w≤24, h≤44), v1 saves
      meet the v1 bounds then migrate; reads normalize v1 rows to v2 at
      scan; templates rewritten as v2. DEVIATION FROM THE LITERAL
      FORMULA (design 3.1 says round(n*72/40)): the y/h scale is
      PIXEL-TRUE 84/52 — the literal formula ignores the 12px gap and
      drifts ~6% with depth, breaking the design's own ±1-row golden
      bound at y=7; both migrations carry the pixel scale, golden-
      tested client (dashboardLayout.spec) and server
      (TestDashboardMigrationGeometry) side
- [x] 12. filter layers + DashboardFilterBar (design 4). Delivered:
      lib/dashboardFilters.ts (andCompose with OR-group parenthesizing,
      composeWidgetQuery, selectionFromQuery ?v.*/?filter/?from/?to,
      deviatesFromDefault with rolling-window tolerance, presetRange),
      DashboardFilterBar.vue (pinned lock chips + tooltip, quick-var
      dropdown chips fed by the facets query scoped by pinned, the +
      Filter ad-hoc popover on the SHARED FilterBuilder with Pin to
      dashboard in edit mode, the time-range picker, Reset on
      deviation, the single-+ Filter collapse). Runtime composition:
      DashboardRuntime composes per-widget (metric sources join time
      only — the server takes dims, not RSQL), keeps last data + dims
      0.6 + the 2px hairline, drops stale responses via the sequence
      id, and marks opted-out widgets ("Ignores time range"). Doc v2
      types + validation: filters (pinned parses, vars ≤ 6 shaped keys,
      time preset/range), widget.display enums,
      query.ignoreDashboardFilters ⊆ {vars,adhoc,time}, doc.refresh
      (30–86400s, slice D reads it). The cannot-widen contract tested
      exhaustively over the toy selection space
      (dashboardFilters.spec) + server-side validation matrix
      (TestDashboardDocV2)
- [x] 13. WidgetConfigPanel upgrade + builder split + first-fit
      (design 3.4). Delivered: DashboardGridEditor (glp on v2 with an
      OWN layout array synced draft⇄glp through guarded watchers — glp
      clones + compacts the prop, so a computed wired into v-model
      fights its loop; vertical-compact OFF so arrow moves are
      precise), WidgetConfigPanel (FilterBuilder reuse + the
      "Also filtered by" pinned line, group-by NSelect over registry
      keys + label kinds from /settings/label-kinds, the Display
      section storing widget.display, per-layer opt-out checkboxes),
      DashboardSettingsPanel (name, visibility note, pinned + quick
      filters ≤ 6, default time range, auto-refresh default, set as
      project default gated, delete with an INLINE confirm),
      WidgetPalette (a popover LIST, never a card grid),
      composables/useDashboardDraft (50-op snapshot history, safe
      restore, v2 normalization). First-fit placement + selection +
      config-open + scrollIntoView + the 320ms accent pulse (reduced
      motion: a static outline). Config previews debounce 400ms IN
      PLACE; the builder's edit bar carries Editing name · Unsaved
      changes · + Add widget · Dashboard settings · Cancel · Save with
      Ctrl+S / Ctrl+Z / Shift+Z global keys; a save 400 selects the
      NAMED widget via selectWidgetFromError
- [x] 14. keyboard move/resize + undo stack + live-region announcements
      (design 3.3). Delivered: the §3.3 contract on the grid items
      (tabindex + role=gridcell + aria geometry), arrows/Shift+arrows
      with min-size clamps and collision denial, Delete + undo toast,
      Enter config, Esc deselect-never-discard, the polite live region
      ("moved to column N, row M", blocked/grow announcements), the
      50-op history with redo, all golden-tested in
      dashboardKeyboardUndo.spec

## Slice C — FIX-FIRST review round (delivered)

- [x] U1. the severed display pipe: WidgetRenderer never passed
      widget.display into the builders — ChartContext carries display
      now (xLabels forces the rotation, runLabel forces the label mode,
      legend hide/show; metric-line legend included); wired through
      every builder + golden-tested in dashboardDisplay.spec (the
      override CHANGES the option the chart receives)
- [x] U2. left/top resize: .tor-rz-l/.tor-rz-t handles + edges config +
      hit strips + cursors (glp adjusts x/w and y/h together natively);
      keyboard Shift+arrows keep right/bottom semantics (left/top ≡
      move on the keyboard)
- [x] 1. clampRect clamps x against the rect's OWN width (x + w ≤ 24,
      also after resize) — the old min-width clamp let a wide widget
      land past the right edge and fail the server save; edge tests in
      dashboardKeyboardUndo.spec
- [x] 2. Shift+Left/Up SHRINK (floored at the type minimum, x/y never
      move); Right/Down grow — the old code moved x and grew both ways
- [x] 3. the item keydown guards e.target === e.currentTarget — inner
      buttons keep Enter/Delete (test included)
- [x] 4. the toast store gained an ACTION API (a button in the toast,
      8s TTL); Delete wires Undo → undo(); tested through the store
- [x] 5. the ±1-row claim relaxed to the precise bound (one row PLUS
      accumulated floor inflation of stacked min-height widgets,
      ≤ 20–26px each) — documented in both migrations, deep-stack
      goldens BOTH sides (h=2 stack: exact ±1 row at depth 24; h=1
      stack: the 52 + 20·i bound, monotonic-down compaction)
- [x] 6. andCompose parenthesizes EVERY layer unconditionally;
      unbalanced-paren layers ride verbatim for the server's per-widget
      400; the cannot-widen test got the REAL grammar (top-level , →
      or-branches, ; conjuncts, parenthesized groups) + the structural
      single-chain assertion via fromRsqlChains
- [x] 7. the time layer INTERSECTS the widget window (from = max,
      to = min, empty intersection collapses to a zero-width instant) —
      the narrow-only law; spec delta + docs reworded (design 4's
      "override" narrowed per the review)
- [x] 8. the builder's global Ctrl+Z/Ctrl+S skip input/textarea/
      select/contenteditable targets
- [x] smaller: addWidget uses lib firstFit (no local re-run); the
      gesture checkpoint lands on the FIRST move/resize event (the
      drag-undo test proves the PRE-gesture state restores — the old
      @moved checkpoint was a no-op undo); server migrateDocV1 returns
      a FRESH doc (the caller's pointer is never mutated — pinned by
      TestDashboardMigrationGeometry)

## Owner UX batch 1 (live-demo feedback — user-law, delivered)

- [x] 1. dsh_ id prefix: internal/ids gained NewWithPrefix +
      PrefixDashboard (no prefix minter existed — the dispatch's
      premise; the additive constants live in ids.go as expected) and
      CreateDashboard mints prefixed ids (template instantiation rides
      the same create). Legacy unprefixed ids stay valid; pinned by the
      CRUD-scoping create test
- [x] 2. breadcrumb: the project crumb shows the project NAME
      (projectLabel reads the projects store, id fallback), the
      Dashboards segment is a LINK into the section (same quiet style
      as the Projects root), and a FOURTH segment — the active
      dashboard — rides the crumb (stays the board name on board-edit:
      edit is the shell's state)
- [x] 3. dashboard selector: data-testid=dashboard-switcher on the
      fourth crumb segment (the project-switcher pattern), listing ALL
      visible boards, selecting navigates to the board route
- [x] 4. charts icon on the Dashboards crumb segment (the left-nav
      item already carried it — nav.ts unchanged)
- [x] 5. landing memory: the lastProject write is now IMMEDIATE
      (initial load counts); the shell writes localStorage
      testorama.lastDashboard.<project> beside the session mirror;
      landingId resolves session restore → cross-session lastDashboard
      (when visible) → defaultId — spec scenario updated

## Owner UX batch 2 (sidebar/chrome — user-law, delivered)

- [x] 1. the collapse toggle carries the DOUBLE chevron (« collapses
      leftward when expanded, » expands rightward when collapsed);
      the collapsed rail is [logo][toggle] side by side (the nav-head
      NEVER stacks — mini or the 860px breakpoint), icons below
- [x] 2. Storage + Settings are the separated "not commonly used"
      tail, pinned at the rail bottom (nav-tail, above the stamp); the
      BuildBadge text stamp is REPLACED by an info-icon button with a
      proper tooltip (hover/focus opens, Escape dismisses,
      aria-describedby, transform/opacity motion, reduced-motion off)
      — the nav.e2e journey assertion updated to the tooltip contract
- [x] 3. THE ICON-LOCK LAW: the item icons sit at a FIXED left inset
      (state-invariant paddings; the mini state only clips the labels
      out of flow — no centering rules anywhere); the rail width (76px
      collapsed) animates through the grid-template-columns transition
      (never the icons), snapping where unsupported

## Slice D — fullscreen, TV, same-origin embed (design 5.1–5.2)

- [x] D1. the bare board `?nav=0`: App.vue embedMode gains the board
      route check (the report's derived-bare pattern); the shell hides
      the tab strip for that route; DashboardBoardView swaps its normal
      header/filter bar for the slim 40px BoardBareHeader (name,
      read-only filter chips incl. pinned/quick/ad-hoc/time, the
      updated stamp + live dot, Exit + browser fullscreen with
      aria-pressed state). Delivered: components/dashboards/
      BoardBareHeader.vue; Exit keeps every filter param, drops
      nav/tv
- [x] D2. TV mode `&tv=1`: --tor-dash-scale 1.25 on the board root —
      widget text + KPI values through calc() on the tokens
      (WidgetRenderer), ECharts fontSize through the scaleFontSizes
      option walk (canvas cannot read CSS vars; components/dashboards/
      tvScale.ts); every interactive affordance hidden (the widget ⋯
      menus); the header AUTO-HIDES after 3s without pointer movement
      (transform/opacity via the motion tokens — 0ms under reduced
      motion; :focus-within always keeps it visible; fixed overlay so
      the board never reflows)
- [x] D3. auto-refresh: the ⟳ tab-strip control (Off/30s/1m/5m/On run
      finish) writing ?refresh= (shareable; 'off' collapses only with
      no doc default); `?refresh=<sec>` min-30 clamps over the doc
      default (dashboard settings' Auto-refresh field); the composable
      boardRefresh.ts owns the cadence timer + the SSE subscription —
      interval modes trigger on a finished testrun in the project, run
      mode rides the lifecycle onResume true-up (the polling
      fallback's only signal), off subscribes to nothing; the trigger
      bumps a generation the runtime watches through the SAME
      seq-guarded load (stale responses still drop — never fights the
      store's sequence id); markBoardRefreshed feeds the header stamp
- [x] D4. focus in place: the widget ⋯ menu (view mode only — never
      TV, never solo) offers View larger (pushes `?focus=<wid>`; the
      runtime renders the widget across the full board area, data
      already loaded, Esc/Back/visible-exit return, defaultPrevented
      guards the Esc an open menu consumed) and Copy embed code (the
      iframe snippet with the ?nav=0 widget URL + escaped title, via
      the clipboard + toast fallback)
- [x] D5. the single-widget route: /projects/:p/dashboards/:id/widgets/
      :wid (name board-widget, meta.bare — TOP-LEVEL, not a shell
      child: the bare surface owns its viewport); BoardWidgetView
      renders the widget SOLO (the fetch covers exactly one widget),
      optional title (?title=0 hides), inherits the URL filter grammar
      + refresh, and ?theme=light|dark forces the scheme (the viewer's
      mode restores on leave)
- [x] D6. the tab-strip fullscreen menu item UN-DISABLED (navigates
      ?nav=0, a clean slate for another board, filters riding for the
      active one) + the ⛶ strip button; the tab context menu's
      disabled marker removed
- [x] D7. specs: boardFullscreen (14 after the fix-first round: the
      bare route strips chrome, the read-only chips, Exit, the stamp,
      TV scale + affordance hiding + the auto-hide, focus + Esc + the
      menu path, the text-entry Esc guard, the unknown-focus state),
      boardRefresh (10: the ?refresh grammar, the cadence timer, the
      narrowed SSE triggers, the off no-subscription spy, the
      seq-guard non-fight),
      boardWidgetView (6: the solo route + not-found states, the
      inherited filter composition, ?title=0, ?theme restore, the
      cadence); dashboardTabs extended (fullscreen enabled +
      navigates, the ⟳ control URL contract, the ⛶ button)
- [x] D8. docs: the dashboards how-to's fullscreen/TV/auto-refresh +
      focus/embed sections; the new share-a-dashboard page + the
      zensical nav; DESIGN.md documents --tor-dash-scale; the spec
      delta above

## Slice D — FIX-FIRST review round (delivered)

- [x] 1. the missing TorIcon import in WidgetRenderer (the ⋯ menu
      button rendered an unresolved component placeholder — main.ts has
      no global registration)
- [x] 2. "OFF subscribes to nothing" made TRUE: the live-store
      subscription gate now includes the mode (off boards/embeds hold
      NO SSE connection; a mode flip re-subscribes through the same
      watch) — spy-pinned (live.subscribe never called in off, once
      after flipping to interval). The run-mode trigger NARROWED:
      testrun.finished is the one frame both live modes trigger on (a
      started run never triggers a live-SSE board); onResume now fires
      only under the transport's POLLING fallback (its periodic
      true-up is the last signal there); the spec delta reworded to
      the narrowed contract
- [x] 3. the focus-Esc consequence-strip bug class: the window Esc
      handler guards TEXT-ENTRY targets (input/textarea/select/
      contenteditable) beyond defaultPrevented — FilterBuilder's
      suggestion dismissal (neither preventDefault nor stopPropagation)
      no longer drops the user out of focus mode; tested (Esc from the
      ad-hoc builder's input keeps focus; body-targeted Esc exits)
- [x] 4. minors: the stray leading space in the runtime's solo
      ternary; an unknown `?focus=` id renders the honest
      Widget-not-found state WITH the exit (never a silent grid
      fall-through — tested); the ?theme= localStorage note (a
      non-persisting override needs an ephemeral setter on useTheme —
      out of zone, noted in BoardWidgetView's comment); the
      .bare-head.tv.hidden pointer-events:none belt

## Slice E — share links, security-critical (design 5.3)

## Per-slice ship gates (every slice)

- [x] docs: how-to build-a-dashboard page + zensical nav (shipped with
      slice C; the spec delta shipped slice A and is EXTENDED for
      slices B/C in specs/dashboards/spec.md)

## Token-lint debt (found by the run-labels fix round, pre-existing at HEAD from slice D 77ca724)
- [x] T1. scripts/token-lint.sh fails at HEAD: --tor-dash-local referenced
      but only locally defined + 'defines --tor-* tokens' findings in
      BoardWidgetView, DashboardRuntime, tvScale.ts, WidgetRenderer,
      DashboardBoardView (blocks `just web test` step 1 + the committed-full
      gate) — fix the token definitions/usages, then pin token-lint in the
      web recipe so this cannot land silently again.
      RESOLVED AT HEAD (verified, no code change needed): lane E's
      brand-seam migration already moved --tor-dash-scale into tokens.css
      (:root, line 103) and removed the stray component-local definitions
      (BoardWidgetView now inherits from :root). `bash scripts/token-lint.sh`
      = OK (70 var() refs + 10 quoted refs all defined); the pin already
      ships in _web-test (justfile line 705) + committed-full (line 908).
