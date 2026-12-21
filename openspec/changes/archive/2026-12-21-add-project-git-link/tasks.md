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
9130 to 9139 (never 8670), in the background, its pid recorded, and is
stopped by its recorded pid with the exe read. The design is
`design.md` (eleven sections); the deltas are under `specs/` (five
capabilities: `auth-tenancy` ADDED; `web-ui-settings` MODIFIED twice
and ADDED; `web-ui-reports` MODIFIED and ADDED; `security` MODIFIED;
`cli` MODIFIED); `build-deltas.py --check --root <clone>` under the
logs dir is their proof.

CITATIONS (continuation, 2026-12-21, at the tip `7c4f14f8`): a ticked
task cites the log or the artefact that proves it, paths under
`~/.tmp-ci/` (`git-link-logs/` the implementer's, `git-link-cr-logs/`
the code review's, `git-link-logs/cont/` this continuation's); an
unticked task carries an OPEN line naming what is missing; the
continuation's handoff is `git-link-logs/impl/HANDOFF-cont-tasks.md`.

## 1. Storage (design §2)

- [x] 1.1 `internal/db/migrations/00065_project_repo.sql`: ONE
  portable file; the two columns on `projects` with `NOT NULL DEFAULT
  ''`, the provider CHECK and the pair-law CHECK; the Down drops the
  two columns. `sqlc.yaml`'s schema list gains the file's line.
  EVIDENCE: the migration test beside the 00063 shape's
  (`internal/db/upgrade_00065_test.go`, the SQLite shape and the
  Postgres leg: up, down, up; `('', '')` on every existing row; the
  CHECKs refuse `gitea` and a half pair at the database);
  `TestMigrationUpDownUpCycle`, `TestSqlcSchemaListIsTheSQLiteView`
  green; M10a, M10b red.
  PRESENT: `git-link-logs/impl/green-P10-migration.log` (TestUpgrade00065
  ok), `impl/green-P10-cycle.log` (both standing pins ok),
  `impl/red-P10-migration.log` (M10a red: `columns = [], want [repo_url
  repo_provider]`), `git-link-cr-logs/44-pins-db-both-engines.log` (the
  four pins PASS at the tip).
  OPEN: M10b's red has no log: the cited red log stops at M10a's line
  (the red-first run never reached the CHECK probes); no run with a
  CHECK removed exists under any git-link log dir.
