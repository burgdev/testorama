# add-design-system: the zone map (machine-checkable)

Spec-review must-fix 6 (2026-11-22). This file is the single source of
truth for **who owns which file when**. DESIGN.md §9 points here; the
prose there never overrides these lists.

## The rules

1. **Phases.** Slices open in phases. Only slices of the same phase are
   open at the same time:

   | Phase | Open slices (plus the spawned change `add-web-scale` throughout) |
   |---|---|
   | A | S1 · S1b |
   | B | S2 |
   | C | S3 · S-N |
   | D | S-L |
   | E | S4 · S5 · S6 · S6b (each also waits for its named in-flight lane, DESIGN.md §9) |
   | F | S7 (alone: no other web lane, `add-web-scale` committed or paused) |

2. **Disjoint within a phase.** The glob sets of the slices open in one
   phase (and `add-web-scale`'s `SCALE` set) share no file.
3. **Exactly one owner in the migration phase.** Every git-tracked
   file under `web/src/` matches **exactly one** of the phase-E buckets
   below (`S4`, `S5`, `S6`, `S6b`, `SCALE`, `DONE`, `FROZEN`, `OUT`).
   `DONE` files belong to a foundation slice that has already committed.
   A zone lane that finds a defect in a `DONE` file reports it, and the
   fix goes into a spec update of the foundation slice. Zone lanes never
   edit `DONE` files. `FROZEN` files are edited only by S7. `OUT` files
   are not touched by this change at all.
4. **Sequential hand-over is legal.** A file can appear in an earlier
   phase's slice and in a later bucket (for example `ComposedResultDetail.vue`:
   S3 in phase C, then S6 in phase E), because the dependency edge
   guarantees the earlier slice committed first.
5. **Glob grammar.** `**` matches any depth (including none), `*` matches
   within one path segment, and a line starting with `!` removes matches
   from its own bucket. Paths are repo-relative.
6. **The check.** `scripts/check-design-zones.sh` (task 0.4) parses the
   fenced `zone` blocks of this file. It fails on (a) a `web/src` file
   in zero or in two or more phase-E buckets, (b) two slices of one
   phase sharing a file, (c) a lane diff touching a file outside its
   slice's set (run by the orchestrator before each commit, with the
   lane's slice as the argument). It runs in S0 against the current
   tree and again at the start of every phase, because files appear.

## Phase A to D: the foundation slices

```zone S1
web/src/lib/entityId.ts
web/src/lib/clipboard.ts
web/src/lib/stateTones.ts
web/src/lib/format.ts
web/src/lib/runIdentity.ts
web/src/lib/defectIdentity.ts
web/src/lib/caseIdentity.ts
web/src/lib/linkIdentity.ts
web/src/styles/statusPalette.ts
web/src/components/StatusChip.vue
web/src/components/StatusLabel.vue
web/tests/entityId.spec.ts
web/tests/clipboard.spec.ts
web/tests/statusContrast.spec.ts
```

```zone S1b
web/src/styles/tokens.css
web/src/styles/brand.css
web/src/styles/base.css
web/src/composables/useTheme.ts
web/src/lib/echartsCore.ts
web/src/lib/dashboardCharts.ts
web/src/components/LoadingSkeleton.vue
internal/reports/assets/brand.css
web/tests/visual/**
justfile
```

S1b owns `justfile` and `web/tests/visual/**` because it takes the first
visual baseline (§8.4): the `just visual` recipe and the suite skeleton
land in S1b. S2 then adds the styleguide sections to the suite.

```zone S2
web/src/components/ui/**
web/src/views/StyleguideView.vue
web/src/views/styleguide/**
web/src/main.ts
web/src/router/routes.ts
web/src/composables/useLayerRouter.ts
web/src/components/ToastStack.vue
web/src/styles/base.css
web/STYLEGUIDE.md
web/styleguide/**
web/tests/designSystemLaw.spec.ts
web/tests/designLaw/**
web/tests/visual/**
web/tests/ui/**
web/package.json
web/pnpm-lock.yaml
web/tsconfig.vitest.json
web/tests/designSystemLaw.fixtures.spec.ts
justfile
```

