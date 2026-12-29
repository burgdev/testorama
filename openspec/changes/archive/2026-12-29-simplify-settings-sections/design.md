# Design: simplify-settings-sections

Basis: the approved list (`~/.tmp-ci/master/records/settings-sections-proposal-opus-1228.md`,
"the record"); DESIGN.md "Page anatomy", Settings; STYLEGUIDE "Patterns" and "A11y floors";
the requirement "Tab strips scroll with an overflow affordance" (`web-ui-shell`).
Allure parity (hard rule 6): the vendored report has no settings; nothing to match.

Measured on `main` `5e887e68` with lot 1b of `fix-loading-states`, one seeded world, auth
none, light. Script, readings and shots with their sums: `~/.tmp-ci/settings-sections-spec-logs/`.

## The state today

`TOPICS` in `SettingsView` is one list of 12, drawn at three scopes: 36 pages. A page is empty
where the template has no form for the scope and draws `ScopeEmptyState` instead.

| Read | 1440 | 820 | 390 |
|---|---|---|---|
| Empty pages of 36 | 18 | the same | the same |
| The section list | a column, 443 tall | wrapped, 106 tall | one line: 1,120 px in 366 |
| The open entry in view | yes | yes | Global and Project: 4 of 12 |
| Preferences' strip | a column | a column | 480 px in 366; "Connection & data" cut |

The new lists, their words put into today's strip: about 1,080 px at either scope. At 390
three entries fit, at 820 six (Project) and five (Global). So the strip scrolls at both widths.

## The rulings of the record

**R1. One list, each entry with its scopes.** A section shows at a scope or it does not; it
never changes place.

| # | Label | In the address | It holds, in this order | Global | Project |
|---|---|---|---|---|---|
| 1 | General | `general` | Repository; Export / import | | yes |
| 2 | Spaces | `spaces` | Spaces | yes | |
| 3 | Virtual projects | `virtual-projects` | Virtual projects | yes | |
| 4 | Reports | `reports` (new) | Report defaults; Metrics extraction | | yes |
| 5 | Filter groups | `filters` | Filter groups | | yes |
| 6 | Labels and properties | `labels` | Case version label; at Project also Label kinds and Value types | yes | yes |
| 7 | Defect verification | `defects` | Defect verification | yes | yes |
| 8 | Detection policy | `detection-policy` | Detection policy | | yes |
| 9 | JS detectors | `detectors` | JS detectors | | yes |
| 10 | Requirement sources | `requirements` | Requirement sources | yes | yes |
| 11 | Milestone sources | `milestones` | Milestone sources; at Project also Auto-create | yes | yes |
| 12 | Link types | `links` | Link types | yes | |
| 13 | Template variables | `variables` | Template variables | yes | |
| 14 | Server | `server` (new) | Runtime settings; Export / import; About | yes | |

**R2. A section the scope cannot change is hidden**, not shown locked. THE RULE IS TODAY'S:
the scopes in R1 are the branches of `SettingsView`'s template that mount a form now, read
section by section. It asks the scope and nothing else. It is NOT the rule that disables a
field: that one asks for the reader's rights (`canMaintainProject` in `RepositoryForm`,
`DetectionPolicyForm` and `FilterGroupsEditor`; the server's answer in `DetectorsSection`),
stays inside the forms, and hides no section. Why hidden: a locked page is a page
read for nothing, and an inherited value already names its source on its own row. `ScopeEmptyState` stays for one case, a server
without projects.

