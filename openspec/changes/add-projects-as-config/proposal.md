# Proposal: add-projects-as-config

## Why

THE SOURCE: the user's report on `v0.1.0-alpha.2`, forwarded by the owner
on Dec 18 with "Make sure to implement all this. Run multiple lanes if
possible ..", its P2 item 9, verbatim (the master's copy for the lanes;
the report's own rule stands: no hostname, project name or repository
address of that deployment appears in this repository or its fixtures):

> 9. **Projects as config.** A `projects.yaml` in `TESTORAMA_CONFIG_DIR` declaring projects (id, name, description, repo, space) and optionally users or group mappings, so a platform can manage them in Git instead of through the admin API.

P2 is "next releases", behind the alpha.3 P0 and P1. A FEATURE on the
server and the config dir: one new file in the config dir, its loader,
one reconciliation of the file against the database. No file under
`web/` changes; the self-hosting docs gain the file's section.

## The reading (today, made ours; design §1)

- **The config dir** (`TESTORAMA_CONFIG_DIR`, `config.LoadDir`) holds
  `testorama.yaml` (the base: boot-critical keys frozen, hot ones
  overlaid), `storage.yaml`, `retention.yaml`, `volumes.yaml`,
  `imports.yaml`, `plugins.yaml`, the opaque `properties.yaml`,
  `filters.yaml`, `links.yaml`, `trackers.yaml`, the placeholders
  `actions/*.js` and `watchers/*.yaml`, and `projects/<id>.yaml`: ONE
  FILE PER PROJECT carrying that project's SETTINGS (report mode,
  history, retention, baselines, attachment rules, quota), never its
  identity. `triage.yaml` is read outside the dir's manager, at boot.
- **The reload story**: ONE manager (`config.Manager`) resolves the
  whole dir into a snapshot at boot and at every reload; the watcher
  (`StartWatching`: fsnotify on the dir and on `projects/`, a
  content fingerprint every 30 s, a 250 ms debounce) and the API
  (`POST /api/v1/admin/config/reload`, the instance plane) both call
  `Reload`. A file that fails validation at BOOT fails the boot naming
  the file and the key (the live read: `config: projects/acme.yaml:
  report.mode must be tree|flat|list, got "weird"`, exit 1, no
  listener); on RELOAD the last-good snapshot is kept: the status
  route answers `drift` with `last_error`, the API reload answers
  `409 config-rejected`, an error line is logged, the audit gains
  `config.reload.rejected` and the outbox an alarm
  `config.reload_rejected`. Consumers read the LIVE snapshot per use
  (`snap.Dir.Links`, `.Volumes`, `.Plugins`, `ops.ResolveRetention`).
  Consumers of `projects/<id>.yaml`: retention and quota (`ops`),
  never identity. The role map the brief names is the same law in the
  string world: a malformed `oidc_org_role_map` fails the BOOT naming
  the key and the offending entry.
- **`projects.yaml` is not read today**: a file of that name sits in
  the dir unopened (the live read booted with one, the listing stayed
  empty).
- **The project model**: `projects` (id, org, slug, space, kind, name,
  description, created_at). The id IS the slug: every creator writes
  `id = slug = slugify(name)` (`handleProjectCreate`), or the pushed
  name (`ingest.commitBatch`), or the imported name; the ULID display
  law names the minted ids (`RUN-`, `DFC-`, `CASE-`, `SUG-`, `LNK-`)
  and a real project has none: its id is the human-chosen slug, shown
  in full. Virtual projects are `kind = 'virtual'` with a minted
  `pro_` id. Spaces are another table (`spc_` id, slug, name,
  position), org-owned; a project belongs to at most one.
- **Who creates projects today**: (1) `POST /api/v1/projects`
  (`projects:write`, the admin plane; the id derives from the name;
  `409 project-name-taken`; audited `project.create`; emits
  `project.created`); (2) the ingest auto-create on first sight
  (`TESTORAMA_AUTO_CREATE_PROJECTS`, the pushed identity's single
  space or ungrouped); (3) the remote-import's first batch (the same);
  (4) the volume watcher's `auto_create_project`; (5) the snapshot
  import; (6) the virtual create (`pro_` ids). The first-user
  bootstrap creates the first USER (instance admin and org owner), no
  project: an empty install has none until an upload or the New
  project dialog (`POST /api/v1/projects`) makes one. No update route
  and no delete route exists for a project; its space moves through
  `POST`/`DELETE /api/v1/admin/spaces/{id}/projects/{project}`
  (`(*UserStore).AssignProject` / `UnassignProject`, which restamp the
  virtual bindings and drop the grant cache; the route writes the
  audit row).
- **What the database holds that the file cannot**: `created_at`;
  every space id; the settings (`project_settings`, the
  `projects/<id>.yaml` knobs); roles, grants and memberships; the
  runs, cases, defects, milestones, labels and everything a project
  collects; the virtual definitions. The file names a space by slug or
  id and never mints one.