(The `pnpm-lock.yaml`, `tsconfig.vitest.json` and
`designSystemLaw.fixtures.spec.ts` entries were missing until the S2
opus review's fix round flagged them — S2's gate files, added so the
landing pathspec is complete.)

S2 appends to `base.css`, `justfile` and `web/tests/visual/**` after S1b
has committed (rule 4). S2 owns `ToastStack.vue` for the teleport out
of the inert root **and the `tabindex="-1"`-while-a-modal-is-open
behavior** — one containment edit, DESIGN.md §7.3, task 2.3 (round-2
fix: one owner for the whole containment change). The coalescing and
the zen queue are S-L.

```zone S3
web/src/components/entity/**
web/src/components/ui/TorEntityId.vue
web/src/components/report/DefectTooltip.vue
web/src/components/report/ComposedResultDetail.vue
web/src/components/defects/DefectStatusGlyph.vue
web/src/main.ts
web/src/views/styleguide/sections/TorEntityIdCard.vue
web/styleguide/EntityCard.md
web/tests/entity/**
web/tests/designLaw/known/S3.json
```

`known/S3.json` is S3's own waiver file (round-3 review): S2 seeds
every `known/*.json` (its `web/tests/designLaw/**` glob covers the
whole directory at phase B), and from phase C on each slice edits only
the known file named in its own block — the same sequential hand-over
as rule 4, so a foundation waiver never touches S2's zone.

`DefectStatusGlyph.vue` is the **shim write** (round-2 fix, task 3.4):
S3 adds `components/entity/DefectStatusGlyph.vue` and reduces the old
defects file to a one-line re-export of it. The old file stays in S4's
phase-E bucket (matched by the `defects/**` glob below, marked there);
rule 4 legalizes the phase-C edit because S4 opens only after phase C
commits. No S4/S6/`SCALE` import is rewritten in phase C — each zone
rewires its own imports, and S7 deletes the shim.

```zone S-N
web/src/components/ui/TorDialog.vue
web/src/components/ui/TorSheet.vue
web/src/components/ui/TorFullscreen.vue
web/src/components/ui/TorZenPill.vue
web/src/components/ui/layers.ts
web/src/components/ui/keys.ts
web/src/components/DetailSheet.vue
web/src/composables/useZen.ts
web/src/composables/useSelectionRoute.ts
web/src/composables/useOverlayRoute.ts
web/src/lib/chromeFlags.ts
web/src/App.vue
web/src/router/routes.ts
web/src/views/styleguide/sections/TorDialog.vue
web/src/views/styleguide/sections/TorSheet.vue
web/src/views/styleguide/sections/TorFullscreen.vue
web/src/views/styleguide/sections/TorZenPill.vue
web/styleguide/TorDialog.md
web/styleguide/TorSheet.md
web/styleguide/TorFullscreen.md
web/styleguide/TorZenPill.md
web/styleguide/keys.md
web/styleguide/navigation.md
web/tests/journey/ds-nav-*.e2e.ts
web/tests/nav/**
web/tests/designLaw/known/S-N.json
docs-site/docs/guides/web-navigation.md
docs-site/sidebars.ts
```

Phase C check: S3 and S-N are disjoint. S3 owns `ui/TorEntityId.vue`
and `main.ts`, and S-N owns `ui/layers.ts`, `App.vue` and `routes.ts`.
The `ENTITY_CARDS` provide goes in `main.ts` (S3), never in `App.vue`.

```zone S-L
web/src/composables/useLiveList.ts
web/src/composables/useLiveEntity.ts
web/src/components/ui/TorNewItemsPill.vue
web/src/components/ui/TorLiveDot.vue
web/src/components/ToastStack.vue
web/src/components/CounterBar.vue
web/src/components/RefreshStaleNote.vue
web/src/stores/live.ts
web/src/stores/toast.ts
web/src/views/styleguide/sections/TorNewItemsPill.vue
web/src/views/styleguide/sections/TorLiveDot.vue
web/styleguide/TorNewItemsPill.md
web/styleguide/TorLiveDot.md
web/tests/live/**
web/tests/designLaw/known/S-L.json
docs-site/docs/guides/web-navigation.md
```

