# Tasks (add-design-system)

The source of truth is DESIGN.md in this change: §9 for slicing and
zones, §1 and §7.8 for file:line evidence, §8 for the follow-up
rulings, §11 for the owner calls. Every slice follows THE PIPELINE
LAW. Opus code review plus opus UX review for S1b, S2, S3 and S-N;
sonnet review for S1, S-L, S4 to S6b and S7.

## S0 spec review
- [ ] 0.1 Opus spec review of this change (DESIGN.md, proposal, spec delta)
- [ ] 0.2 Owner calls §11 answered or defaults accepted
- [ ] 0.3 Spawned changes created as specs: `add-web-scale`, `audit-web-a11y`, `add-command-palette` (§8)

## S1 foundations (lib)
- [ ] 1.1 `lib/entityId.ts`: ENTITY registry (run, result, defect, suggestion, case, caseRevision, link), `shortId`, `isEntityId`, `kindOf`
- [ ] 1.2 Old identity libs become re-exports; `runNameTail` moves to `lib/format.ts`
- [ ] 1.3 `lib/clipboard.ts` (`copyText` with the insecure-context fallback, from TagLabelPopup)
- [ ] 1.4 `lib/stateTones.ts` (one defect-state / verdict tone map); one status label map in `statusPalette.ts` (adds `unstable` to the chip)
- [ ] 1.5 `EMPTY_VALUE` (+ sr word) in `lib/format.ts`
- [ ] 1.6 Unit tests: the law examples per kind, passthrough, short bodies, `kindOf` never infers case
- [ ] 1.7 `statusContrast.spec.ts` extended to every stateTones pair and the id chip's muted prefix (§8.1)

## S1b visual language + motion foundations
- [ ] 1b.1 Motion tokens (§6.1) + the reduced-motion token block (§6.4)
- [ ] 1b.2 Visual tokens: tracking, edge highlight, focus gap, card width, tinted light overlay; pane shadow retired
- [ ] 1b.3 `base.css`: shared keyframes, `<Transition>` presets (`tor-fade/rise/pop/move`), `.tor-eyebrow`, the halo focus ring (+ forced-colors fallback)
- [ ] 1b.4 `useTheme`: `.tor-no-motion` for one frame on theme switch
- [ ] 1b.5 ECharts `MOTION` + the chart language defaults (§5.1.3)
- [ ] 1b.6 Sync `internal/reports/assets/brand.css` for any brand.css value change
- [ ] 1b.7 Screenshot pairs: 6 key pages × 2 themes before/after; report ours-vs-awesome pairs; opus UX review
- [ ] 1b.8 First visual baseline taken at the end of the slice (§8.4)

## S2 primitives + gates
- [ ] 2.1 `ui/layers.ts`: the layer stack (one Esc listener, the Back guard, `inert` containment, focus return, dirty guard hook)
- [ ] 2.2 `ui/TorPopover` (NPopover wrapper registered in the stack: dialog/menu roles, one-open, route/resize close, motion presets)
- [ ] 2.3 `ui/TorEntityId` (actions none/link/copy; text/chip; glyph; two-tone; 24px hit area; passthrough; dev warning inside links)
- [ ] 2.4 `ui/TorCopyButton` (icon crossfade, width-stable label, live region)
- [ ] 2.5 `ui/TorLoadMore` (one copy, count, spinner, inline retry)
- [ ] 2.6 `ui/TorMetaLine` (separators only between present items)
- [ ] 2.7 `.tor-empty-note` in base.css
- [ ] 2.8 `views/StyleguideView.vue` + `/styleguide` route (fixtures, theme / `.tor-type-v1` / 390px toggles)
- [ ] 2.9 `web/STYLEGUIDE.md` (tiers, rules, one section per primitive, patterns, copy, motion, a11y floors, the navigation/presentation chapter)
- [ ] 2.10 `web/tests/designSystemLaw.spec.ts` L1 to L20 with seeded ratchet allowlists
- [ ] 2.11 `web/tests/visual/` suite + `just visual [update]` recipe (styleguide sections + 6 key views, frozen clock, masks)
- [ ] 2.12 `@axe-core/playwright` (the one `web/package.json` line) over `/styleguide` + the 6 key pages: zero serious/critical
- [ ] 2.13 Component tests: every state, keyboard path, touch path, reduced motion
- [ ] 2.14 Journey: the 60fps perf probe (card open, FLIP sort, row expand at 4x throttle)

