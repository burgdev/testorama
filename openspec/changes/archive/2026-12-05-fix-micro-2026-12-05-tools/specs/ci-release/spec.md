## ADDED Requirements

### Requirement: The web gates cap the vitest pool

Every recipe that runs the web unit suite SHALL pass the vitest pool's width
to the engine (`--maxWorkers`) — `just test`'s web slice, `_web-vitest`,
`_web-test` and `_check-committed-full`'s web leg alike — read from one
script: the `TESTORAMA_WEB_WORKERS` value when it is set (a positive
integer, read base ten; any other value refused before any test runs, naming
the variable), else half the machine's cores, never fewer than one; under CI
with the variable unset, the width SHALL be the engine's own run-mode
default (the cores less one, never fewer than one), since an ephemeral
runner shares nothing. The devtool's `--uncapped` SHALL not lift this cap:
the variable is its only door.

#### Scenario: Two lanes run the web gate at once
- **WHEN** two lanes run `just check web` on a twenty-core box with
  the variable unset
- **THEN** each vitest pool counts ten workers, and the line the lane's
  timing reading rests on is not voided by the other's

#### Scenario: A lane widens the pool by hand
- **WHEN** `TESTORAMA_WEB_WORKERS=3 just check web` runs
- **THEN** the pool counts three workers

#### Scenario: A refused width
- **WHEN** `TESTORAMA_WEB_WORKERS=abc just check web` runs
- **THEN** the recipe exits before any test runs, naming the variable
  and the value

#### Scenario: CI keeps its time
- **WHEN** CI runs `just check` on a four-core runner with the
  variable unset
- **THEN** the pool counts three workers, the engine's own default

## MODIFIED Requirements

### Requirement: The spelling advisory reads the repo's dictionary

The repository SHALL carry its typos dictionary at the root,
`_typos.toml`, as the config of the coding agent's spelling advisory
(crate-ci `typos`, which pi-lens runs as `typos-lsp` over the repo
root); with the file present the runner SHALL inject no default of its
own, so the file is read alone. The dictionary's word tables SHALL
carry only a term that names a product concept of Testorama, an
identifier the repository declares or a third party spells as written
(a fragment included), or a valid English formation the tokenizer
misreads; a real misspelling SHALL be fixed in its file, never listed.
A shape rule
SHALL name a construct (a numeral, an inflected acronym, a quoted
span), never a word. An exclusion SHALL name a tree that is not the
repository's prose. A word that is a test's input or a third-party
oracle's text SHALL be accepted in the file that tests or reproduces
it alone. Every entry SHALL carry its reason in the file and SHALL be
removed when its reason goes (the word retires, the identifier is
renamed).

The dictionary SHALL be verified by the engine's own count whenever it
changes, because the runner reports a broken file in silence (one
unknown key or table name makes it discard the whole file and serve
its defaults) and a file that parses is no proof that it is live. The
count SHALL be a gate, `just typos` (`dev typos` through the devtool):
the recipe SHALL run the engine the advisory runs, the way the advisory
runs it (the server spawned bare, the repository root its one
workspace folder, no config injected), over every tracked and every
untracked, unignored text file; it SHALL print the count; and it SHALL
fail when the count is over the dictionary's recorded count, which
SHALL be pinned in the recipe and move only with the dictionary, in
the same commit. A file the server does not answer for SHALL fail the
gate by name, never lower the count. Where the server's binary is
absent the gate SHALL say it skipped and pass, except under CI, where
it SHALL fail.

#### Scenario: A domain word the engine misreads
- **WHEN** a lane opens a file that declares the plugin rule opt-in
  (the `plugin_rule_optins` table, the `GetPluginRuleOptin` query)
- **THEN** the advisory reports nothing for those words, where before
  this change it reported each one

#### Scenario: A real misspelling stays visible
- **WHEN** a tracked file outside an excluded tree carries a real
  misspelling whose spelling the dictionary does not name, in prose or
  inside an identifier
