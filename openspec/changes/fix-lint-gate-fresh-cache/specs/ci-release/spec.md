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
`.golangci.yml` SHALL teach the parsed form only.

The reading SHALL come from a fresh, private linter cache: the script
SHALL point `GOLANGCI_LINT_CACHE` at a directory it creates empty for
that one run and removes afterwards, so that the same tree reads the
same count on every machine, a warm cache included. A count read from
a reused cache is not evidence.

#### Scenario: A warm cache under-counts
- **WHEN** the same tree is read twice, first through the day's warm
  linter cache, then through a fresh private one
- **THEN** the fresh reading counts every finding the warm one did and
  the interprocedural ones it had hidden (`contextcheck` in
  `internal/server` and `internal/triage` at the born reading), and
  `just lint` uses the fresh reading alone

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
