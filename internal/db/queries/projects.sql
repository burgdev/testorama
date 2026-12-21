-- Project-row repository queries (openspec add-project-git-link, design
-- section 2): THE PAIR on the projects row itself, read in the run's own
-- row at link time, written only by the project-settings lane. Written
-- for sqlc with `?` placeholders, portable SQL (SQLite + Postgres);
-- callers wrap the pool in dbqueries.Rebind so Postgres sees $n.
-- (ASCII-only comments: sqlc v1.30's SQLite parser truncates a query at
-- a non-ASCII byte in a preceding comment.)

-- name: GetProjectRepo :one
-- tenancy: project predicate -- the pair by project id AND org; a
-- project without a repository reads two empty strings, the caller
-- shows repo absent on that
SELECT repo_url, repo_provider FROM projects WHERE id = ? AND org_id = ?;

-- name: SetProjectRepo :exec
-- tenancy: project predicate -- the pair written together or both empty
-- (the PAIR LAW; the migration's cross-column CHECK is the engine leg),
-- by project id AND org
UPDATE projects SET repo_url = ?, repo_provider = ? WHERE id = ? AND org_id = ?;
