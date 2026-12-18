-- +goose Up
-- 00062_users_oidc_applied_role (openspec add-oidc-jit-provisioning,
-- design §6): two internal columns on users. ONE portable file (the
-- "single portable SQL set" policy — every statement below is SQLite
-- AND Postgres; the up/down cycle test is both engines' proof; 00060 is
-- the house's ADD COLUMN … NOT NULL DEFAULT + DROP COLUMN Down
-- precedent).
--
--   oidc_applied_role — THE RECORD: the org role the system (the
--   just-in-time creation at a single sign-on, or the operator's role
--   map) last applied to this account. '' — the default, every row
--   before this file — is a PRE-EXISTING account the map never wrote:
--   one made by an administrator, or bound by email before the map was
--   turned on. The record decides the map's reach: an empty record is
--   NAMED (one audit row), not changed, while auth.oidc_takeover_existing
--   is off.
--
--   oidc_role_by_hand — THE MARK: an administrator's hand is on the org
--   role since the system wrote the record (the stored role differs
--   from the record at a sign-in). While the mark is set the map never
--   touches the role, whatever it derives, until an administrator sets
--   the role back to the record's value. 0 = not marked.
--
-- No data is rewritten: every existing row reads ('', 0) — a
-- pre-existing account with no hand on it. Both columns are the auth
-- store's alone (users.go: CreateUserFromOIDC, ApplyOIDCOrgRole) and
-- never ride the API wire.

ALTER TABLE users ADD COLUMN oidc_applied_role TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN oidc_role_by_hand INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE users DROP COLUMN oidc_role_by_hand;
ALTER TABLE users DROP COLUMN oidc_applied_role;
