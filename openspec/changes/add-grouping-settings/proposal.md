# Grouping defined in settings; unknown levels dropped (Allure parity)

## Why

The user has required (three times, verbatim): "Hierarchy grouping need to
be defined in the settings. Per default only Suites." and "Do not show
levels which are unknown (same as allure does it, check the source code)."
This change makes both law. Status: **implemented — awaiting review
(task 4.3)**.

## Evolution (add-report-refinements item 9 — rule 7, mid-flight)

While this change was in flight the user evolved the grouping law
(verbatim): "Flat must be selectable; drop Files from the dropdown; the
hierarchy grouping is CONFIGURED IN SETTINGS (grouping by level):
flat/package/behaviour/suites are the default set, every entry
hide-able (and hide-all), only Flat + Suites visible by default; keep
the custom-label option; REMEMBER the user's last choice (e.g. always
show Flat after they enabled it)." Carried by THIS change (see the
MODIFIED requirement in specs/report-grouping/spec.md):

- `files` leaves the `grouping_options` vocabulary (accepted:
  `suites | behaviors | packages`); the tree API's `group_by=file`
  stays (API surface ≠ dropdown).
- Flat is a display MODE pinned first in the dropdown, always offered,
  never a setting entry (the report's flat list renders under it).
- An EMPTY `grouping_options` is the stored hide-all (only Flat);
  only an ABSENT setting answers the Suites default.
- The last choice is remembered DURABLY on the user-pref plane
  (`grouping_last`); a hidden-remembered tab falls back to the first
  visible grouping.
- Item 6 (phantom selection) rides this lane's files (same tree rows):
  leaves select by result id only — see tasks 5.x.

Ownership split (with the refinements lanes): the dropdown UX
(flat/package display + hide toggles) and the tree-row selection fix
are THIS lane's; the popup/filters/chrome refinements (items 1-3, 7,
8, 10-14) are the refinements lanes'.

## What Changes

- **`grouping_options` project setting** (settings plane, project scope):
  the ordered list of grouping tabs the report/tree surfaces offer
  (e.g. `["suites","behaviors"]`). Default when unset: `["suites"]` —
  Suites only. The web renders exactly these tabs, in this order; the
  tab choice persists per user (session). No hard-coded tab set anywhere.
- **Unknown-level dropping**: tree building skips parent levels whose
  label is unknown/absent (a result with only `story` labels must not
  produce an "Unknown feature" node — it nests under its known
  ancestors, or the top). Source of truth: the vendored
  `@allurereport/web-components` tree builder — cite the exact upstream
  behavior in the implementation comment (single-child chain collapse is
  explicitly out of scope here; tracked separately if wanted).
  The user's standing verdict — "hierarchy is still much better in
  Allure" — makes this change a parity deep-dive: tree anatomy
  (chevrons, pills, icons, spacing, indentation rhythm) is reviewed
  against the vendored source via screenshot pairs, not assumed.
- The tree API's fixed groupers read the project's `grouping_options`
  (server-side); `?show=` semantics unchanged.

## Capability: report-grouping

### ADD scenario: Settings-driven grouping tabs

- **WHEN** a project sets `grouping_options = ["behaviors","suites"]`
- **THEN** the report + run-detail tree offers exactly Behaviors and
  Suites tabs, in that order, and no other grouping tabs render
- **WHEN** the setting is absent
- **THEN** exactly one tab renders: Suites

### ADD scenario: Unknown levels never render

- **WHEN** a result lacks labels for an intermediate level of the active
  grouping (e.g. Behaviors with only a story, no feature)
- **THEN** no node labeled "unknown" (any casing) is produced; the result
  attaches to its nearest known ancestor
- **AND** a test pins a fixture with missing intermediate labels
  asserting zero unknown-named nodes across every grouping kind

## Tasks

- [ ] 1. Settings: `grouping_options` key (validation: subset of known
      groupers, order preserved), settings-plane surface + docs row
- [ ] 2. Tree API: groupers driven by the setting; web tabs derive from
      the same list (single source — no hard-coded tab arrays in web/)
- [ ] 3. Unknown-level skipping per the vendored Allure source (cite it)
- [ ] 4. Tests: both scenarios above (server + web) + E2E journey step
- [ ] 5. Review, fix round, commit, archive