S-L appends the new-items pill section to the how-to page that S-N wrote
(phase D after phase C, rule 4). S-L owns the toast pipeline alone: the coalescing and the zen queue,
read through `useZen().active` from S-N. That is why S-L is phase D,
after S-N, and not parallel with it. There is no shell live dot in
`App.vue`. `ui/TorLiveDot` is the one dot, and the zones adopt it.

## Phase E: the migration buckets (exactly one per web/src file)

```zone S4
web/src/components/defects/**
web/src/views/DefectsView.vue
web/src/composables/useDefectsRoute.ts
web/src/composables/useRegistryBulk.ts
web/tests/designLaw/known/S4.json
web/tests/journey/ds-defects-*.e2e.ts
```

Marked inside the `defects/**` glob: `defects/DefectStatusGlyph.vue`,
the re-export shim S3 left (round-2 fix). S4 rewires the defects-zone
imports to `components/entity/DefectStatusGlyph.vue` and leaves the
shim file itself alone; S7 deletes it.

```zone S5
web/src/components/TestRunCard.vue
web/src/components/TestRunTable.vue
web/src/components/Metric*.vue
web/src/components/runs/**
web/src/components/cases/**
web/src/components/case/**
web/src/components/milestones/**
web/src/components/analytics/**
web/src/components/markdown/**
web/src/views/TestRunsView.vue
web/src/views/Case*.vue
web/src/views/MilestonesView.vue
web/tests/designLaw/known/S5.json
web/tests/journey/ds-runs-*.e2e.ts
```

`case/**` matches nothing on the 2026-11-22 tree (round-2 fix): it is
the reserved hand-over for the files the in-flight
`fix-case-view-parity` lane is adding under `components/case/`
(`CaseOverview.vue` in the worktree today), and S5 opens only after
that lane commits. It is kept, not dropped, because deleting it would
leave those files ownerless in phase E. The phase-E partition check
runs at the start of phase E, by which time the directory is committed.

```zone S6
web/src/components/report/**
!web/src/components/report/ResultsTreeSidebar.vue
!web/src/components/report/TreeNodeRow.vue
web/src/views/TestRunReportView.vue
web/src/views/TestRunCompareView.vue
web/src/views/Compare*View.vue
web/src/views/ReportCompareView.vue
web/src/views/ReportExternalView.vue
web/src/views/ReportRedirectView.vue
web/src/views/BareAttachmentView.vue
web/src/lib/reportHash.ts
web/src/lib/reportOverlay.ts
web/src/styles/detail-chrome.css
web/tests/designLaw/known/S6.json
web/tests/journey/ds-report-*.e2e.ts
```

`ResultDefectsTab.vue` sits under `components/report/`, so it is **S6's**,
not S4's (the earlier double claim is resolved by the glob).

```zone S6b
web/src/components/filter/**
web/src/components/nav/**
web/src/components/dashboards/**
web/src/components/ToolbarMore.vue
web/src/components/FilterHelpDialog.vue
web/src/components/ThemeToggle.vue
web/src/views/Dashboard*.vue
web/src/views/StorageView.vue
web/src/views/SpaceView.vue
web/src/views/AppLanding.vue
web/src/views/LoginView.vue
web/src/views/NotFoundView.vue
web/src/views/ProjectHomeRedirect.vue
web/src/views/ProjectSpaceRedirect.vue
web/src/composables/useDashboardDraft.ts
web/tests/designLaw/known/S6b.json
web/tests/journey/ds-shell-*.e2e.ts
docs-site/docs/guides/dashboards.md
```

SETTINGS HAND-OVERS (add-settings-redesign §5; the settings items fold
into that change, the nav chrome stays here): `components/settings/**`
and `views/SettingsView.vue` moved OUT of S6b into zone `SETTINGS`
below. LENT to named slices and returned when they commit — R1:
`ThemeToggle.vue` (its composable swap landed in `useTheme.ts`; the
component itself needed no edit), `AppLanding.vue`, `DashboardView.vue`
(the call-site swap onto `usePref`); R3: `nav/NavInfoItem.vue` (the About
move). `composables/useTheme.ts` stays S1b/DONE and switched to
`usePref('theme')` in R1 by this hand-over note (it returns to its home
zone after).

