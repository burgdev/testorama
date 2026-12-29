import Shot from '@site/src/components/Shot'

# Projects and settings

Settings live on four levels, and overlapping keys resolve
**user > project > space > global > built-in default**. The effective
read states the source of every value, so "why is my table compact"
always has an answer.

| Level | Scope | Who edits |
| --- | --- | --- |
| **project** | one project | editors via project settings |
| **space** | a space's member projects | admins |
| **user** | you (`/api/v1/me/prefs`) | any authenticated key, own row only |
| **global** | the server | admins |

The web Settings page edits the same keys with a scope picker
(project or global); the sections below name what lives where.
Self-hosting deployments can instead declare projects as
configuration: see [Projects as
configuration](../self-hosting/configuration.md#projects-as-configuration).

<Shot name="settings-general" alt="Project settings: the scope picker and the topic list">
  Settings: the scope picker and the section list.
</Shot>

## Project settings

- **Report defaults**: the grouping tabs (`grouping_options`, an
  ordered subset of suites/behaviors/packages; empty hides all tree
  tabs, Flat is always offered) and the tab a report opens with. A
  custom hierarchy's levels are labels: a result missing a mid-level key
  attaches under its nearest known parent.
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
- **Repository**: the project's git repository, its web address and
  its provider (GitLab or GitHub). It rides the project row itself, not
  the settings KV: it never appears in the settings export or import.

```sh
curl -X PUT "$API/api/v1/projects/acme/settings" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"values": {"default_group_by": "behaviors", "theme": "dark"}}'
curl "$API/api/v1/projects/acme/settings/effective"   # per-key sources
```

### The repository

A project can carry its git repository: the repository's web address
and its provider (GitLab or GitHub). Every test run of the project
then links its commit, branch and merge request beside the report,
old runs included, and no link templates are needed for those three.

You set it in the web under Settings, Links, at the project scope
(each change saves at once; a maintainer role on the project is
required), or through the API:

```sh
curl -X PUT "$API/api/v1/projects/demo/repo" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"url": "https://git.example.com/team/demo", "provider": "gitlab"}'
curl -X DELETE "$API/api/v1/projects/demo/repo"   # clear it
```

The address must be an absolute http(s) web address; the server
normalizes it (trailing slashes, a .git suffix, the capital host) and
refuses by name what it cannot turn into safe links. A project declared
in `projects.yaml` carries its repository in the file's `repo` key,
under the same law (see [Projects as
configuration](../self-hosting/configuration.md#projects-as-configuration)).

## Spaces and virtual projects

Spaces group projects for navigation and shared defaults; virtual
projects read several projects as one. Both moved to their own page:
[Spaces and virtual projects](spaces.md).

## Your own preferences

Theme, density, default project, table columns: self-service under
`/api/v1/me/prefs`, one row per principal.

## Export and import

Every settings level exports as one schema-versioned document; import
previews a diff before applying and upserts by key without deleting.
The project document carries the settings KV, the label registry
(drafts included), filter groups, project vars and the requirements
and metrics configs. Use it to clone a project's setup to staging.