## S3 entity cards
- [ ] 3.1 `components/entity/EntityCard.vue` frame + `useEntityFetch` (seq guard, 50-entry / 60s LRU)
- [ ] 3.2 Cards: Defect, Run, Case, Suggestion, Link + `registry.ts` (lazy) + `ENTITY_CARDS` provide
- [ ] 3.3 `TorEntityId action="card"` (hover preview on fine pointers, click/tap pin)
- [ ] 3.4 Move `DefectStatusGlyph` into `components/entity/`
- [ ] 3.5 Replace DefectTooltip at `ComposedResultDetail.vue:2076` (keep the defect testid aliases); delete `DefectTooltip.vue`

## S-N navigation + presentation (parallel with S3)
- [ ] N.1 `ui/TorDialog` (NModal wrapper: stack registration, dirty guard, compact full-screen form with sticky footer)
- [ ] N.2 `ui/TorSheet` (DetailSheet generalized; right and bottom placements; URL-bound)
- [ ] N.3 `ui/TorFullscreen` + `composables/useOverlayRoute.ts` (`?fs=<kind>:<key>`, grows from the source rect)
- [ ] N.4 `composables/useSelectionRoute.ts` (push from overview, replace on step), generalizing `useDefectsRoute`
- [ ] N.5 `composables/useZen.ts` + the App.vue chrome-hiding class + the exit pill + toast queueing; `?nav=0` untouched as embed
- [ ] N.6 `ui/keys.ts`: the key registry (scopes, field suppression, conflict detection, generated `?` help); the grammar of §8.3
- [ ] N.7 Styleguide entries for every new primitive
- [ ] N.8 Journeys: Esc order and Back order through card → sheet → zen; deep link reopens every URL-backed state; zen keeps selection/tab/filters/scroll

## S-L live updates
- [ ] L.1 `composables/useLiveList.ts` + `useLiveEntity.ts` (the §8.5 table)
- [ ] L.2 `ui/TorNewItemsPill` (never shift rows under the user)
- [ ] L.3 ToastStack coalescing (one per 5s), zen queueing; shell live-dot states
- [ ] L.4 Unsaved-edit conflict banner for the open entity

## S4 to S6b zone migrations (parallel; each applies EVERY primitive, §5/§6 law and §7.8 ladder item in its zone and empties its ratchet entries)
- [ ] 4 Defects zone (after fix-mobile-defects-comments): ids + front cuts (SignatureTab, PatternEditor, DefectView, SuggestionOverview), RunsSurface:781 private formatter, popovers, copy, pagers, meta lines, motion/type/focus; IssueComposer + KeyboardHelp → TorDialog; `?nav=0&full=1` → `?zen=1` (alias); keymap → `ui/keys.ts`; live registry + open defect
- [ ] 5 Runs + cases + milestones zone (after fix-case-view-parity): run-name fallbacks to `shortId`, CaseChangelogPanel:110, CaseMetricsView raw id, MilestonesTable:742 named route, `window.confirm` → TorDialog, motion/type/focus; live runs list + cases list
- [ ] 6 Report + compare zone (minus `ResultsTreeSidebar.vue`/`TreeNodeRow.vue` until add-web-scale commits): ids, popovers (RunSwitcher, FacetMenu, BaseTrigger, HistoryKeyPicker, TestRunReportView), copy, pagers, `max-height` transition, shimmers; `#overview`, `?fs=result/trace/desc/att`, RunGlobalsFold → TorFullscreen, hide confirm → TorDialog, zen on report + compare; live report; ours-vs-awesome pairs
- [ ] 6b Filters + nav + dashboards + settings zone: the TorPopover core in filters (geometry law untouched), ToolbarMore, NavInfoItem, MyTokens/DashboardTabs copy, MySessions, LinkTypesEditor:660 breakpoint, TorFilterLane width transition; Import/Mint/Reveal (dirty guard)/Create project → TorDialog; bottom drawers → TorSheet; board `?nav=0` fullscreen → `?zen=1` (alias); FilterHelpDialog → TorDialog

## S7 relocation + closeout (single owner, no other web lane open)
- [ ] 7.1 `git mv` the §2.4 generics into `ui/` with Tor names + import rewrite
- [ ] 7.2 Delete the per-kind identity libs, `useFocusTrap`, the defect testid aliases
- [ ] 7.3 Every ratchet allowlist asserted empty
- [ ] 7.4 Root DESIGN.md: "Components" pointer to `web/STYLEGUIDE.md`; pane-lift line superseded; motion line points to §6 tokens
- [ ] 7.5 AGENTS.md hard-rule line (ids, popovers, copy, motion, layers go through ui/ primitives and tokens; see web/STYLEGUIDE.md)
- [ ] 7.6 Spec delta merged into `openspec/specs/web-ui-shell`; archive
