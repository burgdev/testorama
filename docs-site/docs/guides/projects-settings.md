import Shot from '@site/src/components/Shot'

# Projects and settings

Settings live on four planes, and overlapping keys resolve
**user > project > space > global > built-in default**. The effective
read states the source of every value, so "why is my table compact"
always has an answer.

| Plane | Scope | Who edits |
| --- | --- | --- |
| **project** | one project | editors via project settings |
| **space** | a space's member projects | admins |
| **user** | you (`/api/v1/me/prefs`) | any authenticated key, own row only |
| **global** | the server | admins |

The web Settings page edits the same keys with a scope picker
(project or global); the sections below name what lives where.

<Shot name="settings-general" alt="Project settings: the scope picker and the topic list">
  Settings: the scope picker and the section list.
</Shot>

## Project settings

- **Report defaults**: the grouping tabs (`grouping_options`, an
  ordered subset of suites/behaviors/packages; empty hides all tree
  tabs, Flat is always offered) and the tab a report opens with.
- **The label-kind registry**: the Allure vocabulary (suite, epic,
  story, severity, ...) plus anything ingested. Each kind carries a
  display name, order, and independent toggles (tree grouping,
  metadata, facets). Kinds an upload introduces land as **drafts**,
  hidden from facets and grouping until confirmed.
- **Defects**: the [resolution policy](defects.md), fingerprint
  overrides, stale window (`stale_after_days`).
- **Filters**: saved filters group by name; groups are created,
  ordered and renamed here.
- **Variables**: project `{var.*}` entries for
  [link templates](issue-trackers.md), resolving project over global.

```sh
curl -X PUT "$API/api/v1/projects/acme/settings" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"values": {"default_group_by": "behaviors", "theme": "dark"}}'
curl "$API/api/v1/projects/acme/settings/effective"   # per-key sources
```

## Spaces

A space is a single-level container for projects (no nesting): it
groups them for navigation, bulk role grants and shared settings
defaults. A member project without an explicit grant for a principal
inherits the space's grant; explicit project roles always win.

<Shot name="space" alt="A space: member projects, shared navigation, aggregate health">
  A space: member projects, shared navigation, aggregate health.
</Shot>

Creating spaces and assigning projects is admin
(Settings, Global scope).

<Shot name="settings-spaces" alt="Space management under global settings">
  Space management under global settings.
</Shot>

## Your own preferences

Theme, density, default project, table columns: self-service under
`/api/v1/me/prefs`, one row per principal.

## Export and import

Every settings plane exports as one schema-versioned document; import
previews a diff before applying and upserts by key without deleting.
The project document carries the settings KV, the label registry
(drafts included), filter groups, project vars and the requirements
and metrics configs. Use it to clone a project's setup to staging.

## Virtual projects

Several repos, one product? A **virtual project** is a read-only view
over one or more real projects, optionally narrowed by a filter
(`label.tier==integration`): run lists, results trees, case history
and CSV exports serve the union.

- When you only need one combined report, the simpler tool is often
  one real project plus a `repo` label per upload. Keep separate
  projects (and reach for a virtual project) when they need
  independent history, permissions or lifecycle.
- Virtual projects are **space bound**: members are picked from one
  space. Create them under Settings, Global scope, Virtual projects
  (admin); the projects overview marks them `(view)`.
- Read-only by design: uploads, triage and settings on a virtual
  project refuse with guidance pointing at the member projects.
- The visibility law: you see exactly the union of what you may see
  in each member, narrowed by the view's predicate. Rows keep their
  real project id; two people with different visibility see different
  totals on the same view, honestly.
- The visibility audit (admin) computes who is blind to which member,
so accidental partial visibility is found before your users find it.
