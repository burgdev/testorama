# mcp Specification (delta)

## MODIFIED Requirements

### Requirement: The hosted MCP endpoint's sessions live in the database
The hosted `/mcp` endpoint's transport sessions SHALL live in the database (the table `mcp_sessions`), one row per session, keyed by the SHA-256 digest of the session id: the id itself SHALL NOT be stored, and the row SHALL hold nothing but that digest, the created time and the last-seen time — no credential, no principal, no scope, no tenant. A session carries no authority of its own: every `/mcp` request is authenticated by the mount from its own credential BEFORE the session is read, and every tool call runs as that credential, so a session presented with another credential acts as that credential and nothing more. The session id SHALL be `mcp-session-` followed by 32 bytes of cryptographic randomness (base64url, 256 bits), minted by the store; only the initialize writes a row: a `GET /mcp` carrying no session id mints nothing; an id of any other shape SHALL be refused before any read. A replica SHALL honour a session another replica minted, and no replica SHALL keep a session in memory as a fallback: a transport built without the store SHALL refuse every session rather than validate from memory.

A session SHALL end by the client's `DELETE /mcp`, which deletes its row from any replica, so the ended id is refused with 404 on every replica — indistinguishable from an id that was never issued, since no tombstone is kept. A session SHALL end by idleness too: one unused for the idle TTL (thirty minutes, compiled — the same TTL on which each replica sweeps its own transport memory) SHALL be refused with 404 and its row removed when next presented, whether or not a sweep has run since. Its last-seen time SHALL advance at most once per sixth of the TTL per session, through a detached best-effort write — one indexed read is all a message costs otherwise. Expired rows SHALL be removed by the next session mint, in the same write and in bounded batches; no periodic job exists for them. The store SHALL run behind the transport's session-id seam (mcp-go's `SessionIdManager`, chosen per request by its resolver): a request-bound mint, read or termination touches the database, while the transport's own memory sweep — which asks with no request — SHALL delete no row, so a replica never ends a session that is live on another. The store's failures SHALL fail closed and be logged: a failed mint issues no session id (the transport's session-less answer, an error in the log), a failed read refuses the session, a failed termination is a 500; the session id value SHALL never reach the logs.

#### Scenario: A session minted on one replica is served on another
- **WHEN** a client initializes against one replica and sends its next message, carrying the issued session id, to another replica over the same database
- **THEN** the second replica serves it — the tool list, a tool call under the presenting credential, an open listening stream — without re-initializing, and no replica holds the session in memory as the authority for that answer

#### Scenario: A terminated session is refused on every replica
- **WHEN** a client sends `DELETE /mcp` for its session to one replica and then presents that session id to any replica
- **THEN** the delete answers 2xx, the row is gone, and every later message with that id is refused with 404 — the same 404 as an id that was never issued

#### Scenario: An expired session is refused and removed
- **WHEN** a session idle for longer than the TTL is presented to any replica
- **THEN** it is refused with 404 and its row is removed by that presentation (a detached best-effort delete), whether or not a mint has swept since; a session kept in use is not expired, its last-seen time having advanced at most once per sixth of the TTL

#### Scenario: The row is a digest and two timestamps
- **WHEN** a session has been minted and the table is read with plain SQL
- **THEN** the row's key is the 64-hex SHA-256 of the session id the client carries, never the id; the row has exactly the three columns (the digest, the created time, the last-seen time); and a thousand mints issue a thousand distinct ids, each `mcp-session-` plus 43 base64url characters

#### Scenario: The gate order holds
- **WHEN** a request reaches `/mcp` without a valid credential, or from a drained pre-auth bucket, carrying a well-formed session id
- **THEN** the auth middleware's own response (401, 400, 429) is replayed as before and the session store is never read; the limiter's verdict precedes the session read likewise

#### Scenario: A replica's own memory sweep ends no live session
- **WHEN** a session was minted on one replica, that replica has not seen it for longer than the TTL, and the session is in use on another replica
- **THEN** the first replica's transport sweep frees its own memory for the session and the session still validates on the other replica: the sweep asks the store with no request and deletes nothing

#### Scenario: The sweep rides the next mint
- **WHEN** rows of sessions nobody presented again are past the TTL and a client initializes on any replica
- **THEN** that mint's one write removes a bounded batch of them before it adds its own; the table never grows with a deployment's mints, and no periodic job exists for it

#### Scenario: A store failure fails closed
- **WHEN** the database refuses the store's write at a mint, its read at a message, or its delete at a termination
- **THEN** the mint issues no session id (the transport answers without one and the next message is refused 400), the message is refused 404, the termination is a 500 with the row kept for a retry; each failure is logged at error level and no session is honoured from memory

#### Scenario: The session id never reaches the logs
- **WHEN** a session is minted, served, terminated, expired, swept by a replica's own transport sweep or the store fails
- **THEN** no log line carries the session id value — its digest may appear — and the boot line names the session store as the database

#### Scenario: The standing hosted-endpoint pins hold
- **WHEN** the hosted endpoint's standing pins run — the handshake and tool list, the caller's scopes enforced per call, revocation immediate, the per-session and pre-auth rate buckets and their order, the session-header pin, the cookie and bearer lanes
- **THEN** each is green unchanged: the store moves where a session id validates and changes no answer, scope or order

#### Scenario: A detached write survives the request's cancellation
- **WHEN** a validate schedules a detached write (a touch past a sixth of
  the TTL, or an expired row's delete) on a request context, the single
  writer is held so the write cannot complete inside the request's
  lifetime, the request's context is cancelled right after the call, and
  the writer is then released
- **THEN** the write still lands on the store's own background context —
  the row's last-seen advances, the expired row is removed: a detached
  write runs on a context the request cannot cancel; with the request's
  context threaded into the detached write the write resumes only after
  the release, fails on the cancelled context and the row is left
  unadvanced (red at both writes, deterministically — the held writer
  leaves no race window), while every standing detached-write pin stays
  green under the same threading — which is why the pin exists; a source
  read holds the shape beside it: no function literal a validate hands
  to the store's detach names the request's context variable, so the
  threading restored reds that read too, naming the literal; the
  construction that makes the request's context unreachable by type —
  the detach accepting a function that takes no context, the two writes
  built by methods of the digest alone — is ruled in the change and
  lands when product code moves, the source read updated with it in the
  same change
  (`fix-test-mechanics-batch-10`, `internal/mcp`,
  `TestMCPSessionStoreDetachedWritesCarryNoRequestValues`)
