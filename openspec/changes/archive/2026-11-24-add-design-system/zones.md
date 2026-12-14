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

   The anatomy lanes (`add-ui-page-anatomy`) open by their own waves,
   the last section of this file; the phase-E buckets stay in force under
   them.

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
   Since `add-ui-page-anatomy` (task 1.6) the same script carries the
   WAVE mode, `--wave <zones>`: the named zones' globs are intersected
   over the same `web/src` files and a file two or more of them name
   fails the run, listed with its zones (the wave rule of the anatomy
   section, the last one below). Rule 4's multi-bucket matches stay
   legal outside a wave.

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
web/src/composables/useGroupingRecent.ts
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
web/src/docs-links.ts   # the docs link registry: no zone's; edited ONCE outside this change by fix-web-red-set's lane U (the named exception below the OUT block)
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

THE NAMED EXCEPTION (openspec fix-web-red-set, task 11, lane U,
2026-11-30): `web/src/docs-links.ts`, an `OUT` file, was edited by the
sweep's own lane, not by a zone migration. Its row "one registry entry
per guides page" (`web/tests/docsLinks.spec.ts`) was red because four
guides pages (`metrics`, `quality-gates`, `spaces`, `web-navigation`;
landed `de86035b` and `6da3ddfa`) had no entry while no bucket owned the
registry; the lane added the four, each with the page's route and title.
The file stays `OUT` (the registry is no zone's: a UI surface that
deep-links a page edits it, and a later change gives it a bucket by a
spec update to this file if one opens). This paragraph is the record the
orphan rule asks for, never a silent edit.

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

## The anatomy lanes (add-ui-page-anatomy: who owns which file when)

The lanes of the page anatomy (`openspec/changes/add-ui-page-anatomy/`,
its design 6) take their zones HERE: nine blocks, appended after the
phase-E buckets above and after phase F. The rules of this file apply to
them unchanged: lanes of one wave share no file; the master lands by
strict pathspec; a lane that needs a file outside its zone routes the
request to its owner and waits. The blocks only ADD ownership for the
anatomy's life: no file leaves its phase-E bucket (the orphan rule reads
the union of every block), and rule 4's sequential hand-over is why a
file may sit in a phase-E bucket and in an anatomy block
(`TestRunsView.vue`: S5, then P for one commit, then A1).

WHY APPENDED, IN THIS ORDER (add-ui-page-anatomy task 1.2, ruling F6):
the anatomy gate's `reachOf` (`web/tests/designLaw/scan.ts`) resolves a
listed view to the LAST block naming it, so an anatomy block placed
before a phase-E bucket would resolve to the phase-E bucket and make a
lane's reach a neighbour's; among the anatomy blocks the later block is
the current owner (`TestRunsView.vue` is P's for one commit and A1's
after, so A1's block follows P's). The blocks are written one path per
line: the glob grammar (rule 5) has no braces. Paths outside `web/src`
(the lanes' specs, docs and B's Go sub-zone) are named for the record:
both of the script's modes read `web/src` only.

### The waves of this change (its phase table)

| Wave | Open lanes |
|---|---|
| 1 | P (alone first: every lane consumes its primitives) |
| 2 | A1, A1b and B (beside each other) |
| 3 | A2 and C |
| 4 | D, F and E (file-disjoint; the master may run D beside F, then E alone) |
| the closeout | the cross-surface pass (task 5; no zone of its own) |

THE WAVE RULE: lanes of one wave share no `web/src` file.
`scripts/check-design-zones.sh --wave <zones>` (task 1.6) intersects the
named zones' globs and fails on a shared file, naming the file and its
zones; every lane runs it with its own wave in its gate (`just
check-design-zones --wave <its wave>`). The mode reads `web/src` globs
only, so a spec under `web/tests/` that names two lanes' files is
invisible to it: each straddler has ONE owner, named in the notes below,
and the master reads those by eye at each wave's opening. No wave names
P, so `TestRunsView.vue` (P and A1) never reads as shared: sequential by
design.

