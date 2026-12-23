# docs Specification (delta)

## ADDED Requirements

### Requirement: The handbook documents slow storage

The self-hosting handbook SHALL document a slow object storage for
operators and CI authors: the storage page's slow-storage subsection
(the write bound, the timeouts and retries, the 429 `storage-slow`
answer, the three `[storage]` keys and the series to watch); the
troubleshooting page's Ingest table row for `429 storage-slow`; the
monitoring page's new series and one alert on a registered storage
metric (its expression names a registered storage metric); the
configuration page's
keys table carrying the four new keys; and the CLI page's slow-storage
paragraph (`--batch-files` the ceiling, the adaptive sizes,
`--batch-wait` and `--debounce` as the levers for a slow storage, the
once line).

#### Scenario: An operator reads what to do on a slow NAS
- **WHEN** a self-hoster's HDD-backed S3 makes uploads answer 429
  `storage-slow`
- **THEN** the troubleshooting row names the envelope and links the
  storage page's subsection, which names the three settings and the
  metric to watch

#### Scenario: A CI author tunes the live batches
- **WHEN** a CI author reads the CLI page for a slow storage
- **THEN** it names `--batch-files` as the ceiling, `--batch-wait` and
  `--debounce` as the levers, the adaptive sizes and the once line
