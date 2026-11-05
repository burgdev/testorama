# settings-planes

## MODIFIED Requirements

### Requirement: Four settings planes with stated-source resolution
The platform SHALL store settings on four planes — global (admin
runtime settings + template vars), space (a per-space KV covering the
space's member projects; single-level project containers, `add-spaces`),
project (a per-project KV plus the surfaces the requirements change
started: extraction config, metrics settings, label registry, filter
groups, project vars) and user (per-principal preferences server-side)
— and every effective-settings read SHALL resolve overlapping keys in
the order user > project > space > global > built-in default, stating
each value's source. The seam SHALL treat the planes as a LIST
(extensible by design). The space plane SHALL fill only member
projects; an ungrouped project resolves user > project > global >
built-in. The space KV surface SHALL be admin-bundled (`spaces:read` /
`spaces:write`).

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, the project's space sets `default_project`, and a global `ui.theme` settings row exists
- **THEN** the effective read answers theme from `user`, density from `project`, `default_project` from `space`, and a theme-less principal answers `global` — never silently merged

#### Scenario: Ungrouped skips the space plane
- **WHEN** a project belongs to no space and the same key exists on the global plane
- **THEN** the effective read answers `global` for that key (the space plane contributes nothing)

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401
