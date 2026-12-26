# Design: add-page-titles

## The state today

| Read | Where | Finding |
|---|---|---|
| The tab's title | `web/index.html` | the constant "Testorama"; no writer in `web/src` |
| Names the shell already has | `runContext` (runs, keyed by id), `projects`, `dashboards` stores | enough for runs, projects, spaces, boards and widgets |
| Names only a view has | the selected test, the test case, its metrics, the external test, the defect | each view must publish its name |
| Project ids | the projects listing | a created project's id is a full id, and `projectLabel` returns it until the listing loads |
| The server's 404 | `Server.serveUIShell404` | HTML around a JSON payload; no link; monospace |
| The app's 404 | `NotFoundView` | reached under `/spaces/`, `/projects/` and `/preferences/` (`shellPathPrefixes`) or by an in-app link; every other unknown address gets the server's page |
| Analytics | `Umami.Describe`, `lib/analytics.ts` | see "The landing condition" |

## Rulings: the title

**R1. The grammar is page, project, Testorama**, joined by " · ". The
page comes first because a narrow tab shows only the first words. No em
dash, sentence case, no count and no status: a title that changes with
every live result would be noise.

**R2. A test names its run too**: "api/login · Nightly #141 · demo ·
Testorama". The brief asks for the test and the review's example adds the
run. Both hold: the same test open from two runs is this product's most
common pair of tabs, and without the run the two titles are equal.

**R3. One table, one writer.** `lib/pageTitle.ts` is pure: a table with
one entry per route name, and `pageTitle(route, names)`. The composable
`usePageTitle` is called once, in `App.vue`, and is the only code that
assigns `document.title`. `App.vue` is the host because it renders both
the shell and the bare branch, so bare and embedded routes are covered. A
hook in the router alone would miss names that arrive after the
navigation. The table sits outside `routes.ts`, which stays pure data.

**R4. Names are keyed by id.** The run's name comes from `runContext`,
which works this way already. A small store, `pageNames`, does the same
for the names only a view has: the view writes `id -> name` when its
fetch lands, and the title reads the name of the id in the address. So
an old name can never appear under a new address, and an embedded mount
(the case pane on Test cases, a defect in the report) writes a name the
title does not ask for. No cleanup on unmount is needed.

**R5. Before the name: the short id, or the noun.** For a citable entity
the title shows `shortId` (the ULID display law: prefix plus the last 7).
Where `shortId` passes a foreign id through unchanged it shows the
registry's noun (`ENTITY`: Test run, Test result, Test case, Defect), and
for things without a citable id (a board, a widget, a space) the noun in
the table. A
load that fails keeps this fallback: the title still says which address
this is, and the page's heading says what went wrong.

**R6. The project appears by its listed name, or not at all.** Until the
listing is loaded, or when it lacks the project, the segment is left out.
`projectLabel` is not used here, because it falls back to the raw id.

**R7. Settings and Preferences name the open section**: "Access tokens ·
Preferences · Testorama". Each section is a history entry of its own.
Both views publish the label they already resolve, legacy links included,
under their route's name. `/settings` is not a project route, so it names
no project.

**R8. A selection in a list's query keeps the list's title** (`?case=` on
Test cases, a suggestion on Defects). The title follows what the route
names: a path parameter, or the report's selected test.

### The table

"Name or X" means the loaded name, else X. Every row ends in "·
Testorama"; "P" means the project segment stands before it.

| Route name | The page's own part | P |
|---|---|---|
| `landing`, `project-space-redirect`, `project-home` | Opening | |
| `report-legacy`, `report-legacy-testorama` | Report link | |
| `dashboard` | Projects | |
| `space` | the space's name ("General" for the reserved segment) or Space | |
| `dashboards` | Dashboards | P |
| `dashboards-manage` | All dashboards | P |
| `board` | the board's name or Dashboard | P |
| `board-edit` | Edit, then the board's name or Dashboard | P |
| `board-widget` | the widget's title or Widget, then the board's name or Dashboard | P |
| `testruns` | Test runs | P |
| `testrun-report` | the run's title, else its external reference, else `RUN-…` | P |
| `testrun-report`, a test selected | the test's name or `RES-…`, then the run as above | P |
| `report-external` | the same as a selected test | P |
| `testrun-compare` | Compare, then the run as above | P |
| `compare-mode`, `compare-results` | Compare | P |
| `report-compare` | Report comparison, then the run as above | |
| `bare-attachment` | Attachment, then the run as above | |
| `cases` | Test cases | P |
| `case-detail` | the case's name, else its full name, else `CASE-…` | P |
| `case-metrics` | Metrics, then the case as above | P |
| `defects` | Defects | P |
| `defect-detail` | the defect's title or `DFC-…` | P |
| `milestones` | Milestones | P |
| `settings`, `preferences` | the section's label, then Settings or Preferences | |
| `storage` | Storage | |
| `login` | Sign in | |
| `styleguide` | Style guide | |
| `not-found` | Nothing at this address | |

