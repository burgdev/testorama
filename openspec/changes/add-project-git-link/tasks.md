# Tasks: add-project-git-link

THE LAWS: a private clone on the lane branch from `main` (this spec
was written at `7edf5920`); the shared worktree READ-ONLY; logs under
`~/.tmp-ci/git-link-logs/`; `TMPDIR=$HOME/.tmp-ci`; every test through
the devtool (`./devtool test '<Focus>' './<pkg>'` under
`scripts/compile-slot.sh`, focused; `dev build`, `dev check`; web unit
pins through `./devtool web test`, the whole gate), `dev lint` ONCE at
the very end; never `pnpm install` through the symlinked
`web/node_modules` (build the web by the recipe's steps with the
install left out, each under the compile slot). A4: the design's §9
states what each test pins and which mutants red; the mechanics are
the implementer's. A server, where one is started, runs on a port of
9100 to 9109 (never 8670), in the background, its pid recorded, and is
stopped by its recorded pid with the exe read. The design is
`design.md` (eleven sections); the deltas are under `specs/` (five
capabilities: `auth-tenancy` ADDED; `web-ui-settings` MODIFIED twice
and ADDED; `web-ui-reports` MODIFIED and ADDED; `security` MODIFIED;
`cli` MODIFIED); `build-deltas.py --check --root <clone>` under the
logs dir is their proof.

## 1. Storage (design §2)

- [ ] 1.1 `internal/db/migrations/00065_project_repo.sql`: ONE
  portable file; the two columns on `projects` with `NOT NULL DEFAULT
  ''`, the provider CHECK and the pair-law CHECK; the Down drops the
  two columns. `sqlc.yaml`'s schema list gains the file's line.
  EVIDENCE: the migration test beside the 00063 shape's
  (`internal/db/upgrade_00065_test.go`, the SQLite shape and the
  Postgres leg: up, down, up; `('', '')` on every existing row; the
  CHECKs refuse `gitea` and a half pair at the database);
  `TestMigrationUpDownUpCycle`, `TestSqlcSchemaListIsTheSQLiteView`
  green; M10a, M10b red.
- [ ] 1.2 `internal/db/queries/projects.sql` (new): `GetProjectRepo`
  (`:one`, the pair by project id) and `SetProjectRepo` (`:exec`,
  both columns, `WHERE id = ? AND org_id = ?`), each with its
  `tenancy:` marker; `dev sqlc` regenerates `projects.sql.go` and
  `models.go` (never by hand).
  EVIDENCE: `TestSqlcGeneratedIsCurrent` green; `scripts/check-org-scope.sh`
  green on the new file.
- [ ] 1.3 `internal/query/service.go`: `RepoRef` (`{URL, Provider}`,
  JSON `url`, `provider`), `ProjectItem.Repo *RepoRef`
  (`json:"repo,omitempty"`); `GetProject` reads the two columns into
  it; `Projects` (the listing) is untouched.
  EVIDENCE: P1, P3 (`it_repo_test.go`); the listing's rows
  byte-identical (`M1b` red).

## 2. The address law (design §3)

- [ ] 2.1 `internal/repo` (new, pure: no I/O, no HTTP client):
  `ParseRepoAddress(raw) (RepoRef, *Refusal)` with the normalization
  and the refusals R1 to R13 in the judged order (R11 and R10 before
  the parse), each message and guidance EXACTLY as design §3 spells
  them; `ValidProvider`; `ValidCommitSHA`, `ValidBranchName` (through
  `vcs.ValidRefName`, exported from `internal/vcs` with its grammar
  unchanged), `ValidMergeRequestID`; `Templates(provider)` answering
  the six templates of design §5.1.
  EVIDENCE: `internal/repo/repo_test.go`, table-driven over every row
  of the table and the accepted forms (the owner's shape
  `https://Git.Example.com/team/tool.git/`, a port, a nested path);
  P2; M2a to M2e red.

## 3. The API (design §4)

