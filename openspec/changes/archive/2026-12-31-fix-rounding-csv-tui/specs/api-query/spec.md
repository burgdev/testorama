## ADDED Requirements

### Requirement: A CSV's pass rate is rounded down

A CSV export that prints a pass rate SHALL round it down, never to the nearest,
so that it reads 100 only when every test or case it rates passed. The
requirements matrix's `coverage_pct` column (the share of a requirement's cases
that pass) SHALL keep one decimal and round that decimal down, and SHALL stay
empty for a requirement with no cases.

#### Scenario: One case short of 2,000
- **WHEN** the matrix is exported for a requirement with 1,999 of 2,000 cases
  passing
- **THEN** its line's `coverage_pct` reads `99.9`; rounding to the nearest reads
  `100.0` and reds the cell

#### Scenario: Every case passes
- **WHEN** the matrix is exported for a requirement whose cases all pass
- **THEN** its line's `coverage_pct` reads `100.0`
