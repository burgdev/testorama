# Design: fix-aria-busy-loading-lines

Census on `main` `b89e212c`: every `.vue` template parsed by Vue's compiler, plus the
strings a script hands a template. Line numbers are that commit's.

## R1: the cure

`TorSkeleton` already carries `aria-busy` itself, so every skeleton is covered and no
change to a primitive cures a hand-written line. A new loading-line primitive would edit
the same files and could move pixels: rejected. Each line gets the attribute the way the
compliant lines do: **static** `aria-busy="true"` where the element exists only while
waiting; **bound** `:aria-busy="<waiting> || undefined"` where it outlives the wait.

## R2: not defects

- A button's word while its own action runs ("Saving…", "Copying…", "Refreshing…").
- A `title` or `placeholder` attribute ("Group by: loading…", "Searching <scope>…").
- A redirect that reads nothing: `ProjectHomeRedirect`, `ProjectSpaceRedirect`,
  `CompareEntryView`. (`AppLanding` waits on two reads: it is in the table.)
- `PatternEditor`'s "Checking on the server…": a confirm strip's fallback copy.
- L35's exemptions (a popover, a sheet, a dialog, a root's only child) are the
  empty-state scan's, not this law's: a loading line in a popover is a loading line, as
  `RunSwitcher`'s and `TorFilterValueStep`'s already are.

## The census: lines without `aria-busy` today (all "none")

| file under `web/src` | line: element (cure when bound) |
|---|---|
| `components/settings/CaseVersionLabelForm.vue` | 335 `p` |
| `components/settings/FilterGroupsEditor.vue` | 302 `p` |
| `components/settings/GlobalRequirementsSources.vue` | 275 `p` |
| `components/settings/GlobalSettingsSection.vue` | 150 `p` |
| `components/settings/LabelKindRegistry.vue` | 292 `p` |
| `components/settings/LinkTypesEditor.vue` | 290 `div` |
| `components/settings/PropertyTypeRegistry.vue` | 320 `p`, 592 `p` |
| `components/settings/RepositoryForm.vue` | 173 `p` |
| `components/settings/RequirementsSourcesSection.vue` | 289 `p` |
| `components/settings/SpacesSection.vue` | 332 `p` |
| `components/settings/TemplateVarsEditor.vue` | 213 `p` |
| `components/settings/VirtualProjectsSection.vue` | 289 `p` (no ellipsis), 390 `p` |
| `components/settings/DetectionPolicyActiveTypes.vue` | 418 `p`; 473 `span` row words ‡ (bound) |
| `components/settings/DetectionPolicyChain.vue` | 366 `p` ‡ (bound), 475 `span` note ‡ (bound) |
| `components/settings/DetectionPolicyInheritedPlugins.vue` | 124 `p` note ‡ (bound) |
| `components/settings/DetectionPolicyForm.vue` | 649 `TorMetaLine` "Loading…" ‡ (bound) |
| `components/preferences/MySessions.vue` | 110 `p` |
| `components/preferences/MyTokens.vue` | 241 `p` |
| `components/preferences/NotificationsSection.vue` | 281 `p` |
| `components/defects/PatternEditor.vue` | 1104 `p`, 1207 `span` "Compiling…" |
| `components/defects/ResultDefectLinks.vue` | 497 `p` (popover) |
| `components/defects/tabs/SignatureTab.vue` | 603 `p` |
| `components/analytics/LastRunsStrip.vue` | 221 `p` |
| `components/analytics/MilestoneSourcesCard.vue` | 505 `p`, 763 `p` |
| `components/milestones/MilestoneCombobox.vue` | 472 `p` (popover) |
| `components/milestones/MilestonesTable.vue` | 616 `p`, 963 `p` |
| `components/dashboards/BoardWidgetView.vue` | 138 `p` |
| `components/dashboards/DashboardFilterBar.vue` | 451 `p` (popover) |
| `views/BareAttachmentView.vue` | 103 `p` |
| `components/late/HeldText.vue` | 17 `span` |
| `components/TestRunTable.vue` | 575 `td` walk note (its `p` twin at 660 is busy) |
| `views/AppLanding.vue` | 82 `p` "Opening…" |

32 files, 39 lines. ‡ the words come from a script, and the element also shows a settled
or failed state: busy only while the candidates read is `loading`.

Against the review's 28: the `…` lines here that stand only while loading are 29. The review's list
was not found (only the ledger's count), so the one extra cannot be named. The other 10:
the five ‡ entries' lines, `VirtualProjectsSection` 289, `PatternEditor` 1207,
`HeldText`, the `TestRunTable` cell and `AppLanding`.

## Lines that already comply (52)

On their own element or a region above: the lines of `TorSkeleton`, `EntityCard`,
`ResultDetailSkeleton`, the results tree, `RunAttention`, `RunOverviewView`,
`AttachmentPreview`, the report, compare, defect, detector and run-list lines,
and `ReportRedirectView`.

## Acceptance

- **The scan** (`web/tests/loadingLines.spec.ts`): every template element that draws a
  line ending in `…`, its own or a literal it chooses, is busy or under a busy element;
  R2's cases are allowed by name, each with its reason. Red at the base on each literal
  line above. Lines the scan cannot read (the script's words: ‡ and
  `DetectionPolicyActiveTypes` 418; the line with no ellipsis) are pinned by name. Mutants: the attribute dropped from a `p`, the `td`, a
  `span`, a popover's `p`: each red naming its file.
- **The bound lines**: busy while the candidates read is pending, not busy once it has
  failed. Mutants: the binding dropped (the pending cell reds); made static (the failed
  cell reds).
- L35 reads the same set: none of these elements has a class naming empty, none or
  nothing. axe on the loading states and the loading-states journeys stay green.
