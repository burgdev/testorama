## ADDED Requirements

### Requirement: POSIX-style CLI flags
Every testorama/testo command SHALL accept long flags in `--name` and
`--name=value` form plus curated short flags, with usage text showing both,
while `--` argument termination and existing exit codes remain unchanged.

#### Scenario: Short and long forms
- **WHEN** a user runs `testo testruns -p demo` or `testo testruns --project demo`
- **THEN** both parse identically, and `--help` documents `-p, --project <name>`
