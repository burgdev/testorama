# web-ui-defects Specification

## ADDED Requirements

### Requirement: Toolchain tails never anchor defects

The fingerprint exclusions SHALL drop runner and toolchain tail
frames across the language families (Go, Python, JVM, JS, Rust) so
distinct failures sharing only a runner tail keep distinct defect
identities under every anchor.

#### Scenario: Two Go panics

- **WHEN** two broken results panic through the standard runner
- **THEN** their bottom-anchored windows differ and two defects
  exist
