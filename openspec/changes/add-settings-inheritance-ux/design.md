## Context

Opus 5.5 advisor verdict (23:15, full transcript in the advisor lane
activity): nav sorted by plane not topic (P1), General stacks unrelated
cards (P2), default-group-by has two stores and only one works (P3/F7),
Notifications/Integrations misfiled (P4), placeholder noise (P5),
inconsistent empty states (P6), inheritance lock flaws — eye icon,
user-plane mixing, wrong fallback tooltip, two-click override (P7),
unvalidated free-text globals losing types (P8/F5), space plane has no
settings UI and is admin-only (P9/F2), null values shadow inheritance
(F4), resolution order stated three ways (F6), and F1: four of five
inheritable keys have NO consumer outside the settings page itself.

## Decisions

- Chain: default → global → space → project → (user, preferences only).
  Nearest explicit value wins. Governance vs preference kinds declared
  in a server registry; the user level never applies to governance.
- Project-level selector: inherit-from-space (= unset, DELETE) /
  inherit-from-global (= explicit pinned row, new nullable `inherit`
  column on project_settings; beats the space; disabled "not in a
  space" when unassigned) / manual. Space: inherit-from-global/manual.
- Lists (requirement sources) merge additively per level; lower levels
  hide inherited items, never edit; the mode gates which inherited
  layers are included (space-mode: global+space+own; global-mode:
  global+own; manual: own only).
- InheritableSetting.vue props {def, scope, layers, canEdit}; emits
  update:mode/update:value/reset; editor slot; segmented selector —
  manual shows the editor immediately (no unlock step); link/layers
  icon; per-row effective preview listing every layer's would-be value.
  LANDED DEVIATION (review round): no update:value emit — the editor is
  a slot, so value edits flow through the slot's own events; a value
  emit would be a dead contract. Revisit when A1's registry editors
  generate editors without slots.
- API: GET /settings/registry (typed defs, levels); PUT /projects/{p}/
  settings/{key}/source {mode,value?}; GET /projects/{p}/settings/
  resolved + /spaces/{id}/settings/resolved at project-READ access.
  Fold report_settings.default_group_by into the KV store (one truth).

## Phased plan (tasks mirror this)

W1 scope-switcher/topic-nav (web) ∥ W2 InheritableSetting two-way (web)
∥ A1 registry+validation (API) → A2 inherit column + /source + /resolved
(API) → W3 three-way selector + space scope (web) → A3 single group-by
store; A4 space list settings; W4 global req-sources editor. F1 consumers
per key before archive.

## Risks / Trade-offs

- Migration touches project_settings (nullable value + inherit col) —
  portable Up/Down required; space rows unchanged (unset=global already).
- GitLab-style scope model is a nav paradigm shift — W1 ships behind
  the existing route; old anchors redirect.