```zone SCALE
web/src/components/report/ResultsTreeSidebar.vue
web/src/components/report/TreeNodeRow.vue
web/tests/journey/scale/**
```

```zone REPORT-OVERVIEW
web/src/components/status/**
web/tests/designLaw/known/REPORT-OVERVIEW.json
```

```zone JS-DETECTORS
web/src/components/detectors/**
```

`JS-DETECTORS` is the JS detector authoring GUI's bucket
(`add-js-detector-runtime`, Zone F: the eight files landed COMMITTED
while no bucket named them, and `just check-design-zones` answered 7
orphans). It is placed here by `add-policy-picker` (design.md D9) under
the orphan rule, with the name the design-law test's `bucketOf` already
assigns these files (`web/tests/designSystemLaw.spec.ts`,
`known/JS-DETECTORS.json`): one zone, one name, never a second name for
one zone.

`REPORT-OVERVIEW` is `fix-report-overview`'s bucket, added by the S2
lane (2026-11-23) under the orphan rule: its `components/status/**`
files were COMMITTED (f9738d79) while phase B was open, after the
phase-E partition was written, and carry design-law violations the S2
gate cannot list silently. Like `SCALE`, the bucket lives until that
change closes; the files then re-home by a spec update to this file
(the report family reads S6).

`SCALE` is `add-web-scale`'s zone for its whole life. When that change
commits, the two report files pass to S6 through a one-line edit of this
file (the `!` lines go away and `SCALE` drops them). If S6 opens first,
it migrates around them, and their ratchet entries stay listed until
`add-web-scale` hands them over. Virtualizing any list beyond the tree
is a zone hand-over that needs a spec update to this file, not a silent
edit.

```zone DONE
web/src/lib/entityId.ts
web/src/lib/clipboard.ts
web/src/lib/stateTones.ts
web/src/lib/format.ts
web/src/lib/runIdentity.ts
web/src/lib/defectIdentity.ts
web/src/lib/caseIdentity.ts
web/src/lib/linkIdentity.ts
web/src/lib/echartsCore.ts
web/src/lib/dashboardCharts.ts
web/src/lib/chromeFlags.ts
web/src/styles/tokens.css
web/src/styles/brand.css
web/src/styles/base.css
web/src/styles/statusPalette.ts
web/src/components/ui/**
web/src/components/entity/**
web/src/components/StatusChip.vue
web/src/components/StatusLabel.vue
web/src/components/LoadingSkeleton.vue
web/src/components/ToastStack.vue
web/src/components/CounterBar.vue
web/src/components/RefreshStaleNote.vue
web/src/components/DetailSheet.vue
web/src/composables/useTheme.ts
web/src/composables/useLayerRouter.ts
web/src/composables/useZen.ts
web/src/composables/useSelectionRoute.ts
web/src/composables/useOverlayRoute.ts
web/src/composables/useLiveList.ts
web/src/composables/useLiveEntity.ts
web/src/stores/live.ts
web/src/stores/toast.ts
web/src/views/StyleguideView.vue
web/src/views/styleguide/**
web/src/router/routes.ts
web/src/main.ts
web/src/App.vue
```

```zone FROZEN
web/src/components/EmptyState.vue
web/src/components/ErrorState.vue
web/src/components/ResourceState.vue
!web/src/components/TorIcon.vue   # released to fix-defect-icon-system (the stroke-width fix + the map read; returns to FROZEN after)
web/src/composables/useFocusTrap.ts
```

