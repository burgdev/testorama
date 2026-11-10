-- +goose Up
-- Session delivery modes (openspec add-security-gates task 8.11, the
-- cookie-session slice): '' = the cookie lane (the default — legacy
-- rows included), 'bearer' = a session minted for the opt-in cross-site
-- bearer mode whose token lives in SPA memory only. Only bearer rows
-- carry the short idle timeout (a stolen in-memory token must not
-- outlive the user's absence); the httpOnly cookie lane keeps the
-- 30-day lifetime. No index: every lookup keys token_hash (the unique
-- partial index); delivery is read on the same row.
ALTER TABLE sessions ADD COLUMN delivery TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE sessions DROP COLUMN delivery;
