# auth-tenancy Specification (delta)

## MODIFIED Requirements

### Requirement: Projects declared in the config dir

The platform SHALL apply the projects declared by `projects.yaml` in
the config dir (`TESTORAMA_CONFIG_DIR`) to the database: each
declaration (`id`, `name`, `description`, `space` and the optional
`repo` pair; the file's law is the config capability's) SHALL exist,
after an application, as a REAL project of the default org whose row
carries exactly the
declaration — created when absent (the id the slug, `kind` real, the
same `project.created` outbox event and `project.create` audit the
explicit create writes, actor `system`), otherwise updated in the
declared fields and left alone where nothing differs. THE DECLARATION
IS WHOLE but for the repository: an omitted `description` is empty,
an omitted `space` (or `general`) is ungrouped, while an omitted
`repo` makes NO CLAIM: the project's stored repository stays as it
is, set by hand or by an earlier application, and no row is written
for it. A declared `repo` SHALL set the project's repository through
the same statement the repository route writes (`SetProjectRepo`, on
the application's transaction), never a statement of the
application's own: a created row gets its pair after its insert, a
present row gets it when the stored pair differs, and the value
already stored writes nothing; the application SHALL never clear a
repository (the file sets, it does not remove). A project in the
database and not in the file SHALL be left alone (never deleted, never
reset). ONE TRANSACTION SHALL carry an application: every entry or
none, in the default org. A declaration that cannot be honoured SHALL
refuse the whole application — nothing written — naming the file, the
line and the entry: an id another org's project carries, a virtual
project's id, a name another project carries, a slug another row
holds where the declared row would sit, a `space` that names no space
of the org. A space move SHALL go through the project membership
calls' own transaction cores (`(*UserStore).AssignProject` and
`UnassignProject`), so the virtual bindings restamp and the grant
cache drops exactly as the admin route's move does; the application
SHALL never update `space_id` by a statement of its own. The file
SHALL win at each application over a hand-made change of a declared
field; between applications the hand-made value SHALL stand.
Applications SHALL run at boot before the listener binds (a refusal
fails the boot) and at each reload of the config dir at which the
loaded declarations differ, as a set, from those of the last
application (a reload that changes another file, or reorders the
list, applies nothing), and at every reload whose load succeeds while
a refused application stands — the operator mends the database (the
space created, the file unchanged) and the reload route runs the
application again. The application SHALL be idempotent and
convergent: the same
declarations applied twice, in either order or concurrently on one
database, leave the rows equal to the declarations with nothing
written the second time, and a lost create race reads as present and
equal, never as a refusal. Every application SHALL leave its record:
`project.create` for a created project, `project.declare.update` with
before and after for an updated one (the repository among the
fields, null when the project has none), the standing
`space.project.assign` or `space.project.unassign` row for a move,
the standing `project.repo.set` row for a repository the
application set on a present row (actor `system`, after the pair
with the file named as the source; a created project's pair rides
its `project.create` row), and `project.declare.rejected` for a
refused application; an
application that changes nothing writes no row. On a running server a
refused application SHALL change nothing: the error line in the log,
the alarm `projects.apply_rejected` on the outbox, `projects_error`
on `GET /api/v1/admin/config/status` until the next successful
application, and `409 projects-not-applied` from
`POST /api/v1/admin/config/reload` while it stands. No route SHALL be
added and none changed: the explicit create and the space membership
routes keep their scopes, their refusals and their audits.

#### Scenario: Three declared projects exist before the first request
- **WHEN** the config dir carries a `projects.yaml` declaring three projects (one ungrouped, one by a space's slug, one by a space's id) and the server boots
- **THEN** the projects listing answers the three ids, names, descriptions and spaces from the first request, the outbox carries one `project.created` per project with actor `system`, the audit log one `project.create` per project naming the file, and the boot log's applied line precedes its serving line
- **AND** moving the application after the bind flips the log order and reds the pin; dropping the outbox row or the audit row reds it

