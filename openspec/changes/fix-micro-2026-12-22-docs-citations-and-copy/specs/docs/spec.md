# docs Specification (delta)

## ADDED Requirements

### Requirement: `DEVELOPMENT.md` writes the law's words
`DEVELOPMENT.md` SHALL write the law's vocabulary in its prose:
`testrun` and `testcase` as one word (AGENTS.md law 1), never the noun
split in two. The vocabulary gate reads the other word alone, so the
pin is a grep over the file: the two-word noun answers nothing. A verb
is not the noun: a sentence whose subject is a test and whose verb is
"runs" stays. The reader-facing docs site, which writes the noun both
ways today, is outside this requirement.

#### Scenario: The demo suite's sentence names a finished run
- **WHEN** a reader opens `DEVELOPMENT.md`'s "Run the demo suite"
  section
- **THEN** `just demo all` is described as taking a clean clone to a
  finished, queryable testrun, and the two-word noun is found nowhere
  in the file
