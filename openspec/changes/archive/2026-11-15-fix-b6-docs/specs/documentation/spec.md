# documentation Specification

## ADDED Requirements

### Requirement: The quick-start's first command works

The system SHALL provision or document the provisioning of the testo
alias such that the quick-start's first command succeeds on a fresh
install.

#### Scenario: A fresh checkout follows the quick-start

- **WHEN** a new user follows quick-start.md from a clean install
- **THEN** the first hands-on command runs without undefined-command
  errors

### Requirement: The query language reference exists

The documentation SHALL carry a complete RSQL reference covering the
operators, the field kinds, and the literal laws.

#### Scenario: Following a link to the reference

- **WHEN** any page links to the query-language reference
- **THEN** the reference renders with the operator table and the
  per-kind semantics, not a stub
