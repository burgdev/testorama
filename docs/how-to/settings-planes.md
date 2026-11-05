# Settings planes: project, user, space, global

Testorama stores settings on four planes. This page covers the API
surface (the web Settings page builds on it):

| Plane | Scope | Where | Who |
| --- | --- | --- | --- |
| **project** | one project | `/api/v1/projects/{project}/settings…` | readers via `read:*`, editors via `project-settings:write` |
| **space** | one space's member projects | `/api/v1/admin/spaces/{id}/settings` | admin only (`spaces:read` / `spaces:write`) |
| **user** | one principal (you) | `/api/v1/me/prefs` | any authenticated key — its own row only |
| **global** | the server | `/api/v1/settings` + `/api/v1/config/vars` | admin only |

The **space** plane (single-level project containers, `add-spaces`) is
the middle plane: a space groups projects for navigation, bulk role
grants and shared settings defaults. Overlapping keys (`theme`,
`density`, `default_group_by`, `table_columns`, `default_project`)
resolve **user > project > space > global > built-in default** — a
space value fills exactly the gap between per-project overrides and
deployment defaults. The effective read states the source of every value:

```sh
curl -H "Authorization: Bearer $KEY" \
  "$API/api/v1/projects/acme/settings/effective"
# {"data":[{"key":"theme","value":"dark","source":"user"},
#          {"key":"density","value":"compact","source":"project"},
#          {"key":"default_group_by","value":"suite","source":"default"}, …]}
```

Global defaults live in the admin runtime settings under `ui.*` names
(`PUT /api/v1/settings` with `{"name":"ui.theme","value":"dark"}`).

## Spaces

A space is a single-level container for projects (no nesting — a
project belongs to at most one space; URLs stay flat):

```sh
# create + assign (both audited)
curl -X POST -H "Authorization: Bearer $ADMIN" \
  -d '{"name":"Payments"}' "$API/api/v1/admin/spaces"
curl -X POST "$API/api/v1/admin/spaces/{id}/projects/payments-api"

# the shared defaults for every member project
curl -X PUT -H "Authorization: Bearer $ADMIN" \
  -d '{"values":{"theme":"dark"}}' \
  "$API/api/v1/admin/spaces/{id}/settings"
```

Deleting a space ungroups its projects (nothing else changes). Space
**roles** ride the same vocabulary as project roles: a user or group
holds one role per space, and a member project WITHOUT an explicit
grant for that principal inherits the space grant (explicit project
roles always win). The space surface is admin-bundled — `spaces:read`
/ `spaces:write` scopes; the viewer wildcard `read:*` never unlocks it.

## Project properties

A typed KV plane — set keys, read the list, delete single keys. Known
overlapping keys are shape-validated on write:

```sh
curl -X PUT -H "Authorization: Bearer $KEY" \
  -d '{"values":{"default_group_by":"behaviors","theme":"dark"}}' \
  "$API/api/v1/projects/acme/settings"
curl -X DELETE "$API/api/v1/projects/acme/settings/theme"   # one key
```

### Grouping tabs (`grouping_options`)

