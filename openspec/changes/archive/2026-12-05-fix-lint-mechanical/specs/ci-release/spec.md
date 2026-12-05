# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: The lint gate is honest

The `lint` recipe SHALL run golangci-lint when the linter is installed
and SHALL run `go vet ./...` only when it is not, printing that the
reduced leg ran; a lint failure SHALL fail the recipe and SHALL never
reach the fallback. `.golangci.yml` SHALL set `max-issues-per-linter`
and `max-same-issues` to 0 and `uniq-by-line` to false, so that every
finding is counted, two on one line included. The lint
SHALL refuse, before the linter runs, a `//nolint` directive whose
linter list carries anything but linter names, commas and the blanks
around them (a reason
written without the `//` separator is read as linter names, so the
suppression is void), naming the file and the line; a comment or a
string that quotes the bad form is resolved by rewording, never by
weakening the refusal. The comment in
`.golangci.yml` SHALL teach the parsed form only. The lint SHALL run
under the default build tags, so a finding that is false under a build
flavor the `justfile` builds (the thin client's `nostyle`, the server
flavor's `srv nostyle`) because a file behind that tag reaches the
symbol SHALL be moved into the file behind that tag where its whole
use is there, so the finding never arises under either tag set, and
ELSE suppressed inline, on the reported line, naming the flavor and the
file that reaches the symbol; either way proven by building that
flavor; such a symbol SHALL NOT be deleted and no path-wide exclude
SHALL be added for it.

#### Scenario: A finding is planted

- **WHEN** a scratch file carries a finding in a package and linter
  the baseline does not cover
- **THEN** `just lint` fails naming the package, the linter and the
  finding, where before this change the leg was green

#### Scenario: The linter is not installed

- **WHEN** `just lint` runs on a machine without `golangci-lint`
- **THEN** the recipe runs `go vet ./...` and prints that the reduced
  leg ran

#### Scenario: A void directive

- **WHEN** a Go file carries `//nolint:noctx` followed by a reason
  with no `//` separator
- **THEN** `just lint` fails naming the file and the line, before the
  linter runs

#### Scenario: A product file drops its context

- **WHEN** a file that is not a `_test.go` file makes an HTTP request
  without a context
- **THEN** `just lint` reports the `noctx` finding and fails, even
  though test files are excluded from that linter

#### Scenario: A symbol reached only under a build flavor

- **WHEN** the `unused` linter reports a symbol that a file behind the
  `nostyle` build tag constructs, and the thin client links it
- **THEN** the family moves into the file behind the tag and no
  directive is written, `just build`, `just build thin` and `just build
  srv` build, and a scratch deletion of the symbol fails `just build
  thin`
