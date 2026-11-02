# remote-import

## ADDED Requirements

### Requirement: URL as an upload source

The `testo upload` command MUST accept an HTTP(S) URL as the source. The
client MUST resolve the location shape — single archive (zip/tar.gz),
HTTP directory listing, or published Allure 2 report — classify the
format, transform to results, and upload through the existing batch/tus
lanes.

#### Scenario: Archive URL ingests as raw results

- **WHEN** the URL serves a zip containing `allure-results/*-result.json`
- **THEN** the archive is stream-unzipped, results parse through the
  allure2 lane, and the batch response reports imported/deduped counts

#### Scenario: Published report URL ingests test data

- **WHEN** the URL is an Allure 2 report root (has `data/test-cases/`
  and `widgets/`)
- **THEN** per-test records, attachment bytes, executor, and environment
  properties import as results with attachments
- **AND** history depth beyond the report's aggregates is absent, not
  synthesized

#### Scenario: Unrecognized location fails honestly

- **WHEN** the location matches no registered format and none is forced
- **THEN** the command exits non-zero with a classification error naming
  what was probed

### Requirement: Pluggable import formats

Import formats MUST live in a registry keyed by format ID. Core MUST
register `allure-results` and `allure2-report`. The `--format` flag MUST
bypass sniffing. Additional formats (e.g. internal report styles) MUST be
able to register via the plugin extension point without modifying core.

#### Scenario: Forced format skips sniffing

- **WHEN** `--format allure2-report` is given
- **THEN** sniffing is skipped and the format imports directly

#### Scenario: Custom format via plugin

- **WHEN** a plugin registers an import format with an ID
- **THEN** `--format <id>` resolves to it and its results ingest like any
  other format

### Requirement: Attachment size gate

Imports MUST accept a max-attachment size in human units (b/kb/mb/gb/tb,
IEC 1024); a bare number MUST mean megabytes. Attachments larger than
the cap MUST be skipped and recorded; the import MUST NOT fail on the
gate alone.

#### Scenario: Oversized attachment skips with a record

- **WHEN** `--max-attachment 512kb` and an attachment is 600 KB
- **THEN** the result imports without that attachment
- **AND** the import report lists it under skipped_attachments with name,
  size, and limit

#### Scenario: Bare number is megabytes

- **WHEN** `--max-attachment 10` is given
- **THEN** the cap is 10 MiB

### Requirement: Report snapshot artifact

`--include-report` MUST preserve the fetched location as a zip artifact
on the target testrun, stored in blob storage, subject to retention and
byte quotas, and linked as the run's report snapshot.

#### Scenario: Snapshot attaches to the run

- **WHEN** an import with `--include-report` completes
- **THEN** the testrun exposes a downloadable report-snapshot artifact
  whose bytes round-trip to the original location

### Requirement: Server-side remote import job

`POST /api/v1/projects/{p}/testruns/{ref}/remote-import` MUST run the
same import server-side as a jobs-registry job with SSE progress and an
import report; the `imports:write` scope MUST be required; job execution
MUST be audited.

#### Scenario: API import with progress

- **WHEN** the endpoint is called with a public URL and `include_report`
- **THEN** the job streams import.progress events and finishes with the
  import report counts

### Requirement: SSRF guard on server-side fetches

Server-side imports MUST deny private destinations by default (loopback,
link-local, RFC1918, ULA, IPv6-mapped), MUST re-check the resolved IP
before connecting (DNS rebinding), and MUST follow only same-host
redirects. Credentials MUST be server-held and referenced by name; raw
secret values MUST NOT be accepted in requests. Opt-in via config
explicitly allows private hosts.

#### Scenario: Private destination refused

- **WHEN** a request targets `http://10.0.0.5/report` without the
  allow-private opt-in
- **THEN** the job fails fast with an SSRF-refusal envelope and no
  connection is made

#### Scenario: Cross-host redirect refused

- **WHEN** a public URL redirects to a different host
- **THEN** the fetch stops and the job reports the redirect refusal

#### Scenario: Client-supplied secret rejected

- **WHEN** a request body carries raw credential header values
- **THEN** the API rejects it; only server-held named credentials resolve

### Requirement: Idempotent re-import

Re-importing the same URL MUST re-produce identical result identities;
the existing idempotent upserts MUST dedupe and the import report MUST
state imported/deduped counts.

#### Scenario: Same URL twice

- **WHEN** the same location imports twice
- **THEN** no duplicate results appear and the second report counts them
  as deduped
