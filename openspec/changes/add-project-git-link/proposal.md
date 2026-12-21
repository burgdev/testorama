# Proposal: add-project-git-link

## Why

THE SOURCE: the user's report on `v0.1.0-alpha.2`, forwarded by the owner
on Dec 18 with "Make sure to implement all this. Run multiple lanes if
possible ..", its P2 item 8, verbatim (the master's copy for the lanes;
the report's own rule stands, the deployment's hostnames stay out of
this repository, so the owner's repository address is elided below and
is never a fixture in this change):

> 8. **Link a project to its Git repository.** A project setting for the repo URL and provider (GitLab or GitHub, self-hosted base URL), so that commit, branch and merge request links work without a `links.yaml` per run property. Our first project: `avantgarde-system-integration-test` → https://git.[elided: the owner's self-hosted GitLab]/avantgarde/…

P2 is "next releases", behind the alpha.3 P0 and P1. A FEATURE on the
server and the web; one small client capture rides along (design §5,
§11). The owner enters the first project's address by hand, once
(task 9.1's guide): the address is the owner's example, not a fixture.

## The reading (today, made ours; design §1)

- Run links are INSTANCE templates: `links.yaml` run entries (the config
  dir, locked) merged with the API-managed `link_templates` rows
  (`internal/server/routes_templates.go`: `parseRunLinks`, `dbLinks`,
  `effectiveLinks`, `validateLink`, `renderRunLinks`), managed on the
  instance plane (`/api/v1/config/links`, `config:write`,
  `instancePlaneGate`) and rendered over `{testrun.*} {props.*} {var.*}
  {env.*}` by `internal/template`. Two read-sides: the test run detail
  (`handleTestRunDetail`, `links`) and the report status
  (`handleReportStatus`, `renderStatusLinks`).
- A reader who wants a working commit link today needs an operator to
  write one template per link, per deployment, with the host and path
  hard-coded or composed from project variables, plus an RSQL
  `condition` when several projects share the instance; and needs the
  run to carry the sha as a property (`testo upload` stamps
  `git.branch`, `git.tag`, `git.commit`; `environment.properties`
  carries whatever the pipeline wrote). No merge-request id is captured
  by anything today.
- On the web only the Meta tab's Links section shows them, and its text
  is EMPTY against a real server: the server sends `label`
  (`reports.StatusLink`), the view prints `l.name`
  (`TestRunReportView.vue`, `resultLinks`) and the type
  `ReportStatus.links` says `name`; the e2e mocks send `name`, so no
  test ever saw it. The detail's `links` reach no web surface at all.
- The project row (`projects`: id, org, slug, space, kind, name,
  description) has no attribute beside those; project "settings" are a
  separate KV table (`project_settings`); a project has no update route
  (create only).
- RBAC: `project-settings:write` is the maintainer bundle's scope
  (`auth.ProjectRoleScopes`), in the org-maintainer content bundle and
  the owner's star; the org admin is content-blind; a service key
  (a CI key) never carries it; `instance_admin` is operations-only.

## What changes

- **THE PAIR ON THE PROJECT ROW.** A project carries at most one
  repository: a normalized web address and a provider (`gitlab` |
  `github`), two columns on `projects` by one new portable migration
  (`00065`), set together or empty together, read on the project read
  (the listing's rows unchanged). Never a settings-KV key, never a template: the
  repository is the project's identity, as item 9's `projects.yaml`
  already names it beside id, name and description (design §2).
- **THE ADDRESS LAW.** Normalized (trimmed, one trailing `/` and one
  trailing `.git` dropped, scheme and host folded, the parsed URL
  re-serialized so a quote in the PATH is stored percent-encoded) and
  refused by name, each form its own `400 bad-repo` message: half a
  pair, no scheme, the git remote forms, any scheme but http/https, no
  host, a host outside the host-name grammar (a quote, an angle bracket,
  an apostrophe, a unicode name: `R4b`), a user name or password, a
  query (the bare `?` too), a fragment, no repository path, a bad path
  segment, whitespace or a control character, over 2048 characters, a
  provider outside the two, a provider that contradicts `github.com` or
  `gitlab.com` judged by the host's NAME without its port or a trailing
  dot (design §3; the probe: `80-url-probe.log`).
- **ONE WRITE PLANE.** `PUT` and `DELETE /api/v1/projects/{project}/repo`
  on the project plane, `project-settings:write` (a project maintainer
  and above, the org maintainer, the owner, the operator token; never a
  viewer, a developer, the org admin or a CI key), audited
  (`project.repo.set`, `project.repo.clear`); the project read carries
  `repo` (design §4).
- **LINKS AT LINK TIME.** `renderRunLinks`, the one read-side hook,
  builds up to three links for a project with a repository, after its
  template links, through the same engine, the same grammar and the
  same scheme gate: `commit`, `branch`, `merge_request`, each only
  when the run carries a well-formed value (`git.commit`, `git.branch`,
  `git.merge_request`; the sha falls back to the ci-feedback plugin's
  published keys). Each carries `value`, the run's own value (design §5).
- **THE SETTING IS THE ONLY SOURCE OF THE ADDRESS.** A run property
  never names the host: an uploader cannot choose where a reader's
  links point, and a run from another repository is misfiled, not
  linked elsewhere. A template link of the same name wins (design §5.3).
- **NO OUTBOUND REQUEST, EVER.** Link construction only (design §7).
- **THE SCREEN.** Settings, Links, project scope: a Repository section
  (heading, help sentence, Provider, Repository address, Remove
  repository; autosave of the pair; the server's message verbatim at
  the field; read-only with a caption without the scope). The report
  head gains the commit chip, and the build chip and it ride the one
  fact line as rich items of `TorMetaLine`; the Links section prints
  the server's label (design §6). A UI REVIEW IS OWED (A18): the
  evidence pair by ONE COMMITTED recipe (A18: each side's commit and
  every shot's sha256 logged), before and after, at 390 and 1440, light
  and dark (design §8).
- **THE CLIENT CAPTURE.** `internal/vcs` also writes `git.merge_request`
  (`CI_MERGE_REQUEST_IID`; GitHub Actions' `refs/pull/<n>/merge`), so
  the third link lives on `testo upload` without an env-file line
  (design §5.2).
- **DOCS.** The projects-and-settings guide, the run-links guide and
  the CI page carry the setting.

## Returned by name (A16)

- **Item 9, "Projects as config"**: builds on this change's field.
  RETURNED. The sentence this change leaves for it: a declared
  project's `repo` is this change's pair (an address and a provider),
  validated by the same function and written through the same store
  call; this change adds no config-dir file, no reconcile and no
  create-with-repository (`POST /api/v1/projects` is untouched).
- **Item 13, Helm or Kustomize**: separate; nothing here.

## Not in this change (design §11)

Branch and merge-request chips in the report head (the Links section
carries them); the repository in the settings export and import
document; a second known-host table beyond the two public hosts; the
repository on the project listing's rows (the single read carries it).
