# Tasks: add-projects-as-config

THE LAWS: a private clone on the lane branch from `main` (this spec
was written at `7edf5920`; independent of `add-project-git-link`:
`repo` is refused by name here, nothing of it imported); the shared
worktree READ-ONLY; logs under
`~/.tmp-ci/projects-config-logs/`; `TMPDIR=$HOME/.tmp-ci`; every test
through the devtool (`./devtool test '<Focus>' './<pkg>'` under
`scripts/compile-slot.sh`, focused; `dev build`, `dev check`), `dev
lint` ONCE at the very end; never `pnpm install` through a symlinked
`web/node_modules` (the web, where the pair needs it, is built by the
recipe's steps with the install left out, each under the compile slot).
A4: design §8 states what each test pins and which mutants red; the
mechanics are the implementer's. A server runs on a port of 9110 to
9119 (never 8670, never 49231), in the background, its standard
streams closed, its pid recorded, stopped by its recorded pid with the
exe and cwd read. The deltas are under `specs/` (four capabilities:
`auth-tenancy` MODIFIED twice and ADDED; `config` MODIFIED and ADDED;
`security` ADDED; `docs` ADDED); `build-deltas.py --check --root
<clone>` under the logs dir is their proof.

## 1. The file (design §2)

- [x] 1.1 `internal/config/dir.go`: `ProjectDeclaration` (`ID`,
  `Name`, `Description`, `Space`, `Line int`),
  `DirConfig.Declared []ProjectDeclaration` (ordered as written),
  `loadProjectsFile(raw []byte) ([]ProjectDeclaration, error)`,
  `projectsFileMax = 1 << 20`; `LoadDir` reads `projects.yaml`
  through `readIfExists` and the bounded read, and stores the answer.
  The load: `yaml.Node` first (L11 by line), the strict per-entry
  decode, L1 to L13 by the design's words; `repo` refused BY NAME
  (L10: it arrives with `add-project-git-link`).
  EVIDENCE: `internal/config/projectsfile_test.go` (new),
  table-driven over L1 to L13 and the accepted forms (the §2 example;
  a `null` document; `projects: []`; a space by slug, by `spc_` id and
  `general`; a `pro_`-free id with consecutive dashes as
  `slugifyProjectID` writes them); `LoadDir` on a dir with the file
  fills `Declared` with the lines; P4; M4a to M4e red.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (the pin file in the tree; GREEN whole-package at -race on the tree that became the tip: `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (`ok internal/config 238s`); mutants RED: M4a, M4b, M4e in `~/.tmp-ci/projects-config-logs/cont/mutants/` (`M4a--._internal_config.log`, `M4b--._internal_config.log`, `M4e--._internal_config.log`; the ledger `mutants/MUTANT-LEDGER.md`, each patch beside it); M4d the predecessor's "size cap removed" and M4c its "M-L1 anchors allowed" (`~/.tmp-ci/projects-config-logs/impl/pins-mutants-evidence.md`: the whole bomb walk stubbed — an alias cannot stand in a document without an anchor, so the alias case reds on the walk alone).)
- [x] 1.2 The docs example pin: a `internal/config` test extracts the
  ```yaml block of `docs-site/docs/self-hosting/configuration.md`'s
  section and loads it through `loadProjectsFile` (D1).
  EVIDENCE: D1 red when the example and the loader drift.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`TestDocsExampleLoads`; GREEN in `~/.tmp-ci/projects-config-logs/impl/check-run3.log`; D1 RED under a drifted example — one `repo:` line added to the page's block, refused as L10: `~/.tmp-ci/projects-config-logs/cont/mutants/D1--._internal_config.log` (patch `mutants/D1.patch`).)

## 2. The store (design §3)

- [x] 2.1 `internal/auth/spaces.go`: extract `assignProjectTx` and
  `unassignProjectTx` (the UPDATE plus `restampVirtualBindings` on a
  `*sql.Tx`); `AssignProject` and `UnassignProject` become wrappers
  (begin, core, commit, `invalidateAll`) with their behaviour
  unchanged.
  EVIDENCE: the standing space pins — `internal/auth/spaces_test.go`
  (`TestSpaceCRUD`, `TestSpaceGrantResolution`: the store's own
  `AssignProject` / `UnassignProject` cells),
  `internal/server/it_spaces_test.go` (`TestSpacesAdminSurface`) and
  `internal/server/virtual_space_test.go`
  (`TestVirtualProjectBindingFollowsMemberMove`: the restamp) — green
  with no edit; M2b red if the application bypasses the core.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`assignProjectTx` and `unassignProjectTx` at `internal/auth/spaces.go` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); the standing pins green with no edit: `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (`ok internal/auth` at -race: `TestSpaceCRUD`, `TestSpaceGrantResolution`; the server battery's four shards green: `TestSpacesAdminSurface`, `TestVirtualProjectBindingFollowsMemberMove` — neither in the carved list) and the predecessor's explicit re-run list (`~/.tmp-ci/projects-config-logs/impl/pins-mutants-evidence.md`, "Standing pins re-run"); M2b RED: the predecessor's "M10 restamp separated" row (a raw `space_id` write with the cores skipped: `TestDeclaredMoveRestampsAndMoves`).)
- [x] 2.2 `internal/auth/declared.go` (new): `DeclaredProject`,
  `DeclaredChange` (created / updated with before and after / space
  moved), `DeclaredRefusal` (Line, Index, ID, Code, Message) and
  `(*UserStore).ApplyDeclaredProjects(ctx, org string, decls
  []DeclaredProject) ([]DeclaredChange, *DeclaredRefusal, error)`:
  the two phases of design §3 in one transaction; the default org is
  the caller's argument; A1 to A5; the create race read as PRESENT and
  EQUAL; `invalidateAll` after the commit when a move or an insert
  happened.
  EVIDENCE: `internal/auth/declared_test.go` (new): P3, P6, P7's
  store half (each refusal names the entry; nothing written; the
  first valid entry uncreated); M3a, M6a, M6b, M7a, M7b red.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (the three types and the method at `internal/auth/declared.go` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); GREEN `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (`ok internal/auth`); RED: M3a, M6a, M6b, M7a in `~/.tmp-ci/projects-config-logs/impl/pins-mutants-evidence.md`; M7b — the A1 check dropped, `TestApplyDeclaredRefusals/A1_foreign_org` accepted the application: `~/.tmp-ci/projects-config-logs/cont/mutants/M7b--._internal_auth.log`.)
