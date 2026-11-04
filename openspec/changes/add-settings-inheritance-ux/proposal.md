# Settings inheritance UX: scope switcher, topic nav, three-way source selector

## Why

User law (verbatim): "For the settings which could take their values
from global, group or project it needs to be possible to select/change
it at all these levels. Often on project level I can set either take
global or take group or manually change it." Plus: the settings page is
"still messy" (user). The Opus 5.5 advisor verdict (design.md, verbatim)
found the deeper truth: navigation is sorted by plane instead of topic,
and **of the settings that are supposed to inherit, only one works end
to end today** — the rest have no real consumers.

## What Changes

1. **Scope switcher + topic nav (W1)**: Settings opens with a scope
   selector (Global / a Space / a Project, in the URL); the SAME
   sections list at every scope; "My account" (preferences, tokens,
   sessions, notifications) splits out; Integrations→Variables renamed;
   placeholder nav entries removed; consistent empty states.
2. **`InheritableSetting` (W2→W3)**: one reusable row with the
   three-way source selector — project level: *inherit from space* /
   *inherit from global* / *manual* (space: inherit-from-global/manual;
   global: plain). Effective-value preview with the full layer chain;
   governance vs preference kinds (user level only on preferences);
   list-settings merge semantics (additive + per-item hide); inherit
   icon, not eye; no unlock-then-edit two-step.
3. **API (A1–A2)**: server settings registry (typed, validated at every
   level, global ui.* as JSON), nullable `inherit` column (explicit
   "pinned to global"), `PUT …/settings/{key}/source`, `/settings/
   resolved` reads at project-read access (not /admin).
4. **Correctness fixes (F1–F7)**: every inheritable key gets a real
   consumer or is dropped; single default-group-by store; space-plane
   settings UI + read access; global requirement-sources editor; null
   values never shadow inheritance; consistent resolution-order docs.

## Capability: settings-inheritance

### ADD Requirement: Selectable at every level

- **WHEN** an inheritable setting renders at project level
- **THEN** an explicit selector offers "inherit from space" (default,
  unset), "inherit from global" (pinned, explicit), and "manual value",
  each with an effective-value preview naming the winning layer

### ADD Requirement: Resolved reads for every viewer

- **WHEN** a maintainer opens settings
- **THEN** the resolved chain (default/global/space/project[/user]) is
  readable at project-read access, and every write is validated against
  the server registry

### ADD Requirement: Every key has a consumer

- **WHEN** the change archives
- **THEN** no inheritable setting exists without a real consuming
  feature, and default-group-by has exactly one store

## Tasks

## 1. Web slices

- [ ] 1.1 W1: scope switcher + same-sections nav + My-account split + re-files + placeholder removal + empty states
- [ ] 1.2 W2: InheritableSetting (two-way first: inherit/manual), inherit icon, fixed fallback tooltip, user-plane removal from project editor
- [ ] 1.3 W3: three-way selector + effective preview + Space scope (after 2.2)
- [ ] 1.4 W4: global requirement-sources editor

## 2. API slices

- [ ] 2.1 A1: settings registry + typed validation at all levels + global ui.* as JSON + null-shadow fix (F4/F5)
- [ ] 2.2 A2: inherit column migration + /source write + /resolved reads at project-read access (P9/F2)
- [ ] 2.3 A3: single default-group-by store (P3/F7), report sidebar reads resolved value
- [ ] 2.4 A4: space plane for list settings (add + hide at space level) + list modes

## 3. Correctness sweep

- [ ] 3.1 F1: real consumer per inheritable key (theme, density, table_columns, default_project) or drop the key
- [ ] 3.2 F6: resolution order stated once (docs + comments + badge agree)

## 4. Ship

- [ ] 4.1 Interactions + motion per AGENTS.md rule 9; review (claude-sonnet-5-5), fix round, commit, push, demo rebuild, archive
