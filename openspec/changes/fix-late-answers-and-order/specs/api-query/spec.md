## ADDED Requirements

### Requirement: A case's history lists a run's attempts newest first
The case-history listing (GET /projects/{p}/testcases/{c}/results) SHALL
order a run's attempts by the attempt's own time, never by its id: when
the order names no `seq`, the attempt's start time and its sequence (the
run's ingest order), whichever the order named neither, SHALL follow the
named keys in the last named key's direction, and the id SHALL decide only
a tie that remains. When no order is named the default SHALL be
`created:desc`: the newest testrun first and, within it, the newest attempt
first. A caller that names `seq` SHALL keep its order. The keyset cursor's
fingerprint SHALL name every key of the order, so a cursor minted for
another order is refused.

#### Scenario: Two attempts whose ids sort against their order
- **WHEN** a testrun holds two attempts of a case whose result ids sort in
  the inverse of their ingest order, and the history is read with no
  order and with `order=created:desc`
- **THEN** the first row is the later attempt's, for both reads; the id's
  order deciding the tie reds the cell

#### Scenario: The walk under the new keys
- **WHEN** the history is read one row at a time through `after` cursors
- **THEN** every row is visited once, in the order above, and a cursor
  minted for another order is refused as such

#### Scenario: A caller names the sequence
- **WHEN** the history is read with `order=created:desc&order=seq:asc`
- **THEN** the older attempt stands first within each testrun, as asked
