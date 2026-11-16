## ADDED Requirements

### Requirement: The response cap scales with the batch the client posted
The shared API client's bounded-read guarantee (an explicit error on
oversized responses, never silent truncation) SHALL hold, but the cap
SHALL be per-client configurable, and the CLI upload lanes SHALL size it
to the batch they just posted: a batch POST ack carries one per-file
outcome per uploaded file, so the cap for that call is the default plus a
per-file budget. A committed batch must never report upload failure
because its own ack exceeded a fixed 4 MiB default — the false failure
that made CI go red on landed data and triggered full re-POSTs (the
upload_files shadow-row multiplier).

#### Scenario: A 56k-file batch ack reads through
- **WHEN** the CLI posts a 56,250-file batch and the server answers 200
  with ~56k per-file outcomes (~10 MiB)
- **THEN** the client reads the ack in full (cap sized to the batch),
  the upload exits 0, and the retry loop never re-POSTs the committed
  batch

#### Scenario: The bounded-read guarantee survives
- **WHEN** any response exceeds the client's configured cap
- **THEN** the read fails with the explicit cap error naming the limit
  — never silently truncated bytes
