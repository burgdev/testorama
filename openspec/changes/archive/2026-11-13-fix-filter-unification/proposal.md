# Proposal: fix-filter-unification (one filter component, everywhere)

## Why (owner ruling, verbatim — 2026-11-13)

> "Improve the filter, again should be one component for everywhere,
> but not always everytging makes sense. E.g. inside a test run i
> dont need to filter properties (this are all the same). The filter
> should only show prooerties and labels defiend in the settings.
>
> Most or all should have a prefix, like label. build. , executor,
> env. (Not sure what we all have). I can then select it from the
> group.
>
> Favorites or templates should be fixed as name inside the filter,
> not the filter itself.
>
> The or and and has a different height than the rest.
>
> How to handle multi lines? Either just one line scrollable, only
> multiple when typing. Maybe option for a larger view (dialog) ..
> ask ux designer.
>
> For some places, e.g. test runs or dash boards, i sometimes want
> favorites, outside the input field for fast access (e.g. platform
> linux and windows). Favorites and templates are project wide
> defined or personal (similiar to dashboards, you need permission
> for it).
>
> Verify and test all this visually.
>
> Make sure everywhere we can filter sinewhere this component can be
> used. Must be flexible enaugh .."

## What changes

### 1. One component, context-aware (the unification law)

Every filterable surface uses THE one filter component
(FilterBuilder's successor). Context declares which field groups
apply: inside a testrun, properties are constant (hidden); on
cross-run surfaces (test runs, cases, defects, dashboards, compare),
the full context-appropriate set shows.

Surfaces to unify (inventory): TestRuns, Cases, CaseDetail, Defects
(+ compare bars), Dashboards (board + view + manage), Milestones,
the compare views, the report tree's history filter, SpaceView.

### 2. Settings-defined fields only

The picker shows ONLY properties/labels DEFINED in the project
settings (the filter_groups section + label_kinds already exist
server-side). No free-form field enumeration; unknown fields are not
offered.

### 3. Prefixed namespaces, group-selected

Fields carry their namespace prefix (label.build. , executor. ,
env. , ... — the full inventory of what exists is part of the work)
and are selectable FROM their group in the picker. A grouped picker:
namespace → fields.

### 4. Favorites/templates as names

A saved favorite/template renders as its NAME inside the filter (a
chip/pill), not the raw RSQL string. Editing reveals the underlying
expression.

### 5. The and/or height bug

The AND/OR operator chips match the height of the surrounding tokens
(fix now).

### 6. Multi-line handling (UX designer decides)

One line scrollable; expand on typing; a larger dialog view — the
UX designer (claude-opus-5-5) rules on the pattern; the owner asked
for exactly this consultation.

### 7. Quick favorites outside the input

On test runs and dashboards: favorite chips OUTSIDE the input field
for one-click apply (e.g. "platform linux", "platform windows").

### 8. Favorites/templates scoping

Personal OR project-wide, with permission for project-wide (the
dashboards model: shared-with-project needs write permission).

### 9. Visual verification

Every surface screenshotted and reviewed (the standing law) before
the change archives.

## Open questions (for the UX designer, then the owner if needed)

- The multi-line pattern (single-scroll vs grow-on-type vs dialog)
- Where the quick-favorite chips live per surface (density vs reach)
- The picker's grouping presentation (namespace sections vs flat
  with prefix chips)
