# cli Specification (delta)

## ADDED Requirements

### Requirement: The run retention pin verbs
The CLI SHALL expose the retention pin rung as two run-scoped verbs in the runs
family: `testorama test runs pin <run>` and `testorama test runs unpin <run>`.
Both SHALL post the run's pin and unpin routes through the shared API client,
taking the standing connection block (`--api-url`, `--project`, `--api-key`,
`--json`, `--timeout`, the verbosity grammar) and an optional `--reason <text>`
carried in the body (audited; the server caps it at 2000 characters, the one
enforcement point). The `<run>` argument SHALL accept the display form (the
`RUN-` prefix plus the last seven characters) or the full id: a display-form
token SHALL resolve through the project's resolve route (an unresolved token
fails naming the token; an ambiguous token fails naming the count and asking
for the full id; a hidden run never resolves — the full id is the road for
those), and a full id SHALL reach the route as given (the route's own 404
answers an unknown run). The verbs' TTY output SHALL be one line (the run in
the display form, the state after the action, the consequence in a dim
parenthetical), and `--json` SHALL answer the API's own document verbatim.
The verbs SHALL join the test group's help page with usage lines, one-liners
and real examples showing both argument forms, and the group's title SHALL
name the run lifecycle action beside its reads. The verbs exit 0 on success;
a usage problem exits 2; a refused action, an unknown run and a transport
failure exit 1 with the error on stderr.

#### Scenario: Pin then unpin, the state read back
- **WHEN** `test runs pin` runs against a server whose target run exists, and the run's detail is read after it
- **THEN** the verb prints one line naming the run in the display form with the pinned state and the exemption, the POST carries the route and the optional reason, the detail answers `pinned: true`, and `test runs unpin` on the same run restores `pinned: false` with the ladder's consequence named; a verb that never posts, or posts the wrong path, leaves the read-back false and reds the cell

#### Scenario: The display form resolves; the full id passes
- **WHEN** the argument is a display-form token, and again as a full id
- **THEN** the token resolves through the project's resolve route with exactly one match before the POST, the full id reaches the route unchanged, an unknown token fails naming the token, an ambiguous one fails naming the count, and a token whose only match is hidden answers unresolved

#### Scenario: Refusals and the exit codes
- **WHEN** the server answers 403 for a key without the run write scope, or 404 for an unknown run, and separately the positional argument is missing
- **THEN** both action paths exit 1 with the error on stderr, and the missing-argument path exits 2 as a usage error

#### Scenario: The group's help carries the verbs
- **WHEN** the test group's help page renders after the change
- **THEN** the page lists both verbs with their flags and a real example, the group's title names the run lifecycle action beside its reads, and the root overview keeps one line for the group