#### Scenario: A changed declaration applies on reload
- **WHEN** the server runs and the file changes a declared project's name, description, space or repository
- **THEN** within the watcher's window the project read answers the declaration, the audit log carries `project.declare.update` with the fields before and after, a move carries its `space.project.assign` row and a changed repository its `project.repo.set` row, each with actor `system`, a virtual project counting the moved member reads the member's new space, and a space-granted principal's reach follows the membership
- **AND** unregistering the hook, writing `space_id` by a statement that skips the restamp or the grant-cache drop, or swapping before and after, reds the pin

#### Scenario: An undeclared project is untouched
- **WHEN** an application runs while the database holds a project the file does not declare
- **THEN** that project keeps its name, description and space, and no audit row names it

#### Scenario: The file wins at the next application, not between
- **WHEN** an administrator moves a declared project to another space by the admin route, then another file of the config dir changes, then the declarations change
- **THEN** the hand-made move stands through the unrelated reload and is written back to the declaration at the reload that changed the declarations

#### Scenario: A declaration that cannot be honoured refuses the whole application
- **WHEN** a well-formed file declares a valid new project and then one whose id belongs to another org's project, or whose name another project carries, or whose space names no space of the org
- **THEN** at boot the boot fails naming the file, the line and the entry and no listener answers; on a running server the listing is unchanged and the valid entry uncreated, the log carries the error line, the audit log `project.declare.rejected`, the outbox the `projects.apply_rejected` alarm, the status route `projects_error` and the API reload `409 projects-not-applied`, each until a fixed file applies clean or the database is mended and the reload route is called — that application runs and clears them

#### Scenario: Two nodes converge
- **WHEN** two servers boot with the same file against one database and one of them later reloads a changed file first
- **THEN** both leave the rows equal to the declarations, the second application of the same declarations writes nothing, and a create race lost by one node reads as present and equal

#### Scenario: RBAC is unchanged
- **WHEN** the role walk runs over every project route after this change
- **THEN** its columns are those of before: no route added, the create route's scope, collision answer and audit as before, the status and reload routes behind the instance-plane gate

#### Scenario: A declared repository is set through the route's own statement
- **WHEN** the file declares a `repo` for a project that has none, one for a project whose stored pair differs (set by hand through the route), and one for a project it creates
- **THEN** after the application each project read carries the declared pair, normalized exactly as the route would store it; the audit log carries `project.repo.set` with actor `system` and the file named for each present row and `project.declare.update` with the repository before and after; the created project's `project.create` row carries the pair and no `project.repo.set` row names it; and applying the same declarations again writes nothing
- **AND** dropping the `project.repo.set` row, swapping before and after, writing a row for an unchanged pair, or writing the pair by a statement that is not the route's own reds the pin

#### Scenario: An omitted repo makes no claim
- **WHEN** an application runs over entries without `repo` while their projects carry repositories set by hand, and creates a project without `repo`
- **THEN** the stored repositories stand, the created project has none, and no `project.repo` row is written
- **AND** reading an omitted `repo` as an empty pair (the stored repository cleared) reds the pin

#### Scenario: The file wins over a hand-made repository change at the next application
- **WHEN** a maintainer changes a declared project's repository by the route, another file of the config dir changes, and then the declarations change
- **THEN** the hand-made pair stands through the unrelated reload and is written back to the declared pair at the application that changed the declarations, with its `project.repo.set` row naming the file

### Requirement: A project's repository (address and provider)

