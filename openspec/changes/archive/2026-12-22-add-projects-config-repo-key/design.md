# Design: add-projects-config-repo-key

Written at `main` `b3bbdd17`. A4: behaviour and acceptance here; code
by symbol; test mechanics are the implementer's, checked in review.

## 1. Today, read by symbol

1. **The loader.** `internal/config/dir.go`: `loadProjectsFile` walks
   the document node, `decodeDeclaredEntry` judges one entry key by
   key; its `repo` case answers `declaredRepoKey` (L10, the deferral)
   before the entry is read further. `ProjectDeclaration` carries
   `ID`, `Name`, `Description`, `Space`, `Line`; `DirConfig.Declared`
   rides the snapshot; `TestDocsExampleLoads` pins the Configuration
   page's example; `TestLoadProjectsFileRefusals` carries a "repo key"
   cell that asserts the deferral's words.
2. **The application.** `internal/auth/declared.go`:
   `ApplyDeclaredProjects` (one transaction, every entry or none),
   `applyDeclaredOne` (resolve, refuse or plan; the INSERT lists seven
   columns and leaves the pair at its default), `readDeclaredRow`
   (`declaredRow`: org, kind, name, description, space). The lost
   create race re-reads the winner's row and plans on it.
   `txRebindDB` (`internal/auth/oidc_state.go`) adapts a `*sql.Tx` to
   the sqlc `Queries` with the dialect's rebind.
3. **The server's plane.** `internal/server/declared.go`:
   `mapDeclared` (the snapshot onto the application's shape),
   `declaredSetsEqual` (the changed-guard's key: id, name, description,
   space), `applyDeclaredProjects` (the guard, the application, the
   record), `recordDeclaredSuccess` (the outbox row and the audit rows:
   `project.create`, `project.declare.update`, the standing assign row
   for a move), `declaredReloadHook`.
4. **The repository's law.** `internal/repo/repo.go`:
   `ParseRepoAddress(raw, provider)` returns the normalized `RepoRef`
   or a `*Refusal` (code `bad-repo`, a message, a guidance where design
   §3 of the git-link change lists one; `Error()` joins them with one
   space). It imports `internal/vcs` alone and nothing of `config`:
   `internal/config` may import it without a cycle. It dials nothing.
5. **The route.** `internal/server/routes_repo.go`: `handleRepoSet`
   judges R0, parses, writes `dbqueries.SetProjectRepo(url, provider,
   project, org)` through `dbqueries.NewRebind(s.db.Write, …)` (the
   pool), audits `project.repo.set` (actor `settingsActor(r)`: the
   principal's `admin` | `key:<id>` | `user:<id>`, else `anonymous`;
   target `project:<id>`; after `{url, provider}`), and writes nothing
   for the value already stored. `handleRepoClear` writes the empty
   pair by the SAME statement and audits `project.repo.clear`.
6. **The row.** Migration `00065`: `repo_url`, `repo_provider`, `NOT
   NULL DEFAULT ''`, a CHECK that the two are set together or empty
   together. `query.ProjectItem.Repo` is filled by `GetProject` alone;
   the listing's rows do not carry it.
7. **The form.** `RepositoryForm.vue` reads the project read's `repo`
   and saves the pair by the autosave queue; the repository "is the
   project's identity and never resolves through the ladder".

**Today's operator** links a declared project by hand, per project,
through the form or the API; the file cannot say it.

## 2. The key (`repo`)

    projects:
      - id: checkout
        name: Checkout
        description: The checkout flows
        space: payments
        repo:
          url: https://git.example.com/team/checkout
          provider: gitlab
      - id: platform-cli
        name: Platform CLI

- **The shape.** `repo` is a mapping of exactly `url` and `provider`,
  both required: the API body's two keys (`handleRepoSet`'s `repoBody`,
  whose R1 refuses a half pair and which tolerates an unknown key the
  file refuses) and the form's two controls. The provider is TAKEN,
  never derived:
  the law judges only `github.com` and `gitlab.com` (R13 refuses a
  contradiction; any other host takes either), so a self-hosted host
  gives the law nothing to derive from, and the address is
  "normalized, never guessed". The loader trims the address as the
  parser does and judges the provider exactly (R12).