```zone P
web/src/components/ui/TorPageHeader.vue
web/src/components/ui/TorPaneHeader.vue
web/src/components/ui/TorDetailHeader.vue
web/src/components/ui/TorFilterBar.vue
web/src/components/ui/TorListRow.vue
web/src/components/ui/TorSection.vue
web/src/views/styleguide/sections/TorPageHeader.vue
web/src/views/styleguide/sections/TorPaneHeader.vue
web/src/views/styleguide/sections/TorDetailHeader.vue
web/src/views/styleguide/sections/TorFilterBar.vue
web/src/views/styleguide/sections/TorListRow.vue
web/src/views/styleguide/sections/TorSection.vue
web/styleguide/TorPageHeader.md
web/styleguide/TorPaneHeader.md
web/styleguide/TorDetailHeader.md
web/styleguide/TorFilterBar.md
web/styleguide/TorListRow.md
web/styleguide/TorSection.md
web/STYLEGUIDE.md
web/tests/designLaw/laws.ts
web/tests/designLaw/scan.ts
web/tests/designLaw/migratedViews.ts
web/tests/designSystemLaw.spec.ts
web/tests/designSystemLaw.fixtures.spec.ts
web/tests/ui/torPageHeader.spec.ts
web/tests/ui/torPaneHeader.spec.ts
web/tests/ui/torDetailHeader.spec.ts
web/tests/ui/torFilterBar.spec.ts
web/tests/ui/torListRow.spec.ts
web/tests/ui/torSection.spec.ts
web/tests/ui/torStatusChip.spec.ts
web/tests/ui/torFullscreen.spec.ts
web/src/lib/plural.ts
web/tests/visual/styleguide.vis.ts
DESIGN.md
web/src/App.vue
web/src/router/routes.ts
web/src/views/TestRunsView.vue
web/src/components/ui/TorFullscreen.vue
web/tests/journey/attachments.e2e.ts
openspec/changes/archive/2026-11-24-add-design-system/zones.md
scripts/check-design-zones.sh
scripts/ui-sheets.mjs
justfile
web/src/views/AppLanding.vue
web/src/views/LoginView.vue
web/src/views/NotFoundView.vue
web/src/views/ProjectHomeRedirect.vue
web/src/views/ProjectSpaceRedirect.vue
web/src/views/BareAttachmentView.vue
web/src/views/ReportExternalView.vue
```

P (the primitives, alone first) owns the six primitives, their sections,
chapters and tests, the laws' files, the helper, the sheets script and
this map. `App.vue` and `routes.ts` are P's for the topbar filter's
removal and the route comment only; `TestRunsView.vue` is P's for ONE
commit (the `TorFilterBar` mount with its four bindings) and passes to
A1, whose block follows; `TorFullscreen.vue` for the fullscreen fold and
`attachments.e2e.ts` for the quarantine it lifts (`torFullscreen.spec.ts`
is that fold's component test). The seven shell views are P's as the
shell owner, no work unless named: six are exempt views of the anatomy
(`ANATOMY_EXEMPT`, each with its reason) and `NotFoundView.vue` is the
first entry of `MIGRATED_VIEWS` (its reach is the view alone). P's `ui/` files are never in a
view's reach (`reachOf` excepts `ui/`: the primitives are the law's
source).

```zone A1
web/src/views/TestRunsView.vue
web/src/components/TestRunTable.vue
web/src/components/TestRunCard.vue
web/src/components/runs/**
web/src/composables/useStickyColumns.ts
web/tests/scrollFadeOverlay.spec.ts
web/tests/listsScrollTables.spec.ts
web/tests/intentTokenMigration.spec.ts
web/tests/runsFilterBar.spec.ts
web/tests/journey/ds-runs-filter.e2e.ts
```

A1 (Test runs, the List master) owns the root `TestRunTable.vue` and
`TestRunCard.vue` (outside the `runs/` glob) and `runs/**`. The three
STRADDLERS are A1's by name: each names A1's and A1b's files, and both
lanes retire the pin and the fade in them (`intentTokenMigration.spec.ts`
names D's files too); A1b and D route their requests in them to A1. P's
step 3 handed A1 the filter's two specs with the view (`runsFilterBar.spec.ts`
and `ds-runs-filter.e2e.ts`). `useStickyColumns.ts` is removed when no
table keeps it. The rest of A1's specs are its own by their names
(`testRuns*.spec.ts`, the table specs).

```zone A1b
web/src/views/MilestonesView.vue
web/src/components/milestones/**
```

A1b (Milestones) owns the view and `milestones/**`; its specs under
`web/tests/` (`milestones*.spec.ts`, the table spec) minus the three
straddlers A1 names, in which A1b routes its requests to A1.

