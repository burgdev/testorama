# Design: add-project-git-link

Written at `main` `7edf5920`. A4: behaviour and acceptance here; code
by symbol; test mechanics are the implementer's, checked in review.

## 1. Today, read by symbol

1. **Run links are instance templates.** `internal/server/routes_templates.go`:
   `parseRunLinks` (the `links.yaml` run entries, locked), `dbLinks`
   (the `link_templates` table, 00010), `effectiveLinks` (file wins by
   name), `validateLink` (`template.Validate` over `RunNamespaces`,
   `template.ValidateURLTemplateScheme`), `renderRunLinks`, THE
   read-side hook: enabled, the RSQL `condition` (`linkConditionMatch`),
   `template.Render(l.URLTemplate, s.runContext(...))`, `Complete()`,
   then the render-side scheme gate. Managed at `/api/v1/config/links`
   (`config:write`, `KindGlobal`, `instancePlaneGate`): one set per
   deployment, none per project.
2. **Two read-sides.** `handleTestRunDetail` (`routes_query.go`): `d.Links`
   into `query.TestRunDetail.Links` (`query.RunLink{name,label,icon,url}`).
   `handleReportStatus` (`routes_reports.go`): `reports.StatusOf` lists
   the declared `report.links` property (`reports.TestRunLinks`), then
   appends `renderStatusLinks` as `reports.StatusLink{label,url}`.
3. **What a run carries.** `testrun_properties(key, value, source)`:
   `ingest.ParseExecutor` stamps `executor.*`, `build.name`,
   `build.order`, `report.url`, `build.url`; `environment.properties`
   lines ride as typed; `internal/vcs.Capture` composes the CI
   environment over `.git` reads and `upload.go` stamps `git.branch`,
   `git.tag`, `git.commit`. No merge-request id is captured anywhere;
   Allure result labels are per result and carry no sha; the only other
   sha reader is the ci-feedback plugin's table (`examples/plugins/ci-feedback/engine.go`).
4. **The web.** `TestRunReportView.vue`: the Meta tab's Links section (`run-meta-links`,
   `resultLinks` = `report.links.slice(0, 8)`) binds `safeHref(l.url)`
   and prints `l.name`; the wire key is `label`, so the text is EMPTY
   against a real server (since `5c292912`; the e2e mocks in
   `web/tests/security/probe-init.js` send `name`, why no test saw it).
   `TestRunDetail.links` is typed nowhere in the web and rendered
   nowhere; only `internal/commands/full/query.go` prints it. The head's
   fact line (`p.rp-meta`): the build chip (`build.order` + `build.url`,
   `a.rp-build`, an inert span when unsafe) is its own element before
   `TorMetaLine`; source-read, it shares no separator with the first
   fact (no whitespace in the template, no margin in the rule); the demo
   runs carry no `build.order`, so no screenshot shows it.
5. **The project row and its settings.** `projects` (00001: id,
   org_id, slug, space_id, kind, name, description, created_at); one
   route (`handleProjectCreate`, `projects:write`, `KindGlobal`), no
   update route; `query.ProjectItem` through `GetProject` (hand SQL;
   optionals `omitempty`). Precedents: 00046 (ADD COLUMN), 00060 (a
   cross-column CHECK on ADD COLUMN). Project SETTINGS are another
   table, `project_settings` (`project-settings:write`).
6. **RBAC** (`internal/auth`): `project-settings:write` is the
   maintainer bundle's (`ProjectRoleScopes`), the org maintainer's and
   the owner's (`OrgContentScopes`); the org admin is content-blind; the
   service bundle lacks it; the operator kinds hold the star. The web's
   gate: `canMaintainProject` (`web/src/lib/collab.ts`).

**Today's reader** needs an operator's template per link and the sha on
the run; **an absent property** drops the link silently; a present one
shows an icon-only anchor.

## 2. Storage: the pair on the project row

