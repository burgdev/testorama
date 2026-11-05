-- +goose Up
-- OIDC identity binding + email uniqueness (openspec add-mcp-oidc, fix
-- round): SSO maps an issuer's subject onto a LOCAL account, and the
-- account-mapping seam gets the two guarantees the review demanded.
--
--  1. users.email becomes a UNIQUE identity key (empty = no email, many
--     allowed — the partial index): written lowercased from now on, and
--     the backfill below normalizes existing rows. Dedupe policy: the
--     EARLIEST-created account keeps the email; later duplicates keep
--     their accounts but lose the email claim (never an auto-merge —
--     re-adding an email is an explicit admin action).
--  2. oidc_identities binds (issuer, sub) → user on FIRST login, so a
--     later email change at the IdP can never silently remap the SSO
--     onto a different (e.g. admin) account. The binding follows the
--     user's deletion (CASCADE).

-- Dedupe: clear every duplicated email except its deterministic winner
-- (earliest created_at, then lowest id — both dialects run this
-- correlated UPDATE unchanged).
UPDATE users
SET email = ''
WHERE email <> ''
  AND EXISTS (
      SELECT 1 FROM users o
      WHERE o.email <> ''
        AND lower(o.email) = lower(users.email)
        AND (o.created_at < users.created_at
             OR (o.created_at = users.created_at AND o.id < users.id))
  );

-- Normalize the survivors to the canonical (lowercased) form the store
-- now enforces on every write.
UPDATE users SET email = lower(email) WHERE email <> '';

-- The identity key: unique per non-empty email. Portable partial index
-- (same shape as uq_mutes_case_defect in 00006).
CREATE UNIQUE INDEX uq_users_email ON users(email) WHERE email <> '';

-- The first-login binding. (issuer, sub) is globally unique — one IdP
-- subject maps to exactly one local account, forever; the stored email
-- is the claim at LINK time (audit trail, not a live mapping).
CREATE TABLE oidc_identities (
    issuer    TEXT NOT NULL,
    sub       TEXT NOT NULL,
    user_id   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email     TEXT NOT NULL DEFAULT '',
    linked_at BIGINT NOT NULL,
    PRIMARY KEY (issuer, sub)
);

CREATE INDEX ix_oidc_identities_user ON oidc_identities(user_id);

-- +goose Down
-- The objects reverse; the dedupe is NOT undone (emails cleared by the
-- backfill stay cleared — re-adding one is an explicit admin action,
-- the same policy that refuses collisions on create).
DROP TABLE oidc_identities;
DROP INDEX uq_users_email;
