# Configure link templates

Turn what a testrun already carries — properties, counters, build metadata — into
**clickable links** (a commit hash becomes a GitLab commit page, a branch a tree view,
a ticket a tracker URL) without touching the upload side. Configuration, not code:
a template is literal text with `{namespace.key}` placeholders and a few value
filters, rendered on **read** — new templates apply to existing testruns immediately,
nothing is re-ingested.

Rendered links surface in two places: the **testrun detail** response
(`GET /api/v1/projects/{p}/testruns/{id}`) and the **report links block**
(`GET /api/v1/projects/{p}/testruns/{id}/report`), which the UI renders next to the
report status.

## 1. The template engine

A template is literal text with placeholders — deliberately not a programming
language: no control flow, no expressions, no attribute walking. That keeps
templates safe to store, completable in a UI and reportable (`unknown placeholder
x`) **at save time** instead of at render time.

```text
https://git.example/{props.project}/-/commit/{props.git_hash}
{testrun.title|first_line}
```

Values are **percent-encoded by default** (templates are URLs — a property value
can never inject URL structure: `branch=x&y` stays one value). `|raw` opts out for
plain-text use. `{x?}` marks a placeholder optional (renders empty, never reported
missing), `{{` and `}}` are literal braces.

| Filter | Effect |
|---|---|
| `raw` | skip percent-encoding (text bodies) |
| `first_line` | first non-blank line, stripped |
| `first` | first element of a list value |
| `lower` / `upper` / `strip` | case / whitespace |
| `truncate:N` | cap at N characters, `…` appended |
| `join:S` | list separator (default `, `) |
| `default:S` | value when the placeholder resolved empty |