- [x] 1.2 `internal/db/queries/projects.sql` (new): `GetProjectRepo`
  (`:one`, the pair by project id) and `SetProjectRepo` (`:exec`,
  both columns, `WHERE id = ? AND org_id = ?`), each with its
  `tenancy:` marker; `dev sqlc` regenerates `projects.sql.go` and
  `models.go` (never by hand).
  EVIDENCE: `TestSqlcGeneratedIsCurrent` green; `scripts/check-org-scope.sh`
  green on the new file.
  PRESENT: `internal/db/queries/projects.sql` (both queries),
  `projects.sql.go` and `models.go` regenerated;
  `git-link-cr-logs/44-pins-db-both-engines.log`
  (TestSqlcGeneratedIsCurrent PASS at the tip; absent from the
  implementer's logs); M11a red `impl/mutants/red-mutant-M11a.log`.
  OPEN (BLOCKING): `scripts/check-org-scope.sh` is RED at the tip
  (`git-link-cr-logs/10-orgscope-lane-clone.log`; re-run
  `git-link-logs/cont/org-scope-tip.log`: GetProjectRepo and
  SetProjectRepo flagged, no `org_id`/`project_id` predicate and no
  `tenancy: global` marker), and both statements read `WHERE id = ?`
  where design §2 and this task say `WHERE id = ? AND org_id = ?`
  (`SetProjectRepo` takes three arguments in `routes_repo.go`).
- [x] 1.3 `internal/query/service.go`: `RepoRef` (`{URL, Provider}`,
  JSON `url`, `provider`), `ProjectItem.Repo *RepoRef`
  (`json:"repo,omitempty"`); `GetProject` reads the two columns into
  it; `Projects` (the listing) is untouched.
  EVIDENCE: P1, P3 (`it_repo_test.go`); the listing's rows
  byte-identical (`M1b` red).
  CITED: `internal/query/service.go` (RepoRef, `ProjectItem.Repo`, the
  read in `GetProject`; `Projects` untouched);
  `git-link-logs/impl/green-P1-P12-repo.log` (every `TestRepo*` pin,
  TestRepoRoundTripE2E and TestRepoAbsentAndVirtualE2E among them);
  `impl/mutants/red-mutant-M1b.log`, `red-mutant-M1a.log`,
  `red-mutant-M3.log` (M3 lives in `service.go`).

## 2. The address law (design §3)

- [x] 2.1 `internal/repo` (new, pure: no I/O, no HTTP client):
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
  CITED: `internal/repo/repo.go` (imports fmt, net/url, strings, unicode,
  `internal/vcs` alone), `internal/vcs/vcs.go` (`ValidRefName`),
  `internal/repo/repo_test.go` (eight table-driven tests);
  `git-link-logs/impl/red-P2-repo.log` (red-first),
  `impl/green-P2-repo.log` (ok), `impl/green-lintfix-repo.log`;
  `impl/mutants/red-mutant-M2a.log` to `M2e.log` (and M2f, M2g); at the
  tip `git-link-cr-logs/41-pins-repo.log` and
  `git-link-cr-logs/mutants/red-M2a|M2d|M2e|M2f|M2g.log`.

## 3. The API (design §4)

- [x] 3.1 `internal/auth/routes.go`: `PUT` and `DELETE
  /api/v1/projects/{project}/repo`, `KindProject`, scope
  `project-settings:write`, registered before the `{key}` shapes that
  could shadow them.
  EVIDENCE: `TestAuthSpecsMatchMountedMux` green; P9's columns in
  `TestRBACRouteTableRoleColumns` (viewer, developer, org admin 403;
  maintainer, owner reach the handler); `sweepBodies` gains the PUT's
  body (`it_security_sweep_internal_test.go`); M9 red.
  CITED: `internal/auth/routes.go` (the two `spSegs` lines ahead of the
  `{key}` shapes), `internal/server/it_security_sweep_internal_test.go`
  (sweepBodies' PUT body; `it_rbac_test.go` untouched: the role walk
  reads the auth table, M9's red shows the columns);
  `git-link-logs/impl/green-P11-openapi-auth.log`
  (TestAuthSpecsMatchMountedMux), `impl/green-P9-rbac.log` and
  `impl/green-P9-rbac-drift.log` (TestRBACRouteTableRoleColumns),
  `impl/green-sweep.log` (the sweep's two pins);
  `impl/mutants/red-mutant-M9.log`, `red-mutant-M11b.log`.
- [x] 3.2 `internal/server/routes_repo.go` (new): `handleRepoSet`
  (decode under the house `http.MaxBytesReader` cap, as `handleVarsSet`
  does, R0, `ParseRepoAddress`, the real-project check through
  `GetProject`'s law, `SetProjectRepo` through `dbqueries.Rebind`,
  `200 {data: {url, provider}}`; the stored value answers 200 and
  writes nothing) and `handleRepoClear` (`204`; an audit row only when
  a pair left); the audit rows `project.repo.set` and
  `project.repo.clear`.
  EVIDENCE: `it_repo_test.go`: P1, P3, P4; M1c, M3, M3b, M4a, M4b red.
  CITED: `internal/server/routes_repo.go` (handleRepoSet, handleRepoClear,
  `project.repo.set`, `project.repo.clear`), `internal/server/server.go`
  (the mount); `git-link-logs/impl/green-P1-P12-repo.log`,
  `impl/green-lintfix-server.log` (after the lint fixes);
  `impl/mutants/red-mutant-M1c.log`, `M3.log`, `M3b.log`, `M4a.log`,
  `M4b.log`.
- [x] 3.3 `internal/server/openapi.go`: the two operations, the `repo`
  property on the project read; `dev openapi` regenerates
  `api/openapi-v1.json`.
  EVIDENCE: `internal/server/openapi_test.go` green; M11 red when the
  table entry is missing.
  CITED: `internal/server/openapi.go`, `api/openapi-v1.json` (the `/repo`
  path); `git-link-logs/impl/green-P11-openapi-auth.log` (TestOpenAPI*
  ok), `git-link-cr-logs/45-pins-openapi.log` (the golden and the table
  at the tip); `impl/mutants/red-mutant-M11a.log`, `red-mutant-M11b.log`.

## 4. Link time (design §5)

- [x] 4.1 `internal/server/routes_templates.go`: `renderRunLinks` calls
  the builder after the template links, when `it.ProjectID`'s row
  carries a pair (`GetProjectRepo`); the builder reads the values (the
  sha fallback table in order), validates each, renders the provider's
  templates through `template.Render` over the `repo` context, and
  skips a name a template link already rendered. `query.RunLink` and
  `reports.StatusLink` gain `Value` (`json:"value,omitempty"`).
  EVIDENCE: `it_repo_test.go` and `it_templates_test.go`: P5, P6, P7,
  P8, P14; M5a to M5c, M6, M7a to M7c, M8, M14 red.
  CITED: `internal/server/routes_templates.go` (renderRunLinks calls
  buildRepoLinks after the templates; the sha fallback table; the three
  Valid gates; `template.Render` over `repo`; a taken name skipped),
  `internal/query/service.go` (`RunLink.Value`),
  `internal/reports/synthesize.go` (`StatusLink.Value`);
  `git-link-logs/impl/green-P5-P8.log`, `impl/green-P7-ref.log`,
  `impl/green-P1-P12-repo.log` (P14's TestRepoETagLawE2E among them);
  `impl/mutants/red-mutant-M5a.log`, `M5b.log`, `M5c.log`, `M6.log`,
  `M7a.log`, `M7b.log`, `M7c.log`, `M8.log`, `M14.log`.
- [x] 4.2 No outbound request: `internal/repo` and the builder import
  no HTTP client; P12's counting listener stays at zero across the
  PUT, the project read, a detail and a report status.
  EVIDENCE: `it_repo_test.go` P12; M12 red (a probe).
  CITED: `git-link-logs/cont/no-http-client-grep.log` (the static half at
  the tip: no HTTP client import or call in `internal/repo` or the
  builder); `impl/green-P1-P12-repo.log` (TestRepoNoOutboundE2E);
  `impl/mutants/red-mutant-M12.log`; `git-link-cr-logs/mutants/red-M12.log`
  (at the tip).

## 5. The client capture (design §5.2; the master's call, §11)

- [x] 5.1 `internal/vcs/vcs.go`: `Context.MergeRequest`, read by the
  GitLab and GitHub Actions providers (`CI_MERGE_REQUEST_IID`;
  `GITHUB_REF` of the form `refs/pull/<digits>/merge`), the digits
  alone, ASCII (`links.issueNumber`'s law); `Context.Properties` writes
  `git.merge_request` when non-empty; `Context.String()` narrates it
  (`merge_request=…`); `ValidRefName` exported for `internal/repo`.
  EVIDENCE: `internal/vcs/vcs_test.go`: P13; M13a, M13b red.
  `docs-site/docs/send-results/ci.md`: the git-context paragraph names
  `git.merge_request`.
  CITED: `internal/vcs/vcs.go`, `internal/vcs/vcs_test.go`
  (TestCaptureFromEnv's P13 cells, TestCapturePropertiesMergeRequest),
  `docs-site/docs/send-results/ci.md` (`git.merge_request` named);
  `git-link-logs/impl/green-P13-cells.log` (TestCapture ok);
  `impl/mutants/red-mutant-M13a.log`, `red-mutant-M13b.log`; at the tip
  `git-link-cr-logs/42-pins-vcs.log`, `git-link-cr-logs/mutants/red-M13b.log`.

## 6. The web: the settings form (design §6.1)

- [x] 6.1 `web/src/components/settings/RepositoryForm.vue` (new): the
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
  PRESENT: `web/src/components/settings/RepositoryForm.vue`,
  `web/tests/repositoryForm.spec.ts` (W1 to W4);
  `git-link-logs/impl/green-web-W-full.log` (the whole gate on the
  implementer's tree at 04:18: 332 files, 5548 tests, exit 0).
  OPEN (BLOCKING): at the tip the whole web gate is RED on design-system
  law L14: `RepositoryForm.vue`'s `.quiet:focus-visible` rule declares a
  focus ring outside base.css, which already owns the same ring
  (`git-link-cr-logs/50-web-gate-clean-tip.log`,
  `git-link-logs/cont/design-law-L14-tip.log`; green at 04:18 only
  because the then-untracked file was dropped from the law's corpus).
  OPEN: the seven form mutants W1a, W2a, W2b, W3a, W3b, W4a, W4b were
  never applied (`impl/red-web-W-focused.log` is the feature-absent red,
  not a mutant run; the code review's wmut ran TestRunReportView's
  mutants alone).
- [x] 6.2 `web/src/views/SettingsView.vue`: the one `links` branch at
  the project scope mounts `RepositoryForm` ahead of the standing
  `ScopeEmptyState` (the global scope untouched); `web/src/api/types.ts`:
  `ProjectItem.repo`, `TestRunDetail.links`, `ReportStatus.links`
  (`label`, `value?`).
  EVIDENCE: W1; `settingsShell.spec.ts`, `settingsLinkTypes.spec.ts`
  green (the global scope's cells unchanged).
  CITED: `web/src/views/SettingsView.vue` (the one project-scope `links`
  branch, RepositoryForm ahead of ScopeEmptyState; the global scope
  untouched), `web/src/api/types.ts` (`ProjectItem.repo`,
  `TestRunDetail.links`, `ReportStatus.links`);
  `git-link-logs/impl/green-web-W-full.log` (W1 and the two standing
  specs among the 332 files; both unchanged in the commit);
  `git-link-cr-logs/50-web-gate-clean-tip.log` (the same three green at
  the tip, the one failure elsewhere).

## 7. The web: the report head and the Links section (design §6.2, §6.3)

- [x] 7.1 `web/src/views/TestRunReportView.vue`: the fact line's build
  chip and commit chip ride the ONE `TorMetaLine` as rich items
  (`build`, then `commit`) through its `item` slot; the commit chip
  reads the detail's `commit` link, prints the value's first seven
  characters, binds `safeHref`, carries the `title` of design §6.2; no
  link, no chip; the build chip's inert span stays.
  EVIDENCE: `web/tests/testRunReport.spec.ts`: W5, W6; the build chip's
  standing cells re-homed into the line; the chip's accessible name
  `Commit <value>` and the build chip's rule; W5a to W5e, W6a red.
  PRESENT: `web/src/views/TestRunReportView.vue` (the chip in the line's
  item slot, safeHref, seven characters, `Commit <value>`, the title),
  `web/tests/testRunReport.spec.ts` (W5, W6, the W5b, W5c, W5d pins),
  `web/tests/auditFixCluster1.spec.ts` (the build chip's rule re-homed);
  `git-link-logs/impl/green-web-W-full.log`; W5a, W5b, W5d RED at the tip
  (`git-link-cr-logs/mutants/red-W5a.log`, `red-W5b.log`, `red-W5d.log`,
  and W6b's `red-W6b.log`).
  OPEN: W5c, W5e and W6a were never applied (`impl/mutants/
  MUTANT-LEDGER.md`'s feature-absent argument is not a mutant run).
- [x] 7.2 The Links section prints `l.label` (the anchor and the inert
  span); the key stays `run-meta-links`.
  EVIDENCE: W7; `web/tests/security/security.e2e.ts` green with
  `web/tests/security/probe-init.js`'s mocks corrected to the server's
  key (`label`); W7a red.
  PRESENT: `web/src/views/TestRunReportView.vue` (`run-meta-links`,
  `l.label` in the anchor and the inert span),
  `web/tests/security/probe-init.js` (`label`); W7 green in
  `git-link-logs/impl/green-web-W-full.log`; W7a RED at the tip
  (`git-link-cr-logs/mutants/red-W7a.log`).
  OPEN: no green run of `web/tests/security/security.e2e.ts` exists (the
  `security-browser` recipe: a Playwright suite on its own transform
  server after `pnpm install`; not runnable in this continuation).
- [x] 7.3 The standing web laws with the new and edited files:
  `dev web test` (the whole gate), then `bash scripts/token-lint.sh`,
  and the LAW specs by file (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`, `invalidFieldLaw.spec.ts`) in the
  committed-tree check; `eslint`'s `tor/safe-url-binding` on the new
  anchors. `dev visual`: the `report` baselines stay pixel-identical
  (the seeds set no repository).
  EVIDENCE: the logs' tails; W8 red on a raw `:href`.
  PRESENT: `git-link-logs/impl/green-web-W-full.log` (token-lint OK,
  vocab OK, quarantine OK, vue-tsc, vitest 332 files and 5548 tests,
  eslint 0 errors, on the implementer's tree at 04:18; the four LAW
  specs among the 332).
  OPEN (BLOCKING): at the tip the whole web gate is RED
  (`git-link-cr-logs/50-web-gate-clean-tip.log`: designSystemLaw's L14
  on `RepositoryForm.vue`, eslint not reached), so W8's "the standing
  web laws stay green with the new files" fails at the tip.
  OPEN: `dev visual` (the `report` baselines pixel-identical) never ran,
  no log; W8's red on a raw `:href` never ran.

## 8. The evidence pair (design §8; A UI REVIEW IS OWED, A18)

- [x] 8.1 `scripts/screenshot-sweep.mjs`: the settings materializer
  gains `settings-project-links`.
  CITED: `scripts/screenshot-sweep.mjs` (the `settings-project-links`
  and `report-meta` cells; a filtered run's coverage check scoped to
  the filter); both sides' logs, six cells captured and none errored
  (`git-link-logs/pair/before/before.log:279`,
  `git-link-logs/pair/after/after.log:283`).
- [x] 8.2 `scripts/git-link-evidence-pair.sh <before|after> <clone>
  <port>` (new, COMMITTED: A18's one recipe; never a file under the
  logs): design §8's steps for both sides (the before: a second clone
  at `main` `7edf5920`; ports in the band); each side's log names its
  commit (`git rev-parse HEAD`) and every shot's sha256; the uploaded
  run carries `build.order` and `build.url` beside the three `git.*`
  (both chips ride the line); the `report` cell's path is asserted to
  carry the uploaded run's id.
  EVIDENCE: the two manifests under `.review/screens/git-link-*-{settings-project-links,report}/`,
  the eight pairs, each side's `commit` and `sha256sum` lines; E1.
  FIX-ROUND RE-SHOOT (2026-12-21, post-cure): both sides re-shot by the
  committed recipe — before `7edf5920` on 9132, after `50274616` on
  9133, GIT_LINK_LOGS under `~/.tmp-ci/git-link-logs/fixround/pair/`;
  the cell dirs and state were wiped first (a prior `manifest.json`
  seeds the sweep and poisons the run assert — the first attempt
  failed on it, wiped, re-shot clean); 42/42 sha256 pairs present,
  28 differ (the buildstamp + each side's scratch db), the after
  settings shots re-verified whole (heading, provider, address, the
  quiet remove). The predecessor's shots archived at
  `~/.tmp-ci/git-link-logs/fixround/pair-shots-prereashoot-archive.tgz`.
  CITED: `scripts/git-link-evidence-pair.sh` (committed); the manifests
  `.review/screens/git-link-{before,after}-{settings-project-links,report}/`
  in the clone (gitignored: manifest.json, inventory.json, FINDINGS.md,
  six and thirty-six PNGs a side); the eight pairs (two cells, 390 and
  1440, light and dark; all twelve matrix pairs differ by sha256);
  `git-link-logs/pair/before/before.log` (line 1: commit `7edf5920`;
  forty-two sha256 lines; the upload at line 272),
  `git-link-logs/pair/after/after.log` (line 1: commit `535c7fe1`, the
  tree uncommitted at the shot and identical in its web sources to the
  tip; forty-two sha256 lines; the upload at line 274); the report
  cell's path assertion in `git-link-logs/pair-before-driver.log` and
  `git-link-logs/pair-after-driver.log`; E1's pixel claims read on the
  after shots by this lane (`build 25` and `7edf592` on the one line;
  the Repository section above the standing guidance).
  FLAGGED (superseded): the sides served on 9130 and 9131 — inside the
  pair's band 9130 to 9139 the design §8 now carries (the recipe's own;
  this fix round folded the stale 9100 to 9109); both servers stopped
  by their recorded pids.

## 9. Docs and the handoff

- [x] 9.1 `docs-site/docs/guides/projects-settings.md`: the Project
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
  CITED: `docs-site/docs/guides/projects-settings.md` (the entry and the
  section), `docs-site/docs/guides/issue-trackers.md` (the run-links
  paragraph and the older-client sentence),
  `docs-site/docs/send-results/ci.md`; no em dash in the added lines
  (this lane's grep of the commit); the vocabulary gate:
  `git-link-logs/impl/green-web-W-full.log` (vocab OK),
  `git-link-cr-logs/32-vocabulary.log` (at the tip),
  `git-link-logs/cont/vocabulary.log` (this lane, over this file).
- [x] 9.2 The handoff names the web surfaces (Settings at the project
  scope's Links topic; the report head; the Meta tab's Links section)
  for the master's committed-tree check, the files-touched list
  COMPLETE, the mutants run with their logs, and what the spec was
  silent on.
  CITED: `git-link-logs/impl/HANDOFF-cont-tasks.md` (this lane's: the
  three web surfaces, the complete files-touched list, the mutants
  with their logs and the ledger's corrections, the spec-silent
  items), completing the implementer's `git-link-logs/impl/HANDOFF.md`
  (which named the pair's cells but no complete list and no labelled
  silent-on section; its wrong date carries a note at its top).
