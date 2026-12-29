# Issue trackers

Wire defects to where the work happens: GitHub Issues and Jira.
When a triaged defect is confirmed, Testorama can file the issue
itself, link it back, and keep both directions in sync: defect
transitions create, comment or close the tracker issue, and tracker
webhooks move the defect back (issue closed → defect fixed, mutes
lift). Tracker failures never break triage: outbound calls run on an
async queue whose failures are visible job status, not failed triage
actions.

## Define a tracker

Trackers are defined in `trackers.yaml` (config dir) or over the API
(`PUT /api/v1/config/trackers`, admin). Same-named file entries win;
secrets (tokens, webhook secrets) stay in the file or env, never the
API.

```yaml
# config/trackers.yaml
- name: gh-main
  type: github            # github | jira
  repo: acme/app          # github: owner/repo; jira: base_url + project
  token: ghp_…            # secret: file/env only (env: TESTORAMA_TRACKER_GH_MAIN_TOKEN)
  webhook_secret: whsec_… # signs inbound webhooks
  projects: [shop]        # optional allowlist; empty = all projects
  issue_title: "[{defect.category}] {defect.title}"
  issue_body: |
    Defect {defect.id}: {defect.title}
    Latest failing run: {testrun.title|default:-} ({testrun.id|default:-})
  create_on: known                    # defect state that files the issue
  close_map: {fixed: closed, verified: closed, invalid: closed}
  state_map: {closed: fixed, reopened: known}
```

**Where a token may travel** (the declared-host rule): a tracker token
resolves only for the host its owner declared. A token written in
`trackers.yaml` is declared by its own entry; the host beside it
(the `base_url` in that same operator-owned block). An environment
token is declared by `TESTORAMA_TRACKER_<NAME>_HOST`; without it the
token binds only the type's public default host (`github` →
`api.github.com`; `jira` has none, so a Jira token needs the
declaration). Point a definition anywhere else and it simply runs
without its token, so the credential never follows the name to a host
the operator never declared, not across edits, deletes, restarts or
recreations.

Jira: `base_url` must be absolute http(s), `project: QA` is the key
issues file under, close_map values are Jira transition names
(`Done`, `Won't Do`), and auth is a Bearer token (Cloud API token or
Data Center personal access token).

Issue titles and bodies render through the same template engine as
run links (below) with `{defect.*}`, `{testrun.*}` and `{var.*}`
namespaces. A defect marker is embedded automatically and is what
matches a human-filed issue back to its defect. Every filed or
webhook-mapped issue surfaces in the defect's **Links** tab as the
built-in *Issue* type — tracker-owned rows read-only (their state is
the tracker's, not ours); see
[Defects](defects.md#links-typed-external-links). Preview a render
against a real defect before saving (`POST /api/v1/config/trackers/preview`).

## The two directions

**Outbound** (defect → tracker): reaching `create_on` (default
`known`) files the issue and links it back; reaching a `close_map`
state closes it; any other transition comments. File on demand from
the defect page (or `POST …/defects/{id}/issues`). Jobs retry with
backoff; terminal 4xx errors park immediately with the status in
`lastError` (queue health under the project's trackers settings).
Delivery is at-least-once; creates are idempotent through the
defect↔issue mapping.

**Inbound** (tracker → defect): point webhooks at
`POST /api/v1/trackers/{name}/webhook`. GitHub's native `issues` +
`issue_comment` events are verified by HMAC
(`X-Hub-Signature-256`); Jira webhooks need a proxy or automation
rule adding that header. A comment on a mapped issue lands as a note
in the defect's triage log; an issue state change maps through
`state_map`. Replays dedupe.

## Run links (the template engine)

The same configuration turns what a test run already carries into
**clickable links** next to the report: a commit hash becomes a
commit page, a branch a tree view. A template is literal text with
`{namespace.key}` placeholders, rendered on read, percent-encoded by
default (`|raw` opts out; `{x?}` marks a placeholder optional). A
link with missing pieces is dropped, which doubles as the
"is this applicable" rule.

| Namespace | Contents |
| --- | --- |
| `{testrun.*}` | the run's fields: `title`, `external_ref`, counters, `build_name`, ... |
| `{props.*}` | the run's properties (environment.properties, executor) |
| `{var.*}` | template variables (below) |
| `{env.*}` | allowlisted server environment names (`TESTORAMA_TEMPLATE_ENV`) |

```yaml
# config/links.yaml
- name: commit
  url_template: https://git.example/{props.project}/-/commit/{props.git_hash?}
  label: Commit
  icon: git
  condition: group==nightly   # optional RSQL filter over run fields
```

Templates apply to existing runs instantly (nothing is re-ingested)
and validate at save time: unknown placeholders and filters are
refused immediately. Preview against a real run
(`POST /api/v1/config/links/preview`).

**The project's repository**: the commit, branch and merge request
links need no template. Set the repository on the project (Settings,
General, at the project scope, or the project's `repo` API; see
[Projects and settings](projects-settings.md#the-repository)) and
every run of that project gains the three links from the git context
it carries, with the provider deciding the URL shapes. Templates of
the same names (`commit`, `branch`, `merge_request`) still win: the
setting never overrides what the deployment wrote by hand. A client
older than the merge-request capture writes no `git.merge_request`
property; putting `git.merge_request={CI_MERGE_REQUEST_IID}` in the
env file gives the third link until the client is upgraded.

**Variables**: `{var.*}` resolves from an editable API layer
(`PUT /api/v1/config/vars`) and a deployment-locked layer
(`TESTORAMA_VAR_<NAME>` env, `TESTORAMA_VARS_FILE`); locked wins.
Secret-shaped env names are never readable through templates.

## Security posture

`base_url` must be absolute http(s) at save time (`javascript:` and
friends refused). Outbound calls run through the SSRF netguard by
default: private destinations (loopback, RFC1918 ranges, link-local,
cloud metadata) are refused unless the operator lists the host under
`[trackers] allow_private_hosts` in `testorama.toml` (the on-prem
Jira servers; redirects stay same-host with no scheme downgrade. Tokens
follow the declared-host rule above, and a token-bearing request
itself needs `https` unless its host is on that same allowlist; the
bearer never travels over cleartext http just because the operator
allowed the host.
