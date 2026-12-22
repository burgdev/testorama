# Proposal: add-projects-config-repo-key

<change type="add-projects-config-repo-key" scope="config, auth-tenancy, security, docs, web-ui-settings">The `repo` key of `projects.yaml` (the one `add-projects-as-config` refused by name until `add-project-git-link` landed): a declaration may carry the project's repository as `repo: {url, provider}`, the pair the Links form and the `repo` API take, judged at the load by the same address law (`ParseRepoAddress`) and set at each application through the route's own statement (`SetProjectRepo`) with the route's own audit action (`project.repo.set`, actor `system`, the file named). An entry WITHOUT the key makes no claim on the stored repository; every EMPTY form is refused by name (the file sets a repository, it never removes one); a refused address refuses the load as an unknown key does; the file wins at each application, the `space` key's law; nothing is ever fetched. One page documents it. No file under `web/` changes; the Links form shows a file-set pair as any other (the cheap-form UI review reads one evidence pair)</change>

## Why

THE DEFERRAL, in its own words. `add-projects-as-config` (archived
`2026-12-21`) refused the key by name at the load because the two
changes had to be independent: its design's L10, `repo is not
supported in this release: it arrives with add-project-git-link`. Its
proposal's "Returned by name" carries the sentence this change is:

> **The `repo` key's acceptance**: refused by name in this change
> (L10); after `add-project-git-link` lands, one micro lets the file
> carry the pair under that change's law (the master's ruling of
> Dec 20).

`add-project-git-link` landed the same day (archived `2026-12-21`):
the pair on the project row, `ParseRepoAddress`, the sqlc pair
`SetProjectRepo` / `GetProjectRepo`, the `project.repo.set` /
`project.repo.clear` audits, `PUT` / `DELETE` on the project's repo,
the Links form's Repository section. The alpha.5 release note still
names the gap: "The `repo` key of `projects.yaml` follows in a later
pre-release." The owner's report (item 9, carried by the archived
proposal) asks for the file to declare "id, name, description, repo,
space", "so a platform can manage them in Git instead of through the
admin API". This micro closes the deferral.

## The reading (today, by symbol; design §1)

- **The loader** (`internal/config`): `decodeDeclaredEntry`'s `repo`
  case answers `declaredRepoKey` by name; `ProjectDeclaration` carries
  `ID`, `Name`, `Description`, `Space`, `Line`; `DirConfig.Declared`
  rides the snapshot.
- **The application** (`internal/auth`): `ApplyDeclaredProjects` in
  one transaction, `applyDeclaredOne` per entry, `readDeclaredRow`
  (five columns: no repository), the INSERT without the pair, the
  changed-guard in `internal/server/declared.go`'s `declaredSetsEqual`
  keyed on the four fields.
- **The repository's law** (`internal/repo`, pure): `ParseRepoAddress`
  normalizes and refuses by name (R1 to R13); `handleRepoSet` writes
  `dbqueries.SetProjectRepo` on the pool, audits `project.repo.set`
  with `settingsActor(r)` and `After = {url, provider}`; the same
  value writes nothing. `txRebindDB` (`internal/auth/oidc_state.go`)
  already adapts a `*sql.Tx` to the sqlc `Queries` with the dialect's
  rebind, so the application can run the SAME generated statement.
- **The form**: `RepositoryForm.vue` reads the project read's `repo`
  (the row's pair); the repository "never resolves through the ladder"
  (the standing `web-ui-settings` law).

## What changes (design §2 to §7)

- **THE SHAPE.** `repo` is a mapping of exactly `url` and `provider`,
  both required: the API body's two keys (its R1 refuses a half pair),
  exactly the two by the dir's strict unknown-key law. The provider is
  TAKEN, never derived (the law judges only the two public hosts; a
  self-hosted host takes either provider).
- **ABSENCE AND EMPTINESS.** An entry without `repo` (or with `repo:`
  null) makes NO CLAIM: the stored repository stays. Every empty form
  (`repo: ""`, `repo: {}`, a half pair, a null `url`) is REFUSED by
  name with the law's own message: the file sets a repository, it
  never removes one (the Links form's `Remove repository`, the
  `DELETE` route).
- **THE LOAD.** `ParseRepoAddress` runs in the loader; the normalized
  pair rides the declaration; a refused address refuses the FILE (the
  unknown key's own road: boot exit, `drift` on reload), the
  application never sees a refused pair.
- **WHICH WINS.** The file, at each application, the `space` key's
  law: a present pair is written through `SetProjectRepo` on the
  application's transaction and audited `project.repo.set` (actor
  `system`, after the pair with `source: "projects.yaml"`) beside
  `project.declare.update`; a created project's pair rides its
  `project.create` row. Between applications a hand-made change stands.
- **THE SCREEN (A18).** No file under `web/` changes and the server's
  data moves the Links form's cell: the cheap-form UI review, one
  evidence pair of the `settings-project-links` cell.
- **DOCS.** The Configuration page's example carries the key; one
  scenario.

## The rulings of this spec (numbered for the reviewer; design §8)

1. The key is a MAPPING (`url`, `provider`), both required; the
   provider is taken, never derived.
2. Every empty form is REFUSED; the file never clears.
3. The parse runs AT THE LOAD, in `internal/config` (it imports
   `internal/repo`, a pure package; no cycle).
4. The write goes through the generated `SetProjectRepo` on the
   transaction (the `txRebindDB` adapter), never a statement of the
   application's own.
5. The record: `project.repo.set` beside `project.declare.update`; a
   created project's pair rides its `project.create` row (the space's
   precedent); no `project.repo.clear` from the file.
6. The form shows a file-set pair with NO marker; the marker and the
   guard belong to `add-projects-as-config-guard`.
7. The pair joins the changed-guard's key.
8. The line named is the faulting key's: `repo` for a half pair,
   `url` for a refused address, `provider` for a refused provider.
9. A `web-ui-settings` delta (one appended scenario) though no web file
   changes: the UI review reads it.

## Returned by name (A16)

- **The file's clear spelling** (an explicit empty as a clear): joins
  `add-projects-as-config-guard`'s list; a platform that needs it asks.
- **The declared marker and the 409 guard** on a hand edit: the guard
  change's, unchanged.
- **The provider derived on the two public hosts** (a one-key `repo`):
  a new law, not this micro's.
- **The repository on the project listing's rows**: the git-link
  change's ruling stands (`GetProject` alone fills it).

## Not in this change (design §8)

A migration (none: the columns exist); a new route (none); any change
to `internal/repo`, `routes_repo.go`, the OpenAPI golden, `sqlc.yaml`;
the demo and journey seeds; any file under `web/`.
