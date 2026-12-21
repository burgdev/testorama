# web-ui-settings Specification (delta)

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
`spaces:write`). The project plane also carries the project's repository (its
address and provider) on the project row itself, outside the KV: it is
the project's identity and never resolves through the ladder.

#### Scenario: Resolution order
- **WHEN** a principal carries a theme pref, the project sets density, the project's space sets `default_project`, and a global `ui.theme` settings row exists
- **THEN** the effective read answers theme from `user`, density from `project`, `default_project` from `space`, and a theme-less principal answers `global` — never silently merged

#### Scenario: Ungrouped skips the space plane
- **WHEN** a project belongs to no space and the same key exists on the global plane
- **THEN** the effective read answers `global` for that key (the space plane contributes nothing)

#### Scenario: User prefs are self-service
- **WHEN** any authenticated principal reads or writes /api/v1/me/prefs
- **THEN** only its own row is reachable (no scope widens or narrows it) and unauthenticated calls refuse with 401

#### Scenario: The repository is not a KV key
- **WHEN** a project with a repository has its effective settings read and its settings listed, exported and imported
- **THEN** no `repo` key appears in either (the repository rides the project row; the export and import documents are unchanged)

### Requirement: Template engine with settings-backed variables
The platform SHALL render `{ns.key}` templates over test run context with locked-vs-editable
variable origins and an allowlisted env namespace, reporting unresolvable placeholders at
save time, and SHALL expose configurable link templates whose rendered URLs surface on
test runs and reports.

#### Scenario: Commit link from properties
- **WHEN** a test run carries props.git_hash and a template https://git/{var.gitlab_host}/{props.project}/-/commit/{props.git_hash} is configured
- **THEN** test run detail and the report links block show the rendered URL; a test run without git_hash shows no broken link (optional placeholder)

#### Scenario: Locked variable wins
- **WHEN** gitlab_host is set both in TESTORAMA_VARS_FILE and via the API
- **THEN** templates render the locked value and the API reports the entry locked: true, refusing API overwrite

#### Scenario: Secrets never template
- **WHEN** TESTORAMA_TEMPLATE_ENV includes a secret-shaped name
- **THEN** it is refused from the {env.*} context regardless of the allowlist

#### Scenario: One links.yaml, two surfaces
- **WHEN** links.yaml carries run links (scope run) alongside triage prefill templates (scope test or defect)
- **THEN** each surface skips the other's entries and both keep working from the same file

#### Scenario: Issue templates share the engine
- **WHEN** the tracker-integrations change ports prefill/issue templates onto the shared engine
- **THEN** the engine is the single substitution surface (namespaces, filters, save-time validation); until then the triage prefill surface keeps its minimal substitution and is unaffected by run-link configuration

#### Scenario: Repository links from the project's setting
- **WHEN** a project carries a repository (`url`, `provider: gitlab`) and a test run in it carries the properties `git.commit`, `git.branch` and `git.merge_request`, with no template configured anywhere
- **THEN** the test run detail and the report links block carry three more links after every template link: `commit` (label `Commit`) at `<url>/-/commit/<sha>`, `branch` (label `Branch`) at `<url>/-/tree/<branch>` and `merge_request` (label `Merge request`) at `<url>/-/merge_requests/<id>`, each with a `value` holding the run's own value; with provider `github` the three read `<url>/commit/<sha>`, `<url>/tree/<branch>` and `<url>/pull/<id>`, and the third label reads `Pull request`

#### Scenario: The setting is the only source of the address
- **WHEN** a test run carries a property naming a repository address (for example `repo_url` or `CI_PROJECT_URL`) while its project has a repository set, or none
- **THEN** no link is built from the run's property: the address and the provider come from the project row alone (a run supplies the commit, the branch and the merge-request id, never the host), so an uploader cannot choose where a reader's links point

#### Scenario: A run with a missing or malformed value shows no broken link
- **WHEN** the project has a repository and the run carries no `git.commit`, or one that is not 7 to 64 hex digits; a branch that fails the ref-name grammar (a `..` segment, a leading dash, a space, a control character, over 255 bytes); or a merge-request id that is not 1 to 12 digits
- **THEN** that link is omitted and the others still render; the commit sha falls back, in order, to `git_sha`, `GIT_SHA`, `GITHUB_SHA`, `CI_COMMIT_SHA` (the ci-feedback plugin's published table), while the branch and the merge-request id read their `git.*` property only

#### Scenario: A template of the same name wins
- **WHEN** the deployment's run-link templates (links.yaml or the API layer) carry a link named `commit`, `branch` or `merge_request` and the project also has a repository
- **THEN** that name renders once, the template's; the setting never duplicates or overrides what the deployment wrote by hand

#### Scenario: The setting's link equals the template's
- **WHEN** one run is rendered through the setting and through an API link template `<url>/-/commit/{props.git.commit}`
- **THEN** the two commit URLs are byte-identical (one engine, one encoding) and both pass the same render-side scheme gate

## ADDED Requirements

### Requirement: The repository form at the project's Links topic

At the project scope the Settings page's Links topic SHALL open with a
Repository section ahead of the standing "Link types are org-wide"
guidance: the topic heading `Repository`, the help sentence `Link every
test run's commit, branch and merge request to this project's
repository. Paste the repository's web address and pick its provider;
each change saves at once.`, a Provider select (`GitLab`, `GitHub`; no
value when the project has none) and a Repository address field (the
one text field through `TorInput`). The pair SHALL save together,
through the Settings family's autosave queue, when either control
commits and both hold a value (never per keystroke, never half a pair);
an incomplete pair writes nothing and shows no error; clearing the
address restores the stored value on commit (removal is the labelled
`Remove repository` action, which clears the pair). A write the server
refuses SHALL show the server's message verbatim at the field in an
alert, mark the refused control `aria-invalid` through the house rule,
and keep the typed text. A principal without `project-settings:write`
in the project SHALL see the pair read-only with the caption
`Maintainer role required` and no remove action; an absent auth profile
fails closed. The section SHALL render in both themes at 390 and 1440
with no sideways scroll, and its evidence SHALL be the before and after
pair the change's one recipe captures.

#### Scenario: The pair saves together
- **WHEN** a maintainer picks the provider, enters the address and commits either control
- **THEN** one `PUT /api/v1/projects/<id>/repo` leaves with the pair, the field fills with the normalized address the server answers, and a commit while either control is empty sends nothing

#### Scenario: A refused address keeps the reader's text
- **WHEN** the server refuses the pair with its message
- **THEN** the message renders verbatim in the alert beside the field, the refused control is marked `aria-invalid`, the typed text stays, and no second write leaves

#### Scenario: Read-only without the maintain scope
- **WHEN** a viewer, or a browser whose auth profile is absent, opens the Links topic at the project scope
- **THEN** both controls are disabled, the remove action is absent, and the caption `Maintainer role required` shows
