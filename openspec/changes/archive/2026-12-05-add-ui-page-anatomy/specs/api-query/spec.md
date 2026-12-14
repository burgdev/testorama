# api-query Specification (delta)

## ADDED Requirements

### Requirement: The defect filter accepts a title text field

`GET /projects/{p}/defects?filter=` SHALL resolve a `title` field in
the defect grammar (`defectFields` in `internal/query/fields.go`) as a
text field of a new `kText` kind, compiled in
`internal/query/compile.go`: `~=` only, one term, `defects.title LIKE ?
ESCAPE '\'` with the existing `escapeLike`, because no plain-column
contains arm exists today (a `kString` field has no `~=` case and
answers 400). `title~=word` SHALL match the defects whose title contains
`word` through the same predicate `?q=word` applies today in
`internal/triage/defects.go` (`title LIKE ?`, the term between two
percent signs: case-insensitive on SQLite, case-sensitive on Postgres,
per dialect, exactly as `?q=` is; never `ILIKE`, which would diverge
from `?q=`). The term's own `%` and `_` SHALL be literal under the
filter (escaped, as every `~=` term is) where `?q=` reads them as
wildcards; the two SHALL agree on every plain word. The registry SHALL
stay closed (an unknown key still answers 400), `title` with any
operator but `~=` SHALL answer 400, no handler shall change, and `?q=`
SHALL keep its behaviour.

#### Scenario: A title term narrows like the search

- **WHEN** the registry is read with `filter=title~=card` and again
  with `q=card`
- **THEN** both responses list the same defect ids in the same order
  (the two SERVER reads of the defect feed: the suggestion and the
  mute rows are the client's pass, the web-ui-defects delta's scenario
  "Bare words keep the suggestions and the mutes")

#### Scenario: A title term composes with the structured terms

- **WHEN** the registry is read with
  `filter=title~=card,status==known`
- **THEN** only the known defects whose title contains "card" are
  listed

#### Scenario: The registry stays closed

- **WHEN** the registry is read with `filter=tittle~=card` (a near-miss
  key: one letter added), or with `filter=title==card` (the one
  operator the text field lacks)
- **THEN** the API answers 400 naming the key or the operator, as before
