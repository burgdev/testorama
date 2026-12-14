## ADDED Requirements

### Requirement: A narrowing save audits its released claims after the commit

Every pattern save that narrows SHALL write one
`defect.fingerprint_claim.release` audit row for each registry claim
the narrowing deleted — the deprecated per-defect verb, a custom
pattern's create or edit, a plugin rule's accept and a merge's broaden
alike — with the row's shape unchanged: the acting actor, the target
`defect:<id>`, the released claim's fingerprint and `fpType` as the
before state and the reason as the after state. The rows SHALL be
collected inside the save's transaction and written after its commit,
before the save's own summary row; the summary's released count SHALL
be unchanged. An audit row that fails to write after the commit SHALL
NOT fail or undo the save: the failure SHALL be logged with the action
named and counted as every audit action is, and the rows that failed
are the ones lost.

#### Scenario: One row per released claim, after the commit

- **WHEN** a replace custom's edit splits off an occurrence whose shape carries a claim on the target, and the save's transaction commits
- **THEN** exactly one `defect.fingerprint_claim.release` row exists for that claim, carrying its fingerprint and `fpType`, written when a reader on another connection already sees the committed edit, before the save's summary row

#### Scenario: A failed audit row does not fail the save

- **WHEN** the audit write fails after the save's commit
- **THEN** the save answers success with its rows committed, the failure is logged with the action named, and nothing is rolled back