- [x] 2.3 `internal/auth/audit.go`: `AuditProjectDeclareUpdate =
  "project.declare.update"`, `AuditProjectDeclareRejected =
  "project.declare.rejected"`.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`internal/auth/audit.go:48-49` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); the two rows are asserted by name in `internal/server/it_declared_test.go` — green in `~/.tmp-ci/projects-config-logs/impl/check-run3.log`'s battery, red under M1c and M7e (`~/.tmp-ci/projects-config-logs/cont/mutants/M1c--._internal_server.log`, `M7e--._internal_server.log`).)

## 3. The server (design §4, §6)

- [x] 3.1 `internal/server/declared.go` (new): the mapping from
  `config.ProjectDeclaration`; `(*Server).applyDeclaredProjects(ctx,
  prev, cur *config.Snapshot) error` (the changed-guard as a set
  against `lastApplied`, re-running while a refusal stands; the
  store call; the outbox rows for created projects; the audit rows of
  §6; the INFO and ERROR lines; the refusal wrapped as an error;
  `projectsErr` set on a refusal and cleared by a successful
  application, read behind a mutex; the `projects.apply_rejected`
  alarm once per refused application); `(*Server).ApplyDeclaredProjects(ctx) error`
  (the boot: `prev` nil).
  EVIDENCE: `internal/server/it_declared_test.go` (new): P1's audit
  and outbox halves, P2, P7's server half, P8; M1b, M1c, M2c, M7c,
  M7e, M7f, M8a, M8b red.
  NOT TICKED (everything but M2c stands: the functions at `internal/server/declared.go` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); GREEN `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (the battery's four shards); RED: M7f in `~/.tmp-ci/projects-config-logs/impl/pins-mutants-evidence.md`; M1b (`it_declared_test.go:254`), M1c (`:251`), M7c (`:374`, `:420`), M7d (`M7d--._internal_server.log`), M7e (`:397`, `:447`), M8a (`:568`), M8b — `~/.tmp-ci/projects-config-logs/cont/mutants/M1b--._internal_server.log`, `mutants/M1c--._internal_server.log`, `mutants/M7c--._internal_server.log`, `mutants/M7d--._internal_server.log`, `mutants/M7e--._internal_server.log`, `mutants/M8a--._internal_server.log`, `mutants/M8b--._internal_server.log`. MISSING: M2c has no red — with the `project.declare.update` row's before and after swapped, `TestDeclared` stays GREEN (`~/.tmp-ci/projects-config-logs/cont/mutants/M2c--._internal_server.log`): `it_declared_test.go` counts that row by target and never reads its old and new values, so P2's "carries before and after" is unpinned. The fix round: read the row's `old_value` / `new_value` after the rename and compare them to the name and description before and after.)
  TICKED 2026-12-21, the fix-round lane; the MISSING cure landed: `it_declared_test.go`'s boot pin now reads the `project.declare.update` row's `old_value` / `new_value` and compares them to the name and description before and after (the store's snapshots ride the change struct; the pin's message names M2c); the create row's `source: projects.yaml` and the outbox row's `actor: system` read too (the review's K and N). M2c RED at last: `~/.tmp-ci/projects-config-logs/fixround/mutants/M2c-declare-update-swapped--.internal_server.log` ("the declare.update row reads name Checkout Two → Checkout, want Checkout → Checkout Two (M2c: before and after swapped)"); K RED (`mutants/K-audit-source-dropped--.internal_server.log`), N RED (`mutants/N-outbox-actor-not-system--.internal_server.log`); the family GREEN whole-package: `~/.tmp-ci/projects-config-logs/fixround/03-server-pins.log`.
- [x] 3.2 `internal/server/server.go`: ONE registration in
  `NewWithOptions` beside the alarm hook:
  `opts.Manager.OnReload(s.declaredReloadHook)` (the hook returns at
  once on `fresh.Err != nil`). `[FLAGGED shared-wiring: 1 line]`.
  EVIDENCE: P2 through the REAL watcher (`StartWatching`) and the API
  reload; M2a red.
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`internal/server/server.go:359` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); P2 through the real watcher and the API reload — `TestDeclaredBootAppliesReloadsIdempotent`, `TestDeclaredReloadRefusalAnswers409` — green in `~/.tmp-ci/projects-config-logs/impl/check-run3.log`; M2a RED: `~/.tmp-ci/projects-config-logs/impl/pins-mutants-evidence.md`.)
- [x] 3.3 `internal/server/routes_admin.go`: `handleConfigStatus`
  adds `projects_error` while it stands; `handleConfigReload` answers
  `409 projects-not-applied` (the message as guidance) when, after a
  successful `Reload`, `projects_error` stands; both gates unchanged.
  `internal/server/openapi.go`: the `ConfigStatus` schema gains
  `projects_error`; `./devtool openapi` regenerates
  `api/openapi-v1.json`.
  EVIDENCE: P7's route half (M7c, M7d); P9 (the role walk, the
  gates); P10 (the golden).
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`internal/server/routes_admin.go:424` (the key) and `:468-473` (the 409), `internal/server/openapi.go:2819`; the golden `api/openapi-v1.json` and both docs copies carry `projects_error` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); P7's route half RED under M7c (`~/.tmp-ci/projects-config-logs/cont/mutants/M7c--._internal_server.log`) and M7d (`mutants/M7d--._internal_server.log`); P9 `TestRBACRouteTableRoleColumns` GREEN (`~/.tmp-ci/projects-config-logs/cont/mutants/P9--._internal_server.log` — the battery carves `TestRBAC` out, so it never ran in the predecessor's check); P10 `TestAuthSpecsMatchMountedMux` green in `~/.tmp-ci/projects-config-logs/impl/check-run3.log`'s battery.)

## 4. The boot (design §4)

- [x] 4.1 `internal/commands/full/serve.go`: ONE call after
  `server.NewWithOptions` and its `defer closeServer`, before the
  OTel init, the audit hook and the reconcile loop:
  `if err := srv.ApplyDeclaredProjects(ctx); err != nil { return err }`.
  `[FLAGGED shared-wiring: 1 line]`.
  EVIDENCE: `internal/commands/full/serve_declared_test.go` (new):
  P1 (three declared projects present before the first request; the
  log order) and P5 (the refused boot: non-zero, named, the port
  silent) through the `serveStopBoot` and `TestServeStopHelper`
  shapes; M1a, M5a, M5b, M5c red.
  NOT TICKED (the ONE call at `internal/commands/full/serve.go:180` (`~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`); P5's two process pins green in `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (`ok internal/commands/full`); M5a RED (the predecessor's "boot fail-open"); M5b RED at the store's pin and M5c RED at the store's shape pin (`~/.tmp-ci/projects-config-logs/cont/mutants/M5b--._internal_auth.log`, `M5c--._internal_auth.log`). MISSING: (a) P1's process half — three declared projects present before the first request, the log's `projects.yaml applied` preceding `serving on` — was never written: `serve_declared_test.go` pins P4's and P7's boot halves only (its header says so), so M1a has no pin to red; (b) the serve pin cannot see M5b (its one-entry fixture has no valid first entry: `~/.tmp-ci/projects-config-logs/cont/mutants/M5b--._internal_commands_full.log` is GREEN under the partial write) nor M5c (it asserts the space's name and "does not exist", never the line, the file or the entry: `mutants/M5c--._internal_commands_full.log` GREEN). The fix round: a third process pin through `serveStopBoot` (two valid entries and one refused; stderr captured for the order) and the line, file and entry added to the refusal pin's assertions.)
  TICKED 2026-12-21, the fix-round lane; both MISSING cures landed: (a) `TestServeBootAppliesDeclaredBeforeServing` (new, `serve_declared_test.go`, through `serveStopBoot` with `serveDeclaredHelperEnv`, the helper seeded with a space and two entries): waits for the banner, SIGTERMs, and asserts the stderr's `projects.yaml applied` line precedes `serving on` with the two projects present; (b) the refusal pin's fixture now carries a valid first entry before the refusing second, and asserts the refusal names the file, the line and the entry and that NO row persisted. M1a RED at last: `~/.tmp-ci/projects-config-logs/fixround/mutants/M1a-boot-after-bind--.internal_commands_full.log` (the application moved after the bind and the banner — the pin fatals); M5b RED at the serve pin: `~/.tmp-ci/projects-config-logs/fixround/mutants/M5b-partial-write--.internal_commands_full.log` ("the refused application persisted rows (1, <nil>)"); M5c RED at the serve pin: `mutants/M5c-error-without-line--.internal_commands_full.log` ("want the refusal naming \"line 4\""); M2d RED: `~/.tmp-ci/projects-config-logs/fixround/mutants/M2d-grant-cache-kept--.internal_auth.log`; D1 RED on Postgres with the cure reverted: `~/.tmp-ci/projects-config-logs/fixround/05-pg-leg-uncured.log` (SQLSTATE 42P18 at the first create), GREEN cured with the leg RUN on Docker: `~/.tmp-ci/projects-config-logs/fixround/02-auth-pins-sqlite.log`; the family GREEN: `~/.tmp-ci/projects-config-logs/fixround/04-full-pins.log`.

