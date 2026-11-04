# Query API — spec delta (openspec add-settings-ux)

## ADDED Requirements

### Requirement: Case-history rows carry their labels

Every item of a case's result history
(`GET /projects/{p}/testcases/{case}/results`) SHALL carry the
entry's label pairs as `labels: [{name, value}]` (name = the label
kind), deterministically ordered by (name, value) — the same shape the
result document carries, so kind-based badge display (the
user-scoped badge selection) renders without a second fetch. Entries
without labels SHALL carry an empty array, never null. The pairs add
no new surface: the rows they attach to already passed the caller's
visibility boundary.

#### Scenario: The wire shape is pinned

- **WHEN** a case's history lists one entry uploaded with labels `platform=Elara900` and `requirement=REQ-1` beside a label-free retry
- **THEN** the labeled entry carries exactly those two pairs (kind-ordered) and the label-free entry carries `[]`
