# ci-release Specification (delta)

## MODIFIED Requirements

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
verb within its own enclosing bracket. In-flight routes riding an open
openspec change MAY sit in a self-cleaning allowlist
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
