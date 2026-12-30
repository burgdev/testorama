## ADDED Requirements

### Requirement: A fixture credential is built at run time

A journey SHALL build a fake credential it answers with at run time from
plain parts, and SHALL NOT write it whole as a literal: the secret scan reads
a key-shaped literal as a leak, whatever file holds it.

#### Scenario: The minted token the reveal dialog shows
- **WHEN** a cell stages the server's answer to a token being minted and the
  secret scan reads the tree with its committed configuration
- **THEN** the cell's reveal dialog shows the built token and the scan reports
  nothing in the journey's files
