-- OIDC sign-in state queries (openspec add-oidc-state-store, design 2
-- and 3). The shape of keys.sql: `?` placeholders, portable SQL (SQLite +
-- Postgres); callers wrap the pool in dbqueries.Rebind so Postgres sees
-- $n, and the store's own transaction goes through its private DBTX
-- adapter over the *sql.Tx (never (*Queries).WithTx bare, which wraps the
-- bare transaction without rebinding -- design 3).
--
-- ASCII ONLY in this file's comments (sqlc v1.30.0 pins its rewrites by
-- BYTE offset over a RUNE-counted parse: one multi-byte character in a
-- comment shifts every SELECT * expansion after it and the output is
-- corrupted SQL). Nor an EMPTY-STRING LITERAL (two single quotes) in a
-- comment line. The house em dash is spelled -- here on purpose.
--
-- The table is INSTANCE-scoped (a flow is born before any principal
-- exists): it carries no tenant column, so check-org-scope.sh sees no
-- tenant-owned table and would pass these statements without a marker;
-- the marker is the house's convention and is written on each.

-- name: InsertOIDCFlowState :exec
-- tenancy: global -- a sign-in flow predates any principal: no tenant column exists
INSERT INTO oidc_flow_states (state_hash, issuer, redirect_uri, verifier, next_path, client_ip, created_at, expires_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetOIDCFlowState :one
-- tenancy: global -- the callback's read by the state's digest: the AUTH path
SELECT * FROM oidc_flow_states WHERE state_hash = ?;

-- name: TakeOIDCFlowState :execrows
-- tenancy: global -- the delete IS the claim: exactly one caller affects the row
DELETE FROM oidc_flow_states WHERE state_hash = ?;

-- name: SweepOIDCFlowStates :execrows
-- tenancy: global -- the sweep rides the next sign-in start (retention-class)
DELETE FROM oidc_flow_states WHERE expires_at <= ?;

-- name: CountLiveOIDCFlowStatesForIP :one
-- tenancy: global -- the per-IP concurrency cap, counted across replicas
SELECT COUNT(*) FROM oidc_flow_states WHERE client_ip = ? AND expires_at > ?;

-- name: CountLiveOIDCFlowStates :one
-- tenancy: global -- the global cap, counted across replicas
SELECT COUNT(*) FROM oidc_flow_states WHERE expires_at > ?;
