## ADDED Requirements

### Requirement: Case history answers the purged state
The case-history listing (GET /projects/{p}/testcases/{c}/results)
SHALL answer the explicit purged state — the state name is `purged` —
when the case's every attempt was removed by retention: the 200
listing carries page.state = "purged" alongside the honest zero, never
a silently-empty page and never a 404 (the case row survives its runs
unless the case itself was purge-deleted). View-shaped emptiness SHALL
NOT claim the state: a surviving (even hidden) carrier run keeps the
state silent — hidden is not purged — and a filter-shaped empty is the
filter's answer.

#### Scenario: every attempt died with its runs
- **WHEN** a case's runs were purged by the retention sweep (or the result-row ladder
  emptied it of carriers) and the history is read
- **THEN** the listing answers 200 with page.state "purged" over the empty page, proving
  attempts existed via the case's aggregate row

#### Scenario: hidden is not purged
- **WHEN** the case's only surviving carrier run is hidden and the visible history is empty
- **THEN** the listing answers the ordinary empty page (no state), and ?show=hidden
  restores the attempt with no state either