- **The load** (`decodeDeclaredEntry`'s `repo` case, replacing L10):
  the pair is judged by `repo.ParseRepoAddress(url, provider)` and the
  declaration carries the parser's `RepoRef` (absent when the key is
  absent: no pair). The application writes what the loader parsed,
  never re-parsing, never the raw text. `internal/config` imports
  `internal/repo` (pure; `internal/vcs` alone below it).
- **The refusals at the load**, each reading `config: projects.yaml:
  line <N>: projects[<i>] (id "<id>"): <what>` with the entry's id
  where the key walk has met it:

| # | the fault | the line | `<what>` |
|---|---|---|---|
| L10a | `repo` is not a mapping (a scalar, `""`, a sequence), or `url` / `provider` is not a scalar | the `repo` key's | `repo must be a mapping whose "url" and "provider" are single values` |
| L10b | a key inside the mapping outside the two, or written twice | that key's | `unknown key "<k>" (url, provider)` / the dir's own `key "<k>" is written twice (first at line <N>)` |
| L10c | the pair the law refuses: a half pair (R1: one key absent, null or empty), and R2 to R13 | `repo` for R1, `url` for R2 to R11, `provider` for R12 and R13 | `repo: ` + the law's message, and its guidance where it has one, VERBATIM |

  So the reader of a git remote sees `… (id "checkout"): repo: The
  repository address must be a full web address starting with http://
  or https://. Paste the address the repository opens at in a browser,
  not the git remote.`, the same sentence the form shows for the same
  fault: one law, one wording.
