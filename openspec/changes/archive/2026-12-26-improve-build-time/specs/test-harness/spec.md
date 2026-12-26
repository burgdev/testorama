## ADDED Requirements

### Requirement: A test finds the repository from its working directory

A test that reads the repository's own files SHALL find them from its
working directory, which `go test` sets to the package's directory, and
SHALL never derive a path from the file name the compiler recorded
(`runtime.Caller`): under `-trimpath` that name is a module path and no
file. A static test SHALL refuse a new use, since a run without the
flag, CI's among them, cannot see the defect.

#### Scenario: The suite under the flag
- **WHEN** the whole Go suite runs with `-trimpath` in a tree that holds
  a built web bundle
- **THEN** it gives the verdicts it gives without the flag, the
  serverless flavor's closure guard still finding no embedded web file

#### Scenario: A new test asks the compiler where it is
- **WHEN** a test file starts to build a path from `runtime.Caller`
- **THEN** the static test fails naming the file
