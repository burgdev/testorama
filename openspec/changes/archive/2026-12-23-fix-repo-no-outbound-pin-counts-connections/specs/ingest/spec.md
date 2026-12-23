# ingest Specification (delta)

## MODIFIED Requirements

### Requirement: SSRF guard on server-side fetches

Server-side imports MUST deny private destinations by default (loopback,
link-local, RFC1918, ULA, IPv6-mapped), MUST re-check the resolved IP
before connecting (DNS rebinding), and MUST follow only same-host
redirects. Credentials MUST be server-held and referenced by name; raw
secret values MUST NOT be accepted in requests. Opt-in via config
explicitly allows private hosts. The deprecated Teredo IPv6 prefix (`2001::/32`) SHALL be refused
outright in `netguard.deny6` (with the Teredo branch removed from
`netguard.embeddedIPv4`, while `AllowPrivate` and `AllowHosts` still
override `deny6`), closing RFC 4380 XOR-obfuscated client IPv4 octets
(`^b[12..15]`), raw trailing octets (`b[12..15]`), and private Teredo
server IPv4 addresses (`b[4..7]`) alike (`fix-codeql-first-sweep`).

#### Scenario: Private destination refused

- **WHEN** a request targets `http://10.0.0.5/report` without the
  allow-private opt-in
- **THEN** the job fails fast with an SSRF-refusal envelope and no
  connection is made

#### Scenario: Cross-host redirect refused

- **WHEN** a public URL redirects to a different host
- **THEN** the fetch stops and the job reports the redirect refusal

#### Scenario: Client-supplied secret rejected

- **WHEN** a request body carries raw credential header values — at any
  nesting depth (maps and arrays; the refusal names the field path)
- **THEN** the API rejects it; only server-held named credentials resolve

#### Scenario: URL-embedded credentials refused

- **WHEN** the request URL carries user info (`user:pass@host`)
- **THEN** the API refuses it with a pointed envelope, no fetch happens,
  and nothing persists (no job row, no event, no audit row) — the HTTP
  client would auto-send user info as Basic auth and the URL persists
  with the job

#### Scenario: Unknown body fields refused

- **WHEN** the request body carries fields outside the remote-import
  schema
- **THEN** the API rejects it with the known-field list instead of
  silently dropping them

#### Scenario: Teredo 2001::/32 destinations refused outright
- **WHEN** `netguard.Guard.CheckIP` evaluates any Teredo `2001::/32`
  address — including RFC 4380 XOR-obfuscated loopback (`80ff:fffe`),
  link-local metadata (`5601:5601`), private Teredo server IPv4
  (`2001:0000:7f00:0001:...`), or raw trailing loopback (`...7f00:0001`)
- **THEN** the guard refuses the destination with `KindPrivateIP`

#### Scenario: A refused destination is never contacted, by connection as by request
- **WHEN** a remote import of a private destination (the loopback fixture, whose listener counts every connection it accepts) is posted through the run-scoped route without the allow-private opt-in
- **THEN** the POST is refused with the SSRF envelope before any job is enqueued, and the listener counts zero connections: a server that dials the destination before refusing it and sends nothing is caught by that count, as one that sends a request is, and a pin that would pass a tree carrying either defect is a defect of the pin
- **AND** a probe in the handler's destination pre-check (`checkImportDestination`) that dials the destination and closes without a request reds the pin naming the connection count, and so does one that sends a request; a count taken on the call that waits for a connection instead of on a connection accepted reds the clean tree and is no cure