- **Ten projects today**: ten `POST /api/v1/projects` calls with the
  admin token (or ten New project dialogs), then a space per group
  (`POST /api/v1/admin/spaces`) and an assign per project — or ten
  first uploads with auto-create on, each project born ungrouped with
  its pushed name. Nothing of it lives in Git.

## What changes (design §2 to §7)

- **THE FILE.** `projects.yaml` in the config dir: a `projects` list
  of declarations `id` (required), `name` (required), `description`,
  `space` (optional, each absence a value: empty, ungrouped). `repo`
  is REFUSED by name in this change (its law arrives with
  `add-project-git-link`). Strict keys; no anchors, aliases or merge
  keys; one mebibyte;
  every refusal names the file, the line and the entry.
- **THE APPLICATION.** One transaction applies the declarations to the
  default org: a declared project is created (`id = slug = id`, the
  same `project.created` event, the same `project.create` audit) or
  updated to the file; THE DECLARATION IS WHOLE; a project in the
  database and not in the file is LEFT ALONE; a refusal (another org's
  id, a taken name or slug, a space that does not exist) writes
  NOTHING and names the entry. The space is written through the
  store's own membership calls, so virtual bindings restamp and the
  grant cache drops as the admin route does.
- **WHEN.** At boot, before the listener binds: a refusal fails the
  boot. On reload, whenever the loaded declarations differ from the
  previous snapshot's: an unrelated file's reload applies nothing. A
  running server that refuses keeps its last-applied projects (the
  error line, the audit row, the outbox alarm `projects.apply_rejected`,
  `projects_error` on the status route, `409 projects-not-applied`
  from the API reload). Two nodes with one file converge: the
  application is a function of the file and the database.
- **WHICH WINS.** The file, at each application; between applications a
  hand-made change stands. The screen shows the file's values with no
  marker in this change.
- **`repo`.** REFUSED by name at the load in this change ("arrives
  with add-project-git-link"): the Git link's law is not in the tree
  yet, so the two changes are independent and both landable tonight;
  the key's acceptance is RETURNED by name to a micro after both land
  (the master's ruling of Dec 20).
- **THE AUDIT**: `project.create`, `project.declare.update`, the
  standing `space.project.assign` / `unassign` rows,
  `project.declare.rejected`; no row when nothing changed.
- **THE SCREEN** (A18): no pixel moves by code (the diff under
  `web/src` is empty) and the server's data moves a cell (the
  projects landing lists the declared names): a UI review IS owed, in
  the cheap form, reading one evidence pair (design §9).
- **DOCS**: the Configuration page gains the section; the projects
  guide gains one pointer; the page's YAML example is a loader pin.

## The master's rulings of Dec 20 (carried; design §11)

1. `repo` is REFUSED by name in this change: the Git link's law is
   not in the tree yet, the two changes are independent and both
   landable tonight; the key's acceptance is RETURNED by name to a
   micro after both land.
2. ALL-OR-NOTHING: one transaction; an unappliable line refuses the
   whole application by name (fail-closed, as the role map does).
3. `projects_error` on the status route and the reload's `409`:
   accepted (one key, one code).
4. A cheap-form UI review IS owed (the project list shows projects
   the file created: server data moves a cell); the pair's recipe per
   A18 and Opus's delegated ruling: the pair is the lane's, base and
   tip, ONE committed recipe, commits and sha256s logged, every
   differing shot opened (design §9).
5. `space: general` is accepted as the explicit ungrouped space.
6. The boot application after `NewWithOptions` is accepted for this
   change (convergent); the cleaner placement, a constructor error
   path, is queued by name (`add-server-constructor-error-path`).
7. The optional users and group mappings are returned by name
   (`add-project-roles-as-config`, below): confirmed.

## Returned by name (A16)

- **`state: absent` and the project delete**: no delete route exists
  today; a delete with its safeguards (runs, blobs, grants) is its own
  change (`add-project-delete`); `absent` follows it. Today the key is
  unknown and refused at the boot, naming the line.
- **The users and group mappings** (`add-project-roles-as-config`): a
  declared role is RBAC with a sticky-hand law of its own (the sign-on
  provisioning's precedent) and a security design; not one night.
- **`spaces.yaml`** (declaring spaces): a space needs its own name,
  description and position; here a `space` names an existing one.
- **The declared marker and the guard**: a `managed` flag on the
  project read, a caption in Settings, and a `409` on a hand edit of a
  declared field (`add-projects-as-config-guard`).
- **The `org:` key**: today the declaration lands in the default org,
  the single-org law (`orgOrDefault`).
- **The declarations in the export and import documents**; a `testo`
  editor for the file (`testo set project` edits the settings file).
- **The reload route's `409`s in the OpenAPI golden**: the standing
  `config-rejected` is undocumented too; one micro item for both.
- **The `repo` key's acceptance**: refused by name in this change
  (L10); after `add-project-git-link` lands, one micro lets the file
  carry the pair under that change's law (the master's ruling of
  Dec 20).

## Not in this change (design §11)

A migration (no column); a new route; any change to the create or
assign routes' scopes and refusals; the listing's order; the demo and
journey seeds.
