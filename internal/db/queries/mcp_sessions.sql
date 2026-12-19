-- MCP session queries (openspec add-mcp-session-store, design 3 and 7).
-- The shape of oidc_flow_states.sql: `?` placeholders, portable SQL (SQLite +
-- Postgres); callers wrap the pool in dbqueries.Rebind so Postgres sees $n,
-- and the mint transaction goes through the private DBTX adapter of the
-- store over the *sql.Tx (never (*Queries).WithTx bare, which wraps the bare
-- transaction without rebinding -- design 3).
--
-- ASCII ONLY in the comments of this file (sqlc v1.30.0 pins its rewrites by
-- BYTE offset over a RUNE-counted parse: one multi-byte character in a
-- comment shifts every SELECT * expansion after it and the output is
-- corrupted SQL). Nor an EMPTY-STRING LITERAL (two single quotes) in a
-- comment line -- nor two apostrophes on one comment line, which tokenize
-- as that literal when the star expansion re-reads the text (found here:
-- the read comment lost two possessives to that lexer). The house em dash
-- is spelled -- on purpose.
--
-- The table is INSTANCE-scoped (global by ruling, design 6.4: an operator
-- principal has no org, the row holds no tenant data and no authority,
-- and the org census must not be refused by a transport handle): it
-- carries no tenant column, so check-org-scope.sh sees no tenant-owned
-- table and would pass these statements without a marker; the marker is
-- the convention of the house and is written on each.

-- name: InsertMCPSession :exec
-- tenancy: global -- the mint: one row per initialize, keyed by the digest of the session id
INSERT INTO mcp_sessions (id_hash, created_at, last_seen_at)
VALUES (?, ?, ?);

-- name: GetMCPSession :one
-- tenancy: global -- the read by digest: the transport Validate, after the mount auth gate
SELECT * FROM mcp_sessions WHERE id_hash = ?;

-- name: TouchMCPSession :execrows
-- tenancy: global -- the last-seen clock, at most once per sixth of the TTL per session
UPDATE mcp_sessions SET last_seen_at = ? WHERE id_hash = ?;

-- name: TerminateMCPSession :execrows
-- tenancy: global -- the client DELETE /mcp: the delete IS the termination, no tombstone
DELETE FROM mcp_sessions WHERE id_hash = ?;

-- name: SweepMCPSessions :execrows
-- tenancy: global -- the batched sweep riding the next mint (retention-class)
DELETE FROM mcp_sessions WHERE id_hash IN (SELECT s.id_hash FROM mcp_sessions AS s WHERE s.last_seen_at <= ? LIMIT ?);
