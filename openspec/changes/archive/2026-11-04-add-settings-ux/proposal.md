# Settings UX v2: working property/filter controls + GitHub-style settings IA

## Why

User feedback 2026-11-04, deadline next day: M1 Settings shipped but
against the live server (a) label-kind enable/disable does not work,
(b) filter groups cannot be added, (c) the query builder cannot select
`label.*`/`env.*` fields. Beyond the bugs: the settings page IA is
confusing, many more settings are coming, and project-vs-global
scoping must be obvious everywhere.

## What Changes

### 1. Functional fixes (first, deadline-critical)

- Label-kind usage toggles work end-to-end: enable/disable, draft
  confirmation, usage counts refresh.
- Filter group CRUD works: add/rename/remove groups, assign members,
  drag-and-drop ordering.
- Query builder field selection is TYPE-first: the first step shows
  only the groups/types (build, label, tag, env, var, status, run,
  …), the second step shows that type's values (searchable). Fixes
  `label.platform`/`env.*` selection.

### 2. Settings IA redesign (GitHub/GitLab model)

- Left settings navbar with section headings (General, Labels and
  properties, Filters, Requirements, Integrations, Notifications,
  Gates, Members, Danger zone) — designed for many more sections.
- Plane obvious at every control: badge + lock showing whether the
  effective value comes from user, project, or global.
- Global-with-project-override pattern: when the global value is in
  effect, show it locked with an explicit override affordance (unlock
  = set project value; clear override = fall back to global). Changing
  the global itself happens only in the global plane. User-plane keys
  are user-scoped.
- Drag-and-drop wherever ordering is meaningful (label kinds, filter
  groups).

### 3. Label badges in history

- History rows render SELECTED labels as compact badges:
  `(platform|Elara900) (#|SN00417)` — only the labels the user picked
  for badge display, only when they exist on that entry. The badge
  selection is a user-scoped preference (user-plane settings API).

### 4. Nav shell

- The main left navbar collapses to a mini view (logo + icons only),
  like admin consoles; state persisted per user.

## Impact

web/** via the UI wave lane. Server surface: only the label-badge
user-scoped preference (existing user-plane settings seam) and any
settings-API gaps the fixes uncover. Sequencing: functional fixes
first (deadline), IA redesign second, badges + nav third.
