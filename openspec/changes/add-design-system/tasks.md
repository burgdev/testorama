# Tasks (add-design-system)

The source of truth is DESIGN.md in this change: §0 for the spec-review
rounds, §9 for slicing and phases, `zones.md` for **who owns which file
when** (it wins over any prose), §1 and §7.8 for file:line evidence, §8
for the follow-up rulings, and §11 for the owner calls. Every slice
follows THE PIPELINE LAW. The opus UX review is added on S1b, S2, S3,
S-N, S-L, S4, S5, S6 and S6b. The code review is opus for S1b, S2, S3,
S-N, S4, S6 and S6b, and sonnet for S1, S-L, S5 and S7.

## S0 spec review + preconditions
- [x] 0.1 Opus spec review of this change: round 1 at 7da64e9f returned FIX-FIRST (7 must, 8 should). Applied in DESIGN.md §0
- [x] 0.1b Re-review of the round-1 fixes (opus, fresh context) before S1 opens — round 2 at 91b43174 returned FIX-FIRST (5 must, 5 should + 1 stale glob). Applied in place; see DESIGN.md §0 (round-2 ledger)
- [x] 0.1c Re-review of the round-2 fixes (opus, fresh context) before S1 opens — round 3 at b73e1877 returned FIX-FIRST (4 must, 5 should). Applied in place; see DESIGN.md §0 (round-3 ledger)
- [x] 0.1d Re-review of the round-3 fixes (opus, fresh context) before S1 opens — round 4 returned FIX-FIRST (5 must, 2 should, all document fixes). Applied in place; see DESIGN.md §0 (round-4 ledger)
- [ ] 0.1e Short re-check of the round-4 fixes (opus, fresh context) before S1 opens — the round-4 verdict: once applied, a short re-check suffices to open phase A
- [ ] 0.2 Owner calls §11 answered or defaults accepted
- [ ] 0.3 Spawned changes created as specs: `add-web-scale` (zone `SCALE`; windowing depends on S2), `audit-web-a11y`, `add-command-palette` (carries its Go, sqlc and FTS migration pair under rule 5) (§8)
- [ ] 0.4 `scripts/check-design-zones.sh`: parses the `zone` blocks in `zones.md`. It fails on a `web/src` file with zero or two or more phase-E owners, on two slices of one phase sharing a file, and, given a slice, on a diff outside that slice's set. It runs green on the current tree. The orchestrator runs it at each phase start and before each lane commit

## Phase A
### S1 foundations (lib)
- [x] 1.1 `lib/entityId.ts`: the ENTITY registry (run, result, defect, suggestion, case, caseRevision, link; sessions and tokens are **not** kinds), `shortId`, `isEntityId`, `kindOf`
- [x] 1.2 Old identity libs become re-exports; `runNameTail` moves to `lib/format.ts`
- [x] 1.3 `lib/clipboard.ts` (`copyText`: secure-context API, else the `execCommand` fallback with its textarea mounted in `[data-tor-layer]` around the active element, focus and selection restored; resolves a boolean)
- [x] 1.4 `lib/stateTones.ts` (one defect-state / verdict tone map); one status label map in `statusPalette.ts`, read by StatusChip and StatusLabel (adds `unstable` to the chip)
- [x] 1.5 `EMPTY_VALUE` (+ the sr word "none") in `lib/format.ts`
- [x] 1.6 Unit tests: the law examples per kind, passthrough, short bodies, `kindOf` never infers case; clipboard fallback inside an inert-surrounded layer container (jsdom)
- [x] 1.7 `statusContrast.spec.ts` extended to every stateTones pair and the id chip's muted prefix (§8.1)