Every REAL project SHALL carry at most one repository: a normalized web
address and a provider (`gitlab` | `github`), stored on the project row
itself (two columns on `projects`, set together or empty together; never
a settings-KV key and never a template) and read on the project read
(the listing's rows unchanged). The address SHALL be normalized, never guessed: surrounding
whitespace dropped, one trailing `/` dropped, one trailing `.git`
dropped, the scheme and the host folded to lower case, the parsed
address re-serialized so a quote in the path is stored percent-encoded.
The platform SHALL refuse, by name and before anything is written,
every other form, each a `400 bad-repo` whose message says what is
wrong: half a pair (an address without a provider, or the reverse); an
address with no `http` or `https` scheme (a bare host, a path, the git
remote forms `git@host:path` and `ssh://`); any other scheme
(`javascript:`, `data:`, `ftp:`, `file:`, `vbscript:`); no host; a user
name or a password in the address; a host outside the host-name
grammar (a quote, an angle bracket or an apostrophe in the host, a
unicode name: an international name is pasted in its ASCII form); a
query string (the `?` alone too); a `#` fragment; no repository path
after the host; a path with an empty, `.` or `..`
segment, a backslash, a space or a control character; whitespace or a
control character anywhere else; an address longer than 2048
characters; a provider outside the two; and a provider that contradicts a
known host, judged by the host's name without its port or a trailing
dot (`github.com:443` is GitHub's; `github.com` is GitHub's,
`gitlab.com` is GitLab's; any other host takes either). The setting SHALL be written
on the project plane only by principals holding
`project-settings:write` in that project (the maintainer bundle and
above; never a viewer, a developer, the content-blind org admin, or a
CI or service key), and off that plane by the config dir's
`projects.yaml` alone (the declared application, actor `system`, under
this capability's "Projects declared in the config dir": the pair
parsed by the same law at the load and written by the same statement;
the file never clears), and
read by every principal that reads the project; every write SHALL be
audited (`project.repo.set` when a value lands, `project.repo.clear`
when one leaves, and no row when nothing changes). Setting and reading
the repository SHALL make no outbound request of any kind: the platform
constructs links and never contacts the repository host. A virtual
project has no repository of its own and answers the same `404` an
unknown project does.

#### Scenario: The pair round-trips normalized
- **WHEN** a maintainer PUTs `https://Git.Example.com/team/tool.git/` with provider `gitlab`, then reads the project
- **THEN** the answer carries `repo: {url: "https://git.example.com/team/tool", provider: "gitlab"}`, the audit log carries one `project.repo.set` row with the pair, and PUTting the same value again answers 200 with no new audit row

#### Scenario: Each refused form is refused by name
- **WHEN** a maintainer PUTs any refused form (a `javascript:` address, the remote `git@host:team/tool.git`, an address with a password, one with `?private_token=`, one with `#readme`, `https://gitlab.com` with no path, a `..` segment, provider `gitea`, `https://github.com/a/b` with provider `gitlab`, an address ending in a bare "?", `https://github.com:443/a/b` with provider `gitlab`, or `https://git.example.com"/a/b`)
- **THEN** each answer is `400 bad-repo` whose message names that one form and what to do, nothing is written, and the audit log carries no `project.repo` row

#### Scenario: Who may write it
- **WHEN** the two routes are called by each org role and by a CI key
- **THEN** a project maintainer, a project admin, an org maintainer, the org owner and the operator token reach the handler; a viewer, a developer, the content-blind org admin and a service key (`results:write`) answer 403; every reader sees the pair on the project read

#### Scenario: Cleared together
- **WHEN** a maintainer DELETEs the repository of a project that has one, and of a project that has none
- **THEN** the first answers 204, the project read no longer carries `repo`, and `project.repo.clear` is audited with the pair that left; the second answers 204 and writes no audit row

#### Scenario: No outbound request
- **WHEN** the repository address points at a local listener that counts connections, and the pair is set, then the project, a test run detail and a report status are read
- **THEN** the listener counts zero connections

#### Scenario: The file sets the pair by the same law
- **WHEN** the config dir declares a project's `repo` as `https://Git.Example.com/team/tool.git/` with provider `gitlab`
- **THEN** the project read answers the same normalized pair the route stores and the links render from it as from a route-set pair; and a pair the address law refuses never reaches the row, because the load refuses it
