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
nothing); a gosec suppression's reason SHALL name its rule and the fact
that makes the finding safe (the input's source, its confinement, the
bound of a conversion, the owner of a file).
Path-wide or linter-wide excludes for these security linters
SHALL NOT be added, with four recorded rulings that amend this law,
two exclusion rules and two recorded refusals, each carried in
`.golangci.yml` with its comment naming the ruling and the reason: `noctx` and `contextcheck` are
excluded in `_test.go` files (hygiene linters, not security linters: a
test's request without a context ends with the binary); a product
file's finding of these two linters SHALL be paid by the context
discipline: work that belongs to a request SHALL receive the request's
context, work that must outlive the request SHALL take
`context.WithoutCancel` of the request's context with a comment naming
what outlives what (the values kept, the cancellation dropped) or, when
it must end at the service's shutdown, the service's root context
where the service has one, and where it has none the line SHALL carry
an inline suppression naming the lifetime and the shutdown gap; a
context a job registry stores for a loop's lifetime SHALL never be
request-derived (the server's root is passed, and the line carries an
inline suppression naming the storage); a shutdown path's fresh context
SHALL stay under an inline suppression naming the reason; and a child
process its owner ends by its own lifecycle, or a goroutine its owner
ends by its own lifecycle (a supervisor its host's Stop closes), SHALL
keep its command or its go statement under an inline suppression naming
that lifecycle (R-LC-4); errcheck runs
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
leak signal); and no gosec exclusion for test files is added (ruled at
the birth's uncapped count by rule: G101, fixture credentials, 7 and
G304, test paths, 106 of the test files' 744 gosec findings, neither
dominant; a test file's gosec finding is paid under the same rulings
as a product file's, its fixture suppressed inline with the fixture
named). An integer conversion of an input from outside the function
(an archive's bytes, a request's size, a token's bytes, a filesystem's
signed counts (a BSD `Bavail`)) SHALL be bounded by a check with a test, and a conversion
bounded by construction SHALL be suppressed with the bound stated.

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
  `Close` statement, or closes a read-only rows set outside a defer
- **THEN** `just lint` reports the gosec G104 finding on the written
  file and fails, where a checked `Close` on the written file reports
  nothing; a deferred Close on the read-only rows reports nothing; an
  explicitly discarded one outside a defer is reported by
  sqlclosecheck and carries its inline reason

#### Scenario: A detached touch keeps the request's values

- **WHEN** a session's last-used touch is detached from the request
  with `context.WithoutCancel` and the client disconnects before the
  write runs
- **THEN** the write lands under a context that carries a value the
  test planted on the request's context, after that context was
  cancelled, and a scratch edit that passes the request's own context
  instead turns the test red

#### Scenario: A shutdown path keeps its fresh context

- **WHEN** the watch agent's signal context is cancelled and its
  flush-and-finish path runs on a fresh context
- **THEN** `just lint` is green for the three call lines because each
  carries a scoped `contextcheck` suppression naming the shutdown, and
  a scratch edit that hands the shutdown the signal's context fails
  the shutdown test

#### Scenario: An unbounded conversion of an archive's size

- **WHEN** an upload's zip entry claims an uncompressed size above the
  signed 64-bit range and the cap is compared through a signed
  conversion
- **THEN** `just lint` reports the gosec G115 finding until the
  comparison is moved into the wider type, and the test that a crafted
  entry is refused is red before the fix and green after it

#### Scenario: A test file's fixture credential

- **WHEN** a test carries a fixture credential for a local test server
- **THEN** `just lint` reports the gosec G101 finding unless the
  fixture is made un-credential-shaped or suppressed inline with the
  fixture named, never through an exclusion of test files
