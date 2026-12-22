# Tasks: add-projects-config-repo-key

THE LAWS: a private clone on the lane branch from `main` (this spec
was written at `b3bbdd17`); the shared worktree READ-ONLY; logs under
`~/.tmp-ci/projects-config-repo-logs/`; `TMPDIR=$HOME/.tmp-ci`; every
test through the devtool (`./devtool test '<Focus>' './<pkg>'`,
focused; `dev build`, `dev check`), `dev lint` ONCE at the very end;
never `pnpm install` through a symlinked `web/node_modules` (the pair's
web build, where the recipe needs it, runs by the recipe's own steps
with the install left out, under the compile slot). A4: design §8
states what each test pins and which mutants red; the mechanics are
the implementer's. A server runs on a port of the lane's band the
master names (never 8670, never 49231), in the background, its standard
streams closed, its pid recorded, stopped by its recorded pid with the
exe and cwd read. The deltas are under `specs/` (five capabilities,
all MODIFIED: `config`, `auth-tenancy` twice, `security`, `docs`,
`web-ui-settings`); the rooted assembler
(`~/.tmp-ci/projects-config-repo-logs/build-deltas.py --check --root
<clone>`, rc 0, zero lost words) is their proof.

CITATIONS (the implementer's, 2026-12-22; paths under
`~/.tmp-ci/projects-config-repo-impl-logs/` unless written whole): a
ticked task cites the log or the artefact that proves it — the RED at
the base (or at the state before the cure) and the GREEN under it, the
mutant ledger (`mutants/LEDGER.md`, every patch beside it). The
implementer's handoff is `HANDOFF.md` in the same directory.

## 1. The loader (design §2)

