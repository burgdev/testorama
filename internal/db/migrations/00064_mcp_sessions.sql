-- +goose Up
-- 00064_mcp_sessions (openspec add-mcp-session-store, design §3): the
-- hosted MCP endpoint's transport sessions. ONE portable file (the
-- "single portable SQL set" policy — every statement below is SQLite AND
-- Postgres; the up/down cycle test is both engines' proof; Down is a plain
-- DROP of exactly what this file creates, the fresh-schema policy).
--
-- The row is ONE MCP streamable-http session: WRITTEN when a client
-- initializes against any replica (the transport's session-id manager,
-- mcp-go's SessionIdManager seam, answers from this table instead of the
-- library's in-process maps — the one-instance decision add-mcp-remote
-- slice 1 made, superseded: any replica serves a session another minted),
-- DELETED by the client's DELETE /mcp on any replica (no tombstone: an
-- ended id and a never-issued id answer the same 404), and removed when
-- idle past the TTL (thirty minutes: an expired row presented is removed
-- at that read, and the next mint's transaction removes a bounded batch).
--
--   id_hash      — the hex SHA-256 of the session id; the id itself is
--                   never stored (a reader of the table holds no live
--                   handle's preimage, and a holder of a handle still
--                   needs a credential: the mount authenticates every /mcp
--                   request BEFORE the session is read — the session
--                   carries no authority of its own).
--   created_at   — unix ms, the mint.
--   last_seen_at — unix ms, the mint and the touches (at most one per
--                   sixth of the TTL per session): the idle clock.
--
-- NOT NULL is written on the key too: SQLite's non-integer PRIMARY KEY
-- column does not imply it. No CHECK constraint: Postgres prints the
-- failing row in a violation's DETAIL.
--
-- NO tenant column: the table is GLOBAL by ruling (design §6.4). An
-- operator principal (the admin token, auth mode none) has no org, so an
-- org_id NOT NULL column could only lie; the row holds no tenant data and
-- no authority (the tenant resolves per request from the credential, with
-- the standing org stamps); and the org census (DeleteOrg) refuses an
-- org's deletion while any org-stamped row stands — a thirty-minute
-- transport handle must not be that row (the credential's own rows
-- already stand in the census: when they go, the session is dead on its
-- next request). The schema gate's stampExempt list carries this table
-- with that reason; every query carries check-org-scope.sh's
-- "tenancy: global" marker.
--
-- The index serves the sweep's range (last_seen_at <= now − ttl).

CREATE TABLE mcp_sessions (
    id_hash      TEXT NOT NULL PRIMARY KEY,
    created_at   BIGINT NOT NULL,
    last_seen_at BIGINT NOT NULL
);
CREATE INDEX ix_mcp_sessions_last_seen ON mcp_sessions(last_seen_at);

-- +goose Down
DROP TABLE mcp_sessions;
