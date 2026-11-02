# cli-restructure Specification

## Purpose
TBD - created by archiving change add-cli-restructure. Update Purpose after archive.
## Requirements
### Requirement: Verb-grouped CLI with two-level help
The CLI SHALL organize commands into verb groups (get/set/triage) and an admin
group with 12 top-level commands, keep prior flat spellings as hidden aliases,
provide overview help at the root and full per-group detail via -h, and accept
POSIX long flags with curated short forms on every command.

#### Scenario: Group detail help
- **WHEN** a user runs `testo admin -h`
- **THEN** every admin subcommand is listed with its flags and a real example,
  while the root help shows only a one-line overview of the admin group

#### Scenario: Old spellings still work
- **WHEN** a script runs `testo testruns --json` or `testorama migrate`
- **THEN** both execute exactly as before (hidden aliases), but --help no
  longer advertises them

#### Scenario: Short and long flags
- **WHEN** a user runs `testo get test run l04b9e78 -r` or `--results`
- **THEN** both parse identically, and the group help documents `-r, --results`

