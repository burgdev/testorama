-- +goose Up
-- 00065_project_repo (openspec add-project-git-link, design §2): THE PAIR
-- ON THE PROJECT ROW. A project carries at most one repository — a
-- normalized web address and a provider ('gitlab' | 'github') — as two
-- columns on `projects` itself, never a settings-KV key and never a
-- template: the repository is the project's identity (item 9's
-- projects.yaml names it beside id, name and description), read in the
-- run's own row at link time, bounded by CHECKs where an open KV row's
-- shape check cannot reach.
--
--   repo_url      -- the stored address, already normalized at the write
--                    seam (trimmed, one trailing "/" and one trailing
--                    ".git" dropped, scheme and host folded, re-serialized
--                    so a quote in the path is stored percent-encoded).
--                    '' = the project has none.
--   repo_provider -- '' | 'github' | 'gitlab'. '' exactly when repo_url
--                    is '': the PAIR LAW, a cross-column CHECK (00060's
--                    precedent — SQLite accepts and enforces a CHECK on
--                    ADD COLUMN that names other columns; Postgres is the
--                    up/down cycle test's to prove). Set together or empty
--                    together; half a pair is unrepresentable.
--
-- Every row before this file reads ('', ''): nothing is rewritten and
-- every INSERT writer stays valid (both columns carry NOT NULL DEFAULT
-- ''). ONE portable file (the "single portable SQL set" policy — every
-- statement below is SQLite AND Postgres; the up/down cycle test is both
-- engines' proof); Down drops exactly what Up adds, the fresh-schema
-- policy.

ALTER TABLE projects ADD COLUMN repo_url TEXT NOT NULL DEFAULT '';
ALTER TABLE projects ADD COLUMN repo_provider TEXT NOT NULL DEFAULT ''
    CHECK (repo_provider IN ('', 'github', 'gitlab'))
    CHECK ((repo_url = '') = (repo_provider = ''));

-- +goose Down
ALTER TABLE projects DROP COLUMN repo_provider;
ALTER TABLE projects DROP COLUMN repo_url;