- **The null rule** (the file's own): `repo:` with an empty value,
  `null`, `~`, `Null`, `NULL` reads as NO VALUE: the key is absent, no
  claim. Inside the mapping a null `url` or `provider` reads as
  absent, so the half-pair law (R1) answers with its own words. A
  quoted `"null"` is a string: as a `url` it refuses as R2, as a
  `provider` as R12.
- **Absence and emptiness.** An entry WITHOUT the key makes no claim
  on the stored repository (the application's law, §3). Every EMPTY
  form is refused by name: `repo: ""` (L10a), `repo: {}` and
  `repo: {url: "", provider: ""}` (R1, both empty), a half pair (R1).
  The file sets a repository, it never removes one: the removal is the
  labelled act, the form's `Remove repository` or the `DELETE` route,
  audited `project.repo.clear` with the pair that left.
- **Everything else stands**: L1 to L9 and L11 to L14 as they are; a
  `repo` key written twice within one entry is L14 (the entry's own
  key walk); an anchor, an alias or a merge key inside the mapping is
  L11 (`refuseDeclaredYAMLBombs` walks the whole document first); the
  cap and the bounds are the law's (2048 characters on the address).

## 3. The application: which wins, the write, the record

- **THE DECLARATION IS WHOLE but for the repository.** An omitted
  `description` is empty, an omitted `space` is ungrouped; an omitted
  `repo` makes NO CLAIM: the row's pair stays as it is, set by hand or
  by an earlier application, and the entry's plan does not read it for
  writing. The why is the upgrade: every `projects.yaml` written before
  this change has no `repo`, and the boot always applies (the
  changed-guard has nothing to compare against yet); an absence read as
  a clear would wipe every hand-made link of every declared project at
  the first boot after the upgrade.
- **The file wins at each application.** A declared pair is written
  when the stored pair differs; the value already stored writes
  nothing (the route's own law). Between applications a hand-made
  change stands and is what every reader sees; the next application
  that runs (the declarations differ, or a refusal stands and the
  retry runs) writes the declared pair back: the `space` key's law,
  unchanged.
- **The write.** Through the generated statement the route writes,
  `dbqueries.SetProjectRepo(url, provider, id, org)` (`WHERE id = ?
  AND org_id = ?`, the pair law at the engine), run on the
  application's transaction through `dbqueries.New(txRebindDB{tx,
  s.d.Rebind})`: the adapter `internal/auth` already has. A created row
  gets its pair by the same statement after its INSERT; a present row
  by the same statement when the pair differs (`readDeclaredRow` reads
  the two columns beside the five). Never a statement of the
  application's own; the application never clears; the grant cache is
  untouched by a pair (no grant reads it: `invalidateAll` keeps its
  move-or-insert law). The Postgres leg of the store pins runs the
  pair's write for real (the rebind is the point).
- **The outcomes.** A pair that differs makes the entry `updated` (the
  change carries the pair before and after, and a flag that the pair
  was set); a pair already equal leaves the entry as its other fields
  decide. A lost create race reads PRESENT and the winner's pair EQUAL
  for the same declarations: convergent, as before.
- **The record** (actor `events.ActorSystem`, `system`; the file
  named):
  - a created project: its `project.create` row's after gains `repo:
    {url, provider}` when a pair is declared (the space rides the same
    row); NO `project.repo.set` row for it: a born-with value rides the
    create row, as a born-with space does;
  - a present row whose pair was set: `project.declare.update` (before
    and after gain `repo`: the pair, or null when the project had
    none) AND the standing `project.repo.set` row the route writes
    (target `project:<id>`, after `{url, provider, source:
    "projects.yaml"}`), as a move writes the standing assign row beside
    the declare.update row: one action keeps one meaning across every
    writer, so a reader filtering `project.repo.set` sees the file's
    writes too;
  - the pair's before is the declare.update row's (the route's set row
    carries none; the file's row keeps the route's shape plus the
    source);
  - an unchanged pair writes no row; no `project.repo.clear` ever
    comes from the file.
- **The log line** `projects.yaml applied` counts an entry whose only
  change is the pair as `updated`.

## 4. When it runs

- **At boot**, before the listener, as before; a present pair is
  written at the boot's application (a hand edit made while the server
  was down is written back: the file wins at each application).
- **On reload**: `mapDeclared` carries the pair and
  `declaredSetsEqual` keys it, so a file that changes only a `repo`
  applies within the watcher's window, and a reload that changes
  another file still applies nothing (the hand-made pair stands).
- **A refused address is a refused LOAD**, the unknown key's own road:
  the snapshot's `Err` is set, the last-good snapshot stands, the
  status route answers `drift` with `last_error` carrying the text,
  the API reload answers `409 config-rejected`, the audit gains
  `config.reload.rejected` and the outbox `config.reload_rejected`.
  `projects_error` is NOT set (that key is the application's refusal,
  a well-formed file's A1 to A5): the application never sees a refused
  pair, so its all-or-nothing law is not reached; at boot the boot
  ends naming the file, the line, the entry and the law's message, and
  no listener answers.
- **Nothing is fetched**, at the load, the application or the reload:
  `ParseRepoAddress` is pure (`net/url` parses, it does not resolve),
  the write is a database statement, `internal/repo` imports no HTTP
  client. The git-link's law, confirmed by reading it.

## 5. The screen (A18)

- **No file under `web/` changes and the server's data moves a cell**:
  the Links form's Repository section shows the pair the file set. THE
  SCREEN DECIDES: the cheap-form UI review is owed, reading one
  evidence pair.
- **What the form shows**: the stored pair as it shows a route-set one,
  NO marker. The repository is the row's own and resolves through no
  plane (the standing `web-ui-settings` law), so no stated-source
  resolution names a source for it; and the file's other fields (name,
  description, space) show with no marker too: the declared marker and
  the `409` guard on a hand edit are `add-projects-as-config-guard`'s,
  returned by name there. A maintainer's edit on the form saves (the
  route is unchanged), stands until the next application, and is then
  written back: the spec's scenario says so.
- **The pair**: the sweep's `settings-project-links` cell at 390 and
  1440, light and dark, axe and the measurements in the manifest; the
  BEFORE at the change's base on `main` (`b3bbdd17`), where the key is
  refused at the load, so the side stages the same condition by the
  only writer it has (the pair set through the admin API on the scratch
  project); the AFTER at the reviewed tip, the pair declared in the
  file. ONE committed recipe shoots both sides (the standing
  `scripts/declared-pair.sh`, grown by the repository and the cell, or
  a sibling of its steps: the implementer's choice, in git either
  way); each side's log names its commit and every shot's sha256. The
  shots are expected byte-identical (no marker is the ruling); every
  shot that differs, the reviewer opens and rules.

## 6. Security, read as such

- **The file's power grows by one act**: setting the repository every
  reader's commit, branch and merge-request links point at. It rides
  the trust and the audit trail of `testorama.yaml` (the config dir's
  owner), as the file's other powers do; the address law judges the
  pair BEFORE it is stored, so the file's owner gains no power the law
  refuses a maintainer: a `javascript:` address, a credentialed one, a
  protocol-relative one, a host outside the host-name grammar are
  refused at the load, by the same sentences, and never reach a row.
- **No fetch**: a declared host is never contacted (the git-link's
  law; the pin counts a listener's connections through a boot and a
  reload).
- **No new statement, no new route, no new scope**: the pair is
  written by the route's own statement under the application's
  transaction in the default org; the org predicate is the statement's.
- **The rest of the standing requirement stands** (the bomb walk, the
  cap, the id grammar, the refusals A1 to A5, the `system` actor).

## 7. The docs

- `docs-site/docs/self-hosting/configuration.md`, the "Projects as
  configuration" section: the example gains the `repo` block on its
  first entry (the text of §2), and the law's list gains one bullet: a
  repository is the `repo` pair the Links form takes, judged by the
  same law at the load (a refusal names the line and the law's own
  message); an entry without `repo` leaves the project's repository as
  it is; the file sets a repository, it never removes one (the form's
  `Remove repository` or the `DELETE` route); the declared pair wins at
  each application over a change made by hand.
- `docs-site/docs/guides/projects-settings.md`, "The repository": one
  sentence: a project declared in `projects.yaml` carries its
  repository in the file's `repo` key, under the same law (a pointer to
  the section).
- The pin follows the page: `TestDocsExampleLoads` asserts the first
  declaration's pair (`https://git.example.com/team/checkout`,
  `gitlab`) and the second's absence, and the lines where the entries
  sit. No hostname, project name or repository address of a real
  deployment (`git.example.com` is the reserved example host).

