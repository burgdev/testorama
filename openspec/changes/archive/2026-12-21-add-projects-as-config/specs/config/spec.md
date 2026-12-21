# config Specification (delta)

## MODIFIED Requirements

### Requirement: Config precedence
Effective config SHALL resolve defaults < config dir < env < DB overrides, with DB
overrides visibly marked; invalid files keep last-good with an alarm event.

#### Scenario: Invalid YAML pushed
- **WHEN** a config file fails validation on reload
- **THEN** the previous config stays active, an alarm event and audit entry are emitted

#### Scenario: A malformed projects.yaml
- **WHEN** `projects.yaml` fails its validation at boot, or fails on a later reload
- **THEN** the boot fails naming the file, the line and the entry and no server starts; on a reload the last-good snapshot is kept (the declarations last applied stand in the database), with the alarm event and the audit entry of the rejected reload

## ADDED Requirements

### Requirement: The projects file

The config dir SHALL carry at most one `projects.yaml`: a mapping
whose single key `projects` is a list of declarations, each a mapping
of `id` and `name` (both required) with `description` and `space`
optional, every other key refused and `repo` refused by name until
`add-project-git-link` lands. `id` SHALL be a fixed point of
the project-id derivation (`slugifyProjectID`: lowercase letters,
digits and dashes, no dash at either end, at least one letter or a
digit, at most 128 bytes) and unique in the file; `name` SHALL be
unique in the file too; `name` and `description` SHALL follow the
explicit create's bounds (128 and 1024 bytes; trimmed; a name without
NUL, CR or LF — the route's own law — and a description without NUL);
`space` SHALL be a space slug (the
`orgs.Slugify` grammar, at most 64 bytes), a `spc_` id, or the
reserved `general` (ungrouped; an absent `space` is the same); `repo`
SHALL be refused by name (`repo is not supported in this release: it
arrives with add-project-git-link`). A scalar written as YAML null
(`null`, `~`, `Null`, `NULL`, an empty value) SHALL read as no value,
never its literal text — on `id` or `name` the entry refuses, on
`description` or `space` it reads as omitted (a quoted null keeps its
text as a string) — and a key written twice within an entry, or a
second `projects` at the top, SHALL be refused naming both lines
(`key "<k>" is written twice (first at line <N>)`). The loader SHALL read the file
bounded at
one mebibyte, decode it through the document node first and refuse
every anchor, alias and merge key by its line, and refuse every fault
naming the file and the line — `config: projects.yaml: line <N>: …`,
and for an entry `… projects[<i>] (id "<id>"): …` with the 1-based
ordinal and the id (omitted when the id is the fault). An absent
file, an empty file and a `null` document SHALL declare nothing.
`projects/<id>.yaml` SHALL remain the per-project SETTINGS file and
never a declaration. The loaded declarations SHALL ride the snapshot
(`DirConfig.Declared`, each with its line) and follow the dir's own
reload law.

#### Scenario: The example loads
- **WHEN** the documented example (design §2) is loaded
- **THEN** two declarations answer with their lines; the first carries its description and its space, the second an empty description and no space

#### Scenario: Each malformed line refuses by name
- **WHEN** the file carries a document that is not a mapping, a top-level key other than `projects`, a `projects` that is not a list, an entry that is not a mapping, an entry without `id`, an id outside the grammar (`Checkout`, `_checkout`, `-checkout`, `checkout/x`), an id written twice, a name written twice, a name over 128 bytes or with a newline, a description over 1024 bytes or with a NUL, an unknown entry key (`state`), a `space` outside its grammar, the `repo` key, an anchor, an alias, a merge key, more than one mebibyte, a present file that cannot be read, an `id` or a `name` written as YAML null, a key written twice within one entry, or a second `projects` at the top
- **THEN** each load fails naming `projects.yaml` and the line, and the entry's id where it has one; dropping the line, the id or the cap, decoding an alias, or accepting an unknown key reds the pin

#### Scenario: Nothing declared
- **WHEN** the dir has no `projects.yaml`, an empty one, or `projects: []`
- **THEN** the snapshot declares nothing and the application touches no row

#### Scenario: The settings file is not a declaration
- **WHEN** the dir carries `projects/checkout.yaml` with a retention override and no `projects.yaml`
- **THEN** no project is declared or created, and the override applies to the project `checkout` when it exists
