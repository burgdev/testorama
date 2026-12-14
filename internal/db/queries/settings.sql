-- Static settings + audit queries (specs 08/09). Settings rows named
-- "config.<path>" are DB runtime overrides of config-dir values (precedence:
-- defaults < dir < env < DB, spec 09). Secret-typed rows are write-only.

-- name: GetSetting :one
-- tenancy: global -- settings are the INSTANCE plane today (operator
-- token + admin surface); org-scoped settings ride org_members/org
-- settings rows, not this table
SELECT * FROM settings WHERE name = ?;

-- name: ListSettings :many
-- tenancy: global -- the operator's settings inventory (instance plane)
SELECT * FROM settings ORDER BY name;

-- name: UpsertSetting :exec
-- tenancy: global -- settings writes are admin-plane, audited with the
-- acting principal (the audit row carries the actor; org stamping of
-- per-org settings is the orgs surface's own tables)
INSERT INTO settings (name, value, secret, updated_at, updated_by)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (name) DO UPDATE SET
    value = excluded.value,
    secret = excluded.secret,
    updated_at = excluded.updated_at,
    updated_by = excluded.updated_by;

-- name: DeleteSetting :execrows
-- tenancy: global -- settings writes are admin-plane (instance)
DELETE FROM settings WHERE name = ?;

-- name: ListConfigOverrides :many
-- tenancy: global -- config overrides are the instance plane's runtime
-- precedence layer (spec 09: defaults < dir < env < DB)
SELECT * FROM settings WHERE name LIKE 'config.%' ORDER BY name;

-- name: InsertAudit :exec
-- tenancy: stamped, every row carries the ACTING principal's org
-- (org_id parameter, add-audit-fixes-4 finding 3); instance-plane
-- actors (no org in scope) stamp the default org: the column is NOT
-- NULL and the instance plane reads the whole stream regardless
INSERT INTO audit_log (id, org_id, actor, action, target, old_value, new_value, source_ip, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
-- tenancy: global -- the admin audit surface's INSTANCE-plane read
-- (org-bound callers use ListAuditOrg below; finding 3)
SELECT * FROM audit_log ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?;

-- name: ListAuditOrg :many
-- tenancy: org predicate, the org-bound admin's audit read
-- (add-audit-fixes-4 finding 3): one tenant's rows only; the instance
-- plane keeps ListAudit's whole stream
SELECT * FROM audit_log WHERE org_id = ? ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?;

-- name: PruneAuditBefore :execrows
-- tenancy: global -- retention sweeps all tenants (spec 09 retention,
-- the spec's own example of a justified global query)
DELETE FROM audit_log WHERE created_at < ?;