## 5. The docs (design §9)

- [x] 5.1 `docs-site/docs/self-hosting/configuration.md`: the
  `## Projects as configuration` section (the example, the law, the
  boot and reload behaviour, the status route's key); the "Restart to
  apply" bullet names the file. `docs-site/docs/guides/projects-settings.md`:
  one pointer sentence under "Project settings". No hostname, project
  name or address of a real deployment (the example names none).
  EVIDENCE: 1.2's pin green; `dev docs build` green; the
  `docs-mobile-check` captures of the page at 390 and 1440 in both
  themes under the logs dir (the docs' screen, to the UI review).
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`docs-site/docs/self-hosting/configuration.md:76` (the section; line 73, the "Restart to apply" bullet, names the file) and `docs-site/docs/guides/projects-settings.md:19-21` (the pointer sentence); 1.2's pin green; `dev docs build` GREEN (`~/.tmp-ci/projects-config-logs/cont/40-docs-build.log`); the `docs-mobile-check` captures of both pages at 390 and 1440 in both themes under `~/.tmp-ci/projects-config-logs/cont/docs-shots/` (`~/.tmp-ci/projects-config-logs/cont/41-docs-mobile-check.log`, `docs-mobile-check.json`); the hit-area check on both pages (`~/.tmp-ci/projects-config-logs/cont/42-docs-hit-check.log`, `docs-hit-check.json`).)

## 6. The evidence pair (design §9)

- [x] 6.1 The landing's pair: BEFORE (built at the base on `main`,
  `7edf5920`; no file) and AFTER (the reviewed tip; three declared
  projects) through the sweep's `projects` cell at 390 and 1440,
  light and dark; the two servers on the band, their pids recorded
  and stopped; each side's log names its commit and every shot's
  sha256; the manifests under the logs dir. Both sides through the
  ONE committed recipe `scripts/declared-pair.sh <before|after>
  <clone> <port>` (new, in the zone; design §9).
  EVIDENCE: E1 (M/E: a missing side or tier; a side without its
  commit or hashes).
  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (the recipe `scripts/declared-pair.sh` (new, in the zone); BEFORE at `7edf5920` (`~/.tmp-ci/projects-config-logs/cont/pair/before/`: `before.log` and `shots/` — twelve PNGs, `shots/manifest.json`, `shots/side.json`) and AFTER at `d0b5496f` (`~/.tmp-ci/projects-config-logs/cont/pair/after/`: `after.log` and `shots/`, the same twelve), ports 9180 and 9181, four servers, each pid recorded and stopped by `scripts/stop-recorded-pid.sh`; each log names its commit and every shot's sha256; axe's color-contrast rule 0 violations on every cell, none skipped; the status route's keys on both sides and the after side's refusal cycle through the API reload (409 `projects-not-applied`, `projects_error` standing, then 200 and the key gone). The sweep's filter names two cells — `projects` and `settings-global-virtual-projects` — both shot at 390, 820 and 1440. The before side carries the SAME hand-made baseline as the after (one undeclared project and the empty `payments` space): the sweep refuses a server with no project, so the design's "empty state" is not what the before shows. E1: both sides, every tier, commits and hashes present.)

## 7. The gates at the handoff

- [x] 7.1 `dev build`; the focused families of the touched packages
  (`internal/config`, `internal/auth`, `internal/server`'s declared
  and config cells, `internal/commands/full`'s serve cells); `dev
  lint` ONCE at the end; `scripts/check-org-scope.sh` green (it takes
  no file: it scans the sqlc queries and the migration views); `dev
  sqlc` a no-op; the vocabulary
  gate; `dev typos`; `build-deltas.py --check --root <clone>`;
  `openspec validate add-projects-as-config --strict`.
  EVIDENCE: the logs; the files-touched list complete in the handoff
  (the master's pathspec); the web surfaces named for the landing's
  check: none under `web/src` (the empty diff is the A18 proof beside
  the pair).

  TICKED 2026-12-21, the continuation lane; the evidence, as it stands on disk (`dev build` GREEN (`~/.tmp-ci/projects-config-logs/cont/11-dev-build.log`); the focused families green whole-package at -race in `~/.tmp-ci/projects-config-logs/impl/check-run3.log` (`internal/config`, `internal/auth`, the server battery, `internal/commands/full`) and the pins' names in `~/.tmp-ci/projects-config-logs/cont/mutants/MUTANT-LEDGER.md`; `dev lint` ONCE, by the predecessor, on the tree that became the tip (`~/.tmp-ci/projects-config-logs/impl/check-run3.log`: `0 issues.`; this lane adds no Go file); `scripts/check-org-scope.sh` GREEN (`~/.tmp-ci/projects-config-logs/cont/12-check-org-scope.log`); `dev sqlc` a no-op (`~/.tmp-ci/projects-config-logs/cont/13-sqlc.log`: the empty diff after it); the vocabulary gate (`~/.tmp-ci/projects-config-logs/cont/14-vocabulary.log`); `dev typos` (`~/.tmp-ci/projects-config-logs/cont/15-typos.log`); `build-deltas.py --check --root <clone>` (`~/.tmp-ci/projects-config-logs/cont/16-build-deltas.log`: four deltas match, rc 0); `openspec validate add-projects-as-config --strict` (`~/.tmp-ci/projects-config-logs/cont/17-openspec-validate.log`: valid); the whole web gate at the tip (`~/.tmp-ci/projects-config-logs/cont/20-web-gate.log`: vue-tsc OK, vitest 331 files, 5529 passed | 2 skipped, eslint 0 errors); the files-touched list: `scripts/declared-pair.sh` (new) and this file; the web surfaces for the landing's check: none under `web/src` (the diff base..tip under `web/src` is empty: `~/.tmp-ci/projects-config-logs/cont/31-symbols.txt`, its last line).)