- [x] 1.1 `internal/config/dir.go`: `ProjectDeclaration` gains the
  repository pair (absent when the key is absent: no claim; the
  natural type is `internal/repo`'s `RepoRef`); `decodeDeclaredEntry`'s
  `repo` case no longer answers `declaredRepoKey` (the constant goes)
  and instead judges the mapping: L10a (not a mapping, or a non-scalar
  `url` / `provider`), L10b (an unknown key, a key written twice: the
  dir's strict words), then `repo.ParseRepoAddress(url, provider)`
  (L10c: the law's message and guidance verbatim, prefixed `repo: `),
  each naming the faulting key's line (`repo`, `url`, `provider`) and
  the entry's id; the null rule of design §2 (`repo:` null is absent;
  a null `url` or `provider` is the half pair). The package imports
  `internal/repo`.
  EVIDENCE: `internal/config/projectsfile_test.go`: the "repo key"
  cell of `TestLoadProjectsFileRefusals` goes; P1's table lands (the
  example's normalized pair; every L10a to L10c cell with its line and
  the law's message); M1a to M1e red under the ledger.
  LANE: RED at the base: `01-red-base-p1-refusals.log` (35 cells answer the deferral's words); GREEN: `02-green-p1-config.log`; M1a-1, M1a-2, M1b, M1c, M1d-id, M1d-line, M1e RED (`mutants/LEDGER.md`).
- [x] 1.2 The docs example pin follows the page (task 4.1):
  `internal/config/docsexample_test.go` asserts the first declaration's
  pair (`https://git.example.com/team/checkout`, `gitlab`), the
  second's absence, and the lines where the entries sit.
  EVIDENCE: D1 red when the example and the loader drift (either way).
  LANE: RED against the base's page: `09-red-base-page-d1.log` (the first declaration carries no pair); GREEN: `10-green-d1.log`.

## 2. The application (design §3)

- [x] 2.1 `internal/auth/declared.go`: `DeclaredProject` gains the
  pair; `declaredRow` reads `repo_url` and `repo_provider` beside the
  five; `DeclaredChange` carries the pair before and after and a flag
  that the pair was set; `applyDeclaredOne`: the created row gets its
  pair after the INSERT, the present row gets it when the stored pair
  differs, both through `dbqueries.SetProjectRepo` on the transaction
  (`dbqueries.New(txRebindDB{tx: tx, rebind: s.d.Rebind})`, the
  adapter of `oidc_state.go`), never a statement of the application's
  own; an absent pair reads nothing for writing and writes nothing;
  the entry whose only change is the pair is `updated`; a lost create
  race reads PRESENT and the pair EQUAL.
  EVIDENCE: `internal/auth/declared_test.go`: P2's store half and P3's
  store half; `internal/auth/declared_pg_test.go`: the Postgres leg
  covers a create with a pair and a differing pair on a present row
  (the rebind is the point); M2, M3c, M3d red.
  LANE: RED at the types-only state (the pair carried, never written): `03-red-typesonly-store.log` — the Postgres leg RUNS here (no skip) and fails at its step 7; GREEN: `04-green-store.log`; M2, M3c, M3d-store RED (`mutants/LEDGER.md`).
- [x] 2.2 `internal/server/declared.go`: `mapDeclared` carries the
  pair; `declaredSetsEqual` keys it; `recordDeclaredSuccess`: the
  `project.create` row's after carries `repo` when declared;
  `project.declare.update`'s before and after carry `repo` (the pair,
  or null); a set pair writes the standing `project.repo.set` row
  (actor `events.ActorSystem`, target `project:<id>`, after `{url,
  provider, source: "projects.yaml"}`); no `project.repo.clear` from
  the file; the applied line counts the pair as an update.
  EVIDENCE: `internal/server/it_declared_test.go`: P2's and P3's
  server halves (the project read's `repo`, the rows by name and
  actor), P4 (the `TestDeclaredFileWinsAfterHandMadeMove` shape over
  the pair: the PUT route, the unrelated reload, the declaring
  reload), P5 (a repo-only change within the watcher's window), P6's
  reload half (`drift`, `last_error`, `409 config-rejected`,
  `projects_error` absent), P7 (the `TestRepoNoOutboundE2E` shape
  through a boot and a reload with the file); M3a, M3b, M4a, M4b, M5,
  M6b red.
  LANE: RED at the pre-plane state: `05-red-pre-plane-server.log`, `05b-red-pre-plane-server-p4.log`; GREEN: `06-green-server-pins.log`, `11-green-server-p3-second-node.log`; M3a, M3b, M3d-row, M4a, M4b, M5, M6b RED (`mutants/LEDGER.md`).

## 3. The boot (design §4)

- [x] 3.1 `internal/commands/full/serve_declared_test.go`: P6's boot
  half: a file whose last entry carries the git remote form ends
  `Serve` non-zero naming the file, the line, the entry and the law's
  message; the port never answers; the first valid entry uncreated
  (the `TestServeBootRefusesOnDeclaredLoaderFault` shape).
  EVIDENCE: M6a red (the boot continues).
  LANE: RED at the base (the three zone files swapped to the base by sha256-recorded bytes and restored): `07-red-base-boot-p6.log`; GREEN: `08-green-boot-p6.log`; M6a RED (`mutants/LEDGER.md`).

## 4. The docs (design §7)

- [x] 4.1 `docs-site/docs/self-hosting/configuration.md`: the
  "Projects as configuration" example gains the `repo` block on its
  first entry (design §2's text); the law's list gains the
  repository's bullet (the pair the Links form takes, judged by the
  same law at the load; an entry without `repo` leaves the repository
  as it is; the file sets, it never removes; the declared pair wins at
  each application); the section's replica sentence gains the
  mixed-version note (add the `repo` key once every replica runs a
  version that reads it: an older replica refuses the file and keeps
  its last-good snapshot).
- [x] 4.2 `docs-site/docs/guides/projects-settings.md`: one sentence
  under "The repository" naming the file's `repo` key and pointing at
  the section.
  EVIDENCE (4.1, 4.2): task 1.2's pin green; `dev docs build`; the
  page's mobile check (`node scripts/docs-mobile-check.mjs --pages
  /self-hosting/configuration/ --widths 390,1440 --shots <dir>
  --themes light,dark`, the lane's private install) to the UI review;
  no hostname, project name or repository address of a real deployment.
  LANE: `10-green-d1.log`; the cold docs build `gate-docs-build.log` (`"ok": true`; the tree clean after); the page's mobile check `gate-docs-mobile.log` (8 loads fit; the shots under `docs-mobile/`).
  LANE: the docs build `gate-docs-build.log`; the mobile check `gate-docs-mobile.log` (the guide page among the 8 loads).

## 5. The evidence pair (design §5; A18)

- [x] 5.1 The ONE committed recipe: the standing
  `scripts/declared-pair.sh` grown by the repository and the
  `settings-project-links` cell, or a sibling of its steps; the BEFORE
  at the base (`b3bbdd17`: the key refused at the load, so the side
  sets the scratch project's pair through the admin API), the AFTER at
  the tip (the pair declared in the file); both sides the same pair;
  the `settings-project-links` cell at 390 and 1440, light and dark,
  axe and the measurements in the manifest; each side's log names its
  commit and every shot's sha256; the servers stopped by their
  recorded pids.
  EVIDENCE: the two manifests and logs under the logs dir; the shots
  compared (byte-identical expected: no marker is the ruling), every
  differing shot opened and named in the handoff; E1.
  LANE: `pair/PAIR.md` (both sides' commits, the differing bands, the hashes of the page above the footer), `pair/before/before.log`, `pair/after/after.log`, the manifests and shots under `pair/<side>/shots/`, every differing pixel localized in `pair/DIFF.txt` and `pair/diff/`.

## 6. The gates and the handoff

- [x] 6.1 `dev build`; the focused cells of tasks 1 to 3 green
  (`./devtool test '<Focus>' './internal/config'`, `./internal/auth`,
  `./internal/server`, `./internal/commands/full`); the mutants of
  design §8 red, each with its patch and log under the logs dir's
  mutant ledger; `dev check`; `dev lint` ONCE at the end;
  `./devtool typos`; `bash scripts/check-vocabulary.sh`; the empty
  diff under `web/src` in the handoff's proof.
  LANE: `gate-build.log` (`"ok": true`); the zone ONCE — `12-whole-config.log`,
  `13-whole-auth.log` (the Postgres legs run, no skip), the families
  `14-family-server.log` (`TestDeclared|TestRepo|TestRBACRouteTableRoleColumns`),
  `15-family-full.log` (`TestServe`), the final tree's
  `16-final-tree-server-family.log`; the mutants `mutants/LEDGER.md`
  (every named one RED, each patch beside it); `dev lint` ONCE:
  `gate-lint-run1-one-finding-mine.log` (one unused test helper of this
  lane's, removed) and its confirmation `gate-lint.log` (0 issues);
  `gate-typos.log` (2 pre-existing under `web/`, the recorded count);
  `gate-vocabulary.log` (+ the untracked files, no stray L-word); no
  `file:line` citation and no em-dash heading in the change's files; P8:
  `gate-sqlc.log` + `p8-status-after-sqlc.txt` (a no-op),
  `api/openapi-v1.json` unchanged, `gate-org-scope.log` (PASS),
  `TestRBACRouteTableRoleColumns` in the server family;
  `gate-openspec-validate.log`, `gate-assembler.log` (rc 0, zero lost
  words); the empty diff under `web/` in `HANDOFF.md` (A18's proof beside
  the pair). NOT run here: `dev check` — the heavy battery is the
  master's quiet-window committed-tree check (A17; the brief's gate list).
- [x] 6.2 The handoff per the lane-worker skill: the files-touched
  list COMPLETE, the rulings of design §10 restated with anything the
  spec was silent on, the evidence pair named (both sides' commits and
  hashes), the web surfaces (none by code; the `settings-project-links`
  cell by data) for the master's landing check.
  LANE: `HANDOFF.md` (this directory).

## 7. The fix round (2026-12-22; the code review FIX-FIRST on one test-only defect, the UI read APPROVED)

- [x] 7.1 D1 — P7's pin counts CONNECTIONS: `TestDeclaredRepoNoOutbound`
  reads a `countingListener` counting at its `Accept` (the reviewer's
  validated cure, `own/D1-cure.patch`, applied whole): a bare dial is
  seen, both assertions name M7. The standing `TestRepoNoOutboundE2E`
  is outside the zone: untouched, the master's queue.
  LANE (fix round): `fix-round/D1-RECORD.md` — the hole reproduced on
  the uncured tip (X-dial PASSES: `fix-D1-0-xdial-on-the-uncured-tip.log`),
  the cure GREEN on the tip's code (`fix-D1-1-green-cure-on-the-tip.log`),
  RED on X-dial (`fix-D1-2-red-cure-xdial.log`), RED on the lane's M7
  (`fix-D1-3-red-cure-m7.log`); each mutant's patch beside the record.
- [x] 7.2 Q1 — L8's unknown-key message lists `repo` in the file's own
  key order: `unknown key %q (id, name, description, space, repo)`; the
  pin's substring follows (`projectsfile_test.go`, "unknown entry key").
  LANE (fix round): RED first on the pin's new substring
  (`fix-Q1-1-red-pin.log`), GREEN after the message
  (`fix-Q1-2-green-config-cells.log`, `fix-config-cells-final.log`).
- [x] 7.3 F1 — the Configuration page's null bullet names `repo`
  (`description`, a `space` or a `repo` reads as omitted; the reviewer's
  exact text, its grep 1).
  LANE (fix round): the docs rebuilt (`fix-round/docs-build.log`,
  `"ok": true`; the tree unchanged by it) and the committed
  mobile-check recipe on the page at 1280 AND 390, light:
  `fix-round/docs-mobile-check.log` — 2 loads fit, 0 pans, 0 errors; the
  manifest `fix-round/docs-mobile/manifest.json`, the shots beside it,
  the bullet's crops `cfg-1280-bullets-full.png`, `cfg-390-bullets-full.png`
  (no overflow, no clip).
- [x] 7.4 F2 — `declaredKey`'s comment says the empty TAIL (the
  reviewer's exact text, its grep 1).
- [x] 7.5 Q3 — the mutant ledger carries one row per mutant, all RED, in
  the design's order; the superseded rows live in
  `mutants/LEDGER.run1-superseded.md` and `mutants/LEDGER.superseded-rows.md`;
  the README's note says so.
- [x] 7.6 O1 — the `RepoSet` field's comment states the invariant: set
  only with `RepoAfter` non-nil.
  LANE (the round's gates, `fix-round/`): the focused families at the new
  state — `fix-family-server.log` (`TestDeclared|TestRepo|TestRBACRouteTableRoleColumns`),
  `fix-family-auth.log` (`TestApplyDeclared`, the Postgres leg included),
  `fix-config-cells-final.log`; `dev lint` ONCE (`lint.log`, 0 issues);
  `openspec-validate.log`; `assembler.log` (rc 0, zero lost words);
  `vocabulary.log`; `typos.log`; no `file:line` citation, no em-dash
  heading. Also corrected in the lane's own logs (the UI read's O1): the
  dark-390 corner's exact count is THREE 1/255 pixels, not one —
  `pair/PAIR.md` (the erratum) and `pair/DIFF.txt` (exact per channel).
