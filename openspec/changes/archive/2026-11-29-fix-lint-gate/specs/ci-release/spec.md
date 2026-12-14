# ci-release Specification (delta)

## ADDED Requirements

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

### Requirement: The lint baseline is a dated debt list

`scripts/lint-baseline.txt` SHALL be a dated debt list: a header
naming the day of its generation, the sha it was generated at and the
owner changes, then one sorted line per key, `<package directory>
<linter> <count>`, with no key at zero and no key twice.
`scripts/lint-baseline.sh check`, called by both `just lint` and the
committed-tree battery (the battery with the committed file's path
pinned, never a lane's scratch file), SHALL run the linter with JSON
output, group
the findings by key (the package directory and the linter), compare
the counts with the file and fail on any new key or any higher count;
it SHALL also fail when a count fell but the file was not lowered, so
the list stays tight. The comparison SHALL NOT depend on the git
history, because the committed-tree battery lints an archive. A run of
the linter that fails for a reason other than findings SHALL fail the
script, never be compared. `scripts/lint-baseline.sh write` SHALL be
run by the master alone, at landing, and SHALL refuse a new key or a
higher count: it lowers counts and drops keys only, and with no file
present it writes the born baseline. A lane SHALL NOT edit the file.
The script SHALL fail, never pass, when a tool it needs is absent. The
list SHALL be emptied by the debt changes `fix-lint-mechanical`,
`fix-lint-resources`, `fix-lint-context` and `fix-lint-gosec`, each
driving its zones' keys to zero; the last SHALL delete the script and
the file and return `just lint` to the plain run.

#### Scenario: A count rises by one
- **WHEN** the linter reports one more finding in a key than the file
  records
- **THEN** `just lint` fails naming the key, the recorded count and
  the counted one

#### Scenario: A count falls without the file being lowered
- **WHEN** a fix removes a finding of a key and the committed file
  still records the old count
- **THEN** `just lint` fails naming the key and its stale count, so
  the master lowers the file at landing

#### Scenario: The baseline is regenerated upward
- **WHEN** the master runs `scripts/lint-baseline.sh write` at landing
  on a tree where a count rose or a key is new
- **THEN** the script refuses and writes nothing

#### Scenario: The committed tree carries a new finding
- **WHEN** the master's battery runs on a commit that added a finding
  in a new key
- **THEN** the battery stops at its lint leg, naming the key, before
  any test runs

#### Scenario: The linter itself fails
- **WHEN** golangci-lint exits with a code other than 0 or 1 (a
  timeout, a typecheck failure, a refused configuration)
- **THEN** the script fails with that code and compares nothing

#### Scenario: The last key is paid
- **WHEN** the last debt change leaves the file with no key
- **THEN** that change deletes the script and the file, `just lint`
  runs the plain `golangci-lint run ./...`, and any finding is red
  again with no baseline in between