One portable migration, `internal/db/migrations/00065_project_repo.sql`
(ONE file, SQLite AND Postgres; `sqlc.yaml`'s schema list gains its line):

    ALTER TABLE projects ADD COLUMN repo_url      TEXT NOT NULL DEFAULT '';
    ALTER TABLE projects ADD COLUMN repo_provider TEXT NOT NULL DEFAULT ''
        CHECK (repo_provider IN ('', 'github', 'gitlab'))
        CHECK ((repo_url = '') = (repo_provider = ''));  -- the pair law (00060's precedent)
    -- +goose Down: DROP COLUMN repo_provider; DROP COLUMN repo_url;

Every row reads `('', '')`: nothing is rewritten, every INSERT writer
stays valid. A KV row was set aside: the repository is the project's
identity (item 9's `projects.yaml` names it beside id, name and
description), read in the run's own row at link time, bounded by a
CHECK where an open KV's shape check cannot. The statements are sqlc
queries in a new `internal/db/queries/projects.sql` (`GetProjectRepo`,
`SetProjectRepo`: both columns, `WHERE id = ? AND org_id = ?`, through
`dbqueries.Rebind{DB}`); `dev sqlc` regenerates `models.go`.
`query.ProjectItem` gains `Repo *query.RepoRef` (`json:"repo,omitempty"`),
filled by `GetProject` alone: the listing's rows stay byte-identical.
The settings export and import document does not carry it (§11).

## 3. The address law (`internal/repo`, a new pure package)

`ParseRepoAddress(raw string) (RepoRef, error)` trims surrounding
whitespace and parses with `net/url`; the stored form is the parsed URL
re-serialized (`url.URL.String`) with `u.Host` folded to lower case,
one trailing `/` dropped from the path and then one trailing `.git`;
a port stays, and a quote or an angle bracket in the path is stored
percent-encoded (never breaking an attribute); in the HOST none is
admitted (R4b: Go's `String` writes a quote, an angle bracket or an
apostrophe back byte for byte). Refusals, judged in this order: R0, R1,
R11, R10 (a scan of the raw string, before the parse), then the parse
(R2 to R9; R8 and R9 judge the path AFTER the two drops, by its decoded
segments, `u.Path`), then R12, R13; each `400` code `bad-repo` with that
message (and guidance where listed); nothing is written on any of them:

| # | the form | message (guidance) |
|---|---|---|
| R0 | not an object, or neither key present | code `bad-repo-body`: `The body needs a repository: {"url": "https://…", "provider": "gitlab"}.` |
| R1 | half a pair (one key non-empty, the other absent or empty) or both empty | `Set the repository address and the provider together; to remove both, use DELETE.` |
| R2 | no scheme (`git.example.com/team/tool`, `/team/tool`, the remote `git@host:team/tool.git`), or unparsable | `The repository address must be a full web address starting with http:// or https://.` (guidance: `Paste the address the repository opens at in a browser, not the git remote.`) |
| R3 | a scheme other than http and https (`javascript:`, `data:`, `ftp:`, `ssh:`, `file:`, `vbscript:`) | `The repository address must use http or https; the scheme "<scheme>" is not allowed.` |
| R4 | no host | `The repository address names no host.` |
| R4b | a host outside the host-name grammar: letters, digits, `-`, `.`, `_`, a bracketed IP literal, a numeric port (`https://host"/p`, `https://host"><script>/p`, a unicode name) | `The repository address's host carries a character a host name cannot have; an international name is pasted in its ASCII (punycode) form.` |
| R5 | a user name or a password (`https://user:pw@host/p`, `https://git@host/p`) | `The repository address must not carry a user name or a password; remove the "user:password@" part.` |
| R6 | a query, the bare `?` too (`u.ForceQuery`: stored, it turns every built link's path into its query) | `The repository address must not carry a query string; remove everything from "?" on.` |
| R7 | a fragment | `The repository address must not carry a "#" fragment.` |
| R8 | no repository path (`https://gitlab.com`) | `The repository address names no repository: it needs the path after the host, like https://gitlab.com/group/project.` |
| R9 | a path segment that is empty, `.` or `..`, or holds a backslash, a space or a control character | `The repository address's path has an empty segment, a "." or ".." segment, a backslash, a space or a control character.` |
| R10 | a control character anywhere, or whitespace inside the address (in or before the host) | `The repository address contains whitespace or a control character.` |
| R11 | longer than 2048 characters | `The repository address is longer than 2048 characters.` |
| R12 | a provider outside `gitlab` and `github` | `The provider must be "gitlab" or "github".` |
| R13 | `github.com` with `gitlab`, or `gitlab.com` with `github`, judged on the host NAME (`u.Hostname()`, the port and one trailing `.` dropped, as `links.ParseIssueURL` reads it) | `The host "<host>" is <GitHub's|GitLab's>; the provider must be "<github|gitlab>".` |

Known hosts are exactly `github.com` and `gitlab.com` (the folded host
name, as R13 reads it); any other host takes either provider.
The value grammars: `ValidCommitSHA` (7 to 64 hex digits),
`ValidBranchName` (the ref-name grammar `internal/vcs` applies to names
read from disk, `validRefName`, exported for this reader; at most 255
bytes), `ValidMergeRequestID` (1 to 12 ASCII digits, not all zeros —
`links.issueNumber`'s law: a unicode digit never mints).
`Templates(provider)` answers the three built-in templates.

## 4. The API (the project plane)

- `GET /api/v1/projects/{project}`: `data.repo` is `{url, provider}` or
  ABSENT when the project has none (the struct's own `omitempty`
  grammar: absent means none; optional, never nullable, in the OpenAPI).
- `PUT /api/v1/projects/{project}/repo`, body `{"url", "provider"}`:
  `200 {data: {url, provider}}` with the stored pair; R0 to R13 answer
  `400`; an unknown project, and a virtual project's id, answer the
  project read's `404 project-not-found` (a virtual project's runs belong
  to its members). The value already stored answers 200 and writes nothing.
- `DELETE /api/v1/projects/{project}/repo`: `204`; with no repository
  still `204` and no audit row.
- `internal/auth/routes.go`: both routes `KindProject`, scope
  `project-settings:write` (never `projects:write`, the admin plane's
  create lane): a project maintainer or admin, the org maintainer, the
  org owner, the operator token, a key holding the scope in that
  project write; never a viewer, a developer, the org admin, a CI key (P9).
- Audit: `project.repo.set` (target `project:<id>`, after = the stored
  pair) and `project.repo.clear` (before = the pair that left).
  `openapi.go` gains the two operations and `ProjectItem`'s `repo`.

## 5. Link time

### 5.1. The builder

`renderRunLinks` keeps its order and its gate, LOSES today's no-template
short-circuit (`if len(links) == 0 { return nil }`: the owner's case is
no template at all) and, after the template links, calls the builder when
the run's project row (`it.ProjectID`,
the real project: a virtual view does not rewrite `testruns.project_id`)
carries a pair (`GetProjectRepo`). The builder reads the run's values,
validates each (§3) and renders, through `template.Render`, the
provider's three templates in the links.yaml grammar over the context
`{"repo": {commit, branch, merge_request}}` (an absent or invalid value
is left out, so the engine reports the placeholder missing and the link
drops, the engine's own rule):

| name | gitlab | github | label |
|---|---|---|---|
| `commit` | `{base}/-/commit/{repo.commit}` | `{base}/commit/{repo.commit}` | `Commit` |
| `branch` | `{base}/-/tree/{repo.branch}` | `{base}/tree/{repo.branch}` | `Branch` |
| `merge_request` | `{base}/-/merge_requests/{repo.merge_request}` | `{base}/pull/{repo.merge_request}` | `Merge request` on GitLab, `Pull request` on GitHub |

`{base}` is the stored address, the template's literal prefix, so
`template.ValidateURLTemplateScheme` holds by construction and every
run value is percent-encoded as a path segment by the engine. The
reader: the sha from `git.commit`, else `git_sha`, `GIT_SHA`,
`GITHUB_SHA`, `CI_COMMIT_SHA` (the plugin's table, its order); the
branch from `git.branch`; the id from `git.merge_request`. `query.RunLink`
and `reports.StatusLink` gain `Value string` (`json:"value,omitempty"`),
present on these three alone; both read-sides carry the links
unchanged otherwise (the detail's ETag law stands).

### 5.2. The client capture (`internal/vcs`)

`CaptureFromEnv` gains `Context.MergeRequest`, written as
`git.merge_request` by `Context.Properties` when non-empty: GitLab's
`CI_MERGE_REQUEST_IID`, GitHub Actions' `GITHUB_REF` of the form
`refs/pull/<digits>/merge`; the ASCII digits alone; a non-digit value and the
other providers write nothing; `--no-git-props` covers it as the other
three; `Context.String()` narrates it (`merge_request=…`). The server
half stands alone (§11): the capture makes the third link live on
`testo upload` without an env-file line — a client OLDER than this
change still needs one (task 9.1's sentence).

### 5.3. Precedence, ruled

- **The setting is the only source of the address.** No run property
  names the host, ever: the pair is an editor's, under
  `project-settings:write`; a property is any `results:write` key's (a
  CI job), so a property choosing the host would put every reader's
  link targets under the uploader's control; a run from elsewhere is
  misfiled, not linked elsewhere. The run supplies values, never addresses.
- **A template link of the same name wins**; the setting's links come
  after the templates (commit, branch, merge_request; the Links section
  keeps its cap of eight, the chip reads the uncapped list).

## 6. The screen (the testorama-design skill; basis cited)

### 6.1. Settings, Links, project scope (`RepositoryForm.vue`, new)

- Basis: the Settings archetype (DESIGN.md "Page anatomy"): the topic's
  heading is `TorPaneHeader` level 2, the row grammar the Settings
  family's; the head grammar of `CaseVersionLabelForm.vue` (heading +
  `p.hint`) is the oracle; `TorInput` is the one text field (STYLEGUIDE
  "The primitives"); AUTOSAVE (DESIGN.md, Settings) through
  `components/settings/autosave.ts` (`useWriteQueue`: one write at a
  time, a text field on its commit, the gate re-checked when the write
  runs, the error stays with the form). As the labels topic mounts a
  form and a `ScopeEmptyState` together, the section mounts ahead of
  the standing guidance. Tokens only.
- Copy (sentence case, no em dash): heading `Repository`; help
  sentence `Link every test run's commit, branch and merge request to
  this project's repository. Paste the repository's web address and
  pick its provider; each change saves at once.` Controls: `Provider`
  (select `GitLab`, `GitHub`; no value when the project has none, its
  empty state showing the placeholder `Pick a provider`),
  `Repository address` (placeholder `https://git.example.com/team/project`),
  `Remove repository` (a quiet button: the labelled commit of an
  explicit act), read-only caption `Maintainer role required` (the
  Filters section's word), `Loading…`. Test ids: `repo-form`,
  `repo-provider`, `repo-url`, `repo-save-error`, `repo-remove`,
  `repo-readonly`.
- Behaviour: the pair saves TOGETHER when either control commits
  (`change`: blur or Enter; never per keystroke) and both hold a value;
  an incomplete pair writes nothing and shows no error; an emptied
  address restores the stored value on commit (removal is the button,
  which sends the DELETE); a refused write shows the server's
  `message` verbatim in `role="alert"`, marks the refused control
  `aria-invalid="true"` (the address for R2 to R11, the provider for
  R12 and R13) through the house rule in `base.css` (no copy:
  `invalidFieldLaw.spec.ts`), and keeps the typed text. Read-only
  without `canMaintainProject(profile, project)`: both controls
  disabled, no remove; an absent profile fails closed.
  `SettingsView.vue`: the one `links` branch (an import and the mount).

### 6.2. The report head (`TestRunReportView.vue`)

- Basis: the fact-line law (STYLEGUIDE "The fact line",
  `styleguide/TorMetaLine.md`): "RICH ITEMS: an item may be `{ key }`
  ... between the same separators". The build chip and the commit chip
  ride the ONE `TorMetaLine` as rich items `{ key: 'build' }`, `{ key:
  'commit' }` through its `item` slot, ahead of the string facts: the
  primitive's separator law stands (closing §1.4's butt-joint); the
  build chip's inert span stays its fallback.
- The commit chip: the detail's `links` entry named `commit` that
  carries a `value` (the builder's; a deployment template of that name
  wins the link and carries none, §5.3 — then NO chip, its link stays in
  the Links section) (`TestRunDetail.links` gains the type):
  `a.tor-mono.rp-ref.rp-commit` (`data-testid="run-commit-chip"`), text
  = the value's first seven characters, `href` through `safeHref` (no
  chip when it refuses), `target="_blank" rel="noopener noreferrer"`,
  `aria-label` = `Commit <value>` (a bare hash is no accessible name),
  `title` = `Commit <value> on <host>; opens the commit`, the build
  chip's rule (`.rp-build`: `display: inline-block`, the hit-area
  floor). No link, no chip: a sha without a destination is a property
  row on the Meta tab, never a head fact.
- One chip, not three: the brief's pin and evidence name the header's
  link; at 390 the fact line wraps BETWEEN facts (the primitive's wbr
  breaks under the phone tier's `.rp-meta` nowrap: two rows, every fact
  readable, nothing clipped — the ellipsis stays the fallback for one
  overlong fact), so a chip ahead of the facts costs the phone reader
  no visible tail; the ruling stands on the head's height economy
  (three chips would grow the wrap further); branch and merge request
  live in the Links section, one tab away (§11). What the wrap takes is
  the UI review's to rule, on §8's 390 cell (ruled: two rows, the
  trailing separator lawful, nothing lost).

### 6.3. The Links section

`ReportStatus.links` is typed `{ label: string; url: string; value?:
string }[]` and the anchor prints `l.label` (today's fix); the inert
span prints the label too.

## 7. Security, read as such

The stored address is rendered into `href`s for every reader.

- **Injection forms.** A `javascript:` (or `data:`, `vbscript:`)
  address: R3, never stored; the templates' literal prefix is the
  stored address, so no value widens the scheme, and the render-side
  gate would drop it anyway. A protocol-relative address: R2. A URL
  with credentials: R5 (any userinfo). A quote, an angle bracket or an
  apostrophe in the HOST: R4b; in the path: stored percent-encoded,
  JSON on the wire, Vue's attribute binding, one sink. A run value that
  would inject path structure: the value grammars refuse it (no link)
  and the engine percent-encodes what passes. A hostile HOST
  (`https://github.com.evil.example/`): the maintainer's own choice
  under `project-settings:write`, the trust `{var.*}` entries enjoy;
  an uploader has no say (§5.3). The implementer must NOT "validate"
  the host through `netguard` (it resolves DNS).
- **The law.** The server refuses by name before anything is written;
  the web renders through `safeHref` (`web/src/lib/safeUrl.ts`), the
  helper the template links already use; the eslint rule
  `tor/safe-url-binding` flags a raw `:href`.
- **No outbound request is ever made to the repository host.** Link
  construction only; `internal/repo` imports no HTTP client, and P12
  counts a listener's connections.

## 8. The evidence pair (one COMMITTED recipe, A18's text)

THE PAIR IS THE LANE'S (A18, the ruling of Dec 20): the before built at
this change's base on `main` (`7edf5920`), the after at the reviewed
tip; ONE committed recipe shoots both sides, `scripts/git-link-evidence-pair.sh`
in the zone (§10), never a file under the logs, and each side's log
names its commit (`git rev-parse HEAD`) and the sha256 of every shot
(`sha256sum` of the cell's PNGs). The recipe: build the web without
the install (`scripts/gen-web-buildinfo.sh`, `pnpm run build`,
`web/scripts/gen-embed.sh`) and the binary, each under
`scripts/compile-slot.sh`; serve a scratch demo (sqlite and fs under
the logs dir, `TESTORAMA_AUTH=none`, `--insecure`, `setsid nohup ...
< /dev/null &`, the pid recorded) on a port of this lane's band (9130 to
9139; never 8670); wait on `/healthz`; seed `web/scripts/demo-seed.sh`
and `docs-seed.sh`; upload ONE finished run to `demo` by
`scripts/testo.sh upload` with an `environment.properties` of
`git.branch`, `git.commit`, `git.merge_request`, `build.order` and
`build.url` (BOTH chips ride the line: the build chip's cure has its
shot; both then wear the primitive's `--tor-text-sm`); on the after side
only, set `demo`'s repository through the admin API (`gitlab`,
`https://git.example.com/team/demo`). Per cell (`settings-project-links`,
then `report`): `node scripts/screenshot-sweep.mjs --base
http://127.0.0.1:<port> --run git-link-<side>-<cell> --filter <cell>
--phases base` (390, 820, 1440, light and dark, axe and measurements in
the manifest); the recipe asserts the `report` cell's path carries the
UPLOADED run's id (the sweep takes the listing's first finished run).
Stop the server by its recorded pid (`scripts/stop-recorded-pid.sh`).
The sweep's settings materializer gains `settings-project-links`. The
review opens EVERY pair that differs (the separator cure and the form
reach the settings, report, bare, meta and detail cells at all three
viewports: 29 of the 42 pairs differ, the rest timestamp noise between
the sides' scratch databases), reads the after cells' axe violations
and the chip's and the form's computed contrast, and rules what the
390 wrap takes (§6.2).
The seeds set no repository: `dev visual`'s `report` baselines stay
identical.

## 9. The pins and their mutants (A4)

| # | the pin (where) | reds when |
|---|---|---|
| P1 | the round trip: PUT `https://Git.Example.com/team/tool.git/` + `gitlab` answers the normalized pair; the project read carries it; `project.repo.set` once; the same value again writes nothing (`internal/server`) | M1a stored unnormalized; M1b the read omits `repo`; M1c no audit row, or one on the no-op |
| P2 | every refusal R1 to R13 (R4b included) answers 400 `bad-repo` with THAT message, nothing written, no audit row; the probe's cells too: `https://github.com:443/o/r` + `gitlab`, `https://github.com./o/r` + `gitlab`, `https://host/o/r?`, `https://host"/o/r` (`internal/repo` table-driven; one server leg per family) | M2a the scheme check dropped (`javascript:` stored); M2b userinfo accepted; M2c a query or fragment accepted; M2d the host/provider contradiction accepted; M2e a half pair stored; M2f the host grammar dropped (a quote stored in the host); M2g ForceQuery ignored (the bare `?` stored) |
| P3 | a project without a repository reads `repo` absent; a virtual id answers 404 on both routes | M3 the key present and null; M3b a virtual id accepted |
| P4 | DELETE clears (204, absent, `project.repo.clear` with the pair); on none, 204 and no row | M4a a row on the no-op; M4b the columns left set |
| P5 | the links: a run with the three properties in a GitLab project and in a GitHub project answers the six URLs of §5.1 with their labels and values on the detail AND the report status | M5a the providers' templates swapped; M5b `value` dropped; M5c the label not following the provider |
| P6 | equivalence: an API link template `<base>/-/commit/{props.git.commit}` and the setting's `commit` render byte-identical URLs for one run | M6 a second encoding path |
| P7 | the reader: the sha fallback order; a 6-hex, a 65-hex and a non-hex sha, a `..`, leading-dash, space, control or 256-byte branch and a `12a` or all-zero id each drop their own link alone; no pair, no links, whatever the properties; no properties, no links | M7a the sha grammar dropped; M7b the branch grammar dropped (`..` linked); M7c links built without the pair |
| P8 | a template named `commit` and the setting: one `commit` link, the template's | M8 both |
| P9 | RBAC: the role walk's columns for both routes (viewer, developer, org admin: 403; maintainer, owner: the handler); a service key 403; the admin token 200; `sweepBodies` carries the PUT's body | M9 the route on `projects:write` (the maintainer column reds 403) |
| P10 | the migration on both engines: up, down, up; the two columns; the CHECKs refuse `gitea` and a half pair at the database (`internal/db`, the 00063 shape's tests) | M10a a column missing on Postgres; M10b a CHECK absent |
| P11 | standing: the two sqlc pins, `TestAuthSpecsMatchMountedMux`, the OpenAPI golden | M11 the yaml line or the auth-table row missing |
| P12 | no outbound request: the address points at a counting listener; PUT, the project read, a detail and a report status leave it at zero | M12 a probe |
| P13 | the capture: GitLab `CI_MERGE_REQUEST_IID=123` and GitHub `GITHUB_REF=refs/pull/456/merge` write `git.merge_request`; a branch pipeline and a non-digit value write none; `--no-git-props` writes none (`internal/vcs`) | M13a the property written empty; M13b a non-digit linked |
| P14 | the ETag law stands: pair set and a sha on the run answer the conditional GET 200; a run without values still 304 | M14 a 304 over links |
| W1 | the Links topic at project scope mounts `repo-form` with its heading, help sentence, provider and address, ahead of the standing guidance (`web/tests/repositoryForm.spec.ts`) | W1a mounted at the wrong scope or topic |
| W2 | the pair saves together: address + provider + commit sends one PUT with the pair; an incomplete pair sends nothing; a keystroke sends nothing; the mock's normalized pair fills the field | W2a a half-pair write; W2b a per-keystroke write |
| W3 | a refused write: the server's message verbatim in the alert, `aria-invalid` on the named control, the typed text kept, one write | W3a a generic sentence; W3b the field cleared |
| W4 | read-only: a viewer profile and an absent profile disable both controls, hide the remove and show the caption | W4a editable for a viewer; W4b fail-open |
| W5 | the head's chip: a detail link `commit` with a value renders the anchor with the seven characters, the href, the accessible name `Commit <value>` and the title, under the build chip's rule; a `javascript:` url renders no anchor; no `commit` link, or one without `value` (a deployment template's), renders no chip (`web/tests/testRunReport.spec.ts`) | W5a the whole sha; W5b an anchor for an unsafe url; W5c a chip from the property alone; W5d a chip for a template's link; W5e a bare hash with no accessible name |
| W6 | both chips ride one `TorMetaLine` inside `[data-testid="tor-meta"]`, build before commit, the primitive's separator between them and the facts; the build chip's standing cells re-homed | W6a a chip outside the line |
| W7 | the Links section prints `label` (`Commit`, `Branch`, `Merge request`); an unsafe url renders its label inert | W7a `name` read again |
| W8 | the standing web laws stay green with the new files: `designSystemLaw`, `glyphLaw`, `invalidFieldLaw`, the eslint safe-url rule, the token lint | W8 a raw `:href`, a copied `aria-invalid` rule, a raw font size |
| E1 | the evidence pair (§8): the manifests exist for both sides and both cells; each side's log names its commit and every shot's sha256; the after cells show the section, the chip AND the build chip on the one line; the before cells show today | E1 a missing side or cell, a log without its commit or hashes |

## 10. The zone

Server: `internal/db/migrations/00065_project_repo.sql` (new),
`sqlc.yaml`, `internal/db/queries/{projects.sql,projects.sql.go,models.go}`
(the last two generated by `dev sqlc`), a migration test beside the
00063 shape's; `internal/repo/` (new) and its tests;
`internal/auth/routes.go` (two specs); `internal/server/
{routes_templates.go, routes_repo.go (new), routes_query.go,
openapi.go, it_repo_test.go (new), it_templates_test.go,
it_security_sweep_internal_test.go, server.go (the one mount line)}`; `internal/query/service.go`,
`internal/reports/synthesize.go` (`StatusLink.Value`); `api/openapi-v1.json`;
`internal/vcs/{vcs.go,vcs_test.go}`. Web:
`web/src/components/settings/RepositoryForm.vue` (new),
`web/src/views/{SettingsView.vue (the one `links` branch),
TestRunReportView.vue}`, `web/src/api/types.ts`, `web/tests/
{repositoryForm.spec.ts (new), testRunReport.spec.ts,
security/probe-init.js (its mocks' key), auditFixCluster1.spec.ts (the build chip's cell re-homed)}`,
`scripts/screenshot-sweep.mjs` (one line), `scripts/git-link-evidence-pair.sh`
(the committed recipe of §8, new). Docs:
`docs-site/docs/guides/{projects-settings.md,issue-trackers.md}`,
`docs-site/docs/send-results/ci.md`. NOT in the zone: the demo and
journey seeds, `internal/commands`, the settings export and import,
`DESIGN.md`.

## 11. Returned, set aside, and ruled

- Item 9 (projects as config): the proposal's sentence; the repository
  in the settings export and import rides the project row (item 9's
  declaration is its export); `POST /api/v1/projects` with a `repo`:
  untouched; item 13: separate. Set aside: branch and merge-request
  chips in the head (the clipped phone line, §6.2; the UI review may
  overrule on §8's 390 cell); a journey cell with a repository set; a
  second known-host table (the two public hosts only).
- Ruled in round 1: the client capture stays IN this change; the head
  shows one chip; the two today-defects are cured here (the Links
  section's empty text, §1.4; the build chip's butt-joint, §6.2); the
  owner's address is elided and never a fixture (the report's rule about
  hostnames); `repo` is ABSENT when unset, the struct's `omitempty`
  grammar (the milestone block's explicit-null law is a detail's).