- [ ] 3.1 `internal/auth/routes.go`: `PUT` and `DELETE
  /api/v1/projects/{project}/repo`, `KindProject`, scope
  `project-settings:write`, registered before the `{key}` shapes that
  could shadow them.
  EVIDENCE: `TestAuthSpecsMatchMountedMux` green; P9's columns in
  `TestRBACRouteTableRoleColumns` (viewer, developer, org admin 403;
  maintainer, owner reach the handler); `sweepBodies` gains the PUT's
  body (`it_security_sweep_internal_test.go`); M9 red.
- [ ] 3.2 `internal/server/routes_repo.go` (new): `handleRepoSet`
  (decode under the house `http.MaxBytesReader` cap, as `handleVarsSet`
  does, R0, `ParseRepoAddress`, the real-project check through
  `GetProject`'s law, `SetProjectRepo` through `dbqueries.Rebind`,
  `200 {data: {url, provider}}`; the stored value answers 200 and
  writes nothing) and `handleRepoClear` (`204`; an audit row only when
  a pair left); the audit rows `project.repo.set` and
  `project.repo.clear`.
  EVIDENCE: `it_repo_test.go`: P1, P3, P4; M1c, M3, M3b, M4a, M4b red.
- [ ] 3.3 `internal/server/openapi.go`: the two operations, the `repo`
  property on the project read; `dev openapi` regenerates
  `api/openapi-v1.json`.
  EVIDENCE: `internal/server/openapi_test.go` green; M11 red when the
  table entry is missing.

## 4. Link time (design §5)

- [ ] 4.1 `internal/server/routes_templates.go`: `renderRunLinks` calls
  the builder after the template links, when `it.ProjectID`'s row
  carries a pair (`GetProjectRepo`); the builder reads the values (the
  sha fallback table in order), validates each, renders the provider's
  templates through `template.Render` over the `repo` context, and
  skips a name a template link already rendered. `query.RunLink` and
  `reports.StatusLink` gain `Value` (`json:"value,omitempty"`).
  EVIDENCE: `it_repo_test.go` and `it_templates_test.go`: P5, P6, P7,
  P8, P14; M5a to M5c, M6, M7a to M7c, M8, M14 red.
- [ ] 4.2 No outbound request: `internal/repo` and the builder import
  no HTTP client; P12's counting listener stays at zero across the
  PUT, the project read, a detail and a report status.
  EVIDENCE: `it_repo_test.go` P12; M12 red (a probe).

## 5. The client capture (design §5.2; the master's call, §11)

