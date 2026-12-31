import Shot from '@site/src/components/Shot'

# Projects and settings

Settings live on four levels, and overlapping keys resolve
**user > project > space > org > built-in default** (the org's `ui.*`
rows are the fourth tier; the server's own settings, the **global** level
below, stand outside that list). The effective read states the source of
every value, so "why is my table compact" always has an answer.

| Level | Scope | Who edits |
| --- | --- | --- |
| **project** | one project | editors via project settings |
| **space** | a space's member projects | admins |
| **user** | you (`/api/v1/me/prefs`) | any authenticated key, own row only |
| **global** | the server | admins |

The web Settings page edits the same keys with a scope switch
(Project or Global); each scope lists only the sections it can change.
A project has General, Reports, Filter groups, Labels and properties,
Defect verification, Detection policy, JS detectors, Requirement
sources and Milestone sources. Global has Spaces, Virtual projects,
Labels and properties, Defect verification, Requirement sources,
Milestone sources, Link types, Template variables and Server (the
runtime settings, the server's export and import, and the build).
Self-hosting deployments can instead declare projects as
configuration: see [Projects as
configuration](../self-hosting/configuration.md#projects-as-configuration).

<Shot name="settings-general" alt="Project settings: the scope picker and the topic list">
  Settings: the scope picker and the section list.
</Shot>

## Project settings

- **General**: the project's repository (below), and the export and
  import of its settings.
- **Reports**: report defaults, the grouping tabs (`grouping_options`, an
  ordered subset of suites/behaviors/packages; empty hides all tree
  tabs, Flat is always offered) and the tab a report opens with; and
  metrics extraction.
  A custom hierarchy's levels are labels: a result missing a mid-level key attaches to its nearest known ancestor.
- **Labels and properties**: the label-kind registry, the Allure vocabulary (suite, epic,
  story, severity, ...) plus anything ingested. Each kind carries a
  display name, order, and independent toggles (tree grouping,
  metadata, facets). Kinds an upload introduces land as **drafts**,
  hidden from facets and grouping until confirmed.
- **Defect verification**: the [resolution policy](defects.md).
- **Detection policy**: the fingerprint overrides.
- **Filter groups**: saved filters group by name; groups are created,
  ordered and renamed here.

The repository rides the project row itself, not the settings KV: it
never appears in the settings export or import.

```sh
curl -X PUT "$API/api/v1/projects/acme/settings" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{"values": {"default_group_by": "behaviors", "theme": "dark"}}'
curl "$API/api/v1/projects/acme/settings/effective"   # per-key sources
```

The effective read answers the overlapping keys in `data`, each value
with its source (`user`, `project`, `space`, `org` or `default`). The
case version label rides beside that list as `caseVersionLabel`, always
present with exactly `value` and `source`: the label in force for the
project, which is the project's own `cases.version_label` (`source:
project`), else the server's (`source: global`), else none (`source:
default`). The value is the parsed key (`label:<kind>` or
`property:<key>`), `""` when the label is off (no row, an empty row or a
text that is no valid key), and `null` where the server's row is flagged
secret: it still tags the revisions, and its text is shown to no reader,
an instance admin included.

### The repository

A project can carry its git repository: the repository's web address
and its provider (GitLab or GitHub). Every test run of the project
then links its commit, branch and merge request beside the report,
old runs included, and no link templates are needed for those three.

You set it in the web under Settings, General, at the project scope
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
