# server-ops Specification (delta)

## ADDED Requirements

### Requirement: The disk checker is a true nil without a filesystem
The serve wiring SHALL derive the disk-cap pair (the checker the server
takes, the checker the ingest service takes) from the storage backend by
ONE function — the full binary's `Serve` and the serverless flavor's
`serve` alike: both set when the backend is, or wraps, a filesystem;
both NIL otherwise (S3 has no local volume to cap-check; the alarm
stays off). The ingest service's checker is an interface value and
SHALL be a true nil there, never a typed nil pointer: a nil pointer
stored in an interface does not compare equal to nil, so the service's
own `Options.Disk != nil` guard is true for it and the next batch
dereferences it. `(*ops.Checker).CheckDisk` on a nil receiver SHALL
answer no cap — the zero `DiskUsage` and no error — and never panic: a
typed nil that reaches the interface is inert, not fatal.

#### Scenario: The wiring built with S3 storage yields no checker
- **WHEN** the disk-cap pair is derived over an S3 storage backend opened
  from an `s3://` URL the way serve opens it (credentials from the
  environment, path style, the compression wrapper on as it is by
  default)
- **THEN** the ingest service's checker compares equal to nil and the
  server's checker is nil; with the typed pointer restored into the
  interface the service's checker does not compare equal to nil and the
  pin reds

#### Scenario: The wiring built with filesystem storage yields one checker for both
- **WHEN** the disk-cap pair is derived over a filesystem backend
- **THEN** both are set, to the same checker, watching the backend's
  root directory

#### Scenario: A nil checker answers no cap
- **WHEN** `CheckDisk` is called on a nil `*ops.Checker` carried in the
  `ingest.DiskChecker` interface
- **THEN** it answers the zero `DiskUsage` — over no positive cap — and
  no error, without panicking; with the nil guard removed the call
  panics and the pin reds

#### Scenario: Both serves take the pair from the one function
- **WHEN** the full binary's `Serve` and the serverless flavor's `serve`
  assemble their ingest options over any storage backend
- **THEN** each takes both checkers from the one function
  (`ops.WireDisk`), so no `*ops.Checker` local of either serve reaches
  `ingest.Options.Disk`; with the pre-change lines restored at either
  call site the pin reds

### Requirement: The boot banner states the real bind address
The full binary's boot banner SHALL state the address the listener bound
as the listener reports it (`testorama: serving on …`, styled on a
terminal and the same greppable line when piped): a wildcard bind reads
`0.0.0.0:8080` or `[::]:8080`, never a loopback substituted for it,
under the scheme it serves; and the banner SHALL carry `base_url=` with
`TESTORAMA_BASE_URL` when that is set (the field absent when it is
not). The db, storage and auth fields stay as they are. The address is
the first token after `serving on`, so the end-to-end reader of the
banner (`serveBannerURL`) keeps extracting it.

#### Scenario: A wildcard bind with a base URL
- **WHEN** serve binds `0.0.0.0:8080` on a host whose listener reports
  the IPv4 wildcard (a dual-stack host's listener reports `[::]:8080`
  for the same bind, and the line then reads that), with
  `TESTORAMA_BASE_URL` set, over a database URL spelled `postgres://…`
  (the `db=` token is the URL's scheme verbatim, as today), S3 storage
  and `auth=keys`
- **THEN** the piped line reads `testorama: serving on http://0.0.0.0:8080
  (db=postgres storage=s3 auth=keys base_url=https://testo.example)` and
  the styled line carries the same fields in the same order; with the
  loopback substitution restored the line reads `http://127.0.0.1:8080`
  and the pin reds; with the `base_url` field dropped the pin reds

#### Scenario: A loopback bind without a base URL
- **WHEN** serve binds a loopback address (a kernel-picked port included)
  with no `TESTORAMA_BASE_URL`
- **THEN** the line reads `testorama: serving on http://127.0.0.1:<port>
  (db=… storage=… auth=…)` with the port the listener bound and no
  `base_url` token — the shape it had before this change — and the
  end-to-end banner reader still extracts the URL
