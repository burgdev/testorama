-- +goose Up
-- (orgs-tenancy: org_id stamped; shape otherwise unchanged under the
-- alpha fresh-schema policy.)
-- Plugin registration tokens (openspec add-plugin-system, slice 2b):
-- the DB-backed persistence for the slice-2a token primitives
-- (internal/plugin/token.go). One LIVE token per plugin id (plugin_id is
-- the primary key; re-registering rotates in place), at-rest form is the
-- peppered digest sha256(pepper||token) hex — raw tokens are never
-- stored, never listed, shown exactly once at mint.
--
-- token_digest carries a UNIQUE constraint: verification is a
-- constant-shape digest lookup (no plaintext comparisons anywhere), and
-- the index IS the lookup path — a separate one would be redundant.
--
-- scopes is a JSON array of resource:action grants following the NARROW
-- plugin grammar (D-S2a.3: `resource:action`, `read:*`, `*` — god-scope
-- wildcard combinations are mint-rejected). last_used_at feeds the
-- admin status view once plugin→server callbacks authenticate with
-- torp_ tokens (later slice); it is maintained on Verify regardless.
--
-- Registration ≠ discovery: the plugin host still discovers manifests
-- from plugins.yaml's dir (D-S1.1); this table binds the identity
-- (id → token → scopes) an operator granted, and survives host restarts
-- and reloads. A row without a matching manifest simply reports
-- "unloaded" in the admin status list.

CREATE TABLE plugin_tokens (
    plugin_id    TEXT PRIMARY KEY,   -- manifest id (reverse-DNS grammar)
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
    token_digest TEXT NOT NULL UNIQUE, -- sha256(pepper||token), hex
    scopes       TEXT NOT NULL,      -- JSON array, e.g. ["results:read"]
    issued_at    BIGINT NOT NULL,    -- epoch ms
    issued_by    TEXT NOT NULL DEFAULT '', -- admin principal that minted
    last_used_at BIGINT NOT NULL DEFAULT 0 -- epoch ms; 0 = never verified
);

-- +goose Down
DROP TABLE plugin_tokens;
