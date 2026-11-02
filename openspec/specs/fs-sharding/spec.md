# fs-sharding Specification

## Purpose
TBD - created by archiving change add-fs-sharding. Update Purpose after archive.
## Requirements
### Requirement: Sharded filesystem blob layout
The filesystem backend SHALL store content-addressed blobs under a 2-hex fanout
(blobs/{hash[:2]}/{hash}), keeping leaf directories bounded, while the S3 backend
stays flat.

#### Scenario: Million-blob store
- **WHEN** a busy installation accumulates millions of blobs
- **THEN** no directory holds more than ~1/256th of them and standard tooling
  (rsync, tar, backup agents) operates without pathological directory scans