```zone B
web/src/views/DefectsView.vue
web/src/components/defects/**
web/src/composables/useDefectsRoute.ts
web/src/composables/useRegistryBulk.ts
internal/query/fields.go
internal/query/compile.go
internal/triage/defects.go
internal/query/defects_test.go
internal/triage/defects_test.go
```

B (Defects) owns the view, `defects/**` (including `compare/**` and
`ResultDefectLinks.vue`, which is B's and shared: A2 and E route requests
to B) and its two composables. The Go sub-zone is B's FIRST, in the five
files named (`fix-load-class-reds` holds the three `fts_*` files only,
so the two sets are disjoint); no `web/src` file of B's sits in the
checker's wave unless named above.

```zone A2
web/src/views/CasesView.vue
web/src/views/CaseDetailView.vue
web/src/views/CaseMetricsView.vue
web/src/components/case/**
web/src/components/cases/**
```

A2 (Cases and the Detail master) owns all three `Case*.vue` views (so
`CasesView` embeds `CaseDetailView` through its `embedded` prop inside
one zone) and the two case directories. A `MetricHistoryPanel.vue`
change is routed to C.

```zone C
web/src/views/DashboardView.vue
web/src/views/DashboardBoardView.vue
web/src/views/DashboardsManage.vue
web/src/views/DashboardsLanding.vue
web/src/components/dashboards/**
web/src/components/analytics/**
web/src/components/MetricHistoryPanel.vue
web/src/components/MetricPlot.vue
web/src/components/MetricSparkline.vue
```

C (the Board and the Lists of the dashboards section) owns the four
views (including `BoardWidgetView.vue`, the routed embed, under
`dashboards/**`) and the root `Metric*` family with its panel: A2, B, E
and F import the panel and route requests to C.

```zone D
web/src/views/CompareModeView.vue
web/src/views/CompareEntryView.vue
web/src/views/TestRunCompareView.vue
web/src/views/CompareResultsView.vue
web/src/components/report/compare/**
```

D (the compare modes) owns the four views (`CompareResultsView.vue` has
no route of its own: the front door renders it as its page body;
`CompareEntryView.vue` is the exempt door, D touches it only if the door's
own status line needs the copy) and `components/report/compare/**`,
carved out of `report/` because `CompareShell` and the pair components
serve D's views, not the report's. D has no spec of its own among the
straddlers: `intentTokenMigration.spec.ts` is A1's and
`auditFixCluster2.spec.ts` is F's; D routes its requests in them to
their owners.

```zone F
web/src/views/SettingsView.vue
web/src/views/PreferencesView.vue
web/src/views/StorageView.vue
web/src/views/SpaceView.vue
web/src/components/settings/**
web/src/components/preferences/**
web/tests/auditFixCluster2.spec.ts
```

