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

- [ ] 1.1 `internal/config/dir.go`: `ProjectDeclaration` (`ID`,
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
- [ ] 1.2 The docs example pin: a `internal/config` test extracts the
  ```yaml block of `docs-site/docs/self-hosting/configuration.md`'s
  section and loads it through `loadProjectsFile` (D1).
  EVIDENCE: D1 red when the example and the loader drift.

## 2. The store (design §3)

- [ ] 2.1 `internal/auth/spaces.go`: extract `assignProjectTx` and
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
- [ ] 2.2 `internal/auth/declared.go` (new): `DeclaredProject`,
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
- [ ] 2.3 `internal/auth/audit.go`: `AuditProjectDeclareUpdate =
  "project.declare.update"`, `AuditProjectDeclareRejected =
  "project.declare.rejected"`.

## 3. The server (design §4, §6)

- [ ] 3.1 `internal/server/declared.go` (new): the mapping from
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
- [ ] 3.2 `internal/server/server.go`: ONE registration in
  `NewWithOptions` beside the alarm hook:
  `opts.Manager.OnReload(s.declaredReloadHook)` (the hook returns at
  once on `fresh.Err != nil`). `[FLAGGED shared-wiring: 1 line]`.
  EVIDENCE: P2 through the REAL watcher (`StartWatching`) and the API
  reload; M2a red.
- [ ] 3.3 `internal/server/routes_admin.go`: `handleConfigStatus`
  adds `projects_error` while it stands; `handleConfigReload` answers
  `409 projects-not-applied` (the message as guidance) when, after a
  successful `Reload`, `projects_error` stands; both gates unchanged.
  `internal/server/openapi.go`: the `ConfigStatus` schema gains
  `projects_error`; `./devtool openapi` regenerates
  `api/openapi-v1.json`.
  EVIDENCE: P7's route half (M7c, M7d); P9 (the role walk, the
  gates); P10 (the golden).

## 4. The boot (design §4)

- [ ] 4.1 `internal/commands/full/serve.go`: ONE call after
  `server.NewWithOptions` and its `defer closeServer`, before the
  OTel init, the audit hook and the reconcile loop:
  `if err := srv.ApplyDeclaredProjects(ctx); err != nil { return err }`.
  `[FLAGGED shared-wiring: 1 line]`.
  EVIDENCE: `internal/commands/full/serve_declared_test.go` (new):
  P1 (three declared projects present before the first request; the
  log order) and P5 (the refused boot: non-zero, named, the port
  silent) through the `serveStopBoot` and `TestServeStopHelper`
  shapes; M1a, M5a, M5b, M5c red.

## 5. The docs (design §9)

- [ ] 5.1 `docs-site/docs/self-hosting/configuration.md`: the
  `## Projects as configuration` section (the example, the law, the
  boot and reload behaviour, the status route's key); the "Restart to
  apply" bullet names the file. `docs-site/docs/guides/projects-settings.md`:
  one pointer sentence under "Project settings". No hostname, project
  name or address of a real deployment (the example names none).
  EVIDENCE: 1.2's pin green; `dev docs build` green; the
  `docs-mobile-check` captures of the page at 390 and 1440 in both
  themes under the logs dir (the docs' screen, to the UI review).

## 6. The evidence pair (design §9)

- [ ] 6.1 The landing's pair: BEFORE (built at the base on `main`,
  `7edf5920`; no file) and AFTER (the reviewed tip; three declared
  projects) through the sweep's `projects` cell at 390 and 1440,
  light and dark; the two servers on the band, their pids recorded
  and stopped; each side's log names its commit and every shot's
  sha256; the manifests under the logs dir. Both sides through the
  ONE committed recipe `scripts/declared-pair.sh <before|after>
  <clone> <port>` (new, in the zone; design §9).
  EVIDENCE: E1 (M/E: a missing side or tier; a side without its
  commit or hashes).

## 7. The gates at the handoff

- [ ] 7.1 `dev build`; the focused families of the touched packages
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
