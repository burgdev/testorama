-- Static API-key queries (spec 08). Written for the sqlc pilot: `?`
-- placeholders, portable SQL (SQLite + Postgres); callers wrap the pool in
-- dbqueries.Rebind so Postgres sees $n.

-- name: CreateAPIKey :exec
INSERT INTO api_keys (id, org_id, name, key_hash, prefix, projects, scopes,
                      pinned_api_version, expires_at, created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetAPIKey :one
-- tenancy: global -- admin-surface key inspection (the operator token
-- plane resolves keys cross-org by design; org isolation for the API
-- surface is enforced at the auth middleware, not this lookup)
SELECT * FROM api_keys WHERE id = ?;

-- name: ListAPIKeys :many
-- tenancy: global -- the operator's key inventory spans orgs (admin
-- surface, instance-plane only)
SELECT * FROM api_keys ORDER BY created_at DESC, id;

-- name: LookupAPIKeyByHash :one
-- tenancy: global -- the AUTH hot path: keys authenticate by keyed
-- hash (an unguessable capability lookup); the org stamp rides the
-- resolved principal afterwards, never this lookup
SELECT * FROM api_keys WHERE key_hash = ?;

-- name: RevokeAPIKey :execrows
-- tenancy: global -- revocation is terminal and instance-plane (an
-- admin-side kill switch; callers pre-check ownership)
UPDATE api_keys SET revoked = 1, revoked_at = ?, version = version + 1
WHERE id = ? AND revoked = 0;

-- name: TouchAPIKeyLastUsed :exec
-- tenancy: global -- usage telemetry on the auth hot path (same
-- capability-lookup class as LookupAPIKeyByHash)
UPDATE api_keys SET last_used_at = ? WHERE id = ?;
