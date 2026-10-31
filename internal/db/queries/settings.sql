-- Static settings + audit queries (specs 08/09). Settings rows named
-- "config.<path>" are DB runtime overrides of config-dir values (precedence:
-- defaults < dir < env < DB, spec 09). Secret-typed rows are write-only.

-- name: GetSetting :one
SELECT * FROM settings WHERE name = ?;

-- name: ListSettings :many
SELECT * FROM settings ORDER BY name;

-- name: UpsertSetting :exec
INSERT INTO settings (name, value, secret, updated_at, updated_by)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (name) DO UPDATE SET
    value = excluded.value,
    secret = excluded.secret,
    updated_at = excluded.updated_at,
    updated_by = excluded.updated_by;

-- name: DeleteSetting :execrows
DELETE FROM settings WHERE name = ?;

-- name: ListConfigOverrides :many
SELECT * FROM settings WHERE name LIKE 'config.%' ORDER BY name;

-- name: InsertAudit :exec
INSERT INTO audit_log (id, actor, action, target, old_value, new_value, source_ip, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
SELECT * FROM audit_log ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?;

-- name: PruneAuditBefore :execrows
DELETE FROM audit_log WHERE created_at < ?;
