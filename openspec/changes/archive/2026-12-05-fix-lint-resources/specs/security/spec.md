# security Specification (delta)

## MODIFIED Requirements

### Requirement: Hardened static analysis

`.golangci.yml` SHALL enable `gosec`, `bodyclose`, `noctx`,
`sqlclosecheck`, `rowserrcheck`, `errorlint` and `contextcheck` on top
of the standard set. `web/eslint.config.js` SHALL set `vue/no-v-html`
to `error`. A finding SHALL be suppressed only inline, on the
offending line, with a reason in the parsed form `//nolint:<linter> //
<reason>`, or the eslint-disable equivalent with a description (the
linter list ends at the first `//`; a reason written
after a dash or a space is read as linter names and suppresses
nothing). Path-wide or linter-wide excludes for these security linters
SHALL NOT be added, with four recorded rulings that amend this law,
two exclusion rules and two recorded refusals, each carried in
`.golangci.yml` with its comment naming the ruling and the reason: `noctx` and `contextcheck` are
excluded in `_test.go` files (hygiene linters, not security linters: a
test's request without a context ends with the binary); errcheck runs
with golangci v2's `std-error-handling` exclusion preset (the standard
unchecked-error exclusions: `Close`, `Flush`, the print family,
`os.Remove`, `os.Setenv` and their like, in product code as well; the
preset's known cost, an unchecked `Close` on a written resource, is
paid by the code and by gosec's G104, which stays enabled: a `Close`
on a resource that was written SHALL be checked, a `Close` on a
resource that was only read SHALL be deferred or, where a defer is
wrong, closed explicitly, by resource: a rows or statement closed outside a
defer as `_ =` with an inline `//nolint:sqlclosecheck // <reason>`, any
other read-side resource as `_ =` with a comment stating why the error
has no meaning (the linter's finding suppressed only where it stands:
a nolint on a `_ = f.Close()` has no finding behind it and nolintlint
reports the directive as unused), and a bare `Close` statement SHALL
NOT be written); `gosec`, `bodyclose`, `sqlclosecheck`
and `rowserrcheck` stay on test files (a leak in a test hides a real
leak signal); and no gosec exclusion for test files is added before
the uncapped count by rule is read.

#### Scenario: Unjustified suppression

- **WHEN** a change adds `//nolint:gosec` with no reason text
- **THEN** `just lint` fails (golangci `nolintlint` with
  `require-explanation`)

#### Scenario: Raw HTML in a Vue template

- **WHEN** a component adds `v-html` without a justified disable comment
- **THEN** `just web test` fails at the eslint step

#### Scenario: A void suppression

- **WHEN** a change adds `//nolint:gosec` followed by a reason with no
  `//` separator
- **THEN** `just lint` fails naming the file and the line, and the
  suppression is not counted as one

#### Scenario: A product file drops its context

- **WHEN** a file that is not a `_test.go` file makes an HTTP request
  without a context, or a function that is not in a test file drops
  the context it was given
- **THEN** `just lint` reports the `noctx` or `contextcheck` finding
  and fails

#### Scenario: A test file leaks a response body

- **WHEN** a `_test.go` file closes no response body
- **THEN** `just lint` reports the `bodyclose` finding, because the
  resource linters stay on test files

#### Scenario: A bare Close on a written resource

- **WHEN** a change writes a file and then closes it with a bare
  `Close` statement
- **THEN** the finding is counted against the package's gosec key and
  `just lint` fails when the key rises above its baseline (a bare
  `Close` in a package whose key the lane lowered raises nothing: the
  gate reads the key's net, so the diff's grep is the second oracle);
  a checked `Close` on the written file reports nothing

#### Scenario: A bare Close on a read-only rows set

- **WHEN** a change closes a read-only rows set outside a defer with a
  bare `Close` statement
- **THEN** sqlclosecheck reports it and `just lint` fails; a deferred
  `Close` on the read-only rows reports nothing; a `_ =` discard
  outside a defer carries its inline `//nolint:sqlclosecheck` reason
  and reports nothing
