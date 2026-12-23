# cli Specification (delta)

## ADDED Requirements

### Requirement: Upload retries honour Retry-After and spread with jitter

The CLI's shared upload retry SHALL keep its attempts and its cap, and
SHALL spread its waits with jitter (`backoff x (1 + U[0, 0.5])`); it is
one helper, used by `testo run`, `testo watch` and `testo upload`. An
answer carrying `Retry-After` SHALL raise the wait to at least that many
seconds (capped at 30s). A 429 `storage-slow` on the live agent's batch
SHALL NOT re-send the body: the files return to the head of the
pending queue, the live batch size halves (floor 10), the next flush
waits `max(Retry-After, 1s)`, and one stderr line per run says the
storage is slow (`testorama run: the storage is slow; waiting
<n>s and sending smaller batches`) — in text mode through the lane
that owns the terminal's row (the run wrapper's footer law,
fix-run-wrapper-terminal-and-status: under the engaged footer it takes
the footer row and prints again after the wrapped command exits, and
never lands in a row the command is writing); the `--format json` lane
gains one `throttled` event per 429 carrying `retryAfter` and the new
`batchFiles` (in text mode the event is verbose-class: the sentence is
the narration).

#### Scenario: The client waits the header and halves
- **WHEN** the live agent's batch post answers 429 `storage-slow` with
  `Retry-After: 2` twice, then 200
- **THEN** the bodies are not re-sent, the files return to the pending
  head, each next flush waits at least two seconds, the sizes read 50,
  25, then 12, the line prints exactly once, and the batch lands; the
  header ignored reds the waits, the line per 429 reds the count, no
  halving reds the sizes

#### Scenario: The line never lands in a row the command writes
- **WHEN** `testo run` wraps a command on an interactive terminal, the
  footer is engaged, and a batch answers 429 `storage-slow` while the
  command's cursor stands mid-row
- **THEN** the line takes the footer row, lands in no scrolling row
  while the command runs (the pane's bytes carry it only inside the
  footer's cursor save/restore writes), and prints again after the
  command's end, before the summary; a direct stderr write reds it (the
  line glues onto the command's partial row)

#### Scenario: A 503 re-sends with a jittered wait
- **WHEN** a batch post answers 503 `storage-busy` with
  `Retry-After: 1`
- **THEN** the same body is re-sent after `max(backoff x (1 + U), 1s)`,
  within the six attempts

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
  within two seconds and files arrive faster than fifty at a time
- **THEN** the batch sizes read 50, 50, 100, 100, 200, 200, 400, 400,
  500, 500, 500 (two consecutive fast answers double the size up to
  `--batch-files`, the default ceiling 500); growth without the
  two-fast rule reds the second batch (it reads 100)

#### Scenario: A slow answer resets the growth without shrinking
- **WHEN** a batch answers 2xx after three seconds
- **THEN** the consecutive-fast count resets and the size does not
  shrink

#### Scenario: A 429 halves the live batch size
- **WHEN** a batch answers 429 `storage-slow`
- **THEN** the size halves (50 to 25 to 12, the floor 10), the files
  return to the pending head, and the next flush waits the
  `Retry-After`