- The parts of one row are joined by the same " · ".
- `report-external`, `report-compare` and `bare-attachment` do not write
  the run to `runContext`: they show its short id unless the same tab has
  loaded its report. No page fetches a name for the title alone.
- `testrun-detail` and `defect-compare` are redirect records: no reader
  settles there, so they have no entry.
- A legacy report link can stop on an error, so its title names the link
  and does not promise that something is opening.
- Before the first navigation settles the route has no name and the title
  stays "Testorama", as served.
- The compare modes share one title: an earlier ruling makes the mode a
  tab, never a noun after the page's name.

## Rulings: the breadcrumb

**R9. Preferences gets the plain leaf Settings has** (`sectionLabel` in
`App.vue`). Nothing else in the trail moves.

## Rulings: the unknown address

**R10. One text on both pages.**

| Part | Text |
|---|---|
| Heading | Nothing at this address |
| Sentence | The link may be old or mistyped. Check the address, or go to your projects. |
| First link | Go to projects |

The heading says what happened, the sentence and the links say what to do
next. It is the shared state's grammar, and the page's h1 stays.

**R11. In the app the second link is "Go to <project name>"**: the last
project this browser visited, opened on its dashboards. It shows only
when the loaded listing still holds that project, so it never leads to a
second dead end. `TorResourceState` gains two optional props, `alsoLabel`
and `alsoTo`, rendered beside the back link in the same style; no other
caller passes them. This widens that component's "one teal action" to
two on this page alone: both are ways out, and neither is a verb. It is a
named exception to DESIGN.md's "ONE teal action"; that sentence and the
component's doc comment both gain it.

**R12. On the server's page the second link is "Go to your start page"**,
to `/`. The server cannot know the last project: the record lives in the
browser, and the page runs no script. `/` resolves it (`AppLanding`): by
default the last project, or the start page the reader chose. The label
says "start page" because that is true in both cases.

**R13. The server's page looks like the product.**
- The logo, the system font (monospace only for the path and the
  payload), the light and dark values of the app's own tokens, and links
  at least 44 px tall on a coarse pointer.
- The path stays, escaped, in `<code>`. The JSON payload stays verbatim in
  a wrapping `<pre>`, now inside a closed `<details>` named "Technical
  details": the security spec and the server's tests read it there.
- The logo is an `<img>` with an empty `alt`: a binary built without the
  web UI has no logo file and shows nothing in its place.
- No script and no change to `uiBaseCSP`.
- The title is "Nothing at this address · Testorama". The build notice in
  the same file becomes "Web UI not built · Testorama": the same em dash,
  one string.

**R14. The reserved planes keep JSON.** A person who types an unknown
`/testruns/…` address still sees JSON. Answering by the `Accept` header is
a contract change for API clients and is not in the findings.

## The landing condition

The analytics spec says: "No user identifiers, no test data content, no
project/run/test names." Umami's tracker was read at v1.40.0, v2.0.0,
v2.9.0, v2.13.2, v2.19.0, v2.20.0 and v3.0.0:

- its switch is `data-auto-track`; `data-auto-pageview`, which
  `Umami.Describe` writes, appears in none of them;
- from v2 on, with tracking on, it reports each history change with the
  resolved path and the page title;
- from v2 on, a named event (`umami.track(name, props)`, the form
  `lib/analytics.ts` uses) carries the path and the title as well, even with tracking off.
  No code calls the shim's named events today; the first caller would
  leak.

The path leak exists today. This change would add names to it, so it must
not land before the fix. The fix is a change of its own
(`fix-umami-auto-track`): it is a privacy defect in another capability, it
owes its own review, and it should not wait for this one. Its content, for
the master:

1. `Umami.Describe` writes `data-auto-track="false"`; the analytics spec's
   requirement names that attribute.