## 8. The pins and their mutants (A4)

| # | the pin (where) | reds when |
|---|---|---|
| P1 | THE LOAD (`internal/config`, table-driven): the §2 example loads and the first declaration carries the pair normalized; the second carries none; L10a, L10b and L10c each refuse with its text, its line (the faulting key's: `repo`, `url`, `provider`, or for L10b the unknown or twice-written key's) and the entry's id: the half pair (`url` alone, `provider` alone, a null `url`, `{}`), a non-mapping (`""`, a list), an unknown key, a key twice, and one cell per law family: the git remote, `javascript:`, a password, a bare `?`, a `#` fragment, no path, a `..` segment, `gitea`, the known host with the other provider, over 2048 characters; a quoted `"null"` `url` refuses as R2 and a quoted `"null"` `provider` as R12; `repo:` null loads as absent | M1a the parser bypassed (a refused address loads; the pair carried raw); M1b the half pair accepted; M1c an unknown key inside the mapping accepted; M1d the line or the id dropped; M1e the message rewritten (not the law's) |
| P2 | ABSENCE (`internal/auth` and `internal/server`): entries without `repo` over rows with hand-set pairs, and a create without `repo`: the pairs stand, the created row has none, no `project.repo` row | M2 the absent key clearing the link (an empty pair written) |
| P3 | THE SET (`internal/auth`, `internal/server`; the Postgres leg): a present row with none and one with a differing hand-set pair get the declared pair; the project read carries it; `project.repo.set` (actor `system`, after the pair and the source) and `project.declare.update` (repo before and after); a created row's `project.create` carries the pair and no set row names it; the same declarations again write nothing | M3a the `project.repo.set` row missing; M3b the declare.update row without the repository; M3c a row for an unchanged pair; M3d the create row without the pair; M3e the pair written by another statement (the review reads it; the pin reads the org predicate through A1's standing cell) |
| P4 | THE FILE WINS (`internal/server`, the `TestDeclaredFileWinsAfterHandMadeMove` shape for the pair): a hand-made PUT stands through an unrelated reload and is written back at the reload that changes the declarations, with its `project.repo.set` row | M4b an application on every reload (the unrelated reload rewrites the hand-made pair); M4a reds under P5 |
| P5 | THE RELOAD (`internal/server`): the file changes only a `repo` address: within the watcher's window the project read answers the new pair and the rows land | M4a the changed-guard without the pair (a repo-only change never applies); M5 the pair left out of `mapDeclared` |
| P6 | THE LOAD REFUSES, FAIL-CLOSED (`internal/commands/full`, `internal/server`): a file whose last entry carries the git remote form: `Serve` exits non-zero naming file, line, entry and the law's message, the port never answers, the first valid entry uncreated; on a running server the reload keeps the last-good snapshot, `last_error` carries the text, the API reload answers `409 config-rejected`, `projects_error` is absent, the standing declarations untouched | M6a the boot continues; M6b the refusal reported as the application's kind (`projects_error` set) |
| P7 | NO OUTBOUND (`internal/server`, the `TestRepoNoOutboundE2E` shape): the declared address points at a counting listener; a boot and a reload with the file leave it at zero and the project read carries the pair | M7 a probe (a resolve, a dial) |
| P8 | STANDING: `TestLoadProjectsFileRefusals` loses the "repo key" cell and gains P1's; `TestDocsExampleLoads` follows the page; `TestRBACRouteTableRoleColumns` green with no new row; the OpenAPI golden unchanged; `dev sqlc` a no-op; `scripts/check-org-scope.sh` green (no new query) | M8 a route, a gate or a query moved |
| E1 | THE EVIDENCE PAIR (§5): the `settings-project-links` cell on both sides, each log naming its commit and every sha256 | E1 a missing side; a log without its commit or hashes |

