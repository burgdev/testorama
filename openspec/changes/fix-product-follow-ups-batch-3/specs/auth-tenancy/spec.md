# auth-tenancy Specification

## MODIFIED Requirements

### Requirement: Saved-filter scoping and per-viewer favorites
Saved filters SHALL be scoped personal (owner), group (members), or
project (everyone); editors SHALL save personal filters only
(enforced at write; group/project saves are maintainer+). The favorite
flag SHALL be per viewer — favoriting a shared filter is a personal
act stored in a per-viewer favorites table.

THE SCOPE GROUP IS THE GROUP SCOPE's OWN (openspec
fix-filter-group-membership-persist: a named group was accepted outside
the group scope and discarded, the write answering 200). The scope
group (`groupId`, the user-management group whose members a group
filter is visible to) is NOT a filter group of the Settings surface:
the display grouping is carried by the group NAME (web-ui-settings
"Grouped saved filters"). A create or an update naming a scope group
while the filter's scope is not the group scope (after the body's own
scope change, when it carries one) SHALL be refused 400 before any role
is asked; a write SHALL NOT accept a group it does not keep. The group
scope SHALL name an existing group: a create or a re-scoping into it
without one SHALL be refused 400, one naming no existing group 404; an
update leaving the scope and the group as they are SHALL keep them; a
re-scoping out of the group scope SHALL clear the stored group (a
personal or project filter carries none).

DELETED RBAC GROUPS NEVER STRAND SAVED FILTERS (openspec
fix-product-follow-ups-batch-3, item 5: deleting a user-management group
cascaded memberships and roles by foreign key while leaving
`saved_filters` rows with `scope='group'` pointing at the deleted
`group_id`, invisible to former members yet still returned to admins and
maintainers with a dead `groupId`). Deleting a user-management group
(`UserStore.DeleteGroup`) SHALL atomically remove all `saved_filters`
rows with `scope = 'group'` and `group_id = <deleted group id>` in the
same database transaction as the `groups` delete (per-viewer
`filter_favorites` cascade via foreign key; `personal`, `project`, and
other groups' filters SHALL remain untouched; group-scoped filters SHALL
NEVER be widened to `project` scope on group deletion). As a read-side
invariant backstop for any pre-existing database row whose scoping group
no longer exists, saved-filter list and single-row reads
(`listFiltersSync`, `getFilterRow` backing `GetFilter`, `UpdateFilter`,
and `DeleteFilter`) SHALL exclude any `scope = 'group'` row whose
`group_id` is absent from `groups` (omitted from `GET /filters`, and
`404` on `GET`, `PUT`, and `DELETE /filters/{id}` for every viewer,
admins and maintainers included), so no API response SHALL return a
group-scoped filter naming a non-existent `groupId`.

#### Scenario: Editor cannot save a shared filter
- **WHEN** an editor-role user saves a filter with group or project scope
- **THEN** the write is refused; personal saves succeed

#### Scenario: Read visibility follows the scope
- **WHEN** a viewer lists a project's saved filters
- **THEN** project filters appear for everyone, group filters for the group's members (and maintainers), personal filters for their owner only — pre-existing rows keep their project-wide visibility

#### Scenario: Favoriting is a personal act
- **WHEN** a viewer favorites a group or project filter
- **THEN** only that viewer's list shows it as favorite; other viewers' flags are untouched

#### Scenario: Invisible filters never leak
- **WHEN** a viewer requests a foreign personal filter by id
- **THEN** the response is a plain 404, indistinguishable from a missing filter

#### Scenario: A scope group is never discarded
- **WHEN** a viewer who may edit a saved filter updates it naming a `groupId` while its scope is personal or project, or creates one naming a `groupId` without the group scope (a maintainer; an editor naming the project scope)
- **THEN** the write is refused 400 naming the `group` field as the road to a filter group, the editor's by the body and never the role check's 403, and the stored filter is as it was; on the tip the update answers 200 and drops the id, the create answers 201 without it; with the refusal dropped from the update the 200 returns, from the create the 201; with the create's refusal placed after the role check the editor's 403 returns

#### Scenario: The owner's own wire is a refused body, never a re-scoping
- **WHEN** an editor-role user updates their own personal filter naming a `groupId`
- **THEN** the write is refused 400 (the body is wrong whoever sends it), and the same user's update naming a group NAME succeeds as the owner's edit; on the tip the first write is refused 403 as a re-scoping; with the refusal placed after the role check the 403 returns

#### Scenario: An empty scope group on another scope is no write
- **WHEN** a viewer who may edit the filter updates it with an empty `groupId` on a filter whose scope is not the group scope
- **THEN** the update succeeds and the scope and the group are as they were; with the empty group refused the update fails

#### Scenario: Entering the group scope names an existing group
- **WHEN** a maintainer re-scopes a personal or project filter to the group scope
- **THEN** a body naming no group is refused 400, one naming no existing group 404, one naming an existing group moves the filter with it; with the required-group check dropped the first write succeeds, with the existence check dropped the second does

#### Scenario: Leaving the group scope clears the group
- **WHEN** a maintainer re-scopes a group filter to personal or project
- **THEN** the stored scope group is cleared and the answer carries no `groupId`; a body naming a `groupId` on the way out is refused 400; with the clear dropped the group survives the move

#### Scenario: An unchanged scope and group are kept
- **WHEN** a maintainer updates a group filter naming its name alone, its scope alone, its scope and its group again, or its group alone
- **THEN** each update succeeds and the filter keeps its scope and its group; with the refusal reading the body's scope alone the last update is refused

#### Scenario: Deleting an RBAC group removes its group-scoped saved filters atomically
- **WHEN** an admin deletes a user-management group that owns a `scope='group'` saved filter (with a per-viewer favorite), alongside a `project` filter, a `personal` filter, and a second group's filter
- **THEN** the delete answers `204`, the deleted group's saved filter and its `filter_favorites` rows are removed in the same transaction, former members, maintainers, and admins all see it absent from `GET /filters` and get `404` on `GET`/`PUT`/`DELETE /filters/{id}`, while the `project`, `personal`, and other group's filters survive untouched; dropping the in-transaction `saved_filters` sweep leaves the row in `saved_filters` (redding the storage pin)

#### Scenario: A pre-existing stranded group-scoped filter never surfaces on any API road
- **WHEN** a `saved_filters` row carries `scope='group'` with a `group_id` absent from `groups` (e.g. a row predating the cascade fix) and a member, maintainer, or admin calls `GET /filters`, `GET /filters/{id}`, `PUT /filters/{id}`, or `DELETE /filters/{id}`
- **THEN** the stranded filter is omitted from every viewer's list and every single-row road answers `404` (never returning a dead `groupId` and never widening visibility to `project`); dropping the `EXISTS(SELECT 1 FROM groups ...)` backstop from `listFiltersSync` or `getFilterRow` returns the dead `groupId` to admins and maintainers and reds the pin