The report/tree hierarchy tabs are a project setting
(`add-grouping-settings`, evolved by `add-report-refinements` item 9):
an **ordered array** over the tab vocabulary
`suites | behaviors | packages` — duplicates and unknown values refuse
with a 400 naming the accepted list (`files` was dropped from the
dropdown by the user's refinement). Absent: the default — one tab,
**Suites** (plus the always-offered Flat list). Present but EMPTY: the
**hide-all** — only Flat renders. The web renders exactly these tabs,
in this order, on every report surface; **Flat** itself is a display
mode pinned first in the dropdown, always offered and never a setting
entry; the user's last choice (tab, Flat, or custom label) is
remembered durably per user (`grouping_last` on the user-pref plane).

```sh
curl -X PUT -H "Authorization: Bearer $KEY" \
  -d '{"values":{"grouping_options":["behaviors","suites"]}}' \
  "$API/api/v1/projects/acme/settings"
curl "$API/api/v1/projects/acme/results/groupings"
# {"data":[{"key":"behaviors","label":"Behaviors"},
#          {"key":"suite","label":"Suites"}]}
```

The Settings page edits this in **Report defaults** (the single source
for grouping) — the same card sets which tab a report opens with
(`default_group_by`, constrained to the active tabs).

## The label-kind registry

Every project has a registry of label kinds — the preseeded Allure
vocabulary (`suite`, `epic`, `story`, `package`, `owner`, `severity`, …)
plus anything ingested. Each kind carries a display name, an order, and
independent usage toggles: `useTree` (offered as a results-tree
group_by), `useMetadata`, `useFacet`, and a `hidden` kill switch.

Kinds an upload introduces that the registry does not know land as
**drafts** — visible in the registry, hidden from facets and group_by
options until you confirm them:

```sh
curl "$API/api/v1/projects/acme/settings/label-kinds"          # the registry
curl -X PUT -d '{"position":20,"useTree":true,"useMetadata":true,
                 "useFacet":true,"status":"confirmed"}' \
  "$API/api/v1/projects/acme/settings/label-kinds/flakinessBand"
curl "$API/api/v1/projects/acme/results/group-by"              # tree options
```

Deleting a kind you never edited is a no-op (the built-in default
reappears); deleting an edited default falls back to the built-in
values.

## Filter groups

Saved filters group by name. Groups are persisted and ordered on the
settings surface; renaming a group follows the saved filters carrying
it, deleting one leaves them ungrouped:

```sh
curl -X POST -d '{"name":"Regression","position":0}' \
  "$API/api/v1/projects/acme/settings/filter-groups"
curl -X POST -d '{"name":"flaky","filter":"flaky=ge=1",
                 "favorite":true,"group":"Regression"}' \
  "$API/api/v1/projects/acme/filters"
```

Autocomplete suggestions for saved filters report the group.

## Template variables per project

`{var.*}` renders resolve **project > global**, with the
deployment-locked layer (`TESTORAMA_VARS_FILE` / `TESTORAMA_VAR_*`)
still winning over both:

```sh
curl -X PUT -d '{"vars":[{"name":"gitlab_host","value":"https://acme.git"}]}' \
  "$API/api/v1/projects/acme/config/vars"
curl "$API/api/v1/projects/acme/config/vars"   # project / global / effective
```

Deleting a project variable falls back to the global scope at render
time — nothing breaks.

## Your own preferences

`/api/v1/me/prefs` is self-service: every authenticated key (and the
admin) manages exactly its own row — `default_project`, `theme`,
`density`, `table_columns` are the known keys today:

```sh
curl -X PUT -H "Authorization: Bearer $KEY" \
  -d '{"values":{"theme":"dark","default_project":"acme"}}' \
  "$API/api/v1/me/prefs"
```

## Export and import

Every plane exports as one schema-versioned document; import previews a
diff before it applies, and refuses documents it does not understand
(alpha honesty — no cross-version ceremony):

```sh
curl "$API/api/v1/projects/acme/settings/export" > acme-settings.json

# preview: what changes, what stays — nothing written
curl -X POST -d "{\"apply\":false,\"doc\":$(cat acme-settings.json)}" \
  "$API/api/v1/projects/acme/settings/import"

# apply: upsert-by-key per section, one transaction, never deletes
curl -X POST -d "{\"apply\":true,\"doc\":$(cat acme-settings.json)}" \
  "$API/api/v1/projects/staging/settings/import"
```

The project document carries the settings KV, the label registry
(drafts included), filter groups, project vars, and the requirements +
metrics configs. The global document (`GET /api/v1/settings/export`,
admin) carries non-secret runtime settings and global vars — secrets
never export, and imports refuse secret-shaped names. Your own
preferences export/import through `/api/v1/me/prefs/export` and
`/api/v1/me/prefs/import` with the same shape.

> **Note (spaces:write).** Granting space roles and assigning projects
to spaces indirectly confers powers over those projects' access — the
same precedent as groups:write. Spaces admin is admin-bundled.
