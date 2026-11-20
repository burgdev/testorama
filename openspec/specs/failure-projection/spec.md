# failure-projection Specification

## Purpose
TBD - created by archiving change add-analytics-foundations. Update Purpose after archive.
## Requirements

### Requirement: message_key frozen at result insert
Every test_results row SHALL carry `message_key` written ONCE at insert —
the hash of status + the first normalized message line, byte-identical to
the triage message tier's key at the default config (pinned by parity
test), frozen like every snapshot column and never recomputed. An empty
message SHALL still hash to its stable synthetic key (empty message lines
participate like the triage tier's do); the grouping read surface SHALL
exclude rows whose message_key is the empty string (legacy/default
guards: no '' bucket may ever group unrelated failures), and the failures
by-reason surface SHALL group by the projection with representative
message, count, since and drill-down — one honest "(no message)" group
for genuinely empty messages, never a synthetic catch-all.

#### Scenario: The grouping never buckets on an empty key
- **WHEN** legacy or hand-written rows carry message_key='' and the
  failures-by-reason census runs
- **THEN** those rows are excluded by the guard — no group forms around
  the empty string

#### Scenario: Byte parity with the triage tier
- **WHEN** a result ingests and the triage consumer later computes its
  message-tier key at the default config
- **THEN** both values are identical (the projection is the same hash,
  stored at insert, not a second formula)


### Requirement: defect_id as the match-time snapshot
`test_results.defect_id` SHALL be the match-time defect snapshot: written
only into an empty prior value, frozen at match time like
cnt_known_fails, re-stamped only on an explicit re-match. The snapshot
alone SHALL NOT mean "known" — known-ness follows the open-defect law
(defect_occurrences OR defect_links to an OPEN defect), so a defect that
closes makes the fail no longer known on every surface that computes it.

#### Scenario: The snapshot never overwrites
- **WHEN** a result already carries defect_id D1 and a later match
  resolves D2
- **THEN** the stored snapshot stays D1 (the guarded update touches only
  empty values)


### Requirement: The AI-verdict ingest contract
Results SHALL accept an optional free-text AI verdict + next-action (one
column, both wire forms accepted — JSON object or bare string, 4KiB bound
at parse, store and pass-through) supplied by external AI runners. The
contract is a format doc plus a plugin example (a transform), NEVER a
runner: Testorama never executes or interprets verdicts.

#### Scenario: The object form no longer quarantines files
- **WHEN** a results file carries aiVerdict as a JSON object
- **THEN** the file ingests normally with the verdict stored, instead of
  being rejected the way a malformed payload would be
