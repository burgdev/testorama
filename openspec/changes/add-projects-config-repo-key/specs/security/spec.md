# security Specification (delta)

## MODIFIED Requirements

### Requirement: The declared projects file is read as root-owned configuration

`projects.yaml` SHALL be treated as the deployment's own
configuration, written by the config dir's owner alone: the server
SHALL only read it (no route writes it; the config import lands
`testorama.yaml` alone; `testo set project` writes the per-project
settings file), and its power (creating projects, moving them into
spaces whose grants then cover them, setting the repository every
reader's run links point at) SHALL ride the trust and the audit
trail of `testorama.yaml`. The loader SHALL read the file
defensively: bounded at one mebibyte; decoded through the document
node with every anchor, alias and merge key refused by line (no alias
is ever expanded); a declared id SHALL never be joined into a path by
the server and its grammar SHALL admit no separator. The application
SHALL land declared projects in the default org only and SHALL refuse,
writing nothing, an id another org's project carries (no cross-tenant
takeover), a virtual project's id, and a slug another row holds where
the declared row would sit. A `repo` key SHALL carry the
repository pair under the repository's own law: the loader SHALL
judge it at the load (`ParseRepoAddress`) and carry the normalized
pair, never the raw text, so no form the law refuses a maintainer is
stored from the file; the pair SHALL be written only by the
application's transaction through the route's own statement, and no
repository host SHALL ever be contacted at the load, the application
or the reload. A space move
SHALL go through the membership calls' own cores (the virtual-binding
restamp and the grant-cache drop), never a statement that skips them.
Every row the application writes SHALL be audited as `system` with
the file named.

#### Scenario: A YAML bomb is refused by line
- **WHEN** the file carries an anchor with an alias, a merge key, or more than one mebibyte
- **THEN** the load refuses naming the line (or the size) before any declaration is read, and no alias is expanded

#### Scenario: A foreign id is refused and nothing is written
- **WHEN** the file declares an id that a project of another org carries, beside a valid new entry
- **THEN** the application refuses naming the entry, the valid entry is not created, the foreign row is untouched, and the audit log carries `project.declare.rejected`

#### Scenario: A refused repository address is refused at the load
- **WHEN** a declaration carries a `repo` the address law refuses (the git remote form, a `javascript:` address, a credentialed address, a known host with the other provider)
- **THEN** the load fails naming `projects.yaml`, the line, the entry and the law's own message, nothing is stored, and nothing is fetched from any host

#### Scenario: No route writes the file
- **WHEN** the config import runs and `testo set project` writes a settings file
- **THEN** `projects.yaml` is unchanged by both

#### Scenario: A declared repository is never fetched
- **WHEN** the declared address points at a local listener that counts connections and the server boots, then reloads, with the file
- **THEN** the listener counts zero connections and the project read carries the stored pair
