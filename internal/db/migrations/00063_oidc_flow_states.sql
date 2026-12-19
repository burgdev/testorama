-- +goose Up
-- 00063_oidc_flow_states (openspec add-oidc-state-store, design 2): the
-- single sign-on flow state's home. ONE portable file (the "single
-- portable SQL set" policy -- every statement below is SQLite AND
-- Postgres; the up/down cycle test is both engines' proof; Down is a
-- plain DROP of exactly what this file creates, the fresh-schema policy).
--
-- The row is one authorize round-trip: WRITTEN when a sign-in starts,
-- CLAIMED BY DELETE at its callback (single-use by deletion -- exactly
-- one caller affects the row), so any replica finishes a sign-in another
-- replica started. The in-memory map it replaces was add-mcp-oidc's
-- design D4; this table supersedes that decision.
--
--   state_hash   -- the hex SHA-256 of the state value; the value itself
--                   is never stored (a reader of the table must not find
--                   a live flow's preimage).
--   issuer       -- the configured issuer that will redeem the flow; a
--                   callback under another issuer refuses BEFORE any
--                   issuer call.
--   redirect_uri -- the URI the authorize request carried, presented
--                   again at the token endpoint (the OAuth law); bounded
--                   at 2048 bytes at the start.
--   verifier     -- the PKCE verifier, SEALED at rest (AES-256-GCM under
--                   HKDF-SHA256 of the deployment pepper, the row's
--                   digest as additional data): a reader of the column
--                   holds ciphertext; a row sealed under another pepper
--                   does not open.
--   next_path    -- the sanitized ?next= resume path (empty = default);
--                   re-sanitized when read: a row is data, not a verdict.
--   client_ip    -- the client IP the per-IP concurrency cap counts
--                   across replicas.
--   created_at,
--   expires_at   -- unix ms; the flow is redeemable for its TTL (ten
--                   minutes) at most.
--
-- NOT NULL is written on the key too: SQLite's non-integer PRIMARY KEY
-- column does not imply it (a NULL digest could be inserted otherwise).
-- No tenant column: a flow is born before any principal exists. No CHECK
-- constraint: Postgres prints the failing row in a violation's DETAIL
-- and the error writer logs that text (the primary key's violation names
-- the public digest alone).
--
-- The sweep rides the next sign-in start (the start's own transaction
-- deletes every expired row before it inserts); the indexes serve that
-- sweep and the two caps.

CREATE TABLE oidc_flow_states (
    state_hash   TEXT NOT NULL PRIMARY KEY,
    issuer       TEXT NOT NULL,
    redirect_uri TEXT NOT NULL,
    verifier     TEXT NOT NULL,
    next_path    TEXT NOT NULL,
    client_ip    TEXT NOT NULL,
    created_at   BIGINT NOT NULL,
    expires_at   BIGINT NOT NULL
);
CREATE INDEX ix_oidc_flow_states_expires ON oidc_flow_states(expires_at);
CREATE INDEX ix_oidc_flow_states_ip_expires ON oidc_flow_states(client_ip, expires_at);

-- +goose Down
DROP TABLE oidc_flow_states;