2. The shim sends page views and events through the tracker's function
   form, keeping `website` and dropping the title, path and referrer. Of
   the versions read, v2.9.0 is the first with that form; v2.0.0 rejects it
   and v1.40.0 has no `umami.track`, so the change names its oldest
   supported tracker.
3. Page views need that form anyway: from v2.9.0 on, `track({ url })` sends
   the object as it is, without the website id (v2.0.0 adds the id, but
   the title and referrer too). Once automatic tracking is off, they
   would otherwise reach Umami without one.

Plausible's script was not read. Our calls to it pass no title.

## Pins and mutants

| Pin | What it asserts | The mutant that reds it |
|---|---|---|
| U1, unit, the table | every named route in `routes` that is not a redirect has an entry, and no entry lacks a route | an entry removed; a route added without one |
| U2, unit, one case per row | the exact title with names loaded, and before they load | the parts reordered; the separator changed |
| U3, unit, the id law | with full ids and nothing loaded, no title holds a full id, a created project's id and a foreign id included | `shortId` replaced by the id; `projectLabel` used for the project |
| U4, unit, the live title | the title changes on navigation and again when the name arrives; run A's name never shows under run B's address | the store keyed by "last written"; the watcher on the route alone |
| U5, unit, one writer | `document.title` is assigned in one file under `web/src` | a second assignment |
| U6, unit, the views | each of the seven publishing views writes its name under the right id | a write removed |
| U7, unit, `NotFoundView` | the text, both links, no second link for an unknown or absent last project | the listing check removed |
| U8, unit, the trail | on Preferences the trail ends in "Preferences" with `aria-current` | the label removed |
| G1, Go, the 404 page | the title, the heading, the sentence, both links with their targets, no em dash, no script, the escaped path, the payload inside a closed `<details>`; 404 and headers as before; an unknown path under each reserved plane answers JSON | the projects link's target changed; the old title; `<details open>` |
| J1, journey, 1440 and 390 | Test runs, then a run, then a test in it: `document.title` at each step, then Back restores the run's title | the watcher removed |
| J2, journey, 1440 and 390 | an unknown address at the server and one under a project: the links work, axe is clean, no sideways scroll | the links' targets swapped |

The existing pins stay green unchanged: `TestUIShell404Page`,
`TestUIShell404EscapesQuotesAndPreservesJSON`, the router 404 cell of
`oneShell.spec.ts` and the organization URL tests.

## The evidence (A18)

- **Full form**, because markup moves: the server's 404, `NotFoundView`
  and the Preferences trail, each at 1440 and 390, light and dark, before
  (at the change's base) and after, by J2 and one Preferences leg of the
  same recipe, shots before assertions, with axe and contrast ratios.
- **Cheap form** for the titles: J1's `document.title` reads. A screenshot
  does not show a tab.
- The styleguide's TorResourceState section is not changed, so its visual
  baseline does not move.

## The zone

| File | Change |
|---|---|
| `web/src/lib/pageTitle.ts` (new) | the table and `pageTitle` |
| `web/src/stores/pageNames.ts` (new) | names keyed by id |
| `web/src/composables/usePageTitle.ts` (new) | the one writer |
| `web/src/App.vue` | the call; the Preferences leaf |
| `TestRunReportView`, `ReportExternalView`, `CaseDetailView`, `CaseMetricsView`, `SettingsView`, `PreferencesView` in `web/src/views/`; `components/defects/DefectView.vue` | each publishes its name, one write |
| `web/src/views/NotFoundView.vue` | the text and the second link |
| `web/src/components/ui/TorResourceState.vue`, `web/styleguide/TorResourceState.md` | the two props; the doc comment's exception |
| `DESIGN.md` | one sentence after "with ONE teal action." (R11) |
| `internal/server/routes_ui.go` | the 404 page; the notice's title |
| `docs-site/docs/guides/web-navigation.md` | the section on tab titles |
| tests | `pageTitle.spec.ts` (new), `page-titles.e2e.ts` (new), `oneShell.spec.ts`, `it_ui_test.go` |

`router/index.ts` and `routes.ts` are read, not changed.
The order: one owner at a time. `TestRunReportView` is in the zones of
`fix-false-facts`, `improve-test-view-results-first` (with
`CaseDetailView`) and `improve-run-view`; `ReportExternalView` is in
`fix-result-a11y`'s. The implementation opens from the `main` that holds
all four. `DESIGN.md` is shared with `improve-run-view`, in another section.
