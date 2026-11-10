-- Static settings + audit queries (specs 08/09). Settings rows named
-- "config.<path>" are DB runtime overrides of config-dir values (precedence:
-- defaults < dir < env < DB, spec 09). Secret-typed rows are write-only.

-- name: GetSetting :one
-- tenancy: global — settings are the INSTANCE plane today (operator
-- token + admin surface); org-scoped settings ride org_members/org
-- settings rows, not this table
SELECT * FROM settings WHERE name = ?;

-- name: ListSettings :many
-- tenancy: global — the operator's settings inventory (instance plane)
SELECT * FROM settings ORDER BY name;

-- name: UpsertSetting :exec
-- tenancy: global — settings writes are admin-plane, audited with the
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
-- tenancy: global — settings writes are admin-plane (instance)
DELETE FROM settings WHERE name = ?;

-- name: ListConfigOverrides :many
-- tenancy: global — config overrides are the instance plane's runtime
-- precedence layer (spec 09: defaults < dir < env < DB)
SELECT * FROM settings WHERE name LIKE 'config.%' ORDER BY name;

-- name: InsertAudit :exec
-- tenancy: global — the audit log is append-only and instance-wide;
-- every row carries its own actor + source_ip (the tenancy marker for
-- auditing is the row content, not a query predicate)
INSERT INTO audit_log (id, actor, action, target, old_value, new_value, source_ip, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListAudit :many
-- tenancy: global — the admin audit surface (instance plane; org-bound
-- admins are scoped by the route, the log itself is global)
SELECT * FROM audit_log ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?;

-- name: PruneAuditBefore :execrows
-- tenancy: global — retention sweeps all tenants (spec 09 retention,
-- the spec's own example of a justified global query)
DELETE FROM audit_log WHERE created_at < ?;
