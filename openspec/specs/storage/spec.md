# storage Specification

## Purpose
TBD - created by archiving change add-core-data-plane. Update Purpose after archive.
## Requirements
### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{test run}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated put-if-absent.

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw files exist under the test run prefix and identical attachments share one blob

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing).

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk

### Requirement: Blobs-ledger refcount exactness

The blobs ledger's refcount for an (org, hash) SHALL equal the number
of live run_artifact (and attachment) ref rows naming that hash —
exact on every write path, so a zero-ref blob is GC-able and a live
blob is never reaped. A re-write of identical bytes never moves the
count. A hash-state change of a ref row reconciles BOTH sides: a new
or changed hash takes its +1, and a superseded hash hands its ref
back (floor at zero). A real-hash → PENDING rewrite (hash='',
bytes not in the same batch) is a supersede like any other — PENDING
is 'unknown bytes', not 'no bytes' — so the previous real hash's ref
comes back at rewrite time; the post-commit resolve (registry or
later batch) then bumps whatever hash it heals to, returning the
count to exact.

#### Scenario: Changed bytes replace
- **WHEN** an attachment row's bytes are replaced by different bytes
- **THEN** the new hash's refcount is +1 and the superseded hash's
  refcount returns to its prior value (the row no longer references
  it)

#### Scenario: PENDING rewrite over-hold (the fixed leak)
- **WHEN** a resolved attachment row is rewritten PENDING by a
  re-uploaded globals file whose attachment bytes are not in the same
  batch
- **THEN** the previous hash's refcount drops by one at the rewrite
  (the row references it no longer), and when the post-commit resolve
  heals the row the count returns to exactly one ref per live row —
  never one extra

#### Scenario: Identical bytes re-write
- **WHEN** the same attachment bytes are re-POSTed or re-declared
- **THEN** the refcount does not move (the replace path must not
  bump)

### Requirement: S3 credentials resolve from env keys by default; the ambient chain is explicit opt-in

The s3 backend SHALL construct its client directly from static env
credentials — `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY` (plus
`AWS_SESSION_TOKEN` when present) — with the region resolved in order
`?region=` on the storage URL, then `AWS_REGION`, then
`AWS_DEFAULT_REGION`. The AWS SDK's ambient discovery chain (shared
config/credentials files, IMDS instance profiles, web identity, ECS
container credentials, SDK env endpoint/CA discovery) SHALL be available
only behind `?ambient=1` on the storage URL, and SHALL NOT be linked
into the serverless flavor's dependency closure (openspec
reduce-srv-binary: the chain is ~2.4 MB of the flavor's binary).

#### Scenario: Env-key deployment boots unchanged

- **WHEN** the storage URL is `s3://bucket/prefix?region=eu-west-1` and
  `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` are set in the process env
- **THEN** the backend opens with those credentials and that region, and
  every operation (put/get/head/delete/list, multipart above 8 MB)
  behaves as before

#### Scenario: Missing credentials fail closed at open, never silently

- **WHEN** the default lane finds no env keys (or no region from any of
  the three sources)
- **THEN** `storage.Open` returns an error at boot naming the fixes —
  the env keys (and `?region=`/`AWS_REGION` for region), or
  `?ambient=1` for the full chain — and the server never starts into a
  state that would 403 on first write

#### Scenario: Ambient chain is opt-in and flavor-honest

- **WHEN** the storage URL carries `ambient=1`
- **THEN** the full SDK chain resolves credentials exactly as the
  pre-change default did (shared files, IMDS, container creds included),
  provided the build carries the chain (the full `testorama` binary);
  a build without it (the serverless flavor) refuses at open with an
  error naming env keys as the supported path — the chain is not
  silently half-present

#### Scenario: The serverless flavor's closure stays free of the chain

- **WHEN** the srv flavor is built or its closure guard runs
- **THEN** none of `aws-sdk-go-v2/config`, `feature/ec2/imds`,
  `service/sts`, `service/sso`, `service/ssooidc`, `service/signin`
  appears in the dependency closure (pinned by srv_test.go's closure
  guard and the justfile `_build-srv` dep gate)

