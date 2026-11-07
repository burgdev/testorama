-- Static API-key queries (spec 08). Written for the sqlc pilot: `?`
-- placeholders, portable SQL (SQLite + Postgres); callers wrap the pool in
-- dbqueries.Rebind so Postgres sees $n.

-- name: CreateAPIKey :exec
INSERT INTO api_keys (id, org_id, name, key_hash, prefix, projects, scopes,
                      pinned_api_version, expires_at, created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAPIKey :one
SELECT * FROM api_keys WHERE id = ?;

-- name: ListAPIKeys :many
SELECT * FROM api_keys ORDER BY created_at DESC, id;

-- name: LookupAPIKeyByHash :one
SELECT * FROM api_keys WHERE key_hash = ?;

-- name: RevokeAPIKey :execrows
UPDATE api_keys SET revoked = 1, revoked_at = ?, version = version + 1
WHERE id = ? AND revoked = 0;

-- name: TouchAPIKeyLastUsed :exec
UPDATE api_keys SET last_used_at = ? WHERE id = ?;
