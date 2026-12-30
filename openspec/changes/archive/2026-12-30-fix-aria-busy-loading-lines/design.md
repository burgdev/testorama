# Design: fix-aria-busy-loading-lines

Census on `main` `b89e212c`: every `.vue` template parsed by Vue's compiler, plus the
strings a script hands a template. A line is named by its sentence, a script's line by
its expression.

## R1: the cure

`TorSkeleton` already carries `aria-busy` itself, so every skeleton is covered and no
change to a primitive cures a hand-written line. A new loading-line primitive would edit
the same files and could move pixels: rejected. Each line gets the attribute the way the
compliant lines do: **static** `aria-busy="true"` where the element exists only while
waiting; **bound** `:aria-busy="<waiting> || undefined"` where it outlives the wait.

## R2: not defects

- A button's word while its own action runs ("Saving…", "Copying…", "Refreshing…").
  A button's word while it loads more of a list ("Loading more…", "Loading more
  pages…") is a loading line: both are busy and pinned today.
- A verb that opens a further step ("Merge…", "Rename…", "Link case…", "Custom label…").
- The mark of a shortened text: `MyTokens`' prefix, the breadcrumbs' fold.
- A `title` or `placeholder` attribute ("Group by: loading…", "Searching <scope>…").
- A select option's label: "(checking…)" in `DetectionPolicyChain`'s `primaryOptions`.
- A line hidden from assistive technology (`TestRunTable`'s wide walk note).
- A redirect that reads nothing: `ProjectHomeRedirect`, `CompareEntryView`.
  (`AppLanding` and `ProjectSpaceRedirect` wait on a read: they are in the table.)
- `DetectionPolicyChain`'s suggestion note: it has no waiting words.
- `PatternEditor`'s "Checking on the server…": a clause inside the breadth confirm's sentence, left by a check that failed, not a line of its own. A running check has its own line, "Compiling with the save's engine…".
- L35's exemptions (a popover, a sheet, a dialog, a root's only child) are the
  empty-state scan's, not this law's: a loading line in a popover is a loading line, as
  `RunSwitcher`'s and `TorFilterValueStep`'s already are.

## The census: lines without `aria-busy` today (all "none")

| file under `web/src` | element and line (cure when bound) |
|---|---|
| `components/settings/CaseVersionLabelForm.vue` | `p` "Loading…" |
| `components/settings/FilterGroupsEditor.vue` | `p` "Loading filter groups…" |
| `components/settings/GlobalRequirementsSources.vue` | `p` "Loading sources…" |
| `components/settings/GlobalSettingsSection.vue` | `p` "Loading settings…" |
| `components/settings/LabelKindRegistry.vue` | `p` "Loading label kinds…" |
| `components/settings/LinkTypesEditor.vue` | `div` "Loading link types…" |
| `components/settings/PropertyTypeRegistry.vue` | `p` "Loading the property registry…", `p` "Loading label kinds…" |
| `components/settings/RepositoryForm.vue` | `p` "Loading…" |
| `components/settings/RequirementsSourcesSection.vue` | `p` "Loading sources…" |
| `components/settings/SpacesSection.vue` | `p` "Loading spaces…" |
| `components/settings/TemplateVarsEditor.vue` | `p` "Loading template variables…" |
| `components/settings/VirtualProjectsSection.vue` | `p` "Loading projects: …" (no ellipsis; bound: `:aria-busy="!projects.errorCopy \|\| undefined"`, the form `SettingsView` uses for the same store), `p` "Loading virtual projects…" |
| `components/settings/DetectionPolicyActiveTypes.vue` | `p` `COPY.candidatesLoading`; `span` `row.words` ‡ (bound) |
| `components/settings/DetectionPolicyChain.vue` | `p` `primaryPluginChecking` ‡ (bound) |
| `components/settings/DetectionPolicyInheritedPlugins.vue` | `p` `r.note` ‡ (bound) |
| `components/settings/DetectionPolicyForm.vue` | `TorMetaLine` of `customsFacts` ‡ (bound) |
| `components/preferences/MySessions.vue` | `p` "Loading sessions…" |
| `components/preferences/MyTokens.vue` | `p` "Loading tokens…" |
| `components/preferences/NotificationsSection.vue` | `p` "Loading subscriptions…" |
| `components/defects/PatternEditor.vue` | `p` "Loading recent failure text…", `span` "Compiling with the save's engine…" |
| `components/defects/ResultDefectLinks.vue` | `p` "Searching…" (popover) |
| `components/defects/tabs/SignatureTab.vue` | `p` "Loading claims…" |
| `components/analytics/LastRunsStrip.vue` | `p` "Loading recent runs…" |
| `components/analytics/MilestoneSourcesCard.vue` | `p` "Loading source rules…", `p` "Loading the setting…" |
| `components/milestones/MilestoneCombobox.vue` | `p` "Loading milestones…" (popover) |
| `components/milestones/MilestonesTable.vue` | `p` "Loading the case census…", the wide row and the narrow row |
| `components/dashboards/BoardWidgetView.vue` | `p` "Loading widget…" |
| `components/dashboards/DashboardFilterBar.vue` | `p` "Loading values…" (popover) |
| `views/BareAttachmentView.vue` | `p` "Loading attachment…" |
| `components/late/HeldText.vue` | the root `div` of "Loading…", as `HeldChart`, `HeldRows` and `HeldPane` do |
| `views/AppLanding.vue` | `p` "Opening…" |
| `views/ProjectSpaceRedirect.vue` | `p` "Opening…" |

