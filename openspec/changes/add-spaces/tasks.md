# Spaces: tasks

## 1. Data plane

- [x] 1.1 Migration 00028: `spaces` (unique name, description, position),
      `projects.space_id` nullable FK (single level — one hop, SET NULL on
      space delete), `group_space_roles` + `user_space_roles` (the 00019
      role vocabulary + CHECK), `space_settings` KV; additive upgrade test
      over a pre-spaces world with clean rollback

## 2. Auth (store + resolution + scopes)

- [x] 2.1 Space CRUD store: validate name (1-128, single-line), honest
      409 on duplicate, partial update, delete (members ungroup via FK)
- [x] 2.2 Membership: assign replaces any previous space (one hop),
      unassign clears only this space's membership; both invalidate the
      effective-access cache
- [x] 2.3 Space-grant lanes: group + user role upsert/clear (group union
      + personal row, standing predicates ride along — the project-lane
      shape), user detail lists direct space grants
- [x] 2.4 EffectiveAccess: a member project WITHOUT an explicit grant
      inherits the space grant (explicit-beats-inherited; `via_space`
      names the filling space); ungrouped projects unreachable by
      construction
- [x] 2.5 Scope table: `spaces:read|write` route entries (admin plane);
      `spaces` admin-bundled in adminResources — `read:*` and
      project-bounded role wildcards never unlock it

## 3. Server surface

- [x] 3.1 Admin routes: space CRUD + assign/unassign (audited —
      space.create/update/delete, space.project.assign/unassign),
      honest 404/409/400 mapping
- [x] 3.2 Space-grant role routes mirroring the project-role lanes
      (users/{id}/space-roles/{space}, groups/{id}/space-roles/{space},
      audited)
- [x] 3.3 Space settings KV routes (the middle plane) + effective
      resolution user > project > space > global > built-in with source
      "space"
- [x] 3.4 OpenAPI table + schemas + regenerated golden artifact

## 4. Query + web

- [x] 4.1 Projects listing carries spaceId/spaceName, ordered by space
      (position, name) with ungrouped LAST (the root bucket)
- [x] 4.2 Project picker groups by space (spaceless installs keep the
      flat list); settings page gains the Space plane (planes-as-list:
      project / user / space / global)
- [x] 4.3 Spaces admin section: CRUD + membership chips (assign
      ungrouped, ungroup members), honest empty states

## 5. Docs + spec

- [x] 5.1 settings-planes how-to: the four-plane table + space examples
      (create/assign/settings), roles prose
- [x] 5.2 Spec deltas: spaces capability (ADDED) + settings-planes
      (MODIFIED: three → four planes)

## 6. Follow-up slices (explicitly out of this lane — proposal "What
     changes" items queued behind the scope-generalization and
     settings-UX lanes per the proposal's sequencing note)

- [ ] 6.1 Space landing page (member projects + aggregate health)
- [ ] 6.2 Space scope for dashboards, metrics and exports (rides the
      existing scope generalization)