```zone OUT
web/src/api/**
web/src/generated/**
web/src/assets/**
web/src/stores/**
!web/src/stores/live.ts
!web/src/stores/toast.ts
!web/src/stores/auth.ts
!web/src/stores/historyPrefs.ts
!web/src/stores/prefs.ts
!web/src/stores/dashboards.ts
web/src/router/index.ts
web/src/router/loginDoor.ts
web/src/lib/**
!web/src/lib/entityId.ts
!web/src/lib/clipboard.ts
!web/src/lib/stateTones.ts
!web/src/lib/format.ts
!web/src/lib/runIdentity.ts
!web/src/lib/defectIdentity.ts
!web/src/lib/caseIdentity.ts
!web/src/lib/linkIdentity.ts
!web/src/lib/echartsCore.ts
!web/src/lib/dashboardCharts.ts
!web/src/lib/chromeFlags.ts
!web/src/lib/reportHash.ts
!web/src/lib/prefs/**
!web/src/lib/settingsIndex.ts
web/src/composables/useDeferredAction.ts
web/src/composables/useScrollFades.ts
web/src/composables/useScrollFold.ts   # landed unzoned by fix-mobile-parity-2 (22769b05); placed here by fix-followup-misc's check-design-zones orphan rule — the scroll-composable siblings' home
web/src/composables/useStickyColumns.ts
web/src/composables/useUserPref.ts
web/src/styles/fonts.css
web/src/docs-links.ts
web/src/shims-vue.d.ts
web/src/vite-env.d.ts
```

The `!` lines above are the OUT→SETTINGS moves (add-settings-redesign
§5: `stores/auth.ts`, `stores/historyPrefs.ts`, `stores/prefs.ts`,
`lib/prefs/**`, `lib/settingsIndex.ts`, `composables/useUserPref.ts` —
no file silently ownerless). `stores/dashboards.ts` is an OUT→R1 LEND:
that slice makes the store a registry client (its resolution law is
unchanged), then it returns to OUT when R1 commits.

```zone SETTINGS (add-settings-redesign, for its life)
web/src/components/settings/**
web/src/components/preferences/**
web/src/views/SettingsView.vue
web/src/views/PreferencesView.vue
web/src/stores/prefs.ts
web/src/stores/auth.ts
web/src/stores/historyPrefs.ts
web/src/lib/prefs/**
web/src/lib/settingsIndex.ts
web/src/composables/useUserPref.ts
web/src/composables/useSplitWidth.ts
web/src/components/report/compare/compareModePrefs.ts
web/src/stores/dashboards.ts
web/tests/journey/settings-*.e2e.ts
web/tests/designLaw/known/SETTINGS.json
docs-site/docs/guides/projects-settings.md
docs-site/docs/guides/preferences.md
```

`SETTINGS` is add-settings-redesign's zone (§5 of its DESIGN.md; the
S6b settings items folded in). Cross-bucket files it touches are NAMED
hand-overs, one owner at a time: `composables/useTheme.ts` is
S1b/DONE (the R1 `usePref('theme')` swap above); `compareModePrefs.ts`
is S6's (`report/**`) — R1 takes it for the registry swap and hands it
back; `composables/useSplitWidth.ts` was UNZONED (an orphan) — placed
here for R1; `stores/dashboards.ts` is the OUT→R1 lend above;
`App.vue` and `router/routes.ts` are DONE — R1 takes `App.vue`
(nav_collapsed + the identity menu), R2 takes `App.vue` + `routes.ts`,
R3 takes both again (§6). `ResultsTreeSidebar.vue` stays SCALE and
`TestRunsView.vue` stays S5 until add-web-scale commits; their
`grouping_last` / `testruns_view` call-site swaps ride the first
SETTINGS slice opened after that commit.

`OUT` covers code that this change has no reason to edit. If a zone
migration needs to touch an `OUT` file (for example a shared `lib/`
helper), the lane stops and the file moves into its bucket by a spec
update to this file. That is the "orphan" rule: no file is silently
ownerless.

## Phase F

S7 owns `web/**`, `AGENTS.md`, root `DESIGN.md` and `openspec/specs/web-ui-shell/**`.
It opens only when every phase-E slice has committed, `add-web-scale`
has committed or is explicitly paused by the owner with no open diff,
and `add-command-palette` has no open web diff. `audit-web-a11y` starts
after S7. S7 also deletes the `components/defects/DefectStatusGlyph.vue`
re-export shim (task 7.2) — but **rewires first any importer that
still points at it** (round-3 review): if `add-web-scale` ends
owner-paused, `TreeNodeRow.vue` stays `SCALE`'s for good and still
imports the old path, so S7 (which owns `web/**`) rewires the
stragglers itself and only then deletes the shim.