### S1b visual language + motion foundations
- [ ] 1b.1 Motion tokens (§6.1) + the reduced-motion token block (§6.4)
- [ ] 1b.2 Visual tokens: tracking, edge highlight, focus ring geometry (`--tor-focus-width` 1px / `--tor-focus-offset` 2px — candidate D; `--tor-focus-gap` deleted), card width, tinted light overlay; pane shadow retired
- [ ] 1b.3 `base.css`: shared keyframes, `<Transition>` presets (`tor-fade/rise/pop/move`), `.tor-eyebrow`, the global outline ring (1px/2px) and `.tor-ring-inset` (inset 1px), composed with `.tor-row-on` through `--tor-ring` / `--tor-row-mark` / `--tor-elev` (+ forced-colors fallback + the inset forced-colors fallback, fixing the high-contrast rows bug); the 2026-11-22 legacy sweep retired all 323 scoped 2px outline rules (owner's verdict verbatim: "Focus ring is not good. Too thick. Redesign this, veryfy visually.")
- [ ] 1b.4 `useTheme`: `.tor-no-motion` for one frame on theme switch
- [ ] 1b.5 ECharts `MOTION` + the chart language defaults (§5.1.3)
- [ ] 1b.6 `LoadingSkeleton` onto the shared shimmer keyframe
- [ ] 1b.7 Sync `internal/reports/assets/brand.css` for any brand.css value change
- [ ] 1b.8 `just visual [update]` recipe + the `web/tests/visual/` skeleton (the 6 key views, frozen clock, masks)
- [ ] 1b.9 Screenshot pairs: 6 key pages × 2 themes before/after; report ours-vs-awesome pairs; opus UX review
- [ ] 1b.10 First visual baseline taken at the end of the slice (§8.4)

## Phase B
### S2 primitives + gates
- [ ] 2.1 `ui/layers.ts` (router-free): the stack (`{ id, tier, close, modal, urlBacked, opener, parent, dirty? }`), one capture-phase Esc listener that calls `preventDefault()` when it consumes (the board's `exitBare` Esc would otherwise race the stack's own zen exit and lose `tv`, §7.3; round-4 review), per-layer `body` containers (`data-tor-layer`), the inert set (every body child except the top modal container, the non-modal containers above it, `#tor-toasts` and `#tor-live`; recomputed on push and pop), focus on open and return, `closeTopForTraversal` / `closeTransient` / `isSettling`, the dirty hook + `beforeunload` on the first entry
- [ ] 2.2 `composables/useLayerRouter.ts` + `installLayers(router)` called from `main.ts`: the `history.state.position` delta guard, **synchronous** (no `await` before any return; `<0` Back closes one non-URL layer and cancels; `>0` Forward passes a clean stack and is blocked by a dirty layer like a push, the ask never auto-replaying; `0` push/replace), `stablePosition` updated and `closeTransient()` called in `afterEach` **only when `failure === undefined`** (a cancelled Back runs `afterEach` with the failure set), the settle flag, the dirty block on push and Forward
- [ ] 2.3 `ToastStack` teleported to `#tor-toasts`; the shared polite live region `#tor-live`; toast actions get `tabindex="-1"` while a modal is open
- [ ] 2.4 `ui/TorPopover` (NPopover with `:animated="false"` and `:to` set to the active layer container; dialog/menu roles; siblings replace, children nest; route close via the binding; close on a `visualViewport` width change, reposition on height-only or scale changes; motion presets)
- [ ] 2.5 `ui/TorEntityId` (actions none/link/copy; text/chip; `TorIcon` glyph; two-tone; 24px hit area on fine pointers and 44px on coarse; passthrough; dev warning inside links)
- [ ] 2.6 `ui/TorCopyButton` (icon crossfade, width-stable label, announces into `#tor-live`)
- [ ] 2.7 `ui/TorLoadMore` (one copy, count, spinner, inline retry)
- [ ] 2.8 `ui/TorMetaLine` (separators only between present items)
- [ ] 2.9 `.tor-empty-note` in base.css
- [ ] 2.10 `views/StyleguideView.vue` + the `/_styleguide` route; sections collected by `import.meta.glob('./_styleguide/sections/*.vue')`; `views/_styleguide/fixtures.ts` (frozen, wire-format ULIDs); the fixture `ENTITY_CARDS` registry with latency and failure toggles; fixed `now`; theme / `.tor-type-v1` / 390px toggles — the open section and the three toggles are URL query (`?s=`, `?sg-*=`), written by spreading `route.query`, so deep links are shareable, the visual suite is deterministic and S-N's flags journey has writers it owns (§4.1)
- [ ] 2.11 `web/STYLEGUIDE.md` (index, tiers, rules, patterns, the copy law with the casing rule and the `EMPTY_VALUE` exception, motion, a11y floors incl. 44px coarse, i18n/RTL out of scope, the navigation/presentation chapter) + one `web/_styleguide/<Name>.md` per primitive
- [ ] 2.12 `web/tests/designSystemLaw.spec.ts` L1 to L20 (L2 id-like receivers incl. the `.value`, `(xId || '')` / `(xId ?? '')` and `!`/`?` marker forms, and the `(row?.xId || '')` optional-chaining path — `(?:\w+\??\.)*`, verified in node, round-3 review; L4 document + window; L5 the import allowlist; L9 section + chapter files; L11 incl. `all`; L14 incl. ring/row-mark box-shadows; L20 `lib/chromeFlags.ts`), known lists seeded one JSON file **per owning slice** in `web/tests/designLaw/known/<slice>.json` with a per-slice `"waivers"` count key the test sums (foundation slices included: `known/S3.json`, `known/S-N.json`, `known/S-L.json`, each listed in its own zone block — `zones.md`, round-3 review; the spec file holds no totals), reasoned inline waivers, and `designSystemLaw.fixtures.spec.ts` (each law flags and passes a fixture pair)
- [ ] 2.13 The visual suite gains the styleguide sections (both themes, desktop + 390px)
- [ ] 2.14 `@axe-core/playwright` (the one `web/package.json` line) over `/_styleguide` + the 6 key pages: zero serious/critical **in scope** — the gate scans `#main` + the styleguide; shell-chrome findings belong to S6b's zone and are REPORTED to `_work/a11y`, never swallowed (the recorded ruling, DESIGN §8.1)
- [ ] 2.15 Component tests: every state, keyboard path, touch path (coarse hit box), reduced motion; a popover inside a **bare modal layer opened through `ui/layers.ts`** (a TorDialog does not exist until S-N; that slice repeats the test through the real wrapper) is focusable and not inert; a toast fired from inside a modal is announced
- [ ] 2.16 Journey: the 60fps perf probe (card open, FLIP sort, row expand at 4x throttle)

## Phase C (S3 and S-N in parallel; disjoint per `zones.md`)
### S3 entity cards
- [ ] 3.1 `components/entity/EntityCard.vue` frame + `useEntityFetch` (seq guard, 50-entry / 60s LRU)
- [ ] 3.2 Cards: Defect, Run, Case, Suggestion, Link + `registry.ts` (lazy) + the `ENTITY_CARDS` provide **in `main.ts`**
- [ ] 3.3 `TorEntityId action="card"` (hover preview only on `pointerType === 'mouse'` per event, click/tap pin)
- [ ] 3.4 Add `components/entity/DefectStatusGlyph.vue` (same component, new home); the old `components/defects/DefectStatusGlyph.vue` becomes a one-line re-export shim (the DetailSheet pattern) and no import outside S3's zone is rewritten in phase C — S4 and S6 (and `SCALE`, when the tree files hand over) rewire their own imports; S7 deletes the shim
- [ ] 3.5 Replace DefectTooltip at `ComposedResultDetail.vue:2076` (keep the defect testid aliases); delete `DefectTooltip.vue`
- [ ] 3.6 Styleguide section + chapter for the card mode (fixture registry)

### S-N navigation + presentation
- [ ] N.1 `ui/TorDialog` (NModal with `:trap-focus="false" :auto-focus="false" :animated="false"` in its layer container; stack registration, dirty guard, compact full-screen form with sticky footer); the S2 bare-layer popover-containment test repeated inside a real TorDialog
- [ ] N.2 `ui/TorSheet` (DetailSheet generalized, DetailSheet left as a re-export shim; right and bottom placements; URL-bound)
- [ ] N.3 `ui/TorFullscreen` + `composables/useOverlayRoute.ts` (`?fs=<kind>:<key>`, grows from the source rect; the base-entry rule on a first-entry deep link)
- [ ] N.4 `composables/useSelectionRoute.ts` (push from the overview state, replace on step, keeps `CHROME_FLAGS`, base entry on a deep link), generalizing `useDefectsRoute`
- [ ] N.5 `lib/chromeFlags.ts` (`chromeOf`, `CHROME_FLAGS`, `withFlags`, `ZEN_ROUTES` — the zen-capable route set of §7.4/§7.6, round-3 review; the per-route table of DESIGN.md §7.4) + `composables/useZen.ts` + `ui/TorZenPill` + the `.shell.is-zen` class on App.vue's `v-else` root; the `board` and `defect-detail` clauses removed from `embedMode`; aliases read in place, never rewritten; exit via `back()` when the previous entry is the same route without zen, else `replace`. Toasts are **not** touched (S-L owns them)
- [ ] N.6 `ui/keys.ts`: the key registry (scopes, field suppression, conflict detection, generated `?` help); the grammar of §8.3
- [ ] N.7 Styleguide sections + chapters for every new primitive
- [ ] N.8 Journeys (the `ds-nav-*.e2e.ts` files are S-N's zone — the journey suite collects `*.e2e.ts` only, never `*.spec.ts` (vitest owns that suffix and would import Playwright); loading a real surface is a runtime step, not a file edit — §7.6, rounds 3-4). On the **styleguide harness** (its zen-capable `sections/TorZenPill.vue` carries `data-tor-mount`; its writers are the harness's own `?s=`/`?sg-*=` replaces and a fixture `?fs=fixture:` fullscreen): Esc order and Back order through popover → sheet → zen (the card variant rides the zone journeys once S3's card mode is in); `ds-nav-back-race` (two Backs 30ms apart close exactly two layers; Back + Forward closes one layer and does not navigate); Forward closes non-URL layers and navigates, while a dirty layer blocks it with the ask and never auto-replays (the replay waits for `isSettling() === false`, then `router.go(delta)` with the original delta, never a push); a first-entry deep link to `?fs=` gets Back → overview state → leave; deep links reopen every URL-backed state; the harness `data-tor-mount` counter unchanged across pill-button/`f`/Esc/Back toggles; `ds-nav-flags` (zen survives the fixture fullscreen and the harness's own query writers). **Plus the real surfaces S-N's commit changes:** `ds-nav-zen` loads a real board with `?nav=0` and a real defect with `?nav=0&full=1` (seeded journey data), asserts `.shell.is-zen` + the exit pill on each, and proves no remount through `page.evaluate` identity marks set on the surface root and `<main>` (the same nodes still carry their marks across exit-pill/`f`/Esc/Back toggles and a pushed `?zen=1` re-entry — no toggle button exists on the real board until S6b's writer rewrite, and `f` is S-N's own: the global `f` zen binding is registered in `ui/keys.ts` in this slice, round-4 review; a remount would build fresh nodes); the `data-tor-mount` counters on real roots stay with the zone lanes (S4/S6/S6b)
- [ ] N.9 Docs: `docs-site/docs/guides/web-navigation.md` (zen, keys, `?fs=` links, Back/Esc, ids incl. `RES-` and copying, chrome flags) + its `docs-site/sidebars.ts` entry; `just docs build` green

## Phase D
### S-L live updates (after S-N: reads `useZen`)
- [ ] L.1 `composables/useLiveList.ts` + `useLiveEntity.ts` (the §8.5 table)
- [ ] L.2 `ui/TorNewItemsPill` (never shift rows under the user)
- [ ] L.3 ToastStack: coalescing (one per 5s) and the zen queue with replay on exit. **S-L is the only toast owner after S2's teleport**
- [ ] L.4 `ui/TorLiveDot` (the one dot and its connection states; no shell dot); CounterBar flash on change only; RefreshStaleNote states
- [ ] L.5 Unsaved-edit conflict banner for the open entity
- [ ] L.6 The pill section of `web-navigation.md`

## Phase E zone migrations (parallel; each applies EVERY primitive, §5/§6 law and §7.8 ladder item in its `zones.md` bucket, empties its own `known/<slice>.json` and keeps its own waiver counts exact, passes `check-design-zones.sh <slice>`, and carries its real-surface zen no-remount + flags journey, §7.6)
- [ ] 4 Defects zone, bucket `S4` — ADOPTS the live layer: useLiveList + TorNewItemsPill + TorLiveDot on the registry + open defect (the §8.5 rows) (after fix-mobile-defects-comments): ids + front cuts (SignatureTab, PatternEditor, DefectView, SuggestionOverview, `RunsRow.vue:130` `ridShort` — a cut the scan grammar cannot see, §4.3, round-4 review), RunsSurface:781 private formatter, popovers, copy, pagers, meta lines, motion/type/focus/rings; IssueComposer + KeyboardHelp → TorDialog; zen writers (`DefectView.vue:1130`, `DefectsView.vue:1045`) → `?zen=1` and readers → `useZen()`; `useDefectsRoute` → `useSelectionRoute`; keymap → `ui/keys.ts`; the DefectStatusGlyph imports rewired to `components/entity/` (the shim left for S7); live registry + open defect; `ds-defects-zen` (defects-root `data-tor-mount` no-remount, the `?nav=0&full=1` alias, flags across `j`/filter/tab); opus UX review
- [ ] 5 Runs + cases + milestones zone, bucket `S5` — ADOPTS the live layer: useLiveList + TorNewItemsPill + TorLiveDot on the runs + cases lists (the §8.5 rows) (after fix-case-view-parity **and** fix-mobile-defects-comments): run-name fallbacks to `shortId`, CaseChangelogPanel:110, CaseMetricsView raw id, MilestonesTable:742 named route, `window.confirm` → TorDialog, TorMarkdownEditor + CaseCommentsPanel motion/type/focus, live runs list + cases list; opus UX review
- [ ] 6 Report + compare zone, bucket `S6` — ADOPTS the live layer: the report's live surfaces (the §8.5 rows) (after fix-case-view-parity; `ResultsTreeSidebar.vue`/`TreeNodeRow.vue` stay `SCALE` until add-web-scale hands them over): ids incl. `ResultDefectsTab`, popovers (RunSwitcher, FacetMenu, BaseTrigger, HistoryKeyPicker, TestRunReportView), copy, pagers, `max-height` transition, shimmers; `#summary` (the run-summary sheet), `?fs=result/trace/desc/att`, RunGlobalsFold → TorFullscreen, hide confirm → TorDialog, zen on report + compare, compare `?nav=0` → `?navcol=0` (alias read); the report-zone DefectStatusGlyph imports rewired to `components/entity/`; live report; ours-vs-awesome pairs; `ds-report-zen` (report- and compare-root `data-tor-mount` no-remount, compare's `?nav=0` alias read as `?navcol=0`, flags across selection/tabs); opus UX review
- [ ] 6b Filters + nav + dashboards + settings zone, bucket `S6b` (after fix-case-view-parity): the TorPopover core in filters (geometry law untouched), ToolbarMore, NavInfoItem, MyTokens/DashboardTabs copy, MySessions/MyTokens show no ids, LinkTypesEditor:660 breakpoint, TorFilterLane width transition; Import/Mint/Reveal (dirty guard)/Create project → TorDialog; bottom drawers → TorSheet; board zen writers/readers (`DashboardsShell.vue:35`, `DashboardBoardView.vue:248`) → `useZen()`; **the board draft guard moves onto the layer stack's dirty contract** (round-3 review, §7.3 guard ordering): the board registers `dirty()` on its layer, drops its own `onBeforeRouteLeave` (`DashboardBoardView.vue:147`), and its discard replay goes through `router.go(delta)` once `isSettling() === false`, never a `push`; FilterHelpDialog → TorDialog; `dashboards.md` documents `?zen=1` and keeps the `?nav=0` alias note; `ds-shell-zen` (board-root `data-tor-mount` no-remount, the `?nav=0&tv=1` alias, flags across tab/board steps); opus UX review

## Phase F
### S7 relocation + closeout (single owner; opens only when phase E has committed, add-web-scale is committed or owner-paused with no open diff, and add-command-palette has no open web diff)
- [ ] 7.1 `git mv` the §2.4 generics into `ui/` with Tor names + import rewrite; the L5 root-generics shelf becomes empty
- [ ] 7.2 Delete the per-kind identity libs, `useFocusTrap`, the defect testid aliases, the DetailSheet shim and the DefectStatusGlyph shim — rewiring first any importer still on the shims (e.g. `TreeNodeRow.vue`, if `add-web-scale` ended owner-paused with its tree files un-migrated; round-3 review, §2.4)
- [ ] 7.3 Every known list asserted empty; every zone's `"waivers"` totals (summed per law, §4.3) reported with each reason
- [ ] 7.4 Root DESIGN.md: "Components" pointer to `web/STYLEGUIDE.md`; pane-lift line superseded; motion line points to §6 tokens
- [ ] 7.5 AGENTS.md hard-rule line (ids, popovers, copy, motion, layers go through ui/ primitives and tokens; see web/STYLEGUIDE.md)
- [ ] 7.6 Spec delta merged into `openspec/specs/web-ui-shell`; archive
