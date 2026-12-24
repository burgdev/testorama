# config Specification (delta)

## MODIFIED Requirements

### Requirement: The projects file

The config dir SHALL carry at most one `projects.yaml`: a mapping
whose single key `projects` is a list of declarations, each a mapping
of `id` and `name` (both required) with `description`, `space` and
`repo` optional, every other key refused. `id` SHALL be a fixed point of
the project-id derivation (`slugifyProjectID`: lowercase letters,
digits and dashes, no dash at either end, at least one letter or a
digit, at most 128 bytes) and unique in the file; `name` SHALL be
unique in the file too; `name` and `description` SHALL follow the
explicit create's bounds (128 and 1024 bytes; trimmed; a name without
NUL, CR or LF — the route's own law — and a description without NUL);
`space` SHALL be a space slug (the
`orgs.Slugify` grammar, at most 64 bytes), a `spc_` id, or the
reserved `general` (ungrouped; an absent `space` is the same); `repo`
SHALL be a mapping of exactly `url` and `provider`, both required,
the pair the repository law takes (`ParseRepoAddress`, the
auth-tenancy capability's "A project's repository"): the loader
SHALL judge it at the load and carry the parser's normalized pair on
the declaration, never the raw text, so that a half pair (one key
absent or empty), an unknown key, a key written twice, a `repo` that
is not a mapping, and every form that law refuses refuse the entry naming the
file, the line of the faulting key (`repo` for a half pair, `url`
for a refused address, `provider` for a refused provider), the entry
and its id — the half pair answering the file's own tail (the two
keys named, and the truth that the file never removes a link; to
remove one, the project's Links settings or the API), every other
refused form carrying the law's message, and its guidance where it
has one, verbatim; the API route keeps the law's one wording for
the route. An absent `repo` SHALL carry no pair and SHALL make no
claim on the project's repository. A scalar written as YAML null
(`null`, `~`, `Null`, `NULL`, an empty value) SHALL read as no value,
never its literal text — on `id` or `name` the entry refuses, on
`description`, `space` or `repo` it reads as omitted, and inside
`repo` a null `url` or `provider` reads as absent, so the half-pair
law answers (a quoted null keeps its text as a string) — and a key
written twice within an entry or within its `repo` mapping, or a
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
- **THEN** two declarations answer with their lines; the first carries its description, its space and its repository (the normalized pair `https://git.example.com/team/checkout`, `gitlab`), the second an empty description, no space and no pair

#### Scenario: Each malformed line refuses by name
- **WHEN** the file carries a document that is not a mapping, a top-level key other than `projects`, a `projects` that is not a list, an entry that is not a mapping, an entry without `id`, an id outside the grammar (`Checkout`, `_checkout`, `-checkout`, `checkout/x`), an id written twice, a name written twice, a name over 128 bytes or with a newline, a description over 1024 bytes or with a NUL, an unknown entry key (`state`), a `space` outside its grammar, a `repo` that is not a mapping (`""`, a list), a `repo` with an unknown key or a key written twice, a half pair (`url` alone, `provider` alone, an empty mapping, a null `url`), and each form the address law refuses (the git remote form `git@host:team/tool.git`, a `javascript:` address, an address with a password, one with a `?` query or a bare `?`, one with a `#` fragment, `https://gitlab.com` with no path, a `..` segment, provider `gitea`, `https://github.com/a/b` with provider `gitlab`, an address over 2048 characters), an anchor, an alias, a merge key, more than one mebibyte, a present file that cannot be read, an `id` or a `name` written as YAML null, a key written twice within one entry, or a second `projects` at the top
- **THEN** each load fails naming `projects.yaml` and the line, the entry's id where it has one and, for a refused pair, the file's own tail at a half pair, the law's own message at every other fault; dropping the line, the id or the cap, decoding an alias, accepting an unknown key, letting a refused address load, carrying the pair unnormalized or answering a half pair with the route's wording reds the pin

#### Scenario: Nothing declared
- **WHEN** the dir has no `projects.yaml`, an empty one, or `projects: []`
- **THEN** the snapshot declares nothing and the application touches no row

#### Scenario: The settings file is not a declaration
- **WHEN** the dir carries `projects/checkout.yaml` with a retention override and no `projects.yaml`
- **THEN** no project is declared or created, and the override applies to the project `checkout` when it exists

#### Scenario: The repository pair loads normalized
- **WHEN** an entry carries `repo: {url: "https://Git.Example.com/team/tool.git/", provider: "gitlab"}`
- **THEN** the declaration carries the pair exactly as the repository route would store it (`https://git.example.com/team/tool`, `gitlab`), and an entry without `repo` carries no pair