- **THEN** the advisory reports it

#### Scenario: A misspelling that is a test's input
- **WHEN** the engine reads a file whose input is a misspelling by
  design (the devtool's did-you-mean table)
- **THEN** the advisory reports nothing in that file, and reports the
  same word in any other file

#### Scenario: A broken dictionary
- **WHEN** the dictionary carries an unknown key or an unknown table name
- **THEN** the runner discards the whole file and serves its defaults
  without an error, and
  the before-and-after count shows that the file is not live

#### Scenario: The gate on a broken dictionary
- **WHEN** `just typos` runs on a tree whose dictionary carries one
  stray key
- **THEN** the gate prints the engine's count over the defaults (in the
  thousands: 3,453 on 2026-12-05, where the dictionary reads 2), fails, and
  lists the findings

#### Scenario: The gate on a new misspelling
- **WHEN** a file under the tree carries a real misspelling the
  dictionary does not name
- **THEN** `just typos` fails naming its file, line and column, and
  passes again once the misspelling is fixed in its file

#### Scenario: The gate without the engine
- **WHEN** `just typos` runs on a machine without the `typos-lsp`
  binary
- **THEN** it prints that it skipped and passes outside CI, and fails
  under CI

### Requirement: UI paths are a subset of the API golden
Every `/api/v1/...` request the web SPA can emit SHALL exist in the
committed OpenAPI golden (`api/openapi-v1.json`) as the same
(method, path-shape) pair. Extraction is lexer-based (comments skipped,
template interpolations normalized to path segments with ternary
alternatives expanded), covering string and template literals in scripts
and path-carrying attributes in templates. A literal SHALL be read as a
path only where a path can start: the literal's first non-empty static
text begins with `/api/v1` (a leading interpolation, a base URL, is
skipped); a literal whose `/api/v1` sits later in its text quotes a URL
and is not a call site. A path literal at the top level of its module or
script block, outside every bracket (a path constant an expression-bodied
helper returns), SHALL be read with the client's default verb, GET, since
no call of its own carries a verb; a literal inside brackets resolves its
verb within its own enclosing bracket. Inside an interpolation the lexer
SHALL skip a regex literal as it skips a string, so a quote, a brace or
a backtick inside one never ends the interpolation early. In-flight routes
riding an open openspec change MAY sit in a self-cleaning allowlist
whose entries name their owning change; an entry whose route has landed
in the golden fails the test until removed.

#### Scenario: The API renames a route the UI still calls

- **WHEN** a route the UI emits is renamed or removed from the golden
- **THEN** the contract test reds with the exact file:line of the UI call site

#### Scenario: The UI calls an undocumented surface

- **WHEN** a view or store emits a request against a path absent from the golden
- **THEN** the contract test reds — no silent undocumented-contract growth

#### Scenario: A consumer surface loses its wiring

- **WHEN** a core consumer surface (testruns list/detail, results, tree, cases, dashboards data, suggest, metrics) has no live UI call site
- **THEN** the reverse smoke reds — the hand-written-path failure mode cannot hide behind an empty view

#### Scenario: A string quotes a URL

- **WHEN** a string or template literal under `web/src` carries `/api/v1` anywhere but at its start (a failing test's title specimen, a hint text)
- **THEN** the extraction emits no use for it, and the contract test neither reds on it nor counts it

#### Scenario: A path constant sits outside every call

- **WHEN** a path literal stands at the top level of its module or script block, outside every bracket (an expression-bodied helper that returns the path prefix), whatever verbs the calls below it declare
- **THEN** the extraction reads it with the client's default verb, GET, and a call site inside a call keeps the verb that call declares

#### Scenario: A regex inside an interpolation

- **WHEN** a template literal's interpolation carries a regex literal (the rsql escaper's `/'/g`)
- **THEN** the lexer reads the interpolation whole and the template as one literal; the quote inside the regex opens no string, and a path literal after it in the same script is still read