The law's refused forms need no new cells of their own: the pin reads
each family once through the file (the message is the law's, pinned
whole in `internal/repo` by the git-link change).

## 9. The zone

Server: `internal/config/dir.go` (the `repo` case, `declaredRepoKey`
removed, `ProjectDeclaration`'s pair, the import), `internal/auth/
declared.go` (`DeclaredProject`'s pair, `declaredRow`'s two columns,
`DeclaredChange`'s pair before, after and flag, the two writes),
`internal/server/declared.go` (`mapDeclared`, `declaredSetsEqual`,
`recordDeclaredSuccess`). NOT in the zone and untouched:
`internal/repo`, `internal/server/routes_repo.go`, `internal/auth/
audit.go` (the action is the route's literal; the pin asserts the
string), the migrations, `sqlc.yaml` and the queries, `api/
openapi-v1.json`, `web/` (an empty diff is the A18 proof beside the
pair), the demo and journey seeds. Tests: `internal/config/
projectsfile_test.go`, `internal/config/docsexample_test.go`,
`internal/auth/declared_test.go`, `internal/auth/declared_pg_test.go`,
`internal/server/it_declared_test.go`, `internal/commands/full/
serve_declared_test.go`. Docs: the two pages. The recipe: the pair's
one committed script (§5). The change's own files.

## 10. Ruled, returned, and what I could not decide

- **Ruled here (the proposal's nine, each with its why above)**: the
  mapping shape (§2), the empty forms refused (§2), the parse at the
  load (§2), the write through the generated statement (§3), the
  record's shape (§3), the form without a marker (§5), the pair in the
  changed-guard (§4), the faulting key's line (§2), the
  `web-ui-settings` delta (§5).
- **The alternative I weighed for the empty forms**: an explicit empty
  as a clear (`repo: {}`), so the file could remove a link. Set aside:
  the file declares and never removes (a project absent from the file
  is untouched; `state: absent` was returned to `add-project-delete`),
  the removal is a labelled act with its own audit row, and no empty
  form should ever read as a command (a template that emits `repo: ""`
  for projects without a repository must not wipe links at a boot).
  Returned by name to `add-projects-as-config-guard`'s list.
- **What I could not decide**: the pair's Go type on the declaration
  (`internal/repo`'s `RepoRef` is the natural one; the implementer's);
  whether `routes_repo.go`'s literal action should become a constant
  shared with the application (a refactor is never a micro item: the
  route stays untouched, the pin asserts the string); whether the
  evidence recipe grows `scripts/declared-pair.sh` or stands as a
  sibling (the implementer's; ONE committed script either way).