F (the Settings family's headers and Storage's and Space's bodies) owns
the four views and the two directories; `StorageView.vue` was in the
dashboards bucket and `SpaceView.vue` is P's by the audit, and both move
to F here for D9, once. `auditFixCluster2.spec.ts` is the wave's
straddler (it names D's files 6 times and F's 13): F owns it, D routes
its requests in it to F.

```zone E
web/src/views/TestRunReportView.vue
web/src/components/report/**
!web/src/components/report/compare/**
```

E (the report, thin and gated) owns the report's view and `report/**`
minus `compare/**` (D's, the block above), so `RunOverviewView.vue` and
`ResultDefectsTab.vue` are E's: kept files whose two capitalize sites E
retires as named tasks. A lane that imports a report component routes
the request to E.

### Corrections against the phase-E buckets, with the reason

| File | Phase-E bucket | Anatomy zone | The reason |
|---|---|---|---|
| `components/TestRunTable.vue`, `components/TestRunCard.vue` (the root) | S5 (`TestRunCard.vue`, `TestRunTable.vue` named) | A1 | outside the `runs/` glob; this map gives them an anatomy zone |
| `components/Metric*.vue` (the root family) | S5 (`Metric*.vue`) | C | the panel is the dashboards section's; A2, B, E and F import it and route to C |
| `views/MilestonesView.vue`, `components/milestones/**` | S5 | A1b | A1 is split into Test runs (A1) and Milestones (A1b): the virtualized table is a rebuild of its own (design 2), and Milestones is a plain table; the two lanes are file-disjoint |
| `views/Case*.vue` (all three) | S5 (`Case*.vue`) | A2 | `CasesView` embeds `CaseDetailView`, so all `Case*.vue` sit in one zone |
| `components/report/compare/**` | S6 (`report/**`) | D | `CompareShell` and the pair components serve D's views, not the report's; the `CompareFilterBar` stays in `components/defects/compare/` (B's directory, edited by no lane, a kept file: design 3) |
| `views/DashboardView.vue` (route `dashboard`), `views/DashboardsManage.vue`, `views/DashboardsLanding.vue` | S6b (`Dashboard*.vue`) | C | the Projects list, the manage page and the landing (a page when the project has no board: design 9) are Lists, C's against the List anatomy |
| `views/StorageView.vue` | S6b | F | leaves the dashboards bucket for F |
| `views/SpaceView.vue` | S6b | F | assigned to F once (D9 for Storage and Space is one fix) |
| `views/{AppLanding,LoginView,NotFoundView,ProjectHomeRedirect,ProjectSpaceRedirect,BareAttachmentView,ReportExternalView}.vue` | S6b, S6 | P | the shell views stay P's as the shell owner (six exempt, `NotFoundView.vue` the first migrated view) |
| `views/CompareEntryView.vue` | S6 (`Compare*View.vue`) | D | the exempt compare door is D's |

Shared files by the rules: `web/tests/designLaw/migratedViews.ts` (a lane
adds its views, each with its `rows`: one small diff per lane, landed in
order); a spec under `web/tests/` that names two lanes' files has ONE
owner, named in the notes above (the `--wave` check intersects `web/src`
globs and cannot see these); `web/tests/visual/__screenshots__/` (each
lane refreshes its own baselines by pathspec); this file (P writes it
once; a later correction is a spec update, never a silent edit);
`web/STYLEGUIDE.md` (P only; the lanes add no chapter).

### The parity lanes (unify-defects-runs-anatomy: who owns which file when)

The change `openspec/changes/unify-defects-runs-anatomy/` (its design 7)
takes its zones HERE, appended after the anatomy blocks under the rules
above: the blocks only ADD ownership for the change's life, and a file
may sit in an earlier block and in one of these. THE REACH IS KEPT
WHOLE: `reachOf` resolves a listed view to the LAST block naming it and
reads that block's `components/**` globs, so a parity block that names a
view names the view's whole component set as its earlier block does
(`PAR-D` names `defects/**` as `B` does), never the change's touch list
(a narrower block would silently narrow the law's reach). Zones outside
`web/src` are named for the record: both of the script's modes read
`web/src` only.

```zone PAR-P (unify-defects-runs-anatomy, for its life)
web/src/components/ui/TorPaneHeader.vue
web/src/components/ui/TorSheet.vue
web/src/components/ui/TorFilterBar.vue
web/src/views/styleguide/sections/TorPaneHeader.vue
web/src/views/styleguide/sections/TorSheet.vue
web/styleguide/TorPaneHeader.md
web/styleguide/TorSheet.md
web/styleguide/TorFilterBar.md
web/tests/ui/torPaneHeader.spec.ts
web/tests/ui/torSheet.spec.ts
web/tests/ui/torFilterBar.spec.ts
web/tests/designLaw/migratedViews.ts
web/tests/designLaw/scan.ts
web/tests/designLaw/laws.ts
web/tests/designSystemLaw.spec.ts
web/tests/designSystemLaw.fixtures.spec.ts
```

PAR-P (the two primitives and the law's scan) owns `TorPaneHeader.vue`
(Q3: one wrapping row below 1024), `TorSheet.vue` (an optional title),
`TorFilterBar.vue` (its coarse-pointer row gap) with their fixtures,
chapters and specs, and the design law's files (L30's ancestor arm, the
Defects entry's `rows`). `ui/` files are never in a view's reach, as
P's note says. The three specs that mount `TorSheet`
(`mobileReportCompact.spec.ts`, `ui/askLook.spec.ts`,
`ui/exitRace.spec.ts`) stay with their owners: PAR-P reads them and
routes a needed edit.

```zone PAR-D (unify-defects-runs-anatomy, for its life)
web/src/views/DefectsView.vue
web/src/components/defects/**
web/src/composables/useDefectsRoute.ts
web/src/composables/useRegistryBulk.ts
web/src/composables/useTabOverflow.ts
web/src/styles/tokens.css
web/tests/defects*.spec.ts
web/tests/mobileDefectsLayout.spec.ts
web/tests/journey/ds-defects-*.e2e.ts
web/tests/journey/mobileDefectsComments.e2e.ts
```

PAR-D (Defects) owns the view and `defects/**` whole (B's set: the
change touches the files its design 7 table names) plus the lane's
three composables (`useTabOverflow.ts` is new: without this block it is
an orphan under rule 3) and `tokens.css` for one neutral default,
`--tor-reg-depth: 0` (the registry row's tree depth, set inline per row:
the token lint's definition; the re-check's N1). `TestRunReportView.vue` (the lane's second
host, the report's Defects tab) stays E's and is never named here: a
block naming it would take the report's reach from `report/**` down to
this block's globs. The wave's check is
`just check-design-zones --wave PAR-P,PAR-D` (no shared file).

```zone PAR-N (unify-defects-runs-anatomy, for its life)
DESIGN.md
web/STYLEGUIDE.md
web/styleguide/TorPaneHeader.md
web/styleguide/TorSheet.md
openspec/changes/archive/2026-11-24-add-design-system/zones.md
web/tests/visual/__screenshots__/**
```

PAR-N (the change's docs) shares `DESIGN.md` and `web/STYLEGUIDE.md` BY
SECTION with every lane (this change's: "Page anatomy" and the
TorPaneHeader, TorSheet and TorFilterBar rows; the dashboards' change:
its own sections) and refreshes the visual baselines by pathspec, with
the diff images.

```zone PAR-R (unify-defects-runs-anatomy, for its life)
web/src/views/TestRunsView.vue
web/src/components/TestRunTable.vue
web/src/components/TestRunCard.vue
web/src/components/runs/**
web/src/composables/useStickyColumns.ts
web/src/components/filter/TorGroupLevels.vue
web/src/components/ui/TorToolbarMore.vue
web/tests/runsFilterBar.spec.ts
web/tests/journey/ds-runs-*.e2e.ts
```

PAR-R (Test runs' own gaps, the reference's: an unknown `?group_by=` key,
the wide group head, the header controls' touch floor) opened on
2026-12-07, after improve-dashboards landed (`b4a617ca`) and the change
rebased. Until then it was no block on purpose: a block naming
`TestRunsView.vue` resolves the List master to itself, and two files would
have narrowed its reach from A1's. The block therefore names A1's WHOLE
component set beside the view (the reach kept whole under the LAST-block
rule, as PAR-D keeps DefectsView's), then the two primitives the fix round
touched under the master's ruling that the 44px touch floor is a law for
every control (TorGroupLevels' add trigger, TorToolbarMore's width), and
the zone's spec and journeys.

```zone UDL-P (unify-defects-runs-look, for its life)
web/src/components/ui/TorPaneHeader.vue
web/src/components/ui/TorMetaLine.vue
web/src/views/styleguide/sections/TorPaneHeader.vue
web/src/views/styleguide/sections/TorMetaLine.vue
web/styleguide/TorPaneHeader.md
web/styleguide/TorMetaLine.md
web/tests/ui/torPaneHeader.spec.ts
web/tests/ui/torMetaLine.spec.ts
web/tests/ui/torPageHeader.spec.ts
```

```zone UDL-D (unify-defects-runs-look, for its life)
web/src/views/DefectsView.vue
web/src/components/defects/**
web/src/composables/useDefectsRoute.ts
web/src/composables/useRegistryBulk.ts
web/src/composables/useWheelSideways.ts
web/tests/defects*.spec.ts
web/tests/mobileDefectsLayout.spec.ts
web/tests/journey/ds-defects-*.e2e.ts
web/tests/journey/seed-journey.sh
```

```zone UDL-F (unify-defects-runs-look, opens first; then the lender of components/filter/** to improve-dashboards-2)
web/src/components/filter/TorGroupLevels.vue
web/src/components/filter/TorGroupByPicker.vue
web/tests/torGroupLevels.spec.ts
```

```zone UDL-C (unify-defects-runs-look, after UDL-F lands, on fix-a11y-floors-and-popovers' tree)
web/src/views/CasesView.vue
web/src/components/cases/**
web/src/components/case/**
web/tests/caseShellParity.spec.ts
web/tests/caretRotationBox.spec.ts
web/tests/auditFixCluster3.spec.ts
web/tests/journey/ds-cases-*.e2e.ts
```

```zone UDL-N (unify-defects-runs-look, with each wave)
DESIGN.md
web/STYLEGUIDE.md
web/styleguide/TorListRow.md
web/styleguide/TorPaneHeader.md
web/styleguide/TorMetaLine.md
openspec/changes/archive/2026-11-24-add-design-system/zones.md
web/tests/visual/__screenshots__/**
```

UDL-P (the head's primitives): TorPaneHeader's `size` and empty-title
law, TorMetaLine's break law and rich items, their chapters, sections
and specs. UDL-D (the registry): DefectsView and `defects/**` whole,
the lane's composables (`useWheelSideways.ts` is new: without this
block it is an orphan under rule 3) and the registry's specs,
journeys and their seed (`seed-journey.sh`: the journeys' data law
grew with the waves). UDL-F (the grouping primitive): the host
vocabulary and ceiling land FIRST, and the change is the LENDER of
`components/filter/**` to improve-dashboards-2 (its spec is written
against the tree this change leaves). UDL-C (Cases): the view with its
WHOLE component set under the LAST-block rule, its hand control
retiring to the primitive. UDL-N (the change's docs) shares
`DESIGN.md` and `web/STYLEGUIDE.md` BY SECTION with every lane (this
change's: "Page anatomy"'s Defects rulings and the TorPaneHeader,
TorMetaLine and TorListRow rows, the grouping-levels and fact-line
passages) and refreshes the visual baselines by pathspec, with the
diff images.

```zone DB2-C (improve-dashboards-2, wave 1: the charts, for its life)
web/src/lib/dashboardCharts.ts
web/src/components/dashboards/WidgetRenderer.vue
web/src/components/dashboards/DashboardRuntime.vue
web/src/components/dashboards/zenPillReserve.ts
web/src/styles/statusPalette.ts   # BORROWED by the change's zone map (design 9): the chart-status record and its gate; DONE's file, this change's block names it
web/tests/statusContrast.spec.ts  # BORROWED the same way (the four laws L-A..L-D)
web/tests/dashboardCharts.spec.ts
web/tests/statusPaletteContrast.spec.ts
```

```zone DB2-Z (improve-dashboards-2, wave 2: zen and the strip, for its life)
web/src/components/dashboards/DashboardTabs.vue
web/src/components/dashboards/BoardBareHeader.vue
web/src/views/DashboardsShell.vue
web/src/views/DashboardBoardView.vue
web/tests/boardFullscreen.spec.ts
web/tests/dashboardTabs.spec.ts
web/tests/dashboardNarrowMode.spec.ts
web/tests/boardAnatomy.spec.ts
web/tests/journey/dashboards.e2e.ts
web/tests/journey/ds-shell-zen.e2e.ts
```

```zone DB2-G (improve-dashboards-2, wave 1: grouping, for its life)
web/src/lib/groupDims.ts
web/src/components/filter/TorGroupByPicker.vue
web/src/components/filter/TorGroupLevels.vue
web/src/components/runs/TestRunGroupedList.vue
web/tests/testRunsGroupedLevels.spec.ts
web/tests/groupDims.spec.ts
```

```zone DB2-V (improve-dashboards-2, wave 2: the pages, for its life)
web/src/views/DashboardsManage.vue
web/src/views/DashboardsLanding.vue
web/src/components/dashboards/BoardWidgetView.vue
web/src/components/dashboards/DashboardGridEditor.vue
web/src/components/dashboards/DashboardTemplatePicker.vue
web/tests/dashboardsPages.spec.ts
web/tests/boardWidgetView.spec.ts
```

```zone DB2-D (improve-dashboards-2, wave 3: the docs, for its life)
DESIGN.md
web/STYLEGUIDE.md
web/styleguide/TorZenPill.md
web/styleguide/TorFilterBar.md
docs-site/docs/guides/dashboards.md
openspec/changes/archive/2026-11-24-add-design-system/zones.md
```

```zone DB2-P (improve-dashboards-2, fix round 2: the popover's own shift, for its life)
web/src/components/ui/TorPopover.vue
web/styleguide/TorPopover.md
web/tests/ui/TorPopover.spec.ts
```

`DB2-C` to `DB2-D` and `DB2-P` (fix round 2: `TorPopover`'s `shiftIntoView`, the master's ruling that the primitive owes the hook) are `improve-dashboards-2`'s buckets (its design 9,
appended by the change's fix round per task 0.3), sharing sections of
`DESIGN.md`/`STYLEGUIDE.md` BY SECTION as every docs lane does, and
naming the two BORROWED files of DB2-C (`statusPalette.ts`,
`statusContrast.spec.ts`) beside DONE's ownership of them — multi-bucket
is legal (rule 4); the blocks die when the change archives.