- [ ] 5.1 `internal/vcs/vcs.go`: `Context.MergeRequest`, read by the
  GitLab and GitHub Actions providers (`CI_MERGE_REQUEST_IID`;
  `GITHUB_REF` of the form `refs/pull/<digits>/merge`), the digits
  alone, ASCII (`links.issueNumber`'s law); `Context.Properties` writes
  `git.merge_request` when non-empty; `Context.String()` narrates it
  (`merge_request=…`); `ValidRefName` exported for `internal/repo`.
  EVIDENCE: `internal/vcs/vcs_test.go`: P13; M13a, M13b red.
  `docs-site/docs/send-results/ci.md`: the git-context paragraph names
  `git.merge_request`.

## 6. The web: the settings form (design §6.1)

- [ ] 6.1 `web/src/components/settings/RepositoryForm.vue` (new): the
  section, its heading, the help sentence and the controls with the
  copy of design §6.1 verbatim (sentence case, no em dash); the pair
  saves together through `useWriteQueue`; an incomplete pair writes
  nothing; an emptied address restores the stored value on commit;
  `Remove repository` sends the DELETE; a refused write shows the
  server's message verbatim in the alert and marks the refused control
  `aria-invalid` (the house rule, no copy); read-only without
  `canMaintainProject`, fail closed; `TorInput`, `TorPaneHeader`, the
  sibling forms' rules only.
  EVIDENCE: `web/tests/repositoryForm.spec.ts`: W1 to W4; W1a to W4b
  red.
- [ ] 6.2 `web/src/views/SettingsView.vue`: the one `links` branch at
  the project scope mounts `RepositoryForm` ahead of the standing
  `ScopeEmptyState` (the global scope untouched); `web/src/api/types.ts`:
  `ProjectItem.repo`, `TestRunDetail.links`, `ReportStatus.links`
  (`label`, `value?`).
  EVIDENCE: W1; `settingsShell.spec.ts`, `settingsLinkTypes.spec.ts`
  green (the global scope's cells unchanged).

## 7. The web: the report head and the Links section (design §6.2, §6.3)

- [ ] 7.1 `web/src/views/TestRunReportView.vue`: the fact line's build
  chip and commit chip ride the ONE `TorMetaLine` as rich items
  (`build`, then `commit`) through its `item` slot; the commit chip
  reads the detail's `commit` link, prints the value's first seven
  characters, binds `safeHref`, carries the `title` of design §6.2; no
  link, no chip; the build chip's inert span stays.
  EVIDENCE: `web/tests/testRunReport.spec.ts`: W5, W6; the build chip's
  standing cells re-homed into the line; the chip's accessible name
  `Commit <value>` and the build chip's rule; W5a to W5e, W6a red.
- [ ] 7.2 The Links section prints `l.label` (the anchor and the inert
  span); the key stays `run-meta-links`.
  EVIDENCE: W7; `web/tests/security/security.e2e.ts` green with
  `web/tests/security/probe-init.js`'s mocks corrected to the server's
  key (`label`); W7a red.
- [ ] 7.3 The standing web laws with the new and edited files:
  `dev web test` (the whole gate), then `bash scripts/token-lint.sh`,
  and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`, `invalidFieldLaw.spec.ts`) in the
  committed-tree check; `eslint`'s `tor/safe-url-binding` on the new
  anchors. `dev visual`: the `report` baselines stay pixel-identical
  (the seeds set no repository).
  EVIDENCE: the logs' tails; W8 red on a raw `:href`.

## 8. The evidence pair (design §8; A UI REVIEW IS OWED, A18)

- [ ] 8.1 `scripts/screenshot-sweep.mjs`: the settings materializer
  gains `settings-project-links`.
- [ ] 8.2 `scripts/git-link-evidence-pair.sh <before|after> <clone>
  <port>` (new, COMMITTED: A18's one recipe; never a file under the
  logs): design §8's steps for both sides (the before: a second clone
  at `main` `7edf5920`; ports in the band); each side's log names its
  commit (`git rev-parse HEAD`) and every shot's sha256; the uploaded
  run carries `build.order` and `build.url` beside the three `git.*`
  (both chips ride the line); the `report` cell's path is asserted to
  carry the uploaded run's id.
  EVIDENCE: the two manifests under `.review/screens/git-link-*-{settings-project-links,report}/`,
  the eight pairs, each side's `commit` and `sha256sum` lines; E1.

## 9. Docs and the handoff

- [ ] 9.1 `docs-site/docs/guides/projects-settings.md`: the Project
  settings list gains the repository (the setting, where it shows, the
  admin API call); `docs-site/docs/guides/issue-trackers.md`: the
  run-links section names the project setting as the no-template path
  for commit, branch and merge request, templates staying for the
  rest, and the sentence for a client older than this change (it writes
  no `git.merge_request`: `git.merge_request={CI_MERGE_REQUEST_IID}`
  in the env file gives the third link until the client is upgraded);
  `projects-settings.md` carries the by-hand entry of the first project
  (Settings, Links, project scope; or the admin API call; every test run
  of the project links from then on, old runs included).
  No em dash in the added copy; the vocabulary gate green.
- [ ] 9.2 The handoff names the web surfaces (Settings at the project
  scope's Links topic; the report head; the Meta tab's Links section)
  for the master's committed-tree check, the files-touched list
  COMPLETE, the mutants run with their logs, and what the spec was
  silent on.
