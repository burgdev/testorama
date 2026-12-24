# api-query Specification (delta)

## ADDED Requirements

### Requirement: The pinned state rides the run row
The testruns list and detail rows SHALL carry `pinned` on every read (true
when the run is pinned, false otherwise — the hidden state's own law:
populated always, omitted never), through the one scan seam every run read
flows through, so the report's control and tag and the runs list's badge read
the state from the rows they already fetch with zero client-side heuristics
and zero extra requests. The grouped rows SHALL carry no pinned field (a
group's pinned membership is not a statistic).

#### Scenario: A pinned run answers pinned on both reads
- **WHEN** a run is pinned and the runs list and the run detail are read
- **THEN** both rows answer `pinned: true` and an unpinned run answers `pinned: false`, never omitted; a scan that drops the field reds both reads

#### Scenario: The state rides hidden rows too
- **WHEN** a hidden run is pinned and the maintainer's show-hidden read is taken
- **THEN** the row answers `pinned: true` with its hidden state intact — the pin never changed the visibility, and the row carries both states independently
