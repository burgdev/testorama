# Design: add-projects-as-config

Written at `main` `7edf5920`. A4: behaviour and acceptance here; code
by symbol; test mechanics are the implementer's, checked in review.

## 1. Today, read by symbol

1. **The dir and its manager.** `config.LoadDir` reads every file of
   `TESTORAMA_CONFIG_DIR` into a `DirConfig` (strict: `strictUnmarshal`
   with `KnownFields`; an unreadable file is `readIfExists`'s loud
   error). `config.NewManager` resolves once at boot (`Serve`: an
   error is the boot's end, before the database opens) and again after
   `SetOverrides`; `Reload` re-resolves: a failure keeps the last-good
   snapshot with `Snapshot.Err` set; `OnReload` hooks fire on every
   attempt (`serve.go`'s audit hook, `NewWithOptions`'s ops alarm
   `config.reload_rejected`); `StartWatching` debounces fsnotify and a
   30 s fingerprint. `handleConfigStatus` prints `ok` or `drift` with
   `last_error`; `handleConfigReload` answers `409 config-rejected`
   when `Reload` fails. The live read of Dec 20 confirms each line.
2. **`projects/<id>.yaml` is SETTINGS.** `DirConfig.Projects` (a
   `ProjectFile`: report mode, history, retention, baselines,
   attachments, quota), keyed by file name; read by `ops.ResolveRetention`
   and `ops` quota from the live snapshot. `testo set project` writes
   it (`setProjectCmd`). No reader gives it identity: a settings file
   for a project that does not exist is inert.
3. **The project row.** `projects` (00001): `id` the primary key over
   every org, `org_id`, `slug`, `space_id` (NULL = ungrouped), `kind`
   (`real` | `virtual`), `name`, `description`, `created_at`; two
   partial unique indexes bind the slug per space and per org. Readers:
   `(*query.Service).Projects` (ordered by space, position, space
   name, id) and `.GetProject` (by id within the org), both through
   `query.ProjectItem`.
4. **The creators.** `handleProjectCreate` (`routes_query.go`):
   `name` 1 to 128 bytes without NUL, CR or LF, `description` at most
   1024, `id = slugifyProjectID(name)`, the collision read
   `WHERE id = ? OR name = ?` (`409 project-name-taken`), the org
   stamp `s.org(r)` (the operator: `orgOrDefault`, the default org),
   the `project.created` outbox row, the `project.create` audit row.
   `ingest.commitBatch` inserts the pushed name as id and slug with the
   mint space (`resolveMintSpace`: a space by id or slug, `general`
   reserved for ungrouped). The virtual create mints `pro_` ids with
   the NAME as slug (`query/virtual.go`). The snapshot import and the
   volume watcher complete the list.
5. **The space move.** `(*UserStore).AssignProject` checks the space's
   org and the project's membership of it, updates `space_id`, then
   `restampVirtualBindings` (a stale binding shows a viewer a space they
   may no longer see) and `invalidateAll` (the grant cache). Its
   `actor` parameter is unused: the audit row is the route's
   (`handleSpaceProjectAssign`, `space.project.assign`). `UnassignProject`
   clears only when the row sits in the given space.
6. **No update, no delete.** A project's name and description are
   fixed at creation; no route deletes a project. `add-project-git-link`
   (its spec pass on its branch) adds the repository pair on the row
   (`internal/repo.ParseRepoAddress`, `dbqueries.SetProjectRepo`, the
   `project.repo.set` / `clear` audits) and `PUT`/`DELETE
   /api/v1/projects/{project}/repo`.

**Today's operator** creates ten projects with ten admin calls and
moves each by hand; the platform's desired state lives nowhere.

## 2. The file (`projects.yaml`)

    projects:                       # the one top-level key
      - id: checkout                # the project's id AND slug, shown in full
        name: Checkout
        description: The checkout flows
        space: payments             # a space's slug or spc_ id; absent or general = ungrouped
      - id: platform-cli
        name: Platform CLI

- **Keys.** Top level: `projects` alone (a sequence; `[]` declares
  nothing). An entry: `id`, `name` (both required), `description`,
  `space`. Any other key is refused (the dir's strict law), and `repo`
  is refused BY NAME (L10): its law arrives with `add-project-git-link`
  (the master's ruling of Dec 20). Ids and names are unique in the
  file (L5).
- **Grammar** (the standing laws, never a new one): `id` is a fixed
  point of `slugifyProjectID` (lowercase letters, digits and dashes, no
  leading or trailing dash, at least one letter or digit; at most 128
  bytes); `name` and `description` follow `handleProjectCreate`;
  `space` is a space slug (`orgs.Slugify`'s grammar, at most 64
  bytes), a `spc_` id (`model.IDKind`), or the reserved `general`.
  The loader trims as the route does.
- **The load** (`loadProjectsFile`, new in `internal/config`; the
  product is `DirConfig.Declared []ProjectDeclaration`, each carrying
  its `Line`): the file is read bounded (`projectsFileMax` = 1 MiB; a
  larger file is refused), decoded through `yaml.Node` first, and every
  anchor, alias and merge key is refused by its line; then each entry
  is decoded strictly and validated. `DirFingerprint` and the watcher
  need no change (the file is a direct child of the dir).
- **Refusals at the load**, each reading `config: projects.yaml: line
  <N>: <what>` and, for an entry, `config: projects.yaml: line <N>:
  projects[<i>] (id "<id>"): <what>` (`<i>` 1-based; the `id` part
  omitted when the id is the fault):

| # | the fault | `<what>` |
|---|---|---|
| L1 | not a mapping, or a top-level key other than `projects` | `the file is a mapping with the one key "projects"` / `unknown key "<k>"` |
| L2 | `projects` is not a sequence (absent its value, `null`, a scalar, a mapping) | `projects must be a list` |
| L3 | an entry that is not a mapping | `projects[<i>] must be a mapping` |
| L4 | `id` missing, or not a fixed point of `slugifyProjectID`, or over 128 bytes | `id must be lowercase letters, digits and dashes (1-128) with a letter or a digit, and no dash at either end` |
| L5 | an `id` or a `name` written twice | `id "<id>" is declared twice (first at line <N>)` / `name "<name>" is declared twice (first at line <N>)` |
| L6 | `name` missing, over 128 bytes, or with NUL, CR or LF | the create route's own words |
| L7 | `description` over 1024 bytes, or with NUL | `description must be at most 1024 characters` (the create route's own words); a NUL no text column takes; CR and LF are the route's to accept (a YAML block scalar is a description's natural spelling) |
| L8 | an entry key outside the four | `unknown key "<k>" (id, name, description, space)` |
| L9 | `space` outside its grammar | `space must be a space's slug, its spc_ id or "general"` |
| L10 | `repo` present | `repo is not supported in this release: it arrives with add-project-git-link` |
| L11 | an anchor, an alias or a merge key | `anchors, aliases and merge keys are not allowed in projects.yaml` |
| L12 | the file over 1 MiB | `projects.yaml is larger than 1 MiB` |
| L13 | present and unreadable | `projects.yaml unreadable: …` (`readIfExists`'s law) |
| L14 | a key written twice within one entry, or a second `projects` at the top | `key "<k>" is written twice (first at line <N>)` — the dir's strict law (D3's cure: last-wins would make the file the reader sees and the file the server reads disagree) |

A YAML syntax fault keeps the decoder's own line in the same prefix.
An absent file, an empty file and a `null` document declare nothing. A
scalar written as YAML null (`null`, `~`, `Null`, `NULL`, an empty
value) reads as NO VALUE, never its literal text (D2's cure): `id`
refuses (L4), `name` refuses (L6), a `description` reads as omitted
(empty — the create route's own JSON null), a `space` reads as absent
(ungrouped); a QUOTED null (`"null"`) is a string and keeps its text.

## 3. The application (`(*UserStore).ApplyDeclaredProjects`, new)

ONE TRANSACTION over the whole list, in the default org
(`model.DefaultOrgID`, `orgOrDefault`'s law), in two phases:

1. **Resolve, refuse or plan, per entry, in file order.** The `space`
   resolves (`WHERE org_id = ? AND (id = ? OR slug = ?)`; `general` or
   absent is NULL). The row reads by id. Absent: the name must be
   carried by no project (`handleProjectCreate`'s read) and the slug by
   no row that would share its space or its ungrouped state, else
   A3 or A4; the plan is CREATE (`kind = 'real'`, `slug = id`, the
   declared fields, `created_at` now). Present: it must be `real` and
   of this org (A1, A2), the declared name must be carried by no
   OTHER project (A3), and, when it would move, the slug by no row at
   the place it would sit (A4); the plan is UPDATE of the differing fields
   (name, description) and a space MOVE when `space_id`
   differs, or NOTHING when the row already equals the declaration.
   The first refusal ends the phase: NOTHING is written.
2. **Write the plan.** The inserts; the updates; each move through the
   tx-aware cores of the store's own calls (`assignProjectTx` to the
   declared space; `unassignProjectTx` with the row's CURRENT space
   when the declaration is ungrouped; extracted from `AssignProject`
   and `UnassignProject`, whose public behaviour is unchanged): the
   virtual bindings restamp inside the transaction as the route's move
   does. Any error rolls back and names the entry. After the
   commit, `invalidateAll` when a move or an insert happened.

**The declaration is whole.** After an application every declared
row carries exactly its declaration: an omitted `description` is
empty, an omitted `space` is ungrouped (a grouped row is ungrouped).
An undeclared row is never read for writing and never deleted.

**The refusals of a well-formed file** (`*DeclaredRefusal`: the entry's
line, ordinal and id, a code and a message), each as `config:
projects.yaml: line <N>: projects[<i>] (id "<id>"): <what>`:

| # | the fault | `<what>` |
|---|---|---|
| A1 | the id is a project of another org | `id "<id>" belongs to another organization` |
| A2 | the id is a virtual project | `id "<id>" is a virtual project` (unreachable by L4's grammar; the law stands) |
| A3 | the name is carried by another project | `name "<name>" is carried by project "<id>"` |
| A4 | the slug is taken where the row would sit | `id "<id>" is taken by the virtual project "<name>"` |
| A5 | `space` names no space of the org | `space "<space>" does not exist in this org (create it first: POST /api/v1/admin/spaces)` |

The answer of a successful application is the per-entry outcome
(created, updated with before and after, untouched), which the server
turns into the record of §6. A lost create race (two nodes, one id)
reads as PRESENT and EQUAL, never as a refusal.

## 4. When it runs

- **At boot, before the listener.** `Serve` calls
  `(*Server).ApplyDeclaredProjects` right after `server.NewWithOptions`
  (the user store exists; the hooks are wired) and before the audit
  hook, the reconcile loop, the watcher and the bind of `serve.go`.
  No dir, no file or nothing declared: nothing happens. A refusal or
  an error is returned: the boot ends naming the file, the line and
  the entry; the port never answers. The worker-only role applies the
  same way. (The loops `NewWithOptions` starts read the database, never
  the file: a volume mapping that mints a project in the instant
  before the application is found PRESENT and updated to its
  declaration, convergent by §3.)
- **On reload.** One `OnReload` hook, registered in `NewWithOptions`
  beside the alarm hook, so the watcher and the API reload share it:
  `fresh.Err != nil` (a rejected load: the last-applied projects
  stand, nothing to do); else the declarations are compared AS A SET
  (ids and fields; order is not meaning) with those of the LAST
  APPLICATION (`lastApplied`: the set the boot, or the last
  application that RAN, saw — a refused or errored one leaves it
  where it was): equal and no refusal standing, nothing happens and a
  hand-made change stands; else the application of §3 — so a reload
  after the operator mends the DATABASE (the space created, the file
  unchanged) runs it again and clears the key.
- **A running server that refuses** changes nothing: the log line
  (`level ERROR`, `projects.yaml apply rejected; keeping last applied`),
  the audit row, the outbox alarm and the status key of §6; the API
  reload answers `409 projects-not-applied` (below).
- **Two nodes, one file.** Each node applies at its boot and at its
  own reload; the transaction and the create-race read make the
  application a function of the file and the database: the same
  declarations applied twice, in either order or concurrently, leave
  the rows equal to the declarations, and the second application
  writes nothing. On Postgres the row locks serialize; on SQLite the
  single writer does.
- **`triage.yaml` and `projects.yaml` are different worlds**: the
  first is read at boot outside the manager with defaults kept on a
  fault; the second rides the manager, fail-closed.

## 5. Which wins; the screen (A18)

- **The file wins at each application**: a declared field changed by
  hand (the assign route) is written back
  to the declaration at the next application, and nothing else reverts
  it (§4: an unrelated reload applies nothing). Between applications
  the hand-made value stands and is what every reader sees.
- **The screen shows the file's values with no marker in this
  change**: the projects landing lists the declared names under their
  spaces (the standing renderer, the standing order); `project.created`
  reaches SSE readers as
  the admin create's event does. A `managed` flag, a caption and a
  `409` on a hand edit are RETURNED (the proposal).
- **A UI review IS owed, in the cheap form.** No pixel moves by code
  (the diff under `web/src` is empty) and the server's data moves a
  cell: THE SCREEN DECIDES (A18). The review reads the pair of §9 and
  checks that the declared rows are the standing rows (no new surface,
  no new copy, the empty state untouched, axe clean).

## 6. The record

- **Audit** (actor `system`, the org stamp the project's org, the
  target and the shapes of the standing rows): `project.create` for a
  created project (after: `id`, `name`, `description`, `space`,
  `source: "projects.yaml"`); `project.declare.update` for an updated
  one (before and after: the three declared fields); the standing
  `space.project.assign` / `space.project.unassign` for a move
  (`space:<id>:<project>`, after `{"source": "projects.yaml"}`);
  `project.declare.rejected` for a refused application
  (target the config dir; after: the file, the line, the entry, the
  message). An application that changes nothing writes no row.
- **The outbox**: `project.created` for each created project (the
  route's statement, actor `system`, `source: "projects.yaml"`); the
  alarm `projects.apply_rejected` (`live.EmitAlarm`) with the file,
  the line, the entry and the message, `kept: "last-applied"`, once
  per refused application (the hook's one emission point).
- **The log**: `projects.yaml applied` (`declared`, `created`,
  `updated`) at INFO after every application that ran; the ERROR line
  of §4.
- **The routes** (no route added, no gate moved):
  `GET /api/v1/admin/config/status` gains `projects_error` (a string,
  present from a refused application until the next successful one;
  `status` stays the load's own); `POST /api/v1/admin/config/reload`
  answers `409 projects-not-applied` with the message as guidance when,
  after its `Reload` succeeded, `projects_error` stands. The
  `ConfigStatus` schema gains the key (the OpenAPI golden).

## 7. Security, read as such

- **Who writes the file**: the deployment (the dir's owner: root or
  the service account; a mounted ConfigMap, a Git checkout). The
  server only reads it: no route writes it, `config import` lands
  `testorama.yaml` alone, `testo set project` writes the settings
  file. The file's power is the operator's (it moves projects into
  spaces whose grants then cover them), the power `testorama.yaml`
  already carries (`auth.mode`): the same trust, the same audit trail.
- **A path bomb**: a declared id is never joined into a path by the
  server, and L4's grammar admits no separator, no dot and no slash;
  the settings file `projects/<id>.yaml` stays keyed by the loader's
  own directory listing.
- **A YAML bomb**: L11 refuses every anchor, alias and merge key by
  line before any struct sees the document, L12 caps the bytes, so
  the entry count is bounded by the cap; the decode is one pass.
- **A colliding id**: A1 refuses an id another org's project carries;
  the declaration lands in the default org only; nothing is written on
  any refusal (the transaction). A slug a virtual project's name
  derived is A4, never a takeover.
- **`repo`**: REFUSED by name at the load (L10) in this change — no
  repository address is read, stored or fetched here; nothing of
  `add-project-git-link` is imported.
- **The space move** goes through the store's own cores: the virtual
  binding restamp and the grant-cache drop are the route's, so a
  viewer is never shown a space they may no longer see and a space
  grant never outlives the membership it was given for.
- **Multi-replica**: each replica applies with the server's own
  database privileges (the admin routes'); every row it writes is
  audited as `system` with the file named.

## 8. The pins and their mutants (A4)

| # | the pin (where) | reds when |
|---|---|---|
| P1 | BOOT: a dir whose file declares three projects (one ungrouped, one by space slug, one by `spc_` id) boots; the listing carries the three ids, names, descriptions and spaces before the first request; `project.created` in the outbox per project with actor `system`; `project.create` per project; the log's `projects.yaml applied` precedes `serving on` (`internal/commands/full`, the `serveStopBoot` shape) | M1a the application after the bind (the line order flips); M1b no outbox row; M1c no audit row; M1d the space ignored |
| P2 | RELOAD: with the server up, a renamed project, a new description, a moved space and a cleared description apply within the watcher's window; `project.declare.update` carries before and after; the move's `space.project.assign` row; a virtual project counting the moved member reads its new space (`internal/server`) | M2a the hook unregistered (the change never applies); M2b a raw `UPDATE space_id` (the restamp skipped: the virtual binding stale); M2c before and after swapped; M2d the grant cache kept (a space-granted principal still reaches the project after it left the space) |
| P3 | UNTOUCHED: a project created by the admin API (undeclared) keeps its name, description and space through an application, and no audit row names it | M3a undeclared rows deleted or reset; M3b a row written for an unchanged declaration |
| P4 | THE LOAD: table-driven over L1 to L14 (`internal/config`): each refusal's text carries `projects.yaml`, `line <N>` and, where the entry has one, its id; the docs example (§9) loads; an anchor, an alias and a merge key each refuse | M4a the line dropped; M4b the id dropped; M4c an alias decoded; M4d the cap dropped; M4e an unknown key accepted |
| P5 | THE BOOT REFUSES: a file whose last entry names a space that does not exist: `Serve` exits non-zero, names file, line and entry, and the port never answers (`TestServeStopHelper`'s shape) | M5a the boot continues (a listener answers); M5b the first, valid entry created (a partial write); M5c the message without the line |
| P6 | CONVERGE: on one database, two stores apply the same declarations in either order and concurrently (a barrier inside the create): the rows equal the declarations, the second application writes nothing and no refusal answers; the loser of the create race reads PRESENT and EQUAL (`internal/auth`) | M6a the loser's unique violation read as a refusal; M6b the application not idempotent (a second run rewrites or audits) |
| P7 | REFUSALS WRITE NOTHING: A1, A3, A4 and A5 (A2 by construction) each refuse the whole application, name the entry, leave the listing unchanged and the FIRST (valid) entry uncreated; at boot the boot ends; on reload the ERROR line, `project.declare.rejected`, the `projects.apply_rejected` alarm, `projects_error` on the status route and `409 projects-not-applied` from the API reload stand until a fixed file applies clean OR the database is mended and the reload route is called — that application runs, applies clean and clears the key (`internal/server`) | M7a an earlier entry persisted; M7b a foreign id taken over; M7c the status key missing; M7d the API reload answering 200; M7e the key kept after a clean application; M7f the guard comparing against the last LOADED declarations (the retry never runs) |
| P8 | THE UNRELATED RELOAD: a hand-made change to a declared project (the assign route) stands through a reload that changes another file, and is written back at the next reload that changes the declarations | M8a an application on every reload; M8b the changed-guard never true |
| P9 | RBAC UNCHANGED: `TestRBACRouteTableRoleColumns` green with no new row; the create route's `409`, audit and scope as before; the status and reload routes behind `instancePlaneGate` as before | M9 a route added or a gate moved |
| P10 | STANDING: the OpenAPI golden carries `projects_error`; `TestAuthSpecsMatchMountedMux`; `scripts/check-org-scope.sh` green (it scans the sqlc queries and the migration views — none new; the store's hand SQL is pinned by P7's A1); `dev sqlc` a no-op | M10 the golden not regenerated |
| E1 | THE EVIDENCE PAIR (§9) | E1a a missing side or tier; E1b a side without its commit or hashes |
| D1 | THE DOCS EXAMPLE: the Configuration page's YAML block is extracted and loaded by a `internal/config` pin | D1 the example and the loader drift |

## 9. The evidence pair and the docs

- **The pair (the cheap-form UI review; THE EVIDENCE PAIR is the
  lane's — Opus's ruling of Dec 20).** The sweep's `projects` cell
  (the landing at `/projects`, materialized from the `dashboard`
  record; `--filter projects`), BEFORE built at the change's base on
  `main` (`7edf5920`; no file: the empty state) and AFTER at the
  reviewed tip (three declared projects: two under `payments`, one
  ungrouped), at 390 and 1440, light and dark, axe in the manifest
  (`node scripts/screenshot-sweep.mjs --base http://127.0.0.1:<port>
  --run declared-<side> --filter projects --phases base`), ONE
  committed recipe for both sides; each side's log names its commit
  and every shot's sha256; the reviewer opens every shot that
  differs, reads axe and the computed ratios where the data chooses a
  colour or a role, and builds a server only for a side it doubts. THE
  RECIPE IS ONE COMMITTED SCRIPT, `scripts/declared-pair.sh <before|
  after> <clone> <port>` (the zone's; no ad-hoc script: the reviewer
  reads it in git): it builds the web by the recipe's steps with the
  install left out and the binary under the compile slot, writes the
  scratch dir (the AFTER side's three declarations), serves on a port
  of the band with the pid recorded, runs the sweep, logs the commit
  and every sha256, and stops the server by its recorded pid. No seed
  is needed (the landing renders without runs).
- **The docs.** `docs-site/docs/self-hosting/configuration.md` gains
  `## Projects as configuration` after "Rules the loader enforces":
  the example of §2, the law in prose (the file wins at each
  application; undeclared projects are untouched; removal is not in
  the file; a refusal names the line; the space is created first;
  the file is written atomically — a temporary file renamed over it —
  because a torn write applies as what loaded; replicas converge),
  the boot and reload behaviour, and the
  troubleshooting line (the status route's `projects_error`). The
  "Restart to apply" bullet names `projects.yaml` among the
  hot-reloaded files. `docs-site/docs/guides/projects-settings.md`
  gains one pointer sentence under "Project settings". No hostname,
  project name or address of a real deployment. The docs' screen:
  `dev docs build` then `node scripts/docs-mobile-check.mjs --pages
  /self-hosting/configuration/ --widths 390,1440 --shots <dir>
  --themes light,dark` (the lane's private install), the captures to
  the UI review.

## 10. The zone

Server: `internal/config/dir.go` (the loader, `Declared`,
`loadProjectsFile`, the cap), `internal/auth/spaces.go` (the two tx
cores; the public calls unchanged), `internal/auth/declared.go` (new:
the declaration type, the refusal, `ApplyDeclaredProjects`),
`internal/auth/audit.go` (two action constants),
`internal/server/declared.go` (new: the hook body, the mapping, the
record, `projects_error`), `internal/server/server.go` (ONE hook
registration), `internal/server/routes_admin.go` (the status key, the
reload's `409`), `internal/server/openapi.go` and
`api/openapi-v1.json` (the schema key), `internal/commands/full/serve.go`
(ONE call), `scripts/declared-pair.sh` (new: §9's recipe). Tests: `internal/config/projectsfile_test.go` (new),
`internal/auth/declared_test.go` (new), `internal/server/it_declared_test.go`
(new), `internal/commands/full/serve_declared_test.go` (new), the
docs-example pin in `internal/config`. Docs: the two pages. NOT in the
zone: `web/` (an empty diff is the A18 proof beside the pair), the
migrations (none), `sqlc.yaml` and the queries (none new), the demo
and journey seeds, `internal/ingest`, `DESIGN.md`.

## 11. Returned, and what I could not decide

- **Returned by name**: the proposal's list. **Set aside**: the
  declarations in `DiffSummary` (the application's own rows are the
  record); a `testo` command for the file.
- **Ruled by the master (Dec 20)**: (1) `repo` is REFUSED by name in
  this change — the Git link's law is not in the tree yet, the two
  changes are independent and both landable tonight, and the key's
  acceptance is RETURNED by name to a micro after both land; (2) the
  all-or-nothing
  application (a declaration that cannot be honoured blocks the
  others until the file is fixed) against per-entry skipping: I ruled
  the manager's own "never half-applied"; (3) the status key and the
  reload `409` widen the admin config surface by one key and one code;
  the alternative (the log, the audit row and the alarm alone) is
  named for the reviewer; (4) the empty `web/src` diff beside an owed
  cheap-form pair: A18's letter, though the rows are the standing
  renderer's; (5) `space: general` accepted as the explicit ungrouped
  spelling (the push parameter's precedent), not refused. The master's
  rulings of Dec 20 stand on all five: all-or-nothing (2), the status
  key and the reload `409` (3), the cheap-form pair (4), `general`
  (5), and the boot application after `NewWithOptions` — convergent
  for this change, the constructor error path queued by name:
  `add-server-constructor-error-path` (`NewWithOptions` returns an
  error; the application runs inside it, before its loops).