**R3. The label is the heading.** A section with one part carries that part's heading. Two
headings change to fit: "Traceability sources" to "Requirement sources" (its load error too),
"Global milestone sources" to "Milestone sources". The browser tab follows ("Filter groups ·
Settings · Testorama"). One exception: "Labels and properties" keeps its name at Global, where
it holds one part, because a section has one name at both scopes.

**R4. The merges are placements.** Each form moves whole: same component, same `scope`,
`project` and paths. No setting changes its key or its route.

**R5. Two scopes: Project, then Global.** The Space choice, its select and their reads leave
the page. A space's name, icon and projects are edited under Global, Spaces: one place per edit, where the design of Nov 22
gave a space its own General page. The API's space
settings stay as they are. The page's description keeps naming the space's value: the server
still applies it.

**R6. The section in an address wins over its scope.**

| Old address | Opens |
|---|---|
| `general` at Global | Server |
| `general` at Project | General |
| `links` at Project | General (the repository was there) |
| a section the named scope lacks | the same section at the scope that has it |
| any section at the Space scope | Global, Spaces |

All 36 old addresses, by scope:

| Section | at Project | at Global |
|---|---|---|
| `general` | Project, General | Global, Server |
| `links` | Project, General | stays |
| `defects`, `labels`, `requirements`, `milestones` | stays | stays |
| `detectors`, `detection-policy`, `filters` | stays | Project, the same |
| `variables`, `spaces`, `virtual-projects` | Global, the same | stays |

The 12 at Space open Global, Spaces.

**R7. With the switch the scope wins.** The open section stays if the new scope has it, else
the new scope's first section opens: General for Project, Spaces for Global.

**R8. The column loses its caption** ("Project · demo"): the switch above says it. No group
headings. This ends "the same topics at every scope" (`SettingsView`'s head comment, and D8 of
the detection policy's design), and does not take two entries of the design of Nov 22 (group
headings in the column, the scope in the path): nine entries need no headings, and new
addresses are a change of their own.

**R9. The strip.** Below 1024 the section list is one line that scrolls sideways; at 641 to
1023 this replaces the wrapped lines. An edge fades only while more lies behind it
(`useScrollFades`). The open entry stands whole and clear of the fade on arrival, after a pick,
after a scope switch, and when the strip's width or entries change. Only the strip moves, never
the page, and it moves at once. Preferences' strip does the same at its own width, 640 and
below; above it Preferences keeps its column.
The part that brings the open entry into view lives in `PaneTabStrip` today; it moves into one
shared composable that all three use. `useScrollFades` watches the entries it finds when the strip mounts, so entries that come later
leave the fade as it was: with Preferences' rules at 600 and 640 the Account group makes the strip
overflow and the state stays `none`. Lot 2 makes it watch the entries that come and go; its other
users' cells stay green unedited. `PaneTabStrip` itself does not fit: its entries are tabs,
these are navigation and stay buttons (Settings) and links (Preferences) with `aria-current`.

## Rulings taken here, beyond the record

**N1. The names in the address stay.** `filters`, `defects`, `detectors`, `requirements`,
`milestones`, `links` and `variables` keep their old word under the new label, so a bookmark, a
detector's link and the page views keep working. `reports` and `server` are new. This is the
one thing a merge moves; the brief's stop ("a field's key or a route") is not met.

**N2. An address without a section, or with an unknown one, opens the scope's first section.**
`?scope=global` opened Runtime settings and now opens Spaces.

**N3. The older redirects follow the list.** `tab=admin` and `runtime` open Server, with or
without a scope (`runtime` alone opened Report defaults). `integrations` opens Template
variables. At the Space scope both open Spaces, as everything there does (R6). `tab=admin` names
Global whatever `scope` says, as today, so `tab=admin&section=labels` keeps writing to the server. `members`, `gates` and `danger` go where `general` goes. The personal sections go to
Preferences first, at any scope.

**N4. The project stays in the address at Global.** Today `goScope` drops it, and the way back
opens the first project of the list: seen with "mobile", which came back as "demo". The record
asks for "project kept"; this is how. The shell already reads the project from Settings'
address (`settingsProject` in `App.vue`), so the rail agrees too.

**N5. The page shows the resolved section from its first frame, and the address is put right
without a history entry**, on every arrival and not only the first. `focus` survives the move
from Global to Project; a malformed one is dropped as today; the rule for foreign keys
(`isSafeQueryKey`) stands. A corrected address counts as two page views, as the old redirects do.

**N6. The Space reads leave.** The page no longer asks `/api/v1/admin/spaces`. Of lot 1b's
forms the project's stay (the placeholder, the error state with Retry, the select's words); the
space's go with their pins.

**N7. About is a block of Server**, with the heading "About" and the footer's four lines. The
server's version is read only there. A reader without the admin right still sees the build.

**N8. Two sentences outside Settings name places that go.** The config loader's refusal of half
a repository says "the project's Links settings": it says "the project's General settings"
(a message string in `internal/config`, no logic). The empty space page says "Settings → Space
plane": it says "Settings, Global scope, Spaces", as the guides do: Settings opens at a
project, whose list has no Spaces.

**N9. The list stays in the file that draws it.** Two readers find the keys there: the docs
shots' key rule (`testidPresent`) and the page view cell of `analytics.spec.ts`. The address
rule is a pure function beside it, so one table can test it.

**N10. A server without projects** still shows the nine Project sections and the one text. Its
action "Open global settings" is a scope switch and follows R7.

## What the empty pages taught

| Fact | Where it stands after |
|---|---|
| The server-wide detection policy is a row of Runtime settings | `defects.md` says so, naming Server (new sentence) |
| Org and space detectors are edited through a project | JS detectors' tier picker; `js-detectors.md` |
| Link types are shared by all projects | `defects.md`, "Links" |
| A space can carry a detection policy | `defects.md`, the planes sentence |
| "Every project reads the same variables" | nowhere: it was false (the API has project variables) |

