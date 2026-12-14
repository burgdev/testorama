# Settings planes: tasks

## 1. Backend (DB + API — this slice)

- [x] 1.1 Migration 00015: project_settings KV, project_vars, label_kinds,
      filter_groups, saved_filters group columns, user_prefs
- [x] 1.2 Project plane: settings KV CRUD (shape-validated overlapping keys),
      label-kind registry (defaults merge, drafts, confirm), filter groups
      CRUD (rename follows filters), group_by options endpoint
- [x] 1.3 User plane: per-principal prefs CRUD under /api/v1/me/prefs with
      settings:self semantics (KindSelf — the principal is the resource)
- [x] 1.4 Effective settings: user > project > global (ui.* settings rows) >
      built-in defaults, every value stating its source
- [x] 1.5 Label-kind discovery at ingest: unseen kinds insert as drafts
      (same batch transaction, insert-only, defaults never materialize)
- [x] 1.6 Saved filters: group + group_order; suggestions carry the group
- [x] 1.7 Project template vars: CRUD + {var.*} renders resolve
      project > global > locked (EffectiveFor)
- [x] 1.8 Export/import per plane: schema-versioned doc, strict shape
      refusal, preview diff (add/update/keep counts), upsert-by-key apply
      in one transaction (project), audit-logged
- [x] 1.9 Auth: project-settings:read rides read:*; project-settings:write
      explicit; global plane admin-gated; me/prefs KindSelf; OpenAPI +
      golden artifact regenerated

## 2. Web Settings page (the web lane's slice — queued)

- [ ] 2.1 Settings page over the three planes (project / user / global  <!-- deferred: web UI wave M1 (landed) -->
      admin), effective-settings surfaced with source chips
- [ ] 2.2 Label registry UI (confirm drafts, toggles), filter-group  <!-- deferred: web UI wave M1 (landed) -->
      editor, saved-filter grouping in the builder
- [ ] 2.3 Export/import UI: paste/upload, preview diff, apply  <!-- deferred: web UI wave M1 (landed) -->

## 3. Wrap-up

- [x] 3.1 Review, fix, commit (backend slice: review pending)  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
