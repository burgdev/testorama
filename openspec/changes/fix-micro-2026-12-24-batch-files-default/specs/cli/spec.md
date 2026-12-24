# cli Specification (delta)

## MODIFIED Requirements

### Requirement: Live agent
`testorama watch` SHALL watch a results directory and upload files as they appear
(debounced, batched, idempotent), heartbeat while watching, and explicitly finish the
test run at exit.

#### Scenario: Live run through agent
- **WHEN** a test run writes results while the agent watches
- **THEN** the test run updates live in testorama and finishes cleanly when the run ends

#### Scenario: The live batch size grows while the server answers fast
- **WHEN** `testo run` flushes batches against a server answering each
  within two seconds, files arrive faster than fifty at a time, and
  `--batch-files` is passed as 500
- **THEN** the batch sizes read 50, 50, 100, 100, 200, 200, 400, 400,
  500, 500, 500 (two consecutive fast answers double the size up to
  `--batch-files`, the ceiling, which equals the flag's value); growth
  without the two-fast rule reds the second batch (it reads 100)

#### Scenario: The default ceiling holds the live batch size at 50
- **WHEN** `testo run` or `testo watch` runs without `--batch-files`
- **THEN** the flag defaults to 50, the help names that default, the
  ceiling equals it and every batch reads 50 files; a default of 500
  reds the help and the batch sizes, and a ceiling that ignores the
  flag reds the sizes at the default and when a value is passed

#### Scenario: A slow answer resets the growth without shrinking
- **WHEN** a batch answers 2xx after three seconds
- **THEN** the consecutive-fast count resets and the size does not
  shrink

#### Scenario: A 429 halves the live batch size
- **WHEN** a batch answers 429 `storage-slow`
- **THEN** the size halves (50 to 25 to 12, the floor 10), the files
  return to the pending head, and the next flush waits the
  `Retry-After`
