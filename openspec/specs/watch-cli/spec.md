# watch-cli Specification

## Purpose
TBD - created by archiving change add-agent-publishing. Update Purpose after archive.
## Requirements

### Requirement: Live agent
`testorama watch` SHALL watch a results directory and upload files as they appear
(debounced, batched, idempotent), heartbeat while watching, and explicitly finish the
test run at exit.

#### Scenario: Live run through agent
- **WHEN** a test run writes results while the agent watches
- **THEN** the test run updates live in testorama and finishes cleanly when the run ends


### Requirement: Shared-volume watcher
The server SHALL support watcher-mode directories mapped to (project, external_ref),
tolerating network-mount quirks via polling fallback and settle delays.

#### Scenario: NFS-mounted results
- **WHEN** results appear on an NFS-mounted watch dir
- **THEN** files ingest after settle without half-written parse failures (quarantine otherwise)
