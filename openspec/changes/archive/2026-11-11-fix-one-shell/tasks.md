# Tasks

- [x] 1. M4 shell: App.vue always shows the topbar trail (CRUMB_OWNERS
       retired; meta.hideCrumbs stays); project select only where a
       project is in scope (M10's placeholder root fix)
- [x] 2. M4 run segment: `stores/runContext.ts` (id-keyed loaded run
       details); the report writes its run, the compare view writes its
       current run; App.vue renders the RunSwitcher trail tail on the
       report route and the run-name link + Compare leaf on the compare
       route
- [x] 3. M4 panes: the report's and RegistryLane's in-pane crumbbars
       render only on bare mounts (?nav=0); compare's crumbbar is
       replaced by the topbar trail + the new "Compare" h1
- [x] 4. M4 h1 law: RunOverviewView title h1 -> h2; ComposedResultDetail
       `headingTag` prop (default h2; ReportExternalView passes h1);
       h1count = 1 on every swept route
- [x] 5. M5: `composables/useScrollFades.ts` (extracted from
       DefectView); the report's pane tabs scroll with edge fades;
       DefectView re-points to the composable
- [x] 6. M10: Milestones in NAV_ITEMS (project group) + the
       `milestone` TorIcon registry entry (Lucide; documented)
- [x] 7. C2: `components/ResourceState.vue` + `errorStatus` in
       errorText.ts; adopted at the report boot error, the compare load
       error, the case detail error, the defect detail error, and
       NotFoundView (h1 for all)
- [x] 8. Specs: update the pinned contracts (primitives nav list,
       compare/report/defects crumb tests); a oneShell spec covering the
       trail-visibility law, the h1 law, the global-page select rule,
       and ResourceState's two modes
- [x] 9. Gates: `pnpm vue-tsc -b && pnpm vitest run` green; `just check
       fast` clean; the sweep harness re-run against the scratch server
       (8891) with screenshot pairs at 1440 + 375 in both themes
       (lane note: `just check fast`'s internal/server package cannot
       finish inside its timeout while the concurrent security lane's
       race battery saturates the shared box — every other package ok,
       every flagged server test green when run focused)
