## ADDED Requirements

### Requirement: A pattern edit's re-match reads the edited pattern

A custom pattern's edit SHALL write the edited pattern before its
synchronous narrowing re-matches any occurrence. Every occurrence the
narrowing splits off SHALL re-resolve against the pattern as edited:
its pair, target, mode, auto_merge and active state. That re-resolution SHALL NOT consult the pattern
as it stood before the save. The save's reported
`detached` and `released` counts, and its
`defect.fingerprint_claim.release` audit rows, SHALL describe only
occurrences and claims that stay detached and released once the save
commits. The one exception is a claim another active custom pattern
lawfully reclaims in the same pass. The edited pattern's `match_count`
SHALL NOT be bumped for an occurrence the save split off.

#### Scenario: An edit that splits an occurrence off keeps it split

- **WHEN** a defect's only active replace custom pattern matches two of its occurrences of different shapes, and the editor saves a narrower pair that matches only one of them
- **THEN** the defect counts one occurrence, the split-off shape's claims on the defect are gone from the registry, and the pattern's match count is unchanged

#### Scenario: The save audits only what stays released

- **WHEN** that save commits
- **THEN** every `defect.fingerprint_claim.release` row it wrote names a claim the registry no longer holds for the defect, and their number equals the `released` count in the save's `pattern.update` row