32 files, 38 lines. ‡ the words come from a script, and the element also shows a settled
or failed state. Busy only while the candidates read is `loading`. In `DetectionPolicyActiveTypes` the row must also be `row.unresolved`: its span draws the settled rows' words too. `DetectionPolicyInheritedPlugins`' note, `DetectionPolicyChain`'s `primaryPluginChecking` line and `DetectionPolicyForm`'s tier-0 facts show nothing else while the read is `loading`: the read alone decides.

The review's 28 are on file (the lot 3 UI review, "For the queue", item 1, which names the
files, `HeldText` among them). The count fits by inference: the other 10 are
`candidatesLoading`, "Searching…", the four ‡, "Loading projects", "Compiling…",
`AppLanding` and `ProjectSpaceRedirect`.

## Lines that already comply

The raw census reads 54 entries outside the styleguide as busy, on their own element or a region above: 53 drawn lines and the results tree's `aria-label`.

## Acceptance

- **The scan** (`web/tests/loadingLines.spec.ts`): every template element that draws a
  line ending in `…`, its own or a literal it chooses, is busy or under a busy element.
  Busy is a static `aria-busy="true"` or a binding; `aria-busy="false"` is not. Skipped by
  rule: an element under a static `aria-hidden="true"`; an element that is or sits in a
  `button`, unless its line starts with "Loading". Allowed by name, each with its reason:
  `MyTokens`' prefix, `ProjectHomeRedirect`, `CompareEntryView`. Red at the base on each
  literal line of the table. The lines it cannot read (the ‡ lines,
  `DetectionPolicyActiveTypes`' `candidatesLoading` line, `VirtualProjectsSection`'s line
  with no ellipsis) are pinned by file and expression. Mutants: the attribute dropped from
  a settings `p`, `LinkTypesEditor`'s `div`, `PatternEditor`'s `span`, a popover's `p`, `HeldText`'s root `div`, `DetectionPolicyActiveTypes`' `candidatesLoading` line, and "Loading more…"'s button; one set to "false": each red naming its file.
- **The bound lines** (five: the four ‡ and `VirtualProjectsSection`'s): busy while the
  read is pending, not busy once it has failed; in `DetectionPolicyActiveTypes` a built-in
  window's row is not busy while the read is pending. Mutants, per line: the binding
  dropped (the pending cell reds); made static (the failed cell reds); `row.unresolved`
  dropped (the window's row reds).
- **No pixel moves**: for each changed `.vue` file, base and tip are equal once the `aria-busy` attributes and the whitespace inside tags are removed; whitespace between tags and in text still counts (the lane logs all 32). The only
  `[aria-busy` selectors in `web/src` are `CustomPatternsSection`'s `.cps-switch`, scoped,
  on no line here; Naive UI and the Allure components have none. No UI review is owed
  (A18): the code review alone. A file that fails the equality owes the evidence pair.
- L35 reads the same set: none of these elements has a class naming empty, none or
  nothing. axe on the loading states and the loading-states journeys stay green.