## The permission surface

The switch chooses what a page writes to, so a slip here writes to the wrong place.

- The list reads the scope, never the reader's rights. A viewer and a maintainer see the same
  nine sections; the server's answer stays final.
- An address that opens Global grants nothing: a reader without the right meets the server's
  refusal there, as today.
- The project named in the address is the one edited, through every redirect and both switches.
- Not in this change: who is offered Global at all (the record's section 6).

| Section | Writes to, today and after |
|---|---|
| General: Repository | the project's `repo` |
| Export / import | General: the project's settings; Server: the server's |
| Reports | the project's settings, report settings, metrics settings |
| Filter groups, Detection policy, JS detectors | the project |
| Labels and properties, Defect verification, Requirement and Milestone sources | the scope's own |
| Spaces, Virtual projects, Link types, Template variables, Runtime settings | the server |

## Acceptance

Each cell is written first and seen red at the base, then the code.

| Cell | Lot | It pins | The mutant that reds it |
|---|---|---|---|
| U1 | 1 | the 36 old addresses, N2, N3, `focus` kept; one table | the scope wins over the section; the Space row dropped; `general` at Global left alone; `focus` dropped; `tab=admin&section=labels` read at Project |
| U2 | 1 | the labels and their order at each scope | Reports offered at Global; two entries swapped |
| U3 | 1 | each of the 18 pages mounts its parts in R1's order with today's `scope`, `project` and paths | Server's export given a project's path; Defect verification at Global given `scope="project"` |
| U4 | 1 | the page view's sections equal the list | `server` left out |
| U5 | 1 | the tab's title is the new label; no read of `/api/v1/admin/spaces` from the page at Project | the old label; the read left in |
| U7 | 1 | the page applies the rule: a replace and no push, on arrival and for an old address that comes while the page is open; an arrow key moves between the two scopes, one tab stop; About without a version line where the status read is refused | the address put right on mount only; a push for the replace; both scopes in the Tab order; the version line drawn empty |
| J1 | 1 | 36 cells: each section at its scope, at 390 and 1440: its entry current, its headings, no `scope-empty`, no sideways scroll | a section's branch dropped; an empty state left beside the repository |
| J2 | 1 | 4 cells: the switch keeps the section; opens the first where the section is missing; Back returns to the section left; the project (not the first listed) survives both ways | the project dropped at Global; a replace for the push; the section left unresolved |
| J3 | 1 | 2 cells at Project: a viewer sees nine sections and Repository read-only with "Maintainer role required"; a maintainer sees the same nine and can edit it | the list filtered by `canMaintainProject` |
| J4 | 2 | 4 cells at 390: first and last section open, both scopes: the entry whole and clear of the fade, the right edge faded, the page not scrolled | the reveal dropped; `scrollIntoView` in its place; the fade's attribute dropped |
| J5 | 2 | 2 cells at 820, both scopes: one line, the last section in view | the wrap restored |
| J6 | 2 | 2 cells at 390 on Preferences: first and last section open, as J4 | the reveal left out of Preferences |
| U6 | 2 | the shared composable, and the fade when entries come late; `PaneTabStrip`'s own cells stay green unedited | the strip read once, not when its entries change; the fade's entries watched only from the mount |

J1 to J5 are the record's 48: 42 in lot 1 and 6 in lot 2. J6 adds two, because the record gives
Preferences the strip but no cell: 50 in all. J1 excepts Server at 390 from the sideways scroll
(see "Returned"), by name, with today's width, and allows 1 px elsewhere: Labels and
properties at a project reads 391 at 390 today. J3 stages the reader by the page's own profile
read; the server's enforcement has its own tests and does not move.

## The tests that move

`settingsShell`, `settingsDetectionPolicyMount`, `repositoryForm`, `pageTitle`, `analytics`,
`milestoneSources` and `projectsfile_repo_test.go` pin old words, the Space scope or the empty
pages. `nav.e2e.ts` reads the build line on arrival: it opens Server. `control-look.e2e.ts`
walks the two new lists and opens Reports for its custom grouping. `metrics-use-menu.e2e.ts` opens
Reports: the form it clicks leaves General. `loading-states.e2e.ts` loses J6's space cell and keeps the project's.
`a11y.vis.ts` scans General at Project and Server at Global.
`popover-engine.e2e.ts` needs a page that scrolls. General loses Reports and the footer, so it
moves to Labels and properties (2,562, 907 and 2,335 px of range at 390, 820 and 1024; General
today has 544, 0 and 281). No visual baseline shows Settings.

## Evidence (A18, the full form)

One recipe, the cells of the new `settings-sections.e2e.ts`: shot before the assertions, each
side's log naming its commit and every shot's sha256. Before: the lot's base on `main`; after:
the tip. Light and dark, 390 and 1440.
Lot 1: the 18 pages, and at the base the pages they come from; a space without projects (N8). Lot 2: J4, J5 and J6's states.
Axe on each. The UI review reads three things: Server's three blocks as one page, the switch in
its new order, and the strip's fade against the open entry's fill.
No colour, token or font moves.

## Zone

| Lot | File | Shared with |
|---|---|---|
| 1, 2 | `views/SettingsView.vue` | `fix-loading-states` 1b (first); `fix-touch-floors` 3 |
| 1 | `lib/settingsAddress.ts` (new), `lib/analytics.ts` | none |
| 1 | `settings/RequirementsSourcesSection.vue`, `settings/GlobalRequirementsSources.vue`, `analytics/MilestoneSourcesCard.vue`: a heading each | none |
| 1 | `settings/ScopeEmptyState.vue`, `settings/RepositoryForm.vue`: comments | none |
| 1 | `views/SpaceView.vue`: one sentence | `fix-loading-states` 1b (first) |
| 1 | `internal/config/dir.go`: one message and its comment | none |
| 1 | tests: `settingsShell`, `loading-states.e2e.ts` | `fix-loading-states` (its lots 2 and 3 for the second) |
| 1 | tests: `settingsDetectionPolicyMount`, `repositoryForm`, `pageTitle`, `analytics`, `milestoneSources`, `nav.e2e.ts`, `popover-engine.e2e.ts`, `control-look.e2e.ts`, `metrics-use-menu.e2e.ts`, `visual/a11y.vis.ts`, `projectsfile_repo_test.go`; new: `settingsAddress.spec.ts`, `settings-sections.e2e.ts` | none known |
| 1 | `scripts/screenshot-sweep.mjs` | none |
| 1 | `DESIGN.md`; guides `projects-settings.md`, `requirements.md`, `defects.md`, `issue-trackers.md` | none known |
| 2 | `views/PreferencesView.vue` | `fix-touch-floors` 3 |
| 2 | `report/PaneTabStrip.vue`, `composables/useStripReveal.ts` (new), `composables/useScrollFades.ts`, `web/STYLEGUIDE.md` | none known |
| 2 | tests: `settings-sections.e2e.ts`, new `useStripReveal.spec.ts` | none |

The record's list also named `docs-shots.table.json` and `spaces.md`. Neither changes: the
ids, the paths and the sentence stay true. The docs shots refresh by their own workflow. The sweep keeps its cell
`settings-project-links` with the old address: two landed recipes read it.

## Order

1. `fix-version-label-scope-view` before lot 1. A maintainer can read "off" on the version
   label while a global one applies; with the empty pages gone that row is the only witness.
2. Lot 1b of `fix-loading-states` before lot 1: its placeholder, error state and select words
   are the base.
3. Lot 3 of `fix-touch-floors`: whichever is ready first; one lane holds `SettingsView` at a
   time. The second to land carries the first one's work:
   - lot 3 first: the strip clips what stands above and below it, so lot 2 keeps the
     entries' 44 px inside the strip, at 820 too, where lot 3 met wrapped lines;
   - this change first: lot 3 finds one line at 820, two scope buttons, and the health link
     under `section=server`.
4. Lot 2 after lot 1.

**Two open changes hold words this one makes false.** Their deltas are not yet in
`openspec/specs`, so this change cannot modify them. At lot 1's landing the master folds:
- `fix-loading-states`, "A page states nothing it has not read": "for the project and space
  selects of Settings with the guidance under them" becomes "for the project select of Settings
  with the guidance under it"; the scenario "Settings before the projects are read" loses "; at
  the space scope the same holds of "No spaces visible"".
- `fix-touch-floors`, "The coarse-pointer floor reaches the named sites": "the Settings'
  Filters section" becomes "the Settings' Filter groups section".

The master owns both deltas and records the folds in the ledger. If one of the two changes has
archived by then, its words stand in `openspec/specs`: this change takes that requirement as
MODIFIED instead, with the same words, and is validated again.

## Returned

- **Server scrolls sideways at 390.** The table of Runtime settings makes the page 698 px wide,
  today and after. A table on a phone wants its own row layout: with `fix-touch-floors-settings`.
- The record's section 6 stands as it is: Global for a maintainer, project variables, the
  attachment chip's door to nowhere, one switch in two tables.

## Unsure of

- **Q1. Global opens on Spaces** (N2), so the server's keys are one step further for whoever
  opened Settings, Global for them. The approved order says so; the UI review sees it first.
- **Q2. The switch turns around**: Global stood on the left and now stands on the right. The
  record approves it; a habit of the hand breaks once.
