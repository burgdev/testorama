# storage Specification (delta)

## ADDED Requirements

### Requirement: The look for cold rows answers from the cold indexes
The look for any cold blob or pack row SHALL answer from the two partial
indexes on the cold rows, on SQLite and on Postgres, however often it has
run on one connection. On Postgres a bound place value does not meet this
in a generic plan, so the statement names the place as a constant.

#### Scenario: A repeated look on Postgres reads no hot row
- **WHEN** Postgres plans the look's statement generically
- **THEN** both arms scan the partial index on the cold rows

#### Scenario: One cold row in either table
- **WHEN** one blob row, or one pack row, says cold
- **THEN** the look answers yes, and with hot rows alone it answers no