A placeholder that cannot be resolved renders empty and is reported in `missing` —
a link with missing pieces is **dropped** (which doubles as the "is this link
applicable" rule). Mark placeholders `{x?}` when absence is normal: the commit
template above renders fine for runs without `git_hash` if written
`{props.git_hash?}`.

### Namespaces

| Namespace | Contents |
|---|---|
| `{testrun.*}` | the run's fields, named like the query API's filter selectors: `id`, `group` (project), `external_ref`, `title`, `lifecycle`, `verdict`, `status`, `start`, `finished`, `created`, `passed`/`failed`/`broken`/`skipped`/`unknown`/`total`/`flaky`, `success_ratio`, `build_name`, `build_order`, `build_url`, `report_url` |
| `{props.*}` | the testrun's properties (environment.properties, executor metadata) |
| `{var.*}` | template variables (below) |
| `{env.*}` | allowlisted server environment names (below) |

## 2. Template variables (`{var.*}`)

Two sources, one rule: **locked wins**.

- **Locked** — the deployment pins values via `TESTORAMA_VARS_FILE` (a JSON or YAML
  mapping, optionally wrapped in a `vars:` key) and `TESTORAMA_VAR_<NAME>`
  environment variables (names are lowercased). The API reports these
  `locked: true` and refuses writes with `409`. The locked layer is resolved once at
  **server startup** (deliberate deployment-owns semantics): changing a
  `TESTORAMA_VAR_*` variable or the vars file needs a **restart** before the API
  and renders pick it up — editable variables, by contrast, apply immediately.
- **Editable** — the `PUT /api/v1/config/vars` API, stored in the settings DB
  with an optional description.

```bash
# deployment-owned (docker-compose / unit env)
TESTORAMA_VAR_GITLAB_HOST=https://git.example

# or a file (git-tracked, JSON or YAML)
echo '{"vars": {"gitlab_host": "https://git.example"}}' > vars.json
TESTORAMA_VARS_FILE=vars.json
```

```bash
# editable at runtime
curl -X PUT http://localhost:8080/api/v1/config/vars -d '{
  "vars": [{"name": "gitlab_host", "value": "https://git.example", "description": "self-hosted"}]
}'
# → {"data": {"vars": [{"name": "gitlab_host", "value": "https://git.example",
#                       "locked": false, "description": "self-hosted"}], "env": [...]}}
```

`GET /api/v1/config/vars` lists every variable with its origin plus the readable
`{env.*}` names; `DELETE /api/v1/config/vars/{name}` removes an editable one.

### The `{env.*}` allowlist

`{env.*}` is not a free pass to the server's environment: only names listed in
`TESTORAMA_TEMPLATE_ENV` (comma-separated) are readable —

```bash
TESTORAMA_TEMPLATE_ENV=GITLAB_HOST,BUILD_NODE
```

— and **never** a name that looks like a secret (`…TOKEN…`, `…SECRET…`,
`…PASSWORD…`, `…CREDENTIAL…`, `API_KEY`, `…PRIVATE…`, case-insensitive): templates
are world-readable, so secret-shaped names are refused even when allowlisted.

## 3. Define links

Two layers, same rule as variables: the **config dir owns** `links.yaml`
(deployment, git-tracked, hot-reloaded, `locked: true` in the API), the **API
layer** (`PUT /api/v1/config/links`) is editable at runtime. Same-named entries:
the file wins, and the API refuses to overwrite or delete a file-owned name
(`409`).

```yaml
# config/links.yaml
- name: commit
  scope: run                    # run links (this surface); default when absent
  url_template: https://git.example/{props.project}/-/commit/{props.git_hash?}
  label: Commit                 # defaults to name
  icon: git
  condition: group==nightly     # optional RSQL filter over testrun fields
  sort_order: 10
  enabled: true                 # default
- name: tree
  url_template: "{var.gitlab_host}/{props.project}/-/tree/{props.branch}"
```

Or at runtime (replaces the whole API layer, all-or-nothing — a bad entry rejects
the PUT without half-applying):

```bash
curl -X PUT http://localhost:8080/api/v1/config/links -d '{
  "links": [{"name": "commit",
             "url_template": "https://git.example/{props.project}/-/commit/{props.git_hash?}"}]
}'
```

Validation happens **at save time**: unknown namespaces, unknown filters and
malformed conditions are `400` immediately. *Unknown property keys* validate fine —
they are reported as `missing` per run (a link that needs them simply doesn't
render for runs without them). Try a template against a real run before saving:

```bash
curl -X POST http://localhost:8080/api/v1/config/links/preview -d '{
  "url_template": "https://git.example/-/tree/{props.branch}",
  "testrun_id": "laf2729…"       # optional; defaults to the most recent run
}'
# → {"data": {"url": "https://git.example/-/tree/main", "missing": []}}
```

`GET /api/v1/config/links` lists the merged set (both layers, with origins) plus
the namespaces and filter vocabulary.

### Sharing the file with prefill templates

`links.yaml` also carries the triage surface's **prefill-link templates**
(spec 12: `scope: test` or `scope: defect`, with `title`/`body` keys for tracker
issue text). The two kinds coexist in one file — run links use `scope: run` (or no
scope), prefill templates use their scope; each surface skips the other's entries.
When mixing both, set `scope: run` explicitly on run entries that carry run-only
keys (`label`, `icon`, `condition`, `sort_order`, `enabled`).

## 4. Where links appear

A testrun detail carries its rendered links — only templates whose condition
matches and whose non-optional placeholders all resolved:

```bash
curl http://localhost:8080/api/v1/projects/acme/testruns/laf2729…
# "links": [{"name": "commit", "label": "Commit", "icon": "git",
#            "url": "https://git.example/acme/-/commit/"}]
```

The report status merges the same links into its `links` block (after any links
the executor itself reported), so the UI shows them next to the report viewer /
link-out routing.

## Notes

- Rendering is read-side: templates apply to existing testruns instantly, and a
  deleted template disappears from old runs on the next read. Because of that, a
  conditional GET on the testrun detail (`If-None-Match` / `?since=`) answers `200`
  — never `304` — whenever the run has rendered links: the ETag tracks ingest
  events, and link edits happen without one. Runs without links keep the cheap
  `304` path.
- The `config:read` / `config:write` API-key scopes govern these endpoints (the
  admin surface); viewers never see the CRUD, only the rendered links.
- Prefill templates (scope `test`/`defect`) still use their own substitution
  engine; the tracker-integrations change ports them onto this shared engine.
